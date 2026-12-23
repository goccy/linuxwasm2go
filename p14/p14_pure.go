//go:build !(linux || darwin) || !arm64 && !amd64

package p14

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p13"
	"sync/atomic"
	"unsafe"
)

func Fn192(m *base.Module, l0 int64) int32 {
	c := m.M
	var a, b int32
	var d, e int64
	if guarded && uint64(l0+44) >= m.MaxMem || !guarded && uint64(l0+44)|(m.MemSize.Load()-uint64(l0+44+4)) >= 1<<48 {
		panic(oob{})
	}
	a = *(*int32)(unsafe.Add(c, uint64(l0+44)))
	if a&2097152 != 0 {
		goto a
	}
	b = base.B2i32(a&16384 == 0)
b:
	return b
a:
	d = m.G1
	if d != l0 {
		b = 0
		goto b
	}
	if !guarded && uint64(l0+2320)|(m.MemSize.Load()-uint64(l0+2320+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(c, uint64(l0+2320)))
	return base.B2i32(e != 0)
}
func Fn1046(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	a := m.M
	var nD, f, eA, g, eB, bd, nE, ch, nF, nG, eC, eD, nH, nI, is, nJ int64
	var eE, nK, it, eF, ci, nL, aF, dL, eG, eH, nM, bV, O, iu, dM, u int64
	var f2, nN, nO, nP, bl, bm, eI, bn, eJ, aa, nQ, nR, aG, ab, nS, nT int64
	var eK, f3, n, nU, eL, nV, iv, aH, aI, nW, iw, ac, nX, aJ, ix, nY int64
	var dN, be, iy, nZ, n0, ad, iz, iA, n1, n2, n3, iB, iC, o, n4, eM int64
	var n5, iD, aK, aL, n6, iE, ae, n7, aM, iF, n8, dO, bf, iG, n9, oa int64
	var af, iH, iI, ob, oc, od, iJ, iK, iL, bW, oe, of, iM, iN, eN, og int64
	var iO, f4, iP, bX, oh, f5, oi, eO, oj, eP, bo, iQ, iR, iS, iT, f6 int64
	var iU, iV, ok, as, bY, iW, iX, f7, dP, iY, iZ, i0, i1, i2, f8, dQ int64
	var i3, i4, i5, i6, i7, dR, ol, f9, i8, i9, ja, om, jb, jc, jd, je int64
	var jf, on, z, V, e, W, h, x, p, q, r, D, E, F, G, cj int64
	var dS, oo, ga, dT, gb, X, Y, bg, aN, aO, at, op, eQ, oq, jg, or int64
	var jh, c, ck, ji, cl, cm, jj, jk, cn, k, dU, bZ, os, ot, s, ou int64
	var ov, eR, ow, jl, aP, aQ, ox, jm, ag, oy, aR, jn, oz, dV, bh, jo int64
	var oA, oB, ah, jp, jq, oC, oD, oE, oF, oG, jr, js, gc, oH, oI, oJ int64
	var ai, gd, oK, jt, ju, eS, ge, oL, oM, jv, jw, au, jx, oN, eT, gf int64
	var eU, jy, A, eV, jz, gg, oO, oP, oQ, jA, oR, gh, oS, jB, oT, eW int64
	var jC, oU, jD, jE, oV, jF, eX, eY, oW, oX, jG, aS, co, jH, jI, oY int64
	var oZ, av, eZ, o0, o1, o2, o3, o4, j, P, aj, bi, jJ, o5, gi, jK int64
	var H, e0, o6, e1, o7, o8, e2, o9, jL, jM, b0, b1, cp, cq, cr, jN int64
	var dW, t, pa, pb, e3, jO, e4, jP, gj, gk, cs, ct, cu, jQ, e5, jR int64
	var Q, gl, gm, jS, jT, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, pc, jU, gn, gp, gq, jV, jW, jX, jY, jZ, j0, j1, j2, j3, gr int64
	var gs, e6, bp, j4, j5, e7, j6, gt, j7, e8, pd, aw, b2, j8, j9, gu int64
	var dX, ka, kb, kc, kd, ke, gv, dY, kf, kg, kh, ki, kj, dZ, pe, gw int64
	var kk, kl, km, pf, kn, ko, kp, kq, kr, pg, ks, ph, kt, ku, d0, I int64
	var bq, ax, d1, pi, pj, br, pk, kv, cv, cw, cx, kw, ak, pl, pm, pn int64
	var d2, po, bs, bt, e9, bu, fa, d3, ay, d4, pp, pq, bv, pr, kx, cy int64
	var cz, cA, ky, al, ps, pt, pu, d5, pv, bw, bx, fb, by, fc, fd, bz int64
	var pw, kz, cB, cC, cD, kA, am, px, py, fe, pz, d6, bA, bB, ff, bC int64
	var fg, d7, az, d8, pA, pB, fh, d9, pC, bD, pD, kB, cE, cF, cG, kC int64
	var an, pE, pF, pG, ea, pH, bE, bF, fi, bG, fj, J, bj, eb, fk, kD int64
	var b3, fl, pI, pJ, kE, kF, pK, ec, cH, cI, cJ, kG, gx, kH, cK, kI int64
	var gy, kJ, fm, kK, cL, cM, cN, cO, kL, kM, kN, kO, gz, kP, gA, kQ int64
	var gB, fn, bH, b4, pL, kR, cP, cQ, cR, kS, ao, pM, pN, b5, B, fo int64
	var pO, pP, b6, fp, kT, pQ, cS, cT, cU, kU, cV, kV, ed, pR, kW, cW int64
	var kX, gC, kY, fq, kZ, cX, cY, cZ, c0, k0, k1, k2, fr, k3, gD, C int64
	var ee, bI, bJ, fs, bK, ft, bL, pS, fu, pT, k4, c1, c2, c3, k5, c4 int64
	var pU, R, pV, pW, fv, k6, ef, y, pX, fw, pY, fx, c5, Z, K, pZ int64
	var c6, c7, c8, k7, gE, k8, c9, k9, gF, la, fy, lb, da, db, dc, dd int64
	var lc, ld, le, lf, gG, lg, gH, gI, p0, fz, lh, li, de, df, dg, lj int64
	var b7, ap, bM, p1, p2, p3, p4, p5, S, p6, p7, fA, lk, p8, dh, di int64
	var dj, ll, dk, lm, eg, p9, ln, dl, lo, gJ, lp, fB, lq, dm, dn, do int64
	var dp, lr, ls, lt, fC, lu, gK, qa, qb, lv, gL, L, dq, dr, ds, lw int64
	var gM, lx, dt, ly, gN, lz, fD, lA, du, dv, dw, dx, lB, lC, lD, lE int64
	var gO, lF, gP, dy, fE, lG, lH, dz, dA, dB, lI, b8, aq, bN, qc, qd int64
	var qe, qf, qg, T, qh, qi, fF, lJ, qj, dC, dD, dE, lK, dF, lL, eh int64
	var qk, lM, dG, lN, gQ, lO, fG, lP, dH, dI, dJ, dK, lQ, lR, lS, fH int64
	var lT, gR, fI, ei, fJ, ej, v int64
	var ql, fK, l, lU, qm, lV, lW, qn, qo, fL, fM, gS, lX, lY, gT, fN int32
	var gU, qp, qq, qr, qs, qt, qu, lZ, qv, qw, l3, qx, qy, qz, qA, l4 int32
	var qB, qC, l5, a5, qD, qE, qF, l6, qG, qH, l7, l8, ek, l9, qI, gV int32
	var ma, mb, qJ, a6, N, U, qK, gW, aA, aB, qL, qM, qN, qO, gX, gY int32
	var mc, el, qP, qQ, md, me, mf, qR, qS, qT, qU, qV, qW, qX, mg, qY int32
	var mh, mi, mj, qZ, q0, em, q1, mk, gZ, q2, q3, q4, q5, q6, g0, ml int32
	var mm, q7, q8, q9, ra, mn, fO, fP, mo, rb, aC, a7, g1, rc, mp, mq int32
	var rd, re, en, eo, rf, rg, rh, g2, g3, mr, ep, g4, ri, rj, rk, rl int32
	var ms, rm, mt, fQ, fR, mu, g5, mv, rn, ro, rp, g6, g7, mw, aD, rq int32
	var rr, rs, a8, a9, ba, g8, mx, my, g9, d, rt, ru, ha, mz, mA, rv int32
	var hb, rw, rx, ry, rz, rA, rB, rC, rD, hc, hd, mB, b9, mC, rE, rF int32
	var he, bO, rG, rH, mD, hf, rI, rJ, rK, rL, rM, rN, rO, rP, hg, hh int32
	var mE, ca, mF, rQ, rR, hi, rS, rT, rU, mG, bb, rV, rW, rX, rY, rZ int32
	var r0, r1, r2, r3, r4, hj, hk, mH, cb, mI, r5, r6, hl, i, bc, r7 int32
	var r8, mJ, hm, r9, sa, sb, sc, sd, se, sf, sg, hn, ho, mK, cc, mL int32
	var sh, si, hp, sj, sk, sl, mM, ar, sm, hq, sn, so, fS, mN, sp, mO int32
	var hr, sq, sr, ss, hs, ht, mP, mQ, st, su, sv, sw, hu, hv, hw, hx int32
	var mR, mS, fT, eq, bk, bP, mT, mU, sx, sy, sz, hy, hz, mV, cd, mW int32
	var sA, sB, hA, er, fU, hB, sC, sD, sE, sF, hC, fV, bQ, bR, sG, sH int32
	var sI, hD, hE, mX, mY, sJ, sK, sL, sM, hF, hG, hH, hI, mZ, m0, m1 int32
	var sN, sO, fW, sP, sQ, m2, sR, sS, sT, hJ, hK, m3, es, hL, sU, sV int32
	var sW, sX, bS, m4, sY, m5, ce, sZ, s0, hM, s1, s2, s3, hN, hO, m6 int32
	var m7, s4, s5, s6, s7, hP, hQ, hR, hS, m8, m9, aE, fX, et, s8, s9 int32
	var ta, hT, hU, na, fY, tb, tc, td, eu, nb, te, tf, tg, bT, nc, hV int32
	var nd, ne, hW, th, nf, ti, tj, ng, nh, ev, ni, fZ, tk, tl, tm, hX int32
	var hY, nj, nk, tn, to, tp, tq, hZ, h0, h1, h2, nl, nm, h3, h4, h5 int32
	var tr, ts, tt, h6, h7, nn, no, tu, tv, tw, tx, h8, h9, ia, ib, np int32
	var nq, cf, ic, ew, ty, tz, tA, id, ie, nr, f0, tB, tC, tD, ex, ns int32
	var tE, tF, tG, bU, nt, ig, nu, ih, ii, tH, tI, tJ, nv, ij, tK, ik int32
	var tL, tM, tN, il, im, nw, nx, tO, tP, tQ, tR, in, io, ip, iq, ny int32
	var nz, tS, tT, ey, ez, tU, ir, nA, f1, nB, cg, tV, nC, w int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = qI, qM, qN, qO, rf, rg, rh, rl, rm, rn, ro, rp, ru, rB, rC, rD
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rN, rO, rP, r2, r3, r4, se, sf, sg, sq, sr, ss, st, su, sv, sw
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sx, sy, sz, sG, sH, sI, sJ, sK, sL, sM, sR, sS, sT, s1, s2, s3
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = s4, s5, s6, s7, s8, s9, ta, tk, tl, tm, tn, to, tp, tq, tr, ts
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = tt, tu, tv, tw, tx, ty, tz, tA, tL, tM, tN, tO, tP, tQ, tR
	nD = m.G0
	f = nD - 16
	m.G0 = f
	if l2&16 != 0 {
		goto aK
	}
	fK = 0
aL:
	g = m.G1
	if guarded && uint64(g+12) >= m.MaxMem || !guarded && uint64(g+12)|(m.MemSize.Load()-uint64(g+12+4)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(a, uint64(g+12)))
	if l2&4 == 0 {
		goto r
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	lU = *(*int32)(unsafe.Add(a, _consts[1]))
	if lU == 0 {
		goto r
	}
	if guarded && uint64(l0+856) >= m.MaxMem || !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	eB = *(*int64)(unsafe.Add(a, uint64(l0+856)))
	bd = base.I64_extend_i32_u(l)
	if guarded && uint64(eB+int64(uint64(bd)>>3)&536870904) >= m.MaxMem || !guarded && uint64(eB+int64(uint64(bd)>>3)&536870904)|(m.MemSize.Load()-uint64(eB+int64(uint64(bd)>>3)&536870904+8)) >= 1<<48 {
		panic(oob{})
	}
	nE = *(*int64)(unsafe.Add(a, uint64(eB+int64(uint64(bd)>>3)&536870904)))
	if int64(uint64(nE)>>(uint(bd)%64))&1 == 0 {
		goto r
	}
	if lU == 2 {
		v = f
		w = l
		goto a
	}
	ch = 1608
	if !guarded && uint64(l0+ch)|(m.MemSize.Load()-uint64(l0+ch+8)) >= 1<<48 {
		panic(oob{})
	}
	nF = *(*int64)(unsafe.Add(a, uint64(l0+ch)))
	if !guarded && uint64(g+ch)|(m.MemSize.Load()-uint64(g+ch+8)) >= 1<<48 {
		panic(oob{})
	}
	nG = *(*int64)(unsafe.Add(a, uint64(g+ch)))
	if nF == nG {
		goto r
	}
	if guarded && uint64(bd<<3+11969776) >= m.MaxMem || !guarded && uint64(bd<<3+11969776)|(m.MemSize.Load()-uint64(bd<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(bd<<3+11969776)))
	if guarded && uint64(eC+118912) >= m.MaxMem || !guarded && uint64(eC+118912)|(m.MemSize.Load()-uint64(eC+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	qm = *(*int32)(unsafe.Add(a, uint64(eC+118912)))
	if uint32(qm) < 2 {
		v = f
		w = l
		goto a
	}
r:
	lV = 1
	lW = l2 & 8
	if lW == 0 {
		gT = lV
		goto K
	}
	eD = g + 80
	if !guarded && uint64(eD)|(m.MemSize.Load()-uint64(eD+8)) >= 1<<48 {
		panic(oob{})
	}
	nH = *(*int64)(unsafe.Add(a, uint64(eD)))
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	nI = *(*int64)(unsafe.Add(a, _consts[3]))
	if nH-nI+100 < 0 {
		goto aM
	}
aN:
	eE = g + 88
	if !guarded && uint64(eE)|(m.MemSize.Load()-uint64(eE+8)) >= 1<<48 {
		panic(oob{})
	}
	nK = *(*int64)(unsafe.Add(a, uint64(eE)))
	if l0 != nK {
		goto aO
	}
aP:
	if l2&64 == 0 {
		goto aQ
	}
	if guarded && uint64(l0+856) >= m.MaxMem || !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	eF = *(*int64)(unsafe.Add(a, uint64(l0+856)))
	ci = base.I64_extend_i32_u(l)
	if guarded && uint64(eF+int64(uint64(ci)>>3)&536870904) >= m.MaxMem || !guarded && uint64(eF+int64(uint64(ci)>>3)&536870904)|(m.MemSize.Load()-uint64(eF+int64(uint64(ci)>>3)&536870904+8)) >= 1<<48 {
		panic(oob{})
	}
	nL = *(*int64)(unsafe.Add(a, uint64(eF+int64(uint64(ci)>>3)&536870904)))
	if base.I32_wrap_i64(int64(uint64(nL)>>(uint(ci)%64)))&1 != 0 {
		v = f
		w = l
		goto a
	}
	aF = ci
aR:
	dL = 72
	fL = *(*int32)(unsafe.Add(a, uint64(g+dL)))
	if guarded && uint64(l0+dL) >= m.MaxMem || !guarded && uint64(l0+dL)|(m.MemSize.Load()-uint64(l0+dL+4)) >= 1<<48 {
		panic(oob{})
	}
	fM = *(*int32)(unsafe.Add(a, uint64(l0+dL)))
	if uint32(fL) < uint32(fM) {
		goto aS
	}
	gS = fM
aT:
	if guarded && uint64(aF<<3+11969776) >= m.MaxMem || !guarded && uint64(aF<<3+11969776)|(m.MemSize.Load()-uint64(aF<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	eG = *(*int64)(unsafe.Add(a, uint64(aF<<3+11969776)))
	if guarded && uint64(eG+91776) >= m.MaxMem || !guarded && uint64(eG+91776)|(m.MemSize.Load()-uint64(eG+91776+4)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int32)(unsafe.Add(a, uint64(eG+91776)))
	if uint32(lX) <= uint32(gS) {
		goto aU
	}
aV:
	if !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	eH = *(*int64)(unsafe.Add(a, uint64(l0+856)))
	if guarded && uint64(eH+int64(uint64(aF)>>3)&536870904) >= m.MaxMem || !guarded && uint64(eH+int64(uint64(aF)>>3)&536870904)|(m.MemSize.Load()-uint64(eH+int64(uint64(aF)>>3)&536870904+8)) >= 1<<48 {
		panic(oob{})
	}
	nM = *(*int64)(unsafe.Add(a, uint64(eH+int64(uint64(aF)>>3)&536870904)))
	gT = base.B2i32(int64(uint64(nM)>>(uint(aF)%64))&1 == 0)
K:
	bV = base.I64_extend_i32_s(l)<<3 + 11969776
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(bV)))
	if guarded && uint64(O+121808) >= m.MaxMem || !guarded && uint64(O+121808)|(m.MemSize.Load()-uint64(O+121808+8)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int64)(unsafe.Add(a, uint64(O+121808)))
	if iu == 0 {
		d = l1
		goto s
	}
	fN = l2 & 15
	dM = base.I64_extend_i32_u(l1)
	u = iu
	f2 = 0
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(u+60) >= m.MaxMem || !guarded && uint64(u+60)|(m.MemSize.Load()-uint64(u+60+4)) >= 1<<48 {
		panic(oob{})
	}
	gU = *(*int32)(unsafe.Add(a, uint64(u+60)))
	if gT == 0 {
		goto aX
	}
	if gU&fN == 0 {
		bX = f2
		goto aY
	}
	f4 = u
aZ:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	iP = *(*int64)(unsafe.Add(a, uint64(u)))
	if iP != 0 {
		u = iP
		f2 = f4
		goto aW
	}
	bX = f4
aY:
	if bX == 0 {
		d = l1
		goto s
	}
	oh = m.G0
	f5 = oh - 176
	m.G0 = f5
	if guarded && uint64(bX+192) >= m.MaxMem || !guarded && uint64(bX+192)|(m.MemSize.Load()-uint64(bX+192+2)) >= 1<<48 {
		panic(oob{})
	}
	oi = int64(*(*uint16)(unsafe.Add(a, uint64(bX+192))))
	if guarded && uint64(l0+856) >= m.MaxMem || !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	eO = *(*int64)(unsafe.Add(a, uint64(l0+856)))
	if guarded && uint64(eO) >= m.MaxMem || !guarded && uint64(eO)|(m.MemSize.Load()-uint64(eO+2)) >= 1<<48 {
		panic(oob{})
	}
	oj = int64(*(*uint16)(unsafe.Add(a, uint64(eO))))
	if oi&oj == 0 {
		g9 = l1
		gr = f5
		gs = f
		goto L
	}
	if fN&4 == 0 {
		goto a0
	}
a1:
	a6 = l
	z = l0
	V = bX
	e = f5
	W = f
	h = l0 + 384
	x = l0 + 856
	p = l0 + 432
	q = l0 + 53
	r = l0 + 440
	D = l0 + 832
	E = l0 + 320
	F = l0 + 416
	G = l0 + 424
	N = l
	U = fN
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = V + 60
	if guarded && uint64(cj) >= m.MaxMem || !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+4)) >= 1<<48 {
		panic(oob{})
	}
	qK = *(*int32)(unsafe.Add(a, uint64(cj)))
	if qK&U == 0 {
		a8 = a6
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	}
	dS = V + 16
	if guarded && uint64(dS) >= m.MaxMem || !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+8)) >= 1<<48 {
		panic(oob{})
	}
	oo = *(*int64)(unsafe.Add(a, uint64(dS)))
	gW = 0
	ga = 88
	base.MemoryFill64(m, e+ga, gW, ga)
	base.MemoryFill64(m, e, gW, ga)
	dT = base.I64_extend_i32_u(N)
	gb = 0
	if guarded {
		if uint64(x) >= m.MaxMem {
			panic(oob{})
		}
	}
	X = oo
	Y = gb
	bg = gb
	aN = 4294967295
	aO = gb
	aA = 7
	aB = gW
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = X + 40
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+2)) >= 1<<48 {
		panic(oob{})
	}
	op = int64(*(*uint16)(unsafe.Add(a, uint64(at))))
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(x)))
	if guarded && uint64(eQ) >= m.MaxMem || !guarded && uint64(eQ)|(m.MemSize.Load()-uint64(eQ+2)) >= 1<<48 {
		panic(oob{})
	}
	oq = int64(*(*uint16)(unsafe.Add(a, uint64(eQ))))
	jg = op & oq
	if jg == 0 {
		j = Y
		P = bg
		aj = aN
		bi = aO
		aC = aA
		a7 = aB
		goto d
	}
	if guarded && uint64(at+int64(uint64(dT)>>6)<<3) >= m.MaxMem || !guarded && uint64(at+int64(uint64(dT)>>6)<<3)|(m.MemSize.Load()-uint64(at+int64(uint64(dT)>>6)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int64)(unsafe.Add(a, uint64(at+int64(uint64(dT)>>6)<<3)))
	jh = or & (int64(1) << (uint(dT) % 64))
	if jh == 0 {
		goto a4
	}
	c = e + 88
a5:
	base.MemoryFill64(m, c, int32(0), int64(88))
	qL = int32(*(*uint8)(unsafe.Add(a, uint64(cj))))
	if qL&32 != 0 {
		goto a6
	}
a7:
	if guarded {
		if uint64(z)+12 >= m.MaxMem {
			panic(oob{})
		}
	}
	ck = jg
	ji = 0
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qM = base.B2i32(ck&255 == 0)
	if ck&255 == 0 {
		goto a9
	}
	cl = ck
ba:
	qN = base.B2i32(cl&15 == 0)
	if cl&15 == 0 {
		goto bb
	}
	cm = cl
bc:
	qO = base.B2i32(cm&3 == 0)
	if cm&3 == 0 {
		goto bd
	}
	jj = cm
be:
	if ck&255 == 0 {
		goto bf
	}
	gX = 0
bg:
	if cl&15 == 0 {
		goto bh
	}
	gY = gX
bi:
	if cm&3 == 0 {
		goto bj
	}
	mc = gY
bk:
	el = base.I32_wrap_i64(jj)&1 | mc ^ 1
	jk = base.I64_extend_i32_u(el)
	cn = jk<<3 + 11969776
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(cn)))
	dU = k + 121896
	if guarded && uint64(dU) >= m.MaxMem || !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+4)) >= 1<<48 {
		panic(oob{})
	}
	qP = *(*int32)(unsafe.Add(a, uint64(dU)))
	bZ = z + 12
	if !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+4)) >= 1<<48 {
		panic(oob{})
	}
	qQ = *(*int32)(unsafe.Add(a, uint64(bZ)))
	if qP == qQ {
		goto bl
	}
bm:
	if guarded && uint64(k+119200) >= m.MaxMem || !guarded && uint64(k+119200)|(m.MemSize.Load()-uint64(k+119200+8)) >= 1<<48 {
		panic(oob{})
	}
	ot = *(*int64)(unsafe.Add(a, uint64(k+119200)))
	jr = ji
	js = ot
bn:
	gc = js + jr
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = gc
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+32)) >= 1<<48 {
		panic(oob{})
	}
	oH = *(*int64)(unsafe.Add(a, uint64(c)+24))
	qR = *(*int32)(unsafe.Add(a, uint64(bZ)))
	if qR != el {
		goto bo
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	oJ = *(*int64)(unsafe.Add(a, uint64(h)))
	ai = *(*int64)(unsafe.Add(a, uint64(cn)))
	if z == 0 {
		au = ai
		goto w
	}
	if oJ == 0 {
		au = ai
		goto w
	}
	if guarded && uint64(ai+119216) >= m.MaxMem || !guarded && uint64(ai+119216)|(m.MemSize.Load()-uint64(ai+119216+8)) >= 1<<48 {
		panic(oob{})
	}
	gd = *(*int64)(unsafe.Add(a, uint64(ai+119216)))
	qS = *(*int32)(unsafe.Add(a, uint64(bZ)))
	if el == qS {
		goto bp
	}
	eS = gd
bq:
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	qT = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if qT&2 == 0 {
		A = ai
		eV = eS
		goto M
	}
	if !guarded && uint64(ai+119224)|(m.MemSize.Load()-uint64(ai+119224+4)) >= 1<<48 {
		panic(oob{})
	}
	ge = int64(*(*uint32)(unsafe.Add(a, uint64(ai+119224))))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+1)) >= 1<<48 {
		panic(oob{})
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint64(q))))
	oL = m.G1
	if base.B2i32(qU != 1)&base.B2i32(oL != z) != 0 {
		eT = eS
		gf = ai
		eU = ge
		goto N
	}
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	oM = int64(*(*uint32)(unsafe.Add(a, uint64(r))))
	jv = ge - oM&2147483647
	if uint64(jv) <= uint64(ge) {
		goto br
	}
	jw = 0
bs:
	eT = eS
	gf = ai
	eU = jw
N:
	if uint64(eU) < uint64(eT) {
		goto bt
	}
	jy = eU
bu:
	A = gf
	eV = jy
M:
	if 1024 <= uint64(eV) {
		goto bv
	}
	jz = eV
bw:
	gg = oH + jz
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = gg
	qW = *(*int32)(unsafe.Add(a, uint64(dU)))
	qX = *(*int32)(unsafe.Add(a, uint64(bZ)))
	if qW == qX {
		goto bx
	}
by:
	if guarded && uint64(k+119208) >= m.MaxMem || !guarded && uint64(k+119208)|(m.MemSize.Load()-uint64(k+119208+8)) >= 1<<48 {
		panic(oob{})
	}
	oP = *(*int64)(unsafe.Add(a, uint64(k+119208)))
	jA = oP
bz:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+40)) >= 1<<48 {
		panic(oob{})
	}
	oR = *(*int64)(unsafe.Add(a, uint64(c)+32))
	gh = jA + oR
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = gh
	mj = 0
	qZ = *(*int32)(unsafe.Add(a, uint64(bZ)))
	if el != qZ {
		em = mj
		goto O
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	oS = *(*int64)(unsafe.Add(a, uint64(h)))
	if oS == 0 {
		em = mj
		goto O
	}
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+1)) >= 1<<48 {
		panic(oob{})
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint64(q))))
	em = base.B2i32(q0 == 1)
O:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+44)) >= 1<<48 {
		panic(oob{})
	}
	q1 = *(*int32)(unsafe.Add(a, uint64(c)+40))
	if guarded && uint64(k+118912) >= m.MaxMem || !guarded && uint64(k+118912)|(m.MemSize.Load()-uint64(k+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int32)(unsafe.Add(a, uint64(k+118912)))
	gZ = q1 + (mk - em)
	*(*int32)(unsafe.Add(a, uint64(c)+40)) = gZ
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	q2 = *(*int32)(unsafe.Add(a, uint64(c)+44))
	q3 = *(*int32)(unsafe.Add(a, uint64(k+119064)))
	*(*int32)(unsafe.Add(a, uint64(c)+44)) = q2 + (q3 - em)
	if em != mk {
		goto x
	}
	if guarded && uint64(A+118928) >= m.MaxMem || !guarded && uint64(A+118928)|(m.MemSize.Load()-uint64(A+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	jB = *(*int64)(unsafe.Add(a, uint64(A+118928)))
	if z != jB {
		goto bA
	}
bB:
	if guarded && uint64(A+118916) >= m.MaxMem || !guarded && uint64(A+118916)|(m.MemSize.Load()-uint64(A+118916+4)) >= 1<<48 {
		panic(oob{})
	}
	q4 = *(*int32)(unsafe.Add(a, uint64(A+118916)))
	if q4 != 0 {
		goto x
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+52)) >= 1<<48 {
		panic(oob{})
	}
	q5 = *(*int32)(unsafe.Add(a, uint64(c)+48))
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = q5 + 1
x:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	eW = *(*int64)(unsafe.Add(a, uint64(c)+72))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint64(cj))))
	if q6&32 == 0 {
		eX = eW
		goto y
	}
	if eW == 0 {
		eX = eW
		goto y
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	jC = *(*int64)(unsafe.Add(a, uint64(p)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+4)) >= 1<<48 {
		panic(oob{})
	}
	oU = int64(*(*uint32)(unsafe.Add(a, uint64(r))))
	jD = oU & 2147483647
	if uint64(jD) < uint64(jC) {
		goto bC
	}
	jE = jD
bD:
	if guarded && uint64(A+118920) >= m.MaxMem || !guarded && uint64(A+118920)|(m.MemSize.Load()-uint64(A+118920+8)) >= 1<<48 {
		panic(oob{})
	}
	oV = *(*int64)(unsafe.Add(a, uint64(A+118920)))
	if uint64(oV<<10) <= uint64(jE*1280) {
		eX = eW
		goto y
	}
	jF = 0
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = jF
	eX = jF
y:
	if uint32(el) < 15 {
		goto bE
	}
bF:
	if guarded && uint64(X+12) >= m.MaxMem || !guarded && uint64(X+12)|(m.MemSize.Load()-uint64(X+12+4)) >= 1<<48 {
		panic(oob{})
	}
	g0 = *(*int32)(unsafe.Add(a, uint64(X+12)))
	*(*int32)(unsafe.Add(a, uint64(c)+52)) = g0
	aS = *(*int64)(unsafe.Add(a, uint64(X+24)))
	if guarded && uint64(aS+8) >= m.MaxMem || !guarded && uint64(aS+8)|(m.MemSize.Load()-uint64(aS+8+8)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(aS+8)))
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = co
	ml = *(*int32)(unsafe.Add(a, uint64(V+44)))
	if uint32(g0) < uint32(gZ) {
		goto bG
	}
bH:
	q7 = *(*int32)(unsafe.Add(a, uint64(c)+68))
	if q7 != 0 {
		goto bI
	}
	if !guarded && uint64(aS+40)|(m.MemSize.Load()-uint64(aS+40+4)) >= 1<<48 {
		panic(oob{})
	}
	q8 = *(*int32)(unsafe.Add(a, uint64(aS+40)))
	if q8 != 0 {
		goto bJ
	}
	q9 = *(*int32)(unsafe.Add(a, uint64(c)+60))
	if q9 != 0 {
		goto bK
	}
	ra = *(*int32)(unsafe.Add(a, uint64(c)+64))
	if ra != 0 {
		goto bL
	}
	if eX != 0 {
		goto bM
	}
	if uint32(g0) <= uint32(gZ) {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 0
j:
	if jh != 0 {
		goto bP
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+60)) >= 1<<48 {
		panic(oob{})
	}
	fP = *(*int32)(unsafe.Add(a, uint64(e)+56))
	if uint32(fP) < uint32(aA) {
		goto m
	}
	if uint32(aA) < uint32(fP) {
		j = Y
		P = bg
		aj = aN
		bi = aO
		aC = aA
		a7 = aB
		goto d
	}
	switch fP {
	case 0:
		goto bQ
	case 1, 7:
		goto bR
	case 2:
		goto bS
	case 3, 4, 5, 6:
		j = Y
		P = bg
		aj = aN
		bi = aO
		aC = aA
		a7 = aB
		goto d
	default:
	}
m:
	rb = *(*int32)(unsafe.Add(a, uint64(e)+48))
	o3 = *(*int64)(unsafe.Add(a, uint64(e)+24))
	o4 = *(*int64)(unsafe.Add(a, uint64(e)))
	j = X
	P = bg
	aj = o4
	bi = o3
	aC = fP
	a7 = rb
d:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	jJ = *(*int64)(unsafe.Add(a, uint64(X)))
	o5 = *(*int64)(unsafe.Add(a, uint64(dS)))
	if jJ != o5 {
		X = jJ
		Y = j
		bg = P
		aN = aj
		aO = bi
		aA = aC
		aB = a7
		goto a3
	}
	if j == 0 {
		a8 = a6
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	}
	if P == 0 {
		goto n
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+148)) >= 1<<48 {
		panic(oob{})
	}
	g1 = *(*int32)(unsafe.Add(a, uint64(e)+144))
	if uint32(g1) < uint32(aC) {
		a8 = a6
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	}
	if uint32(aC) < uint32(g1) {
		goto n
	}
	switch g1 {
	case 0:
		goto bT
	case 1, 7:
		goto bU
	case 2:
		goto bV
	case 3, 4, 5, 6:
		a8 = a6
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	default:
	}
n:
	if guarded && uint64(j+12) >= m.MaxMem || !guarded && uint64(j+12)|(m.MemSize.Load()-uint64(j+12+4)) >= 1<<48 {
		panic(oob{})
	}
	re = *(*int32)(unsafe.Add(a, uint64(j+12)))
	if re != 1 {
		goto bW
	}
	if !guarded && uint64(j+40)|(m.MemSize.Load()-uint64(j+40+2)) >= 1<<48 {
		panic(oob{})
	}
	cs = int64(*(*uint16)(unsafe.Add(a, uint64(j+40))))
	if cs == 0 {
		goto bX
	}
	rn = base.B2i32(cs&255 == 0)
	if cs&255 == 0 {
		goto bY
	}
	ct = cs
bZ:
	ro = base.B2i32(ct&15 == 0)
	if ct&15 == 0 {
		goto b0
	}
	cu = ct
b1:
	rp = base.B2i32(cu&3 == 0)
	if cu&3 == 0 {
		goto b2
	}
	jQ = cu
b3:
	if cs&255 == 0 {
		goto b4
	}
	g6 = 0
b5:
	if ct&15 == 0 {
		goto b6
	}
	g7 = g6
b7:
	if cu&3 == 0 {
		goto b8
	}
	mw = g7
b9:
	aD = base.I32_wrap_i64(jQ)&1 | mw ^ 1
z:
	if aD == N {
		a8 = N
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	}
	if !guarded && uint64(V+184)|(m.MemSize.Load()-uint64(V+184+4)) >= 1<<48 {
		panic(oob{})
	}
	rq = *(*int32)(unsafe.Add(a, uint64(V+184)))
	if guarded && uint64(base.I64_extend_i32_s(aD)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(aD)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(aD)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	e5 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(aD)<<3+11969776)))
	if guarded && uint64(e5+121808) >= m.MaxMem || !guarded && uint64(e5+121808)|(m.MemSize.Load()-uint64(e5+121808+8)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int64)(unsafe.Add(a, uint64(e5+121808)))
	if jR == 0 {
		goto ca
	}
	Q = jR
	gl = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(Q+184) >= m.MaxMem || !guarded && uint64(Q+184)|(m.MemSize.Load()-uint64(Q+184+4)) >= 1<<48 {
		panic(oob{})
	}
	rr = *(*int32)(unsafe.Add(a, uint64(Q+184)))
	if uint32(rr) < uint32(rq) {
		goto cc
	}
	jT = gl
cd:
	g8 = aD
	jU = z
	gn = jT
	gp = e
	gq = W
	jV = h
	jW = x
	jX = p
	jY = q
	jZ = r
	j0 = D
	j1 = E
	j2 = F
	j3 = G
	mx = aD
	my = U
ce:
	if gn != 0 {
		a6 = g8
		z = jU
		V = gn
		e = gp
		W = gq
		h = jV
		x = jW
		p = jX
		q = jY
		r = jZ
		D = j0
		E = j1
		F = j2
		G = j3
		N = mx
		U = my
		goto a2
	}
	g9 = g8
	gr = gp
	gs = gq
L:
	m.G0 = gr + 176
	v = gs
	w = g9
a:
	m.G0 = v + 16
	m.StepsLeft = b
	return w
aK:
	eA = m.G1
	if guarded && uint64(eA+44) >= m.MaxMem || !guarded && uint64(eA+44)|(m.MemSize.Load()-uint64(eA+44+4)) >= 1<<48 {
		panic(oob{})
	}
	ql = *(*int32)(unsafe.Add(a, uint64(eA+44)))
	fK = int32(uint32(ql^-1)>>2) & 1
	goto aL
aM:
	is = g + 72
	qn = *(*int32)(unsafe.Add(a, uint64(is)))
	*(*int32)(unsafe.Add(a, uint64(is))) = int32(uint32(qn) >> 1)
	nJ = *(*int64)(unsafe.Add(a, _consts[3]))
	*(*int64)(unsafe.Add(a, uint64(eD))) = nJ
	goto aN
aO:
	*(*int64)(unsafe.Add(a, uint64(eE))) = l0
	it = g + 72
	qo = *(*int32)(unsafe.Add(a, uint64(it)))
	*(*int32)(unsafe.Add(a, uint64(it))) = qo + 1
	goto aP
aQ:
	aF = base.I64_extend_i32_u(l)
	goto aR
aS:
	gS = fL
	goto aT
aU:
	if uint32(fM) < uint32(fL) {
		goto cf
	}
	lY = fM
cg:
	if uint32(gS*lX) <= uint32(lY) {
		gT = lV
		goto K
	}
	goto aV
cf:
	lY = fL
	goto cg
s:
	if lW == 0 {
		goto ch
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[6]) {
		panic(oob{})
	}
	rt = *(*int32)(unsafe.Add(a, _consts[7]))
	if 0 < rt {
		goto ci
	}
	d0 = 0
cj:
	I = base.I64_extend_i32_s(d)
	bq = I<<3 + 11969776
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(bq)))
	d1 = ax + 118912
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+4)) >= 1<<48 {
		panic(oob{})
	}
	hb = *(*int32)(unsafe.Add(a, uint64(d1)))
	if !guarded && uint64(ax+118928)|(m.MemSize.Load()-uint64(ax+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pi = *(*int64)(unsafe.Add(a, uint64(ax+118928)))
	if !guarded && uint64(ax+118936)|(m.MemSize.Load()-uint64(ax+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pj = *(*int64)(unsafe.Add(a, uint64(ax+118936)))
	if pi != pj {
		goto P
	}
	if hb != 0 {
		goto P
	}
	rw = *(*int32)(unsafe.Add(a, uint64(ax+118916)))
	if rw == 0 {
		goto Q
	}
o:
	bO = -1
	if l1 == d {
		bb = bO
		goto e
	}
	if l1 != d {
		goto ck
	}
	mD = 1
cl:
	if mD == 0 {
		bb = bO
		goto e
	}
	d3 = base.I64_extend_i32_s(l1)<<3 + 11969776
	if guarded && uint64(d3) >= m.MaxMem || !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(d3)))
	d4 = ay + 118912
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+4)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int32)(unsafe.Add(a, uint64(d4)))
	if !guarded && uint64(ay+118928)|(m.MemSize.Load()-uint64(ay+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pp = *(*int64)(unsafe.Add(a, uint64(ay+118928)))
	if !guarded && uint64(ay+118936)|(m.MemSize.Load()-uint64(ay+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pq = *(*int64)(unsafe.Add(a, uint64(ay+118936)))
	if pp != pq {
		goto R
	}
	if hf != 0 {
		goto R
	}
	rI = *(*int32)(unsafe.Add(a, uint64(ay+118916)))
	if rI == 0 {
		goto S
	}
	bb = bO
e:
	if !guarded && uint64(g+46)|(m.MemSize.Load()-uint64(g+46+1)) >= 1<<48 {
		panic(oob{})
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint64(g+46))))
	if rV&32 == 0 {
		goto f
	}
	if !guarded && uint64(g+848)|(m.MemSize.Load()-uint64(g+848+4)) >= 1<<48 {
		panic(oob{})
	}
	rW = *(*int32)(unsafe.Add(a, uint64(g+848)))
	if rW != 1 {
		goto f
	}
	if guarded && uint64(g+8) >= m.MaxMem || !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+4)) >= 1<<48 {
		panic(oob{})
	}
	rX = *(*int32)(unsafe.Add(a, uint64(g+8)))
	if rX&520093952 != 0 {
		goto f
	}
	rY = *(*int32)(unsafe.Add(a, uint64(g+12)))
	if l1 != rY {
		goto f
	}
	if guarded && uint64(base.I64_extend_i32_u(l1)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l1)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	fd = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l1)<<3+11969776)))
	if guarded && uint64(fd+118912) >= m.MaxMem || !guarded && uint64(fd+118912)|(m.MemSize.Load()-uint64(fd+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	rZ = *(*int32)(unsafe.Add(a, uint64(fd+118912)))
	if 1 < uint32(rZ) {
		goto f
	}
	r0 = *(*int32)(unsafe.Add(a, _consts[7]))
	if r0 <= 0 {
		goto cm
	}
	r1 = *(*int32)(unsafe.Add(a, _consts[8]))
	if r1 <= 0 {
		goto T
	}
	bz = 3
	if guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bz)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bz)%64)+141384) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bz)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bz)%64)+141384)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1&63)<<(uint(bz)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bz)%64)+141384+2)) >= 1<<48 {
		panic(oob{})
	}
	pw = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l1&63)<<(uint(bz)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bz)%64)+141384))))
	kz = 0
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = pw & (int64(-1) << (uint(kz) % 64))
	if cB == 0 {
		goto T
	}
	r2 = base.B2i32(cB&255 == 0)
	if cB&255 == 0 {
		goto co
	}
	cC = cB
cp:
	r3 = base.B2i32(cC&15 == 0)
	if cC&15 == 0 {
		goto cq
	}
	cD = cC
cr:
	r4 = base.B2i32(cD&3 == 0)
	if cD&3 == 0 {
		goto cs
	}
	kA = cD
ct:
	if cB&255 == 0 {
		goto cu
	}
	hj = 0
cv:
	if cC&15 == 0 {
		goto cw
	}
	hk = hj
cx:
	if cD&3 == 0 {
		goto cy
	}
	mH = hk
cz:
	cb = base.I32_wrap_i64(kA)&1 | mH ^ 1
	if cb != l1 {
		goto cA
	}
cB:
	if uint32(cb) < 15 {
		kz = base.I64_extend_i32_u(cb) + 1
		goto cn
	}
T:
	if guarded && uint64(base.I64_extend_i32_s(l1)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	fe = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<3+11969776)))
	if guarded && uint64(fe+118920) >= m.MaxMem || !guarded && uint64(fe+118920)|(m.MemSize.Load()-uint64(fe+118920+8)) >= 1<<48 {
		panic(oob{})
	}
	pz = *(*int64)(unsafe.Add(a, uint64(fe+118920)))
	if uint64(pz<<10) <= uint64(d0) {
		goto f
	}
	v = f
	w = l1
	goto a
aX:
	if gU&16 == 0 {
		goto U
	}
	if guarded && uint64(u+int64(uint64(dM)>>6)<<3+192) >= m.MaxMem || !guarded && uint64(u+int64(uint64(dM)>>6)<<3+192)|(m.MemSize.Load()-uint64(u+int64(uint64(dM)>>6)<<3+192+8)) >= 1<<48 {
		panic(oob{})
	}
	nN = *(*int64)(unsafe.Add(a, uint64(u+int64(uint64(dM)>>6)<<3+192)))
	if nN&(int64(1)<<(uint(dM)%64)) == 0 {
		goto U
	}
	if l1 == l {
		d = l1
		goto s
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[5]) {
		panic(oob{})
	}
	qp = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if qp&64 == 0 {
		goto cC
	}
	if guarded && uint64(O+118928) >= m.MaxMem || !guarded && uint64(O+118928)|(m.MemSize.Load()-uint64(O+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	nO = *(*int64)(unsafe.Add(a, uint64(O+118928)))
	nP = *(*int64)(unsafe.Add(a, uint64(O+118936)))
	if nO != nP {
		goto t
	}
	if guarded && uint64(O+118912) >= m.MaxMem || !guarded && uint64(O+118912)|(m.MemSize.Load()-uint64(O+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	qr = *(*int32)(unsafe.Add(a, uint64(O+118912)))
	if qr != 0 {
		goto t
	}
	qs = *(*int32)(unsafe.Add(a, uint64(O+118916)))
	if qs != 0 {
		goto t
	}
	if l != l1 {
		goto cD
	}
	lZ = 1
cE:
	if lZ == 0 {
		goto t
	}
	if guarded && uint64(base.I64_extend_i32_s(l1)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<3+11969776)))
	if guarded && uint64(aa+118928) >= m.MaxMem || !guarded && uint64(aa+118928)|(m.MemSize.Load()-uint64(aa+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	nQ = *(*int64)(unsafe.Add(a, uint64(aa+118928)))
	if !guarded && uint64(aa+118936)|(m.MemSize.Load()-uint64(aa+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	nR = *(*int64)(unsafe.Add(a, uint64(aa+118936)))
	if nQ != nR {
		a5 = l
		goto g
	}
	if guarded && uint64(aa+118912) >= m.MaxMem || !guarded && uint64(aa+118912)|(m.MemSize.Load()-uint64(aa+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	qv = *(*int32)(unsafe.Add(a, uint64(aa+118912)))
	if qv != 0 {
		a5 = l
		goto g
	}
	qw = *(*int32)(unsafe.Add(a, uint64(aa+118916)))
	if qw != 0 {
		goto cF
	}
	l3 = l1
cG:
	a5 = l3
g:
	qD = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if qD&128 == 0 {
		ek = a5
		goto A
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	qE = *(*int32)(unsafe.Add(a, _consts[11]))
	if a5 != qE {
		ek = a5
		goto A
	}
	eK = *(*int64)(unsafe.Add(a, uint64(bV)))
	if guarded && uint64(eK+119200) >= m.MaxMem || !guarded && uint64(eK+119200)|(m.MemSize.Load()-uint64(eK+119200+8)) >= 1<<48 {
		panic(oob{})
	}
	f3 = *(*int64)(unsafe.Add(a, uint64(eK+119200)))
	if fK != 0 {
		goto cH
	}
	iC = f3
cI:
	if guarded && uint64(l0+320) >= m.MaxMem || !guarded && uint64(l0+320)|(m.MemSize.Load()-uint64(l0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(l0+320)))
	if guarded && uint64(o+352) >= m.MaxMem || !guarded && uint64(o+352)|(m.MemSize.Load()-uint64(o+352+8)) >= 1<<48 {
		panic(oob{})
	}
	n4 = *(*int64)(unsafe.Add(a, uint64(o+352)))
	eM = *(*int64)(unsafe.Add(a, _consts[3]))
	if guarded && uint64(o+304) >= m.MaxMem || !guarded && uint64(o+304)|(m.MemSize.Load()-uint64(o+304+8)) >= 1<<48 {
		panic(oob{})
	}
	n5 = *(*int64)(unsafe.Add(a, uint64(o+304)))
	if eM == n5 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint64(o+312))) = 0
	if n4 == 11818176 {
		ae = o
		goto W
	}
	iD = o + 512
	if iD == 0 {
		ae = o
		goto W
	}
	aK = iD
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aK+192) >= m.MaxMem || !guarded && uint64(aK+192)|(m.MemSize.Load()-uint64(aK+192+8)) >= 1<<48 {
		panic(oob{})
	}
	aL = *(*int64)(unsafe.Add(a, uint64(aK+192)))
	if guarded && uint64(aL+312) >= m.MaxMem || !guarded && uint64(aL+312)|(m.MemSize.Load()-uint64(aL+312+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aL+312))) = aK
	if guarded && uint64(aL+304) >= m.MaxMem || !guarded && uint64(aL+304)|(m.MemSize.Load()-uint64(aL+304+8)) >= 1<<48 {
		panic(oob{})
	}
	n6 = *(*int64)(unsafe.Add(a, uint64(aL+304)))
	if n6 == eM {
		aM = aL
		goto cK
	}
	if guarded && uint64(aK+184) >= m.MaxMem || !guarded && uint64(aK+184)|(m.MemSize.Load()-uint64(aK+184+8)) >= 1<<48 {
		panic(oob{})
	}
	iE = *(*int64)(unsafe.Add(a, uint64(aK+184)))
	if iE != 0 {
		aK = iE
		goto cJ
	}
	ae = aL
W:
	if guarded && uint64(ae+304) >= m.MaxMem || !guarded && uint64(ae+304)|(m.MemSize.Load()-uint64(ae+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ae+304))) = eM
	if guarded && uint64(ae+160) >= m.MaxMem || !guarded && uint64(ae+160)|(m.MemSize.Load()-uint64(ae+160+8)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(ae+160)))
	*(*int64)(unsafe.Add(a, uint64(ae+296))) = n7
	aM = ae
cK:
	if guarded && uint64(aM+312) >= m.MaxMem || !guarded && uint64(aM+312)|(m.MemSize.Load()-uint64(aM+312+8)) >= 1<<48 {
		panic(oob{})
	}
	iF = *(*int64)(unsafe.Add(a, uint64(aM+312)))
	if iF == 0 {
		goto V
	}
	if guarded && uint64(aM+296) >= m.MaxMem || !guarded && uint64(aM+296)|(m.MemSize.Load()-uint64(aM+296+8)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int64)(unsafe.Add(a, uint64(aM+296)))
	dO = aM
	bf = iF
	iG = n8
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bf+288) >= m.MaxMem || !guarded && uint64(bf+288)|(m.MemSize.Load()-uint64(bf+288+8)) >= 1<<48 {
		panic(oob{})
	}
	n9 = *(*int64)(unsafe.Add(a, uint64(bf+288)))
	if guarded && uint64(dO+160) >= m.MaxMem || !guarded && uint64(dO+160)|(m.MemSize.Load()-uint64(dO+160+8)) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int64)(unsafe.Add(a, uint64(dO+160)))
	if guarded && uint64(bf+200) >= m.MaxMem || !guarded && uint64(bf+200)|(m.MemSize.Load()-uint64(bf+200+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(a, uint64(bf+200)))
	if guarded && uint64(af+304) >= m.MaxMem || !guarded && uint64(af+304)|(m.MemSize.Load()-uint64(af+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af+304))) = eM
	iH = base.I64_div_u_s(iG*n9, oa+1)
	if guarded && uint64(af+296) >= m.MaxMem || !guarded && uint64(af+296)|(m.MemSize.Load()-uint64(af+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af+296))) = iH
	if !guarded && uint64(af+312)|(m.MemSize.Load()-uint64(af+312+8)) >= 1<<48 {
		panic(oob{})
	}
	iI = *(*int64)(unsafe.Add(a, uint64(af+312)))
	if iI != 0 {
		dO = af
		bf = iI
		iG = iH
		goto cL
	}
V:
	if guarded && uint64(o+296) >= m.MaxMem || !guarded && uint64(o+296)|(m.MemSize.Load()-uint64(o+296+8)) >= 1<<48 {
		panic(oob{})
	}
	ob = *(*int64)(unsafe.Add(a, uint64(o+296)))
	if !guarded && uint64(l0+416)|(m.MemSize.Load()-uint64(l0+416+8)) >= 1<<48 {
		panic(oob{})
	}
	oc = *(*int64)(unsafe.Add(a, uint64(l0+416)))
	if guarded && uint64(o+160) >= m.MaxMem || !guarded && uint64(o+160)|(m.MemSize.Load()-uint64(o+160+8)) >= 1<<48 {
		panic(oob{})
	}
	od = *(*int64)(unsafe.Add(a, uint64(o+160)))
	iJ = base.I64_div_u_s(ob*oc, od+1)
	iK = iJ + iC
	qF = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	l6 = qF & 1
	if l6 != 0 {
		goto cM
	}
	iL = iK
cN:
	if guarded && uint64(base.I64_extend_i32_s(l1)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<3+11969776)))
	if guarded && uint64(bW+118920) >= m.MaxMem || !guarded && uint64(bW+118920)|(m.MemSize.Load()-uint64(bW+118920+8)) >= 1<<48 {
		panic(oob{})
	}
	oe = *(*int64)(unsafe.Add(a, uint64(bW+118920)))
	if !guarded && uint64(bW+119200)|(m.MemSize.Load()-uint64(bW+119200+8)) >= 1<<48 {
		panic(oob{})
	}
	of = *(*int64)(unsafe.Add(a, uint64(bW+119200)))
	iM = of - iJ
	qG = *(*int32)(unsafe.Add(a, _consts[11]))
	if l6 != 0 {
		goto cO
	}
	iN = iM
cP:
	eN = *(*int64)(unsafe.Add(a, uint64(bV)))
	if guarded && uint64(eN+118920) >= m.MaxMem || !guarded && uint64(eN+118920)|(m.MemSize.Load()-uint64(eN+118920+8)) >= 1<<48 {
		panic(oob{})
	}
	og = *(*int64)(unsafe.Add(a, uint64(eN+118920)))
	if iL*oe < base.I64_extend_i32_u(fK)+iN*og {
		goto cQ
	}
	l8 = qG
cR:
	ek = l8
A:
	if ek == l {
		goto cS
	}
	l9 = l1
cT:
	d = l9
	goto s
U:
	if gU&fN != 0 {
		goto cU
	}
	iO = f2
cV:
	f4 = iO
	goto aZ
cC:
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	qq = *(*int32)(unsafe.Add(a, _consts[11]))
	a5 = qq
	goto g
t:
	if fK != 0 {
		goto cW
	}
cX:
	if guarded && uint64(base.I64_extend_i32_s(l1)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ab = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<3+11969776)))
	if guarded && uint64(ab+118928) >= m.MaxMem || !guarded && uint64(ab+118928)|(m.MemSize.Load()-uint64(ab+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	nS = *(*int64)(unsafe.Add(a, uint64(ab+118928)))
	if !guarded && uint64(ab+118936)|(m.MemSize.Load()-uint64(ab+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	nT = *(*int64)(unsafe.Add(a, uint64(ab+118936)))
	if nS != nT {
		goto cY
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	l4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if guarded && uint64(ab+118912) >= m.MaxMem || !guarded && uint64(ab+118912)|(m.MemSize.Load()-uint64(ab+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int32)(unsafe.Add(a, uint64(ab+118912)))
	if qB != 0 {
		a5 = l4
		goto g
	}
	qC = *(*int32)(unsafe.Add(a, uint64(ab+118916)))
	if qC != 0 {
		goto cZ
	}
	l5 = l1
c0:
	a5 = l5
	goto g
cD:
	bl = 3
	bm = 11969776
	if guarded && uint64(base.I64_extend_i32_s(l)<<(uint(bl)%64)+bm) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l)<<(uint(bl)%64)+bm)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l)<<(uint(bl)%64)+bm+8)) >= 1<<48 {
		panic(oob{})
	}
	eI = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l)<<(uint(bl)%64)+bm)))
	bn = 91584
	if guarded && uint64(eI+bn) >= m.MaxMem || !guarded && uint64(eI+bn)|(m.MemSize.Load()-uint64(eI+bn+4)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int32)(unsafe.Add(a, uint64(eI+bn)))
	if guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bl)%64)+bm) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bl)%64)+bm)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<(uint(bl)%64)+bm+8)) >= 1<<48 {
		panic(oob{})
	}
	eJ = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<(uint(bl)%64)+bm)))
	if guarded && uint64(eJ+bn) >= m.MaxMem || !guarded && uint64(eJ+bn)|(m.MemSize.Load()-uint64(eJ+bn+4)) >= 1<<48 {
		panic(oob{})
	}
	qu = *(*int32)(unsafe.Add(a, uint64(eJ+bn)))
	lZ = base.B2i32(qt == qu)
	goto cE
cF:
	l3 = l
	goto cG
cW:
	aG = *(*int64)(unsafe.Add(a, uint64(bV)))
	if guarded && uint64(aG+118912) >= m.MaxMem || !guarded && uint64(aG+118912)|(m.MemSize.Load()-uint64(aG+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	qx = *(*int32)(unsafe.Add(a, uint64(aG+118912)))
	if !guarded && uint64(aG+119060)|(m.MemSize.Load()-uint64(aG+119060+4)) >= 1<<48 {
		panic(oob{})
	}
	qy = *(*int32)(unsafe.Add(a, uint64(aG+119060)))
	if !guarded && uint64(aG+119064)|(m.MemSize.Load()-uint64(aG+119064+4)) >= 1<<48 {
		panic(oob{})
	}
	qz = *(*int32)(unsafe.Add(a, uint64(aG+119064)))
	if qx-qy+qz == 1 {
		a5 = l
		goto g
	}
	goto cX
cY:
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	qA = *(*int32)(unsafe.Add(a, _consts[11]))
	a5 = qA
	goto g
cZ:
	l5 = l4
	goto c0
cH:
	if !guarded && uint64(g+320)|(m.MemSize.Load()-uint64(g+320+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(g+320)))
	if guarded && uint64(n+352) >= m.MaxMem || !guarded && uint64(n+352)|(m.MemSize.Load()-uint64(n+352+8)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int64)(unsafe.Add(a, uint64(n+352)))
	eL = *(*int64)(unsafe.Add(a, _consts[3]))
	if guarded && uint64(n+304) >= m.MaxMem || !guarded && uint64(n+304)|(m.MemSize.Load()-uint64(n+304+8)) >= 1<<48 {
		panic(oob{})
	}
	nV = *(*int64)(unsafe.Add(a, uint64(n+304)))
	if eL == nV {
		goto X
	}
	*(*int64)(unsafe.Add(a, uint64(n+312))) = 0
	if nU == 11818176 {
		ac = n
		goto Y
	}
	iv = n + 512
	if iv == 0 {
		ac = n
		goto Y
	}
	aH = iv
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aH+192) >= m.MaxMem || !guarded && uint64(aH+192)|(m.MemSize.Load()-uint64(aH+192+8)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int64)(unsafe.Add(a, uint64(aH+192)))
	if guarded && uint64(aI+312) >= m.MaxMem || !guarded && uint64(aI+312)|(m.MemSize.Load()-uint64(aI+312+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI+312))) = aH
	if guarded && uint64(aI+304) >= m.MaxMem || !guarded && uint64(aI+304)|(m.MemSize.Load()-uint64(aI+304+8)) >= 1<<48 {
		panic(oob{})
	}
	nW = *(*int64)(unsafe.Add(a, uint64(aI+304)))
	if nW == eL {
		aJ = aI
		goto c2
	}
	if guarded && uint64(aH+184) >= m.MaxMem || !guarded && uint64(aH+184)|(m.MemSize.Load()-uint64(aH+184+8)) >= 1<<48 {
		panic(oob{})
	}
	iw = *(*int64)(unsafe.Add(a, uint64(aH+184)))
	if iw != 0 {
		aH = iw
		goto c1
	}
	ac = aI
Y:
	if guarded && uint64(ac+304) >= m.MaxMem || !guarded && uint64(ac+304)|(m.MemSize.Load()-uint64(ac+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ac+304))) = eL
	if guarded && uint64(ac+160) >= m.MaxMem || !guarded && uint64(ac+160)|(m.MemSize.Load()-uint64(ac+160+8)) >= 1<<48 {
		panic(oob{})
	}
	nX = *(*int64)(unsafe.Add(a, uint64(ac+160)))
	*(*int64)(unsafe.Add(a, uint64(ac+296))) = nX
	aJ = ac
c2:
	if guarded && uint64(aJ+312) >= m.MaxMem || !guarded && uint64(aJ+312)|(m.MemSize.Load()-uint64(aJ+312+8)) >= 1<<48 {
		panic(oob{})
	}
	ix = *(*int64)(unsafe.Add(a, uint64(aJ+312)))
	if ix == 0 {
		goto X
	}
	if guarded && uint64(aJ+296) >= m.MaxMem || !guarded && uint64(aJ+296)|(m.MemSize.Load()-uint64(aJ+296+8)) >= 1<<48 {
		panic(oob{})
	}
	nY = *(*int64)(unsafe.Add(a, uint64(aJ+296)))
	dN = aJ
	be = ix
	iy = nY
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(be+288) >= m.MaxMem || !guarded && uint64(be+288)|(m.MemSize.Load()-uint64(be+288+8)) >= 1<<48 {
		panic(oob{})
	}
	nZ = *(*int64)(unsafe.Add(a, uint64(be+288)))
	if guarded && uint64(dN+160) >= m.MaxMem || !guarded && uint64(dN+160)|(m.MemSize.Load()-uint64(dN+160+8)) >= 1<<48 {
		panic(oob{})
	}
	n0 = *(*int64)(unsafe.Add(a, uint64(dN+160)))
	if guarded && uint64(be+200) >= m.MaxMem || !guarded && uint64(be+200)|(m.MemSize.Load()-uint64(be+200+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(be+200)))
	if guarded && uint64(ad+304) >= m.MaxMem || !guarded && uint64(ad+304)|(m.MemSize.Load()-uint64(ad+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+304))) = eL
	iz = base.I64_div_u_s(iy*nZ, n0+1)
	if guarded && uint64(ad+296) >= m.MaxMem || !guarded && uint64(ad+296)|(m.MemSize.Load()-uint64(ad+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad+296))) = iz
	if !guarded && uint64(ad+312)|(m.MemSize.Load()-uint64(ad+312+8)) >= 1<<48 {
		panic(oob{})
	}
	iA = *(*int64)(unsafe.Add(a, uint64(ad+312)))
	if iA != 0 {
		dN = ad
		be = iA
		iy = iz
		goto c3
	}
X:
	if guarded && uint64(n+296) >= m.MaxMem || !guarded && uint64(n+296)|(m.MemSize.Load()-uint64(n+296+8)) >= 1<<48 {
		panic(oob{})
	}
	n1 = *(*int64)(unsafe.Add(a, uint64(n+296)))
	if !guarded && uint64(g+416)|(m.MemSize.Load()-uint64(g+416+8)) >= 1<<48 {
		panic(oob{})
	}
	n2 = *(*int64)(unsafe.Add(a, uint64(g+416)))
	if guarded && uint64(n+160) >= m.MaxMem || !guarded && uint64(n+160)|(m.MemSize.Load()-uint64(n+160+8)) >= 1<<48 {
		panic(oob{})
	}
	n3 = *(*int64)(unsafe.Add(a, uint64(n+160)))
	iB = base.I64_div_u_s(n1*n2, n3+1)
	if uint64(f3) < uint64(iB) {
		ek = l
		goto A
	}
	iC = f3 - iB
	goto cI
cM:
	iL = iK * 100
	goto cN
cO:
	if guarded && uint64(u+44) >= m.MaxMem || !guarded && uint64(u+44)|(m.MemSize.Load()-uint64(u+44+4)) >= 1<<48 {
		panic(oob{})
	}
	qH = *(*int32)(unsafe.Add(a, uint64(u+44)))
	l7 = 100
	iN = iM * base.I64_extend_i32_u(int32(uint32(qH-l7)>>1)+l7)
	goto cP
cQ:
	l8 = l
	goto cR
cS:
	l9 = ek
	goto cT
cU:
	iO = u
	goto cV
a0:
	if guarded && uint64(l0+320) >= m.MaxMem || !guarded && uint64(l0+320)|(m.MemSize.Load()-uint64(l0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	eP = *(*int64)(unsafe.Add(a, uint64(l0+320)))
	bo = 128
	if guarded && uint64(eP+bo) >= m.MaxMem || !guarded && uint64(eP+bo)|(m.MemSize.Load()-uint64(eP+bo+8)) >= 1<<48 {
		panic(oob{})
	}
	iQ = *(*int64)(unsafe.Add(a, uint64(eP+bo)))
	iR = 0
	iS = l0 + 384
	iT = *(*int64)(unsafe.Add(a, uint64(iS)))
	f6 = iQ - iT
	if f6 < iR {
		goto c4
	}
	iU = int64(uint64(f6) >> 10)
	if iU != 0 {
		goto c5
	}
B:
	goto a1
c4:
	*(*int64)(unsafe.Add(a, uint64(iS))) = iQ
	goto B
c5:
	*(*int64)(unsafe.Add(a, uint64(l0+384))) = f6&9223372036854774784 + iT
	iV = l0 + 412
	ok = int64(*(*uint32)(unsafe.Add(a, uint64(iV))))
	as = iU + ok
	bY = int64(uint64(as) >> 10)
	if bY != 0 {
		goto c6
	}
	*(*uint32)(unsafe.Add(a, uint64(iV))) = uint32(as)
	goto B
Z:
	*(*int32)(unsafe.Add(a, uint64(l0+408))) = gV
	ma = base.I32_wrap_i64(as) & 1023
	*(*int32)(unsafe.Add(a, uint64(l0+412))) = ma
	mb = ma + 46718
	qJ = base.I32_div_u_s(gV, mb)
	*(*int64)(unsafe.Add(a, uint64(l0+432))) = base.I64_extend_i32_u(qJ)
	ja = base.I64_extend_i32_u(mb)
	om = base.I64_div_u_s(i9, ja)
	*(*int64)(unsafe.Add(a, uint64(l0+424))) = om
	jb = 2
	if guarded && uint64(l0+bo) >= m.MaxMem || !guarded && uint64(l0+bo)|(m.MemSize.Load()-uint64(l0+bo+8)) >= 1<<48 {
		panic(oob{})
	}
	jc = *(*int64)(unsafe.Add(a, uint64(l0+bo)))
	jd = int64(uint64(jc) >> 10)
	if uint64(jd) <= uint64(jb) {
		goto c7
	}
	je = jd
c8:
	if jc == 0 {
		goto c9
	}
	jf = je
da:
	on = base.I64_div_u_s(jf*i8, ja)
	*(*int64)(unsafe.Add(a, uint64(l0+416))) = on
	goto B
db:
	f9 = 0
	*(*int64)(unsafe.Add(a, uint64(l0+400))) = f9
	*(*int64)(unsafe.Add(a, uint64(iW))) = f9
	i8 = f9
	i9 = iR
	gV = 0
	goto Z
c6:
	iW = l0 + 392
	if 2065407 < uint64(as) {
		goto db
	}
	iX = *(*int64)(unsafe.Add(a, uint64(iW)))
	qI = base.B2i32(uint64(as) < 32768)
	if uint64(as) < 32768 {
		goto dc
	}
	f7 = int64(uint64(iX) >> (uint(int64(uint64(as)>>15)) % 64))
	dP = bY & 31
dd:
	if guarded && uint64(dP<<2+157424) >= m.MaxMem || !guarded && uint64(dP<<2+157424)|(m.MemSize.Load()-uint64(dP<<2+157424+4)) >= 1<<48 {
		panic(oob{})
	}
	iY = int64(*(*uint32)(unsafe.Add(a, uint64(dP<<2+157424))))
	iZ = 32
	i0 = int64(uint64(iY*(f7&4294967295))>>(uint(iZ)%64)) + int64(uint64(f7)>>(uint(iZ)%64))*iY
	*(*int64)(unsafe.Add(a, uint64(l0+392))) = i0
	i1 = l0 + 400
	i2 = *(*int64)(unsafe.Add(a, uint64(i1)))
	if uint64(as) < 32768 {
		goto de
	}
	f8 = int64(uint64(i2) >> (uint(int64(uint64(as)>>15)) % 64))
	dQ = bY & 31
df:
	if guarded && uint64(dQ<<2+157424) >= m.MaxMem || !guarded && uint64(dQ<<2+157424)|(m.MemSize.Load()-uint64(dQ<<2+157424+4)) >= 1<<48 {
		panic(oob{})
	}
	i3 = int64(*(*uint32)(unsafe.Add(a, uint64(dQ<<2+157424))))
	i4 = 32
	i5 = int64(uint64(i3*(f8&4294967295))>>(uint(i4)%64)) + int64(uint64(f8)>>(uint(i4)%64))*i3
	*(*int64)(unsafe.Add(a, uint64(i1))) = i5
	i6 = int64(*(*uint32)(unsafe.Add(a, uint64(l0+408))))
	if 32767 < uint64(as) {
		goto dg
	}
	i7 = i6
	dR = bY
dh:
	if guarded && uint64(dR<<2+157424) >= m.MaxMem || !guarded && uint64(dR<<2+157424)|(m.MemSize.Load()-uint64(dR<<2+157424+4)) >= 1<<48 {
		panic(oob{})
	}
	ol = int64(*(*uint32)(unsafe.Add(a, uint64(dR<<2+157424))))
	i8 = i0
	i9 = i5
	gV = base.I32_wrap_i64(int64(uint64(ol*i7) >> 32))
	goto Z
dc:
	f7 = iX
	dP = bY
	goto dd
de:
	f8 = i2
	dQ = bY
	goto df
dg:
	i7 = int64(uint64(i6) >> (uint(int64(uint64(as)>>15)) % 64))
	dR = bY & 31
	goto dh
c7:
	je = jb
	goto c8
c9:
	jf = 0
	goto da
b:
	if guarded && uint64(V+8) >= m.MaxMem || !guarded && uint64(V+8)|(m.MemSize.Load()-uint64(V+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pc = *(*int64)(unsafe.Add(a, uint64(V+8)))
	g8 = a8
	jU = aT
	gn = pc
	gp = aU
	gq = aV
	jV = aW
	jW = aX
	jX = aY
	jY = aZ
	jZ = a0
	j0 = a1
	j1 = a2
	j2 = a3
	j3 = a4
	mx = a9
	my = ba
	goto ce
a4:
	c = e
	goto a5
a6:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+80)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = 1
	goto a7
di:
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(E)))
	if guarded && uint64(s+352) >= m.MaxMem || !guarded && uint64(s+352)|(m.MemSize.Load()-uint64(s+352+8)) >= 1<<48 {
		panic(oob{})
	}
	ou = *(*int64)(unsafe.Add(a, uint64(s+352)))
	if guarded && uint64(k+119200) >= m.MaxMem || !guarded && uint64(k+119200)|(m.MemSize.Load()-uint64(k+119200+8)) >= 1<<48 {
		panic(oob{})
	}
	ov = *(*int64)(unsafe.Add(a, uint64(k+119200)))
	md = base.I32_wrap_i64(ov)
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	eR = *(*int64)(unsafe.Add(a, _consts[3]))
	if guarded && uint64(s+304) >= m.MaxMem || !guarded && uint64(s+304)|(m.MemSize.Load()-uint64(s+304+8)) >= 1<<48 {
		panic(oob{})
	}
	ow = *(*int64)(unsafe.Add(a, uint64(s+304)))
	if eR == ow {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint64(s+312))) = 0
	if ou == 11818176 {
		ag = s
		goto ab
	}
	jl = s + 512
	if jl == 0 {
		ag = s
		goto ab
	}
	aP = jl
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aP+192) >= m.MaxMem || !guarded && uint64(aP+192)|(m.MemSize.Load()-uint64(aP+192+8)) >= 1<<48 {
		panic(oob{})
	}
	aQ = *(*int64)(unsafe.Add(a, uint64(aP+192)))
	if guarded && uint64(aQ+312) >= m.MaxMem || !guarded && uint64(aQ+312)|(m.MemSize.Load()-uint64(aQ+312+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ+312))) = aP
	if guarded && uint64(aQ+304) >= m.MaxMem || !guarded && uint64(aQ+304)|(m.MemSize.Load()-uint64(aQ+304+8)) >= 1<<48 {
		panic(oob{})
	}
	ox = *(*int64)(unsafe.Add(a, uint64(aQ+304)))
	if ox == eR {
		aR = aQ
		goto dk
	}
	if guarded && uint64(aP+184) >= m.MaxMem || !guarded && uint64(aP+184)|(m.MemSize.Load()-uint64(aP+184+8)) >= 1<<48 {
		panic(oob{})
	}
	jm = *(*int64)(unsafe.Add(a, uint64(aP+184)))
	if jm != 0 {
		aP = jm
		goto dj
	}
	ag = aQ
ab:
	if guarded && uint64(ag+304) >= m.MaxMem || !guarded && uint64(ag+304)|(m.MemSize.Load()-uint64(ag+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag+304))) = eR
	if guarded && uint64(ag+160) >= m.MaxMem || !guarded && uint64(ag+160)|(m.MemSize.Load()-uint64(ag+160+8)) >= 1<<48 {
		panic(oob{})
	}
	oy = *(*int64)(unsafe.Add(a, uint64(ag+160)))
	*(*int64)(unsafe.Add(a, uint64(ag+296))) = oy
	aR = ag
dk:
	if guarded && uint64(aR+312) >= m.MaxMem || !guarded && uint64(aR+312)|(m.MemSize.Load()-uint64(aR+312+8)) >= 1<<48 {
		panic(oob{})
	}
	jn = *(*int64)(unsafe.Add(a, uint64(aR+312)))
	if jn == 0 {
		goto aa
	}
	if guarded && uint64(aR+296) >= m.MaxMem || !guarded && uint64(aR+296)|(m.MemSize.Load()-uint64(aR+296+8)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(aR+296)))
	dV = aR
	bh = jn
	jo = oz
dl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bh+288) >= m.MaxMem || !guarded && uint64(bh+288)|(m.MemSize.Load()-uint64(bh+288+8)) >= 1<<48 {
		panic(oob{})
	}
	oA = *(*int64)(unsafe.Add(a, uint64(bh+288)))
	if guarded && uint64(dV+160) >= m.MaxMem || !guarded && uint64(dV+160)|(m.MemSize.Load()-uint64(dV+160+8)) >= 1<<48 {
		panic(oob{})
	}
	oB = *(*int64)(unsafe.Add(a, uint64(dV+160)))
	if guarded && uint64(bh+200) >= m.MaxMem || !guarded && uint64(bh+200)|(m.MemSize.Load()-uint64(bh+200+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(bh+200)))
	if guarded && uint64(ah+304) >= m.MaxMem || !guarded && uint64(ah+304)|(m.MemSize.Load()-uint64(ah+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah+304))) = eR
	jp = base.I64_div_u_s(oA*jo, oB+1)
	if guarded && uint64(ah+296) >= m.MaxMem || !guarded && uint64(ah+296)|(m.MemSize.Load()-uint64(ah+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah+296))) = jp
	if !guarded && uint64(ah+312)|(m.MemSize.Load()-uint64(ah+312+8)) >= 1<<48 {
		panic(oob{})
	}
	jq = *(*int64)(unsafe.Add(a, uint64(ah+312)))
	if jq != 0 {
		dV = ah
		bh = jq
		jo = jp
		goto dl
	}
aa:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	oC = *(*int64)(unsafe.Add(a, uint64(c)+8))
	if guarded && uint64(s+296) >= m.MaxMem || !guarded && uint64(s+296)|(m.MemSize.Load()-uint64(s+296+8)) >= 1<<48 {
		panic(oob{})
	}
	oD = *(*int64)(unsafe.Add(a, uint64(s+296)))
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	oE = *(*int64)(unsafe.Add(a, uint64(F)))
	if guarded && uint64(s+160) >= m.MaxMem || !guarded && uint64(s+160)|(m.MemSize.Load()-uint64(s+160+8)) >= 1<<48 {
		panic(oob{})
	}
	oF = *(*int64)(unsafe.Add(a, uint64(s+160)))
	oG = base.I64_div_u_s(oD*oE, oF+1)
	me = md - base.I32_wrap_i64(oG)
	if uint32(me) <= uint32(md) {
		goto dm
	}
	mf = 0
dn:
	jr = oC
	js = base.I64_extend_i32_u(mf)
	goto bn
a9:
	cl = int64(uint64(ck) >> 8)
	goto ba
bb:
	cm = int64(uint64(cl) >> 4)
	goto bc
bd:
	jj = int64(uint64(cm) >> 2)
	goto be
bf:
	gX = 8
	goto bg
bh:
	gY = gX | 4
	goto bi
bj:
	mc = gY | 2
	goto bk
bl:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	os = *(*int64)(unsafe.Add(a, uint64(h)))
	if os != 0 {
		goto di
	}
	goto bm
dm:
	mf = me
	goto dn
w:
	if guarded && uint64(au+119216) >= m.MaxMem || !guarded && uint64(au+119216)|(m.MemSize.Load()-uint64(au+119216+8)) >= 1<<48 {
		panic(oob{})
	}
	jx = *(*int64)(unsafe.Add(a, uint64(au+119216)))
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	qV = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if qV&2 == 0 {
		A = au
		eV = jx
		goto M
	}
	if !guarded && uint64(au+119224)|(m.MemSize.Load()-uint64(au+119224+4)) >= 1<<48 {
		panic(oob{})
	}
	oN = int64(*(*uint32)(unsafe.Add(a, uint64(au+119224))))
	eT = jx
	gf = au
	eU = oN
	goto N
bo:
	oI = *(*int64)(unsafe.Add(a, uint64(cn)))
	au = oI
	goto w
bp:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	oK = *(*int64)(unsafe.Add(a, uint64(p)))
	jt = gd - oK
	if uint64(jt) <= uint64(gd) {
		goto do
	}
	ju = 0
dp:
	eS = ju
	goto bq
do:
	ju = jt
	goto dp
br:
	jw = jv
	goto bs
bt:
	jy = eT
	goto bu
bv:
	jz = 1024
	goto bw
dq:
	if guarded && uint64(k+119208) >= m.MaxMem || !guarded && uint64(k+119208)|(m.MemSize.Load()-uint64(k+119208+8)) >= 1<<48 {
		panic(oob{})
	}
	oQ = *(*int64)(unsafe.Add(a, uint64(k+119208)))
	mg = base.I32_wrap_i64(oQ)
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+4)) >= 1<<48 {
		panic(oob{})
	}
	qY = *(*int32)(unsafe.Add(a, uint64(G)))
	mh = mg - qY
	if uint32(mh) <= uint32(mg) {
		goto dr
	}
	mi = 0
ds:
	jA = base.I64_extend_i32_u(mi)
	goto bz
bx:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	oO = *(*int64)(unsafe.Add(a, uint64(h)))
	if oO != 0 {
		goto dq
	}
	goto by
dr:
	mi = mh
	goto ds
bA:
	if !guarded && uint64(A+118936)|(m.MemSize.Load()-uint64(A+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	oT = *(*int64)(unsafe.Add(a, uint64(A+118936)))
	if jB != oT {
		goto x
	}
	goto bB
bC:
	jE = jC
	goto bD
bE:
	eY = *(*int64)(unsafe.Add(a, uint64(x)))
	if guarded && uint64(eY) >= m.MaxMem || !guarded && uint64(eY)|(m.MemSize.Load()-uint64(eY+8)) >= 1<<48 {
		panic(oob{})
	}
	oW = *(*int64)(unsafe.Add(a, uint64(eY)))
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	oX = *(*int64)(unsafe.Add(a, uint64(at)))
	jG = oW & (oX & (int64(-2) << (uint(jk) % 64))) & 65534
	if jG != 0 {
		ck = jG
		ji = gc
		goto a8
	}
	goto bF
u:
	oY = base.I64_div_u_s(gc<<10, co)
	*(*int64)(unsafe.Add(a, uint64(c))) = oY
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = fO
	goto j
bG:
	mm = 7
	jH = base.I64_extend_i32_u(ml)
	if uint64(co*100) < uint64(gg*jH) {
		fO = mm
		goto u
	}
	if uint64(co*jH) < uint64(gh*100) {
		fO = mm
		goto u
	}
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 6
	goto j
bJ:
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 5
	goto j
bK:
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 4
	goto j
bL:
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 3
	goto j
bM:
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = 2
	goto j
bN:
	mn = 1
	jI = base.I64_extend_i32_u(ml)
	if uint64(co*jI) < uint64(gh*100) {
		fO = mn
		goto u
	}
	if uint64(co*100) <= uint64(jI*gg) {
		fO = mn
		goto u
	}
	goto bO
bP:
	j = Y
	P = X
	aj = aN
	bi = aO
	aC = aA
	a7 = aB
	goto d
bQ:
	mo = *(*int32)(unsafe.Add(a, uint64(e)+48))
	if uint32(mo) < uint32(aB) {
		j = Y
		P = bg
		aj = aN
		bi = aO
		aC = aA
		a7 = aB
		goto d
	}
	if mo != aB {
		goto m
	}
	o2 = *(*int64)(unsafe.Add(a, uint64(e)+24))
	if uint64(aO) <= uint64(o2) {
		j = Y
		P = bg
		aj = aN
		bi = aO
		aC = aA
		a7 = aB
		goto d
	}
	goto m
bS:
	av = 24
	if guarded && uint64(Y+av) >= m.MaxMem || !guarded && uint64(Y+av)|(m.MemSize.Load()-uint64(Y+av+8)) >= 1<<48 {
		panic(oob{})
	}
	eZ = *(*int64)(unsafe.Add(a, uint64(Y+av)))
	if guarded && uint64(eZ+av) >= m.MaxMem || !guarded && uint64(eZ+av)|(m.MemSize.Load()-uint64(eZ+av+8)) >= 1<<48 {
		panic(oob{})
	}
	o0 = *(*int64)(unsafe.Add(a, uint64(eZ+av)))
	if !guarded && uint64(aS+av)|(m.MemSize.Load()-uint64(aS+av+8)) >= 1<<48 {
		panic(oob{})
	}
	o1 = *(*int64)(unsafe.Add(a, uint64(aS+av)))
	if uint64(o0) < uint64(o1) {
		goto m
	}
	j = Y
	P = bg
	aj = aN
	bi = aO
	aC = aA
	a7 = aB
	goto d
bR:
	oZ = *(*int64)(unsafe.Add(a, uint64(e)))
	if uint64(oZ) < uint64(aN) {
		goto m
	}
	j = Y
	P = bg
	aj = aN
	bi = aO
	aC = aA
	a7 = aB
	goto d
bV:
	H = 24
	if guarded && uint64(P+H) >= m.MaxMem || !guarded && uint64(P+H)|(m.MemSize.Load()-uint64(P+H+8)) >= 1<<48 {
		panic(oob{})
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(P+H)))
	if guarded && uint64(e0+H) >= m.MaxMem || !guarded && uint64(e0+H)|(m.MemSize.Load()-uint64(e0+H+8)) >= 1<<48 {
		panic(oob{})
	}
	o6 = *(*int64)(unsafe.Add(a, uint64(e0+H)))
	if guarded && uint64(j+H) >= m.MaxMem || !guarded && uint64(j+H)|(m.MemSize.Load()-uint64(j+H+8)) >= 1<<48 {
		panic(oob{})
	}
	e1 = *(*int64)(unsafe.Add(a, uint64(j+H)))
	if guarded && uint64(e1+H) >= m.MaxMem || !guarded && uint64(e1+H)|(m.MemSize.Load()-uint64(e1+H+8)) >= 1<<48 {
		panic(oob{})
	}
	o7 = *(*int64)(unsafe.Add(a, uint64(e1+H)))
	if uint64(o7) <= uint64(o6) {
		a8 = a6
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	}
	goto n
bT:
	rd = *(*int32)(unsafe.Add(a, uint64(e)+136))
	if uint32(rd) < uint32(a7) {
		goto n
	}
	a8 = a6
	aT = z
	aU = e
	aV = W
	aW = h
	aX = x
	aY = p
	aZ = q
	a0 = r
	a1 = D
	a2 = E
	a3 = F
	a4 = G
	a9 = N
	ba = U
	goto b
bU:
	rc = int32(*(*uint8)(unsafe.Add(a, uint64(V+61))))
	mp = 0
	gi = *(*int64)(unsafe.Add(a, uint64(e)+88))
	mq = *(*int32)(unsafe.Add(a, uint64(V+44)))
	jK = base.I64_div_u_s(base.I64_extend_i32_u(mq-100)<<10, int64(100))
	if base.B2i32(rc&32 == mp)|base.B2i32(uint64(jK+aj) < uint64(gi)) == mp {
		a8 = a6
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	}
	if uint64(gi+jK) <= uint64(aj) {
		a8 = a6
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	}
	if uint64(gi*100) <= uint64(aj*base.I64_extend_i32_u(mq)) {
		a8 = a6
		aT = z
		aU = e
		aV = W
		aW = h
		aX = x
		aY = p
		aZ = q
		a0 = r
		a1 = D
		a2 = E
		a3 = F
		a4 = G
		a9 = N
		ba = U
		goto b
	}
	goto n
bW:
	if !guarded && uint64(j+40)|(m.MemSize.Load()-uint64(j+40+2)) >= 1<<48 {
		panic(oob{})
	}
	o8 = int64(*(*uint16)(unsafe.Add(a, uint64(j+40))))
	e2 = *(*int64)(unsafe.Add(a, uint64(x)))
	if guarded && uint64(e2) >= m.MaxMem || !guarded && uint64(e2)|(m.MemSize.Load()-uint64(e2+2)) >= 1<<48 {
		panic(oob{})
	}
	o9 = int64(*(*uint16)(unsafe.Add(a, uint64(e2))))
	jL = 0
	jM = jL
	b0 = jL
	b1 = -1
	en = N
	eo = -1
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = o8 & o9 & (int64(-1) << (uint(jM) % 64))
	if cp != 0 {
		goto du
	}
	mu = en
	g5 = eo
dv:
	if g5 == -1 {
		goto dw
	}
	mv = g5
dx:
	aD = mv
	goto z
du:
	rf = base.B2i32(cp&255 == 0)
	if cp&255 == 0 {
		goto dy
	}
	cq = cp
dz:
	rg = base.B2i32(cq&15 == 0)
	if cq&15 == 0 {
		goto dA
	}
	cr = cq
dB:
	rh = base.B2i32(cr&3 == 0)
	if cr&3 == 0 {
		goto dC
	}
	jN = cr
dD:
	if cp&255 == 0 {
		goto dE
	}
	g2 = 0
dF:
	if cq&15 == 0 {
		goto dG
	}
	g3 = g2
dH:
	if cr&3 == 0 {
		goto dI
	}
	mr = g3
dJ:
	ep = base.I32_wrap_i64(jN)&1 | mr ^ 1
	dW = base.I64_extend_i32_u(ep)
	if guarded && uint64(dW<<3+11969776) >= m.MaxMem || !guarded && uint64(dW<<3+11969776)|(m.MemSize.Load()-uint64(dW<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(dW<<3+11969776)))
	if guarded && uint64(t+118912) >= m.MaxMem || !guarded && uint64(t+118912)|(m.MemSize.Load()-uint64(t+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	g4 = *(*int32)(unsafe.Add(a, uint64(t+118912)))
	if g4 == 0 {
		goto ac
	}
	if !guarded && uint64(t+119068)|(m.MemSize.Load()-uint64(t+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	ri = *(*int32)(unsafe.Add(a, uint64(t+119068)))
	if g4 != ri {
		goto ac
	}
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+4)) >= 1<<48 {
		panic(oob{})
	}
	rj = *(*int32)(unsafe.Add(a, uint64(D)))
	if rj != 5 {
		aD = ep
		goto z
	}
C:
	if eo != -1 {
		gj = b0
		gk = b1
		fQ = en
		fR = eo
		goto ad
	}
	if !guarded && uint64(t+119200)|(m.MemSize.Load()-uint64(t+119200+8)) >= 1<<48 {
		panic(oob{})
	}
	e4 = *(*int64)(unsafe.Add(a, uint64(t+119200)))
	rm = base.B2i32(uint64(e4) < uint64(b1))
	if uint64(e4) < uint64(b1) {
		goto dK
	}
	jP = b1
dL:
	if uint64(e4) < uint64(b1) {
		goto dM
	}
	mt = en
dN:
	gj = b0
	gk = jP
	fQ = mt
	fR = -1
ad:
	if uint32(ep) < 15 {
		jM = dW + 1
		b0 = gj
		b1 = gk
		en = fQ
		eo = fR
		goto dt
	}
	mu = fQ
	g5 = fR
	goto dv
ac:
	if g4 != 0 {
		goto C
	}
	if !guarded && uint64(t+118928)|(m.MemSize.Load()-uint64(t+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pa = *(*int64)(unsafe.Add(a, uint64(t+118928)))
	if !guarded && uint64(t+118936)|(m.MemSize.Load()-uint64(t+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pb = *(*int64)(unsafe.Add(a, uint64(t+118936)))
	if pa != pb {
		goto C
	}
	rk = *(*int32)(unsafe.Add(a, uint64(t+118916)))
	if rk != 0 {
		goto C
	}
	if !guarded && uint64(t+122048)|(m.MemSize.Load()-uint64(t+122048+8)) >= 1<<48 {
		panic(oob{})
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(t+122048)))
	rl = base.B2i32(uint64(b0) < uint64(e3))
	if uint64(b0) < uint64(e3) {
		goto dO
	}
	jO = b0
dP:
	if uint64(b0) < uint64(e3) {
		goto dQ
	}
	ms = eo
dR:
	gj = jO
	gk = b1
	fQ = en
	fR = ms
	goto ad
dy:
	cq = int64(uint64(cp) >> 8)
	goto dz
dA:
	cr = int64(uint64(cq) >> 4)
	goto dB
dC:
	jN = int64(uint64(cr) >> 2)
	goto dD
dE:
	g2 = 8
	goto dF
dG:
	g3 = g2 | 4
	goto dH
dI:
	mr = g3 | 2
	goto dJ
dO:
	jO = e3
	goto dP
dQ:
	ms = ep
	goto dR
dK:
	jP = e4
	goto dL
dM:
	mt = ep
	goto dN
dw:
	mv = mu
	goto dx
bX:
	aD = 16
	goto z
bY:
	ct = int64(uint64(cs) >> 8)
	goto bZ
b0:
	cu = int64(uint64(ct) >> 4)
	goto b1
b2:
	jQ = int64(uint64(cu) >> 2)
	goto b3
b4:
	g6 = 8
	goto b5
b6:
	g7 = g6 | 4
	goto b7
b8:
	mw = g7 | 2
	goto b9
ca:
	g9 = aD
	gr = e
	gs = W
	goto L
cc:
	if guarded && uint64(Q+60) >= m.MaxMem || !guarded && uint64(Q+60)|(m.MemSize.Load()-uint64(Q+60+4)) >= 1<<48 {
		panic(oob{})
	}
	rs = *(*int32)(unsafe.Add(a, uint64(Q+60)))
	if rs&U != 0 {
		goto dS
	}
	gm = gl
dT:
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int64)(unsafe.Add(a, uint64(Q)))
	if jS != 0 {
		Q = jS
		gl = gm
		goto cb
	}
	jT = gm
	goto cd
dS:
	gm = Q
	goto dT
ch:
	v = f
	w = d
	goto a
ci:
	if guarded && uint64(l0+320) >= m.MaxMem || !guarded && uint64(l0+320)|(m.MemSize.Load()-uint64(l0+320+8)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(l0+320)))
	bp = 128
	if guarded && uint64(e6+bp) >= m.MaxMem || !guarded && uint64(e6+bp)|(m.MemSize.Load()-uint64(e6+bp+8)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int64)(unsafe.Add(a, uint64(e6+bp)))
	j5 = 0
	e7 = l0 + 384
	if !guarded && uint64(e7)|(m.MemSize.Load()-uint64(e7+8)) >= 1<<48 {
		panic(oob{})
	}
	j6 = *(*int64)(unsafe.Add(a, uint64(e7)))
	gt = j4 - j6
	if gt < j5 {
		goto dU
	}
	j7 = int64(uint64(gt) >> 10)
	if j7 != 0 {
		goto dV
	}
D:
	if !guarded && uint64(l0+432)|(m.MemSize.Load()-uint64(l0+432+8)) >= 1<<48 {
		panic(oob{})
	}
	ks = *(*int64)(unsafe.Add(a, uint64(l0+432)))
	if !guarded && uint64(l0+440)|(m.MemSize.Load()-uint64(l0+440+4)) >= 1<<48 {
		panic(oob{})
	}
	ph = int64(*(*uint32)(unsafe.Add(a, uint64(l0+440))))
	kt = ph & 2147483647
	if uint64(kt) < uint64(ks) {
		goto dW
	}
	ku = kt
dX:
	d0 = ku * 1280
	goto cj
dU:
	*(*int64)(unsafe.Add(a, uint64(e7))) = j4
	goto D
dV:
	*(*int64)(unsafe.Add(a, uint64(l0+384))) = gt&9223372036854774784 + j6
	e8 = l0 + 412
	if !guarded && uint64(e8)|(m.MemSize.Load()-uint64(e8+4)) >= 1<<48 {
		panic(oob{})
	}
	pd = int64(*(*uint32)(unsafe.Add(a, uint64(e8))))
	aw = j7 + pd
	b2 = int64(uint64(aw) >> 10)
	if b2 != 0 {
		goto dY
	}
	*(*uint32)(unsafe.Add(a, uint64(e8))) = uint32(aw)
	goto D
ae:
	*(*int32)(unsafe.Add(a, uint64(l0+408))) = ha
	mz = base.I32_wrap_i64(aw) & 1023
	*(*int32)(unsafe.Add(a, uint64(l0+412))) = mz
	mA = mz + 46718
	rv = base.I32_div_u_s(ha, mA)
	if !guarded && uint64(l0+432)|(m.MemSize.Load()-uint64(l0+432+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+432))) = base.I64_extend_i32_u(rv)
	km = base.I64_extend_i32_u(mA)
	pf = base.I64_div_u_s(kl, km)
	*(*int64)(unsafe.Add(a, uint64(l0+424))) = pf
	kn = 2
	if guarded && uint64(l0+bp) >= m.MaxMem || !guarded && uint64(l0+bp)|(m.MemSize.Load()-uint64(l0+bp+8)) >= 1<<48 {
		panic(oob{})
	}
	ko = *(*int64)(unsafe.Add(a, uint64(l0+bp)))
	kp = int64(uint64(ko) >> 10)
	if uint64(kp) <= uint64(kn) {
		goto dZ
	}
	kq = kp
d0:
	if ko == 0 {
		goto d1
	}
	kr = kq
d2:
	pg = base.I64_div_u_s(kr*kk, km)
	*(*int64)(unsafe.Add(a, uint64(l0+416))) = pg
	goto D
d3:
	gw = 0
	*(*int64)(unsafe.Add(a, uint64(l0+400))) = gw
	*(*int64)(unsafe.Add(a, uint64(j8))) = gw
	kk = gw
	kl = j5
	ha = 0
	goto ae
dY:
	j8 = l0 + 392
	if 2065407 < uint64(aw) {
		goto d3
	}
	j9 = *(*int64)(unsafe.Add(a, uint64(j8)))
	ru = base.B2i32(uint64(aw) < 32768)
	if uint64(aw) < 32768 {
		goto d4
	}
	gu = int64(uint64(j9) >> (uint(int64(uint64(aw)>>15)) % 64))
	dX = b2 & 31
d5:
	if guarded && uint64(dX<<2+157424) >= m.MaxMem || !guarded && uint64(dX<<2+157424)|(m.MemSize.Load()-uint64(dX<<2+157424+4)) >= 1<<48 {
		panic(oob{})
	}
	ka = int64(*(*uint32)(unsafe.Add(a, uint64(dX<<2+157424))))
	kb = 32
	kc = int64(uint64(ka*(gu&4294967295))>>(uint(kb)%64)) + int64(uint64(gu)>>(uint(kb)%64))*ka
	*(*int64)(unsafe.Add(a, uint64(l0+392))) = kc
	kd = l0 + 400
	ke = *(*int64)(unsafe.Add(a, uint64(kd)))
	if uint64(aw) < 32768 {
		goto d6
	}
	gv = int64(uint64(ke) >> (uint(int64(uint64(aw)>>15)) % 64))
	dY = b2 & 31
d7:
	if guarded && uint64(dY<<2+157424) >= m.MaxMem || !guarded && uint64(dY<<2+157424)|(m.MemSize.Load()-uint64(dY<<2+157424+4)) >= 1<<48 {
		panic(oob{})
	}
	kf = int64(*(*uint32)(unsafe.Add(a, uint64(dY<<2+157424))))
	kg = 32
	kh = int64(uint64(kf*(gv&4294967295))>>(uint(kg)%64)) + int64(uint64(gv)>>(uint(kg)%64))*kf
	*(*int64)(unsafe.Add(a, uint64(kd))) = kh
	ki = int64(*(*uint32)(unsafe.Add(a, uint64(l0+408))))
	if 32767 < uint64(aw) {
		goto d8
	}
	kj = ki
	dZ = b2
d9:
	if guarded && uint64(dZ<<2+157424) >= m.MaxMem || !guarded && uint64(dZ<<2+157424)|(m.MemSize.Load()-uint64(dZ<<2+157424+4)) >= 1<<48 {
		panic(oob{})
	}
	pe = int64(*(*uint32)(unsafe.Add(a, uint64(dZ<<2+157424))))
	kk = kc
	kl = kh
	ha = base.I32_wrap_i64(int64(uint64(pe*kj) >> 32))
	goto ae
d4:
	gu = j9
	dX = b2
	goto d5
d6:
	gv = ke
	dY = b2
	goto d7
d8:
	kj = int64(uint64(ki) >> (uint(int64(uint64(aw)>>15)) % 64))
	dZ = b2 & 31
	goto d9
dZ:
	kq = kn
	goto d0
d1:
	kr = 0
	goto d2
dW:
	ku = ks
	goto dX
Q:
	rz = *(*int32)(unsafe.Add(a, _consts[7]))
	if rz <= 0 {
		goto ea
	}
	rA = *(*int32)(unsafe.Add(a, _consts[8]))
	if 0 < rA {
		goto eb
	}
	d2 = d1
ec:
	if guarded && uint64(d2+8) >= m.MaxMem || !guarded && uint64(d2+8)|(m.MemSize.Load()-uint64(d2+8+8)) >= 1<<48 {
		panic(oob{})
	}
	po = *(*int64)(unsafe.Add(a, uint64(d2+8)))
	if uint64(po<<10) <= uint64(d0) {
		goto o
	}
	v = f
	w = d
	goto a
P:
	if hb == 0 {
		goto o
	}
	if !guarded && uint64(ax+119068)|(m.MemSize.Load()-uint64(ax+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	rx = *(*int32)(unsafe.Add(a, uint64(ax+119068)))
	if hb != rx {
		goto o
	}
	if guarded && uint64(l0+832) >= m.MaxMem || !guarded && uint64(l0+832)|(m.MemSize.Load()-uint64(l0+832+4)) >= 1<<48 {
		panic(oob{})
	}
	ry = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	if ry == 5 {
		goto o
	}
	goto Q
ea:
	v = f
	w = d
	goto a
eb:
	br = 3
	if guarded && uint64(base.I64_extend_i32_u(d&63)<<(uint(br)%64)-base.I64_extend_i32_u(int32(uint32(d)>>6))<<(uint(br)%64)+141384) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(d&63)<<(uint(br)%64)-base.I64_extend_i32_u(int32(uint32(d)>>6))<<(uint(br)%64)+141384)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(d&63)<<(uint(br)%64)-base.I64_extend_i32_u(int32(uint32(d)>>6))<<(uint(br)%64)+141384+2)) >= 1<<48 {
		panic(oob{})
	}
	pk = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(d&63)<<(uint(br)%64)-base.I64_extend_i32_u(int32(uint32(d)>>6))<<(uint(br)%64)+141384))))
	kv = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cv = pk & (int64(-1) << (uint(kv) % 64))
	if cv != 0 {
		goto ee
	}
ef:
	pn = *(*int64)(unsafe.Add(a, uint64(bq)))
	d2 = pn + 118912
	goto ec
ee:
	rB = base.B2i32(cv&255 == 0)
	if cv&255 == 0 {
		goto eg
	}
	cw = cv
eh:
	rC = base.B2i32(cw&15 == 0)
	if cw&15 == 0 {
		goto ei
	}
	cx = cw
ej:
	rD = base.B2i32(cx&3 == 0)
	if cx&3 == 0 {
		goto ek
	}
	kw = cx
el:
	if cv&255 == 0 {
		goto em
	}
	hc = 0
en:
	if cw&15 == 0 {
		goto eo
	}
	hd = hc
ep:
	if cx&3 == 0 {
		goto eq
	}
	mB = hd
er:
	b9 = base.I32_wrap_i64(kw)&1 | mB ^ 1
	if b9 != d {
		goto es
	}
et:
	if uint32(b9) < 15 {
		kv = base.I64_extend_i32_u(b9) + 1
		goto ed
	}
	goto ef
eg:
	cw = int64(uint64(cv) >> 8)
	goto eh
ei:
	cx = int64(uint64(cw) >> 4)
	goto ej
ek:
	kw = int64(uint64(cx) >> 2)
	goto el
em:
	hc = 8
	goto en
eo:
	hd = hc | 4
	goto ep
eq:
	mB = hd | 2
	goto er
es:
	mC = 0
	if guarded && uint64(base.I64_extend_i32_s(b9)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(b9)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(b9)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(b9)<<3+11969776)))
	if guarded && uint64(ak+118928) >= m.MaxMem || !guarded && uint64(ak+118928)|(m.MemSize.Load()-uint64(ak+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pl = *(*int64)(unsafe.Add(a, uint64(ak+118928)))
	if !guarded && uint64(ak+118936)|(m.MemSize.Load()-uint64(ak+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int64)(unsafe.Add(a, uint64(ak+118936)))
	if pl != pm {
		he = mC
		goto af
	}
	if guarded && uint64(ak+118912) >= m.MaxMem || !guarded && uint64(ak+118912)|(m.MemSize.Load()-uint64(ak+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	rE = *(*int32)(unsafe.Add(a, uint64(ak+118912)))
	if rE != 0 {
		he = mC
		goto af
	}
	rF = *(*int32)(unsafe.Add(a, uint64(ak+118916)))
	he = base.B2i32(rF == 0)
af:
	if he == 0 {
		goto o
	}
	goto et
ck:
	bs = 3
	bt = 11969776
	if guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bs)%64)+bt) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bs)%64)+bt)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<(uint(bs)%64)+bt+8)) >= 1<<48 {
		panic(oob{})
	}
	e9 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<(uint(bs)%64)+bt)))
	bu = 91584
	if guarded && uint64(e9+bu) >= m.MaxMem || !guarded && uint64(e9+bu)|(m.MemSize.Load()-uint64(e9+bu+4)) >= 1<<48 {
		panic(oob{})
	}
	rG = *(*int32)(unsafe.Add(a, uint64(e9+bu)))
	if guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bs)%64)+bt) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bs)%64)+bt)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(d)<<(uint(bs)%64)+bt+8)) >= 1<<48 {
		panic(oob{})
	}
	fa = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(d)<<(uint(bs)%64)+bt)))
	if guarded && uint64(fa+bu) >= m.MaxMem || !guarded && uint64(fa+bu)|(m.MemSize.Load()-uint64(fa+bu+4)) >= 1<<48 {
		panic(oob{})
	}
	rH = *(*int32)(unsafe.Add(a, uint64(fa+bu)))
	mD = base.B2i32(rG == rH)
	goto cl
S:
	rL = *(*int32)(unsafe.Add(a, _consts[7]))
	if 0 < rL {
		goto eu
	}
ev:
	if !guarded && m.MemSize.Load() < uint64(_consts[12]) {
		panic(oob{})
	}
	rS = *(*int32)(unsafe.Add(a, _consts[6]))
	if rS <= 0 {
		goto ew
	}
	if l1 != d {
		goto ex
	}
	mG = 1
ey:
	if mG == 0 {
		bb = l1
		goto e
	}
	v = f
	w = l1
	goto a
R:
	if hf == 0 {
		bb = bO
		goto e
	}
	if !guarded && uint64(ay+119068)|(m.MemSize.Load()-uint64(ay+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	rJ = *(*int32)(unsafe.Add(a, uint64(ay+119068)))
	if hf != rJ {
		bb = bO
		goto e
	}
	if guarded && uint64(l0+832) >= m.MaxMem || !guarded && uint64(l0+832)|(m.MemSize.Load()-uint64(l0+832+4)) >= 1<<48 {
		panic(oob{})
	}
	rK = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	if rK == 5 {
		bb = bO
		goto e
	}
	goto S
eu:
	rM = *(*int32)(unsafe.Add(a, _consts[8]))
	if 0 < rM {
		goto ez
	}
	d5 = d4
eA:
	if guarded && uint64(d5+8) >= m.MaxMem || !guarded && uint64(d5+8)|(m.MemSize.Load()-uint64(d5+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pv = *(*int64)(unsafe.Add(a, uint64(d5+8)))
	if uint64(pv<<10) <= uint64(d0) {
		bb = bO
		goto e
	}
	goto ev
ez:
	bv = 3
	if guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bv)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bv)%64)+141384) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bv)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bv)%64)+141384)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1&63)<<(uint(bv)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bv)%64)+141384+2)) >= 1<<48 {
		panic(oob{})
	}
	pr = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l1&63)<<(uint(bv)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bv)%64)+141384))))
	kx = 0
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = pr & (int64(-1) << (uint(kx) % 64))
	if cy != 0 {
		goto eC
	}
eD:
	pu = *(*int64)(unsafe.Add(a, uint64(d3)))
	d5 = pu + 118912
	goto eA
eC:
	rN = base.B2i32(cy&255 == 0)
	if cy&255 == 0 {
		goto eE
	}
	cz = cy
eF:
	rO = base.B2i32(cz&15 == 0)
	if cz&15 == 0 {
		goto eG
	}
	cA = cz
eH:
	rP = base.B2i32(cA&3 == 0)
	if cA&3 == 0 {
		goto eI
	}
	ky = cA
eJ:
	if cy&255 == 0 {
		goto eK
	}
	hg = 0
eL:
	if cz&15 == 0 {
		goto eM
	}
	hh = hg
eN:
	if cA&3 == 0 {
		goto eO
	}
	mE = hh
eP:
	ca = base.I32_wrap_i64(ky)&1 | mE ^ 1
	if ca != l1 {
		goto eQ
	}
eR:
	if uint32(ca) < 15 {
		kx = base.I64_extend_i32_u(ca) + 1
		goto eB
	}
	goto eD
eE:
	cz = int64(uint64(cy) >> 8)
	goto eF
eG:
	cA = int64(uint64(cz) >> 4)
	goto eH
eI:
	ky = int64(uint64(cA) >> 2)
	goto eJ
eK:
	hg = 8
	goto eL
eM:
	hh = hg | 4
	goto eN
eO:
	mE = hh | 2
	goto eP
eQ:
	mF = 0
	if guarded && uint64(base.I64_extend_i32_s(ca)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ca)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ca)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	al = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ca)<<3+11969776)))
	if guarded && uint64(al+118928) >= m.MaxMem || !guarded && uint64(al+118928)|(m.MemSize.Load()-uint64(al+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	ps = *(*int64)(unsafe.Add(a, uint64(al+118928)))
	if !guarded && uint64(al+118936)|(m.MemSize.Load()-uint64(al+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pt = *(*int64)(unsafe.Add(a, uint64(al+118936)))
	if ps != pt {
		hi = mF
		goto ag
	}
	if guarded && uint64(al+118912) >= m.MaxMem || !guarded && uint64(al+118912)|(m.MemSize.Load()-uint64(al+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	rQ = *(*int32)(unsafe.Add(a, uint64(al+118912)))
	if rQ != 0 {
		hi = mF
		goto ag
	}
	rR = *(*int32)(unsafe.Add(a, uint64(al+118916)))
	hi = base.B2i32(rR == 0)
ag:
	if hi == 0 {
		bb = bO
		goto e
	}
	goto eR
ew:
	v = f
	w = l1
	goto a
ex:
	bw = 3
	bx = 11969776
	if guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bw)%64)+bx) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bw)%64)+bx)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<(uint(bw)%64)+bx+8)) >= 1<<48 {
		panic(oob{})
	}
	fb = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<(uint(bw)%64)+bx)))
	by = 91780
	if guarded && uint64(fb+by) >= m.MaxMem || !guarded && uint64(fb+by)|(m.MemSize.Load()-uint64(fb+by+4)) >= 1<<48 {
		panic(oob{})
	}
	rT = *(*int32)(unsafe.Add(a, uint64(fb+by)))
	if guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bw)%64)+bx) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bw)%64)+bx)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(d)<<(uint(bw)%64)+bx+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(d)<<(uint(bw)%64)+bx)))
	if guarded && uint64(fc+by) >= m.MaxMem || !guarded && uint64(fc+by)|(m.MemSize.Load()-uint64(fc+by+4)) >= 1<<48 {
		panic(oob{})
	}
	rU = *(*int32)(unsafe.Add(a, uint64(fc+by)))
	mG = base.B2i32(rT == rU)
	goto ey
f:
	d6 = l0 + 96
	if guarded && uint64(d6) >= m.MaxMem || !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+4)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(a, uint64(d6)))
	*(*int32)(unsafe.Add(a, uint64(d6))) = l1
	bc = -1
	if l1 == i {
		ar = bc
		goto c
	}
	if i == d {
		ar = bc
		goto c
	}
	if i != d {
		goto eS
	}
	mJ = 1
eT:
	if mJ == 0 {
		ar = bc
		goto c
	}
	d7 = base.I64_extend_i32_s(i)<<3 + 11969776
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+8)) >= 1<<48 {
		panic(oob{})
	}
	az = *(*int64)(unsafe.Add(a, uint64(d7)))
	d8 = az + 118912
	if guarded && uint64(d8) >= m.MaxMem || !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+4)) >= 1<<48 {
		panic(oob{})
	}
	hm = *(*int32)(unsafe.Add(a, uint64(d8)))
	if !guarded && uint64(az+118928)|(m.MemSize.Load()-uint64(az+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pA = *(*int64)(unsafe.Add(a, uint64(az+118928)))
	if !guarded && uint64(az+118936)|(m.MemSize.Load()-uint64(az+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pB = *(*int64)(unsafe.Add(a, uint64(az+118936)))
	if pA != pB {
		goto ah
	}
	if hm != 0 {
		goto ah
	}
	r9 = *(*int32)(unsafe.Add(a, uint64(az+118916)))
	if r9 == 0 {
		goto ai
	}
	ar = bc
c:
	J = *(*int64)(unsafe.Add(a, uint64(bq)))
	sm = *(*int32)(unsafe.Add(a, _consts[7]))
	if sm <= 0 {
		goto aj
	}
	if guarded && uint64(J+91816) >= m.MaxMem || !guarded && uint64(J+91816)|(m.MemSize.Load()-uint64(J+91816+8)) >= 1<<48 {
		panic(oob{})
	}
	bj = *(*int64)(unsafe.Add(a, uint64(J+91816)))
	if bj == 0 {
		goto aj
	}
	hq = 0
	sn = *(*int32)(unsafe.Add(a, _consts[8]))
	if sn <= hq {
		fS = hq
		goto ak
	}
	if guarded && uint64(J+91792) >= m.MaxMem || !guarded && uint64(J+91792)|(m.MemSize.Load()-uint64(J+91792+8)) >= 1<<48 {
		panic(oob{})
	}
	eb = *(*int64)(unsafe.Add(a, uint64(J+91792)))
	if eb == 0 {
		fS = hq
		goto ak
	}
	if guarded && uint64(eb+8) >= m.MaxMem || !guarded && uint64(eb+8)|(m.MemSize.Load()-uint64(eb+8+4)) >= 1<<48 {
		panic(oob{})
	}
	so = *(*int32)(unsafe.Add(a, uint64(eb+8)))
	fS = base.B2i32(so != 0)
ak:
	fk = int64(*(*uint32)(unsafe.Add(a, uint64(g+12))))
	if guarded && uint64(fk<<3+11969776) >= m.MaxMem || !guarded && uint64(fk<<3+11969776)|(m.MemSize.Load()-uint64(fk<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	kD = *(*int64)(unsafe.Add(a, uint64(fk<<3+11969776)))
	b3 = kD + 91440
	if !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	fl = *(*int64)(unsafe.Add(a, uint64(l0+856)))
	if guarded && uint64(fl) >= m.MaxMem || !guarded && uint64(fl)|(m.MemSize.Load()-uint64(fl+8)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int64)(unsafe.Add(a, uint64(fl)))
	if guarded && uint64(bj+192) >= m.MaxMem || !guarded && uint64(bj+192)|(m.MemSize.Load()-uint64(bj+192+8)) >= 1<<48 {
		panic(oob{})
	}
	pJ = *(*int64)(unsafe.Add(a, uint64(bj+192)))
	kE = pI & pJ
	if guarded && uint64(b3) >= m.MaxMem || !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b3))) = kE & 65535
	kF = *(*int64)(unsafe.Add(a, uint64(l0+432)))
	pK = int64(*(*uint32)(unsafe.Add(a, uint64(l0+440))))
	mN = 2147483647
	sp = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if sp&1 == 0 {
		hr = mN
		goto al
	}
	if guarded && uint64(bj+176) >= m.MaxMem || !guarded && uint64(bj+176)|(m.MemSize.Load()-uint64(bj+176+8)) >= 1<<48 {
		panic(oob{})
	}
	ec = *(*int64)(unsafe.Add(a, uint64(bj+176)))
	if ec == 0 {
		hr = mN
		goto al
	}
	if guarded && uint64(ec+12) >= m.MaxMem || !guarded && uint64(ec+12)|(m.MemSize.Load()-uint64(ec+12+4)) >= 1<<48 {
		panic(oob{})
	}
	mO = *(*int32)(unsafe.Add(a, uint64(ec+12)))
	if mO == 0 {
		goto eU
	}
	hr = mO + 1
al:
	if uint32(d) <= 15 {
		goto eV
	}
eW:
	gx = 0
	if I == gx {
		goto eX
	}
	kH = *(*int64)(unsafe.Add(a, uint64(b3)))
	if kH == 0 {
		goto eY
	}
	fm = kH
	kK = gx
eZ:
	mQ = base.I32_wrap_i64(fm)
	if mQ != 0 {
		goto e0
	}
	cL = int64(uint64(fm) >> 32)
e1:
	st = base.B2i32(cL&65535 == 0)
	if cL&65535 == 0 {
		goto e2
	}
	cM = cL
e3:
	su = base.B2i32(cM&255 == 0)
	if cM&255 == 0 {
		goto e4
	}
	cN = cM
e5:
	sv = base.B2i32(cN&15 == 0)
	if cN&15 == 0 {
		goto e6
	}
	cO = cN
e7:
	sw = base.B2i32(cO&3 == 0)
	if cO&3 == 0 {
		goto e8
	}
	kL = cO
e9:
	if mQ != 0 {
		goto fa
	}
	hu = 32
fb:
	if cL&65535 == 0 {
		goto fc
	}
	hv = hu
fd:
	if cM&255 == 0 {
		goto fe
	}
	hw = hv
ff:
	if cN&15 == 0 {
		goto fg
	}
	hx = hw
fh:
	if cO&3 == 0 {
		goto fi
	}
	mR = hx
fj:
	kM = kK | base.I64_extend_i32_u((base.I32_wrap_i64(kL)^-1)&1+mR)
	if uint64(kM) < uint64(I) {
		goto fk
	}
	kN = I
fl:
	kO = kN
fm:
	gz = kO
fn:
	if uint64(I) <= uint64(gz) {
		goto fo
	}
	kP = gz
fp:
	gA = kP
fq:
	mS = base.I32_wrap_i64(gA)
	if 15 < uint32(mS) {
		goto am
	}
	kQ = pK & 2147483647
	if uint64(kQ) < uint64(kF) {
		goto fr
	}
	gB = kQ
fs:
	fT = mS
	fn = gA
	bH = 0
	eq = hr
	bk = 0
	bP = -1
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fS == 0 {
		goto fu
	}
	b4 = fn & 15
	if guarded && uint64(b4<<3+141384) >= m.MaxMem || !guarded && uint64(b4<<3+141384)|(m.MemSize.Load()-uint64(b4<<3+141384+2)) >= 1<<48 {
		panic(oob{})
	}
	pL = int64(*(*uint16)(unsafe.Add(a, uint64(b4<<3+141384))))
	kR = 0
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = 1
	cP = pL & (int64(-1) << (uint(kR) % 64))
	if cP == 0 {
		b5 = b4
		er = mU
		fU = eq
		goto E
	}
	sx = base.B2i32(cP&255 == 0)
	if cP&255 == 0 {
		goto fw
	}
	cQ = cP
fx:
	sy = base.B2i32(cQ&15 == 0)
	if cQ&15 == 0 {
		goto fy
	}
	cR = cQ
fz:
	sz = base.B2i32(cR&3 == 0)
	if cR&3 == 0 {
		goto fA
	}
	kS = cR
fB:
	if cP&255 == 0 {
		goto fC
	}
	hy = 0
fD:
	if cQ&15 == 0 {
		goto fE
	}
	hz = hy
fF:
	if cR&3 == 0 {
		goto fG
	}
	mV = hz
fH:
	cd = base.I32_wrap_i64(kS)&1 | mV ^ 1
	if cd == fT {
		goto an
	}
	mW = 0
	if guarded && uint64(base.I64_extend_i32_s(cd)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(cd)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(cd)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(cd)<<3+11969776)))
	if guarded && uint64(ao+118928) >= m.MaxMem || !guarded && uint64(ao+118928)|(m.MemSize.Load()-uint64(ao+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pM = *(*int64)(unsafe.Add(a, uint64(ao+118928)))
	if !guarded && uint64(ao+118936)|(m.MemSize.Load()-uint64(ao+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pN = *(*int64)(unsafe.Add(a, uint64(ao+118936)))
	if pM != pN {
		hA = mW
		goto ao
	}
	if guarded && uint64(ao+118912) >= m.MaxMem || !guarded && uint64(ao+118912)|(m.MemSize.Load()-uint64(ao+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	sA = *(*int32)(unsafe.Add(a, uint64(ao+118912)))
	if sA != 0 {
		hA = mW
		goto ao
	}
	sB = *(*int32)(unsafe.Add(a, uint64(ao+118916)))
	hA = base.B2i32(sB == 0)
ao:
	if hA != 0 {
		goto an
	}
	b5 = b4
	er = 0
	fU = eq
E:
	if guarded && uint64(b5<<3+11969776) >= m.MaxMem || !guarded && uint64(b5<<3+11969776)|(m.MemSize.Load()-uint64(b5<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(b5<<3+11969776)))
	if guarded && uint64(B+118912) >= m.MaxMem || !guarded && uint64(B+118912)|(m.MemSize.Load()-uint64(B+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	hB = *(*int32)(unsafe.Add(a, uint64(B+118912)))
	if !guarded && uint64(B+118920)|(m.MemSize.Load()-uint64(B+118920+8)) >= 1<<48 {
		panic(oob{})
	}
	fo = *(*int64)(unsafe.Add(a, uint64(B+118920)))
	if !guarded && uint64(B+118928)|(m.MemSize.Load()-uint64(B+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(B+118928)))
	if !guarded && uint64(B+118936)|(m.MemSize.Load()-uint64(B+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pP = *(*int64)(unsafe.Add(a, uint64(B+118936)))
	if pO != pP {
		goto ap
	}
	if hB != 0 {
		goto ap
	}
	sC = *(*int32)(unsafe.Add(a, uint64(B+118916)))
	if sC == 0 {
		goto aq
	}
	b6 = bH
	bQ = bk
	bR = bP
k:
	fp = (fn + 1) & 31
	if uint64(fp) <= uint64(I) {
		goto fI
	}
	kT = 0
	if 15 < uint64(fp) {
		cV = kT
		goto F
	}
	pQ = *(*int64)(unsafe.Add(a, uint64(b3)))
	cS = pQ & (int64(-1) << (uint(fp) % 64)) & 65534
	if cS == 0 {
		cV = kT
		goto F
	}
	sG = base.B2i32(cS&254 == 0)
	if cS&254 == 0 {
		goto fJ
	}
	cT = cS
fK:
	sH = base.B2i32(cT&15 == 0)
	if cT&15 == 0 {
		goto fL
	}
	cU = cT
fM:
	sI = base.B2i32(cU&3 == 0)
	if cU&3 == 0 {
		goto fN
	}
	kU = cU
fO:
	if cS&254 == 0 {
		goto fP
	}
	hD = 0
fQ:
	if cT&15 == 0 {
		goto fR
	}
	hE = hD
fS:
	if cU&3 == 0 {
		goto fT
	}
	mX = hE
fU:
	gD = base.I64_extend_i32_u(base.I32_wrap_i64(kU)&1 | mX ^ 1)
fV:
	m0 = base.I32_wrap_i64(gD)
	if uint32(m0) < 16 {
		fT = m0
		fn = gD
		bH = b6
		eq = fU
		bk = bQ
		bP = bR
		goto ft
	}
	f1 = bR
	nB = base.B2i32(-3 < bQ)
fW:
	if nB&fS != 1 {
		cg = f1
		goto p
	}
	fJ = *(*int64)(unsafe.Add(a, uint64(bq)))
	if guarded && uint64(fJ+91792) >= m.MaxMem || !guarded && uint64(fJ+91792)|(m.MemSize.Load()-uint64(fJ+91792+8)) >= 1<<48 {
		panic(oob{})
	}
	ej = *(*int64)(unsafe.Add(a, uint64(fJ+91792)))
	if ej == 0 {
		cg = f1
		goto p
	}
	if guarded && uint64(ej+8) >= m.MaxMem || !guarded && uint64(ej+8)|(m.MemSize.Load()-uint64(ej+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ej+8))) = 0
	cg = f1
p:
	tV = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(cg) < uint32(tV) {
		goto fX
	}
	nC = d
fY:
	v = f
	w = nC
	goto a
cm:
	v = f
	w = l1
	goto a
co:
	cC = int64(uint64(cB) >> 8)
	goto cp
cq:
	cD = int64(uint64(cC) >> 4)
	goto cr
cs:
	kA = int64(uint64(cD) >> 2)
	goto ct
cu:
	hj = 8
	goto cv
cw:
	hk = hj | 4
	goto cx
cy:
	mH = hk | 2
	goto cz
cA:
	mI = 0
	if guarded && uint64(base.I64_extend_i32_s(cb)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(cb)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(cb)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	am = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(cb)<<3+11969776)))
	if guarded && uint64(am+118928) >= m.MaxMem || !guarded && uint64(am+118928)|(m.MemSize.Load()-uint64(am+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	px = *(*int64)(unsafe.Add(a, uint64(am+118928)))
	if !guarded && uint64(am+118936)|(m.MemSize.Load()-uint64(am+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	py = *(*int64)(unsafe.Add(a, uint64(am+118936)))
	if px != py {
		hl = mI
		goto ar
	}
	if guarded && uint64(am+118912) >= m.MaxMem || !guarded && uint64(am+118912)|(m.MemSize.Load()-uint64(am+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	r5 = *(*int32)(unsafe.Add(a, uint64(am+118912)))
	if r5 != 0 {
		hl = mI
		goto ar
	}
	r6 = *(*int32)(unsafe.Add(a, uint64(am+118916)))
	hl = base.B2i32(r6 == 0)
ar:
	if hl == 0 {
		goto f
	}
	goto cB
eS:
	bA = 3
	bB = 11969776
	if guarded && uint64(base.I64_extend_i32_s(i)<<(uint(bA)%64)+bB) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(i)<<(uint(bA)%64)+bB)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(i)<<(uint(bA)%64)+bB+8)) >= 1<<48 {
		panic(oob{})
	}
	ff = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(i)<<(uint(bA)%64)+bB)))
	bC = 91584
	if guarded && uint64(ff+bC) >= m.MaxMem || !guarded && uint64(ff+bC)|(m.MemSize.Load()-uint64(ff+bC+4)) >= 1<<48 {
		panic(oob{})
	}
	r7 = *(*int32)(unsafe.Add(a, uint64(ff+bC)))
	if guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bA)%64)+bB) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bA)%64)+bB)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(d)<<(uint(bA)%64)+bB+8)) >= 1<<48 {
		panic(oob{})
	}
	fg = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(d)<<(uint(bA)%64)+bB)))
	if guarded && uint64(fg+bC) >= m.MaxMem || !guarded && uint64(fg+bC)|(m.MemSize.Load()-uint64(fg+bC+4)) >= 1<<48 {
		panic(oob{})
	}
	r8 = *(*int32)(unsafe.Add(a, uint64(fg+bC)))
	mJ = base.B2i32(r7 == r8)
	goto eT
ai:
	if !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	fh = *(*int64)(unsafe.Add(a, uint64(l0+856)))
	d9 = base.I64_extend_i32_u(i)
	if guarded && uint64(fh+int64(uint64(d9)>>3)&536870904) >= m.MaxMem || !guarded && uint64(fh+int64(uint64(d9)>>3)&536870904)|(m.MemSize.Load()-uint64(fh+int64(uint64(d9)>>3)&536870904+8)) >= 1<<48 {
		panic(oob{})
	}
	pC = *(*int64)(unsafe.Add(a, uint64(fh+int64(uint64(d9)>>3)&536870904)))
	if int64(uint64(pC)>>(uint(d9)%64))&1 == 0 {
		ar = bc
		goto c
	}
	sc = *(*int32)(unsafe.Add(a, _consts[7]))
	if 0 < sc {
		goto fZ
	}
f0:
	if !guarded && m.MemSize.Load() < uint64(_consts[12]) {
		panic(oob{})
	}
	sj = *(*int32)(unsafe.Add(a, _consts[6]))
	if sj <= 0 {
		v = f
		w = i
		goto a
	}
	if i != d {
		goto f1
	}
	mM = 1
f2:
	if mM != 0 {
		v = f
		w = i
		goto a
	}
	ar = i
	goto c
ah:
	if hm == 0 {
		ar = bc
		goto c
	}
	if !guarded && uint64(az+119068)|(m.MemSize.Load()-uint64(az+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	sa = *(*int32)(unsafe.Add(a, uint64(az+119068)))
	if hm != sa {
		ar = bc
		goto c
	}
	if !guarded && uint64(l0+832)|(m.MemSize.Load()-uint64(l0+832+4)) >= 1<<48 {
		panic(oob{})
	}
	sb = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	if sb == 5 {
		ar = bc
		goto c
	}
	goto ai
fZ:
	sd = *(*int32)(unsafe.Add(a, _consts[8]))
	if 0 < sd {
		goto f3
	}
	ea = d8
f4:
	if guarded && uint64(ea+8) >= m.MaxMem || !guarded && uint64(ea+8)|(m.MemSize.Load()-uint64(ea+8+8)) >= 1<<48 {
		panic(oob{})
	}
	pH = *(*int64)(unsafe.Add(a, uint64(ea+8)))
	if uint64(pH<<10) <= uint64(d0) {
		ar = bc
		goto c
	}
	goto f0
f3:
	bD = 3
	if guarded && uint64(base.I64_extend_i32_u(i&63)<<(uint(bD)%64)-base.I64_extend_i32_u(int32(uint32(i)>>6))<<(uint(bD)%64)+141384) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(i&63)<<(uint(bD)%64)-base.I64_extend_i32_u(int32(uint32(i)>>6))<<(uint(bD)%64)+141384)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(i&63)<<(uint(bD)%64)-base.I64_extend_i32_u(int32(uint32(i)>>6))<<(uint(bD)%64)+141384+2)) >= 1<<48 {
		panic(oob{})
	}
	pD = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(i&63)<<(uint(bD)%64)-base.I64_extend_i32_u(int32(uint32(i)>>6))<<(uint(bD)%64)+141384))))
	kB = 0
f5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = pD & (int64(-1) << (uint(kB) % 64))
	if cE != 0 {
		goto f6
	}
f7:
	pG = *(*int64)(unsafe.Add(a, uint64(d7)))
	ea = pG + 118912
	goto f4
f6:
	se = base.B2i32(cE&255 == 0)
	if cE&255 == 0 {
		goto f8
	}
	cF = cE
f9:
	sf = base.B2i32(cF&15 == 0)
	if cF&15 == 0 {
		goto ga
	}
	cG = cF
gb:
	sg = base.B2i32(cG&3 == 0)
	if cG&3 == 0 {
		goto gc
	}
	kC = cG
gd:
	if cE&255 == 0 {
		goto ge
	}
	hn = 0
gf:
	if cF&15 == 0 {
		goto gg
	}
	ho = hn
gh:
	if cG&3 == 0 {
		goto gi
	}
	mK = ho
gj:
	cc = base.I32_wrap_i64(kC)&1 | mK ^ 1
	if cc != i {
		goto gk
	}
gl:
	if uint32(cc) < 15 {
		kB = base.I64_extend_i32_u(cc) + 1
		goto f5
	}
	goto f7
f8:
	cF = int64(uint64(cE) >> 8)
	goto f9
ga:
	cG = int64(uint64(cF) >> 4)
	goto gb
gc:
	kC = int64(uint64(cG) >> 2)
	goto gd
ge:
	hn = 8
	goto gf
gg:
	ho = hn | 4
	goto gh
gi:
	mK = ho | 2
	goto gj
gk:
	mL = 0
	if guarded && uint64(base.I64_extend_i32_s(cc)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(cc)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(cc)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(cc)<<3+11969776)))
	if guarded && uint64(an+118928) >= m.MaxMem || !guarded && uint64(an+118928)|(m.MemSize.Load()-uint64(an+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pE = *(*int64)(unsafe.Add(a, uint64(an+118928)))
	if !guarded && uint64(an+118936)|(m.MemSize.Load()-uint64(an+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pF = *(*int64)(unsafe.Add(a, uint64(an+118936)))
	if pE != pF {
		hp = mL
		goto as
	}
	if guarded && uint64(an+118912) >= m.MaxMem || !guarded && uint64(an+118912)|(m.MemSize.Load()-uint64(an+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	sh = *(*int32)(unsafe.Add(a, uint64(an+118912)))
	if sh != 0 {
		hp = mL
		goto as
	}
	si = *(*int32)(unsafe.Add(a, uint64(an+118916)))
	hp = base.B2i32(si == 0)
as:
	if hp == 0 {
		ar = bc
		goto c
	}
	goto gl
f1:
	bE = 3
	bF = 11969776
	if guarded && uint64(base.I64_extend_i32_s(i)<<(uint(bE)%64)+bF) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(i)<<(uint(bE)%64)+bF)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(i)<<(uint(bE)%64)+bF+8)) >= 1<<48 {
		panic(oob{})
	}
	fi = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(i)<<(uint(bE)%64)+bF)))
	bG = 91780
	if guarded && uint64(fi+bG) >= m.MaxMem || !guarded && uint64(fi+bG)|(m.MemSize.Load()-uint64(fi+bG+4)) >= 1<<48 {
		panic(oob{})
	}
	sk = *(*int32)(unsafe.Add(a, uint64(fi+bG)))
	if guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bE)%64)+bF) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bE)%64)+bF)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(d)<<(uint(bE)%64)+bF+8)) >= 1<<48 {
		panic(oob{})
	}
	fj = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(d)<<(uint(bE)%64)+bF)))
	if guarded && uint64(fj+bG) >= m.MaxMem || !guarded && uint64(fj+bG)|(m.MemSize.Load()-uint64(fj+bG+4)) >= 1<<48 {
		panic(oob{})
	}
	sl = *(*int32)(unsafe.Add(a, uint64(fj+bG)))
	mM = base.B2i32(sk == sl)
	goto f2
am:
	f1 = -1
	nB = 1
	goto fW
aj:
	if guarded && uint64(J+91592) >= m.MaxMem || !guarded && uint64(J+91592)|(m.MemSize.Load()-uint64(J+91592+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(J+91592)))
	if C == 0 {
		goto gm
	}
	m1 = 0
	sN = *(*int32)(unsafe.Add(a, _consts[8]))
	if sN <= m1 {
		bS = m1
		goto q
	}
	if !guarded && uint64(J+91792)|(m.MemSize.Load()-uint64(J+91792+8)) >= 1<<48 {
		panic(oob{})
	}
	ee = *(*int64)(unsafe.Add(a, uint64(J+91792)))
	if ee != 0 {
		goto gn
	}
gp:
	fW = 0
	if l1 != d {
		goto gq
	}
	m2 = 1
gr:
	if m2 == 0 {
		bS = fW
		goto q
	}
	bL = 3
	if guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bL)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bL)%64)+141384) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bL)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bL)%64)+141384)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1&63)<<(uint(bL)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bL)%64)+141384+2)) >= 1<<48 {
		panic(oob{})
	}
	pS = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l1&63)<<(uint(bL)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bL)%64)+141384))))
	if !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	fu = *(*int64)(unsafe.Add(a, uint64(l0+856)))
	if guarded && uint64(fu) >= m.MaxMem || !guarded && uint64(fu)|(m.MemSize.Load()-uint64(fu+2)) >= 1<<48 {
		panic(oob{})
	}
	pT = int64(*(*uint16)(unsafe.Add(a, uint64(fu))))
	k4 = 0
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = pS & pT & (int64(-1) << (uint(k4) % 64))
	if c1 == 0 {
		bS = fW
		goto q
	}
	sR = base.B2i32(c1&255 == 0)
	if c1&255 == 0 {
		goto gt
	}
	c2 = c1
gu:
	sS = base.B2i32(c2&15 == 0)
	if c2&15 == 0 {
		goto gv
	}
	c3 = c2
gw:
	sT = base.B2i32(c3&3 == 0)
	if c3&3 == 0 {
		goto gx
	}
	k5 = c3
gy:
	if c1&255 == 0 {
		goto gz
	}
	hJ = 0
gA:
	if c2&15 == 0 {
		goto gB
	}
	hK = hJ
gC:
	if c3&3 == 0 {
		goto gD
	}
	m3 = hK
gE:
	es = base.I32_wrap_i64(k5)&1 | m3 ^ 1
	c4 = base.I64_extend_i32_u(es)
	if l1 == es {
		goto l
	}
	if guarded && uint64(C+192) >= m.MaxMem || !guarded && uint64(C+192)|(m.MemSize.Load()-uint64(C+192+8)) >= 1<<48 {
		panic(oob{})
	}
	pU = *(*int64)(unsafe.Add(a, uint64(C+192)))
	if int64(uint64(pU)>>(uint(c4)%64))&1 == 0 {
		goto l
	}
	if guarded && uint64(c4<<3+11969776) >= m.MaxMem || !guarded && uint64(c4<<3+11969776)|(m.MemSize.Load()-uint64(c4<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(c4<<3+11969776)))
	if guarded && uint64(R+118912) >= m.MaxMem || !guarded && uint64(R+118912)|(m.MemSize.Load()-uint64(R+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	hL = *(*int32)(unsafe.Add(a, uint64(R+118912)))
	if !guarded && uint64(R+118928)|(m.MemSize.Load()-uint64(R+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	pV = *(*int64)(unsafe.Add(a, uint64(R+118928)))
	if !guarded && uint64(R+118936)|(m.MemSize.Load()-uint64(R+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	pW = *(*int64)(unsafe.Add(a, uint64(R+118936)))
	if pV != pW {
		goto at
	}
	if hL != 0 {
		goto at
	}
	sU = *(*int32)(unsafe.Add(a, uint64(R+118916)))
	if sU != 0 {
		goto l
	}
gF:
	sX = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(es) < uint32(sX) {
		v = f
		w = es
		goto a
	}
	bS = fW
q:
	fv = int64(*(*uint32)(unsafe.Add(a, uint64(g+12))))
	if guarded && uint64(fv<<3+11969776) >= m.MaxMem || !guarded && uint64(fv<<3+11969776)|(m.MemSize.Load()-uint64(fv<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(fv<<3+11969776)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f)+12)) = -1
	m4 = 2147483647
	sY = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if sY&1 == 0 {
		ce = m4
		goto au
	}
	if guarded && uint64(C+176) >= m.MaxMem || !guarded && uint64(C+176)|(m.MemSize.Load()-uint64(C+176+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(C+176)))
	if ef == 0 {
		ce = m4
		goto au
	}
	if guarded && uint64(ef+12) >= m.MaxMem || !guarded && uint64(ef+12)|(m.MemSize.Load()-uint64(ef+12+4)) >= 1<<48 {
		panic(oob{})
	}
	m5 = *(*int32)(unsafe.Add(a, uint64(ef+12)))
	if m5 == 0 {
		goto v
	}
	ce = m5 + 1
au:
	y = k6 + 91440
	if guarded && uint64(C+192) >= m.MaxMem || !guarded && uint64(C+192)|(m.MemSize.Load()-uint64(C+192+2)) >= 1<<48 {
		panic(oob{})
	}
	pX = int64(*(*uint16)(unsafe.Add(a, uint64(C+192))))
	if !guarded && uint64(l0+856)|(m.MemSize.Load()-uint64(l0+856+8)) >= 1<<48 {
		panic(oob{})
	}
	fw = *(*int64)(unsafe.Add(a, uint64(l0+856)))
	if guarded && uint64(fw) >= m.MaxMem || !guarded && uint64(fw)|(m.MemSize.Load()-uint64(fw+2)) >= 1<<48 {
		panic(oob{})
	}
	pY = int64(*(*uint16)(unsafe.Add(a, uint64(fw))))
	fx = pX & pY
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y))) = fx
	if fx == 0 {
		goto v
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[12]) {
		panic(oob{})
	}
	sZ = *(*int32)(unsafe.Add(a, _consts[6]))
	if sZ <= 0 {
		gL = fx
		h4 = ce
		goto av
	}
	if guarded && uint64(C+16) >= m.MaxMem || !guarded && uint64(C+16)|(m.MemSize.Load()-uint64(C+16+8)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(C+16)))
	if guarded && uint64(c5+37) >= m.MaxMem || !guarded && uint64(c5+37)|(m.MemSize.Load()-uint64(c5+37+1)) >= 1<<48 {
		panic(oob{})
	}
	s0 = int32(*(*uint8)(unsafe.Add(a, uint64(c5+37))))
	if s0&1 == 0 {
		gL = fx
		h4 = ce
		goto av
	}
	Z = c5 + 40
	hM = d + 1
	K = base.I64_extend_i32_s(hM)
	if uint32(hM) <= 15 {
		goto gG
	}
gH:
	gE = 0
	if K == gE {
		goto gI
	}
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+8)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, uint64(Z)))
	if k8 == 0 {
		goto gJ
	}
	fy = k8
	lb = gE
gK:
	m7 = base.I32_wrap_i64(fy)
	if m7 != 0 {
		goto gL
	}
	da = int64(uint64(fy) >> 32)
gM:
	s4 = base.B2i32(da&65535 == 0)
	if da&65535 == 0 {
		goto gN
	}
	db = da
gO:
	s5 = base.B2i32(db&255 == 0)
	if db&255 == 0 {
		goto gP
	}
	dc = db
gQ:
	s6 = base.B2i32(dc&15 == 0)
	if dc&15 == 0 {
		goto gR
	}
	dd = dc
gS:
	s7 = base.B2i32(dd&3 == 0)
	if dd&3 == 0 {
		goto gT
	}
	lc = dd
gU:
	if m7 != 0 {
		goto gV
	}
	hP = 32
gW:
	if da&65535 == 0 {
		goto gX
	}
	hQ = hP
gY:
	if db&255 == 0 {
		goto gZ
	}
	hR = hQ
g0:
	if dc&15 == 0 {
		goto g1
	}
	hS = hR
g2:
	if dd&3 == 0 {
		goto g3
	}
	m8 = hS
g4:
	ld = lb | base.I64_extend_i32_u((base.I32_wrap_i64(lc)^-1)&1+m8)
	if uint64(ld) < uint64(K) {
		goto g5
	}
	le = K
g6:
	lf = le
g7:
	gG = lf
g8:
	if uint64(K) <= uint64(gG) {
		goto g9
	}
	lg = gG
ha:
	gH = lg
hb:
	m9 = base.I32_wrap_i64(gH)
	if 15 < uint32(m9) {
		h3 = ce
		goto aw
	}
	aE = m9
	gI = gH
	fX = ce
hc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p0 = *(*int64)(unsafe.Add(a, uint64(y)))
	if int64(uint64(p0)>>(uint(gI&15)%64))&1 == 0 {
		fZ = fX
		goto ax
	}
	if bS != 0 {
		goto hd
	}
	ne = fX - 1
	if ne <= 0 {
		goto v
	}
	if guarded && uint64(base.I64_extend_i32_u(aE)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aE)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aE)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aE)<<3+11969776)))
	if guarded && uint64(S+118912) >= m.MaxMem || !guarded && uint64(S+118912)|(m.MemSize.Load()-uint64(S+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	hW = *(*int32)(unsafe.Add(a, uint64(S+118912)))
	if !guarded && uint64(S+118928)|(m.MemSize.Load()-uint64(S+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	p6 = *(*int64)(unsafe.Add(a, uint64(S+118928)))
	if !guarded && uint64(S+118936)|(m.MemSize.Load()-uint64(S+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	p7 = *(*int64)(unsafe.Add(a, uint64(S+118936)))
	if p6 != p7 {
		goto ay
	}
	if hW != 0 {
		goto ay
	}
	th = *(*int32)(unsafe.Add(a, uint64(S+118916)))
	ng = base.B2i32(th == 0)
he:
	if ng != 0 {
		goto hf
	}
	nh = -1
hg:
	ev = nh
az:
	*(*int32)(unsafe.Add(a, uint64(f)+12)) = ev
	ni = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(ev) < uint32(ni) {
		ey = ni
		ez = ev
		goto G
	}
	fZ = ne
ax:
	fA = (gI + 1) & 31
	if uint64(fA) <= uint64(K) {
		goto hh
	}
	lk = 0
	if 15 < uint64(fA) {
		dk = lk
		goto H
	}
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+8)) >= 1<<48 {
		panic(oob{})
	}
	p8 = *(*int64)(unsafe.Add(a, uint64(Z)))
	dh = p8 & (int64(-1) << (uint(fA) % 64)) & 65534
	if dh == 0 {
		dk = lk
		goto H
	}
	tk = base.B2i32(dh&254 == 0)
	if dh&254 == 0 {
		goto hi
	}
	di = dh
hj:
	tl = base.B2i32(di&15 == 0)
	if di&15 == 0 {
		goto hk
	}
	dj = di
hl:
	tm = base.B2i32(dj&3 == 0)
	if dj&3 == 0 {
		goto hm
	}
	ll = dj
hn:
	if dh&254 == 0 {
		goto ho
	}
	hX = 0
hp:
	if di&15 == 0 {
		goto hq
	}
	hY = hX
hr:
	if dj&3 == 0 {
		goto hs
	}
	nj = hY
ht:
	gK = base.I64_extend_i32_u(base.I32_wrap_i64(ll)&1 | nj ^ 1)
hu:
	nm = base.I32_wrap_i64(gK)
	if uint32(nm) < 16 {
		aE = nm
		gI = gK
		fX = fZ
		goto hc
	}
	h3 = fZ
aw:
	qa = int64(*(*uint16)(unsafe.Add(a, uint64(y))))
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+2)) >= 1<<48 {
		panic(oob{})
	}
	qb = int64(*(*uint16)(unsafe.Add(a, uint64(Z))))
	lv = qa & (qb ^ 65535)
	*(*int64)(unsafe.Add(a, uint64(y))) = lv
	gL = lv
	h4 = h3
av:
	h5 = d + 1
	L = base.I64_extend_i32_s(h5)
	if uint32(h5) <= 15 {
		goto hv
	}
hw:
	gM = 0
	if L == gM {
		goto hx
	}
	lx = *(*int64)(unsafe.Add(a, uint64(y)))
	if lx == 0 {
		goto hy
	}
	fD = lx
	lA = gM
hz:
	no = base.I32_wrap_i64(fD)
	if no != 0 {
		goto hA
	}
	du = int64(uint64(fD) >> 32)
hB:
	tu = base.B2i32(du&65535 == 0)
	if du&65535 == 0 {
		goto hC
	}
	dv = du
hD:
	tv = base.B2i32(dv&255 == 0)
	if dv&255 == 0 {
		goto hE
	}
	dw = dv
hF:
	tw = base.B2i32(dw&15 == 0)
	if dw&15 == 0 {
		goto hG
	}
	dx = dw
hH:
	tx = base.B2i32(dx&3 == 0)
	if dx&3 == 0 {
		goto hI
	}
	lB = dx
hJ:
	if no != 0 {
		goto hK
	}
	h8 = 32
hL:
	if du&65535 == 0 {
		goto hM
	}
	h9 = h8
hN:
	if dv&255 == 0 {
		goto hO
	}
	ia = h9
hP:
	if dw&15 == 0 {
		goto hQ
	}
	ib = ia
hR:
	if dx&3 == 0 {
		goto hS
	}
	np = ib
hT:
	lC = lA | base.I64_extend_i32_u((base.I32_wrap_i64(lB)^-1)&1+np)
	if uint64(lC) < uint64(L) {
		goto hU
	}
	lD = L
hV:
	lE = lD
hW:
	gO = lE
hX:
	if uint64(L) <= uint64(gO) {
		goto hY
	}
	lF = gO
hZ:
	gP = lF
h0:
	nq = base.I32_wrap_i64(gP)
	if 15 < uint32(nq) {
		goto aA
	}
	cf = nq
	dy = gP
	ic = h4
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS != 0 {
		goto h2
	}
	ih = ic - 1
	if ih <= 0 {
		goto v
	}
	if guarded && uint64(dy&15<<3+11969776) >= m.MaxMem || !guarded && uint64(dy&15<<3+11969776)|(m.MemSize.Load()-uint64(dy&15<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(dy&15<<3+11969776)))
	if guarded && uint64(T+118912) >= m.MaxMem || !guarded && uint64(T+118912)|(m.MemSize.Load()-uint64(T+118912+4)) >= 1<<48 {
		panic(oob{})
	}
	ii = *(*int32)(unsafe.Add(a, uint64(T+118912)))
	if !guarded && uint64(T+118928)|(m.MemSize.Load()-uint64(T+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	qh = *(*int64)(unsafe.Add(a, uint64(T+118928)))
	if !guarded && uint64(T+118936)|(m.MemSize.Load()-uint64(T+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	qi = *(*int64)(unsafe.Add(a, uint64(T+118936)))
	if qh != qi {
		goto aB
	}
	if ii != 0 {
		goto aB
	}
	tH = *(*int32)(unsafe.Add(a, uint64(T+118916)))
	nv = base.B2i32(tH == 0)
h3:
	if nv != 0 {
		goto h4
	}
	ij = -1
h5:
	*(*int32)(unsafe.Add(a, uint64(f)+12)) = ij
	tK = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(ij) < uint32(tK) {
		goto I
	}
	ik = ih
aC:
	fF = (dy + 1) & 31
	if uint64(fF) <= uint64(L) {
		goto h6
	}
	lJ = 0
	if 15 < uint64(fF) {
		dF = lJ
		goto J
	}
	qj = *(*int64)(unsafe.Add(a, uint64(y)))
	dC = qj & (int64(-1) << (uint(fF) % 64)) & 65534
	if dC == 0 {
		dF = lJ
		goto J
	}
	tL = base.B2i32(dC&254 == 0)
	if dC&254 == 0 {
		goto h7
	}
	dD = dC
h8:
	tM = base.B2i32(dD&15 == 0)
	if dD&15 == 0 {
		goto h9
	}
	dE = dD
ia:
	tN = base.B2i32(dE&3 == 0)
	if dE&3 == 0 {
		goto ib
	}
	lK = dE
ic:
	if dC&254 == 0 {
		goto id
	}
	il = 0
ie:
	if dD&15 == 0 {
		goto ig
	}
	im = il
ih:
	if dE&3 == 0 {
		goto ii
	}
	nw = im
ij:
	gR = base.I64_extend_i32_u(base.I32_wrap_i64(lK)&1 | nw ^ 1)
ik:
	nz = base.I32_wrap_i64(gR)
	if uint32(nz) < 16 {
		cf = nz
		dy = gR
		ic = ik
		goto h1
	}
aA:
	if bS == 0 {
		goto I
	}
	fI = *(*int64)(unsafe.Add(a, uint64(bq)))
	if guarded && uint64(fI+91792) >= m.MaxMem || !guarded && uint64(fI+91792)|(m.MemSize.Load()-uint64(fI+91792+8)) >= 1<<48 {
		panic(oob{})
	}
	ei = *(*int64)(unsafe.Add(a, uint64(fI+91792)))
	if ei == 0 {
		goto I
	}
	if guarded && uint64(ei+8) >= m.MaxMem || !guarded && uint64(ei+8)|(m.MemSize.Load()-uint64(ei+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ei+8))) = 0
I:
	tS = *(*int32)(unsafe.Add(a, _consts[11]))
	tT = *(*int32)(unsafe.Add(a, uint64(f)+12))
	ey = tS
	ez = tT
G:
	if uint32(ez) < uint32(ey) {
		v = f
		w = ez
		goto a
	}
	ir = ey
il:
	if uint32(bb) < uint32(ir) {
		v = f
		w = bb
		goto a
	}
	if uint32(ar) < uint32(ir) {
		goto im
	}
	nA = d
in:
	v = f
	w = nA
	goto a
eU:
	cg = -1
	goto p
eV:
	cH = int64(-1) << (uint(I) % 64) & kE & 65535
	if cH != 0 {
		goto io
	}
	if d == 0 {
		goto am
	}
	goto eW
io:
	sq = base.B2i32(cH&255 == 0)
	if cH&255 == 0 {
		goto ip
	}
	cI = cH
iq:
	sr = base.B2i32(cI&15 == 0)
	if cI&15 == 0 {
		goto ir
	}
	cJ = cI
is:
	ss = base.B2i32(cJ&3 == 0)
	if cJ&3 == 0 {
		goto it
	}
	kG = cJ
iu:
	if cH&255 == 0 {
		goto iv
	}
	hs = 0
iw:
	if cI&15 == 0 {
		goto ix
	}
	ht = hs
iy:
	if cJ&3 == 0 {
		goto iz
	}
	mP = ht
iA:
	gA = base.I64_extend_i32_u(base.I32_wrap_i64(kG)&1 | mP ^ 1)
	goto fq
ip:
	cI = int64(uint64(cH) >> 8)
	goto iq
ir:
	cJ = int64(uint64(cI) >> 4)
	goto is
it:
	kG = int64(uint64(cJ) >> 2)
	goto iu
iv:
	hs = 8
	goto iw
ix:
	ht = hs | 4
	goto iy
iz:
	mP = ht | 2
	goto iA
eX:
	gz = 0
	goto fn
eY:
	cK = kD + 91448
	kI = gx
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gy = kI - -64
	if uint64(I) <= uint64(gy) {
		kO = I
		goto fm
	}
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+8)) >= 1<<48 {
		panic(oob{})
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(cK)))
	if kJ == 0 {
		cK = cK + 8
		kI = gy
		goto iB
	}
	fm = kJ
	kK = gy
	goto eZ
e0:
	cL = fm
	goto e1
e2:
	cM = int64(uint64(cL) >> 16)
	goto e3
e4:
	cN = int64(uint64(cM) >> 8)
	goto e5
e6:
	cO = int64(uint64(cN) >> 4)
	goto e7
e8:
	kL = int64(uint64(cO) >> 2)
	goto e9
fa:
	hu = 0
	goto fb
fc:
	hv = hu | 16
	goto fd
fe:
	hw = hv | 8
	goto ff
fg:
	hx = hw | 4
	goto fh
fi:
	mR = hx + 2
	goto fj
fk:
	kN = kM
	goto fl
fo:
	kP = 16
	goto fp
fr:
	gB = kF
	goto fs
fu:
	mT = eq - 1
	if mT <= 0 {
		cg = bP
		goto p
	}
	b5 = fn & 15
	er = 1
	fU = mT
	goto E
iC:
	b5 = b4
	er = mU
	fU = eq
	goto E
an:
	if uint32(cd) < 15 {
		kR = base.I64_extend_i32_u(cd) + 1
		goto fv
	}
	goto iC
fw:
	cQ = int64(uint64(cP) >> 8)
	goto fx
fy:
	cR = int64(uint64(cQ) >> 4)
	goto fz
fA:
	kS = int64(uint64(cR) >> 2)
	goto fB
fC:
	hy = 8
	goto fD
fE:
	hz = hy | 4
	goto fF
fG:
	mV = hz | 2
	goto fH
aq:
	sF = base.B2i32(uint64(gB*1280) < uint64(fo<<10))
	if sF&er != 0 {
		goto iD
	}
	if uint64(gB*1280) < uint64(fo<<10) {
		goto iE
	}
	hC = 0
iF:
	if er != 0 {
		goto iG
	}
	fV = hC
iH:
	if bk <= fV {
		goto iI
	}
iJ:
	b6 = fo
	bQ = fV
	bR = fT
	goto k
ap:
	if hB == 0 {
		b6 = bH
		bQ = bk
		bR = bP
		goto k
	}
	if !guarded && uint64(B+119068)|(m.MemSize.Load()-uint64(B+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	sD = *(*int32)(unsafe.Add(a, uint64(B+119068)))
	if hB != sD {
		b6 = bH
		bQ = bk
		bR = bP
		goto k
	}
	sE = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	if sE == 5 {
		b6 = bH
		bQ = bk
		bR = bP
		goto k
	}
	goto aq
iD:
	cg = fT
	goto p
iE:
	hC = -2
	goto iF
iG:
	fV = hC - 3
	goto iH
iI:
	if fV != bk {
		b6 = bH
		bQ = bk
		bR = bP
		goto k
	}
	if uint64(fo) <= uint64(bH) {
		b6 = bH
		bQ = bk
		bR = bP
		goto k
	}
	goto iJ
F:
	if uint64(I) <= uint64(cV) {
		fr = I
		goto aD
	}
	kV = int64(uint64(cV) >> 6)
	ed = b3 + kV<<3
	if guarded && uint64(ed) >= m.MaxMem || !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+8)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int64)(unsafe.Add(a, uint64(ed)))
	kW = pR & (int64(-1) << (uint(cV) % 64))
	if kW == 0 {
		goto iK
	}
	fq = kW
	kZ = cV & -64
iL:
	mY = base.I32_wrap_i64(fq)
	if mY != 0 {
		goto iM
	}
	cX = int64(uint64(fq) >> 32)
iN:
	sJ = base.B2i32(cX&65535 == 0)
	if cX&65535 == 0 {
		goto iO
	}
	cY = cX
iP:
	sK = base.B2i32(cY&255 == 0)
	if cY&255 == 0 {
		goto iQ
	}
	cZ = cY
iR:
	sL = base.B2i32(cZ&15 == 0)
	if cZ&15 == 0 {
		goto iS
	}
	c0 = cZ
iT:
	sM = base.B2i32(c0&3 == 0)
	if c0&3 == 0 {
		goto iU
	}
	k0 = c0
iV:
	if mY != 0 {
		goto iW
	}
	hF = 32
iX:
	if cX&65535 == 0 {
		goto iY
	}
	hG = hF
iZ:
	if cY&255 == 0 {
		goto i0
	}
	hH = hG
i1:
	if cZ&15 == 0 {
		goto i2
	}
	hI = hH
i3:
	if c0&3 == 0 {
		goto i4
	}
	mZ = hI
i5:
	k1 = kZ + base.I64_extend_i32_u((base.I32_wrap_i64(k0)^-1)&1+mZ)
	if uint64(k1) < uint64(I) {
		goto i6
	}
	k2 = I
i7:
	fr = k2
aD:
	if uint64(I) <= uint64(fr) {
		goto i8
	}
	k3 = fr
i9:
	gD = k3
	goto fV
fI:
	cV = fp
	goto F
fJ:
	cT = int64(uint64(cS) >> 8)
	goto fK
fL:
	cU = int64(uint64(cT) >> 4)
	goto fM
fN:
	kU = int64(uint64(cU) >> 2)
	goto fO
fP:
	hD = 8
	goto fQ
fR:
	hE = hD | 4
	goto fS
fT:
	mX = hE | 2
	goto fU
iK:
	cW = ed + 8
	kX = kV << 6
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gC = kX - -64
	if uint64(I) <= uint64(gC) {
		fr = I
		goto aD
	}
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+8)) >= 1<<48 {
		panic(oob{})
	}
	kY = *(*int64)(unsafe.Add(a, uint64(cW)))
	if kY == 0 {
		cW = cW + 8
		kX = gC
		goto ja
	}
	fq = kY
	kZ = gC
	goto iL
iM:
	cX = fq
	goto iN
iO:
	cY = int64(uint64(cX) >> 16)
	goto iP
iQ:
	cZ = int64(uint64(cY) >> 8)
	goto iR
iS:
	c0 = int64(uint64(cZ) >> 4)
	goto iT
iU:
	k0 = int64(uint64(c0) >> 2)
	goto iV
iW:
	hF = 0
	goto iX
iY:
	hG = hF | 16
	goto iZ
i0:
	hH = hG | 8
	goto i1
i2:
	hI = hH | 4
	goto i3
i4:
	mZ = hI + 2
	goto i5
i6:
	k2 = k1
	goto i7
i8:
	k3 = 16
	goto i9
gm:
	v = f
	w = d
	goto a
gn:
	if guarded && uint64(ee+8) >= m.MaxMem || !guarded && uint64(ee+8)|(m.MemSize.Load()-uint64(ee+8+4)) >= 1<<48 {
		panic(oob{})
	}
	sO = *(*int32)(unsafe.Add(a, uint64(ee+8)))
	if sO != 0 {
		bS = 1
		goto q
	}
	goto gp
gq:
	bI = 3
	bJ = 11969776
	if guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bI)%64)+bJ) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bI)%64)+bJ)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<(uint(bI)%64)+bJ+8)) >= 1<<48 {
		panic(oob{})
	}
	fs = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<(uint(bI)%64)+bJ)))
	bK = 91584
	if guarded && uint64(fs+bK) >= m.MaxMem || !guarded && uint64(fs+bK)|(m.MemSize.Load()-uint64(fs+bK+4)) >= 1<<48 {
		panic(oob{})
	}
	sP = *(*int32)(unsafe.Add(a, uint64(fs+bK)))
	if guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bI)%64)+bJ) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(d)<<(uint(bI)%64)+bJ)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(d)<<(uint(bI)%64)+bJ+8)) >= 1<<48 {
		panic(oob{})
	}
	ft = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(d)<<(uint(bI)%64)+bJ)))
	if guarded && uint64(ft+bK) >= m.MaxMem || !guarded && uint64(ft+bK)|(m.MemSize.Load()-uint64(ft+bK+4)) >= 1<<48 {
		panic(oob{})
	}
	sQ = *(*int32)(unsafe.Add(a, uint64(ft+bK)))
	m2 = base.B2i32(sP == sQ)
	goto gr
gt:
	c2 = int64(uint64(c1) >> 8)
	goto gu
gv:
	c3 = int64(uint64(c2) >> 4)
	goto gw
gx:
	k5 = int64(uint64(c3) >> 2)
	goto gy
gz:
	hJ = 8
	goto gA
gB:
	hK = hJ | 4
	goto gC
gD:
	m3 = hK | 2
	goto gE
l:
	if uint32(es) <= 14 {
		k4 = c4 + 1
		goto gs
	}
	bS = fW
	goto q
at:
	if hL == 0 {
		goto l
	}
	if !guarded && uint64(R+119068)|(m.MemSize.Load()-uint64(R+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	sV = *(*int32)(unsafe.Add(a, uint64(R+119068)))
	if hL != sV {
		goto l
	}
	sW = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	if sW != 5 {
		goto gF
	}
	goto l
v:
	tU = *(*int32)(unsafe.Add(a, _consts[11]))
	ir = tU
	goto il
gG:
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+2)) >= 1<<48 {
		panic(oob{})
	}
	pZ = int64(*(*uint16)(unsafe.Add(a, uint64(Z))))
	c6 = pZ & (int64(-1) << (uint(K) % 64))
	if c6 != 0 {
		goto jb
	}
	if hM == 0 {
		h3 = ce
		goto aw
	}
	goto gH
jb:
	s1 = base.B2i32(c6&255 == 0)
	if c6&255 == 0 {
		goto jc
	}
	c7 = c6
jd:
	s2 = base.B2i32(c7&15 == 0)
	if c7&15 == 0 {
		goto je
	}
	c8 = c7
jf:
	s3 = base.B2i32(c8&3 == 0)
	if c8&3 == 0 {
		goto jg
	}
	k7 = c8
jh:
	if c6&255 == 0 {
		goto ji
	}
	hN = 0
jj:
	if c7&15 == 0 {
		goto jk
	}
	hO = hN
jl:
	if c8&3 == 0 {
		goto jm
	}
	m6 = hO
jn:
	gH = base.I64_extend_i32_u(base.I32_wrap_i64(k7)&1 | m6 ^ 1)
	goto hb
jc:
	c7 = int64(uint64(c6) >> 8)
	goto jd
je:
	c8 = int64(uint64(c7) >> 4)
	goto jf
jg:
	k7 = int64(uint64(c8) >> 2)
	goto jh
ji:
	hN = 8
	goto jj
jk:
	hO = hN | 4
	goto jl
jm:
	m6 = hO | 2
	goto jn
gI:
	gG = 0
	goto g8
gJ:
	c9 = c5 + 48
	k9 = gE
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = k9 - -64
	if uint64(K) <= uint64(gF) {
		lf = K
		goto g7
	}
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	la = *(*int64)(unsafe.Add(a, uint64(c9)))
	if la == 0 {
		c9 = c9 + 8
		k9 = gF
		goto jo
	}
	fy = la
	lb = gF
	goto gK
gL:
	da = fy
	goto gM
gN:
	db = int64(uint64(da) >> 16)
	goto gO
gP:
	dc = int64(uint64(db) >> 8)
	goto gQ
gR:
	dd = int64(uint64(dc) >> 4)
	goto gS
gT:
	lc = int64(uint64(dd) >> 2)
	goto gU
gV:
	hP = 0
	goto gW
gX:
	hQ = hP | 16
	goto gY
gZ:
	hR = hQ | 8
	goto g0
g1:
	hS = hR | 4
	goto g2
g3:
	m8 = hS + 2
	goto g4
g5:
	le = ld
	goto g6
g9:
	lg = 16
	goto ha
hd:
	fz = f + 12
	if guarded && uint64(base.I64_extend_i32_u(aE)<<3+141384) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aE)<<3+141384)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aE)<<3+141384+8)) >= 1<<48 {
		panic(oob{})
	}
	lh = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aE)<<3+141384)))
	li = 0
	et = 1
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = int64(-1) << (uint(li) % 64) & (lh & 65535)
	if de != 0 {
		goto jq
	}
	nc = et
jr:
	if nc != 0 {
		hV = aE
		goto js
	}
aE:
	p5 = int64(*(*uint16)(unsafe.Add(a, uint64(y))))
	*(*int64)(unsafe.Add(a, uint64(y))) = p5 & (lh ^ -1)
	hV = -1
js:
	nd = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(nd) <= uint32(hV) {
		fZ = fX
		goto ax
	}
	ey = nd
	ez = hV
	goto G
jq:
	s8 = base.B2i32(de&255 == 0)
	if de&255 == 0 {
		goto jt
	}
	df = de
ju:
	s9 = base.B2i32(df&15 == 0)
	if df&15 == 0 {
		goto jv
	}
	dg = df
jw:
	ta = base.B2i32(dg&3 == 0)
	if dg&3 == 0 {
		goto jx
	}
	lj = dg
jy:
	if de&255 == 0 {
		goto jz
	}
	hT = 0
jA:
	if df&15 == 0 {
		goto jB
	}
	hU = hT
jC:
	if dg&3 == 0 {
		goto jD
	}
	na = hU
jE:
	fY = base.I32_wrap_i64(lj)&1 | na ^ 1
	b7 = base.I64_extend_i32_u(fY)
	if guarded && uint64(b7<<3+11969776) >= m.MaxMem || !guarded && uint64(b7<<3+11969776)|(m.MemSize.Load()-uint64(b7<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(b7<<3+11969776)))
	bM = ap + 118912
	if guarded && uint64(ap+118928) >= m.MaxMem || !guarded && uint64(ap+118928)|(m.MemSize.Load()-uint64(ap+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int64)(unsafe.Add(a, uint64(ap+118928)))
	if !guarded && uint64(ap+118936)|(m.MemSize.Load()-uint64(ap+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, uint64(ap+118936)))
	if p1 != p2 {
		goto aF
	}
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+4)) >= 1<<48 {
		panic(oob{})
	}
	tb = *(*int32)(unsafe.Add(a, uint64(bM)))
	if tb != 0 {
		goto aF
	}
	tc = *(*int32)(unsafe.Add(a, uint64(ap+118916)))
	if tc == 0 {
		goto jF
	}
aF:
	td = *(*int32)(unsafe.Add(a, uint64(fz)))
	if td != -1 {
		goto aE
	}
	eu = 0
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+4)) >= 1<<48 {
		panic(oob{})
	}
	nb = *(*int32)(unsafe.Add(a, uint64(bM)))
	if nb == eu {
		bT = eu
		goto h
	}
	if !guarded && uint64(ap+119068)|(m.MemSize.Load()-uint64(ap+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	te = *(*int32)(unsafe.Add(a, uint64(ap+119068)))
	if nb != te {
		bT = eu
		goto h
	}
	tf = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	if tf == 5 {
		bT = eu
		goto h
	}
	p3 = *(*int64)(unsafe.Add(a, uint64(y)))
	if int64(uint64(p3)>>(uint(b7)%64))&1 == 0 {
		bT = eu
		goto h
	}
	*(*int32)(unsafe.Add(a, uint64(fz))) = fY
	goto aE
h:
	if uint32(fY) < 15 {
		li = b7 + 1
		et = bT
		goto jp
	}
	nc = bT
	goto jr
jF:
	tg = *(*int32)(unsafe.Add(a, uint64(fz)))
	if tg != -1 {
		bT = et
		goto h
	}
	p4 = *(*int64)(unsafe.Add(a, uint64(y)))
	if int64(uint64(p4)>>(uint(b7)%64))&1 == 0 {
		bT = et
		goto h
	}
	*(*int32)(unsafe.Add(a, uint64(fz))) = fY
	bT = et
	goto h
jt:
	df = int64(uint64(de) >> 8)
	goto ju
jv:
	dg = int64(uint64(df) >> 4)
	goto jw
jx:
	lj = int64(uint64(dg) >> 2)
	goto jy
jz:
	hT = 8
	goto jA
jB:
	hU = hT | 4
	goto jC
jD:
	na = hU | 2
	goto jE
ay:
	nf = -1
	if hW == 0 {
		ev = nf
		goto az
	}
	if !guarded && uint64(S+119068)|(m.MemSize.Load()-uint64(S+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	ti = *(*int32)(unsafe.Add(a, uint64(S+119068)))
	if hW != ti {
		ev = nf
		goto az
	}
	tj = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	ng = base.B2i32(tj != 5)
	goto he
hf:
	nh = aE
	goto hg
H:
	if uint64(K) <= uint64(dk) {
		fC = K
		goto aG
	}
	lm = int64(uint64(dk) >> 6)
	eg = Z + lm<<3
	if guarded && uint64(eg) >= m.MaxMem || !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+8)) >= 1<<48 {
		panic(oob{})
	}
	p9 = *(*int64)(unsafe.Add(a, uint64(eg)))
	ln = p9 & (int64(-1) << (uint(dk) % 64))
	if ln == 0 {
		goto jG
	}
	fB = ln
	lq = dk & -64
jH:
	nk = base.I32_wrap_i64(fB)
	if nk != 0 {
		goto jI
	}
	dm = int64(uint64(fB) >> 32)
jJ:
	tn = base.B2i32(dm&65535 == 0)
	if dm&65535 == 0 {
		goto jK
	}
	dn = dm
jL:
	to = base.B2i32(dn&255 == 0)
	if dn&255 == 0 {
		goto jM
	}
	do = dn
jN:
	tp = base.B2i32(do&15 == 0)
	if do&15 == 0 {
		goto jO
	}
	dp = do
jP:
	tq = base.B2i32(dp&3 == 0)
	if dp&3 == 0 {
		goto jQ
	}
	lr = dp
jR:
	if nk != 0 {
		goto jS
	}
	hZ = 32
jT:
	if dm&65535 == 0 {
		goto jU
	}
	h0 = hZ
jV:
	if dn&255 == 0 {
		goto jW
	}
	h1 = h0
jX:
	if do&15 == 0 {
		goto jY
	}
	h2 = h1
jZ:
	if dp&3 == 0 {
		goto j0
	}
	nl = h2
j1:
	ls = lq + base.I64_extend_i32_u((base.I32_wrap_i64(lr)^-1)&1+nl)
	if uint64(ls) < uint64(K) {
		goto j2
	}
	lt = K
j3:
	fC = lt
aG:
	if uint64(K) <= uint64(fC) {
		goto j4
	}
	lu = fC
j5:
	gK = lu
	goto hu
hh:
	dk = fA
	goto H
hi:
	di = int64(uint64(dh) >> 8)
	goto hj
hk:
	dj = int64(uint64(di) >> 4)
	goto hl
hm:
	ll = int64(uint64(dj) >> 2)
	goto hn
ho:
	hX = 8
	goto hp
hq:
	hY = hX | 4
	goto hr
hs:
	nj = hY | 2
	goto ht
jG:
	dl = eg + 8
	lo = lm << 6
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = lo - -64
	if uint64(K) <= uint64(gJ) {
		fC = K
		goto aG
	}
	if guarded && uint64(dl) >= m.MaxMem || !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+8)) >= 1<<48 {
		panic(oob{})
	}
	lp = *(*int64)(unsafe.Add(a, uint64(dl)))
	if lp == 0 {
		dl = dl + 8
		lo = gJ
		goto j6
	}
	fB = lp
	lq = gJ
	goto jH
jI:
	dm = fB
	goto jJ
jK:
	dn = int64(uint64(dm) >> 16)
	goto jL
jM:
	do = int64(uint64(dn) >> 8)
	goto jN
jO:
	dp = int64(uint64(do) >> 4)
	goto jP
jQ:
	lr = int64(uint64(dp) >> 2)
	goto jR
jS:
	hZ = 0
	goto jT
jU:
	h0 = hZ | 16
	goto jV
jW:
	h1 = h0 | 8
	goto jX
jY:
	h2 = h1 | 4
	goto jZ
j0:
	nl = h2 + 2
	goto j1
j2:
	lt = ls
	goto j3
j4:
	lu = 16
	goto j5
hv:
	dq = int64(-1) << (uint(L) % 64) & gL
	if dq != 0 {
		goto j7
	}
	if h5 == 0 {
		goto aA
	}
	goto hw
j7:
	tr = base.B2i32(dq&255 == 0)
	if dq&255 == 0 {
		goto j8
	}
	dr = dq
j9:
	ts = base.B2i32(dr&15 == 0)
	if dr&15 == 0 {
		goto ka
	}
	ds = dr
kb:
	tt = base.B2i32(ds&3 == 0)
	if ds&3 == 0 {
		goto kc
	}
	lw = ds
kd:
	if dq&255 == 0 {
		goto ke
	}
	h6 = 0
kf:
	if dr&15 == 0 {
		goto kg
	}
	h7 = h6
kh:
	if ds&3 == 0 {
		goto ki
	}
	nn = h7
kj:
	gP = base.I64_extend_i32_u(base.I32_wrap_i64(lw)&1 | nn ^ 1)
	goto h0
j8:
	dr = int64(uint64(dq) >> 8)
	goto j9
ka:
	ds = int64(uint64(dr) >> 4)
	goto kb
kc:
	lw = int64(uint64(ds) >> 2)
	goto kd
ke:
	h6 = 8
	goto kf
kg:
	h7 = h6 | 4
	goto kh
ki:
	nn = h7 | 2
	goto kj
hx:
	gO = 0
	goto hX
hy:
	dt = k6 + 91448
	ly = gM
kk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gN = ly - -64
	if uint64(L) <= uint64(gN) {
		lE = L
		goto hW
	}
	if guarded && uint64(dt) >= m.MaxMem || !guarded && uint64(dt)|(m.MemSize.Load()-uint64(dt+8)) >= 1<<48 {
		panic(oob{})
	}
	lz = *(*int64)(unsafe.Add(a, uint64(dt)))
	if lz == 0 {
		dt = dt + 8
		ly = gN
		goto kk
	}
	fD = lz
	lA = gN
	goto hz
hA:
	du = fD
	goto hB
hC:
	dv = int64(uint64(du) >> 16)
	goto hD
hE:
	dw = int64(uint64(dv) >> 8)
	goto hF
hG:
	dx = int64(uint64(dw) >> 4)
	goto hH
hI:
	lB = int64(uint64(dx) >> 2)
	goto hJ
hK:
	h8 = 0
	goto hL
hM:
	h9 = h8 | 16
	goto hN
hO:
	ia = h9 | 8
	goto hP
hQ:
	ib = ia | 4
	goto hR
hS:
	np = ib + 2
	goto hT
hU:
	lD = lC
	goto hV
hY:
	lF = 16
	goto hZ
h2:
	fE = f + 12
	if guarded && uint64(base.I64_extend_i32_u(cf)<<3+141384) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(cf)<<3+141384)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(cf)<<3+141384+8)) >= 1<<48 {
		panic(oob{})
	}
	lG = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(cf)<<3+141384)))
	lH = 0
	ew = 1
kl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = int64(-1) << (uint(lH) % 64) & (lG & 65535)
	if dz != 0 {
		goto km
	}
	nt = ew
kn:
	if nt != 0 {
		ig = cf
		goto ko
	}
aH:
	qg = int64(*(*uint16)(unsafe.Add(a, uint64(y))))
	*(*int64)(unsafe.Add(a, uint64(y))) = qg & (lG ^ -1)
	ig = -1
ko:
	nu = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(nu) <= uint32(ig) {
		ik = ic
		goto aC
	}
	ey = nu
	ez = ig
	goto G
km:
	ty = base.B2i32(dz&255 == 0)
	if dz&255 == 0 {
		goto kp
	}
	dA = dz
kq:
	tz = base.B2i32(dA&15 == 0)
	if dA&15 == 0 {
		goto kr
	}
	dB = dA
ks:
	tA = base.B2i32(dB&3 == 0)
	if dB&3 == 0 {
		goto kt
	}
	lI = dB
ku:
	if dz&255 == 0 {
		goto kv
	}
	id = 0
kw:
	if dA&15 == 0 {
		goto kx
	}
	ie = id
ky:
	if dB&3 == 0 {
		goto kz
	}
	nr = ie
kA:
	f0 = base.I32_wrap_i64(lI)&1 | nr ^ 1
	b8 = base.I64_extend_i32_u(f0)
	if guarded && uint64(b8<<3+11969776) >= m.MaxMem || !guarded && uint64(b8<<3+11969776)|(m.MemSize.Load()-uint64(b8<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	aq = *(*int64)(unsafe.Add(a, uint64(b8<<3+11969776)))
	bN = aq + 118912
	if guarded && uint64(aq+118928) >= m.MaxMem || !guarded && uint64(aq+118928)|(m.MemSize.Load()-uint64(aq+118928+8)) >= 1<<48 {
		panic(oob{})
	}
	qc = *(*int64)(unsafe.Add(a, uint64(aq+118928)))
	if !guarded && uint64(aq+118936)|(m.MemSize.Load()-uint64(aq+118936+8)) >= 1<<48 {
		panic(oob{})
	}
	qd = *(*int64)(unsafe.Add(a, uint64(aq+118936)))
	if qc != qd {
		goto aI
	}
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+4)) >= 1<<48 {
		panic(oob{})
	}
	tB = *(*int32)(unsafe.Add(a, uint64(bN)))
	if tB != 0 {
		goto aI
	}
	tC = *(*int32)(unsafe.Add(a, uint64(aq+118916)))
	if tC == 0 {
		goto kB
	}
aI:
	tD = *(*int32)(unsafe.Add(a, uint64(fE)))
	if tD != -1 {
		goto aH
	}
	ex = 0
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+4)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int32)(unsafe.Add(a, uint64(bN)))
	if ns == ex {
		bU = ex
		goto i
	}
	if !guarded && uint64(aq+119068)|(m.MemSize.Load()-uint64(aq+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	tE = *(*int32)(unsafe.Add(a, uint64(aq+119068)))
	if ns != tE {
		bU = ex
		goto i
	}
	tF = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	if tF == 5 {
		bU = ex
		goto i
	}
	qe = *(*int64)(unsafe.Add(a, uint64(y)))
	if int64(uint64(qe)>>(uint(b8)%64))&1 == 0 {
		bU = ex
		goto i
	}
	*(*int32)(unsafe.Add(a, uint64(fE))) = f0
	goto aH
i:
	if uint32(f0) < 15 {
		lH = b8 + 1
		ew = bU
		goto kl
	}
	nt = bU
	goto kn
kB:
	tG = *(*int32)(unsafe.Add(a, uint64(fE)))
	if tG != -1 {
		bU = ew
		goto i
	}
	qf = *(*int64)(unsafe.Add(a, uint64(y)))
	if int64(uint64(qf)>>(uint(b8)%64))&1 == 0 {
		bU = ew
		goto i
	}
	*(*int32)(unsafe.Add(a, uint64(fE))) = f0
	bU = ew
	goto i
kp:
	dA = int64(uint64(dz) >> 8)
	goto kq
kr:
	dB = int64(uint64(dA) >> 4)
	goto ks
kt:
	lI = int64(uint64(dB) >> 2)
	goto ku
kv:
	id = 8
	goto kw
kx:
	ie = id | 4
	goto ky
kz:
	nr = ie | 2
	goto kA
aB:
	if ii != 0 {
		goto kC
	}
kD:
	*(*int32)(unsafe.Add(a, uint64(f)+12)) = -1
	ik = ih
	goto aC
kE:
	tJ = *(*int32)(unsafe.Add(a, uint64(l0+832)))
	nv = base.B2i32(tJ != 5)
	goto h3
kC:
	if !guarded && uint64(T+119068)|(m.MemSize.Load()-uint64(T+119068+4)) >= 1<<48 {
		panic(oob{})
	}
	tI = *(*int32)(unsafe.Add(a, uint64(T+119068)))
	if ii == tI {
		goto kE
	}
	goto kD
h4:
	ij = cf
	goto h5
J:
	if uint64(L) <= uint64(dF) {
		fH = L
		goto aJ
	}
	lL = int64(uint64(dF) >> 6)
	eh = y + lL<<3
	if guarded && uint64(eh) >= m.MaxMem || !guarded && uint64(eh)|(m.MemSize.Load()-uint64(eh+8)) >= 1<<48 {
		panic(oob{})
	}
	qk = *(*int64)(unsafe.Add(a, uint64(eh)))
	lM = qk & (int64(-1) << (uint(dF) % 64))
	if lM == 0 {
		goto kF
	}
	fG = lM
	lP = dF & -64
kG:
	nx = base.I32_wrap_i64(fG)
	if nx != 0 {
		goto kH
	}
	dH = int64(uint64(fG) >> 32)
kI:
	tO = base.B2i32(dH&65535 == 0)
	if dH&65535 == 0 {
		goto kJ
	}
	dI = dH
kK:
	tP = base.B2i32(dI&255 == 0)
	if dI&255 == 0 {
		goto kL
	}
	dJ = dI
kM:
	tQ = base.B2i32(dJ&15 == 0)
	if dJ&15 == 0 {
		goto kN
	}
	dK = dJ
kO:
	tR = base.B2i32(dK&3 == 0)
	if dK&3 == 0 {
		goto kP
	}
	lQ = dK
kQ:
	if nx != 0 {
		goto kR
	}
	in = 32
kS:
	if dH&65535 == 0 {
		goto kT
	}
	io = in
kU:
	if dI&255 == 0 {
		goto kV
	}
	ip = io
kW:
	if dJ&15 == 0 {
		goto kX
	}
	iq = ip
kY:
	if dK&3 == 0 {
		goto kZ
	}
	ny = iq
k0:
	lR = lP + base.I64_extend_i32_u((base.I32_wrap_i64(lQ)^-1)&1+ny)
	if uint64(lR) < uint64(L) {
		goto k1
	}
	lS = L
k2:
	fH = lS
aJ:
	if uint64(L) <= uint64(fH) {
		goto k3
	}
	lT = fH
k4:
	gR = lT
	goto ik
h6:
	dF = fF
	goto J
h7:
	dD = int64(uint64(dC) >> 8)
	goto h8
h9:
	dE = int64(uint64(dD) >> 4)
	goto ia
ib:
	lK = int64(uint64(dE) >> 2)
	goto ic
id:
	il = 8
	goto ie
ig:
	im = il | 4
	goto ih
ii:
	nw = im | 2
	goto ij
kF:
	dG = eh + 8
	lN = lL << 6
k5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gQ = lN - -64
	if uint64(L) <= uint64(gQ) {
		fH = L
		goto aJ
	}
	if guarded && uint64(dG) >= m.MaxMem || !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+8)) >= 1<<48 {
		panic(oob{})
	}
	lO = *(*int64)(unsafe.Add(a, uint64(dG)))
	if lO == 0 {
		dG = dG + 8
		lN = gQ
		goto k5
	}
	fG = lO
	lP = gQ
	goto kG
kH:
	dH = fG
	goto kI
kJ:
	dI = int64(uint64(dH) >> 16)
	goto kK
kL:
	dJ = int64(uint64(dI) >> 8)
	goto kM
kN:
	dK = int64(uint64(dJ) >> 4)
	goto kO
kP:
	lQ = int64(uint64(dK) >> 2)
	goto kQ
kR:
	in = 0
	goto kS
kT:
	io = in | 16
	goto kU
kV:
	ip = io | 8
	goto kW
kX:
	iq = ip | 4
	goto kY
kZ:
	ny = iq + 2
	goto k0
k1:
	lS = lR
	goto k2
k3:
	lT = 16
	goto k4
im:
	nA = ar
	goto in
fX:
	nC = cg
	goto fY
}
func Fn1266(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	var cK uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fc, mK, mL, mM, mN, mO, fd, fe, hA, ff, mP, mQ, mR, fg, fh, hB int32
	var hC, fi, hD, mS, mT, mU, fj, fk, hE, hF, fl, hG, fm, mV, mW, mX int32
	var fn, fo, hH, hI, fp, mY, dy, mZ, m0, m1, fq, fr, hJ, dz, hK, dA int32
	var m2, m3, dB, hL, hM, fs, ft, dC, fu, m4, m5, hN, hO, hP, hQ, fv int32
	var hR, m6, m7, m8, dD, m9, fw, hS, hT, na, hU, hV, fx, hW, fy, hX int32
	var nb, hY, fz, fA, dE, nc, nd, ne, nf, fB, fC, hZ, fD, fE, Z, h0 int32
	var ng, nh, ni, fF, fG, h1, dF, nj, nk, nl, fH, fI, h2, dG, nm, fJ int32
	var nn, fK, no, h3, fL, np, fM, fN, nq, nr, ns, nt, fO, fP, h4, fQ int32
	var nu, nv, nw, fR, fS, h5, fT, nx, ny, nz, fU, fV, h6, fW, h7, nA int32
	var nB, nC, nD, fX, fY, h8, h9, nE, nF, nG, nH, fZ, f0, f1, f2, ia int32
	var nI, nJ, nK, nL, nM, f3, f4, ib, ic, nN, nO, nP, nQ, nR, f5, f6 int32
	var id, nS, nT, nU, nV, nW, nX, f7, f8, ie, ig, ih, ii, nY, ij, nZ int32
	var n0, n1, n2, f9, ga, gb, gc, ik, n3, n4, n5, gd, ge, il, im, n6 int32
	var n7, n8, n9, gf, gg, gh, gi, in, io, ip, oa, ob, oc, od, gj, gk int32
	var iq, gl, cL, oe, ir, of, og, oh, oi, oj, gm, gn, is, it, ok, ol int32
	var om, on, gp, gq, gr, gs, iu, iv, am, oo, op, oq, gt, gu, iw, ix int32
	var iy, iz, or, os, ot, gv, gw, iA, iB, iC, ou, ov, ow, ox, oy, oz int32
	var oA, iD, oB, oC, oD, gx, gy, iE, iF, iG, oE, oF, oG, oH, oI, iH int32
	var oJ, an, dH, oK, iI, oL, oM, oN, oO, oP, gz, oQ, oR, oS, gA, gB int32
	var iJ, iK, iL, iM, iN, oT, cM, oU, oV, oW, gC, gD, iO, cN, iP, gE int32
	var iQ, oX, oY, oZ, gF, gG, iR, o0, o1, o2, gH, gI, iS, aD, o3, iT int32
	var o4, o5, o6, iU, o7, o8, o9, pa, pb, pc, pd, gJ, gK, iV, iW, iX int32
	var pe, pf, pg, gL, gM, iY, gN, iZ, ph, dI, gO, pi, pj, cO, i0, i1 int32
	var pk, pl, cP, i2, i3, gP, pm, pn, ao, aE, po, pp, gQ, gR, pq, pr int32
	var ps, gS, gT, i4, i5, dJ, pt, pu, pv, gU, gV, i6, i7, pw, i8, px int32
	var gW int32
	var i9, d, ja, dK, cQ, py, cR, cS, jb, jc, dL, jd, je, dM, jf, jg int64
	var jh, pz, aF, pA, ji, aG, aH, jj, jk, aI, dN, dO, pB, ap, dP, dQ int64
	var pC, aJ, dR, dS, dT, pD, jl, aK, jm, pE, aL, pF, jn, aM, aN, jo int64
	var cT, dU, jp, jq, pG, e, aq, aa, pH, jr, pI, js, jt, ju, pJ, jv int64
	var jw, jx, pK, aO, dV, aP, aQ, jy, cU, dW, j, jz, gX, dX, pL, jA int64
	var jB, pM, aR, dY, aS, aT, jC, cV, pN, jD, ar, pO, aU, aV, aW, jE int64
	var dZ, pP, d0, r, s, d1, d2, d3, c, pQ, R, pR, d4, pS, pT, gY int64
	var jF, jG, jH, jI, jJ, jK, jL, jM, pU, jN, pV, S, jO, pW, jP, pX int64
	var pY, jQ, pZ, p0, p1, p2, w, jR, p3, aX, p4, p5, jS, p6, jT, aY int64
	var p7, p8, jU, jV, p9, aZ, qa, qb, qc, d5, d6, qd, qe, d7, qf, ab int64
	var qg, cW, as, a0, a1, jW, d8, a2, a3, a4, jX, cX, jY, jZ, a5, a6 int64
	var a7, j0, j1, cY, j2, cZ, a8, j3, qh, at, qi, x, j4, gZ, j5, qj int64
	var a9, ba, bb, j6, qk, c0, c1, d9, bc, bd, j7, j8, ql, qm, ea, qn int64
	var qo, j9, qp, eb, qq, ka, qr, be, bf, bg, kb, f, ec, ed, kc, i int64
	var o, kd, ke, kf, kg, kh, ki, kj, qs, p, qt, y, bh, bi, kk, g0 int64
	var kl, bj, km, g1, kn, ee, ko, bk, bl, bm, bn, kp, kq, kr, ks, g2 int64
	var kt, g3, g4, ac, g5, ad, c2, ku, qu, ef, eg, C, qv, c3, qw, kv int64
	var qx, bo, bp, qy, I, bq, au, qz, qA, t, qB, l, T, qC, qD, kw int64
	var av, kx, qE, qF, qG, ae, ky, kz, br, bs, bt, kA, bu, eh, ei, ej int64
	var c4, qH, qI, kB, kC, g6, kD, bv, bw, bx, kE, by, c5, ek, el, c6 int64
	var af, qJ, qK, qL, kF, kG, kH, kI, kJ, kK, kL, kM, em, en, kN, eo int64
	var g7, ep, g8, eq, kO, qM, bz, bA, bB, kP, U, kQ, bC, kR, c7, qN int64
	var kS, bD, kT, g9, kU, er, kV, bE, bF, bG, bH, kW, kX, kY, es, kZ int64
	var ha, bI, bJ, k0, hb, k1, bK, k2, hc, k3, et, k4, bL, bM, bN, bO int64
	var k5, k6, k7, k8, hd, k9, he, la, eu, hf, aw, qO, c8, ev, ew, ex int64
	var q, bP, bQ, bR, lb, c9, ag, ax, ey, k, J, ez, qP, qQ, eA, lc int64
	var ld, eB, le, qR, qS, eC, qT, lf, lg, lh, li, lj, lk, ll, eD, eE int64
	var lm, eF, qU, qV, qW, ln, hg, hh, eG, lo, qX, bS, bT, bU, lp, bV int64
	var lq, da, qY, lr, bW, ls, hi, lt, eH, lu, bX, bY, bZ, b0, lv, lw int64
	var lx, eI, ly, hj, lz, hk, db, eJ, lA, g, lB, qZ, b1, b2, b3, lC int64
	var lD, dc, eK, lE, eL, lF, n, lG, lH, hl, eM, b4, b5, b6, lI, dd int64
	var eN, K, lJ, hm, q0, hn, ho, lK, de, eO, h, ay, q1, lL, hp, eP int64
	var b7, b8, b9, lM, df, eQ, L, lN, hq, q2, hr, hs, lO, dg, eR, q3 int64
	var lP, dh, ca, q4, D, q5, N, lQ, di, eS, q6, dj, lR, O, q7, E int64
	var q8, cb, q9, lS, ra, rb, cc, lT, az, rc, dk, eT, rd, lU, re, dl int64
	var eU, lV, eV, lW, P, dm, lX, lY, z, ah, lZ, l3, l4, l5, l6, l7 int64
	var l8, rf, l9, ma, ht, cd, ce, cf, mb, dn, rg, mc, md, rh, cg, ch int64
	var ci, me, cj, ri, eW, ck, cl, cm, mf, mg, mh, mi, rj, cn, co, cp int64
	var mj, do, eX, u, hu, F, cq, cr, ai, mk, A, rk, v, dp, ml, mm int64
	var mn, mo, mp, mq, mr, ms, rl, rm, rn, hv, mt, ro, cs, ct, cu, mu int64
	var dq, eY, V, dr, rp, mv, mw, rq, cv, cw, cx, mx, my, ds, cy, rr int64
	var eZ, mz, W, mA, rs, mB, hw, rt, ru, aj, rv, rw, ak, rx, mC, cz int64
	var mD, aA, G, X, ry, rz, hx, aB, rA, aC, al, cA, mE, rB, cB, cC int64
	var cD, mF, dt, e0, rC, cE, e1, du, rD, B, cF, mG, cG, rE, cH, cI int64
	var cJ, mH, Q, dv, e2, H, hy, Y, mI, e3, e4, rF, e5, dw, e6, rG int64
	var dx, e7, rH, rI, mJ, e8, e9, rJ, fa, rK, fb, rL, hz int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mM, mN, mO, mP, mQ, mR, mS, mT, mU, mV, mW, mX, mZ, m0, m1, nd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ne, nf, ng, nh, ni, nj, nk, nl, nm, nn, no, nr, ns, nt, nu, nv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nw, nx, ny, nz, nB, nC, nD, nE, nF, nG, nH, nJ, nK, nL, nM, nP
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nQ, nR, nV, nW, nX, nZ, n0, n1, n2, n3, n4, n5, n6, n7, n8, n9
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ob, oc, od, oh, oi, oj, ok, ol, om, on, oo, op, oq, or, os, ot
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oy, oB, oC, oD, oI, oQ, oR, oS, oU, oV, oW, oX, oY, oZ, o0, o1
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o2, pb, pc, pd, pe, pf, pg, pq, pr, ps, pt, pu, pv, pZ, p3, qp
	_, _, _, _, _, _, _ = qE, qI, qQ, qR, qS, qT, qU
	fc = 0
	i9 = m.G0
	d = i9 + -64
	m.G0 = d
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	mK = int32(*(*uint16)(unsafe.Add(a, uint64(l0))))
	if mK == fc {
		goto V
	}
	dK = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = dK
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = dK
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = dK
	if !guarded && m.MemSize.Load() < uint64(_consts[13]) {
		panic(oob{})
	}
	cQ = *(*int64)(unsafe.Add(a, _consts[14]))
	if guarded && uint64(cQ) >= m.MaxMem || !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+8)) >= 1<<48 {
		panic(oob{})
	}
	py = *(*int64)(unsafe.Add(a, uint64(cQ)))
	if py != dK {
		goto W
	}
X:
	jl = 8
	m.StepsLeft = b - 1
	aK = Fn2845(m, jl, jl, 3264)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(d)+40)) = aK
	if aK == 0 {
		goto g
	}
	jm = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	aL = pE & (int64(-1) << (uint(jm) % 64))
	if aL != 0 {
		goto Z
	}
aa:
	jp = 8
	m.StepsLeft = b - 1
	jq = Fn2845(m, jp, jp, 3264)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = jq
	if jq == 0 {
		goto g
	}
	pG = *(*int64)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	e = Fn3269(m, pG, 3520, 1816)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto ab
	}
ac:
	mY = 0
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2))) = uint8(mY)
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = 0
	hx = l0
	aB = d
	gQ = -12
t:
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+56)) >= 1<<48 {
		panic(oob{})
	}
	rA = *(*int64)(unsafe.Add(a, uint64(aB)+48))
	m.StepsLeft = b - 1
	Fn2852(m, rA)
	a = m.M
	b = m.StepsLeft
	aC = hx
	al = aB
	gR = gQ
ad:
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+48)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(al)+40))
	if cA == 0 {
		cE = aC
		e1 = al
		dJ = gR
		goto u
	}
	if guarded {
		if uint64(aC) >= m.MaxMem {
			panic(oob{})
		}
	}
	mE = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+2)) >= 1<<48 {
		panic(oob{})
	}
	rB = int64(*(*uint16)(unsafe.Add(a, uint64(aC))))
	cB = rB & (int64(-1) << (uint(mE) % 64))
	if cB != 0 {
		goto af
	}
ag:
	m.StepsLeft = b - 1
	Fn2852(m, cA)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(al)+40)) = 0
	cE = aC
	e1 = al
	dJ = gR
u:
	du = *(*int64)(unsafe.Add(a, _consts[14]))
	if guarded && uint64(du) >= m.MaxMem || !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+8)) >= 1<<48 {
		panic(oob{})
	}
	rD = *(*int64)(unsafe.Add(a, uint64(du)))
	if rD == 0 {
		hz = e1
		gW = dJ
		goto v
	}
	B = du
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cF = B + 24
	if guarded {
		if uint64(B)+24 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(cE) >= m.MaxMem {
			panic(oob{})
		}
	}
	mG = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+8)) >= 1<<48 {
		panic(oob{})
	}
	cG = *(*int64)(unsafe.Add(a, uint64(cF)))
	if !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+2)) >= 1<<48 {
		panic(oob{})
	}
	rE = int64(*(*uint16)(unsafe.Add(a, uint64(cE))))
	cH = rE & (int64(-1) << (uint(mG) % 64))
	if cH == 0 {
		mJ = cG
		goto aj
	}
	pt = base.B2i32(cH&255 == 0)
	if cH&255 == 0 {
		goto ak
	}
	cI = cH
al:
	pu = base.B2i32(cI&15 == 0)
	if cI&15 == 0 {
		goto am
	}
	cJ = cI
an:
	pv = base.B2i32(cJ&3 == 0)
	if cJ&3 == 0 {
		goto ao
	}
	mH = cJ
ap:
	if cH&255 == 0 {
		goto aq
	}
	gU = 0
ar:
	if cI&15 == 0 {
		goto as
	}
	gV = gU
at:
	if cJ&3 == 0 {
		goto au
	}
	i6 = gV
av:
	i7 = base.I32_wrap_i64(mH)&1 | i6 ^ 1
	Q = base.I64_extend_i32_u(i7)
	if cG != 0 {
		goto aw
	}
ax:
	if !guarded && uint64(B+32)|(m.MemSize.Load()-uint64(B+32+8)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int64)(unsafe.Add(a, uint64(B+32)))
	if dw != 0 {
		goto ay
	}
az:
	if !guarded && uint64(B+40)|(m.MemSize.Load()-uint64(B+40+8)) >= 1<<48 {
		panic(oob{})
	}
	dx = *(*int64)(unsafe.Add(a, uint64(B+40)))
	if dx != 0 {
		goto aA
	}
aB:
	if uint32(i7) < 15 {
		mG = Q + 1
		goto ai
	}
	rI = *(*int64)(unsafe.Add(a, uint64(cF)))
	mJ = rI
aj:
	m.StepsLeft = b - 1
	Fn2852(m, mJ)
	a = m.M
	b = m.StepsLeft
	e8 = 0
	*(*int64)(unsafe.Add(a, uint64(cF))) = e8
	e9 = B + 32
	if !guarded && uint64(e9)|(m.MemSize.Load()-uint64(e9+8)) >= 1<<48 {
		panic(oob{})
	}
	rJ = *(*int64)(unsafe.Add(a, uint64(e9)))
	m.StepsLeft = b - 1
	Fn2852(m, rJ)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(e9))) = e8
	fa = B + 40
	if !guarded && uint64(fa)|(m.MemSize.Load()-uint64(fa+8)) >= 1<<48 {
		panic(oob{})
	}
	rK = *(*int64)(unsafe.Add(a, uint64(fa)))
	m.StepsLeft = b - 1
	Fn2852(m, rK)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(fa))) = e8
	fb = B + 56
	if !guarded && uint64(fb)|(m.MemSize.Load()-uint64(fb+8)) >= 1<<48 {
		panic(oob{})
	}
	rL = *(*int64)(unsafe.Add(a, uint64(fb)))
	if rL != e8 {
		B = fb
		goto ah
	}
	hz = e1
	gW = dJ
v:
	m.G0 = hz - -64
	m.StepsLeft = b
	return gW
V:
	ja = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 3093, ja, ja)
	a = m.M
	b = m.StepsLeft
	mL = 0
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2))) = uint8(mL)
	hz = d
	gW = -12
	goto v
a:
	po = aE & 1
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2))) = uint8(po)
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+64)) >= 1<<48 {
		panic(oob{})
	}
	X = *(*int64)(unsafe.Add(a, uint64(G)+56))
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+4)) >= 1<<48 {
		panic(oob{})
	}
	pp = *(*int32)(unsafe.Add(a, uint64(X)))
	if pp != 0 {
		hx = aA
		aB = G
		gQ = ao
		goto t
	}
	if !guarded && uint64(X+1800)|(m.MemSize.Load()-uint64(X+1800+8)) >= 1<<48 {
		panic(oob{})
	}
	ry = *(*int64)(unsafe.Add(a, uint64(X+1800)))
	m.StepsLeft = b - 1
	Fn3244(m, ry)
	a = m.M
	b = m.StepsLeft
	rz = *(*int64)(unsafe.Add(a, uint64(X+104)))
	m.StepsLeft = b - 1
	Fn3244(m, rz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3244(m, X)
	a = m.M
	b = m.StepsLeft
	hx = aA
	aB = G
	gQ = ao
	goto t
w:
	mD = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 3142, mD, mD)
	a = m.M
	b = m.StepsLeft
	aA = l0
	G = d
	ao = -12
	aE = fc
	goto a
d:
	mw = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	if mw == 0 {
		goto aC
	}
	rq = *(*int64)(unsafe.Add(a, uint64(d)+56))
	cv = mw
	iX = 0
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pe = base.B2i32(cv&255 == 0)
	if cv&255 == 0 {
		goto aE
	}
	cw = cv
aF:
	pf = base.B2i32(cw&15 == 0)
	if cw&15 == 0 {
		goto aG
	}
	cx = cw
aH:
	pg = base.B2i32(cx&3 == 0)
	if cx&3 == 0 {
		goto aI
	}
	mx = cx
aJ:
	if cv&255 == 0 {
		goto aK
	}
	gL = 0
aL:
	if cw&15 == 0 {
		goto aM
	}
	gM = gL
aN:
	if cx&3 == 0 {
		goto aO
	}
	iY = gM
aP:
	gN = base.I32_wrap_i64(mx)&1 | iY ^ 1
	my = base.I64_extend_i32_u(gN)
	ds = my<<3 + 11969776
	if guarded && uint64(ds) >= m.MaxMem || !guarded && uint64(ds)|(m.MemSize.Load()-uint64(ds+8)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int64)(unsafe.Add(a, uint64(ds)))
	if guarded && uint64(cy+g) >= m.MaxMem || !guarded && uint64(cy+g)|(m.MemSize.Load()-uint64(cy+g+8)) >= 1<<48 {
		panic(oob{})
	}
	rr = *(*int64)(unsafe.Add(a, uint64(cy+g)))
	m.StepsLeft = b - 1
	Fn1271(m, rr, rq, gN)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int64)(unsafe.Add(a, uint64(ds)))
	if guarded && uint64(eZ+121808) >= m.MaxMem || !guarded && uint64(eZ+121808)|(m.MemSize.Load()-uint64(eZ+121808+8)) >= 1<<48 {
		panic(oob{})
	}
	mz = *(*int64)(unsafe.Add(a, uint64(eZ+121808)))
	if mz != 0 {
		goto aQ
	}
aR:
	dI = iX
aS:
	if uint32(gN) < 15 {
		goto aT
	}
	gO = dI
	hw = cy + 118912
x:
	if fN != 0 {
		goto aU
	}
aV:
	if gO&1 != 0 {
		goto aW
	}
aX:
	gP = 0
	if hw == 0 {
		aA = l0
		G = d
		ao = gP
		aE = dH
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[16]) {
		panic(oob{})
	}
	pm = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if pm&1 == 0 {
		aA = l0
		G = d
		ao = gP
		aE = dH
		goto a
	}
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = l0
	pn = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*int32)(unsafe.Add(a, uint64(d))) = pn
	rx = m.G0
	mC = 16
	cz = rx - mC
	m.G0 = cz
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cz)+8)) = d
	m.StepsLeft = b - 1
	Fn1424(m, 162526, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = cz + mC
	aA = l0
	G = d
	ao = gP
	aE = dH
	goto a
h:
	mt = 0
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ro = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	cs = ro & (int64(-1) << (uint(mt) % 64))
	if cs == 0 {
		goto d
	}
	pb = base.B2i32(cs&255 == 0)
	if cs&255 == 0 {
		goto aZ
	}
	ct = cs
a0:
	pc = base.B2i32(ct&15 == 0)
	if ct&15 == 0 {
		goto a1
	}
	cu = ct
a2:
	pd = base.B2i32(cu&3 == 0)
	if cu&3 == 0 {
		goto a3
	}
	mu = cu
a4:
	if cs&255 == 0 {
		goto a5
	}
	gJ = 0
a6:
	if ct&15 == 0 {
		goto a7
	}
	gK = gJ
a8:
	if cu&3 == 0 {
		goto a9
	}
	iV = gK
ba:
	iW = base.I32_wrap_i64(mu)&1 | iV ^ 1
	dq = base.I64_extend_i32_u(iW)
	if guarded && uint64(dq<<3+11969776) >= m.MaxMem || !guarded && uint64(dq<<3+11969776)|(m.MemSize.Load()-uint64(dq<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	eY = *(*int64)(unsafe.Add(a, uint64(dq<<3+11969776)))
	if guarded && uint64(eY+g) >= m.MaxMem || !guarded && uint64(eY+g)|(m.MemSize.Load()-uint64(eY+g+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(eY+g)))
	if V != 0 {
		goto bb
	}
bc:
	if uint32(iW) < 15 {
		mt = dq + 1
		goto aY
	}
	goto d
b:
	pa = 0
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2))) = uint8(pa)
	cE = l0
	e1 = d
	dJ = -12
	goto u
W:
	cR = cQ
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cS = cR + 24
	jb = 8
	m.StepsLeft = b - 1
	jc = Fn2845(m, jb, jb, 3264)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(cS) >= m.MaxMem || !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cS))) = jc
	if jc == 0 {
		goto b
	}
	dL = cR + 32
	jd = 8
	m.StepsLeft = b - 1
	je = Fn2845(m, jd, jd, 3264)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(dL)|(m.MemSize.Load()-uint64(dL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dL))) = je
	if je == 0 {
		goto b
	}
	dM = cR + 40
	jf = 8
	m.StepsLeft = b - 1
	jg = Fn2845(m, jf, jf, 3264)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(dM)|(m.MemSize.Load()-uint64(dM+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dM))) = jg
	if jg == 0 {
		goto b
	}
	jh = 0
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pz = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	aF = pz & (int64(-1) << (uint(jh) % 64))
	if aF != 0 {
		goto bf
	}
bg:
	dT = cR + 56
	if !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+8)) >= 1<<48 {
		panic(oob{})
	}
	pD = *(*int64)(unsafe.Add(a, uint64(dT)))
	if pD != 0 {
		cR = dT
		goto bd
	}
	goto X
bf:
	pA = *(*int64)(unsafe.Add(a, _consts[18]))
	m.StepsLeft = b - 1
	ji = Fn3270(m, pA, 3520, 0, 200)
	a = m.M
	b = m.StepsLeft
	if ji == 0 {
		goto b
	}
	mM = base.B2i32(aF&255 == 0)
	if aF&255 == 0 {
		goto bh
	}
	aG = aF
bi:
	mN = base.B2i32(aG&15 == 0)
	if aG&15 == 0 {
		goto bj
	}
	aH = aG
bk:
	mO = base.B2i32(aH&3 == 0)
	if aH&3 == 0 {
		goto bl
	}
	jj = aH
bm:
	if aF&255 == 0 {
		goto bn
	}
	fd = 0
bo:
	if aG&15 == 0 {
		goto bp
	}
	fe = fd
bq:
	if aH&3 == 0 {
		goto br
	}
	hA = fe
bs:
	ff = base.I32_wrap_i64(jj)&1 | hA ^ 1
	jk = base.I64_extend_i32_u(ff)
	aI = jk<<3 + 11969776
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	dN = *(*int64)(unsafe.Add(a, uint64(aI)))
	dO = *(*int64)(unsafe.Add(a, uint64(cS)))
	if guarded && uint64(dN+dO) >= m.MaxMem || !guarded && uint64(dN+dO)|(m.MemSize.Load()-uint64(dN+dO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dN+dO))) = ji
	pB = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	ap = Fn3270(m, pB, 3520, 0, 48)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto b
	}
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap))) = ap
	dP = *(*int64)(unsafe.Add(a, uint64(aI)))
	dQ = *(*int64)(unsafe.Add(a, uint64(dL)))
	if guarded && uint64(dP+dQ) >= m.MaxMem || !guarded && uint64(dP+dQ)|(m.MemSize.Load()-uint64(dP+dQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dP+dQ))) = ap
	pC = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	aJ = Fn3270(m, pC, 3520, 0, 56)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto b
	}
	if guarded && uint64(aJ+44) >= m.MaxMem || !guarded && uint64(aJ+44)|(m.MemSize.Load()-uint64(aJ+44+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aJ+44))) = ff
	dR = *(*int64)(unsafe.Add(a, uint64(aI)))
	dS = *(*int64)(unsafe.Add(a, uint64(dM)))
	if guarded && uint64(dR+dS) >= m.MaxMem || !guarded && uint64(dR+dS)|(m.MemSize.Load()-uint64(dR+dS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dR+dS))) = aJ
	if uint32(ff) < 15 {
		jh = jk + 1
		goto be
	}
	goto bg
bh:
	aG = int64(uint64(aF) >> 8)
	goto bi
bj:
	aH = int64(uint64(aG) >> 4)
	goto bk
bl:
	jj = int64(uint64(aH) >> 2)
	goto bm
bn:
	fd = 8
	goto bo
bp:
	fe = fd | 4
	goto bq
br:
	hA = fe | 2
	goto bs
g:
	o9 = 0
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l2))) = uint8(o9)
	aC = l0
	al = d
	gR = -12
	goto ad
Z:
	pF = *(*int64)(unsafe.Add(a, _consts[20]))
	m.StepsLeft = b - 1
	jn = Fn3270(m, pF, 3520, 0, 32)
	a = m.M
	b = m.StepsLeft
	if jn == 0 {
		goto g
	}
	mP = base.B2i32(aL&255 == 0)
	if aL&255 == 0 {
		goto bt
	}
	aM = aL
bu:
	mQ = base.B2i32(aM&15 == 0)
	if aM&15 == 0 {
		goto bv
	}
	aN = aM
bw:
	mR = base.B2i32(aN&3 == 0)
	if aN&3 == 0 {
		goto bx
	}
	jo = aN
by:
	if aL&255 == 0 {
		goto bz
	}
	fg = 0
bA:
	if aM&15 == 0 {
		goto bB
	}
	fh = fg
bC:
	if aN&3 == 0 {
		goto bD
	}
	hB = fh
bE:
	hC = base.I32_wrap_i64(jo)&1 | hB ^ 1
	cT = base.I64_extend_i32_u(hC)
	if guarded && uint64(cT<<3+11969776) >= m.MaxMem || !guarded && uint64(cT<<3+11969776)|(m.MemSize.Load()-uint64(cT<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	dU = *(*int64)(unsafe.Add(a, uint64(cT<<3+11969776)))
	if guarded && uint64(dU+aK) >= m.MaxMem || !guarded && uint64(dU+aK)|(m.MemSize.Load()-uint64(dU+aK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dU+aK))) = jn
	if uint32(hC) < 15 {
		jm = cT + 1
		goto Y
	}
	goto aa
bt:
	aM = int64(uint64(aL) >> 8)
	goto bu
bv:
	aN = int64(uint64(aM) >> 4)
	goto bw
bx:
	jo = int64(uint64(aN) >> 2)
	goto by
bz:
	fg = 8
	goto bA
bB:
	fh = fg | 4
	goto bC
bD:
	hB = fh | 2
	goto bE
bF:
	*(*int64)(unsafe.Add(a, uint64(d)+56)) = e
	jD = 0
	dy = fc
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = *(*int64)(unsafe.Add(a, _consts[14]))
	pO = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	aU = pO & (int64(-1) << (uint(jD) % 64))
	if aU == 0 {
		fN = dy
		at = ar
		goto bH
	}
	mZ = base.B2i32(aU&255 == 0)
	if aU&255 == 0 {
		goto bI
	}
	aV = aU
bJ:
	m0 = base.B2i32(aV&15 == 0)
	if aV&15 == 0 {
		goto bK
	}
	aW = aV
bL:
	m1 = base.B2i32(aW&3 == 0)
	if aW&3 == 0 {
		goto bM
	}
	jE = aW
bN:
	if aU&255 == 0 {
		goto bO
	}
	fq = 0
bP:
	if aV&15 == 0 {
		goto bQ
	}
	fr = fq
bR:
	if aW&3 == 0 {
		goto bS
	}
	hJ = fr
bT:
	dz = base.I32_wrap_i64(jE)&1 | hJ ^ 1
	dZ = base.I64_extend_i32_u(dz)
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+8)) >= 1<<48 {
		panic(oob{})
	}
	pP = *(*int64)(unsafe.Add(a, uint64(ar)))
	if pP == 0 {
		dE = dy
		goto y
	}
	d0 = dZ<<3 + 11969776
	if guarded {
		if uint64(dZ)*8+uint64(_consts[21]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ar)+24 >= m.MaxMem {
			panic(oob{})
		}
	}
	r = ar
	s = 0
	hK = dy
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(d0)|(m.MemSize.Load()-uint64(d0+8)) >= 1<<48 {
		panic(oob{})
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(d0)))
	d2 = r + 24
	if !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+8)) >= 1<<48 {
		panic(oob{})
	}
	d3 = *(*int64)(unsafe.Add(a, uint64(d2)))
	if guarded && uint64(d1+d3) >= m.MaxMem || !guarded && uint64(d1+d3)|(m.MemSize.Load()-uint64(d1+d3+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(d1+d3)))
	m.StepsLeft = b - 1
	pQ = Fn1978(m)
	a = m.M
	b = m.StepsLeft
	R = c + 192
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int64)(unsafe.Add(a, uint64(r)))
	m.StepsLeft = b - 1
	d4 = m.T0[pR].(func(*base.Module, int64, int32) int64)(m, r, dz)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+2)) >= 1<<48 {
		panic(oob{})
	}
	pS = int64(*(*uint16)(unsafe.Add(a, uint64(d4))))
	pT = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	gY = pS & pT
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R))) = gY
	jF = gY - int64(uint64(gY)>>1)&6148914691236517205
	jG = 3689348814741910323
	jH = int64(uint64(jF)>>2)&jG + jF&jG
	jI = (int64(uint64(jH)>>4) + jH) & 1085102592571150095
	jJ = int64(uint64(jI)>>8) + jI
	jK = int64(uint64(jJ)>>16) + jJ
	jL = (int64(uint64(jK)>>32) + jK) & 255
	jM = *(*int64)(unsafe.Add(a, uint64(r+8)))
	if jM == 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	dA = m.T0[jM].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	if dA&-11137 == 0 {
		dB = dA
		goto i
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[22]) {
		panic(oob{})
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	if m2 != 0 {
		dB = dA
		goto i
	}
	m3 = 1
	*(*uint8)(unsafe.Add(a, _consts[23])) = uint8(m3)
	m.StepsLeft = b - 1
	Fn322(m, 160016, 1955, 162634, 0)
	a = m.M
	b = m.StepsLeft
	dB = dA
i:
	hL = base.I32_wrap_i64(jL)
	pU = 1688504
	jN = *(*int64)(unsafe.Add(a, _consts[24]))
	if jN != pU {
		goto bW
	}
bX:
	pX = 1688504
	pY = *(*int64)(unsafe.Add(a, _consts[24]))
	if pY == pX {
		goto j
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[25]) {
		panic(oob{})
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if m4 != 0 {
		goto j
	}
	m5 = 1
	*(*uint8)(unsafe.Add(a, _consts[26])) = uint8(m5)
	jQ = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 1702, jQ, jQ)
	a = m.M
	b = m.StepsLeft
j:
	hO = 0
bY:
	pZ = 1116544
	p0 = *(*int64)(unsafe.Add(a, _consts[3]))
	p1 = *(*int64)(unsafe.Add(a, _consts[3]))
	if !guarded && uint64(r+48)|(m.MemSize.Load()-uint64(r+48+8)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, uint64(r+48)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+152)) = p2
	w = 0
	*(*int64)(unsafe.Add(a, uint64(c)+144)) = w
	*(*int64)(unsafe.Add(a, uint64(c)+136)) = w
	*(*int64)(unsafe.Add(a, uint64(c)+128)) = w
	*(*int64)(unsafe.Add(a, uint64(c)+120)) = p1
	*(*int64)(unsafe.Add(a, uint64(c)+112)) = w
	*(*int64)(unsafe.Add(a, uint64(c)+104)) = pQ
	hP = 0
	*(*int32)(unsafe.Add(a, uint64(c)+100)) = hP
	*(*int64)(unsafe.Add(a, uint64(c)+92)) = 2199023255808
	*(*int64)(unsafe.Add(a, uint64(c)+84)) = 2199023255552
	*(*int32)(unsafe.Add(a, uint64(c)+80)) = hL
	*(*int64)(unsafe.Add(a, uint64(c)+72)) = p0
	*(*int64)(unsafe.Add(a, uint64(c)+64)) = w
	hQ = hO | dB&11136
	fv = hQ | 4119
	*(*int32)(unsafe.Add(a, uint64(c)+60)) = fv
	*(*int32)(unsafe.Add(a, uint64(c)+56)) = hP
	*(*int64)(unsafe.Add(a, uint64(c)+48)) = w
	*(*int64)(unsafe.Add(a, uint64(c)+40)) = 502511173648
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = base.I64_extend_i32_s(hL << 1)
	*(*int64)(unsafe.Add(a, uint64(c)+24)) = base.I64_extend32_s(jL)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = w
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = s
	*(*int64)(unsafe.Add(a, uint64(c))) = w
	*(*int64)(unsafe.Add(a, uint64(c+184))) = w
	*(*int64)(unsafe.Add(a, uint64(c+176))) = w
	*(*int64)(unsafe.Add(a, uint64(c+168))) = w
	jR = c + 160
	*(*int64)(unsafe.Add(a, uint64(jR))) = w
	hR = 160
	if hQ&hR != hR {
		dD = fv
		goto z
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[26]) {
		panic(oob{})
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	if m6 != 0 {
		dD = fv
		goto z
	}
	m7 = 1
	*(*uint8)(unsafe.Add(a, _consts[22])) = uint8(m7)
	m.StepsLeft = b - 1
	Fn322(m, 160016, 1997, 162674, 0)
	a = m.M
	b = m.StepsLeft
	m8 = *(*int32)(unsafe.Add(a, uint64(c)+60))
	dD = m8
z:
	if dD&128 != 0 {
		goto bZ
	}
	if dD&512 != 0 {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint64(c)+48)) = 1
A:
	*(*int64)(unsafe.Add(a, uint64(jR))) = d2
	if s == 0 {
		goto B
	}
	if guarded && uint64(s - -64) >= m.MaxMem || !guarded && uint64(s - -64)|(m.MemSize.Load()-uint64(s - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	m9 = *(*int32)(unsafe.Add(a, uint64(s - -64)))
	fw = m9 + 1
	*(*int32)(unsafe.Add(a, uint64(c)+64)) = fw
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = c
	p3 = 11825220
	if !guarded && m.MemSize.Load() < uint64(_consts[27]) {
		panic(oob{})
	}
	hS = *(*int32)(unsafe.Add(a, _consts[28]))
	if fw < hS {
		goto b1
	}
	hT = fw
b2:
	*(*int32)(unsafe.Add(a, _consts[28])) = hT
	aX = s + 192
	if !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+2)) >= 1<<48 {
		panic(oob{})
	}
	p4 = int64(*(*uint16)(unsafe.Add(a, uint64(aX))))
	p5 = int64(*(*uint16)(unsafe.Add(a, uint64(R))))
	if p4&(p5^65535) == 0 {
		goto B
	}
	jS = 0
	p6 = m.G0
	jT = 16
	aY = p6 - jT
	m.G0 = aY
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY)+8)) = jS
	m.StepsLeft = b - 1
	Fn1424(m, 162553, jS)
	a = m.M
	b = m.StepsLeft
	m.G0 = aY + jT
	p7 = *(*int64)(unsafe.Add(a, uint64(s+152)))
	p8 = *(*int64)(unsafe.Add(a, uint64(c)+152))
	*(*int64)(unsafe.Add(a, uint64(d)+24)) = p8
	*(*int64)(unsafe.Add(a, uint64(d)+16)) = p7
	jU = 16
	jV = i9 + -48
	p9 = m.G0
	aZ = p9 - jU
	m.G0 = aZ
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ)+8)) = jV
	m.StepsLeft = b - 1
	Fn1424(m, 162582, jV)
	a = m.M
	b = m.StepsLeft
	m.G0 = aZ + jU
	if !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	qa = *(*int64)(unsafe.Add(a, uint64(aX)))
	qb = *(*int64)(unsafe.Add(a, uint64(R)))
	*(*int64)(unsafe.Add(a, uint64(R))) = qa | qb
B:
	if l1 == 0 {
		goto b3
	}
	hU = *(*int32)(unsafe.Add(a, uint64(c)+60))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+4)) >= 1<<48 {
		panic(oob{})
	}
	hV = *(*int32)(unsafe.Add(a, uint64(l1)))
	if 0 <= hV {
		fy = hU
		hX = hV
		goto b4
	}
	fx = hU
b5:
	hW = *(*int32)(unsafe.Add(a, _consts[29]))
	if hW < 0 {
		fz = fx
		goto C
	}
	fy = fx
	hX = hW
b4:
	nb = *(*int32)(unsafe.Add(a, uint64(c)+64))
	if nb < hX {
		fz = fy
		goto C
	}
	hY = fy & -10
	*(*int32)(unsafe.Add(a, uint64(c)+60)) = hY
	fz = hY
C:
	qc = *(*int64)(unsafe.Add(a, _consts[14]))
	if qc == r {
		goto b6
	}
b7:
	fA = base.B2i32(fz&32|hK != 0)
	qd = int64(*(*uint16)(unsafe.Add(a, uint64(R))))
	qe = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	if qd^qe == 0 {
		dE = fA
		goto y
	}
	d7 = r + 56
	if !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+8)) >= 1<<48 {
		panic(oob{})
	}
	qf = *(*int64)(unsafe.Add(a, uint64(d7)))
	if qf != 0 {
		r = d7
		s = c
		hK = fA
		goto bU
	}
	dE = fA
y:
	ab = dZ << 3
	if guarded && uint64(ab+11969776) >= m.MaxMem || !guarded && uint64(ab+11969776)|(m.MemSize.Load()-uint64(ab+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qg = *(*int64)(unsafe.Add(a, uint64(ab+11969776)))
	cW = qg + 91584
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+4)) >= 1<<48 {
		panic(oob{})
	}
	nc = *(*int32)(unsafe.Add(a, uint64(cW)))
	if nc == -1 {
		goto b8
	}
b9:
	if uint32(dz) < 15 {
		jD = dZ + 1
		dy = dE
		goto bG
	}
	qh = *(*int64)(unsafe.Add(a, _consts[14]))
	fN = dE
	at = qh
bH:
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	qi = *(*int64)(unsafe.Add(a, uint64(at)))
	if qi != 0 {
		goto ca
	}
cb:
	ka = 0
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qr = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	be = qr & (int64(-1) << (uint(ka) % 64))
	if be != 0 {
		goto cd
	}
ce:
	g = *(*int64)(unsafe.Add(a, uint64(d)+48))
	lB = 0
	am = 0
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qZ = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	b1 = qZ & (int64(-1) << (uint(lB) % 64))
	if b1 != 0 {
		goto cg
	}
	dH = am
ch:
	oK = *(*int32)(unsafe.Add(a, _consts[11]))
	iI = oK - 1
	if 0 <= iI {
		goto ci
	}
cj:
	mi = 0
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rj = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	cn = rj & (int64(-1) << (uint(mi) % 64))
	if cn == 0 {
		goto d
	}
	o0 = base.B2i32(cn&255 == 0)
	if cn&255 == 0 {
		goto cl
	}
	co = cn
cm:
	o1 = base.B2i32(co&15 == 0)
	if co&15 == 0 {
		goto cn
	}
	cp = co
co:
	o2 = base.B2i32(cp&3 == 0)
	if cp&3 == 0 {
		goto cp
	}
	mj = cp
cq:
	if cn&255 == 0 {
		goto cr
	}
	gH = 0
cs:
	if co&15 == 0 {
		goto ct
	}
	gI = gH
cu:
	if cp&3 == 0 {
		goto cv
	}
	iS = gI
cw:
	aD = base.I32_wrap_i64(mj)&1 | iS ^ 1
	do = base.I64_extend_i32_u(aD)
	if guarded && uint64(do<<3+11969776) >= m.MaxMem || !guarded && uint64(do<<3+11969776)|(m.MemSize.Load()-uint64(do<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	eX = *(*int64)(unsafe.Add(a, uint64(do<<3+11969776)))
	if guarded && uint64(eX+g) >= m.MaxMem || !guarded && uint64(eX+g)|(m.MemSize.Load()-uint64(eX+g+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(eX+g)))
	if u == 0 {
		goto h
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	o3 = *(*int32)(unsafe.Add(a, _consts[30]))
	iT = o3 + 1
	if iT < 0 {
		goto h
	}
	m.StepsLeft = b - 1
	hu = Fn3266(m, base.I64_extend_i32_u(iT)<<2, 3520, 0)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto h
	}
	F = u
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int64)(unsafe.Add(a, uint64(F)))
	if cq != 0 {
		goto cy
	}
cz:
	if !guarded && uint64(F+61)|(m.MemSize.Load()-uint64(F+61+1)) >= 1<<48 {
		panic(oob{})
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint64(F+61))))
	if o5&2 != 0 {
		goto cA
	}
	m.StepsLeft = b - 1
	Fn3244(m, hu)
	a = m.M
	b = m.StepsLeft
cB:
	if uint32(aD) < 15 {
		mi = do + 1
		goto ck
	}
	goto d
ab:
	aq = 0
	if guarded && uint64(e+176) >= m.MaxMem || !guarded && uint64(e+176)|(m.MemSize.Load()-uint64(e+176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+176))) = aq
	if guarded && uint64(e+48) >= m.MaxMem || !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+48))) = aq
	if guarded && uint64(e+32) >= m.MaxMem || !guarded && uint64(e+32)|(m.MemSize.Load()-uint64(e+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+32))) = aq
	if guarded && uint64(e+24) >= m.MaxMem || !guarded && uint64(e+24)|(m.MemSize.Load()-uint64(e+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+24))) = aq
	*(*int32)(unsafe.Add(a, uint64(e+160))) = -1
	fi = 0
	*(*int32)(unsafe.Add(a, uint64(e+152))) = fi
	*(*int64)(unsafe.Add(a, uint64(e+144))) = aq
	*(*int64)(unsafe.Add(a, uint64(e+136))) = 803
	*(*int64)(unsafe.Add(a, uint64(e+128))) = 8
	*(*int64)(unsafe.Add(a, uint64(e+120))) = aq
	*(*int64)(unsafe.Add(a, uint64(e+112))) = aq
	aa = e - -64
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aa))) = fi
	hD = *(*int32)(unsafe.Add(a, _consts[31]))
	if hD < fi {
		goto cC
	}
	pH = int64(*(*int32)(unsafe.Add(a, _consts[32])))
	jr = 1000
	m.StepsLeft = b - 1
	pI = Fn933(m, pH*jr, base.I64_extend_i32_u(hD)*jr)
	a = m.M
	b = m.StepsLeft
	js = pI
cD:
	if !guarded && uint64(aa+16)|(m.MemSize.Load()-uint64(aa+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa+16))) = 0
	*(*int64)(unsafe.Add(a, uint64(aa+8))) = js
	jt = 0
	*(*int64)(unsafe.Add(a, uint64(e+88))) = jt
	ju = e + 104
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	pJ = int64(*(*uint32)(unsafe.Add(a, _consts[11])))
	m.StepsLeft = b - 1
	jv = Fn3267(m, pJ<<4, 3520)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(ju))) = jv
	if jv == jt {
		goto cE
	}
	jw = 0
	*(*int64)(unsafe.Add(a, uint64(e+96))) = jw
	jx = jw
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = int64(*(*uint16)(unsafe.Add(a, _consts[33])))
	aO = pK & (int64(-1) << (uint(jx) % 64))
	if aO == 0 {
		goto cG
	}
	dV = *(*int64)(unsafe.Add(a, uint64(ju)))
	mS = base.B2i32(aO&255 == 0)
	if aO&255 == 0 {
		goto cH
	}
	aP = aO
cI:
	mT = base.B2i32(aP&15 == 0)
	if aP&15 == 0 {
		goto cJ
	}
	aQ = aP
cK:
	mU = base.B2i32(aQ&3 == 0)
	if aQ&3 == 0 {
		goto cL
	}
	jy = aQ
cM:
	if aO&255 == 0 {
		goto cN
	}
	fj = 0
cO:
	if aP&15 == 0 {
		goto cP
	}
	fk = fj
cQ:
	if aQ&3 == 0 {
		goto cR
	}
	hE = fk
cS:
	hF = base.I32_wrap_i64(jy)&1 | hE ^ 1
	cU = base.I64_extend_i32_u(hF)
	if guarded && uint64(dV+cU<<4+12) >= m.MaxMem || !guarded && uint64(dV+cU<<4+12)|(m.MemSize.Load()-uint64(dV+cU<<4+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dV+cU<<4+12))) = -1
	if uint32(hF) < 15 {
		jx = cU + 1
		goto cF
	}
	fl = 0
D:
	if fl == 0 {
		goto cT
	}
cU:
	m.StepsLeft = b - 1
	Fn3244(m, e)
	a = m.M
	b = m.StepsLeft
	goto ac
cC:
	js = -1
	goto cD
cE:
	fl = -12
	goto D
cG:
	fl = 0
	goto D
cH:
	aP = int64(uint64(aO) >> 8)
	goto cI
cJ:
	aQ = int64(uint64(aP) >> 4)
	goto cK
cL:
	jy = int64(uint64(aQ) >> 2)
	goto cM
cN:
	fj = 8
	goto cO
cP:
	fk = fj | 4
	goto cQ
cR:
	hE = fk | 2
	goto cS
cT:
	if guarded {
		if uint64(e)+192 >= m.MaxMem {
			panic(oob{})
		}
	}
	dW = -1600
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = e + 184 + dW
	jz = 0
	if !guarded && uint64(j+1608)|(m.MemSize.Load()-uint64(j+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+1608))) = jz
	hG = 0
	if guarded && uint64(j+1600) >= m.MaxMem || !guarded && uint64(j+1600)|(m.MemSize.Load()-uint64(j+1600+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j+1600))) = hG
	if base.B2i32(dW == jz) == hG {
		goto cW
	}
	dX = e + 1800
	pL = int64(*(*uint32)(unsafe.Add(a, _consts[11])))
	m.StepsLeft = b - 1
	jA = Fn3267(m, pL<<2, 3520)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dX))) = jA
	if jA == 0 {
		goto cX
	}
	jB = 0
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = int64(*(*uint16)(unsafe.Add(a, _consts[33])))
	aR = pM & (int64(-1) << (uint(jB) % 64))
	if aR == 0 {
		goto cZ
	}
	dY = *(*int64)(unsafe.Add(a, uint64(dX)))
	mV = base.B2i32(aR&255 == 0)
	if aR&255 == 0 {
		goto c0
	}
	aS = aR
c1:
	mW = base.B2i32(aS&15 == 0)
	if aS&15 == 0 {
		goto c2
	}
	aT = aS
c3:
	mX = base.B2i32(aT&3 == 0)
	if aT&3 == 0 {
		goto c4
	}
	jC = aT
c5:
	if aR&255 == 0 {
		goto c6
	}
	fn = 0
c7:
	if aS&15 == 0 {
		goto c8
	}
	fo = fn
c9:
	if aT&3 == 0 {
		goto da
	}
	hH = fo
db:
	hI = base.I32_wrap_i64(jC)&1 | hH ^ 1
	cV = base.I64_extend_i32_u(hI)
	if guarded && uint64(dY+cV<<2) >= m.MaxMem || !guarded && uint64(dY+cV<<2)|(m.MemSize.Load()-uint64(dY+cV<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dY+cV<<2))) = -1
	if uint32(hI) < 15 {
		jB = cV + 1
		goto cY
	}
	fp = 0
E:
	if fp == 0 {
		goto bF
	}
	pN = *(*int64)(unsafe.Add(a, uint64(e+104)))
	m.StepsLeft = b - 1
	Fn3244(m, pN)
	a = m.M
	b = m.StepsLeft
	goto cU
cW:
	fm = 0
	if !guarded && uint64(j+1616)|(m.MemSize.Load()-uint64(j+1616+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j+1616))) = fm
	if !guarded && uint64(j+1632)|(m.MemSize.Load()-uint64(j+1632+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j+1632))) = fm
	gX = 0
	*(*int64)(unsafe.Add(a, uint64(j+1624))) = gX
	if !guarded && uint64(j+1640)|(m.MemSize.Load()-uint64(j+1640+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+1640))) = gX
	if !guarded && uint64(j+1656)|(m.MemSize.Load()-uint64(j+1656+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+1656))) = gX
	*(*int32)(unsafe.Add(a, uint64(j+1648))) = fm
	dW = dW - -64
	goto cV
cX:
	fp = -12
	goto E
cZ:
	fp = 0
	goto E
c0:
	aS = int64(uint64(aR) >> 8)
	goto c1
c2:
	aT = int64(uint64(aS) >> 4)
	goto c3
c4:
	jC = int64(uint64(aT) >> 2)
	goto c5
c6:
	fn = 8
	goto c7
c8:
	fo = fn | 4
	goto c9
da:
	hH = fo | 2
	goto db
bI:
	aV = int64(uint64(aU) >> 8)
	goto bJ
bK:
	aW = int64(uint64(aV) >> 4)
	goto bL
bM:
	jE = int64(uint64(aW) >> 2)
	goto bN
bO:
	fq = 8
	goto bP
bQ:
	fr = fq | 4
	goto bR
bS:
	hJ = fr | 2
	goto bT
bV:
	dB = 0
	goto i
dc:
	if dC <= 1 {
		goto j
	}
	if fu != 0 {
		goto dd
	}
	hN = 96
de:
	hO = hN
	goto bY
bW:
	pV = int64(*(*uint16)(unsafe.Add(a, uint64(R))))
	hM = 0
	S = jN
	fs = hM
	ft = hM
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(S+40) >= m.MaxMem || !guarded && uint64(S+40)|(m.MemSize.Load()-uint64(S+40+8)) >= 1<<48 {
		panic(oob{})
	}
	jO = *(*int64)(unsafe.Add(a, uint64(S+40)))
	if pV&jO != 0 {
		goto dg
	}
	pW = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	dC = fs
	fu = ft + base.B2i32(jO&pW != 0)
dh:
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	jP = *(*int64)(unsafe.Add(a, uint64(S)))
	if jP != 1688504 {
		S = jP
		fs = dC
		ft = fu
		goto df
	}
	if dC != 0 {
		goto dc
	}
	goto bX
dg:
	dC = fs + 1
	fu = ft
	goto dh
dd:
	hN = 32
	goto de
bZ:
	*(*int32)(unsafe.Add(a, uint64(c)+44)) = 110
	goto A
b0:
	*(*int64)(unsafe.Add(a, uint64(c)+44)) = 4294967413
	goto A
b1:
	hT = hS
	goto b2
b3:
	na = *(*int32)(unsafe.Add(a, uint64(c)+60))
	fx = na
	goto b5
b6:
	d5 = *(*int64)(unsafe.Add(a, uint64(d0)))
	d6 = *(*int64)(unsafe.Add(a, uint64(d)+48))
	if guarded && uint64(d5+d6) >= m.MaxMem || !guarded && uint64(d5+d6)|(m.MemSize.Load()-uint64(d5+d6+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d5+d6))) = c
	goto b7
b8:
	if guarded && uint64(ab+141384) >= m.MaxMem || !guarded && uint64(ab+141384)|(m.MemSize.Load()-uint64(ab+141384+2)) >= 1<<48 {
		panic(oob{})
	}
	as = int64(*(*uint16)(unsafe.Add(a, uint64(ab+141384))))
	if as == 0 {
		goto di
	}
	nd = base.B2i32(as&255 == 0)
	if as&255 == 0 {
		goto dj
	}
	a0 = as
dk:
	ne = base.B2i32(a0&15 == 0)
	if a0&15 == 0 {
		goto dl
	}
	a1 = a0
dm:
	nf = base.B2i32(a1&3 == 0)
	if a1&3 == 0 {
		goto dn
	}
	jW = a1
do:
	if as&255 == 0 {
		goto dp
	}
	fB = 0
dq:
	if a0&15 == 0 {
		goto dr
	}
	fC = fB
ds:
	if a1&3 == 0 {
		goto dt
	}
	hZ = fC
du:
	fD = base.I32_wrap_i64(jW)&1 | hZ ^ 1
dv:
	fE = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(fD) < uint32(fE) {
		goto dw
	}
dx:
	if !guarded && m.MemSize.Load() < uint64(_consts[34]) {
		panic(oob{})
	}
	cX = *(*int64)(unsafe.Add(a, _consts[35]))
	jY = cX | -65536
	if jY == -1 {
		goto dy
	}
	jZ = jY ^ -1
	a5 = 255
	nj = base.B2i32(cX&a5 == a5)
	if cX&a5 == a5 {
		goto dz
	}
	a6 = jZ
dA:
	nk = base.B2i32(a6&15 == 0)
	if a6&15 == 0 {
		goto dB
	}
	a7 = a6
dC:
	nl = base.B2i32(a7&3 == 0)
	if a7&3 == 0 {
		goto dD
	}
	j0 = a7
dE:
	if cX&a5 == a5 {
		goto dF
	}
	fH = 0
dG:
	if a6&15 == 0 {
		goto dH
	}
	fI = fH
dI:
	if a7&3 == 0 {
		goto dJ
	}
	h2 = fI
dK:
	dG = base.I32_wrap_i64(j0)&1 | h2 ^ 1
dL:
	if uint32(fE) <= uint32(dG) {
		fM = -1
		goto F
	}
	j1 = int64(1)<<(uint(base.I64_extend_i32_u(dG))%64) | cX
	*(*int64)(unsafe.Add(a, _consts[35])) = j1
	cY = j1 & 65535
	if cY == 0 {
		goto dM
	}
	nm = base.B2i32(uint64(cY) < 256)
	if uint64(cY) < 256 {
		goto dN
	}
	fJ = 15
dO:
	if uint64(cY) < 256 {
		goto dP
	}
	j2 = 48
dQ:
	cZ = cY << (uint(j2) % 64)
	nn = base.B2i32(uint64(cZ) < 1152921504606846976)
	if uint64(cZ) < 1152921504606846976 {
		goto dR
	}
	fK = fJ
dS:
	if uint64(cZ) < 1152921504606846976 {
		goto dT
	}
	a8 = cZ
dU:
	no = base.B2i32(uint64(a8) < 4611686018427387904)
	if uint64(a8) < 4611686018427387904 {
		goto dV
	}
	h3 = fK
dW:
	if uint64(a8) < 4611686018427387904 {
		goto dX
	}
	j3 = a8
dY:
	fL = h3 - base.B2i32(0 <= j3)
dZ:
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	np = *(*int32)(unsafe.Add(a, _consts[30]))
	if np < fL {
		goto d0
	}
d1:
	fM = dG
F:
	*(*int32)(unsafe.Add(a, uint64(cW))) = fM
	goto b9
di:
	fD = 16
	goto dv
dj:
	a0 = int64(uint64(as) >> 8)
	goto dk
dl:
	a1 = int64(uint64(a0) >> 4)
	goto dm
dn:
	jW = int64(uint64(a1) >> 2)
	goto do
dp:
	fB = 8
	goto dq
dr:
	fC = fB | 4
	goto ds
dt:
	hZ = fC | 2
	goto du
dw:
	Z = fD
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z != dz {
		goto d3
	}
d4:
	if 14 < uint32(Z) {
		dF = 16
		goto G
	}
	a2 = as & 65534 & (int64(-1) << (uint(base.I64_extend_i32_u(Z+1)) % 64))
	if a2 == 0 {
		dF = 16
		goto G
	}
	ng = base.B2i32(a2&254 == 0)
	if a2&254 == 0 {
		goto d5
	}
	a3 = a2
d6:
	nh = base.B2i32(a3&15 == 0)
	if a3&15 == 0 {
		goto d7
	}
	a4 = a3
d8:
	ni = base.B2i32(a4&3 == 0)
	if a4&3 == 0 {
		goto d9
	}
	jX = a4
ea:
	if a2&254 == 0 {
		goto eb
	}
	fF = 0
ec:
	if a3&15 == 0 {
		goto ed
	}
	fG = fF
ee:
	if a4&3 == 0 {
		goto ef
	}
	h1 = fG
eg:
	dF = base.I32_wrap_i64(jX)&1 | h1 ^ 1
G:
	if uint32(dF) < uint32(fE) {
		Z = dF
		goto d2
	}
	goto dx
d3:
	if guarded && uint64(base.I64_extend_i32_u(Z)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(Z)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(Z)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(Z)<<3+11969776)))
	if guarded && uint64(d8+91584) >= m.MaxMem || !guarded && uint64(d8+91584)|(m.MemSize.Load()-uint64(d8+91584+4)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int32)(unsafe.Add(a, uint64(d8+91584)))
	if h0 != -1 {
		fM = h0
		goto F
	}
	goto d4
d5:
	a3 = int64(uint64(a2) >> 8)
	goto d6
d7:
	a4 = int64(uint64(a3) >> 4)
	goto d8
d9:
	jX = int64(uint64(a4) >> 2)
	goto ea
eb:
	fF = 8
	goto ec
ed:
	fG = fF | 4
	goto ee
ef:
	h1 = fG | 2
	goto eg
dy:
	dG = 16
	goto dL
dz:
	a6 = int64(uint64(jZ) >> 8)
	goto dA
dB:
	a7 = int64(uint64(a6) >> 4)
	goto dC
dD:
	j0 = int64(uint64(a7) >> 2)
	goto dE
dF:
	fH = 8
	goto dG
dH:
	fI = fH | 4
	goto dI
dJ:
	h2 = fI | 2
	goto dK
dM:
	fL = 16
	goto dZ
dN:
	fJ = 7
	goto dO
dP:
	j2 = 56
	goto dQ
dR:
	fK = fJ - 4
	goto dS
dT:
	a8 = cZ << 4
	goto dU
dV:
	h3 = fK - 2
	goto dW
dX:
	j3 = a8 << 2
	goto dY
d0:
	*(*int32)(unsafe.Add(a, _consts[30])) = fL
	goto d1
ca:
	if guarded {
		if uint64(at)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	x = at
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(x+8)|(m.MemSize.Load()-uint64(x+8+8)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int64)(unsafe.Add(a, uint64(x+8)))
	if j4 != 0 {
		goto ei
	}
ej:
	gZ = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[36]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[37])) = gZ
	*(*int64)(unsafe.Add(a, _consts[34])) = gZ
	j5 = gZ
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qj = int64(*(*uint16)(unsafe.Add(a, uint64(l0))))
	a9 = qj & (int64(-1) << (uint(j5) % 64))
	if a9 == 0 {
		goto H
	}
	nr = base.B2i32(a9&255 == 0)
	if a9&255 == 0 {
		goto el
	}
	ba = a9
em:
	ns = base.B2i32(ba&15 == 0)
	if ba&15 == 0 {
		goto en
	}
	bb = ba
eo:
	nt = base.B2i32(bb&3 == 0)
	if bb&3 == 0 {
		goto ep
	}
	j6 = bb
eq:
	if a9&255 == 0 {
		goto er
	}
	fO = 0
es:
	if ba&15 == 0 {
		goto et
	}
	fP = fO
eu:
	if bb&3 == 0 {
		goto ev
	}
	h4 = fP
ew:
	fQ = base.I32_wrap_i64(j6)&1 | h4 ^ 1
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	qk = *(*int64)(unsafe.Add(a, uint64(x)))
	m.StepsLeft = b - 1
	c0 = m.T0[qk].(func(*base.Module, int64, int32) int64)(m, x, fQ)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(c0) >= m.MaxMem || !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+8)) >= 1<<48 {
		panic(oob{})
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(c0)))
	d9 = c1 & 65535
	if d9 == 0 {
		goto ex
	}
	nu = base.B2i32(c1&255 == 0)
	if c1&255 == 0 {
		goto ey
	}
	bc = d9
ez:
	nv = base.B2i32(bc&15 == 0)
	if bc&15 == 0 {
		goto eA
	}
	bd = bc
eB:
	nw = base.B2i32(bd&3 == 0)
	if bd&3 == 0 {
		goto eC
	}
	j7 = bd
eD:
	if c1&255 == 0 {
		goto eE
	}
	fR = 0
eF:
	if bc&15 == 0 {
		goto eG
	}
	fS = fR
eH:
	if bd&3 == 0 {
		goto eI
	}
	h5 = fS
eJ:
	fT = base.I32_wrap_i64(j7)&1 | h5 ^ 1
eK:
	j8 = int64(1) << (uint(base.I64_extend_i32_u(fT)) % 64)
	ql = *(*int64)(unsafe.Add(a, _consts[37]))
	if j8&ql != 0 {
		goto eL
	}
	j9 = *(*int64)(unsafe.Add(a, _consts[34]))
	if j9&d9 != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = c1 | j9
	qp = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, _consts[37])), base.Ui64(j8)))
eM:
	if uint32(fQ) < 15 {
		j5 = base.I64_extend_i32_u(fQ) + 1
		goto ek
	}
H:
	eb = x + 56
	if !guarded && uint64(eb)|(m.MemSize.Load()-uint64(eb+8)) >= 1<<48 {
		panic(oob{})
	}
	qq = *(*int64)(unsafe.Add(a, uint64(eb)))
	if qq != 0 {
		x = eb
		goto eh
	}
	goto cb
ei:
	m.StepsLeft = b - 1
	nq = m.T0[j4].(func(*base.Module) int32)(m)
	a = m.M
	b = m.StepsLeft
	if nq&8192 != 0 {
		goto H
	}
	goto ej
el:
	ba = int64(uint64(a9) >> 8)
	goto em
en:
	bb = int64(uint64(ba) >> 4)
	goto eo
ep:
	j6 = int64(uint64(bb) >> 2)
	goto eq
er:
	fO = 8
	goto es
et:
	fP = fO | 4
	goto eu
ev:
	h4 = fP | 2
	goto ew
ex:
	fT = 16
	goto eK
ey:
	bc = int64(uint64(d9) >> 8)
	goto ez
eA:
	bd = int64(uint64(bc) >> 4)
	goto eB
eC:
	j7 = int64(uint64(bd) >> 2)
	goto eD
eE:
	fR = 8
	goto eF
eG:
	fS = fR | 4
	goto eH
eI:
	h5 = fS | 2
	goto eJ
eL:
	qm = *(*int64)(unsafe.Add(a, uint64(x)))
	m.StepsLeft = b - 1
	ea = m.T0[qm].(func(*base.Module, int64, int32) int64)(m, x, fT)
	a = m.M
	b = m.StepsLeft
	qn = int64(*(*uint16)(unsafe.Add(a, uint64(c0))))
	if guarded && uint64(ea) >= m.MaxMem || !guarded && uint64(ea)|(m.MemSize.Load()-uint64(ea+2)) >= 1<<48 {
		panic(oob{})
	}
	qo = int64(*(*uint16)(unsafe.Add(a, uint64(ea))))
	if qn^qo == 0 {
		goto eM
	}
	goto w
cd:
	nx = base.B2i32(be&255 == 0)
	if be&255 == 0 {
		goto eN
	}
	bf = be
eO:
	ny = base.B2i32(bf&15 == 0)
	if bf&15 == 0 {
		goto eP
	}
	bg = bf
eQ:
	nz = base.B2i32(bg&3 == 0)
	if bg&3 == 0 {
		goto eR
	}
	kb = bg
eS:
	if be&255 == 0 {
		goto eT
	}
	fU = 0
eU:
	if bf&15 == 0 {
		goto eV
	}
	fV = fU
eW:
	if bg&3 == 0 {
		goto eX
	}
	h6 = fV
eY:
	fW = base.I32_wrap_i64(kb)&1 | h6
	h7 = fW ^ 1
	f = base.I64_extend_i32_u(h7)
	if guarded && uint64(f<<3+11969776) >= m.MaxMem || !guarded && uint64(f<<3+11969776)|(m.MemSize.Load()-uint64(f<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ec = *(*int64)(unsafe.Add(a, uint64(f<<3+11969776)))
	ed = *(*int64)(unsafe.Add(a, uint64(d)+48))
	if guarded && uint64(ec+ed) >= m.MaxMem || !guarded && uint64(ec+ed)|(m.MemSize.Load()-uint64(ec+ed+8)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int64)(unsafe.Add(a, uint64(ec+ed)))
	if kc != 0 {
		goto eZ
	}
e0:
	if uint32(h7) < 15 {
		ka = f + 1
		goto cc
	}
	goto ce
eN:
	bf = int64(uint64(be) >> 8)
	goto eO
eP:
	bg = int64(uint64(bf) >> 4)
	goto eQ
eR:
	kb = int64(uint64(bg) >> 2)
	goto eS
eT:
	fU = 8
	goto eU
eV:
	fV = fU | 4
	goto eW
eX:
	h6 = fV | 2
	goto eY
eZ:
	i = kc
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = i + 192
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+2)) >= 1<<48 {
		panic(oob{})
	}
	kd = int64(*(*uint16)(unsafe.Add(a, uint64(o))))
	ke = kd - int64(uint64(kd)>>1)&6148914691236517205
	kf = 3689348814741910323
	kg = int64(uint64(ke)>>2)&kf + ke&kf
	kh = (int64(uint64(kg)>>4) + kg) & 1085102592571150095
	ki = int64(uint64(kh)>>8) + kh
	kj = int64(uint64(ki)>>16) + ki
	qs = (int64(uint64(kj)>>32) + kj) & 255
	if guarded && uint64(i+184) >= m.MaxMem || !guarded && uint64(i+184)|(m.MemSize.Load()-uint64(i+184+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(i+184))) = uint32(qs)
	if guarded && uint64(i+160) >= m.MaxMem || !guarded && uint64(i+160)|(m.MemSize.Load()-uint64(i+160+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(i+160)))
	if guarded && uint64(i+60) >= m.MaxMem || !guarded && uint64(i+60)|(m.MemSize.Load()-uint64(i+60+4)) >= 1<<48 {
		panic(oob{})
	}
	nA = *(*int32)(unsafe.Add(a, uint64(i+60)))
	if !guarded && m.MemSize.Load() < uint64(_consts[37]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[34])) = 0
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int64)(unsafe.Add(a, uint64(o)))
	y = int64(-1) << (uint(f) % 64) & 65535 & qt
	if nA&8192 != 0 {
		goto e2
	}
	if y != 0 {
		goto e3
	}
	if fW == 1 {
		goto I
	}
	hb = 0
	if f == hb {
		goto e4
	}
	k1 = *(*int64)(unsafe.Add(a, uint64(o)))
	if k1 == 0 {
		goto e5
	}
	et = k1
	k4 = hb
e6:
	im = base.I32_wrap_i64(et)
	if im != 0 {
		goto e7
	}
	bL = int64(uint64(et) >> 32)
e8:
	n6 = base.B2i32(bL&65535 == 0)
	if bL&65535 == 0 {
		goto e9
	}
	bM = bL
fa:
	n7 = base.B2i32(bM&255 == 0)
	if bM&255 == 0 {
		goto fb
	}
	bN = bM
fc:
	n8 = base.B2i32(bN&15 == 0)
	if bN&15 == 0 {
		goto fd
	}
	bO = bN
fe:
	n9 = base.B2i32(bO&3 == 0)
	if bO&3 == 0 {
		goto ff
	}
	k5 = bO
fg:
	if im != 0 {
		goto fh
	}
	gf = 32
fi:
	if bL&65535 == 0 {
		goto fj
	}
	gg = gf
fk:
	if bM&255 == 0 {
		goto fl
	}
	gh = gg
fm:
	if bN&15 == 0 {
		goto fn
	}
	gi = gh
fo:
	if bO&3 == 0 {
		goto fp
	}
	in = gi
fq:
	k6 = k4 | base.I64_extend_i32_u((base.I32_wrap_i64(k5)^-1)&1+in)
	if uint64(k6) < uint64(f) {
		goto fr
	}
	k7 = f
fs:
	k8 = k7
ft:
	hd = k8
fu:
	if uint64(f) <= uint64(hd) {
		goto fv
	}
	k9 = hd
fw:
	he = k9
fx:
	io = base.I32_wrap_i64(he)
	if 15 < uint32(io) {
		goto I
	}
	la = 0
	eu = la
	hf = he
	aw = la
	ip = io
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qO = *(*int64)(unsafe.Add(a, _consts[34]))
	c8 = hf & 15
	if base.I32_wrap_i64(int64(uint64(qO)>>(uint(c8)%64)))&1 == 0 {
		goto fz
	}
	hg = eu
	hh = aw
fA:
	eG = (hf + 1) & 31
	if uint64(eG) <= uint64(f) {
		goto fB
	}
	lo = 0
	if 15 < uint64(eG) {
		bV = lo
		goto k
	}
	qX = *(*int64)(unsafe.Add(a, uint64(o)))
	bS = qX & (int64(-1) << (uint(eG) % 64)) & 65534
	if bS == 0 {
		bV = lo
		goto k
	}
	oh = base.B2i32(bS&254 == 0)
	if bS&254 == 0 {
		goto fC
	}
	bT = bS
fD:
	oi = base.B2i32(bT&15 == 0)
	if bT&15 == 0 {
		goto fE
	}
	bU = bT
fF:
	oj = base.B2i32(bU&3 == 0)
	if bU&3 == 0 {
		goto fG
	}
	lp = bU
fH:
	if bS&254 == 0 {
		goto fI
	}
	gm = 0
fJ:
	if bT&15 == 0 {
		goto fK
	}
	gn = gm
fL:
	if bU&3 == 0 {
		goto fM
	}
	is = gn
fN:
	hj = base.I64_extend_i32_u(base.I32_wrap_i64(lp)&1 | is ^ 1)
fO:
	iv = base.I32_wrap_i64(hj)
	if uint32(iv) < 16 {
		eu = hg
		hf = hj
		aw = hh
		ip = iv
		goto fy
	}
	hk = hg
	db = hh
fP:
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db))) = hk
	eJ = hk
l:
	if guarded && uint64(i+16) >= m.MaxMem || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+16))) = eJ
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	lA = *(*int64)(unsafe.Add(a, uint64(i)))
	if lA != 0 {
		i = lA
		goto e1
	}
	goto e0
e2:
	if y != 0 {
		goto fQ
	}
	if fW == 1 {
		eJ = 0
		goto l
	}
	g0 = 0
	if f == g0 {
		goto fR
	}
	kl = *(*int64)(unsafe.Add(a, uint64(o)))
	if kl == 0 {
		goto fS
	}
	ee = kl
	ko = g0
fT:
	h9 = base.I32_wrap_i64(ee)
	if h9 != 0 {
		goto fU
	}
	bk = int64(uint64(ee) >> 32)
fV:
	nE = base.B2i32(bk&65535 == 0)
	if bk&65535 == 0 {
		goto fW
	}
	bl = bk
fX:
	nF = base.B2i32(bl&255 == 0)
	if bl&255 == 0 {
		goto fY
	}
	bm = bl
fZ:
	nG = base.B2i32(bm&15 == 0)
	if bm&15 == 0 {
		goto f0
	}
	bn = bm
f1:
	nH = base.B2i32(bn&3 == 0)
	if bn&3 == 0 {
		goto f2
	}
	kp = bn
f3:
	if h9 != 0 {
		goto f4
	}
	fZ = 32
f5:
	if bk&65535 == 0 {
		goto f6
	}
	f0 = fZ
f7:
	if bl&255 == 0 {
		goto f8
	}
	f1 = f0
f9:
	if bm&15 == 0 {
		goto ga
	}
	f2 = f1
gb:
	if bn&3 == 0 {
		goto gc
	}
	ia = f2
gd:
	kq = ko | base.I64_extend_i32_u((base.I32_wrap_i64(kp)^-1)&1+ia)
	if uint64(kq) < uint64(f) {
		goto ge
	}
	kr = f
gf:
	ks = kr
gg:
	g2 = ks
gh:
	if uint64(f) <= uint64(g2) {
		goto gi
	}
	kt = g2
gj:
	g3 = kt
gk:
	g4 = 0
	if g3&4294967280 != g4 {
		eJ = g4
		goto l
	}
	ac = g4
	g5 = g3
	ad = 0
gl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = g5 & 15
	ku = int64(1) << (uint(c2) % 64)
	qu = *(*int64)(unsafe.Add(a, _consts[34]))
	if ku&qu != 0 {
		ep = ac
		g8 = ad
		goto J
	}
	if guarded && uint64(c2<<3+11969776) >= m.MaxMem || !guarded && uint64(c2<<3+11969776)|(m.MemSize.Load()-uint64(c2<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(c2<<3+11969776)))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	eg = *(*int64)(unsafe.Add(a, uint64(p)))
	if guarded && uint64(ef+eg) >= m.MaxMem || !guarded && uint64(ef+eg)|(m.MemSize.Load()-uint64(ef+eg+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(ef+eg)))
	if guarded && uint64(C+192) >= m.MaxMem || !guarded && uint64(C+192)|(m.MemSize.Load()-uint64(C+192+8)) >= 1<<48 {
		panic(oob{})
	}
	qv = *(*int64)(unsafe.Add(a, uint64(C+192)))
	if qv&ku == 0 {
		ep = ac
		g8 = ad
		goto J
	}
	if guarded && uint64(C+8) >= m.MaxMem || !guarded && uint64(C+8)|(m.MemSize.Load()-uint64(C+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(C+8)))
	if c3 == 0 {
		t = C
		goto m
	}
	qw = int64(*(*uint16)(unsafe.Add(a, uint64(o))))
	kv = qw ^ 65535
	if guarded && uint64(c3+192) >= m.MaxMem || !guarded && uint64(c3+192)|(m.MemSize.Load()-uint64(c3+192+8)) >= 1<<48 {
		panic(oob{})
	}
	qx = *(*int64)(unsafe.Add(a, uint64(c3+192)))
	if kv&qx == 0 {
		t = C
		goto m
	}
	bo = C
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(bo+8) >= m.MaxMem || !guarded && uint64(bo+8)|(m.MemSize.Load()-uint64(bo+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bp = *(*int64)(unsafe.Add(a, uint64(bo+8)))
	if bp != 0 {
		goto gn
	}
gp:
	I = bo
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(I+8) >= m.MaxMem || !guarded && uint64(I+8)|(m.MemSize.Load()-uint64(I+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bq = *(*int64)(unsafe.Add(a, uint64(I+8)))
	if bq == 0 {
		t = I
		goto m
	}
	au = 192
	if !guarded && uint64(I+au)|(m.MemSize.Load()-uint64(I+au+2)) >= 1<<48 {
		panic(oob{})
	}
	qz = int64(*(*uint16)(unsafe.Add(a, uint64(I+au))))
	if guarded && uint64(bq+au) >= m.MaxMem || !guarded && uint64(bq+au)|(m.MemSize.Load()-uint64(bq+au+2)) >= 1<<48 {
		panic(oob{})
	}
	qA = int64(*(*uint16)(unsafe.Add(a, uint64(bq+au))))
	if qz^qA == 0 {
		I = bq
		goto gq
	}
	t = I
m:
	qB = *(*int64)(unsafe.Add(a, _consts[19]))
	m.StepsLeft = b - 1
	l = Fn3270(m, qB, 3520, 0, 48)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto gr
	}
	if guarded && uint64(t+8) >= m.MaxMem || !guarded && uint64(t+8)|(m.MemSize.Load()-uint64(t+8+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(t+8)))
	if T != 0 {
		goto gs
	}
	if !guarded && uint64(t+192)|(m.MemSize.Load()-uint64(t+192+8)) >= 1<<48 {
		panic(oob{})
	}
	qD = *(*int64)(unsafe.Add(a, uint64(t+192)))
	kw = qD
gt:
	av = l + 40
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av))) = kw
	kx = 0
	if guarded && uint64(l+8) >= m.MaxMem || !guarded && uint64(l+8)|(m.MemSize.Load()-uint64(l+8+4)) >= 1<<48 {
		panic(oob{})
	}
	nJ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(l+8))), base.Ui32(int32(1))))
	qE = 11825120
	qF = *(*int64)(unsafe.Add(a, uint64(av)))
	qG = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[34])) = qF | qG
	if !guarded && uint64(t+160)|(m.MemSize.Load()-uint64(t+160+8)) >= 1<<48 {
		panic(oob{})
	}
	ae = *(*int64)(unsafe.Add(a, uint64(t+160)))
	if !guarded && m.MemSize.Load() < uint64(_consts[36]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[37])) = kx
	ky = kx
gu:
	cK++
	if cK&2047 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int64)(unsafe.Add(a, uint64(av)))
	br = kz & (int64(-1) << (uint(ky) % 64)) & 65535
	if br != 0 {
		goto gv
	}
gw:
	kB = int64(*(*uint16)(unsafe.Add(a, _consts[37])))
	if kB == 0 {
		goto gx
	}
	bv = kB
gy:
	nP = base.B2i32(bv&255 == 0)
	if bv&255 == 0 {
		goto gz
	}
	bw = bv
gA:
	nQ = base.B2i32(bw&15 == 0)
	if bw&15 == 0 {
		goto gB
	}
	bx = bw
gC:
	nR = base.B2i32(bx&3 == 0)
	if bx&3 == 0 {
		goto gD
	}
	kE = bx
gE:
	if bv&255 == 0 {
		goto gF
	}
	f5 = 0
gG:
	if bw&15 == 0 {
		goto gH
	}
	f6 = f5
gI:
	if bx&3 == 0 {
		goto gJ
	}
	id = f6
gK:
	by = base.I64_extend_i32_u(base.I32_wrap_i64(kE)&1 | id ^ 1)
K:
	c5 = l + 24
	if guarded && uint64(by<<3+11969776) >= m.MaxMem || !guarded && uint64(by<<3+11969776)|(m.MemSize.Load()-uint64(by<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ek = *(*int64)(unsafe.Add(a, uint64(by<<3+11969776)))
	if guarded && uint64(ae+16) >= m.MaxMem || !guarded && uint64(ae+16)|(m.MemSize.Load()-uint64(ae+16+8)) >= 1<<48 {
		panic(oob{})
	}
	el = *(*int64)(unsafe.Add(a, uint64(ae+16)))
	if guarded && uint64(ek+el) >= m.MaxMem || !guarded && uint64(ek+el)|(m.MemSize.Load()-uint64(ek+el+8)) >= 1<<48 {
		panic(oob{})
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(ek+el)))
	*(*int64)(unsafe.Add(a, uint64(c5))) = c6
	if guarded && uint64(c6) >= m.MaxMem || !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+4)) >= 1<<48 {
		panic(oob{})
	}
	nS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(c6))), base.Ui32(int32(1))))
	af = *(*int64)(unsafe.Add(a, uint64(c5)))
	if nS == 0 {
		goto gL
	}
	qK = int64(*(*uint16)(unsafe.Add(a, _consts[37])))
	if guarded && uint64(af+48) >= m.MaxMem || !guarded && uint64(af+48)|(m.MemSize.Load()-uint64(af+48+2)) >= 1<<48 {
		panic(oob{})
	}
	qL = int64(*(*uint16)(unsafe.Add(a, uint64(af+48))))
	if qK^qL == 0 {
		goto n
	}
	nT = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if nT != 0 {
		goto n
	}
	nU = 1
	*(*uint8)(unsafe.Add(a, _consts[25])) = uint8(nU)
	kF = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 1281, kF, kF)
	a = m.M
	b = m.StepsLeft
n:
	kG = int64(*(*uint16)(unsafe.Add(a, uint64(av))))
	kH = kG - int64(uint64(kG)>>1)&6148914691236517205
	kI = 3689348814741910323
	kJ = int64(uint64(kH)>>2)&kI + kH&kI
	kK = (int64(uint64(kJ)>>4) + kJ) & 1085102592571150095
	kL = int64(uint64(kK)>>8) + kK
	kM = int64(uint64(kL)>>16) + kL
	em = *(*int64)(unsafe.Add(a, uint64(c5)))
	if guarded && uint64(em+8) >= m.MaxMem || !guarded && uint64(em+8)|(m.MemSize.Load()-uint64(em+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(em+8))) = (int64(uint64(kM)>>32) + kM) & 255 << 10 & 4398046510080
	en = *(*int64)(unsafe.Add(a, uint64(c5)))
	kN = 1024
	if guarded && uint64(en+16) >= m.MaxMem || !guarded && uint64(en+16)|(m.MemSize.Load()-uint64(en+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(en+16))) = kN
	eo = *(*int64)(unsafe.Add(a, uint64(c5)))
	if guarded && uint64(eo+24) >= m.MaxMem || !guarded && uint64(eo+24)|(m.MemSize.Load()-uint64(eo+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eo+24))) = kN
	if ac == 0 {
		goto gM
	}
	g7 = ac
gN:
	if ad != 0 {
		goto gO
	}
gP:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l))) = g7
	ep = g7
	g8 = l
J:
	eq = (g5 + 1) & 31
	if uint64(eq) <= uint64(f) {
		goto gQ
	}
	kO = 0
	if 15 < uint64(eq) {
		bC = kO
		goto o
	}
	qM = *(*int64)(unsafe.Add(a, uint64(o)))
	bz = qM & (int64(-1) << (uint(eq) % 64)) & 65534
	if bz == 0 {
		bC = kO
		goto o
	}
	nV = base.B2i32(bz&254 == 0)
	if bz&254 == 0 {
		goto gR
	}
	bA = bz
gS:
	nW = base.B2i32(bA&15 == 0)
	if bA&15 == 0 {
		goto gT
	}
	bB = bA
gU:
	nX = base.B2i32(bB&3 == 0)
	if bB&3 == 0 {
		goto gV
	}
	kP = bB
gW:
	if bz&254 == 0 {
		goto gX
	}
	f7 = 0
gY:
	if bA&15 == 0 {
		goto gZ
	}
	f8 = f7
g0:
	if bB&3 == 0 {
		goto g1
	}
	ie = f8
g2:
	ha = base.I64_extend_i32_u(base.I32_wrap_i64(kP)&1 | ie ^ 1)
g3:
	if ha&4294967280 == 0 {
		ac = ep
		g5 = ha
		ad = g8
		goto gl
	}
	eJ = ep
	goto l
fQ:
	nB = base.B2i32(y&255 == 0)
	if y&255 == 0 {
		goto g4
	}
	bh = y
g5:
	nC = base.B2i32(bh&15 == 0)
	if bh&15 == 0 {
		goto g6
	}
	bi = bh
g7:
	nD = base.B2i32(bi&3 == 0)
	if bi&3 == 0 {
		goto g8
	}
	kk = bi
g9:
	if y&255 == 0 {
		goto ha
	}
	fX = 0
hb:
	if bh&15 == 0 {
		goto hc
	}
	fY = fX
hd:
	if bi&3 == 0 {
		goto he
	}
	h8 = fY
hf:
	g3 = base.I64_extend_i32_u(base.I32_wrap_i64(kk)&1 | h8 ^ 1)
	goto gk
g4:
	bh = int64(uint64(y) >> 8)
	goto g5
g6:
	bi = int64(uint64(bh) >> 4)
	goto g7
g8:
	kk = int64(uint64(bi) >> 2)
	goto g9
ha:
	fX = 8
	goto hb
hc:
	fY = fX | 4
	goto hd
he:
	h8 = fY | 2
	goto hf
fR:
	g2 = 0
	goto gh
fS:
	bj = i + 200
	km = g0
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = km - -64
	if uint64(f) <= uint64(g1) {
		ks = f
		goto gg
	}
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+8)) >= 1<<48 {
		panic(oob{})
	}
	kn = *(*int64)(unsafe.Add(a, uint64(bj)))
	if kn == 0 {
		bj = bj + 8
		km = g1
		goto hg
	}
	ee = kn
	ko = g1
	goto fT
fU:
	bk = ee
	goto fV
fW:
	bl = int64(uint64(bk) >> 16)
	goto fX
fY:
	bm = int64(uint64(bl) >> 8)
	goto fZ
f0:
	bn = int64(uint64(bm) >> 4)
	goto f1
f2:
	kp = int64(uint64(bn) >> 2)
	goto f3
f4:
	fZ = 0
	goto f5
f6:
	f0 = fZ | 16
	goto f7
f8:
	f1 = f0 | 8
	goto f9
ga:
	f2 = f1 | 4
	goto gb
gc:
	ia = f2 + 2
	goto gd
ge:
	kr = kq
	goto gf
gi:
	kt = 16
	goto gj
o:
	if uint64(f) <= uint64(bC) {
		es = f
		goto L
	}
	kR = int64(uint64(bC) >> 6)
	c7 = o + kR<<3
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	qN = *(*int64)(unsafe.Add(a, uint64(c7)))
	kS = qN & (int64(-1) << (uint(bC) % 64))
	if kS == 0 {
		goto hh
	}
	er = kS
	kV = bC & -64
hi:
	ij = base.I32_wrap_i64(er)
	if ij != 0 {
		goto hj
	}
	bE = int64(uint64(er) >> 32)
hk:
	nZ = base.B2i32(bE&65535 == 0)
	if bE&65535 == 0 {
		goto hl
	}
	bF = bE
hm:
	n0 = base.B2i32(bF&255 == 0)
	if bF&255 == 0 {
		goto hn
	}
	bG = bF
ho:
	n1 = base.B2i32(bG&15 == 0)
	if bG&15 == 0 {
		goto hp
	}
	bH = bG
hq:
	n2 = base.B2i32(bH&3 == 0)
	if bH&3 == 0 {
		goto hr
	}
	kW = bH
hs:
	if ij != 0 {
		goto ht
	}
	f9 = 32
hu:
	if bE&65535 == 0 {
		goto hv
	}
	ga = f9
hw:
	if bF&255 == 0 {
		goto hx
	}
	gb = ga
hy:
	if bG&15 == 0 {
		goto hz
	}
	gc = gb
hA:
	if bH&3 == 0 {
		goto hB
	}
	ik = gc
hC:
	kX = kV + base.I64_extend_i32_u((base.I32_wrap_i64(kW)^-1)&1+ik)
	if uint64(kX) < uint64(f) {
		goto hD
	}
	kY = f
hE:
	es = kY
L:
	if uint64(f) <= uint64(es) {
		goto hF
	}
	kZ = es
hG:
	ha = kZ
	goto g3
gr:
	ig = 0
	ih = -12
	if ac == 0 {
		aA = l0
		G = d
		ao = ih
		aE = ig
		goto a
	}
	U = ac
hH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	kQ = *(*int64)(unsafe.Add(a, uint64(U)))
	ii = 1
	if !guarded && uint64(U+8)|(m.MemSize.Load()-uint64(U+8+4)) >= 1<<48 {
		panic(oob{})
	}
	nY = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(U+8))), base.Ui32(ii)))
	if nY == ii {
		goto hI
	}
hJ:
	if kQ != ac {
		U = kQ
		goto hH
	}
	aA = l0
	G = d
	ao = ih
	aE = ig
	goto a
gn:
	if guarded && uint64(bp+192) >= m.MaxMem || !guarded && uint64(bp+192)|(m.MemSize.Load()-uint64(bp+192+8)) >= 1<<48 {
		panic(oob{})
	}
	qy = *(*int64)(unsafe.Add(a, uint64(bp+192)))
	if qy&kv != 0 {
		bo = bp
		goto gm
	}
	goto gp
gs:
	if guarded && uint64(T+192) >= m.MaxMem || !guarded && uint64(T+192)|(m.MemSize.Load()-uint64(T+192+8)) >= 1<<48 {
		panic(oob{})
	}
	qC = *(*int64)(unsafe.Add(a, uint64(T+192)))
	if guarded && uint64(T+60) >= m.MaxMem || !guarded && uint64(T+60)|(m.MemSize.Load()-uint64(T+60+4)) >= 1<<48 {
		panic(oob{})
	}
	nI = *(*int32)(unsafe.Add(a, uint64(T+60)))
	if guarded && uint64(l+36) >= m.MaxMem || !guarded && uint64(l+36)|(m.MemSize.Load()-uint64(l+36+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l+36))) = nI
	kw = qC
	goto gt
gv:
	nK = base.B2i32(br&255 == 0)
	if br&255 == 0 {
		goto hK
	}
	bs = br
hL:
	nL = base.B2i32(bs&15 == 0)
	if bs&15 == 0 {
		goto hM
	}
	bt = bs
hN:
	nM = base.B2i32(bt&3 == 0)
	if bt&3 == 0 {
		goto hO
	}
	kA = bt
hP:
	if br&255 == 0 {
		goto hQ
	}
	f3 = 0
hR:
	if bs&15 == 0 {
		goto hS
	}
	f4 = f3
hT:
	if bt&3 == 0 {
		goto hU
	}
	ib = f4
hV:
	ic = base.I32_wrap_i64(kA)&1 | ib ^ 1
	bu = base.I64_extend_i32_u(ic)
	if guarded && uint64(bu<<3+11969776) >= m.MaxMem || !guarded && uint64(bu<<3+11969776)|(m.MemSize.Load()-uint64(bu<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	eh = *(*int64)(unsafe.Add(a, uint64(bu<<3+11969776)))
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	ei = *(*int64)(unsafe.Add(a, uint64(ae)))
	if guarded && uint64(eh+ei) >= m.MaxMem || !guarded && uint64(eh+ei)|(m.MemSize.Load()-uint64(eh+ei+8)) >= 1<<48 {
		panic(oob{})
	}
	ej = *(*int64)(unsafe.Add(a, uint64(eh+ei)))
	if guarded && uint64(ej+8) >= m.MaxMem || !guarded && uint64(ej+8)|(m.MemSize.Load()-uint64(ej+8+8)) >= 1<<48 {
		panic(oob{})
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(ej+8)))
	if c4 == 0 {
		goto M
	}
	if guarded && uint64(c4+192) >= m.MaxMem || !guarded && uint64(c4+192)|(m.MemSize.Load()-uint64(c4+192+2)) >= 1<<48 {
		panic(oob{})
	}
	qH = int64(*(*uint16)(unsafe.Add(a, uint64(c4+192))))
	if qH^kz&65535 != 0 {
		goto M
	}
	qI = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, _consts[37])), base.Ui64(int64(1)<<(uint(bu)%64))))
M:
	if uint32(ic) < 15 {
		ky = bu + 1
		goto gu
	}
	goto gw
hK:
	bs = int64(uint64(br) >> 8)
	goto hL
hM:
	bt = int64(uint64(bs) >> 4)
	goto hN
hO:
	kA = int64(uint64(bt) >> 2)
	goto hP
hQ:
	f3 = 8
	goto hR
hS:
	f4 = f3 | 4
	goto hT
hU:
	ib = f4 | 2
	goto hV
gx:
	kC = 16
	nN = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if nN != 0 {
		by = kC
		goto K
	}
	nO = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(nO)
	g6 = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 1234, g6, g6)
	a = m.M
	b = m.StepsLeft
	kD = int64(*(*uint16)(unsafe.Add(a, _consts[37])))
	if kD == g6 {
		by = kC
		goto K
	}
	bv = kD
	goto gy
gz:
	bw = int64(uint64(bv) >> 8)
	goto gA
gB:
	bx = int64(uint64(bw) >> 4)
	goto gC
gD:
	kE = int64(uint64(bx) >> 2)
	goto gE
gF:
	f5 = 8
	goto gG
gH:
	f6 = f5 | 4
	goto gI
gJ:
	id = f6 | 2
	goto gK
gL:
	qJ = *(*int64)(unsafe.Add(a, _consts[37]))
	if guarded && uint64(af+48) >= m.MaxMem || !guarded && uint64(af+48)|(m.MemSize.Load()-uint64(af+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(af+48))) = qJ
	goto n
gM:
	g7 = l
	goto gN
gO:
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ad))) = l
	goto gP
gQ:
	bC = eq
	goto o
gR:
	bA = int64(uint64(bz) >> 8)
	goto gS
gT:
	bB = int64(uint64(bA) >> 4)
	goto gU
gV:
	kP = int64(uint64(bB) >> 2)
	goto gW
gX:
	f7 = 8
	goto gY
gZ:
	f8 = f7 | 4
	goto g0
g1:
	ie = f8 | 2
	goto g2
hI:
	m.StepsLeft = b - 1
	Fn3244(m, U)
	a = m.M
	b = m.StepsLeft
	goto hJ
hh:
	bD = c7 + 8
	kT = kR << 6
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = kT - -64
	if uint64(f) <= uint64(g9) {
		es = f
		goto L
	}
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	kU = *(*int64)(unsafe.Add(a, uint64(bD)))
	if kU == 0 {
		bD = bD + 8
		kT = g9
		goto hW
	}
	er = kU
	kV = g9
	goto hi
hj:
	bE = er
	goto hk
hl:
	bF = int64(uint64(bE) >> 16)
	goto hm
hn:
	bG = int64(uint64(bF) >> 8)
	goto ho
hp:
	bH = int64(uint64(bG) >> 4)
	goto hq
hr:
	kW = int64(uint64(bH) >> 2)
	goto hs
ht:
	f9 = 0
	goto hu
hv:
	ga = f9 | 16
	goto hw
hx:
	gb = ga | 8
	goto hy
hz:
	gc = gb | 4
	goto hA
hB:
	ik = gc + 2
	goto hC
hD:
	kY = kX
	goto hE
hF:
	kZ = 16
	goto hG
I:
	lz = 0
	hk = lz
	db = lz
	goto fP
e3:
	n3 = base.B2i32(y&255 == 0)
	if y&255 == 0 {
		goto hX
	}
	bI = y
hY:
	n4 = base.B2i32(bI&15 == 0)
	if bI&15 == 0 {
		goto hZ
	}
	bJ = bI
h0:
	n5 = base.B2i32(bJ&3 == 0)
	if bJ&3 == 0 {
		goto h1
	}
	k0 = bJ
h2:
	if y&255 == 0 {
		goto h3
	}
	gd = 0
h4:
	if bI&15 == 0 {
		goto h5
	}
	ge = gd
h6:
	if bJ&3 == 0 {
		goto h7
	}
	il = ge
h8:
	he = base.I64_extend_i32_u(base.I32_wrap_i64(k0)&1 | il ^ 1)
	goto fx
hX:
	bI = int64(uint64(y) >> 8)
	goto hY
hZ:
	bJ = int64(uint64(bI) >> 4)
	goto h0
h1:
	k0 = int64(uint64(bJ) >> 2)
	goto h2
h3:
	gd = 8
	goto h4
h5:
	ge = gd | 4
	goto h6
h7:
	il = ge | 2
	goto h8
e4:
	hd = 0
	goto fu
e5:
	bK = i + 200
	k2 = hb
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = k2 - -64
	if uint64(f) <= uint64(hc) {
		k8 = f
		goto ft
	}
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	k3 = *(*int64)(unsafe.Add(a, uint64(bK)))
	if k3 == 0 {
		bK = bK + 8
		k2 = hc
		goto h9
	}
	et = k3
	k4 = hc
	goto e6
e7:
	bL = et
	goto e8
e9:
	bM = int64(uint64(bL) >> 16)
	goto fa
fb:
	bN = int64(uint64(bM) >> 8)
	goto fc
fd:
	bO = int64(uint64(bN) >> 4)
	goto fe
ff:
	k5 = int64(uint64(bO) >> 2)
	goto fg
fh:
	gf = 0
	goto fi
fj:
	gg = gf | 16
	goto fk
fl:
	gh = gg | 8
	goto fm
fn:
	gi = gh | 4
	goto fo
fp:
	in = gi + 2
	goto fq
fr:
	k7 = k6
	goto fs
fv:
	k9 = 16
	goto fw
fz:
	if guarded && uint64(c8<<3+11969776) >= m.MaxMem || !guarded && uint64(c8<<3+11969776)|(m.MemSize.Load()-uint64(c8<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ev = *(*int64)(unsafe.Add(a, uint64(c8<<3+11969776)))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	ew = *(*int64)(unsafe.Add(a, uint64(p)))
	if guarded && uint64(ev+ew) >= m.MaxMem || !guarded && uint64(ev+ew)|(m.MemSize.Load()-uint64(ev+ew+8)) >= 1<<48 {
		panic(oob{})
	}
	ex = *(*int64)(unsafe.Add(a, uint64(ev+ew)))
	if guarded && uint64(ex+8) >= m.MaxMem || !guarded && uint64(ex+8)|(m.MemSize.Load()-uint64(ex+8+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(ex+8)))
	oa = base.B2i32(q == 0)
	if q == 0 {
		gl = ip
		goto N
	}
	if guarded && uint64(q+192) >= m.MaxMem || !guarded && uint64(q+192)|(m.MemSize.Load()-uint64(q+192+2)) >= 1<<48 {
		panic(oob{})
	}
	bP = int64(*(*uint16)(unsafe.Add(a, uint64(q+192))))
	if bP == 0 {
		goto ia
	}
	ob = base.B2i32(bP&255 == 0)
	if bP&255 == 0 {
		goto ib
	}
	bQ = bP
ic:
	oc = base.B2i32(bQ&15 == 0)
	if bQ&15 == 0 {
		goto id
	}
	bR = bQ
ie:
	od = base.B2i32(bR&3 == 0)
	if bR&3 == 0 {
		goto ig
	}
	lb = bR
ih:
	if bP&255 == 0 {
		goto ii
	}
	gj = 0
ij:
	if bQ&15 == 0 {
		goto ik
	}
	gk = gj
il:
	if bR&3 == 0 {
		goto im
	}
	iq = gk
in:
	gl = base.I32_wrap_i64(lb)&1 | iq ^ 1
N:
	c9 = base.I64_extend_i32_u(gl)
	if guarded && uint64(c9<<3+11969776) >= m.MaxMem || !guarded && uint64(c9<<3+11969776)|(m.MemSize.Load()-uint64(c9<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(c9<<3+11969776)))
	ax = 8
	if !guarded && uint64(p+ax)|(m.MemSize.Load()-uint64(p+ax+8)) >= 1<<48 {
		panic(oob{})
	}
	ey = *(*int64)(unsafe.Add(a, uint64(p+ax)))
	if guarded && uint64(ag+ey) >= m.MaxMem || !guarded && uint64(ag+ey)|(m.MemSize.Load()-uint64(ag+ey+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(ag+ey)))
	J = k + 24
	if !guarded && uint64(p+16)|(m.MemSize.Load()-uint64(p+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ez = *(*int64)(unsafe.Add(a, uint64(p+16)))
	if guarded && uint64(ag+ez) >= m.MaxMem || !guarded && uint64(ag+ez)|(m.MemSize.Load()-uint64(ag+ez+8)) >= 1<<48 {
		panic(oob{})
	}
	qP = *(*int64)(unsafe.Add(a, uint64(ag+ez)))
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J))) = qP
	cL = 1
	qQ = 0
	if guarded && uint64(k+ax) >= m.MaxMem || !guarded && uint64(k+ax)|(m.MemSize.Load()-uint64(k+ax+4)) >= 1<<48 {
		panic(oob{})
	}
	oe = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(k+ax))), base.Ui32(cL)))
	ir = base.B2i32(cL < oe+cL)
	eA = *(*int64)(unsafe.Add(a, uint64(J)))
	if guarded && uint64(eA) >= m.MaxMem || !guarded && uint64(eA)|(m.MemSize.Load()-uint64(eA+4)) >= 1<<48 {
		panic(oob{})
	}
	of = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(eA))), base.Ui32(cL)))
	if ir^base.B2i32(of+cL < 2) == 0 {
		goto io
	}
ip:
	if ir == 0 {
		goto iq
	}
ir:
	qU = 11825120
	if !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+8)) >= 1<<48 {
		panic(oob{})
	}
	qV = *(*int64)(unsafe.Add(a, uint64(k+40)))
	qW = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, _consts[34])) = qV | qW
	if eu == 0 {
		goto is
	}
	ln = eu
it:
	if aw != 0 {
		goto iu
	}
iv:
	hg = ln
	hh = k
	goto fA
ia:
	gl = 16
	goto N
ib:
	bQ = int64(uint64(bP) >> 8)
	goto ic
id:
	bR = int64(uint64(bQ) >> 4)
	goto ie
ig:
	lb = int64(uint64(bR) >> 2)
	goto ih
ii:
	gj = 8
	goto ij
ik:
	gk = gj | 4
	goto il
im:
	iq = gk | 2
	goto in
io:
	lc = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 1501, lc, lc)
	a = m.M
	b = m.StepsLeft
	goto ip
iq:
	if oa == 0 {
		goto iw
	}
	le = int64(1) << (uint(c9) % 64)
	qR = 0
	if !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+8)) >= 1<<48 {
		panic(oob{})
	}
	qS = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(k+40))), base.Ui64(le)))
	eC = *(*int64)(unsafe.Add(a, uint64(J)))
	if guarded && uint64(eC+48) >= m.MaxMem || !guarded && uint64(eC+48)|(m.MemSize.Load()-uint64(eC+48+8)) >= 1<<48 {
		panic(oob{})
	}
	qT = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(eC+48))), base.Ui64(le)))
ix:
	if !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+2)) >= 1<<48 {
		panic(oob{})
	}
	lf = int64(*(*uint16)(unsafe.Add(a, uint64(k+40))))
	lg = lf - int64(uint64(lf)>>1)&6148914691236517205
	lh = 3689348814741910323
	li = int64(uint64(lg)>>2)&lh + lg&lh
	lj = (int64(uint64(li)>>4) + li) & 1085102592571150095
	lk = int64(uint64(lj)>>8) + lj
	ll = int64(uint64(lk)>>16) + lk
	eD = *(*int64)(unsafe.Add(a, uint64(J)))
	if guarded && uint64(eD+8) >= m.MaxMem || !guarded && uint64(eD+8)|(m.MemSize.Load()-uint64(eD+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eD+8))) = (int64(uint64(ll)>>32) + ll) & 255 << 10 & 4398046510080
	eE = *(*int64)(unsafe.Add(a, uint64(J)))
	lm = 1024
	if guarded && uint64(eE+16) >= m.MaxMem || !guarded && uint64(eE+16)|(m.MemSize.Load()-uint64(eE+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eE+16))) = lm
	eF = *(*int64)(unsafe.Add(a, uint64(J)))
	if guarded && uint64(eF+24) >= m.MaxMem || !guarded && uint64(eF+24)|(m.MemSize.Load()-uint64(eF+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eF+24))) = lm
	goto ir
iw:
	if guarded && uint64(q+192) >= m.MaxMem || !guarded && uint64(q+192)|(m.MemSize.Load()-uint64(q+192+8)) >= 1<<48 {
		panic(oob{})
	}
	ld = *(*int64)(unsafe.Add(a, uint64(q+192)))
	if !guarded && uint64(k+40)|(m.MemSize.Load()-uint64(k+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k+40))) = ld
	eB = *(*int64)(unsafe.Add(a, uint64(J)))
	if guarded && uint64(eB+48) >= m.MaxMem || !guarded && uint64(eB+48)|(m.MemSize.Load()-uint64(eB+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eB+48))) = ld
	if guarded && uint64(q+60) >= m.MaxMem || !guarded && uint64(q+60)|(m.MemSize.Load()-uint64(q+60+4)) >= 1<<48 {
		panic(oob{})
	}
	og = *(*int32)(unsafe.Add(a, uint64(q+60)))
	*(*int32)(unsafe.Add(a, uint64(k+36))) = og
	goto ix
is:
	ln = k
	goto it
iu:
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw))) = k
	goto iv
k:
	if uint64(f) <= uint64(bV) {
		eI = f
		goto O
	}
	lq = int64(uint64(bV) >> 6)
	da = o + lq<<3
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+8)) >= 1<<48 {
		panic(oob{})
	}
	qY = *(*int64)(unsafe.Add(a, uint64(da)))
	lr = qY & (int64(-1) << (uint(bV) % 64))
	if lr == 0 {
		goto iy
	}
	eH = lr
	lu = bV & -64
iz:
	it = base.I32_wrap_i64(eH)
	if it != 0 {
		goto iA
	}
	bX = int64(uint64(eH) >> 32)
iB:
	ok = base.B2i32(bX&65535 == 0)
	if bX&65535 == 0 {
		goto iC
	}
	bY = bX
iD:
	ol = base.B2i32(bY&255 == 0)
	if bY&255 == 0 {
		goto iE
	}
	bZ = bY
iF:
	om = base.B2i32(bZ&15 == 0)
	if bZ&15 == 0 {
		goto iG
	}
	b0 = bZ
iH:
	on = base.B2i32(b0&3 == 0)
	if b0&3 == 0 {
		goto iI
	}
	lv = b0
iJ:
	if it != 0 {
		goto iK
	}
	gp = 32
iL:
	if bX&65535 == 0 {
		goto iM
	}
	gq = gp
iN:
	if bY&255 == 0 {
		goto iO
	}
	gr = gq
iP:
	if bZ&15 == 0 {
		goto iQ
	}
	gs = gr
iR:
	if b0&3 == 0 {
		goto iS
	}
	iu = gs
iT:
	lw = lu + base.I64_extend_i32_u((base.I32_wrap_i64(lv)^-1)&1+iu)
	if uint64(lw) < uint64(f) {
		goto iU
	}
	lx = f
iV:
	eI = lx
O:
	if uint64(f) <= uint64(eI) {
		goto iW
	}
	ly = eI
iX:
	hj = ly
	goto fO
fB:
	bV = eG
	goto k
fC:
	bT = int64(uint64(bS) >> 8)
	goto fD
fE:
	bU = int64(uint64(bT) >> 4)
	goto fF
fG:
	lp = int64(uint64(bU) >> 2)
	goto fH
fI:
	gm = 8
	goto fJ
fK:
	gn = gm | 4
	goto fL
fM:
	is = gn | 2
	goto fN
iy:
	bW = da + 8
	ls = lq << 6
iY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = ls - -64
	if uint64(f) <= uint64(hi) {
		eI = f
		goto O
	}
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+8)) >= 1<<48 {
		panic(oob{})
	}
	lt = *(*int64)(unsafe.Add(a, uint64(bW)))
	if lt == 0 {
		bW = bW + 8
		ls = hi
		goto iY
	}
	eH = lt
	lu = hi
	goto iz
iA:
	bX = eH
	goto iB
iC:
	bY = int64(uint64(bX) >> 16)
	goto iD
iE:
	bZ = int64(uint64(bY) >> 8)
	goto iF
iG:
	b0 = int64(uint64(bZ) >> 4)
	goto iH
iI:
	lv = int64(uint64(b0) >> 2)
	goto iJ
iK:
	gp = 0
	goto iL
iM:
	gq = gp | 16
	goto iN
iO:
	gr = gq | 8
	goto iP
iQ:
	gs = gr | 4
	goto iR
iS:
	iu = gs + 2
	goto iT
iU:
	lx = lw
	goto iV
iW:
	ly = 16
	goto iX
cg:
	oo = base.B2i32(b1&255 == 0)
	if b1&255 == 0 {
		goto iZ
	}
	b2 = b1
i0:
	op = base.B2i32(b2&15 == 0)
	if b2&15 == 0 {
		goto i1
	}
	b3 = b2
i2:
	oq = base.B2i32(b3&3 == 0)
	if b3&3 == 0 {
		goto i3
	}
	lC = b3
i4:
	if b1&255 == 0 {
		goto i5
	}
	gt = 0
i6:
	if b2&15 == 0 {
		goto i7
	}
	gu = gt
i8:
	if b3&3 == 0 {
		goto i9
	}
	iw = gu
ja:
	ix = base.I32_wrap_i64(lC)&1 | iw ^ 1
	lD = base.I64_extend_i32_u(ix)
	dc = lD<<3 + 11969776
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	eK = *(*int64)(unsafe.Add(a, uint64(dc)))
	if guarded && uint64(eK+g) >= m.MaxMem || !guarded && uint64(eK+g)|(m.MemSize.Load()-uint64(eK+g+8)) >= 1<<48 {
		panic(oob{})
	}
	lE = *(*int64)(unsafe.Add(a, uint64(eK+g)))
	if lE == 0 {
		an = am
		goto c
	}
	if fN == 0 {
		goto e
	}
	eL = *(*int64)(unsafe.Add(a, uint64(dc)))
	if guarded && uint64(eL+g) >= m.MaxMem || !guarded && uint64(eL+g)|(m.MemSize.Load()-uint64(eL+g+8)) >= 1<<48 {
		panic(oob{})
	}
	lF = *(*int64)(unsafe.Add(a, uint64(eL+g)))
	if lF == 0 {
		goto e
	}
	n = lF
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(n+60) >= m.MaxMem || !guarded && uint64(n+60)|(m.MemSize.Load()-uint64(n+60+4)) >= 1<<48 {
		panic(oob{})
	}
	iy = *(*int32)(unsafe.Add(a, uint64(n+60)))
	if iy&64 == 0 {
		goto jc
	}
	if iy&8192 != 0 {
		goto e
	}
	iz = 32
	lH = 0
	if !guarded && uint64(n+192)|(m.MemSize.Load()-uint64(n+192+2)) >= 1<<48 {
		panic(oob{})
	}
	hl = int64(*(*uint16)(unsafe.Add(a, uint64(n+192))))
	if hl == lH {
		goto jd
	}
	eM = *(*int64)(unsafe.Add(a, uint64(d+40)))
	b4 = hl
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = base.B2i32(b4&255 == 0)
	if b4&255 == 0 {
		goto jf
	}
	b5 = b4
jg:
	os = base.B2i32(b5&15 == 0)
	if b5&15 == 0 {
		goto jh
	}
	b6 = b5
ji:
	ot = base.B2i32(b6&3 == 0)
	if b6&3 == 0 {
		goto jj
	}
	lI = b6
jk:
	if b4&255 == 0 {
		goto jl
	}
	gv = 0
jm:
	if b5&15 == 0 {
		goto jn
	}
	gw = gv
jo:
	if b6&3 == 0 {
		goto jp
	}
	iA = gw
jq:
	iB = base.I32_wrap_i64(lI)&1 | iA ^ 1
	dd = base.I64_extend_i32_u(iB)
	if guarded && uint64(dd<<3+11969776) >= m.MaxMem || !guarded && uint64(dd<<3+11969776)|(m.MemSize.Load()-uint64(dd<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	eN = *(*int64)(unsafe.Add(a, uint64(dd<<3+11969776)))
	if guarded && uint64(eN+eM) >= m.MaxMem || !guarded && uint64(eN+eM)|(m.MemSize.Load()-uint64(eN+eM+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(eN+eM)))
	if guarded && uint64(K+12) >= m.MaxMem || !guarded && uint64(K+12)|(m.MemSize.Load()-uint64(K+12+4)) >= 1<<48 {
		panic(oob{})
	}
	iC = *(*int32)(unsafe.Add(a, uint64(K+12)))
	if iC == 0 {
		goto p
	}
	if iz == iC {
		goto p
	}
	ou = *(*int32)(unsafe.Add(a, uint64(n+184)))
	if ou == 1 {
		goto p
	}
	if 14 < uint32(iB) {
		hm = K
		goto P
	}
	lJ = int64(-2) << (uint(dd) % 64) & hl
	if lJ != 0 {
		b4 = lJ
		goto je
	}
	hm = K
P:
	q0 = *(*int64)(unsafe.Add(a, uint64(n+176)))
	hn = hm
	ho = q0
jr:
	if ho == 0 {
		goto js
	}
	de = ho
jt:
	ox = *(*int32)(unsafe.Add(a, uint64(n+184)))
	if guarded && uint64(de+4) >= m.MaxMem || !guarded && uint64(de+4)|(m.MemSize.Load()-uint64(de+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(de+4))) = ox
	eO = *(*int64)(unsafe.Add(a, uint64(n+176)))
	if guarded && uint64(eO) >= m.MaxMem || !guarded && uint64(eO)|(m.MemSize.Load()-uint64(eO+4)) >= 1<<48 {
		panic(oob{})
	}
	oy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(eO))), base.Ui32(int32(1))))
e:
	h = lE
ju:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(h)))
	if ay != 0 {
		goto jv
	}
jw:
	if !guarded && uint64(h+61)|(m.MemSize.Load()-uint64(h+61+1)) >= 1<<48 {
		panic(oob{})
	}
	oA = int32(*(*uint8)(unsafe.Add(a, uint64(h+61))))
	if oA&2 == 0 {
		an = am
		goto c
	}
	if !guarded && uint64(h+176)|(m.MemSize.Load()-uint64(h+176+8)) >= 1<<48 {
		panic(oob{})
	}
	q1 = *(*int64)(unsafe.Add(a, uint64(h+176)))
	if q1 == 0 {
		goto jx
	}
	lP = ay
jy:
	if lP == 0 {
		an = am
		goto c
	}
	if !guarded && uint64(h+184)|(m.MemSize.Load()-uint64(h+184+4)) >= 1<<48 {
		panic(oob{})
	}
	iH = *(*int32)(unsafe.Add(a, uint64(h+184)))
	if iH == 1 {
		an = am
		goto c
	}
	dh = h
jz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(dh) >= m.MaxMem || !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+8)) >= 1<<48 {
		panic(oob{})
	}
	ca = *(*int64)(unsafe.Add(a, uint64(dh)))
	if ca == 0 {
		an = am
		goto c
	}
	if guarded && uint64(ca+184) >= m.MaxMem || !guarded && uint64(ca+184)|(m.MemSize.Load()-uint64(ca+184+4)) >= 1<<48 {
		panic(oob{})
	}
	oJ = *(*int32)(unsafe.Add(a, uint64(ca+184)))
	if oJ == iH {
		dh = ca
		goto jz
	}
	an = 1
c:
	if uint32(ix) < 15 {
		lB = lD + 1
		am = an
		goto cf
	}
	dH = an
	goto ch
iZ:
	b2 = int64(uint64(b1) >> 8)
	goto i0
i1:
	b3 = int64(uint64(b2) >> 4)
	goto i2
i3:
	lC = int64(uint64(b3) >> 2)
	goto i4
i5:
	gt = 8
	goto i6
i7:
	gu = gt | 4
	goto i8
i9:
	iw = gu | 2
	goto ja
jc:
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	lG = *(*int64)(unsafe.Add(a, uint64(n)))
	if lG != 0 {
		n = lG
		goto jb
	}
	goto e
jd:
	hm = lH
	goto P
jA:
	*(*int32)(unsafe.Add(a, uint64(K+12))) = iz
	*(*int64)(unsafe.Add(a, uint64(n+176))) = K
	hn = K
	ho = K
	goto jr
p:
	goto jA
jf:
	b5 = int64(uint64(b4) >> 8)
	goto jg
jh:
	b6 = int64(uint64(b5) >> 4)
	goto ji
jj:
	lI = int64(uint64(b6) >> 2)
	goto jk
jl:
	gv = 8
	goto jm
jn:
	gw = gv | 4
	goto jo
jp:
	iA = gw | 2
	goto jq
js:
	if !guarded && m.MemSize.Load() < uint64(_consts[39]) {
		panic(oob{})
	}
	ov = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ov == 0 {
		goto jB
	}
jC:
	*(*int64)(unsafe.Add(a, uint64(n+176))) = hn
	de = hn
	goto jt
jB:
	ow = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(ow)
	lK = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 2975, lK, lK)
	a = m.M
	b = m.StepsLeft
	goto jC
jv:
	if guarded && uint64(ay+61) >= m.MaxMem || !guarded && uint64(ay+61)|(m.MemSize.Load()-uint64(ay+61+1)) >= 1<<48 {
		panic(oob{})
	}
	oz = int32(*(*uint8)(unsafe.Add(a, uint64(ay+61))))
	if oz&2 != 0 {
		h = ay
		goto ju
	}
	goto jw
jx:
	iD = 512
	lL = 0
	if !guarded && uint64(h+192)|(m.MemSize.Load()-uint64(h+192+2)) >= 1<<48 {
		panic(oob{})
	}
	hp = int64(*(*uint16)(unsafe.Add(a, uint64(h+192))))
	if hp == lL {
		goto jD
	}
	eP = *(*int64)(unsafe.Add(a, uint64(d+40)))
	b7 = hp
jE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oB = base.B2i32(b7&255 == 0)
	if b7&255 == 0 {
		goto jF
	}
	b8 = b7
jG:
	oC = base.B2i32(b8&15 == 0)
	if b8&15 == 0 {
		goto jH
	}
	b9 = b8
jI:
	oD = base.B2i32(b9&3 == 0)
	if b9&3 == 0 {
		goto jJ
	}
	lM = b9
jK:
	if b7&255 == 0 {
		goto jL
	}
	gx = 0
jM:
	if b8&15 == 0 {
		goto jN
	}
	gy = gx
jO:
	if b9&3 == 0 {
		goto jP
	}
	iE = gy
jQ:
	iF = base.I32_wrap_i64(lM)&1 | iE ^ 1
	df = base.I64_extend_i32_u(iF)
	if guarded && uint64(df<<3+11969776) >= m.MaxMem || !guarded && uint64(df<<3+11969776)|(m.MemSize.Load()-uint64(df<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(df<<3+11969776)))
	if guarded && uint64(eQ+eP) >= m.MaxMem || !guarded && uint64(eQ+eP)|(m.MemSize.Load()-uint64(eQ+eP+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(eQ+eP)))
	if guarded && uint64(L+12) >= m.MaxMem || !guarded && uint64(L+12)|(m.MemSize.Load()-uint64(L+12+4)) >= 1<<48 {
		panic(oob{})
	}
	iG = *(*int32)(unsafe.Add(a, uint64(L+12)))
	if iG == 0 {
		goto q
	}
	if iD == iG {
		goto q
	}
	oE = *(*int32)(unsafe.Add(a, uint64(h+184)))
	if oE == 1 {
		goto q
	}
	if 14 < uint32(iF) {
		hq = L
		goto Q
	}
	lN = int64(-2) << (uint(df) % 64) & hp
	if lN != 0 {
		b7 = lN
		goto jE
	}
	hq = L
Q:
	q2 = *(*int64)(unsafe.Add(a, uint64(h+176)))
	hr = hq
	hs = q2
jR:
	if hs == 0 {
		goto jS
	}
	dg = hs
jT:
	oH = *(*int32)(unsafe.Add(a, uint64(h+184)))
	if guarded && uint64(dg+4) >= m.MaxMem || !guarded && uint64(dg+4)|(m.MemSize.Load()-uint64(dg+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dg+4))) = oH
	eR = *(*int64)(unsafe.Add(a, uint64(h+176)))
	if guarded && uint64(eR) >= m.MaxMem || !guarded && uint64(eR)|(m.MemSize.Load()-uint64(eR+4)) >= 1<<48 {
		panic(oob{})
	}
	oI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(eR))), base.Ui32(int32(1))))
	q3 = *(*int64)(unsafe.Add(a, uint64(h)))
	lP = q3
	goto jy
jD:
	hq = lL
	goto Q
jU:
	*(*int32)(unsafe.Add(a, uint64(L+12))) = iD
	*(*int64)(unsafe.Add(a, uint64(h+176))) = L
	hr = L
	hs = L
	goto jR
q:
	goto jU
jF:
	b8 = int64(uint64(b7) >> 8)
	goto jG
jH:
	b9 = int64(uint64(b8) >> 4)
	goto jI
jJ:
	lM = int64(uint64(b9) >> 2)
	goto jK
jL:
	gx = 8
	goto jM
jN:
	gy = gx | 4
	goto jO
jP:
	iE = gy | 2
	goto jQ
jS:
	if !guarded && m.MemSize.Load() < uint64(_consts[39]) {
		panic(oob{})
	}
	oF = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if oF == 0 {
		goto jV
	}
jW:
	*(*int64)(unsafe.Add(a, uint64(h+176))) = hr
	dg = hr
	goto jT
jV:
	oG = 1
	*(*uint8)(unsafe.Add(a, _consts[40])) = uint8(oG)
	lO = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 2975, lO, lO)
	a = m.M
	b = m.StepsLeft
	goto jW
ci:
	q4 = *(*int64)(unsafe.Add(a, uint64(d)+40))
	D = base.I64_extend_i32_u(iI)
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(l0+int64(uint64(D)>>3)&2305843009213693944) >= m.MaxMem || !guarded && uint64(l0+int64(uint64(D)>>3)&2305843009213693944)|(m.MemSize.Load()-uint64(l0+int64(uint64(D)>>3)&2305843009213693944+8)) >= 1<<48 {
		panic(oob{})
	}
	q5 = *(*int64)(unsafe.Add(a, uint64(l0+int64(uint64(D)>>3)&2305843009213693944)))
	if int64(uint64(q5)>>(uint(D)%64))&1 == 0 {
		goto r
	}
	N = D<<3 + 11969776
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	lQ = *(*int64)(unsafe.Add(a, uint64(N)))
	di = lQ + q4
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	eS = *(*int64)(unsafe.Add(a, uint64(di)))
	if guarded && uint64(eS) >= m.MaxMem || !guarded && uint64(eS)|(m.MemSize.Load()-uint64(eS+4)) >= 1<<48 {
		panic(oob{})
	}
	oL = *(*int32)(unsafe.Add(a, uint64(eS)))
	if oL != 0 {
		goto jY
	}
	dj = lQ
jZ:
	if guarded && uint64(dj+g) >= m.MaxMem || !guarded && uint64(dj+g)|(m.MemSize.Load()-uint64(dj+g+8)) >= 1<<48 {
		panic(oob{})
	}
	lR = *(*int64)(unsafe.Add(a, uint64(dj+g)))
	if lR == 0 {
		goto r
	}
	O = lR
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q7 = *(*int64)(unsafe.Add(a, uint64(N)))
	if guarded && uint64(O+160) >= m.MaxMem || !guarded && uint64(O+160)|(m.MemSize.Load()-uint64(O+160+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(O+160)))
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	q8 = *(*int64)(unsafe.Add(a, uint64(E)))
	cb = q7 + q8
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	q9 = *(*int64)(unsafe.Add(a, uint64(cb)))
	if q9 == O {
		cc = cb
		goto R
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[41]) {
		panic(oob{})
	}
	oM = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if oM != 0 {
		cc = cb
		goto R
	}
	oN = 1
	*(*uint8)(unsafe.Add(a, _consts[39])) = uint8(oN)
	lS = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 1884, lS, lS)
	a = m.M
	b = m.StepsLeft
	ra = *(*int64)(unsafe.Add(a, uint64(N)))
	rb = *(*int64)(unsafe.Add(a, uint64(E)))
	cc = ra + rb
R:
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cc))) = 0
	lT = *(*int64)(unsafe.Add(a, uint64(N)))
	az = 8
	if !guarded && uint64(E+az)|(m.MemSize.Load()-uint64(E+az+8)) >= 1<<48 {
		panic(oob{})
	}
	rc = *(*int64)(unsafe.Add(a, uint64(E+az)))
	dk = lT + rc
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	eT = *(*int64)(unsafe.Add(a, uint64(dk)))
	if guarded && uint64(eT+az) >= m.MaxMem || !guarded && uint64(eT+az)|(m.MemSize.Load()-uint64(eT+az+4)) >= 1<<48 {
		panic(oob{})
	}
	oO = *(*int32)(unsafe.Add(a, uint64(eT+az)))
	if oO != 0 {
		goto j1
	}
	lU = lT
j2:
	if !guarded && uint64(E+16)|(m.MemSize.Load()-uint64(E+16+8)) >= 1<<48 {
		panic(oob{})
	}
	re = *(*int64)(unsafe.Add(a, uint64(E+16)))
	dl = lU + re
	if guarded && uint64(dl) >= m.MaxMem || !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+8)) >= 1<<48 {
		panic(oob{})
	}
	eU = *(*int64)(unsafe.Add(a, uint64(dl)))
	if guarded && uint64(eU) >= m.MaxMem || !guarded && uint64(eU)|(m.MemSize.Load()-uint64(eU+4)) >= 1<<48 {
		panic(oob{})
	}
	oP = *(*int32)(unsafe.Add(a, uint64(eU)))
	if oP != 0 {
		goto j3
	}
j4:
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	lV = *(*int64)(unsafe.Add(a, uint64(O)))
	if lV != 0 {
		O = lV
		goto j0
	}
	eV = *(*int64)(unsafe.Add(a, uint64(N)))
	if guarded && uint64(eV+g) >= m.MaxMem || !guarded && uint64(eV+g)|(m.MemSize.Load()-uint64(eV+g+8)) >= 1<<48 {
		panic(oob{})
	}
	lW = *(*int64)(unsafe.Add(a, uint64(eV+g)))
	if lW == 0 {
		goto r
	}
	P = lW
j5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = P + 16
	if guarded && uint64(dm) >= m.MaxMem || !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int64)(unsafe.Add(a, uint64(dm)))
	if lX == 0 {
		goto j6
	}
j7:
	z = lX
j8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = z + 40
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+2)) >= 1<<48 {
		panic(oob{})
	}
	lZ = int64(*(*uint16)(unsafe.Add(a, uint64(ah))))
	l3 = lZ - int64(uint64(lZ)>>1)&6148914691236517205
	l4 = 3689348814741910323
	l5 = int64(uint64(l3)>>2)&l4 + l3&l4
	l6 = (int64(uint64(l5)>>4) + l5) & 1085102592571150095
	l7 = int64(uint64(l6)>>8) + l6
	l8 = int64(uint64(l7)>>16) + l7
	rf = (int64(uint64(l8)>>32) + l8) & 255
	if guarded && uint64(z+12) >= m.MaxMem || !guarded && uint64(z+12)|(m.MemSize.Load()-uint64(z+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(z+12))) = uint32(rf)
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	l9 = *(*int64)(unsafe.Add(a, uint64(ah)))
	if !guarded && m.MemSize.Load() < uint64(_consts[36]) {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, _consts[37])) = l9
	ma = 0
	ht = l9 & 65535
	gz = 0
j9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = ht & (int64(-1) << (uint(ma) % 64))
	if cd != 0 {
		goto ka
	}
	iN = gz
kb:
	*(*int32)(unsafe.Add(a, uint64(z+16))) = iN
	if !guarded && uint64(P+61)|(m.MemSize.Load()-uint64(P+61+1)) >= 1<<48 {
		panic(oob{})
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint64(P+61))))
	if oT&8 != 0 {
		goto kc
	}
kd:
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int64)(unsafe.Add(a, uint64(z)))
	ri = *(*int64)(unsafe.Add(a, uint64(dm)))
	if cj != ri {
		z = cj
		goto j8
	}
	if guarded && uint64(cj+24) >= m.MaxMem || !guarded && uint64(cj+24)|(m.MemSize.Load()-uint64(cj+24+8)) >= 1<<48 {
		panic(oob{})
	}
	eW = *(*int64)(unsafe.Add(a, uint64(cj+24)))
	if guarded && uint64(eW+48) >= m.MaxMem || !guarded && uint64(eW+48)|(m.MemSize.Load()-uint64(eW+48+2)) >= 1<<48 {
		panic(oob{})
	}
	ck = int64(*(*uint16)(unsafe.Add(a, uint64(eW+48))))
	if ck == 0 {
		goto ke
	}
	oX = base.B2i32(ck&255 == 0)
	if ck&255 == 0 {
		goto kf
	}
	cl = ck
kg:
	oY = base.B2i32(cl&15 == 0)
	if cl&15 == 0 {
		goto kh
	}
	cm = cl
ki:
	oZ = base.B2i32(cm&3 == 0)
	if cm&3 == 0 {
		goto kj
	}
	mf = cm
kk:
	if ck&255 == 0 {
		goto kl
	}
	gF = 0
km:
	if cl&15 == 0 {
		goto kn
	}
	gG = gF
ko:
	if cm&3 == 0 {
		goto kp
	}
	iR = gG
kq:
	mg = base.I64_extend_i32_u(base.I32_wrap_i64(mf)&1 | iR ^ 1)
kr:
	if mg == D {
		goto ks
	}
kt:
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	mh = *(*int64)(unsafe.Add(a, uint64(P)))
	if mh != 0 {
		P = mh
		goto j5
	}
r:
	if 0 < D {
		D = D - 1
		goto jX
	}
	goto cj
jY:
	*(*int64)(unsafe.Add(a, uint64(di))) = 0
	q6 = *(*int64)(unsafe.Add(a, uint64(N)))
	dj = q6
	goto jZ
j1:
	*(*int64)(unsafe.Add(a, uint64(dk))) = 0
	rd = *(*int64)(unsafe.Add(a, uint64(N)))
	lU = rd
	goto j2
j3:
	*(*int64)(unsafe.Add(a, uint64(dl))) = 0
	goto j4
j6:
	lY = 0
	m.StepsLeft = b - 1
	Fn322(m, 160016, 1581, lY, lY)
	a = m.M
	b = m.StepsLeft
	goto j7
ka:
	oQ = base.B2i32(cd&255 == 0)
	if cd&255 == 0 {
		goto ku
	}
	ce = cd
kv:
	oR = base.B2i32(ce&15 == 0)
	if ce&15 == 0 {
		goto kw
	}
	cf = ce
kx:
	oS = base.B2i32(cf&3 == 0)
	if cf&3 == 0 {
		goto ky
	}
	mb = cf
kz:
	if cd&255 == 0 {
		goto kA
	}
	gA = 0
kB:
	if ce&15 == 0 {
		goto kC
	}
	gB = gA
kD:
	if cf&3 == 0 {
		goto kE
	}
	iJ = gB
kF:
	iK = 1
	iL = base.I32_wrap_i64(mb)&1 | iJ ^ iK
	dn = base.I64_extend_i32_u(iL)
	if guarded && uint64(dn<<3+141384) >= m.MaxMem || !guarded && uint64(dn<<3+141384)|(m.MemSize.Load()-uint64(dn<<3+141384+8)) >= 1<<48 {
		panic(oob{})
	}
	rg = *(*int64)(unsafe.Add(a, uint64(dn<<3+141384)))
	mc = ht & (rg ^ -1)
	*(*int64)(unsafe.Add(a, _consts[37])) = mc
	iM = gz + iK
	if uint32(iL) < 15 {
		ma = dn + 1
		ht = mc
		gz = iM
		goto j9
	}
	iN = iM
	goto kb
ku:
	ce = int64(uint64(cd) >> 8)
	goto kv
kw:
	cf = int64(uint64(ce) >> 4)
	goto kx
ky:
	mb = int64(uint64(cf) >> 2)
	goto kz
kA:
	gA = 8
	goto kB
kC:
	gB = gA | 4
	goto kD
kE:
	iJ = gB | 2
	goto kF
kc:
	md = 0
	cM = -1
kG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rh = int64(*(*uint16)(unsafe.Add(a, uint64(ah))))
	cg = rh & (int64(-1) << (uint(md) % 64))
	if cg == 0 {
		goto kH
	}
	oU = base.B2i32(cg&255 == 0)
	if cg&255 == 0 {
		goto kI
	}
	ch = cg
kJ:
	oV = base.B2i32(ch&15 == 0)
	if ch&15 == 0 {
		goto kK
	}
	ci = ch
kL:
	oW = base.B2i32(ci&3 == 0)
	if ci&3 == 0 {
		goto kM
	}
	me = ci
kN:
	if cg&255 == 0 {
		goto kO
	}
	gC = 0
kP:
	if ch&15 == 0 {
		goto kQ
	}
	gD = gC
kR:
	if ci&3 == 0 {
		goto kS
	}
	iO = gD
kT:
	cN = base.I32_wrap_i64(me)&1 | iO ^ 1
	if 0 <= cM {
		goto kU
	}
	gE = cN
kV:
	if uint32(cN) < 15 {
		md = base.I64_extend_i32_u(cN) + 1
		cM = gE
		goto kG
	}
	iQ = gE
kW:
	*(*int32)(unsafe.Add(a, uint64(z+32))) = iQ
	goto kd
kH:
	iQ = cM
	goto kW
kI:
	ch = int64(uint64(cg) >> 8)
	goto kJ
kK:
	ci = int64(uint64(ch) >> 4)
	goto kL
kM:
	me = int64(uint64(ci) >> 2)
	goto kN
kO:
	gC = 8
	goto kP
kQ:
	gD = gC | 4
	goto kR
kS:
	iO = gD | 2
	goto kT
kU:
	if 0-cM < 0-cN {
		goto kX
	}
	iP = cM
kY:
	gE = iP
	goto kV
kX:
	iP = cN
	goto kY
ke:
	mg = 16
	goto kr
kf:
	cl = int64(uint64(ck) >> 8)
	goto kg
kh:
	cm = int64(uint64(cl) >> 4)
	goto ki
kj:
	mf = int64(uint64(cm) >> 2)
	goto kk
kl:
	gF = 8
	goto km
kn:
	gG = gF | 4
	goto ko
kp:
	iR = gG | 2
	goto kq
ks:
	m.StepsLeft = b - 1
	Fn1017(m, P, base.I32_wrap_i64(D))
	a = m.M
	b = m.StepsLeft
	goto kt
cl:
	co = int64(uint64(cn) >> 8)
	goto cm
cn:
	cp = int64(uint64(co) >> 4)
	goto co
cp:
	mj = int64(uint64(cp) >> 2)
	goto cq
cr:
	gH = 8
	goto cs
ct:
	gI = gH | 4
	goto cu
cv:
	iS = gI | 2
	goto cw
cy:
	if guarded && uint64(cq+61) >= m.MaxMem || !guarded && uint64(cq+61)|(m.MemSize.Load()-uint64(cq+61+1)) >= 1<<48 {
		panic(oob{})
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint64(cq+61))))
	if o4&2 != 0 {
		F = cq
		goto cx
	}
	goto cz
cA:
	if guarded && uint64(u+136) >= m.MaxMem || !guarded && uint64(u+136)|(m.MemSize.Load()-uint64(u+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u+136))) = hu
	cr = 0
	o6 = *(*int32)(unsafe.Add(a, _consts[30]))
	if guarded && uint64(u+128) >= m.MaxMem || !guarded && uint64(u+128)|(m.MemSize.Load()-uint64(u+128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u+128))) = o6 + 1
	if guarded && uint64(base.I64_extend_i32_u(aD)<<3+11969776) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aD)<<3+11969776)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aD)<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aD)<<3+11969776)))
	if guarded && uint64(ai+114160) >= m.MaxMem || !guarded && uint64(ai+114160)|(m.MemSize.Load()-uint64(ai+114160+4)) >= 1<<48 {
		panic(oob{})
	}
	iU = *(*int32)(unsafe.Add(a, uint64(ai+114160)))
	if iU == 0 {
		v = cr
		goto f
	}
	if guarded && uint64(ai+114144) >= m.MaxMem || !guarded && uint64(ai+114144)|(m.MemSize.Load()-uint64(ai+114144+8)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(ai+114144)))
	if mk == 0 {
		v = cr
		goto f
	}
	A = mk + base.I64_extend_i32_u(iU-1)*72
	if guarded && uint64(A+40) >= m.MaxMem || !guarded && uint64(A+40)|(m.MemSize.Load()-uint64(A+40+1)) >= 1<<48 {
		panic(oob{})
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint64(A+40))))
	if o7&16 == 0 {
		goto kZ
	}
k0:
	if guarded && uint64(A+4) >= m.MaxMem || !guarded && uint64(A+4)|(m.MemSize.Load()-uint64(A+4+4)) >= 1<<48 {
		panic(oob{})
	}
	o8 = *(*int32)(unsafe.Add(a, uint64(A+4)))
	switch o8 - 2 {
	case 0, 2:
		goto k1
	default:
		v = cr
	}
f:
	if v == 0 {
		hv = cr
		goto S
	}
	dp = 32
	if guarded && uint64(v+dp) >= m.MaxMem || !guarded && uint64(v+dp)|(m.MemSize.Load()-uint64(v+dp+2)) >= 1<<48 {
		panic(oob{})
	}
	ml = int64(*(*uint16)(unsafe.Add(a, uint64(v+dp))))
	mm = ml - int64(uint64(ml)>>1)&6148914691236517205
	mn = 3689348814741910323
	mo = int64(uint64(mm)>>2)&mn + mm&mn
	mp = (int64(uint64(mo)>>4) + mo) & 1085102592571150095
	mq = int64(uint64(mp)>>8) + mp
	mr = int64(uint64(mq)>>16) + mq
	ms = (int64(uint64(mr)>>(uint(dp)%64)) + mr) & 255 & 4294967295
	if ms == 0 {
		hv = cr
		goto S
	}
	if !guarded && uint64(F+184)|(m.MemSize.Load()-uint64(F+184+4)) >= 1<<48 {
		panic(oob{})
	}
	rl = int64(*(*uint32)(unsafe.Add(a, uint64(F+184))))
	if guarded && uint64(v+28) >= m.MaxMem || !guarded && uint64(v+28)|(m.MemSize.Load()-uint64(v+28+4)) >= 1<<48 {
		panic(oob{})
	}
	rm = int64(*(*uint32)(unsafe.Add(a, uint64(v+28))))
	rn = base.I64_div_u_s(rl*rm, ms)
	hv = rn
S:
	if !guarded && uint64(u+144)|(m.MemSize.Load()-uint64(u+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u+144))) = hv
	goto cB
kZ:
	if !guarded && uint64(A+48)|(m.MemSize.Load()-uint64(A+48+8)) >= 1<<48 {
		panic(oob{})
	}
	rk = *(*int64)(unsafe.Add(a, uint64(A+48)))
	if rk == 0 {
		v = cr
		goto f
	}
	goto k0
k1:
	v = A
	goto f
aZ:
	ct = int64(uint64(cs) >> 8)
	goto a0
a1:
	cu = int64(uint64(ct) >> 4)
	goto a2
a3:
	mu = int64(uint64(cu) >> 2)
	goto a4
a5:
	gJ = 8
	goto a6
a7:
	gK = gJ | 4
	goto a8
a9:
	iV = gK | 2
	goto ba
bb:
	dr = V + 136
	if guarded && uint64(dr) >= m.MaxMem || !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+8)) >= 1<<48 {
		panic(oob{})
	}
	rp = *(*int64)(unsafe.Add(a, uint64(dr)))
	m.StepsLeft = b - 1
	Fn3244(m, rp)
	a = m.M
	b = m.StepsLeft
	mv = 0
	if !guarded && uint64(V+144)|(m.MemSize.Load()-uint64(V+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V+144))) = mv
	if guarded && uint64(V+128) >= m.MaxMem || !guarded && uint64(V+128)|(m.MemSize.Load()-uint64(V+128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(V+128))) = 0
	*(*int64)(unsafe.Add(a, uint64(dr))) = mv
	goto bc
aC:
	gO = 0
	hw = 0
	goto x
k2:
	gO = dI
	hw = cy + 118912
	goto x
aE:
	cw = int64(uint64(cv) >> 8)
	goto aF
aG:
	cx = int64(uint64(cw) >> 4)
	goto aH
aI:
	mx = int64(uint64(cx) >> 2)
	goto aJ
aK:
	gL = 8
	goto aL
aM:
	gM = gL | 4
	goto aN
aO:
	iY = gM | 2
	goto aP
aQ:
	W = mz
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = 1
	if guarded && uint64(W+61) >= m.MaxMem || !guarded && uint64(W+61)|(m.MemSize.Load()-uint64(W+61+1)) >= 1<<48 {
		panic(oob{})
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint64(W+61))))
	if ph&iZ != 0 {
		dI = iZ
		goto aS
	}
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	mA = *(*int64)(unsafe.Add(a, uint64(W)))
	if mA != 0 {
		W = mA
		goto k3
	}
	goto aR
aT:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	rs = *(*int64)(unsafe.Add(a, uint64(l0)))
	mB = rs & (int64(-2) << (uint(my) % 64)) & 65534
	if mB == 0 {
		goto k2
	}
	cv = mB
	iX = dI
	goto aD
aU:
	rt = 11825096
	ru = m.G0
	aj = ru - 16
	m.G0 = aj
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	pi = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if pi == 0 {
		goto k4
	}
k5:
	if !guarded && m.MemSize.Load() < uint64(_consts[6]) {
		panic(oob{})
	}
	pj = *(*int32)(unsafe.Add(a, _consts[7]))
	cO = pj
k6:
	cK++
	if cK&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cO < 0 {
		goto T
	}
	i0 = cO + 1
	if i0 < 0 {
		goto T
	}
	i1 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[7])), base.Ui32(cO), base.Ui32(i0)))
	if i1 != cO {
		cO = i1
		goto k6
	}
T:
	m.G0 = aj + 16
	goto aV
k4:
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj)+8)) = rt
	*(*int64)(unsafe.Add(a, uint64(aj))) = 160294
	m.StepsLeft = b - 1
	Fn322(m, 160206, 276, 160233, aj)
	a = m.M
	b = m.StepsLeft
	goto k5
aW:
	rv = 11825100
	rw = m.G0
	ak = rw - 16
	m.G0 = ak
	if !guarded && m.MemSize.Load() < uint64(_consts[42]) {
		panic(oob{})
	}
	pk = int32(*(*uint8)(unsafe.Add(a, _consts[43])))
	if pk == 0 {
		goto k7
	}
k8:
	if !guarded && m.MemSize.Load() < uint64(_consts[12]) {
		panic(oob{})
	}
	pl = *(*int32)(unsafe.Add(a, _consts[6]))
	cP = pl
k9:
	cK++
	if cK&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cP < 0 {
		goto U
	}
	i2 = cP + 1
	if i2 < 0 {
		goto U
	}
	i3 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[6])), base.Ui32(cP), base.Ui32(i2)))
	if i3 != cP {
		cP = i3
		goto k9
	}
U:
	m.G0 = ak + 16
	goto aX
k7:
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak)+8)) = rv
	*(*int64)(unsafe.Add(a, uint64(ak))) = 160294
	m.StepsLeft = b - 1
	Fn322(m, 160206, 276, 160233, ak)
	a = m.M
	b = m.StepsLeft
	goto k8
af:
	pq = base.B2i32(cB&255 == 0)
	if cB&255 == 0 {
		goto la
	}
	cC = cB
lb:
	pr = base.B2i32(cC&15 == 0)
	if cC&15 == 0 {
		goto lc
	}
	cD = cC
ld:
	ps = base.B2i32(cD&3 == 0)
	if cD&3 == 0 {
		goto le
	}
	mF = cD
lf:
	if cB&255 == 0 {
		goto lg
	}
	gS = 0
lh:
	if cC&15 == 0 {
		goto li
	}
	gT = gS
lj:
	if cD&3 == 0 {
		goto lk
	}
	i4 = gT
ll:
	i5 = base.I32_wrap_i64(mF)&1 | i4 ^ 1
	dt = base.I64_extend_i32_u(i5)
	if guarded && uint64(dt<<3+11969776) >= m.MaxMem || !guarded && uint64(dt<<3+11969776)|(m.MemSize.Load()-uint64(dt<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(dt<<3+11969776)))
	if guarded && uint64(e0+cA) >= m.MaxMem || !guarded && uint64(e0+cA)|(m.MemSize.Load()-uint64(e0+cA+8)) >= 1<<48 {
		panic(oob{})
	}
	rC = *(*int64)(unsafe.Add(a, uint64(e0+cA)))
	m.StepsLeft = b - 1
	Fn3244(m, rC)
	a = m.M
	b = m.StepsLeft
	if uint32(i5) < 15 {
		mE = dt + 1
		goto ae
	}
	goto ag
la:
	cC = int64(uint64(cB) >> 8)
	goto lb
lc:
	cD = int64(uint64(cC) >> 4)
	goto ld
le:
	mF = int64(uint64(cD) >> 2)
	goto lf
lg:
	gS = 8
	goto lh
li:
	gT = gS | 4
	goto lj
lk:
	i4 = gT | 2
	goto ll
ak:
	cI = int64(uint64(cH) >> 8)
	goto al
am:
	cJ = int64(uint64(cI) >> 4)
	goto an
ao:
	mH = int64(uint64(cJ) >> 2)
	goto ap
aq:
	gU = 8
	goto ar
as:
	gV = gU | 4
	goto at
au:
	i6 = gV | 2
	goto av
aw:
	dv = Q<<3 + 11969776
	if guarded && uint64(dv) >= m.MaxMem || !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+8)) >= 1<<48 {
		panic(oob{})
	}
	e2 = *(*int64)(unsafe.Add(a, uint64(dv)))
	if guarded && uint64(e2+cG) >= m.MaxMem || !guarded && uint64(e2+cG)|(m.MemSize.Load()-uint64(e2+cG+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(e2+cG)))
	if H == 0 {
		goto lm
	}
	if guarded && uint64(H+61) >= m.MaxMem || !guarded && uint64(H+61)|(m.MemSize.Load()-uint64(H+61+1)) >= 1<<48 {
		panic(oob{})
	}
	pw = int32(*(*uint8)(unsafe.Add(a, uint64(H+61))))
	if pw&32 == 0 {
		e5 = H
		goto s
	}
	if guarded && uint64(H+16) >= m.MaxMem || !guarded && uint64(H+16)|(m.MemSize.Load()-uint64(H+16+8)) >= 1<<48 {
		panic(oob{})
	}
	hy = *(*int64)(unsafe.Add(a, uint64(H+16)))
	if hy == 0 {
		e5 = H
		goto s
	}
	Y = hy
ln:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(Y)))
	i8 = 1
	if !guarded && uint64(Y+8)|(m.MemSize.Load()-uint64(Y+8+4)) >= 1<<48 {
		panic(oob{})
	}
	px = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(Y+8))), base.Ui32(i8)))
	if px == i8 {
		goto lo
	}
lp:
	if mI != hy {
		Y = mI
		goto ln
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(dv)))
	e4 = *(*int64)(unsafe.Add(a, uint64(cF)))
	if guarded && uint64(e3+e4) >= m.MaxMem || !guarded && uint64(e3+e4)|(m.MemSize.Load()-uint64(e3+e4+8)) >= 1<<48 {
		panic(oob{})
	}
	rF = *(*int64)(unsafe.Add(a, uint64(e3+e4)))
	e5 = rF
s:
	m.StepsLeft = b - 1
	Fn3244(m, e5)
	a = m.M
	b = m.StepsLeft
	goto ax
lm:
	e5 = 0
	goto s
lo:
	m.StepsLeft = b - 1
	Fn3244(m, Y)
	a = m.M
	b = m.StepsLeft
	goto lp
ay:
	if guarded && uint64(Q<<3+11969776) >= m.MaxMem || !guarded && uint64(Q<<3+11969776)|(m.MemSize.Load()-uint64(Q<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(Q<<3+11969776)))
	if guarded && uint64(e6+dw) >= m.MaxMem || !guarded && uint64(e6+dw)|(m.MemSize.Load()-uint64(e6+dw+8)) >= 1<<48 {
		panic(oob{})
	}
	rG = *(*int64)(unsafe.Add(a, uint64(e6+dw)))
	m.StepsLeft = b - 1
	Fn3244(m, rG)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	if guarded && uint64(Q<<3+11969776) >= m.MaxMem || !guarded && uint64(Q<<3+11969776)|(m.MemSize.Load()-uint64(Q<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(Q<<3+11969776)))
	if guarded && uint64(e7+dx) >= m.MaxMem || !guarded && uint64(e7+dx)|(m.MemSize.Load()-uint64(e7+dx+8)) >= 1<<48 {
		panic(oob{})
	}
	rH = *(*int64)(unsafe.Add(a, uint64(e7+dx)))
	m.StepsLeft = b - 1
	Fn3244(m, rH)
	a = m.M
	b = m.StepsLeft
	goto aB
}
func Fn5779(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cc, dy, hs, d7, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int32
	var hF, hG, dz, dA, hH, hI, hJ, hK, hL, cd, d8, hM, hN, hO, hP, hQ int32
	var hR, aO, ce, cf, ah, hS, d9, a9, hT, ea, aP, cg, ch, ai, hU, eb int32
	var ba, hV, ec, hW, hX, ed, hY, hZ, h0, h1, ee, h2, ef, h3, h4, dB int32
	var eg, h5, h6, dC, h7, h8, h9, eh, ei, ia, ib, ic, id, ie, ig, ih int32
	var ii, E, ej, ek, ij, ik, el, il, Q, R, aA, aQ, em, im, en, in int32
	var eo, io, ep, ip, eq, iq, ir, is, aa, aB, aR, er, it, es, iu, et int32
	var iv, eu, iw, ev, ix, iy, iz, ab, aC, aS, ew, iA, ex, iB, ey, iC int32
	var ez, iD, eA, iE, iF, iG, ac, eB, eC, eD, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, aD, eE, iP, iQ, iR, eF, iS, eG, iT, iU, iV, iW, iX, iY int32
	var iZ, i0, i1, i2, i3, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je int32
	var jf, jg, jh, eH, ji, jj, jk, jl, jm, eI, eJ, jn, eK, eL, jo, jp int32
	var jq, jr, ci, bb, eM, js, jt, bc, dD, ju, jv, eN, jw, eO, eP, eQ int32
	var bd, eR, eS, eT, eU, eV, eW, eX, jx, jy, dE, jz, dF, be, cj, jA int32
	var jB, jC, jD, eY, eZ, jE, jF, jG, jH, bf, jI, jJ, e0, dG, jK, jL int32
	var dH, e1, dI, aT, e2, jM, jN, jO, jP, jQ, jR, bg, jS, e3, jT, jU int32
	var jV, jW, jX, jY, jZ, dJ, e4, dK, dL, e5, e6, dM, j0, j1, j2, j3 int32
	var j4, j5, j6, e7, j7, j8, j9, ka, kb, kc, kd, ke, e8, kf, kg, aU int32
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw int32
	var kx, ky, kz int32
	var kA, e, ad, V, A, kB, kC, kD, kE, kF, kG, kH, ck, F, I, e9 int64
	var bh, kI, kJ, kK, dN, fa, cl, cm, cn, fb, bi, aj, fc, fd, fe, W int64
	var kL, ff, fg, C, kM, ak, fh, J, B, aV, kN, dO, dP, kO, kP, kQ int64
	var fi, kR, kS, fj, b, bj, kT, fk, fl, kU, kV, bk, co, kW, kX, dQ int64
	var dR, bl, kY, g, cp, fm, bm, kZ, k0, fn, fo, fp, fq, k1, fr, k2 int64
	var cq, k3, k4, d, dS, bn, cr, cs, bo, fs, k5, k, ct, ft, bp, k6 int64
	var k7, k8, k9, la, fu, lb, fv, lc, f, cu, cv, cw, ld, al, fw, X int64
	var am, fx, an, fy, Y, ao, fz, le, aE, cx, aF, bq, lf, ap, fA, cy int64
	var cz, cA, cB, aW, cC, cD, aX, lg, l, cE, fB, br, lh, li, lj, lk int64
	var ll, fC, lm, fD, ln, T, aG, cF, i, cG, lo, ae, lp, lq, fE, fF int64
	var fG, fH, K, cH, j, lr, af, bs, ls, lt, bt, fI, fJ, fK, L, lu int64
	var ag, lv, lw, lx, ly, lz, lA, N, cI, lB, cJ, lC, cK, cL, D, lD int64
	var lE, cM, aH, lF, lG, lH, lI, lJ, lK, aY, lL, n, cN, fL, bu, lM int64
	var lN, lO, lP, lQ, fM, lR, fN, lS, cO, cP, cQ, lT, lU, fO, lV, lW int64
	var lX, fP, fQ, aq, aI, fR, fS, cR, cS, lY, cT, cU, lZ, l5, l6, fT int64
	var fU, dT, bv, l7, l8, bw, l9, bx, ma, o, cV, fV, by, mb, mc, md int64
	var me, mf, fW, mg, fX, mh, cW, aJ, mi, aZ, mj, p, cX, fY, bz, mk int64
	var ml, mm, mn, mo, fZ, mp, f0, mq, bA, dU, mr, bB, ar, bC, bD, f1 int64
	var a0, f2, bE, ms, mt, a1, a2, bF, f3, mu, dV, bG, cY, cZ, f4, dW int64
	var c0, c1, f5, bH, c2, f6, a3, as, mv, mw, h, mx, my, mz, mA, at int64
	var f7, c3, mB, mC, mD, f8, mE, mF, a4, mG, q, c4, f9, bI, mH, mI int64
	var mJ, mK, mL, ga, mM, gb, mN, gc, gd, mO, mP, ge, bJ, mQ, mR, gf int64
	var gg, gh, gi, gj, gk, gl, gm, mS, gn, dX, c5, aK, dY, mT, c6, gp int64
	var mU, gq, bK, c7, aL, O, mV, dZ, mW, gr, mX, bL, gs, G, gt, mY int64
	var bM, gu, mZ, m0, m1, bN, m2, r, c8, gv, bO, m3, m4, m5, m6, m7 int64
	var gw, m8, gx, m9, na, c9, au, av, da, nb, nc, nd, gy, ne, nf, gz int64
	var ng, db, dc, bP, nh, gA, bQ, dd, de, aM, P, ni, gB, nj, bR, gC int64
	var H, gD, nk, bS, gE, nl, nm, gF, a5, nn, s, df, gG, bT, no, np int64
	var nq, nr, ns, gH, nt, gI, nu, aw, ax, dg, nv, nw, nx, gJ, ny, nz int64
	var gK, dh, bU, nA, t, di, gL, bV, nB, nC, nD, nE, nF, gM, nG, gN int64
	var nH, gO, d0, d1, gP, a6, gQ, gR, d2, gS, gT, gU, bW, nI, u, dj int64
	var gV, bX, nJ, nK, nL, nM, nN, gW, nO, gX, nP, gY, nQ, d3, gZ, g0 int64
	var bY, nR, v, dk, g1, bZ, nS, nT, nU, nV, nW, g2, nX, g3, nY, g4 int64
	var nZ, S, dl, ay, dm, dn, do, dp, dq, a7, n0, w, dr, g5, b0, n1 int64
	var n2, n3, n4, n5, g6, n6, g7, n7, n8, a8, n9, x, ds, g8, b1, oa int64
	var ob, oc, od, oe, g9, of, ha, og, dt, az, oh, aN, b2, oi, hb, hc int64
	var oj, ok, ol, b3, b4, om, y, du, hd, b5, on, oo, op, oq, or, he int64
	var os, hf, ot, hg, b6, d4, dv, hh, ou, hi, b7, ov, ow, hj, d5, dw int64
	var hk, ox, Z, hl, b8, oy, d6, hm, hn, oz, b9, ca, oA, z, dx, ho int64
	var cb, oB, oC, oD, oE, oF, hp, oG, hq, oH, hr, U int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ht, hx, hA, hE, ji, ki, kl, ko, kr, ku, kM, kN, kO, kP, kQ, kR
	_, _, _, _, _, _, _, _ = lB, lC, ms, mt, mv, mF, ou, ox
	cc = 0
	kA = m.G0
	e = kA - 208
	m.G0 = e
	if guarded && uint64(l0+912) >= m.MaxMem || !guarded && uint64(l0+912)|(m.MemSize.Load()-uint64(l0+912+8)) >= 1<<48 {
		panic(oob{})
	}
	ad = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(ad+496) >= m.MaxMem || !guarded && uint64(ad+496)|(m.MemSize.Load()-uint64(ad+496+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(ad+496)))
	if guarded && uint64(ad+104) >= m.MaxMem || !guarded && uint64(ad+104)|(m.MemSize.Load()-uint64(ad+104+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(ad+104)))
	dy = l2 & 1
	if dy == cc {
		goto aG
	}
	if uint64(l1) < 2 {
		goto h
	}
aH:
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+4)) >= 1<<48 {
		panic(oob{})
	}
	kG = int64(*(*uint32)(unsafe.Add(a, uint64(A))))
	if uint64(l1) <= uint64(kG) {
		goto aI
	}
h:
	if l2&2 != 0 {
		goto aJ
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = l1
	kH = m.G1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = kH + 1528
	ck = 0
	F = m.G0
	I = F + -64
	m.G0 = I
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+56)) = ck
	*(*int64)(unsafe.Add(a, uint64(I)+48)) = ck
	*(*int64)(unsafe.Add(a, uint64(I)+40)) = ck
	e9 = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	bh = e9 + 504
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+8)) >= 1<<48 {
		panic(oob{})
	}
	kI = *(*int64)(unsafe.Add(a, uint64(bh)))
	if kI&2 != ck {
		goto K
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(bh)))
	if kJ&8 != 0 {
		goto K
	}
	m.StepsLeft = c - 1
	hs = Fn15832(m, e9+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if hs != 0 {
		goto aK
	}
aL:
	dN = 0
	m.StepsLeft = c - 1
	Fn4628(m, l0, dN, 5, dN, dN, -117, 2080)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5955(m, l0, 0, 117, 0, 0, l3, l4)
	a = m.M
	c = m.StepsLeft
K:
	m.G0 = I - -64
	U = -117
b:
	m.G0 = e + 208
	m.StepsLeft = c
	return U
aI:
	if l2&16 != 0 {
		goto aM
	}
	m.StepsLeft = c - 1
	fj = Fn4113(m, l0, l1)
	a = m.M
	c = m.StepsLeft
	if fj != 0 {
		b = fj
		goto L
	}
	U = -12
	goto b
aG:
	if l1 != 2 {
		goto aN
	}
aO:
	if guarded && uint64(A+576) >= m.MaxMem || !guarded && uint64(A+576)|(m.MemSize.Load()-uint64(A+576+4)) >= 1<<48 {
		panic(oob{})
	}
	kC = int64(*(*uint32)(unsafe.Add(a, uint64(A+576))))
	if l1 == kC {
		goto h
	}
	if !guarded && uint64(A+580)|(m.MemSize.Load()-uint64(A+580+4)) >= 1<<48 {
		panic(oob{})
	}
	kD = int64(*(*uint32)(unsafe.Add(a, uint64(A+580))))
	if l1 == kD {
		goto h
	}
	if !guarded && uint64(A+620)|(m.MemSize.Load()-uint64(A+620+4)) >= 1<<48 {
		panic(oob{})
	}
	kE = int64(*(*uint32)(unsafe.Add(a, uint64(A+620))))
	if l1 == kE {
		goto h
	}
	if uint64(l1) < 2 {
		goto h
	}
	if !guarded && uint64(A+640)|(m.MemSize.Load()-uint64(A+640+4)) >= 1<<48 {
		panic(oob{})
	}
	kF = int64(*(*uint32)(unsafe.Add(a, uint64(A+640))))
	if l1 != kF {
		goto aH
	}
	goto h
aN:
	kB = int64(*(*int32)(unsafe.Add(a, uint64(ad+184))))
	if uint64(l1) < uint64(kB) {
		goto h
	}
	goto aO
aJ:
	U = -116
	goto b
aK:
	if guarded && uint64(F+-48) >= m.MaxMem || !guarded && uint64(F+-48)|(m.MemSize.Load()-uint64(F+-48+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(F+-48))) = l4
	*(*int64)(unsafe.Add(a, uint64(I)+48)) = 346708
	*(*int64)(unsafe.Add(a, uint64(I)+40)) = e
	*(*int64)(unsafe.Add(a, uint64(I)+56)) = F + -24
	kK = m.G1
	if guarded && uint64(F+-40) >= m.MaxMem || !guarded && uint64(F+-40)|(m.MemSize.Load()-uint64(F+-40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F+-40))) = kK + 1528
	*(*int64)(unsafe.Add(a, uint64(I)+8)) = l3
	if guarded && uint64(F+-32) >= m.MaxMem || !guarded && uint64(F+-32)|(m.MemSize.Load()-uint64(F+-32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F+-32))) = F + -16
	*(*int64)(unsafe.Add(a, uint64(I))) = l0 + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361526, I)
	a = m.M
	c = m.StepsLeft
	goto aL
L:
	if guarded && uint64(b+144) >= m.MaxMem || !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+4)) >= 1<<48 {
		panic(oob{})
	}
	hG = *(*int32)(unsafe.Add(a, uint64(b+144)))
	if hG&1 == 0 {
		goto aP
	}
	bk = e + 192
	co = 0
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bk)+8)) = co
	*(*int64)(unsafe.Add(a, uint64(bk))) = co
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+152)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+144)) = co
	if guarded && uint64(b+40) >= m.MaxMem || !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+8)) >= 1<<48 {
		panic(oob{})
	}
	kW = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	dz = Fn5774(m, kW, kX, co, e+184, e+144)
	a = m.M
	c = m.StepsLeft
	if dz == -5 {
		goto aQ
	}
	if dz < 0 {
		Z = base.I64_extend_i32_s(dz)
		goto c
	}
	cq = *(*int64)(unsafe.Add(a, uint64(e)+184))
	if guarded && uint64(cq+40) >= m.MaxMem || !guarded && uint64(cq+40)|(m.MemSize.Load()-uint64(cq+40+8)) >= 1<<48 {
		panic(oob{})
	}
	k3 = *(*int64)(unsafe.Add(a, uint64(cq+40)))
	k4 = *(*int64)(unsafe.Add(a, uint64(e)+192))
	d = k3 + k4
	if l2&2 == 0 {
		goto y
	}
	if guarded && uint64(d+26) >= m.MaxMem || !guarded && uint64(d+26)|(m.MemSize.Load()-uint64(d+26+2)) >= 1<<48 {
		panic(oob{})
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint64(d+26))))
	if hJ != 0 {
		goto y
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
		panic(oob{})
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint64(d))))
	if hK != 0 {
		goto y
	}
	Z = -116
c:
	hl = *(*int64)(unsafe.Add(a, uint64(e)+184))
	if hl != 0 {
		goto aR
	}
aS:
	oy = m.G0
	d6 = oy - 16
	m.G0 = d6
	if !guarded && uint64(b+208)|(m.MemSize.Load()-uint64(b+208+8)) >= 1<<48 {
		panic(oob{})
	}
	hm = *(*int64)(unsafe.Add(a, uint64(b+208)))
	if hm == 0 {
		goto M
	}
	if hm == b+200 {
		goto M
	}
	m.StepsLeft = c - 1
	Fn4097(m, b)
	a = m.M
	c = m.StepsLeft
M:
	kv = 32768
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b))) = uint16(kv)
	m.StepsLeft = c - 1
	Fn4410(m, d6, b)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(b+32))) = 266816
	if !guarded && uint64(b+328)|(m.MemSize.Load()-uint64(b+328+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+328))) = 267072
	hn = b + 2
	kw = int32(*(*uint16)(unsafe.Add(a, uint64(hn))))
	kx = kw & 65527
	*(*uint16)(unsafe.Add(a, uint64(hn))) = uint16(kx)
	m.StepsLeft = c - 1
	Fn4104(m, b)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4105(m, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = d6 + 16
	U = Z
	goto b
aM:
	fa = -2
	if !guarded && m.MemSize.Load() < uint64(_consts[44]) {
		panic(oob{})
	}
	cl = *(*int64)(unsafe.Add(a, _consts[45]))
	if !guarded && m.MemSize.Load() < uint64(_consts[46]) {
		panic(oob{})
	}
	cm = int64(*(*uint32)(unsafe.Add(a, _consts[47])))
	cn = int64(*(*uint32)(unsafe.Add(a, _consts[44])))
	m.StepsLeft = c - 1
	Fn1364(m, 1123904)
	a = m.M
	c = m.StepsLeft
	fb = 0
	bi = 7046029254386353131
	aj = l1*l0 ^ int64(uint64(l1+bi)>>6)
	if guarded && uint64(cl+cm&(int64(uint64(aj^bi)>>(uint(cn)%64))^aj)<<3) >= m.MaxMem || !guarded && uint64(cl+cm&(int64(uint64(aj^bi)>>(uint(cn)%64))^aj)<<3)|(m.MemSize.Load()-uint64(cl+cm&(int64(uint64(aj^bi)>>(uint(cn)%64))^aj)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(cl+cm&(int64(uint64(aj^bi)>>(uint(cn)%64))^aj)<<3)))
	if fc == fb {
		C = fb
		goto p
	}
	fd = 0
	fe = fc - 200
	if fe == fd {
		C = fd
		goto p
	}
	W = fe
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(W+40) >= m.MaxMem || !guarded && uint64(W+40)|(m.MemSize.Load()-uint64(W+40+8)) >= 1<<48 {
		panic(oob{})
	}
	kL = *(*int64)(unsafe.Add(a, uint64(W+40)))
	if kL != l0 {
		goto N
	}
	m.StepsLeft = c - 1
	d7 = m.T0[int64(2532)].(func(*base.Module, int64, int64, int64) int32)(m, W, l1, 0)
	a = m.M
	c = m.StepsLeft
	if d7 == 0 {
		goto N
	}
	if d7 != 1 {
		C = 0
		goto p
	}
	C = W
p:
	kM = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[48]) {
		panic(oob{})
	}
	ht = int32(base.AtomicRmwAddLane(unsafe.Add(a, _consts[49]), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	hu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if hu != 0 {
		goto aU
	}
aV:
	if C == 0 {
		U = fa
		goto b
	}
	if guarded && uint64(C+144) >= m.MaxMem || !guarded && uint64(C+144)|(m.MemSize.Load()-uint64(C+144+4)) >= 1<<48 {
		panic(oob{})
	}
	hv = *(*int32)(unsafe.Add(a, uint64(C+144)))
	if hv&1 != 0 {
		goto aW
	}
aX:
	if !guarded && uint64(C+208)|(m.MemSize.Load()-uint64(C+208+8)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int64)(unsafe.Add(a, uint64(C+208)))
	if kS != 0 {
		goto aY
	}
	m.StepsLeft = c - 1
	Fn4105(m, C)
	a = m.M
	c = m.StepsLeft
	U = fa
	goto b
aZ:
	C = 0
	goto p
N:
	if !guarded && uint64(W+200)|(m.MemSize.Load()-uint64(W+200+8)) >= 1<<48 {
		panic(oob{})
	}
	ff = *(*int64)(unsafe.Add(a, uint64(W+200)))
	if ff != 0 {
		goto a0
	}
a1:
	goto aZ
a0:
	fg = ff - 200
	if fg != 0 {
		W = fg
		goto aT
	}
	goto a1
aU:
	m.StepsLeft = c - 1
	Fn218(m, 1123904)
	a = m.M
	c = m.StepsLeft
	goto aV
aW:
	ak = 0
	fh = m.G0
	J = fh + -64
	m.G0 = J
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+56)) = ak
	*(*int64)(unsafe.Add(a, uint64(J)+48)) = ak
	*(*int64)(unsafe.Add(a, uint64(J)+40)) = ak
	*(*int64)(unsafe.Add(a, uint64(J)+32)) = ak
	*(*int64)(unsafe.Add(a, uint64(J)+24)) = ak
	*(*int64)(unsafe.Add(a, uint64(J)+16)) = ak
	*(*int64)(unsafe.Add(a, uint64(J)+8)) = ak
	*(*int64)(unsafe.Add(a, uint64(J))) = ak
	B = C + 128
	m.StepsLeft = c - 1
	Fn1364(m, B)
	a = m.M
	c = m.StepsLeft
	aV = C + 144
	hw = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if hw&1 == 0 {
		goto a2
	}
	m.StepsLeft = c - 1
	Fn1229(m, J, aV)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	dO = Fn1228(m, aV)
	a = m.M
	c = m.StepsLeft
	dP = fh + -40
	m.StepsLeft = c - 1
	kO = Fn1242(m, dO, dP, 2)
	a = m.M
	c = m.StepsLeft
	hz = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if hz&1 != 0 {
		goto O
	}
a3:
	m.StepsLeft = c - 1
	Fn1222(m, dO, dP)
	a = m.M
	c = m.StepsLeft
	hD = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if hD&1 != 0 {
		goto a4
	}
a5:
	kR = 0
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+2)) >= 1<<48 {
		panic(oob{})
	}
	hE = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(B)), 65535, base.Ui32(int32(1))))
	hF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if hF != 0 {
		goto a6
	}
P:
	m.G0 = J - -64
	goto aX
a2:
	kN = 0
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+2)) >= 1<<48 {
		panic(oob{})
	}
	hx = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(B)), 65535, base.Ui32(int32(1))))
	hy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if hy != 0 {
		goto a7
	}
a8:
	goto P
a7:
	m.StepsLeft = c - 1
	Fn218(m, B)
	a = m.M
	c = m.StepsLeft
	goto a8
O:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kP = 0
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+2)) >= 1<<48 {
		panic(oob{})
	}
	hA = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(B)), 65535, base.Ui32(int32(1))))
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if hB != 0 {
		goto a9
	}
ba:
	m.StepsLeft = c - 1
	Fn921(m)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1364(m, B)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	kQ = Fn1242(m, dO, dP, 2)
	a = m.M
	c = m.StepsLeft
	hC = int32(*(*uint8)(unsafe.Add(a, uint64(aV))))
	if hC&1 != 0 {
		goto O
	}
	goto a3
a9:
	m.StepsLeft = c - 1
	Fn218(m, B)
	a = m.M
	c = m.StepsLeft
	goto ba
a4:
	fi = 0
	m.StepsLeft = c - 1
	Fn322(m, 266234, 546, fi, fi)
	a = m.M
	c = m.StepsLeft
	goto a5
a6:
	m.StepsLeft = c - 1
	Fn218(m, B)
	a = m.M
	c = m.StepsLeft
	goto P
aY:
	b = C
	goto L
Q:
	m.StepsLeft = c - 1
	Fn4105(m, b)
	a = m.M
	c = m.StepsLeft
	U = hr
	goto b
j:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = b9
	ca = 0
	oA = m.G0
	z = oA - 128
	m.G0 = z
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+120)) = ca
	*(*int64)(unsafe.Add(a, uint64(z)+112)) = ca
	*(*int64)(unsafe.Add(a, uint64(z)+104)) = ca
	if guarded && uint64(b+40) >= m.MaxMem || !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+8)) >= 1<<48 {
		panic(oob{})
	}
	dx = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(dx+912) >= m.MaxMem || !guarded && uint64(dx+912)|(m.MemSize.Load()-uint64(dx+912+8)) >= 1<<48 {
		panic(oob{})
	}
	ho = *(*int64)(unsafe.Add(a, uint64(dx+912)))
	cb = ho + 504
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	oB = *(*int64)(unsafe.Add(a, uint64(cb)))
	if oB&2 != ca {
		goto R
	}
	oC = *(*int64)(unsafe.Add(a, uint64(cb)))
	if oC&8 != 0 {
		goto R
	}
	m.StepsLeft = c - 1
	ky = Fn15832(m, ho+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if ky == 0 {
		goto bb
	}
	*(*int64)(unsafe.Add(a, uint64(z)+104)) = 348758
	*(*int64)(unsafe.Add(a, uint64(z)+120)) = e + 16
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	oD = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	oE = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(z)+112)) = z + 120
	oF = m.G1
	*(*int64)(unsafe.Add(a, uint64(z+32))) = oF + 1528
	*(*int64)(unsafe.Add(a, uint64(z+24))) = oD
	*(*int32)(unsafe.Add(a, uint64(z+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(z)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(z+40))) = z + 104
	*(*int64)(unsafe.Add(a, uint64(z))) = oE + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, z)
	a = m.M
	c = m.StepsLeft
bb:
	hp = b + 40
	oG = *(*int64)(unsafe.Add(a, uint64(hp)))
	hq = 0
	m.StepsLeft = c - 1
	Fn4628(m, oG, b, 5, hq, hq, -117, 2080)
	a = m.M
	c = m.StepsLeft
	oH = *(*int64)(unsafe.Add(a, uint64(hp)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	kz = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, oH, 0, 0, kz, ca, l3, l4)
	a = m.M
	c = m.StepsLeft
R:
	m.G0 = z + 128
	hr = -117
	goto Q
S:
	if guarded && uint64(b+32) >= m.MaxMem || !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+8)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(b+32)))
	if l2&4 != 0 {
		U = b
		goto b
	}
	if base.B2i32(oz == 266816) == 0 {
		U = b
		goto b
	}
	b9 = 348719
	goto j
aP:
	bj = b - 152
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+8)) >= 1<<48 {
		panic(oob{})
	}
	kT = *(*int64)(unsafe.Add(a, uint64(bj)))
	fk = kT & 2097152
	if l2&8 != 0 {
		goto bc
	}
	if fk == 0 {
		goto S
	}
	if l2&2 != 0 {
		hr = -116
		goto Q
	}
	b9 = 348694
	goto j
bc:
	if fk == 0 {
		goto bd
	}
	fl = 348660
	kU = *(*int64)(unsafe.Add(a, uint64(bj)))
	if kU&8589934592 != 0 {
		b9 = fl
		goto j
	}
	if guarded && uint64(b-168) >= m.MaxMem || !guarded && uint64(b-168)|(m.MemSize.Load()-uint64(b-168+8)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(b-168)))
	if kV != 0 {
		b9 = fl
		goto j
	}
	goto S
bd:
	b9 = 348638
	goto j
aQ:
	dQ = 348761
	dA = 5040
	dR = *(*int64)(unsafe.Add(a, uint64(e)+144))
	bl = 0
	kY = m.G0
	g = kY - 128
	m.G0 = g
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+120)) = bl
	*(*int64)(unsafe.Add(a, uint64(g)+112)) = bl
	*(*int64)(unsafe.Add(a, uint64(g)+104)) = bl
	cp = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cp+912) >= m.MaxMem || !guarded && uint64(cp+912)|(m.MemSize.Load()-uint64(cp+912+8)) >= 1<<48 {
		panic(oob{})
	}
	fm = *(*int64)(unsafe.Add(a, uint64(cp+912)))
	bm = fm + 504
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	kZ = *(*int64)(unsafe.Add(a, uint64(bm)))
	if kZ&2 != bl {
		goto T
	}
	k0 = *(*int64)(unsafe.Add(a, uint64(bm)))
	if k0&8 != 0 {
		goto T
	}
	m.StepsLeft = c - 1
	hH = Fn15832(m, fm+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if hH == 0 {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint64(g)+104)) = 346607
	*(*int64)(unsafe.Add(a, uint64(g)+120)) = bl
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	fn = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	fo = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(g)+112)) = g + 120
	fp = m.G1
	if dR != 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint64(g+32))) = fp + 1528
	*(*int64)(unsafe.Add(a, uint64(g+24))) = fn
	*(*int32)(unsafe.Add(a, uint64(g+16))) = dA
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = dQ
	*(*int64)(unsafe.Add(a, uint64(g+40))) = g + 104
	*(*int64)(unsafe.Add(a, uint64(g))) = fo + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, g)
	a = m.M
	c = m.StepsLeft
U:
	fq = b + 40
	k1 = *(*int64)(unsafe.Add(a, uint64(fq)))
	fr = 0
	m.StepsLeft = c - 1
	Fn4628(m, k1, b, 5, fr, fr, -5, 2080)
	a = m.M
	c = m.StepsLeft
	k2 = *(*int64)(unsafe.Add(a, uint64(fq)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	hI = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, k2, 0, 5, hI, dR, dQ, dA)
	a = m.M
	c = m.StepsLeft
T:
	m.G0 = g + 128
	Z = -5
	goto c
be:
	*(*int64)(unsafe.Add(a, uint64(g+88))) = fp + 1528
	*(*int64)(unsafe.Add(a, uint64(g+80))) = dR
	*(*int64)(unsafe.Add(a, uint64(g+72))) = fn
	if guarded && uint64(g - -64) >= m.MaxMem || !guarded && uint64(g - -64)|(m.MemSize.Load()-uint64(g - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g - -64))) = dA
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = dQ
	*(*int64)(unsafe.Add(a, uint64(g+96))) = g + 104
	*(*int64)(unsafe.Add(a, uint64(g)+48)) = fo + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361576, g+48)
	a = m.M
	c = m.StepsLeft
	goto U
y:
	dS = *(*int64)(unsafe.Add(a, uint64(b+40)))
	bn = dS + 912
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+8)) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int64)(unsafe.Add(a, uint64(bn)))
	if guarded && uint64(cr+180) >= m.MaxMem || !guarded && uint64(cr+180)|(m.MemSize.Load()-uint64(cr+180+4)) >= 1<<48 {
		panic(oob{})
	}
	hL = *(*int32)(unsafe.Add(a, uint64(cr+180)))
	if 129 <= hL {
		goto bf
	}
	hO = 0
	if !guarded && uint64(b+680)|(m.MemSize.Load()-uint64(b+680+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+680))) = uint16(hO)
bg:
	f = b - 232
	cu = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(cu+104) >= m.MaxMem || !guarded && uint64(cu+104)|(m.MemSize.Load()-uint64(cu+104+8)) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int64)(unsafe.Add(a, uint64(cu+104)))
	if guarded && uint64(cv+101) >= m.MaxMem || !guarded && uint64(cv+101)|(m.MemSize.Load()-uint64(cv+101+1)) >= 1<<48 {
		panic(oob{})
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint64(cv+101))))
	if hP&4 != 0 {
		goto bh
	}
	aE = dS
bi:
	if guarded && uint64(aE+912) >= m.MaxMem || !guarded && uint64(aE+912)|(m.MemSize.Load()-uint64(aE+912+8)) >= 1<<48 {
		panic(oob{})
	}
	cx = *(*int64)(unsafe.Add(a, uint64(aE+912)))
	if guarded && uint64(cx+104) >= m.MaxMem || !guarded && uint64(cx+104)|(m.MemSize.Load()-uint64(cx+104+8)) >= 1<<48 {
		panic(oob{})
	}
	aF = *(*int64)(unsafe.Add(a, uint64(cx+104)))
	if guarded && uint64(aF+72) >= m.MaxMem || !guarded && uint64(aF+72)|(m.MemSize.Load()-uint64(aF+72+4)) >= 1<<48 {
		panic(oob{})
	}
	hW = *(*int32)(unsafe.Add(a, uint64(aF+72)))
	if hW != 0 {
		T = aE
		goto q
	}
	if !guarded && uint64(aF+101)|(m.MemSize.Load()-uint64(aF+101+1)) >= 1<<48 {
		panic(oob{})
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint64(aF+101))))
	if hX&4 == 0 {
		T = aE
		goto q
	}
	bq = 124
	if guarded && uint64(d+bq) >= m.MaxMem || !guarded && uint64(d+bq)|(m.MemSize.Load()-uint64(d+bq+2)) >= 1<<48 {
		panic(oob{})
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint64(d+bq))))
	hY = 0
	lf = m.G0
	ap = lf - 16
	m.G0 = ap
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ap)+14)) = uint16(hY)
	if guarded && uint64(f+984) >= m.MaxMem || !guarded && uint64(f+984)|(m.MemSize.Load()-uint64(f+984+4)) >= 1<<48 {
		panic(oob{})
	}
	hZ = *(*int32)(unsafe.Add(a, uint64(f+984)))
	m.StepsLeft = c - 1
	h0 = Fn8361(m, hZ, d, bq)
	a = m.M
	c = m.StepsLeft
	fA = 2
	m.StepsLeft = c - 1
	h1 = Fn8361(m, h0, ap+14, fA)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ee = Fn8361(m, h1, d+126, fA)
	a = m.M
	c = m.StepsLeft
	cy = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cy+912) >= m.MaxMem || !guarded && uint64(cy+912)|(m.MemSize.Load()-uint64(cy+912+8)) >= 1<<48 {
		panic(oob{})
	}
	cz = *(*int64)(unsafe.Add(a, uint64(cy+912)))
	if guarded && uint64(cz+180) >= m.MaxMem || !guarded && uint64(cz+180)|(m.MemSize.Load()-uint64(cz+180+4)) >= 1<<48 {
		panic(oob{})
	}
	h2 = *(*int32)(unsafe.Add(a, uint64(cz+180)))
	if 129 <= h2 {
		goto bj
	}
	dC = ee
bk:
	m.G0 = ap + 16
	aW = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(aW+912) >= m.MaxMem || !guarded && uint64(aW+912)|(m.MemSize.Load()-uint64(aW+912+8)) >= 1<<48 {
		panic(oob{})
	}
	cC = *(*int64)(unsafe.Add(a, uint64(aW+912)))
	if guarded && uint64(cC+180) >= m.MaxMem || !guarded && uint64(cC+180)|(m.MemSize.Load()-uint64(cC+180+4)) >= 1<<48 {
		panic(oob{})
	}
	h7 = *(*int32)(unsafe.Add(a, uint64(cC+180)))
	if h7 < 129 {
		goto V
	}
	if !guarded && uint64(b+680)|(m.MemSize.Load()-uint64(b+680+2)) >= 1<<48 {
		panic(oob{})
	}
	h8 = int32(*(*uint16)(unsafe.Add(a, uint64(b+680))))
	if uint32(h8) < 4 {
		goto V
	}
	if !guarded && uint64(d+130)|(m.MemSize.Load()-uint64(d+130+2)) >= 1<<48 {
		panic(oob{})
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint64(d+130))))
	eh = dC
	ei = h9<<16 | ed
bl:
	if eh == ei {
		T = aW
		goto q
	}
	cD = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(cD+168) >= m.MaxMem || !guarded && uint64(cD+168)|(m.MemSize.Load()-uint64(cD+168+1)) >= 1<<48 {
		panic(oob{})
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint64(cD+168))))
	if ia&32 != 0 {
		T = aW
		goto q
	}
	aX = 0
	lg = m.G0
	l = lg - 128
	m.G0 = l
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+120)) = aX
	*(*int64)(unsafe.Add(a, uint64(l)+112)) = aX
	*(*int64)(unsafe.Add(a, uint64(l)+104)) = aX
	cE = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cE+912) >= m.MaxMem || !guarded && uint64(cE+912)|(m.MemSize.Load()-uint64(cE+912+8)) >= 1<<48 {
		panic(oob{})
	}
	fB = *(*int64)(unsafe.Add(a, uint64(cE+912)))
	br = fB + 504
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	lh = *(*int64)(unsafe.Add(a, uint64(br)))
	if lh&2 != aX {
		goto W
	}
	li = *(*int64)(unsafe.Add(a, uint64(br)))
	if li&8 != 0 {
		goto W
	}
	m.StepsLeft = c - 1
	ib = Fn15832(m, fB+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if ib == 0 {
		goto bm
	}
	*(*int64)(unsafe.Add(a, uint64(l)+104)) = 346792
	*(*int64)(unsafe.Add(a, uint64(l)+120)) = aX
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	lj = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	lk = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(l)+112)) = l + 120
	ll = m.G1
	*(*int64)(unsafe.Add(a, uint64(l+32))) = ll + 1528
	*(*int64)(unsafe.Add(a, uint64(l+24))) = lj
	*(*int32)(unsafe.Add(a, uint64(l+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(l+40))) = l + 104
	*(*int64)(unsafe.Add(a, uint64(l))) = lk + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, l)
	a = m.M
	c = m.StepsLeft
bm:
	fC = b + 40
	lm = *(*int64)(unsafe.Add(a, uint64(fC)))
	fD = 0
	m.StepsLeft = c - 1
	Fn4628(m, lm, b, 5, fD, fD, -74, 2080)
	a = m.M
	c = m.StepsLeft
	ln = *(*int64)(unsafe.Add(a, uint64(fC)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	ic = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, ln, 0, 74, ic, aX, l3, l4)
	a = m.M
	c = m.StepsLeft
W:
	m.G0 = l + 128
	Z = -74
	goto c
a:
	Z = -117
	goto c
bf:
	if guarded && uint64(d+128) >= m.MaxMem || !guarded && uint64(d+128)|(m.MemSize.Load()-uint64(d+128+2)) >= 1<<48 {
		panic(oob{})
	}
	cd = int32(*(*uint16)(unsafe.Add(a, uint64(d+128))))
	if !guarded && uint64(b+680)|(m.MemSize.Load()-uint64(b+680+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+680))) = uint16(cd)
	cs = *(*int64)(unsafe.Add(a, uint64(bn)))
	if guarded && uint64(cs+180) >= m.MaxMem || !guarded && uint64(cs+180)|(m.MemSize.Load()-uint64(cs+180+4)) >= 1<<48 {
		panic(oob{})
	}
	d8 = *(*int32)(unsafe.Add(a, uint64(cs+180)))
	if base.B2i32(cd&3 == 0)&base.B2i32(cd+128 <= d8) != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint64(e)+132)) = d8
	*(*int32)(unsafe.Add(a, uint64(e)+128)) = cd
	bo = 0
	fs = 128
	k5 = m.G0
	k = k5 - fs
	m.G0 = k
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+120)) = bo
	*(*int64)(unsafe.Add(a, uint64(k)+112)) = bo
	*(*int64)(unsafe.Add(a, uint64(k)+104)) = bo
	ct = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(ct+912) >= m.MaxMem || !guarded && uint64(ct+912)|(m.MemSize.Load()-uint64(ct+912+8)) >= 1<<48 {
		panic(oob{})
	}
	ft = *(*int64)(unsafe.Add(a, uint64(ct+912)))
	bp = ft + 504
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(bp)))
	if k6&2 != bo {
		goto X
	}
	k7 = *(*int64)(unsafe.Add(a, uint64(bp)))
	if k7&8 != 0 {
		goto X
	}
	m.StepsLeft = c - 1
	hM = Fn15832(m, ft+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if hM == 0 {
		goto bn
	}
	*(*int64)(unsafe.Add(a, uint64(k)+104)) = 346751
	*(*int64)(unsafe.Add(a, uint64(k)+120)) = e + fs
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	k9 = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(k)+112)) = k + 120
	la = m.G1
	*(*int64)(unsafe.Add(a, uint64(k+32))) = la + 1528
	*(*int64)(unsafe.Add(a, uint64(k+24))) = k8
	*(*int32)(unsafe.Add(a, uint64(k+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(k+40))) = k + 104
	*(*int64)(unsafe.Add(a, uint64(k))) = k9 + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, k)
	a = m.M
	c = m.StepsLeft
bn:
	fu = b + 40
	lb = *(*int64)(unsafe.Add(a, uint64(fu)))
	fv = 0
	m.StepsLeft = c - 1
	Fn4628(m, lb, b, 5, fv, fv, -117, 2080)
	a = m.M
	c = m.StepsLeft
	lc = *(*int64)(unsafe.Add(a, uint64(fu)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	hN = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, lc, 0, 0, hN, bo, l3, l4)
	a = m.M
	c = m.StepsLeft
X:
	m.G0 = k + 128
	goto a
bh:
	cw = *(*int64)(unsafe.Add(a, uint64(dS+912)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	ld = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	*(*uint32)(unsafe.Add(a, uint64(e)+144)) = uint32(ld)
	if guarded && uint64(d+100) >= m.MaxMem || !guarded && uint64(d+100)|(m.MemSize.Load()-uint64(d+100+4)) >= 1<<48 {
		panic(oob{})
	}
	hQ = *(*int32)(unsafe.Add(a, uint64(d+100)))
	*(*int32)(unsafe.Add(a, uint64(e)+180)) = hQ
	if guarded && uint64(cw+1188) >= m.MaxMem || !guarded && uint64(cw+1188)|(m.MemSize.Load()-uint64(cw+1188+4)) >= 1<<48 {
		panic(oob{})
	}
	hR = *(*int32)(unsafe.Add(a, uint64(cw+1188)))
	if guarded {
		if uint64(e+144)+1 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(e+144) >= m.MaxMem {
			panic(oob{})
		}
	}
	aO = hR
	al = e + 144
	fw = 4
bo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(al+1)|(m.MemSize.Load()-uint64(al+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint64(al+1))))
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+1)) >= 1<<48 {
		panic(oob{})
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint64(al))))
	ah = 255
	X = 2
	am = 503552
	if guarded && uint64(base.I64_extend_i32_u(cf^aO&ah)<<(uint(X)%64)+am) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(cf^aO&ah)<<(uint(X)%64)+am)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(cf^aO&ah)<<(uint(X)%64)+am+4)) >= 1<<48 {
		panic(oob{})
	}
	hS = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(cf^aO&ah)<<(uint(X)%64)+am)))
	d9 = 8
	a9 = hS ^ int32(uint32(aO)>>(uint(d9)%32))
	if guarded && uint64(base.I64_extend_i32_u(ce^a9&ah)<<(uint(X)%64)+am) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ce^a9&ah)<<(uint(X)%64)+am)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ce^a9&ah)<<(uint(X)%64)+am+4)) >= 1<<48 {
		panic(oob{})
	}
	hT = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ce^a9&ah)<<(uint(X)%64)+am)))
	ea = hT ^ int32(uint32(a9)>>(uint(d9)%32))
	fx = fw - X
	if fx != 0 {
		aO = ea
		al = al + X
		fw = fx
		goto bo
	}
	if guarded {
		if uint64(e+180)+1 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(e+180) >= m.MaxMem {
			panic(oob{})
		}
	}
	aP = ea
	an = e + 180
	fy = 4
bp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(an+1)|(m.MemSize.Load()-uint64(an+1+1)) >= 1<<48 {
		panic(oob{})
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint64(an+1))))
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+1)) >= 1<<48 {
		panic(oob{})
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint64(an))))
	ai = 255
	Y = 2
	ao = 503552
	if guarded && uint64(base.I64_extend_i32_u(ch^aP&ai)<<(uint(Y)%64)+ao) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ch^aP&ai)<<(uint(Y)%64)+ao)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ch^aP&ai)<<(uint(Y)%64)+ao+4)) >= 1<<48 {
		panic(oob{})
	}
	hU = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ch^aP&ai)<<(uint(Y)%64)+ao)))
	eb = 8
	ba = hU ^ int32(uint32(aP)>>(uint(eb)%32))
	if guarded && uint64(base.I64_extend_i32_u(cg^ba&ai)<<(uint(Y)%64)+ao) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(cg^ba&ai)<<(uint(Y)%64)+ao)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(cg^ba&ai)<<(uint(Y)%64)+ao+4)) >= 1<<48 {
		panic(oob{})
	}
	hV = *(*int32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(cg^ba&ai)<<(uint(Y)%64)+ao)))
	ec = hV ^ int32(uint32(ba)>>(uint(eb)%32))
	fz = fy - Y
	if fz != 0 {
		aP = ec
		an = an + Y
		fy = fz
		goto bp
	}
	if !guarded && uint64(b+752)|(m.MemSize.Load()-uint64(b+752+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+752))) = ec
	le = *(*int64)(unsafe.Add(a, uint64(b+40)))
	aE = le
	goto bi
q:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+2)) >= 1<<48 {
		panic(oob{})
	}
	id = int32(*(*uint16)(unsafe.Add(a, uint64(d))))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b))) = uint16(id)
	aG = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(aG+104) >= m.MaxMem || !guarded && uint64(aG+104)|(m.MemSize.Load()-uint64(aG+104+8)) >= 1<<48 {
		panic(oob{})
	}
	cF = *(*int64)(unsafe.Add(a, uint64(aG+104)))
	if guarded && uint64(cF+101) >= m.MaxMem || !guarded && uint64(cF+101)|(m.MemSize.Load()-uint64(cF+101+1)) >= 1<<48 {
		panic(oob{})
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint64(cF+101))))
	if ie&32 == 0 {
		E = cc
		goto z
	}
	if !guarded && uint64(aG+180)|(m.MemSize.Load()-uint64(aG+180+4)) >= 1<<48 {
		panic(oob{})
	}
	ig = *(*int32)(unsafe.Add(a, uint64(aG+180)))
	if ig < 129 {
		E = cc
		goto z
	}
	if !guarded && uint64(b+680)|(m.MemSize.Load()-uint64(b+680+2)) >= 1<<48 {
		panic(oob{})
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint64(b+680))))
	if uint32(ih) < 32 {
		E = cc
		goto z
	}
	if !guarded && uint64(d+156)|(m.MemSize.Load()-uint64(d+156+4)) >= 1<<48 {
		panic(oob{})
	}
	ii = *(*int32)(unsafe.Add(a, uint64(d+156)))
	E = ii
z:
	if !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+2)) >= 1<<48 {
		panic(oob{})
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint64(d+24))))
	ek = int32(*(*uint16)(unsafe.Add(a, uint64(d+2))))
	if guarded && uint64(T+1136) >= m.MaxMem || !guarded && uint64(T+1136)|(m.MemSize.Load()-uint64(T+1136+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(T+1136)))
	if guarded && uint64(T+912) >= m.MaxMem || !guarded && uint64(T+912)|(m.MemSize.Load()-uint64(T+912+8)) >= 1<<48 {
		panic(oob{})
	}
	cG = *(*int64)(unsafe.Add(a, uint64(T+912)))
	if guarded && uint64(cG+121) >= m.MaxMem || !guarded && uint64(cG+121)|(m.MemSize.Load()-uint64(cG+121+1)) >= 1<<48 {
		panic(oob{})
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint64(cG+121))))
	if ij&32 != 0 {
		goto bq
	}
	if !guarded && uint64(d+122)|(m.MemSize.Load()-uint64(d+122+2)) >= 1<<48 {
		panic(oob{})
	}
	ik = int32(*(*uint16)(unsafe.Add(a, uint64(d+122))))
	el = 16
	il = int32(*(*uint16)(unsafe.Add(a, uint64(d+120))))
	Q = ik<<(uint(el)%32) | ej
	R = il<<(uint(el)%32) | ek
br:
	lo = m.G0
	ae = lo - 16
	m.G0 = ae
	if guarded && uint64(i+60) >= m.MaxMem || !guarded && uint64(i+60)|(m.MemSize.Load()-uint64(i+60+4)) >= 1<<48 {
		panic(oob{})
	}
	aA = *(*int32)(unsafe.Add(a, uint64(i+60)))
	if uint32(aA) <= 5 {
		goto bs
	}
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ae)+12)) = 1
	*(*int32)(unsafe.Add(a, uint64(ae)+4)) = 0
	*(*int32)(unsafe.Add(a, uint64(ae)+8)) = R
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	lp = *(*int64)(unsafe.Add(a, uint64(i)))
	m.StepsLeft = c - 1
	lq = Fn8270(m, ae+4, lp, base.I64_extend_i32_u(aA), 12, 1261)
	a = m.M
	c = m.StepsLeft
	K = lq
k:
	if K == 0 {
		goto bt
	}
	if guarded && uint64(K+4) >= m.MaxMem || !guarded && uint64(K+4)|(m.MemSize.Load()-uint64(K+4+4)) >= 1<<48 {
		panic(oob{})
	}
	ir = *(*int32)(unsafe.Add(a, uint64(K+4)))
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+4)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int32)(unsafe.Add(a, uint64(K)))
	aa = ir + (R - is)
e:
	m.G0 = ae + 16
	*(*int32)(unsafe.Add(a, uint64(b+24))) = aa
	cH = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cH+1136) >= m.MaxMem || !guarded && uint64(cH+1136)|(m.MemSize.Load()-uint64(cH+1136+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(cH+1136)))
	lr = m.G0
	af = lr - 16
	m.G0 = af
	bs = j - -64
	if guarded && uint64(j+124) >= m.MaxMem || !guarded && uint64(j+124)|(m.MemSize.Load()-uint64(j+124+4)) >= 1<<48 {
		panic(oob{})
	}
	aB = *(*int32)(unsafe.Add(a, uint64(j+124)))
	if uint32(aB) <= 5 {
		goto bu
	}
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(af)+12)) = 1
	*(*int32)(unsafe.Add(a, uint64(af)+4)) = 0
	*(*int32)(unsafe.Add(a, uint64(af)+8)) = Q
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(bs)))
	m.StepsLeft = c - 1
	lt = Fn8270(m, af+4, ls, base.I64_extend_i32_u(aB), 12, 1261)
	a = m.M
	c = m.StepsLeft
	L = lt
l:
	if L == 0 {
		goto bv
	}
	if guarded && uint64(L+4) >= m.MaxMem || !guarded && uint64(L+4)|(m.MemSize.Load()-uint64(L+4+4)) >= 1<<48 {
		panic(oob{})
	}
	iy = *(*int32)(unsafe.Add(a, uint64(L+4)))
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+4)) >= 1<<48 {
		panic(oob{})
	}
	iz = *(*int32)(unsafe.Add(a, uint64(L)))
	ab = iy + (Q - iz)
f:
	m.G0 = af + 16
	*(*int32)(unsafe.Add(a, uint64(b+28))) = ab
	lu = m.G0
	ag = lu - 16
	m.G0 = ag
	if !guarded && m.MemSize.Load() < uint64(_consts[52]) {
		panic(oob{})
	}
	aC = *(*int32)(unsafe.Add(a, _consts[53]))
	if uint32(aC) <= 5 {
		goto bw
	}
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ag)+12)) = 1
	*(*int32)(unsafe.Add(a, uint64(ag)+4)) = 0
	*(*int32)(unsafe.Add(a, uint64(ag)+8)) = E
	lv = *(*int64)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = c - 1
	lw = Fn8270(m, ag+4, lv, base.I64_extend_i32_u(aC), 12, 1261)
	a = m.M
	c = m.StepsLeft
	N = lw
m:
	if N == 0 {
		goto bx
	}
	if guarded && uint64(N+4) >= m.MaxMem || !guarded && uint64(N+4)|(m.MemSize.Load()-uint64(N+4+4)) >= 1<<48 {
		panic(oob{})
	}
	iF = *(*int32)(unsafe.Add(a, uint64(N+4)))
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+4)) >= 1<<48 {
		panic(oob{})
	}
	iG = *(*int32)(unsafe.Add(a, uint64(N)))
	ac = iF + (E - iG)
g:
	m.G0 = ag + 16
	if !guarded && uint64(b+756)|(m.MemSize.Load()-uint64(b+756+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+756))) = ac
	if !guarded && uint64(d+26)|(m.MemSize.Load()-uint64(d+26+2)) >= 1<<48 {
		panic(oob{})
	}
	eB = int32(*(*uint16)(unsafe.Add(a, uint64(d+26))))
	eC = *(*int32)(unsafe.Add(a, uint64(b+72)))
	if eB == 0 {
		goto by
	}
	if eC == 0 {
		goto bz
	}
bA:
	*(*int32)(unsafe.Add(a, uint64(b+72))) = eB
Y:
	eD = 0
	if guarded && uint64(b-156) >= m.MaxMem || !guarded && uint64(b-156)|(m.MemSize.Load()-uint64(b-156+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-156))) = eD
	*(*uint16)(unsafe.Add(a, uint64(b+682))) = uint16(eD)
	iH = *(*int32)(unsafe.Add(a, uint64(d+20)))
	if guarded && uint64(b-172) >= m.MaxMem || !guarded && uint64(b-172)|(m.MemSize.Load()-uint64(b-172+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-172))) = iH
	iI = *(*int32)(unsafe.Add(a, uint64(b+72)))
	if iI != 0 {
		goto r
	}
	if dy != 0 {
		goto Z
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint64(b))))
	if iJ == 0 {
		goto Z
	}
	if l1 == 5 {
		goto r
	}
	cK = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cK+912) >= m.MaxMem || !guarded && uint64(cK+912)|(m.MemSize.Load()-uint64(cK+912+8)) >= 1<<48 {
		panic(oob{})
	}
	cL = *(*int64)(unsafe.Add(a, uint64(cK+912)))
	if guarded && uint64(cL+168) >= m.MaxMem || !guarded && uint64(cL+168)|(m.MemSize.Load()-uint64(cL+168+2)) >= 1<<48 {
		panic(oob{})
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint64(cL+168))))
	if iK&4 != 0 {
		goto r
	}
	Z = -116
	goto c
bj:
	m.StepsLeft = c - 1
	ef = Fn8361(m, ee, d+128, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(f+912) >= m.MaxMem || !guarded && uint64(f+912)|(m.MemSize.Load()-uint64(f+912+2)) >= 1<<48 {
		panic(oob{})
	}
	h3 = int32(*(*uint16)(unsafe.Add(a, uint64(f+912))))
	if 4 <= uint32(h3) {
		goto bB
	}
	dB = 130
	eg = ef
bC:
	cA = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cA+912) >= m.MaxMem || !guarded && uint64(cA+912)|(m.MemSize.Load()-uint64(cA+912+8)) >= 1<<48 {
		panic(oob{})
	}
	cB = *(*int64)(unsafe.Add(a, uint64(cA+912)))
	if guarded && uint64(cB+180) >= m.MaxMem || !guarded && uint64(cB+180)|(m.MemSize.Load()-uint64(cB+180+4)) >= 1<<48 {
		panic(oob{})
	}
	h5 = *(*int32)(unsafe.Add(a, uint64(cB+180)))
	m.StepsLeft = c - 1
	h6 = Fn8361(m, eg, d+base.I64_extend_i32_u(dB), base.I64_extend_i32_u(h5-dB))
	a = m.M
	c = m.StepsLeft
	dC = h6
	goto bk
bB:
	m.StepsLeft = c - 1
	h4 = Fn8361(m, ef, ap+14, 2)
	a = m.M
	c = m.StepsLeft
	dB = 132
	eg = h4
	goto bC
V:
	eh = dC & 65535
	ei = ed
	goto bl
bq:
	Q = ej
	R = ek
	goto br
aa:
	if aA == 1 {
		aa = aQ
		goto e
	}
	fE = i + 12
	en = *(*int32)(unsafe.Add(a, uint64(fE)))
	if uint32(en) <= uint32(R) {
		goto bD
	}
bE:
	if aA == 2 {
		aa = aQ
		goto e
	}
	fF = i + 24
	eo = *(*int32)(unsafe.Add(a, uint64(fF)))
	if uint32(eo) <= uint32(R) {
		goto bF
	}
bG:
	if aA == 3 {
		aa = aQ
		goto e
	}
	fG = i + 36
	ep = *(*int32)(unsafe.Add(a, uint64(fG)))
	if uint32(ep) <= uint32(R) {
		goto bH
	}
bI:
	if aA == 4 {
		aa = aQ
		goto e
	}
	fH = i + 48
	eq = *(*int32)(unsafe.Add(a, uint64(fH)))
	if uint32(R) < uint32(eq) {
		aa = aQ
		goto e
	}
	iq = *(*int32)(unsafe.Add(a, uint64(i+56)))
	if uint32(eq+iq-1) < uint32(R) {
		aa = aQ
		goto e
	}
	K = fH
	goto k
bs:
	if aA == 0 {
		goto bJ
	}
	aQ = -1
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+4)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int32)(unsafe.Add(a, uint64(i)))
	if uint32(R) < uint32(em) {
		goto aa
	}
	im = *(*int32)(unsafe.Add(a, uint64(i+8)))
	if uint32(em+im-1) < uint32(R) {
		goto aa
	}
	K = i
	goto k
bJ:
	aa = -1
	goto e
bD:
	in = *(*int32)(unsafe.Add(a, uint64(i+20)))
	if uint32(R) <= uint32(en+in-1) {
		K = fE
		goto k
	}
	goto bE
bF:
	io = *(*int32)(unsafe.Add(a, uint64(i+32)))
	if uint32(R) <= uint32(eo+io-1) {
		K = fF
		goto k
	}
	goto bG
bH:
	ip = *(*int32)(unsafe.Add(a, uint64(i+44)))
	if uint32(R) <= uint32(ep+ip-1) {
		K = fG
		goto k
	}
	goto bI
bt:
	aa = -1
	goto e
ab:
	if aB == 1 {
		ab = aR
		goto f
	}
	bt = j + 76
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+4)) >= 1<<48 {
		panic(oob{})
	}
	es = *(*int32)(unsafe.Add(a, uint64(bt)))
	if uint32(es) <= uint32(Q) {
		goto bK
	}
bL:
	if aB == 2 {
		ab = aR
		goto f
	}
	fI = j + 88
	et = *(*int32)(unsafe.Add(a, uint64(fI)))
	if uint32(et) <= uint32(Q) {
		goto bM
	}
bN:
	if aB == 3 {
		ab = aR
		goto f
	}
	fJ = j + 100
	eu = *(*int32)(unsafe.Add(a, uint64(fJ)))
	if uint32(eu) <= uint32(Q) {
		goto bO
	}
bP:
	if aB == 4 {
		ab = aR
		goto f
	}
	fK = j + 112
	ev = *(*int32)(unsafe.Add(a, uint64(fK)))
	if uint32(Q) < uint32(ev) {
		ab = aR
		goto f
	}
	ix = *(*int32)(unsafe.Add(a, uint64(j+120)))
	if uint32(ev+ix-1) < uint32(Q) {
		ab = aR
		goto f
	}
	L = fK
	goto l
bu:
	if aB == 0 {
		goto bQ
	}
	aR = -1
	if guarded && uint64(j - -64) >= m.MaxMem || !guarded && uint64(j - -64)|(m.MemSize.Load()-uint64(j - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	er = *(*int32)(unsafe.Add(a, uint64(j - -64)))
	if uint32(Q) < uint32(er) {
		goto ab
	}
	if guarded && uint64(j+72) >= m.MaxMem || !guarded && uint64(j+72)|(m.MemSize.Load()-uint64(j+72+4)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int32)(unsafe.Add(a, uint64(j+72)))
	if uint32(er+it-1) < uint32(Q) {
		goto ab
	}
	L = bs
	goto l
bQ:
	ab = -1
	goto f
bK:
	iu = *(*int32)(unsafe.Add(a, uint64(j+84)))
	if uint32(Q) <= uint32(es+iu-1) {
		L = bt
		goto l
	}
	goto bL
bM:
	iv = *(*int32)(unsafe.Add(a, uint64(j+96)))
	if uint32(Q) <= uint32(et+iv-1) {
		L = fI
		goto l
	}
	goto bN
bO:
	iw = *(*int32)(unsafe.Add(a, uint64(j+108)))
	if uint32(Q) <= uint32(eu+iw-1) {
		L = fJ
		goto l
	}
	goto bP
bv:
	ab = -1
	goto f
ac:
	if aC == 1 {
		ac = aS
		goto g
	}
	lx = 1672588
	ex = *(*int32)(unsafe.Add(a, _consts[55]))
	if uint32(ex) <= uint32(E) {
		goto bR
	}
bS:
	if aC == 2 {
		ac = aS
		goto g
	}
	ly = 1672600
	ey = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(ey) <= uint32(E) {
		goto bT
	}
bU:
	if aC == 3 {
		ac = aS
		goto g
	}
	lz = 1672612
	ez = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(ez) <= uint32(E) {
		goto bV
	}
bW:
	if aC == 4 {
		ac = aS
		goto g
	}
	lA = 1672624
	eA = *(*int32)(unsafe.Add(a, _consts[58]))
	if uint32(E) < uint32(eA) {
		ac = aS
		goto g
	}
	iE = *(*int32)(unsafe.Add(a, _consts[59]))
	if uint32(eA+iE-1) < uint32(E) {
		ac = aS
		goto g
	}
	N = lA
	goto m
bw:
	if aC == 0 {
		goto bX
	}
	aS = -1
	ew = *(*int32)(unsafe.Add(a, _consts[54]))
	if uint32(E) < uint32(ew) {
		goto ac
	}
	iA = *(*int32)(unsafe.Add(a, _consts[60]))
	if uint32(ew+iA-1) < uint32(E) {
		goto ac
	}
	N = 1672576
	goto m
bX:
	ac = -1
	goto g
bR:
	iB = *(*int32)(unsafe.Add(a, _consts[61]))
	if uint32(E) <= uint32(ex+iB-1) {
		N = lx
		goto m
	}
	goto bS
bT:
	iC = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(E) <= uint32(ey+iC-1) {
		N = ly
		goto m
	}
	goto bU
bV:
	iD = *(*int32)(unsafe.Add(a, _consts[63]))
	if uint32(E) <= uint32(ez+iD-1) {
		N = lz
		goto m
	}
	goto bW
bx:
	ac = -1
	goto g
by:
	if eC == 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint64(b+72))) = 0
	cI = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cI+1104) >= m.MaxMem || !guarded && uint64(cI+1104)|(m.MemSize.Load()-uint64(cI+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	lB = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(cI+1104))), base.Ui64(int64(1))))
	goto Y
bz:
	cJ = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cJ+1104) >= m.MaxMem || !guarded && uint64(cJ+1104)|(m.MemSize.Load()-uint64(cJ+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	lC = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint64(cJ+1104))), base.Ui64(int64(1))))
	goto bA
A:
	eN = *(*int32)(unsafe.Add(a, uint64(d+12)))
	jw = int32(*(*uint16)(unsafe.Add(a, uint64(b+680))))
	if 8 <= uint32(jw) {
		goto bY
	}
	*(*int64)(unsafe.Add(a, uint64(e)+168)) = 0
	*(*int64)(unsafe.Add(a, uint64(e)+160)) = base.I64_extend_i32_s(eN)
bZ:
	mO = *(*int64)(unsafe.Add(a, uint64(e)+160))
	*(*int64)(unsafe.Add(a, uint64(e)+112)) = mO
	mP = *(*int64)(unsafe.Add(a, uint64(e)+168))
	*(*int64)(unsafe.Add(a, uint64(e)+120)) = mP
	ge = e + 144
	bJ = e + 112
	mQ = *(*int64)(unsafe.Add(a, uint64(bJ)))
	mR = *(*int64)(unsafe.Add(a, uint64(bJ)+8))
	m.StepsLeft = c - 1
	Fn1700(m, bJ, mQ, mR)
	a = m.M
	c = m.StepsLeft
	gf = *(*int64)(unsafe.Add(a, uint64(bJ)))
	*(*int64)(unsafe.Add(a, uint64(b+104))) = gf
	*(*int64)(unsafe.Add(a, uint64(ge))) = gf
	gg = *(*int64)(unsafe.Add(a, uint64(bJ)+8))
	*(*int64)(unsafe.Add(a, uint64(ge)+8)) = gg
	*(*uint32)(unsafe.Add(a, uint64(b+120))) = uint32(gg)
	eQ = *(*int32)(unsafe.Add(a, uint64(d+8)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint64(b+680))))
	if 16 <= uint32(bd) {
		goto b0
	}
	*(*int64)(unsafe.Add(a, uint64(b+88))) = base.I64_extend_i32_s(eQ)
	*(*int32)(unsafe.Add(a, uint64(b+112))) = 0
	if uint32(bd) < 12 {
		goto b1
	}
b2:
	gj = int64(*(*int32)(unsafe.Add(a, uint64(d+16))))
	if !guarded && uint64(d+136)|(m.MemSize.Load()-uint64(d+136+4)) >= 1<<48 {
		panic(oob{})
	}
	eT = *(*int32)(unsafe.Add(a, uint64(d+136)))
	eU = eT & 3
	if eU != 0 {
		goto b3
	}
	gk = gj
b4:
	*(*int64)(unsafe.Add(a, uint64(b+96))) = gk
	*(*int32)(unsafe.Add(a, uint64(b+116))) = int32(uint32(eT) >> 2)
	if uint32(bd) < 20 {
		goto ad
	}
	if !guarded && uint64(d+144)|(m.MemSize.Load()-uint64(d+144+4)) >= 1<<48 {
		panic(oob{})
	}
	eV = *(*int32)(unsafe.Add(a, uint64(d+144)))
	if 24 <= uint32(bd) {
		goto b5
	}
	*(*int64)(unsafe.Add(a, uint64(b+560))) = base.I64_extend_i32_s(eV)
	dX = 0
ae:
	*(*int64)(unsafe.Add(a, uint64(b+568))) = dX
	c5 = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(c5+912) >= m.MaxMem || !guarded && uint64(c5+912)|(m.MemSize.Load()-uint64(c5+912+8)) >= 1<<48 {
		panic(oob{})
	}
	aK = *(*int64)(unsafe.Add(a, uint64(c5+912)))
	if guarded && uint64(aK+124) >= m.MaxMem || !guarded && uint64(aK+124)|(m.MemSize.Load()-uint64(aK+124+1)) >= 1<<48 {
		panic(oob{})
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint64(aK+124))))
	if jx&4 == 0 {
		goto b6
	}
b7:
	bK = *(*int64)(unsafe.Add(a, uint64(aq)))
	if bK == 0 {
		goto af
	}
	dE = 0
	c7 = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(c7+912) >= m.MaxMem || !guarded && uint64(c7+912)|(m.MemSize.Load()-uint64(c7+912+8)) >= 1<<48 {
		panic(oob{})
	}
	aL = *(*int64)(unsafe.Add(a, uint64(c7+912)))
	if guarded && uint64(aL+104) >= m.MaxMem || !guarded && uint64(aL+104)|(m.MemSize.Load()-uint64(aL+104+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(aL+104)))
	if guarded && uint64(O+20) >= m.MaxMem || !guarded && uint64(O+20)|(m.MemSize.Load()-uint64(O+20+4)) >= 1<<48 {
		panic(oob{})
	}
	mV = int64(*(*uint32)(unsafe.Add(a, uint64(O+20))))
	if uint64(bK) <= uint64(mV) {
		cj = dE
		goto B
	}
	dZ = bK + base.I64_extend_i32_u(int32(1))
	if uint64(dZ) < uint64(bK) {
		cj = dE
		goto B
	}
	if !guarded && uint64(O+96)|(m.MemSize.Load()-uint64(O+96+1)) >= 1<<48 {
		panic(oob{})
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint64(O+96))))
	if jz&128 != 0 {
		goto b8
	}
	gr = 0
b9:
	if guarded && uint64(O+4) >= m.MaxMem || !guarded && uint64(O+4)|(m.MemSize.Load()-uint64(O+4+4)) >= 1<<48 {
		panic(oob{})
	}
	mX = int64(*(*uint32)(unsafe.Add(a, uint64(O+4))))
	if uint64(gr|mX) < uint64(dZ) {
		cj = dE
		goto B
	}
	dF = 1
	if !guarded && uint64(aL+600)|(m.MemSize.Load()-uint64(aL+600+8)) >= 1<<48 {
		panic(oob{})
	}
	bL = *(*int64)(unsafe.Add(a, uint64(aL+600)))
	if bL == 0 {
		be = dF
		goto s
	}
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+8)) >= 1<<48 {
		panic(oob{})
	}
	gs = *(*int64)(unsafe.Add(a, uint64(bL)))
	if gs == 0 {
		be = dF
		goto s
	}
	G = gs
ca:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(G+24) >= m.MaxMem || !guarded && uint64(G+24)|(m.MemSize.Load()-uint64(G+24+8)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int64)(unsafe.Add(a, uint64(G+24)))
	if uint64(dZ-1) < uint64(gt) {
		goto cb
	}
	if !guarded && uint64(G+32)|(m.MemSize.Load()-uint64(G+32+4)) >= 1<<48 {
		panic(oob{})
	}
	mY = int64(*(*uint32)(unsafe.Add(a, uint64(G+32))))
	if uint64(bK) < uint64(gt+mY) {
		goto cc
	}
	bM = 8
cd:
	if guarded && uint64(bM+G) >= m.MaxMem || !guarded && uint64(bM+G)|(m.MemSize.Load()-uint64(bM+G+8)) >= 1<<48 {
		panic(oob{})
	}
	gu = *(*int64)(unsafe.Add(a, uint64(bM+G)))
	if gu != 0 {
		G = gu
		goto ca
	}
	be = dF
s:
	cj = be
B:
	if cj != 0 {
		goto af
	}
	m1 = *(*int64)(unsafe.Add(a, uint64(aq)))
	*(*int64)(unsafe.Add(a, uint64(e)+96)) = m1
	bN = 0
	m2 = m.G0
	r = m2 - 128
	m.G0 = r
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+120)) = bN
	*(*int64)(unsafe.Add(a, uint64(r)+112)) = bN
	*(*int64)(unsafe.Add(a, uint64(r)+104)) = bN
	c8 = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(c8+912) >= m.MaxMem || !guarded && uint64(c8+912)|(m.MemSize.Load()-uint64(c8+912+8)) >= 1<<48 {
		panic(oob{})
	}
	gv = *(*int64)(unsafe.Add(a, uint64(c8+912)))
	bO = gv + 504
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+8)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(bO)))
	if m3&2 != bN {
		goto ag
	}
	m4 = *(*int64)(unsafe.Add(a, uint64(bO)))
	if m4&8 != 0 {
		goto ag
	}
	m.StepsLeft = c - 1
	jA = Fn15832(m, gv+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if jA == 0 {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint64(r)+104)) = 346988
	*(*int64)(unsafe.Add(a, uint64(r)+120)) = e + 96
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	m6 = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(r)+112)) = r + 120
	m7 = m.G1
	*(*int64)(unsafe.Add(a, uint64(r+32))) = m7 + 1528
	*(*int64)(unsafe.Add(a, uint64(r+24))) = m5
	*(*int32)(unsafe.Add(a, uint64(r+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(r)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(r+40))) = r + 104
	*(*int64)(unsafe.Add(a, uint64(r))) = m6 + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, r)
	a = m.M
	c = m.StepsLeft
ce:
	gw = b + 40
	m8 = *(*int64)(unsafe.Add(a, uint64(gw)))
	gx = 0
	m.StepsLeft = c - 1
	Fn4628(m, m8, b, 5, gx, gx, -117, 2080)
	a = m.M
	c = m.StepsLeft
	m9 = *(*int64)(unsafe.Add(a, uint64(gw)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	jB = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, m9, 0, 0, jB, bN, l3, l4)
	a = m.M
	c = m.StepsLeft
ag:
	m.G0 = r + 128
	goto a
cf:
	a4 = 0
	mG = m.G0
	q = mG - 128
	m.G0 = q
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q)+120)) = a4
	*(*int64)(unsafe.Add(a, uint64(q)+112)) = a4
	*(*int64)(unsafe.Add(a, uint64(q)+104)) = a4
	c4 = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(c4+912) >= m.MaxMem || !guarded && uint64(c4+912)|(m.MemSize.Load()-uint64(c4+912+8)) >= 1<<48 {
		panic(oob{})
	}
	f9 = *(*int64)(unsafe.Add(a, uint64(c4+912)))
	bI = f9 + 504
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+8)) >= 1<<48 {
		panic(oob{})
	}
	mH = *(*int64)(unsafe.Add(a, uint64(bI)))
	if mH&2 != a4 {
		goto ah
	}
	mI = *(*int64)(unsafe.Add(a, uint64(bI)))
	if mI&8 != 0 {
		goto ah
	}
	m.StepsLeft = c - 1
	ju = Fn15832(m, f9+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if ju == 0 {
		goto cg
	}
	*(*int64)(unsafe.Add(a, uint64(q)+104)) = 346815
	*(*int64)(unsafe.Add(a, uint64(q)+120)) = a4
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	mJ = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	mK = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(q)+112)) = q + 120
	mL = m.G1
	*(*int64)(unsafe.Add(a, uint64(q+32))) = mL + 1528
	*(*int64)(unsafe.Add(a, uint64(q+24))) = mJ
	*(*int32)(unsafe.Add(a, uint64(q+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(q)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(q+40))) = q + 104
	*(*int64)(unsafe.Add(a, uint64(q))) = mK + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, q)
	a = m.M
	c = m.StepsLeft
cg:
	ga = b + 40
	mM = *(*int64)(unsafe.Add(a, uint64(ga)))
	gb = 0
	m.StepsLeft = c - 1
	Fn4628(m, mM, b, 5, gb, gb, -117, 2080)
	a = m.M
	c = m.StepsLeft
	mN = *(*int64)(unsafe.Add(a, uint64(ga)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	jv = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, mN, 0, 0, jv, a4, l3, l4)
	a = m.M
	c = m.StepsLeft
ah:
	m.G0 = q + 128
	goto a
r:
	D = b - 152
	if !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+4)) >= 1<<48 {
		panic(oob{})
	}
	lD = int64(*(*uint32)(unsafe.Add(a, uint64(d+32))))
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D))) = lD
	lE = *(*int64)(unsafe.Add(a, uint64(D)))
	cM = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cM+912) >= m.MaxMem || !guarded && uint64(cM+912)|(m.MemSize.Load()-uint64(cM+912+8)) >= 1<<48 {
		panic(oob{})
	}
	aH = *(*int64)(unsafe.Add(a, uint64(cM+912)))
	if guarded && uint64(aH+124) >= m.MaxMem || !guarded && uint64(aH+124)|(m.MemSize.Load()-uint64(aH+124+1)) >= 1<<48 {
		panic(oob{})
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint64(aH+124))))
	if iL&32 != 0 {
		goto i
	}
	iM = int32(*(*int16)(unsafe.Add(a, uint64(b))))
	if -28673 < iM {
		goto i
	}
	m.StepsLeft = c - 1
	iN = Fn5615(m, b)
	a = m.M
	c = m.StepsLeft
	if iN&1 != 0 {
		goto i
	}
	lF = *(*int64)(unsafe.Add(a, uint64(D)))
	if lF&268435456 != 0 {
		goto ch
	}
ci:
	lG = *(*int64)(unsafe.Add(a, uint64(D)))
	if lG&2048 != 0 {
		goto i
	}
	lH = *(*int64)(unsafe.Add(a, uint64(D)))
	if lH&1048576 != 0 {
		goto i
	}
	if !guarded && uint64(aH+504)|(m.MemSize.Load()-uint64(aH+504+8)) >= 1<<48 {
		panic(oob{})
	}
	lI = *(*int64)(unsafe.Add(a, uint64(aH+504)))
	if lI&4 != 0 {
	}
i:
	aD = base.I32_wrap_i64(lE)
	eE = 3
	m.StepsLeft = c - 1
	Fn4140(m, b, int32(uint32(aD)>>(uint(eE)%32))&5|int32(uint32(aD)>>1)&8|int32(uint32(aD)>>6)&2|int32(uint32(aD)>>10)&64|aD<<(uint(eE)%32)&16384|int32(uint32(aD)>>15)&32768|int32(uint32(aD)>>4)&65536, 114767)
	a = m.M
	c = m.StepsLeft
	lJ = *(*int64)(unsafe.Add(a, uint64(D)))
	if lJ&268435456 == 0 {
		goto ai
	}
	lK = *(*int64)(unsafe.Add(a, uint64(D)))
	if lK&524288 == 0 {
		goto ai
	}
	aY = 0
	lL = m.G0
	n = lL - 128
	m.G0 = n
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+120)) = aY
	*(*int64)(unsafe.Add(a, uint64(n)+112)) = aY
	*(*int64)(unsafe.Add(a, uint64(n)+104)) = aY
	cN = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cN+912) >= m.MaxMem || !guarded && uint64(cN+912)|(m.MemSize.Load()-uint64(cN+912+8)) >= 1<<48 {
		panic(oob{})
	}
	fL = *(*int64)(unsafe.Add(a, uint64(cN+912)))
	bu = fL + 504
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	lM = *(*int64)(unsafe.Add(a, uint64(bu)))
	if lM&2 != aY {
		goto aj
	}
	lN = *(*int64)(unsafe.Add(a, uint64(bu)))
	if lN&8 != 0 {
		goto aj
	}
	m.StepsLeft = c - 1
	iP = Fn15832(m, fL+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if iP == 0 {
		goto cj
	}
	*(*int64)(unsafe.Add(a, uint64(n)+104)) = 346847
	*(*int64)(unsafe.Add(a, uint64(n)+120)) = aY
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	lO = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	lP = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(n)+112)) = n + 120
	lQ = m.G1
	*(*int64)(unsafe.Add(a, uint64(n+32))) = lQ + 1528
	*(*int64)(unsafe.Add(a, uint64(n+24))) = lO
	*(*int32)(unsafe.Add(a, uint64(n+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(n)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(n+40))) = n + 104
	*(*int64)(unsafe.Add(a, uint64(n))) = lP + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, n)
	a = m.M
	c = m.StepsLeft
cj:
	fM = b + 40
	lR = *(*int64)(unsafe.Add(a, uint64(fM)))
	fN = 0
	m.StepsLeft = c - 1
	Fn4628(m, lR, b, 5, fN, fN, -117, 2080)
	a = m.M
	c = m.StepsLeft
	lS = *(*int64)(unsafe.Add(a, uint64(fM)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	iQ = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, lS, 0, 0, iQ, aY, l3, l4)
	a = m.M
	c = m.StepsLeft
aj:
	m.G0 = n + 128
	goto a
Z:
	if l1 == 5 {
		goto r
	}
	if dy != 0 {
		goto cf
	}
	Z = -116
	goto c
ch:
	iO = int32(*(*uint16)(unsafe.Add(a, uint64(b+682))))
	if iO != 0 {
		goto i
	}
	goto ci
ai:
	if guarded && uint64(f+272) >= m.MaxMem || !guarded && uint64(f+272)|(m.MemSize.Load()-uint64(f+272+8)) >= 1<<48 {
		panic(oob{})
	}
	cO = *(*int64)(unsafe.Add(a, uint64(f+272)))
	if guarded && uint64(cO+912) >= m.MaxMem || !guarded && uint64(cO+912)|(m.MemSize.Load()-uint64(cO+912+8)) >= 1<<48 {
		panic(oob{})
	}
	cP = *(*int64)(unsafe.Add(a, uint64(cO+912)))
	if guarded && uint64(cP+104) >= m.MaxMem || !guarded && uint64(cP+104)|(m.MemSize.Load()-uint64(cP+104+8)) >= 1<<48 {
		panic(oob{})
	}
	cQ = *(*int64)(unsafe.Add(a, uint64(cP+104)))
	if guarded && uint64(cQ+100) >= m.MaxMem || !guarded && uint64(cQ+100)|(m.MemSize.Load()-uint64(cQ+100+1)) >= 1<<48 {
		panic(oob{})
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint64(cQ+100))))
	if iR&8 != 0 {
		goto ck
	}
	lX = int64(*(*uint32)(unsafe.Add(a, uint64(d+28))))
	fP = lX
cl:
	fQ = fP
cm:
	*(*int64)(unsafe.Add(a, uint64(b+136))) = fQ
	aq = b - 168
	aI = 104
	if !guarded && uint64(d+aI)|(m.MemSize.Load()-uint64(d+aI+4)) >= 1<<48 {
		panic(oob{})
	}
	fR = int64(*(*uint32)(unsafe.Add(a, uint64(d+aI))))
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq))) = fR
	fS = l0 + 912
	cR = *(*int64)(unsafe.Add(a, uint64(fS)))
	if guarded && uint64(cR+aI) >= m.MaxMem || !guarded && uint64(cR+aI)|(m.MemSize.Load()-uint64(cR+aI+8)) >= 1<<48 {
		panic(oob{})
	}
	cS = *(*int64)(unsafe.Add(a, uint64(cR+aI)))
	if guarded && uint64(cS+96) >= m.MaxMem || !guarded && uint64(cS+96)|(m.MemSize.Load()-uint64(cS+96+4)) >= 1<<48 {
		panic(oob{})
	}
	eF = *(*int32)(unsafe.Add(a, uint64(cS+96)))
	if eF&128 != 0 {
		goto cn
	}
	eG = eF
co:
	if eG&16384 == 0 {
		goto cp
	}
cq:
	lZ = int64(*(*uint32)(unsafe.Add(a, uint64(d+4))))
	if !guarded && uint64(d+108)|(m.MemSize.Load()-uint64(d+108+4)) >= 1<<48 {
		panic(oob{})
	}
	l5 = int64(*(*uint32)(unsafe.Add(a, uint64(d+108))))
	fT = lZ | l5<<32
cr:
	fU = b + 80
	*(*int64)(unsafe.Add(a, uint64(fU))) = fT
	dT = *(*int64)(unsafe.Add(a, uint64(fU)))
	if 0 <= dT {
		goto cs
	}
ct:
	*(*int64)(unsafe.Add(a, uint64(e)+32)) = dT
	bx = 0
	ma = m.G0
	o = ma - 128
	m.G0 = o
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o)+120)) = bx
	*(*int64)(unsafe.Add(a, uint64(o)+112)) = bx
	*(*int64)(unsafe.Add(a, uint64(o)+104)) = bx
	cV = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cV+912) >= m.MaxMem || !guarded && uint64(cV+912)|(m.MemSize.Load()-uint64(cV+912+8)) >= 1<<48 {
		panic(oob{})
	}
	fV = *(*int64)(unsafe.Add(a, uint64(cV+912)))
	by = fV + 504
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	mb = *(*int64)(unsafe.Add(a, uint64(by)))
	if mb&2 != bx {
		goto ak
	}
	mc = *(*int64)(unsafe.Add(a, uint64(by)))
	if mc&8 != 0 {
		goto ak
	}
	m.StepsLeft = c - 1
	iU = Fn15832(m, fV+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if iU == 0 {
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint64(o)+104)) = 346892
	*(*int64)(unsafe.Add(a, uint64(o)+120)) = e + 32
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	md = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	me = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(o)+112)) = o + 120
	mf = m.G1
	*(*int64)(unsafe.Add(a, uint64(o+32))) = mf + 1528
	*(*int64)(unsafe.Add(a, uint64(o+24))) = md
	*(*int32)(unsafe.Add(a, uint64(o+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(o)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(o+40))) = o + 104
	*(*int64)(unsafe.Add(a, uint64(o))) = me + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, o)
	a = m.M
	c = m.StepsLeft
cu:
	fW = b + 40
	mg = *(*int64)(unsafe.Add(a, uint64(fW)))
	fX = 0
	m.StepsLeft = c - 1
	Fn4628(m, mg, b, 5, fX, fX, -117, 2080)
	a = m.M
	c = m.StepsLeft
	mh = *(*int64)(unsafe.Add(a, uint64(fW)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	iV = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, mh, 0, 0, iV, bx, l3, l4)
	a = m.M
	c = m.StepsLeft
ak:
	m.G0 = o + 128
	goto a
ck:
	lT = int64(*(*uint32)(unsafe.Add(a, uint64(d+28))))
	if !guarded && uint64(d+116)|(m.MemSize.Load()-uint64(d+116+2)) >= 1<<48 {
		panic(oob{})
	}
	lU = int64(*(*uint16)(unsafe.Add(a, uint64(d+116))))
	fO = lT | lU<<32
	if guarded && uint64(f+80) >= m.MaxMem || !guarded && uint64(f+80)|(m.MemSize.Load()-uint64(f+80+8)) >= 1<<48 {
		panic(oob{})
	}
	lV = *(*int64)(unsafe.Add(a, uint64(f+80)))
	if lV&262144 == 0 {
		fP = fO
		goto cl
	}
	if !guarded && uint64(f+366)|(m.MemSize.Load()-uint64(f+366+1)) >= 1<<48 {
		panic(oob{})
	}
	lW = int64(*(*uint8)(unsafe.Add(a, uint64(f+366))))
	fQ = fO << (uint(lW+4294967287) % 64)
	goto cm
cv:
	l6 = int64(*(*uint32)(unsafe.Add(a, uint64(d+4))))
	fT = l6
	goto cr
cn:
	if !guarded && uint64(d+118)|(m.MemSize.Load()-uint64(d+118+2)) >= 1<<48 {
		panic(oob{})
	}
	lY = int64(*(*uint16)(unsafe.Add(a, uint64(d+118))))
	*(*int64)(unsafe.Add(a, uint64(aq))) = lY<<32 | fR
	cT = *(*int64)(unsafe.Add(a, uint64(fS)))
	if guarded && uint64(cT+104) >= m.MaxMem || !guarded && uint64(cT+104)|(m.MemSize.Load()-uint64(cT+104+8)) >= 1<<48 {
		panic(oob{})
	}
	cU = *(*int64)(unsafe.Add(a, uint64(cT+104)))
	if guarded && uint64(cU+96) >= m.MaxMem || !guarded && uint64(cU+96)|(m.MemSize.Load()-uint64(cU+96+4)) >= 1<<48 {
		panic(oob{})
	}
	iS = *(*int32)(unsafe.Add(a, uint64(cU+96)))
	eG = iS
	goto co
cp:
	iT = int32(*(*int16)(unsafe.Add(a, uint64(d))))
	if -28673 < iT {
		goto cv
	}
	goto cq
cw:
	cW = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(cW+104) >= m.MaxMem || !guarded && uint64(cW+104)|(m.MemSize.Load()-uint64(cW+104+8)) >= 1<<48 {
		panic(oob{})
	}
	aJ = *(*int64)(unsafe.Add(a, uint64(cW+104)))
	if guarded && uint64(aJ+92) >= m.MaxMem || !guarded && uint64(aJ+92)|(m.MemSize.Load()-uint64(aJ+92+1)) >= 1<<48 {
		panic(oob{})
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint64(aJ+92))))
	if iW&32 != 0 {
		goto C
	}
	if !guarded && uint64(aJ+101)|(m.MemSize.Load()-uint64(aJ+101+1)) >= 1<<48 {
		panic(oob{})
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint64(aJ+101))))
	if iX&4 == 0 {
		goto C
	}
	mi = *(*int64)(unsafe.Add(a, uint64(D)))
	if mi&4096 == 0 {
		goto C
	}
	aZ = 0
	mj = m.G0
	p = mj - 128
	m.G0 = p
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p)+120)) = aZ
	*(*int64)(unsafe.Add(a, uint64(p)+112)) = aZ
	*(*int64)(unsafe.Add(a, uint64(p)+104)) = aZ
	cX = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cX+912) >= m.MaxMem || !guarded && uint64(cX+912)|(m.MemSize.Load()-uint64(cX+912+8)) >= 1<<48 {
		panic(oob{})
	}
	fY = *(*int64)(unsafe.Add(a, uint64(cX+912)))
	bz = fY + 504
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(bz)))
	if mk&2 != aZ {
		goto al
	}
	ml = *(*int64)(unsafe.Add(a, uint64(bz)))
	if ml&8 != 0 {
		goto al
	}
	m.StepsLeft = c - 1
	iY = Fn15832(m, fY+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if iY == 0 {
		goto cx
	}
	*(*int64)(unsafe.Add(a, uint64(p)+104)) = 346921
	*(*int64)(unsafe.Add(a, uint64(p)+120)) = aZ
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	mm = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	mn = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(p)+112)) = p + 120
	mo = m.G1
	*(*int64)(unsafe.Add(a, uint64(p+32))) = mo + 1528
	*(*int64)(unsafe.Add(a, uint64(p+24))) = mm
	*(*int32)(unsafe.Add(a, uint64(p+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(p)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(p+40))) = p + 104
	*(*int64)(unsafe.Add(a, uint64(p))) = mn + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, p)
	a = m.M
	c = m.StepsLeft
cx:
	fZ = b + 40
	mp = *(*int64)(unsafe.Add(a, uint64(fZ)))
	f0 = 0
	m.StepsLeft = c - 1
	Fn4628(m, mp, b, 5, f0, f0, -117, 2080)
	a = m.M
	c = m.StepsLeft
	mq = *(*int64)(unsafe.Add(a, uint64(fZ)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, mq, 0, 0, iZ, aZ, l3, l4)
	a = m.M
	c = m.StepsLeft
al:
	m.G0 = p + 128
	goto a
cs:
	bv = *(*int64)(unsafe.Add(a, uint64(b+40)))
	l7 = *(*int64)(unsafe.Add(a, uint64(D)))
	if l7&524288 != 0 {
		goto cy
	}
	if guarded && uint64(bv+912) >= m.MaxMem || !guarded && uint64(bv+912)|(m.MemSize.Load()-uint64(bv+912+8)) >= 1<<48 {
		panic(oob{})
	}
	l8 = *(*int64)(unsafe.Add(a, uint64(bv+912)))
	bw = l8 + 88
cz:
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	l9 = *(*int64)(unsafe.Add(a, uint64(bw)))
	if dT <= l9 {
		goto cw
	}
	goto ct
cy:
	bw = bv + 72
	goto cz
C:
	bA = 40
	dU = 80
	mr = *(*int64)(unsafe.Add(a, uint64(b+dU)))
	if guarded && uint64(b-bA) >= m.MaxMem || !guarded && uint64(b-bA)|(m.MemSize.Load()-uint64(b-bA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b-bA))) = mr
	i0 = *(*int32)(unsafe.Add(a, uint64(d+100)))
	*(*int32)(unsafe.Add(a, uint64(b+124))) = i0
	i1 = *(*int32)(unsafe.Add(a, uint64(e)+200))
	if guarded && uint64(b-160) >= m.MaxMem || !guarded && uint64(b-160)|(m.MemSize.Load()-uint64(b-160+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-160))) = i1
	*(*int32)(unsafe.Add(a, uint64(b+664))) = -1
	i2 = *(*int32)(unsafe.Add(a, uint64(d+bA)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f))) = i2
	i3 = *(*int32)(unsafe.Add(a, uint64(d+44)))
	if guarded && uint64(b-228) >= m.MaxMem || !guarded && uint64(b-228)|(m.MemSize.Load()-uint64(b-228+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-228))) = i3
	i4 = *(*int32)(unsafe.Add(a, uint64(d+48)))
	if guarded && uint64(b-224) >= m.MaxMem || !guarded && uint64(b-224)|(m.MemSize.Load()-uint64(b-224+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-224))) = i4
	i5 = *(*int32)(unsafe.Add(a, uint64(d+52)))
	if guarded && uint64(b-220) >= m.MaxMem || !guarded && uint64(b-220)|(m.MemSize.Load()-uint64(b-220+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-220))) = i5
	bB = 56
	i6 = *(*int32)(unsafe.Add(a, uint64(d+bB)))
	if guarded && uint64(b-216) >= m.MaxMem || !guarded && uint64(b-216)|(m.MemSize.Load()-uint64(b-216+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-216))) = i6
	i7 = *(*int32)(unsafe.Add(a, uint64(d+60)))
	if guarded && uint64(b-212) >= m.MaxMem || !guarded && uint64(b-212)|(m.MemSize.Load()-uint64(b-212+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-212))) = i7
	ar = -64
	if guarded && uint64(d-ar) >= m.MaxMem || !guarded && uint64(d-ar)|(m.MemSize.Load()-uint64(d-ar+4)) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int32)(unsafe.Add(a, uint64(d-ar)))
	if guarded && uint64(b-208) >= m.MaxMem || !guarded && uint64(b-208)|(m.MemSize.Load()-uint64(b-208+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-208))) = i8
	i9 = *(*int32)(unsafe.Add(a, uint64(d+68)))
	if guarded && uint64(b-204) >= m.MaxMem || !guarded && uint64(b-204)|(m.MemSize.Load()-uint64(b-204+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-204))) = i9
	bC = 72
	ja = *(*int32)(unsafe.Add(a, uint64(d+bC)))
	if guarded && uint64(b-200) >= m.MaxMem || !guarded && uint64(b-200)|(m.MemSize.Load()-uint64(b-200+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-200))) = ja
	jb = *(*int32)(unsafe.Add(a, uint64(d+76)))
	if guarded && uint64(b-196) >= m.MaxMem || !guarded && uint64(b-196)|(m.MemSize.Load()-uint64(b-196+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-196))) = jb
	jc = *(*int32)(unsafe.Add(a, uint64(d+dU)))
	if guarded && uint64(b-192) >= m.MaxMem || !guarded && uint64(b-192)|(m.MemSize.Load()-uint64(b-192+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-192))) = jc
	jd = *(*int32)(unsafe.Add(a, uint64(d+84)))
	if guarded && uint64(b-188) >= m.MaxMem || !guarded && uint64(b-188)|(m.MemSize.Load()-uint64(b-188+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-188))) = jd
	bD = 88
	je = *(*int32)(unsafe.Add(a, uint64(d+bD)))
	if guarded && uint64(b-184) >= m.MaxMem || !guarded && uint64(b-184)|(m.MemSize.Load()-uint64(b-184+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-184))) = je
	jf = *(*int32)(unsafe.Add(a, uint64(d+92)))
	if guarded && uint64(b-180) >= m.MaxMem || !guarded && uint64(b-180)|(m.MemSize.Load()-uint64(b-180+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-180))) = jf
	f1 = 96
	jg = *(*int32)(unsafe.Add(a, uint64(d+f1)))
	if guarded && uint64(b-176) >= m.MaxMem || !guarded && uint64(b-176)|(m.MemSize.Load()-uint64(b-176+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b-176))) = jg
	a0 = b - 112
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a0))) = a0
	if guarded && uint64(b-104) >= m.MaxMem || !guarded && uint64(b-104)|(m.MemSize.Load()-uint64(b-104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b-104))) = a0
	f2 = 0
	if guarded && uint64(b+ar) >= m.MaxMem || !guarded && uint64(b+ar)|(m.MemSize.Load()-uint64(b+ar+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+ar))) = f2
	bE = b - 152
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+8)) >= 1<<48 {
		panic(oob{})
	}
	ms = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(bE))), base.Ui64(int64(-4398046511105))))
	mt = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(bE))), base.Ui64(int64(-35184372088833))))
	a1 = b - dU
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a1))) = a1
	if guarded && uint64(b-bC) >= m.MaxMem || !guarded && uint64(b-bC)|(m.MemSize.Load()-uint64(b-bC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b-bC))) = a1
	if guarded && uint64(b-bB) >= m.MaxMem || !guarded && uint64(b-bB)|(m.MemSize.Load()-uint64(b-bB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b-bB))) = f2
	a2 = b - f1
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a2))) = a2
	if guarded && uint64(b-bD) >= m.MaxMem || !guarded && uint64(b-bD)|(m.MemSize.Load()-uint64(b-bD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b-bD))) = a2
	if V != 0 {
		goto cA
	}
cB:
	cY = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(cY+912) >= m.MaxMem || !guarded && uint64(cY+912)|(m.MemSize.Load()-uint64(cY+912+8)) >= 1<<48 {
		panic(oob{})
	}
	cZ = *(*int64)(unsafe.Add(a, uint64(cY+912)))
	if guarded && uint64(cZ+180) >= m.MaxMem || !guarded && uint64(cZ+180)|(m.MemSize.Load()-uint64(cZ+180+4)) >= 1<<48 {
		panic(oob{})
	}
	jj = *(*int32)(unsafe.Add(a, uint64(cZ+180)))
	if jj < 129 {
		goto A
	}
	f4 = b + 680
	jk = int32(*(*uint16)(unsafe.Add(a, uint64(f4))))
	if jk == 0 {
		goto cC
	}
	dW = int64(*(*uint16)(unsafe.Add(a, uint64(b+680))))
	if dW == 0 {
		goto D
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(c0+912) >= m.MaxMem || !guarded && uint64(c0+912)|(m.MemSize.Load()-uint64(c0+912+8)) >= 1<<48 {
		panic(oob{})
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(c0+912)))
	if guarded && uint64(c1+180) >= m.MaxMem || !guarded && uint64(c1+180)|(m.MemSize.Load()-uint64(c1+180+4)) >= 1<<48 {
		panic(oob{})
	}
	f5 = int64(*(*int32)(unsafe.Add(a, uint64(c1+180))))
	if uint64(f5) < uint64(dW+136) {
		goto D
	}
	bH = d + 128
	if !guarded && uint64(f+912)|(m.MemSize.Load()-uint64(f+912+2)) >= 1<<48 {
		panic(oob{})
	}
	c2 = int64(*(*uint16)(unsafe.Add(a, uint64(f+912))))
	if guarded && uint64(bH+c2) >= m.MaxMem || !guarded && uint64(bH+c2)|(m.MemSize.Load()-uint64(bH+c2+4)) >= 1<<48 {
		panic(oob{})
	}
	jm = *(*int32)(unsafe.Add(a, uint64(bH+c2)))
	if jm != -368967680 {
		goto D
	}
	f6 = dW + bH + 4
	m.StepsLeft = c - 1
	eI = Fn6025(m, b, 0, f6, d+f5, f6, 348790, 5212)
	a = m.M
	c = m.StepsLeft
	if eI != 0 {
		bc = eI
		goto n
	}
	a3 = b - 152
	as = 0
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	mv = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(a3))), base.Ui64(int64(8589934592))))
	eJ = 0
	mw = m.G0
	h = mw - 96
	m.G0 = h
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+72)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+64)) = as
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+88)) = as
	*(*int64)(unsafe.Add(a, uint64(h)+80)) = as
	*(*int64)(unsafe.Add(a, uint64(h)+72)) = as
	*(*int64)(unsafe.Add(a, uint64(h)+56)) = as
	*(*int64)(unsafe.Add(a, uint64(h)+48)) = as
	*(*int64)(unsafe.Add(a, uint64(h)+40)) = as
	*(*int64)(unsafe.Add(a, uint64(h)+32)) = as
	*(*int32)(unsafe.Add(a, uint64(h)+64)) = -61
	mx = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint64(h)+24)) = mx
	my = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = my
	mz = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = mz
	mA = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint64(h))) = mA
	jn = int32(*(*uint16)(unsafe.Add(a, uint64(b+680))))
	if jn == eJ {
		goto cD
	}
	m.StepsLeft = c - 1
	eK = Fn5773(m, b, h+72)
	a = m.M
	c = m.StepsLeft
	if eK != 0 {
		bb = eK
		goto E
	}
	m.StepsLeft = c - 1
	eL = Fn6034(m, b, h, h+32)
	a = m.M
	c = m.StepsLeft
	jo = *(*int32)(unsafe.Add(a, uint64(h)+64))
	if eL|jo != 0 {
		ci = eL
		goto am
	}
	at = *(*int64)(unsafe.Add(a, uint64(h)+56))
	if guarded && uint64(at+4) >= m.MaxMem || !guarded && uint64(at+4)|(m.MemSize.Load()-uint64(at+4+4)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int32)(unsafe.Add(a, uint64(at+4)))
	if jp != 0 {
		goto cE
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(h)+72))
	if guarded && uint64(c3+40) >= m.MaxMem || !guarded && uint64(c3+40)|(m.MemSize.Load()-uint64(c3+40+8)) >= 1<<48 {
		panic(oob{})
	}
	mB = *(*int64)(unsafe.Add(a, uint64(c3+40)))
	mC = *(*int64)(unsafe.Add(a, uint64(h)+80))
	mD = at - (mB + mC)
	*(*uint16)(unsafe.Add(a, uint64(b+682))) = uint16(mD)
	if !guarded && uint64(at+8)|(m.MemSize.Load()-uint64(at+8+2)) >= 1<<48 {
		panic(oob{})
	}
	jq = int32(*(*uint16)(unsafe.Add(a, uint64(at+8))))
	jr = jq + 60
	*(*uint16)(unsafe.Add(a, uint64(b+684))) = uint16(jr)
	ci = 0
am:
	f8 = *(*int64)(unsafe.Add(a, uint64(h)+72))
	if f8 == 0 {
		bb = ci
		goto E
	}
	m.StepsLeft = c - 1
	Fn4672(m, f8)
	a = m.M
	c = m.StepsLeft
	bb = ci
E:
	m.G0 = h + 96
	if bb != 0 {
		bc = bb
		goto n
	}
	eM = 0
	mE = *(*int64)(unsafe.Add(a, uint64(a3)))
	if mE&268435456 == 0 {
		bc = eM
		goto n
	}
	js = int32(*(*uint16)(unsafe.Add(a, uint64(b+682))))
	if js == 0 {
		bc = eM
		goto n
	}
	mF = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(a3))), base.Ui64(int64(274877906944))))
	dD = 0
cF:
	if dD == 0 {
		goto A
	}
	Z = base.I64_extend_i32_s(dD)
	goto c
cA:
	bF = V + 56
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+4)) >= 1<<48 {
		panic(oob{})
	}
	jh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(bF))), base.Ui32(int32(512))))
	if jh&511 != 0 {
		goto cG
	}
cH:
	if !guarded && uint64(V+96)|(m.MemSize.Load()-uint64(V+96+8)) >= 1<<48 {
		panic(oob{})
	}
	f3 = *(*int64)(unsafe.Add(a, uint64(V+96)))
	if f3 == 0 {
		goto cI
	}
	dV = f3
cJ:
	if dV == 0 {
		goto cK
	}
	bG = dV + 8
cL:
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+4)) >= 1<<48 {
		panic(oob{})
	}
	eH = *(*int32)(unsafe.Add(a, uint64(bG)))
	ji = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(V+56))), base.Ui32(int32(512))))
	*(*int32)(unsafe.Add(a, uint64(b+748))) = eH
	*(*int32)(unsafe.Add(a, uint64(b+744))) = eH
	goto cB
cG:
	m.StepsLeft = c - 1
	Fn1393(m, bF)
	a = m.M
	c = m.StepsLeft
	goto cH
cI:
	if !guarded && uint64(V+104)|(m.MemSize.Load()-uint64(V+104+8)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int64)(unsafe.Add(a, uint64(V+104)))
	dV = mu
	goto cJ
cK:
	bG = V + 1024
	goto cL
cC:
	jl = 32
	*(*uint16)(unsafe.Add(a, uint64(f4))) = uint16(jl)
	goto A
n:
	dD = bc
	goto cF
D:
	jt = 0
	*(*uint16)(unsafe.Add(a, uint64(b+682))) = uint16(jt)
	bc = 0
	goto n
cD:
	bb = eJ
	goto E
cE:
	f7 = 0
	m.StepsLeft = c - 1
	Fn5958(m, b, 343966, 168, f7, 0, 343995, f7)
	a = m.M
	c = m.StepsLeft
	ci = -117
	goto am
bY:
	gc = base.I64_extend_i32_s(eN)
	if !guarded && uint64(d+132)|(m.MemSize.Load()-uint64(d+132+4)) >= 1<<48 {
		panic(oob{})
	}
	eO = *(*int32)(unsafe.Add(a, uint64(d+132)))
	eP = eO & 3
	if eP != 0 {
		goto cM
	}
	gd = gc
cN:
	*(*int64)(unsafe.Add(a, uint64(e)+160)) = gd
	*(*int64)(unsafe.Add(a, uint64(e)+168)) = base.I64_extend_i32_u(int32(uint32(eO) >> 2))
	goto bZ
cM:
	gd = base.I64_extend_i32_u(eP)<<32 + gc
	goto cN
ad:
	gn = 0
	*(*int64)(unsafe.Add(a, uint64(b+560))) = gn
	dX = gn
	goto ae
b1:
	mS = int64(*(*int32)(unsafe.Add(a, uint64(d+16))))
	*(*int64)(unsafe.Add(a, uint64(b+96))) = mS
	*(*int32)(unsafe.Add(a, uint64(b+116))) = 0
	goto ad
b0:
	gh = base.I64_extend_i32_s(eQ)
	if !guarded && uint64(d+140)|(m.MemSize.Load()-uint64(d+140+4)) >= 1<<48 {
		panic(oob{})
	}
	eR = *(*int32)(unsafe.Add(a, uint64(d+140)))
	eS = eR & 3
	if eS != 0 {
		goto cO
	}
	gi = gh
cP:
	*(*int64)(unsafe.Add(a, uint64(b+88))) = gi
	*(*int32)(unsafe.Add(a, uint64(b+112))) = int32(uint32(eR) >> 2)
	goto b2
cO:
	gi = base.I64_extend_i32_u(eS)<<32 + gh
	goto cP
b3:
	gk = base.I64_extend_i32_u(eU)<<32 + gj
	goto b4
b5:
	gl = base.I64_extend_i32_s(eV)
	if !guarded && uint64(d+148)|(m.MemSize.Load()-uint64(d+148+4)) >= 1<<48 {
		panic(oob{})
	}
	eW = *(*int32)(unsafe.Add(a, uint64(d+148)))
	eX = eW & 3
	if eX != 0 {
		goto cQ
	}
	gm = gl
cR:
	*(*int64)(unsafe.Add(a, uint64(b+560))) = gm
	dX = base.I64_extend_i32_u(int32(uint32(eW) >> 2))
	goto ae
cQ:
	gm = base.I64_extend_i32_u(eX)<<32 + gl
	goto cR
b6:
	dY = int64(*(*uint32)(unsafe.Add(a, uint64(d+36))))
	if !guarded && uint64(aK+180)|(m.MemSize.Load()-uint64(aK+180+4)) >= 1<<48 {
		panic(oob{})
	}
	jy = *(*int32)(unsafe.Add(a, uint64(aK+180)))
	if jy < 129 {
		c6 = dY
		goto an
	}
	if uint32(bd) < 28 {
		c6 = dY
		goto an
	}
	if !guarded && uint64(d+152)|(m.MemSize.Load()-uint64(d+152+4)) >= 1<<48 {
		panic(oob{})
	}
	mT = int64(*(*uint32)(unsafe.Add(a, uint64(d+152))))
	c6 = mT<<32 | dY
an:
	gp = 1
	mU = *(*int64)(unsafe.Add(a, uint64(D)))
	if mU&2097152 == 0 {
		goto cS
	}
	gq = c6
cT:
	*(*int64)(unsafe.Add(a, uint64(b+296))) = gq
	goto b7
cS:
	gq = c6<<(uint(gp)%64) | gp
	goto cT
af:
	na = *(*int64)(unsafe.Add(a, uint64(D)))
	if na&268435456 != 0 {
		goto cU
	}
cV:
	c9 = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(c9+168) >= m.MaxMem || !guarded && uint64(c9+168)|(m.MemSize.Load()-uint64(c9+168+1)) >= 1<<48 {
		panic(oob{})
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint64(c9+168))))
	if jD&32 != 0 {
		goto o
	}
	eY = int32(*(*int16)(unsafe.Add(a, uint64(b))))
	if eY < -28672 {
		goto ao
	}
	eZ = eY & -4096
	if eZ == 16384 {
		goto ao
	}
	if eZ != -24576 {
		goto o
	}
	au = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(au+912) >= m.MaxMem || !guarded && uint64(au+912)|(m.MemSize.Load()-uint64(au+912+8)) >= 1<<48 {
		panic(oob{})
	}
	av = *(*int64)(unsafe.Add(a, uint64(au+912)))
	if guarded && uint64(av+104) >= m.MaxMem || !guarded && uint64(av+104)|(m.MemSize.Load()-uint64(av+104+8)) >= 1<<48 {
		panic(oob{})
	}
	da = *(*int64)(unsafe.Add(a, uint64(av+104)))
	if guarded && uint64(da+97) >= m.MaxMem || !guarded && uint64(da+97)|(m.MemSize.Load()-uint64(da+97+1)) >= 1<<48 {
		panic(oob{})
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint64(da+97))))
	if jE&4 == 0 {
		goto cW
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint64(b))))
	if jH&61440 != 40960 {
		goto cX
	}
	gz = *(*int64)(unsafe.Add(a, uint64(b+80)))
	bf = base.B2i32(gz != 0) & base.B2i32(gz < 60)
t:
	if bf != 0 {
		goto o
	}
ao:
	ng = *(*int64)(unsafe.Add(a, uint64(D)))
	if ng&524288 != 0 {
		goto cY
	}
	e0 = 0
	db = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(db+912) >= m.MaxMem || !guarded && uint64(db+912)|(m.MemSize.Load()-uint64(db+912+8)) >= 1<<48 {
		panic(oob{})
	}
	dc = *(*int64)(unsafe.Add(a, uint64(db+912)))
	if guarded && uint64(dc+496) >= m.MaxMem || !guarded && uint64(dc+496)|(m.MemSize.Load()-uint64(dc+496+8)) >= 1<<48 {
		panic(oob{})
	}
	bP = *(*int64)(unsafe.Add(a, uint64(dc+496)))
	if bP == 0 {
		goto ap
	}
	if guarded && uint64(bP+1008) >= m.MaxMem || !guarded && uint64(bP+1008)|(m.MemSize.Load()-uint64(bP+1008+8)) >= 1<<48 {
		panic(oob{})
	}
	nh = *(*int64)(unsafe.Add(a, uint64(bP+1008)))
	if b != nh {
		goto ap
	}
	e1 = 0
cZ:
	dI = e1
c0:
	if dI == 0 {
		goto o
	}
	Z = base.I64_extend_i32_s(dI)
	goto c
b8:
	if !guarded && uint64(O+336)|(m.MemSize.Load()-uint64(O+336+4)) >= 1<<48 {
		panic(oob{})
	}
	mW = int64(*(*uint32)(unsafe.Add(a, uint64(O+336))))
	gr = mW << 32
	goto b9
cc:
	if b == 0 {
		goto c1
	}
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	mZ = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	if !guarded && uint64(G+36)|(m.MemSize.Load()-uint64(G+36+4)) >= 1<<48 {
		panic(oob{})
	}
	m0 = int64(*(*uint32)(unsafe.Add(a, uint64(G+36))))
	be = base.B2i32(mZ == m0)
	goto s
cb:
	bM = 16
	goto cd
c1:
	be = 0
	goto s
o:
	aT = int32(*(*uint16)(unsafe.Add(a, uint64(b))))
	switch int32(uint32(aT-4096) >> 12) {
	case 0, 1, 5, 11:
		goto c2
	default:
	case 3:
		goto c3
	case 7:
		goto c4
	case 9:
		goto c5
	}
	if l1 == 5 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint64(e)+48)) = aT
	bY = 0
	nR = m.G0
	v = nR - 128
	m.G0 = v
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v)+120)) = bY
	*(*int64)(unsafe.Add(a, uint64(v)+112)) = bY
	*(*int64)(unsafe.Add(a, uint64(v)+104)) = bY
	dk = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(dk+912) >= m.MaxMem || !guarded && uint64(dk+912)|(m.MemSize.Load()-uint64(dk+912+8)) >= 1<<48 {
		panic(oob{})
	}
	g1 = *(*int64)(unsafe.Add(a, uint64(dk+912)))
	bZ = g1 + 504
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	nS = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if nS&2 != bY {
		goto aq
	}
	nT = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if nT&8 != 0 {
		goto aq
	}
	m.StepsLeft = c - 1
	j3 = Fn15832(m, g1+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if j3 == 0 {
		goto c7
	}
	*(*int64)(unsafe.Add(a, uint64(v)+104)) = 347161
	*(*int64)(unsafe.Add(a, uint64(v)+120)) = e + 48
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	nU = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	nV = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(v)+112)) = v + 120
	nW = m.G1
	*(*int64)(unsafe.Add(a, uint64(v+32))) = nW + 1528
	*(*int64)(unsafe.Add(a, uint64(v+24))) = nU
	*(*int32)(unsafe.Add(a, uint64(v+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(v)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(v+40))) = v + 104
	*(*int64)(unsafe.Add(a, uint64(v))) = nV + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, v)
	a = m.M
	c = m.StepsLeft
c7:
	g2 = b + 40
	nX = *(*int64)(unsafe.Add(a, uint64(g2)))
	g3 = 0
	m.StepsLeft = c - 1
	Fn4628(m, nX, b, 5, g3, g3, -117, 2080)
	a = m.M
	c = m.StepsLeft
	nY = *(*int64)(unsafe.Add(a, uint64(g2)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	j4 = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, nY, 0, 0, j4, bY, l3, l4)
	a = m.M
	c = m.StepsLeft
aq:
	m.G0 = v + 128
	goto a
cU:
	jC = int32(*(*uint16)(unsafe.Add(a, uint64(b+682))))
	if jC != 0 {
		goto o
	}
	goto cV
cW:
	if guarded && uint64(b-168) >= m.MaxMem || !guarded && uint64(b-168)|(m.MemSize.Load()-uint64(b-168+8)) >= 1<<48 {
		panic(oob{})
	}
	nb = *(*int64)(unsafe.Add(a, uint64(b-168)))
	if nb == 0 {
		goto c8
	}
	if guarded && uint64(au - -64) >= m.MaxMem || !guarded && uint64(au - -64)|(m.MemSize.Load()-uint64(au - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	nc = *(*int64)(unsafe.Add(a, uint64(au - -64)))
	if guarded && uint64(av+84) >= m.MaxMem || !guarded && uint64(av+84)|(m.MemSize.Load()-uint64(av+84+4)) >= 1<<48 {
		panic(oob{})
	}
	nd = int64(*(*uint32)(unsafe.Add(a, uint64(av+84))))
	gy = nc << (uint(nd) % 64) << 23 >> 32
c9:
	if guarded && uint64(b-152) >= m.MaxMem || !guarded && uint64(b-152)|(m.MemSize.Load()-uint64(b-152+8)) >= 1<<48 {
		panic(oob{})
	}
	ne = *(*int64)(unsafe.Add(a, uint64(b-152)))
	if ne&268435456 == 0 {
		goto ar
	}
	jF = int32(*(*uint16)(unsafe.Add(a, uint64(b+682))))
	if jF == 0 {
		goto ar
	}
	bf = 0
	goto t
c8:
	gy = 0
	goto c9
ar:
	jG = int32(*(*uint16)(unsafe.Add(a, uint64(b))))
	if jG&61440 == 40960 {
		nf = *(*int64)(unsafe.Add(a, uint64(b+136)))
		bf = base.B2i32(nf == gy)
		goto t
	}
	bf = 0
	goto t
cX:
	bf = 0
	goto t
cY:
	if guarded && uint64(b-226) >= m.MaxMem || !guarded && uint64(b-226)|(m.MemSize.Load()-uint64(b-226+2)) >= 1<<48 {
		panic(oob{})
	}
	jI = int32(*(*uint16)(unsafe.Add(a, uint64(b-226))))
	m.StepsLeft = c - 1
	jJ = Fn5629(m, 337771, 521, b, b-232, jI, 0, 0)
	a = m.M
	c = m.StepsLeft
	dI = jJ
	goto c0
ap:
	gA = f + base.I64_extend_i32_u(int32(12))<<2
	if uint64(gA) <= uint64(f) {
		dH = e0
		goto as
	}
	if guarded {
		if uint64(f) >= m.MaxMem {
			panic(oob{})
		}
	}
	bQ = f
da:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+4)) >= 1<<48 {
		panic(oob{})
	}
	dG = *(*int32)(unsafe.Add(a, uint64(bQ)))
	if dG == 0 {
		goto u
	}
	dd = base.I64_extend_i32_u(dG)
	de = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(de+912) >= m.MaxMem || !guarded && uint64(de+912)|(m.MemSize.Load()-uint64(de+912+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(de+912)))
	if guarded && uint64(aM+104) >= m.MaxMem || !guarded && uint64(aM+104)|(m.MemSize.Load()-uint64(aM+104+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(aM+104)))
	if guarded && uint64(P+20) >= m.MaxMem || !guarded && uint64(P+20)|(m.MemSize.Load()-uint64(P+20+4)) >= 1<<48 {
		panic(oob{})
	}
	jK = *(*int32)(unsafe.Add(a, uint64(P+20)))
	if uint32(dG) <= uint32(jK) {
		goto v
	}
	if !guarded && uint64(P+96)|(m.MemSize.Load()-uint64(P+96+1)) >= 1<<48 {
		panic(oob{})
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint64(P+96))))
	if jL&128 != 0 {
		goto db
	}
	gB = 0
dc:
	if guarded && uint64(P+4) >= m.MaxMem || !guarded && uint64(P+4)|(m.MemSize.Load()-uint64(P+4+4)) >= 1<<48 {
		panic(oob{})
	}
	nj = int64(*(*uint32)(unsafe.Add(a, uint64(P+4))))
	if uint64(gB|nj) <= uint64(dd) {
		goto v
	}
	if !guarded && uint64(aM+600)|(m.MemSize.Load()-uint64(aM+600+8)) >= 1<<48 {
		panic(oob{})
	}
	bR = *(*int64)(unsafe.Add(a, uint64(aM+600)))
	if bR == 0 {
		goto u
	}
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+8)) >= 1<<48 {
		panic(oob{})
	}
	gC = *(*int64)(unsafe.Add(a, uint64(bR)))
	if gC == 0 {
		goto u
	}
	H = gC
dd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(H+24) >= m.MaxMem || !guarded && uint64(H+24)|(m.MemSize.Load()-uint64(H+24+8)) >= 1<<48 {
		panic(oob{})
	}
	gD = *(*int64)(unsafe.Add(a, uint64(H+24)))
	if uint64(dd) < uint64(gD) {
		goto de
	}
	if !guarded && uint64(H+32)|(m.MemSize.Load()-uint64(H+32+4)) >= 1<<48 {
		panic(oob{})
	}
	nk = int64(*(*uint32)(unsafe.Add(a, uint64(H+32))))
	if uint64(dd) < uint64(gD+nk) {
		goto df
	}
	bS = 8
dg:
	if guarded && uint64(bS+H) >= m.MaxMem || !guarded && uint64(bS+H)|(m.MemSize.Load()-uint64(bS+H+8)) >= 1<<48 {
		panic(oob{})
	}
	gE = *(*int64)(unsafe.Add(a, uint64(bS+H)))
	if gE != 0 {
		H = gE
		goto dd
	}
u:
	gF = bQ + 4
	if uint64(gF) < uint64(gA) {
		bQ = gF
		goto da
	}
	dH = e0
as:
	e1 = dH
	goto cZ
v:
	m.StepsLeft = c - 1
	Fn5958(m, b, 347028, 5594, dd, 0, 336169, 0)
	a = m.M
	c = m.StepsLeft
	dH = -117
	goto as
db:
	if !guarded && uint64(P+336)|(m.MemSize.Load()-uint64(P+336+4)) >= 1<<48 {
		panic(oob{})
	}
	ni = int64(*(*uint32)(unsafe.Add(a, uint64(P+336))))
	gB = ni << 32
	goto dc
df:
	if b == 0 {
		goto v
	}
	if !guarded && uint64(H+36)|(m.MemSize.Load()-uint64(H+36+4)) >= 1<<48 {
		panic(oob{})
	}
	nl = int64(*(*uint32)(unsafe.Add(a, uint64(H+36))))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	nm = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	if nl == nm {
		goto u
	}
	goto v
de:
	bS = 16
	goto dg
d:
	e7 = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e7&32768 == 0 {
		goto at
	}
	do = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(do+912) >= m.MaxMem || !guarded && uint64(do+912)|(m.MemSize.Load()-uint64(do+912+8)) >= 1<<48 {
		panic(oob{})
	}
	dp = *(*int64)(unsafe.Add(a, uint64(do+912)))
	if guarded && uint64(dp+104) >= m.MaxMem || !guarded && uint64(dp+104)|(m.MemSize.Load()-uint64(dp+104+8)) >= 1<<48 {
		panic(oob{})
	}
	dq = *(*int64)(unsafe.Add(a, uint64(dp+104)))
	if guarded && uint64(dq+98) >= m.MaxMem || !guarded && uint64(dq+98)|(m.MemSize.Load()-uint64(dq+98+1)) >= 1<<48 {
		panic(oob{})
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint64(dq+98))))
	if j7&2 != 0 {
		goto at
	}
	a7 = 0
	n0 = m.G0
	w = n0 - 128
	m.G0 = w
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w)+120)) = a7
	*(*int64)(unsafe.Add(a, uint64(w)+112)) = a7
	*(*int64)(unsafe.Add(a, uint64(w)+104)) = a7
	dr = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(dr+912) >= m.MaxMem || !guarded && uint64(dr+912)|(m.MemSize.Load()-uint64(dr+912+8)) >= 1<<48 {
		panic(oob{})
	}
	g5 = *(*int64)(unsafe.Add(a, uint64(dr+912)))
	b0 = g5 + 504
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+8)) >= 1<<48 {
		panic(oob{})
	}
	n1 = *(*int64)(unsafe.Add(a, uint64(b0)))
	if n1&2 != a7 {
		goto au
	}
	n2 = *(*int64)(unsafe.Add(a, uint64(b0)))
	if n2&8 != 0 {
		goto au
	}
	m.StepsLeft = c - 1
	j8 = Fn15832(m, g5+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if j8 == 0 {
		goto dh
	}
	*(*int64)(unsafe.Add(a, uint64(w)+104)) = 347185
	*(*int64)(unsafe.Add(a, uint64(w)+120)) = a7
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	n3 = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	n4 = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(w)+112)) = w + 120
	n5 = m.G1
	*(*int64)(unsafe.Add(a, uint64(w+32))) = n5 + 1528
	*(*int64)(unsafe.Add(a, uint64(w+24))) = n3
	*(*int32)(unsafe.Add(a, uint64(w+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(w)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(w+40))) = w + 104
	*(*int64)(unsafe.Add(a, uint64(w))) = n4 + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, w)
	a = m.M
	c = m.StepsLeft
dh:
	g6 = b + 40
	n6 = *(*int64)(unsafe.Add(a, uint64(g6)))
	g7 = 0
	m.StepsLeft = c - 1
	Fn4628(m, n6, b, 5, g7, g7, -117, 2080)
	a = m.M
	c = m.StepsLeft
	n7 = *(*int64)(unsafe.Add(a, uint64(g6)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, n7, 0, 0, j9, a7, l3, l4)
	a = m.M
	c = m.StepsLeft
au:
	m.G0 = w + 128
	goto a
c4:
	*(*int64)(unsafe.Add(a, uint64(b+328))) = 341144
	g4 = 32
	*(*int64)(unsafe.Add(a, uint64(b+g4))) = 341440
	nZ = m.G0
	S = nZ - g4
	m.G0 = S
	m.StepsLeft = c - 1
	j5 = Fn5615(m, b)
	a = m.M
	c = m.StepsLeft
	switch j5 - 1 {
	case 0:
		goto di
	case 1, 3:
		goto dj
	default:
	}
	if guarded && uint64(S+16) >= m.MaxMem || !guarded && uint64(S+16)|(m.MemSize.Load()-uint64(S+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S+16))) = 346200
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(S)+8)) = 4014
	*(*int64)(unsafe.Add(a, uint64(S))) = 345314
	m.StepsLeft = c - 1
	Fn1400(m, 345527, S)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn319(m, 345572, 0)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	*(*int64)(unsafe.Add(a, uint64(b+32))) = 355456
	dJ = *(*int32)(unsafe.Add(a, uint64(d+40)))
	if dJ != 0 {
		goto dk
	}
	dL = *(*int32)(unsafe.Add(a, uint64(d+44)))
	e5 = 12
	e6 = int32(uint32(dL)>>(uint(e5)%32))&1048320 | dL&255 | dL<<(uint(e5)%32)&-1048576
	*(*uint16)(unsafe.Add(a, uint64(b))) = uint16(aT)
	dM = aT & 61440
	if dM != 4096 {
		goto dl
	}
	*(*int64)(unsafe.Add(a, uint64(b+328))) = 261960
F:
	goto d
c5:
	e2 = *(*int32)(unsafe.Add(a, uint64(b+4)))
	if e2&12 != 0 {
		goto dm
	}
	if e2&16384 != 0 {
		goto dn
	}
	aw = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(aw+912) >= m.MaxMem || !guarded && uint64(aw+912)|(m.MemSize.Load()-uint64(aw+912+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(aw+912)))
	if guarded && uint64(ax+104) >= m.MaxMem || !guarded && uint64(ax+104)|(m.MemSize.Load()-uint64(ax+104+8)) >= 1<<48 {
		panic(oob{})
	}
	dg = *(*int64)(unsafe.Add(a, uint64(ax+104)))
	if guarded && uint64(dg+97) >= m.MaxMem || !guarded && uint64(dg+97)|(m.MemSize.Load()-uint64(dg+97+1)) >= 1<<48 {
		panic(oob{})
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint64(dg+97))))
	if jO&4 == 0 {
		goto do
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint64(b))))
	if jR&61440 != 40960 {
		goto dp
	}
	gK = *(*int64)(unsafe.Add(a, uint64(b+80)))
	bg = base.B2i32(gK != 0) & base.B2i32(gK < 60)
w:
	if bg != 0 {
		goto dq
	}
	*(*int64)(unsafe.Add(a, uint64(b+32))) = 376704
	goto d
c3:
	*(*int64)(unsafe.Add(a, uint64(b+328))) = 336608
	*(*int64)(unsafe.Add(a, uint64(b+32))) = 355200
	goto d
dm:
	a5 = 0
	nn = m.G0
	s = nn - 128
	m.G0 = s
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+120)) = a5
	*(*int64)(unsafe.Add(a, uint64(s)+112)) = a5
	*(*int64)(unsafe.Add(a, uint64(s)+104)) = a5
	df = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(df+912) >= m.MaxMem || !guarded && uint64(df+912)|(m.MemSize.Load()-uint64(df+912+8)) >= 1<<48 {
		panic(oob{})
	}
	gG = *(*int64)(unsafe.Add(a, uint64(df+912)))
	bT = gG + 504
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+8)) >= 1<<48 {
		panic(oob{})
	}
	no = *(*int64)(unsafe.Add(a, uint64(bT)))
	if no&2 != a5 {
		goto av
	}
	np = *(*int64)(unsafe.Add(a, uint64(bT)))
	if np&8 != 0 {
		goto av
	}
	m.StepsLeft = c - 1
	jM = Fn15832(m, gG+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if jM == 0 {
		goto dr
	}
	*(*int64)(unsafe.Add(a, uint64(s)+104)) = 347040
	*(*int64)(unsafe.Add(a, uint64(s)+120)) = a5
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	nq = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	nr = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(s)+112)) = s + 120
	ns = m.G1
	*(*int64)(unsafe.Add(a, uint64(s+32))) = ns + 1528
	*(*int64)(unsafe.Add(a, uint64(s+24))) = nq
	*(*int32)(unsafe.Add(a, uint64(s+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(s)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(s+40))) = s + 104
	*(*int64)(unsafe.Add(a, uint64(s))) = nr + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, s)
	a = m.M
	c = m.StepsLeft
dr:
	gH = b + 40
	nt = *(*int64)(unsafe.Add(a, uint64(gH)))
	gI = 0
	m.StepsLeft = c - 1
	Fn4628(m, nt, b, 5, gI, gI, -117, 2080)
	a = m.M
	c = m.StepsLeft
	nu = *(*int64)(unsafe.Add(a, uint64(gH)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	jN = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, nu, 0, 0, jN, a5, l3, l4)
	a = m.M
	c = m.StepsLeft
av:
	m.G0 = s + 128
	goto a
dn:
	*(*int64)(unsafe.Add(a, uint64(b+32))) = 376448
	goto d
do:
	if guarded && uint64(b-168) >= m.MaxMem || !guarded && uint64(b-168)|(m.MemSize.Load()-uint64(b-168+8)) >= 1<<48 {
		panic(oob{})
	}
	nv = *(*int64)(unsafe.Add(a, uint64(b-168)))
	if nv == 0 {
		goto ds
	}
	if guarded && uint64(aw - -64) >= m.MaxMem || !guarded && uint64(aw - -64)|(m.MemSize.Load()-uint64(aw - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(aw - -64)))
	if guarded && uint64(ax+84) >= m.MaxMem || !guarded && uint64(ax+84)|(m.MemSize.Load()-uint64(ax+84+4)) >= 1<<48 {
		panic(oob{})
	}
	nx = int64(*(*uint32)(unsafe.Add(a, uint64(ax+84))))
	gJ = nw << (uint(nx) % 64) << 23 >> 32
dt:
	if guarded && uint64(b-152) >= m.MaxMem || !guarded && uint64(b-152)|(m.MemSize.Load()-uint64(b-152+8)) >= 1<<48 {
		panic(oob{})
	}
	ny = *(*int64)(unsafe.Add(a, uint64(b-152)))
	if ny&268435456 == 0 {
		goto aw
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint64(b+682))))
	if jP == 0 {
		goto aw
	}
	bg = 0
	goto w
ds:
	gJ = 0
	goto dt
aw:
	jQ = int32(*(*uint16)(unsafe.Add(a, uint64(b))))
	if jQ&61440 == 40960 {
		nz = *(*int64)(unsafe.Add(a, uint64(b+136)))
		bg = base.B2i32(nz == gJ)
		goto w
	}
	bg = 0
	goto w
dp:
	bg = 0
	goto w
dq:
	*(*int64)(unsafe.Add(a, uint64(b+32))) = 376960
	dh = *(*int64)(unsafe.Add(a, uint64(l0+912)))
	if guarded && uint64(dh+168) >= m.MaxMem || !guarded && uint64(dh+168)|(m.MemSize.Load()-uint64(dh+168+1)) >= 1<<48 {
		panic(oob{})
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint64(dh+168))))
	if jS&4 != 0 {
		goto du
	}
	gO = b + 80
	d0 = *(*int64)(unsafe.Add(a, uint64(gO)))
	if 18446744073709551557 <= uint64(d0-60) {
		goto dv
	}
	gU = d0
dw:
	*(*int64)(unsafe.Add(a, uint64(e)+64)) = gU
	bW = 0
	nI = m.G0
	u = nI - 128
	m.G0 = u
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+120)) = bW
	*(*int64)(unsafe.Add(a, uint64(u)+112)) = bW
	*(*int64)(unsafe.Add(a, uint64(u)+104)) = bW
	dj = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(dj+912) >= m.MaxMem || !guarded && uint64(dj+912)|(m.MemSize.Load()-uint64(dj+912+8)) >= 1<<48 {
		panic(oob{})
	}
	gV = *(*int64)(unsafe.Add(a, uint64(dj+912)))
	bX = gV + 504
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	nJ = *(*int64)(unsafe.Add(a, uint64(bX)))
	if nJ&2 != bW {
		goto ax
	}
	nK = *(*int64)(unsafe.Add(a, uint64(bX)))
	if nK&8 != 0 {
		goto ax
	}
	m.StepsLeft = c - 1
	jW = Fn15832(m, gV+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if jW == 0 {
		goto dx
	}
	*(*int64)(unsafe.Add(a, uint64(u)+104)) = 347128
	*(*int64)(unsafe.Add(a, uint64(u)+120)) = e - -64
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	nL = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	nM = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(u)+112)) = u + 120
	nN = m.G1
	*(*int64)(unsafe.Add(a, uint64(u+32))) = nN + 1528
	*(*int64)(unsafe.Add(a, uint64(u+24))) = nL
	*(*int32)(unsafe.Add(a, uint64(u+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(u)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(u+40))) = u + 104
	*(*int64)(unsafe.Add(a, uint64(u))) = nM + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, u)
	a = m.M
	c = m.StepsLeft
dx:
	gW = b + 40
	nO = *(*int64)(unsafe.Add(a, uint64(gW)))
	gX = 0
	m.StepsLeft = c - 1
	Fn4628(m, nO, b, 5, gX, gX, -117, 2080)
	a = m.M
	c = m.StepsLeft
	nP = *(*int64)(unsafe.Add(a, uint64(gW)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	jX = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, nP, 0, 0, jX, bW, l3, l4)
	a = m.M
	c = m.StepsLeft
ax:
	m.G0 = u + 128
	goto a
du:
	e3 = *(*int32)(unsafe.Add(a, uint64(b+72)))
	if e3 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint64(e)+80)) = e3
	bU = 0
	nA = m.G0
	t = nA - 128
	m.G0 = t
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t)+120)) = bU
	*(*int64)(unsafe.Add(a, uint64(t)+112)) = bU
	*(*int64)(unsafe.Add(a, uint64(t)+104)) = bU
	di = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(di+912) >= m.MaxMem || !guarded && uint64(di+912)|(m.MemSize.Load()-uint64(di+912+8)) >= 1<<48 {
		panic(oob{})
	}
	gL = *(*int64)(unsafe.Add(a, uint64(di+912)))
	bV = gL + 504
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	nB = *(*int64)(unsafe.Add(a, uint64(bV)))
	if nB&2 != bU {
		goto ay
	}
	nC = *(*int64)(unsafe.Add(a, uint64(bV)))
	if nC&8 != 0 {
		goto ay
	}
	m.StepsLeft = c - 1
	jT = Fn15832(m, gL+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if jT == 0 {
		goto dy
	}
	*(*int64)(unsafe.Add(a, uint64(t)+104)) = 347096
	*(*int64)(unsafe.Add(a, uint64(t)+120)) = e + 80
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	nD = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	nE = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(t)+112)) = t + 120
	nF = m.G1
	*(*int64)(unsafe.Add(a, uint64(t+32))) = nF + 1528
	*(*int64)(unsafe.Add(a, uint64(t+24))) = nD
	*(*int32)(unsafe.Add(a, uint64(t+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(t)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(t+40))) = t + 104
	*(*int64)(unsafe.Add(a, uint64(t))) = nE + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, t)
	a = m.M
	c = m.StepsLeft
dy:
	gM = b + 40
	nG = *(*int64)(unsafe.Add(a, uint64(gM)))
	gN = 0
	m.StepsLeft = c - 1
	Fn4628(m, nG, b, 5, gN, gN, -117, 2080)
	a = m.M
	c = m.StepsLeft
	nH = *(*int64)(unsafe.Add(a, uint64(gM)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	jU = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, nH, 0, 0, jU, bU, l3, l4)
	a = m.M
	c = m.StepsLeft
ay:
	m.G0 = t + 128
	goto a
dz:
	*(*uint32)(unsafe.Add(a, uint64(b+496))) = uint32(gS)
	*(*int64)(unsafe.Add(a, uint64(b+512))) = f
	gY = b + 2
	jY = int32(*(*uint16)(unsafe.Add(a, uint64(gY))))
	jZ = jY | 64
	*(*uint16)(unsafe.Add(a, uint64(gY))) = uint16(jZ)
	goto d
dv:
	d1 = d0 + 1
	if d1 == 0 {
		d2 = f
		goto az
	}
	if guarded {
		if uint64(f) >= m.MaxMem {
			panic(oob{})
		}
	}
	gP = d1
	a6 = f
dA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+1)) >= 1<<48 {
		panic(oob{})
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint64(a6))))
	if jV == 0 {
		d2 = a6
		goto az
	}
	gQ = 1
	gR = gP - gQ
	if gR != 0 {
		gP = gR
		a6 = a6 + gQ
		goto dA
	}
	d2 = f + d1
az:
	gS = d2 - f
	gT = *(*int64)(unsafe.Add(a, uint64(gO)))
	if gS == gT {
		goto dz
	}
	gU = gT
	goto dw
dk:
	e4 = dJ<<12&267386880 | dJ&255
	*(*uint16)(unsafe.Add(a, uint64(b))) = uint16(aT)
	dK = aT & 61440
	if dK != 4096 {
		goto dB
	}
	*(*int64)(unsafe.Add(a, uint64(b+328))) = 261960
G:
	goto d
dB:
	if dK == 24576 {
		*(*int32)(unsafe.Add(a, uint64(b+76))) = e4
		*(*int64)(unsafe.Add(a, uint64(b+328))) = 483680
		goto G
	}
	if dK != 8192 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint64(b+76))) = e4
	*(*int64)(unsafe.Add(a, uint64(b+328))) = 261000
	goto G
dl:
	if dM == 24576 {
		*(*int32)(unsafe.Add(a, uint64(b+76))) = e6
		*(*int64)(unsafe.Add(a, uint64(b+328))) = 483680
		goto F
	}
	if dM != 8192 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint64(b+76))) = e6
	*(*int64)(unsafe.Add(a, uint64(b+328))) = 261000
	goto F
c6:
	nQ = m.G0
	d3 = nQ - 16
	m.G0 = d3
	gZ = *(*int64)(unsafe.Add(a, uint64(b+208)))
	if gZ == 0 {
		goto aA
	}
	if gZ == b+200 {
		goto aA
	}
	m.StepsLeft = c - 1
	Fn4097(m, b)
	a = m.M
	c = m.StepsLeft
aA:
	j0 = 32768
	*(*uint16)(unsafe.Add(a, uint64(b))) = uint16(j0)
	m.StepsLeft = c - 1
	Fn4410(m, d3, b)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(b+32))) = 266816
	*(*int64)(unsafe.Add(a, uint64(b+328))) = 267072
	g0 = b + 2
	j1 = int32(*(*uint16)(unsafe.Add(a, uint64(g0))))
	j2 = j1 & 65527
	*(*uint16)(unsafe.Add(a, uint64(g0))) = uint16(j2)
	m.G0 = d3 + 16
	goto d
H:
	m.G0 = S + 32
	goto d
dj:
	ay = *(*int64)(unsafe.Add(a, uint64(b+48)))
	dm = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(dm+912) >= m.MaxMem || !guarded && uint64(dm+912)|(m.MemSize.Load()-uint64(dm+912+8)) >= 1<<48 {
		panic(oob{})
	}
	dn = *(*int64)(unsafe.Add(a, uint64(dm+912)))
	if guarded && uint64(dn+123) >= m.MaxMem || !guarded && uint64(dn+123)|(m.MemSize.Load()-uint64(dn+123+1)) >= 1<<48 {
		panic(oob{})
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint64(dn+123))))
	if j6&8 != 0 {
		goto dC
	}
	if guarded && uint64(ay+96) >= m.MaxMem || !guarded && uint64(ay+96)|(m.MemSize.Load()-uint64(ay+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+96))) = 346360
	goto H
di:
	dl = *(*int64)(unsafe.Add(a, uint64(b+48)))
	if guarded && uint64(dl+96) >= m.MaxMem || !guarded && uint64(dl+96)|(m.MemSize.Load()-uint64(dl+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dl+96))) = 346056
	goto H
dC:
	if guarded && uint64(ay+96) >= m.MaxMem || !guarded && uint64(ay+96)|(m.MemSize.Load()-uint64(ay+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+96))) = 346216
	goto H
at:
	if e7&16384 == 0 {
		goto aB
	}
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	if uint64(n8) < 4097 {
		goto aB
	}
	a8 = 0
	n9 = m.G0
	x = n9 - 128
	m.G0 = x
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x)+120)) = a8
	*(*int64)(unsafe.Add(a, uint64(x)+112)) = a8
	*(*int64)(unsafe.Add(a, uint64(x)+104)) = a8
	ds = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(ds+912) >= m.MaxMem || !guarded && uint64(ds+912)|(m.MemSize.Load()-uint64(ds+912+8)) >= 1<<48 {
		panic(oob{})
	}
	g8 = *(*int64)(unsafe.Add(a, uint64(ds+912)))
	b1 = g8 + 504
	if guarded && uint64(b1) >= m.MaxMem || !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+8)) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int64)(unsafe.Add(a, uint64(b1)))
	if oa&2 != a8 {
		goto aC
	}
	ob = *(*int64)(unsafe.Add(a, uint64(b1)))
	if ob&8 != 0 {
		goto aC
	}
	m.StepsLeft = c - 1
	ka = Fn15832(m, g8+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if ka == 0 {
		goto dD
	}
	*(*int64)(unsafe.Add(a, uint64(x)+104)) = 347224
	*(*int64)(unsafe.Add(a, uint64(x)+120)) = a8
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	oc = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	od = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(x)+112)) = x + 120
	oe = m.G1
	*(*int64)(unsafe.Add(a, uint64(x+32))) = oe + 1528
	*(*int64)(unsafe.Add(a, uint64(x+24))) = oc
	*(*int32)(unsafe.Add(a, uint64(x+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(x)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(x+40))) = x + 104
	*(*int64)(unsafe.Add(a, uint64(x))) = od + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, x)
	a = m.M
	c = m.StepsLeft
dD:
	g9 = b + 40
	of = *(*int64)(unsafe.Add(a, uint64(g9)))
	ha = 0
	m.StepsLeft = c - 1
	Fn4628(m, of, b, 5, ha, ha, -117, 2080)
	a = m.M
	c = m.StepsLeft
	og = *(*int64)(unsafe.Add(a, uint64(g9)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	kb = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, og, 0, 0, kb, a8, l3, l4)
	a = m.M
	c = m.StepsLeft
aC:
	m.G0 = x + 128
	goto a
aB:
	dt = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(dt+912) >= m.MaxMem || !guarded && uint64(dt+912)|(m.MemSize.Load()-uint64(dt+912+8)) >= 1<<48 {
		panic(oob{})
	}
	az = *(*int64)(unsafe.Add(a, uint64(dt+912)))
	if guarded && uint64(az+1186) >= m.MaxMem || !guarded && uint64(az+1186)|(m.MemSize.Load()-uint64(az+1186+2)) >= 1<<48 {
		panic(oob{})
	}
	kc = int32(*(*uint16)(unsafe.Add(a, uint64(az+1186))))
	if kc == 0 {
		goto I
	}
	if guarded && uint64(az+1184) >= m.MaxMem || !guarded && uint64(az+1184)|(m.MemSize.Load()-uint64(az+1184+2)) >= 1<<48 {
		panic(oob{})
	}
	kd = int32(*(*uint16)(unsafe.Add(a, uint64(az+1184))))
	if kd == 0 {
		goto dE
	}
I:
	e8 = 0
	oh = m.G0
	aN = oh - 16
	m.G0 = aN
	b2 = b - 152
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int64)(unsafe.Add(a, uint64(b2)))
	hb = oi & 2097152
	if l2&8 != 0 {
		goto dF
	}
	if hb == 0 {
		goto aD
	}
	if l2&2 != 0 {
		aU = -116
		goto J
	}
	b3 = 348694
x:
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = b3
	b4 = 0
	om = m.G0
	y = om - 128
	m.G0 = y
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(y)+120)) = b4
	*(*int64)(unsafe.Add(a, uint64(y)+112)) = b4
	*(*int64)(unsafe.Add(a, uint64(y)+104)) = b4
	du = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if guarded && uint64(du+912) >= m.MaxMem || !guarded && uint64(du+912)|(m.MemSize.Load()-uint64(du+912+8)) >= 1<<48 {
		panic(oob{})
	}
	hd = *(*int64)(unsafe.Add(a, uint64(du+912)))
	b5 = hd + 504
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	on = *(*int64)(unsafe.Add(a, uint64(b5)))
	if on&2 != b4 {
		goto aE
	}
	oo = *(*int64)(unsafe.Add(a, uint64(b5)))
	if oo&8 != 0 {
		goto aE
	}
	m.StepsLeft = c - 1
	kf = Fn15832(m, hd+1504, 361512)
	a = m.M
	c = m.StepsLeft
	if kf == 0 {
		goto dG
	}
	*(*int64)(unsafe.Add(a, uint64(y)+104)) = 348758
	*(*int64)(unsafe.Add(a, uint64(y)+120)) = aN
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	op = *(*int64)(unsafe.Add(a, uint64(b - -64)))
	oq = *(*int64)(unsafe.Add(a, uint64(b+40)))
	*(*int64)(unsafe.Add(a, uint64(y)+112)) = y + 120
	or = m.G1
	*(*int64)(unsafe.Add(a, uint64(y+32))) = or + 1528
	*(*int64)(unsafe.Add(a, uint64(y+24))) = op
	*(*int32)(unsafe.Add(a, uint64(y+16))) = l4
	*(*int64)(unsafe.Add(a, uint64(y)+8)) = l3
	*(*int64)(unsafe.Add(a, uint64(y+40))) = y + 104
	*(*int64)(unsafe.Add(a, uint64(y))) = oq + 960
	m.StepsLeft = c - 1
	Fn1400(m, 361651, y)
	a = m.M
	c = m.StepsLeft
dG:
	he = b + 40
	os = *(*int64)(unsafe.Add(a, uint64(he)))
	hf = 0
	m.StepsLeft = c - 1
	Fn4628(m, os, b, 5, hf, hf, -117, 2080)
	a = m.M
	c = m.StepsLeft
	ot = *(*int64)(unsafe.Add(a, uint64(he)))
	if guarded && uint64(b - -64) >= m.MaxMem || !guarded && uint64(b - -64)|(m.MemSize.Load()-uint64(b - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	kg = *(*int32)(unsafe.Add(a, uint64(b - -64)))
	m.StepsLeft = c - 1
	Fn5955(m, ot, 0, 0, kg, b4, l3, l4)
	a = m.M
	c = m.StepsLeft
aE:
	m.G0 = y + 128
	aU = -117
J:
	m.G0 = aN + 16
	if aU == -116 {
		goto dH
	}
	if aU != 0 {
		Z = base.I64_extend_i32_s(aU)
		goto c
	}
	hi = *(*int64)(unsafe.Add(a, uint64(e)+184))
	if hi != 0 {
		goto dI
	}
dJ:
	ov = *(*int64)(unsafe.Add(a, uint64(D)))
	if ov&8589934592 != 0 {
		goto aF
	}
	ow = *(*int64)(unsafe.Add(a, uint64(aq)))
	if ow != 0 {
		goto aF
	}
	hj = 0
	*(*int64)(unsafe.Add(a, uint64(b+16))) = hj
	*(*int64)(unsafe.Add(a, uint64(b+8))) = hj
aF:
	d5 = b + 128
	m.StepsLeft = c - 1
	Fn1364(m, d5)
	a = m.M
	c = m.StepsLeft
	dw = b + 144
	kp = int32(*(*uint8)(unsafe.Add(a, uint64(dw))))
	if kp&1 == 0 {
		goto dK
	}
dL:
	kq = *(*int32)(unsafe.Add(a, uint64(dw)))
	*(*int32)(unsafe.Add(a, uint64(dw))) = kq & -32770
	m.StepsLeft = c - 1
	Fn1231(m, dw)
	a = m.M
	c = m.StepsLeft
	ox = 0
	kr = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(d5)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	ks = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if ks != 0 {
		goto dM
	}
dN:
	U = b
	goto b
dE:
	ke = int32(*(*int16)(unsafe.Add(a, uint64(b))))
	if -28673 < ke {
		goto I
	}
	goto I
aD:
	ol = *(*int64)(unsafe.Add(a, uint64(b+32)))
	if l2&4 != 0 {
		aU = e8
		goto J
	}
	if base.B2i32(ol == 266816) == 0 {
		aU = e8
		goto J
	}
	b3 = 348719
	goto x
dF:
	if hb == 0 {
		goto dO
	}
	hc = 348660
	oj = *(*int64)(unsafe.Add(a, uint64(b2)))
	if oj&8589934592 != 0 {
		b3 = hc
		goto x
	}
	if guarded && uint64(b-168) >= m.MaxMem || !guarded && uint64(b-168)|(m.MemSize.Load()-uint64(b-168+8)) >= 1<<48 {
		panic(oob{})
	}
	ok = *(*int64)(unsafe.Add(a, uint64(b-168)))
	if ok != 0 {
		b3 = hc
		goto x
	}
	goto aD
dO:
	b3 = 348638
	goto x
dH:
	hg = *(*int64)(unsafe.Add(a, uint64(e)+184))
	if hg != 0 {
		goto dP
	}
dQ:
	d4 = b + 128
	m.StepsLeft = c - 1
	Fn1364(m, d4)
	a = m.M
	c = m.StepsLeft
	dv = b + 144
	kj = int32(*(*uint8)(unsafe.Add(a, uint64(dv))))
	if kj&1 == 0 {
		goto dR
	}
dS:
	kk = *(*int32)(unsafe.Add(a, uint64(dv)))
	*(*int32)(unsafe.Add(a, uint64(dv))) = kk & -32770
	m.StepsLeft = c - 1
	Fn1231(m, dv)
	a = m.M
	c = m.StepsLeft
	ou = 0
	kl = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(d4)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	km = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if km != 0 {
		goto dT
	}
dU:
	m.StepsLeft = c - 1
	Fn4105(m, b)
	a = m.M
	c = m.StepsLeft
	U = -116
	goto b
dP:
	b6 = hg + 88
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+4)) >= 1<<48 {
		panic(oob{})
	}
	kh = *(*int32)(unsafe.Add(a, uint64(b6)))
	if kh != 0 {
		goto dV
	}
	m.StepsLeft = c - 1
	Fn322(m, 277942, 1071, 278054, 0)
	a = m.M
	c = m.StepsLeft
dW:
	goto dQ
dV:
	ki = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(b6))), base.Ui32(int32(1))))
	goto dW
dR:
	hh = 0
	m.StepsLeft = c - 1
	Fn322(m, 266234, 1230, hh, hh)
	a = m.M
	c = m.StepsLeft
	goto dS
dT:
	m.StepsLeft = c - 1
	Fn218(m, d4)
	a = m.M
	c = m.StepsLeft
	goto dU
dI:
	b7 = hi + 88
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+4)) >= 1<<48 {
		panic(oob{})
	}
	kn = *(*int32)(unsafe.Add(a, uint64(b7)))
	if kn != 0 {
		goto dX
	}
	m.StepsLeft = c - 1
	Fn322(m, 277942, 1071, 278054, 0)
	a = m.M
	c = m.StepsLeft
dY:
	goto dJ
dX:
	ko = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(b7))), base.Ui32(int32(1))))
	goto dY
dK:
	hk = 0
	m.StepsLeft = c - 1
	Fn322(m, 266234, 1230, hk, hk)
	a = m.M
	c = m.StepsLeft
	goto dL
dM:
	m.StepsLeft = c - 1
	Fn218(m, d5)
	a = m.M
	c = m.StepsLeft
	goto dN
aR:
	b8 = hl + 88
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+4)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int32)(unsafe.Add(a, uint64(b8)))
	if kt != 0 {
		goto dZ
	}
	m.StepsLeft = c - 1
	Fn322(m, 277942, 1071, 278054, 0)
	a = m.M
	c = m.StepsLeft
d0:
	goto aS
dZ:
	ku = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(b8))), base.Ui32(int32(1))))
	goto d0
}
func Fn7869(m *base.Module, l0 int64) {
	var gl uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aS, w, l, dy, c, I, q, at, n7, dz, dA, ii, gm, dB, n8, bR int64
	var n9, dC, bS, oa, bT, ij, ob, K, gn, a8, dD, aB, oc, bs, od, bU int64
	var ik, oe, of, og, oh, oi, j, oj, dE, r, il, ok, a9, P, im, ol int64
	var bV, in, bW, io, dF, gp, ip, om, iq, on, aC, oo, op, bX, aD, aE int64
	var Q, oq, gq, or, ir, os, is, it, dG, iu, ot, iv, iw, ix, dH, ou int64
	var gr, bY, iy, gs, R, ov, aF, ow, ox, bZ, aG, aH, S, oy, gt, oz int64
	var iz, oA, iA, iB, dI, iC, oB, iD, iE, iF, iG, b0, iH, oC, iI, iJ int64
	var dJ, oD, gu, b1, dK, gv, iK, oE, b2, iL, b3, iM, dL, gw, iN, oF int64
	var iO, iP, dM, oG, gx, b4, gy, iQ, i, oH, dN, aa, iR, b5, oI, aI int64
	var oJ, iS, b6, dO, iT, dP, dQ, oK, oL, ab, b7, dR, oM, dS, aT, oN int64
	var oO, b8, gz, oP, b9, oQ, dT, oR, ca, oS, cb, iU, oT, cc, oU, oV int64
	var iV, gA, dU, dV, dW, dX, iW, cd, oW, dY, oX, dZ, oY, ce, oZ, iX int64
	var cf, gB, cg, ch, iY, ba, ac, e, ad, ae, af, p, bb, bc, T, d0 int64
	var d1, aU, gC, d2, o0, o1, ci, cj, ag, o2, d3, o3, ck, o4, iZ, o5 int64
	var o6, cl, o7, i0, o8, o9, i1, pa, cm, i2, pb, bt, d4, d5, i3, bu int64
	var bd, i4, gD, cn, aV, co, s, i5, cp, i6, ah, be, d6, d7, d8, i7 int64
	var gE, i8, gF, d9, ea, eb, ec, i9, ja, jb, gG, cq, pc, U, D, gH int64
	var cr, pd, pe, pf, pg, ph, ed, jc, jd, bv, gI, je, bw, jf, gJ, jg int64
	var jh, cs, ji, bx, by, bz, bA, jj, jk, jl, jm, ct, gK, gL, jn, cu int64
	var jo, pi, bB, pj, ee, ef, eg, eh, ei, ej, ek, el, jp, jq, jr, aW int64
	var cv, em, cw, en, eo, js, pk, pl, ep, h, pm, bC, cx, bD, pn, eq int64
	var po, gM, aX, jt, pp, cy, ju, aY, jv, er, pq, cz, pr, es, et, ps int64
	var aZ, n, cA, jw, gN, eu, ev, ew, ex, jx, pt, ey, o, ez, cB, L int64
	var jy, jz, cC, jA, t, jB, jC, pu, pv, bE, pw, px, cD, F, eA, jD int64
	var cE, py, jE, pz, pA, eB, cF, pB, eC, cG, eD, pC, pD, jF, pE, gO int64
	var bf, jG, eE, bg, jH, pF, pG, eF, pH, eG, pI, cH, cI, bF, cJ, gP int64
	var jI, x, pJ, gQ, pK, pL, bG, pM, pN, cK, G, eH, jJ, cL, pO, jK int64
	var pP, pQ, eI, cM, pR, eJ, cN, eK, pS, pT, jL, pU, bh, eL, eM, pV int64
	var pW, au, eN, pX, eO, pY, V, jM, jN, eP, jO, jP, pZ, av, jQ, jR int64
	var p0, cO, p1, jS, bi, bH, p2, eQ, eR, f, p3, eS, jT, cP, cQ, gR int64
	var jU, eT, eU, eV, jV, W, u, v, N, ai, p4, jW, aJ, eW, jX, jY int64
	var jZ, j0, cR, p5, eX, p6, d, E, y, H, g, p7, j1, aK, eY, j2 int64
	var j3, cS, cT, bj, p8, bk, cU, cV, eZ, j4, aw, j5, p9, cW, j6, j7 int64
	var j8, gS, j9, e0, qa, cX, gT, qb, qc, gU, J, cY, e1, qd, qe, e2 int64
	var e3, qf, cZ, qg, e4, qh, qi, ka, c0, a0, c1, e5, e6, aj, e7, qj int64
	var e8, e9, fa, fb, fc, qk, fd, fe, k, a1, ql, qm, kb, kc, qn, X int64
	var ff, qo, kd, c2, qp, qq, fg, fh, qr, ke, qs, fi, aL, fj, qt, kf int64
	var Y, kg, qu, kh, z, gV, ki, fk, kj, qv, ax, bl, gW, kk, bI, c3 int64
	var qw, qx, kl, km, gX, gY, gZ, bJ, kn, ko, kp, kq, qy, qz, kr, qA int64
	var qB, a2, fl, c4, qC, qD, ks, c5, kt, ay, c6, qE, ak, g0, qF, c7 int64
	var qG, fm, c8, fn, bm, ku, fo, fp, qH, c9, qI, fq, qJ, fr, kv, fs int64
	var ft, qK, da, qL, db, qM, fu, al, dc, qN, O, g1, bn, fv, aM, qO int64
	var bK, qP, dd, kw, qQ, qR, qS, qT, qU, fw, Z, fx, fy, qV, kx, de int64
	var ky, fz, fA, qW, df, qX, fB, dg, fC, kz, qY, fD, qZ int64
	var q0, aN, kA, bo, bp, kB, kC, kD, q1, q2, kE, q3, q4, q5, kF, q6 int32
	var q7, q8, q9, kG, kH, g2, kI, kJ, kK, ra, kL, kM, kN, rb, rc, rd int32
	var g3, re, rf, kO, rg, rh, ri, g4, kP, kQ, rj, kR, kS, g5, fE, kT int32
	var kU, kV, g6, kW, kX, g7, kY, kZ, k0, k1, rk, bL, k2, k3, rl, rm int32
	var rn, aO, k4, dh, a3, fF, fG, di, k5, ro, bq, g8, k6, az, rp, rq int32
	var rr, rs, k7, k8, aP, g9, k9, rt, ha, hb, hc, fH, hd, fI, la, fJ int32
	var he, hf, lb, hg, hh, a4, dj, dk, lc, ld, le, ru, lf, hi, lg, lh int32
	var fK, li, fL, lj, fM, lk, ll, lm, hj, hk, hl, ln, lo, hm, lp, lq int32
	var lr, hn, rv, ls, lt, lu, lv, lw, lx, fN, ly, fO, lz, fP, lA, lB int32
	var lC, ho, hp, hq, lD, hr, dl, dm, lE, A, rw, rx, lF, ry, bM, lG int32
	var lH, rz, rA, rB, aQ, lI, dn, a5, fQ, fR, do, lJ, rC, br, hs, lK int32
	var aA, rD, rE, rF, rG, lL, lM, aR, ht, lN, rH, hu, hv, hw, fS, hx int32
	var fT, lO, fU, hy, hz, lP, hA, hB, a6, dp, dq, lQ, lR, lS, rI, lT int32
	var hC, lU, lV, fV, lW, fW, lX, fX, lY, lZ, l1, hD, hE, hF, l2, l3 int32
	var hG, l4, l5, l6, hH, rJ, l7, l8, l9, ma, mb, mc, fY, md, fZ, me int32
	var f0, mf, mg, mh, hI, hJ, hK, mi, hL, dr, f1, mj, rK, rL, hM, mk int32
	var B, rM, ml, rN, mm, f2, mn, rO, mo, f3, mp, f4, rP, rQ, rR, hN int32
	var hO, mq, C, rS, rT, rU, hP, mr, ms, rV, mt, mu, hQ, f5, mv, mw int32
	var mx, hR, hS, my, mz, hT, mA, f6, rW, rX, rY, f7, mB, rZ, r0, r1 int32
	var hU, r2, mC, hV, hW, mD, r3, f8, r4, r5, hX, r6, r7, r8, r9, sa int32
	var mE, mF, sb, sc, sd, se, sf, mG, sg, f9, am, an, ao, mH, sh, si int32
	var sj, ga, sk, sl, sm, sn, so, sp, sq, mI, mJ, mK, ds, mL, sr, ss int32
	var st, su, sv, a7, mM, mN, mO, mP, sw, mQ, gb, mR, sx, gc, mS, sy int32
	var mT, mU, mV, sz, sA, sB, hY, mW, mX, sC, mY, mZ, dt, sD, sE, sF int32
	var sG, sH, sI, sJ, sK, sL, hZ, h0, h1, h2, m0, m1, gd, m2, m3, sM int32
	var sN, m4, m5, m6, sO, h3, m7, sP, sQ, sR, ge, h4, sS, bN, sT, m8 int32
	var sU, m9, na, sV, h5, nb, nc, nd, du, ne, gf, sW, sX, nf, sY, sZ int32
	var ng, nh, s0, s1, s2, ni, s3, s4, s5, h6, h7, nj, s6, nk, s7, s8 int32
	var s9, ta, tb, tc, td, nl, te, tf, nm, tg, nn, no, th, ti, tj, tk int32
	var np, tl, tm, nq, tn, to, tp, tq, tr, ts, tt, nr, tu, tv, ns, tw int32
	var nt, gg, tx, h8, h9, nu, nv, ty, nw, tz, ap, tA, tB, tC, tD, tE int32
	var tF, nx, tG, ny, gh, tH, ia, nz, nA, nB, nC, aq, ar, as, tI, tJ int32
	var gi, bO, bP, bQ, tK, tL, tM, tN, tO, tP, tQ, tR, tS, tT, tU, tV int32
	var tW, tX, tY, tZ, t0, ib, t1, t2, t3, ic, nD, nE, t4, gj, t5, nF int32
	var id, nG, nH, gk, t6, nI, nJ, t7, t8, t9, nK, ua, nL, nM, dv, ub int32
	var uc, ud, ue, ie, uf, ug, nN, nO, dw, uh, ui, uj, uk, nP, ig, nQ int32
	var nR, nS, ul, nT, um, un, uo, up, uq, ur, us, ut, uu, uv, uw, ux int32
	var uy, uz, uA, nU, uB, nV, nW, uC, nX, nY, dx, uD, uE, uF, uG, uH int32
	var uI, nZ, uJ, n0, uK, uL, n1, uM, uN, n2, uO, uP, uQ, n3, uR, uS int32
	var uT, uU, n4, n5, ih, uV, uW, uX, n6, uY int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oe, oh, oP, oT, pg, ph, ps, qj, qk, qq, qs, qG, qQ, qT, r4, sE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sH, sI, sJ, sK, sL, sX, s7, tg, tk, tn, tw, tx, tD, uc, ui, uF
	if guarded && uint64(l0+8) >= m.MaxMem || !guarded && uint64(l0+8)|(m.MemSize.Load()-uint64(l0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aS = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(aS+48) >= m.MaxMem || !guarded && uint64(aS+48)|(m.MemSize.Load()-uint64(aS+48+4)) >= 1<<48 {
		panic(oob{})
	}
	q0 = *(*int32)(unsafe.Add(a, uint64(aS+48)))
	if q0&1024 == 0 {
		goto a2
	}
	if guarded && uint64(aS+24) >= m.MaxMem || !guarded && uint64(aS+24)|(m.MemSize.Load()-uint64(aS+24+8)) >= 1<<48 {
		panic(oob{})
	}
	dc = *(*int64)(unsafe.Add(a, uint64(aS+24)))
	m.StepsLeft = b - 1
	uN = Fn7862(m, dc)
	a = m.M
	b = m.StepsLeft
	if uN == 0 {
		goto a3
	}
a4:
	fw = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(fw+16) >= m.MaxMem || !guarded && uint64(fw+16)|(m.MemSize.Load()-uint64(fw+16+8)) >= 1<<48 {
		panic(oob{})
	}
	Z = *(*int64)(unsafe.Add(a, uint64(fw+16)))
	if !guarded && uint64(l0+18)|(m.MemSize.Load()-uint64(l0+18+1)) >= 1<<48 {
		panic(oob{})
	}
	uV = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if uV&64 == 0 {
		goto L
	}
	if guarded && uint64(Z+80) >= m.MaxMem || !guarded && uint64(Z+80)|(m.MemSize.Load()-uint64(Z+80+8)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int64)(unsafe.Add(a, uint64(Z+80)))
	if guarded && uint64(fx+113) >= m.MaxMem || !guarded && uint64(fx+113)|(m.MemSize.Load()-uint64(fx+113+1)) >= 1<<48 {
		panic(oob{})
	}
	uW = int32(*(*uint8)(unsafe.Add(a, uint64(fx+113))))
	if uW&2 != 0 {
		goto L
	}
	uX = 1
	if !guarded && uint64(l0+26)|(m.MemSize.Load()-uint64(l0+26+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+26))) = uint8(uX)
	m.StepsLeft = b - 1
	Fn7823(m, l0)
	a = m.M
	b = m.StepsLeft
a5:
	if guarded && uint64(Z+80) >= m.MaxMem || !guarded && uint64(Z+80)|(m.MemSize.Load()-uint64(Z+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kx = *(*int64)(unsafe.Add(a, uint64(Z+80)))
	de = kx - -64
	if guarded && uint64(de) >= m.MaxMem || !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+8)) >= 1<<48 {
		panic(oob{})
	}
	ky = *(*int64)(unsafe.Add(a, uint64(de)))
	if ky&3 == 0 {
		goto a6
	}
	dg = kx + 72
	if guarded && uint64(dg) >= m.MaxMem || !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	fC = *(*int64)(unsafe.Add(a, uint64(dg)))
	kz = 1
	if guarded && uint64(fC) >= m.MaxMem || !guarded && uint64(fC)|(m.MemSize.Load()-uint64(fC+8)) >= 1<<48 {
		panic(oob{})
	}
	qY = int64(base.AtomicRmwSubU64((*uint64)(unsafe.Add(a, uint64(fC))), base.Ui64(kz)))
	if qY != kz {
		goto o
	}
	fD = *(*int64)(unsafe.Add(a, uint64(dg)))
	if guarded && uint64(fD+8) >= m.MaxMem || !guarded && uint64(fD+8)|(m.MemSize.Load()-uint64(fD+8+8)) >= 1<<48 {
		panic(oob{})
	}
	qZ = *(*int64)(unsafe.Add(a, uint64(fD+8)))
	m.StepsLeft = b - 1
	m.T0[qZ].(func(*base.Module, int64))(m, de)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b
	return
a2:
	w = m.G0
	l = w + -64
	m.G0 = l
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+4)) >= 1<<48 {
		panic(oob{})
	}
	aN = *(*int32)(unsafe.Add(a, uint64(l0+16)))
	kA = 0
	bo = base.B2i32(aN&255 == kA)
	dy = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(dy+24) >= m.MaxMem || !guarded && uint64(dy+24)|(m.MemSize.Load()-uint64(dy+24+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(dy+24)))
	I = m.G1
	if guarded && uint64(I+1824) >= m.MaxMem || !guarded && uint64(I+1824)|(m.MemSize.Load()-uint64(I+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(I+1824)))
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l)+4)) = kA
	bp = base.B2i32(q == 0)
	if q == 0 {
		goto i
	}
	if guarded && uint64(q+16) >= m.MaxMem || !guarded && uint64(q+16)|(m.MemSize.Load()-uint64(q+16+8)) >= 1<<48 {
		panic(oob{})
	}
	at = *(*int64)(unsafe.Add(a, uint64(q+16)))
	if at == 0 {
		goto i
	}
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(at)))
	if n7 != c {
		goto i
	}
	if !guarded && uint64(at+16)|(m.MemSize.Load()-uint64(at+16+8)) >= 1<<48 {
		panic(oob{})
	}
	dz = *(*int64)(unsafe.Add(a, uint64(at+16)))
	if guarded && uint64(dz+252) >= m.MaxMem || !guarded && uint64(dz+252)|(m.MemSize.Load()-uint64(dz+252+2)) >= 1<<48 {
		panic(oob{})
	}
	kB = int32(*(*uint16)(unsafe.Add(a, uint64(dz+252))))
	if aN&4194304 != 0 {
		goto a7
	}
	kC = bo
a8:
	if kB != kC {
		goto a9
	}
ba:
	dA = at + 72
	if !guarded && uint64(dA)|(m.MemSize.Load()-uint64(dA+8)) >= 1<<48 {
		panic(oob{})
	}
	ii = *(*int64)(unsafe.Add(a, uint64(dA)))
	*(*int64)(unsafe.Add(a, uint64(q+16))) = ii
	if ii == 0 {
		goto bb
	}
bc:
	*(*int64)(unsafe.Add(a, uint64(dA))) = 0
	j = at
	kI = 0
bd:
	kJ = 10
	if !guarded && uint64(l0+48)|(m.MemSize.Load()-uint64(l0+48+4)) >= 1<<48 {
		panic(oob{})
	}
	kK = *(*int32)(unsafe.Add(a, uint64(l0+48)))
	if guarded && uint64(c+168) >= m.MaxMem || !guarded && uint64(c+168)|(m.MemSize.Load()-uint64(c+168+4)) >= 1<<48 {
		panic(oob{})
	}
	ra = *(*int32)(unsafe.Add(a, uint64(c+168)))
	kL = ra - 1
	if kK&kL != 0 {
		gi = kJ
		goto p
	}
	oj = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if base.I64_extend_i32_u(kL)&(oj<<9) != 0 {
		gi = kJ
		goto p
	}
	kM = *(*int32)(unsafe.Add(a, uint64(l0+16)))
	if kM&4194304 != 0 {
		goto be
	}
bf:
	r = c + 112
	switch base.I32_wrap_i64(base.I64_extend_i32_u(kM) & 255) {
	case 0, 1:
		goto bg
	default:
	case 3, 5:
		goto bh
	case 7:
		goto bi
	case 9:
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint64(l)+4)) = 0
	i = l0
j:
	if i == 0 {
		goto q
	}
	if guarded && uint64(c+32) >= m.MaxMem || !guarded && uint64(c+32)|(m.MemSize.Load()-uint64(c+32+8)) >= 1<<48 {
		panic(oob{})
	}
	oH = *(*int64)(unsafe.Add(a, uint64(c+32)))
	if oH&2 != 0 {
		goto M
	}
	if guarded && uint64(i+17) >= m.MaxMem || !guarded && uint64(i+17)|(m.MemSize.Load()-uint64(i+17+2)) >= 1<<48 {
		panic(oob{})
	}
	rY = int32(*(*uint16)(unsafe.Add(a, uint64(i+17))))
	if rY&1600 != 0 {
		goto M
	}
	f7 = *(*int32)(unsafe.Add(a, uint64(l)+4))
	dN = m.G1
	if guarded && uint64(dN+1824) >= m.MaxMem || !guarded && uint64(dN+1824)|(m.MemSize.Load()-uint64(dN+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int64)(unsafe.Add(a, uint64(dN+1824)))
	if aa == 0 {
		goto r
	}
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	iR = *(*int64)(unsafe.Add(a, uint64(aa)))
	if iR == 0 {
		goto r
	}
	if !guarded && uint64(aa+8)|(m.MemSize.Load()-uint64(aa+8+8)) >= 1<<48 {
		panic(oob{})
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(aa+8)))
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	oI = *(*int64)(unsafe.Add(a, uint64(b5)))
	if c == oI {
		goto bk
	}
	if !guarded && uint64(aa+44)|(m.MemSize.Load()-uint64(aa+44+1)) >= 1<<48 {
		panic(oob{})
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint64(aa+44))))
	if r0 != 1 {
		goto r
	}
	aI = iR
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	oJ = *(*int64)(unsafe.Add(a, uint64(aI)))
	if c == oJ {
		goto bm
	}
	if !guarded && uint64(aI+72)|(m.MemSize.Load()-uint64(aI+72+8)) >= 1<<48 {
		panic(oob{})
	}
	iS = *(*int64)(unsafe.Add(a, uint64(aI+72)))
	if iS != 0 {
		aI = iS
		goto bl
	}
r:
	hU = 0
N:
	if hU != 0 {
		goto q
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	b6 = *(*int64)(unsafe.Add(a, uint64(c+8)))
	if b6 == 0 {
		goto O
	}
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	dO = *(*int64)(unsafe.Add(a, uint64(b6)))
	if guarded && uint64(dO+72) >= m.MaxMem || !guarded && uint64(dO+72)|(m.MemSize.Load()-uint64(dO+72+8)) >= 1<<48 {
		panic(oob{})
	}
	iT = *(*int64)(unsafe.Add(a, uint64(dO+72)))
	if iT == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	r2 = m.T0[iT].(func(*base.Module, int64, int64, int32) int32)(m, c, i, f7)
	a = m.M
	b = m.StepsLeft
	hX = r2
P:
	if hX != 0 {
		goto q
	}
M:
	if kI == 0 {
		goto bn
	}
	cd = 0
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+16)) = cd
	*(*int64)(unsafe.Add(a, uint64(l)+8)) = c
	if guarded && uint64(i+16) >= m.MaxMem || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+4)) >= 1<<48 {
		panic(oob{})
	}
	sb = *(*int32)(unsafe.Add(a, uint64(i+16)))
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+56)) = cd
	*(*int64)(unsafe.Add(a, uint64(l)+48)) = cd
	*(*int64)(unsafe.Add(a, uint64(l)+40)) = cd
	*(*int32)(unsafe.Add(a, uint64(l)+36)) = 0
	*(*int64)(unsafe.Add(a, uint64(l)+28)) = 4294967296
	*(*int32)(unsafe.Add(a, uint64(l)+24)) = sb
	oW = *(*int64)(unsafe.Add(a, uint64(c+32)))
	if oW&32768 == cd {
		goto Q
	}
	dY = c + 320
	if !guarded && uint64(dY)|(m.MemSize.Load()-uint64(dY+8)) >= 1<<48 {
		panic(oob{})
	}
	oX = *(*int64)(unsafe.Add(a, uint64(dY)))
	if oX == 0 {
		goto Q
	}
	dZ = i + 20
	if !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+2)) >= 1<<48 {
		panic(oob{})
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint64(dZ))))
	sd = sc | 256
	*(*uint16)(unsafe.Add(a, uint64(dZ))) = uint16(sd)
	oY = *(*int64)(unsafe.Add(a, uint64(dY)))
	m.StepsLeft = b - 1
	Fn8141(m, oY, i)
	a = m.M
	b = m.StepsLeft
Q:
	if bp == 0 {
		goto bo
	}
bp:
	oZ = m.G0
	iX = oZ - 16
	m.G0 = iX
	cf = w + -56
	if guarded && uint64(cf) >= m.MaxMem || !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+8)) >= 1<<48 {
		panic(oob{})
	}
	gB = *(*int64)(unsafe.Add(a, uint64(cf)))
	cg = w + -40
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+4)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int32)(unsafe.Add(a, uint64(cg)))
	if mG&2097152 != 0 {
		goto bq
	}
br:
	iY = m.G1
	if guarded {
		if uint64(iY+12) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(gB+24) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(w+-16) >= m.MaxMem {
			panic(oob{})
		}
	}
	ba = gB
	ac = i
	e = cf
	ad = c
	ae = l
	af = q
	p = w + -36
	bb = iX
	bc = w + -8
	T = cg
	d0 = iY + 12
	d1 = w + -16
	aU = w + -24
	gC = gB + 24
	f9 = mG
	am = aN
	an = bo
	ao = bp
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(d0)|(m.MemSize.Load()-uint64(d0+4)) >= 1<<48 {
		panic(oob{})
	}
	d2 = int64(*(*uint32)(unsafe.Add(a, uint64(d0))))
	if guarded && uint64(d2<<3+11969776) >= m.MaxMem || !guarded && uint64(d2<<3+11969776)|(m.MemSize.Load()-uint64(d2<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	o0 = *(*int64)(unsafe.Add(a, uint64(d2<<3+11969776)))
	if !guarded && uint64(gC)|(m.MemSize.Load()-uint64(gC+8)) >= 1<<48 {
		panic(oob{})
	}
	o1 = *(*int64)(unsafe.Add(a, uint64(gC)))
	ci = o0 + o1
	if !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d1))) = ci
	mH = f9 & 255
	if f9&4194304 != 0 {
		goto bt
	}
	cj = base.I64_extend_i32_u(base.B2i32(mH == 0))
bu:
	if guarded && uint64(ci+cj<<3+80) >= m.MaxMem || !guarded && uint64(ci+cj<<3+80)|(m.MemSize.Load()-uint64(ci+cj<<3+80+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(ci+cj<<3+80)))
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc))) = ag
	if guarded && uint64(ba+8) >= m.MaxMem || !guarded && uint64(ba+8)|(m.MemSize.Load()-uint64(ba+8+8)) >= 1<<48 {
		panic(oob{})
	}
	o2 = *(*int64)(unsafe.Add(a, uint64(ba+8)))
	if o2 == 0 {
		goto bv
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	sk = *(*int32)(unsafe.Add(a, uint64(p)))
	*(*int32)(unsafe.Add(a, uint64(p))) = sk | 16
	if mH == 2 {
		goto k
	}
	if f9&254 == 34 {
		goto k
	}
	if guarded && uint64(e+8) >= m.MaxMem || !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+1)) >= 1<<48 {
		panic(oob{})
	}
	sl = int32(*(*uint8)(unsafe.Add(a, uint64(e+8))))
	if sl&2 == 0 {
		bt = ba
		goto R
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[68]) {
		panic(oob{})
	}
	sm = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if sm != 0 {
		bt = ba
		goto R
	}
	sn = 1
	*(*uint8)(unsafe.Add(a, _consts[69])) = uint8(sn)
	i2 = 0
	m.StepsLeft = b - 1
	Fn322(m, 492574, 527, i2, i2)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	pb = *(*int64)(unsafe.Add(a, uint64(e)))
	bt = pb
R:
	if guarded && uint64(bt+8) >= m.MaxMem || !guarded && uint64(bt+8)|(m.MemSize.Load()-uint64(bt+8+8)) >= 1<<48 {
		panic(oob{})
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(bt+8)))
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+8)) >= 1<<48 {
		panic(oob{})
	}
	d5 = *(*int64)(unsafe.Add(a, uint64(d4)))
	if guarded && uint64(d5+104) >= m.MaxMem || !guarded && uint64(d5+104)|(m.MemSize.Load()-uint64(d5+104+8)) >= 1<<48 {
		panic(oob{})
	}
	i3 = *(*int64)(unsafe.Add(a, uint64(d5+104)))
	if i3 == 0 {
		goto k
	}
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+4)) >= 1<<48 {
		panic(oob{})
	}
	so = *(*int32)(unsafe.Add(a, uint64(T)))
	m.StepsLeft = b - 1
	m.T0[i3].(func(*base.Module, int32, int64))(m, so, e)
	a = m.M
	b = m.StepsLeft
k:
	bu = e + 8
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+1)) >= 1<<48 {
		panic(oob{})
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint64(bu))))
	if sp&2 != 0 {
		goto bw
	}
bx:
	bd = e + 24
	if !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+4)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int32)(unsafe.Add(a, uint64(bd)))
	if 2 <= uint32(mI) {
		goto by
	}
bz:
	pt = m.G0
	ey = 48
	o = pt - ey
	m.G0 = o
	if !guarded && uint64(e+ey)|(m.MemSize.Load()-uint64(e+ey+8)) >= 1<<48 {
		panic(oob{})
	}
	ez = *(*int64)(unsafe.Add(a, uint64(e+ey)))
	s0 = *(*int32)(unsafe.Add(a, uint64(e+20)))
	if s0&16 != 0 {
		goto bA
	}
	cB = 320
bB:
	if guarded && uint64(ez+cB) >= m.MaxMem || !guarded && uint64(ez+cB)|(m.MemSize.Load()-uint64(ez+cB+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(ez+cB)))
	jy = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o)+8)) = jy
	*(*int64)(unsafe.Add(a, uint64(o))) = jy
	jz = o + 32
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o)+40)) = jz
	*(*int64)(unsafe.Add(a, uint64(o)+32)) = jz
	*(*int64)(unsafe.Add(a, uint64(o)+24)) = 509
	cC = m.G1
	*(*int64)(unsafe.Add(a, uint64(o)+16)) = cC
	s1 = int32(*(*uint8)(unsafe.Add(a, uint64(e+8))))
	if s1&2 != 0 {
		goto bC
	}
	if guarded && uint64(L+4) >= m.MaxMem || !guarded && uint64(L+4)|(m.MemSize.Load()-uint64(L+4+4)) >= 1<<48 {
		panic(oob{})
	}
	s5 = *(*int32)(unsafe.Add(a, uint64(L+4)))
	h6 = s5
	t = L + 16
bD:
	h7 = -1
	m.StepsLeft = b - 1
	nj = Fn8048(m, e, t)
	a = m.M
	b = m.StepsLeft
	if nj == h7 {
		goto bE
	}
	au = L
	h8 = nj
bF:
	eN = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if guarded && uint64(eN+24) >= m.MaxMem || !guarded && uint64(eN+24)|(m.MemSize.Load()-uint64(eN+24+8)) >= 1<<48 {
		panic(oob{})
	}
	pX = *(*int64)(unsafe.Add(a, uint64(eN+24)))
	if pX&8 != 0 {
		goto bG
	}
	ap = h8 + h6
s:
	m.G0 = o + 48
	if ap == -1 {
		goto bH
	}
	av = *(*int64)(unsafe.Add(a, uint64(e+48)))
	jQ = e + 20
	tC = int32(*(*uint8)(unsafe.Add(a, uint64(jQ))))
	if tC&16 != 0 {
		bi = av
		bH = 328
		goto S
	}
	if guarded && uint64(av+168) >= m.MaxMem || !guarded && uint64(av+168)|(m.MemSize.Load()-uint64(av+168+8)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int64)(unsafe.Add(a, uint64(av+168)))
	if jR&2 == 0 {
		bi = av
		bH = 320
		goto S
	}
	if jR&8 != 0 {
		goto bI
	}
	cO = av + 344
bJ:
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+4)) >= 1<<48 {
		panic(oob{})
	}
	tD = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(cO))), base.Ui32(int32(1))))
	p1 = *(*int64)(unsafe.Add(a, uint64(e+48)))
	tE = int32(*(*uint8)(unsafe.Add(a, uint64(e+20))))
	if tE&16 != 0 {
		goto bK
	}
	jS = 320
bL:
	bi = p1
	bH = jS
S:
	p2 = *(*int64)(unsafe.Add(a, uint64(e+40)))
	if guarded && uint64(bi+bH) >= m.MaxMem || !guarded && uint64(bi+bH)|(m.MemSize.Load()-uint64(bi+bH+8)) >= 1<<48 {
		panic(oob{})
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(bi+bH)))
	if guarded && uint64(eQ+152) >= m.MaxMem || !guarded && uint64(eQ+152)|(m.MemSize.Load()-uint64(eQ+152+8)) >= 1<<48 {
		panic(oob{})
	}
	eR = *(*int64)(unsafe.Add(a, uint64(eQ+152)))
	if guarded && uint64(eR+base.I64_extend_i32_u(ap)<<3) >= m.MaxMem || !guarded && uint64(eR+base.I64_extend_i32_u(ap)<<3)|(m.MemSize.Load()-uint64(eR+base.I64_extend_i32_u(ap)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(eR+base.I64_extend_i32_u(ap)<<3)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	p3 = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = p3
	eS = 16
	if !guarded && uint64(f+eS)|(m.MemSize.Load()-uint64(f+eS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+eS))) = bi
	jT = 8
	*(*int64)(unsafe.Add(a, uint64(f+jT))) = p2
	tF = *(*int32)(unsafe.Add(a, uint64(e+eS)))
	if !guarded && uint64(f+24)|(m.MemSize.Load()-uint64(f+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f+24))) = tF
	nx = *(*int32)(unsafe.Add(a, uint64(jQ)))
	tG = int32(*(*uint8)(unsafe.Add(a, uint64(e+jT))))
	if tG&4 != 0 {
		goto bM
	}
	gh = nx
bN:
	if !guarded && uint64(f+28)|(m.MemSize.Load()-uint64(f+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f+28))) = gh
	tH = *(*int32)(unsafe.Add(a, uint64(e+20)))
	cP = f + 72
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cP))) = cP
	if !guarded && uint64(f+80)|(m.MemSize.Load()-uint64(f+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+80))) = cP
	cQ = 0
	if !guarded && uint64(f+128)|(m.MemSize.Load()-uint64(f+128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+128))) = cQ
	if !guarded && uint64(f+232)|(m.MemSize.Load()-uint64(f+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+232))) = cQ
	*(*int64)(unsafe.Add(a, uint64(f+224))) = cQ
	ia = 0
	*(*uint16)(unsafe.Add(a, uint64(f+116))) = uint16(ia)
	*(*int32)(unsafe.Add(a, uint64(f+112))) = ia
	*(*int64)(unsafe.Add(a, uint64(f+104))) = cQ
	*(*int64)(unsafe.Add(a, uint64(f+88))) = cQ
	*(*int32)(unsafe.Add(a, uint64(f+40))) = ia
	nz = tH & 16
	if nz != 0 {
		goto bO
	}
	nA = -1
bP:
	*(*int32)(unsafe.Add(a, uint64(f+36))) = nA
	if nz != 0 {
		goto bQ
	}
	nB = ap
bR:
	*(*int32)(unsafe.Add(a, uint64(f+32))) = nB
	*(*int32)(unsafe.Add(a, uint64(f+124))) = 1
	if gh&32784 != 16 {
		W = f
		u = ac
		v = ad
		N = ae
		ai = af
		aq = am
		ar = an
		as = ao
		goto d
	}
	nC = *(*int32)(unsafe.Add(a, uint64(f+24)))
	if nC&255 == 2 {
		W = f
		u = ac
		v = ad
		N = ae
		ai = af
		aq = am
		ar = an
		as = ao
		goto d
	}
	if nC&254 == 34 {
		W = f
		u = ac
		v = ad
		N = ae
		ai = af
		aq = am
		ar = an
		as = ao
		goto d
	}
	gR = 0
	*(*int64)(unsafe.Add(a, uint64(f+144))) = gR
	*(*int64)(unsafe.Add(a, uint64(f+136))) = gR
	*(*int32)(unsafe.Add(a, uint64(f+28))) = gh | 32
	jU = f + 152
	*(*int64)(unsafe.Add(a, uint64(jU))) = jU
	eT = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(eT+8) >= m.MaxMem || !guarded && uint64(eT+8)|(m.MemSize.Load()-uint64(eT+8+8)) >= 1<<48 {
		panic(oob{})
	}
	eU = *(*int64)(unsafe.Add(a, uint64(eT+8)))
	if guarded && uint64(eU) >= m.MaxMem || !guarded && uint64(eU)|(m.MemSize.Load()-uint64(eU+8)) >= 1<<48 {
		panic(oob{})
	}
	eV = *(*int64)(unsafe.Add(a, uint64(eU)))
	if guarded && uint64(eV+112) >= m.MaxMem || !guarded && uint64(eV+112)|(m.MemSize.Load()-uint64(eV+112+8)) >= 1<<48 {
		panic(oob{})
	}
	jV = *(*int64)(unsafe.Add(a, uint64(eV+112)))
	if jV == gR {
		W = f
		u = ac
		v = ad
		N = ae
		ai = af
		aq = am
		ar = an
		as = ao
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[jV].(func(*base.Module, int64))(m, f)
	a = m.M
	b = m.StepsLeft
	W = f
	u = ac
	v = ad
	N = ae
	ai = af
	aq = am
	ar = an
	as = ao
d:
	m.G0 = bb + 16
	if W != 0 {
		d = W
		E = u
		y = v
		H = N
		g = ai
		bO = aq
		bP = ar
		bQ = as
		goto g
	}
	if guarded && uint64(v+32) >= m.MaxMem || !guarded && uint64(v+32)|(m.MemSize.Load()-uint64(v+32+8)) >= 1<<48 {
		panic(oob{})
	}
	p4 = *(*int64)(unsafe.Add(a, uint64(v+32)))
	if p4&32768 == 0 {
		goto T
	}
	if !guarded && uint64(v+320)|(m.MemSize.Load()-uint64(v+320+8)) >= 1<<48 {
		panic(oob{})
	}
	jW = *(*int64)(unsafe.Add(a, uint64(v+320)))
	if jW == 0 {
		goto T
	}
	aJ = jW
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	eW = *(*int64)(unsafe.Add(a, uint64(aJ)))
	if guarded && uint64(eW+56) >= m.MaxMem || !guarded && uint64(eW+56)|(m.MemSize.Load()-uint64(eW+56+8)) >= 1<<48 {
		panic(oob{})
	}
	jX = *(*int64)(unsafe.Add(a, uint64(eW+56)))
	if jX != 0 {
		goto bT
	}
bU:
	if !guarded && uint64(aJ+24)|(m.MemSize.Load()-uint64(aJ+24+8)) >= 1<<48 {
		panic(oob{})
	}
	jY = *(*int64)(unsafe.Add(a, uint64(aJ+24)))
	if jY != 0 {
		aJ = jY
		goto bS
	}
T:
	if guarded && uint64(u+18) >= m.MaxMem || !guarded && uint64(u+18)|(m.MemSize.Load()-uint64(u+18+1)) >= 1<<48 {
		panic(oob{})
	}
	tI = int32(*(*uint8)(unsafe.Add(a, uint64(u+18))))
	if tI&32 == 0 {
		jZ = v
		j0 = N
		goto U
	}
	tJ = 12
	if !guarded && uint64(u+26)|(m.MemSize.Load()-uint64(u+26+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u+26))) = uint8(tJ)
	m.StepsLeft = b - 1
	Fn7823(m, u)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn7864(m, v)
	a = m.M
	b = m.StepsLeft
	al = N
e:
	m.G0 = al - -64
	m.StepsLeft = b
	return
i:
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	gm = *(*int64)(unsafe.Add(a, uint64(c - -64)))
	if gm&3 == 0 {
		goto bV
	}
	if gm&2 != 0 {
		goto V
	}
	if guarded && uint64(c+72) >= m.MaxMem || !guarded && uint64(c+72)|(m.MemSize.Load()-uint64(c+72+8)) >= 1<<48 {
		panic(oob{})
	}
	bS = *(*int64)(unsafe.Add(a, uint64(c+72)))
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int64)(unsafe.Add(a, uint64(bS)))
	bT = oa
bW:
	gl++
	if gl&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bT == 0 {
		goto V
	}
	ij = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bS))), base.Ui64(bT), base.Ui64(bT+1)))
	if ij != bT {
		bT = ij
		goto bW
	}
W:
	if guarded && uint64(c+304) >= m.MaxMem || !guarded && uint64(c+304)|(m.MemSize.Load()-uint64(c+304+4)) >= 1<<48 {
		panic(oob{})
	}
	q2 = *(*int32)(unsafe.Add(a, uint64(c+304)))
	if q2 == 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn7864(m, c)
	a = m.M
	b = m.StepsLeft
V:
	kE = 0
	ob = m.G0
	K = ob - 48
	m.G0 = K
	m.StepsLeft = b - 1
	q3 = Fn7862(m, c)
	a = m.M
	b = m.StepsLeft
	if q3 != 0 {
		g2 = kE
		goto X
	}
	gn = c + 720
	a8 = c + 700
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(dD+16) >= m.MaxMem || !guarded && uint64(dD+16)|(m.MemSize.Load()-uint64(dD+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aB = *(*int64)(unsafe.Add(a, uint64(dD+16)))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if q4&32 != 0 {
		goto bZ
	}
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+4)) >= 1<<48 {
		panic(oob{})
	}
	q5 = *(*int32)(unsafe.Add(a, uint64(a8)))
	if q5 == 0 {
		goto Y
	}
	bs = aB + 352
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	od = *(*int64)(unsafe.Add(a, uint64(bs)))
	if od&4 != 0 {
		goto Y
	}
	bU = 0
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(K)+40)) = bU
	*(*int64)(unsafe.Add(a, uint64(K)+32)) = bU
	*(*int64)(unsafe.Add(a, uint64(K)+24)) = bU
	*(*int64)(unsafe.Add(a, uint64(K)+16)) = bU
	*(*int64)(unsafe.Add(a, uint64(K)+8)) = bU
	ik = K + 8
	kF = 0
	m.StepsLeft = b - 1
	Fn1241(m, ik, kF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	oe = Fn1242(m, gn, ik, 2)
	a = m.M
	b = m.StepsLeft
	q6 = *(*int32)(unsafe.Add(a, uint64(a8)))
	if q6 == kF {
		goto t
	}
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = *(*int64)(unsafe.Add(a, uint64(bs)))
	if of&4 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn921(m)
	a = m.M
	b = m.StepsLeft
	q7 = *(*int32)(unsafe.Add(a, uint64(a8)))
	if q7 == 0 {
		goto t
	}
	og = *(*int64)(unsafe.Add(a, uint64(bs)))
	if og&4 != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	oh = Fn1242(m, gn, K+8, 2)
	a = m.M
	b = m.StepsLeft
	q8 = *(*int32)(unsafe.Add(a, uint64(a8)))
	if q8 != 0 {
		goto b0
	}
t:
	m.StepsLeft = b - 1
	Fn1222(m, gn, K+8)
	a = m.M
	b = m.StepsLeft
Y:
	if guarded && uint64(aB+352) >= m.MaxMem || !guarded && uint64(aB+352)|(m.MemSize.Load()-uint64(aB+352+8)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int64)(unsafe.Add(a, uint64(aB+352)))
	if oi&4 != 0 {
		goto Z
	}
	m.StepsLeft = b - 1
	q9 = Fn7862(m, c)
	a = m.M
	b = m.StepsLeft
	if q9 == 0 {
		goto bY
	}
	g2 = kE
X:
	m.G0 = K + 48
	if g2 != 0 {
		al = l
		goto e
	}
bX:
	j = 0
	kI = 1
	goto bd
a7:
	kC = 2
	goto a8
a9:
	if aN&4194559 != 0 {
		goto i
	}
	if kB != 0 {
		goto i
	}
	goto ba
bb:
	if !guarded && uint64(q+24)|(m.MemSize.Load()-uint64(q+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q+24))) = 0
	goto bc
bV:
	kD = m.G2
	m.G2 = 0
	if guarded && uint64(I+12) >= m.MaxMem || !guarded && uint64(I+12)|(m.MemSize.Load()-uint64(I+12+4)) >= 1<<48 {
		panic(oob{})
	}
	dB = int64(*(*uint32)(unsafe.Add(a, uint64(I+12))))
	if guarded && uint64(dB<<3+11969776) >= m.MaxMem || !guarded && uint64(dB<<3+11969776)|(m.MemSize.Load()-uint64(dB<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int64)(unsafe.Add(a, uint64(dB<<3+11969776)))
	bR = n8 + gm
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+8)) >= 1<<48 {
		panic(oob{})
	}
	n9 = *(*int64)(unsafe.Add(a, uint64(bR)))
	*(*int64)(unsafe.Add(a, uint64(bR))) = n9 + 1
	if kD != 1 {
		goto b1
	}
	dC = m.G3
	if guarded && uint64(dC) >= m.MaxMem || !guarded && uint64(dC)|(m.MemSize.Load()-uint64(dC+4)) >= 1<<48 {
		panic(oob{})
	}
	q1 = *(*int32)(unsafe.Add(a, uint64(dC)))
	if q1 != 0 {
		m.StepsLeft = b - 1
		Fn163(m)
		a = m.M
		b = m.StepsLeft
		goto W
	}
b1:
	m.G2 = kD
	goto W
aa:
	if !guarded && uint64(l0+26)|(m.MemSize.Load()-uint64(l0+26+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+26))) = uint8(kG)
	m.StepsLeft = b - 1
	Fn7823(m, l0)
	a = m.M
	b = m.StepsLeft
	g2 = kH
	goto X
b2:
	kG = 10
	kH = -19
	goto aa
Z:
	goto b2
bZ:
	if guarded && uint64(aB+352) >= m.MaxMem || !guarded && uint64(aB+352)|(m.MemSize.Load()-uint64(aB+352+8)) >= 1<<48 {
		panic(oob{})
	}
	oc = *(*int64)(unsafe.Add(a, uint64(aB+352)))
	if oc&4 != 0 {
		goto Z
	}
	kG = 12
	kH = -11
	goto aa
g:
	if guarded && uint64(y+32) >= m.MaxMem || !guarded && uint64(y+32)|(m.MemSize.Load()-uint64(y+32+8)) >= 1<<48 {
		panic(oob{})
	}
	p7 = *(*int64)(unsafe.Add(a, uint64(y+32)))
	if p7&32768 == 0 {
		goto ab
	}
	if !guarded && uint64(y+320)|(m.MemSize.Load()-uint64(y+320+8)) >= 1<<48 {
		panic(oob{})
	}
	j1 = *(*int64)(unsafe.Add(a, uint64(y+320)))
	if j1 == 0 {
		goto ab
	}
	aK = j1
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+8)) >= 1<<48 {
		panic(oob{})
	}
	eY = *(*int64)(unsafe.Add(a, uint64(aK)))
	if guarded && uint64(eY+8) >= m.MaxMem || !guarded && uint64(eY+8)|(m.MemSize.Load()-uint64(eY+8+8)) >= 1<<48 {
		panic(oob{})
	}
	j2 = *(*int64)(unsafe.Add(a, uint64(eY+8)))
	if j2 != 0 {
		goto b4
	}
b5:
	if !guarded && uint64(aK+24)|(m.MemSize.Load()-uint64(aK+24+8)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int64)(unsafe.Add(a, uint64(aK+24)))
	if j3 != 0 {
		aK = j3
		goto b3
	}
ab:
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	tK = *(*int32)(unsafe.Add(a, uint64(H)+4))
	cS = E + 18
	if guarded && uint64(cS) >= m.MaxMem || !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+1)) >= 1<<48 {
		panic(oob{})
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint64(cS))))
	if tL&8 != 0 {
		goto b6
	}
b7:
	if guarded && uint64(d+56) >= m.MaxMem || !guarded && uint64(d+56)|(m.MemSize.Load()-uint64(d+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+56))) = E
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d - -64))) = E
	bj = 48
	if !guarded && uint64(E+40)|(m.MemSize.Load()-uint64(E+40+8)) >= 1<<48 {
		panic(oob{})
	}
	p8 = *(*int64)(unsafe.Add(a, uint64(E+40)))
	if guarded && uint64(d+bj) >= m.MaxMem || !guarded && uint64(d+bj)|(m.MemSize.Load()-uint64(d+bj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+bj))) = p8
	if !guarded && uint64(E+bj)|(m.MemSize.Load()-uint64(E+bj+4)) >= 1<<48 {
		panic(oob{})
	}
	tN = *(*int32)(unsafe.Add(a, uint64(E+bj)))
	if guarded && uint64(d+44) >= m.MaxMem || !guarded && uint64(d+44)|(m.MemSize.Load()-uint64(d+44+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+44))) = tN
	tO = int32(*(*uint8)(unsafe.Add(a, uint64(E+27))))
	if !guarded && uint64(d+114)|(m.MemSize.Load()-uint64(d+114+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d+114))) = uint16(tK)
	if !guarded && uint64(d+118)|(m.MemSize.Load()-uint64(d+118+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+118))) = uint8(tO)
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	bk = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(bk+112) >= m.MaxMem || !guarded && uint64(bk+112)|(m.MemSize.Load()-uint64(bk+112+1)) >= 1<<48 {
		panic(oob{})
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint64(bk+112))))
	if tP&16 == 0 {
		goto h
	}
	tQ = *(*int32)(unsafe.Add(a, uint64(d+24)))
	if tQ&254 == 34 {
		goto b8
	}
b9:
	j4 = d + 28
	tU = *(*int32)(unsafe.Add(a, uint64(j4)))
	*(*int32)(unsafe.Add(a, uint64(j4))) = tU | 256
	aw = m.G1
	if guarded && uint64(aw+1824) >= m.MaxMem || !guarded && uint64(aw+1824)|(m.MemSize.Load()-uint64(aw+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	j5 = *(*int64)(unsafe.Add(a, uint64(aw+1824)))
	if j5 != 0 {
		goto ca
	}
cb:
	m.StepsLeft = b - 1
	p9 = Fn1785(m)
	a = m.M
	b = m.StepsLeft
	gS = p9
ac:
	*(*int64)(unsafe.Add(a, uint64(d+96))) = gS
	j9 = *(*int64)(unsafe.Add(a, uint64(d+56)))
	if j9 != 0 {
		goto cc
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(e0+96) >= m.MaxMem || !guarded && uint64(e0+96)|(m.MemSize.Load()-uint64(e0+96+8)) >= 1<<48 {
		panic(oob{})
	}
	qa = *(*int64)(unsafe.Add(a, uint64(e0+96)))
	cX = qa - -64
cd:
	gT = d + 88
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	qb = *(*int64)(unsafe.Add(a, uint64(cX)))
	*(*int64)(unsafe.Add(a, uint64(gT))) = qb
	qc = *(*int64)(unsafe.Add(a, uint64(gT)))
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	gU = *(*int64)(unsafe.Add(a, _consts[3]))
	J = qc
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = J + 40
	if guarded && uint64(cY) >= m.MaxMem || !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	e1 = *(*int64)(unsafe.Add(a, uint64(cY)))
	if 0 <= e1-gU {
		goto A
	}
	qd = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(cY))), base.Ui64(e1), base.Ui64(gU)))
	if qd != e1 {
		goto A
	}
	m.StepsLeft = b - 1
	tX = Fn8081(m, J)
	a = m.M
	b = m.StepsLeft
	if tX == 0 {
		goto A
	}
	if guarded && uint64(J+32) >= m.MaxMem || !guarded && uint64(J+32)|(m.MemSize.Load()-uint64(J+32+8)) >= 1<<48 {
		panic(oob{})
	}
	qe = *(*int64)(unsafe.Add(a, uint64(J+32)))
	e2 = m.G1
	if guarded && uint64(e2+12) >= m.MaxMem || !guarded && uint64(e2+12)|(m.MemSize.Load()-uint64(e2+12+4)) >= 1<<48 {
		panic(oob{})
	}
	e3 = int64(*(*uint32)(unsafe.Add(a, uint64(e2+12))))
	if guarded && uint64(e3<<3+11969776) >= m.MaxMem || !guarded && uint64(e3<<3+11969776)|(m.MemSize.Load()-uint64(e3<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qf = *(*int64)(unsafe.Add(a, uint64(e3<<3+11969776)))
	cZ = qe + qf + 128
	if guarded && uint64(cZ) >= m.MaxMem || !guarded && uint64(cZ)|(m.MemSize.Load()-uint64(cZ+8)) >= 1<<48 {
		panic(oob{})
	}
	qg = *(*int64)(unsafe.Add(a, uint64(cZ)))
	*(*int64)(unsafe.Add(a, uint64(cZ))) = qg + (gU - e1)
A:
	if !guarded && uint64(J+48)|(m.MemSize.Load()-uint64(J+48+4)) >= 1<<48 {
		panic(oob{})
	}
	tY = *(*int32)(unsafe.Add(a, uint64(J+48)))
	if tY&255 != 0 {
		goto cf
	}
	qi = int64(*(*uint32)(unsafe.Add(a, uint64(d+24))))
	ka = 1
	c0 = 3
	a0 = qi & ka << (uint(c0) % 64)
	c1 = aw + 12
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+4)) >= 1<<48 {
		panic(oob{})
	}
	e5 = int64(*(*uint32)(unsafe.Add(a, uint64(c1))))
	if guarded && uint64(e5<<(uint(c0)%64)+11969776) >= m.MaxMem || !guarded && uint64(e5<<(uint(c0)%64)+11969776)|(m.MemSize.Load()-uint64(e5<<(uint(c0)%64)+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(e5<<(uint(c0)%64)+11969776)))
	aj = *(*int64)(unsafe.Add(a, uint64(gT)))
	if guarded && uint64(aj+32) >= m.MaxMem || !guarded && uint64(aj+32)|(m.MemSize.Load()-uint64(aj+32+8)) >= 1<<48 {
		panic(oob{})
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(aj+32)))
	if guarded && uint64(a0+(e6+e7)+136) >= m.MaxMem || !guarded && uint64(a0+(e6+e7)+136)|(m.MemSize.Load()-uint64(a0+(e6+e7)+136+8)) >= 1<<48 {
		panic(oob{})
	}
	qj = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(a0+(e6+e7)+136))), base.Ui64(ka)))
	if !guarded && uint64(aj+48)|(m.MemSize.Load()-uint64(aj+48+4)) >= 1<<48 {
		panic(oob{})
	}
	tZ = *(*int32)(unsafe.Add(a, uint64(aj+48)))
	if tZ&255 != 0 {
		goto cg
	}
h:
	t0 = int32(*(*uint8)(unsafe.Add(a, uint64(cS))))
	if t0&6 != 0 {
		goto ch
	}
ci:
	if bQ == 0 {
		goto cj
	}
	ay = *(*int64)(unsafe.Add(a, uint64(d+16)))
	uy = int32(*(*uint8)(unsafe.Add(a, uint64(d+28))))
	if uy&32 == 0 {
		goto ck
	}
cl:
	nU = 0
	m.StepsLeft = b - 1
	Fn8002(m, d, nU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	uB = Fn8004(m, ay)
	a = m.M
	b = m.StepsLeft
	if uB == nU {
		goto cm
	}
cn:
	m.StepsLeft = b - 1
	Fn8005(m, ay, 0)
	a = m.M
	b = m.StepsLeft
	al = H
	goto e
co:
	cR = q + 16
	if guarded && uint64(cR) >= m.MaxMem || !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+8)) >= 1<<48 {
		panic(oob{})
	}
	p5 = *(*int64)(unsafe.Add(a, uint64(cR)))
	if guarded && uint64(j+72) >= m.MaxMem || !guarded && uint64(j+72)|(m.MemSize.Load()-uint64(j+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+72))) = p5
	*(*int64)(unsafe.Add(a, uint64(cR))) = j
	eX = q + 24
	if !guarded && uint64(eX)|(m.MemSize.Load()-uint64(eX+8)) >= 1<<48 {
		panic(oob{})
	}
	p6 = *(*int64)(unsafe.Add(a, uint64(eX)))
	if p6 != 0 {
		al = l
		goto e
	}
	*(*int64)(unsafe.Add(a, uint64(eX))) = j
	al = l
	goto e
U:
	m.StepsLeft = b - 1
	Fn7864(m, jZ)
	a = m.M
	b = m.StepsLeft
	al = j0
	goto e
q:
	if j != 0 {
		goto co
	}
	jZ = c
	j0 = l
	goto U
p:
	*(*uint8)(unsafe.Add(a, uint64(l0+26))) = uint8(gi)
	m.StepsLeft = b - 1
	Fn7823(m, l0)
	a = m.M
	b = m.StepsLeft
	goto q
be:
	kN = 1
	if guarded && uint64(c+113) >= m.MaxMem || !guarded && uint64(c+113)|(m.MemSize.Load()-uint64(c+113+1)) >= 1<<48 {
		panic(oob{})
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint64(c+113))))
	if rb&2 == 0 {
		gi = kN
		goto p
	}
	if !guarded && uint64(c+768)|(m.MemSize.Load()-uint64(c+768+8)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int64)(unsafe.Add(a, uint64(c+768)))
	if guarded && uint64(dE+48) >= m.MaxMem || !guarded && uint64(dE+48)|(m.MemSize.Load()-uint64(dE+48+4)) >= 1<<48 {
		panic(oob{})
	}
	rc = *(*int32)(unsafe.Add(a, uint64(dE+48)))
	if rc == 0 {
		gi = kN
		goto p
	}
	goto bf
bj:
	rT = *(*int32)(unsafe.Add(a, uint64(c+168)))
	if guarded && uint64(c+164) >= m.MaxMem || !guarded && uint64(c+164)|(m.MemSize.Load()-uint64(c+164+4)) >= 1<<48 {
		panic(oob{})
	}
	rU = *(*int32)(unsafe.Add(a, uint64(c+164)))
	hP = *(*int32)(unsafe.Add(a, uint64(l0+16)))
	if hP&134217728 != 0 {
		goto cp
	}
	if hP&255 == 9 {
		goto cq
	}
	iL = 36
cr:
	b3 = iL
cs:
	iM = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(r+b3) >= m.MaxMem || !guarded && uint64(r+b3)|(m.MemSize.Load()-uint64(r+b3+4)) >= 1<<48 {
		panic(oob{})
	}
	mt = *(*int32)(unsafe.Add(a, uint64(r+b3)))
	if guarded && uint64(c+144) >= m.MaxMem || !guarded && uint64(c+144)|(m.MemSize.Load()-uint64(c+144+4)) >= 1<<48 {
		panic(oob{})
	}
	mu = *(*int32)(unsafe.Add(a, uint64(c+144)))
	if mu == 0 {
		iO = iM
		hR = mt
		goto ct
	}
	dL = iM
	hQ = mt
	f5 = mu
cu:
	gw = base.I64_extend_i32_u(f5)
	iN = gw - 1
	if uint64(gw^iN) <= uint64(iN) {
		goto cv
	}
	mv = base.I32_wrap_i64(dL) & (f5 - 1)
cw:
	mw = f5 - mv
	if uint32(hQ) < uint32(mw) {
		goto cx
	}
	mx = mw
cy:
	iO = dL
	hR = mx
ct:
	hS = 0
	if guarded && uint64(w+-60) >= m.MaxMem || !guarded && uint64(w+-60)|(m.MemSize.Load()-uint64(w+-60+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(w+-60))) = hS
	my = 9
	mz = int32(uint32(rU) >> (uint(my) % 32))
	hT = base.I32_wrap_i64(iO) & (mz - 1)
	mA = (hT + hR) & (hS - mz)
	if uint32(hT) < uint32(mA) {
		goto cz
	}
	f6 = hR & (hS - int32(uint32(rT)>>(uint(my)%32)))
cA:
	if f6 == 0 {
		gy = l0
		goto ad
	}
	rW = *(*int32)(unsafe.Add(a, uint64(l0+48)))
	if uint32(int32(uint32(rW)>>9)) <= uint32(f6) {
		gy = l0
		goto ad
	}
	iP = 0
	dM = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(dM+16) >= m.MaxMem || !guarded && uint64(dM+16)|(m.MemSize.Load()-uint64(dM+16+8)) >= 1<<48 {
		panic(oob{})
	}
	oG = *(*int64)(unsafe.Add(a, uint64(dM+16)))
	m.StepsLeft = b - 1
	gx = Fn7969(m, l0, f6, oG+96)
	a = m.M
	b = m.StepsLeft
	if gx == iP {
		iQ = iP
		goto cB
	}
	b4 = gx + 16
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+4)) >= 1<<48 {
		panic(oob{})
	}
	rX = *(*int32)(unsafe.Add(a, uint64(b4)))
	*(*int32)(unsafe.Add(a, uint64(b4))) = rX | 16384
	gy = gx
ad:
	iQ = gy
cB:
	i = iQ
	goto j
bh:
	rM = int32(*(*uint8)(unsafe.Add(a, uint64(l0+16))))
	if rM == 5 {
		goto cC
	}
	b0 = 72
cD:
	if guarded && uint64(r+b0) >= m.MaxMem || !guarded && uint64(r+b0)|(m.MemSize.Load()-uint64(r+b0+4)) >= 1<<48 {
		panic(oob{})
	}
	ml = *(*int32)(unsafe.Add(a, uint64(r+b0)))
	if guarded && uint64(w+-60) >= m.MaxMem || !guarded && uint64(w+-60)|(m.MemSize.Load()-uint64(w+-60+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(w+-60))) = 1
	rN = *(*int32)(unsafe.Add(a, uint64(c+168)))
	mm = int32(uint32(0-rN) >> 9)
	if uint32(ml) < uint32(mm) {
		goto cE
	}
	f2 = mm
cF:
	mn = 1
	if !guarded && uint64(c+224)|(m.MemSize.Load()-uint64(c+224+4)) >= 1<<48 {
		panic(oob{})
	}
	rO = *(*int32)(unsafe.Add(a, uint64(c+224)))
	mo = int32(uint32(rO) >> 9)
	if uint32(mo) <= uint32(mn) {
		goto cG
	}
	f3 = mo
cH:
	mp = base.I32_rem_u_s(f2, f3)
	if f2 == mp {
		dK = l0
		goto B
	}
	f4 = f2 - mp
	rP = *(*int32)(unsafe.Add(a, uint64(l0+48)))
	if uint32(int32(uint32(rP)>>9)) <= uint32(f4) {
		dK = l0
		goto B
	}
	iH = base.I64_extend_i32_u(f4)
	oC = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if !guarded && uint64(c+228)|(m.MemSize.Load()-uint64(c+228+4)) >= 1<<48 {
		panic(oob{})
	}
	rQ = *(*int32)(unsafe.Add(a, uint64(c+228)))
	rR = base.I32_rem_u_s(int32(uint32(rQ)>>9), f3)
	iI = base.I64_rem_u_s(iH+oC-base.I64_extend_i32_u(rR), base.I64_extend_i32_u(f3))
	if uint64(iI) < uint64(iH) {
		goto cI
	}
	hN = 0
cJ:
	hO = f4 - hN
	if hO < 0 {
		goto cK
	}
	if f4 == hN {
		dK = l0
		goto B
	}
	iJ = 0
	dJ = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(dJ+16) >= m.MaxMem || !guarded && uint64(dJ+16)|(m.MemSize.Load()-uint64(dJ+16+8)) >= 1<<48 {
		panic(oob{})
	}
	oD = *(*int64)(unsafe.Add(a, uint64(dJ+16)))
	m.StepsLeft = b - 1
	gu = Fn7969(m, l0, hO, oD+96)
	a = m.M
	b = m.StepsLeft
	if gu == iJ {
		gv = iJ
		goto ae
	}
	b1 = gu + 16
	if guarded && uint64(b1) >= m.MaxMem || !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+4)) >= 1<<48 {
		panic(oob{})
	}
	rS = *(*int32)(unsafe.Add(a, uint64(b1)))
	*(*int32)(unsafe.Add(a, uint64(b1))) = rS | 16384
	dK = gu
B:
	gv = dK
ae:
	i = gv
	goto j
bi:
	R = w + -60
	if !guarded && uint64(c+220)|(m.MemSize.Load()-uint64(c+220+4)) >= 1<<48 {
		panic(oob{})
	}
	rx = *(*int32)(unsafe.Add(a, uint64(c+220)))
	lF = rx << 9
	if !guarded && uint64(c+288)|(m.MemSize.Load()-uint64(c+288+4)) >= 1<<48 {
		panic(oob{})
	}
	ry = *(*int32)(unsafe.Add(a, uint64(c+288)))
	bM = 0
	ov = m.G0
	aF = ov - 16
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aF)+8)) = bM
	*(*int32)(unsafe.Add(a, uint64(aF)+4)) = bM
	lG = *(*int32)(unsafe.Add(a, uint64(l0+48)))
	if lG == bM {
		goto cL
	}
	rz = *(*int32)(unsafe.Add(a, uint64(c+288)))
	ow = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if !guarded && uint64(l0+52)|(m.MemSize.Load()-uint64(l0+52+4)) >= 1<<48 {
		panic(oob{})
	}
	rA = *(*int32)(unsafe.Add(a, uint64(l0+52)))
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+4)) >= 1<<48 {
		panic(oob{})
	}
	rB = *(*int32)(unsafe.Add(a, uint64(l0+56)))
	if !guarded && m.MemSize.Load() < uint64(_consts[70]) {
		panic(oob{})
	}
	ox = *(*int64)(unsafe.Add(a, _consts[71]))
	bZ = c + 128
	aQ = bM
	lI = 1
	dn = bM
	a5 = bM
	fQ = lG
	fR = rA
	do = rB
	aG = 8
	aH = 12
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = -22
	S = ow + base.I64_extend_i32_u(fR)<<4
	if guarded && uint64(S+12) >= m.MaxMem || !guarded && uint64(S+12)|(m.MemSize.Load()-uint64(S+12+4)) >= 1<<48 {
		panic(oob{})
	}
	rC = *(*int32)(unsafe.Add(a, uint64(S+12)))
	br = rC + do
	if guarded && uint64(S+8) >= m.MaxMem || !guarded && uint64(S+8)|(m.MemSize.Load()-uint64(S+8+4)) >= 1<<48 {
		panic(oob{})
	}
	hs = *(*int32)(unsafe.Add(a, uint64(S+8)))
	lK = hs - do
	if uint32(lK) < uint32(fQ) {
		goto cN
	}
	aA = fQ
cO:
	if br&rz|aA&ry != 0 {
		dr = lJ
		goto u
	}
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	oy = *(*int64)(unsafe.Add(a, uint64(S)))
	if lI&1 == 0 {
		goto cP
	}
	aR = dn
cQ:
	ht = int32(*(*uint16)(unsafe.Add(a, uint64(c+268))))
	if uint32(ht) <= uint32(aQ) {
		goto C
	}
	lN = a5 + aA
	if uint32(lF) < uint32(lN) {
		goto C
	}
	if guarded && uint64(c+160) >= m.MaxMem || !guarded && uint64(c+160)|(m.MemSize.Load()-uint64(c+160+4)) >= 1<<48 {
		panic(oob{})
	}
	rH = *(*int32)(unsafe.Add(a, uint64(c+160)))
	if uint32(rH) < uint32(br+aA) {
		goto C
	}
	hG = aQ + 1
	l4 = lN
cR:
	*(*int32)(unsafe.Add(a, uint64(aF)+4)) = br
	*(*int32)(unsafe.Add(a, uint64(aF)+8)) = aA
	l5 = int32(*(*uint8)(unsafe.Add(a, uint64(l0+16))))
	if int32(1)<<(uint(l5)%32)&552 != 0 {
		goto cS
	}
	l6 = 0
cT:
	if l6 == 0 {
		goto cU
	}
	l8 = fR
	l9 = do
cV:
	ma = fQ - aA
	if ma != 0 {
		aQ = hG
		lI = 0
		dn = aR
		a5 = l4
		fQ = ma
		fR = l8
		do = l9
		aG = aF + 8
		aH = aF + 4
		goto cM
	}
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(R))) = hG
	mb = 0
	if aR == mb {
		hL = mb
		goto af
	}
	mc = aR & 65535
	if mc != 0 {
		goto cW
	}
	fY = aR >> 16
cX:
	md = fY & 255
	if md != 0 {
		goto cY
	}
	fZ = fY >> 8
cZ:
	me = fZ & 15
	if me != 0 {
		goto c0
	}
	f0 = fZ >> 4
c1:
	mf = f0 & 3
	if mf != 0 {
		goto c2
	}
	mg = int32(uint32(f0) >> 2)
c3:
	mh = 1
	if mc != 0 {
		goto c4
	}
	hI = 17
c5:
	if md != 0 {
		goto c6
	}
	hJ = hI | 8
c7:
	if me != 0 {
		goto c8
	}
	hK = hJ | 4
c9:
	if mf != 0 {
		goto da
	}
	mi = hK | 2
db:
	hL = (mg^-1)&mh + mi
af:
	*(*uint8)(unsafe.Add(a, uint64(l0+27))) = uint8(hL)
	dr = 0
u:
	f1 = dr
dc:
	if 0 < f1 {
		goto dd
	}
	if 0 <= f1 {
		iG = l0
		goto de
	}
	hM = f1
ag:
	switch hM + 121 {
	case 0:
		goto df
	default:
	case 11:
		goto dg
	case 12:
		goto dh
	case 26:
		goto di
	case 37:
		goto dj
	case 43:
		goto dk
	case 46:
		goto dl
	case 54:
		goto dm
	case 59:
		goto dn
	case 60:
		goto do
	case 69:
		goto dp
	case 93:
		goto dq
	case 99:
		goto dr
	case 102:
		goto ds
	case 105:
		goto dt
	case 109:
		goto du
	case 110:
		goto dv
	case 121:
		mk = 0
		goto ah
	}
	B = 10
a:
	*(*uint8)(unsafe.Add(a, uint64(l0+26))) = uint8(B)
	m.StepsLeft = b - 1
	Fn7823(m, l0)
	a = m.M
	b = m.StepsLeft
	iG = 0
de:
	i = iG
	goto j
bg:
	if guarded && uint64(c+144) >= m.MaxMem || !guarded && uint64(c+144)|(m.MemSize.Load()-uint64(c+144+4)) >= 1<<48 {
		panic(oob{})
	}
	rd = *(*int32)(unsafe.Add(a, uint64(c+144)))
	if rd != 0 {
		goto v
	}
	il = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if il == 0 {
		goto v
	}
	if !guarded && uint64(l0+52)|(m.MemSize.Load()-uint64(l0+52+4)) >= 1<<48 {
		panic(oob{})
	}
	ok = int64(*(*uint32)(unsafe.Add(a, uint64(l0+52))))
	a9 = il + ok<<4
	if guarded && uint64(a9+8) >= m.MaxMem || !guarded && uint64(a9+8)|(m.MemSize.Load()-uint64(a9+8+4)) >= 1<<48 {
		panic(oob{})
	}
	g3 = *(*int32)(unsafe.Add(a, uint64(a9+8)))
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+4)) >= 1<<48 {
		panic(oob{})
	}
	re = *(*int32)(unsafe.Add(a, uint64(l0+56)))
	if uint32(g3-re) < uint32(kK) {
		goto v
	}
	if !guarded && uint64(c+288)|(m.MemSize.Load()-uint64(c+288+4)) >= 1<<48 {
		panic(oob{})
	}
	rf = *(*int32)(unsafe.Add(a, uint64(c+288)))
	if !guarded && uint64(a9+12)|(m.MemSize.Load()-uint64(a9+12+4)) >= 1<<48 {
		panic(oob{})
	}
	kO = *(*int32)(unsafe.Add(a, uint64(a9+12)))
	if rf&(kO|g3) != 0 {
		goto v
	}
	rg = *(*int32)(unsafe.Add(a, uint64(c+160)))
	if uint32(g3+kO) <= uint32(rg) {
		goto dw
	}
v:
	rh = *(*int32)(unsafe.Add(a, uint64(c+168)))
	ri = *(*int32)(unsafe.Add(a, uint64(c+164)))
	P = w + -60
	g4 = *(*int32)(unsafe.Add(a, uint64(l0+16)))
	if g4&134217728 != 0 {
		goto dx
	}
	if g4&255 == 9 {
		goto dy
	}
	in = 36
dz:
	bW = in
dA:
	io = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(r+bW) >= m.MaxMem || !guarded && uint64(r+bW)|(m.MemSize.Load()-uint64(r+bW+4)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int32)(unsafe.Add(a, uint64(r+bW)))
	kS = *(*int32)(unsafe.Add(a, uint64(c+144)))
	if kS == 0 {
		iq = io
		g6 = kR
		goto dB
	}
	dF = io
	g5 = kR
	fE = kS
dC:
	gp = base.I64_extend_i32_u(fE)
	ip = gp - 1
	if uint64(gp^ip) <= uint64(ip) {
		goto dD
	}
	kT = base.I32_wrap_i64(dF) & (fE - 1)
dE:
	kU = fE - kT
	if uint32(g5) < uint32(kU) {
		goto dF
	}
	kV = kU
dG:
	iq = dF
	g6 = kV
dB:
	kW = 9
	kX = int32(uint32(ri) >> (uint(kW) % 32))
	g7 = base.I32_wrap_i64(iq) & (kX - 1)
	kY = 0
	kZ = (g6 + g7) & (kY - kX)
	if uint32(g7) < uint32(kZ) {
		goto dH
	}
	k0 = g6 & (kY - int32(uint32(rh)>>(uint(kW)%32)))
dI:
	k1 = k0 << 9
	if !guarded && uint64(c+288)|(m.MemSize.Load()-uint64(c+288+4)) >= 1<<48 {
		panic(oob{})
	}
	rk = *(*int32)(unsafe.Add(a, uint64(c+288)))
	bL = 0
	on = m.G0
	aC = on - 16
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aC)+8)) = bL
	*(*int32)(unsafe.Add(a, uint64(aC)+4)) = bL
	k2 = *(*int32)(unsafe.Add(a, uint64(l0+48)))
	if k2 == bL {
		goto dJ
	}
	rl = *(*int32)(unsafe.Add(a, uint64(c+288)))
	oo = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if !guarded && uint64(l0+52)|(m.MemSize.Load()-uint64(l0+52+4)) >= 1<<48 {
		panic(oob{})
	}
	rm = *(*int32)(unsafe.Add(a, uint64(l0+52)))
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+4)) >= 1<<48 {
		panic(oob{})
	}
	rn = *(*int32)(unsafe.Add(a, uint64(l0+56)))
	if !guarded && m.MemSize.Load() < uint64(_consts[70]) {
		panic(oob{})
	}
	op = *(*int64)(unsafe.Add(a, _consts[71]))
	bX = c + 128
	aO = bL
	k4 = 1
	dh = bL
	a3 = bL
	fF = k2
	fG = rm
	di = rn
	aD = 8
	aE = 12
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k5 = -22
	Q = oo + base.I64_extend_i32_u(fG)<<4
	if guarded && uint64(Q+12) >= m.MaxMem || !guarded && uint64(Q+12)|(m.MemSize.Load()-uint64(Q+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ro = *(*int32)(unsafe.Add(a, uint64(Q+12)))
	bq = ro + di
	if guarded && uint64(Q+8) >= m.MaxMem || !guarded && uint64(Q+8)|(m.MemSize.Load()-uint64(Q+8+4)) >= 1<<48 {
		panic(oob{})
	}
	g8 = *(*int32)(unsafe.Add(a, uint64(Q+8)))
	k6 = g8 - di
	if uint32(k6) < uint32(fF) {
		goto dL
	}
	az = fF
dM:
	if bq&rl|az&rk != 0 {
		dl = k5
		goto w
	}
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	oq = *(*int64)(unsafe.Add(a, uint64(Q)))
	if k4&1 == 0 {
		goto dN
	}
	aP = dh
dO:
	g9 = int32(*(*uint16)(unsafe.Add(a, uint64(c+268))))
	if uint32(g9) <= uint32(aO) {
		goto D
	}
	k9 = a3 + az
	if uint32(k1) < uint32(k9) {
		goto D
	}
	rt = *(*int32)(unsafe.Add(a, uint64(c+160)))
	if uint32(rt) < uint32(bq+az) {
		goto D
	}
	hm = aO + 1
	lp = k9
dP:
	*(*int32)(unsafe.Add(a, uint64(aC)+4)) = bq
	*(*int32)(unsafe.Add(a, uint64(aC)+8)) = az
	lq = int32(*(*uint8)(unsafe.Add(a, uint64(l0+16))))
	if int32(1)<<(uint(lq)%32)&552 != 0 {
		goto dQ
	}
	lr = 0
dR:
	if lr == 0 {
		goto dS
	}
	lt = fG
	lu = di
dT:
	lv = fF - az
	if lv != 0 {
		aO = hm
		k4 = 0
		dh = aP
		a3 = lp
		fF = lv
		fG = lt
		di = lu
		aD = aC + 8
		aE = aC + 4
		goto dK
	}
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(P))) = hm
	lw = 0
	if aP == lw {
		hr = lw
		goto ai
	}
	lx = aP & 65535
	if lx != 0 {
		goto dU
	}
	fN = aP >> 16
dV:
	ly = fN & 255
	if ly != 0 {
		goto dW
	}
	fO = fN >> 8
dX:
	lz = fO & 15
	if lz != 0 {
		goto dY
	}
	fP = fO >> 4
dZ:
	lA = fP & 3
	if lA != 0 {
		goto d0
	}
	lB = int32(uint32(fP) >> 2)
d1:
	lC = 1
	if lx != 0 {
		goto d2
	}
	ho = 17
d3:
	if ly != 0 {
		goto d4
	}
	hp = ho | 8
d5:
	if lz != 0 {
		goto d6
	}
	hq = hp | 4
d7:
	if lA != 0 {
		goto d8
	}
	lD = hq | 2
d9:
	hr = (lB^-1)&lC + lD
ai:
	*(*uint8)(unsafe.Add(a, uint64(l0+27))) = uint8(hr)
	dl = 0
w:
	dm = dl
ea:
	if dm < 0 {
		goto eb
	}
	if dm != 0 {
		goto ec
	}
	iy = l0
ed:
	gs = iy
aj:
	i = gs
	goto j
dw:
	*(*int32)(unsafe.Add(a, uint64(l)+4)) = 1
	i = l0
	goto j
dx:
	kP = g4 & 255
	if kP == 9 {
		goto ee
	}
	im = 128
ef:
	if !guarded && uint64(c+248)|(m.MemSize.Load()-uint64(c+248+4)) >= 1<<48 {
		panic(oob{})
	}
	kQ = *(*int32)(unsafe.Add(a, uint64(c+248)))
	if kQ == 0 {
		bW = im
		goto dA
	}
	ol = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if kP == 9 {
		goto eg
	}
	bV = 128
eh:
	if guarded && uint64(r+bV) >= m.MaxMem || !guarded && uint64(r+bV)|(m.MemSize.Load()-uint64(r+bV+4)) >= 1<<48 {
		panic(oob{})
	}
	rj = *(*int32)(unsafe.Add(a, uint64(r+bV)))
	dF = ol
	g5 = rj
	fE = kQ
	goto dC
ee:
	im = 88
	goto ef
eg:
	bV = 88
	goto eh
dy:
	in = 88
	goto dz
dD:
	om = base.I64_rem_u_s(dF, gp)
	kT = base.I32_wrap_i64(om)
	goto dE
dF:
	kV = g5
	goto dG
dH:
	k0 = kZ - g7
	goto dI
dJ:
	k3 = 0
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(P))) = k3
	hr = k3
	goto ai
dL:
	az = k6
	goto dM
l:
	lc = *(*int32)(unsafe.Add(a, uint64(l0+16)))
	if lc&134217728 != 0 {
		dl = k5
		goto w
	}
	if lc&2097152 != 0 {
		dl = -11
		goto w
	}
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(P))) = dk
	ld = *(*int32)(unsafe.Add(a, uint64(l0+16)))
	if ld&1 != 0 {
		goto ei
	}
ej:
	ru = *(*int32)(unsafe.Add(a, uint64(c+168)))
	lf = ru
ek:
	hi = 0
	lg = dj & (hi - lf)
	if lg == hi {
		dl = -22
		goto w
	}
	*(*int32)(unsafe.Add(a, uint64(l0+16))) = ld & -4194305
	if a4 != 0 {
		goto el
	}
	lo = hi
em:
	*(*uint8)(unsafe.Add(a, uint64(l0+27))) = uint8(lo)
	dm = int32(uint32(lg) >> 9)
	goto ea
dN:
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	gq = *(*int64)(unsafe.Add(a, uint64(bX)))
	if gq == 0 {
		goto en
	}
	if gq&base.I64_extend_i32_u(bq) != 0 {
		goto eo
	}
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+4)) >= 1<<48 {
		panic(oob{})
	}
	rr = *(*int32)(unsafe.Add(a, uint64(aD)))
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+4)) >= 1<<48 {
		panic(oob{})
	}
	rs = *(*int32)(unsafe.Add(a, uint64(aE)))
	k7 = rr + rs
	if gq&base.I64_extend_i32_u(k7) == 0 {
		k8 = k7
		goto ak
	}
	a4 = dh
	dj = a3
	dk = aO
	goto l
ak:
	aP = k8 | dh | bq
	goto dO
en:
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+4)) >= 1<<48 {
		panic(oob{})
	}
	rp = *(*int32)(unsafe.Add(a, uint64(aD)))
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+4)) >= 1<<48 {
		panic(oob{})
	}
	rq = *(*int32)(unsafe.Add(a, uint64(aE)))
	k8 = rp + rq
	goto ak
eo:
	a4 = dh
	dj = a3
	dk = aO
	goto l
D:
	ha = k1 - a3
	if uint32(az) < uint32(ha) {
		goto ep
	}
	hb = ha
eq:
	if hb == 0 {
		hg = aO
		hh = a3
		goto al
	}
	if uint32(g9) < uint32(aO) {
		goto er
	}
	hc = g9
es:
	fH = hb
	hd = aO
	fI = 0
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hd == hc {
		goto eu
	}
	if guarded && uint64(c+120) >= m.MaxMem || !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+8)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int64)(unsafe.Add(a, uint64(c+120)))
	ir = or & (base.I64_extend_i32_u(bq) + (oq-op)<<6 + base.I64_extend_i32_u(fI) ^ -1)
	os = int64(*(*uint32)(unsafe.Add(a, uint64(c+156))))
	is = os - 1
	if uint64(ir) < uint64(is) {
		goto ev
	}
	it = is
ew:
	dG = it + 1
	if 4294967295 <= uint64(dG) {
		goto ex
	}
	iu = dG
ey:
	la = fH - base.I32_wrap_i64(iu)
	if uint32(la) <= uint32(fH) {
		goto ez
	}
	fJ = 0
eA:
	he = hd + 1
	ot = *(*int64)(unsafe.Add(a, uint64(bX)))
	iv = base.I64_extend_i32_u(fH)
	if uint64(dG) < uint64(iv) {
		goto eB
	}
	iw = iv
eC:
	hf = fI + base.I32_wrap_i64(iw)
	if ot&base.I64_extend_i32_u(hf+bq) == 0 {
		goto eD
	}
eE:
	lb = hf + a3
	if fJ == 0 {
		hg = he
		hh = lb
		goto al
	}
	a4 = aP
	dj = lb
	dk = he
	goto l
al:
	if uint32(az) <= uint32(ha) {
		hm = hg
		lp = hh
		goto dP
	}
	a4 = aP
	dj = hh
	dk = hg
	goto l
ep:
	hb = az
	goto eq
er:
	hc = aO
	goto es
eu:
	a4 = aP
	dj = fI + a3
	dk = hc
	goto l
ev:
	it = ir
	goto ew
ex:
	iu = 4294967295
	goto ey
ez:
	fJ = la
	goto eA
eB:
	iw = dG
	goto eC
eD:
	if fJ != 0 {
		fH = fJ
		hd = he
		fI = hf
		goto et
	}
	goto eE
ei:
	le = *(*int32)(unsafe.Add(a, uint64(c+232)))
	if le != 0 {
		lf = le
		goto ek
	}
	goto ej
el:
	lh = a4 & 65535
	if lh != 0 {
		goto eF
	}
	fK = a4 >> 16
eG:
	li = fK & 255
	if li != 0 {
		goto eH
	}
	fL = fK >> 8
eI:
	lj = fL & 15
	if lj != 0 {
		goto eJ
	}
	fM = fL >> 4
eK:
	lk = fM & 3
	if lk != 0 {
		goto eL
	}
	ll = int32(uint32(fM) >> 2)
eM:
	lm = 1
	if lh != 0 {
		goto eN
	}
	hj = 17
eO:
	if li != 0 {
		goto eP
	}
	hk = hj | 8
eQ:
	if lj != 0 {
		goto eR
	}
	hl = hk | 4
eS:
	if lk != 0 {
		goto eT
	}
	ln = hl | 2
eU:
	lo = (ll^-1)&lm + ln
	goto em
eF:
	fK = a4
	goto eG
eH:
	fL = fK
	goto eI
eJ:
	fM = fL
	goto eK
eL:
	ll = fM
	goto eM
eN:
	hj = lm
	goto eO
eP:
	hk = hj
	goto eQ
eR:
	hl = hk
	goto eS
eT:
	ln = hl
	goto eU
dQ:
	lr = base.B2i32(uint32(lq) <= 9)
	goto dR
dS:
	hn = az + di
	rv = base.B2i32(hn == g8)
	if hn == g8 {
		goto eV
	}
	ls = hn
eW:
	lt = rv + fG
	lu = ls
	goto dT
eV:
	ls = 0
	goto eW
dU:
	fN = aP
	goto dV
dW:
	fO = fN
	goto dX
dY:
	fP = fO
	goto dZ
d0:
	lB = fP
	goto d1
d2:
	ho = lC
	goto d3
d4:
	hp = ho
	goto d5
d6:
	hq = hp
	goto d7
d8:
	lD = hq
	goto d9
eb:
	switch dm + 121 {
	case 0:
		goto eX
	default:
	case 11:
		goto eY
	case 12:
		goto eZ
	case 26:
		goto e0
	case 37:
		goto e1
	case 43:
		goto e2
	case 46:
		goto e3
	case 54:
		goto e4
	case 59:
		goto e5
	case 60:
		goto e6
	case 69:
		goto e7
	case 93:
		goto e8
	case 99:
		goto e9
	case 102:
		goto fa
	case 105:
		goto fb
	case 109:
		goto fc
	case 110:
		goto fd
	case 121:
		lE = 0
		goto am
	}
	A = 10
b:
	*(*uint8)(unsafe.Add(a, uint64(l0+26))) = uint8(A)
	m.StepsLeft = b - 1
	Fn7823(m, l0)
	a = m.M
	b = m.StepsLeft
	gs = 0
	goto aj
am:
	A = lE
	goto b
e9:
	lE = 19
	goto am
e5:
	A = 17
	goto b
fa:
	A = 16
	goto b
e3:
	A = 15
	goto b
eZ:
	A = 14
	goto b
fb:
	A = 13
	goto b
fd:
	A = 12
	goto b
e2:
	A = 11
	goto b
fc:
	A = 9
	goto b
e1:
	A = 8
	goto b
e6:
	A = 7
	goto b
e7:
	A = 6
	goto b
eX:
	A = 5
	goto b
e4:
	A = 4
	goto b
e8:
	A = 3
	goto b
eY:
	A = 2
	goto b
e0:
	A = 1
	goto b
ec:
	ix = 0
	dH = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(dH+16) >= m.MaxMem || !guarded && uint64(dH+16)|(m.MemSize.Load()-uint64(dH+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ou = *(*int64)(unsafe.Add(a, uint64(dH+16)))
	m.StepsLeft = b - 1
	gr = Fn7969(m, l0, dm, ou+96)
	a = m.M
	b = m.StepsLeft
	if gr == ix {
		gs = ix
		goto aj
	}
	bY = gr + 16
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+4)) >= 1<<48 {
		panic(oob{})
	}
	rw = *(*int32)(unsafe.Add(a, uint64(bY)))
	*(*int32)(unsafe.Add(a, uint64(bY))) = rw | 16384
	iy = gr
	goto ed
cL:
	lH = 0
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(R))) = lH
	hL = lH
	goto af
cN:
	aA = lK
	goto cO
m:
	lQ = *(*int32)(unsafe.Add(a, uint64(l0+16)))
	if lQ&134217728 != 0 {
		dr = lJ
		goto u
	}
	if lQ&2097152 != 0 {
		dr = -11
		goto u
	}
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(R))) = dq
	lR = *(*int32)(unsafe.Add(a, uint64(l0+16)))
	if lR&1 != 0 {
		goto fe
	}
ff:
	rI = *(*int32)(unsafe.Add(a, uint64(c+168)))
	lT = rI
fg:
	hC = 0
	lU = dp & (hC - lT)
	if lU == hC {
		dr = -22
		goto u
	}
	*(*int32)(unsafe.Add(a, uint64(l0+16))) = lR & -4194305
	if a6 != 0 {
		goto fh
	}
	l3 = hC
fi:
	*(*uint8)(unsafe.Add(a, uint64(l0+27))) = uint8(l3)
	f1 = int32(uint32(lU) >> 9)
	goto dc
cP:
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if gt == 0 {
		goto fj
	}
	if gt&base.I64_extend_i32_u(br) != 0 {
		goto fk
	}
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+4)) >= 1<<48 {
		panic(oob{})
	}
	rF = *(*int32)(unsafe.Add(a, uint64(aG)))
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+4)) >= 1<<48 {
		panic(oob{})
	}
	rG = *(*int32)(unsafe.Add(a, uint64(aH)))
	lL = rF + rG
	if gt&base.I64_extend_i32_u(lL) == 0 {
		lM = lL
		goto an
	}
	a6 = dn
	dp = a5
	dq = aQ
	goto m
an:
	aR = lM | dn | br
	goto cQ
fj:
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+4)) >= 1<<48 {
		panic(oob{})
	}
	rD = *(*int32)(unsafe.Add(a, uint64(aG)))
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+4)) >= 1<<48 {
		panic(oob{})
	}
	rE = *(*int32)(unsafe.Add(a, uint64(aH)))
	lM = rD + rE
	goto an
fk:
	a6 = dn
	dp = a5
	dq = aQ
	goto m
C:
	hu = lF - a5
	if uint32(aA) < uint32(hu) {
		goto fl
	}
	hv = hu
fm:
	if hv == 0 {
		hA = aQ
		hB = a5
		goto ao
	}
	if uint32(ht) < uint32(aQ) {
		goto fn
	}
	hw = ht
fo:
	fS = hv
	hx = aQ
	fT = 0
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hx == hw {
		goto fq
	}
	if guarded && uint64(c+120) >= m.MaxMem || !guarded && uint64(c+120)|(m.MemSize.Load()-uint64(c+120+8)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(c+120)))
	iz = oz & (base.I64_extend_i32_u(br) + (oy-ox)<<6 + base.I64_extend_i32_u(fT) ^ -1)
	oA = int64(*(*uint32)(unsafe.Add(a, uint64(c+156))))
	iA = oA - 1
	if uint64(iz) < uint64(iA) {
		goto fr
	}
	iB = iA
fs:
	dI = iB + 1
	if 4294967295 <= uint64(dI) {
		goto ft
	}
	iC = dI
fu:
	lO = fS - base.I32_wrap_i64(iC)
	if uint32(lO) <= uint32(fS) {
		goto fv
	}
	fU = 0
fw:
	hy = hx + 1
	oB = *(*int64)(unsafe.Add(a, uint64(bZ)))
	iD = base.I64_extend_i32_u(fS)
	if uint64(dI) < uint64(iD) {
		goto fx
	}
	iE = iD
fy:
	hz = fT + base.I32_wrap_i64(iE)
	if oB&base.I64_extend_i32_u(hz+br) == 0 {
		goto fz
	}
fA:
	lP = hz + a5
	if fU == 0 {
		hA = hy
		hB = lP
		goto ao
	}
	a6 = aR
	dp = lP
	dq = hy
	goto m
ao:
	if uint32(aA) <= uint32(hu) {
		hG = hA
		l4 = hB
		goto cR
	}
	a6 = aR
	dp = hB
	dq = hA
	goto m
fl:
	hv = aA
	goto fm
fn:
	hw = aQ
	goto fo
fq:
	a6 = aR
	dp = fT + a5
	dq = hw
	goto m
fr:
	iB = iz
	goto fs
ft:
	iC = 4294967295
	goto fu
fv:
	fU = lO
	goto fw
fx:
	iE = dI
	goto fy
fz:
	if fU != 0 {
		fS = fU
		hx = hy
		fT = hz
		goto fp
	}
	goto fA
fe:
	lS = *(*int32)(unsafe.Add(a, uint64(c+232)))
	if lS != 0 {
		lT = lS
		goto fg
	}
	goto ff
fh:
	lV = a6 & 65535
	if lV != 0 {
		goto fB
	}
	fV = a6 >> 16
fC:
	lW = fV & 255
	if lW != 0 {
		goto fD
	}
	fW = fV >> 8
fE:
	lX = fW & 15
	if lX != 0 {
		goto fF
	}
	fX = fW >> 4
fG:
	lY = fX & 3
	if lY != 0 {
		goto fH
	}
	lZ = int32(uint32(fX) >> 2)
fI:
	l1 = 1
	if lV != 0 {
		goto fJ
	}
	hD = 17
fK:
	if lW != 0 {
		goto fL
	}
	hE = hD | 8
fM:
	if lX != 0 {
		goto fN
	}
	hF = hE | 4
fO:
	if lY != 0 {
		goto fP
	}
	l2 = hF | 2
fQ:
	l3 = (lZ^-1)&l1 + l2
	goto fi
fB:
	fV = a6
	goto fC
fD:
	fW = fV
	goto fE
fF:
	fX = fW
	goto fG
fH:
	lZ = fX
	goto fI
fJ:
	hD = l1
	goto fK
fL:
	hE = hD
	goto fM
fN:
	hF = hE
	goto fO
fP:
	l2 = hF
	goto fQ
cS:
	l6 = base.B2i32(uint32(l5) <= 9)
	goto cT
cU:
	hH = aA + do
	rJ = base.B2i32(hH == hs)
	if hH == hs {
		goto fR
	}
	l7 = hH
fS:
	l8 = rJ + fR
	l9 = l7
	goto cV
fR:
	l7 = 0
	goto fS
cW:
	fY = aR
	goto cX
cY:
	fZ = fY
	goto cZ
c0:
	f0 = fZ
	goto c1
c2:
	mg = f0
	goto c3
c4:
	hI = mh
	goto c5
c6:
	hJ = hI
	goto c7
c8:
	hK = hJ
	goto c9
da:
	mi = hK
	goto db
dd:
	mj = -22
	if !guarded && m.MemSize.Load() < uint64(_consts[72]) {
		panic(oob{})
	}
	rK = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if rK != 0 {
		hM = mj
		goto ag
	}
	rL = 1
	*(*uint8)(unsafe.Add(a, _consts[73])) = uint8(rL)
	iF = 0
	m.StepsLeft = b - 1
	Fn322(m, 492556, 443, iF, iF)
	a = m.M
	b = m.StepsLeft
	hM = mj
	goto ag
ah:
	B = mk
	goto a
dr:
	mk = 19
	goto ah
dn:
	B = 17
	goto a
ds:
	B = 16
	goto a
dl:
	B = 15
	goto a
dh:
	B = 14
	goto a
dt:
	B = 13
	goto a
dv:
	B = 12
	goto a
dk:
	B = 11
	goto a
du:
	B = 9
	goto a
dj:
	B = 8
	goto a
do:
	B = 7
	goto a
dp:
	B = 6
	goto a
df:
	B = 5
	goto a
dm:
	B = 4
	goto a
dq:
	B = 3
	goto a
dg:
	B = 2
	goto a
di:
	B = 1
	goto a
cC:
	b0 = 84
	goto cD
cE:
	f2 = ml
	goto cF
cG:
	f3 = mn
	goto cH
cI:
	hN = base.I32_wrap_i64(iI)
	goto cJ
cK:
	switch hO + 121 {
	case 0:
		goto fT
	default:
	case 11:
		goto fU
	case 12:
		goto fV
	case 26:
		goto fW
	case 37:
		goto fX
	case 43:
		goto fY
	case 46:
		goto fZ
	case 54:
		goto f0
	case 59:
		goto f1
	case 60:
		goto f2
	case 69:
		goto f3
	case 93:
		goto f4
	case 99:
		goto f5
	case 102:
		goto f6
	case 105:
		goto f7
	case 109:
		goto f8
	case 110:
		goto f9
	case 121:
		mq = 0
		goto ap
	}
	C = 10
c:
	*(*uint8)(unsafe.Add(a, uint64(l0+26))) = uint8(C)
	m.StepsLeft = b - 1
	Fn7823(m, l0)
	a = m.M
	b = m.StepsLeft
	gv = 0
	goto ae
ap:
	C = mq
	goto c
f5:
	mq = 19
	goto ap
f1:
	C = 17
	goto c
f6:
	C = 16
	goto c
fZ:
	C = 15
	goto c
fV:
	C = 14
	goto c
f7:
	C = 13
	goto c
f9:
	C = 12
	goto c
fY:
	C = 11
	goto c
f8:
	C = 9
	goto c
fX:
	C = 8
	goto c
f2:
	C = 7
	goto c
f3:
	C = 6
	goto c
fT:
	C = 5
	goto c
f0:
	C = 4
	goto c
f4:
	C = 3
	goto c
fU:
	C = 2
	goto c
fW:
	C = 1
	goto c
cp:
	mr = hP & 255
	if mr == 9 {
		goto ga
	}
	iK = 128
gb:
	if !guarded && uint64(c+248)|(m.MemSize.Load()-uint64(c+248+4)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int32)(unsafe.Add(a, uint64(c+248)))
	if ms == 0 {
		b3 = iK
		goto cs
	}
	oE = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if mr == 9 {
		goto gc
	}
	b2 = 128
gd:
	if guarded && uint64(r+b2) >= m.MaxMem || !guarded && uint64(r+b2)|(m.MemSize.Load()-uint64(r+b2+4)) >= 1<<48 {
		panic(oob{})
	}
	rV = *(*int32)(unsafe.Add(a, uint64(r+b2)))
	dL = oE
	hQ = rV
	f5 = ms
	goto cu
ga:
	iK = 88
	goto gb
gc:
	b2 = 88
	goto gd
cq:
	iL = 88
	goto cr
cv:
	oF = base.I64_rem_u_s(dL, gw)
	mv = base.I32_wrap_i64(oF)
	goto cw
cx:
	mx = hQ
	goto cy
cz:
	f6 = mA - hT
	goto cA
bk:
	mB = 0
	m.StepsLeft = b - 1
	rZ = Fn7978(m, c, b5, i, f7, mB)
	a = m.M
	b = m.StepsLeft
	hU = base.B2i32(rZ == mB)
	goto N
bm:
	m.StepsLeft = b - 1
	r1 = Fn7978(m, c, aI, i, f7, 0)
	a = m.M
	b = m.StepsLeft
	if r1 != 0 {
		goto r
	}
	hU = 1
	goto N
O:
	dP = m.G1
	if guarded && uint64(dP+12) >= m.MaxMem || !guarded && uint64(dP+12)|(m.MemSize.Load()-uint64(dP+12+4)) >= 1<<48 {
		panic(oob{})
	}
	dQ = int64(*(*uint32)(unsafe.Add(a, uint64(dP+12))))
	if guarded && uint64(dQ<<3+11969776) >= m.MaxMem || !guarded && uint64(dQ<<3+11969776)|(m.MemSize.Load()-uint64(dQ<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	oK = *(*int64)(unsafe.Add(a, uint64(dQ<<3+11969776)))
	oL = *(*int64)(unsafe.Add(a, uint64(c+24)))
	ab = oK + oL
	if guarded && uint64(i+16) >= m.MaxMem || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+4)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int32)(unsafe.Add(a, uint64(i+16)))
	if mC&4194304 != 0 {
		goto ge
	}
	b7 = base.I64_extend_i32_u(base.B2i32(mC&255 == 0))
gf:
	if guarded && uint64(ab+b7<<3+80) >= m.MaxMem || !guarded && uint64(ab+b7<<3+80)|(m.MemSize.Load()-uint64(ab+b7<<3+80+8)) >= 1<<48 {
		panic(oob{})
	}
	dR = *(*int64)(unsafe.Add(a, uint64(ab+b7<<3+80)))
	if guarded && uint64(dR+252) >= m.MaxMem || !guarded && uint64(dR+252)|(m.MemSize.Load()-uint64(dR+252+2)) >= 1<<48 {
		panic(oob{})
	}
	oM = int64(*(*uint16)(unsafe.Add(a, uint64(dR+252))))
	dS = ab + oM<<4
	aT = dS + 8
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+8)) >= 1<<48 {
		panic(oob{})
	}
	oN = *(*int64)(unsafe.Add(a, uint64(aT)))
	if aT != oN {
		goto aq
	}
	if !guarded && uint64(dS+16)|(m.MemSize.Load()-uint64(dS+16+8)) >= 1<<48 {
		panic(oob{})
	}
	oO = *(*int64)(unsafe.Add(a, uint64(dS+16)))
	if aT != oO {
		goto aq
	}
	hX = 0
	goto P
ge:
	b7 = 2
	goto gf
aq:
	m.StepsLeft = b - 1
	Fn1364(m, ab)
	a = m.M
	b = m.StepsLeft
	hV = 0
	hW = -8
	b8 = aT
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(b8+8) >= m.MaxMem || !guarded && uint64(b8+8)|(m.MemSize.Load()-uint64(b8+8+8)) >= 1<<48 {
		panic(oob{})
	}
	gz = *(*int64)(unsafe.Add(a, uint64(b8+8)))
	if gz == aT {
		f8 = hV
		goto x
	}
	if hW == 0 {
		f8 = hV
		goto x
	}
	mD = 1
	m.StepsLeft = b - 1
	r3 = Fn7978(m, c, gz-72, i, f7, mD)
	a = m.M
	b = m.StepsLeft
	switch r3 {
	case 0:
		goto gh
	default:
		hW = hW + mD
		b8 = gz
		goto gg
	case 2:
		f8 = hV
		goto x
	}
gi:
	oP = 0
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+2)) >= 1<<48 {
		panic(oob{})
	}
	r4 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(ab)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	r5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if r5 != 0 {
		goto gj
	}
gk:
	hX = f8
	goto P
x:
	goto gi
gh:
	f8 = 1
	goto x
gj:
	m.StepsLeft = b - 1
	Fn218(m, ab)
	a = m.M
	b = m.StepsLeft
	goto gk
bn:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(b9+32) >= m.MaxMem || !guarded && uint64(b9+32)|(m.MemSize.Load()-uint64(b9+32+8)) >= 1<<48 {
		panic(oob{})
	}
	oQ = *(*int64)(unsafe.Add(a, uint64(b9+32)))
	if oQ&32768 == 0 {
		goto ar
	}
	dT = b9 + 320
	if !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+8)) >= 1<<48 {
		panic(oob{})
	}
	oR = *(*int64)(unsafe.Add(a, uint64(dT)))
	if oR == 0 {
		goto ar
	}
	ca = i + 20
	if guarded && uint64(ca) >= m.MaxMem || !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+2)) >= 1<<48 {
		panic(oob{})
	}
	r6 = int32(*(*uint16)(unsafe.Add(a, uint64(ca))))
	r7 = r6 | 256
	*(*uint16)(unsafe.Add(a, uint64(ca))) = uint16(r7)
	oS = *(*int64)(unsafe.Add(a, uint64(dT)))
	m.StepsLeft = b - 1
	Fn8141(m, oS, i)
	a = m.M
	b = m.StepsLeft
ar:
	if guarded && uint64(i+16) >= m.MaxMem || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+4)) >= 1<<48 {
		panic(oob{})
	}
	r8 = *(*int32)(unsafe.Add(a, uint64(i+16)))
	if !guarded && uint64(j+24)|(m.MemSize.Load()-uint64(j+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j+24))) = r8
	cb = j + 72
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cb))) = cb
	if !guarded && uint64(j+80)|(m.MemSize.Load()-uint64(j+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+80))) = cb
	iU = *(*int64)(unsafe.Add(a, uint64(I+1824)))
	if iU != 0 {
		goto gl
	}
gm:
	m.StepsLeft = b - 1
	oT = Fn1785(m)
	a = m.M
	b = m.StepsLeft
as:
	mE = *(*int32)(unsafe.Add(a, uint64(j+28)))
	if mE&32784 != 16 {
		d = j
		E = i
		y = c
		H = l
		g = q
		bO = aN
		bP = bo
		bQ = bp
		goto g
	}
	mF = *(*int32)(unsafe.Add(a, uint64(j+24)))
	if mF&255 == 2 {
		d = j
		E = i
		y = c
		H = l
		g = q
		bO = aN
		bP = bo
		bQ = bp
		goto g
	}
	if mF&254 == 34 {
		d = j
		E = i
		y = c
		H = l
		g = q
		bO = aN
		bP = bo
		bQ = bp
		goto g
	}
	gA = 0
	if !guarded && uint64(j+144)|(m.MemSize.Load()-uint64(j+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+144))) = gA
	*(*int64)(unsafe.Add(a, uint64(j+136))) = gA
	*(*int32)(unsafe.Add(a, uint64(j+28))) = mE | 32
	dU = j + 152
	if !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dU))) = dU
	dV = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(dV+8) >= m.MaxMem || !guarded && uint64(dV+8)|(m.MemSize.Load()-uint64(dV+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dW = *(*int64)(unsafe.Add(a, uint64(dV+8)))
	if guarded && uint64(dW) >= m.MaxMem || !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+8)) >= 1<<48 {
		panic(oob{})
	}
	dX = *(*int64)(unsafe.Add(a, uint64(dW)))
	if guarded && uint64(dX+112) >= m.MaxMem || !guarded && uint64(dX+112)|(m.MemSize.Load()-uint64(dX+112+8)) >= 1<<48 {
		panic(oob{})
	}
	iW = *(*int64)(unsafe.Add(a, uint64(dX+112)))
	if iW == gA {
		d = j
		E = i
		y = c
		H = l
		g = q
		bO = aN
		bP = bo
		bQ = bp
		goto g
	}
	m.StepsLeft = b - 1
	m.T0[iW].(func(*base.Module, int64))(m, j)
	a = m.M
	b = m.StepsLeft
	d = j
	E = i
	y = c
	H = l
	g = q
	bO = aN
	bP = bo
	bQ = bp
	goto g
gn:
	cc = iU + 32
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+8)) >= 1<<48 {
		panic(oob{})
	}
	oU = *(*int64)(unsafe.Add(a, uint64(cc)))
	if oU != 0 {
		goto as
	}
	m.StepsLeft = b - 1
	oV = Fn1785(m)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(cc))) = oV
	iV = I + 44
	sa = *(*int32)(unsafe.Add(a, uint64(iV)))
	*(*int32)(unsafe.Add(a, uint64(iV))) = sa | 536870912
	goto as
gl:
	if guarded && uint64(I+8) >= m.MaxMem || !guarded && uint64(I+8)|(m.MemSize.Load()-uint64(I+8+4)) >= 1<<48 {
		panic(oob{})
	}
	r9 = *(*int32)(unsafe.Add(a, uint64(I+8)))
	if r9&520093952 == 0 {
		goto gn
	}
	goto gm
bo:
	ce = q + 40
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+2)) >= 1<<48 {
		panic(oob{})
	}
	se = int32(*(*uint16)(unsafe.Add(a, uint64(ce))))
	*(*int32)(unsafe.Add(a, uint64(l)+32)) = se
	sf = 1
	*(*uint16)(unsafe.Add(a, uint64(ce))) = uint16(sf)
	*(*int64)(unsafe.Add(a, uint64(l)+40)) = q + 16
	goto bp
bq:
	ch = w + -48
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+4)) >= 1<<48 {
		panic(oob{})
	}
	sg = *(*int32)(unsafe.Add(a, uint64(ch)))
	*(*int32)(unsafe.Add(a, uint64(ch))) = sg | 1
	goto br
bt:
	cj = 2
	goto bu
bv:
	if guarded && uint64(ag+168) >= m.MaxMem || !guarded && uint64(ag+168)|(m.MemSize.Load()-uint64(ag+168+1)) >= 1<<48 {
		panic(oob{})
	}
	sh = int32(*(*uint8)(unsafe.Add(a, uint64(ag+168))))
	if sh&2 == 0 {
		goto k
	}
	if !guarded && uint64(ag+320)|(m.MemSize.Load()-uint64(ag+320+8)) >= 1<<48 {
		panic(oob{})
	}
	d3 = *(*int64)(unsafe.Add(a, uint64(ag+320)))
	si = int32(*(*uint8)(unsafe.Add(a, uint64(ag+168))))
	if si&8 != 0 {
		goto gp
	}
	cl = ag + 24
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+8)) >= 1<<48 {
		panic(oob{})
	}
	o7 = *(*int64)(unsafe.Add(a, uint64(cl)))
	if o7&2 != 0 {
		goto y
	}
	i0 = 2
	o8 = 0
	o9 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(cl))), base.Ui64(i0)))
	if o9&i0 != o8 {
		goto y
	}
gq:
	i1 = d3 + 176
	m.StepsLeft = b - 1
	pa = Fn1365(m, i1)
	a = m.M
	b = m.StepsLeft
	cm = d3 + 8
	if guarded && uint64(cm) >= m.MaxMem || !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+4)) >= 1<<48 {
		panic(oob{})
	}
	sj = *(*int32)(unsafe.Add(a, uint64(cm)))
	ga = sj + 1
	*(*int32)(unsafe.Add(a, uint64(cm))) = ga
	if ga != 0 {
		goto gr
	}
gs:
	m.StepsLeft = b - 1
	Fn1368(m, i1, pa)
	a = m.M
	b = m.StepsLeft
y:
	goto k
gp:
	o3 = *(*int64)(unsafe.Add(a, uint64(ag+184)))
	ck = o3 + 32
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	o4 = *(*int64)(unsafe.Add(a, uint64(ck)))
	if o4&2048 != 0 {
		goto y
	}
	iZ = 2048
	o5 = 0
	o6 = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(ck))), base.Ui64(iZ)))
	if o6&iZ == o5 {
		goto gq
	}
	goto y
gr:
	m.StepsLeft = b - 1
	Fn8485(m, d3+16, ga)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8485(m, d3+80, ga)
	a = m.M
	b = m.StepsLeft
	goto gs
bw:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	sq = *(*int32)(unsafe.Add(a, uint64(p)))
	*(*int32)(unsafe.Add(a, uint64(p))) = sq | 32768
	goto bx
by:
	mJ = 0
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bb)+12)) = mJ
	mK = mI
	ds = mJ
gt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mL = mK - ds
	i4 = 12
	gD = bb + i4
	cn = 0
	sr = *(*int32)(unsafe.Add(a, uint64(e+i4)))
	if sr != 0 {
		cv = cn
		goto E
	}
	ss = int32(*(*uint8)(unsafe.Add(a, uint64(e+8))))
	if ss&2 != 0 {
		cv = cn
		goto E
	}
	if !guarded && uint64(e+48)|(m.MemSize.Load()-uint64(e+48+8)) >= 1<<48 {
		panic(oob{})
	}
	aV = *(*int64)(unsafe.Add(a, uint64(e+48)))
	if guarded && uint64(aV+168) >= m.MaxMem || !guarded && uint64(aV+168)|(m.MemSize.Load()-uint64(aV+168+1)) >= 1<<48 {
		panic(oob{})
	}
	st = int32(*(*uint8)(unsafe.Add(a, uint64(aV+168))))
	if st&2 != 0 {
		cv = cn
		goto E
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint64(e+20))))
	if su&16 != 0 {
		goto gu
	}
	co = 320
gv:
	if guarded && uint64(aV+co) >= m.MaxMem || !guarded && uint64(aV+co)|(m.MemSize.Load()-uint64(aV+co+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(aV+co)))
	i5 = 16
	cp = s + i5
	i6 = m.G0
	ah = i6 - i5
	m.G0 = ah
	if guarded && uint64(s+28) >= m.MaxMem || !guarded && uint64(s+28)|(m.MemSize.Load()-uint64(s+28+1)) >= 1<<48 {
		panic(oob{})
	}
	sv = int32(*(*uint8)(unsafe.Add(a, uint64(s+28))))
	if sv != 0 {
		aW = cn
		goto f
	}
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+4)) >= 1<<48 {
		panic(oob{})
	}
	a7 = *(*int32)(unsafe.Add(a, uint64(cp)))
	be = m.G1
	if guarded && uint64(be+12) >= m.MaxMem || !guarded && uint64(be+12)|(m.MemSize.Load()-uint64(be+12+4)) >= 1<<48 {
		panic(oob{})
	}
	d6 = int64(*(*uint32)(unsafe.Add(a, uint64(be+12))))
	if guarded && uint64(d6<<3+11969776) >= m.MaxMem || !guarded && uint64(d6<<3+11969776)|(m.MemSize.Load()-uint64(d6<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(d6<<3+11969776)))
	if !guarded && uint64(s+40)|(m.MemSize.Load()-uint64(s+40+8)) >= 1<<48 {
		panic(oob{})
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(s+40)))
	if guarded && uint64(d7+d8) >= m.MaxMem || !guarded && uint64(d7+d8)|(m.MemSize.Load()-uint64(d7+d8+4)) >= 1<<48 {
		panic(oob{})
	}
	mM = *(*int32)(unsafe.Add(a, uint64(d7+d8)))
	if uint32(mM) < uint32(a7) {
		gc = mM
		goto at
	}
	if a7 != 0 {
		goto gw
	}
	gb = 0
gx:
	mR = m.G2
	m.G2 = 0
	d9 = int64(*(*uint32)(unsafe.Add(a, uint64(be+12))))
	if guarded && uint64(d9<<3+11969776) >= m.MaxMem || !guarded && uint64(d9<<3+11969776)|(m.MemSize.Load()-uint64(d9<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ea = *(*int64)(unsafe.Add(a, uint64(d9<<3+11969776)))
	eb = *(*int64)(unsafe.Add(a, uint64(s+40)))
	if guarded && uint64(ea+eb) >= m.MaxMem || !guarded && uint64(ea+eb)|(m.MemSize.Load()-uint64(ea+eb+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ea+eb))) = gb
	if mR != 1 {
		goto au
	}
	ec = m.G3
	if guarded && uint64(ec) >= m.MaxMem || !guarded && uint64(ec)|(m.MemSize.Load()-uint64(ec+4)) >= 1<<48 {
		panic(oob{})
	}
	sx = *(*int32)(unsafe.Add(a, uint64(ec)))
	if sx == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	gc = gb
at:
	i9 = s + 24
	mS = *(*int32)(unsafe.Add(a, uint64(i9)))
	if mS == 0 {
		aW = cn
		goto f
	}
	ja = -1
	jb = base.I64_extend_i32_s(mL)
	gG = s + 20
	sy = *(*int32)(unsafe.Add(a, uint64(gG)))
	if guarded {
		if uint64(i6)+uint64(_consts[74]) >= m.MaxMem {
			panic(oob{})
		}
	}
	cq = base.I64_extend_i32_u(int32(uint32(gc) >> (uint(sy) % 32)))
	mT = mS
	mU = 0
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pc = *(*int64)(unsafe.Add(a, uint64(s+32)))
	U = pc + cq<<7
	mV = base.I32_wrap_i64(cq)
	if mT-1 == mV {
		goto gz
	}
	sB = *(*int32)(unsafe.Add(a, uint64(gG)))
	hY = int32(1) << (uint(sB) % 32)
gA:
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = 0
	D = U + 72
	mW = 0
	mX = m.G2
	m.G2 = mW
	if !guarded && m.MemSize.Load() < uint64(_consts[75]) {
		panic(oob{})
	}
	sC = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if sC == mW {
		goto gB
	}
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+4)) >= 1<<48 {
		panic(oob{})
	}
	dt = *(*int32)(unsafe.Add(a, uint64(D)))
	if int32(uint32(dt)>>16) == dt&65535 {
		goto gC
	}
gD:
	m.StepsLeft = b - 1
	Fn219(m, D)
	a = m.M
	b = m.StepsLeft
av:
	gH = base.I64_extend_i32_u(mX)
gE:
	cr = U - -64
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+8)) >= 1<<48 {
		panic(oob{})
	}
	pd = *(*int64)(unsafe.Add(a, uint64(cr)))
	if pd != 0 {
		goto gF
	}
gG:
	ph = 0
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+2)) >= 1<<48 {
		panic(oob{})
	}
	sE = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(D)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	sF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if sF != 0 {
		goto gH
	}
gI:
	if gH != 1 {
		goto aw
	}
	ed = m.G3
	if guarded && uint64(ed) >= m.MaxMem || !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+4)) >= 1<<48 {
		panic(oob{})
	}
	sG = *(*int32)(unsafe.Add(a, uint64(ed)))
	if sG == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
gJ:
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	jc = *(*int64)(unsafe.Add(a, uint64(U)))
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = jc
	jd = -1
	if jc^jd<<(uint(base.I64_extend_i32_u(hY-1))%64) == jd {
		goto F
	}
	bv = base.I64_extend_i32_u(hY)
	gI = 0
	if bv == gI {
		goto gK
	}
	je = *(*int64)(unsafe.Add(a, uint64(ah+8)))
	if je == -1 {
		goto gL
	}
	jh = gI
	cs = je
gM:
	ji = cs ^ -1
	sH = base.B2i32(base.I32_wrap_i64(cs) == -1)
	if base.I32_wrap_i64(cs) == -1 {
		goto gN
	}
	bx = ji
gO:
	sI = base.B2i32(bx&65535 == 0)
	if bx&65535 == 0 {
		goto gP
	}
	by = bx
gQ:
	sJ = base.B2i32(by&255 == 0)
	if by&255 == 0 {
		goto gR
	}
	bz = by
gS:
	sK = base.B2i32(bz&15 == 0)
	if bz&15 == 0 {
		goto gT
	}
	bA = bz
gU:
	sL = base.B2i32(bA&3 == 0)
	if bA&3 == 0 {
		goto gV
	}
	jj = bA
gW:
	if base.I32_wrap_i64(cs) == -1 {
		goto gX
	}
	hZ = 0
gY:
	if bx&65535 == 0 {
		goto gZ
	}
	h0 = hZ
g0:
	if by&255 == 0 {
		goto g1
	}
	h1 = h0
g2:
	if bz&15 == 0 {
		goto g3
	}
	h2 = h1
g4:
	if bA&3 == 0 {
		goto g5
	}
	m0 = h2
g6:
	jk = jh | base.I64_extend_i32_u((base.I32_wrap_i64(jj)^-1)&1+m0)
	if uint64(jk) < uint64(bv) {
		goto g7
	}
	jl = bv
g8:
	jm = jl
g9:
	ct = jm
ha:
	if uint64(bv) < uint64(ct+jb) {
		goto F
	}
	gK = *(*int64)(unsafe.Add(a, uint64(ah)+8))
	gL = (ja<<(uint(jb)%64) ^ ja) << (uint(ct) % 64)
	jn = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(U))), base.Ui64(gK), base.Ui64(gK|gL)))
	if gK != jn {
		goto hb
	}
hc:
	pi = *(*int64)(unsafe.Add(a, uint64(ah)+8))
	bB = int64(uint64(gL&(pi^-1)) >> (uint(ct) % 64))
	if bB == 0 {
		goto F
	}
	pj = int64(*(*uint32)(unsafe.Add(a, uint64(s+20))))
	m1 = base.I32_wrap_i64(cq<<(uint(pj)%64) + ct)
	*(*int32)(unsafe.Add(a, uint64(gD))) = m1
	gd = mL + m1
	if gd == 0 {
		goto hd
	}
	if gc != gd-1 {
		goto he
	}
hf:
	m4 = m.G2
	m5 = 0
	m.G2 = m5
	ei = int64(*(*uint32)(unsafe.Add(a, uint64(be+12))))
	if guarded && uint64(ei<<3+11969776) >= m.MaxMem || !guarded && uint64(ei<<3+11969776)|(m.MemSize.Load()-uint64(ei<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ej = *(*int64)(unsafe.Add(a, uint64(ei<<3+11969776)))
	ek = *(*int64)(unsafe.Add(a, uint64(s+40)))
	if uint32(gd) < uint32(a7-1) {
		goto hg
	}
	m6 = m5
hh:
	if guarded && uint64(ej+ek) >= m.MaxMem || !guarded && uint64(ej+ek)|(m.MemSize.Load()-uint64(ej+ek+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ej+ek))) = m6
	if m4 != 1 {
		goto ax
	}
	el = m.G3
	if guarded && uint64(el) >= m.MaxMem || !guarded && uint64(el)|(m.MemSize.Load()-uint64(el+4)) >= 1<<48 {
		panic(oob{})
	}
	sO = *(*int32)(unsafe.Add(a, uint64(el)))
	if sO == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	aW = bB
f:
	m.G0 = ah + 16
	sP = *(*int32)(unsafe.Add(a, uint64(gD)))
	if guarded && uint64(s+4) >= m.MaxMem || !guarded && uint64(s+4)|(m.MemSize.Load()-uint64(s+4+4)) >= 1<<48 {
		panic(oob{})
	}
	sQ = *(*int32)(unsafe.Add(a, uint64(s+4)))
	*(*int32)(unsafe.Add(a, uint64(gD))) = sP + sQ
	cv = aW
E:
	if cv == 0 {
		goto hi
	}
	em = *(*int64)(unsafe.Add(a, uint64(bc)))
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+1)) >= 1<<48 {
		panic(oob{})
	}
	sR = int32(*(*uint8)(unsafe.Add(a, uint64(p))))
	if sR&16 != 0 {
		goto hj
	}
	cw = 320
hk:
	if guarded && uint64(em+cw) >= m.MaxMem || !guarded && uint64(em+cw)|(m.MemSize.Load()-uint64(em+cw+8)) >= 1<<48 {
		panic(oob{})
	}
	en = *(*int64)(unsafe.Add(a, uint64(em+cw)))
	eo = cv
	ge = 0
	h4 = ds
hl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	js = int64(1) << (uint(base.I64_extend_i32_u(ge)) % 64)
	if js&eo != 0 {
		goto hm
	}
	gM = eo
	du = h4
hn:
	if gM != 0 {
		eo = gM
		ge = ge + 1
		h4 = du
		goto hl
	}
	ne = *(*int32)(unsafe.Add(a, uint64(bd)))
	if uint32(du) < uint32(ne) {
		mK = ne
		ds = du
		goto gt
	}
	gf = du
ho:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+1)) >= 1<<48 {
		panic(oob{})
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint64(p))))
	if sW&16 != 0 {
		goto ay
	}
	aX = *(*int64)(unsafe.Add(a, uint64(bc)))
	if guarded && uint64(aX+168) >= m.MaxMem || !guarded && uint64(aX+168)|(m.MemSize.Load()-uint64(aX+168+8)) >= 1<<48 {
		panic(oob{})
	}
	jt = *(*int64)(unsafe.Add(a, uint64(aX+168)))
	if jt&2 == 0 {
		goto ay
	}
	if jt&8 != 0 {
		goto hp
	}
	cy = aX + 344
hq:
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+4)) >= 1<<48 {
		panic(oob{})
	}
	sX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(cy))), base.Ui32(gf)))
ay:
	ju = base.I64_extend_i32_s(gf - 1)
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	aY = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(aY - -64) >= m.MaxMem || !guarded && uint64(aY - -64)|(m.MemSize.Load()-uint64(aY - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	jv = *(*int64)(unsafe.Add(a, uint64(aY - -64)))
	if jv&3 == 0 {
		goto hr
	}
	if guarded && uint64(aY+72) >= m.MaxMem || !guarded && uint64(aY+72)|(m.MemSize.Load()-uint64(aY+72+8)) >= 1<<48 {
		panic(oob{})
	}
	et = *(*int64)(unsafe.Add(a, uint64(aY+72)))
	if guarded && uint64(et) >= m.MaxMem || !guarded && uint64(et)|(m.MemSize.Load()-uint64(et+8)) >= 1<<48 {
		panic(oob{})
	}
	ps = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(et))), base.Ui64(ju)))
az:
	sZ = *(*int32)(unsafe.Add(a, uint64(bd)))
	*(*int32)(unsafe.Add(a, uint64(bd))) = sZ - gf
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	aZ = *(*int64)(unsafe.Add(a, uint64(aU)))
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int64)(unsafe.Add(a, uint64(aZ)))
	if n == 0 {
		goto aA
	}
	cA = n + 72
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+8)) >= 1<<48 {
		panic(oob{})
	}
	jw = *(*int64)(unsafe.Add(a, uint64(cA)))
	*(*int64)(unsafe.Add(a, uint64(aZ))) = jw
	if jw == 0 {
		goto hs
	}
ht:
	*(*int64)(unsafe.Add(a, uint64(cA))) = 0
	if guarded && uint64(n+28) >= m.MaxMem || !guarded && uint64(n+28)|(m.MemSize.Load()-uint64(n+28+4)) >= 1<<48 {
		panic(oob{})
	}
	ng = *(*int32)(unsafe.Add(a, uint64(n+28)))
	if ng&32784 != 16 {
		W = n
		u = ac
		v = ad
		N = ae
		ai = af
		aq = am
		ar = an
		as = ao
		goto d
	}
	if guarded && uint64(n+24) >= m.MaxMem || !guarded && uint64(n+24)|(m.MemSize.Load()-uint64(n+24+4)) >= 1<<48 {
		panic(oob{})
	}
	nh = *(*int32)(unsafe.Add(a, uint64(n+24)))
	if nh&255 == 2 {
		W = n
		u = ac
		v = ad
		N = ae
		ai = af
		aq = am
		ar = an
		as = ao
		goto d
	}
	if nh&254 == 34 {
		W = n
		u = ac
		v = ad
		N = ae
		ai = af
		aq = am
		ar = an
		as = ao
		goto d
	}
	gN = 0
	if !guarded && uint64(n+144)|(m.MemSize.Load()-uint64(n+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+144))) = gN
	*(*int64)(unsafe.Add(a, uint64(n+136))) = gN
	*(*int32)(unsafe.Add(a, uint64(n+28))) = ng | 32
	eu = n + 152
	if !guarded && uint64(eu)|(m.MemSize.Load()-uint64(eu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eu))) = eu
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	ev = *(*int64)(unsafe.Add(a, uint64(n)))
	if guarded && uint64(ev+8) >= m.MaxMem || !guarded && uint64(ev+8)|(m.MemSize.Load()-uint64(ev+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ew = *(*int64)(unsafe.Add(a, uint64(ev+8)))
	if guarded && uint64(ew) >= m.MaxMem || !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+8)) >= 1<<48 {
		panic(oob{})
	}
	ex = *(*int64)(unsafe.Add(a, uint64(ew)))
	if guarded && uint64(ex+112) >= m.MaxMem || !guarded && uint64(ex+112)|(m.MemSize.Load()-uint64(ex+112+8)) >= 1<<48 {
		panic(oob{})
	}
	jx = *(*int64)(unsafe.Add(a, uint64(ex+112)))
	if jx == gN {
		W = n
		u = ac
		v = ad
		N = ae
		ai = af
		aq = am
		ar = an
		as = ao
		goto d
	}
	m.StepsLeft = b - 1
	m.T0[jx].(func(*base.Module, int64))(m, n)
	a = m.M
	b = m.StepsLeft
	W = n
	u = ac
	v = ad
	N = ae
	ai = af
	aq = am
	ar = an
	as = ao
	goto d
aA:
	*(*int32)(unsafe.Add(a, uint64(bd))) = 1
	goto bz
gu:
	co = 328
	goto gv
gw:
	m.StepsLeft = b - 1
	mN = Fn8921(m)
	a = m.M
	b = m.StepsLeft
	if a7 != 0 {
		goto hu
	}
	mQ = mN
hv:
	gb = mQ
	goto gx
hu:
	i7 = base.I64_extend_i32_u(a7)
	gE = i7 * base.I64_extend_i32_u(mN)
	mO = base.I32_wrap_i64(gE)
	if uint32(a7) <= uint32(mO) {
		gF = gE
		goto aB
	}
	mP = base.I32_rem_u_s(0-a7, a7)
	if uint32(mP) <= uint32(mO) {
		gF = gE
		goto aB
	}
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	sw = Fn8921(m)
	a = m.M
	b = m.StepsLeft
	i8 = base.I64_extend_i32_u(sw) * i7
	if uint32(base.I32_wrap_i64(i8)) < uint32(mP) {
		goto hw
	}
	gF = i8
aB:
	mQ = base.I32_wrap_i64(int64(uint64(gF) >> 32))
	goto hv
au:
	m.G2 = mR
	gc = gb
	goto at
hx:
	aW = jp
	goto f
gz:
	sz = *(*int32)(unsafe.Add(a, uint64(cp)))
	sA = *(*int32)(unsafe.Add(a, uint64(gG)))
	hY = sz - mV<<(uint(sA)%32)
	goto gA
gB:
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+4)) >= 1<<48 {
		panic(oob{})
	}
	mY = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(D))), base.Ui32(int32(65536))))
	mZ = int32(uint32(mY) >> 16)
	if mZ == mY&65535 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn217(m, D, mZ)
	a = m.M
	b = m.StepsLeft
	gH = base.I64_extend_i32_u(mX)
	goto gE
gC:
	sD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(D))), base.Ui32(dt), base.Ui32(dt+65536)))
	if sD == dt {
		goto av
	}
	goto gD
gF:
	pe = 0
	pf = int64(base.AtomicRmwXchgU64((*uint64)(unsafe.Add(a, uint64(cr))), base.Ui64(pe)))
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	pg = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(U))), base.Ui64(pf^-1)))
	goto gG
gH:
	m.StepsLeft = b - 1
	Fn218(m, D)
	a = m.M
	b = m.StepsLeft
	goto gI
aw:
	m.G2 = base.I32_wrap_i64(gH)
	goto gJ
F:
	jp = 0
	jq = cq + 1
	h3 = *(*int32)(unsafe.Add(a, uint64(i9)))
	if uint64(jq) < uint64(base.I64_extend_i32_u(h3)) {
		goto hy
	}
	jr = jp
hz:
	m7 = mU + 1
	if uint32(m7) < uint32(h3) {
		cq = jr
		mT = h3
		mU = m7
		goto gy
	}
	goto hx
gK:
	ct = 0
	goto ha
gL:
	bw = ah + 16
	jf = gI
hA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = jf - -64
	if uint64(bv) <= uint64(gJ) {
		jm = bv
		goto g9
	}
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(bw)))
	if jg == -1 {
		bw = bw + 8
		jf = gJ
		goto hA
	}
	jh = gJ
	cs = jg
	goto gM
gN:
	bx = int64(uint64(ji) >> 32)
	goto gO
gP:
	by = int64(uint64(bx) >> 16)
	goto gQ
gR:
	bz = int64(uint64(by) >> 8)
	goto gS
gT:
	bA = int64(uint64(bz) >> 4)
	goto gU
gV:
	jj = int64(uint64(bA) >> 2)
	goto gW
gX:
	hZ = 32
	goto gY
gZ:
	h0 = hZ | 16
	goto g0
g1:
	h1 = h0 | 8
	goto g2
g3:
	h2 = h1 | 4
	goto g4
g5:
	m0 = h2 + 2
	goto g6
g7:
	jl = jk
	goto g8
hb:
	cu = jn
hB:
	gl++
	if gl&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = cu
	jo = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(U))), base.Ui64(cu), base.Ui64(cu|gL)))
	if cu != jo {
		cu = jo
		goto hB
	}
	goto hc
hd:
	m2 = m.G2
	m3 = 0
	m.G2 = m3
	ee = int64(*(*uint32)(unsafe.Add(a, uint64(be+12))))
	if guarded && uint64(ee<<3+11969776) >= m.MaxMem || !guarded && uint64(ee<<3+11969776)|(m.MemSize.Load()-uint64(ee<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(ee<<3+11969776)))
	eg = *(*int64)(unsafe.Add(a, uint64(s+40)))
	if guarded && uint64(ef+eg) >= m.MaxMem || !guarded && uint64(ef+eg)|(m.MemSize.Load()-uint64(ef+eg+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ef+eg))) = m3
	if m2 != 1 {
		goto hC
	}
	eh = m.G3
	if guarded && uint64(eh) >= m.MaxMem || !guarded && uint64(eh)|(m.MemSize.Load()-uint64(eh+4)) >= 1<<48 {
		panic(oob{})
	}
	sM = *(*int32)(unsafe.Add(a, uint64(eh)))
	if sM != 0 {
		m.StepsLeft = b - 1
		Fn163(m)
		a = m.M
		b = m.StepsLeft
		aW = bB
		goto f
	}
hC:
	m.G2 = m2
	aW = bB
	goto f
he:
	sN = int32(*(*uint8)(unsafe.Add(a, uint64(s+28))))
	if sN != 1 {
		aW = bB
		goto f
	}
	goto hf
hg:
	m6 = gd
	goto hh
ax:
	m.G2 = m4
	aW = bB
	goto f
hy:
	jr = jq
	goto hz
hi:
	if ds != 0 {
		gf = ds
		goto ho
	}
	goto aA
hj:
	cw = 328
	goto hk
hm:
	pk = *(*int64)(unsafe.Add(a, uint64(bc)))
	pl = *(*int64)(unsafe.Add(a, uint64(d1)))
	if guarded && uint64(en+152) >= m.MaxMem || !guarded && uint64(en+152)|(m.MemSize.Load()-uint64(en+152+8)) >= 1<<48 {
		panic(oob{})
	}
	ep = *(*int64)(unsafe.Add(a, uint64(en+152)))
	sS = *(*int32)(unsafe.Add(a, uint64(bb)+12))
	bN = ge + sS
	if guarded && uint64(ep+base.I64_extend_i32_u(bN)<<3) >= m.MaxMem || !guarded && uint64(ep+base.I64_extend_i32_u(bN)<<3)|(m.MemSize.Load()-uint64(ep+base.I64_extend_i32_u(bN)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(ep+base.I64_extend_i32_u(bN)<<3)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = pm
	if !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+8))) = pl
	if !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+16))) = pk
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+4)) >= 1<<48 {
		panic(oob{})
	}
	sT = *(*int32)(unsafe.Add(a, uint64(T)))
	if !guarded && uint64(h+24)|(m.MemSize.Load()-uint64(h+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h+24))) = sT
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+4)) >= 1<<48 {
		panic(oob{})
	}
	m8 = *(*int32)(unsafe.Add(a, uint64(p)))
	sU = int32(*(*uint8)(unsafe.Add(a, uint64(bu))))
	if sU&4 != 0 {
		goto hD
	}
	na = m8
hE:
	if !guarded && uint64(h+28)|(m.MemSize.Load()-uint64(h+28+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(h+28))) = na
	sV = *(*int32)(unsafe.Add(a, uint64(p)))
	bC = h + 72
	if !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bC))) = bC
	if !guarded && uint64(h+80)|(m.MemSize.Load()-uint64(h+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+80))) = bC
	cx = 0
	if !guarded && uint64(h+128)|(m.MemSize.Load()-uint64(h+128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+128))) = cx
	if !guarded && uint64(h+232)|(m.MemSize.Load()-uint64(h+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+232))) = cx
	*(*int64)(unsafe.Add(a, uint64(h+224))) = cx
	h5 = 0
	*(*uint16)(unsafe.Add(a, uint64(h+116))) = uint16(h5)
	*(*int32)(unsafe.Add(a, uint64(h+112))) = h5
	*(*int64)(unsafe.Add(a, uint64(h+104))) = cx
	*(*int64)(unsafe.Add(a, uint64(h+88))) = cx
	*(*int32)(unsafe.Add(a, uint64(h+40))) = h5
	nb = sV & 16
	if nb != 0 {
		goto hF
	}
	nc = -1
hG:
	*(*int32)(unsafe.Add(a, uint64(h+36))) = nc
	if nb != 0 {
		goto hH
	}
	nd = bN
hI:
	*(*int32)(unsafe.Add(a, uint64(h+32))) = nd
	*(*int32)(unsafe.Add(a, uint64(h+124))) = 1
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	bD = *(*int64)(unsafe.Add(a, uint64(aU)))
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	pn = *(*int64)(unsafe.Add(a, uint64(bD)))
	*(*int64)(unsafe.Add(a, uint64(bC))) = pn
	*(*int64)(unsafe.Add(a, uint64(bD))) = h
	eq = bD + 8
	if !guarded && uint64(eq)|(m.MemSize.Load()-uint64(eq+8)) >= 1<<48 {
		panic(oob{})
	}
	po = *(*int64)(unsafe.Add(a, uint64(eq)))
	if po == 0 {
		goto hJ
	}
hK:
	gM = eo & (js ^ -1)
	du = h4 + 1
	goto hn
hD:
	m9 = m8 | 512
	*(*int32)(unsafe.Add(a, uint64(p))) = m9
	na = m9
	goto hE
hF:
	nc = bN
	goto hG
hH:
	nd = -1
	goto hI
hJ:
	*(*int64)(unsafe.Add(a, uint64(eq))) = h
	goto hK
hp:
	if !guarded && uint64(aX+184)|(m.MemSize.Load()-uint64(aX+184+8)) >= 1<<48 {
		panic(oob{})
	}
	pp = *(*int64)(unsafe.Add(a, uint64(aX+184)))
	cy = pp + 440
	goto hq
hr:
	nf = m.G2
	m.G2 = 0
	er = int64(*(*uint32)(unsafe.Add(a, uint64(d0))))
	if guarded && uint64(er<<3+11969776) >= m.MaxMem || !guarded && uint64(er<<3+11969776)|(m.MemSize.Load()-uint64(er<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	pq = *(*int64)(unsafe.Add(a, uint64(er<<3+11969776)))
	cz = pq + jv
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+8)) >= 1<<48 {
		panic(oob{})
	}
	pr = *(*int64)(unsafe.Add(a, uint64(cz)))
	*(*int64)(unsafe.Add(a, uint64(cz))) = pr + ju
	if nf != 1 {
		goto hL
	}
	es = m.G3
	if guarded && uint64(es) >= m.MaxMem || !guarded && uint64(es)|(m.MemSize.Load()-uint64(es+4)) >= 1<<48 {
		panic(oob{})
	}
	sY = *(*int32)(unsafe.Add(a, uint64(es)))
	if sY != 0 {
		m.StepsLeft = b - 1
		Fn163(m)
		a = m.M
		b = m.StepsLeft
		goto az
	}
hL:
	m.G2 = nf
	goto az
hs:
	if !guarded && uint64(aZ+8)|(m.MemSize.Load()-uint64(aZ+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ+8))) = 0
	goto ht
bA:
	cB = 328
	goto bB
bC:
	if guarded && uint64(L+4) >= m.MaxMem || !guarded && uint64(L+4)|(m.MemSize.Load()-uint64(L+4+4)) >= 1<<48 {
		panic(oob{})
	}
	s2 = *(*int32)(unsafe.Add(a, uint64(L+4)))
	if s2 != 0 {
		h6 = 0
		t = L + 80
		goto bD
	}
	ni = -1
	if !guarded && m.MemSize.Load() < uint64(_consts[77]) {
		panic(oob{})
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if s3 != 0 {
		ap = ni
		goto s
	}
	s4 = 1
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(s4)
	jA = 0
	m.StepsLeft = b - 1
	Fn322(m, 493281, 156, jA, jA)
	a = m.M
	b = m.StepsLeft
	ap = ni
	goto s
bE:
	s6 = int32(*(*uint8)(unsafe.Add(a, uint64(e+8))))
	if s6&1 != 0 {
		ap = h7
		goto s
	}
	jB = e + 48
	jC = *(*int64)(unsafe.Add(a, uint64(jB)))
	if jC == 0 {
		goto hM
	}
	if guarded && uint64(t+40) >= m.MaxMem || !guarded && uint64(t+40)|(m.MemSize.Load()-uint64(t+40+8)) >= 1<<48 {
		panic(oob{})
	}
	pv = *(*int64)(unsafe.Add(a, uint64(t+40)))
	bE = jC + 312
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+4)) >= 1<<48 {
		panic(oob{})
	}
	pw = int64(*(*int32)(unsafe.Add(a, uint64(bE))))
	nk = *(*int32)(unsafe.Add(a, uint64(bE)))
	s7 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(bE))), base.Ui32(nk), base.Ui32((nk+1)&7)))
	px = *(*int64)(unsafe.Add(a, uint64(jB)))
	cD = pv + pw<<6
	F = px
hN:
	eA = m.G1
	if guarded && uint64(eA+8) >= m.MaxMem || !guarded && uint64(eA+8)|(m.MemSize.Load()-uint64(eA+8+4)) >= 1<<48 {
		panic(oob{})
	}
	s8 = *(*int32)(unsafe.Add(a, uint64(eA+8)))
	if s8&520158976 == 0 {
		goto aC
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[79]) {
		panic(oob{})
	}
	s9 = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if s9 != 0 {
		goto aC
	}
	ta = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(ta)
	jD = 0
	m.StepsLeft = b - 1
	Fn322(m, 492574, 2352, jD, jD)
	a = m.M
	b = m.StepsLeft
aC:
	m.StepsLeft = b - 1
	tb = Fn8004(m, F)
	a = m.M
	b = m.StepsLeft
	if tb == 0 {
		goto hO
	}
hP:
	eB = m.G1
	if guarded && uint64(eB+12) >= m.MaxMem || !guarded && uint64(eB+12)|(m.MemSize.Load()-uint64(eB+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cF = int64(*(*uint32)(unsafe.Add(a, uint64(eB+12))))
	if guarded && uint64(F+int64(uint64(cF)>>3)&536870904+152) >= m.MaxMem || !guarded && uint64(F+int64(uint64(cF)>>3)&536870904+152)|(m.MemSize.Load()-uint64(F+int64(uint64(cF)>>3)&536870904+152+8)) >= 1<<48 {
		panic(oob{})
	}
	pB = *(*int64)(unsafe.Add(a, uint64(F+int64(uint64(cF)>>3)&536870904+152)))
	if base.I32_wrap_i64(int64(uint64(pB)>>(uint(cF)%64)))&1 != 0 {
		goto hQ
	}
	m.StepsLeft = b - 1
	Fn8005(m, F, 0)
	a = m.M
	b = m.StepsLeft
aD:
	m.StepsLeft = b - 1
	nm = Fn8048(m, e, t)
	a = m.M
	b = m.StepsLeft
	if nm != -1 {
		goto hR
	}
	pE = *(*int64)(unsafe.Add(a, uint64(o)))
	if pE == 0 {
		goto hS
	}
hT:
	m.StepsLeft = b - 1
	Fn1224(m, cD, o+8, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nn = Fn8048(m, e, t)
	a = m.M
	b = m.StepsLeft
	if nn != -1 {
		goto hU
	}
	gO = e + 48
	bf = t
	jG = cD
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = m.G1
	bg = eE + 1032
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+2)) >= 1<<48 {
		panic(oob{})
	}
	no = int32(*(*uint16)(unsafe.Add(a, uint64(bg))))
	th = no | 8
	*(*uint16)(unsafe.Add(a, uint64(bg))) = uint16(th)
	if !guarded && uint64(eE+1824)|(m.MemSize.Load()-uint64(eE+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	jH = *(*int64)(unsafe.Add(a, uint64(eE+1824)))
	if jH != 0 {
		goto hW
	}
hX:
	m.StepsLeft = b - 1
	Fn921(m)
	a = m.M
	b = m.StepsLeft
	ti = int32(*(*uint16)(unsafe.Add(a, uint64(bg))))
	tj = ti&65527 | no&8
	*(*uint16)(unsafe.Add(a, uint64(bg))) = uint16(tj)
	m.StepsLeft = b - 1
	Fn1222(m, jG, o+8)
	a = m.M
	b = m.StepsLeft
	pF = *(*int64)(unsafe.Add(a, uint64(o)))
	if pF != 0 {
		goto hY
	}
hZ:
	if guarded && uint64(cC+12) >= m.MaxMem || !guarded && uint64(cC+12)|(m.MemSize.Load()-uint64(cC+12+4)) >= 1<<48 {
		panic(oob{})
	}
	eF = int64(*(*uint32)(unsafe.Add(a, uint64(cC+12))))
	if guarded && uint64(eF<<3+11969776) >= m.MaxMem || !guarded && uint64(eF<<3+11969776)|(m.MemSize.Load()-uint64(eF<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	pH = *(*int64)(unsafe.Add(a, uint64(eF<<3+11969776)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	eG = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(eG+24) >= m.MaxMem || !guarded && uint64(eG+24)|(m.MemSize.Load()-uint64(eG+24+8)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int64)(unsafe.Add(a, uint64(eG+24)))
	cH = pH + pI
	*(*int64)(unsafe.Add(a, uint64(e+40))) = cH
	np = *(*int32)(unsafe.Add(a, uint64(e+16)))
	if np&4194304 != 0 {
		goto h0
	}
	cI = base.I64_extend_i32_u(base.B2i32(np&255 == 0))
h1:
	if guarded && uint64(cH+cI<<3+80) >= m.MaxMem || !guarded && uint64(cH+cI<<3+80)|(m.MemSize.Load()-uint64(cH+cI<<3+80+8)) >= 1<<48 {
		panic(oob{})
	}
	bF = *(*int64)(unsafe.Add(a, uint64(cH+cI<<3+80)))
	*(*int64)(unsafe.Add(a, uint64(gO))) = bF
	tl = int32(*(*uint8)(unsafe.Add(a, uint64(e+20))))
	if tl&16 != 0 {
		goto h2
	}
	cJ = 320
h3:
	if guarded && uint64(bF+cJ) >= m.MaxMem || !guarded && uint64(bF+cJ)|(m.MemSize.Load()-uint64(bF+cJ+8)) >= 1<<48 {
		panic(oob{})
	}
	gP = *(*int64)(unsafe.Add(a, uint64(bF+cJ)))
	tm = int32(*(*uint8)(unsafe.Add(a, uint64(e+8))))
	if tm&2 != 0 {
		goto h4
	}
	jI = 16
h5:
	x = gP + jI
	if bf != x {
		goto h6
	}
	gQ = bF
h7:
	if gQ == 0 {
		goto h8
	}
	if guarded && uint64(x+40) >= m.MaxMem || !guarded && uint64(x+40)|(m.MemSize.Load()-uint64(x+40+8)) >= 1<<48 {
		panic(oob{})
	}
	pL = *(*int64)(unsafe.Add(a, uint64(x+40)))
	bG = gQ + 312
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+4)) >= 1<<48 {
		panic(oob{})
	}
	pM = int64(*(*int32)(unsafe.Add(a, uint64(bG))))
	nq = *(*int32)(unsafe.Add(a, uint64(bG)))
	tn = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(bG))), base.Ui32(nq), base.Ui32((nq+1)&7)))
	pN = *(*int64)(unsafe.Add(a, uint64(gO)))
	cK = pL + pM<<6
	G = pN
h9:
	eH = m.G1
	if guarded && uint64(eH+8) >= m.MaxMem || !guarded && uint64(eH+8)|(m.MemSize.Load()-uint64(eH+8+4)) >= 1<<48 {
		panic(oob{})
	}
	to = *(*int32)(unsafe.Add(a, uint64(eH+8)))
	if to&520158976 == 0 {
		goto aE
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[79]) {
		panic(oob{})
	}
	tp = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	if tp != 0 {
		goto aE
	}
	tq = 1
	*(*uint8)(unsafe.Add(a, _consts[80])) = uint8(tq)
	jJ = 0
	m.StepsLeft = b - 1
	Fn322(m, 492574, 2352, jJ, jJ)
	a = m.M
	b = m.StepsLeft
aE:
	m.StepsLeft = b - 1
	tr = Fn8004(m, G)
	a = m.M
	b = m.StepsLeft
	if tr == 0 {
		goto ia
	}
ib:
	eI = m.G1
	if guarded && uint64(eI+12) >= m.MaxMem || !guarded && uint64(eI+12)|(m.MemSize.Load()-uint64(eI+12+4)) >= 1<<48 {
		panic(oob{})
	}
	cM = int64(*(*uint32)(unsafe.Add(a, uint64(eI+12))))
	if guarded && uint64(G+int64(uint64(cM)>>3)&536870904+152) >= m.MaxMem || !guarded && uint64(G+int64(uint64(cM)>>3)&536870904+152)|(m.MemSize.Load()-uint64(G+int64(uint64(cM)>>3)&536870904+152+8)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int64)(unsafe.Add(a, uint64(G+int64(uint64(cM)>>3)&536870904+152)))
	if base.I32_wrap_i64(int64(uint64(pR)>>(uint(cM)%64)))&1 != 0 {
		goto ic
	}
	m.StepsLeft = b - 1
	Fn8005(m, G, 0)
	a = m.M
	b = m.StepsLeft
aF:
	m.StepsLeft = b - 1
	ns = Fn8048(m, e, x)
	a = m.M
	b = m.StepsLeft
	if ns != -1 {
		bh = x
		eL = cK
		eM = gP
		gg = ns
		goto G
	}
	pU = *(*int64)(unsafe.Add(a, uint64(o)))
	if pU == 0 {
		goto id
	}
ie:
	m.StepsLeft = b - 1
	Fn1224(m, cK, o+8, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nt = Fn8048(m, e, x)
	a = m.M
	b = m.StepsLeft
	if nt == -1 {
		bf = x
		jG = cK
		goto hV
	}
	bh = x
	eL = cK
	eM = gP
	gg = nt
G:
	m.StepsLeft = b - 1
	Fn1222(m, eL, o+8)
	a = m.M
	b = m.StepsLeft
	pV = *(*int64)(unsafe.Add(a, uint64(o)))
	if pV != 0 {
		goto ig
	}
ih:
	au = eM
	h8 = gg
	goto bF
hM:
	if guarded && uint64(t+40) >= m.MaxMem || !guarded && uint64(t+40)|(m.MemSize.Load()-uint64(t+40+8)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int64)(unsafe.Add(a, uint64(t+40)))
	cD = pu
	F = 0
	goto hN
aG:
	goto aD
hO:
	cE = F + 184
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+8)) >= 1<<48 {
		panic(oob{})
	}
	py = *(*int64)(unsafe.Add(a, uint64(cE)))
	jE = 88
	m.StepsLeft = b - 1
	pz = Fn1365(m, py+jE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	tc = Fn8004(m, F)
	a = m.M
	b = m.StepsLeft
	pA = *(*int64)(unsafe.Add(a, uint64(cE)))
	m.StepsLeft = b - 1
	Fn1368(m, pA+jE, pz)
	a = m.M
	b = m.StepsLeft
	if tc == 0 {
		goto aG
	}
	goto hP
hQ:
	if guarded && uint64(F+184) >= m.MaxMem || !guarded && uint64(F+184)|(m.MemSize.Load()-uint64(F+184+8)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(F+184)))
	if guarded && uint64(eC+768) >= m.MaxMem || !guarded && uint64(eC+768)|(m.MemSize.Load()-uint64(eC+768+8)) >= 1<<48 {
		panic(oob{})
	}
	cG = *(*int64)(unsafe.Add(a, uint64(eC+768)))
	if guarded && uint64(cG+84) >= m.MaxMem || !guarded && uint64(cG+84)|(m.MemSize.Load()-uint64(cG+84+1)) >= 1<<48 {
		panic(oob{})
	}
	td = int32(*(*uint8)(unsafe.Add(a, uint64(cG+84))))
	if td&16 == 0 {
		m.StepsLeft = b - 1
		Fn8070(m, F)
		a = m.M
		b = m.StepsLeft
		goto aG
	}
	eD = cG + 160
	if !guarded && uint64(eD)|(m.MemSize.Load()-uint64(eD+8)) >= 1<<48 {
		panic(oob{})
	}
	pC = *(*int64)(unsafe.Add(a, uint64(eD)))
	m.StepsLeft = b - 1
	nl = Fn1570(m, pC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8070(m, F)
	a = m.M
	b = m.StepsLeft
	pD = *(*int64)(unsafe.Add(a, uint64(eD)))
	if uint32(nl) < 2 {
		goto aH
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[81]) {
		panic(oob{})
	}
	te = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if te != 0 {
		goto aH
	}
	tf = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(tf)
	jF = 0
	m.StepsLeft = b - 1
	Fn322(m, 492933, 540, jF, jF)
	a = m.M
	b = m.StepsLeft
aH:
	m.StepsLeft = b - 1
	Fn1571(m, pD, nl)
	a = m.M
	b = m.StepsLeft
	goto aD
hR:
	bh = t
	eL = cD
	eM = L
	gg = nm
	goto G
hS:
	if guarded && uint64(t+48) >= m.MaxMem || !guarded && uint64(t+48)|(m.MemSize.Load()-uint64(t+48+4)) >= 1<<48 {
		panic(oob{})
	}
	tg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(t+48))), base.Ui32(int32(1))))
	*(*int64)(unsafe.Add(a, uint64(o))) = t
	goto hT
hU:
	bh = t
	eL = cD
	eM = L
	gg = nn
	goto G
hW:
	m.StepsLeft = b - 1
	Fn7872(m, jH, 1)
	a = m.M
	b = m.StepsLeft
	goto hX
hY:
	pG = 0
	if guarded && uint64(bf+48) >= m.MaxMem || !guarded && uint64(bf+48)|(m.MemSize.Load()-uint64(bf+48+4)) >= 1<<48 {
		panic(oob{})
	}
	tk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bf+48))), base.Ui32(int32(1))))
	*(*int64)(unsafe.Add(a, uint64(o))) = pG
	goto hZ
h0:
	cI = 2
	goto h1
h2:
	cJ = 328
	goto h3
h4:
	jI = 80
	goto h5
h6:
	m.StepsLeft = b - 1
	Fn8488(m, bf)
	a = m.M
	b = m.StepsLeft
	pJ = *(*int64)(unsafe.Add(a, uint64(gO)))
	gQ = pJ
	goto h7
h8:
	if guarded && uint64(x+40) >= m.MaxMem || !guarded && uint64(x+40)|(m.MemSize.Load()-uint64(x+40+8)) >= 1<<48 {
		panic(oob{})
	}
	pK = *(*int64)(unsafe.Add(a, uint64(x+40)))
	cK = pK
	G = 0
	goto h9
aI:
	goto aF
ia:
	cL = G + 184
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+8)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(cL)))
	jK = 88
	m.StepsLeft = b - 1
	pP = Fn1365(m, pO+jK)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ts = Fn8004(m, G)
	a = m.M
	b = m.StepsLeft
	pQ = *(*int64)(unsafe.Add(a, uint64(cL)))
	m.StepsLeft = b - 1
	Fn1368(m, pQ+jK, pP)
	a = m.M
	b = m.StepsLeft
	if ts == 0 {
		goto aI
	}
	goto ib
ic:
	if guarded && uint64(G+184) >= m.MaxMem || !guarded && uint64(G+184)|(m.MemSize.Load()-uint64(G+184+8)) >= 1<<48 {
		panic(oob{})
	}
	eJ = *(*int64)(unsafe.Add(a, uint64(G+184)))
	if guarded && uint64(eJ+768) >= m.MaxMem || !guarded && uint64(eJ+768)|(m.MemSize.Load()-uint64(eJ+768+8)) >= 1<<48 {
		panic(oob{})
	}
	cN = *(*int64)(unsafe.Add(a, uint64(eJ+768)))
	if guarded && uint64(cN+84) >= m.MaxMem || !guarded && uint64(cN+84)|(m.MemSize.Load()-uint64(cN+84+1)) >= 1<<48 {
		panic(oob{})
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint64(cN+84))))
	if tt&16 == 0 {
		m.StepsLeft = b - 1
		Fn8070(m, G)
		a = m.M
		b = m.StepsLeft
		goto aI
	}
	eK = cN + 160
	if !guarded && uint64(eK)|(m.MemSize.Load()-uint64(eK+8)) >= 1<<48 {
		panic(oob{})
	}
	pS = *(*int64)(unsafe.Add(a, uint64(eK)))
	m.StepsLeft = b - 1
	nr = Fn1570(m, pS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn8070(m, G)
	a = m.M
	b = m.StepsLeft
	pT = *(*int64)(unsafe.Add(a, uint64(eK)))
	if uint32(nr) < 2 {
		goto aJ
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[81]) {
		panic(oob{})
	}
	tu = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if tu != 0 {
		goto aJ
	}
	tv = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(tv)
	jL = 0
	m.StepsLeft = b - 1
	Fn322(m, 492933, 540, jL, jL)
	a = m.M
	b = m.StepsLeft
aJ:
	m.StepsLeft = b - 1
	Fn1571(m, pT, nr)
	a = m.M
	b = m.StepsLeft
	goto aF
id:
	if guarded && uint64(x+48) >= m.MaxMem || !guarded && uint64(x+48)|(m.MemSize.Load()-uint64(x+48+4)) >= 1<<48 {
		panic(oob{})
	}
	tw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(x+48))), base.Ui32(int32(1))))
	*(*int64)(unsafe.Add(a, uint64(o))) = x
	goto ie
ig:
	pW = 0
	if guarded && uint64(bh+48) >= m.MaxMem || !guarded && uint64(bh+48)|(m.MemSize.Load()-uint64(bh+48+4)) >= 1<<48 {
		panic(oob{})
	}
	tx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(bh+48))), base.Ui32(int32(1))))
	*(*int64)(unsafe.Add(a, uint64(o))) = pW
	goto ih
bG:
	eO = *(*int64)(unsafe.Add(a, uint64(e+40)))
	h9 = h8 + h6
	pY = m.G0
	V = pY - 32
	m.G0 = V
	if guarded && uint64(au+4) >= m.MaxMem || !guarded && uint64(au+4)|(m.MemSize.Load()-uint64(au+4+4)) >= 1<<48 {
		panic(oob{})
	}
	nu = *(*int32)(unsafe.Add(a, uint64(au+4)))
	if uint32(h9) < uint32(nu) {
		goto ii
	}
	nv = h9 - nu
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+4)) >= 1<<48 {
		panic(oob{})
	}
	ty = *(*int32)(unsafe.Add(a, uint64(au)))
	if uint32(ty) <= uint32(nv) {
		goto ij
	}
	nw = nv
	jM = 16
ik:
	if guarded && uint64(eO - -64) >= m.MaxMem || !guarded && uint64(eO - -64)|(m.MemSize.Load()-uint64(eO - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	tz = *(*int32)(unsafe.Add(a, uint64(eO - -64)))
	m.StepsLeft = b - 1
	Fn8489(m, jM+au, nw, tz)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + 32
	ap = h7
	goto s
ij:
	if guarded && uint64(V+16) >= m.MaxMem || !guarded && uint64(V+16)|(m.MemSize.Load()-uint64(V+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V+16))) = 493329
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(V)+8)) = 247
	*(*int64)(unsafe.Add(a, uint64(V))) = 493281
	m.StepsLeft = b - 1
	Fn1400(m, 493300, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 493344, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ii:
	nw = h9
	jM = 80
	goto ik
bH:
	tA = int32(*(*uint8)(unsafe.Add(a, uint64(bu))))
	if tA&1 != 0 {
		goto il
	}
	m.StepsLeft = b - 1
	jN = Fn1701(m, 3)
	a = m.M
	b = m.StepsLeft
	if jN != 0 {
		goto im
	}
in:
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+4)) >= 1<<48 {
		panic(oob{})
	}
	tB = *(*int32)(unsafe.Add(a, uint64(T)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	pZ = *(*int64)(unsafe.Add(a, uint64(e)))
	ba = pZ
	f9 = tB
	goto bs
il:
	W = 0
	u = ac
	v = ad
	N = ae
	ai = af
	aq = am
	ar = an
	as = ao
	goto d
im:
	eP = m.G1
	if guarded {
		if uint64(eP)+24 >= m.MaxMem {
			panic(oob{})
		}
	}
	jO = jN
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(eP+24)|(m.MemSize.Load()-uint64(eP+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(eP+24))) = 2
	m.StepsLeft = b - 1
	jP = Fn1770(m, jO)
	a = m.M
	b = m.StepsLeft
	if jP != 0 {
		jO = jP
		goto io
	}
	goto in
bI:
	if !guarded && uint64(av+184)|(m.MemSize.Load()-uint64(av+184+8)) >= 1<<48 {
		panic(oob{})
	}
	p0 = *(*int64)(unsafe.Add(a, uint64(av+184)))
	cO = p0 + 440
	goto bJ
bK:
	jS = 328
	goto bL
bM:
	ny = nx | 512
	*(*int32)(unsafe.Add(a, uint64(e+20))) = ny
	gh = ny
	goto bN
bO:
	nA = ap
	goto bP
bQ:
	nB = -1
	goto bR
bT:
	m.StepsLeft = b - 1
	m.T0[jX].(func(*base.Module, int64, int64))(m, aJ, u)
	a = m.M
	b = m.StepsLeft
	goto bU
b4:
	m.StepsLeft = b - 1
	m.T0[j2].(func(*base.Module, int64, int64, int64))(m, aK, d, E)
	a = m.M
	b = m.StepsLeft
	goto b5
b6:
	cT = d + 24
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+4)) >= 1<<48 {
		panic(oob{})
	}
	tM = *(*int32)(unsafe.Add(a, uint64(cT)))
	*(*int32)(unsafe.Add(a, uint64(cT))) = tM | 1792
	goto b7
b8:
	if !guarded && uint64(bk+116)|(m.MemSize.Load()-uint64(bk+116+1)) >= 1<<48 {
		panic(oob{})
	}
	tR = int32(*(*uint8)(unsafe.Add(a, uint64(bk+116))))
	if tR&4 == 0 {
		goto h
	}
	cU = *(*int64)(unsafe.Add(a, uint64(d+56)))
	if cU == 0 {
		goto h
	}
	if guarded && uint64(cU+8) >= m.MaxMem || !guarded && uint64(cU+8)|(m.MemSize.Load()-uint64(cU+8+8)) >= 1<<48 {
		panic(oob{})
	}
	cV = *(*int64)(unsafe.Add(a, uint64(cU+8)))
	if cV == 0 {
		goto h
	}
	tS = *(*int32)(unsafe.Add(a, uint64(d+44)))
	if guarded && uint64(cV+24) >= m.MaxMem || !guarded && uint64(cV+24)|(m.MemSize.Load()-uint64(cV+24+8)) >= 1<<48 {
		panic(oob{})
	}
	eZ = *(*int64)(unsafe.Add(a, uint64(cV+24)))
	if guarded && uint64(eZ+168) >= m.MaxMem || !guarded && uint64(eZ+168)|(m.MemSize.Load()-uint64(eZ+168+4)) >= 1<<48 {
		panic(oob{})
	}
	tT = *(*int32)(unsafe.Add(a, uint64(eZ+168)))
	if tS&(tT-1) != 0 {
		goto h
	}
	goto b9
ip:
	cW = j5 + 32
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+8)) >= 1<<48 {
		panic(oob{})
	}
	j6 = *(*int64)(unsafe.Add(a, uint64(cW)))
	if j6 != 0 {
		gS = j6
		goto ac
	}
	m.StepsLeft = b - 1
	j7 = Fn1785(m)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(cW))) = j7
	j8 = aw + 44
	tW = *(*int32)(unsafe.Add(a, uint64(j8)))
	*(*int32)(unsafe.Add(a, uint64(j8))) = tW | 536870912
	gS = j7
	goto ac
ca:
	if guarded && uint64(aw+8) >= m.MaxMem || !guarded && uint64(aw+8)|(m.MemSize.Load()-uint64(aw+8+4)) >= 1<<48 {
		panic(oob{})
	}
	tV = *(*int32)(unsafe.Add(a, uint64(aw+8)))
	if tV&520093952 == 0 {
		goto ip
	}
	goto cb
cc:
	cX = j9 + 8
	goto cd
cf:
	if guarded && uint64(J+16) >= m.MaxMem || !guarded && uint64(J+16)|(m.MemSize.Load()-uint64(J+16+8)) >= 1<<48 {
		panic(oob{})
	}
	e4 = *(*int64)(unsafe.Add(a, uint64(J+16)))
	if guarded && uint64(e4 - -64) >= m.MaxMem || !guarded && uint64(e4 - -64)|(m.MemSize.Load()-uint64(e4 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	qh = *(*int64)(unsafe.Add(a, uint64(e4 - -64)))
	J = qh
	goto ce
cg:
	e8 = int64(*(*uint32)(unsafe.Add(a, uint64(c1))))
	if guarded && uint64(e8<<3+11969776) >= m.MaxMem || !guarded && uint64(e8<<3+11969776)|(m.MemSize.Load()-uint64(e8<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	e9 = *(*int64)(unsafe.Add(a, uint64(e8<<3+11969776)))
	if guarded && uint64(aj+16) >= m.MaxMem || !guarded && uint64(aj+16)|(m.MemSize.Load()-uint64(aj+16+8)) >= 1<<48 {
		panic(oob{})
	}
	fa = *(*int64)(unsafe.Add(a, uint64(aj+16)))
	if guarded && uint64(fa - -64) >= m.MaxMem || !guarded && uint64(fa - -64)|(m.MemSize.Load()-uint64(fa - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	fb = *(*int64)(unsafe.Add(a, uint64(fa - -64)))
	if guarded && uint64(fb+32) >= m.MaxMem || !guarded && uint64(fb+32)|(m.MemSize.Load()-uint64(fb+32+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(fb+32)))
	if guarded && uint64(e9+fc+a0+136) >= m.MaxMem || !guarded && uint64(e9+fc+a0+136)|(m.MemSize.Load()-uint64(e9+fc+a0+136+8)) >= 1<<48 {
		panic(oob{})
	}
	qk = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(e9+fc+a0+136))), base.Ui64(int64(1))))
	goto h
ch:
	fd = *(*int64)(unsafe.Add(a, uint64(d+8)))
	if guarded && uint64(fd+80) >= m.MaxMem || !guarded && uint64(fd+80)|(m.MemSize.Load()-uint64(fd+80+8)) >= 1<<48 {
		panic(oob{})
	}
	fe = *(*int64)(unsafe.Add(a, uint64(fd+80)))
	if guarded && uint64(fe+192) >= m.MaxMem || !guarded && uint64(fe+192)|(m.MemSize.Load()-uint64(fe+192+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(fe+192)))
	a1 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(a1+112) >= m.MaxMem || !guarded && uint64(a1+112)|(m.MemSize.Load()-uint64(a1+112+4)) >= 1<<48 {
		panic(oob{})
	}
	ib = *(*int32)(unsafe.Add(a, uint64(a1+112)))
	ql = *(*int64)(unsafe.Add(a, uint64(d+56)))
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	qm = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	if ql == qm {
		ic = ib
		goto aK
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[83]) {
		panic(oob{})
	}
	t1 = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	if t1 != 0 {
		ic = ib
		goto aK
	}
	t2 = 1
	*(*uint8)(unsafe.Add(a, _consts[84])) = uint8(t2)
	kb = 0
	m.StepsLeft = b - 1
	Fn322(m, 492192, 398, kb, kb)
	a = m.M
	b = m.StepsLeft
	t3 = *(*int32)(unsafe.Add(a, uint64(a1+112)))
	ic = t3
aK:
	nD = 2
	nE = ib & nD
	t4 = *(*int32)(unsafe.Add(a, uint64(d+44)))
	if 512 <= uint32(t4) {
		goto iq
	}
	gj = 0
ir:
	if ic&1 == 0 {
		gk = gj
		goto aL
	}
	if !guarded && uint64(a1+116)|(m.MemSize.Load()-uint64(a1+116+1)) >= 1<<48 {
		panic(oob{})
	}
	t5 = int32(*(*uint8)(unsafe.Add(a, uint64(a1+116))))
	if t5&1 != 0 {
		gk = gj
		goto aL
	}
	nF = *(*int32)(unsafe.Add(a, uint64(d+24)))
	id = int32(uint32(nF)>>18)&1 | gj
	if nE != 0 {
		goto is
	}
	nG = id | 4
it:
	if nF&131072 != 0 {
		goto iu
	}
	nH = id
iv:
	gk = nH
aL:
	kc = d + 24
	t6 = *(*int32)(unsafe.Add(a, uint64(kc)))
	if nE != 0 {
		goto iw
	}
	nI = -395265
ix:
	*(*int32)(unsafe.Add(a, uint64(kc))) = t6&nI | 2048
	switch gk {
	case 0:
		goto iy
	default:
	case 2:
		nP = 0
		goto iz
	case 6:
		goto iA
	}
	ie = 0
	if !guarded && uint64(d+200)|(m.MemSize.Load()-uint64(d+200+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+200))) = ie
	fh = d + 224
	if !guarded && uint64(fh)|(m.MemSize.Load()-uint64(fh+8)) >= 1<<48 {
		panic(oob{})
	}
	qr = *(*int64)(unsafe.Add(a, uint64(fh)))
	*(*int64)(unsafe.Add(a, uint64(fh))) = 3720
	*(*int64)(unsafe.Add(a, uint64(d+208))) = qr
	ke = d + 28
	uf = *(*int32)(unsafe.Add(a, uint64(ke)))
	*(*int32)(unsafe.Add(a, uint64(ke))) = uf | 2
	m.G2 = ie
	if !guarded && m.MemSize.Load() < uint64(_consts[75]) {
		panic(oob{})
	}
	ug = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if ug == ie {
		goto iB
	}
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int32)(unsafe.Add(a, uint64(k)))
	if int32(uint32(dw)>>16) == dw&65535 {
		goto iC
	}
iD:
	m.StepsLeft = b - 1
	Fn219(m, k)
	a = m.M
	b = m.StepsLeft
H:
	m.StepsLeft = b - 1
	Fn7954(m, d, k, gk^7, 0)
	a = m.M
	b = m.StepsLeft
	qs = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+2)) >= 1<<48 {
		panic(oob{})
	}
	ui = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(k)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	uj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if uj != 0 {
		goto iE
	}
iF:
	fi = m.G3
	if guarded && uint64(fi) >= m.MaxMem || !guarded && uint64(fi)|(m.MemSize.Load()-uint64(fi+4)) >= 1<<48 {
		panic(oob{})
	}
	uk = *(*int32)(unsafe.Add(a, uint64(fi)))
	if uk != 0 {
		goto iG
	}
	m.G2 = 1
aM:
	nP = 1
iz:
	ig = nP
aN:
	if ig != 0 {
		al = H
		goto e
	}
	goto ci
iq:
	gj = nD
	goto ir
is:
	nG = id
	goto it
iu:
	nH = nG
	goto iv
iw:
	nI = -264193
	goto ix
iA:
	if !guarded && uint64(d+200)|(m.MemSize.Load()-uint64(d+200+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+200))) = 1
	ff = d + 224
	if !guarded && uint64(ff)|(m.MemSize.Load()-uint64(ff+8)) >= 1<<48 {
		panic(oob{})
	}
	qo = *(*int64)(unsafe.Add(a, uint64(ff)))
	*(*int64)(unsafe.Add(a, uint64(ff))) = 3720
	*(*int64)(unsafe.Add(a, uint64(d+208))) = qo
	kd = d + 28
	t9 = *(*int32)(unsafe.Add(a, uint64(kd)))
	*(*int32)(unsafe.Add(a, uint64(kd))) = t9 | 2
	nK = 0
	m.G2 = nK
	if !guarded && m.MemSize.Load() < uint64(_consts[75]) {
		panic(oob{})
	}
	ua = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if ua == nK {
		goto iH
	}
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	dv = *(*int32)(unsafe.Add(a, uint64(k)))
	if int32(uint32(dv)>>16) == dv&65535 {
		goto iI
	}
iJ:
	m.StepsLeft = b - 1
	Fn219(m, k)
	a = m.M
	b = m.StepsLeft
I:
	c2 = k + 48
	if guarded && uint64(c2) >= m.MaxMem || !guarded && uint64(c2)|(m.MemSize.Load()-uint64(c2+8)) >= 1<<48 {
		panic(oob{})
	}
	qp = *(*int64)(unsafe.Add(a, uint64(c2)))
	*(*int64)(unsafe.Add(a, uint64(c2))) = qp + 1
	qq = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+2)) >= 1<<48 {
		panic(oob{})
	}
	uc = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(k)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	ud = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if ud != 0 {
		goto iK
	}
iL:
	fg = m.G3
	if guarded && uint64(fg) >= m.MaxMem || !guarded && uint64(fg)|(m.MemSize.Load()-uint64(fg+4)) >= 1<<48 {
		panic(oob{})
	}
	ue = *(*int32)(unsafe.Add(a, uint64(fg)))
	if ue != 0 {
		goto iM
	}
	m.G2 = 1
	ig = 0
	goto aN
iy:
	nJ = 0
	qn = m.G0
	X = qn - 32
	m.G0 = X
	t7 = *(*int32)(unsafe.Add(a, uint64(d+44)))
	m.StepsLeft = b - 1
	t8 = Fn7997(m, d, nJ, t7)
	a = m.M
	b = m.StepsLeft
	if t8 == 0 {
		m.StepsLeft = b - 1
		Fn7998(m, d, nJ)
		a = m.M
		b = m.StepsLeft
		m.G0 = X + 32
		goto aM
	}
	if guarded && uint64(X+16) >= m.MaxMem || !guarded && uint64(X+16)|(m.MemSize.Load()-uint64(X+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X+16))) = 492725
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(X)+8)) = 1168
	*(*int64)(unsafe.Add(a, uint64(X))) = 492574
	m.StepsLeft = b - 1
	Fn1400(m, 492696, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn319(m, 492744, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iH:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	nL = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(k))), base.Ui32(int32(65536))))
	nM = int32(uint32(nL) >> 16)
	if nM == nL&65535 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn217(m, k, nM)
	a = m.M
	b = m.StepsLeft
	goto I
iI:
	ub = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(k))), base.Ui32(dv), base.Ui32(dv+65536)))
	if ub == dv {
		goto I
	}
	goto iJ
iK:
	m.StepsLeft = b - 1
	Fn218(m, k)
	a = m.M
	b = m.StepsLeft
	goto iL
iM:
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	ig = 0
	goto aN
iB:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+4)) >= 1<<48 {
		panic(oob{})
	}
	nN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(k))), base.Ui32(int32(65536))))
	nO = int32(uint32(nN) >> 16)
	if nO == nN&65535 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn217(m, k, nO)
	a = m.M
	b = m.StepsLeft
	goto H
iC:
	uh = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(k))), base.Ui32(dw), base.Ui32(dw+65536)))
	if uh == dw {
		goto H
	}
	goto iD
iE:
	m.StepsLeft = b - 1
	Fn218(m, k)
	a = m.M
	b = m.StepsLeft
	goto iF
iG:
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
	goto aM
cj:
	if guarded && uint64(g+44) >= m.MaxMem || !guarded && uint64(g+44)|(m.MemSize.Load()-uint64(g+44+1)) >= 1<<48 {
		panic(oob{})
	}
	nQ = int32(*(*uint8)(unsafe.Add(a, uint64(g+44))))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	aL = *(*int64)(unsafe.Add(a, uint64(g)))
	nR = int32(*(*uint16)(unsafe.Add(a, uint64(g+42))))
	if nR == 0 {
		goto J
	}
	if nQ&1 != 0 {
		goto iN
	}
	nS = 32
iO:
	if uint32(nR) < uint32(nS) {
		goto iP
	}
iQ:
	nT = 0
	kf = m.G0
	Y = kf - 16
	m.G0 = Y
	kg = g + 42
	um = int32(*(*uint16)(unsafe.Add(a, uint64(kg))))
	if um == nT {
		goto K
	}
	un = 0
	*(*uint16)(unsafe.Add(a, uint64(kg))) = uint16(un)
	if !guarded && uint64(g+45)|(m.MemSize.Load()-uint64(g+45+1)) >= 1<<48 {
		panic(oob{})
	}
	uo = int32(*(*uint8)(unsafe.Add(a, uint64(g+45))))
	if uo&1 != 0 {
		goto aO
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint64(g+44))))
	if up == 1 {
		goto iR
	}
	m.StepsLeft = b - 1
	Fn8014(m, g)
	a = m.M
	b = m.StepsLeft
	qA = *(*int64)(unsafe.Add(a, uint64(g)))
	if qA == 0 {
		goto K
	}
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn8015(m, g, nT)
	a = m.M
	b = m.StepsLeft
	qB = *(*int64)(unsafe.Add(a, uint64(g)))
	if qB != 0 {
		goto aO
	}
K:
	m.G0 = Y + 16
	a2 = m.G1
	if guarded && uint64(a2+47) >= m.MaxMem || !guarded && uint64(a2+47)|(m.MemSize.Load()-uint64(a2+47+1)) >= 1<<48 {
		panic(oob{})
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint64(a2+47))))
	if uq&32 == 0 {
		goto n
	}
	if !guarded && uint64(a2+1824)|(m.MemSize.Load()-uint64(a2+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	fl = *(*int64)(unsafe.Add(a, uint64(a2+1824)))
	if guarded && uint64(fl+32) >= m.MaxMem || !guarded && uint64(fl+32)|(m.MemSize.Load()-uint64(fl+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fl+32))) = 0
	c4 = a2 + 44
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+4)) >= 1<<48 {
		panic(oob{})
	}
	ur = *(*int32)(unsafe.Add(a, uint64(c4)))
	*(*int32)(unsafe.Add(a, uint64(c4))) = ur & -536870913
n:
	if !guarded && uint64(g+45)|(m.MemSize.Load()-uint64(g+45+1)) >= 1<<48 {
		panic(oob{})
	}
	ut = int32(*(*uint8)(unsafe.Add(a, uint64(g+45))))
	if ut != 0 {
		goto aP
	}
	uu = int32(*(*uint8)(unsafe.Add(a, uint64(d+28))))
	if uu&16 == 0 {
		goto aP
	}
	uv = 1
	*(*uint8)(unsafe.Add(a, uint64(g+45))) = uint8(uv)
aP:
	ks = 0
	*(*int64)(unsafe.Add(a, uint64(d+72))) = ks
	c5 = *(*int64)(unsafe.Add(a, uint64(g+8)))
	if c5 != ks {
		goto iS
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = d
iT:
	*(*int64)(unsafe.Add(a, uint64(g+8))) = d
	kt = g + 42
	uw = int32(*(*uint16)(unsafe.Add(a, uint64(kt))))
	ux = uw + 1
	*(*uint16)(unsafe.Add(a, uint64(kt))) = uint16(ux)
	al = H
	goto e
J:
	if nQ&1 != 0 {
		goto n
	}
	if aL == 0 {
		goto n
	}
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	qC = *(*int64)(unsafe.Add(a, uint64(aL)))
	qD = *(*int64)(unsafe.Add(a, uint64(d)))
	if qC == qD {
		goto n
	}
	us = 1
	*(*uint8)(unsafe.Add(a, uint64(g+44))) = uint8(us)
	goto n
iN:
	nS = 64
	goto iO
iP:
	fj = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(fj+32) >= m.MaxMem || !guarded && uint64(fj+32)|(m.MemSize.Load()-uint64(fj+32+8)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int64)(unsafe.Add(a, uint64(fj+32)))
	if qt&2 != 0 {
		goto J
	}
	if guarded && uint64(aL+44) >= m.MaxMem || !guarded && uint64(aL+44)|(m.MemSize.Load()-uint64(aL+44+4)) >= 1<<48 {
		panic(oob{})
	}
	ul = *(*int32)(unsafe.Add(a, uint64(aL+44)))
	if uint32(ul) < 131072 {
		goto J
	}
	goto iQ
iR:
	qu = *(*int64)(unsafe.Add(a, uint64(g)))
	kh = g + 8
	if guarded {
		if uint64(kf)+uint64(_consts[74]) >= m.MaxMem {
			panic(oob{})
		}
	}
	z = qu
iU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gV = 0
	if !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Y)+8)) = gV
	*(*int64)(unsafe.Add(a, uint64(Y))) = gV
	if z == gV {
		goto aQ
	}
	if guarded && uint64(z+72) >= m.MaxMem || !guarded && uint64(z+72)|(m.MemSize.Load()-uint64(z+72+8)) >= 1<<48 {
		panic(oob{})
	}
	ki = *(*int64)(unsafe.Add(a, uint64(z+72)))
	*(*int64)(unsafe.Add(a, uint64(g))) = ki
	if ki != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint64(kh))) = 0
aQ:
	fk = 0
	if guarded && uint64(z+72) >= m.MaxMem || !guarded && uint64(z+72)|(m.MemSize.Load()-uint64(z+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z+72))) = fk
	kj = *(*int64)(unsafe.Add(a, uint64(g)))
	if kj == fk {
		goto iV
	}
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	qv = *(*int64)(unsafe.Add(a, uint64(z)))
	ax = kj
	bl = z
	gW = z
	kk = fk
	bI = g
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = ax + 72
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	qw = *(*int64)(unsafe.Add(a, uint64(ax)))
	if qv != qw {
		goto iX
	}
	if !guarded && uint64(c3)|(m.MemSize.Load()-uint64(c3+8)) >= 1<<48 {
		panic(oob{})
	}
	qx = *(*int64)(unsafe.Add(a, uint64(c3)))
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bI))) = qx
	kl = 0
	*(*int64)(unsafe.Add(a, uint64(c3))) = kl
	if bl != kl {
		goto iY
	}
	km = ax
iZ:
	gX = ax
	gY = km
	gZ = kk
	bJ = bI
i0:
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+8)) >= 1<<48 {
		panic(oob{})
	}
	kn = *(*int64)(unsafe.Add(a, uint64(bJ)))
	if kn != 0 {
		ax = kn
		bl = gX
		gW = gY
		kk = gZ
		bI = bJ
		goto iW
	}
	ko = gX
	kp = gY
	kq = gZ
i1:
	*(*int64)(unsafe.Add(a, uint64(kh))) = kq
	*(*int64)(unsafe.Add(a, uint64(Y)+8)) = ko
	*(*int64)(unsafe.Add(a, uint64(Y))) = kp
	m.StepsLeft = b - 1
	Fn8014(m, Y)
	a = m.M
	b = m.StepsLeft
	qy = *(*int64)(unsafe.Add(a, uint64(Y)))
	if qy != 0 {
		goto aR
	}
i2:
	kr = *(*int64)(unsafe.Add(a, uint64(g)))
	if kr != 0 {
		z = kr
		goto iU
	}
	goto K
iV:
	ko = z
	kp = z
	kq = fk
	goto i1
iX:
	gX = bl
	gY = gW
	gZ = ax
	bJ = c3
	goto i0
iY:
	if guarded && uint64(bl+72) >= m.MaxMem || !guarded && uint64(bl+72)|(m.MemSize.Load()-uint64(bl+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bl+72))) = ax
	km = gW
	goto iZ
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn8015(m, Y, 0)
	a = m.M
	b = m.StepsLeft
	qz = *(*int64)(unsafe.Add(a, uint64(Y)))
	if qz != 0 {
		goto aR
	}
	goto i2
iS:
	if guarded && uint64(c5+72) >= m.MaxMem || !guarded && uint64(c5+72)|(m.MemSize.Load()-uint64(c5+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c5+72))) = d
	goto iT
aS:
	if !guarded && uint64(y+768)|(m.MemSize.Load()-uint64(y+768+8)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(y+768)))
	if guarded && uint64(c8+84) >= m.MaxMem || !guarded && uint64(c8+84)|(m.MemSize.Load()-uint64(c8+84+1)) >= 1<<48 {
		panic(oob{})
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint64(c8+84))))
	if uI&16 != 0 {
		goto i3
	}
	m.StepsLeft = b - 1
	Fn8018(m, ay, d)
	a = m.M
	b = m.StepsLeft
	al = H
	goto e
ck:
	if guarded && uint64(ay+248) >= m.MaxMem || !guarded && uint64(ay+248)|(m.MemSize.Load()-uint64(ay+248+4)) >= 1<<48 {
		panic(oob{})
	}
	uz = *(*int32)(unsafe.Add(a, uint64(ay+248)))
	if uz == 0 {
		goto aS
	}
	if !guarded && uint64(y+52)|(m.MemSize.Load()-uint64(y+52+4)) >= 1<<48 {
		panic(oob{})
	}
	uA = *(*int32)(unsafe.Add(a, uint64(y+52)))
	if (bP|base.B2i32(bO&395264 != 0))&base.B2i32(uA != 1) != 0 {
		goto aS
	}
	goto cl
cm:
	c6 = ay + 184
	if guarded && uint64(c6) >= m.MaxMem || !guarded && uint64(c6)|(m.MemSize.Load()-uint64(c6+8)) >= 1<<48 {
		panic(oob{})
	}
	qE = *(*int64)(unsafe.Add(a, uint64(c6)))
	ak = qE + 88
	nV = 0
	nW = m.G2
	m.G2 = nV
	if !guarded && m.MemSize.Load() < uint64(_consts[75]) {
		panic(oob{})
	}
	uC = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if uC == nV {
		goto i4
	}
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+4)) >= 1<<48 {
		panic(oob{})
	}
	dx = *(*int32)(unsafe.Add(a, uint64(ak)))
	if int32(uint32(dx)>>16) == dx&65535 {
		goto i5
	}
i6:
	m.StepsLeft = b - 1
	Fn219(m, ak)
	a = m.M
	b = m.StepsLeft
aT:
	g0 = base.I64_extend_i32_u(nW)
i7:
	m.StepsLeft = b - 1
	uE = Fn8004(m, ay)
	a = m.M
	b = m.StepsLeft
	qF = *(*int64)(unsafe.Add(a, uint64(c6)))
	c7 = qF + 88
	qG = 0
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+2)) >= 1<<48 {
		panic(oob{})
	}
	uF = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(c7)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	uG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if uG != 0 {
		goto i8
	}
i9:
	if g0 != 1 {
		goto aU
	}
	fm = m.G3
	if guarded && uint64(fm) >= m.MaxMem || !guarded && uint64(fm)|(m.MemSize.Load()-uint64(fm+4)) >= 1<<48 {
		panic(oob{})
	}
	uH = *(*int32)(unsafe.Add(a, uint64(fm)))
	if uH == 0 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
ja:
	if uE == 0 {
		al = H
		goto e
	}
	goto cn
i4:
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+4)) >= 1<<48 {
		panic(oob{})
	}
	nX = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(ak))), base.Ui32(int32(65536))))
	nY = int32(uint32(nX) >> 16)
	if nY == nX&65535 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn217(m, ak, nY)
	a = m.M
	b = m.StepsLeft
	g0 = base.I64_extend_i32_u(nW)
	goto i7
i5:
	uD = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(ak))), base.Ui32(dx), base.Ui32(dx+65536)))
	if uD == dx {
		goto aT
	}
	goto i6
i8:
	m.StepsLeft = b - 1
	Fn218(m, c7)
	a = m.M
	b = m.StepsLeft
	goto i9
aU:
	m.G2 = base.I32_wrap_i64(g0)
	goto ja
i3:
	fn = c8 + 160
	if !guarded && uint64(fn)|(m.MemSize.Load()-uint64(fn+8)) >= 1<<48 {
		panic(oob{})
	}
	bm = *(*int64)(unsafe.Add(a, uint64(fn)))
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	ku = *(*int64)(unsafe.Add(a, uint64(bm)))
	nZ = m.G2
	m.G2 = 0
	fo = m.G1
	if guarded && uint64(fo+12) >= m.MaxMem || !guarded && uint64(fo+12)|(m.MemSize.Load()-uint64(fo+12+4)) >= 1<<48 {
		panic(oob{})
	}
	fp = int64(*(*uint32)(unsafe.Add(a, uint64(fo+12))))
	if guarded && uint64(fp<<3+11969776) >= m.MaxMem || !guarded && uint64(fp<<3+11969776)|(m.MemSize.Load()-uint64(fp<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qH = *(*int64)(unsafe.Add(a, uint64(fp<<3+11969776)))
	c9 = ku + qH
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	qI = *(*int64)(unsafe.Add(a, uint64(c9)))
	*(*int64)(unsafe.Add(a, uint64(c9))) = qI + 1
	if nZ != 1 {
		goto aV
	}
	fq = m.G3
	if guarded && uint64(fq) >= m.MaxMem || !guarded && uint64(fq)|(m.MemSize.Load()-uint64(fq+4)) >= 1<<48 {
		panic(oob{})
	}
	uJ = *(*int32)(unsafe.Add(a, uint64(fq)))
	if uJ == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
jb:
	if !guarded && uint64(bm+8)|(m.MemSize.Load()-uint64(bm+8+8)) >= 1<<48 {
		panic(oob{})
	}
	qJ = *(*int64)(unsafe.Add(a, uint64(bm+8)))
	n0 = base.B2i32(ku != qJ)
	m.StepsLeft = b - 1
	Fn8018(m, ay, d)
	a = m.M
	b = m.StepsLeft
	fr = *(*int64)(unsafe.Add(a, uint64(fn)))
	if uint32(n0) < 2 {
		goto aW
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[81]) {
		panic(oob{})
	}
	uK = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if uK != 0 {
		goto aW
	}
	uL = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(uL)
	kv = 0
	m.StepsLeft = b - 1
	Fn322(m, 492933, 540, kv, kv)
	a = m.M
	b = m.StepsLeft
aW:
	n1 = m.G2
	m.G2 = 0
	fs = m.G1
	if guarded && uint64(fs+12) >= m.MaxMem || !guarded && uint64(fs+12)|(m.MemSize.Load()-uint64(fs+12+4)) >= 1<<48 {
		panic(oob{})
	}
	ft = int64(*(*uint32)(unsafe.Add(a, uint64(fs+12))))
	if guarded && uint64(ft<<3+11969776) >= m.MaxMem || !guarded && uint64(ft<<3+11969776)|(m.MemSize.Load()-uint64(ft<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qK = *(*int64)(unsafe.Add(a, uint64(ft<<3+11969776)))
	da = 8
	if guarded && uint64(fr+da) >= m.MaxMem || !guarded && uint64(fr+da)|(m.MemSize.Load()-uint64(fr+da+8)) >= 1<<48 {
		panic(oob{})
	}
	qL = *(*int64)(unsafe.Add(a, uint64(fr+da)))
	db = qK + (qL + base.I64_extend_i32_s(n0)<<4) + da
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	qM = *(*int64)(unsafe.Add(a, uint64(db)))
	*(*int64)(unsafe.Add(a, uint64(db))) = qM + 1
	if n1 != 1 {
		goto aX
	}
	fu = m.G3
	if guarded && uint64(fu) >= m.MaxMem || !guarded && uint64(fu)|(m.MemSize.Load()-uint64(fu+4)) >= 1<<48 {
		panic(oob{})
	}
	uM = *(*int32)(unsafe.Add(a, uint64(fu)))
	if uM == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
jc:
	al = H
	goto e
aV:
	m.G2 = nZ
	goto jb
aX:
	m.G2 = n1
	goto jc
a3:
	n2 = 0
	qN = m.G0
	O = qN - 48
	m.G0 = O
	m.StepsLeft = b - 1
	uO = Fn7862(m, dc)
	a = m.M
	b = m.StepsLeft
	if uO != 0 {
		ih = n2
		goto aY
	}
	g1 = dc + 720
	bn = dc + 700
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(fv+16) >= m.MaxMem || !guarded && uint64(fv+16)|(m.MemSize.Load()-uint64(fv+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(fv+16)))
	if !guarded && uint64(l0+18)|(m.MemSize.Load()-uint64(l0+18+1)) >= 1<<48 {
		panic(oob{})
	}
	uP = int32(*(*uint8)(unsafe.Add(a, uint64(l0+18))))
	if uP&32 != 0 {
		goto je
	}
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+4)) >= 1<<48 {
		panic(oob{})
	}
	uQ = *(*int32)(unsafe.Add(a, uint64(bn)))
	if uQ == 0 {
		goto aZ
	}
	bK = aM + 352
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	qP = *(*int64)(unsafe.Add(a, uint64(bK)))
	if qP&4 != 0 {
		goto aZ
	}
	dd = 0
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O)+40)) = dd
	*(*int64)(unsafe.Add(a, uint64(O)+32)) = dd
	*(*int64)(unsafe.Add(a, uint64(O)+24)) = dd
	*(*int64)(unsafe.Add(a, uint64(O)+16)) = dd
	*(*int64)(unsafe.Add(a, uint64(O)+8)) = dd
	kw = O + 8
	n3 = 0
	m.StepsLeft = b - 1
	Fn1241(m, kw, n3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qQ = Fn1242(m, g1, kw, 2)
	a = m.M
	b = m.StepsLeft
	uR = *(*int32)(unsafe.Add(a, uint64(bn)))
	if uR == n3 {
		goto z
	}
jf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qR = *(*int64)(unsafe.Add(a, uint64(bK)))
	if qR&4 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn921(m)
	a = m.M
	b = m.StepsLeft
	uS = *(*int32)(unsafe.Add(a, uint64(bn)))
	if uS == 0 {
		goto z
	}
	qS = *(*int64)(unsafe.Add(a, uint64(bK)))
	if qS&4 != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	qT = Fn1242(m, g1, O+8, 2)
	a = m.M
	b = m.StepsLeft
	uT = *(*int32)(unsafe.Add(a, uint64(bn)))
	if uT != 0 {
		goto jf
	}
z:
	m.StepsLeft = b - 1
	Fn1222(m, g1, O+8)
	a = m.M
	b = m.StepsLeft
aZ:
	if guarded && uint64(aM+352) >= m.MaxMem || !guarded && uint64(aM+352)|(m.MemSize.Load()-uint64(aM+352+8)) >= 1<<48 {
		panic(oob{})
	}
	qU = *(*int64)(unsafe.Add(a, uint64(aM+352)))
	if qU&4 != 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	uU = Fn7862(m, dc)
	a = m.M
	b = m.StepsLeft
	if uU == 0 {
		goto jd
	}
	ih = n2
aY:
	m.G0 = O + 48
	if ih != 0 {
		goto o
	}
	goto a4
a1:
	if !guarded && uint64(l0+26)|(m.MemSize.Load()-uint64(l0+26+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+26))) = uint8(n4)
	m.StepsLeft = b - 1
	Fn7823(m, l0)
	a = m.M
	b = m.StepsLeft
	ih = n5
	goto aY
jg:
	n4 = 10
	n5 = -19
	goto a1
a0:
	goto jg
je:
	if guarded && uint64(aM+352) >= m.MaxMem || !guarded && uint64(aM+352)|(m.MemSize.Load()-uint64(aM+352+8)) >= 1<<48 {
		panic(oob{})
	}
	qO = *(*int64)(unsafe.Add(a, uint64(aM+352)))
	if qO&4 != 0 {
		goto a0
	}
	n4 = 12
	n5 = -11
	goto a1
L:
	if guarded && uint64(Z+72) >= m.MaxMem || !guarded && uint64(Z+72)|(m.MemSize.Load()-uint64(Z+72+8)) >= 1<<48 {
		panic(oob{})
	}
	fy = *(*int64)(unsafe.Add(a, uint64(Z+72)))
	if guarded && uint64(fy) >= m.MaxMem || !guarded && uint64(fy)|(m.MemSize.Load()-uint64(fy+8)) >= 1<<48 {
		panic(oob{})
	}
	qV = *(*int64)(unsafe.Add(a, uint64(fy)))
	m.StepsLeft = b - 1
	m.T0[qV].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	n6 = m.G2
	m.G2 = 0
	fz = m.G1
	if guarded && uint64(fz+12) >= m.MaxMem || !guarded && uint64(fz+12)|(m.MemSize.Load()-uint64(fz+12+4)) >= 1<<48 {
		panic(oob{})
	}
	fA = int64(*(*uint32)(unsafe.Add(a, uint64(fz+12))))
	if guarded && uint64(fA<<3+11969776) >= m.MaxMem || !guarded && uint64(fA<<3+11969776)|(m.MemSize.Load()-uint64(fA<<3+11969776+8)) >= 1<<48 {
		panic(oob{})
	}
	qW = *(*int64)(unsafe.Add(a, uint64(fA<<3+11969776)))
	df = qW + ky
	if guarded && uint64(df) >= m.MaxMem || !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+8)) >= 1<<48 {
		panic(oob{})
	}
	qX = *(*int64)(unsafe.Add(a, uint64(df)))
	*(*int64)(unsafe.Add(a, uint64(df))) = qX - 1
	if n6 != 1 {
		goto jh
	}
	fB = m.G3
	if guarded && uint64(fB) >= m.MaxMem || !guarded && uint64(fB)|(m.MemSize.Load()-uint64(fB+4)) >= 1<<48 {
		panic(oob{})
	}
	uY = *(*int32)(unsafe.Add(a, uint64(fB)))
	if uY != 0 {
		m.StepsLeft = b - 1
		Fn163(m)
		a = m.M
		b = m.StepsLeft
		goto o
	}
jh:
	m.G2 = n6
	goto o
}
func Fn9374(m *base.Module, l0 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cT, bL, eE, cU, ma, mb, g, cV, hn, gm, mc, a2, aH, eF, ao, gn int64
	var md, eG, cW, me, ho, mf, eH, cX, mg, hp, hq, cY, mh, hr, eI, mi int64
	var mj, X, hs, cZ, mk, ht, eJ, hu, gp, ml, a3, Y, eK, ap, gq, mm int64
	var eL, c0, mn, hv, mo, eM, c1, mp, hw, hx, c2, mq, hy, mr, hz, ms int64
	var hA, Z, hB, mt, mu, c3, hC, gr, mv, a4, aI, eN, aq, gs, mw, eO int64
	var c4, mx, hD, my, eP, c5, mz, hE, hF, c6, mA, hG, mB, mC, hH, aa int64
	var hI, eQ, mD, eR, gt, hJ, y, eS, mE, eT, mF, eU, gu, gv, bM, mG int64
	var eV, hK, eW, c7, c, mH, a5, hL, hM, gw, mI, ab, mJ, a6, bN, a7 int64
	var a8, eX, i, mK, c8, c9, eY, aw, mL, mM, ca, eZ, w, hN, l, mN int64
	var hO, mO, mP, z, mQ, hP, hQ, hR, ac, da, cb, bO, hS, mR, mS, hT int64
	var hU, ax, hV, e0, hW, hX, mT, hY, mU, cc, hZ, mV, h0, h1, h2, h3 int64
	var mW, h4, mX, a9, h5, h6, gx, mY, ad, mZ, ba, bP, bb, bc, e1, j int64
	var e2, db, e3, ay, m0, m1, cd, e4, aJ, h7, m2, h8, m3, m4, A, m5 int64
	var h9, e5, ia, N, dc, ib, bQ, ic, m6, m7, id, ce, dd, aK, ie, cf int64
	var B, m8, ig, gy, cg, az, e6, ih, ii, ij, bR, e7, ik, de, df, gz int64
	var m9, il, na, ch, im, nb, in, nc, bd, io, e8, gA, ip, nd, ae, e int64
	var h, k, ne, nf, ci, ng, iq, p, dg, nh, ni, C, nj, ir, is, it int64
	var iu, iv, nk, nl, iw, e9, nm, ix, gB, iy, nn, af, cj, fa, fb, ck int64
	var cl, no, iz, np, dh, iA, di, nq, be, iB, iC, gC, nr, bf, dj, fc int64
	var dk, ns, cm, iD, nt, iE, nu, iF, fd, gD, iG, nv, bg, q, dl, fe int64
	var dm, ff, fg, ar, nw, iH, fh, nx, iI, dn, gE, gF, iJ, ny, bh, iK int64
	var do, nz, bS, iL, nA, nB, D, iM, dp, gG, dq, iN, nC, bi, E, bj int64
	var nD, dr, nE, nF, iO, ds, nG, nH, F, nI, iP, nJ, nK, aL, iQ, nL int64
	var iR, gH, iS, nM, bk, nN, aM, O, fi, bT, aN, nO, iT, dt, iU, iV int64
	var nP, nQ, G, nR, iW, iX, iY, iZ, i0, P, du, dv, nS, dw, i1, nT int64
	var nU, r, fj, i2, gI, i3, fk, cn, dx, nV, i4, nW, dy, dz, co, i5 int64
	var i6, cp, cq, fl, i7, fm, cr, dA, i8, nX, aO, i9, nY, cs, gJ, ja int64
	var nZ, ag, bU, H, dB, n0, jb, bV, n1, jc, fn, n2, jd, je, dC, n3 int64
	var jf, n4, n5, fo, n6, n7, jg, n8, jh, n9, oa, ob, gK, ji, dD, oc int64
	var bW, ct, fp, jj, fq, cu, dE, jk, od, aP, jl, oe, cv, gL, gM, jm int64
	var of, bl, cw, fr, jn, og, oh, bX, jo, oi, oj, bm, jp, fs, gN, jq int64
	var ok, bn, x, ah, bo, ol, jr, dF, om, on, I, oo, js, jt, ju, jv int64
	var ft, op, oq, bp, jw, gO, jx, or, bq, os, br, aQ, fu, bY, ot, jy int64
	var ou, ov, J, ow, jz, jA, fv, jB, n, dG, cx, bZ, jC, ox, oy, jD int64
	var cy, jE, aR, dH, dI, as, jF, gP, fw, dJ, jG, cz, dK, fx, jH, fy int64
	var bs, bt, fz, jI, cA, jJ, oz, jK, oA, cB, jL, jM, oB, bu, jN, gQ int64
	var jO, oC, bv, oD, bw, K, fA, b0, ai, oE, jP, oF, oG, L, oH, jQ int64
	var jR, jS, Q, dL, jT, jU, jV, dM, oI, dN, jW, oJ, oK, s, fB, jX int64
	var gR, jY, fC, cC, dO, oL, jZ, oM, dP, dQ, cD, j0, j1, gS, j2, oN int64
	var bx, aA, oO, dR, j3, fD, dS, oP, j4, oQ, j5, j6, dT, fE, gT, j7 int64
	var oR, by, aS, dU, at, gU, fF, f, oS, t, cE, oT, oU, oV, fG, fH int64
	var oW, oX, oY, oZ, dV, o0, fI, o1, b1, j8, o2, j9, dW, gV, ka, gW int64
	var o3, aj, o4, bz, bA, o5, dX, kb, cF, dY, o6, kc, kd, o7, bB, o8 int64
	var R, aT, o9, dZ, fJ, d0, pa, pb, b2, ke, pc, fK, b3, kf, pd, bC int64
	var pe, S, aU, pf, d1, fL, d2, pg, cG, kg, ph, bD, pi, T, aV, pj int64
	var d3, fM, d4, pk, d, U, kh, fN, ki, b4, kj, pl, bE, aB, fO, pm int64
	var kk, pn, ak, aC, po, d5, pp, pq, pr, aW, kl, km, kn, ps, ko, fP int64
	var pt, kp, fQ, kq, fR, fS, gX, u, fT, v, fU, pu, fV, pv, gY, fW int64
	var fX, pw, px, al, aD, py, d6, pz, pA, pB, aX, kr, ks, kt, pC, ku int64
	var fY, pD, kv, d7, pE, cH, cI, pF, fZ, bF, pG, gZ, cJ, au, d8, pH int64
	var kw, cK, f0, pI, pJ, am, aE, pK, d9, pL, pM, pN, aY, kx, ky, kz int64
	var pO, kA, f1, pP, kB, kC, o, kD, b5, f2, pQ, pR, pS, g0, kE, pT int64
	var kF, kG, kH, ea, kI, f3, g1, pU, an, aF, pV, eb, pW, pX, pY, aZ int64
	var kJ, kK, kL, pZ, kM, f4, p0, f5, ec, g2, f6, aG, p1, p2, p3, ed int64
	var ee, ef, p4, p5, kN, f7, p6, eg, g3, g4, kO, p7, bG, cL, f8, kP int64
	var p8, p9, b6, kQ, qa, qb, kR, kS, eh, qc, kT, f9, g5, g6, qd, bH int64
	var ei, ga, kU, b7, kV, qe, qf, kW, ej, kX, kY, qg, kZ, qh, qi, b8 int64
	var k0, qj, k1, gb, k2, g7, qk, bI, k3, gc, av, k4, k5, ql, bJ, qm int64
	var V, a0, qn, ek, gd, el, qo, cM, k6, qp, k7, cN, ge, em, gf, en int64
	var qq, k8, gg, qr, gh, b9, k9, qs, bK, qt, W, a1, qu, eo, gi, ep int64
	var qv, la, cO, lb, qw, lc int64
	var eq, qx, qy, ld, g8, qz, qA, le, g9, qB, qC, lf, ha, qD, hb, gj int32
	var qE, er, qF, es, gk, qG, cP, qH, qI, qJ, qK, qL, qM, qN, qO, qP int32
	var lg, hc, lh, li, lj, qQ, qR, qS, qT, qU, qV, qW, qX, qY, lk, hd int32
	var ll, qZ, q0, q1, lm, ln, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb int32
	var rc, rd, he, re, rf, rg, rh, ri, rj, rk, rl, rm, lo, lp, lq, rn int32
	var ro, rp, rq, rr, rs, rt, ru, rv, rw, lr, gl, rx, ry, ls, hf, lt int32
	var lu, hg, lv, hh, lw, lx, ly, lz, rz, et, rA, rB, rC, rD, rE, rF int32
	var rG, rH, rI, lA, eu, rJ, rK, rL, lB, hi, lC, rM, rN, rO, rP, lD int32
	var lE, rQ, cQ, lF, ev, rR, rS, rT, lG, hj, lH, lI, hk, lJ, hl, lK int32
	var lL, lM, lN, rU, cR, lO, ew, rV, rW, cS, rX, rY, lP, lQ, rZ, lR int32
	var lS, ex, r0, lT, r1, r2, r3, r4, r5, r6, lU, lV, hm, lW, lX, r7 int32
	var r8, r9, sa, sb, ey, sc, sd, se, sf, ez, sg, eA, lY, sh, eB, si int32
	var sj, sk, eC, sl, sm, eD, sn, so, sp, sq, sr, ss, st, su, sv, sw int32
	var lZ, sx, l1, l2, l3, sy, sz, sA, l4, sB, l5, l6, l7, l8, l9 int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = o0, pQ, qq, qx, qZ, rM, r3, r7, r8, r9, sm, so, sw, sy, sA
	cT = 0
	eq = 0
	bL = l0 + 8
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+8)) >= 1<<48 {
		panic(oob{})
	}
	eE = *(*int64)(unsafe.Add(a, uint64(bL)))
	if guarded && uint64(eE+1432) >= m.MaxMem || !guarded && uint64(eE+1432)|(m.MemSize.Load()-uint64(eE+1432+8)) >= 1<<48 {
		panic(oob{})
	}
	cU = *(*int64)(unsafe.Add(a, uint64(eE+1432)))
	m.StepsLeft = b - 1
	ma = Fn1785(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qx = Fn9370(m, l0, eq)
	a = m.M
	b = m.StepsLeft
	mb = m.G0
	g = mb - 48
	m.G0 = g
	cV = *(*int64)(unsafe.Add(a, uint64(bL)))
	if guarded && uint64(cV+688) >= m.MaxMem || !guarded && uint64(cV+688)|(m.MemSize.Load()-uint64(cV+688+4)) >= 1<<48 {
		panic(oob{})
	}
	qy = *(*int32)(unsafe.Add(a, uint64(cV+688)))
	if eq < qy {
		goto aG
	}
	ht = cV
aH:
	eJ = l0 + 48
	if !guarded && uint64(eJ)|(m.MemSize.Load()-uint64(eJ+4)) >= 1<<48 {
		panic(oob{})
	}
	qA = *(*int32)(unsafe.Add(a, uint64(eJ)))
	if 0 < qA {
		goto aI
	}
	c3 = ht
aJ:
	if guarded && uint64(c3+640) >= m.MaxMem || !guarded && uint64(c3+640)|(m.MemSize.Load()-uint64(c3+640+4)) >= 1<<48 {
		panic(oob{})
	}
	qC = *(*int32)(unsafe.Add(a, uint64(c3+640)))
	if 0 < qC {
		goto aK
	}
aL:
	m.G0 = g + 48
	eR = *(*int64)(unsafe.Add(a, uint64(bL)))
	if guarded && uint64(eR+688) >= m.MaxMem || !guarded && uint64(eR+688)|(m.MemSize.Load()-uint64(eR+688+4)) >= 1<<48 {
		panic(oob{})
	}
	hb = *(*int32)(unsafe.Add(a, uint64(eR+688)))
	if hb == 0 {
		cP = eq
		goto k
	}
	gt = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if hb != 1 {
		goto aM
	}
	gv = cT
	gk = eq
aN:
	bM = gt + gv*56
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+8)) >= 1<<48 {
		panic(oob{})
	}
	mG = *(*int64)(unsafe.Add(a, uint64(bM)))
	if mG == 0 {
		cP = gk
		goto k
	}
	if !guarded && uint64(bM+24)|(m.MemSize.Load()-uint64(bM+24+8)) >= 1<<48 {
		panic(oob{})
	}
	eV = *(*int64)(unsafe.Add(a, uint64(bM+24)))
	if guarded && uint64(eV+310) >= m.MaxMem || !guarded && uint64(eV+310)|(m.MemSize.Load()-uint64(eV+310+1)) >= 1<<48 {
		panic(oob{})
	}
	qG = int32(*(*uint8)(unsafe.Add(a, uint64(eV+310))))
	if qG != 1 {
		cP = gk
		goto k
	}
	cP = gk | base.I32_wrap_i64(int64(1)<<(uint(gv)%64))
k:
	if cU == 0 {
		goto M
	}
	if guarded && uint64(cU) >= m.MaxMem || !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+8)) >= 1<<48 {
		panic(oob{})
	}
	hK = *(*int64)(unsafe.Add(a, uint64(cU)))
	if hK == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	m.T0[hK].(func(*base.Module, int64))(m, l0)
	a = m.M
	b = m.StepsLeft
aO:
	m.StepsLeft = b - 1
	qb = Fn1785(m)
	a = m.M
	b = m.StepsLeft
	kR = qb - ma
	if 1000000 <= kR {
		goto aP
	}
aQ:
	k1 = l0 + 8
	gb = *(*int64)(unsafe.Add(a, uint64(k1)))
	if guarded && uint64(gb+688) >= m.MaxMem || !guarded && uint64(gb+688)|(m.MemSize.Load()-uint64(gb+688+4)) >= 1<<48 {
		panic(oob{})
	}
	sv = *(*int32)(unsafe.Add(a, uint64(gb+688)))
	if 0 < sv {
		goto aR
	}
aS:
	gh = l0 + 88
	if !guarded && uint64(gh)|(m.MemSize.Load()-uint64(gh+8)) >= 1<<48 {
		panic(oob{})
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(gh)))
	if b9 == 0 {
		goto N
	}
	k9 = b9 + 88
	m.StepsLeft = b - 1
	qs = Fn1365(m, k9)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(b9+80) >= m.MaxMem || !guarded && uint64(b9+80)|(m.MemSize.Load()-uint64(b9+80+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b9+80))) = -1
	bK = b9 + 96
	if !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+8)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int64)(unsafe.Add(a, uint64(bK)))
	if qt != bK {
		goto O
	}
aT:
	m.StepsLeft = b - 1
	Fn1368(m, k9, qs)
	a = m.M
	b = m.StepsLeft
	la = *(*int64)(unsafe.Add(a, uint64(gh)))
	cO = la + 48
	l4 = 0
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+4)) >= 1<<48 {
		panic(oob{})
	}
	sB = *(*int32)(unsafe.Add(a, uint64(cO)))
	if sB == l4 {
		goto aU
	}
	lb = la + 56
	m.StepsLeft = b - 1
	qw = Fn1365(m, lb)
	a = m.M
	b = m.StepsLeft
	l5 = *(*int32)(unsafe.Add(a, uint64(cO)))
	switch l5 + 1 {
	case 0:
		goto aV
	case 1:
		l6 = l4
		goto aW
	default:
	}
	*(*int32)(unsafe.Add(a, uint64(cO))) = l5 - 1
aV:
	l6 = 1
aW:
	m.StepsLeft = b - 1
	Fn1368(m, lb, qw)
	a = m.M
	b = m.StepsLeft
	l7 = l6
aX:
	if l7 != 0 {
		goto N
	}
	lc = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 2802, lc, lc)
	a = m.M
	b = m.StepsLeft
N:
	l8 = 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	l9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(l0))), base.Ui32(l8)))
	if l9 != l8 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn8962(m, l0)
	a = m.M
	b = m.StepsLeft
aZ:
	m.StepsLeft = b
	return
aG:
	hn = cT
	gm = 16
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+40)|(m.MemSize.Load()-uint64(l0+40+8)) >= 1<<48 {
		panic(oob{})
	}
	mc = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	a2 = mc + gm
	if guarded && uint64(a2-16) >= m.MaxMem || !guarded && uint64(a2-16)|(m.MemSize.Load()-uint64(a2-16+8)) >= 1<<48 {
		panic(oob{})
	}
	aH = *(*int64)(unsafe.Add(a, uint64(a2-16)))
	if aH == 0 {
		goto P
	}
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+8)) >= 1<<48 {
		panic(oob{})
	}
	eF = *(*int64)(unsafe.Add(a, uint64(a2)))
	if guarded && uint64(eF+328) >= m.MaxMem || !guarded && uint64(eF+328)|(m.MemSize.Load()-uint64(eF+328+8)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int64)(unsafe.Add(a, uint64(eF+328)))
	gn = 0
	ld = 0
	if ao == gn {
		g8 = ld
		goto Q
	}
	m.StepsLeft = b - 1
	md = Fn1206(m, ao+48, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(md) == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	mf = Fn1206(m, ao+16, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(mf) != 0 {
		g8 = ld
		goto Q
	}
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	eH = *(*int64)(unsafe.Add(a, uint64(ao)))
	if guarded && uint64(eH) >= m.MaxMem || !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+8)) >= 1<<48 {
		panic(oob{})
	}
	cX = *(*int64)(unsafe.Add(a, uint64(eH)))
	if cX != 0 {
		goto a2
	}
	hp = gn
a3:
	m.StepsLeft = b - 1
	Fn9572(m, hp, 545397, 0)
	a = m.M
	b = m.StepsLeft
a4:
	g8 = -110
Q:
	if g8 == 0 {
		goto P
	}
	hq = 0
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	cY = *(*int64)(unsafe.Add(a, uint64(aH)))
	if cY != hq {
		goto a5
	}
	hr = hq
a6:
	if !guarded && uint64(aH+88)|(m.MemSize.Load()-uint64(aH+88+4)) >= 1<<48 {
		panic(oob{})
	}
	qz = *(*int32)(unsafe.Add(a, uint64(aH+88)))
	eI = 32
	mi = *(*int64)(unsafe.Add(a, uint64(aH+eI)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+40)) = mi
	*(*int32)(unsafe.Add(a, uint64(g)+32)) = qz
	mj = m.G0
	X = mj - eI
	m.G0 = X
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+16)) = 623801
	*(*int64)(unsafe.Add(a, uint64(X)+8)) = g + eI
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+24)) = X + 8
	m.StepsLeft = b - 1
	Fn9609(m, 636710, hr, X+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + eI
P:
	hs = hn + 1
	cZ = *(*int64)(unsafe.Add(a, uint64(bL)))
	if guarded && uint64(cZ+688) >= m.MaxMem || !guarded && uint64(cZ+688)|(m.MemSize.Load()-uint64(cZ+688+4)) >= 1<<48 {
		panic(oob{})
	}
	mk = int64(*(*int32)(unsafe.Add(a, uint64(cZ+688))))
	if hs < mk {
		hn = hs
		gm = gm + 56
		goto a0
	}
	ht = cZ
	goto aH
a1:
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	eG = *(*int64)(unsafe.Add(a, uint64(ao)))
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+8)) >= 1<<48 {
		panic(oob{})
	}
	cW = *(*int64)(unsafe.Add(a, uint64(eG)))
	if cW != 0 {
		goto a7
	}
	ho = gn
a8:
	m.StepsLeft = b - 1
	Fn9572(m, ho, 545364, 0)
	a = m.M
	b = m.StepsLeft
	goto a4
a7:
	if guarded && uint64(cW+8) >= m.MaxMem || !guarded && uint64(cW+8)|(m.MemSize.Load()-uint64(cW+8+8)) >= 1<<48 {
		panic(oob{})
	}
	me = *(*int64)(unsafe.Add(a, uint64(cW+8)))
	ho = me
	goto a8
a2:
	if guarded && uint64(cX+8) >= m.MaxMem || !guarded && uint64(cX+8)|(m.MemSize.Load()-uint64(cX+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mg = *(*int64)(unsafe.Add(a, uint64(cX+8)))
	hp = mg
	goto a3
a5:
	if guarded && uint64(cY+8) >= m.MaxMem || !guarded && uint64(cY+8)|(m.MemSize.Load()-uint64(cY+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mh = *(*int64)(unsafe.Add(a, uint64(cY+8)))
	hr = mh
	goto a6
aI:
	hu = 0
	gp = 16
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	ml = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	a3 = ml + gp
	if guarded && uint64(a3-16) >= m.MaxMem || !guarded && uint64(a3-16)|(m.MemSize.Load()-uint64(a3-16+8)) >= 1<<48 {
		panic(oob{})
	}
	Y = *(*int64)(unsafe.Add(a, uint64(a3-16)))
	if Y == 0 {
		goto R
	}
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+8)) >= 1<<48 {
		panic(oob{})
	}
	eK = *(*int64)(unsafe.Add(a, uint64(a3)))
	if guarded && uint64(eK+40) >= m.MaxMem || !guarded && uint64(eK+40)|(m.MemSize.Load()-uint64(eK+40+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(eK+40)))
	gq = 0
	le = 0
	if ap == gq {
		g9 = le
		goto S
	}
	m.StepsLeft = b - 1
	mm = Fn1206(m, ap+48, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(mm) == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	mo = Fn1206(m, ap+16, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(mo) != 0 {
		g9 = le
		goto S
	}
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	eM = *(*int64)(unsafe.Add(a, uint64(ap)))
	if guarded && uint64(eM) >= m.MaxMem || !guarded && uint64(eM)|(m.MemSize.Load()-uint64(eM+8)) >= 1<<48 {
		panic(oob{})
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(eM)))
	if c1 != 0 {
		goto bb
	}
	hw = gq
bc:
	m.StepsLeft = b - 1
	Fn9572(m, hw, 545397, 0)
	a = m.M
	b = m.StepsLeft
bd:
	g9 = -110
S:
	if g9 == 0 {
		goto R
	}
	hx = 0
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+8)) >= 1<<48 {
		panic(oob{})
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(Y)))
	if c2 != hx {
		goto be
	}
	hy = hx
bf:
	if guarded && uint64(Y - -64) >= m.MaxMem || !guarded && uint64(Y - -64)|(m.MemSize.Load()-uint64(Y - -64 + 4)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int32)(unsafe.Add(a, uint64(Y - -64)))
	if !guarded && uint64(Y+96)|(m.MemSize.Load()-uint64(Y+96+8)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int64)(unsafe.Add(a, uint64(Y+96)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+24)) = mr
	*(*int32)(unsafe.Add(a, uint64(g)+16)) = qB
	hz = 16
	ms = m.G0
	hA = 32
	Z = ms - hA
	m.G0 = Z
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+16)) = 623851
	*(*int64)(unsafe.Add(a, uint64(Z)+8)) = g + hz
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+24)) = Z + 8
	m.StepsLeft = b - 1
	Fn9609(m, 636710, hy, Z+hz)
	a = m.M
	b = m.StepsLeft
	m.G0 = Z + hA
R:
	hB = hu + 1
	mt = int64(*(*int32)(unsafe.Add(a, uint64(eJ))))
	if hB < mt {
		hu = hB
		gp = gp + 40
		goto a9
	}
	mu = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	c3 = mu
	goto aJ
ba:
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	eL = *(*int64)(unsafe.Add(a, uint64(ap)))
	if guarded && uint64(eL) >= m.MaxMem || !guarded && uint64(eL)|(m.MemSize.Load()-uint64(eL+8)) >= 1<<48 {
		panic(oob{})
	}
	c0 = *(*int64)(unsafe.Add(a, uint64(eL)))
	if c0 != 0 {
		goto bg
	}
	hv = gq
bh:
	m.StepsLeft = b - 1
	Fn9572(m, hv, 545364, 0)
	a = m.M
	b = m.StepsLeft
	goto bd
bg:
	if guarded && uint64(c0+8) >= m.MaxMem || !guarded && uint64(c0+8)|(m.MemSize.Load()-uint64(c0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mn = *(*int64)(unsafe.Add(a, uint64(c0+8)))
	hv = mn
	goto bh
bb:
	if guarded && uint64(c1+8) >= m.MaxMem || !guarded && uint64(c1+8)|(m.MemSize.Load()-uint64(c1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mp = *(*int64)(unsafe.Add(a, uint64(c1+8)))
	hw = mp
	goto bc
be:
	if guarded && uint64(c2+8) >= m.MaxMem || !guarded && uint64(c2+8)|(m.MemSize.Load()-uint64(c2+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int64)(unsafe.Add(a, uint64(c2+8)))
	hy = mq
	goto bf
aK:
	hC = 0
	gr = 16
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	a4 = mv + gr
	if guarded && uint64(a4-16) >= m.MaxMem || !guarded && uint64(a4-16)|(m.MemSize.Load()-uint64(a4-16+8)) >= 1<<48 {
		panic(oob{})
	}
	aI = *(*int64)(unsafe.Add(a, uint64(a4-16)))
	if aI == 0 {
		goto T
	}
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+8)) >= 1<<48 {
		panic(oob{})
	}
	eN = *(*int64)(unsafe.Add(a, uint64(a4)))
	if guarded && uint64(eN+160) >= m.MaxMem || !guarded && uint64(eN+160)|(m.MemSize.Load()-uint64(eN+160+8)) >= 1<<48 {
		panic(oob{})
	}
	aq = *(*int64)(unsafe.Add(a, uint64(eN+160)))
	gs = 0
	lf = 0
	if aq == gs {
		ha = lf
		goto U
	}
	m.StepsLeft = b - 1
	mw = Fn1206(m, aq+48, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(mw) == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	my = Fn1206(m, aq+16, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(my) != 0 {
		ha = lf
		goto U
	}
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	eP = *(*int64)(unsafe.Add(a, uint64(aq)))
	if guarded && uint64(eP) >= m.MaxMem || !guarded && uint64(eP)|(m.MemSize.Load()-uint64(eP+8)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int64)(unsafe.Add(a, uint64(eP)))
	if c5 != 0 {
		goto bk
	}
	hE = gs
bl:
	m.StepsLeft = b - 1
	Fn9572(m, hE, 545397, 0)
	a = m.M
	b = m.StepsLeft
bm:
	ha = -110
U:
	if ha == 0 {
		goto T
	}
	hF = 0
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(aI)))
	if c6 != hF {
		goto bn
	}
	hG = hF
bo:
	if !guarded && uint64(aI+80)|(m.MemSize.Load()-uint64(aI+80+4)) >= 1<<48 {
		panic(oob{})
	}
	qD = *(*int32)(unsafe.Add(a, uint64(aI+80)))
	mB = *(*int64)(unsafe.Add(a, uint64(aI+24)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = mB
	*(*int32)(unsafe.Add(a, uint64(g))) = qD
	mC = m.G0
	hH = 32
	aa = mC - hH
	m.G0 = aa
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+16)) = 623906
	*(*int64)(unsafe.Add(a, uint64(aa)+8)) = g
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+24)) = aa + 8
	m.StepsLeft = b - 1
	Fn9609(m, 636710, hG, aa+16)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + hH
T:
	hI = hC + 1
	eQ = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(eQ+640) >= m.MaxMem || !guarded && uint64(eQ+640)|(m.MemSize.Load()-uint64(eQ+640+4)) >= 1<<48 {
		panic(oob{})
	}
	mD = int64(*(*int32)(unsafe.Add(a, uint64(eQ+640))))
	if hI < mD {
		hC = hI
		gr = gr + 32
		goto bi
	}
	goto aL
bj:
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	eO = *(*int64)(unsafe.Add(a, uint64(aq)))
	if guarded && uint64(eO) >= m.MaxMem || !guarded && uint64(eO)|(m.MemSize.Load()-uint64(eO+8)) >= 1<<48 {
		panic(oob{})
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(eO)))
	if c4 != 0 {
		goto bp
	}
	hD = gs
bq:
	m.StepsLeft = b - 1
	Fn9572(m, hD, 545364, 0)
	a = m.M
	b = m.StepsLeft
	goto bm
bp:
	if guarded && uint64(c4+8) >= m.MaxMem || !guarded && uint64(c4+8)|(m.MemSize.Load()-uint64(c4+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mx = *(*int64)(unsafe.Add(a, uint64(c4+8)))
	hD = mx
	goto bq
bk:
	if guarded && uint64(c5+8) >= m.MaxMem || !guarded && uint64(c5+8)|(m.MemSize.Load()-uint64(c5+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mz = *(*int64)(unsafe.Add(a, uint64(c5+8)))
	hE = mz
	goto bl
bn:
	if guarded && uint64(c6+8) >= m.MaxMem || !guarded && uint64(c6+8)|(m.MemSize.Load()-uint64(c6+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mA = *(*int64)(unsafe.Add(a, uint64(c6+8)))
	hG = mA
	goto bo
aM:
	hJ = base.I64_extend_i32_u(hb)
	if guarded {
		if uint64(gt) >= m.MaxMem {
			panic(oob{})
		}
	}
	y = gt
	eS = cT
	gj = eq
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	mE = *(*int64)(unsafe.Add(a, uint64(y)))
	if mE == 0 {
		er = gj
		goto V
	}
	if !guarded && uint64(y+24)|(m.MemSize.Load()-uint64(y+24+8)) >= 1<<48 {
		panic(oob{})
	}
	eT = *(*int64)(unsafe.Add(a, uint64(y+24)))
	if guarded && uint64(eT+310) >= m.MaxMem || !guarded && uint64(eT+310)|(m.MemSize.Load()-uint64(eT+310+1)) >= 1<<48 {
		panic(oob{})
	}
	qE = int32(*(*uint8)(unsafe.Add(a, uint64(eT+310))))
	if qE != 1 {
		er = gj
		goto V
	}
	er = gj | base.I32_wrap_i64(int64(1)<<(uint(eS)%64))
V:
	if !guarded && uint64(y+56)|(m.MemSize.Load()-uint64(y+56+8)) >= 1<<48 {
		panic(oob{})
	}
	mF = *(*int64)(unsafe.Add(a, uint64(y+56)))
	if mF == 0 {
		es = er
		goto W
	}
	if !guarded && uint64(y+80)|(m.MemSize.Load()-uint64(y+80+8)) >= 1<<48 {
		panic(oob{})
	}
	eU = *(*int64)(unsafe.Add(a, uint64(y+80)))
	if guarded && uint64(eU+310) >= m.MaxMem || !guarded && uint64(eU+310)|(m.MemSize.Load()-uint64(eU+310+1)) >= 1<<48 {
		panic(oob{})
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint64(eU+310))))
	if qF != 1 {
		es = er
		goto W
	}
	es = er | base.I32_wrap_i64(int64(2)<<(uint(eS)%64))
W:
	gu = eS + 2
	if hJ&4294967294 != gu {
		y = y + 112
		eS = gu
		gj = es
		goto br
	}
	if hJ&1 == 0 {
		cP = es
		goto k
	}
	gv = gu
	gk = es
	goto aN
M:
	eW = 0
	c7 = l0 + 8
	c = *(*int64)(unsafe.Add(a, uint64(c7)))
	mH = m.G0
	a5 = mH - 16
	m.G0 = a5
	hL = l0 + 48
	qH = *(*int32)(unsafe.Add(a, uint64(hL)))
	if 0 < qH {
		goto bs
	}
bt:
	h4 = 16
	m.G0 = a5 + h4
	mX = m.G0
	a9 = mX - h4
	m.G0 = a9
	h5 = l0 + 48
	qQ = *(*int32)(unsafe.Add(a, uint64(h5)))
	if 0 < qQ {
		goto bu
	}
bv:
	in = 16
	m.G0 = a9 + in
	nc = m.G0
	bd = nc - in
	m.G0 = bd
	io = l0 + 8
	e8 = *(*int64)(unsafe.Add(a, uint64(io)))
	if guarded && uint64(e8+688) >= m.MaxMem || !guarded && uint64(e8+688)|(m.MemSize.Load()-uint64(e8+688+4)) >= 1<<48 {
		panic(oob{})
	}
	q2 = *(*int32)(unsafe.Add(a, uint64(e8+688)))
	if 0 < q2 {
		goto bw
	}
bx:
	m.G0 = bd + 16
	ix = l0 + 48
	rk = *(*int32)(unsafe.Add(a, uint64(ix)))
	if rk <= 0 {
		goto X
	}
	gB = 24
	iy = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	nn = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	af = nn + gB
	if guarded && uint64(af-24) >= m.MaxMem || !guarded && uint64(af-24)|(m.MemSize.Load()-uint64(af-24+8)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int64)(unsafe.Add(a, uint64(af-24)))
	if cj == 0 {
		goto v
	}
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+8)) >= 1<<48 {
		panic(oob{})
	}
	fa = *(*int64)(unsafe.Add(a, uint64(af)))
	if guarded && uint64(af-8) >= m.MaxMem || !guarded && uint64(af-8)|(m.MemSize.Load()-uint64(af-8+8)) >= 1<<48 {
		panic(oob{})
	}
	fb = *(*int64)(unsafe.Add(a, uint64(af-8)))
	ck = cj + 1760
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+8)) >= 1<<48 {
		panic(oob{})
	}
	cl = *(*int64)(unsafe.Add(a, uint64(ck)))
	if cl != 0 {
		goto bz
	}
bA:
	if guarded && uint64(fa+8) >= m.MaxMem || !guarded && uint64(fa+8)|(m.MemSize.Load()-uint64(fa+8+8)) >= 1<<48 {
		panic(oob{})
	}
	di = *(*int64)(unsafe.Add(a, uint64(fa+8)))
	if di == 0 {
		goto bB
	}
	if guarded && uint64(di+1480) >= m.MaxMem || !guarded && uint64(di+1480)|(m.MemSize.Load()-uint64(di+1480+8)) >= 1<<48 {
		panic(oob{})
	}
	be = *(*int64)(unsafe.Add(a, uint64(di+1480)))
	if guarded && uint64(be+10) >= m.MaxMem || !guarded && uint64(be+10)|(m.MemSize.Load()-uint64(be+10+1)) >= 1<<48 {
		panic(oob{})
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint64(be+10))))
	if rl&14 == 0 {
		goto v
	}
	if guarded && uint64(be+9) >= m.MaxMem || !guarded && uint64(be+9)|(m.MemSize.Load()-uint64(be+9+1)) >= 1<<48 {
		panic(oob{})
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint64(be+9))))
	if rm != 0 {
		goto bC
	}
	lo = 3
bD:
	lp = lo
bE:
	if guarded && uint64(cj+1596) >= m.MaxMem || !guarded && uint64(cj+1596)|(m.MemSize.Load()-uint64(cj+1596+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cj+1596))) = lp
v:
	iB = iy + 1
	lq = *(*int32)(unsafe.Add(a, uint64(ix)))
	if iB < base.I64_extend_i32_s(lq) {
		gB = gB + 40
		iy = iB
		goto by
	}
	if lq <= 0 {
		goto X
	}
	iC = 0
	gC = 24
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	bf = nr + gC
	if guarded && uint64(bf-24) >= m.MaxMem || !guarded && uint64(bf-24)|(m.MemSize.Load()-uint64(bf-24+8)) >= 1<<48 {
		panic(oob{})
	}
	dj = *(*int64)(unsafe.Add(a, uint64(bf-24)))
	if dj == 0 {
		goto w
	}
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+8)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(bf)))
	dk = fc + 8
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int64)(unsafe.Add(a, uint64(dk)))
	if ns == 0 {
		goto w
	}
	if !guarded && uint64(fc+16)|(m.MemSize.Load()-uint64(fc+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cm = *(*int64)(unsafe.Add(a, uint64(fc+16)))
	if cm == 0 {
		goto bG
	}
	if guarded && uint64(dj+1760) >= m.MaxMem || !guarded && uint64(dj+1760)|(m.MemSize.Load()-uint64(dj+1760+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dj+1760))) = cm
	nt = *(*int64)(unsafe.Add(a, uint64(dk)))
	if guarded && uint64(cm+80) >= m.MaxMem || !guarded && uint64(cm+80)|(m.MemSize.Load()-uint64(cm+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cm+80))) = nt
w:
	iE = iC + 1
	nu = int64(*(*int32)(unsafe.Add(a, uint64(l0+48))))
	if iE < nu {
		iC = iE
		gC = gC + 40
		goto bF
	}
X:
	iF = l0 + 8
	fd = *(*int64)(unsafe.Add(a, uint64(iF)))
	if guarded && uint64(fd+688) >= m.MaxMem || !guarded && uint64(fd+688)|(m.MemSize.Load()-uint64(fd+688+4)) >= 1<<48 {
		panic(oob{})
	}
	rn = *(*int32)(unsafe.Add(a, uint64(fd+688)))
	if 0 < rn {
		goto bH
	}
bI:
	iI = l0 + 8
	dn = *(*int64)(unsafe.Add(a, uint64(iI)))
	if guarded && uint64(dn+688) >= m.MaxMem || !guarded && uint64(dn+688)|(m.MemSize.Load()-uint64(dn+688+4)) >= 1<<48 {
		panic(oob{})
	}
	rr = *(*int32)(unsafe.Add(a, uint64(dn+688)))
	if 0 < rr {
		goto bJ
	}
bK:
	nB = m.G0
	D = nB - 32
	m.G0 = D
	iM = l0 + 8
	dp = *(*int64)(unsafe.Add(a, uint64(iM)))
	if guarded && uint64(dp+688) >= m.MaxMem || !guarded && uint64(dp+688)|(m.MemSize.Load()-uint64(dp+688+4)) >= 1<<48 {
		panic(oob{})
	}
	rt = *(*int32)(unsafe.Add(a, uint64(dp+688)))
	if 0 < rt {
		goto bL
	}
bM:
	iR = l0 + 48
	lr = *(*int32)(unsafe.Add(a, uint64(iR)))
	if 0 < lr {
		goto bN
	}
bO:
	m.G0 = D + 32
	i6 = l0 + 8
	cp = *(*int64)(unsafe.Add(a, uint64(i6)))
	if guarded && uint64(cp+688) >= m.MaxMem || !guarded && uint64(cp+688)|(m.MemSize.Load()-uint64(cp+688+4)) >= 1<<48 {
		panic(oob{})
	}
	rA = *(*int32)(unsafe.Add(a, uint64(cp+688)))
	if 0 < rA {
		goto bP
	}
	cs = cp
bQ:
	if guarded && uint64(cs+640) >= m.MaxMem || !guarded && uint64(cs+640)|(m.MemSize.Load()-uint64(cs+640+4)) >= 1<<48 {
		panic(oob{})
	}
	rB = *(*int32)(unsafe.Add(a, uint64(cs+640)))
	if 0 < rB {
		goto bR
	}
	bW = cs
bS:
	if guarded && uint64(bW+688) >= m.MaxMem || !guarded && uint64(bW+688)|(m.MemSize.Load()-uint64(bW+688+4)) >= 1<<48 {
		panic(oob{})
	}
	rC = *(*int32)(unsafe.Add(a, uint64(bW+688)))
	if 0 < rC {
		goto bT
	}
	cv = bW
bU:
	if guarded && uint64(cv+640) >= m.MaxMem || !guarded && uint64(cv+640)|(m.MemSize.Load()-uint64(cv+640+4)) >= 1<<48 {
		panic(oob{})
	}
	rD = *(*int32)(unsafe.Add(a, uint64(cv+640)))
	if 0 < rD {
		goto bV
	}
bW:
	oj = m.G0
	bm = oj - 16
	m.G0 = bm
	jp = l0 + 8
	fs = *(*int64)(unsafe.Add(a, uint64(jp)))
	if guarded && uint64(fs+688) >= m.MaxMem || !guarded && uint64(fs+688)|(m.MemSize.Load()-uint64(fs+688+4)) >= 1<<48 {
		panic(oob{})
	}
	rE = *(*int32)(unsafe.Add(a, uint64(fs+688)))
	if 0 < rE {
		goto bX
	}
bY:
	oq = m.G0
	bp = oq - 16
	m.G0 = bp
	jw = l0 + 48
	lA = *(*int32)(unsafe.Add(a, uint64(jw)))
	if 0 < lA {
		goto bZ
	}
b0:
	jM = 16
	m.G0 = bp + jM
	oB = m.G0
	bu = oB - jM
	m.G0 = bu
	jN = l0 + 48
	lF = *(*int32)(unsafe.Add(a, uint64(jN)))
	if 0 < lF {
		goto b1
	}
b2:
	m.G0 = bu + 16
	j1 = l0 + 48
	lO = *(*int32)(unsafe.Add(a, uint64(j1)))
	if 0 < lO {
		goto b3
	}
b4:
	m.G0 = bm + 16
	dT = *(*int64)(unsafe.Add(a, uint64(c7)))
	if guarded && uint64(dT+688) >= m.MaxMem || !guarded && uint64(dT+688)|(m.MemSize.Load()-uint64(dT+688+4)) >= 1<<48 {
		panic(oob{})
	}
	rX = *(*int32)(unsafe.Add(a, uint64(dT+688)))
	if 0 < rX {
		goto b5
	}
b6:
	j9 = l0 + 8
	dW = *(*int64)(unsafe.Add(a, uint64(j9)))
	if guarded && uint64(dW+688) >= m.MaxMem || !guarded && uint64(dW+688)|(m.MemSize.Load()-uint64(dW+688+4)) >= 1<<48 {
		panic(oob{})
	}
	r6 = *(*int32)(unsafe.Add(a, uint64(dW+688)))
	if 0 < r6 {
		goto b7
	}
b8:
	fK = l0 + 88
	if !guarded && uint64(fK)|(m.MemSize.Load()-uint64(fK+8)) >= 1<<48 {
		panic(oob{})
	}
	b3 = *(*int64)(unsafe.Add(a, uint64(fK)))
	if b3 != 0 {
		goto b9
	}
ca:
	d = m.G0
	U = d + -64
	m.G0 = U
	sa = int32(*(*uint8)(unsafe.Add(a, uint64(l0+16))))
	if sa&2 != 0 {
		goto x
	}
	kh = l0 + 8
	fN = *(*int64)(unsafe.Add(a, uint64(kh)))
	if guarded && uint64(fN+688) >= m.MaxMem || !guarded && uint64(fN+688)|(m.MemSize.Load()-uint64(fN+688+4)) >= 1<<48 {
		panic(oob{})
	}
	sb = *(*int32)(unsafe.Add(a, uint64(fN+688)))
	if sb <= 0 {
		goto x
	}
	ki = l0 + 40
	b4 = 48
	kj = 0
	ey = 0
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pl = *(*int64)(unsafe.Add(a, uint64(ki)))
	bE = pl + b4
	if guarded && uint64(bE-48) >= m.MaxMem || !guarded && uint64(bE-48)|(m.MemSize.Load()-uint64(bE-48+8)) >= 1<<48 {
		panic(oob{})
	}
	aB = *(*int64)(unsafe.Add(a, uint64(bE-48)))
	if aB == 0 {
		eA = ey
		goto y
	}
	if guarded && uint64(bE-24) >= m.MaxMem || !guarded && uint64(bE-24)|(m.MemSize.Load()-uint64(bE-24+8)) >= 1<<48 {
		panic(oob{})
	}
	fO = *(*int64)(unsafe.Add(a, uint64(bE-24)))
	if guarded && uint64(fO+9) >= m.MaxMem || !guarded && uint64(fO+9)|(m.MemSize.Load()-uint64(fO+9+1)) >= 1<<48 {
		panic(oob{})
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint64(fO+9))))
	if sc != 1 {
		eA = ey
		goto y
	}
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+8)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int64)(unsafe.Add(a, uint64(aB)))
	if !guarded && uint64(aB+136)|(m.MemSize.Load()-uint64(aB+136+4)) >= 1<<48 {
		panic(oob{})
	}
	sd = *(*int32)(unsafe.Add(a, uint64(aB+136)))
	m.StepsLeft = b - 1
	se = Fn9332(m, pm, sd)
	a = m.M
	b = m.StepsLeft
	if se != 0 {
		eA = ey
		goto y
	}
	kk = aB + 136
	sf = *(*int32)(unsafe.Add(a, uint64(kk)))
	pn = m.G0
	ak = pn - 32
	m.G0 = ak
	ez = *(*int32)(unsafe.Add(a, uint64(kk)))
	aC = *(*int64)(unsafe.Add(a, uint64(aB)))
	if guarded && uint64(aC+332) >= m.MaxMem || !guarded && uint64(aC+332)|(m.MemSize.Load()-uint64(aC+332+4)) >= 1<<48 {
		panic(oob{})
	}
	sg = *(*int32)(unsafe.Add(a, uint64(aC+332)))
	if uint32(sg) <= uint32(ez) {
		goto cc
	}
	if guarded && uint64(aC+288) >= m.MaxMem || !guarded && uint64(aC+288)|(m.MemSize.Load()-uint64(aC+288+8)) >= 1<<48 {
		panic(oob{})
	}
	fP = *(*int64)(unsafe.Add(a, uint64(aC+288)))
	if guarded && uint64(fP+base.I64_extend_i32_u(ez)*416+80) >= m.MaxMem || !guarded && uint64(fP+base.I64_extend_i32_u(ez)*416+80)|(m.MemSize.Load()-uint64(fP+base.I64_extend_i32_u(ez)*416+80+8)) >= 1<<48 {
		panic(oob{})
	}
	pt = *(*int64)(unsafe.Add(a, uint64(fP+base.I64_extend_i32_u(ez)*416+80)))
	kp = pt
cd:
	m.G0 = ak + 32
	fQ = *(*int64)(unsafe.Add(a, uint64(ki)))
	if guarded && uint64(fQ+b4) >= m.MaxMem || !guarded && uint64(fQ+b4)|(m.MemSize.Load()-uint64(fQ+b4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fQ+b4))) = kp
	eA = int32(int64(int32(1)<<(uint(sf)%32)) | int64(ey))
y:
	kq = kj + 1
	fR = *(*int64)(unsafe.Add(a, uint64(kh)))
	if guarded && uint64(fR+688) >= m.MaxMem || !guarded && uint64(fR+688)|(m.MemSize.Load()-uint64(fR+688+4)) >= 1<<48 {
		panic(oob{})
	}
	lY = *(*int32)(unsafe.Add(a, uint64(fR+688)))
	if kq < base.I64_extend_i32_s(lY) {
		b4 = b4 + 56
		kj = kq
		ey = eA
		goto cb
	}
	if lY <= 0 {
		goto x
	}
	fS = l0 + 40
	gX = 0
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = gX * 56
	fT = *(*int64)(unsafe.Add(a, uint64(fS)))
	if guarded && uint64(u+fT) >= m.MaxMem || !guarded && uint64(u+fT)|(m.MemSize.Load()-uint64(u+fT+8)) >= 1<<48 {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, uint64(u+fT)))
	if v == 0 {
		goto Y
	}
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	fU = *(*int64)(unsafe.Add(a, uint64(v)))
	if guarded && uint64(fU+288) >= m.MaxMem || !guarded && uint64(fU+288)|(m.MemSize.Load()-uint64(fU+288+8)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int64)(unsafe.Add(a, uint64(fU+288)))
	fV = v + 136
	if !guarded && uint64(fV)|(m.MemSize.Load()-uint64(fV+4)) >= 1<<48 {
		panic(oob{})
	}
	pv = int64(*(*uint32)(unsafe.Add(a, uint64(fV))))
	gY = pu + pv*416
	fW = gY + 8
	sh = *(*int32)(unsafe.Add(a, uint64(fV)))
	if int32(uint32(eA)>>(uint(sh)%32))&1 == 0 {
		goto Y
	}
	fX = *(*int64)(unsafe.Add(a, uint64(fS)))
	if guarded && uint64(fX+u+48) >= m.MaxMem || !guarded && uint64(fX+u+48)|(m.MemSize.Load()-uint64(fX+u+48+8)) >= 1<<48 {
		panic(oob{})
	}
	pw = *(*int64)(unsafe.Add(a, uint64(fX+u+48)))
	px = m.G0
	al = px - 32
	m.G0 = al
	eB = *(*int32)(unsafe.Add(a, uint64(v+136)))
	aD = *(*int64)(unsafe.Add(a, uint64(v)))
	if guarded && uint64(aD+332) >= m.MaxMem || !guarded && uint64(aD+332)|(m.MemSize.Load()-uint64(aD+332+4)) >= 1<<48 {
		panic(oob{})
	}
	si = *(*int32)(unsafe.Add(a, uint64(aD+332)))
	if uint32(si) <= uint32(eB) {
		goto cf
	}
	if guarded && uint64(aD+288) >= m.MaxMem || !guarded && uint64(aD+288)|(m.MemSize.Load()-uint64(aD+288+8)) >= 1<<48 {
		panic(oob{})
	}
	fY = *(*int64)(unsafe.Add(a, uint64(aD+288)))
	if guarded && uint64(fY+base.I64_extend_i32_u(eB)*416+80) >= m.MaxMem || !guarded && uint64(fY+base.I64_extend_i32_u(eB)*416+80)|(m.MemSize.Load()-uint64(fY+base.I64_extend_i32_u(eB)*416+80+8)) >= 1<<48 {
		panic(oob{})
	}
	pD = *(*int64)(unsafe.Add(a, uint64(fY+base.I64_extend_i32_u(eB)*416+80)))
	kv = pD
cg:
	m.G0 = al + 32
	if pw != kv {
		goto Z
	}
	d7 = 0
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(U)+56)) = d7
	*(*int64)(unsafe.Add(a, uint64(U)+48)) = d7
	*(*int64)(unsafe.Add(a, uint64(U)+40)) = d7
	*(*int64)(unsafe.Add(a, uint64(U)+32)) = d7
	*(*int64)(unsafe.Add(a, uint64(U)+24)) = d7
	if guarded && uint64(d+-40) >= m.MaxMem || !guarded && uint64(d+-40)|(m.MemSize.Load()-uint64(d+-40+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+-40))) = 0
	if guarded && uint64(d+-24) >= m.MaxMem || !guarded && uint64(d+-24)|(m.MemSize.Load()-uint64(d+-24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+-24))) = 509
	pE = m.G1
	if guarded && uint64(d+-32) >= m.MaxMem || !guarded && uint64(d+-32)|(m.MemSize.Load()-uint64(d+-32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+-32))) = pE
	cH = d + -16
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cH))) = cH
	if guarded && uint64(d+-8) >= m.MaxMem || !guarded && uint64(d+-8)|(m.MemSize.Load()-uint64(d+-8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+-8))) = cH
	cI = 100
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pF = Fn1365(m, fW)
	a = m.M
	b = m.StepsLeft
	fZ = m.G1
	bF = d + -16
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+8)) >= 1<<48 {
		panic(oob{})
	}
	pG = *(*int64)(unsafe.Add(a, uint64(bF)))
	if pG == bF {
		goto ci
	}
cj:
	if guarded && uint64(fZ+24) >= m.MaxMem || !guarded && uint64(fZ+24)|(m.MemSize.Load()-uint64(fZ+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(fZ+24))) = 2
	m.StepsLeft = b - 1
	Fn1368(m, fW, pF)
	a = m.M
	b = m.StepsLeft
	f0 = *(*int64)(unsafe.Add(a, uint64(fS)))
	if guarded && uint64(f0+u+48) >= m.MaxMem || !guarded && uint64(f0+u+48)|(m.MemSize.Load()-uint64(f0+u+48+8)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int64)(unsafe.Add(a, uint64(f0+u+48)))
	pJ = m.G0
	am = pJ - 32
	m.G0 = am
	eC = *(*int32)(unsafe.Add(a, uint64(v+136)))
	aE = *(*int64)(unsafe.Add(a, uint64(v)))
	if guarded && uint64(aE+332) >= m.MaxMem || !guarded && uint64(aE+332)|(m.MemSize.Load()-uint64(aE+332+4)) >= 1<<48 {
		panic(oob{})
	}
	sl = *(*int32)(unsafe.Add(a, uint64(aE+332)))
	if uint32(sl) <= uint32(eC) {
		goto ck
	}
	if guarded && uint64(aE+288) >= m.MaxMem || !guarded && uint64(aE+288)|(m.MemSize.Load()-uint64(aE+288+8)) >= 1<<48 {
		panic(oob{})
	}
	f1 = *(*int64)(unsafe.Add(a, uint64(aE+288)))
	if guarded && uint64(f1+base.I64_extend_i32_u(eC)*416+80) >= m.MaxMem || !guarded && uint64(f1+base.I64_extend_i32_u(eC)*416+80)|(m.MemSize.Load()-uint64(f1+base.I64_extend_i32_u(eC)*416+80+8)) >= 1<<48 {
		panic(oob{})
	}
	pP = *(*int64)(unsafe.Add(a, uint64(f1+base.I64_extend_i32_u(eC)*416+80)))
	kB = pP
cl:
	m.G0 = am + 32
	if pI != kB {
		g2 = cI
		goto aa
	}
	kC = m.G0
	o = kC + -64
	m.G0 = o
	kD = 9223372036854775807
	if cI == kD {
		goto cm
	}
	b5 = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+56)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o)+48)) = b5
	*(*int64)(unsafe.Add(a, uint64(o)+40)) = b5
	*(*int64)(unsafe.Add(a, uint64(o)+32)) = b5
	*(*int64)(unsafe.Add(a, uint64(o)+24)) = b5
	*(*int64)(unsafe.Add(a, uint64(o)+16)) = b5
	if cI < b5 {
		goto cn
	}
	pQ = 1116544
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	pR = *(*int64)(unsafe.Add(a, _consts[3]))
	pS = m.G1
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+64)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o)+56)) = pS
	g0 = kC + -48
	m.StepsLeft = b - 1
	Fn1716(m, g0, 971, 0)
	a = m.M
	b = m.StepsLeft
	kE = cI + pR
	*(*int64)(unsafe.Add(a, uint64(o)+32)) = kE
	m.StepsLeft = b - 1
	Fn1723(m, g0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn921(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sm = Fn1727(m, g0)
	a = m.M
	b = m.StepsLeft
	pT = *(*int64)(unsafe.Add(a, _consts[3]))
	kF = kE - pT
	kG = 0
	if kG < kF {
		goto co
	}
	kH = kG
cp:
	ea = kH
ab:
	m.G0 = o - -64
	if ea == 0 {
		goto cq
	}
	kI = ea
cr:
	f3 = *(*int64)(unsafe.Add(a, uint64(fS)))
	if guarded && uint64(f3+u+48) >= m.MaxMem || !guarded && uint64(f3+u+48)|(m.MemSize.Load()-uint64(f3+u+48+8)) >= 1<<48 {
		panic(oob{})
	}
	g1 = *(*int64)(unsafe.Add(a, uint64(f3+u+48)))
	pU = m.G0
	an = pU - 32
	m.G0 = an
	eD = *(*int32)(unsafe.Add(a, uint64(v+136)))
	aF = *(*int64)(unsafe.Add(a, uint64(v)))
	if guarded && uint64(aF+332) >= m.MaxMem || !guarded && uint64(aF+332)|(m.MemSize.Load()-uint64(aF+332+4)) >= 1<<48 {
		panic(oob{})
	}
	sn = *(*int32)(unsafe.Add(a, uint64(aF+332)))
	if uint32(sn) <= uint32(eD) {
		goto cs
	}
	if guarded && uint64(aF+288) >= m.MaxMem || !guarded && uint64(aF+288)|(m.MemSize.Load()-uint64(aF+288+8)) >= 1<<48 {
		panic(oob{})
	}
	f4 = *(*int64)(unsafe.Add(a, uint64(aF+288)))
	if guarded && uint64(f4+base.I64_extend_i32_u(eD)*416+80) >= m.MaxMem || !guarded && uint64(f4+base.I64_extend_i32_u(eD)*416+80)|(m.MemSize.Load()-uint64(f4+base.I64_extend_i32_u(eD)*416+80+8)) >= 1<<48 {
		panic(oob{})
	}
	p0 = *(*int64)(unsafe.Add(a, uint64(f4+base.I64_extend_i32_u(eD)*416+80)))
	f5 = p0
ct:
	m.G0 = an + 32
	so = base.B2i32(g1 != f5)
	if g1 != f5 {
		goto cu
	}
	ec = ea
cv:
	if g1 != f5 {
		g2 = ec
		goto aa
	}
	if ec != 0 {
		cI = ec
		goto ch
	}
	g2 = ec
aa:
	f6 = m.G1
	if guarded && uint64(f6+24) >= m.MaxMem || !guarded && uint64(f6+24)|(m.MemSize.Load()-uint64(f6+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f6+24))) = 0
	aG = d + -16
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+8)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int64)(unsafe.Add(a, uint64(aG)))
	if aG == p1 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	p3 = Fn1365(m, fW)
	a = m.M
	b = m.StepsLeft
	ed = *(*int64)(unsafe.Add(a, uint64(aG)))
	ee = d + -8
	if guarded && uint64(ee) >= m.MaxMem || !guarded && uint64(ee)|(m.MemSize.Load()-uint64(ee+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(ee)))
	if guarded && uint64(ed+8) >= m.MaxMem || !guarded && uint64(ed+8)|(m.MemSize.Load()-uint64(ed+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ed+8))) = ef
	if guarded && uint64(ef) >= m.MaxMem || !guarded && uint64(ef)|(m.MemSize.Load()-uint64(ef+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ef))) = ed
	*(*int64)(unsafe.Add(a, uint64(aG))) = aG
	*(*int64)(unsafe.Add(a, uint64(ee))) = aG
	m.StepsLeft = b - 1
	Fn1368(m, fW, p3)
	a = m.M
	b = m.StepsLeft
cy:
	if base.I32_wrap_i64(g2) != 0 {
		goto Z
	}
	sp = *(*int32)(unsafe.Add(a, uint64(v+88)))
	p4 = *(*int64)(unsafe.Add(a, uint64(v+32)))
	*(*int64)(unsafe.Add(a, uint64(U)+8)) = p4
	*(*int32)(unsafe.Add(a, uint64(U))) = sp
	m.StepsLeft = b - 1
	Fn322(m, 622481, 1928, 623329, U)
	a = m.M
	b = m.StepsLeft
Z:
	p5 = *(*int64)(unsafe.Add(a, uint64(v)))
	sq = *(*int32)(unsafe.Add(a, uint64(v+136)))
	m.StepsLeft = b - 1
	Fn9335(m, p5, sq)
	a = m.M
	b = m.StepsLeft
Y:
	kN = gX + 1
	f7 = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(f7+688) >= m.MaxMem || !guarded && uint64(f7+688)|(m.MemSize.Load()-uint64(f7+688+4)) >= 1<<48 {
		panic(oob{})
	}
	p6 = int64(*(*int32)(unsafe.Add(a, uint64(f7+688))))
	if kN < p6 {
		gX = kN
		goto ce
	}
x:
	m.G0 = U - -64
	eg = *(*int64)(unsafe.Add(a, uint64(c7)))
	if guarded && uint64(eg+640) >= m.MaxMem || !guarded && uint64(eg+640)|(m.MemSize.Load()-uint64(eg+640+4)) >= 1<<48 {
		panic(oob{})
	}
	sr = *(*int32)(unsafe.Add(a, uint64(eg+640)))
	if 0 < sr {
		goto cz
	}
cA:
	goto aO
bs:
	hM = eW
	gw = 24
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	ab = mI + gw
	if guarded && uint64(ab-24) >= m.MaxMem || !guarded && uint64(ab-24)|(m.MemSize.Load()-uint64(ab-24+8)) >= 1<<48 {
		panic(oob{})
	}
	mJ = *(*int64)(unsafe.Add(a, uint64(ab-24)))
	if mJ == 0 {
		goto a
	}
	a6 = 8
	if guarded && uint64(ab-a6) >= m.MaxMem || !guarded && uint64(ab-a6)|(m.MemSize.Load()-uint64(ab-a6+8)) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int64)(unsafe.Add(a, uint64(ab-a6)))
	if guarded && uint64(bN+a6) >= m.MaxMem || !guarded && uint64(bN+a6)|(m.MemSize.Load()-uint64(bN+a6+8)) >= 1<<48 {
		panic(oob{})
	}
	a7 = *(*int64)(unsafe.Add(a, uint64(bN+a6)))
	if a7 == 0 {
		goto a
	}
	a8 = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(a7+136) >= m.MaxMem || !guarded && uint64(a7+136)|(m.MemSize.Load()-uint64(a7+136+4)) >= 1<<48 {
		panic(oob{})
	}
	eX = int64(*(*uint32)(unsafe.Add(a, uint64(a7+136))))
	if guarded && uint64(a8+eX*56+16) >= m.MaxMem || !guarded && uint64(a8+eX*56+16)|(m.MemSize.Load()-uint64(a8+eX*56+16+8)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int64)(unsafe.Add(a, uint64(a8+eX*56+16)))
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int64)(unsafe.Add(a, uint64(ab)))
	c8 = mK + 8
	if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+8)) >= 1<<48 {
		panic(oob{})
	}
	c9 = *(*int64)(unsafe.Add(a, uint64(c8)))
	if c9 != 0 {
		goto cC
	}
cD:
	if guarded && uint64(i+9) >= m.MaxMem || !guarded && uint64(i+9)|(m.MemSize.Load()-uint64(i+9+1)) >= 1<<48 {
		panic(oob{})
	}
	qI = int32(*(*uint8)(unsafe.Add(a, uint64(i+9))))
	if qI == 0 {
		ca = i
		goto z
	}
g:
	if !guarded && uint64(a7+1480)|(m.MemSize.Load()-uint64(a7+1480+8)) >= 1<<48 {
		panic(oob{})
	}
	eZ = *(*int64)(unsafe.Add(a, uint64(a7+1480)))
	if guarded && uint64(eZ+10) >= m.MaxMem || !guarded && uint64(eZ+10)|(m.MemSize.Load()-uint64(eZ+10+1)) >= 1<<48 {
		panic(oob{})
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint64(eZ+10))))
	if qO&14 == 0 {
		goto a
	}
	if !guarded && uint64(bN+16)|(m.MemSize.Load()-uint64(bN+16+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(bN+16)))
	if w == 0 {
		goto cE
	}
	if guarded && uint64(w+136) >= m.MaxMem || !guarded && uint64(w+136)|(m.MemSize.Load()-uint64(w+136+8)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int64)(unsafe.Add(a, uint64(w+136)))
	if c == 0 {
		goto cF
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	mN = *(*int64)(unsafe.Add(a, uint64(c+8)))
	hO = mN
cG:
	if guarded && uint64(w+24) >= m.MaxMem || !guarded && uint64(w+24)|(m.MemSize.Load()-uint64(w+24+4)) >= 1<<48 {
		panic(oob{})
	}
	qP = *(*int32)(unsafe.Add(a, uint64(w+24)))
	mO = *(*int64)(unsafe.Add(a, uint64(w+56)))
	if guarded && uint64(a5) >= m.MaxMem || !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a5)+8)) = mO
	*(*int32)(unsafe.Add(a, uint64(a5))) = qP
	mP = m.G0
	z = mP - 32
	m.G0 = z
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	mQ = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.I32_wrap_i64(int64(uint64(mQ)>>(uint(base.I64_extend_i32_u(int32(4)))%64))&1) != 0 {
		goto cH
	}
cI:
	m.G0 = z + 32
	hQ = w + 88
	hR = *(*int64)(unsafe.Add(a, uint64(hQ)))
	if hQ != hR {
		goto cJ
	}
	ac = 0
cK:
	if ac == 0 {
		goto ac
	}
	lg = 1
	da = ac + 168
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+4)) >= 1<<48 {
		panic(oob{})
	}
	hc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(da))), base.Ui32(lg)))
	if hc == 0 {
		goto cL
	}
	if 0 <= hc+1|hc {
		goto ac
	}
	lh = lg
cM:
	m.StepsLeft = b - 1
	Fn8312(m, da, lh)
	a = m.M
	b = m.StepsLeft
ac:
	if ac != 0 {
		goto cN
	}
cO:
	if ac == 0 {
		goto l
	}
	if 18446744073709547520 < uint64(ac) {
		goto l
	}
	cc = ac + 168
	li = 1
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+4)) >= 1<<48 {
		panic(oob{})
	}
	lj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cc))), base.Ui32(li)))
	if lj != li {
		goto cP
	}
	m.StepsLeft = b - 1
	Fn8993(m, cc)
	a = m.M
	b = m.StepsLeft
l:
	if l == 0 {
		goto a
	}
	if guarded && uint64(l - -64) >= m.MaxMem || !guarded && uint64(l - -64)|(m.MemSize.Load()-uint64(l - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	hZ = *(*int64)(unsafe.Add(a, uint64(l - -64)))
	if hZ != 0 {
		goto cQ
	}
	mV = *(*int64)(unsafe.Add(a, uint64(c8)))
	if mV == 0 {
		goto ad
	}
	if guarded && uint64(l+24) >= m.MaxMem || !guarded && uint64(l+24)|(m.MemSize.Load()-uint64(l+24+8)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int64)(unsafe.Add(a, uint64(l+24)))
	if h0 == 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	m.T0[h0].(func(*base.Module, int64))(m, w)
	a = m.M
	b = m.StepsLeft
a:
	h3 = hM + 1
	mW = int64(*(*int32)(unsafe.Add(a, uint64(hL))))
	if h3 < mW {
		hM = h3
		gw = gw + 40
		goto cB
	}
	goto bt
z:
	if guarded && uint64(ca+310) >= m.MaxMem || !guarded && uint64(ca+310)|(m.MemSize.Load()-uint64(ca+310+1)) >= 1<<48 {
		panic(oob{})
	}
	qN = int32(*(*uint8)(unsafe.Add(a, uint64(ca+310))))
	if qN != 1 {
		goto a
	}
	goto g
cR:
	if guarded && uint64(i+310) >= m.MaxMem || !guarded && uint64(i+310)|(m.MemSize.Load()-uint64(i+310+1)) >= 1<<48 {
		panic(oob{})
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint64(i+310))))
	if qJ == 1 {
		goto cS
	}
	if guarded && uint64(i+9) >= m.MaxMem || !guarded && uint64(i+9)|(m.MemSize.Load()-uint64(i+9+1)) >= 1<<48 {
		panic(oob{})
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint64(i+9))))
	if qM != 0 {
		goto g
	}
	ca = aw
	goto z
cC:
	if guarded && uint64(c9+136) >= m.MaxMem || !guarded && uint64(c9+136)|(m.MemSize.Load()-uint64(c9+136+4)) >= 1<<48 {
		panic(oob{})
	}
	eY = int64(*(*uint32)(unsafe.Add(a, uint64(c9+136))))
	if guarded && uint64(a8+eY*56+24) >= m.MaxMem || !guarded && uint64(a8+eY*56+24)|(m.MemSize.Load()-uint64(a8+eY*56+24+8)) >= 1<<48 {
		panic(oob{})
	}
	aw = *(*int64)(unsafe.Add(a, uint64(a8+eY*56+24)))
	if aw != 0 {
		goto cR
	}
	goto cD
cS:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	mL = *(*int64)(unsafe.Add(a, uint64(i)))
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	mM = *(*int64)(unsafe.Add(a, uint64(aw)))
	if mL != mM {
		goto g
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint64(i+9))))
	if qK != 0 {
		goto g
	}
	if !guarded && uint64(aw+9)|(m.MemSize.Load()-uint64(aw+9+1)) >= 1<<48 {
		panic(oob{})
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint64(aw+9))))
	if qL != 1 {
		goto g
	}
	ca = aw
	goto z
cE:
	hN = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 1220, hN, hN)
	a = m.M
	b = m.StepsLeft
	goto a
cF:
	hO = 0
	goto cG
cH:
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+8)) = a5
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+16)) = 623013
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+24)) = z + 8
	hP = 0
	m.StepsLeft = b - 1
	Fn9251(m, hO, 615501, hP, hP, z+16)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	ac = hR - 104
	goto cK
cL:
	lh = 2
	goto cM
cN:
	if guarded && uint64(ac+96) >= m.MaxMem || !guarded && uint64(ac+96)|(m.MemSize.Load()-uint64(ac+96+8)) >= 1<<48 {
		panic(oob{})
	}
	cb = *(*int64)(unsafe.Add(a, uint64(ac+96)))
	bO = cb + 104
	hS = 0
	mR = m.G1
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+8)) >= 1<<48 {
		panic(oob{})
	}
	mS = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bO))), base.Ui64(hS), base.Ui64(mR)))
	if mS != hS {
		goto cT
	}
cU:
	if guarded && uint64(cb+96) >= m.MaxMem || !guarded && uint64(cb+96)|(m.MemSize.Load()-uint64(cb+96+8)) >= 1<<48 {
		panic(oob{})
	}
	hT = *(*int64)(unsafe.Add(a, uint64(cb+96)))
	hU = cb + 88
	if hT == hU {
		goto ae
	}
	ax = hT
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = ax - 104
	if guarded && uint64(ax+48) >= m.MaxMem || !guarded && uint64(ax+48)|(m.MemSize.Load()-uint64(ax+48+8)) >= 1<<48 {
		panic(oob{})
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(ax+48)))
	if guarded && uint64(e0 - -64) >= m.MaxMem || !guarded && uint64(e0 - -64)|(m.MemSize.Load()-uint64(e0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	hW = *(*int64)(unsafe.Add(a, uint64(e0 - -64)))
	if hW != 0 {
		goto cW
	}
cX:
	if ac == hV {
		goto ae
	}
	if guarded && uint64(ax+8) >= m.MaxMem || !guarded && uint64(ax+8)|(m.MemSize.Load()-uint64(ax+8+8)) >= 1<<48 {
		panic(oob{})
	}
	hX = *(*int64)(unsafe.Add(a, uint64(ax+8)))
	if hX != hU {
		ax = hX
		goto cV
	}
ae:
	mT = 0
	hY = m.G1
	mU = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bO))), base.Ui64(hY), base.Ui64(mT)))
	if mU != hY {
		goto cY
	}
cZ:
	goto cO
cT:
	m.StepsLeft = b - 1
	Fn1321(m, bO)
	a = m.M
	b = m.StepsLeft
	goto cU
cW:
	m.StepsLeft = b - 1
	m.T0[hW].(func(*base.Module, int64, int64))(m, hV, l0)
	a = m.M
	b = m.StepsLeft
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn1324(m, bO)
	a = m.M
	b = m.StepsLeft
	goto cZ
cP:
	if 0 < lj {
		goto l
	}
	m.StepsLeft = b - 1
	Fn8312(m, cc, 3)
	a = m.M
	b = m.StepsLeft
	goto l
cQ:
	m.StepsLeft = b - 1
	m.T0[hZ].(func(*base.Module, int64, int64))(m, w, l0)
	a = m.M
	b = m.StepsLeft
	goto a
ad:
	if guarded && uint64(l+80) >= m.MaxMem || !guarded && uint64(l+80)|(m.MemSize.Load()-uint64(l+80+8)) >= 1<<48 {
		panic(oob{})
	}
	h1 = *(*int64)(unsafe.Add(a, uint64(l+80)))
	if h1 != 0 {
		goto c0
	}
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	h2 = *(*int64)(unsafe.Add(a, uint64(l)))
	if h2 == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	m.T0[h2].(func(*base.Module, int64, int32))(m, w, 3)
	a = m.M
	b = m.StepsLeft
	goto a
c0:
	m.StepsLeft = b - 1
	m.T0[h1].(func(*base.Module, int64))(m, w)
	a = m.M
	b = m.StepsLeft
	goto a
bu:
	h6 = 0
	gx = 24
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	mY = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	ad = mY + gx
	if guarded && uint64(ad-24) >= m.MaxMem || !guarded && uint64(ad-24)|(m.MemSize.Load()-uint64(ad-24+8)) >= 1<<48 {
		panic(oob{})
	}
	mZ = *(*int64)(unsafe.Add(a, uint64(ad-24)))
	if mZ == 0 {
		goto b
	}
	ba = 8
	if guarded && uint64(ad-ba) >= m.MaxMem || !guarded && uint64(ad-ba)|(m.MemSize.Load()-uint64(ad-ba+8)) >= 1<<48 {
		panic(oob{})
	}
	bP = *(*int64)(unsafe.Add(a, uint64(ad-ba)))
	if guarded && uint64(bP+ba) >= m.MaxMem || !guarded && uint64(bP+ba)|(m.MemSize.Load()-uint64(bP+ba+8)) >= 1<<48 {
		panic(oob{})
	}
	bb = *(*int64)(unsafe.Add(a, uint64(bP+ba)))
	if bb == 0 {
		goto b
	}
	bc = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(bb+136) >= m.MaxMem || !guarded && uint64(bb+136)|(m.MemSize.Load()-uint64(bb+136+4)) >= 1<<48 {
		panic(oob{})
	}
	e1 = int64(*(*uint32)(unsafe.Add(a, uint64(bb+136))))
	if guarded && uint64(bc+e1*56+16) >= m.MaxMem || !guarded && uint64(bc+e1*56+16)|(m.MemSize.Load()-uint64(bc+e1*56+16+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(bc+e1*56+16)))
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	e2 = *(*int64)(unsafe.Add(a, uint64(ad)))
	if guarded && uint64(e2+8) >= m.MaxMem || !guarded && uint64(e2+8)|(m.MemSize.Load()-uint64(e2+8+8)) >= 1<<48 {
		panic(oob{})
	}
	db = *(*int64)(unsafe.Add(a, uint64(e2+8)))
	if db != 0 {
		goto c2
	}
c3:
	if guarded && uint64(j+9) >= m.MaxMem || !guarded && uint64(j+9)|(m.MemSize.Load()-uint64(j+9+1)) >= 1<<48 {
		panic(oob{})
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint64(j+9))))
	if qR == 0 {
		cd = j
		goto A
	}
h:
	if !guarded && uint64(bb+1480)|(m.MemSize.Load()-uint64(bb+1480+8)) >= 1<<48 {
		panic(oob{})
	}
	e4 = *(*int64)(unsafe.Add(a, uint64(bb+1480)))
	if guarded && uint64(e4+10) >= m.MaxMem || !guarded && uint64(e4+10)|(m.MemSize.Load()-uint64(e4+10+1)) >= 1<<48 {
		panic(oob{})
	}
	qX = int32(*(*uint8)(unsafe.Add(a, uint64(e4+10))))
	if qX&14 == 0 {
		goto b
	}
	if !guarded && uint64(bP+16)|(m.MemSize.Load()-uint64(bP+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aJ = *(*int64)(unsafe.Add(a, uint64(bP+16)))
	if aJ == 0 {
		goto c4
	}
	if c == 0 {
		goto c5
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m2 = *(*int64)(unsafe.Add(a, uint64(c+8)))
	h8 = m2
c6:
	if guarded && uint64(aJ+24) >= m.MaxMem || !guarded && uint64(aJ+24)|(m.MemSize.Load()-uint64(aJ+24+4)) >= 1<<48 {
		panic(oob{})
	}
	qY = *(*int32)(unsafe.Add(a, uint64(aJ+24)))
	if !guarded && uint64(aJ+56)|(m.MemSize.Load()-uint64(aJ+56+8)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(aJ+56)))
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9)+8)) = m3
	*(*int32)(unsafe.Add(a, uint64(a9))) = qY
	m4 = m.G0
	A = m4 - 32
	m.G0 = A
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.I32_wrap_i64(int64(uint64(m5)>>(uint(base.I64_extend_i32_u(int32(4)))%64))&1) != 0 {
		goto c7
	}
c8:
	m.G0 = A + 32
	e5 = aJ + 88
	if !guarded && uint64(e5)|(m.MemSize.Load()-uint64(e5+8)) >= 1<<48 {
		panic(oob{})
	}
	ia = *(*int64)(unsafe.Add(a, uint64(e5)))
	if e5 != ia {
		goto c9
	}
	N = 0
da:
	if N == 0 {
		goto af
	}
	lk = 1
	dc = N + 168
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+4)) >= 1<<48 {
		panic(oob{})
	}
	hd = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(dc))), base.Ui32(lk)))
	if hd == 0 {
		goto db
	}
	if 0 <= hd+1|hd {
		goto af
	}
	ll = lk
dc:
	m.StepsLeft = b - 1
	Fn8312(m, dc, ll)
	a = m.M
	b = m.StepsLeft
af:
	if N != 0 {
		goto dd
	}
de:
	if N == 0 {
		goto b
	}
	if 18446744073709547520 < uint64(N) {
		goto b
	}
	ch = N + 168
	lm = 1
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+4)) >= 1<<48 {
		panic(oob{})
	}
	ln = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(ch))), base.Ui32(lm)))
	if ln != lm {
		goto df
	}
	m.StepsLeft = b - 1
	Fn8993(m, ch)
	a = m.M
	b = m.StepsLeft
b:
	im = h6 + 1
	nb = int64(*(*int32)(unsafe.Add(a, uint64(h5))))
	if im < nb {
		h6 = im
		gx = gx + 40
		goto c1
	}
	goto bv
A:
	if guarded && uint64(cd+310) >= m.MaxMem || !guarded && uint64(cd+310)|(m.MemSize.Load()-uint64(cd+310+1)) >= 1<<48 {
		panic(oob{})
	}
	qW = int32(*(*uint8)(unsafe.Add(a, uint64(cd+310))))
	if qW != 1 {
		goto b
	}
	goto h
dg:
	if guarded && uint64(j+310) >= m.MaxMem || !guarded && uint64(j+310)|(m.MemSize.Load()-uint64(j+310+1)) >= 1<<48 {
		panic(oob{})
	}
	qS = int32(*(*uint8)(unsafe.Add(a, uint64(j+310))))
	if qS == 1 {
		goto dh
	}
	if guarded && uint64(j+9) >= m.MaxMem || !guarded && uint64(j+9)|(m.MemSize.Load()-uint64(j+9+1)) >= 1<<48 {
		panic(oob{})
	}
	qV = int32(*(*uint8)(unsafe.Add(a, uint64(j+9))))
	if qV != 0 {
		goto h
	}
	cd = ay
	goto A
c2:
	if guarded && uint64(db+136) >= m.MaxMem || !guarded && uint64(db+136)|(m.MemSize.Load()-uint64(db+136+4)) >= 1<<48 {
		panic(oob{})
	}
	e3 = int64(*(*uint32)(unsafe.Add(a, uint64(db+136))))
	if guarded && uint64(bc+e3*56+24) >= m.MaxMem || !guarded && uint64(bc+e3*56+24)|(m.MemSize.Load()-uint64(bc+e3*56+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(bc+e3*56+24)))
	if ay != 0 {
		goto dg
	}
	goto c3
dh:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	m0 = *(*int64)(unsafe.Add(a, uint64(j)))
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+8)) >= 1<<48 {
		panic(oob{})
	}
	m1 = *(*int64)(unsafe.Add(a, uint64(ay)))
	if m0 != m1 {
		goto h
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint64(j+9))))
	if qT != 0 {
		goto h
	}
	if !guarded && uint64(ay+9)|(m.MemSize.Load()-uint64(ay+9+1)) >= 1<<48 {
		panic(oob{})
	}
	qU = int32(*(*uint8)(unsafe.Add(a, uint64(ay+9))))
	if qU != 1 {
		goto h
	}
	cd = ay
	goto A
c4:
	h7 = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 1358, h7, h7)
	a = m.M
	b = m.StepsLeft
	goto b
c5:
	h8 = 0
	goto c6
c7:
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+8)) = a9
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+16)) = 623149
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+24)) = A + 8
	h9 = 0
	m.StepsLeft = b - 1
	Fn9251(m, h8, 615501, h9, h9, A+16)
	a = m.M
	b = m.StepsLeft
	goto c8
c9:
	N = ia - 104
	goto da
db:
	ll = 2
	goto dc
dd:
	if guarded && uint64(N+96) >= m.MaxMem || !guarded && uint64(N+96)|(m.MemSize.Load()-uint64(N+96+8)) >= 1<<48 {
		panic(oob{})
	}
	ib = *(*int64)(unsafe.Add(a, uint64(N+96)))
	bQ = ib + 104
	ic = 0
	m6 = m.G1
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	m7 = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bQ))), base.Ui64(ic), base.Ui64(m6)))
	if m7 != ic {
		goto di
	}
dj:
	id = N + 104
	ce = ib + 88
	if id != ce {
		goto dk
	}
dl:
	m9 = 0
	il = m.G1
	na = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bQ))), base.Ui64(il), base.Ui64(m9)))
	if na != il {
		goto dm
	}
dn:
	goto de
di:
	m.StepsLeft = b - 1
	Fn1321(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto dj
dk:
	qZ = base.B2i32(l0 == 0)
	dd = id
	aK = N
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ie = 0
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+8)) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int64)(unsafe.Add(a, uint64(dd)))
	if cf == ce {
		bR = ie
		goto i
	}
	if guarded && uint64(cf+90) >= m.MaxMem || !guarded && uint64(cf+90)|(m.MemSize.Load()-uint64(cf+90+1)) >= 1<<48 {
		panic(oob{})
	}
	q0 = int32(*(*uint8)(unsafe.Add(a, uint64(cf+90))))
	if q0 != 1 {
		bR = ie
		goto i
	}
	B = cf
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(B+90) >= m.MaxMem || !guarded && uint64(B+90)|(m.MemSize.Load()-uint64(B+90+1)) >= 1<<48 {
		panic(oob{})
	}
	q1 = int32(*(*uint8)(unsafe.Add(a, uint64(B+90))))
	if q1 == 0 {
		goto dq
	}
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	ig = *(*int64)(unsafe.Add(a, uint64(B)))
	if ig != ce {
		B = ig
		goto dp
	}
	gy = B
dr:
	cg = gy - 104
	if cg == aK {
		bR = cg
		goto i
	}
	if gy == ce {
		bR = cg
		goto i
	}
	az = cg
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == 0 {
		goto ag
	}
	if guarded && uint64(az+152) >= m.MaxMem || !guarded && uint64(az+152)|(m.MemSize.Load()-uint64(az+152+8)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(az+152)))
	if guarded && uint64(e6+72) >= m.MaxMem || !guarded && uint64(e6+72)|(m.MemSize.Load()-uint64(e6+72+8)) >= 1<<48 {
		panic(oob{})
	}
	ih = *(*int64)(unsafe.Add(a, uint64(e6+72)))
	if ih == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	m.T0[ih].(func(*base.Module, int64, int64))(m, az, l0)
	a = m.M
	b = m.StepsLeft
ag:
	if guarded && uint64(az+112) >= m.MaxMem || !guarded && uint64(az+112)|(m.MemSize.Load()-uint64(az+112+8)) >= 1<<48 {
		panic(oob{})
	}
	ii = *(*int64)(unsafe.Add(a, uint64(az+112)))
	ij = ii - 104
	if ij == aK {
		bR = cg
		goto i
	}
	if ii != ce {
		az = ij
		goto ds
	}
	bR = cg
i:
	if l0 == 0 {
		goto ah
	}
	if guarded && uint64(aK+152) >= m.MaxMem || !guarded && uint64(aK+152)|(m.MemSize.Load()-uint64(aK+152+8)) >= 1<<48 {
		panic(oob{})
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(aK+152)))
	if guarded && uint64(e7+72) >= m.MaxMem || !guarded && uint64(e7+72)|(m.MemSize.Load()-uint64(e7+72+8)) >= 1<<48 {
		panic(oob{})
	}
	ik = *(*int64)(unsafe.Add(a, uint64(e7+72)))
	if ik == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	m.T0[ik].(func(*base.Module, int64, int64))(m, aK, l0)
	a = m.M
	b = m.StepsLeft
ah:
	if bR == 0 {
		goto dt
	}
	de = bR
du:
	df = 104
	if guarded && uint64(de+df) >= m.MaxMem || !guarded && uint64(de+df)|(m.MemSize.Load()-uint64(de+df+8)) >= 1<<48 {
		panic(oob{})
	}
	gz = *(*int64)(unsafe.Add(a, uint64(de+df)))
	if gz != ce {
		dd = gz
		aK = gz - df
		goto do
	}
	goto dl
dq:
	if guarded && uint64(B+8) >= m.MaxMem || !guarded && uint64(B+8)|(m.MemSize.Load()-uint64(B+8+8)) >= 1<<48 {
		panic(oob{})
	}
	m8 = *(*int64)(unsafe.Add(a, uint64(B+8)))
	gy = m8
	goto dr
dt:
	de = aK
	goto du
dm:
	m.StepsLeft = b - 1
	Fn1324(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto dn
df:
	if 0 < ln {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8312(m, ch, 3)
	a = m.M
	b = m.StepsLeft
	goto b
bw:
	gA = 24
	ip = cT
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	ae = nd + gA
	if guarded && uint64(ae-24) >= m.MaxMem || !guarded && uint64(ae-24)|(m.MemSize.Load()-uint64(ae-24+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(ae-24)))
	if e == 0 {
		goto c
	}
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int64)(unsafe.Add(a, uint64(ae)))
	if guarded && uint64(h+10) >= m.MaxMem || !guarded && uint64(h+10)|(m.MemSize.Load()-uint64(h+10+1)) >= 1<<48 {
		panic(oob{})
	}
	q3 = int32(*(*uint8)(unsafe.Add(a, uint64(h+10))))
	if q3&14 == 0 {
		goto c
	}
	if guarded && uint64(ae-8) >= m.MaxMem || !guarded && uint64(ae-8)|(m.MemSize.Load()-uint64(ae-8+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(ae-8)))
	if h == 0 {
		goto dw
	}
	if guarded && uint64(k+310) >= m.MaxMem || !guarded && uint64(k+310)|(m.MemSize.Load()-uint64(k+310+1)) >= 1<<48 {
		panic(oob{})
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint64(k+310))))
	if q5 == 1 {
		goto dx
	}
	if guarded && uint64(k+9) >= m.MaxMem || !guarded && uint64(k+9)|(m.MemSize.Load()-uint64(k+9+1)) >= 1<<48 {
		panic(oob{})
	}
	q8 = int32(*(*uint8)(unsafe.Add(a, uint64(k+9))))
	if q8 != 0 {
		goto j
	}
	ci = h
ai:
	if guarded && uint64(ci+310) >= m.MaxMem || !guarded && uint64(ci+310)|(m.MemSize.Load()-uint64(ci+310+1)) >= 1<<48 {
		panic(oob{})
	}
	q9 = int32(*(*uint8)(unsafe.Add(a, uint64(ci+310))))
	if q9 != 1 {
		goto c
	}
j:
	if c == 0 {
		goto dy
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ng = *(*int64)(unsafe.Add(a, uint64(c+8)))
	iq = ng
dz:
	if guarded && uint64(e+424) >= m.MaxMem || !guarded && uint64(e+424)|(m.MemSize.Load()-uint64(e+424+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(e+424)))
	if guarded && uint64(e+88) >= m.MaxMem || !guarded && uint64(e+88)|(m.MemSize.Load()-uint64(e+88+4)) >= 1<<48 {
		panic(oob{})
	}
	ra = *(*int32)(unsafe.Add(a, uint64(e+88)))
	dg = 32
	if guarded && uint64(e+dg) >= m.MaxMem || !guarded && uint64(e+dg)|(m.MemSize.Load()-uint64(e+dg+8)) >= 1<<48 {
		panic(oob{})
	}
	nh = *(*int64)(unsafe.Add(a, uint64(e+dg)))
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd)+8)) = nh
	*(*int32)(unsafe.Add(a, uint64(bd))) = ra
	ni = m.G0
	C = ni - dg
	m.G0 = C
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	nj = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.I32_wrap_i64(int64(uint64(nj)>>(uint(base.I64_extend_i32_u(int32(4)))%64))&1) != 0 {
		goto dA
	}
dB:
	m.G0 = C + 32
	if guarded && uint64(h+8) >= m.MaxMem || !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+1)) >= 1<<48 {
		panic(oob{})
	}
	rb = int32(*(*uint8)(unsafe.Add(a, uint64(h+8))))
	if rb != 1 {
		goto aj
	}
	if guarded && uint64(p+8) >= m.MaxMem || !guarded && uint64(p+8)|(m.MemSize.Load()-uint64(p+8+8)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int64)(unsafe.Add(a, uint64(p+8)))
	if is == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	m.T0[is].(func(*base.Module, int64))(m, e)
	a = m.M
	b = m.StepsLeft
m:
	if guarded && uint64(c+332) >= m.MaxMem || !guarded && uint64(c+332)|(m.MemSize.Load()-uint64(c+332+4)) >= 1<<48 {
		panic(oob{})
	}
	rc = *(*int32)(unsafe.Add(a, uint64(c+332)))
	if base.B2i32(rc != 0) == 0 {
		goto c
	}
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	nk = *(*int64)(unsafe.Add(a, uint64(e)))
	rd = *(*int32)(unsafe.Add(a, uint64(e+136)))
	m.StepsLeft = b - 1
	he = Fn9332(m, nk, rd)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(h+310)|(m.MemSize.Load()-uint64(h+310+1)) >= 1<<48 {
		panic(oob{})
	}
	re = int32(*(*uint8)(unsafe.Add(a, uint64(h+310))))
	if re == 1 {
		goto dC
	}
	if he == -22 {
		goto c
	}
	rh = int32(*(*uint8)(unsafe.Add(a, _consts[87])))
	if rh == 0 {
		goto dD
	}
dE:
	if he != 0 {
		goto c
	}
dF:
	nl = *(*int64)(unsafe.Add(a, uint64(e)))
	rj = *(*int32)(unsafe.Add(a, uint64(e+136)))
	m.StepsLeft = b - 1
	Fn9335(m, nl, rj)
	a = m.M
	b = m.StepsLeft
c:
	iw = ip + 1
	e9 = *(*int64)(unsafe.Add(a, uint64(io)))
	if guarded && uint64(e9+688) >= m.MaxMem || !guarded && uint64(e9+688)|(m.MemSize.Load()-uint64(e9+688+4)) >= 1<<48 {
		panic(oob{})
	}
	nm = int64(*(*int32)(unsafe.Add(a, uint64(e9+688))))
	if iw < nm {
		gA = gA + 56
		ip = iw
		goto dv
	}
	goto bx
dw:
	if guarded && uint64(k+9) >= m.MaxMem || !guarded && uint64(k+9)|(m.MemSize.Load()-uint64(k+9+1)) >= 1<<48 {
		panic(oob{})
	}
	q4 = int32(*(*uint8)(unsafe.Add(a, uint64(k+9))))
	if q4 == 0 {
		ci = k
		goto ai
	}
	goto j
dx:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	ne = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	nf = *(*int64)(unsafe.Add(a, uint64(h)))
	if ne != nf {
		goto j
	}
	q6 = int32(*(*uint8)(unsafe.Add(a, uint64(k+9))))
	if q6 != 0 {
		goto j
	}
	q7 = int32(*(*uint8)(unsafe.Add(a, uint64(h+9))))
	if q7 != 1 {
		goto j
	}
	ci = h
	goto ai
dy:
	iq = 0
	goto dz
dA:
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+8)) = bd
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+16)) = 623040
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+24)) = C + 8
	ir = 0
	m.StepsLeft = b - 1
	Fn9251(m, iq, 615501, ir, ir, C+16)
	a = m.M
	b = m.StepsLeft
	goto dB
aj:
	if guarded && uint64(p+104) >= m.MaxMem || !guarded && uint64(p+104)|(m.MemSize.Load()-uint64(p+104+8)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int64)(unsafe.Add(a, uint64(p+104)))
	if it != 0 {
		goto dG
	}
	if guarded && uint64(p - -64) >= m.MaxMem || !guarded && uint64(p - -64)|(m.MemSize.Load()-uint64(p - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int64)(unsafe.Add(a, uint64(p - -64)))
	if iu != 0 {
		goto dH
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+8)) >= 1<<48 {
		panic(oob{})
	}
	iv = *(*int64)(unsafe.Add(a, uint64(p)))
	if iv == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	m.T0[iv].(func(*base.Module, int64, int32))(m, e, 3)
	a = m.M
	b = m.StepsLeft
	goto m
dG:
	m.StepsLeft = b - 1
	m.T0[it].(func(*base.Module, int64, int64))(m, e, l0)
	a = m.M
	b = m.StepsLeft
	goto m
dH:
	m.StepsLeft = b - 1
	m.T0[iu].(func(*base.Module, int64))(m, e)
	a = m.M
	b = m.StepsLeft
	goto m
dC:
	if he == 0 {
		goto dF
	}
	rf = int32(*(*uint8)(unsafe.Add(a, _consts[88])))
	if rf != 0 {
		goto c
	}
	rg = 1
	*(*uint8)(unsafe.Add(a, _consts[88])) = uint8(rg)
	m.StepsLeft = b - 1
	Fn322(m, 622481, 1303, 623064, 0)
	a = m.M
	b = m.StepsLeft
	goto c
dD:
	ri = 1
	*(*uint8)(unsafe.Add(a, _consts[87])) = uint8(ri)
	m.StepsLeft = b - 1
	Fn322(m, 622481, 1306, 623104, 0)
	a = m.M
	b = m.StepsLeft
	goto dE
bz:
	if guarded && uint64(cl+80) >= m.MaxMem || !guarded && uint64(cl+80)|(m.MemSize.Load()-uint64(cl+80+8)) >= 1<<48 {
		panic(oob{})
	}
	no = *(*int64)(unsafe.Add(a, uint64(cl+80)))
	if no == 0 {
		goto dI
	}
	dh = cl
dJ:
	iA = 0
	if guarded && uint64(dh+80) >= m.MaxMem || !guarded && uint64(dh+80)|(m.MemSize.Load()-uint64(dh+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dh+80))) = iA
	*(*int64)(unsafe.Add(a, uint64(ck))) = iA
	goto bA
dI:
	iz = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 1415, iz, iz)
	a = m.M
	b = m.StepsLeft
	np = *(*int64)(unsafe.Add(a, uint64(ck)))
	dh = np
	goto dJ
bB:
	if guarded && uint64(fb+8) >= m.MaxMem || !guarded && uint64(fb+8)|(m.MemSize.Load()-uint64(fb+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nq = *(*int64)(unsafe.Add(a, uint64(fb+8)))
	if nq != 0 {
		lp = 3
		goto bE
	}
	goto v
bC:
	lo = 0
	goto bD
bG:
	iD = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 1438, iD, iD)
	a = m.M
	b = m.StepsLeft
	goto w
bH:
	gD = 24
	iG = 0
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nv = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	bg = nv + gD
	if guarded && uint64(bg-24) >= m.MaxMem || !guarded && uint64(bg-24)|(m.MemSize.Load()-uint64(bg-24+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(bg-24)))
	if q == 0 {
		goto B
	}
	dl = 120
	if guarded && uint64(q+dl) >= m.MaxMem || !guarded && uint64(q+dl)|(m.MemSize.Load()-uint64(q+dl+8)) >= 1<<48 {
		panic(oob{})
	}
	fe = *(*int64)(unsafe.Add(a, uint64(q+dl)))
	if guarded && uint64(bg) >= m.MaxMem || !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	dm = *(*int64)(unsafe.Add(a, uint64(bg)))
	base.MemoryCopy64(m, q+152, dm+144, dl)
	if guarded && uint64(dm+8) >= m.MaxMem || !guarded && uint64(dm+8)|(m.MemSize.Load()-uint64(dm+8+1)) >= 1<<48 {
		panic(oob{})
	}
	ro = int32(*(*uint8)(unsafe.Add(a, uint64(dm+8))))
	if !guarded && uint64(q+148)|(m.MemSize.Load()-uint64(q+148+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q+148))) = uint8(ro)
	ff = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	if guarded && uint64(fe+1220) >= m.MaxMem || !guarded && uint64(fe+1220)|(m.MemSize.Load()-uint64(fe+1220+4)) >= 1<<48 {
		panic(oob{})
	}
	fg = int64(*(*uint32)(unsafe.Add(a, uint64(fe+1220))))
	if guarded && uint64(ff+fg<<5+24) >= m.MaxMem || !guarded && uint64(ff+fg<<5+24)|(m.MemSize.Load()-uint64(ff+fg<<5+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int64)(unsafe.Add(a, uint64(ff+fg<<5+24)))
	if ar == 0 {
		goto B
	}
	if guarded && uint64(ar+8) >= m.MaxMem || !guarded && uint64(ar+8)|(m.MemSize.Load()-uint64(ar+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(ar+8)))
	if nw != q {
		goto B
	}
	if !guarded && uint64(ar+50)|(m.MemSize.Load()-uint64(ar+50+2)) >= 1<<48 {
		panic(oob{})
	}
	rp = int32(*(*uint16)(unsafe.Add(a, uint64(ar+50))))
	if !guarded && uint64(q+392)|(m.MemSize.Load()-uint64(q+392+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q+392))) = rp
	if !guarded && uint64(ar+54)|(m.MemSize.Load()-uint64(ar+54+2)) >= 1<<48 {
		panic(oob{})
	}
	rq = int32(*(*uint16)(unsafe.Add(a, uint64(ar+54))))
	if !guarded && uint64(q+396)|(m.MemSize.Load()-uint64(q+396+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q+396))) = rq
B:
	iH = iG + 1
	fh = *(*int64)(unsafe.Add(a, uint64(iF)))
	if guarded && uint64(fh+688) >= m.MaxMem || !guarded && uint64(fh+688)|(m.MemSize.Load()-uint64(fh+688+4)) >= 1<<48 {
		panic(oob{})
	}
	nx = int64(*(*int32)(unsafe.Add(a, uint64(fh+688))))
	if iH < nx {
		gD = gD + 56
		iG = iH
		goto dK
	}
	goto bI
bJ:
	gE = dn
	gF = 24
	iJ = eW
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	bh = ny + gF
	if guarded && uint64(bh-24) >= m.MaxMem || !guarded && uint64(bh-24)|(m.MemSize.Load()-uint64(bh-24+8)) >= 1<<48 {
		panic(oob{})
	}
	iK = *(*int64)(unsafe.Add(a, uint64(bh-24)))
	if iK == 0 {
		bS = gE
		goto ak
	}
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+8)) >= 1<<48 {
		panic(oob{})
	}
	do = *(*int64)(unsafe.Add(a, uint64(bh)))
	if guarded && uint64(do+8) >= m.MaxMem || !guarded && uint64(do+8)|(m.MemSize.Load()-uint64(do+8+1)) >= 1<<48 {
		panic(oob{})
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint64(do+8))))
	if rs != 1 {
		bS = gE
		goto ak
	}
	m.StepsLeft = b - 1
	Fn9328(m, iK, do+24)
	a = m.M
	b = m.StepsLeft
	nz = *(*int64)(unsafe.Add(a, uint64(iI)))
	bS = nz
ak:
	iL = iJ + 1
	if guarded && uint64(bS+688) >= m.MaxMem || !guarded && uint64(bS+688)|(m.MemSize.Load()-uint64(bS+688+4)) >= 1<<48 {
		panic(oob{})
	}
	nA = int64(*(*int32)(unsafe.Add(a, uint64(bS+688))))
	if iL < nA {
		gE = bS
		gF = gF + 56
		iJ = iL
		goto dL
	}
	goto bK
bL:
	gG = 24
	dq = dp
	iN = 0
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	bi = nC + gG
	if guarded && uint64(bi-24) >= m.MaxMem || !guarded && uint64(bi-24)|(m.MemSize.Load()-uint64(bi-24+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(bi-24)))
	if E == 0 {
		aL = dq
		goto n
	}
	if guarded && uint64(bi) >= m.MaxMem || !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+8)) >= 1<<48 {
		panic(oob{})
	}
	bj = *(*int64)(unsafe.Add(a, uint64(bi)))
	if guarded && uint64(bj+10) >= m.MaxMem || !guarded && uint64(bj+10)|(m.MemSize.Load()-uint64(bj+10+1)) >= 1<<48 {
		panic(oob{})
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint64(bj+10))))
	if ru&2 == 0 {
		aL = dq
		goto n
	}
	if guarded && uint64(bj+8) >= m.MaxMem || !guarded && uint64(bj+8)|(m.MemSize.Load()-uint64(bj+8+1)) >= 1<<48 {
		panic(oob{})
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint64(bj+8))))
	if rv != 1 {
		aL = dq
		goto n
	}
	if guarded && uint64(E+424) >= m.MaxMem || !guarded && uint64(E+424)|(m.MemSize.Load()-uint64(E+424+8)) >= 1<<48 {
		panic(oob{})
	}
	nD = *(*int64)(unsafe.Add(a, uint64(E+424)))
	dr = nD + 48
	if guarded && uint64(dr) >= m.MaxMem || !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+8)) >= 1<<48 {
		panic(oob{})
	}
	nE = *(*int64)(unsafe.Add(a, uint64(dr)))
	if nE == 0 {
		aL = dq
		goto n
	}
	if c == 0 {
		goto dN
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nF = *(*int64)(unsafe.Add(a, uint64(c+8)))
	iO = nF
dO:
	if guarded && uint64(E+88) >= m.MaxMem || !guarded && uint64(E+88)|(m.MemSize.Load()-uint64(E+88+4)) >= 1<<48 {
		panic(oob{})
	}
	rw = *(*int32)(unsafe.Add(a, uint64(E+88)))
	ds = 32
	if guarded && uint64(E+ds) >= m.MaxMem || !guarded && uint64(E+ds)|(m.MemSize.Load()-uint64(E+ds+8)) >= 1<<48 {
		panic(oob{})
	}
	nG = *(*int64)(unsafe.Add(a, uint64(E+ds)))
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+24)) = nG
	*(*int32)(unsafe.Add(a, uint64(D)+16)) = rw
	nH = m.G0
	F = nH - ds
	m.G0 = F
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	nI = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.I32_wrap_i64(int64(uint64(nI)>>(uint(base.I64_extend_i32_u(int32(4)))%64))&1) != 0 {
		goto dP
	}
dQ:
	m.G0 = F + 32
	nJ = *(*int64)(unsafe.Add(a, uint64(dr)))
	m.StepsLeft = b - 1
	m.T0[nJ].(func(*base.Module, int64))(m, E)
	a = m.M
	b = m.StepsLeft
	nK = *(*int64)(unsafe.Add(a, uint64(iM)))
	aL = nK
n:
	iQ = iN + 1
	if guarded && uint64(aL+688) >= m.MaxMem || !guarded && uint64(aL+688)|(m.MemSize.Load()-uint64(aL+688+4)) >= 1<<48 {
		panic(oob{})
	}
	nL = int64(*(*int32)(unsafe.Add(a, uint64(aL+688))))
	if iQ < nL {
		gG = gG + 56
		dq = aL
		iN = iQ
		goto dM
	}
	goto bM
dN:
	iO = 0
	goto dO
dP:
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+8)) = D + 16
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+16)) = 623189
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+24)) = F + 8
	iP = 0
	m.StepsLeft = b - 1
	Fn9251(m, iO, 615501, iP, iP, F+16)
	a = m.M
	b = m.StepsLeft
	goto dQ
bN:
	gH = 24
	iS = 0
	gl = lr
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	nM = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	bk = nM + gH
	if guarded && uint64(bk-24) >= m.MaxMem || !guarded && uint64(bk-24)|(m.MemSize.Load()-uint64(bk-24+8)) >= 1<<48 {
		panic(oob{})
	}
	nN = *(*int64)(unsafe.Add(a, uint64(bk-24)))
	if nN == 0 {
		et = gl
		goto C
	}
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(bk)))
	if guarded && uint64(aM+16) >= m.MaxMem || !guarded && uint64(aM+16)|(m.MemSize.Load()-uint64(aM+16+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(aM+16)))
	if O == 0 {
		et = gl
		goto C
	}
	if guarded && uint64(aM+8) >= m.MaxMem || !guarded && uint64(aM+8)|(m.MemSize.Load()-uint64(aM+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fi = *(*int64)(unsafe.Add(a, uint64(aM+8)))
	if guarded && uint64(fi+1480) >= m.MaxMem || !guarded && uint64(fi+1480)|(m.MemSize.Load()-uint64(fi+1480+8)) >= 1<<48 {
		panic(oob{})
	}
	bT = *(*int64)(unsafe.Add(a, uint64(fi+1480)))
	if guarded && uint64(bT+10) >= m.MaxMem || !guarded && uint64(bT+10)|(m.MemSize.Load()-uint64(bT+10+1)) >= 1<<48 {
		panic(oob{})
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint64(bT+10))))
	if rx&10 == 0 {
		et = gl
		goto C
	}
	if guarded && uint64(O+136) >= m.MaxMem || !guarded && uint64(O+136)|(m.MemSize.Load()-uint64(O+136+8)) >= 1<<48 {
		panic(oob{})
	}
	aN = *(*int64)(unsafe.Add(a, uint64(O+136)))
	if c == 0 {
		goto dS
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	nO = *(*int64)(unsafe.Add(a, uint64(c+8)))
	iT = nO
dT:
	dt = 24
	iU = bT + dt
	iV = bT + 144
	if guarded && uint64(O+dt) >= m.MaxMem || !guarded && uint64(O+dt)|(m.MemSize.Load()-uint64(O+dt+4)) >= 1<<48 {
		panic(oob{})
	}
	ry = *(*int32)(unsafe.Add(a, uint64(O+dt)))
	nP = *(*int64)(unsafe.Add(a, uint64(O+56)))
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(D)+8)) = nP
	*(*int32)(unsafe.Add(a, uint64(D))) = ry
	nQ = m.G0
	G = nQ - 32
	m.G0 = G
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	nR = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.I32_wrap_i64(int64(uint64(nR)>>(uint(base.I64_extend_i32_u(int32(4)))%64))&1) != 0 {
		goto dU
	}
dV:
	m.G0 = G + 32
	if aN == 0 {
		goto D
	}
	if guarded && uint64(aN+48) >= m.MaxMem || !guarded && uint64(aN+48)|(m.MemSize.Load()-uint64(aN+48+8)) >= 1<<48 {
		panic(oob{})
	}
	iX = *(*int64)(unsafe.Add(a, uint64(aN+48)))
	if iX != 0 {
		goto dW
	}
	if guarded && uint64(aN+40) >= m.MaxMem || !guarded && uint64(aN+40)|(m.MemSize.Load()-uint64(aN+40+8)) >= 1<<48 {
		panic(oob{})
	}
	iY = *(*int64)(unsafe.Add(a, uint64(aN+40)))
	if iY == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	m.T0[iY].(func(*base.Module, int64, int64, int64))(m, O, iV, iU)
	a = m.M
	b = m.StepsLeft
D:
	iZ = O + 88
	i0 = *(*int64)(unsafe.Add(a, uint64(iZ)))
	if i0 != iZ {
		goto dX
	}
	P = 0
dY:
	if P == 0 {
		goto al
	}
	ls = 1
	du = P + 168
	if guarded && uint64(du) >= m.MaxMem || !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+4)) >= 1<<48 {
		panic(oob{})
	}
	hf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(du))), base.Ui32(ls)))
	if hf == 0 {
		goto dZ
	}
	if 0 <= hf+1|hf {
		goto al
	}
	lt = ls
d0:
	m.StepsLeft = b - 1
	Fn8312(m, du, lt)
	a = m.M
	b = m.StepsLeft
al:
	if P != 0 {
		goto d1
	}
d2:
	if P == 0 {
		goto o
	}
	if 18446744073709547520 < uint64(P) {
		goto o
	}
	co = P + 168
	ly = 1
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+4)) >= 1<<48 {
		panic(oob{})
	}
	lz = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(co))), base.Ui32(ly)))
	if lz != ly {
		goto d3
	}
	m.StepsLeft = b - 1
	Fn8993(m, co)
	a = m.M
	b = m.StepsLeft
o:
	rz = *(*int32)(unsafe.Add(a, uint64(iR)))
	et = rz
C:
	i5 = iS + 1
	if i5 < base.I64_extend_i32_s(et) {
		gH = gH + 40
		iS = i5
		gl = et
		goto dR
	}
	goto bO
dS:
	iT = 0
	goto dT
dU:
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+8)) = D
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+16)) = 623214
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+24)) = G + 8
	iW = 0
	m.StepsLeft = b - 1
	Fn9251(m, iT, 615501, iW, iW, G+16)
	a = m.M
	b = m.StepsLeft
	goto dV
dW:
	m.StepsLeft = b - 1
	m.T0[iX].(func(*base.Module, int64, int64, int64))(m, O, bT, aM)
	a = m.M
	b = m.StepsLeft
	goto D
dX:
	P = i0 - 104
	goto dY
dZ:
	lt = 2
	goto d0
d1:
	lu = 1
	dv = P + 168
	if guarded && uint64(dv) >= m.MaxMem || !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+4)) >= 1<<48 {
		panic(oob{})
	}
	hg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(dv))), base.Ui32(lu)))
	if hg == 0 {
		goto d4
	}
	if 0 <= hg+1|hg {
		goto d5
	}
	lv = lu
d6:
	m.StepsLeft = b - 1
	Fn8312(m, dv, lv)
	a = m.M
	b = m.StepsLeft
d5:
	if guarded && uint64(P+96) >= m.MaxMem || !guarded && uint64(P+96)|(m.MemSize.Load()-uint64(P+96+8)) >= 1<<48 {
		panic(oob{})
	}
	nS = *(*int64)(unsafe.Add(a, uint64(P+96)))
	dw = nS + 104
	i1 = 0
	nT = m.G1
	if guarded && uint64(dw) >= m.MaxMem || !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+8)) >= 1<<48 {
		panic(oob{})
	}
	nU = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(dw))), base.Ui64(i1), base.Ui64(nT)))
	if nU != i1 {
		goto d7
	}
d8:
	r = P
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(r+152) >= m.MaxMem || !guarded && uint64(r+152)|(m.MemSize.Load()-uint64(r+152+8)) >= 1<<48 {
		panic(oob{})
	}
	fj = *(*int64)(unsafe.Add(a, uint64(r+152)))
	if guarded && uint64(fj+40) >= m.MaxMem || !guarded && uint64(fj+40)|(m.MemSize.Load()-uint64(fj+40+8)) >= 1<<48 {
		panic(oob{})
	}
	i2 = *(*int64)(unsafe.Add(a, uint64(fj+40)))
	if i2 != 0 {
		goto ea
	}
eb:
	if guarded && uint64(r+104) >= m.MaxMem || !guarded && uint64(r+104)|(m.MemSize.Load()-uint64(r+104+8)) >= 1<<48 {
		panic(oob{})
	}
	gI = *(*int64)(unsafe.Add(a, uint64(r+104)))
	if guarded && uint64(r+96) >= m.MaxMem || !guarded && uint64(r+96)|(m.MemSize.Load()-uint64(r+96+8)) >= 1<<48 {
		panic(oob{})
	}
	i3 = *(*int64)(unsafe.Add(a, uint64(r+96)))
	if gI == i3+88 {
		goto am
	}
	fk = gI - 104
	if fk == 0 {
		goto am
	}
	cn = gI - -64
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+4)) >= 1<<48 {
		panic(oob{})
	}
	hh = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(cn))), base.Ui32(int32(1))))
	if hh == 0 {
		goto ec
	}
	if 0 <= hh+1|hh {
		dy = fk
		goto E
	}
	m.StepsLeft = b - 1
	Fn8312(m, cn, 1)
	a = m.M
	b = m.StepsLeft
	dy = fk
E:
	if 18446744073709547520 < uint64(r) {
		goto F
	}
	dz = r + 168
	lw = 1
	if !guarded && uint64(dz)|(m.MemSize.Load()-uint64(dz+4)) >= 1<<48 {
		panic(oob{})
	}
	lx = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dz))), base.Ui32(lw)))
	if lx != lw {
		goto ed
	}
	m.StepsLeft = b - 1
	Fn8993(m, dz)
	a = m.M
	b = m.StepsLeft
F:
	if dy != 0 {
		r = dy
		goto d9
	}
	goto d2
d4:
	lv = 2
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn1321(m, dw)
	a = m.M
	b = m.StepsLeft
	goto d8
ea:
	m.StepsLeft = b - 1
	m.T0[i2].(func(*base.Module, int64, int64, int64))(m, r, iV, iU)
	a = m.M
	b = m.StepsLeft
	goto eb
am:
	dx = i3 + 104
	nV = 0
	i4 = m.G1
	if guarded && uint64(dx) >= m.MaxMem || !guarded && uint64(dx)|(m.MemSize.Load()-uint64(dx+8)) >= 1<<48 {
		panic(oob{})
	}
	nW = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(dx))), base.Ui64(i4), base.Ui64(nV)))
	if nW != i4 {
		goto ee
	}
ef:
	dy = 0
	goto E
ec:
	m.StepsLeft = b - 1
	Fn8312(m, cn, 2)
	a = m.M
	b = m.StepsLeft
	dy = fk
	goto E
ee:
	m.StepsLeft = b - 1
	Fn1324(m, dx)
	a = m.M
	b = m.StepsLeft
	goto ef
ed:
	if 0 < lx {
		goto F
	}
	m.StepsLeft = b - 1
	Fn8312(m, dz, 3)
	a = m.M
	b = m.StepsLeft
	goto F
d3:
	if 0 < lz {
		goto o
	}
	m.StepsLeft = b - 1
	Fn8312(m, co, 3)
	a = m.M
	b = m.StepsLeft
	goto o
bP:
	cq = 24
	fl = cp
	i7 = cT
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(fm+cq-24) >= m.MaxMem || !guarded && uint64(fm+cq-24)|(m.MemSize.Load()-uint64(fm+cq-24+8)) >= 1<<48 {
		panic(oob{})
	}
	cr = *(*int64)(unsafe.Add(a, uint64(fm+cq-24)))
	if cr == 0 {
		aO = fl
		goto G
	}
	if guarded && uint64(cr+424) >= m.MaxMem || !guarded && uint64(cr+424)|(m.MemSize.Load()-uint64(cr+424+8)) >= 1<<48 {
		panic(oob{})
	}
	dA = *(*int64)(unsafe.Add(a, uint64(cr+424)))
	if dA == 0 {
		aO = fl
		goto G
	}
	if guarded && uint64(dA+80) >= m.MaxMem || !guarded && uint64(dA+80)|(m.MemSize.Load()-uint64(dA+80+8)) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int64)(unsafe.Add(a, uint64(dA+80)))
	if i8 == 0 {
		aO = fl
		goto G
	}
	m.StepsLeft = b - 1
	m.T0[i8].(func(*base.Module, int64, int64))(m, cr, l0)
	a = m.M
	b = m.StepsLeft
	nX = *(*int64)(unsafe.Add(a, uint64(i6)))
	aO = nX
G:
	i9 = i7 + 1
	if guarded && uint64(aO+688) >= m.MaxMem || !guarded && uint64(aO+688)|(m.MemSize.Load()-uint64(aO+688+4)) >= 1<<48 {
		panic(oob{})
	}
	nY = int64(*(*int32)(unsafe.Add(a, uint64(aO+688))))
	if i9 < nY {
		cq = cq + 56
		fl = aO
		i7 = i9
		goto eg
	}
	cs = aO
	goto bQ
bR:
	gJ = 24
	ja = 0
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nZ = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	ag = nZ + gJ
	if guarded && uint64(ag-24) >= m.MaxMem || !guarded && uint64(ag-24)|(m.MemSize.Load()-uint64(ag-24+8)) >= 1<<48 {
		panic(oob{})
	}
	bU = *(*int64)(unsafe.Add(a, uint64(ag-24)))
	if bU == 0 {
		goto d
	}
	if guarded && uint64(bU+1224) >= m.MaxMem || !guarded && uint64(bU+1224)|(m.MemSize.Load()-uint64(bU+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(bU+1224)))
	if H == 0 {
		goto d
	}
	dB = 8
	if guarded && uint64(ag-dB) >= m.MaxMem || !guarded && uint64(ag-dB)|(m.MemSize.Load()-uint64(ag-dB+8)) >= 1<<48 {
		panic(oob{})
	}
	n0 = *(*int64)(unsafe.Add(a, uint64(ag-dB)))
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	jb = *(*int64)(unsafe.Add(a, uint64(ag)))
	bV = jb + dB
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	n1 = *(*int64)(unsafe.Add(a, uint64(bV)))
	jc = 0
	fn = jb + 16
	if !guarded && uint64(fn)|(m.MemSize.Load()-uint64(fn+8)) >= 1<<48 {
		panic(oob{})
	}
	n2 = *(*int64)(unsafe.Add(a, uint64(fn)))
	if base.B2i32(n1 == jc) != base.B2i32(n2 == jc) {
		goto ei
	}
ej:
	je = *(*int64)(unsafe.Add(a, uint64(bV)))
	dC = n0 + 8
	if guarded && uint64(dC) >= m.MaxMem || !guarded && uint64(dC)|(m.MemSize.Load()-uint64(dC+8)) >= 1<<48 {
		panic(oob{})
	}
	n3 = *(*int64)(unsafe.Add(a, uint64(dC)))
	if n3 != 0 {
		goto ek
	}
	if je == 0 {
		goto d
	}
el:
	if guarded && uint64(H+40) >= m.MaxMem || !guarded && uint64(H+40)|(m.MemSize.Load()-uint64(H+40+8)) >= 1<<48 {
		panic(oob{})
	}
	n5 = *(*int64)(unsafe.Add(a, uint64(H+40)))
	m.StepsLeft = b - 1
	m.T0[n5].(func(*base.Module, int64, int64))(m, bU, l0)
	a = m.M
	b = m.StepsLeft
	fo = H + 48
	if !guarded && uint64(fo)|(m.MemSize.Load()-uint64(fo+8)) >= 1<<48 {
		panic(oob{})
	}
	n6 = *(*int64)(unsafe.Add(a, uint64(fo)))
	if n6 == 0 {
		goto d
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(bV)))
	jg = 0
	n8 = *(*int64)(unsafe.Add(a, uint64(fn)))
	if base.B2i32(n7 == jg) != base.B2i32(n8 == jg) {
		goto em
	}
en:
	n9 = *(*int64)(unsafe.Add(a, uint64(dC)))
	if n9 != 0 {
		goto d
	}
	oa = *(*int64)(unsafe.Add(a, uint64(bV)))
	if oa == 0 {
		goto d
	}
	ob = *(*int64)(unsafe.Add(a, uint64(fo)))
	gK = ob
an:
	m.StepsLeft = b - 1
	m.T0[gK].(func(*base.Module, int64, int64))(m, bU, l0)
	a = m.M
	b = m.StepsLeft
d:
	ji = ja + 1
	dD = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	if guarded && uint64(dD+640) >= m.MaxMem || !guarded && uint64(dD+640)|(m.MemSize.Load()-uint64(dD+640+4)) >= 1<<48 {
		panic(oob{})
	}
	oc = int64(*(*int32)(unsafe.Add(a, uint64(dD+640))))
	if ji < oc {
		gJ = gJ + 32
		ja = ji
		goto eh
	}
	bW = dD
	goto bS
ei:
	jd = 0
	m.StepsLeft = b - 1
	Fn322(m, 624975, 285, jd, jd)
	a = m.M
	b = m.StepsLeft
	goto ej
ek:
	if je != 0 {
		goto el
	}
	if guarded && uint64(H+56) >= m.MaxMem || !guarded && uint64(H+56)|(m.MemSize.Load()-uint64(H+56+8)) >= 1<<48 {
		panic(oob{})
	}
	jf = *(*int64)(unsafe.Add(a, uint64(H+56)))
	if jf != 0 {
		gK = jf
		goto an
	}
	if guarded && uint64(H+40) >= m.MaxMem || !guarded && uint64(H+40)|(m.MemSize.Load()-uint64(H+40+8)) >= 1<<48 {
		panic(oob{})
	}
	n4 = *(*int64)(unsafe.Add(a, uint64(H+40)))
	gK = n4
	goto an
em:
	jh = 0
	m.StepsLeft = b - 1
	Fn322(m, 624975, 258, jh, jh)
	a = m.M
	b = m.StepsLeft
	goto en
bT:
	ct = 24
	fp = bW
	jj = 0
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	if guarded && uint64(fq+ct-24) >= m.MaxMem || !guarded && uint64(fq+ct-24)|(m.MemSize.Load()-uint64(fq+ct-24+8)) >= 1<<48 {
		panic(oob{})
	}
	cu = *(*int64)(unsafe.Add(a, uint64(fq+ct-24)))
	if cu == 0 {
		aP = fp
		goto H
	}
	if guarded && uint64(cu+424) >= m.MaxMem || !guarded && uint64(cu+424)|(m.MemSize.Load()-uint64(cu+424+8)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int64)(unsafe.Add(a, uint64(cu+424)))
	if dE == 0 {
		aP = fp
		goto H
	}
	if guarded && uint64(dE+88) >= m.MaxMem || !guarded && uint64(dE+88)|(m.MemSize.Load()-uint64(dE+88+8)) >= 1<<48 {
		panic(oob{})
	}
	jk = *(*int64)(unsafe.Add(a, uint64(dE+88)))
	if jk == 0 {
		aP = fp
		goto H
	}
	m.StepsLeft = b - 1
	m.T0[jk].(func(*base.Module, int64, int64))(m, cu, l0)
	a = m.M
	b = m.StepsLeft
	od = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	aP = od
H:
	jl = jj + 1
	if guarded && uint64(aP+688) >= m.MaxMem || !guarded && uint64(aP+688)|(m.MemSize.Load()-uint64(aP+688+4)) >= 1<<48 {
		panic(oob{})
	}
	oe = int64(*(*int32)(unsafe.Add(a, uint64(aP+688))))
	if jl < oe {
		ct = ct + 56
		fp = aP
		jj = jl
		goto eo
	}
	cv = aP
	goto bU
bV:
	gL = 16
	gM = cv
	jm = 0
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	bl = of + gL
	if guarded && uint64(bl-16) >= m.MaxMem || !guarded && uint64(bl-16)|(m.MemSize.Load()-uint64(bl-16+8)) >= 1<<48 {
		panic(oob{})
	}
	cw = *(*int64)(unsafe.Add(a, uint64(bl-16)))
	if cw == 0 {
		bX = gM
		goto ao
	}
	if guarded && uint64(cw+1224) >= m.MaxMem || !guarded && uint64(cw+1224)|(m.MemSize.Load()-uint64(cw+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	fr = *(*int64)(unsafe.Add(a, uint64(cw+1224)))
	if guarded && uint64(fr+24) >= m.MaxMem || !guarded && uint64(fr+24)|(m.MemSize.Load()-uint64(fr+24+8)) >= 1<<48 {
		panic(oob{})
	}
	jn = *(*int64)(unsafe.Add(a, uint64(fr+24)))
	if jn == 0 {
		bX = gM
		goto ao
	}
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	og = *(*int64)(unsafe.Add(a, uint64(bl)))
	m.StepsLeft = b - 1
	m.T0[jn].(func(*base.Module, int64, int64))(m, cw, og)
	a = m.M
	b = m.StepsLeft
	oh = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	bX = oh
ao:
	jo = jm + 1
	if guarded && uint64(bX+640) >= m.MaxMem || !guarded && uint64(bX+640)|(m.MemSize.Load()-uint64(bX+640+4)) >= 1<<48 {
		panic(oob{})
	}
	oi = int64(*(*int32)(unsafe.Add(a, uint64(bX+640))))
	if jo < oi {
		gL = gL + 32
		gM = bX
		jm = jo
		goto ep
	}
	goto bW
bX:
	gN = 24
	jq = 0
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ok = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	bn = ok + gN
	if guarded && uint64(bn-24) >= m.MaxMem || !guarded && uint64(bn-24)|(m.MemSize.Load()-uint64(bn-24+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(bn-24)))
	if x == 0 {
		goto e
	}
	if guarded && uint64(bn) >= m.MaxMem || !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(bn)))
	if guarded && uint64(ah+10) >= m.MaxMem || !guarded && uint64(ah+10)|(m.MemSize.Load()-uint64(ah+10+1)) >= 1<<48 {
		panic(oob{})
	}
	rF = int32(*(*uint8)(unsafe.Add(a, uint64(ah+10))))
	if rF&14 == 0 {
		goto e
	}
	if guarded && uint64(ah+9) >= m.MaxMem || !guarded && uint64(ah+9)|(m.MemSize.Load()-uint64(ah+9+1)) >= 1<<48 {
		panic(oob{})
	}
	rG = int32(*(*uint8)(unsafe.Add(a, uint64(ah+9))))
	if rG != 1 {
		goto e
	}
	if guarded && uint64(ah+8) >= m.MaxMem || !guarded && uint64(ah+8)|(m.MemSize.Load()-uint64(ah+8+1)) >= 1<<48 {
		panic(oob{})
	}
	rH = int32(*(*uint8)(unsafe.Add(a, uint64(ah+8))))
	if rH != 1 {
		goto e
	}
	if guarded && uint64(x+424) >= m.MaxMem || !guarded && uint64(x+424)|(m.MemSize.Load()-uint64(x+424+8)) >= 1<<48 {
		panic(oob{})
	}
	bo = *(*int64)(unsafe.Add(a, uint64(x+424)))
	if c == 0 {
		goto er
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ol = *(*int64)(unsafe.Add(a, uint64(c+8)))
	jr = ol
es:
	if guarded && uint64(x+88) >= m.MaxMem || !guarded && uint64(x+88)|(m.MemSize.Load()-uint64(x+88+4)) >= 1<<48 {
		panic(oob{})
	}
	rI = *(*int32)(unsafe.Add(a, uint64(x+88)))
	dF = 32
	if guarded && uint64(x+dF) >= m.MaxMem || !guarded && uint64(x+dF)|(m.MemSize.Load()-uint64(x+dF+8)) >= 1<<48 {
		panic(oob{})
	}
	om = *(*int64)(unsafe.Add(a, uint64(x+dF)))
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm)+8)) = om
	*(*int32)(unsafe.Add(a, uint64(bm))) = rI
	on = m.G0
	I = on - dF
	m.G0 = I
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	oo = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.I32_wrap_i64(int64(uint64(oo)>>(uint(base.I64_extend_i32_u(int32(4)))%64))&1) != 0 {
		goto et
	}
eu:
	m.G0 = I + 32
	if guarded && uint64(bo+96) >= m.MaxMem || !guarded && uint64(bo+96)|(m.MemSize.Load()-uint64(bo+96+8)) >= 1<<48 {
		panic(oob{})
	}
	jt = *(*int64)(unsafe.Add(a, uint64(bo+96)))
	if jt != 0 {
		goto ev
	}
	if guarded && uint64(bo+16) >= m.MaxMem || !guarded && uint64(bo+16)|(m.MemSize.Load()-uint64(bo+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ju = *(*int64)(unsafe.Add(a, uint64(bo+16)))
	if ju == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	m.T0[ju].(func(*base.Module, int64))(m, x)
	a = m.M
	b = m.StepsLeft
e:
	jv = jq + 1
	ft = *(*int64)(unsafe.Add(a, uint64(jp)))
	if guarded && uint64(ft+688) >= m.MaxMem || !guarded && uint64(ft+688)|(m.MemSize.Load()-uint64(ft+688+4)) >= 1<<48 {
		panic(oob{})
	}
	op = int64(*(*int32)(unsafe.Add(a, uint64(ft+688))))
	if jv < op {
		gN = gN + 56
		jq = jv
		goto eq
	}
	goto bY
er:
	jr = 0
	goto es
et:
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+8)) = bm
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+16)) = 623280
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+24)) = I + 8
	js = 0
	m.StepsLeft = b - 1
	Fn9251(m, jr, 615501, js, js, I+16)
	a = m.M
	b = m.StepsLeft
	goto eu
ev:
	m.StepsLeft = b - 1
	m.T0[jt].(func(*base.Module, int64, int64))(m, x, l0)
	a = m.M
	b = m.StepsLeft
	goto e
bZ:
	gO = 24
	jx = eW
	eu = lA
ew:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	bq = or + gO
	if guarded && uint64(bq-24) >= m.MaxMem || !guarded && uint64(bq-24)|(m.MemSize.Load()-uint64(bq-24+8)) >= 1<<48 {
		panic(oob{})
	}
	os = *(*int64)(unsafe.Add(a, uint64(bq-24)))
	if os == 0 {
		cQ = eu
		goto p
	}
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	br = *(*int64)(unsafe.Add(a, uint64(bq)))
	if guarded && uint64(br+16) >= m.MaxMem || !guarded && uint64(br+16)|(m.MemSize.Load()-uint64(br+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aQ = *(*int64)(unsafe.Add(a, uint64(br+16)))
	if aQ == 0 {
		cQ = eu
		goto p
	}
	if guarded && uint64(br+8) >= m.MaxMem || !guarded && uint64(br+8)|(m.MemSize.Load()-uint64(br+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fu = *(*int64)(unsafe.Add(a, uint64(br+8)))
	if guarded && uint64(fu+1480) >= m.MaxMem || !guarded && uint64(fu+1480)|(m.MemSize.Load()-uint64(fu+1480+8)) >= 1<<48 {
		panic(oob{})
	}
	bY = *(*int64)(unsafe.Add(a, uint64(fu+1480)))
	if guarded && uint64(bY+9) >= m.MaxMem || !guarded && uint64(bY+9)|(m.MemSize.Load()-uint64(bY+9+1)) >= 1<<48 {
		panic(oob{})
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint64(bY+9))))
	if rJ != 1 {
		cQ = eu
		goto p
	}
	if !guarded && uint64(bY+10)|(m.MemSize.Load()-uint64(bY+10+1)) >= 1<<48 {
		panic(oob{})
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint64(bY+10))))
	if rK&14 == 0 {
		cQ = eu
		goto p
	}
	if c == 0 {
		goto ex
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ot = *(*int64)(unsafe.Add(a, uint64(c+8)))
	jy = ot
ey:
	if guarded && uint64(aQ+24) >= m.MaxMem || !guarded && uint64(aQ+24)|(m.MemSize.Load()-uint64(aQ+24+4)) >= 1<<48 {
		panic(oob{})
	}
	rL = *(*int32)(unsafe.Add(a, uint64(aQ+24)))
	if !guarded && uint64(aQ+56)|(m.MemSize.Load()-uint64(aQ+56+8)) >= 1<<48 {
		panic(oob{})
	}
	ou = *(*int64)(unsafe.Add(a, uint64(aQ+56)))
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bp)+8)) = ou
	*(*int32)(unsafe.Add(a, uint64(bp))) = rL
	ov = m.G0
	J = ov - 32
	m.G0 = J
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	ow = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.I32_wrap_i64(int64(uint64(ow)>>(uint(base.I64_extend_i32_u(int32(4)))%64))&1) != 0 {
		goto ez
	}
eA:
	m.G0 = J + 32
	jA = 0
	fv = aQ + 88
	if !guarded && uint64(fv)|(m.MemSize.Load()-uint64(fv+8)) >= 1<<48 {
		panic(oob{})
	}
	jB = *(*int64)(unsafe.Add(a, uint64(fv)))
	if jB != fv {
		goto eB
	}
	n = jA
eC:
	if n == 0 {
		goto ap
	}
	lB = 1
	dG = n + 168
	if guarded && uint64(dG) >= m.MaxMem || !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+4)) >= 1<<48 {
		panic(oob{})
	}
	hi = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(dG))), base.Ui32(lB)))
	if hi == 0 {
		goto eD
	}
	if 0 <= hi+1|hi {
		goto ap
	}
	lC = lB
eE:
	m.StepsLeft = b - 1
	Fn8312(m, dG, lC)
	a = m.M
	b = m.StepsLeft
ap:
	if n != 0 {
		goto eF
	}
eG:
	if n == 0 {
		goto q
	}
	if 18446744073709547520 < uint64(n) {
		goto q
	}
	cB = n + 168
	lD = 1
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+4)) >= 1<<48 {
		panic(oob{})
	}
	lE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cB))), base.Ui32(lD)))
	if lE != lD {
		goto eH
	}
	m.StepsLeft = b - 1
	Fn8993(m, cB)
	a = m.M
	b = m.StepsLeft
q:
	rQ = *(*int32)(unsafe.Add(a, uint64(jw)))
	cQ = rQ
p:
	jL = jx + 1
	if jL < base.I64_extend_i32_s(cQ) {
		gO = gO + 40
		jx = jL
		eu = cQ
		goto ew
	}
	goto b0
ex:
	jy = 0
	goto ey
ez:
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+8)) = bp
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+16)) = 623242
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+24)) = J + 8
	jz = 0
	m.StepsLeft = b - 1
	Fn9251(m, jy, 615501, jz, jz, J+16)
	a = m.M
	b = m.StepsLeft
	goto eA
eB:
	n = jB - 104
	goto eC
eD:
	lC = 2
	goto eE
eF:
	if guarded && uint64(n+96) >= m.MaxMem || !guarded && uint64(n+96)|(m.MemSize.Load()-uint64(n+96+8)) >= 1<<48 {
		panic(oob{})
	}
	cx = *(*int64)(unsafe.Add(a, uint64(n+96)))
	bZ = cx + 104
	jC = 0
	ox = m.G1
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	oy = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bZ))), base.Ui64(jC), base.Ui64(ox)))
	if oy != jC {
		goto eI
	}
eJ:
	if guarded && uint64(cx+96) >= m.MaxMem || !guarded && uint64(cx+96)|(m.MemSize.Load()-uint64(cx+96+8)) >= 1<<48 {
		panic(oob{})
	}
	jD = *(*int64)(unsafe.Add(a, uint64(cx+96)))
	cy = cx + 88
	if jD == cy {
		goto aq
	}
	rM = base.B2i32(l0 == 0)
	jE = jA
	aR = jD
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = aR - 104
	dI = aR + 90
	if guarded && uint64(dI) >= m.MaxMem || !guarded && uint64(dI)|(m.MemSize.Load()-uint64(dI+1)) >= 1<<48 {
		panic(oob{})
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint64(dI))))
	if rN != 1 {
		bs = jE
		goto f
	}
	if n == dH {
		bs = n
		goto f
	}
	if aR == cy {
		bs = n
		goto f
	}
	as = dH
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(as+194) >= m.MaxMem || !guarded && uint64(as+194)|(m.MemSize.Load()-uint64(as+194+1)) >= 1<<48 {
		panic(oob{})
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint64(as+194))))
	if rO != 1 {
		fw = as
		dJ = as
		goto eM
	}
	if guarded && uint64(as+112) >= m.MaxMem || !guarded && uint64(as+112)|(m.MemSize.Load()-uint64(as+112+8)) >= 1<<48 {
		panic(oob{})
	}
	jF = *(*int64)(unsafe.Add(a, uint64(as+112)))
	gP = jF - 104
	if base.B2i32(n != gP)&base.B2i32(cy != jF) != 0 {
		as = gP
		goto eL
	}
	fw = gP
	dJ = n
eM:
	if fw == dH {
		bs = dJ
		goto f
	}
	jG = fw + 104
	if jG == cy {
		bs = dJ
		goto f
	}
	cz = fw
	dK = jG
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l0 == 0 {
		goto ar
	}
	if guarded && uint64(cz+152) >= m.MaxMem || !guarded && uint64(cz+152)|(m.MemSize.Load()-uint64(cz+152+8)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int64)(unsafe.Add(a, uint64(cz+152)))
	if guarded && uint64(fx+48) >= m.MaxMem || !guarded && uint64(fx+48)|(m.MemSize.Load()-uint64(fx+48+8)) >= 1<<48 {
		panic(oob{})
	}
	jH = *(*int64)(unsafe.Add(a, uint64(fx+48)))
	if jH == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	m.T0[jH].(func(*base.Module, int64, int64))(m, cz, l0)
	a = m.M
	b = m.StepsLeft
ar:
	if guarded && uint64(dK) >= m.MaxMem || !guarded && uint64(dK)|(m.MemSize.Load()-uint64(dK+8)) >= 1<<48 {
		panic(oob{})
	}
	fy = *(*int64)(unsafe.Add(a, uint64(dK)))
	if fy == aR {
		bs = dJ
		goto f
	}
	if cy != fy {
		cz = fy - 104
		dK = fy
		goto eN
	}
	bs = dJ
f:
	if l0 == 0 {
		goto as
	}
	bt = 48
	if guarded && uint64(aR+bt) >= m.MaxMem || !guarded && uint64(aR+bt)|(m.MemSize.Load()-uint64(aR+bt+8)) >= 1<<48 {
		panic(oob{})
	}
	fz = *(*int64)(unsafe.Add(a, uint64(aR+bt)))
	if guarded && uint64(fz+bt) >= m.MaxMem || !guarded && uint64(fz+bt)|(m.MemSize.Load()-uint64(fz+bt+8)) >= 1<<48 {
		panic(oob{})
	}
	jI = *(*int64)(unsafe.Add(a, uint64(fz+bt)))
	if jI == 0 {
		goto as
	}
	m.StepsLeft = b - 1
	m.T0[jI].(func(*base.Module, int64, int64))(m, dH, l0)
	a = m.M
	b = m.StepsLeft
as:
	rP = int32(*(*uint8)(unsafe.Add(a, uint64(dI))))
	if rP != 0 {
		goto eO
	}
	cA = dH
eP:
	if cA == n {
		goto aq
	}
	if guarded && uint64(cA+112) >= m.MaxMem || !guarded && uint64(cA+112)|(m.MemSize.Load()-uint64(cA+112+8)) >= 1<<48 {
		panic(oob{})
	}
	jJ = *(*int64)(unsafe.Add(a, uint64(cA+112)))
	if jJ != cy {
		jE = bs
		aR = jJ
		goto eK
	}
aq:
	oz = 0
	jK = m.G1
	oA = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(bZ))), base.Ui64(jK), base.Ui64(oz)))
	if oA != jK {
		goto eQ
	}
eR:
	goto eG
eI:
	m.StepsLeft = b - 1
	Fn1321(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto eJ
eO:
	cA = bs
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn1324(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto eR
eH:
	if 0 < lE {
		goto q
	}
	m.StepsLeft = b - 1
	Fn8312(m, cB, 3)
	a = m.M
	b = m.StepsLeft
	goto q
b1:
	gQ = 24
	jO = 0
	ev = lF
eS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	oC = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	bv = oC + gQ
	if guarded && uint64(bv-24) >= m.MaxMem || !guarded && uint64(bv-24)|(m.MemSize.Load()-uint64(bv-24+8)) >= 1<<48 {
		panic(oob{})
	}
	oD = *(*int64)(unsafe.Add(a, uint64(bv-24)))
	if oD == 0 {
		cR = ev
		goto r
	}
	if guarded && uint64(bv) >= m.MaxMem || !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	bw = *(*int64)(unsafe.Add(a, uint64(bv)))
	if guarded && uint64(bw+16) >= m.MaxMem || !guarded && uint64(bw+16)|(m.MemSize.Load()-uint64(bw+16+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(bw+16)))
	if K == 0 {
		cR = ev
		goto r
	}
	if guarded && uint64(bw+8) >= m.MaxMem || !guarded && uint64(bw+8)|(m.MemSize.Load()-uint64(bw+8+8)) >= 1<<48 {
		panic(oob{})
	}
	fA = *(*int64)(unsafe.Add(a, uint64(bw+8)))
	if guarded && uint64(fA+1480) >= m.MaxMem || !guarded && uint64(fA+1480)|(m.MemSize.Load()-uint64(fA+1480+8)) >= 1<<48 {
		panic(oob{})
	}
	b0 = *(*int64)(unsafe.Add(a, uint64(fA+1480)))
	if guarded && uint64(b0+9) >= m.MaxMem || !guarded && uint64(b0+9)|(m.MemSize.Load()-uint64(b0+9+1)) >= 1<<48 {
		panic(oob{})
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint64(b0+9))))
	if rR != 1 {
		cR = ev
		goto r
	}
	if !guarded && uint64(b0+10)|(m.MemSize.Load()-uint64(b0+10+1)) >= 1<<48 {
		panic(oob{})
	}
	rS = int32(*(*uint8)(unsafe.Add(a, uint64(b0+10))))
	if rS&14 == 0 {
		cR = ev
		goto r
	}
	if guarded && uint64(K+136) >= m.MaxMem || !guarded && uint64(K+136)|(m.MemSize.Load()-uint64(K+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(K+136)))
	if c == 0 {
		goto eT
	}
	if guarded && uint64(c+8) >= m.MaxMem || !guarded && uint64(c+8)|(m.MemSize.Load()-uint64(c+8+8)) >= 1<<48 {
		panic(oob{})
	}
	oE = *(*int64)(unsafe.Add(a, uint64(c+8)))
	jP = oE
eU:
	if guarded && uint64(K+24) >= m.MaxMem || !guarded && uint64(K+24)|(m.MemSize.Load()-uint64(K+24+4)) >= 1<<48 {
		panic(oob{})
	}
	rT = *(*int32)(unsafe.Add(a, uint64(K+24)))
	oF = *(*int64)(unsafe.Add(a, uint64(K+56)))
	if guarded && uint64(bu) >= m.MaxMem || !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bu)+8)) = oF
	*(*int32)(unsafe.Add(a, uint64(bu))) = rT
	oG = m.G0
	L = oG - 32
	m.G0 = L
	if !guarded && m.MemSize.Load() < uint64(_consts[85]) {
		panic(oob{})
	}
	oH = *(*int64)(unsafe.Add(a, _consts[86]))
	if base.I32_wrap_i64(int64(uint64(oH)>>(uint(base.I64_extend_i32_u(int32(4)))%64))&1) != 0 {
		goto eV
	}
eW:
	m.G0 = L + 32
	jR = K + 88
	jS = *(*int64)(unsafe.Add(a, uint64(jR)))
	if jR != jS {
		goto eX
	}
	Q = 0
eY:
	if Q == 0 {
		goto at
	}
	lG = 1
	dL = Q + 168
	if guarded && uint64(dL) >= m.MaxMem || !guarded && uint64(dL)|(m.MemSize.Load()-uint64(dL+4)) >= 1<<48 {
		panic(oob{})
	}
	hj = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(dL))), base.Ui32(lG)))
	if hj == 0 {
		goto eZ
	}
	if 0 <= hj+1|hj {
		goto at
	}
	lH = lG
e0:
	m.StepsLeft = b - 1
	Fn8312(m, dL, lH)
	a = m.M
	b = m.StepsLeft
at:
	if ai == 0 {
		goto s
	}
	if guarded && uint64(ai+72) >= m.MaxMem || !guarded && uint64(ai+72)|(m.MemSize.Load()-uint64(ai+72+8)) >= 1<<48 {
		panic(oob{})
	}
	jT = *(*int64)(unsafe.Add(a, uint64(ai+72)))
	if jT != 0 {
		goto e1
	}
	if !guarded && uint64(ai+88)|(m.MemSize.Load()-uint64(ai+88+8)) >= 1<<48 {
		panic(oob{})
	}
	jU = *(*int64)(unsafe.Add(a, uint64(ai+88)))
	if jU != 0 {
		goto e2
	}
	if guarded && uint64(ai+32) >= m.MaxMem || !guarded && uint64(ai+32)|(m.MemSize.Load()-uint64(ai+32+8)) >= 1<<48 {
		panic(oob{})
	}
	jV = *(*int64)(unsafe.Add(a, uint64(ai+32)))
	if jV == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	m.T0[jV].(func(*base.Module, int64))(m, K)
	a = m.M
	b = m.StepsLeft
s:
	if Q != 0 {
		goto e3
	}
e4:
	if Q == 0 {
		goto t
	}
	if 18446744073709547520 < uint64(Q) {
		goto t
	}
	cD = Q + 168
	lM = 1
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+4)) >= 1<<48 {
		panic(oob{})
	}
	lN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cD))), base.Ui32(lM)))
	if lN != lM {
		goto e5
	}
	m.StepsLeft = b - 1
	Fn8993(m, cD)
	a = m.M
	b = m.StepsLeft
t:
	rU = *(*int32)(unsafe.Add(a, uint64(jN)))
	cR = rU
r:
	j0 = jO + 1
	if j0 < base.I64_extend_i32_s(cR) {
		gQ = gQ + 40
		jO = j0
		ev = cR
		goto eS
	}
	goto b2
eT:
	jP = 0
	goto eU
eV:
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L)+8)) = bu
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L)+16)) = 623303
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L)+24)) = L + 8
	jQ = 0
	m.StepsLeft = b - 1
	Fn9251(m, jP, 615501, jQ, jQ, L+16)
	a = m.M
	b = m.StepsLeft
	goto eW
eX:
	Q = jS - 104
	goto eY
eZ:
	lH = 2
	goto e0
e1:
	m.StepsLeft = b - 1
	m.T0[jT].(func(*base.Module, int64, int64))(m, K, l0)
	a = m.M
	b = m.StepsLeft
	goto s
e2:
	m.StepsLeft = b - 1
	m.T0[jU].(func(*base.Module, int64))(m, K)
	a = m.M
	b = m.StepsLeft
	goto s
e3:
	lI = 1
	dM = Q + 168
	if guarded && uint64(dM) >= m.MaxMem || !guarded && uint64(dM)|(m.MemSize.Load()-uint64(dM+4)) >= 1<<48 {
		panic(oob{})
	}
	hk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(dM))), base.Ui32(lI)))
	if hk == 0 {
		goto e6
	}
	if 0 <= hk+1|hk {
		goto e7
	}
	lJ = lI
e8:
	m.StepsLeft = b - 1
	Fn8312(m, dM, lJ)
	a = m.M
	b = m.StepsLeft
e7:
	if guarded && uint64(Q+96) >= m.MaxMem || !guarded && uint64(Q+96)|(m.MemSize.Load()-uint64(Q+96+8)) >= 1<<48 {
		panic(oob{})
	}
	oI = *(*int64)(unsafe.Add(a, uint64(Q+96)))
	dN = oI + 104
	jW = 0
	oJ = m.G1
	if guarded && uint64(dN) >= m.MaxMem || !guarded && uint64(dN)|(m.MemSize.Load()-uint64(dN+8)) >= 1<<48 {
		panic(oob{})
	}
	oK = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(dN))), base.Ui64(jW), base.Ui64(oJ)))
	if oK != jW {
		goto e9
	}
fa:
	s = Q
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(s+152) >= m.MaxMem || !guarded && uint64(s+152)|(m.MemSize.Load()-uint64(s+152+8)) >= 1<<48 {
		panic(oob{})
	}
	fB = *(*int64)(unsafe.Add(a, uint64(s+152)))
	if guarded && uint64(fB+56) >= m.MaxMem || !guarded && uint64(fB+56)|(m.MemSize.Load()-uint64(fB+56+8)) >= 1<<48 {
		panic(oob{})
	}
	jX = *(*int64)(unsafe.Add(a, uint64(fB+56)))
	if jX != 0 {
		goto fc
	}
fd:
	if guarded && uint64(s+104) >= m.MaxMem || !guarded && uint64(s+104)|(m.MemSize.Load()-uint64(s+104+8)) >= 1<<48 {
		panic(oob{})
	}
	gR = *(*int64)(unsafe.Add(a, uint64(s+104)))
	if guarded && uint64(s+96) >= m.MaxMem || !guarded && uint64(s+96)|(m.MemSize.Load()-uint64(s+96+8)) >= 1<<48 {
		panic(oob{})
	}
	jY = *(*int64)(unsafe.Add(a, uint64(s+96)))
	if gR == jY+88 {
		goto au
	}
	fC = gR - 104
	if fC == 0 {
		goto au
	}
	cC = gR - -64
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+4)) >= 1<<48 {
		panic(oob{})
	}
	hl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(cC))), base.Ui32(int32(1))))
	if hl == 0 {
		goto fe
	}
	if 0 <= hl+1|hl {
		dP = fC
		goto I
	}
	m.StepsLeft = b - 1
	Fn8312(m, cC, 1)
	a = m.M
	b = m.StepsLeft
	dP = fC
I:
	if 18446744073709547520 < uint64(s) {
		goto J
	}
	dQ = s + 168
	lK = 1
	if !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+4)) >= 1<<48 {
		panic(oob{})
	}
	lL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(dQ))), base.Ui32(lK)))
	if lL != lK {
		goto ff
	}
	m.StepsLeft = b - 1
	Fn8993(m, dQ)
	a = m.M
	b = m.StepsLeft
J:
	if dP != 0 {
		s = dP
		goto fb
	}
	goto e4
e6:
	lJ = 2
	goto e8
e9:
	m.StepsLeft = b - 1
	Fn1321(m, dN)
	a = m.M
	b = m.StepsLeft
	goto fa
fc:
	m.StepsLeft = b - 1
	m.T0[jX].(func(*base.Module, int64, int64))(m, s, l0)
	a = m.M
	b = m.StepsLeft
	goto fd
au:
	dO = jY + 104
	oL = 0
	jZ = m.G1
	if guarded && uint64(dO) >= m.MaxMem || !guarded && uint64(dO)|(m.MemSize.Load()-uint64(dO+8)) >= 1<<48 {
		panic(oob{})
	}
	oM = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(dO))), base.Ui64(jZ), base.Ui64(oL)))
	if oM != jZ {
		goto fg
	}
fh:
	dP = 0
	goto I
fe:
	m.StepsLeft = b - 1
	Fn8312(m, cC, 2)
	a = m.M
	b = m.StepsLeft
	dP = fC
	goto I
fg:
	m.StepsLeft = b - 1
	Fn1324(m, dO)
	a = m.M
	b = m.StepsLeft
	goto fh
ff:
	if 0 < lL {
		goto J
	}
	m.StepsLeft = b - 1
	Fn8312(m, dQ, 3)
	a = m.M
	b = m.StepsLeft
	goto J
e5:
	if 0 < lN {
		goto t
	}
	m.StepsLeft = b - 1
	Fn8312(m, cD, 3)
	a = m.M
	b = m.StepsLeft
	goto t
b3:
	gS = 24
	j2 = 0
	ew = lO
fi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	oN = *(*int64)(unsafe.Add(a, uint64(l0+56)))
	bx = oN + gS
	if guarded && uint64(bx-24) >= m.MaxMem || !guarded && uint64(bx-24)|(m.MemSize.Load()-uint64(bx-24+8)) >= 1<<48 {
		panic(oob{})
	}
	aA = *(*int64)(unsafe.Add(a, uint64(bx-24)))
	if aA == 0 {
		cS = ew
		goto u
	}
	if guarded && uint64(aA+1600) >= m.MaxMem || !guarded && uint64(aA+1600)|(m.MemSize.Load()-uint64(aA+1600+8)) >= 1<<48 {
		panic(oob{})
	}
	oO = *(*int64)(unsafe.Add(a, uint64(aA+1600)))
	dR = oO + 56
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+8)) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int64)(unsafe.Add(a, uint64(dR)))
	if j3 == 0 {
		cS = ew
		goto u
	}
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+8)) >= 1<<48 {
		panic(oob{})
	}
	fD = *(*int64)(unsafe.Add(a, uint64(bx)))
	if guarded && uint64(fD+136) >= m.MaxMem || !guarded && uint64(fD+136)|(m.MemSize.Load()-uint64(fD+136+8)) >= 1<<48 {
		panic(oob{})
	}
	dS = *(*int64)(unsafe.Add(a, uint64(fD+136)))
	if dS == 0 {
		cS = ew
		goto u
	}
	if guarded && uint64(dS - -64) >= m.MaxMem || !guarded && uint64(dS - -64)|(m.MemSize.Load()-uint64(dS - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	oP = *(*int64)(unsafe.Add(a, uint64(dS - -64)))
	if oP == 0 {
		cS = ew
		goto u
	}
	if guarded && uint64(aA+132) >= m.MaxMem || !guarded && uint64(aA+132)|(m.MemSize.Load()-uint64(aA+132+4)) >= 1<<48 {
		panic(oob{})
	}
	rV = *(*int32)(unsafe.Add(a, uint64(aA+132)))
	if rV != 18 {
		goto fj
	}
	j5 = j3
fk:
	m.StepsLeft = b - 1
	m.T0[j5].(func(*base.Module, int64, int64))(m, aA, l0)
	a = m.M
	b = m.StepsLeft
	rW = *(*int32)(unsafe.Add(a, uint64(j1)))
	cS = rW
u:
	j6 = j2 + 1
	if j6 < base.I64_extend_i32_s(cS) {
		gS = gS + 40
		j2 = j6
		ew = cS
		goto fi
	}
	goto b4
fj:
	j4 = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 1608, j4, j4)
	a = m.M
	b = m.StepsLeft
	oQ = *(*int64)(unsafe.Add(a, uint64(dR)))
	j5 = oQ
	goto fk
b5:
	fE = dT
	gT = 24
	j7 = eW
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oR = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	by = oR + gT
	if guarded && uint64(by-24) >= m.MaxMem || !guarded && uint64(by-24)|(m.MemSize.Load()-uint64(by-24+8)) >= 1<<48 {
		panic(oob{})
	}
	aS = *(*int64)(unsafe.Add(a, uint64(by-24)))
	if aS == 0 {
		b1 = fE
		goto av
	}
	if guarded && uint64(by) >= m.MaxMem || !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	dU = *(*int64)(unsafe.Add(a, uint64(by)))
	if guarded && uint64(dU+11) >= m.MaxMem || !guarded && uint64(dU+11)|(m.MemSize.Load()-uint64(dU+11+1)) >= 1<<48 {
		panic(oob{})
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint64(dU+11))))
	if rY != 1 {
		b1 = fE
		goto av
	}
	at = fE + 328
	lP = 0
	lQ = m.G2
	m.G2 = lP
	if !guarded && m.MemSize.Load() < uint64(_consts[75]) {
		panic(oob{})
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	if rZ == lP {
		goto fm
	}
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	ex = *(*int32)(unsafe.Add(a, uint64(at)))
	if int32(uint32(ex)>>16) == ex&65535 {
		goto fn
	}
fo:
	m.StepsLeft = b - 1
	Fn219(m, at)
	a = m.M
	b = m.StepsLeft
aw:
	gU = base.I64_extend_i32_u(lQ)
fp:
	fF = dU + 320
	if !guarded && uint64(fF)|(m.MemSize.Load()-uint64(fF+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(fF)))
	if f != 0 {
		goto fq
	}
fr:
	oZ = *(*int64)(unsafe.Add(a, uint64(c7)))
	dV = oZ + 328
	o0 = 0
	if guarded && uint64(dV) >= m.MaxMem || !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+2)) >= 1<<48 {
		panic(oob{})
	}
	r3 = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(dV)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	r4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if r4 != 0 {
		goto fs
	}
ft:
	if gU != 1 {
		goto ax
	}
	fI = m.G3
	if guarded && uint64(fI) >= m.MaxMem || !guarded && uint64(fI)|(m.MemSize.Load()-uint64(fI+4)) >= 1<<48 {
		panic(oob{})
	}
	r5 = *(*int32)(unsafe.Add(a, uint64(fI)))
	if r5 == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn163(m)
	a = m.M
	b = m.StepsLeft
fu:
	o1 = *(*int64)(unsafe.Add(a, uint64(c7)))
	b1 = o1
av:
	j8 = j7 + 1
	if guarded && uint64(b1+688) >= m.MaxMem || !guarded && uint64(b1+688)|(m.MemSize.Load()-uint64(b1+688+4)) >= 1<<48 {
		panic(oob{})
	}
	o2 = int64(*(*int32)(unsafe.Add(a, uint64(b1+688))))
	if j8 < o2 {
		fE = b1
		gT = gT + 56
		j7 = j8
		goto fl
	}
	goto b6
fm:
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	lR = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(at))), base.Ui32(int32(65536))))
	lS = int32(uint32(lR) >> 16)
	if lS == lR&65535 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn217(m, at, lS)
	a = m.M
	b = m.StepsLeft
	gU = base.I64_extend_i32_u(lQ)
	goto fp
fn:
	r0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint64(at))), base.Ui32(ex), base.Ui32(ex+65536)))
	if r0 == ex {
		goto aw
	}
	goto fo
fq:
	oS = m.G0
	t = oS - 32
	m.G0 = t
	if guarded && uint64(aS+136) >= m.MaxMem || !guarded && uint64(aS+136)|(m.MemSize.Load()-uint64(aS+136+4)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int32)(unsafe.Add(a, uint64(aS+136)))
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	cE = *(*int64)(unsafe.Add(a, uint64(aS)))
	if guarded && uint64(cE+332) >= m.MaxMem || !guarded && uint64(cE+332)|(m.MemSize.Load()-uint64(cE+332+4)) >= 1<<48 {
		panic(oob{})
	}
	r1 = *(*int32)(unsafe.Add(a, uint64(cE+332)))
	if r1 != 0 {
		goto fv
	}
	m.StepsLeft = b - 1
	oV = Fn1785(m)
	a = m.M
	b = m.StepsLeft
	fG = 0
	fH = oV
fw:
	if guarded && uint64(f+72) >= m.MaxMem || !guarded && uint64(f+72)|(m.MemSize.Load()-uint64(f+72+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f+72))) = lT
	if !guarded && uint64(f+88)|(m.MemSize.Load()-uint64(f+88+4)) >= 1<<48 {
		panic(oob{})
	}
	r2 = *(*int32)(unsafe.Add(a, uint64(f+88)))
	switch r2 - 1 {
	case 0, 1:
		goto fx
	case 2:
		goto fy
	default:
	}
ay:
	m.StepsLeft = b - 1
	Fn9096(m, cE, f, fH)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + 32
	*(*int64)(unsafe.Add(a, uint64(fF))) = 0
	goto fr
fv:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t)+8)) = 0
	m.StepsLeft = b - 1
	oT = Fn9330(m, cE, lT, t+8)
	a = m.M
	b = m.StepsLeft
	oU = *(*int64)(unsafe.Add(a, uint64(t)+8))
	fG = oT
	fH = oU
	goto fw
fy:
	if fG != 0 {
		goto fz
	}
fA:
	if !guarded && uint64(f+104)|(m.MemSize.Load()-uint64(f+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+104))) = fH
	goto ay
fx:
	m.StepsLeft = b - 1
	Fn1699(m, t+16, fH)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+24)) >= 1<<48 {
		panic(oob{})
	}
	oW = *(*int64)(unsafe.Add(a, uint64(t)+16))
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+32)) >= 1<<48 {
		panic(oob{})
	}
	oX = *(*int64)(unsafe.Add(a, uint64(t)+24))
	oY = base.I64_div_s(oX, int64(1000))
	if !guarded && uint64(f+108)|(m.MemSize.Load()-uint64(f+108+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(f+108))) = uint32(oY)
	*(*uint32)(unsafe.Add(a, uint64(f+104))) = uint32(oW)
	if !guarded && uint64(f+112)|(m.MemSize.Load()-uint64(f+112+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint32)(unsafe.Add(a, uint64(f+112))) = uint32(fG)
	goto ay
fz:
	if !guarded && uint64(f+112)|(m.MemSize.Load()-uint64(f+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+112))) = fG
	goto fA
fs:
	m.StepsLeft = b - 1
	Fn218(m, dV)
	a = m.M
	b = m.StepsLeft
	goto ft
ax:
	m.G2 = base.I32_wrap_i64(gU)
	goto fu
b7:
	gV = dW
	ka = 0
	gW = 24
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	aj = o3 + gW
	if guarded && uint64(aj-24) >= m.MaxMem || !guarded && uint64(aj-24)|(m.MemSize.Load()-uint64(aj-24+8)) >= 1<<48 {
		panic(oob{})
	}
	o4 = *(*int64)(unsafe.Add(a, uint64(aj-24)))
	if o4 == 0 {
		b2 = gV
		goto az
	}
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	bz = *(*int64)(unsafe.Add(a, uint64(aj)))
	if guarded && uint64(bz+328) >= m.MaxMem || !guarded && uint64(bz+328)|(m.MemSize.Load()-uint64(bz+328+8)) >= 1<<48 {
		panic(oob{})
	}
	bA = *(*int64)(unsafe.Add(a, uint64(bz+328)))
	if bA == 0 {
		b2 = gV
		goto az
	}
	if guarded && uint64(aj-8) >= m.MaxMem || !guarded && uint64(aj-8)|(m.MemSize.Load()-uint64(aj-8+8)) >= 1<<48 {
		panic(oob{})
	}
	o5 = *(*int64)(unsafe.Add(a, uint64(aj-8)))
	dX = o5 + 328
	if guarded && uint64(dX) >= m.MaxMem || !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+8)) >= 1<<48 {
		panic(oob{})
	}
	kb = *(*int64)(unsafe.Add(a, uint64(dX)))
	if kb == 0 {
		goto K
	}
	cF = kb + 8
	lU = 1
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+4)) >= 1<<48 {
		panic(oob{})
	}
	lV = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint64(cF))), base.Ui32(lU)))
	if lV != lU {
		goto fC
	}
	m.StepsLeft = b - 1
	Fn3244(m, cF-8)
	a = m.M
	b = m.StepsLeft
K:
	dY = bA + 8
	if guarded && uint64(dY) >= m.MaxMem || !guarded && uint64(dY)|(m.MemSize.Load()-uint64(dY+4)) >= 1<<48 {
		panic(oob{})
	}
	hm = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint64(dY))), base.Ui32(int32(1))))
	if hm == 0 {
		goto fD
	}
	lW = 1
	if 0 <= hm+lW|hm {
		goto fE
	}
	lX = lW
fF:
	m.StepsLeft = b - 1
	Fn8312(m, dY, lX)
	a = m.M
	b = m.StepsLeft
fE:
	*(*int64)(unsafe.Add(a, uint64(dX))) = bA
	if guarded && uint64(bz+320) >= m.MaxMem || !guarded && uint64(bz+320)|(m.MemSize.Load()-uint64(bz+320+8)) >= 1<<48 {
		panic(oob{})
	}
	o6 = *(*int64)(unsafe.Add(a, uint64(bz+320)))
	if o6 != 0 {
		goto fG
	}
fH:
	kd = bA + 56
	m.StepsLeft = b - 1
	o7 = Fn1365(m, kd)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(bA+48)|(m.MemSize.Load()-uint64(bA+48+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bA+48))) = -1
	bB = bA + 64
	if !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+8)) >= 1<<48 {
		panic(oob{})
	}
	o8 = *(*int64)(unsafe.Add(a, uint64(bB)))
	if o8 != bB {
		goto aA
	}
fI:
	m.StepsLeft = b - 1
	Fn1368(m, kd, o7)
	a = m.M
	b = m.StepsLeft
	pb = *(*int64)(unsafe.Add(a, uint64(j9)))
	b2 = pb
az:
	ke = ka + 1
	if guarded && uint64(b2+688) >= m.MaxMem || !guarded && uint64(b2+688)|(m.MemSize.Load()-uint64(b2+688+4)) >= 1<<48 {
		panic(oob{})
	}
	pc = int64(*(*int32)(unsafe.Add(a, uint64(b2+688))))
	if ke < pc {
		gV = b2
		ka = ke
		gW = gW + 56
		goto fB
	}
	goto b8
fC:
	if 0 < lV {
		goto K
	}
	m.StepsLeft = b - 1
	Fn8312(m, cF, 3)
	a = m.M
	b = m.StepsLeft
	goto K
fD:
	lX = 2
	goto fF
fG:
	kc = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 2758, kc, kc)
	a = m.M
	b = m.StepsLeft
	goto fH
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = *(*int64)(unsafe.Add(a, uint64(bB)))
	if bB != R {
		goto fJ
	}
fK:
	pa = *(*int64)(unsafe.Add(a, uint64(bB)))
	if pa != bB {
		goto aA
	}
	goto fI
fJ:
	aT = 8
	if guarded && uint64(R-aT) >= m.MaxMem || !guarded && uint64(R-aT)|(m.MemSize.Load()-uint64(R-aT+8)) >= 1<<48 {
		panic(oob{})
	}
	o9 = *(*int64)(unsafe.Add(a, uint64(R-aT)))
	m.StepsLeft = b - 1
	r7 = Fn894(m, o9, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(R)))
	fJ = R + aT
	if !guarded && uint64(fJ)|(m.MemSize.Load()-uint64(fJ+8)) >= 1<<48 {
		panic(oob{})
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(fJ)))
	if guarded && uint64(dZ+aT) >= m.MaxMem || !guarded && uint64(dZ+aT)|(m.MemSize.Load()-uint64(dZ+aT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dZ+aT))) = d0
	if guarded && uint64(d0) >= m.MaxMem || !guarded && uint64(d0)|(m.MemSize.Load()-uint64(d0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d0))) = dZ
	*(*int64)(unsafe.Add(a, uint64(R))) = R
	*(*int64)(unsafe.Add(a, uint64(fJ))) = R
	goto fK
b9:
	kf = b3 + 56
	m.StepsLeft = b - 1
	pd = Fn1365(m, kf)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(b3+48) >= m.MaxMem || !guarded && uint64(b3+48)|(m.MemSize.Load()-uint64(b3+48+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b3+48))) = -1
	bC = b3 + 64
	if !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+8)) >= 1<<48 {
		panic(oob{})
	}
	pe = *(*int64)(unsafe.Add(a, uint64(bC)))
	if pe != bC {
		goto aB
	}
fL:
	m.StepsLeft = b - 1
	Fn1368(m, kf, pd)
	a = m.M
	b = m.StepsLeft
	cG = *(*int64)(unsafe.Add(a, uint64(fK)))
	kg = cG + 24
	m.StepsLeft = b - 1
	ph = Fn1365(m, kg)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(cG+16) >= m.MaxMem || !guarded && uint64(cG+16)|(m.MemSize.Load()-uint64(cG+16+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cG+16))) = -1
	bD = cG + 32
	if !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+8)) >= 1<<48 {
		panic(oob{})
	}
	pi = *(*int64)(unsafe.Add(a, uint64(bD)))
	if pi != bD {
		goto aC
	}
fM:
	m.StepsLeft = b - 1
	Fn1368(m, kg, ph)
	a = m.M
	b = m.StepsLeft
	goto ca
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int64)(unsafe.Add(a, uint64(bC)))
	if bC != S {
		goto fN
	}
fO:
	pg = *(*int64)(unsafe.Add(a, uint64(bC)))
	if pg != bC {
		goto aB
	}
	goto fL
fN:
	aU = 8
	if guarded && uint64(S-aU) >= m.MaxMem || !guarded && uint64(S-aU)|(m.MemSize.Load()-uint64(S-aU+8)) >= 1<<48 {
		panic(oob{})
	}
	pf = *(*int64)(unsafe.Add(a, uint64(S-aU)))
	m.StepsLeft = b - 1
	r8 = Fn894(m, pf, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(S)))
	fL = S + aU
	if !guarded && uint64(fL)|(m.MemSize.Load()-uint64(fL+8)) >= 1<<48 {
		panic(oob{})
	}
	d2 = *(*int64)(unsafe.Add(a, uint64(fL)))
	if guarded && uint64(d1+aU) >= m.MaxMem || !guarded && uint64(d1+aU)|(m.MemSize.Load()-uint64(d1+aU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d1+aU))) = d2
	if guarded && uint64(d2) >= m.MaxMem || !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d2))) = d1
	*(*int64)(unsafe.Add(a, uint64(S))) = S
	*(*int64)(unsafe.Add(a, uint64(fL))) = S
	goto fO
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int64)(unsafe.Add(a, uint64(bD)))
	if bD != T {
		goto fP
	}
fQ:
	pk = *(*int64)(unsafe.Add(a, uint64(bD)))
	if pk != bD {
		goto aC
	}
	goto fM
fP:
	aV = 8
	if guarded && uint64(T-aV) >= m.MaxMem || !guarded && uint64(T-aV)|(m.MemSize.Load()-uint64(T-aV+8)) >= 1<<48 {
		panic(oob{})
	}
	pj = *(*int64)(unsafe.Add(a, uint64(T-aV)))
	m.StepsLeft = b - 1
	r9 = Fn894(m, pj, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	d3 = *(*int64)(unsafe.Add(a, uint64(T)))
	fM = T + aV
	if !guarded && uint64(fM)|(m.MemSize.Load()-uint64(fM+8)) >= 1<<48 {
		panic(oob{})
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(fM)))
	if guarded && uint64(d3+aV) >= m.MaxMem || !guarded && uint64(d3+aV)|(m.MemSize.Load()-uint64(d3+aV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d3+aV))) = d4
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d4))) = d3
	*(*int64)(unsafe.Add(a, uint64(T))) = T
	*(*int64)(unsafe.Add(a, uint64(fM))) = T
	goto fQ
cc:
	if aC == 0 {
		goto fR
	}
	d5 = aC + 8
	if guarded && uint64(d5) >= m.MaxMem || !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+8)) >= 1<<48 {
		panic(oob{})
	}
	pp = *(*int64)(unsafe.Add(a, uint64(d5)))
	m.StepsLeft = b - 1
	pq = Fn9587(m, pp)
	a = m.M
	b = m.StepsLeft
	pr = *(*int64)(unsafe.Add(a, uint64(d5)))
	aW = pr
	kl = pq
fS:
	km = 0
	if guarded && uint64(aW+80) >= m.MaxMem || !guarded && uint64(aW+80)|(m.MemSize.Load()-uint64(aW+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kn = *(*int64)(unsafe.Add(a, uint64(aW+80)))
	if kn == km {
		goto fT
	}
	ko = kn
fU:
	if guarded && uint64(ak+16) >= m.MaxMem || !guarded && uint64(ak+16)|(m.MemSize.Load()-uint64(ak+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak+16))) = 617482
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak)+8)) = ko
	*(*int64)(unsafe.Add(a, uint64(ak))) = kl
	m.StepsLeft = b - 1
	Fn322(m, 617437, 401, 617466, ak)
	a = m.M
	b = m.StepsLeft
	kp = km
	goto cd
fR:
	m.StepsLeft = b - 1
	po = Fn9587(m, 0)
	a = m.M
	b = m.StepsLeft
	aW = 0
	kl = po
	goto fS
fT:
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+8)) >= 1<<48 {
		panic(oob{})
	}
	ps = *(*int64)(unsafe.Add(a, uint64(aW)))
	ko = ps
	goto fU
cf:
	if aD == 0 {
		goto fV
	}
	d6 = aD + 8
	if guarded && uint64(d6) >= m.MaxMem || !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+8)) >= 1<<48 {
		panic(oob{})
	}
	pz = *(*int64)(unsafe.Add(a, uint64(d6)))
	m.StepsLeft = b - 1
	pA = Fn9587(m, pz)
	a = m.M
	b = m.StepsLeft
	pB = *(*int64)(unsafe.Add(a, uint64(d6)))
	aX = pB
	kr = pA
fW:
	ks = 0
	if guarded && uint64(aX+80) >= m.MaxMem || !guarded && uint64(aX+80)|(m.MemSize.Load()-uint64(aX+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int64)(unsafe.Add(a, uint64(aX+80)))
	if kt == ks {
		goto fX
	}
	ku = kt
fY:
	if guarded && uint64(al+16) >= m.MaxMem || !guarded && uint64(al+16)|(m.MemSize.Load()-uint64(al+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al+16))) = 617482
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al)+8)) = ku
	*(*int64)(unsafe.Add(a, uint64(al))) = kr
	m.StepsLeft = b - 1
	Fn322(m, 617437, 401, 617466, al)
	a = m.M
	b = m.StepsLeft
	kv = ks
	goto cg
fV:
	m.StepsLeft = b - 1
	py = Fn9587(m, 0)
	a = m.M
	b = m.StepsLeft
	aX = 0
	kr = py
	goto fW
fX:
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	pC = *(*int64)(unsafe.Add(a, uint64(aX)))
	ku = pC
	goto fY
ci:
	gZ = gY + 16
	if guarded && uint64(d+-40) >= m.MaxMem || !guarded && uint64(d+-40)|(m.MemSize.Load()-uint64(d+-40+1)) >= 1<<48 {
		panic(oob{})
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint64(d+-40))))
	if sj&1 == 0 {
		goto fZ
	}
	d8 = gY + 24
	if guarded && uint64(d8) >= m.MaxMem || !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+8)) >= 1<<48 {
		panic(oob{})
	}
	pH = *(*int64)(unsafe.Add(a, uint64(d8)))
	*(*int64)(unsafe.Add(a, uint64(d8))) = bF
	kw = gZ
	cK = pH
f0:
	if guarded && uint64(d+-8) >= m.MaxMem || !guarded && uint64(d+-8)|(m.MemSize.Load()-uint64(d+-8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+-8))) = cK
	if guarded && uint64(d+-16) >= m.MaxMem || !guarded && uint64(d+-16)|(m.MemSize.Load()-uint64(d+-16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+-16))) = kw
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cK))) = bF
	goto cj
fZ:
	cJ = gZ
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(cJ) >= m.MaxMem || !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+8)) >= 1<<48 {
		panic(oob{})
	}
	au = *(*int64)(unsafe.Add(a, uint64(cJ)))
	if gZ != au {
		goto f2
	}
f3:
	if guarded && uint64(au+8) >= m.MaxMem || !guarded && uint64(au+8)|(m.MemSize.Load()-uint64(au+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au+8))) = bF
	kw = au
	cK = cJ
	goto f0
f2:
	if guarded && uint64(au-24) >= m.MaxMem || !guarded && uint64(au-24)|(m.MemSize.Load()-uint64(au-24+1)) >= 1<<48 {
		panic(oob{})
	}
	sk = int32(*(*uint8)(unsafe.Add(a, uint64(au-24))))
	if sk&16 != 0 {
		cJ = au
		goto f1
	}
	goto f3
ck:
	if aE == 0 {
		goto f4
	}
	d9 = aE + 8
	if guarded && uint64(d9) >= m.MaxMem || !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+8)) >= 1<<48 {
		panic(oob{})
	}
	pL = *(*int64)(unsafe.Add(a, uint64(d9)))
	m.StepsLeft = b - 1
	pM = Fn9587(m, pL)
	a = m.M
	b = m.StepsLeft
	pN = *(*int64)(unsafe.Add(a, uint64(d9)))
	aY = pN
	kx = pM
f5:
	ky = 0
	if guarded && uint64(aY+80) >= m.MaxMem || !guarded && uint64(aY+80)|(m.MemSize.Load()-uint64(aY+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kz = *(*int64)(unsafe.Add(a, uint64(aY+80)))
	if kz == ky {
		goto f6
	}
	kA = kz
f7:
	if guarded && uint64(am+16) >= m.MaxMem || !guarded && uint64(am+16)|(m.MemSize.Load()-uint64(am+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am+16))) = 617482
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am)+8)) = kA
	*(*int64)(unsafe.Add(a, uint64(am))) = kx
	m.StepsLeft = b - 1
	Fn322(m, 617437, 401, 617466, am)
	a = m.M
	b = m.StepsLeft
	kB = ky
	goto cl
f4:
	m.StepsLeft = b - 1
	pK = Fn9587(m, 0)
	a = m.M
	b = m.StepsLeft
	aY = 0
	kx = pK
	goto f5
f6:
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+8)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(aY)))
	kA = pO
	goto f7
cm:
	m.StepsLeft = b - 1
	Fn921(m)
	a = m.M
	b = m.StepsLeft
	ea = kD
	goto ab
cn:
	*(*int64)(unsafe.Add(a, uint64(o)+8)) = cI
	*(*int64)(unsafe.Add(a, uint64(o))) = 183084
	m.StepsLeft = b - 1
	Fn1400(m, 183053, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn15716(m, 1009916)
	a = m.M
	b = m.StepsLeft
	f2 = m.G1
	if guarded && uint64(f2+24) >= m.MaxMem || !guarded && uint64(f2+24)|(m.MemSize.Load()-uint64(f2+24+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(f2+24))) = 0
	ea = b5
	goto ab
co:
	kH = kF
	goto cp
cq:
	kI = 1
	goto cr
cs:
	if aF == 0 {
		goto f8
	}
	eb = aF + 8
	if guarded && uint64(eb) >= m.MaxMem || !guarded && uint64(eb)|(m.MemSize.Load()-uint64(eb+8)) >= 1<<48 {
		panic(oob{})
	}
	pW = *(*int64)(unsafe.Add(a, uint64(eb)))
	m.StepsLeft = b - 1
	pX = Fn9587(m, pW)
	a = m.M
	b = m.StepsLeft
	pY = *(*int64)(unsafe.Add(a, uint64(eb)))
	aZ = pY
	kJ = pX
f9:
	kK = 0
	if guarded && uint64(aZ+80) >= m.MaxMem || !guarded && uint64(aZ+80)|(m.MemSize.Load()-uint64(aZ+80+8)) >= 1<<48 {
		panic(oob{})
	}
	kL = *(*int64)(unsafe.Add(a, uint64(aZ+80)))
	if kL == kK {
		goto ga
	}
	kM = kL
gb:
	if guarded && uint64(an+16) >= m.MaxMem || !guarded && uint64(an+16)|(m.MemSize.Load()-uint64(an+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an+16))) = 617482
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an)+8)) = kM
	*(*int64)(unsafe.Add(a, uint64(an))) = kJ
	m.StepsLeft = b - 1
	Fn322(m, 617437, 401, 617466, an)
	a = m.M
	b = m.StepsLeft
	f5 = kK
	goto ct
f8:
	m.StepsLeft = b - 1
	pV = Fn9587(m, 0)
	a = m.M
	b = m.StepsLeft
	aZ = 0
	kJ = pV
	goto f9
ga:
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	pZ = *(*int64)(unsafe.Add(a, uint64(aZ)))
	kM = pZ
	goto gb
cu:
	ec = kI
	goto cv
cw:
	if guarded && uint64(d+-8) >= m.MaxMem || !guarded && uint64(d+-8)|(m.MemSize.Load()-uint64(d+-8+8)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, uint64(d+-8)))
	if aG == p2 {
		goto cy
	}
	goto cx
cz:
	g3 = eg
	g4 = 16
	kO = 0
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p7 = *(*int64)(unsafe.Add(a, uint64(l0+32)))
	bG = p7 + g4
	if guarded && uint64(bG-16) >= m.MaxMem || !guarded && uint64(bG-16)|(m.MemSize.Load()-uint64(bG-16+8)) >= 1<<48 {
		panic(oob{})
	}
	cL = *(*int64)(unsafe.Add(a, uint64(bG-16)))
	if cL == 0 {
		b6 = g3
		goto aD
	}
	if guarded && uint64(cL+1224) >= m.MaxMem || !guarded && uint64(cL+1224)|(m.MemSize.Load()-uint64(cL+1224+8)) >= 1<<48 {
		panic(oob{})
	}
	f8 = *(*int64)(unsafe.Add(a, uint64(cL+1224)))
	if guarded && uint64(f8+8) >= m.MaxMem || !guarded && uint64(f8+8)|(m.MemSize.Load()-uint64(f8+8+8)) >= 1<<48 {
		panic(oob{})
	}
	kP = *(*int64)(unsafe.Add(a, uint64(f8+8)))
	if kP == 0 {
		b6 = g3
		goto aD
	}
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+8)) >= 1<<48 {
		panic(oob{})
	}
	p8 = *(*int64)(unsafe.Add(a, uint64(bG)))
	m.StepsLeft = b - 1
	m.T0[kP].(func(*base.Module, int64, int64))(m, cL, p8)
	a = m.M
	b = m.StepsLeft
	p9 = *(*int64)(unsafe.Add(a, uint64(l0+8)))
	b6 = p9
aD:
	kQ = kO + 1
	if guarded && uint64(b6+640) >= m.MaxMem || !guarded && uint64(b6+640)|(m.MemSize.Load()-uint64(b6+640+4)) >= 1<<48 {
		panic(oob{})
	}
	qa = int64(*(*int32)(unsafe.Add(a, uint64(b6+640))))
	if kQ < qa {
		g3 = b6
		g4 = g4 + 32
		kO = kQ
		goto gc
	}
	goto cA
aP:
	kS = l0 + 8
	eh = *(*int64)(unsafe.Add(a, uint64(kS)))
	if guarded && uint64(eh+688) >= m.MaxMem || !guarded && uint64(eh+688)|(m.MemSize.Load()-uint64(eh+688+4)) >= 1<<48 {
		panic(oob{})
	}
	ss = *(*int32)(unsafe.Add(a, uint64(eh+688)))
	if 0 < ss {
		goto gd
	}
ge:
	goto aQ
gd:
	qc = base.I64_div_u_s(kR, int64(1000000))
	kT = base.I64_extend_i32_u(base.I32_wrap_i64(qc)) << 4
	f9 = 0
	g5 = eh
	g6 = 16
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qd = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	bH = qd + g6
	if guarded && uint64(bH-16) >= m.MaxMem || !guarded && uint64(bH-16)|(m.MemSize.Load()-uint64(bH-16+8)) >= 1<<48 {
		panic(oob{})
	}
	ei = *(*int64)(unsafe.Add(a, uint64(bH-16)))
	if ei == 0 {
		b8 = g5
		goto aE
	}
	st = base.B2i32(int64(1)<<(uint(f9)%64)&base.I64_extend_i32_u(cP) != 0)
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+8)) >= 1<<48 {
		panic(oob{})
	}
	ga = *(*int64)(unsafe.Add(a, uint64(bH)))
	if guarded && uint64(ga+310) >= m.MaxMem || !guarded && uint64(ga+310)|(m.MemSize.Load()-uint64(ga+310+1)) >= 1<<48 {
		panic(oob{})
	}
	su = int32(*(*uint8)(unsafe.Add(a, uint64(ga+310))))
	if st == su {
		b8 = g5
		goto aE
	}
	if guarded && uint64(ei+1640) >= m.MaxMem || !guarded && uint64(ei+1640)|(m.MemSize.Load()-uint64(ei+1640+8)) >= 1<<48 {
		panic(oob{})
	}
	kU = *(*int64)(unsafe.Add(a, uint64(ei+1640)))
	b7 = kU + 96
	kV = 0
	qe = m.G1
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+8)) >= 1<<48 {
		panic(oob{})
	}
	qf = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(b7))), base.Ui64(kV), base.Ui64(qe)))
	if qf != kV {
		goto gg
	}
gh:
	if int64(1)<<(uint(f9)%64)&base.I64_extend_i32_u(cP) != 0 {
		goto gi
	}
	kW = 128
gj:
	ej = kU + kW
	if guarded && uint64(ej) >= m.MaxMem || !guarded && uint64(ej)|(m.MemSize.Load()-uint64(ej+8)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, uint64(ej)))
	if kX == 0 {
		goto gk
	}
	kY = int64(uint64(kX*3+kT) >> 2)
gl:
	*(*int64)(unsafe.Add(a, uint64(ej))) = kY
	qg = 0
	kZ = m.G1
	qh = int64(base.AtomicRmwCmpxchgU64((*uint64)(unsafe.Add(a, uint64(b7))), base.Ui64(kZ), base.Ui64(qg)))
	if qh != kZ {
		goto gm
	}
gn:
	qi = *(*int64)(unsafe.Add(a, uint64(kS)))
	b8 = qi
aE:
	k0 = f9 + 1
	if guarded && uint64(b8+688) >= m.MaxMem || !guarded && uint64(b8+688)|(m.MemSize.Load()-uint64(b8+688+4)) >= 1<<48 {
		panic(oob{})
	}
	qj = int64(*(*int32)(unsafe.Add(a, uint64(b8+688))))
	if k0 < qj {
		f9 = k0
		g5 = b8
		g6 = g6 + 56
		goto gf
	}
	goto ge
gg:
	m.StepsLeft = b - 1
	Fn1321(m, b7)
	a = m.M
	b = m.StepsLeft
	goto gh
gi:
	kW = 120
	goto gj
gk:
	kY = kT
	goto gl
gm:
	m.StepsLeft = b - 1
	Fn1324(m, b7)
	a = m.M
	b = m.StepsLeft
	goto gn
aR:
	k2 = 0
	g7 = 16
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = *(*int64)(unsafe.Add(a, uint64(l0+40)))
	bI = qk + g7
	if guarded && uint64(bI-16) >= m.MaxMem || !guarded && uint64(bI-16)|(m.MemSize.Load()-uint64(bI-16+8)) >= 1<<48 {
		panic(oob{})
	}
	k3 = *(*int64)(unsafe.Add(a, uint64(bI-16)))
	if k3 == 0 {
		goto L
	}
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+8)) >= 1<<48 {
		panic(oob{})
	}
	gc = *(*int64)(unsafe.Add(a, uint64(bI)))
	if guarded && uint64(gc+328) >= m.MaxMem || !guarded && uint64(gc+328)|(m.MemSize.Load()-uint64(gc+328+8)) >= 1<<48 {
		panic(oob{})
	}
	av = *(*int64)(unsafe.Add(a, uint64(gc+328)))
	if av == 0 {
		goto gq
	}
	k5 = av + 88
	m.StepsLeft = b - 1
	ql = Fn1365(m, k5)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(av+80) >= m.MaxMem || !guarded && uint64(av+80)|(m.MemSize.Load()-uint64(av+80+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(av+80))) = -1
	bJ = av + 96
	if !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+8)) >= 1<<48 {
		panic(oob{})
	}
	qm = *(*int64)(unsafe.Add(a, uint64(bJ)))
	if qm != bJ {
		goto aF
	}
gr:
	m.StepsLeft = b - 1
	Fn1368(m, k5, ql)
	a = m.M
	b = m.StepsLeft
	cM = av + 48
	lZ = 0
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+4)) >= 1<<48 {
		panic(oob{})
	}
	sx = *(*int32)(unsafe.Add(a, uint64(cM)))
	if sx == lZ {
		goto gs
	}
	k6 = av + 56
	m.StepsLeft = b - 1
	qp = Fn1365(m, k6)
	a = m.M
	b = m.StepsLeft
	l1 = *(*int32)(unsafe.Add(a, uint64(cM)))
	switch l1 + 1 {
	case 0:
		goto gt
	case 1:
		l2 = lZ
		goto gu
	default:
	}
	*(*int32)(unsafe.Add(a, uint64(cM))) = l1 - 1
gt:
	l2 = 1
gu:
	m.StepsLeft = b - 1
	Fn1368(m, k6, qp)
	a = m.M
	b = m.StepsLeft
	l3 = l2
gv:
	if l3 == 0 {
		goto gw
	}
gx:
	cN = k3 + 1504
	m.StepsLeft = b - 1
	Fn1364(m, cN)
	a = m.M
	b = m.StepsLeft
	ge = av + 112
	if !guarded && uint64(ge)|(m.MemSize.Load()-uint64(ge+8)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int64)(unsafe.Add(a, uint64(ge)))
	gf = av + 120
	if !guarded && uint64(gf)|(m.MemSize.Load()-uint64(gf+8)) >= 1<<48 {
		panic(oob{})
	}
	en = *(*int64)(unsafe.Add(a, uint64(gf)))
	if guarded && uint64(em+8) >= m.MaxMem || !guarded && uint64(em+8)|(m.MemSize.Load()-uint64(em+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(em+8))) = en
	if guarded && uint64(en) >= m.MaxMem || !guarded && uint64(en)|(m.MemSize.Load()-uint64(en+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(en))) = em
	*(*int64)(unsafe.Add(a, uint64(gf))) = 290
	*(*int64)(unsafe.Add(a, uint64(ge))) = 256
	qq = 0
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+2)) >= 1<<48 {
		panic(oob{})
	}
	sy = int32(base.AtomicRmwAddLane(unsafe.Add(a, uint64(cN)), 65535, base.Ui32(int32(1))))
	if !guarded && m.MemSize.Load() < uint64(_consts[50]) {
		panic(oob{})
	}
	sz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[51]))))
	if sz != 0 {
		goto gy
	}
L:
	k8 = k2 + 1
	gg = *(*int64)(unsafe.Add(a, uint64(k1)))
	if guarded && uint64(gg+688) >= m.MaxMem || !guarded && uint64(gg+688)|(m.MemSize.Load()-uint64(gg+688+4)) >= 1<<48 {
		panic(oob{})
	}
	qr = int64(*(*int32)(unsafe.Add(a, uint64(gg+688))))
	if k8 < qr {
		k2 = k8
		g7 = g7 + 56
		goto gp
	}
	goto aS
gq:
	k4 = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 2789, k4, k4)
	a = m.M
	b = m.StepsLeft
	goto L
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int64)(unsafe.Add(a, uint64(bJ)))
	if bJ != V {
		goto gz
	}
gA:
	qo = *(*int64)(unsafe.Add(a, uint64(bJ)))
	if qo != bJ {
		goto aF
	}
	goto gr
gz:
	a0 = 8
	if guarded && uint64(V-a0) >= m.MaxMem || !guarded && uint64(V-a0)|(m.MemSize.Load()-uint64(V-a0+8)) >= 1<<48 {
		panic(oob{})
	}
	qn = *(*int64)(unsafe.Add(a, uint64(V-a0)))
	m.StepsLeft = b - 1
	sw = Fn894(m, qn, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	ek = *(*int64)(unsafe.Add(a, uint64(V)))
	gd = V + a0
	if !guarded && uint64(gd)|(m.MemSize.Load()-uint64(gd+8)) >= 1<<48 {
		panic(oob{})
	}
	el = *(*int64)(unsafe.Add(a, uint64(gd)))
	if guarded && uint64(ek+a0) >= m.MaxMem || !guarded && uint64(ek+a0)|(m.MemSize.Load()-uint64(ek+a0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ek+a0))) = el
	if guarded && uint64(el) >= m.MaxMem || !guarded && uint64(el)|(m.MemSize.Load()-uint64(el+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(el))) = ek
	*(*int64)(unsafe.Add(a, uint64(V))) = V
	*(*int64)(unsafe.Add(a, uint64(gd))) = V
	goto gA
gs:
	l3 = 0
	goto gv
gw:
	k7 = 0
	m.StepsLeft = b - 1
	Fn322(m, 622481, 2793, k7, k7)
	a = m.M
	b = m.StepsLeft
	goto gx
gy:
	m.StepsLeft = b - 1
	Fn218(m, cN)
	a = m.M
	b = m.StepsLeft
	goto L
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int64)(unsafe.Add(a, uint64(bK)))
	if bK != W {
		goto gB
	}
gC:
	qv = *(*int64)(unsafe.Add(a, uint64(bK)))
	if qv != bK {
		goto O
	}
	goto aT
gB:
	a1 = 8
	if guarded && uint64(W-a1) >= m.MaxMem || !guarded && uint64(W-a1)|(m.MemSize.Load()-uint64(W-a1+8)) >= 1<<48 {
		panic(oob{})
	}
	qu = *(*int64)(unsafe.Add(a, uint64(W-a1)))
	m.StepsLeft = b - 1
	sA = Fn894(m, qu, 3, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	eo = *(*int64)(unsafe.Add(a, uint64(W)))
	gi = W + a1
	if !guarded && uint64(gi)|(m.MemSize.Load()-uint64(gi+8)) >= 1<<48 {
		panic(oob{})
	}
	ep = *(*int64)(unsafe.Add(a, uint64(gi)))
	if guarded && uint64(eo+a1) >= m.MaxMem || !guarded && uint64(eo+a1)|(m.MemSize.Load()-uint64(eo+a1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eo+a1))) = ep
	if guarded && uint64(ep) >= m.MaxMem || !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ep))) = eo
	*(*int64)(unsafe.Add(a, uint64(W))) = W
	*(*int64)(unsafe.Add(a, uint64(gi))) = W
	goto gC
aU:
	l7 = 0
	goto aX
aY:
	if 0 < l9 {
		goto aZ
	}
	m.StepsLeft = b - 1
	Fn8312(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn16977(m *base.Module, l0 int64, l1 int64, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var eM, pD, pE, hH, pF, fR, pG, fS, fT, bO, eN, aC, hI, hJ, hK, fU int32
	var fV, hL, hM, hN, hO, pH, hP, hQ, hR, fW, pI, pJ, hS, cH, hT, hU int32
	var hV, pK, pL, hW, pM, hX, hY, hZ, h0, bP, pN, bQ, pO, pP, pQ, h1 int32
	var f, e, ai, h2, cI, cJ, h3, pR, pS, pT, h4, pU, h5, h6, h7, h8 int32
	var pV, h9, eO, eP, cK, eQ, ia, pW, ib, cL, ic, id, ie, pX, pY, ig int32
	var pZ, ih, ii, ij, fX, cM, p0, bR, p1, p2, fY, ik, il, fZ, f0, im int32
	var in, io, ip, p3, iq, ir, is, f1, p4, p5, p6, it, cN, iu, iv, iw int32
	var p7, p8, ix, p9, iy, iz, iA, f2, cO, qa, bS, qb, qc, qd, qe, qf int32
	var eR, iB, cP, aN, qg, iC, iD, cQ, qh, qi, qj, qk, ql, cR, qm, qn int32
	var qo, f3, qp, qq, iE, f4, A, iF, eS, iG, f5, qr, h, aO, iH, bT int32
	var iI, qs, Y, f6, qt, iJ, iK, iL, iM, iN, iO, bU, qu, Z, eT, iP int32
	var cS, f7, iQ, qv, iR, qw, iS, iT, iU, iV, iW, iX, qx, bi, iY, qy int32
	var f8, qz, iZ, i0, i1, i2, i3, qA, i4, cT, f9, bV, ga, gb, i5, i6 int32
	var gc, qB, i7, i8, i9, ja, jb, jc, qC, jd, cU, je, bW, gd, jf, jg int32
	var jh, ji, bX, aP, qD, qE, qF, jj, jk, qG, qH, qI, jl, jm, jn, jo int32
	var aQ, aR, jp, qJ, qK, qL, qM, bj, jq, qN, qO, qP, qQ, jr, qR, qS int32
	var eU, bY, ge, js, gf, jt, gg, gh, ju, bk, jv, qT, cV, aS, jw, qU int32
	var jx, cW, cX, jy, gi, jz, jA, jB, jC, jD, jE, jF, bl, eV, eW, jG int32
	var jH, jI, jJ, jK, jL, jM, jN, jO, bm, jP, jQ, aa, ab, qV, qW, gj int32
	var qX, qY, aT, i, k, l, qZ, q0, q1, q2, q3, cY, q4, aj, ak, jR int32
	var jS, gk, jT, q5, jU, jV, q6, jW, q7, jX, q8, jY, jZ, bZ, q9, cZ int32
	var ra, al, am, j0, j1, gl, j2, rb, j3, j4, rc, j5, rd, j6, re, j7 int32
	var j8, b0, j9, ka, kb, kc, kd, ke, kf, kg, bn, bo, rf, c0, rg, an int32
	var ao, kh, ki, gm, kj, rh, kk, kl, ri, km, rj, kn, rk, ko, kp, b1 int32
	var kq, kr, ks, kt, ku, kv, kw, kx, bp, bq, rl, c1, rm, ap, aq, ky int32
	var kz, gn, kA, rn, kB, kC, ro, kD, rp, kE, rq, kF, kG, b2, rr, aD int32
	var rs, rt, aU, n, ru, rv, rw, rx, ry, rz, rA, rB, rC, rD, rE, rF int32
	var rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, gp, rU int32
	var rV, kH, rW, rX, kI, b3, gq, kJ, gr, kK, gs, gt, aV, rY, kL, c2 int32
	var rZ, r0, r1, kM, r2, kN, kO, kP, kQ, kR, br, kS, b4, c3, r3, kT int32
	var gu, kU, kV, kW, kX, kY, kZ, k0, bs, eX, eY, k1, k2, k3, k4, k5 int32
	var ac, ad, r4, r5, r6, r7, B, gv, r8, r9, k6, k7, k8, k9, la, lb int32
	var lc, ld, le, lf, lg, lh, c4, gw, gx, aW, sa, li, lj, lk, ll, lm int32
	var ln, lo, lp, lq, sb, sc, lr, q, C, gy, sd, s, gz, se, ls, lt int32
	var lu, aX, lv, lw, lx, ly, lz, lA, lB, lC, lD, lE, lF, lG, c5, gA int32
	var gB, aY, aZ, sf, lH, lI, lJ, lK, lL, lM, lN, lO, lP, lQ, sg, sh int32
	var si, sj, sk, sl, sm, ae, sn, so, lR, eZ, sp, sq, c6, e0, c7, lS int32
	var lT, a0, lU, lV, lW, bt, lX, c8, sr, ss, lY, gC, st, su, gD, sv int32
	var e1, e2, bu, bv, aE, lZ, sw, sx, sy, gE, gF, sz, b5, l3, l4, sA int32
	var D, gG, sB, l5, sC, l6, l7, l8, gH, c9, sD, b6, sE, sF, sG, sH int32
	var b7, l9, ma, sI, E, gI, sJ, mb, sK, mc, md, me, gJ, da, sL, b8 int32
	var sM, sN, sO, sP, sQ, sR, mf, sS, mg, sT, sU, sV, b9, mh, mi, sW int32
	var F, gK, sX, mj, sY, mk, ml, mm, mn, ca, sZ, cb, s0, s1, s2, s3 int32
	var s4, s5, s6 int32
	var e3, s7, b, db, dc, dd, mo, s8, aF, e4, s9, mp, e5, bw, de, cc int64
	var gL, mq, mr, bx, ms, gM, mt, mu, ta, gN, df, dg, w, by, G, H int64
	var e6, gO, cd, mv, mw, mx, e7, gP, e8, my, mz, dh, e9, a1, mA, mB int64
	var fa, gQ, mC, mD, ce, di, c, tb, tc, td, dj, fb, te, tf, tg, fc int64
	var dk, dl, bz, mE, fd, gR, cf, dm, mF, mG, fe, dn, bA, I, J, ff int64
	var gS, cg, mH, mI, mJ, fg, gT, fh, mK, mL, do, fi, a2, mM, mN, fj int64
	var gU, mO, mP, ch, mQ, th, aG, fk, ti, mR, fl, bB, dp, ci, gV, mS int64
	var mT, bC, mU, gW, mV, mW, tj, gX, dq, dr, ds, bD, K, L, fm, gY int64
	var cj, mX, mY, mZ, fn, gZ, fo, m0, m1, dt, fp, a3, m2, m3, fq, g0 int64
	var m4, m5, ck, du, dv, dw, x, a4, dx, m6, dy, dz, dA, y, m7, m8 int64
	var m9, na, dB, tk, nb, tl, dC, dD, dE, ar, dF, dG, dH, p, dI, tm int64
	var cl, g1, g2, nc, tn, nd, dJ, bE, to, cm, g3, ne, dK, tp, cn, af int64
	var g4, g5, nf, g6, tq, co, g7, ng, g8, g9, bF, a5, dL, fr, dM, nh int64
	var fs, ft, bG, ha, fu, dN, dO, fv, dP, u, a6, a7, tr, dQ, v, dR int64
	var ni, nj, ts, dS, dT, z, dU, as, a8, a9, cp, cq, nk, nl, nm, nn int64
	var fw, fx, no, np, nq, dV, aH, tt, g, dW, dX, dY, dZ, aI, ba, N int64
	var O, P, Q, d0, d1, d2, aJ, bb, j, o, tu, tv, tw, tx, R, d3 int64
	var at, au, nr, ns, hb, nt, nu, nv, nw, nx, ny, nz, cr, S, d4, av int64
	var aw, nA, nB, hc, nC, nD, nE, nF, nG, nH, nI, cs, nJ, nK, nL, nM int64
	var nN, nO, nP, nQ, bH, bI, T, d5, ax, ay, nR, nS, hd, nT, nU, nV int64
	var nW, nX, nY, nZ, ct, n0, n1, n2, n3, n4, n5, n6, n7, bJ, bK, U int64
	var d6, az, aA, n8, n9, he, oa, ob, oc, od, oe, of, og, cu, ty, aK int64
	var oh, d7, d8, aB, aL, d9, ea, eb, ec, tz, oi, ed, bL, ee, cv, ef int64
	var oj, ok, ol, om, fy, fz, on, oo, op, eg, eh, ei, r, cw, t, hf int64
	var oq, bc, ej, hg, hh, or, os, ot, hi, ou, ov, hj, ow, hk, ek, hl int64
	var hm, hn, ox, oy, oz, oA, oB, el, fA, bd, oC, tA, tB, tC, tD, tE int64
	var tF, tG, ag, em, en, eo, ep, eq, cx, er, ho, hp, oD, oE, hq, oF int64
	var hr, hs, es, ht, hu, hv, oG, oH, oI, oJ, oK, et, fB, eu, ev, ew int64
	var cy, cz, cA, oL, ah, hw, hx, bM, be, fC, ex, oM, fD, fE, bN, ey int64
	var ez, aM, oN, oO, eA, eB, V, oP, hy, cB, oQ, oR, fF, oS, hz, fG int64
	var oT, oU, eC, fH, bf, fI, hA, oV, eD, oW, tH, cC, W, oX, hB, cD int64
	var oY, oZ, fJ, o0, hC, fK, o1, o2, eE, fL, bg, fM, hD, o3, eF, o4 int64
	var tI, cE, eG, eH, o5, o6, eI, eJ, X, o7, hE, cF, o8, o9, fN, pa int64
	var hF, fO, pb, pc, eK, fP, bh, fQ, hG, pd, eL, pe, tJ, cG int64
	var pf, pg, ph, pi, pj, pk, pl, pm, pn, po, pp, pq float32
	var pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC float64
	eM = 0
	e3 = 0
	s7 = m.G0
	b = s7 - 48
	m.G0 = b
	if l2&536870912 != 0 {
		goto b2
	}
	if l2&18874368 == 0 {
		goto b3
	}
	if l2&16841728 == 0 {
		goto b4
	}
	if l2 < 0 {
		goto b5
	}
	if l2&16777216 != 0 {
		goto b6
	}
	if l2&31744 == 16384 {
		goto b7
	}
	if l2&15360 == 8192 {
		goto b8
	}
	if l2&7168 == 4096 {
		goto b9
	}
	switch int32(uint32(l2)>>10)&3 - 1 {
	case 0:
		goto ca
	case 1:
		goto cb
	case 2:
		goto cc
	default:
	}
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ed = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ed) >= m.MaxMem || !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ed)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(ed)+8)) = 3
	rZ = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+37)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+36)) = uint8(rZ)
	r0 = 0
	*(*uint16)(unsafe.Add(a, uint64(b)+34)) = uint16(r0)
	bL = b + 34
Y:
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+4)) >= 1<<48 {
		panic(oob{})
	}
	r1 = *(*int32)(unsafe.Add(a, uint64(bL)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = r1
g:
	m.G0 = b + 48
	m.StepsLeft = d
	return
b2:
	pD = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(pD)
	pE = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(pE)
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	db = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(db)+8)) = 3
	goto g
I:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+9)) >= 1<<48 {
		panic(oob{})
	}
	s5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+8)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(s5)
	s6 = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(s6)
	goto g
aF:
	if !guarded && m.MemSize.Load() < uint64(_consts[89]) {
		panic(oob{})
	}
	s4 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+8)) = uint8(s4)
	goto I
aG:
	if bO != 31 {
		goto cd
	}
	cG = w
ce:
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+276)) >= 1<<48 {
		panic(oob{})
	}
	s2 = *(*int32)(unsafe.Add(a, uint64(cG)+272))
	s3 = *(*int32)(unsafe.Add(a, uint64(b)+44))
	*(*int32)(unsafe.Add(a, uint64(cG)+272)) = s2 | s3
	goto aF
cf:
	b9 = base.I32_wrap_i64(by)
	mh = 0
	mi = base.B2i32(fS != mh)
	X = b + 44
	o7 = 0
	if hT&16777216 == mh {
		F = b9
		goto Z
	}
	if b9&2139095040 != 0 {
		F = b9
		goto Z
	}
	if b9&8388607 == 0 {
		F = b9
		goto Z
	}
	sW = *(*int32)(unsafe.Add(a, uint64(X)))
	*(*int32)(unsafe.Add(a, uint64(X))) = sW | 128
	F = b9 & -2147483648
Z:
	gK = F & 2147483647
	if 2139095040 < uint32(gK) {
		goto cg
	}
	if gK != 0 {
		goto ch
	}
	pa = o7
ci:
	eL = pa
J:
	pe = eL
	goto aG
b3:
	hH = int32(uint32(l2)>>10) & 63
	if l2 < 0 {
		goto cj
	}
	if !(31 < uint32(hH)) {
		if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
			panic(oob{})
		}
		dc = *(*int64)(unsafe.Add(a, uint64(l1+8)))
		if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+24)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(dc)+16)) = base.I64_extend_i32_u(l2)
		*(*int32)(unsafe.Add(a, uint64(dc)+8)) = 3
		pF = 2
		if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+9)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(a, uint64(b)+8)) = uint8(pF)
		goto I
	}
cj:
	fR = int32(uint32(l2)>>22) & 3
	if 2 <= uint32(fR) {
		goto ck
	}
	fS = l2 & 65536
	fT = 31
	bO = l2 & fT
	eN = 64 - hH
	aC = int32(uint32(l2)>>5) & fT
	switch int32(uint32(l2)>>16)&fT - 2 {
	case 0, 1:
		goto cl
	default:
	case 22, 23:
		goto cm
	}
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	di = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(di)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(di)+8)) = 3
	pQ = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+8)) = uint8(pQ)
	goto I
ck:
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dd = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dd)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dd)+8)) = 3
	pG = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+8)) = uint8(pG)
	goto I
cm:
	hS = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = hS
	if l2 < hS {
		goto cn
	}
	cH = 32
co:
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(w+base.I64_extend_i32_u(aC)<<4) >= m.MaxMem || !guarded && uint64(w+base.I64_extend_i32_u(aC)<<4)|(m.MemSize.Load()-uint64(w+base.I64_extend_i32_u(aC)<<4+296)) >= 1<<48 {
		panic(oob{})
	}
	by = *(*int64)(unsafe.Add(a, uint64(w+base.I64_extend_i32_u(aC)<<4)+288))
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+272)) >= 1<<48 {
		panic(oob{})
	}
	hT = *(*int32)(unsafe.Add(a, uint64(w)+268))
	if fR == 0 {
		goto cf
	}
	hU = 0
	hV = base.B2i32(fS != hU)
	G = b + 44
	if hT&16777216 == hU {
		H = by
		goto aa
	}
	if by&9218868437227405312 != 0 {
		H = by
		goto aa
	}
	if by&4503599627370495 == 0 {
		H = by
		goto aa
	}
	pK = *(*int32)(unsafe.Add(a, uint64(G)))
	*(*int32)(unsafe.Add(a, uint64(G))) = pK | 128
	H = by & int64(-9223372036854775807-1)
aa:
	e6 = H & 9223372036854775807
	if 9218868437227405312 < uint64(e6) {
		goto cp
	}
	if e6 == 0 {
		goto cq
	}
	gO = -1
	hW = 25
	if cH<<(uint(hW)%32)>>(uint(hW)%32) < 0 {
		goto cr
	}
	cd = gO<<(uint(base.I64_extend_i32_u(cH))%64) ^ gO
cs:
	mv = 0
	if mv <= H {
		goto ct
	}
	mw = mv
cu:
	mx = int64(uint64(H)>>63) + int64(uint64(cd)>>1)
	if hV&1 != 0 {
		goto cv
	}
	e7 = mx
cw:
	if e6 == 9218868437227405312 {
		goto cx
	}
	gP = H & 4503599627370495
	hX = base.I32_wrap_i64(int64(uint64(H)>>52)) & 2047
	if hX == 0 {
		goto cy
	}
	e8 = gP<<10 | 4611686018427387904
	h0 = hX - 1023
cz:
	bP = h0 + eN
	if 64 <= bP {
		goto cA
	}
	if bP <= 61 {
		goto cB
	}
	dh = 2
	e9 = e8 << (uint(base.I64_extend_i32_u((bP+2)&63)) % 64)
	a1 = 0
aH:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(3))&7) - 1 {
	case 0:
		goto cC
	case 1:
		goto cD
	case 2, 4:
		bQ = 0
		goto q
	case 3:
		goto cE
	default:
	}
	if uint64(a1) <= uint64(dh) {
		goto cF
	}
	bQ = 1
q:
	fa = e9 + base.I64_extend_i32_u(bQ)
	if hV&1 == 0 {
		gQ = mx
		goto aI
	}
	if 0 <= H {
		gQ = cd
		goto aI
	}
	if fa != 0 {
		goto aJ
	}
	gQ = cd
aI:
	if uint64(gQ) < uint64(fa) {
		goto aJ
	}
	if a1 != 0 {
		goto cG
	}
cH:
	mC = 0
	if H < mC {
		goto cI
	}
	mD = fa
cJ:
	ce = mD & cd
r:
	pe = ce
	goto aG
cl:
	hI = 0
	hJ = base.B2i32(fS != hI)
	mo = 0
	s8 = m.G0
	aF = s8 - 16
	m.G0 = aF
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aF)+12)) = hI
	hK = int32(uint32(l2)>>31) & 1
	if hK != 0 {
		goto cK
	}
	fU = 32
cL:
	if aC != 31 {
		goto cM
	}
	mp = mo
cN:
	if hK != 0 {
		goto cO
	}
	e5 = 4294967295
cP:
	bw = mp & e5
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	de = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(de) >= m.MaxMem || !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+272)) >= 1<<48 {
		panic(oob{})
	}
	fV = *(*int32)(unsafe.Add(a, uint64(de)+268))
	hL = int32(uint32(fV)>>22) & 3
	if fR == 0 {
		goto cQ
	}
	hQ = 0
	if hJ&1 != 0 {
		fW = hQ
		bx = bw
		goto aK
	}
	hR = 1
	if base.I32_wrap_i64(int64(uint64(bw)>>(uint(base.I64_extend_i32_u((fU-hR)&63))%64)))&hR == 0 {
		fW = hQ
		bx = bw
		goto aK
	}
	fW = 1
	bx = e5 & (0 - bw)
aK:
	ms = 0
	if bx == ms {
		gN = ms
		goto aL
	}
	gM = base.I64_clz(bx)
	if gM == 0 {
		goto cR
	}
	mu = bx << (uint(gM-1) % 64)
cS:
	m.StepsLeft = d - 1
	ta = Fn17011(m, fW, base.I32_wrap_i64(gM)^63-eN, mu, hL, int32(uint32(fV&16777216)>>24), aF+12)
	a = m.M
	d = m.StepsLeft
	gN = ta
aL:
	df = de + base.I64_extend_i32_u(bO)<<4
	if guarded && uint64(df) >= m.MaxMem || !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(df)+296)) = mo
	*(*int64)(unsafe.Add(a, uint64(df)+288)) = gN
	dg = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(dg) >= m.MaxMem || !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+276)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int32)(unsafe.Add(a, uint64(dg)+272))
	pJ = *(*int32)(unsafe.Add(a, uint64(aF)+12))
	*(*int32)(unsafe.Add(a, uint64(dg)+272)) = pI | pJ
	m.G0 = aF + 16
	goto aF
cK:
	fU = -64
	goto cL
cM:
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	e4 = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(e4+base.I64_extend_i32_u(aC)<<3) >= m.MaxMem || !guarded && uint64(e4+base.I64_extend_i32_u(aC)<<3)|(m.MemSize.Load()-uint64(e4+base.I64_extend_i32_u(aC)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	s9 = *(*int64)(unsafe.Add(a, uint64(e4+base.I64_extend_i32_u(aC)<<3)))
	mp = s9
	goto cN
cO:
	e5 = -1
	goto cP
cQ:
	hM = 0
	if hJ&1 == hM {
		goto cT
	}
cU:
	cc = bw
	hO = 0
cV:
	if cc != 0 {
		goto cW
	}
	hP = hM
cX:
	gN = base.I64_extend_i32_u(hP)
	goto aL
cY:
	cc = e5 & (0 - bw)
	hO = 1
	goto cV
cT:
	hN = 1
	if base.I32_wrap_i64(int64(uint64(bw)>>(uint(base.I64_extend_i32_u((fU-hN)&63))%64)))&hN != 0 {
		goto cY
	}
	goto cU
cW:
	gL = base.I64_clz(cc)
	if gL == 0 {
		goto cZ
	}
	mr = cc << (uint(gL-1) % 64)
c0:
	m.StepsLeft = d - 1
	pH = Fn17004(m, hO, base.I32_wrap_i64(gL)^63-eN, mr, hL, int32(uint32(fV&16777216)>>24), aF+12)
	a = m.M
	d = m.StepsLeft
	hP = pH
	goto cX
cZ:
	mq = 1
	mr = cc&mq | int64(uint64(cc)>>(uint(mq)%64))
	goto c0
cR:
	mt = 1
	mu = bx&mt | int64(uint64(bx)>>(uint(mt)%64))
	goto cS
cn:
	cH = -64
	goto co
cp:
	pL = *(*int32)(unsafe.Add(a, uint64(G)))
	*(*int32)(unsafe.Add(a, uint64(G))) = pL | 1
	ce = 0
	goto r
cq:
	ce = e6
	goto r
cr:
	cd = gO
	goto cs
ct:
	mw = cd
	goto cu
cv:
	e7 = mw
	goto cw
cx:
	pM = *(*int32)(unsafe.Add(a, uint64(G)))
	*(*int32)(unsafe.Add(a, uint64(G))) = pM | 1
	ce = e7
	goto r
cy:
	hY = 63
	hZ = base.I32_wrap_i64(base.I64_clz(gP)) + hY
	e8 = gP << (uint(base.I64_extend_i32_u(hZ)) % 64)
	h0 = -1012 - hZ&hY
	goto cz
cA:
	pN = *(*int32)(unsafe.Add(a, uint64(G)))
	*(*int32)(unsafe.Add(a, uint64(G))) = pN | 1
	ce = e7
	goto r
cB:
	if !(bP < -1) {
		my = base.I64_extend_i32_u(62 - bP)
		mz = -1
		dh = int64(1) << (uint(base.I64_extend_i32_u(61-bP)) % 64)
		e9 = int64(uint64(e8) >> (uint(my) % 64))
		a1 = e8 & (mz<<(uint(my)%64) ^ mz)
		goto aH
	}
	dh = 2
	e9 = 0
	a1 = 1
	goto aH
cF:
	bQ = base.I32_wrap_i64(e9) & base.B2i32(a1 == dh)
	goto q
cE:
	bQ = base.B2i32(uint64(dh) <= uint64(a1))
	goto q
cD:
	mB = 0
	bQ = base.B2i32(a1 != mB) & base.B2i32(H < mB)
	goto q
cC:
	mA = 0
	bQ = base.B2i32(a1 != mA) & base.B2i32(mA <= H)
	goto q
cG:
	pP = *(*int32)(unsafe.Add(a, uint64(G)))
	*(*int32)(unsafe.Add(a, uint64(G))) = pP | 16
	goto cH
aJ:
	pO = *(*int32)(unsafe.Add(a, uint64(G)))
	*(*int32)(unsafe.Add(a, uint64(G))) = pO | 1
	ce = e7
	goto r
cI:
	mD = mC - fa
	goto cJ
j:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+11)) >= 1<<48 {
		panic(oob{})
	}
	sU = int32(*(*uint8)(unsafe.Add(a, uint64(b)+10)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(sU)
	sV = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(sV)
	goto g
d:
	if !guarded && m.MemSize.Load() < uint64(_consts[89]) {
		panic(oob{})
	}
	sT = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+10)) = uint8(sT)
	goto j
aM:
	eJ = c + base.I64_extend_i32_u(f)<<4
	if guarded && uint64(eJ) >= m.MaxMem || !guarded && uint64(eJ)|(m.MemSize.Load()-uint64(eJ+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eJ)+296)) = 0
	*(*int64)(unsafe.Add(a, uint64(eJ)+288)) = base.I64_extend_i32_u(mg)
	goto d
aN:
	eI = c + base.I64_extend_i32_u(f)<<4
	if guarded && uint64(eI) >= m.MaxMem || !guarded && uint64(eI)|(m.MemSize.Load()-uint64(eI+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eI)+296)) = 0
	*(*int64)(unsafe.Add(a, uint64(eI)+288)) = o6
	goto d
aO:
	if !guarded && uint64(fb)|(m.MemSize.Load()-uint64(fb+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fb)+8)) = o5
	*(*int64)(unsafe.Add(a, uint64(fb))) = te
	goto d
aP:
	if cK != 0 {
		goto c1
	}
	mf = 0
c2:
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+264)) = mf
	eH = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(eH) >= m.MaxMem || !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+276)) >= 1<<48 {
		panic(oob{})
	}
	sS = *(*int32)(unsafe.Add(a, uint64(eH)+272))
	*(*int32)(unsafe.Add(a, uint64(eH)+272)) = sS | eQ
	goto d
c3:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	eG = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eG)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(eG)+8)) = 3
	sR = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+10)) = uint8(sR)
	goto j
ab:
	if !guarded && m.MemSize.Load() < uint64(_consts[89]) {
		panic(oob{})
	}
	sQ = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+10)) = uint8(sQ)
	goto j
aQ:
	if f != 31 {
		goto c4
	}
	cE = c
c5:
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+276)) >= 1<<48 {
		panic(oob{})
	}
	sO = *(*int32)(unsafe.Add(a, uint64(cE)+272))
	sP = *(*int32)(unsafe.Add(a, uint64(b)+44))
	*(*int32)(unsafe.Add(a, uint64(cE)+272)) = sO | sP
	goto ab
c6:
	b7 = base.I32_wrap_i64(bA)
	l9 = 0
	ma = base.B2i32(ai == 1)
	W = b + 44
	oX = 0
	if ic&16777216 == l9 {
		E = b7
		goto ac
	}
	if b7&2139095040 != 0 {
		E = b7
		goto ac
	}
	if b7&8388607 == 0 {
		E = b7
		goto ac
	}
	sI = *(*int32)(unsafe.Add(a, uint64(W)))
	*(*int32)(unsafe.Add(a, uint64(W))) = sI | 128
	E = b7 & -2147483648
ac:
	gI = E & 2147483647
	if 2139095040 < uint32(gI) {
		goto c7
	}
	if gI != 0 {
		goto c8
	}
	o0 = oX
c9:
	eF = o0
K:
	o4 = eF
	goto aQ
aR:
	if f != 31 {
		goto da
	}
	cC = c
db:
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+276)) >= 1<<48 {
		panic(oob{})
	}
	sG = *(*int32)(unsafe.Add(a, uint64(cC)+272))
	sH = *(*int32)(unsafe.Add(a, uint64(b)+44))
	*(*int32)(unsafe.Add(a, uint64(cC)+272)) = sG | sH
	goto ab
dc:
	b5 = base.I32_wrap_i64(bD)
	l3 = 0
	l4 = base.B2i32(ai == 5)
	V = b + 44
	oP = 0
	if iu&16777216 == l3 {
		D = b5
		goto ad
	}
	if b5&2139095040 != 0 {
		D = b5
		goto ad
	}
	if b5&8388607 == 0 {
		D = b5
		goto ad
	}
	sA = *(*int32)(unsafe.Add(a, uint64(V)))
	*(*int32)(unsafe.Add(a, uint64(V))) = sA | 128
	D = b5 & -2147483648
ad:
	gG = D & 2147483647
	if 2139095040 < uint32(gG) {
		goto dd
	}
	if gG != 0 {
		goto de
	}
	oS = oP
df:
	eD = oS
L:
	oW = eD
	goto aR
b4:
	h1 = 31
	f = l2 & h1
	e = int32(uint32(l2)>>5) & h1
	ai = int32(uint32(l2)>>16) & 7
	h2 = 3
	cI = int32(uint32(l2)>>19) & h2
	cJ = int32(uint32(l2)>>22) & h2
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l1)))
	h3 = 393216
	if l2&h3 == h3 {
		goto dg
	}
	if 1 < uint32(cJ) {
		goto c3
	}
	ia = int32(1) << (uint(ai) % 32)
	if ia&3 == 0 {
		goto dh
	}
	ib = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = ib
	if l2 < ib {
		goto di
	}
	cL = 32
dj:
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<4+296)) >= 1<<48 {
		panic(oob{})
	}
	bA = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<4)+288))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+272)) >= 1<<48 {
		panic(oob{})
	}
	ic = *(*int32)(unsafe.Add(a, uint64(c)+268))
	if cJ == 0 {
		goto c6
	}
	id = 0
	ie = base.B2i32(ai == 1)
	I = b + 44
	if ic&16777216 == id {
		J = bA
		goto ae
	}
	if bA&9218868437227405312 != 0 {
		J = bA
		goto ae
	}
	if bA&4503599627370495 == 0 {
		J = bA
		goto ae
	}
	pX = *(*int32)(unsafe.Add(a, uint64(I)))
	*(*int32)(unsafe.Add(a, uint64(I))) = pX | 128
	J = bA & int64(-9223372036854775807-1)
ae:
	ff = J & 9223372036854775807
	if 9218868437227405312 < uint64(ff) {
		goto dk
	}
	if ff == 0 {
		goto dl
	}
	gS = -1
	ig = 25
	if cL<<(uint(ig)%32)>>(uint(ig)%32) < 0 {
		goto dm
	}
	cg = gS<<(uint(base.I64_extend_i32_u(cL))%64) ^ gS
dn:
	mH = 0
	if mH <= J {
		goto do
	}
	mI = mH
dp:
	mJ = int64(uint64(J)>>63) + int64(uint64(cg)>>1)
	if ie&1 != 0 {
		goto dq
	}
	fg = mJ
dr:
	if ff == 9218868437227405312 {
		goto ds
	}
	gT = J & 4503599627370495
	ih = base.I32_wrap_i64(int64(uint64(J)>>52)) & 2047
	if ih == 0 {
		goto dt
	}
	fh = gT<<10 | 4611686018427387904
	fX = ih - 1023
du:
	cM = fX + id
	if 64 <= cM {
		goto dv
	}
	if cM <= 61 {
		goto dw
	}
	do = 2
	fi = fh << (uint(base.I64_extend_i32_u((fX+2)&63)) % 64)
	a2 = 0
aS:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(cI)&7) - 1 {
	case 0:
		goto dx
	case 1:
		goto dy
	case 2, 4:
		bR = 0
		goto s
	case 3:
		goto dz
	default:
	}
	if uint64(a2) <= uint64(do) {
		goto dA
	}
	bR = 1
s:
	fj = fi + base.I64_extend_i32_u(bR)
	if ie&1 == 0 {
		gU = mJ
		goto aT
	}
	if 0 <= J {
		gU = cg
		goto aT
	}
	if fj != 0 {
		goto aU
	}
	gU = cg
aT:
	if uint64(gU) < uint64(fj) {
		goto aU
	}
	if a2 != 0 {
		goto dB
	}
dC:
	mO = 0
	if J < mO {
		goto dD
	}
	mP = fj
dE:
	ch = mP & cg
t:
	o4 = ch
	goto aQ
dF:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	du = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(du) >= m.MaxMem || !guarded && uint64(du)|(m.MemSize.Load()-uint64(du+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(du)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(du)+8)) = 3
	qd = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+10)) = uint8(qd)
	goto j
dg:
	switch int32(uint32(l2)>>27)&16 | cJ<<2 | cI {
	case 0:
		goto dG
	default:
		goto dF
	case 7:
	case 20:
		goto dH
	case 25:
		goto dI
	}
	if ai == 6 {
		goto dJ
	}
dK:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dk = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dk)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dk)+8)) = 3
	pT = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+10)) = uint8(pT)
	goto j
dI:
	if ai != 6 {
		goto dL
	}
	if f == 31 {
		goto d
	}
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<4+304)) >= 1<<48 {
		panic(oob{})
	}
	tf = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<4)+296))
	if guarded && uint64(c+base.I64_extend_i32_u(f)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(f)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(f)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(f)<<3))) = tf
	goto d
dH:
	if ai != 6 {
		goto dM
	}
	if f == 31 {
		goto d
	}
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<4+296)) >= 1<<48 {
		panic(oob{})
	}
	tc = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<4)+288))
	if guarded && uint64(c+base.I64_extend_i32_u(f)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(f)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(f)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(f)<<3))) = tc
	goto d
dG:
	if ai != 6 {
		goto dN
	}
	if f == 31 {
		goto d
	}
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<4+292)) >= 1<<48 {
		panic(oob{})
	}
	tb = int64(*(*uint32)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<4)+288)))
	if guarded && uint64(c+base.I64_extend_i32_u(f)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(f)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(f)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(f)<<3))) = tb
	goto d
dO:
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<3+4)) >= 1<<48 {
		panic(oob{})
	}
	pR = *(*int32)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<3)))
	mg = pR
	goto aM
dN:
	if e != 31 {
		goto dO
	}
	mg = 0
	goto aM
dP:
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	td = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<3)))
	o6 = td
	goto aN
dM:
	if e != 31 {
		goto dP
	}
	o6 = 0
	goto aN
dQ:
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	tg = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<3)))
	o5 = tg
	goto aO
dL:
	dj = c + base.I64_extend_i32_u(f)<<4
	fb = dj + 288
	if guarded && uint64(dj) >= m.MaxMem || !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+296)) >= 1<<48 {
		panic(oob{})
	}
	te = *(*int64)(unsafe.Add(a, uint64(dj)+288))
	if e != 31 {
		goto dQ
	}
	o5 = 0
	goto aO
dR:
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<4+296)) >= 1<<48 {
		panic(oob{})
	}
	dl = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<4)+288))
	bz = dl & 9223372036854775807
	if bz == 0 {
		goto dS
	}
	if uint64(bz) <= 4607182418800017407 {
		goto dT
	}
	if 4985484787499139071 < uint64(bz) {
		goto dU
	}
	mE = int64(uint64(bz) >> 52)
	fd = dl&4503599627370495 | 4503599627370496
	if uint64(bz) <= 4841369599423283199 {
		goto dV
	}
	eO = 0
	eP = 1
	dm = fd << (uint(mE+13) % 64)
af:
	mF = 0
	if mF <= dl {
		goto dW
	}
	mG = mF - dm
dX:
	cK = eO
	eQ = eP
	fe = mG & 4294967295
ag:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+45)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+44)) = uint8(cK)
	if f == 31 {
		goto aP
	}
	if guarded && uint64(c+base.I64_extend_i32_u(f)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(f)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(f)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(f)<<3))) = fe
	goto aP
dJ:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(fc) >= m.MaxMem || !guarded && uint64(fc)|(m.MemSize.Load()-uint64(fc+int64(_consts[91]))) >= 1<<48 {
		panic(oob{})
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint64(fc)+uint64(_consts[92]))))
	if pS&1 != 0 {
		goto dR
	}
	goto dK
dS:
	cK = base.B2i32(0 <= dl)
	eQ = 0
	fe = e3
	goto ag
dT:
	h4 = 16
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+272)) >= 1<<48 {
		panic(oob{})
	}
	pU = *(*int32)(unsafe.Add(a, uint64(c)+268))
	if int32(uint32(pU&16777216)>>24) != 0 {
		goto dY
	}
	h5 = h4
dZ:
	if 4503599627370496 <= uint64(bz) {
		goto d0
	}
	h6 = h5
d1:
	cK = 0
	eQ = h6
	fe = e3
	goto ag
dY:
	h5 = 128
	goto dZ
d0:
	h6 = h4
	goto d1
dU:
	cK = 0
	eQ = 1
	fe = e3
	goto ag
dV:
	gR = 51 - mE
	cf = int64(uint64(fd) >> (uint(gR) % 64))
	h7 = 0
	h8 = 1
	if 4751297606875873279 < uint64(bz) {
		eO = h7
		eP = h8
		dm = cf
		goto af
	}
	if uint64(int64(uint64(dl)>>63)+2147483647) < uint64(cf) {
		eO = h7
		eP = h8
		dm = cf
		goto af
	}
	pV = base.B2i32(cf<<(uint(gR)%64) == fd)
	if cf<<(uint(gR)%64) == fd {
		goto d2
	}
	h9 = 16
d3:
	eO = pV
	eP = h9
	dm = cf
	goto af
d2:
	h9 = 0
	goto d3
dW:
	mG = dm
	goto dX
d4:
	if cI != 0 {
		goto d5
	}
	it = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = it
	if l2 < it {
		goto d6
	}
	cN = 32
d7:
	if guarded && uint64(c+base.I64_extend_i32_u(e)<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(e)<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(e)<<4+296)) >= 1<<48 {
		panic(oob{})
	}
	bD = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(e)<<4)+288))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+272)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int32)(unsafe.Add(a, uint64(c)+268))
	if cJ == 0 {
		goto dc
	}
	iv = 0
	iw = base.B2i32(ai == 5)
	K = b + 44
	if iu&16777216 == iv {
		L = bD
		goto ah
	}
	if bD&9218868437227405312 != 0 {
		L = bD
		goto ah
	}
	if bD&4503599627370495 == 0 {
		L = bD
		goto ah
	}
	p7 = *(*int32)(unsafe.Add(a, uint64(K)))
	*(*int32)(unsafe.Add(a, uint64(K))) = p7 | 128
	L = bD & int64(-9223372036854775807-1)
ah:
	fm = L & 9223372036854775807
	if 9218868437227405312 < uint64(fm) {
		goto d8
	}
	if fm == 0 {
		goto d9
	}
	gY = -1
	ix = 25
	if cN<<(uint(ix)%32)>>(uint(ix)%32) < 0 {
		goto ea
	}
	cj = gY<<(uint(base.I64_extend_i32_u(cN))%64) ^ gY
eb:
	mX = 0
	if mX <= L {
		goto ec
	}
	mY = mX
ed:
	mZ = int64(uint64(L)>>63) + int64(uint64(cj)>>1)
	if iw&1 != 0 {
		goto ee
	}
	fn = mZ
ef:
	if fm == 9218868437227405312 {
		goto eg
	}
	gZ = L & 4503599627370495
	iy = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if iy == 0 {
		goto eh
	}
	fo = gZ<<10 | 4611686018427387904
	f2 = iy - 1023
ei:
	cO = f2 + iv
	if 64 <= cO {
		goto ej
	}
	if cO <= 61 {
		goto ek
	}
	dt = 2
	fp = fo << (uint(base.I64_extend_i32_u((f2+2)&63)) % 64)
	a3 = 0
aV:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(4))&7) - 1 {
	case 0:
		goto el
	case 1:
		goto em
	case 2, 4:
		bS = 0
		goto u
	case 3:
		goto en
	default:
	}
	if uint64(a3) <= uint64(dt) {
		goto eo
	}
	bS = 1
u:
	fq = fp + base.I64_extend_i32_u(bS)
	if iw&1 == 0 {
		g0 = mZ
		goto aW
	}
	if 0 <= L {
		g0 = cj
		goto aW
	}
	if fq != 0 {
		goto aX
	}
	g0 = cj
aW:
	if uint64(g0) < uint64(fq) {
		goto aX
	}
	if a3 != 0 {
		goto ep
	}
eq:
	m4 = 0
	if L < m4 {
		goto er
	}
	m5 = fq
es:
	ck = m5 & cj
v:
	oW = ck
	goto aR
et:
	fY = 0
	ik = base.B2i32(ai == 3)
	mQ = 0
	th = m.G0
	aG = th - 16
	m.G0 = aG
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aG)+12)) = fY
	il = int32(uint32(l2)>>31) & 1
	if il != 0 {
		goto eu
	}
	fZ = 32
ev:
	if e != 31 {
		goto ew
	}
	mR = mQ
ex:
	if il != 0 {
		goto ey
	}
	fl = 4294967295
ez:
	bB = mR & fl
	dp = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(dp) >= m.MaxMem || !guarded && uint64(dp)|(m.MemSize.Load()-uint64(dp+272)) >= 1<<48 {
		panic(oob{})
	}
	f0 = *(*int32)(unsafe.Add(a, uint64(dp)+268))
	im = int32(uint32(f0)>>22) & 3
	if cJ == 0 {
		goto eA
	}
	ir = 0
	if ik&1 != 0 {
		f1 = ir
		bC = bB
		goto aY
	}
	is = 1
	if base.I32_wrap_i64(int64(uint64(bB)>>(uint(base.I64_extend_i32_u((fZ-is)&63))%64)))&is == 0 {
		f1 = ir
		bC = bB
		goto aY
	}
	f1 = 1
	bC = fl & (0 - bB)
aY:
	mU = 0
	if bC == mU {
		gX = mU
		goto aZ
	}
	gW = base.I64_clz(bC)
	if gW == 0 {
		goto eB
	}
	mW = bC << (uint(gW-1) % 64)
eC:
	m.StepsLeft = d - 1
	tj = Fn17011(m, f1, base.I32_wrap_i64(gW)^63-fY, mW, im, int32(uint32(f0&16777216)>>24), aG+12)
	a = m.M
	d = m.StepsLeft
	gX = tj
aZ:
	dq = dp + base.I64_extend_i32_u(f)<<4
	if guarded && uint64(dq) >= m.MaxMem || !guarded && uint64(dq)|(m.MemSize.Load()-uint64(dq+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dq)+296)) = mQ
	*(*int64)(unsafe.Add(a, uint64(dq)+288)) = gX
	dr = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(dr) >= m.MaxMem || !guarded && uint64(dr)|(m.MemSize.Load()-uint64(dr+276)) >= 1<<48 {
		panic(oob{})
	}
	p4 = *(*int32)(unsafe.Add(a, uint64(dr)+272))
	p5 = *(*int32)(unsafe.Add(a, uint64(aG)+12))
	*(*int32)(unsafe.Add(a, uint64(dr)+272)) = p4 | p5
	m.G0 = aG + 16
	goto ab
dh:
	if ia&12 == 0 {
		goto d4
	}
	if cI == 0 {
		goto et
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dn = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dn) >= m.MaxMem || !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dn)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dn)+8)) = 3
	pW = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+10)) = uint8(pW)
	goto j
di:
	cL = -64
	goto dj
dk:
	pY = *(*int32)(unsafe.Add(a, uint64(I)))
	*(*int32)(unsafe.Add(a, uint64(I))) = pY | 1
	ch = 0
	goto t
dl:
	ch = ff
	goto t
dm:
	cg = gS
	goto dn
do:
	mI = cg
	goto dp
dq:
	fg = mI
	goto dr
ds:
	pZ = *(*int32)(unsafe.Add(a, uint64(I)))
	*(*int32)(unsafe.Add(a, uint64(I))) = pZ | 1
	ch = fg
	goto t
dt:
	ii = 63
	ij = base.I32_wrap_i64(base.I64_clz(gT)) + ii
	fh = gT << (uint(base.I64_extend_i32_u(ij)) % 64)
	fX = -1012 - ij&ii
	goto du
dv:
	p0 = *(*int32)(unsafe.Add(a, uint64(I)))
	*(*int32)(unsafe.Add(a, uint64(I))) = p0 | 1
	ch = fg
	goto t
dw:
	if !(cM < -1) {
		mK = base.I64_extend_i32_u(62 - cM)
		mL = -1
		do = int64(1) << (uint(base.I64_extend_i32_u(61-cM)) % 64)
		fi = int64(uint64(fh) >> (uint(mK) % 64))
		a2 = fh & (mL<<(uint(mK)%64) ^ mL)
		goto aS
	}
	do = 2
	fi = 0
	a2 = 1
	goto aS
dA:
	bR = base.I32_wrap_i64(fi) & base.B2i32(a2 == do)
	goto s
dz:
	bR = base.B2i32(uint64(do) <= uint64(a2))
	goto s
dy:
	mN = 0
	bR = base.B2i32(a2 != mN) & base.B2i32(J < mN)
	goto s
dx:
	mM = 0
	bR = base.B2i32(a2 != mM) & base.B2i32(mM <= J)
	goto s
dB:
	p2 = *(*int32)(unsafe.Add(a, uint64(I)))
	*(*int32)(unsafe.Add(a, uint64(I))) = p2 | 16
	goto dC
aU:
	p1 = *(*int32)(unsafe.Add(a, uint64(I)))
	*(*int32)(unsafe.Add(a, uint64(I))) = p1 | 1
	ch = fg
	goto t
dD:
	mP = mO - fj
	goto dE
eu:
	fZ = -64
	goto ev
ew:
	fk = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(fk+base.I64_extend_i32_u(e)<<3) >= m.MaxMem || !guarded && uint64(fk+base.I64_extend_i32_u(e)<<3)|(m.MemSize.Load()-uint64(fk+base.I64_extend_i32_u(e)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	ti = *(*int64)(unsafe.Add(a, uint64(fk+base.I64_extend_i32_u(e)<<3)))
	mR = ti
	goto ex
ey:
	fl = -1
	goto ez
eA:
	in = 0
	if ik&1 == in {
		goto eD
	}
eE:
	ci = bB
	ip = 0
eF:
	if ci != 0 {
		goto eG
	}
	iq = in
eH:
	gX = base.I64_extend_i32_u(iq)
	goto aZ
eI:
	ci = fl & (0 - bB)
	ip = 1
	goto eF
eD:
	io = 1
	if base.I32_wrap_i64(int64(uint64(bB)>>(uint(base.I64_extend_i32_u((fZ-io)&63))%64)))&io != 0 {
		goto eI
	}
	goto eE
eG:
	gV = base.I64_clz(ci)
	if gV == 0 {
		goto eJ
	}
	mT = ci << (uint(gV-1) % 64)
eK:
	m.StepsLeft = d - 1
	p3 = Fn17004(m, ip, base.I32_wrap_i64(gV)^63-fY, mT, im, int32(uint32(f0&16777216)>>24), aG+12)
	a = m.M
	d = m.StepsLeft
	iq = p3
	goto eH
eJ:
	mS = 1
	mT = ci&mS | int64(uint64(ci)>>(uint(mS)%64))
	goto eK
eB:
	mV = 1
	mW = bC&mV | int64(uint64(bC)>>(uint(mV)%64))
	goto eC
d5:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ds = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ds) >= m.MaxMem || !guarded && uint64(ds)|(m.MemSize.Load()-uint64(ds+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ds)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(ds)+8)) = 3
	p6 = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+11)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+10)) = uint8(p6)
	goto j
d6:
	cN = -64
	goto d7
d8:
	p8 = *(*int32)(unsafe.Add(a, uint64(K)))
	*(*int32)(unsafe.Add(a, uint64(K))) = p8 | 1
	ck = 0
	goto v
d9:
	ck = fm
	goto v
ea:
	cj = gY
	goto eb
ec:
	mY = cj
	goto ed
ee:
	fn = mY
	goto ef
eg:
	p9 = *(*int32)(unsafe.Add(a, uint64(K)))
	*(*int32)(unsafe.Add(a, uint64(K))) = p9 | 1
	ck = fn
	goto v
eh:
	iz = 63
	iA = base.I32_wrap_i64(base.I64_clz(gZ)) + iz
	fo = gZ << (uint(base.I64_extend_i32_u(iA)) % 64)
	f2 = -1012 - iA&iz
	goto ei
ej:
	qa = *(*int32)(unsafe.Add(a, uint64(K)))
	*(*int32)(unsafe.Add(a, uint64(K))) = qa | 1
	ck = fn
	goto v
ek:
	if !(cO < -1) {
		m0 = base.I64_extend_i32_u(62 - cO)
		m1 = -1
		dt = int64(1) << (uint(base.I64_extend_i32_u(61-cO)) % 64)
		fp = int64(uint64(fo) >> (uint(m0) % 64))
		a3 = fo & (m1<<(uint(m0)%64) ^ m1)
		goto aV
	}
	dt = 2
	fp = 0
	a3 = 1
	goto aV
eo:
	bS = base.I32_wrap_i64(fp) & base.B2i32(a3 == dt)
	goto u
en:
	bS = base.B2i32(uint64(dt) <= uint64(a3))
	goto u
em:
	m3 = 0
	bS = base.B2i32(a3 != m3) & base.B2i32(L < m3)
	goto u
el:
	m2 = 0
	bS = base.B2i32(a3 != m2) & base.B2i32(m2 <= L)
	goto u
ep:
	qc = *(*int32)(unsafe.Add(a, uint64(K)))
	*(*int32)(unsafe.Add(a, uint64(K))) = qc | 16
	goto eq
aX:
	qb = *(*int32)(unsafe.Add(a, uint64(K)))
	*(*int32)(unsafe.Add(a, uint64(K))) = qb | 1
	ck = fn
	goto v
er:
	m5 = m4 - fq
	goto es
b5:
	qe = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(qe)
	qf = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(qf)
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dv = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dv) >= m.MaxMem || !guarded && uint64(dv)|(m.MemSize.Load()-uint64(dv+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dv)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dv)+8)) = 3
	goto g
b6:
	eR = l2 & 2097152
	switch int32(uint32(l2)>>22) & 3 {
	case 0:
		goto eL
	case 1:
		goto eM
	default:
	}
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dE = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dE) >= m.MaxMem || !guarded && uint64(dE)|(m.MemSize.Load()-uint64(dE+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dE)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dE)+8)) = 3
	f3 = 2
	ar = b + 44
a0:
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ar)+2)) = uint8(f3)
	qp = 0
	*(*uint16)(unsafe.Add(a, uint64(ar))) = uint16(qp)
	if !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+4)) >= 1<<48 {
		panic(oob{})
	}
	qq = *(*int32)(unsafe.Add(a, uint64(ar)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = qq
	goto g
eM:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = 0
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	dA = *(*int64)(unsafe.Add(a, uint64(l1)))
	y = dA + 288
	if guarded && uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>10)&31)<<4) >= m.MaxMem || !guarded && uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>10)&31)<<4)|(m.MemSize.Load()-uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>10)&31)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	m7 = *(*int64)(unsafe.Add(a, uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>10)&31)<<4)))
	if eR != 0 {
		goto eN
	}
	m8 = m7
eO:
	if guarded && uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>5)&31)<<4) >= m.MaxMem || !guarded && uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>5)&31)<<4)|(m.MemSize.Load()-uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>5)&31)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	m9 = *(*int64)(unsafe.Add(a, uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>5)&31)<<4)))
	if int32(uint32(l2&32768)>>15)^base.B2i32(eR != 0) != 0 {
		goto eP
	}
	na = m9
eQ:
	cR = 31
	dB = 4
	if guarded && uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>16)&cR)<<(uint(dB)%64)) >= m.MaxMem || !guarded && uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>16)&cR)<<(uint(dB)%64))|(m.MemSize.Load()-uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>16)&cR)<<(uint(dB)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	tk = *(*int64)(unsafe.Add(a, uint64(y+base.I64_extend_i32_u(int32(uint32(l2)>>16)&cR)<<(uint(dB)%64))))
	if guarded && uint64(dA) >= m.MaxMem || !guarded && uint64(dA)|(m.MemSize.Load()-uint64(dA+272)) >= 1<<48 {
		panic(oob{})
	}
	qm = *(*int32)(unsafe.Add(a, uint64(dA)+268))
	nb = b + 44
	m.StepsLeft = d - 1
	tl = Fn17033(m, m8, na, tk, qm, nb)
	a = m.M
	d = m.StepsLeft
	dC = y + base.I64_extend_i32_u(l2&cR)<<(uint(dB)%64)
	if guarded && uint64(dC) >= m.MaxMem || !guarded && uint64(dC)|(m.MemSize.Load()-uint64(dC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dC)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(dC))) = tl
	dD = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(dD) >= m.MaxMem || !guarded && uint64(dD)|(m.MemSize.Load()-uint64(dD+276)) >= 1<<48 {
		panic(oob{})
	}
	qn = *(*int32)(unsafe.Add(a, uint64(dD)+272))
	qo = *(*int32)(unsafe.Add(a, uint64(b)+44))
	*(*int32)(unsafe.Add(a, uint64(dD)+272)) = qn | qo
	f3 = eM
	ar = nb
	goto a0
eL:
	iB = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = iB
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int64)(unsafe.Add(a, uint64(l1)))
	x = dw + 288
	cP = 10
	aN = 31
	a4 = 4
	if guarded && uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(cP)%32))&aN)<<(uint(a4)%64)) >= m.MaxMem || !guarded && uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(cP)%32))&aN)<<(uint(a4)%64))|(m.MemSize.Load()-uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(cP)%32))&aN)<<(uint(a4)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	qg = *(*int32)(unsafe.Add(a, uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(cP)%32))&aN)<<(uint(a4)%64))))
	if guarded && uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aN)<<(uint(a4)%64)) >= m.MaxMem || !guarded && uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aN)<<(uint(a4)%64))|(m.MemSize.Load()-uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aN)<<(uint(a4)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	iC = *(*int32)(unsafe.Add(a, uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aN)<<(uint(a4)%64))))
	if int32(uint32(l2&32768)>>15)^base.B2i32(eR != iB) != 0 {
		goto eR
	}
	iD = iC
eS:
	cQ = 31
	dx = 4
	if guarded && uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>16)&cQ)<<(uint(dx)%64)) >= m.MaxMem || !guarded && uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>16)&cQ)<<(uint(dx)%64))|(m.MemSize.Load()-uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>16)&cQ)<<(uint(dx)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	qh = *(*int32)(unsafe.Add(a, uint64(x+base.I64_extend_i32_u(int32(uint32(l2)>>16)&cQ)<<(uint(dx)%64))))
	if guarded && uint64(dw) >= m.MaxMem || !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+272)) >= 1<<48 {
		panic(oob{})
	}
	qi = *(*int32)(unsafe.Add(a, uint64(dw)+268))
	m6 = b + 44
	m.StepsLeft = d - 1
	qj = Fn17020(m, qg^eR<<(uint(cP)%32), iD, qh, qi, m6)
	a = m.M
	d = m.StepsLeft
	dy = x + base.I64_extend_i32_u(l2&cQ)<<(uint(dx)%64)
	if guarded && uint64(dy) >= m.MaxMem || !guarded && uint64(dy)|(m.MemSize.Load()-uint64(dy+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dy)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(dy))) = base.I64_extend_i32_u(qj)
	dz = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(dz) >= m.MaxMem || !guarded && uint64(dz)|(m.MemSize.Load()-uint64(dz+276)) >= 1<<48 {
		panic(oob{})
	}
	qk = *(*int32)(unsafe.Add(a, uint64(dz)+272))
	ql = *(*int32)(unsafe.Add(a, uint64(b)+44))
	*(*int32)(unsafe.Add(a, uint64(dz)+272)) = qk | ql
	f3 = eM
	ar = m6
	goto a0
eR:
	iD = iC ^ -2147483648
	goto eS
eN:
	m8 = m7 ^ int64(-9223372036854775807-1)
	goto eO
eP:
	na = m9 ^ int64(-9223372036854775807-1)
	goto eQ
ai:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(gE)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(gF)
	sz = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(sz)
	goto g
a1:
	eA = dH + base.I64_extend_i32_u(f4)<<4
	if guarded && uint64(eA) >= m.MaxMem || !guarded && uint64(eA)|(m.MemSize.Load()-uint64(eA+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eA)+8)) = oO
	*(*int64)(unsafe.Add(a, uint64(eA))) = oN
	eB = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(eB) >= m.MaxMem || !guarded && uint64(eB)|(m.MemSize.Load()-uint64(eB+276)) >= 1<<48 {
		panic(oob{})
	}
	sw = *(*int32)(unsafe.Add(a, uint64(eB)+272))
	sx = *(*int32)(unsafe.Add(a, uint64(b)+44))
	*(*int32)(unsafe.Add(a, uint64(eB)+272)) = sw | sx
	if !guarded && m.MemSize.Load() < uint64(_consts[89]) {
		panic(oob{})
	}
	sy = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	gE = lZ
	gF = sy
	goto ai
f:
	lZ = aE
	oN = aM
	oO = 0
	goto a1
M:
	e0 = h & 67108864
	if ah < 0 {
		goto eT
	}
	c7 = 0
eU:
	hw = ah & 9223372036854775807
	if 9218868437227405312 < uint64(hw) {
		goto eV
	}
	if hw == 0 {
		bu = h
		bv = c7
		goto n
	}
	if hw == 9218868437227405312 {
		goto eW
	}
	hx = ah & 4503599627370495
	a0 = base.B2i32(ah < 0)
	*(*uint8)(unsafe.Add(a, uint64(b)+40)) = uint8(a0)
	lU = base.I32_wrap_i64(int64(uint64(ah)>>52)) & 2047
	if lU == 0 {
		goto eX
	}
	bM = hx<<10 | 4611686018427387904
	bt = lU - 1023
eY:
	lX = 0
	be = b + 44
	if a0&1 != 0 {
		goto eZ
	}
	c8 = lX
e0:
	if -14 <= bt {
		goto e1
	}
	if uint32(bt) <= 4294967218 {
		goto e2
	}
	fD = base.I64_extend_i32_u(base.B2i32(bM<<(uint(base.I64_extend_i32_u((bt+14)&63))%64) != 0)) | int64(uint64(bM)>>(uint(base.I64_extend_i32_u(-14-bt))%64))
e3:
	fE = fD & 4503599627370495
	if fE == 0 {
		goto e4
	}
	sr = *(*int32)(unsafe.Add(a, uint64(be)))
	*(*int32)(unsafe.Add(a, uint64(be))) = sr | 24
e4:
	ey = int64(uint64(fD) >> 52)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(aO)&3) - 1 {
	case 0:
		goto e5
	case 1:
		goto e6
	case 2:
		ez = ey
		goto N
	default:
	}
	if 2251799813685248 < uint64(fE) {
		goto O
	}
	if fD&9007199254740991 == 6755399441055744 {
		goto O
	}
	ez = ey
N:
	e2 = c8 | base.I32_wrap_i64(ez)
aj:
	bu = bt
	bv = e2
n:
	aE = bu
	aM = base.I64_extend_i32_u(bv) & 65535
	goto f
a2:
	if h&33554432 != 0 {
		aE = h
		aM = 9221120237041090560
		goto f
	}
	if 0 <= bW {
		goto e7
	}
	oL = -2251799813685248
e8:
	aE = h
	aM = p<<42&2247401767174144 | oL
	goto f
ak:
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cz))) = uint8(eZ)
	sp = 0
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cA))) = uint16(sp)
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+1)) >= 1<<48 {
		panic(oob{})
	}
	sq = int32(*(*uint8)(unsafe.Add(a, uint64(cy))))
	gE = sq
	gF = eZ
	goto ai
e9:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = 0
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	ep = *(*int64)(unsafe.Add(a, uint64(l1)))
	eq = ep + 288
	if guarded && uint64(eq+base.I64_extend_i32_u(A)<<4) >= m.MaxMem || !guarded && uint64(eq+base.I64_extend_i32_u(A)<<4)|(m.MemSize.Load()-uint64(eq+base.I64_extend_i32_u(A)<<4+4)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int32)(unsafe.Add(a, uint64(eq+base.I64_extend_i32_u(A)<<4)))
	if guarded && uint64(ep) >= m.MaxMem || !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+272)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int32)(unsafe.Add(a, uint64(ep)+268))
	switch kM {
	case 0:
		ae = q
		goto a
	case 1:
		goto fa
	case 2:
		goto fb
	case 3:
		goto fc
	default:
	case 8:
		goto fd
	case 9:
		goto fe
	case 10:
		goto ff
	case 11:
		goto fg
	case 12:
		goto fh
	case 14:
		goto fi
	case 15:
		goto fj
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ew = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ew) >= m.MaxMem || !guarded && uint64(ew)|(m.MemSize.Load()-uint64(ew+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ew)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(ew)+8)) = 3
	lR = 2
fk:
	eZ = lR
	cy = b + 39
	cz = b + 40
	cA = b + 44
	goto ak
fl:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = 0
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	eh = *(*int64)(unsafe.Add(a, uint64(l1)))
	ei = eh + 288
	if guarded && uint64(ei+base.I64_extend_i32_u(A)<<4) >= m.MaxMem || !guarded && uint64(ei+base.I64_extend_i32_u(A)<<4)|(m.MemSize.Load()-uint64(ei+base.I64_extend_i32_u(A)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	r = *(*int64)(unsafe.Add(a, uint64(ei+base.I64_extend_i32_u(A)<<4)))
	if guarded && uint64(eh) >= m.MaxMem || !guarded && uint64(eh)|(m.MemSize.Load()-uint64(eh+272)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int32)(unsafe.Add(a, uint64(eh)+268))
	switch kM {
	case 0:
		ag = r
		goto b
	case 1:
		goto fm
	case 2:
		goto fn
	case 3:
		goto fo
	default:
	case 8:
		goto fp
	case 9:
		goto fq
	case 10:
		goto fr
	case 11:
		goto fs
	case 12:
		goto ft
	case 14:
		goto fu
	case 15:
		goto fv
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	eo = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(eo) >= m.MaxMem || !guarded && uint64(eo)|(m.MemSize.Load()-uint64(eo+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eo)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(eo)+8)) = 3
	lr = 2
fw:
	eZ = lr
	cy = b + 39
	cz = b + 40
	cA = b + 44
	goto ak
al:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+15)) >= 1<<48 {
		panic(oob{})
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+14)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(r6)
	r7 = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(r7)
	goto g
c:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+268)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u)+264)) = ad
	eg = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(eg) >= m.MaxMem || !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+276)) >= 1<<48 {
		panic(oob{})
	}
	r4 = *(*int32)(unsafe.Add(a, uint64(eg)+272))
	*(*int32)(unsafe.Add(a, uint64(eg)+272)) = r4 | ac
	if !guarded && m.MemSize.Load() < uint64(_consts[89]) {
		panic(oob{})
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, _consts[90])))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+15)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+14)) = uint8(r5)
	goto al
a3:
	ac = k5
	ad = 1610612736
	goto c
a4:
	if guarded && uint64(a6+base.I64_extend_i32_u(aR)<<4) >= m.MaxMem || !guarded && uint64(a6+base.I64_extend_i32_u(aR)<<4)|(m.MemSize.Load()-uint64(a6+base.I64_extend_i32_u(aR)<<4+4)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int32)(unsafe.Add(a, uint64(a6+base.I64_extend_i32_u(aR)<<4)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+272)) >= 1<<48 {
		panic(oob{})
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint64(u)+271)))
	if r3&1 != 0 {
		goto fx
	}
	bs = jp
	eX = c3
	eY = b4
fy:
	k1 = 2147483647
	k2 = eY & k1
	k3 = eX & k1
	if base.B2i32(uint32(k2) < 2139095041)&base.B2i32(uint32(k3) <= 2139095040) == 0 {
		goto fz
	}
	pp = base.F32_reinterpret_i32(eX)
	pq = base.F32_reinterpret_i32(eY)
	if base.F32_gt(pp, pq) != 0 {
		goto fA
	}
	if base.F32_lt(pp, pq) == 0 {
		k5 = bs
		goto a3
	}
	ac = bs
	ad = -2147483648
	goto c
a5:
	if guarded && uint64(a7+base.I64_extend_i32_u(aR)<<4) >= m.MaxMem || !guarded && uint64(a7+base.I64_extend_i32_u(aR)<<4)|(m.MemSize.Load()-uint64(a7+base.I64_extend_i32_u(aR)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(a7+base.I64_extend_i32_u(aR)<<4)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+272)) >= 1<<48 {
		panic(oob{})
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint64(u)+271)))
	if r2&1 != 0 {
		goto fB
	}
	br = 0
	fy = cv
	fz = ef
fC:
	on = 9223372036854775807
	oo = fy & on
	op = fz & on
	if base.B2i32(uint64(oo) < 9218868437227405313)&base.B2i32(uint64(op) <= 9218868437227405312) == 0 {
		goto fD
	}
	pB = base.F64_reinterpret_i64(fz)
	pC = base.F64_reinterpret_i64(fy)
	if base.F64_gt(pB, pC) != 0 {
		goto fE
	}
	if base.F64_lt(pB, pC) == 0 {
		k5 = br
		goto a3
	}
	ac = br
	ad = -2147483648
	goto c
fF:
	kM = iF & 63
	switch eS {
	case 0:
		goto e9
	case 1:
		goto fl
	default:
	}
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	ee = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ee) >= m.MaxMem || !guarded && uint64(ee)|(m.MemSize.Load()-uint64(ee+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ee)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(ee)+8)) = 3
	eZ = 2
	cy = b + 39
	cz = b + 40
	cA = b + 44
	goto ak
b7:
	iE = 31
	f4 = l2 & iE
	A = int32(uint32(l2)>>5) & iE
	iF = int32(uint32(l2) >> 15)
	eS = int32(uint32(l2)>>22) & 3
	if l2&1966080 != 131072 {
		goto fF
	}
	iG = 2
	if eS == iG {
		goto a6
	}
	f5 = iF & 3
	if f5 == eS {
		goto a6
	}
	if f5 != 2 {
		goto fG
	}
a6:
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dF = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dF) >= m.MaxMem || !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dF)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dF)+8)) = 3
	qr = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+13)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+12)) = uint8(qr)
	gE = l2
	gF = iG
	goto ai
fG:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = 0
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	dG = *(*int64)(unsafe.Add(a, uint64(l1)))
	dH = dG + 288
	if guarded && uint64(dH+base.I64_extend_i32_u(A)<<4) >= m.MaxMem || !guarded && uint64(dH+base.I64_extend_i32_u(A)<<4)|(m.MemSize.Load()-uint64(dH+base.I64_extend_i32_u(A)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	p = *(*int64)(unsafe.Add(a, uint64(dH+base.I64_extend_i32_u(A)<<4)))
	if guarded && uint64(dG) >= m.MaxMem || !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+272)) >= 1<<48 {
		panic(oob{})
	}
	h = *(*int32)(unsafe.Add(a, uint64(dG)+268))
	aO = int32(uint32(h)>>22) & 3
	iH = 2
	switch eS<<(uint(iH)%32) | f5 - iH {
	case 0, 3, 4, 6, 7, 8, 9:
		goto fH
	case 1:
		goto fI
	case 2:
		goto fJ
	case 5:
		goto fK
	case 10:
		goto fL
	case 11:
		goto fM
	default:
	}
	bT = base.I32_wrap_i64(p)
	dI = b + 44
	tm = m.G0
	cl = tm - 16
	m.G0 = cl
	iI = h & 16777216
	if iI == 0 {
		Y = bT
		goto am
	}
	if bT&2139095040 != 0 {
		Y = bT
		goto am
	}
	if bT&8388607 == 0 {
		Y = bT
		goto am
	}
	qs = *(*int32)(unsafe.Add(a, uint64(dI)))
	*(*int32)(unsafe.Add(a, uint64(dI))) = qs | 128
	Y = bT & -2147483648
am:
	f6 = Y & 2147483647
	if 2139095040 < uint32(f6) {
		goto fN
	}
	if Y < 0 {
		goto fO
	}
	g1 = 0
fP:
	if f6 == 0 {
		dJ = g1
		goto P
	}
	if f6 != 2139095040 {
		goto fQ
	}
	dJ = g1 | 9218868437227405312
P:
	m.G0 = cl + 16
	lZ = h
	oN = dJ
	oO = 0
	goto a1
fH:
	base.Wasm_trap_unreachable()
	for {
	}
fM:
	je = base.I32_wrap_i64(p)
	bW = base.I32_extend16_s(je)
	gd = je & 32767
	jf = h & 67108864
	if jf != 0 {
		goto a7
	}
	if uint32(gd) < 31745 {
		goto a7
	}
	if bW&512 == 0 {
		goto fR
	}
	goto a2
fL:
	bV = base.I32_wrap_i64(p)
	g6 = b + 44
	tq = m.G0
	co = tq - 16
	m.G0 = co
	ga = base.I32_extend16_s(bV)
	gb = bV & 32767
	i5 = h & 67108864
	if i5 != 0 {
		goto a8
	}
	if uint32(gb) < 31745 {
		goto a8
	}
	if bV&512 == 0 {
		goto fS
	}
fT:
	if h&33554432 != 0 {
		cU = 2143289344
		goto Q
	}
	if 0 <= ga {
		goto fU
	}
	jd = -4194304
fV:
	cU = bV&511<<13 | jd
Q:
	m.G0 = co + 16
	aE = h
	aM = base.I64_extend_i32_u(cU)
	goto f
fK:
	f9 = 1
	if h&16777216 == 0 {
		c6 = f9
		ah = p
		goto M
	}
	if p&9218868437227405312 != 0 {
		c6 = f9
		ah = p
		goto M
	}
	if p&4503599627370495 == 0 {
		c6 = f9
		ah = p
		goto M
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = 128
	c6 = 129
	ah = p & int64(-9223372036854775807-1)
	goto M
fJ:
	dK = b + 44
	tp = m.G0
	cn = tp - 16
	m.G0 = cn
	iY = h & 16777216
	if iY == 0 {
		af = p
		goto an
	}
	if p&9218868437227405312 != 0 {
		af = p
		goto an
	}
	if p&4503599627370495 == 0 {
		af = p
		goto an
	}
	qy = *(*int32)(unsafe.Add(a, uint64(dK)))
	*(*int32)(unsafe.Add(a, uint64(dK))) = qy | 128
	af = p & int64(-9223372036854775807-1)
an:
	g4 = af & 9223372036854775807
	if 9218868437227405312 < uint64(g4) {
		goto fW
	}
	if af < 0 {
		goto fX
	}
	f8 = 0
fY:
	if g4 == 0 {
		cT = f8
		goto R
	}
	if g4 != 9218868437227405312 {
		goto fZ
	}
	cT = f8 | 2139095040
R:
	m.G0 = cn + 16
	aE = h
	aM = base.I64_extend_i32_u(cT)
	goto f
fI:
	bU = base.I32_wrap_i64(p)
	bE = b + 44
	to = m.G0
	cm = to - 16
	m.G0 = cm
	if h&16777216 == 0 {
		Z = bU
		goto ao
	}
	if bU&2139095040 != 0 {
		Z = bU
		goto ao
	}
	if bU&8388607 == 0 {
		Z = bU
		goto ao
	}
	qu = *(*int32)(unsafe.Add(a, uint64(bE)))
	*(*int32)(unsafe.Add(a, uint64(bE))) = qu | 128
	Z = bU & -2147483648
ao:
	eT = h & 67108864
	iP = 0
	if Z < iP {
		goto f0
	}
	cS = iP
f1:
	f7 = Z & 2147483647
	if 2139095040 < uint32(f7) {
		goto f2
	}
	if f7 == 0 {
		bi = cS
		goto o
	}
	if f7 == 2139095040 {
		goto f3
	}
	g3 = base.I64_extend_i32_u(Z & 8388607)
	iS = int32(uint32(Z)>>23) & 255
	if iS == 0 {
		goto f4
	}
	ne = g3<<39 | 4611686018427387904
	iV = iS - 127
f5:
	iW = 0
	iX = base.B2i32(Z < iW)
	if guarded && uint64(cm) >= m.MaxMem || !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+13)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cm)+12)) = uint8(iX)
	m.StepsLeft = d - 1
	qx = Fn17043(m, iX, iV, ne, aO, base.B2i32(eT != iW), bE)
	a = m.M
	d = m.StepsLeft
	bi = qx
o:
	m.G0 = cm + 16
	aE = h
	aM = base.I64_extend_i32_u(bi) & 65535
	goto f
a9:
	if h&33554432 != 0 {
		dJ = 9221120237041090560
		goto P
	}
	if 0 <= Y {
		goto f6
	}
	nd = -2251799813685248
f7:
	dJ = base.I64_extend_i32_u(Y)<<29 | nd
	goto P
fQ:
	g2 = base.I64_extend_i32_u(Y & 8388607)
	iJ = int32(uint32(Y)>>23) & 255
	if iJ == 0 {
		goto f8
	}
	nc = g2<<39 | 4611686018427387904
	iM = iJ - 127
f9:
	iN = 0
	iO = base.B2i32(Y < iN)
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+13)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cl)+12)) = uint8(iO)
	m.StepsLeft = d - 1
	tn = Fn17011(m, iO, iM, nc, aO, base.B2i32(iI != iN), dI)
	a = m.M
	d = m.StepsLeft
	dJ = tn
	goto P
ga:
	qt = *(*int32)(unsafe.Add(a, uint64(dI)))
	*(*int32)(unsafe.Add(a, uint64(dI))) = qt | 1
	goto a9
fN:
	if Y&4194304 == 0 {
		goto ga
	}
	goto a9
fO:
	g1 = int64(-9223372036854775807 - 1)
	goto fP
f8:
	iK = 63
	iL = base.I32_wrap_i64(base.I64_clz(g2)) + iK
	nc = g2 << (uint(base.I64_extend_i32_u(iL)) % 64)
	iM = -87 - iL&iK
	goto f9
f6:
	nd = 9221120237041090560
	goto f7
f0:
	cS = -32768
	goto f1
f2:
	if Z&4194304 != 0 {
		goto gb
	}
	iQ = 1
gc:
	if iQ != 0 {
		goto gd
	}
ge:
	if h&33554432 != 0 {
		bi = 32256
		goto o
	}
	if 0 <= Z {
		goto gf
	}
	iR = -512
gg:
	bi = int32(uint32(Z)>>13)&511 | iR
	goto o
gb:
	iQ = eT
	goto gc
gd:
	qv = *(*int32)(unsafe.Add(a, uint64(bE)))
	*(*int32)(unsafe.Add(a, uint64(bE))) = qv | 1
	if eT != 0 {
		bi = cS
		goto o
	}
	goto ge
gf:
	iR = 32256
	goto gg
f3:
	if eT == 0 {
		bi = cS | 31744
		goto o
	}
	qw = *(*int32)(unsafe.Add(a, uint64(bE)))
	*(*int32)(unsafe.Add(a, uint64(bE))) = qw | 1
	bi = cS | 32767
	goto o
f4:
	iT = 63
	iU = base.I32_wrap_i64(base.I64_clz(g3)) + iT
	ne = g3 << (uint(base.I64_extend_i32_u(iU)) % 64)
	iV = -87 - iU&iT
	goto f5
ba:
	if h&33554432 != 0 {
		cT = 2143289344
		goto R
	}
	if 0 <= af {
		goto gh
	}
	i4 = -4194304
gi:
	cT = base.I32_wrap_i64(int64(uint64(af)>>29))&4194303 | i4
	goto R
fZ:
	g5 = af & 4503599627370495
	iZ = base.I32_wrap_i64(int64(uint64(af)>>52)) & 2047
	if iZ == 0 {
		goto gj
	}
	nf = g5<<10 | 4611686018427387904
	i2 = iZ - 1023
gk:
	i3 = base.B2i32(af < 0)
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+13)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cn)+12)) = uint8(i3)
	m.StepsLeft = d - 1
	qA = Fn17004(m, i3, i2, nf, aO, base.B2i32(iY != 0), dK)
	a = m.M
	d = m.StepsLeft
	cT = qA
	goto R
gl:
	qz = *(*int32)(unsafe.Add(a, uint64(dK)))
	*(*int32)(unsafe.Add(a, uint64(dK))) = qz | 1
	goto ba
fW:
	if af&2251799813685248 == 0 {
		goto gl
	}
	goto ba
fX:
	f8 = -2147483648
	goto fY
gj:
	i0 = 63
	i1 = base.I32_wrap_i64(base.I64_clz(g5)) + i0
	nf = g5 << (uint(base.I64_extend_i32_u(i1)) % 64)
	i2 = -1012 - i1&i0
	goto gk
gh:
	i4 = 2143289344
	goto gi
bb:
	if gb == 0 {
		cU = gc
		goto Q
	}
	g7 = base.I64_extend_i32_u(bV) & 1023
	i7 = 0
	i8 = base.B2i32(ga < i7)
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+13)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(co)+12)) = uint8(i8)
	i9 = int32(uint32(bV)>>10) & 31
	if i9 == i7 {
		goto gm
	}
	ng = g7<<52 | 4611686018427387904
	jc = i9 - 15
gn:
	m.StepsLeft = d - 1
	qC = Fn17004(m, i8, jc, ng, aO, int32(uint32(h&16777216)>>24), g6)
	a = m.M
	d = m.StepsLeft
	cU = qC
	goto Q
fS:
	qB = *(*int32)(unsafe.Add(a, uint64(g6)))
	*(*int32)(unsafe.Add(a, uint64(g6))) = qB | 1
	goto fT
a8:
	i6 = 0
	if ga < i6 {
		goto gp
	}
	gc = i6
gq:
	if i5 != 0 {
		goto bb
	}
	if gb != 31744 {
		goto bb
	}
	cU = gc | 2139095040
	goto Q
gp:
	gc = -2147483648
	goto gq
gm:
	ja = 63
	jb = base.I32_wrap_i64(base.I64_clz(g7)) + ja
	ng = g7 << (uint(base.I64_extend_i32_u(jb)) % 64)
	jc = 38 - jb&ja
	goto gn
fU:
	jd = 2143289344
	goto fV
bc:
	if gd == 0 {
		aE = h
		aM = g8
		goto f
	}
	g9 = base.I64_extend_i32_u(bW) & 1023
	jg = int32(uint32(bW)>>10) & 31
	if jg == 0 {
		goto gr
	}
	bF = g9<<52 | 4611686018427387904
	bX = jg - 15
gs:
	aP = base.B2i32(bW < 0)
	*(*uint8)(unsafe.Add(a, uint64(b)+40)) = uint8(aP)
	a5 = b + 44
	if aP&1 != 0 {
		goto gt
	}
	dL = 0
gu:
	if bX <= -1023 {
		goto gv
	}
	fr = bF & 1023
	dM = int64(uint64(bF) >> 10)
	nh = base.I64_extend_i32_u(aO)
	switch base.I32_wrap_i64(nh&3) - 1 {
	case 0:
		goto gw
	case 1:
		goto gx
	case 2:
		bG = dM
		goto S
	default:
	}
	if 512 < uint64(fr) {
		goto T
	}
	if bF&2047 == 1536 {
		goto T
	}
	bG = dM
S:
	qF = base.B2i32(9007199254740991 < uint64(bG))
	if 9007199254740991 < uint64(bG) {
		goto gy
	}
	jj = 1023
gz:
	jk = jj + bX
	if uint32(jk) <= 2046 {
		goto gA
	}
	qG = *(*int32)(unsafe.Add(a, uint64(a5)))
	*(*int32)(unsafe.Add(a, uint64(a5))) = qG | 20
	ha = 9218868437227405311
	switch base.I32_wrap_i64(nh&3) - 1 {
	case 0:
		goto gB
	case 1:
		goto gC
	case 2:
		fu = ha
		goto ap
	default:
	}
bd:
	fu = 9218868437227405312
ap:
	fv = fu | dL
aq:
	aE = h
	aM = fv
	goto f
fR:
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = 1
	goto a2
a7:
	if bW < 0 {
		goto gD
	}
	g8 = 0
gE:
	if jf != 0 {
		goto bc
	}
	if gd != 31744 {
		goto bc
	}
	aE = h
	aM = g8 | 9218868437227405312
	goto f
gD:
	g8 = int64(-9223372036854775807 - 1)
	goto gE
gr:
	jh = 63
	ji = base.I32_wrap_i64(base.I64_clz(g9)) + jh
	bF = g9 << (uint(base.I64_extend_i32_u(ji)) % 64)
	bX = 38 - ji&jh
	goto gs
gt:
	dL = int64(-9223372036854775807 - 1)
	goto gu
be:
	dN = int64(uint64(fs) >> 10)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(aO)&3) - 1 {
	case 0:
		goto gF
	case 1:
		goto gG
	case 2:
		dO = dN
		goto U
	default:
	}
	if 512 < uint64(ft) {
		goto V
	}
	if fs&2047 == 1536 {
		goto V
	}
	dO = dN
U:
	fv = dO | dL
	goto aq
T:
	bG = dM + 1
	goto S
gx:
	if aP&base.B2i32(fr != 0) == 0 {
		bG = dM
		goto S
	}
	goto T
gw:
	if (aP|base.B2i32(fr == 0))&1 == 0 {
		goto T
	}
	bG = dM
	goto S
gH:
	if uint32(bX) <= 4294966210 {
		goto gI
	}
	fs = base.I64_extend_i32_u(base.B2i32(bF<<(uint(base.I64_extend_i32_u((bX+62)&63))%64) != 0)) | int64(uint64(bF)>>(uint(base.I64_extend_i32_u(-1022-bX))%64))
gJ:
	ft = fs & 1023
	if ft == 0 {
		goto be
	}
	qE = *(*int32)(unsafe.Add(a, uint64(a5)))
	*(*int32)(unsafe.Add(a, uint64(a5))) = qE | 24
	goto be
gv:
	if int32(uint32(h&16777216)>>24)&1 == 0 {
		goto gH
	}
	qD = *(*int32)(unsafe.Add(a, uint64(a5)))
	*(*int32)(unsafe.Add(a, uint64(a5))) = qD | 8
	fv = dL
	goto aq
gI:
	fs = base.I64_extend_i32_u(base.B2i32(bF != 0))
	goto gJ
bf:
	fv = int64(uint64(bG)>>(uint(base.I64_extend_i32_u(qF))%64))&4503599627370495 | base.I64_extend_i32_u(jk)<<52 | dL
	goto aq
gK:
	qH = *(*int32)(unsafe.Add(a, uint64(a5)))
	*(*int32)(unsafe.Add(a, uint64(a5))) = qH | 16
	goto bf
gy:
	jj = 1024
	goto gz
gA:
	if fr != 0 {
		goto gK
	}
	goto bf
gB:
	if aP&1 == 0 {
		goto bd
	}
	fu = ha
	goto ap
gC:
	if aP&1 == 0 {
		fu = ha
		goto ap
	}
	goto bd
V:
	dO = dN + 1
	goto U
gG:
	if (base.B2i32(ft == 0)|(aP^-1))&1 != 0 {
		dO = dN
		goto U
	}
	goto V
gF:
	if (aP|base.B2i32(ft == 0))&1 == 0 {
		goto V
	}
	dO = dN
	goto U
b8:
	if l2&49159 != 0 {
		goto gL
	}
	jl = 16
	jm = l2 & jl
	jn = l2 & 8
	jo = 31
	aQ = int32(uint32(l2)>>(uint(jl)%32)) & jo
	aR = int32(uint32(l2)>>5) & jo
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(l1)))
	switch int32(uint32(l2)>>22) & 3 {
	case 0:
		goto gM
	case 1:
		goto gN
	default:
	}
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dQ = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dQ) >= m.MaxMem || !guarded && uint64(dQ)|(m.MemSize.Load()-uint64(dQ+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dQ)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dQ)+8)) = 3
	qK = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+15)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+14)) = uint8(qK)
	goto al
gL:
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dP = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dP) >= m.MaxMem || !guarded && uint64(dP)|(m.MemSize.Load()-uint64(dP+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dP)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dP)+8)) = 3
	qI = 2
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+15)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+14)) = uint8(qI)
	goto al
gN:
	a7 = u + 288
	if jn != 0 {
		cv = e3
		goto a5
	}
	if guarded && uint64(a7+base.I64_extend_i32_u(aQ)<<4) >= m.MaxMem || !guarded && uint64(a7+base.I64_extend_i32_u(aQ)<<4)|(m.MemSize.Load()-uint64(a7+base.I64_extend_i32_u(aQ)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	tr = *(*int64)(unsafe.Add(a, uint64(a7+base.I64_extend_i32_u(aQ)<<4)))
	cv = tr
	goto a5
gM:
	a6 = u + 288
	jp = 0
	if jn != 0 {
		b4 = jp
		goto a4
	}
	if guarded && uint64(a6+base.I64_extend_i32_u(aQ)<<4) >= m.MaxMem || !guarded && uint64(a6+base.I64_extend_i32_u(aQ)<<4)|(m.MemSize.Load()-uint64(a6+base.I64_extend_i32_u(aQ)<<4+4)) >= 1<<48 {
		panic(oob{})
	}
	qJ = *(*int32)(unsafe.Add(a, uint64(a6+base.I64_extend_i32_u(aQ)<<4)))
	b4 = qJ
	goto a4
b9:
	v = b + 16
	if l2&992 != 0 {
		goto gO
	}
	bj = int32(uint32(l2) >> 13)
	switch int32(uint32(l2)>>22) & 3 {
	case 0:
		goto gP
	case 1:
		goto gQ
	default:
	}
	qO = 2
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v)+2)) = uint8(qO)
	qP = 0
	*(*uint16)(unsafe.Add(a, uint64(v))) = uint16(qP)
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dT = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dT) >= m.MaxMem || !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dT)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dT)+8)) = 3
bg:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+20)) >= 1<<48 {
		panic(oob{})
	}
	qQ = *(*int32)(unsafe.Add(a, uint64(b)+16))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = qQ
	goto g
gO:
	qL = 2
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v)+2)) = uint8(qL)
	qM = 0
	*(*uint16)(unsafe.Add(a, uint64(v))) = uint16(qM)
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dR = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dR)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dR)+8)) = 3
	goto bg
bh:
	if !guarded && m.MemSize.Load() < uint64(_consts[93]) {
		panic(oob{})
	}
	qN = *(*int32)(unsafe.Add(a, _consts[94]))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v))) = qN
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	ts = *(*int64)(unsafe.Add(a, uint64(l1)))
	dS = ts + base.I64_extend_i32_u(l2&31)<<4
	if guarded && uint64(dS) >= m.MaxMem || !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+304)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dS)+296)) = 0
	*(*int64)(unsafe.Add(a, uint64(dS)+288)) = nj
	goto bg
gQ:
	jq = int32(uint32(bj)>>6) & 1
	if jq != 0 {
		goto gR
	}
	ni = 0
gS:
	nj = (base.I64_extend_i32_u(int32(uint32(bj)>>4)&3)|(base.I64_extend_i32_u(base.B2i32(jq == 0)<<10)|ni))<<52 | base.I64_extend_i32_u(int32(uint32(bj)>>7))<<63 | base.I64_extend_i32_u(bj)&15<<48
	goto bh
gP:
	nj = base.I64_extend_i32_u(bj<<19&7864320 | (l2<<11&-2147483648 | (int32(uint32(l2)>>17)&3|(bj<<25>>31&124|(bj^-1)<<1&128))<<23))
	goto bh
gR:
	ni = 1020
	goto gS
cc:
	aL = b + 30
	kH = int32(uint32(l2)>>22) & 3
	if 1 < uint32(kH) {
		goto gT
	}
	kI = int32(uint32(l2) >> 12)
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	ea = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(ea) >= m.MaxMem || !guarded && uint64(ea)|(m.MemSize.Load()-uint64(ea+268)) >= 1<<48 {
		panic(oob{})
	}
	b3 = *(*int32)(unsafe.Add(a, uint64(ea)+264))
	gq = b3 & 268435456
	kJ = b3 & 536870912
	gr = b3 & 1073741824
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(uint32(l2)>>13))&7) - 1 {
	case 0:
		goto gU
	case 1:
		goto gV
	case 2:
		goto gW
	case 3:
		goto gX
	case 4:
		goto gY
	case 5:
		goto gZ
	case 6:
		goto g0
	default:
		aV = int32(uint32(gr) >> 30)
	}
k:
	if !guarded && m.MemSize.Load() < uint64(_consts[93]) {
		panic(oob{})
	}
	rY = *(*int32)(unsafe.Add(a, _consts[94]))
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aL))) = rY
	eb = ea + 288
	ec = eb + base.I64_extend_i32_u(l2&31)<<4
	if guarded && uint64(ec) >= m.MaxMem || !guarded && uint64(ec)|(m.MemSize.Load()-uint64(ec+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ec)+8)) = 0
	kL = 15
	if base.B2i32(kI&kL != kL)&kI^aV != 0 {
		goto g1
	}
	c2 = 16
g2:
	if guarded && uint64(eb+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(c2)%32))&31)<<4) >= m.MaxMem || !guarded && uint64(eb+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(c2)%32))&31)<<4)|(m.MemSize.Load()-uint64(eb+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(c2)%32))&31)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	tz = *(*int64)(unsafe.Add(a, uint64(eb+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(c2)%32))&31)<<4)))
	if kH != 0 {
		goto g3
	}
	oi = 4294967295
g4:
	*(*int64)(unsafe.Add(a, uint64(ec))) = tz & oi
g5:
	bL = b + 30
	goto Y
cb:
	aH = b + 26
	tt = m.G0
	g = tt - 16
	m.G0 = g
	gj = int32(uint32(l2)>>12) & 15
	if 8 < uint32(gj) {
		goto g6
	}
	switch int32(uint32(l2)>>22) & 3 {
	case 0:
		goto g7
	case 1:
		goto g8
	default:
	}
	dX = 8
	if guarded && uint64(l1+dX) >= m.MaxMem || !guarded && uint64(l1+dX)|(m.MemSize.Load()-uint64(l1+dX+8)) >= 1<<48 {
		panic(oob{})
	}
	dY = *(*int64)(unsafe.Add(a, uint64(l1+dX)))
	if guarded && uint64(dY) >= m.MaxMem || !guarded && uint64(dY)|(m.MemSize.Load()-uint64(dY+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dY)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dY)+8)) = 3
	gp = 2
	aB = g + dX
bi:
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aB)+2)) = uint8(gp)
	rU = 0
	*(*uint16)(unsafe.Add(a, uint64(aB))) = uint16(rU)
	if !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+4)) >= 1<<48 {
		panic(oob{})
	}
	rV = *(*int32)(unsafe.Add(a, uint64(aB)))
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aH))) = rV
g9:
	m.G0 = g + 16
	bL = b + 26
	goto Y
ca:
	z = b + 22
	jr = int32(uint32(l2)>>22) & 3
	if 1 < uint32(jr) {
		goto ha
	}
	eU = int32(uint32(l2) >> 12)
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	as = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+268)) >= 1<<48 {
		panic(oob{})
	}
	bY = *(*int32)(unsafe.Add(a, uint64(as)+264))
	ge = bY & 268435456
	js = bY & 536870912
	gf = bY & 1073741824
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(uint32(l2)>>13))&7) - 1 {
	case 0:
		goto hb
	case 1:
		goto hc
	case 2:
		goto hd
	case 3:
		goto he
	case 4:
		goto hf
	case 5:
		goto hg
	case 6:
		goto hh
	default:
		bk = int32(uint32(gf) >> 30)
	}
p:
	jv = 15
	if base.B2i32(eU&jv != jv)&eU != bk {
		goto ar
	}
hi:
	if !guarded && m.MemSize.Load() < uint64(_consts[93]) {
		panic(oob{})
	}
	qT = *(*int32)(unsafe.Add(a, _consts[94]))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z))) = qT
	*(*int32)(unsafe.Add(a, uint64(as)+264)) = l2 << 28
bj:
	bL = b + 22
	goto Y
ha:
	qR = 2
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z)+2)) = uint8(qR)
	qS = 0
	*(*uint16)(unsafe.Add(a, uint64(z))) = uint16(qS)
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dU = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dU) >= m.MaxMem || !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dU)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dU)+8)) = 3
	goto bj
ar:
	a8 = as + 288
	cV = 16
	aS = 31
	a9 = 4
	if guarded && uint64(a8+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(cV)%32))&aS)<<(uint(a9)%64)) >= m.MaxMem || !guarded && uint64(a8+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(cV)%32))&aS)<<(uint(a9)%64))|(m.MemSize.Load()-uint64(a8+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(cV)%32))&aS)<<(uint(a9)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int64)(unsafe.Add(a, uint64(a8+base.I64_extend_i32_u(int32(uint32(l2)>>(uint(cV)%32))&aS)<<(uint(a9)%64))))
	if guarded && uint64(a8+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aS)<<(uint(a9)%64)) >= m.MaxMem || !guarded && uint64(a8+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aS)<<(uint(a9)%64))|(m.MemSize.Load()-uint64(a8+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aS)<<(uint(a9)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int64)(unsafe.Add(a, uint64(a8+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aS)<<(uint(a9)%64))))
	jw = l2 & cV
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+272)) >= 1<<48 {
		panic(oob{})
	}
	qU = *(*int32)(unsafe.Add(a, uint64(as)+268))
	jx = qU & 16777216
	if jr == 0 {
		goto hj
	}
	if jx == 0 {
		goto hk
	}
	jK = 128
	nk = 0
	jL = base.B2i32(cq&9218868437227405312 == nk) & base.B2i32(cq&4503599627370495 != nk)
	if jL != 0 {
		goto hl
	}
	jM = 0
hm:
	nl = 0
	jN = base.B2i32(cp&9218868437227405312 == nl) & base.B2i32(cp&4503599627370495 != nl)
	if jN != 0 {
		goto hn
	}
	jO = jM
ho:
	if jN != 0 {
		goto hp
	}
	nm = cp
hq:
	if jL != 0 {
		goto hr
	}
	nn = cq
hs:
	fw = nn
	bm = jO
	fx = nm
ht:
	no = 9223372036854775807
	np = fx & no
	nq = fw & no
	if base.B2i32(uint64(np) < 9218868437227405313)&base.B2i32(uint64(nq) <= 9218868437227405312) == 0 {
		goto hu
	}
	pr = base.F64_reinterpret_i64(fw)
	ps = base.F64_reinterpret_i64(fx)
	if base.F64_gt(pr, ps) != 0 {
		goto hv
	}
	if base.F64_lt(pr, ps) == 0 {
		jQ = bm
		goto bk
	}
	aa = bm
	ab = -2147483648
e:
	*(*int32)(unsafe.Add(a, uint64(as)+264)) = ab
	if !guarded && m.MemSize.Load() < uint64(_consts[93]) {
		panic(oob{})
	}
	qV = *(*int32)(unsafe.Add(a, _consts[94]))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z))) = qV
	dV = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(dV) >= m.MaxMem || !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+276)) >= 1<<48 {
		panic(oob{})
	}
	qW = *(*int32)(unsafe.Add(a, uint64(dV)+272))
	*(*int32)(unsafe.Add(a, uint64(dV)+272)) = qW | aa
	goto bj
hb:
	bk = int32(uint32(js) >> 29)
	goto p
hh:
	ju = 15
	if eU&ju == ju {
		goto ar
	}
	if eU&1 != 0 {
		goto hi
	}
	goto ar
hg:
	gh = 0
	bk = base.B2i32(base.B2i32(ge != gh)^base.B2i32(bY < gh)|gf == gh)
	goto p
hf:
	gg = 0
	bk = base.B2i32(base.B2i32(ge != gg)^base.B2i32(bY < gg) == gg)
	goto p
he:
	jt = 0
	bk = base.B2i32(gf == jt) & base.B2i32(js != jt)
	goto p
hd:
	bk = int32(uint32(ge) >> 28)
	goto p
hc:
	bk = int32(uint32(bY) >> 31)
	goto p
bk:
	aa = jQ
	ab = 1610612736
	goto e
hj:
	cW = base.I32_wrap_i64(cp)
	cX = base.I32_wrap_i64(cq)
	if jx != 0 {
		goto hw
	}
	bl = 0
	eV = cW
	eW = cX
hx:
	jG = 2147483647
	jH = eV & jG
	jI = eW & jG
	if base.B2i32(uint32(jH) < 2139095041)&base.B2i32(uint32(jI) <= 2139095040) == 0 {
		goto hy
	}
	pf = base.F32_reinterpret_i32(eW)
	pg = base.F32_reinterpret_i32(eV)
	if base.F32_gt(pf, pg) != 0 {
		goto hz
	}
	if base.F32_lt(pf, pg) == 0 {
		jQ = bl
		goto bk
	}
	aa = bl
	ab = -2147483648
	goto e
hw:
	jy = 128
	gi = 0
	jz = base.B2i32(cX&2139095040 == gi) & base.B2i32(cX&8388607 != gi)
	if jz != 0 {
		goto hA
	}
	jA = gi
hB:
	jB = 0
	jC = base.B2i32(cW&2139095040 == jB) & base.B2i32(cW&8388607 != jB)
	if jC != 0 {
		goto hC
	}
	jD = jA
hD:
	if jz != 0 {
		goto hE
	}
	jE = cX
hF:
	if jC != 0 {
		goto hG
	}
	jF = cW
hH:
	bl = jD
	eV = jF
	eW = jE
	goto hx
hA:
	jA = jy
	goto hB
hC:
	jD = jy
	goto hD
hE:
	jE = cX & -2147483648
	goto hF
hG:
	jF = cW & -2147483648
	goto hH
hy:
	if jw != 0 {
		goto bl
	}
	if base.B2i32(eW&4194304 == 0)&base.B2i32(2139095041 <= uint32(jI)) != 0 {
		goto bl
	}
	jJ = 805306368
	if uint32(jH) < 2139095041 {
		aa = bl
		ab = jJ
		goto e
	}
	if eV&4194304 != 0 {
		aa = bl
		ab = jJ
		goto e
	}
bl:
	aa = bl | 1
	ab = 805306368
	goto e
hz:
	aa = bl
	ab = 536870912
	goto e
hk:
	fw = cq
	bm = 0
	fx = cp
	goto ht
hl:
	jM = jK
	goto hm
hn:
	jO = jK
	goto ho
hp:
	nm = cp & int64(-9223372036854775807-1)
	goto hq
hr:
	nn = cq & int64(-9223372036854775807-1)
	goto hs
hu:
	if jw != 0 {
		goto bm
	}
	if base.B2i32(fw&2251799813685248 == 0)&base.B2i32(9218868437227405313 <= uint64(nq)) != 0 {
		goto bm
	}
	jP = 805306368
	if uint64(np) < 9218868437227405313 {
		aa = bm
		ab = jP
		goto e
	}
	if fx&2251799813685248 != 0 {
		aa = bm
		ab = jP
		goto e
	}
bm:
	aa = bm | 1
	ab = 805306368
	goto e
hv:
	aa = bm
	ab = 536870912
	goto e
g6:
	qX = 2
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aH)+2)) = uint8(qX)
	qY = 0
	*(*uint16)(unsafe.Add(a, uint64(aH))) = uint16(qY)
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	dW = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(dW) >= m.MaxMem || !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dW)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(dW)+8)) = 3
	goto g9
g8:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g)+12)) = 0
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	d2 = *(*int64)(unsafe.Add(a, uint64(l1)))
	aJ = d2 + 288
	aU = 31
	bb = 4
	if guarded && uint64(aJ+base.I64_extend_i32_u(int32(uint32(l2)>>16)&aU)<<(uint(bb)%64)) >= m.MaxMem || !guarded && uint64(aJ+base.I64_extend_i32_u(int32(uint32(l2)>>16)&aU)<<(uint(bb)%64))|(m.MemSize.Load()-uint64(aJ+base.I64_extend_i32_u(int32(uint32(l2)>>16)&aU)<<(uint(bb)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	j = *(*int64)(unsafe.Add(a, uint64(aJ+base.I64_extend_i32_u(int32(uint32(l2)>>16)&aU)<<(uint(bb)%64))))
	if guarded && uint64(aJ+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aU)<<(uint(bb)%64)) >= m.MaxMem || !guarded && uint64(aJ+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aU)<<(uint(bb)%64))|(m.MemSize.Load()-uint64(aJ+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aU)<<(uint(bb)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	o = *(*int64)(unsafe.Add(a, uint64(aJ+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aU)<<(uint(bb)%64))))
	if guarded && uint64(d2) >= m.MaxMem || !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+272)) >= 1<<48 {
		panic(oob{})
	}
	n = *(*int32)(unsafe.Add(a, uint64(d2)+268))
	switch gj - 1 {
	case 0:
		goto hI
	case 1:
		goto hJ
	case 2:
		goto hK
	case 3:
		goto hL
	case 4:
		goto hM
	case 5:
		goto hN
	case 6:
		goto hO
	case 7:
		goto hP
	default:
	}
	m.StepsLeft = d - 1
	tu = Fn17029(m, o, j, n, g+12)
	a = m.M
	d = m.StepsLeft
	aK = tu
h:
	oh = 4
	d7 = aJ + base.I64_extend_i32_u(l2&31)<<(uint(oh)%64)
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d7)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(d7))) = aK
	d8 = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(d8) >= m.MaxMem || !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+276)) >= 1<<48 {
		panic(oob{})
	}
	rS = *(*int32)(unsafe.Add(a, uint64(d8)+272))
	rT = *(*int32)(unsafe.Add(a, uint64(g)+12))
	*(*int32)(unsafe.Add(a, uint64(d8)+272)) = rS | rT
	gp = 0
	aB = g + oh
	goto bi
g7:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g)+12)) = 0
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(l1)))
	aI = dZ + 288
	aT = 31
	ba = 4
	if guarded && uint64(aI+base.I64_extend_i32_u(int32(uint32(l2)>>16)&aT)<<(uint(ba)%64)) >= m.MaxMem || !guarded && uint64(aI+base.I64_extend_i32_u(int32(uint32(l2)>>16)&aT)<<(uint(ba)%64))|(m.MemSize.Load()-uint64(aI+base.I64_extend_i32_u(int32(uint32(l2)>>16)&aT)<<(uint(ba)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	i = *(*int32)(unsafe.Add(a, uint64(aI+base.I64_extend_i32_u(int32(uint32(l2)>>16)&aT)<<(uint(ba)%64))))
	if guarded && uint64(aI+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aT)<<(uint(ba)%64)) >= m.MaxMem || !guarded && uint64(aI+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aT)<<(uint(ba)%64))|(m.MemSize.Load()-uint64(aI+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aT)<<(uint(ba)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int32)(unsafe.Add(a, uint64(aI+base.I64_extend_i32_u(int32(uint32(l2)>>5)&aT)<<(uint(ba)%64))))
	if guarded && uint64(dZ) >= m.MaxMem || !guarded && uint64(dZ)|(m.MemSize.Load()-uint64(dZ+272)) >= 1<<48 {
		panic(oob{})
	}
	l = *(*int32)(unsafe.Add(a, uint64(dZ)+268))
	switch gj - 1 {
	case 0:
		goto hQ
	case 1:
		goto hR
	case 2:
		goto hS
	case 3:
		goto hT
	case 4:
		goto hU
	case 5:
		goto hV
	case 6:
		goto hW
	case 7:
		goto hX
	default:
	}
	m.StepsLeft = d - 1
	qZ = Fn17016(m, k, i, l, g+12)
	a = m.M
	d = m.StepsLeft
	aD = qZ
i:
	d0 = aI + base.I64_extend_i32_u(l2&31)<<4
	if guarded && uint64(d0) >= m.MaxMem || !guarded && uint64(d0)|(m.MemSize.Load()-uint64(d0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(d0))) = base.I64_extend_i32_u(aD)
	d1 = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+276)) >= 1<<48 {
		panic(oob{})
	}
	rs = *(*int32)(unsafe.Add(a, uint64(d1)+272))
	rt = *(*int32)(unsafe.Add(a, uint64(g)+12))
	*(*int32)(unsafe.Add(a, uint64(d1)+272)) = rs | rt
	gp = 0
	aB = g
	goto bi
hX:
	m.StepsLeft = d - 1
	rr = Fn17016(m, k, i, l, g+12)
	a = m.M
	d = m.StepsLeft
	aD = rr ^ -2147483648
	goto i
hW:
	kq = i & 4194304
	kr = 2147483647
	ks = i & kr
	if uint32(k&kr) < 2139095041 {
		goto bn
	}
	if k&4194304 == 0 {
		goto bn
	}
	kt = 2139095040
	if kq != 0 {
		goto hY
	}
	ku = kt
hZ:
	if uint32(ks) < 2139095041 {
		goto h0
	}
	kv = ku
h1:
	bp = i
	bq = kv
h2:
	Q = g + 12
	if l&16777216 == 0 {
		ap = bq
		aq = bp
		goto as
	}
	if bq&2139095040 != 0 {
		c1 = bq
		goto bo
	}
	if bq&8388607 == 0 {
		c1 = bq
		goto bo
	}
	rl = *(*int32)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(Q))) = rl | 128
	c1 = bq & -2147483648
bo:
	if bp&2139095040 != 0 {
		ap = c1
		aq = bp
		goto as
	}
	if bp&8388607 == 0 {
		ap = c1
		aq = bp
		goto as
	}
	rm = *(*int32)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(Q))) = rm | 128
	ap = c1
	aq = bp & -2147483648
as:
	ky = 2147483647
	kz = aq & ky
	gn = ap & ky
	if base.B2i32(uint32(kz) < 2139095041)&base.B2i32(uint32(gn) <= 2139095040) == 0 {
		goto h3
	}
	pn = base.F32_reinterpret_i32(aq)
	po = base.F32_reinterpret_i32(ap)
	if base.F32_gt(pn, po) != 0 {
		goto h4
	}
	if base.F32_lt(pn, po) != 0 {
		goto h5
	}
	kG = ap | aq
h6:
	b2 = kG
w:
	aD = b2
	goto i
hV:
	j9 = i & 4194304
	ka = 2147483647
	kb = i & ka
	if uint32(k&ka) < 2139095041 {
		goto bp
	}
	if k&4194304 == 0 {
		goto bp
	}
	kc = -8388608
	if j9 != 0 {
		goto h7
	}
	kd = kc
h8:
	if uint32(kb) < 2139095041 {
		goto h9
	}
	ke = kd
ia:
	bn = i
	bo = ke
ib:
	P = g + 12
	if l&16777216 == 0 {
		an = bo
		ao = bn
		goto at
	}
	if bo&2139095040 != 0 {
		c0 = bo
		goto bq
	}
	if bo&8388607 == 0 {
		c0 = bo
		goto bq
	}
	rf = *(*int32)(unsafe.Add(a, uint64(P)))
	*(*int32)(unsafe.Add(a, uint64(P))) = rf | 128
	c0 = bo & -2147483648
bq:
	if bn&2139095040 != 0 {
		an = c0
		ao = bn
		goto at
	}
	if bn&8388607 == 0 {
		an = c0
		ao = bn
		goto at
	}
	rg = *(*int32)(unsafe.Add(a, uint64(P)))
	*(*int32)(unsafe.Add(a, uint64(P))) = rg | 128
	an = c0
	ao = bn & -2147483648
at:
	kh = 2147483647
	ki = ao & kh
	gm = an & kh
	if base.B2i32(uint32(ki) < 2139095041)&base.B2i32(uint32(gm) <= 2139095040) == 0 {
		goto ic
	}
	pl = base.F32_reinterpret_i32(an)
	pm = base.F32_reinterpret_i32(ao)
	if base.F32_gt(pl, pm) != 0 {
		goto id
	}
	if base.F32_lt(pl, pm) != 0 {
		goto ie
	}
	kp = an & ao
ig:
	b1 = kp
x:
	aD = b1
	goto i
hU:
	O = g + 12
	if l&16777216 == 0 {
		al = k
		am = i
		goto au
	}
	if k&2139095040 != 0 {
		cZ = k
		goto br
	}
	if k&8388607 == 0 {
		cZ = k
		goto br
	}
	q9 = *(*int32)(unsafe.Add(a, uint64(O)))
	*(*int32)(unsafe.Add(a, uint64(O))) = q9 | 128
	cZ = k & -2147483648
br:
	if i&2139095040 != 0 {
		al = cZ
		am = i
		goto au
	}
	if i&8388607 == 0 {
		al = cZ
		am = i
		goto au
	}
	ra = *(*int32)(unsafe.Add(a, uint64(O)))
	*(*int32)(unsafe.Add(a, uint64(O))) = ra | 128
	al = cZ
	am = i & -2147483648
au:
	j0 = 2147483647
	j1 = am & j0
	gl = al & j0
	if base.B2i32(uint32(j1) < 2139095041)&base.B2i32(uint32(gl) <= 2139095040) == 0 {
		goto ih
	}
	pj = base.F32_reinterpret_i32(am)
	pk = base.F32_reinterpret_i32(al)
	if base.F32_gt(pj, pk) != 0 {
		goto ii
	}
	if base.F32_lt(pj, pk) != 0 {
		goto ij
	}
	j8 = al | am
ik:
	b0 = j8
y:
	aD = b0
	goto i
hT:
	N = g + 12
	if l&16777216 == 0 {
		aj = k
		ak = i
		goto av
	}
	if k&2139095040 != 0 {
		cY = k
		goto bs
	}
	if k&8388607 == 0 {
		cY = k
		goto bs
	}
	q3 = *(*int32)(unsafe.Add(a, uint64(N)))
	*(*int32)(unsafe.Add(a, uint64(N))) = q3 | 128
	cY = k & -2147483648
bs:
	if i&2139095040 != 0 {
		aj = cY
		ak = i
		goto av
	}
	if i&8388607 == 0 {
		aj = cY
		ak = i
		goto av
	}
	q4 = *(*int32)(unsafe.Add(a, uint64(N)))
	*(*int32)(unsafe.Add(a, uint64(N))) = q4 | 128
	aj = cY
	ak = i & -2147483648
av:
	jR = 2147483647
	jS = ak & jR
	gk = aj & jR
	if base.B2i32(uint32(jS) < 2139095041)&base.B2i32(uint32(gk) <= 2139095040) == 0 {
		goto il
	}
	ph = base.F32_reinterpret_i32(aj)
	pi = base.F32_reinterpret_i32(ak)
	if base.F32_gt(ph, pi) != 0 {
		goto im
	}
	if base.F32_lt(ph, pi) != 0 {
		goto in
	}
	jZ = aj & ak
io:
	bZ = jZ
z:
	aD = bZ
	goto i
hS:
	m.StepsLeft = d - 1
	q2 = Fn17015(m, k, i, l, g+12)
	a = m.M
	d = m.StepsLeft
	aD = q2
	goto i
hR:
	m.StepsLeft = d - 1
	q1 = Fn17014(m, k, i, l, g+12)
	a = m.M
	d = m.StepsLeft
	aD = q1
	goto i
hQ:
	m.StepsLeft = d - 1
	q0 = Fn17017(m, k, i, l, g+12)
	a = m.M
	d = m.StepsLeft
	aD = q0
	goto i
il:
	jT = aj & 4194304
	if uint32(gk) < 2139095041 {
		goto bt
	}
	if jT != 0 {
		goto bt
	}
	q5 = *(*int32)(unsafe.Add(a, uint64(N)))
	*(*int32)(unsafe.Add(a, uint64(N))) = q5 | 1
	if l&33554432 != 0 {
		goto ip
	}
	jU = aj | 4194304
iq:
	bZ = jU
	goto z
bt:
	jV = ak & 4194304
	if uint32(jS) < 2139095041 {
		goto bu
	}
	if jV != 0 {
		goto bu
	}
	q6 = *(*int32)(unsafe.Add(a, uint64(N)))
	*(*int32)(unsafe.Add(a, uint64(N))) = q6 | 1
	if l&33554432 != 0 {
		goto ir
	}
	jW = ak | 4194304
is:
	bZ = jW
	goto z
ip:
	jU = 2143289344
	goto iq
bu:
	if 2139095041 <= uint32(gk) {
		goto it
	}
	if jV == 0 {
		goto iu
	}
iv:
	if l&33554432 != 0 {
		goto iw
	}
	jY = ak | 4194304
ix:
	bZ = jY
	goto z
ir:
	jW = 2143289344
	goto is
it:
	if jT == 0 {
		goto iy
	}
iz:
	if l&33554432 != 0 {
		goto iA
	}
	jX = aj | 4194304
iB:
	bZ = jX
	goto z
iy:
	q7 = *(*int32)(unsafe.Add(a, uint64(N)))
	*(*int32)(unsafe.Add(a, uint64(N))) = q7 | 1
	goto iz
iA:
	jX = 2143289344
	goto iB
iu:
	q8 = *(*int32)(unsafe.Add(a, uint64(N)))
	*(*int32)(unsafe.Add(a, uint64(N))) = q8 | 1
	goto iv
iw:
	jY = 2143289344
	goto ix
im:
	jZ = aj
	goto io
in:
	bZ = ak
	goto z
ih:
	j2 = al & 4194304
	if uint32(gl) < 2139095041 {
		goto bv
	}
	if j2 != 0 {
		goto bv
	}
	rb = *(*int32)(unsafe.Add(a, uint64(O)))
	*(*int32)(unsafe.Add(a, uint64(O))) = rb | 1
	if l&33554432 != 0 {
		goto iC
	}
	j3 = al | 4194304
iD:
	b0 = j3
	goto y
bv:
	j4 = am & 4194304
	if uint32(j1) < 2139095041 {
		goto bw
	}
	if j4 != 0 {
		goto bw
	}
	rc = *(*int32)(unsafe.Add(a, uint64(O)))
	*(*int32)(unsafe.Add(a, uint64(O))) = rc | 1
	if l&33554432 != 0 {
		goto iE
	}
	j5 = am | 4194304
iF:
	b0 = j5
	goto y
iC:
	j3 = 2143289344
	goto iD
bw:
	if 2139095041 <= uint32(gl) {
		goto iG
	}
	if j4 == 0 {
		goto iH
	}
iI:
	if l&33554432 != 0 {
		goto iJ
	}
	j7 = am | 4194304
iK:
	b0 = j7
	goto y
iE:
	j5 = 2143289344
	goto iF
iG:
	if j2 == 0 {
		goto iL
	}
iM:
	if l&33554432 != 0 {
		goto iN
	}
	j6 = al | 4194304
iO:
	b0 = j6
	goto y
iL:
	rd = *(*int32)(unsafe.Add(a, uint64(O)))
	*(*int32)(unsafe.Add(a, uint64(O))) = rd | 1
	goto iM
iN:
	j6 = 2143289344
	goto iO
iH:
	re = *(*int32)(unsafe.Add(a, uint64(O)))
	*(*int32)(unsafe.Add(a, uint64(O))) = re | 1
	goto iI
iJ:
	j7 = 2143289344
	goto iK
ii:
	j8 = al
	goto ik
ij:
	b0 = am
	goto y
bp:
	if j9 != 0 {
		goto iP
	}
	kf = i
iQ:
	if 2139095040 < uint32(kb) {
		goto iR
	}
	kg = i
iS:
	bn = kg
	bo = k
	goto ib
h7:
	kd = k
	goto h8
h9:
	ke = kc
	goto ia
iP:
	kf = -8388608
	goto iQ
iR:
	kg = kf
	goto iS
ic:
	kj = an & 4194304
	if uint32(gm) < 2139095041 {
		goto bx
	}
	if kj != 0 {
		goto bx
	}
	rh = *(*int32)(unsafe.Add(a, uint64(P)))
	*(*int32)(unsafe.Add(a, uint64(P))) = rh | 1
	if l&33554432 != 0 {
		goto iT
	}
	kk = an | 4194304
iU:
	b1 = kk
	goto x
bx:
	kl = ao & 4194304
	if uint32(ki) < 2139095041 {
		goto by
	}
	if kl != 0 {
		goto by
	}
	ri = *(*int32)(unsafe.Add(a, uint64(P)))
	*(*int32)(unsafe.Add(a, uint64(P))) = ri | 1
	if l&33554432 != 0 {
		goto iV
	}
	km = ao | 4194304
iW:
	b1 = km
	goto x
iT:
	kk = 2143289344
	goto iU
by:
	if 2139095041 <= uint32(gm) {
		goto iX
	}
	if kl == 0 {
		goto iY
	}
iZ:
	if l&33554432 != 0 {
		goto i0
	}
	ko = ao | 4194304
i1:
	b1 = ko
	goto x
iV:
	km = 2143289344
	goto iW
iX:
	if kj == 0 {
		goto i2
	}
i3:
	if l&33554432 != 0 {
		goto i4
	}
	kn = an | 4194304
i5:
	b1 = kn
	goto x
i2:
	rj = *(*int32)(unsafe.Add(a, uint64(P)))
	*(*int32)(unsafe.Add(a, uint64(P))) = rj | 1
	goto i3
i4:
	kn = 2143289344
	goto i5
iY:
	rk = *(*int32)(unsafe.Add(a, uint64(P)))
	*(*int32)(unsafe.Add(a, uint64(P))) = rk | 1
	goto iZ
i0:
	ko = 2143289344
	goto i1
id:
	kp = an
	goto ig
ie:
	b1 = ao
	goto x
bn:
	if kq != 0 {
		goto i6
	}
	kw = i
i7:
	if 2139095040 < uint32(ks) {
		goto i8
	}
	kx = i
i9:
	bp = kx
	bq = k
	goto h2
hY:
	ku = k
	goto hZ
h0:
	kv = kt
	goto h1
i6:
	kw = 2139095040
	goto i7
i8:
	kx = kw
	goto i9
h3:
	kA = ap & 4194304
	if uint32(gn) < 2139095041 {
		goto bz
	}
	if kA != 0 {
		goto bz
	}
	rn = *(*int32)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(Q))) = rn | 1
	if l&33554432 != 0 {
		goto ja
	}
	kB = ap | 4194304
jb:
	b2 = kB
	goto w
bz:
	kC = aq & 4194304
	if uint32(kz) < 2139095041 {
		goto bA
	}
	if kC != 0 {
		goto bA
	}
	ro = *(*int32)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(Q))) = ro | 1
	if l&33554432 != 0 {
		goto jc
	}
	kD = aq | 4194304
jd:
	b2 = kD
	goto w
ja:
	kB = 2143289344
	goto jb
bA:
	if 2139095041 <= uint32(gn) {
		goto je
	}
	if kC == 0 {
		goto jf
	}
jg:
	if l&33554432 != 0 {
		goto jh
	}
	kF = aq | 4194304
ji:
	b2 = kF
	goto w
jc:
	kD = 2143289344
	goto jd
je:
	if kA == 0 {
		goto jj
	}
jk:
	if l&33554432 != 0 {
		goto jl
	}
	kE = ap | 4194304
jm:
	b2 = kE
	goto w
jj:
	rp = *(*int32)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(Q))) = rp | 1
	goto jk
jl:
	kE = 2143289344
	goto jm
jf:
	rq = *(*int32)(unsafe.Add(a, uint64(Q)))
	*(*int32)(unsafe.Add(a, uint64(Q))) = rq | 1
	goto jg
jh:
	kF = 2143289344
	goto ji
h4:
	kG = ap
	goto h6
h5:
	b2 = aq
	goto w
hP:
	m.StepsLeft = d - 1
	ty = Fn17029(m, o, j, n, g+12)
	a = m.M
	d = m.StepsLeft
	aK = ty ^ int64(-9223372036854775807-1)
	goto h
hO:
	n0 = j & 2251799813685248
	n1 = 9223372036854775807
	n2 = j & n1
	if uint64(o&n1) < 9218868437227405313 {
		goto bB
	}
	if o&2251799813685248 == 0 {
		goto bB
	}
	n3 = 9218868437227405312
	if n0 == 0 {
		goto jn
	}
	n4 = o
jo:
	if uint64(n2) < 9218868437227405313 {
		goto jp
	}
	n5 = n4
jq:
	bJ = j
	bK = n5
jr:
	U = g + 12
	if n&16777216 == 0 {
		az = bK
		aA = bJ
		goto aw
	}
	if bK&9218868437227405312 != 0 {
		d6 = bK
		goto bC
	}
	if bK&4503599627370495 == 0 {
		d6 = bK
		goto bC
	}
	rM = *(*int32)(unsafe.Add(a, uint64(U)))
	*(*int32)(unsafe.Add(a, uint64(U))) = rM | 128
	d6 = bK & int64(-9223372036854775807-1)
bC:
	if bJ&9218868437227405312 != 0 {
		az = d6
		aA = bJ
		goto aw
	}
	if bJ&4503599627370495 == 0 {
		az = d6
		aA = bJ
		goto aw
	}
	rN = *(*int32)(unsafe.Add(a, uint64(U)))
	*(*int32)(unsafe.Add(a, uint64(U))) = rN | 128
	az = d6
	aA = bJ & int64(-9223372036854775807-1)
aw:
	n8 = 9223372036854775807
	n9 = aA & n8
	he = az & n8
	if base.B2i32(uint64(n9) < 9218868437227405313)&base.B2i32(uint64(he) <= 9218868437227405312) == 0 {
		goto js
	}
	pz = base.F64_reinterpret_i64(aA)
	pA = base.F64_reinterpret_i64(az)
	if base.F64_gt(pz, pA) != 0 {
		goto jt
	}
	if base.F64_lt(pz, pA) != 0 {
		goto ju
	}
	og = az | aA
jv:
	cu = og
A:
	aK = cu
	goto h
hN:
	nJ = j & 2251799813685248
	nK = 9223372036854775807
	nL = j & nK
	if uint64(o&nK) < 9218868437227405313 {
		goto bD
	}
	if o&2251799813685248 == 0 {
		goto bD
	}
	nM = -4503599627370496
	if nJ == 0 {
		goto jw
	}
	nN = o
jx:
	if uint64(nL) < 9218868437227405313 {
		goto jy
	}
	nO = nN
jz:
	bH = j
	bI = nO
jA:
	T = g + 12
	if n&16777216 == 0 {
		ax = bI
		ay = bH
		goto ax
	}
	if bI&9218868437227405312 != 0 {
		d5 = bI
		goto bE
	}
	if bI&4503599627370495 == 0 {
		d5 = bI
		goto bE
	}
	rG = *(*int32)(unsafe.Add(a, uint64(T)))
	*(*int32)(unsafe.Add(a, uint64(T))) = rG | 128
	d5 = bI & int64(-9223372036854775807-1)
bE:
	if bH&9218868437227405312 != 0 {
		ax = d5
		ay = bH
		goto ax
	}
	if bH&4503599627370495 == 0 {
		ax = d5
		ay = bH
		goto ax
	}
	rH = *(*int32)(unsafe.Add(a, uint64(T)))
	*(*int32)(unsafe.Add(a, uint64(T))) = rH | 128
	ax = d5
	ay = bH & int64(-9223372036854775807-1)
ax:
	nR = 9223372036854775807
	nS = ay & nR
	hd = ax & nR
	if base.B2i32(uint64(nS) < 9218868437227405313)&base.B2i32(uint64(hd) <= 9218868437227405312) == 0 {
		goto jB
	}
	px = base.F64_reinterpret_i64(ax)
	py = base.F64_reinterpret_i64(ay)
	if base.F64_gt(px, py) != 0 {
		goto jC
	}
	if base.F64_lt(px, py) != 0 {
		goto jD
	}
	nZ = ax & ay
jE:
	ct = nZ
B:
	aK = ct
	goto h
hM:
	S = g + 12
	if n&16777216 == 0 {
		av = o
		aw = j
		goto ay
	}
	if o&9218868437227405312 != 0 {
		d4 = o
		goto bF
	}
	if o&4503599627370495 == 0 {
		d4 = o
		goto bF
	}
	rA = *(*int32)(unsafe.Add(a, uint64(S)))
	*(*int32)(unsafe.Add(a, uint64(S))) = rA | 128
	d4 = o & int64(-9223372036854775807-1)
bF:
	if j&9218868437227405312 != 0 {
		av = d4
		aw = j
		goto ay
	}
	if j&4503599627370495 == 0 {
		av = d4
		aw = j
		goto ay
	}
	rB = *(*int32)(unsafe.Add(a, uint64(S)))
	*(*int32)(unsafe.Add(a, uint64(S))) = rB | 128
	av = d4
	aw = j & int64(-9223372036854775807-1)
ay:
	nA = 9223372036854775807
	nB = aw & nA
	hc = av & nA
	if base.B2i32(uint64(nB) < 9218868437227405313)&base.B2i32(uint64(hc) <= 9218868437227405312) == 0 {
		goto jF
	}
	pv = base.F64_reinterpret_i64(aw)
	pw = base.F64_reinterpret_i64(av)
	if base.F64_gt(pv, pw) != 0 {
		goto jG
	}
	if base.F64_lt(pv, pw) != 0 {
		goto jH
	}
	nI = av | aw
jI:
	cs = nI
C:
	aK = cs
	goto h
hL:
	R = g + 12
	if n&16777216 == 0 {
		at = o
		au = j
		goto az
	}
	if o&9218868437227405312 != 0 {
		d3 = o
		goto bG
	}
	if o&4503599627370495 == 0 {
		d3 = o
		goto bG
	}
	ru = *(*int32)(unsafe.Add(a, uint64(R)))
	*(*int32)(unsafe.Add(a, uint64(R))) = ru | 128
	d3 = o & int64(-9223372036854775807-1)
bG:
	if j&9218868437227405312 != 0 {
		at = d3
		au = j
		goto az
	}
	if j&4503599627370495 == 0 {
		at = d3
		au = j
		goto az
	}
	rv = *(*int32)(unsafe.Add(a, uint64(R)))
	*(*int32)(unsafe.Add(a, uint64(R))) = rv | 128
	at = d3
	au = j & int64(-9223372036854775807-1)
az:
	nr = 9223372036854775807
	ns = au & nr
	hb = at & nr
	if base.B2i32(uint64(ns) < 9218868437227405313)&base.B2i32(uint64(hb) <= 9218868437227405312) == 0 {
		goto jJ
	}
	pt = base.F64_reinterpret_i64(at)
	pu = base.F64_reinterpret_i64(au)
	if base.F64_gt(pt, pu) != 0 {
		goto jK
	}
	if base.F64_lt(pt, pu) != 0 {
		goto jL
	}
	nz = at & au
jM:
	cr = nz
D:
	aK = cr
	goto h
hK:
	m.StepsLeft = d - 1
	tx = Fn17028(m, o, j, n, g+12)
	a = m.M
	d = m.StepsLeft
	aK = tx
	goto h
hJ:
	m.StepsLeft = d - 1
	tw = Fn17027(m, o, j, n, g+12)
	a = m.M
	d = m.StepsLeft
	aK = tw
	goto h
hI:
	m.StepsLeft = d - 1
	tv = Fn17030(m, o, j, n, g+12)
	a = m.M
	d = m.StepsLeft
	aK = tv
	goto h
jJ:
	nt = at & 2251799813685248
	if uint64(hb) < 9218868437227405313 {
		goto bH
	}
	if nt != 0 {
		goto bH
	}
	rw = *(*int32)(unsafe.Add(a, uint64(R)))
	*(*int32)(unsafe.Add(a, uint64(R))) = rw | 1
	if n&33554432 != 0 {
		goto jN
	}
	nu = at | 2251799813685248
jO:
	cr = nu
	goto D
bH:
	nv = au & 2251799813685248
	if uint64(ns) < 9218868437227405313 {
		goto bI
	}
	if nv != 0 {
		goto bI
	}
	rx = *(*int32)(unsafe.Add(a, uint64(R)))
	*(*int32)(unsafe.Add(a, uint64(R))) = rx | 1
	if n&33554432 != 0 {
		goto jP
	}
	nw = au | 2251799813685248
jQ:
	cr = nw
	goto D
jN:
	nu = 9221120237041090560
	goto jO
bI:
	if 9218868437227405313 <= uint64(hb) {
		goto jR
	}
	if nv == 0 {
		goto jS
	}
jT:
	if n&33554432 != 0 {
		goto jU
	}
	ny = au | 2251799813685248
jV:
	cr = ny
	goto D
jP:
	nw = 9221120237041090560
	goto jQ
jR:
	if nt == 0 {
		goto jW
	}
jX:
	if n&33554432 != 0 {
		goto jY
	}
	nx = at | 2251799813685248
jZ:
	cr = nx
	goto D
jW:
	ry = *(*int32)(unsafe.Add(a, uint64(R)))
	*(*int32)(unsafe.Add(a, uint64(R))) = ry | 1
	goto jX
jY:
	nx = 9221120237041090560
	goto jZ
jS:
	rz = *(*int32)(unsafe.Add(a, uint64(R)))
	*(*int32)(unsafe.Add(a, uint64(R))) = rz | 1
	goto jT
jU:
	ny = 9221120237041090560
	goto jV
jK:
	nz = at
	goto jM
jL:
	cr = au
	goto D
jF:
	nC = av & 2251799813685248
	if uint64(hc) < 9218868437227405313 {
		goto bJ
	}
	if nC != 0 {
		goto bJ
	}
	rC = *(*int32)(unsafe.Add(a, uint64(S)))
	*(*int32)(unsafe.Add(a, uint64(S))) = rC | 1
	if n&33554432 != 0 {
		goto j0
	}
	nD = av | 2251799813685248
j1:
	cs = nD
	goto C
bJ:
	nE = aw & 2251799813685248
	if uint64(nB) < 9218868437227405313 {
		goto bK
	}
	if nE != 0 {
		goto bK
	}
	rD = *(*int32)(unsafe.Add(a, uint64(S)))
	*(*int32)(unsafe.Add(a, uint64(S))) = rD | 1
	if n&33554432 != 0 {
		goto j2
	}
	nF = aw | 2251799813685248
j3:
	cs = nF
	goto C
j0:
	nD = 9221120237041090560
	goto j1
bK:
	if 9218868437227405313 <= uint64(hc) {
		goto j4
	}
	if nE == 0 {
		goto j5
	}
j6:
	if n&33554432 != 0 {
		goto j7
	}
	nH = aw | 2251799813685248
j8:
	cs = nH
	goto C
j2:
	nF = 9221120237041090560
	goto j3
j4:
	if nC == 0 {
		goto j9
	}
ka:
	if n&33554432 != 0 {
		goto kb
	}
	nG = av | 2251799813685248
kc:
	cs = nG
	goto C
j9:
	rE = *(*int32)(unsafe.Add(a, uint64(S)))
	*(*int32)(unsafe.Add(a, uint64(S))) = rE | 1
	goto ka
kb:
	nG = 9221120237041090560
	goto kc
j5:
	rF = *(*int32)(unsafe.Add(a, uint64(S)))
	*(*int32)(unsafe.Add(a, uint64(S))) = rF | 1
	goto j6
j7:
	nH = 9221120237041090560
	goto j8
jG:
	nI = av
	goto jI
jH:
	cs = aw
	goto C
bD:
	if nJ != 0 {
		goto kd
	}
	nP = j
ke:
	if 9218868437227405312 < uint64(nL) {
		goto kf
	}
	nQ = j
kg:
	bH = nQ
	bI = o
	goto jA
jw:
	nN = nM
	goto jx
jy:
	nO = nM
	goto jz
kd:
	nP = -4503599627370496
	goto ke
kf:
	nQ = nP
	goto kg
jB:
	nT = ax & 2251799813685248
	if uint64(hd) < 9218868437227405313 {
		goto bL
	}
	if nT != 0 {
		goto bL
	}
	rI = *(*int32)(unsafe.Add(a, uint64(T)))
	*(*int32)(unsafe.Add(a, uint64(T))) = rI | 1
	if n&33554432 != 0 {
		goto kh
	}
	nU = ax | 2251799813685248
ki:
	ct = nU
	goto B
bL:
	nV = ay & 2251799813685248
	if uint64(nS) < 9218868437227405313 {
		goto bM
	}
	if nV != 0 {
		goto bM
	}
	rJ = *(*int32)(unsafe.Add(a, uint64(T)))
	*(*int32)(unsafe.Add(a, uint64(T))) = rJ | 1
	if n&33554432 != 0 {
		goto kj
	}
	nW = ay | 2251799813685248
kk:
	ct = nW
	goto B
kh:
	nU = 9221120237041090560
	goto ki
bM:
	if 9218868437227405313 <= uint64(hd) {
		goto kl
	}
	if nV == 0 {
		goto km
	}
kn:
	if n&33554432 != 0 {
		goto ko
	}
	nY = ay | 2251799813685248
kp:
	ct = nY
	goto B
kj:
	nW = 9221120237041090560
	goto kk
kl:
	if nT == 0 {
		goto kq
	}
kr:
	if n&33554432 != 0 {
		goto ks
	}
	nX = ax | 2251799813685248
kt:
	ct = nX
	goto B
kq:
	rK = *(*int32)(unsafe.Add(a, uint64(T)))
	*(*int32)(unsafe.Add(a, uint64(T))) = rK | 1
	goto kr
ks:
	nX = 9221120237041090560
	goto kt
km:
	rL = *(*int32)(unsafe.Add(a, uint64(T)))
	*(*int32)(unsafe.Add(a, uint64(T))) = rL | 1
	goto kn
ko:
	nY = 9221120237041090560
	goto kp
jC:
	nZ = ax
	goto jE
jD:
	ct = ay
	goto B
bB:
	if n0 != 0 {
		goto ku
	}
	n6 = j
kv:
	if 9218868437227405312 < uint64(n2) {
		goto kw
	}
	n7 = j
kx:
	bJ = n7
	bK = o
	goto jr
jn:
	n4 = n3
	goto jo
jp:
	n5 = n3
	goto jq
ku:
	n6 = 9218868437227405312
	goto kv
kw:
	n7 = n6
	goto kx
js:
	oa = az & 2251799813685248
	if uint64(he) < 9218868437227405313 {
		goto bN
	}
	if oa != 0 {
		goto bN
	}
	rO = *(*int32)(unsafe.Add(a, uint64(U)))
	*(*int32)(unsafe.Add(a, uint64(U))) = rO | 1
	if n&33554432 != 0 {
		goto ky
	}
	ob = az | 2251799813685248
kz:
	cu = ob
	goto A
bN:
	oc = aA & 2251799813685248
	if uint64(n9) < 9218868437227405313 {
		goto bO
	}
	if oc != 0 {
		goto bO
	}
	rP = *(*int32)(unsafe.Add(a, uint64(U)))
	*(*int32)(unsafe.Add(a, uint64(U))) = rP | 1
	if n&33554432 != 0 {
		goto kA
	}
	od = aA | 2251799813685248
kB:
	cu = od
	goto A
ky:
	ob = 9221120237041090560
	goto kz
bO:
	if 9218868437227405313 <= uint64(he) {
		goto kC
	}
	if oc == 0 {
		goto kD
	}
kE:
	if n&33554432 != 0 {
		goto kF
	}
	of = aA | 2251799813685248
kG:
	cu = of
	goto A
kA:
	od = 9221120237041090560
	goto kB
kC:
	if oa == 0 {
		goto kH
	}
kI:
	if n&33554432 != 0 {
		goto kJ
	}
	oe = az | 2251799813685248
kK:
	cu = oe
	goto A
kH:
	rQ = *(*int32)(unsafe.Add(a, uint64(U)))
	*(*int32)(unsafe.Add(a, uint64(U))) = rQ | 1
	goto kI
kJ:
	oe = 9221120237041090560
	goto kK
kD:
	rR = *(*int32)(unsafe.Add(a, uint64(U)))
	*(*int32)(unsafe.Add(a, uint64(U))) = rR | 1
	goto kE
kF:
	of = 9221120237041090560
	goto kG
jt:
	og = az
	goto jv
ju:
	cu = aA
	goto A
gT:
	rW = 2
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aL)+2)) = uint8(rW)
	rX = 0
	*(*uint16)(unsafe.Add(a, uint64(aL))) = uint16(rX)
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	d9 = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(d9) >= m.MaxMem || !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d9)+16)) = base.I64_extend_i32_u(l2)
	*(*int32)(unsafe.Add(a, uint64(d9)+8)) = 3
	goto g5
g0:
	aV = 1
	goto k
gZ:
	gt = 0
	aV = base.B2i32(base.B2i32(gq != gt)^base.B2i32(b3 < gt)|gr == gt)
	goto k
gY:
	gs = 0
	aV = base.B2i32(base.B2i32(gq != gs)^base.B2i32(b3 < gs) == gs)
	goto k
gX:
	kK = 0
	aV = base.B2i32(gr == kK) & base.B2i32(kJ != kK)
	goto k
gW:
	aV = int32(uint32(gq) >> 28)
	goto k
gV:
	aV = int32(uint32(b3) >> 31)
	goto k
gU:
	aV = int32(uint32(kJ) >> 29)
	goto k
g1:
	c2 = 5
	goto g2
g3:
	oi = -1
	goto g4
fB:
	kN = 128
	oj = 0
	kO = base.B2i32(ef&9218868437227405312 == oj) & base.B2i32(ef&4503599627370495 != oj)
	if kO != 0 {
		goto kL
	}
	kP = 0
kM:
	ok = 0
	kQ = base.B2i32(cv&9218868437227405312 == ok) & base.B2i32(cv&4503599627370495 != ok)
	if kQ != 0 {
		goto kN
	}
	kR = kP
kO:
	if kO != 0 {
		goto kP
	}
	ol = ef
kQ:
	if kQ != 0 {
		goto kR
	}
	om = cv
kS:
	br = kR
	fy = om
	fz = ol
	goto fC
kL:
	kP = kN
	goto kM
kN:
	kR = kN
	goto kO
kP:
	ol = ef & int64(-9223372036854775807-1)
	goto kQ
kR:
	om = cv & int64(-9223372036854775807-1)
	goto kS
fD:
	if jm != 0 {
		goto bP
	}
	if base.B2i32(fz&2251799813685248 == 0)&base.B2i32(9218868437227405313 <= uint64(op)) != 0 {
		goto bP
	}
	kS = 805306368
	if uint64(oo) < 9218868437227405313 {
		ac = br
		ad = kS
		goto c
	}
	if fy&2251799813685248 != 0 {
		ac = br
		ad = kS
		goto c
	}
bP:
	ac = br | 1
	ad = 805306368
	goto c
fE:
	ac = br
	ad = 536870912
	goto c
fx:
	kT = 128
	gu = 0
	kU = base.B2i32(c3&2139095040 == gu) & base.B2i32(c3&8388607 != gu)
	if kU != 0 {
		goto kT
	}
	kV = gu
kU:
	kW = 0
	kX = base.B2i32(b4&2139095040 == kW) & base.B2i32(b4&8388607 != kW)
	if kX != 0 {
		goto kV
	}
	kY = kV
kW:
	if kX != 0 {
		goto kX
	}
	kZ = b4
kY:
	if kU != 0 {
		goto kZ
	}
	k0 = c3
k0:
	bs = kY
	eX = k0
	eY = kZ
	goto fy
kT:
	kV = kT
	goto kU
kV:
	kY = kT
	goto kW
kX:
	kZ = b4 & -2147483648
	goto kY
kZ:
	k0 = c3 & -2147483648
	goto k0
fz:
	if jm != 0 {
		goto bQ
	}
	if base.B2i32(eX&4194304 == 0)&base.B2i32(2139095041 <= uint32(k3)) != 0 {
		goto bQ
	}
	k4 = 805306368
	if uint32(k2) < 2139095041 {
		ac = bs
		ad = k4
		goto c
	}
	if eY&4194304 != 0 {
		ac = bs
		ad = k4
		goto c
	}
bQ:
	ac = bs | 1
	ad = 805306368
	goto c
fA:
	ac = bs
	ad = 536870912
	goto c
b:
	em = ei + base.I64_extend_i32_u(f4)<<4
	if guarded && uint64(em) >= m.MaxMem || !guarded && uint64(em)|(m.MemSize.Load()-uint64(em+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(em)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(em))) = ag
	en = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(en) >= m.MaxMem || !guarded && uint64(en)|(m.MemSize.Load()-uint64(en+276)) >= 1<<48 {
		panic(oob{})
	}
	sb = *(*int32)(unsafe.Add(a, uint64(en)+272))
	sc = *(*int32)(unsafe.Add(a, uint64(b)+44))
	*(*int32)(unsafe.Add(a, uint64(en)+272)) = sb | sc
	lr = eM
	goto fw
fv:
	m.StepsLeft = d - 1
	tG = Fn17009(m, r, int32(uint32(B)>>22)&3, 0, B, b+44)
	a = m.M
	d = m.StepsLeft
	ag = tG
	goto b
fu:
	m.StepsLeft = d - 1
	tF = Fn17009(m, r, int32(uint32(B)>>22)&3, 1, B, b+44)
	a = m.M
	d = m.StepsLeft
	ag = tF
	goto b
ft:
	m.StepsLeft = d - 1
	tE = Fn17009(m, r, 4, 0, B, b+44)
	a = m.M
	d = m.StepsLeft
	ag = tE
	goto b
fs:
	m.StepsLeft = d - 1
	tD = Fn17009(m, r, 3, 0, B, b+44)
	a = m.M
	d = m.StepsLeft
	ag = tD
	goto b
fr:
	m.StepsLeft = d - 1
	tC = Fn17009(m, r, 2, 0, B, b+44)
	a = m.M
	d = m.StepsLeft
	ag = tC
	goto b
fq:
	m.StepsLeft = d - 1
	tB = Fn17009(m, r, 1, 0, B, b+44)
	a = m.M
	d = m.StepsLeft
	ag = tB
	goto b
fp:
	lq = 0
	m.StepsLeft = d - 1
	tA = Fn17009(m, r, lq, lq, B, b+44)
	a = m.M
	d = m.StepsLeft
	ag = tA
	goto b
fo:
	cw = b + 44
	gv = 0
	if B&16777216 == gv {
		t = r
		goto aA
	}
	if r&9218868437227405312 != 0 {
		t = r
		goto aA
	}
	if r&4503599627370495 == 0 {
		t = r
		goto aA
	}
	r8 = *(*int32)(unsafe.Add(a, uint64(cw)))
	*(*int32)(unsafe.Add(a, uint64(cw))) = r8 | 128
	t = r & int64(-9223372036854775807-1)
aA:
	hf = t & 9223372036854775807
	if 9218868437227405312 < uint64(hf) {
		goto k1
	}
	if hf == 0 {
		bd = t
		aW = gv
		goto l
	}
	if t < 0 {
		goto k2
	}
	if hf == 9218868437227405312 {
		bd = t
		aW = gv
		goto l
	}
	k6 = (int32(uint32(B)>>22) ^ 2) & 3
	k7 = int32(base.Ui32(int32(4)) >> (uint(k6) % 32))
	bc = base.I64_reinterpret_f64(base.F64_sqrt(base.F64_reinterpret_i64(t)))
	ej = bc & 4503599627370495
	if bc&9218868437227405312 == 0 {
		goto k3
	}
	hg = ej | 4503599627370496
k4:
	hh = int64(uint64(hg) >> (uint(base.I64_ctz(hg)) % 64))
	if uint64(hh) <= 134217727 {
		goto k5
	}
	k9 = 1
	if k7&k9 == 0 {
		goto bR
	}
	bd = bc
	aW = k9
l:
	sa = *(*int32)(unsafe.Add(a, uint64(cw)))
	li = base.I32_rotl(aW, int32(24))
	lj = 4
	lk = 251662080
	ll = int32(uint32(li)>>(uint(lj)%32))&lk | li&lk<<(uint(lj)%32)
	lm = 2
	ln = 855651072
	lo = int32(uint32(ll)>>(uint(lm)%32))&ln | ll&ln<<(uint(lm)%32)
	lp = 1
	*(*int32)(unsafe.Add(a, uint64(cw))) = sa | int32(uint32(int32(uint32(lo)>>(uint(lp)%32))&1342177280|lo&1409286144<<(uint(lp)%32))>>27)
	oC = bd
k6:
	ag = oC
	goto b
fn:
	ag = r ^ int64(-9223372036854775807-1)
	goto b
fm:
	ag = r & 9223372036854775807
	goto b
k1:
	if t&2251799813685248 == 0 {
		goto k7
	}
k8:
	if B&33554432 != 0 {
		goto k9
	}
	oq = t | 2251799813685248
la:
	oC = oq
	goto k6
k7:
	r9 = *(*int32)(unsafe.Add(a, uint64(cw)))
	*(*int32)(unsafe.Add(a, uint64(cw))) = r9 | 1
	goto k8
k9:
	oq = 9221120237041090560
	goto la
k2:
	bd = 9221120237041090560
	aW = 16
	goto l
bR:
	ov = int64(uint64(bc)>>52) & 2047
	if ov == 0 {
		goto lb
	}
	hj = ej<<10 | 4611686018427387904
	lc = base.I32_wrap_i64(ov) - 1023
lc:
	ow = 4503599627370495
	hk = t & ow
	if uint64(t) <= uint64(ow) {
		goto ld
	}
	ek = hk<<10 | 4611686018427387904
	lf = base.I32_wrap_i64(int64(uint64(t)>>52)) - 1023
le:
	hl = hj & 4294967295
	hm = 32
	hn = int64(uint64(hj) >> (uint(hm) % 64))
	ox = hl * hn
	oy = 8589934590
	oz = hl * hl
	oA = ox<<1&oy + int64(uint64(oz)>>(uint(hm)%64))
	oB = int64(uint64(ox)>>31)&oy + hn*hn + int64(uint64(oA)>>(uint(hm)%64))
	lg = 1
	lh = lf - lc<<(uint(lg)%32)
	c4 = lh + 62
	if c4 == 0 {
		goto lf
	}
	if 127 < uint32(c4) {
		goto lg
	}
	if 64 <= uint32(c4) {
		goto lh
	}
	el = int64(uint64(ek) >> (uint(base.I64_extend_i32_u(2-lh)) % 64))
	fA = ek << (uint(base.I64_extend_i32_u(c4)) % 64)
aB:
	if uint64(oB) <= uint64(el) {
		goto li
	}
	gw = lg
lj:
	gx = 1
	if int32(base.Ui32(int32(8))>>(uint(k6)%32))&gx != 0 {
		goto lk
	}
	bd = bc - base.I64_extend_i32_u(gw)
	aW = gx
	goto l
k3:
	hg = ej
	goto k4
k5:
	or = hh * hh
	os = t & 4503599627370495
	ot = 4503599627370496
	if uint64(t) < uint64(ot) {
		goto ll
	}
	hi = os | ot
lm:
	ou = int64(uint64(hi) >> (uint(base.I64_ctz(hi)) % 64))
	k8 = base.B2i32(or != ou)
	if or == ou {
		goto ln
	}
	if k7&1 == 0 {
		goto bR
	}
	bd = bc
	aW = k8
	goto l
ll:
	hi = os
	goto lm
ln:
	bd = bc
	aW = k8
	goto l
lb:
	la = 63
	lb = base.I32_wrap_i64(base.I64_clz(ej)) + la
	hj = ej << (uint(base.I64_extend_i32_u(lb)) % 64)
	lc = -1012 - lb&la
	goto lc
ld:
	ld = 63
	le = base.I32_wrap_i64(base.I64_clz(hk)) + ld
	ek = hk << (uint(base.I64_extend_i32_u(le)) % 64)
	lf = -1012 - le&ld
	goto le
lf:
	el = 0
	fA = ek
	goto aB
lg:
	el = 0
	fA = 0
	goto aB
lh:
	el = ek << (uint(base.I64_extend_i32_u(c4&63)) % 64)
	fA = 0
	goto aB
li:
	gw = base.B2i32(el == oB) & base.B2i32(uint64(fA) < uint64(oz&4294967295|oA<<32))
	goto lj
lk:
	bd = base.I64_extend_i32_u(gw^1) + bc
	aW = gx
	goto l
a:
	eu = eq + base.I64_extend_i32_u(f4)<<4
	if guarded && uint64(eu) >= m.MaxMem || !guarded && uint64(eu)|(m.MemSize.Load()-uint64(eu+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eu)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(eu))) = base.I64_extend_i32_u(ae)
	ev = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(ev) >= m.MaxMem || !guarded && uint64(ev)|(m.MemSize.Load()-uint64(ev+276)) >= 1<<48 {
		panic(oob{})
	}
	sn = *(*int32)(unsafe.Add(a, uint64(ev)+272))
	so = *(*int32)(unsafe.Add(a, uint64(b)+44))
	*(*int32)(unsafe.Add(a, uint64(ev)+272)) = sn | so
	lR = eM
	goto fk
fj:
	m.StepsLeft = d - 1
	sm = Fn17002(m, q, int32(uint32(C)>>22)&3, 0, C, b+44)
	a = m.M
	d = m.StepsLeft
	ae = sm
	goto a
fi:
	m.StepsLeft = d - 1
	sl = Fn17002(m, q, int32(uint32(C)>>22)&3, 1, C, b+44)
	a = m.M
	d = m.StepsLeft
	ae = sl
	goto a
fh:
	m.StepsLeft = d - 1
	sk = Fn17002(m, q, 4, 0, C, b+44)
	a = m.M
	d = m.StepsLeft
	ae = sk
	goto a
fg:
	m.StepsLeft = d - 1
	sj = Fn17002(m, q, 3, 0, C, b+44)
	a = m.M
	d = m.StepsLeft
	ae = sj
	goto a
ff:
	m.StepsLeft = d - 1
	si = Fn17002(m, q, 2, 0, C, b+44)
	a = m.M
	d = m.StepsLeft
	ae = si
	goto a
fe:
	m.StepsLeft = d - 1
	sh = Fn17002(m, q, 1, 0, C, b+44)
	a = m.M
	d = m.StepsLeft
	ae = sh
	goto a
fd:
	lQ = 0
	m.StepsLeft = d - 1
	sg = Fn17002(m, q, lQ, lQ, C, b+44)
	a = m.M
	d = m.StepsLeft
	ae = sg
	goto a
fc:
	cx = b + 44
	gy = 0
	if C&16777216 == gy {
		s = q
		goto aC
	}
	if q&2139095040 != 0 {
		s = q
		goto aC
	}
	if q&8388607 == 0 {
		s = q
		goto aC
	}
	sd = *(*int32)(unsafe.Add(a, uint64(cx)))
	*(*int32)(unsafe.Add(a, uint64(cx))) = sd | 128
	s = q & -2147483648
aC:
	gz = s & 2147483647
	if 2139095040 < uint32(gz) {
		goto lo
	}
	if gz == 0 {
		aY = s
		aZ = gy
		goto m
	}
	if s < 0 {
		goto lp
	}
	if gz == 2139095040 {
		aY = s
		aZ = gy
		goto m
	}
	lt = (int32(uint32(C)>>22) ^ 2) & 3
	lu = int32(base.Ui32(int32(4)) >> (uint(lt) % 32))
	aX = base.I32_reinterpret_f32(base.F32_sqrt(base.F32_reinterpret_i32(s)))
	er = base.I64_extend_i32_u(aX & 8388607)
	if aX&2139095040 != 0 {
		goto lq
	}
	ho = er
lr:
	hp = int64(uint64(ho) >> (uint(base.I64_ctz(ho)) % 64))
	if uint64(hp) <= 4095 {
		goto ls
	}
	lw = 1
	if lu&lw == 0 {
		goto bS
	}
	aY = aX
	aZ = lw
m:
	sf = *(*int32)(unsafe.Add(a, uint64(cx)))
	lH = base.I32_rotl(aZ, int32(24))
	lI = 4
	lJ = 251662080
	lK = int32(uint32(lH)>>(uint(lI)%32))&lJ | lH&lJ<<(uint(lI)%32)
	lL = 2
	lM = 855651072
	lN = int32(uint32(lK)>>(uint(lL)%32))&lM | lK&lM<<(uint(lL)%32)
	lO = 1
	*(*int32)(unsafe.Add(a, uint64(cx))) = sf | int32(uint32(int32(uint32(lN)>>(uint(lO)%32))&1342177280|lN&1409286144<<(uint(lO)%32))>>27)
	lP = aY
lt:
	ae = lP
	goto a
fb:
	ae = q ^ -2147483648
	goto a
fa:
	ae = q & 2147483647
	goto a
lo:
	if s&4194304 == 0 {
		goto lu
	}
lv:
	if C&33554432 != 0 {
		goto lw
	}
	ls = s | 4194304
lx:
	lP = ls
	goto lt
lu:
	se = *(*int32)(unsafe.Add(a, uint64(cx)))
	*(*int32)(unsafe.Add(a, uint64(cx))) = se | 1
	goto lv
lw:
	ls = 2143289344
	goto lx
lp:
	aY = 2143289344
	aZ = 16
	goto m
bS:
	lx = int32(uint32(aX)>>23) & 255
	if lx == 0 {
		goto ly
	}
	hr = er<<39 | 4611686018427387904
	lA = lx - 127
lz:
	lB = 8388607
	hs = base.I64_extend_i32_u(s & lB)
	if uint32(s) <= uint32(lB) {
		goto lA
	}
	es = hs<<39 | 4611686018427387904
	lE = int32(uint32(s)>>23) - 127
lB:
	ht = hr & 4294967295
	hu = 32
	hv = int64(uint64(hr) >> (uint(hu) % 64))
	oG = ht * hv
	oH = 8589934590
	oI = ht * ht
	oJ = oG<<1&oH + int64(uint64(oI)>>(uint(hu)%64))
	oK = int64(uint64(oG)>>31)&oH + hv*hv + int64(uint64(oJ)>>(uint(hu)%64))
	lF = 1
	lG = lE - lA<<(uint(lF)%32)
	c5 = lG + 62
	if c5 == 0 {
		goto lC
	}
	if 127 < uint32(c5) {
		goto lD
	}
	if 64 <= uint32(c5) {
		goto lE
	}
	et = int64(uint64(es) >> (uint(base.I64_extend_i32_u(2-lG)) % 64))
	fB = es << (uint(base.I64_extend_i32_u(c5)) % 64)
aD:
	if uint64(oK) <= uint64(et) {
		goto lF
	}
	gA = lF
lG:
	gB = 1
	if int32(base.Ui32(int32(8))>>(uint(lt)%32))&gB != 0 {
		goto lH
	}
	aY = aX - gA
	aZ = gB
	goto m
lq:
	ho = er | 8388608
	goto lr
ls:
	oD = hp * hp
	oE = base.I64_extend_i32_u(s & 8388607)
	if uint32(s) < 8388608 {
		goto lI
	}
	hq = oE | 8388608
lJ:
	oF = int64(uint64(hq) >> (uint(base.I64_ctz(hq)) % 64))
	lv = base.B2i32(oD != oF)
	if oD == oF {
		goto lK
	}
	if lu&1 == 0 {
		goto bS
	}
	aY = aX
	aZ = lv
	goto m
lI:
	hq = oE
	goto lJ
lK:
	aY = aX
	aZ = lv
	goto m
ly:
	ly = 63
	lz = base.I32_wrap_i64(base.I64_clz(er)) + ly
	hr = er << (uint(base.I64_extend_i32_u(lz)) % 64)
	lA = -87 - lz&ly
	goto lz
lA:
	lC = 63
	lD = base.I32_wrap_i64(base.I64_clz(hs)) + lC
	es = hs << (uint(base.I64_extend_i32_u(lD)) % 64)
	lE = -87 - lD&lC
	goto lB
lC:
	et = 0
	fB = es
	goto aD
lD:
	et = 0
	fB = 0
	goto aD
lE:
	et = es << (uint(base.I64_extend_i32_u(c5&63)) % 64)
	fB = 0
	goto aD
lF:
	gA = base.B2i32(et == oK) & base.B2i32(uint64(fB) < uint64(oI&4294967295|oJ<<32))
	goto lG
lH:
	aY = gA ^ 1 + aX
	aZ = gB
	goto m
e7:
	oL = 9221120237041090560
	goto e8
eT:
	c7 = -32768
	goto eU
eV:
	lS = 0
	if base.B2i32(e0 == lS)&base.B2i32(ah&2251799813685248 != 0) == lS {
		goto lL
	}
lM:
	if h&33554432 != 0 {
		bu = h
		bv = 32256
		goto n
	}
	if 0 <= ah {
		goto lN
	}
	lT = -512
lO:
	bu = h
	bv = base.I32_wrap_i64(int64(uint64(ah)>>42))&511 | lT
	goto n
lL:
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = c6
	if e0 != 0 {
		bu = h
		bv = c7
		goto n
	}
	goto lM
lN:
	lT = 32256
	goto lO
eW:
	if e0 == 0 {
		bu = h
		bv = c7 | 31744
		goto n
	}
	*(*int32)(unsafe.Add(a, uint64(b)+44)) = c6
	bu = h
	bv = c7 | 32767
	goto n
eX:
	lV = 63
	lW = base.I32_wrap_i64(base.I64_clz(hx)) + lV
	bM = hx << (uint(base.I64_extend_i32_u(lW)) % 64)
	bt = -1012 - lW&lV
	goto eY
eZ:
	c8 = -32768
	goto e0
E:
	ss = base.B2i32(2047 < uint64(bN))
	if 2047 < uint64(bN) {
		goto lP
	}
	lY = 15
lQ:
	gC = lY + bt
	if base.B2i32(e0 != lX)&1 != 0 {
		goto lR
	}
	if 30 < uint32(gC) {
		goto lS
	}
lT:
	if fC != 0 {
		goto lU
	}
lV:
	e2 = base.I32_wrap_i64(int64(uint64(bN)>>(uint(base.I64_extend_i32_u(ss))%64)))&1023 | gC<<10 | c8
	goto aj
W:
	bN = ex + 1
	goto E
lW:
	if a0&base.B2i32(fC != 0) == 0 {
		bN = ex
		goto E
	}
	goto W
lX:
	if (a0|base.B2i32(fC == 0))&1 == 0 {
		goto W
	}
	bN = ex
	goto E
lY:
	if 2251799813685248 < uint64(fC) {
		goto W
	}
	if bM&9007199254740991 == 6755399441055744 {
		goto W
	}
	bN = ex
	goto E
e1:
	fC = bM & 4503599627370495
	ex = int64(uint64(bM) >> 52)
	oM = base.I64_extend_i32_u(aO)
	switch base.I32_wrap_i64(oM&3) - 1 {
	case 0:
		goto lX
	case 1:
		goto lW
	case 2:
		bN = ex
		goto E
	default:
		goto lY
	}
e2:
	fD = base.I64_extend_i32_u(base.B2i32(bM != 0))
	goto e3
lP:
	lY = 16
	goto lQ
X:
	e2 = e1 | c8
	goto aj
aE:
	e1 = 31744
	goto X
lU:
	sv = *(*int32)(unsafe.Add(a, uint64(be)))
	*(*int32)(unsafe.Add(a, uint64(be))) = sv | 16
	goto lV
lS:
	su = *(*int32)(unsafe.Add(a, uint64(be)))
	*(*int32)(unsafe.Add(a, uint64(be))) = su | 20
	gD = 31743
	switch base.I32_wrap_i64(oM&3) - 1 {
	case 0:
		goto lZ
	case 1:
		goto l0
	case 2:
		e1 = gD
		goto X
	default:
		goto aE
	}
lR:
	if uint32(gC) <= 31 {
		goto lT
	}
	st = *(*int32)(unsafe.Add(a, uint64(be)))
	*(*int32)(unsafe.Add(a, uint64(be))) = st | 1
	e2 = c8 | 32767
	goto aj
lZ:
	if a0&1 == 0 {
		goto aE
	}
	e1 = gD
	goto X
l0:
	if a0&1 == 0 {
		e1 = gD
		goto X
	}
	goto aE
O:
	ez = ey + 1
	goto N
e6:
	if (base.B2i32(fE == 0)|(a0^-1))&1 != 0 {
		ez = ey
		goto N
	}
	goto O
e5:
	if (a0|base.B2i32(fE == 0))&1 == 0 {
		goto O
	}
	ez = ey
	goto N
dd:
	sB = *(*int32)(unsafe.Add(a, uint64(V)))
	*(*int32)(unsafe.Add(a, uint64(V))) = sB | 1
	eD = 0
	goto L
l1:
	hz = base.I64_extend_i32_u(D & 8388607)
	l6 = int32(uint32(D)>>23) & 255
	if l6 == 0 {
		goto l2
	}
	fG = hz<<39 | 4611686018427387904
	gH = l6 - 127
l3:
	c9 = gH + l3
	if 64 <= c9 {
		goto l4
	}
	if c9 <= 61 {
		goto l5
	}
	eC = 2
	fH = fG << (uint(base.I64_extend_i32_u((gH+2)&63)) % 64)
	bf = 0
bT:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(4))&7) - 1 {
	case 0:
		goto l6
	case 1:
		goto l7
	case 2, 4:
		b6 = 0
		goto F
	case 3:
		goto l8
	default:
	}
	if uint64(bf) <= uint64(eC) {
		goto l9
	}
	b6 = 1
F:
	fI = fH + base.I64_extend_i32_u(b6)
	if l4&1 == 0 {
		hA = oR
		goto bU
	}
	if 0 <= D {
		hA = cB
		goto bU
	}
	if fI != 0 {
		goto bV
	}
	hA = cB
bU:
	if uint64(hA) < uint64(fI) {
		goto bV
	}
	if bf != 0 {
		goto ma
	}
mb:
	if D < 0 {
		goto mc
	}
	oV = fI
md:
	eD = oV & cB
	goto L
de:
	hy = -1
	l5 = 25
	if cN<<(uint(l5)%32)>>(uint(l5)%32) < 0 {
		goto me
	}
	cB = hy<<(uint(base.I64_extend_i32_u(cN))%64) ^ hy
mf:
	if 0 <= D {
		goto mg
	}
	oQ = 0
mh:
	oR = base.I64_extend_i32_u(int32(uint32(D)>>31)) + int64(uint64(cB)>>1)
	if l4&1 != 0 {
		goto mi
	}
	fF = oR
mj:
	if gG != 2139095040 {
		goto l1
	}
	sC = *(*int32)(unsafe.Add(a, uint64(V)))
	*(*int32)(unsafe.Add(a, uint64(V))) = sC | 1
	oS = fF
	goto df
me:
	cB = hy
	goto mf
mg:
	oQ = cB
	goto mh
mi:
	fF = oQ
	goto mj
l2:
	l7 = 63
	l8 = base.I32_wrap_i64(base.I64_clz(hz)) + l7
	fG = hz << (uint(base.I64_extend_i32_u(l8)) % 64)
	gH = -87 - l8&l7
	goto l3
l4:
	sD = *(*int32)(unsafe.Add(a, uint64(V)))
	*(*int32)(unsafe.Add(a, uint64(V))) = sD | 1
	eD = fF
	goto L
l5:
	if !(c9 < -1) {
		oT = base.I64_extend_i32_u(62 - c9)
		oU = -1
		eC = int64(1) << (uint(base.I64_extend_i32_u(61-c9)) % 64)
		fH = int64(uint64(fG) >> (uint(oT) % 64))
		bf = fG & (oU<<(uint(oT)%64) ^ oU)
		goto bT
	}
	eC = 2
	fH = oP
	bf = 1
	goto bT
l9:
	b6 = base.I32_wrap_i64(fH) & base.B2i32(bf == eC)
	goto F
l8:
	b6 = base.B2i32(uint64(eC) <= uint64(bf))
	goto F
l7:
	b6 = base.B2i32(D < 0) & base.B2i32(bf != 0)
	goto F
l6:
	b6 = base.B2i32(0 <= D) & base.B2i32(bf != 0)
	goto F
ma:
	sF = *(*int32)(unsafe.Add(a, uint64(V)))
	*(*int32)(unsafe.Add(a, uint64(V))) = sF | 16
	goto mb
bV:
	sE = *(*int32)(unsafe.Add(a, uint64(V)))
	*(*int32)(unsafe.Add(a, uint64(V))) = sE | 1
	eD = fF
	goto L
mc:
	oV = 0 - fI
	goto md
da:
	if guarded && uint64(c+base.I64_extend_i32_u(f)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(f)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(f)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(f)<<3))) = oW
	tH = *(*int64)(unsafe.Add(a, uint64(l1)))
	cC = tH
	goto db
c7:
	sJ = *(*int32)(unsafe.Add(a, uint64(W)))
	*(*int32)(unsafe.Add(a, uint64(W))) = sJ | 1
	eF = 0
	goto K
mk:
	hC = base.I64_extend_i32_u(E & 8388607)
	mc = int32(uint32(E)>>23) & 255
	if mc == 0 {
		goto ml
	}
	fK = hC<<39 | 4611686018427387904
	gJ = mc - 127
mm:
	da = gJ + l9
	if 64 <= da {
		goto mn
	}
	if da <= 61 {
		goto mo
	}
	eE = 2
	fL = fK << (uint(base.I64_extend_i32_u((gJ+2)&63)) % 64)
	bg = 0
bW:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(cI)&7) - 1 {
	case 0:
		goto mp
	case 1:
		goto mq
	case 2, 4:
		b8 = 0
		goto G
	case 3:
		goto mr
	default:
	}
	if uint64(bg) <= uint64(eE) {
		goto ms
	}
	b8 = 1
G:
	fM = fL + base.I64_extend_i32_u(b8)
	if ma&1 == 0 {
		hD = oZ
		goto bX
	}
	if 0 <= E {
		hD = cD
		goto bX
	}
	if fM != 0 {
		goto bY
	}
	hD = cD
bX:
	if uint64(hD) < uint64(fM) {
		goto bY
	}
	if bg != 0 {
		goto mt
	}
mu:
	if E < 0 {
		goto mv
	}
	o3 = fM
mw:
	eF = o3 & cD
	goto K
c8:
	hB = -1
	mb = 25
	if cL<<(uint(mb)%32)>>(uint(mb)%32) < 0 {
		goto mx
	}
	cD = hB<<(uint(base.I64_extend_i32_u(cL))%64) ^ hB
my:
	if 0 <= E {
		goto mz
	}
	oY = 0
mA:
	oZ = base.I64_extend_i32_u(int32(uint32(E)>>31)) + int64(uint64(cD)>>1)
	if ma&1 != 0 {
		goto mB
	}
	fJ = oZ
mC:
	if gI != 2139095040 {
		goto mk
	}
	sK = *(*int32)(unsafe.Add(a, uint64(W)))
	*(*int32)(unsafe.Add(a, uint64(W))) = sK | 1
	o0 = fJ
	goto c9
mx:
	cD = hB
	goto my
mz:
	oY = cD
	goto mA
mB:
	fJ = oY
	goto mC
ml:
	md = 63
	me = base.I32_wrap_i64(base.I64_clz(hC)) + md
	fK = hC << (uint(base.I64_extend_i32_u(me)) % 64)
	gJ = -87 - me&md
	goto mm
mn:
	sL = *(*int32)(unsafe.Add(a, uint64(W)))
	*(*int32)(unsafe.Add(a, uint64(W))) = sL | 1
	eF = fJ
	goto K
mo:
	if !(da < -1) {
		o1 = base.I64_extend_i32_u(62 - da)
		o2 = -1
		eE = int64(1) << (uint(base.I64_extend_i32_u(61-da)) % 64)
		fL = int64(uint64(fK) >> (uint(o1) % 64))
		bg = fK & (o2<<(uint(o1)%64) ^ o2)
		goto bW
	}
	eE = 2
	fL = oX
	bg = 1
	goto bW
ms:
	b8 = base.I32_wrap_i64(fL) & base.B2i32(bg == eE)
	goto G
mr:
	b8 = base.B2i32(uint64(eE) <= uint64(bg))
	goto G
mq:
	b8 = base.B2i32(E < 0) & base.B2i32(bg != 0)
	goto G
mp:
	b8 = base.B2i32(0 <= E) & base.B2i32(bg != 0)
	goto G
mt:
	sN = *(*int32)(unsafe.Add(a, uint64(W)))
	*(*int32)(unsafe.Add(a, uint64(W))) = sN | 16
	goto mu
bY:
	sM = *(*int32)(unsafe.Add(a, uint64(W)))
	*(*int32)(unsafe.Add(a, uint64(W))) = sM | 1
	eF = fJ
	goto K
mv:
	o3 = 0 - fM
	goto mw
c4:
	if guarded && uint64(c+base.I64_extend_i32_u(f)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(f)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(f)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(f)<<3))) = o4
	tI = *(*int64)(unsafe.Add(a, uint64(l1)))
	cE = tI
	goto c5
c1:
	mf = 1073741824
	goto c2
cg:
	sX = *(*int32)(unsafe.Add(a, uint64(X)))
	*(*int32)(unsafe.Add(a, uint64(X))) = sX | 1
	eL = 0
	goto J
mD:
	hF = base.I64_extend_i32_u(F & 8388607)
	mk = int32(uint32(F)>>23) & 255
	if mk == 0 {
		goto mE
	}
	fO = hF<<39 | 4611686018427387904
	mn = mk - 127
mF:
	ca = mn + eN
	if 64 <= ca {
		goto mG
	}
	if ca <= 61 {
		goto mH
	}
	eK = 2
	fP = fO << (uint(base.I64_extend_i32_u((ca+2)&63)) % 64)
	bh = 0
bZ:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(int32(3))&7) - 1 {
	case 0:
		goto mI
	case 1:
		goto mJ
	case 2, 4:
		cb = 0
		goto H
	case 3:
		goto mK
	default:
	}
	if uint64(bh) <= uint64(eK) {
		goto mL
	}
	cb = 1
H:
	fQ = fP + base.I64_extend_i32_u(cb)
	if mi&1 == 0 {
		hG = o9
		goto b0
	}
	if 0 <= F {
		hG = cF
		goto b0
	}
	if fQ != 0 {
		goto b1
	}
	hG = cF
b0:
	if uint64(hG) < uint64(fQ) {
		goto b1
	}
	if bh != 0 {
		goto mM
	}
mN:
	if F < 0 {
		goto mO
	}
	pd = fQ
mP:
	eL = pd & cF
	goto J
ch:
	hE = -1
	mj = 25
	if cH<<(uint(mj)%32)>>(uint(mj)%32) < 0 {
		goto mQ
	}
	cF = hE<<(uint(base.I64_extend_i32_u(cH))%64) ^ hE
mR:
	if 0 <= F {
		goto mS
	}
	o8 = 0
mT:
	o9 = base.I64_extend_i32_u(int32(uint32(F)>>31)) + int64(uint64(cF)>>1)
	if mi&1 != 0 {
		goto mU
	}
	fN = o9
mV:
	if gK != 2139095040 {
		goto mD
	}
	sY = *(*int32)(unsafe.Add(a, uint64(X)))
	*(*int32)(unsafe.Add(a, uint64(X))) = sY | 1
	pa = fN
	goto ci
mQ:
	cF = hE
	goto mR
mS:
	o8 = cF
	goto mT
mU:
	fN = o8
	goto mV
mE:
	ml = 63
	mm = base.I32_wrap_i64(base.I64_clz(hF)) + ml
	fO = hF << (uint(base.I64_extend_i32_u(mm)) % 64)
	mn = -87 - mm&ml
	goto mF
mG:
	sZ = *(*int32)(unsafe.Add(a, uint64(X)))
	*(*int32)(unsafe.Add(a, uint64(X))) = sZ | 1
	eL = fN
	goto J
mH:
	if !(ca < -1) {
		pb = base.I64_extend_i32_u(62 - ca)
		pc = -1
		eK = int64(1) << (uint(base.I64_extend_i32_u(61-ca)) % 64)
		fP = int64(uint64(fO) >> (uint(pb) % 64))
		bh = fO & (pc<<(uint(pb)%64) ^ pc)
		goto bZ
	}
	eK = 2
	fP = o7
	bh = 1
	goto bZ
mL:
	cb = base.I32_wrap_i64(fP) & base.B2i32(bh == eK)
	goto H
mK:
	cb = base.B2i32(uint64(eK) <= uint64(bh))
	goto H
mJ:
	cb = base.B2i32(F < 0) & base.B2i32(bh != 0)
	goto H
mI:
	cb = base.B2i32(0 <= F) & base.B2i32(bh != 0)
	goto H
mM:
	s1 = *(*int32)(unsafe.Add(a, uint64(X)))
	*(*int32)(unsafe.Add(a, uint64(X))) = s1 | 16
	goto mN
b1:
	s0 = *(*int32)(unsafe.Add(a, uint64(X)))
	*(*int32)(unsafe.Add(a, uint64(X))) = s0 | 1
	eL = fN
	goto J
mO:
	pd = 0 - fQ
	goto mP
cd:
	if guarded && uint64(w+base.I64_extend_i32_u(bO)<<3) >= m.MaxMem || !guarded && uint64(w+base.I64_extend_i32_u(bO)<<3)|(m.MemSize.Load()-uint64(w+base.I64_extend_i32_u(bO)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w+base.I64_extend_i32_u(bO)<<3))) = pe
	tJ = *(*int64)(unsafe.Add(a, uint64(l1)))
	cG = tJ
	goto ce
}
func Fn16998(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64, l9 int32, l10 int64, l11 int32, l12 int64) {
	b := m.M
	var T, a4, a5, z, bU, cW, an, cX, cY, cZ, c0, c1, U, bV, c2, aF int32
	var a6, C, aQ, c3, D, c4, c5, c6, c7, c8, iu, c9, da, db, iv, dc int32
	var dd, de, iw, a7, aG, aH, ix, df, dg, dh, iy, di, dj, dk, iz, iA int32
	var iB, a8, iC, dl, dm, dn, iD, iE, do, dp, dq, iF, iG, dr, iH, ds int32
	var iI, i, V, dt, aR, du, a9, ba, iJ, iK, dv, dw, dx, dy, iL, iM int32
	var dz, dA, dB, dC, iN, dD, dE, dF, dG, dH, f, dI, aS, bb, bc, iO int32
	var iP, dJ, dK, dL, dM, iQ, iR, dN, dO, dP, dQ, iS, dR, dS, dT, dU int32
	var dV, g, aT, dW, ao, bd, ap, iT, dX, dY, dZ, d0, iU, iV, d1, d2 int32
	var d3, d4, iW, d5, d6, d7, d8, d9, iX, h, A, W, ea, bW, eb, j int32
	var be, X, bX, ec, aI, ed, ee, ef, eg, eh, k, bY, ei, l, bf, Y int32
	var bZ, ej, aJ, ek, el, em, en, eo, n, Z, ep, b0, eq, o, bg, aa int32
	var b1, er, aK, es, et, eu, ev, ew, p, ex, b2, q, bh, ab, b3, ey int32
	var aL, ez, eA, eB, eC, eD, r, ac, eE, b4, eF, s, ad, ae, b5, eG int32
	var aM, eH, eI, eJ, eK, eL, t, b6, eM, u, af, ag, b7, eN, aN, eO int32
	var eP, eQ, eR, eS, v, b8, eT, w, bi, ah, eU, eV, eW, eX, eY, ai int32
	var b9, eZ, aO, x, bj, bk int32
	var y, c, B, e0, E, e1, aq, ca, cb, aj, e2, e3, e4, e5, e6, e7 int64
	var ar, e8, F, e9, as, cc, cd, bl, fa, fb, fc, fd, fe, ff, fg, ce int64
	var fh, bm, fi, bn, fj, fk, cf, cg, ch, fl, bo, fm, fn, aP, fo, ci int64
	var G, fp, cj, at, ck, cl, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz int64
	var fA, bp, cm, fB, fC, bq, fD, fE, br, fF, fG, fH, bs, fI, fJ, fK int64
	var fL, a, fM, ak, fN, bt, H, fO, fP, al, bu, au, cn, co, fQ, fR int64
	var bv, fS, fT, bw, fU, fV, fW, fX, bx, cp, fY, by, fZ, f0, f1, f2 int64
	var f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, bz, gd, ge, aU, bA, I int64
	var gf, aV, bB, av, cq, cr, gg, gh, cs, ct, cu, gi, bC, gj, gk, gl int64
	var cv, gm, bD, gn, bE, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, aW int64
	var bF, J, gz, gA, aX, bG, aw, cw, cx, gB, gC, cy, cz, cA, gD, bH int64
	var gE, gF, gG, cB, gH, bI, gI, bJ, gJ, gK, gL, gM, gN, gO, gP, gQ int64
	var gR, gS, aY, K, gT, aZ, ax, cC, cD, gU, gV, cE, cF, cG, gW, bK int64
	var gX, gY, gZ, cH, g0, bL, g1, bM, g2, g3, g4, g5, g6, g7, g8, g9 int64
	var ha, am, hb, hc, hd, bN, L, cI, he, hf, a0, ay, cJ, hg, hh, hi int64
	var hj, hk, hl, hm, hn, ho, bO, N, cK, hp, hq, a1, az, cL, hr, hs int64
	var ht, hu, hv, hw, hx, hy, hz, hA, bP, O, cM, hB, hC, a2, aA, cN int64
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, bQ, P, cO, hM, hN, hO, a3 int64
	var aB, cP, hP, hQ, hR, hS, hT, hU, hV, hW, hX, bR, Q, cQ, hY, hZ int64
	var aC, cR, h0, h1, h2, h3, h4, h5, h6, h7, h8, bS, R, cS, h9, ia int64
	var aD, cT, ib, ic, id, ie, ig, ih, ii, ij, ik, bT, S, cU, il, im int64
	var aE, cV, in, io, ip, iq, ir, is, it, d, e int64
	T = l9 & 1
	if T != 0 {
		goto t
	}
	y = l4
u:
	if T != 0 {
		goto v
	}
	c = l3
w:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(l1)&3) - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	if T != 0 {
		goto z
	}
	B = l5
A:
	e0 = base.I64_extend8_s(B)
	a4 = l11 & 1
	if a4 != 0 {
		goto B
	}
	E = B & 255
C:
	e1 = base.I64_extend8_s(c)
	if a4 != 0 {
		goto D
	}
	aq = c & 255
E:
	if a4 != 0 {
		goto F
	}
	ca = 0
G:
	if a4 != 0 {
		goto H
	}
	cb = 0
I:
	a5 = base.I32_wrap_i64(B)
	z = base.I32_extend8_s(a5)
	bU = base.I32_wrap_i64(l7)
	cW = base.I32_wrap_i64(l3)
	an = base.I32_wrap_i64(c)
	aj = base.I64_extend_i32_u(l2)
	switch base.I32_wrap_i64(aj&15) - 1 {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	case 3:
		goto M
	case 4:
		goto N
	case 5:
		goto O
	case 6:
		goto P
	case 7:
		goto Q
	case 8, 9, 10:
		goto o
	case 11:
		goto R
	default:
	}
	A = base.I32_wrap_i64(E + aq)
n:
	if T != 0 {
		goto S
	}
	am = l6
T:
	W = l11 & 1
	ea = 0
	if uint64(l10) < 2 {
		k = ea
		goto g
	}
	hb = 16
	bW = base.I32_wrap_i64(int64(uint64(l7) >> (uint(hb) % 64)))
	eb = base.I32_wrap_i64(int64(uint64(l3) >> (uint(hb) % 64)))
	hc = int64(uint64(B) >> 8)
	j = base.I32_extend8_s(base.I32_wrap_i64(hc))
	hd = base.I64_extend_i32_s(j)
	bN = hc | am<<56
	if W != 0 {
		goto U
	}
	L = bN & 255
V:
	if W != 0 {
		goto W
	}
	cI = 0
X:
	he = int64(uint64(c) >> 8)
	be = base.I32_wrap_i64(he)
	hf = base.I64_extend8_s(base.I64_extend_i32_u(be))
	a0 = he | y<<56
	if W != 0 {
		goto Y
	}
	ay = a0 & 255
Z:
	if W != 0 {
		goto aa
	}
	cJ = 0
ab:
	switch base.I32_wrap_i64(aj&15) - 1 {
	case 0:
		goto ac
	case 1:
		goto ad
	case 2:
		goto ae
	case 3:
		goto af
	case 4:
		goto ag
	case 5:
		goto ah
	case 6:
		goto ai
	case 7:
		goto aj
	case 8, 9, 10:
		goto o
	case 11:
		goto ak
	default:
	}
	k = base.I32_wrap_i64(L + ay)
g:
	if uint64(l10) < 3 {
		n = ea
		goto h
	}
	hm = 32
	bY = base.I32_wrap_i64(int64(uint64(l7) >> (uint(hm) % 64)))
	ei = base.I32_wrap_i64(int64(uint64(l3) >> (uint(hm) % 64)))
	hn = int64(uint64(B) >> 16)
	l = base.I32_extend8_s(base.I32_wrap_i64(hn))
	ho = base.I64_extend_i32_s(l)
	bO = hn | am<<48
	if W != 0 {
		goto al
	}
	N = bO & 255
am:
	if W != 0 {
		goto an
	}
	cK = 0
ao:
	hp = int64(uint64(c) >> 16)
	bf = base.I32_wrap_i64(hp)
	hq = base.I64_extend8_s(base.I64_extend_i32_u(bf))
	a1 = hp | y<<48
	if W != 0 {
		goto ap
	}
	az = a1 & 255
aq:
	if W != 0 {
		goto ar
	}
	cL = 0
as:
	switch base.I32_wrap_i64(aj&15) - 1 {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	case 5:
		goto ay
	case 6:
		goto az
	case 7:
		goto aA
	case 8, 9, 10:
		goto o
	case 11:
		goto aB
	default:
	}
	n = base.I32_wrap_i64(N + az)
h:
	Z = l11 & 1
	ep = 0
	if uint64(l10) < 4 {
		p = ep
		goto i
	}
	hx = 16
	hy = 48
	b0 = base.I32_wrap_i64(l8<<(uint(hx)%64) | int64(uint64(l7)>>(uint(hy)%64)))
	eq = base.I32_wrap_i64(l4<<(uint(hx)%64) | int64(uint64(l3)>>(uint(hy)%64)))
	hz = int64(uint64(B) >> 24)
	o = base.I32_extend8_s(base.I32_wrap_i64(hz))
	hA = base.I64_extend_i32_s(o)
	bP = hz | am<<40
	if Z != 0 {
		goto aC
	}
	O = bP & 255
aD:
	if Z != 0 {
		goto aE
	}
	cM = 0
aF:
	hB = int64(uint64(c) >> 24)
	bg = base.I32_wrap_i64(hB)
	hC = base.I64_extend8_s(base.I64_extend_i32_u(bg))
	a2 = hB | y<<40
	if Z != 0 {
		goto aG
	}
	aA = a2 & 255
aH:
	if Z != 0 {
		goto aI
	}
	cN = 0
aJ:
	switch base.I32_wrap_i64(aj&15) - 1 {
	case 0:
		goto aK
	case 1:
		goto aL
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8, 9, 10:
		goto o
	case 11:
		goto aS
	default:
	}
	p = base.I32_wrap_i64(aA + O)
i:
	if uint64(l10) < 5 {
		r = ep
		goto j
	}
	ex = base.I32_wrap_i64(l4)
	b2 = base.I32_wrap_i64(l8)
	hJ = 32
	hK = int64(uint64(B) >> (uint(hJ) % 64))
	q = base.I32_extend8_s(base.I32_wrap_i64(hK))
	hL = base.I64_extend_i32_s(q)
	bQ = hK | am<<(uint(hJ)%64)
	if Z != 0 {
		goto aT
	}
	P = bQ & 255
aU:
	if Z != 0 {
		goto aV
	}
	cO = 0
aW:
	hM = 32
	hN = int64(uint64(c) >> (uint(hM) % 64))
	bh = base.I32_wrap_i64(hN)
	hO = base.I64_extend8_s(base.I64_extend_i32_u(bh))
	a3 = hN | y<<(uint(hM)%64)
	if Z != 0 {
		goto aX
	}
	aB = a3 & 255
aY:
	if Z != 0 {
		goto aZ
	}
	cP = 0
a0:
	switch base.I32_wrap_i64(aj&15) - 1 {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto a3
	case 3:
		goto a4
	case 4:
		goto a5
	case 5:
		goto a6
	case 6:
		goto a7
	case 7:
		goto a8
	case 8, 9, 10:
		goto o
	case 11:
		goto a9
	default:
	}
	r = base.I32_wrap_i64(aB + P)
j:
	ac = l11 & 1
	eE = 0
	if uint64(l10) < 6 {
		t = eE
		goto k
	}
	hV = 16
	b4 = base.I32_wrap_i64(int64(uint64(l8) >> (uint(hV) % 64)))
	eF = base.I32_wrap_i64(int64(uint64(l4) >> (uint(hV) % 64)))
	hW = int64(uint64(B) >> 40)
	s = base.I32_extend8_s(base.I32_wrap_i64(hW))
	hX = base.I64_extend_i32_s(s)
	bR = hW | am<<24
	if ac != 0 {
		goto ba
	}
	Q = bR & 255
bb:
	if ac != 0 {
		goto bc
	}
	cQ = 0
bd:
	hY = y<<24 | int64(uint64(c)>>40)
	ad = base.I32_wrap_i64(hY)
	hZ = base.I64_extend8_s(base.I64_extend_i32_u(ad))
	if ac != 0 {
		goto be
	}
	aC = hY & 255
bf:
	if ac != 0 {
		goto bg
	}
	cR = 0
bh:
	switch base.I32_wrap_i64(aj&15) - 1 {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	case 3:
		goto bl
	case 4:
		goto bm
	case 5:
		goto bn
	case 6:
		goto bo
	case 7:
		goto bp
	case 8, 9, 10:
		goto o
	case 11:
		goto bq
	default:
	}
	t = base.I32_wrap_i64(aC + Q)
k:
	if uint64(l10) < 7 {
		v = eE
		goto l
	}
	h6 = 32
	b6 = base.I32_wrap_i64(int64(uint64(l8) >> (uint(h6) % 64)))
	eM = base.I32_wrap_i64(int64(uint64(l4) >> (uint(h6) % 64)))
	h7 = int64(uint64(B) >> 48)
	u = base.I32_extend8_s(base.I32_wrap_i64(h7))
	h8 = base.I64_extend_i32_s(u)
	bS = h7 | am<<16
	if ac != 0 {
		goto br
	}
	R = bS & 255
bs:
	if ac != 0 {
		goto bt
	}
	cS = 0
bu:
	h9 = y<<16 | int64(uint64(c)>>48)
	af = base.I32_wrap_i64(h9)
	ia = base.I64_extend8_s(base.I64_extend_i32_u(af))
	if ac != 0 {
		goto bv
	}
	aD = h9 & 255
bw:
	if ac != 0 {
		goto bx
	}
	cT = 0
by:
	switch base.I32_wrap_i64(aj&15) - 1 {
	case 0:
		goto bz
	case 1:
		goto bA
	case 2:
		goto bB
	case 3:
		goto bC
	case 4:
		goto bD
	case 5:
		goto bE
	case 6:
		goto bF
	case 7:
		goto bG
	case 8, 9, 10:
		goto o
	case 11:
		goto bH
	default:
	}
	v = base.I32_wrap_i64(aD + R)
l:
	if uint64(l10) < 8 {
		x = 0
		goto m
	}
	ii = 48
	b8 = base.I32_wrap_i64(int64(uint64(l8) >> (uint(ii) % 64)))
	eT = base.I32_wrap_i64(int64(uint64(l4) >> (uint(ii) % 64)))
	ij = int64(uint64(B) >> 56)
	w = base.I32_extend8_s(base.I32_wrap_i64(ij))
	ik = base.I64_extend_i32_s(w)
	bT = ij | am<<8
	bi = l11 & 1
	if bi != 0 {
		goto bI
	}
	S = bT & 255
bJ:
	if bi != 0 {
		goto bK
	}
	cU = 0
bL:
	il = y<<8 | int64(uint64(c)>>56)
	ah = base.I32_wrap_i64(il)
	im = base.I64_extend8_s(base.I64_extend_i32_u(ah))
	if bi != 0 {
		goto bM
	}
	aE = il & 255
bN:
	if bi != 0 {
		goto bO
	}
	cV = 0
bP:
	switch base.I32_wrap_i64(aj&15) - 1 {
	case 0:
		goto bQ
	case 1:
		goto bR
	case 2:
		goto bS
	case 3:
		goto bT
	case 4:
		goto bU
	case 5:
		goto bV
	case 6:
		goto bW
	case 7:
		goto bX
	case 8, 9, 10:
		goto o
	case 11:
		goto bY
	default:
	}
	x = base.I32_wrap_i64(S + aE)
m:
	bj = 65535
	bk = 16
	it = 32
	d = base.I64_extend_i32_u(r&bj|t<<(uint(bk)%32)) | base.I64_extend_i32_u(v&bj|x<<(uint(bk)%32))<<(uint(it)%64)
	e = base.I64_extend_i32_u(A&bj|k<<(uint(bk)%32)) | base.I64_extend_i32_u(n&bj|p<<(uint(bk)%32))<<(uint(it)%64)
a:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0))) = e
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(b, uint64(l0)+8)) = d
	return
t:
	y = 0
	goto u
v:
	c = l4
	goto w
bY:
	ai = ah & 255
	b9 = 0
	if w < b9 {
		goto bZ
	}
	eZ = b9
b0:
	aO = 31
	x = ai&(b9-w&1) ^ eZ ^ ai<<1&(w<<30>>(uint(aO)%32)) ^ ai<<2&(w<<29>>(uint(aO)%32)) ^ ai<<3&(w<<28>>(uint(aO)%32)) ^ ai<<4&(w<<27>>(uint(aO)%32)) ^ ai<<5&(w<<26>>(uint(aO)%32)) ^ ai<<6&(w<<25>>(uint(aO)%32))
	goto m
o:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if T != 0 {
		goto b1
	}
	bz = l6
b2:
	V = l11 & 1
	dt = 0
	if uint64(l10) < 2 {
		f = dt
		goto c
	}
	gd = 32
	aR = base.I32_wrap_i64(int64(uint64(l7) >> (uint(gd) % 64)))
	du = base.I32_wrap_i64(int64(uint64(l3) >> (uint(gd) % 64)))
	ge = int64(uint64(ar) >> 16)
	a9 = base.I32_wrap_i64(ge)
	aU = base.I64_extend16_s(base.I64_extend_i32_u(a9))
	bA = ge | bz<<48
	if V != 0 {
		goto b3
	}
	I = bA & 65535
b4:
	gf = int64(uint64(c) >> 16)
	ba = base.I32_wrap_i64(gf)
	aV = base.I64_extend16_s(base.I64_extend_i32_u(ba))
	bB = gf | y<<48
	if V != 0 {
		goto b5
	}
	av = bB & 65535
b6:
	if V != 0 {
		goto b7
	}
	cq = 0
b8:
	if V != 0 {
		goto b9
	}
	cr = 0
ca:
	switch base.I32_wrap_i64(bl&15) - 1 {
	case 0:
		goto cb
	case 1:
		goto cc
	case 2:
		goto cd
	case 3:
		goto ce
	case 4:
		goto cf
	case 5:
		goto cg
	case 6:
		goto ch
	case 7:
		goto ci
	case 8:
		goto cj
	case 9:
		goto ck
	case 10:
		goto cl
	default:
	}
	f = base.I32_wrap_i64(av + I)
c:
	if uint64(l10) < 3 {
		g = dt
		goto d
	}
	dI = base.I32_wrap_i64(l4)
	aS = base.I32_wrap_i64(l8)
	gx = 32
	gy = int64(uint64(ar) >> (uint(gx) % 64))
	bb = base.I32_wrap_i64(gy)
	aW = base.I64_extend16_s(base.I64_extend_i32_u(bb))
	bF = gy | bz<<(uint(gx)%64)
	if V != 0 {
		goto cm
	}
	J = bF & 65535
cn:
	gz = 32
	gA = int64(uint64(c) >> (uint(gz) % 64))
	bc = base.I32_wrap_i64(gA)
	aX = base.I64_extend16_s(base.I64_extend_i32_u(bc))
	bG = gA | y<<(uint(gz)%64)
	if V != 0 {
		goto co
	}
	aw = bG & 65535
cp:
	if V != 0 {
		goto cq
	}
	cw = 0
cr:
	if V != 0 {
		goto cs
	}
	cx = 0
ct:
	switch base.I32_wrap_i64(bl&15) - 1 {
	case 0:
		goto cu
	case 1:
		goto cv
	case 2:
		goto cw
	case 3:
		goto cx
	case 4:
		goto cy
	case 5:
		goto cz
	case 6:
		goto cA
	case 7:
		goto cB
	case 8:
		goto cC
	case 9:
		goto cD
	case 10:
		goto cE
	default:
	}
	g = base.I32_wrap_i64(aw + J)
d:
	if uint64(l10) < 4 {
		h = 0
		goto e
	}
	gR = 32
	aT = base.I32_wrap_i64(int64(uint64(l8) >> (uint(gR) % 64)))
	dW = base.I32_wrap_i64(int64(uint64(l4) >> (uint(gR) % 64)))
	gS = bz<<16 | int64(uint64(ar)>>48)
	ao = base.I32_wrap_i64(gS)
	aY = base.I64_extend16_s(base.I64_extend_i32_u(ao))
	bd = l11 & 1
	if bd != 0 {
		goto cF
	}
	K = gS & 65535
cG:
	gT = y<<16 | int64(uint64(c)>>48)
	ap = base.I32_wrap_i64(gT)
	aZ = base.I64_extend16_s(base.I64_extend_i32_u(ap))
	if bd != 0 {
		goto cH
	}
	ax = gT & 65535
cI:
	if bd != 0 {
		goto cJ
	}
	cC = 0
cK:
	if bd != 0 {
		goto cL
	}
	cD = 0
cM:
	switch base.I32_wrap_i64(bl&15) - 1 {
	case 0:
		goto cN
	case 1:
		goto cO
	case 2:
		goto cP
	case 3:
		goto cQ
	case 4:
		goto cR
	case 5:
		goto cS
	case 6:
		goto cT
	case 7:
		goto cU
	case 8:
		goto cV
	case 9:
		goto cW
	case 10:
		goto cX
	default:
	}
	h = base.I32_wrap_i64(K + ax)
e:
	ha = 32
	d = base.I64_extend_i32_u(g) | base.I64_extend_i32_u(h)<<(uint(ha)%64)
	e = base.I64_extend_i32_u(i) | base.I64_extend_i32_u(f)<<(uint(ha)%64)
	goto a
p:
	iI = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iI)
	i = ds
	goto b
q:
	iH = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iH)
	i = dr
	goto b
y:
	if T != 0 {
		goto cY
	}
	aP = l5
cZ:
	fo = base.I64_extend32_s(aP)
	ci = aP & 4294967295
	a7 = l11 & 1
	if a7 != 0 {
		goto c0
	}
	G = ci
c1:
	fp = base.I64_extend32_s(c)
	cj = c & 4294967295
	if a7 != 0 {
		goto c2
	}
	at = cj
c3:
	if a7 != 0 {
		goto c4
	}
	ck = 0
c5:
	if a7 != 0 {
		goto c6
	}
	cl = 0
c7:
	aG = base.I32_wrap_i64(aP)
	aH = base.I32_wrap_i64(c)
	fq = base.I64_extend_i32_u(l2)
	switch base.I32_wrap_i64(fq&15) - 1 {
	case 0:
		goto c8
	case 1:
		goto c9
	case 2:
		goto da
	case 3:
		goto db
	case 4:
		goto dc
	case 5:
		goto dd
	case 6:
		goto de
	case 7:
		goto df
	case 8:
		goto dg
	case 9:
		goto dh
	case 10:
		goto di
	default:
	}
	a = G + at
f:
	if uint64(l10) < 2 {
		d = 0
		e = a
		goto a
	}
	fM = int64(uint64(aP) >> 32)
	ak = base.I64_extend32_s(fM)
	if T != 0 {
		goto dj
	}
	fN = l6
dk:
	bt = fM | fN<<32
	a8 = l11 & 1
	if a8 != 0 {
		goto dl
	}
	H = bt & 4294967295
dm:
	fO = 32
	fP = int64(uint64(c) >> (uint(fO) % 64))
	al = base.I64_extend32_s(fP)
	bu = fP | y<<(uint(fO)%64)
	if a8 != 0 {
		goto dn
	}
	au = bu & 4294967295
do:
	if a8 != 0 {
		goto dp
	}
	cn = 0
dq:
	if a8 != 0 {
		goto dr
	}
	co = 0
ds:
	switch base.I32_wrap_i64(fq&15) - 1 {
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
	default:
	}
	d = au + H
	e = a
	goto a
x:
	if T != 0 {
		goto dE
	}
	ar = l5
dF:
	e8 = base.I64_extend16_s(ar)
	a6 = l11 & 1
	if a6 != 0 {
		goto dG
	}
	F = ar & 65535
dH:
	e9 = base.I64_extend16_s(c)
	if a6 != 0 {
		goto dI
	}
	as = c & 65535
dJ:
	if a6 != 0 {
		goto dK
	}
	cc = 0
dL:
	if a6 != 0 {
		goto dM
	}
	cd = 0
dN:
	C = base.I32_wrap_i64(ar)
	aQ = base.I32_wrap_i64(l7)
	c3 = base.I32_wrap_i64(l3)
	D = base.I32_wrap_i64(c)
	bl = base.I64_extend_i32_u(l2)
	switch base.I32_wrap_i64(bl&15) - 1 {
	case 0:
		goto dO
	case 1:
		goto dP
	case 2:
		goto dQ
	case 3:
		goto dR
	case 4:
		goto dS
	case 5:
		goto dT
	case 6:
		goto dU
	case 7:
		goto dV
	case 8:
		goto dW
	case 9:
		goto dX
	case 10:
		goto dY
	default:
	}
	i = base.I32_wrap_i64(F + as)
	goto b
z:
	B = l6
	goto A
B:
	E = e0
	goto C
D:
	aq = e1
	goto E
F:
	ca = e1 >> 63
	goto G
H:
	cb = e0 >> 63
	goto I
R:
	U = an & 255
	bV = 0
	if z < bV {
		goto dZ
	}
	c2 = bV
d0:
	aF = 31
	A = U&(bV-z&1) ^ c2 ^ U<<1&(z<<30>>(uint(aF)%32)) ^ U<<2&(z<<29>>(uint(aF)%32)) ^ U<<3&(z<<28>>(uint(aF)%32)) ^ U<<4&(z<<27>>(uint(aF)%32)) ^ U<<5&(z<<26>>(uint(aF)%32)) ^ U<<6&(z<<25>>(uint(aF)%32))
	goto n
Q:
	if l11&1 != 0 {
		goto d1
	}
	c1 = 255
	A = a5 & c1 * (an & c1)
	goto n
P:
	cZ = 255
	if l11&1 != 0 {
		goto d2
	}
	c0 = a5 & cZ * (an & cZ)
d3:
	A = bU - c0
	goto n
O:
	cX = 255
	if l11&1 != 0 {
		goto d4
	}
	cY = a5 & cX * (an & cX)
d5:
	A = cY + bU
	goto n
N:
	e5 = 0
	e6 = aq - E
	if ca-cb-base.I64_extend_i32_u(base.B2i32(uint64(aq) < uint64(E))) < e5 {
		goto d6
	}
	e7 = e6
d7:
	A = base.I32_wrap_i64(e7)
	goto n
M:
	e2 = 0
	e3 = aq - E
	if ca-cb-base.I64_extend_i32_u(base.B2i32(uint64(aq) < uint64(E))) < e2 {
		goto d8
	}
	e4 = e3
d9:
	A = base.I32_wrap_i64(e4) + bU
	goto n
L:
	A = cW - base.I32_wrap_i64(E)
	goto n
K:
	A = base.I32_wrap_i64(E) + cW
	goto n
J:
	A = base.I32_wrap_i64(aq - E)
	goto n
d8:
	e4 = e2 - e3
	goto d9
d6:
	e7 = e5 - e6
	goto d7
d4:
	cY = z * base.I32_extend8_s(an)
	goto d5
d2:
	c0 = z * base.I32_extend8_s(an)
	goto d3
d1:
	A = z * base.I32_extend8_s(an)
	goto n
dZ:
	c2 = U << 7
	goto d0
dE:
	ar = l6
	goto dF
dG:
	F = e8
	goto dH
dI:
	as = e9
	goto dJ
dK:
	cc = e9 >> 63
	goto dL
dM:
	cd = e8 >> 63
	goto dN
dY:
	fn = base.I64_extend16_s(base.I64_extend_i32_u(C)) * base.I64_extend16_s(base.I64_extend_i32_u(D))
	if fn < 1073741824 {
		goto ea
	}
	iw = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iw)
	i = 2147483647
	goto b
dX:
	fk = base.I64_extend16_s(base.I64_extend_i32_u(C)) * base.I64_extend16_s(base.I64_extend_i32_u(D))
	if fk < 1073741824 {
		goto eb
	}
	iv = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iv)
	dc = 2147483647
ec:
	cf = base.I64_extend_i32_s(aQ)
	cg = base.I64_extend_i32_s(dc)
	ch = cf - cg
	fl = 63
	bo = cf>>(uint(fl)%64) - cg>>(uint(fl)%64) - base.I64_extend_i32_u(base.B2i32(uint64(cf) < uint64(cg)))
	if bo == -1 {
		goto ed
	}
	dd = base.B2i32(0 <= bo)
ee:
	if dd == 0 {
		goto ef
	}
	fm = 0
	if bo == fm {
		goto eg
	}
	de = base.B2i32(fm < bo)
eh:
	if de == 0 {
		goto ei
	}
	dr = 2147483647
	goto q
dW:
	fg = base.I64_extend16_s(base.I64_extend_i32_u(C)) * base.I64_extend16_s(base.I64_extend_i32_u(D))
	if fg < 1073741824 {
		goto ej
	}
	iu = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iu)
	c9 = 2147483647
ek:
	ce = base.I64_extend_i32_s(c9)
	fh = base.I64_extend_i32_s(aQ)
	bm = ce + fh
	fi = 63
	bn = base.I64_extend_i32_u(base.B2i32(uint64(bm) < uint64(ce))) + (ce>>(uint(fi)%64) + fh>>(uint(fi)%64))
	if bn == -1 {
		goto el
	}
	da = base.B2i32(0 <= bn)
em:
	if da == 0 {
		goto en
	}
	fj = 0
	if bn == fj {
		goto eo
	}
	db = base.B2i32(fj < bn)
ep:
	if db == 0 {
		goto eq
	}
	ds = 2147483647
	goto p
dV:
	if l11&1 != 0 {
		goto er
	}
	c8 = 65535
	i = C & c8 * (D & c8)
	goto b
dU:
	c6 = 65535
	if l11&1 != 0 {
		goto es
	}
	c7 = C & c6 * (D & c6)
et:
	i = aQ - c7
	goto b
dT:
	c4 = 65535
	if l11&1 != 0 {
		goto eu
	}
	c5 = C & c4 * (D & c4)
ev:
	i = c5 + aQ
	goto b
dS:
	fd = 0
	fe = as - F
	if cc-cd-base.I64_extend_i32_u(base.B2i32(uint64(as) < uint64(F))) < fd {
		goto ew
	}
	ff = fe
ex:
	i = base.I32_wrap_i64(ff)
	goto b
dR:
	fa = 0
	fb = as - F
	if cc-cd-base.I64_extend_i32_u(base.B2i32(uint64(as) < uint64(F))) < fa {
		goto ey
	}
	fc = fb
ez:
	i = base.I32_wrap_i64(fc) + aQ
	goto b
dQ:
	i = c3 - base.I32_wrap_i64(F)
	goto b
dP:
	i = base.I32_wrap_i64(F) + c3
	goto b
dO:
	i = base.I32_wrap_i64(as - F)
	goto b
ey:
	fc = fa - fb
	goto ez
ew:
	ff = fd - fe
	goto ex
eu:
	c5 = base.I32_extend16_s(C) * base.I32_extend16_s(D)
	goto ev
es:
	c7 = base.I32_extend16_s(C) * base.I32_extend16_s(D)
	goto et
er:
	i = base.I32_extend16_s(C) * base.I32_extend16_s(D)
	goto b
ej:
	c9 = base.I32_wrap_i64(fg) << 1
	goto ek
el:
	da = base.B2i32(18446744071562067967 < uint64(bm))
	goto em
en:
	ds = -2147483648
	goto p
eo:
	db = base.B2i32(2147483647 < uint64(bm))
	goto ep
eq:
	i = base.I32_wrap_i64(bm)
	goto b
eb:
	dc = base.I32_wrap_i64(fk) << 1
	goto ec
ed:
	dd = base.B2i32(18446744071562067967 < uint64(ch))
	goto ee
ef:
	dr = -2147483648
	goto q
eg:
	de = base.B2i32(2147483647 < uint64(ch))
	goto eh
ei:
	i = base.I32_wrap_i64(ch)
	goto b
ea:
	i = base.I32_wrap_i64(fn) << 1
	goto b
cY:
	aP = l6
	goto cZ
c0:
	G = fo
	goto c1
c2:
	at = fp
	goto c3
c4:
	ck = fp >> 63
	goto c5
c6:
	cl = fo >> 63
	goto c7
r:
	iB = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iB)
	a = fL
	goto f
s:
	iA = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iA)
	a = fK
	goto f
di:
	fJ = base.I64_extend_i32_s(aG) * base.I64_extend_i32_s(aH)
	if fJ < 4611686018427387904 {
		goto eA
	}
	iz = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iz)
	a = 9223372036854775807
	goto f
dh:
	fE = base.I64_extend_i32_s(aG) * base.I64_extend_i32_s(aH)
	if fE < 4611686018427387904 {
		goto eB
	}
	iy = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iy)
	br = 9223372036854775807
eC:
	fF = l7 - br
	fG = 0
	di = base.B2i32(fF < fG)
	fH = 63
	bs = l7>>(uint(fH)%64) - br>>(uint(fH)%64) - base.I64_extend_i32_u(base.B2i32(uint64(l7) < uint64(br)))
	if bs == -1 {
		goto eD
	}
	dj = base.B2i32(fG <= bs)
eE:
	if dj == 0 {
		goto eF
	}
	fI = 0
	if bs == fI {
		goto eG
	}
	dk = base.B2i32(fI < bs)
eH:
	if dk == 0 {
		a = fF
		goto f
	}
	fK = 9223372036854775807
	goto s
dg:
	fA = base.I64_extend_i32_s(aG) * base.I64_extend_i32_s(aH)
	if fA < 4611686018427387904 {
		goto eI
	}
	ix = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(ix)
	bp = 9223372036854775807
eJ:
	cm = l7 + bp
	fB = 0
	df = base.B2i32(cm < fB)
	fC = 63
	bq = base.I64_extend_i32_u(base.B2i32(uint64(cm) < uint64(bp))) + (bp>>(uint(fC)%64) + l7>>(uint(fC)%64))
	if bq == -1 {
		goto eK
	}
	dg = base.B2i32(fB <= bq)
eL:
	if dg == 0 {
		goto eM
	}
	fD = 0
	if bq == fD {
		goto eN
	}
	dh = base.B2i32(fD < bq)
eO:
	if dh == 0 {
		a = cm
		goto f
	}
	fL = 9223372036854775807
	goto r
df:
	if l11&1 != 0 {
		goto eP
	}
	fz = 4294967295
	a = aP & fz * (c & fz)
	goto f
de:
	if l11&1 != 0 {
		goto eQ
	}
	fy = ci * cj
eR:
	a = l7 - fy
	goto f
dd:
	if l11&1 != 0 {
		goto eS
	}
	fx = ci * cj
eT:
	a = fx + l7
	goto f
dc:
	fu = 0
	fv = at - G
	if ck-cl-base.I64_extend_i32_u(base.B2i32(uint64(at) < uint64(G))) < fu {
		goto eU
	}
	fw = fv
eV:
	a = fw
	goto f
db:
	fr = 0
	fs = at - G
	if ck-cl-base.I64_extend_i32_u(base.B2i32(uint64(at) < uint64(G))) < fr {
		goto eW
	}
	ft = fs
eX:
	a = ft + l7
	goto f
da:
	a = l3 - G
	goto f
c9:
	a = l3 + G
	goto f
c8:
	a = at - G
	goto f
eW:
	ft = fr - fs
	goto eX
eU:
	fw = fu - fv
	goto eV
eS:
	fx = base.I64_extend_i32_s(aG) * base.I64_extend_i32_s(aH)
	goto eT
eQ:
	fy = base.I64_extend_i32_s(aG) * base.I64_extend_i32_s(aH)
	goto eR
eP:
	a = base.I64_extend_i32_s(aG) * base.I64_extend_i32_s(aH)
	goto f
eI:
	bp = fA << 1
	goto eJ
eK:
	dg = df
	goto eL
eM:
	fL = int64(-9223372036854775807 - 1)
	goto r
eN:
	dh = df
	goto eO
eB:
	br = fE << 1
	goto eC
eD:
	dj = di
	goto eE
eF:
	fK = int64(-9223372036854775807 - 1)
	goto s
eG:
	dk = di
	goto eH
eA:
	a = fJ << 1
	goto f
dj:
	fN = 0
	goto dk
dl:
	H = ak
	goto dm
dn:
	au = al
	goto do
dp:
	cn = ak >> 63
	goto dq
dr:
	co = al >> 63
	goto ds
eY:
	iG = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iG)
	d = 9223372036854775807
	e = a
	goto a
dt:
	d = au - H
	e = a
	goto a
du:
	d = l4 + H
	e = a
	goto a
dv:
	d = l4 - H
	e = a
	goto a
dw:
	ga = 0
	gb = au - H
	if co-cn-base.I64_extend_i32_u(base.B2i32(uint64(au) < uint64(H))) < ga {
		goto eZ
	}
	gc = gb
e0:
	d = gc + l8
	e = a
	goto a
dx:
	f7 = 0
	f8 = au - H
	if co-cn-base.I64_extend_i32_u(base.B2i32(uint64(au) < uint64(H))) < f7 {
		goto e1
	}
	f9 = f8
e2:
	d = f9
	e = a
	goto a
dy:
	f5 = 4294967295
	if l11&1 != 0 {
		goto e3
	}
	f6 = bt & f5 * (bu & f5)
e4:
	d = f6 + l8
	e = a
	goto a
dz:
	f3 = 4294967295
	if l11&1 != 0 {
		goto e5
	}
	f4 = bt & f3 * (bu & f3)
e6:
	d = l8 - f4
	e = a
	goto a
dA:
	if l11&1 == 0 {
		goto e7
	}
	d = ak * al
	e = a
	goto a
dB:
	fX = ak * al
	if fX < 4611686018427387904 {
		goto e8
	}
	iE = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iE)
	bx = 9223372036854775807
e9:
	cp = bx + l8
	do = base.B2i32(0 <= cp)
	fY = 63
	by = base.I64_extend_i32_u(base.B2i32(uint64(cp) < uint64(bx))) + (bx>>(uint(fY)%64) + l8>>(uint(fY)%64))
	fZ = -1
	if by == fZ {
		goto fa
	}
	dp = base.B2i32(by < fZ)
fb:
	if dp != 0 {
		goto fc
	}
	f0 = 0
	if by == f0 {
		goto fd
	}
	dq = base.B2i32(by < f0)
fe:
	if dq != 0 {
		d = cp
		e = a
		goto a
	}
	f1 = 9223372036854775807
ff:
	iF = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iF)
	d = f1
	e = a
	goto a
dC:
	fR = ak * al
	if fR < 4611686018427387904 {
		goto fg
	}
	iC = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iC)
	bv = 9223372036854775807
fh:
	fS = l8 - bv
	dl = base.B2i32(0 <= fS)
	fT = 63
	bw = l8>>(uint(fT)%64) - bv>>(uint(fT)%64) - base.I64_extend_i32_u(base.B2i32(uint64(l8) < uint64(bv)))
	fU = -1
	if bw == fU {
		goto fi
	}
	dm = base.B2i32(bw < fU)
fj:
	if dm != 0 {
		goto fk
	}
	fV = 0
	if bw == fV {
		goto fl
	}
	dn = base.B2i32(bw < fV)
fm:
	if dn != 0 {
		d = fS
		e = a
		goto a
	}
	fW = 9223372036854775807
fn:
	iD = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iD)
	d = fW
	e = a
	goto a
dD:
	fQ = ak * al
	if 4611686018427387904 <= fQ {
		goto eY
	}
	d = fQ << 1
	e = a
	goto a
fg:
	bv = fR << 1
	goto fh
fi:
	dm = dl
	goto fj
fk:
	fW = int64(-9223372036854775807 - 1)
	goto fn
fl:
	dn = dl
	goto fm
e8:
	bx = fX << 1
	goto e9
fa:
	dp = do
	goto fb
fc:
	f1 = int64(-9223372036854775807 - 1)
	goto ff
fd:
	dq = do
	goto fe
e7:
	f2 = 4294967295
	d = bt & f2 * (bu & f2)
	e = a
	goto a
e5:
	f4 = ak * al
	goto e6
e3:
	f6 = ak * al
	goto e4
e1:
	f9 = f7 - f8
	goto e2
eZ:
	gc = ga - gb
	goto e0
b1:
	bz = 0
	goto b2
b3:
	I = aU
	goto b4
b5:
	av = aV
	goto b6
b7:
	cq = aU >> 63
	goto b8
b9:
	cr = aV >> 63
	goto ca
cb:
	f = base.I32_wrap_i64(av - I)
	goto c
cc:
	f = base.I32_wrap_i64(I) + du
	goto c
cd:
	f = du - base.I32_wrap_i64(I)
	goto c
ce:
	gu = 0
	gv = av - I
	if cr-cq-base.I64_extend_i32_u(base.B2i32(uint64(av) < uint64(I))) < gu {
		goto fo
	}
	gw = gv
fp:
	f = base.I32_wrap_i64(gw) + aR
	goto c
cf:
	gr = 0
	gs = av - I
	if cr-cq-base.I64_extend_i32_u(base.B2i32(uint64(av) < uint64(I))) < gr {
		goto fq
	}
	gt = gs
fr:
	f = base.I32_wrap_i64(gt)
	goto c
cg:
	dG = 65535
	if l11&1 != 0 {
		goto fs
	}
	dH = base.I32_wrap_i64(bA) & dG * (base.I32_wrap_i64(bB) & dG)
ft:
	f = dH + aR
	goto c
ch:
	dE = 65535
	if l11&1 != 0 {
		goto fu
	}
	dF = base.I32_wrap_i64(bA) & dE * (base.I32_wrap_i64(bB) & dE)
fv:
	f = aR - dF
	goto c
ci:
	if l11&1 == 0 {
		goto fw
	}
	f = base.I32_extend16_s(a9) * base.I32_extend16_s(ba)
	goto c
cj:
	gl = aU * aV
	if gl < 1073741824 {
		goto fx
	}
	iM = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iM)
	dz = 2147483647
fy:
	cv = base.I64_extend_i32_s(dz)
	gm = base.I64_extend_i32_s(aR)
	bD = cv + gm
	gn = 63
	bE = base.I64_extend_i32_u(base.B2i32(uint64(bD) < uint64(cv))) + (cv>>(uint(gn)%64) + gm>>(uint(gn)%64))
	gp = -1
	if bE == gp {
		goto fz
	}
	dA = base.B2i32(bE < gp)
fA:
	if dA != 0 {
		goto fB
	}
	gq = 0
	if bE == gq {
		goto fC
	}
	dB = base.B2i32(bE < gq)
fD:
	if dB != 0 {
		goto fE
	}
	dC = 2147483647
fF:
	iN = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iN)
	f = dC
	goto c
ck:
	gh = aU * aV
	if gh < 1073741824 {
		goto fG
	}
	iK = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iK)
	dv = 2147483647
fH:
	cs = base.I64_extend_i32_s(aR)
	ct = base.I64_extend_i32_s(dv)
	cu = cs - ct
	gi = 63
	bC = cs>>(uint(gi)%64) - ct>>(uint(gi)%64) - base.I64_extend_i32_u(base.B2i32(uint64(cs) < uint64(ct)))
	gj = -1
	if bC == gj {
		goto fI
	}
	dw = base.B2i32(bC < gj)
fJ:
	if dw != 0 {
		goto fK
	}
	gk = 0
	if bC == gk {
		goto fL
	}
	dx = base.B2i32(bC < gk)
fM:
	if dx != 0 {
		goto fN
	}
	dy = 2147483647
fO:
	iL = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iL)
	f = dy
	goto c
cl:
	gg = aU * aV
	if !(gg < 1073741824) {
		iJ = 1
		if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iJ)
		f = 2147483647
		goto c
	}
	f = base.I32_wrap_i64(gg) << 1
	goto c
fG:
	dv = base.I32_wrap_i64(gh) << 1
	goto fH
fI:
	dw = base.B2i32(uint64(cu) < 18446744071562067968)
	goto fJ
fK:
	dy = -2147483648
	goto fO
fL:
	dx = base.B2i32(uint64(cu) < 2147483648)
	goto fM
fN:
	f = base.I32_wrap_i64(cu)
	goto c
fx:
	dz = base.I32_wrap_i64(gl) << 1
	goto fy
fz:
	dA = base.B2i32(uint64(bD) < 18446744071562067968)
	goto fA
fB:
	dC = -2147483648
	goto fF
fC:
	dB = base.B2i32(uint64(bD) < 2147483648)
	goto fD
fE:
	f = base.I32_wrap_i64(bD)
	goto c
fw:
	dD = 65535
	f = base.I32_wrap_i64(bA) & dD * (base.I32_wrap_i64(bB) & dD)
	goto c
fu:
	dF = base.I32_extend16_s(a9) * base.I32_extend16_s(ba)
	goto fv
fs:
	dH = base.I32_extend16_s(a9) * base.I32_extend16_s(ba)
	goto ft
fq:
	gt = gr - gs
	goto fr
fo:
	gw = gu - gv
	goto fp
cm:
	J = aW
	goto cn
co:
	aw = aX
	goto cp
cq:
	cw = aW >> 63
	goto cr
cs:
	cx = aX >> 63
	goto ct
cu:
	g = base.I32_wrap_i64(aw - J)
	goto d
cv:
	g = base.I32_wrap_i64(J) + dI
	goto d
cw:
	g = dI - base.I32_wrap_i64(J)
	goto d
cx:
	gO = 0
	gP = aw - J
	if cx-cw-base.I64_extend_i32_u(base.B2i32(uint64(aw) < uint64(J))) < gO {
		goto fP
	}
	gQ = gP
fQ:
	g = base.I32_wrap_i64(gQ) + aS
	goto d
cy:
	gL = 0
	gM = aw - J
	if cx-cw-base.I64_extend_i32_u(base.B2i32(uint64(aw) < uint64(J))) < gL {
		goto fR
	}
	gN = gM
fS:
	g = base.I32_wrap_i64(gN)
	goto d
cz:
	dU = 65535
	if l11&1 != 0 {
		goto fT
	}
	dV = base.I32_wrap_i64(bF) & dU * (base.I32_wrap_i64(bG) & dU)
fU:
	g = dV + aS
	goto d
cA:
	dS = 65535
	if l11&1 != 0 {
		goto fV
	}
	dT = base.I32_wrap_i64(bF) & dS * (base.I32_wrap_i64(bG) & dS)
fW:
	g = aS - dT
	goto d
cB:
	if l11&1 == 0 {
		goto fX
	}
	g = base.I32_extend16_s(bb) * base.I32_extend16_s(bc)
	goto d
cC:
	gG = aW * aX
	if gG < 1073741824 {
		goto fY
	}
	iR = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iR)
	dN = 2147483647
fZ:
	cB = base.I64_extend_i32_s(dN)
	gH = base.I64_extend_i32_s(aS)
	bI = cB + gH
	gI = 63
	bJ = base.I64_extend_i32_u(base.B2i32(uint64(bI) < uint64(cB))) + (cB>>(uint(gI)%64) + gH>>(uint(gI)%64))
	gJ = -1
	if bJ == gJ {
		goto f0
	}
	dO = base.B2i32(bJ < gJ)
f1:
	if dO != 0 {
		goto f2
	}
	gK = 0
	if bJ == gK {
		goto f3
	}
	dP = base.B2i32(bJ < gK)
f4:
	if dP != 0 {
		goto f5
	}
	dQ = 2147483647
f6:
	iS = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iS)
	g = dQ
	goto d
cD:
	gC = aW * aX
	if gC < 1073741824 {
		goto f7
	}
	iP = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iP)
	dJ = 2147483647
f8:
	cy = base.I64_extend_i32_s(aS)
	cz = base.I64_extend_i32_s(dJ)
	cA = cy - cz
	gD = 63
	bH = cy>>(uint(gD)%64) - cz>>(uint(gD)%64) - base.I64_extend_i32_u(base.B2i32(uint64(cy) < uint64(cz)))
	gE = -1
	if bH == gE {
		goto f9
	}
	dK = base.B2i32(bH < gE)
ga:
	if dK != 0 {
		goto gb
	}
	gF = 0
	if bH == gF {
		goto gc
	}
	dL = base.B2i32(bH < gF)
gd:
	if dL != 0 {
		goto ge
	}
	dM = 2147483647
gf:
	iQ = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iQ)
	g = dM
	goto d
cE:
	gB = aW * aX
	if !(gB < 1073741824) {
		iO = 1
		if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iO)
		g = 2147483647
		goto d
	}
	g = base.I32_wrap_i64(gB) << 1
	goto d
f7:
	dJ = base.I32_wrap_i64(gC) << 1
	goto f8
f9:
	dK = base.B2i32(uint64(cA) < 18446744071562067968)
	goto ga
gb:
	dM = -2147483648
	goto gf
gc:
	dL = base.B2i32(uint64(cA) < 2147483648)
	goto gd
ge:
	g = base.I32_wrap_i64(cA)
	goto d
fY:
	dN = base.I32_wrap_i64(gG) << 1
	goto fZ
f0:
	dO = base.B2i32(uint64(bI) < 18446744071562067968)
	goto f1
f2:
	dQ = -2147483648
	goto f6
f3:
	dP = base.B2i32(uint64(bI) < 2147483648)
	goto f4
f5:
	g = base.I32_wrap_i64(bI)
	goto d
fX:
	dR = 65535
	g = base.I32_wrap_i64(bF) & dR * (base.I32_wrap_i64(bG) & dR)
	goto d
fV:
	dT = base.I32_extend16_s(bb) * base.I32_extend16_s(bc)
	goto fW
fT:
	dV = base.I32_extend16_s(bb) * base.I32_extend16_s(bc)
	goto fU
fR:
	gN = gL - gM
	goto fS
fP:
	gQ = gO - gP
	goto fQ
cF:
	K = aY
	goto cG
cH:
	ax = aZ
	goto cI
cJ:
	cC = aY >> 63
	goto cK
cL:
	cD = aZ >> 63
	goto cM
gg:
	iX = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iX)
	h = 2147483647
	goto e
cN:
	h = base.I32_wrap_i64(ax - K)
	goto e
cO:
	h = base.I32_wrap_i64(K) + dW
	goto e
cP:
	h = dW - base.I32_wrap_i64(K)
	goto e
cQ:
	g7 = 0
	g8 = ax - K
	if cD-cC-base.I64_extend_i32_u(base.B2i32(uint64(ax) < uint64(K))) < g7 {
		goto gh
	}
	g9 = g8
gi:
	h = base.I32_wrap_i64(g9) + aT
	goto e
cR:
	g4 = 0
	g5 = ax - K
	if cD-cC-base.I64_extend_i32_u(base.B2i32(uint64(ax) < uint64(K))) < g4 {
		goto gj
	}
	g6 = g5
gk:
	h = base.I32_wrap_i64(g6)
	goto e
cS:
	d8 = 65535
	if l11&1 != 0 {
		goto gl
	}
	d9 = ao & d8 * (ap & d8)
gm:
	h = d9 + aT
	goto e
cT:
	d6 = 65535
	if l11&1 != 0 {
		goto gn
	}
	d7 = ao & d6 * (ap & d6)
gp:
	h = aT - d7
	goto e
cU:
	if l11&1 == 0 {
		goto gq
	}
	h = base.I32_extend16_s(ao) * base.I32_extend16_s(ap)
	goto e
cV:
	gZ = aY * aZ
	if gZ < 1073741824 {
		goto gr
	}
	iV = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iV)
	d1 = 2147483647
gs:
	cH = base.I64_extend_i32_s(d1)
	g0 = base.I64_extend_i32_s(aT)
	bL = cH + g0
	g1 = 63
	bM = base.I64_extend_i32_u(base.B2i32(uint64(bL) < uint64(cH))) + (cH>>(uint(g1)%64) + g0>>(uint(g1)%64))
	g2 = -1
	if bM == g2 {
		goto gt
	}
	d2 = base.B2i32(bM < g2)
gu:
	if d2 != 0 {
		goto gv
	}
	g3 = 0
	if bM == g3 {
		goto gw
	}
	d3 = base.B2i32(bM < g3)
gx:
	if d3 != 0 {
		goto gy
	}
	d4 = 2147483647
gz:
	iW = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iW)
	h = d4
	goto e
cW:
	gV = aY * aZ
	if gV < 1073741824 {
		goto gA
	}
	iT = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iT)
	dX = 2147483647
gB:
	cE = base.I64_extend_i32_s(aT)
	cF = base.I64_extend_i32_s(dX)
	cG = cE - cF
	gW = 63
	bK = cE>>(uint(gW)%64) - cF>>(uint(gW)%64) - base.I64_extend_i32_u(base.B2i32(uint64(cE) < uint64(cF)))
	gX = -1
	if bK == gX {
		goto gC
	}
	dY = base.B2i32(bK < gX)
gD:
	if dY != 0 {
		goto gE
	}
	gY = 0
	if bK == gY {
		goto gF
	}
	dZ = base.B2i32(bK < gY)
gG:
	if dZ != 0 {
		goto gH
	}
	d0 = 2147483647
gI:
	iU = 1
	if guarded && uint64(l12) >= m.MaxMem || !guarded && uint64(l12)|(m.MemSize.Load()-uint64(l12+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(b, uint64(l12))) = uint8(iU)
	h = d0
	goto e
cX:
	gU = aY * aZ
	if 1073741824 <= gU {
		goto gg
	}
	h = base.I32_wrap_i64(gU) << 1
	goto e
gA:
	dX = base.I32_wrap_i64(gV) << 1
	goto gB
gC:
	dY = base.B2i32(uint64(cG) < 18446744071562067968)
	goto gD
gE:
	d0 = -2147483648
	goto gI
gF:
	dZ = base.B2i32(uint64(cG) < 2147483648)
	goto gG
gH:
	h = base.I32_wrap_i64(cG)
	goto e
gr:
	d1 = base.I32_wrap_i64(gZ) << 1
	goto gs
gt:
	d2 = base.B2i32(uint64(bL) < 18446744071562067968)
	goto gu
gv:
	d4 = -2147483648
	goto gz
gw:
	d3 = base.B2i32(uint64(bL) < 2147483648)
	goto gx
gy:
	h = base.I32_wrap_i64(bL)
	goto e
gq:
	d5 = 65535
	h = ao & d5 * (ap & d5)
	goto e
gn:
	d7 = base.I32_extend16_s(ao) * base.I32_extend16_s(ap)
	goto gp
gl:
	d9 = base.I32_extend16_s(ao) * base.I32_extend16_s(ap)
	goto gm
gj:
	g6 = g4 - g5
	goto gk
gh:
	g9 = g7 - g8
	goto gi
S:
	am = 0
	goto T
U:
	L = hd
	goto V
W:
	cI = hd >> 63
	goto X
Y:
	ay = hf
	goto Z
aa:
	cJ = hf >> 63
	goto ab
ac:
	k = base.I32_wrap_i64(ay - L)
	goto g
ad:
	k = base.I32_wrap_i64(L) + eb
	goto g
ae:
	k = eb - base.I32_wrap_i64(L)
	goto g
af:
	hj = 0
	hk = ay - L
	if cJ-cI-base.I64_extend_i32_u(base.B2i32(uint64(ay) < uint64(L))) < hj {
		goto gJ
	}
	hl = hk
gK:
	k = base.I32_wrap_i64(hl) + bW
	goto g
ag:
	hg = 0
	hh = ay - L
	if cJ-cI-base.I64_extend_i32_u(base.B2i32(uint64(ay) < uint64(L))) < hg {
		goto gL
	}
	hi = hh
gM:
	k = base.I32_wrap_i64(hi)
	goto g
ah:
	eg = 255
	if l11&1 != 0 {
		goto gN
	}
	eh = base.I32_wrap_i64(bN) & eg * (base.I32_wrap_i64(a0) & eg)
gO:
	k = eh + bW
	goto g
ai:
	ee = 255
	if l11&1 != 0 {
		goto gP
	}
	ef = base.I32_wrap_i64(bN) & ee * (base.I32_wrap_i64(a0) & ee)
gQ:
	k = bW - ef
	goto g
aj:
	ed = 255
	if l11&1 == 0 {
		k = base.I32_wrap_i64(bN) & ed * (base.I32_wrap_i64(a0) & ed)
		goto g
	}
	k = j * base.I32_extend8_s(be)
	goto g
ak:
	X = base.I32_wrap_i64(a0) & 255
	bX = 0
	if j < bX {
		goto gR
	}
	ec = bX
gS:
	aI = 31
	k = X&(bX-j&1) ^ ec ^ X<<1&(j<<30>>(uint(aI)%32)) ^ X<<2&(j<<29>>(uint(aI)%32)) ^ X<<3&(j<<28>>(uint(aI)%32)) ^ X<<4&(j<<27>>(uint(aI)%32)) ^ X<<5&(j<<26>>(uint(aI)%32)) ^ X<<6&(j<<25>>(uint(aI)%32))
	goto g
gR:
	ec = X << 7
	goto gS
gP:
	ef = j * base.I32_extend8_s(be)
	goto gQ
gN:
	eh = j * base.I32_extend8_s(be)
	goto gO
gL:
	hi = hg - hh
	goto gM
gJ:
	hl = hj - hk
	goto gK
al:
	N = ho
	goto am
an:
	cK = ho >> 63
	goto ao
ap:
	az = hq
	goto aq
ar:
	cL = hq >> 63
	goto as
at:
	n = base.I32_wrap_i64(az - N)
	goto h
au:
	n = base.I32_wrap_i64(N) + ei
	goto h
av:
	n = ei - base.I32_wrap_i64(N)
	goto h
aw:
	hu = 0
	hv = az - N
	if cL-cK-base.I64_extend_i32_u(base.B2i32(uint64(az) < uint64(N))) < hu {
		goto gT
	}
	hw = hv
gU:
	n = base.I32_wrap_i64(hw) + bY
	goto h
ax:
	hr = 0
	hs = az - N
	if cL-cK-base.I64_extend_i32_u(base.B2i32(uint64(az) < uint64(N))) < hr {
		goto gV
	}
	ht = hs
gW:
	n = base.I32_wrap_i64(ht)
	goto h
ay:
	en = 255
	if l11&1 != 0 {
		goto gX
	}
	eo = base.I32_wrap_i64(bO) & en * (base.I32_wrap_i64(a1) & en)
gY:
	n = eo + bY
	goto h
az:
	el = 255
	if l11&1 != 0 {
		goto gZ
	}
	em = base.I32_wrap_i64(bO) & el * (base.I32_wrap_i64(a1) & el)
g0:
	n = bY - em
	goto h
aA:
	if l11&1 == 0 {
		goto g1
	}
	n = l * base.I32_extend8_s(bf)
	goto h
aB:
	Y = base.I32_wrap_i64(a1) & 255
	bZ = 0
	if l < bZ {
		goto g2
	}
	ej = bZ
g3:
	aJ = 31
	n = Y&(bZ-l&1) ^ ej ^ Y<<1&(l<<30>>(uint(aJ)%32)) ^ Y<<2&(l<<29>>(uint(aJ)%32)) ^ Y<<3&(l<<28>>(uint(aJ)%32)) ^ Y<<4&(l<<27>>(uint(aJ)%32)) ^ Y<<5&(l<<26>>(uint(aJ)%32)) ^ Y<<6&(l<<25>>(uint(aJ)%32))
	goto h
g2:
	ej = Y << 7
	goto g3
g1:
	ek = 255
	n = base.I32_wrap_i64(bO) & ek * (base.I32_wrap_i64(a1) & ek)
	goto h
gZ:
	em = l * base.I32_extend8_s(bf)
	goto g0
gX:
	eo = l * base.I32_extend8_s(bf)
	goto gY
gV:
	ht = hr - hs
	goto gW
gT:
	hw = hu - hv
	goto gU
aC:
	O = hA
	goto aD
aE:
	cM = hA >> 63
	goto aF
aG:
	aA = hC
	goto aH
aI:
	cN = hC >> 63
	goto aJ
aK:
	p = base.I32_wrap_i64(aA - O)
	goto i
aL:
	p = base.I32_wrap_i64(O) + eq
	goto i
aM:
	p = eq - base.I32_wrap_i64(O)
	goto i
aN:
	hG = 0
	hH = aA - O
	if cN-cM-base.I64_extend_i32_u(base.B2i32(uint64(aA) < uint64(O))) < hG {
		goto g4
	}
	hI = hH
g5:
	p = base.I32_wrap_i64(hI) + b0
	goto i
aO:
	hD = 0
	hE = aA - O
	if cN-cM-base.I64_extend_i32_u(base.B2i32(uint64(aA) < uint64(O))) < hD {
		goto g6
	}
	hF = hE
g7:
	p = base.I32_wrap_i64(hF)
	goto i
aP:
	ev = 255
	if l11&1 != 0 {
		goto g8
	}
	ew = base.I32_wrap_i64(bP) & ev * (base.I32_wrap_i64(a2) & ev)
g9:
	p = ew + b0
	goto i
aQ:
	et = 255
	if l11&1 != 0 {
		goto ha
	}
	eu = base.I32_wrap_i64(bP) & et * (base.I32_wrap_i64(a2) & et)
hb:
	p = b0 - eu
	goto i
aR:
	es = 255
	if l11&1 == 0 {
		p = base.I32_wrap_i64(bP) & es * (base.I32_wrap_i64(a2) & es)
		goto i
	}
	p = o * base.I32_extend8_s(bg)
	goto i
aS:
	aa = base.I32_wrap_i64(a2) & 255
	b1 = 0
	if o < b1 {
		goto hc
	}
	er = b1
hd:
	aK = 31
	p = aa&(b1-o&1) ^ er ^ aa<<1&(o<<30>>(uint(aK)%32)) ^ aa<<2&(o<<29>>(uint(aK)%32)) ^ aa<<3&(o<<28>>(uint(aK)%32)) ^ aa<<4&(o<<27>>(uint(aK)%32)) ^ aa<<5&(o<<26>>(uint(aK)%32)) ^ aa<<6&(o<<25>>(uint(aK)%32))
	goto i
hc:
	er = aa << 7
	goto hd
ha:
	eu = o * base.I32_extend8_s(bg)
	goto hb
g8:
	ew = o * base.I32_extend8_s(bg)
	goto g9
g6:
	hF = hD - hE
	goto g7
g4:
	hI = hG - hH
	goto g5
aT:
	P = hL
	goto aU
aV:
	cO = hL >> 63
	goto aW
aX:
	aB = hO
	goto aY
aZ:
	cP = hO >> 63
	goto a0
a1:
	r = base.I32_wrap_i64(aB - P)
	goto j
a2:
	r = base.I32_wrap_i64(P) + ex
	goto j
a3:
	r = ex - base.I32_wrap_i64(P)
	goto j
a4:
	hS = 0
	hT = aB - P
	if cP-cO-base.I64_extend_i32_u(base.B2i32(uint64(aB) < uint64(P))) < hS {
		goto he
	}
	hU = hT
hf:
	r = base.I32_wrap_i64(hU) + b2
	goto j
a5:
	hP = 0
	hQ = aB - P
	if cP-cO-base.I64_extend_i32_u(base.B2i32(uint64(aB) < uint64(P))) < hP {
		goto hg
	}
	hR = hQ
hh:
	r = base.I32_wrap_i64(hR)
	goto j
a6:
	eC = 255
	if l11&1 != 0 {
		goto hi
	}
	eD = base.I32_wrap_i64(bQ) & eC * (base.I32_wrap_i64(a3) & eC)
hj:
	r = eD + b2
	goto j
a7:
	eA = 255
	if l11&1 != 0 {
		goto hk
	}
	eB = base.I32_wrap_i64(bQ) & eA * (base.I32_wrap_i64(a3) & eA)
hl:
	r = b2 - eB
	goto j
a8:
	if l11&1 == 0 {
		goto hm
	}
	r = q * base.I32_extend8_s(bh)
	goto j
a9:
	ab = base.I32_wrap_i64(a3) & 255
	b3 = 0
	if q < b3 {
		goto hn
	}
	ey = b3
ho:
	aL = 31
	r = ab&(b3-q&1) ^ ey ^ ab<<1&(q<<30>>(uint(aL)%32)) ^ ab<<2&(q<<29>>(uint(aL)%32)) ^ ab<<3&(q<<28>>(uint(aL)%32)) ^ ab<<4&(q<<27>>(uint(aL)%32)) ^ ab<<5&(q<<26>>(uint(aL)%32)) ^ ab<<6&(q<<25>>(uint(aL)%32))
	goto j
hn:
	ey = ab << 7
	goto ho
hm:
	ez = 255
	r = base.I32_wrap_i64(bQ) & ez * (base.I32_wrap_i64(a3) & ez)
	goto j
hk:
	eB = q * base.I32_extend8_s(bh)
	goto hl
hi:
	eD = q * base.I32_extend8_s(bh)
	goto hj
hg:
	hR = hP - hQ
	goto hh
he:
	hU = hS - hT
	goto hf
ba:
	Q = hX
	goto bb
bc:
	cQ = hX >> 63
	goto bd
be:
	aC = hZ
	goto bf
bg:
	cR = hZ >> 63
	goto bh
bi:
	t = base.I32_wrap_i64(aC - Q)
	goto k
bj:
	t = base.I32_wrap_i64(Q) + eF
	goto k
bk:
	t = eF - base.I32_wrap_i64(Q)
	goto k
bl:
	h3 = 0
	h4 = aC - Q
	if cR-cQ-base.I64_extend_i32_u(base.B2i32(uint64(aC) < uint64(Q))) < h3 {
		goto hp
	}
	h5 = h4
hq:
	t = base.I32_wrap_i64(h5) + b4
	goto k
bm:
	h0 = 0
	h1 = aC - Q
	if cR-cQ-base.I64_extend_i32_u(base.B2i32(uint64(aC) < uint64(Q))) < h0 {
		goto hr
	}
	h2 = h1
hs:
	t = base.I32_wrap_i64(h2)
	goto k
bn:
	eK = 255
	if l11&1 != 0 {
		goto ht
	}
	eL = base.I32_wrap_i64(bR) & eK * (ad & eK)
hu:
	t = eL + b4
	goto k
bo:
	eI = 255
	if l11&1 != 0 {
		goto hv
	}
	eJ = base.I32_wrap_i64(bR) & eI * (ad & eI)
hw:
	t = b4 - eJ
	goto k
bp:
	eH = 255
	if l11&1 == 0 {
		t = base.I32_wrap_i64(bR) & eH * (ad & eH)
		goto k
	}
	t = s * base.I32_extend8_s(ad)
	goto k
bq:
	ae = ad & 255
	b5 = 0
	if s < b5 {
		goto hx
	}
	eG = b5
hy:
	aM = 31
	t = ae&(b5-s&1) ^ eG ^ ae<<1&(s<<30>>(uint(aM)%32)) ^ ae<<2&(s<<29>>(uint(aM)%32)) ^ ae<<3&(s<<28>>(uint(aM)%32)) ^ ae<<4&(s<<27>>(uint(aM)%32)) ^ ae<<5&(s<<26>>(uint(aM)%32)) ^ ae<<6&(s<<25>>(uint(aM)%32))
	goto k
hx:
	eG = ae << 7
	goto hy
hv:
	eJ = s * base.I32_extend8_s(ad)
	goto hw
ht:
	eL = s * base.I32_extend8_s(ad)
	goto hu
hr:
	h2 = h0 - h1
	goto hs
hp:
	h5 = h3 - h4
	goto hq
br:
	R = h8
	goto bs
bt:
	cS = h8 >> 63
	goto bu
bv:
	aD = ia
	goto bw
bx:
	cT = ia >> 63
	goto by
bz:
	v = base.I32_wrap_i64(aD - R)
	goto l
bA:
	v = base.I32_wrap_i64(R) + eM
	goto l
bB:
	v = eM - base.I32_wrap_i64(R)
	goto l
bC:
	ie = 0
	ig = aD - R
	if cT-cS-base.I64_extend_i32_u(base.B2i32(uint64(aD) < uint64(R))) < ie {
		goto hz
	}
	ih = ig
hA:
	v = base.I32_wrap_i64(ih) + b6
	goto l
bD:
	ib = 0
	ic = aD - R
	if cT-cS-base.I64_extend_i32_u(base.B2i32(uint64(aD) < uint64(R))) < ib {
		goto hB
	}
	id = ic
hC:
	v = base.I32_wrap_i64(id)
	goto l
bE:
	eR = 255
	if l11&1 != 0 {
		goto hD
	}
	eS = base.I32_wrap_i64(bS) & eR * (af & eR)
hE:
	v = eS + b6
	goto l
bF:
	eP = 255
	if l11&1 != 0 {
		goto hF
	}
	eQ = base.I32_wrap_i64(bS) & eP * (af & eP)
hG:
	v = b6 - eQ
	goto l
bG:
	if l11&1 == 0 {
		goto hH
	}
	v = u * base.I32_extend8_s(af)
	goto l
bH:
	ag = af & 255
	b7 = 0
	if u < b7 {
		goto hI
	}
	eN = b7
hJ:
	aN = 31
	v = ag&(b7-u&1) ^ eN ^ ag<<1&(u<<30>>(uint(aN)%32)) ^ ag<<2&(u<<29>>(uint(aN)%32)) ^ ag<<3&(u<<28>>(uint(aN)%32)) ^ ag<<4&(u<<27>>(uint(aN)%32)) ^ ag<<5&(u<<26>>(uint(aN)%32)) ^ ag<<6&(u<<25>>(uint(aN)%32))
	goto l
hI:
	eN = ag << 7
	goto hJ
hH:
	eO = 255
	v = base.I32_wrap_i64(bS) & eO * (af & eO)
	goto l
hF:
	eQ = u * base.I32_extend8_s(af)
	goto hG
hD:
	eS = u * base.I32_extend8_s(af)
	goto hE
hB:
	id = ib - ic
	goto hC
hz:
	ih = ie - ig
	goto hA
bI:
	S = ik
	goto bJ
bK:
	cU = ik >> 63
	goto bL
bM:
	aE = im
	goto bN
bO:
	cV = im >> 63
	goto bP
bQ:
	x = base.I32_wrap_i64(aE - S)
	goto m
bR:
	x = base.I32_wrap_i64(S) + eT
	goto m
bS:
	x = eT - base.I32_wrap_i64(S)
	goto m
bT:
	iq = 0
	ir = aE - S
	if cV-cU-base.I64_extend_i32_u(base.B2i32(uint64(aE) < uint64(S))) < iq {
		goto hK
	}
	is = ir
hL:
	x = base.I32_wrap_i64(is) + b8
	goto m
bU:
	in = 0
	io = aE - S
	if cV-cU-base.I64_extend_i32_u(base.B2i32(uint64(aE) < uint64(S))) < in {
		goto hM
	}
	ip = io
hN:
	x = base.I32_wrap_i64(ip)
	goto m
bV:
	eX = 255
	if l11&1 != 0 {
		goto hO
	}
	eY = base.I32_wrap_i64(bT) & eX * (ah & eX)
hP:
	x = eY + b8
	goto m
bW:
	eV = 255
	if l11&1 != 0 {
		goto hQ
	}
	eW = base.I32_wrap_i64(bT) & eV * (ah & eV)
hR:
	x = b8 - eW
	goto m
bX:
	eU = 255
	if l11&1 == 0 {
		x = base.I32_wrap_i64(bT) & eU * (ah & eU)
		goto m
	}
	x = w * base.I32_extend8_s(ah)
	goto m
hQ:
	eW = w * base.I32_extend8_s(ah)
	goto hR
hO:
	eY = w * base.I32_extend8_s(ah)
	goto hP
hM:
	ip = in - io
	goto hN
hK:
	is = iq - ir
	goto hL
bZ:
	eZ = ai << 7
	goto b0
}
func Fn17087(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f3, d, b7, c1, hs, b8, c2, mA, o, ht, hu, hv, U, hw, c3, hx int64
	var aP, c4, mB, hy, hz, hA, hB, hC, hD, aQ, c5, hE, aR, hF, c6, hG int64
	var aS, c7, hH, aT, c8, mC, hI, f4, b9, V, f5, c9, mD, hJ, f6, hK int64
	var W, da, mE, hL, hM, f7, hN, hO, ca, cb, X, f8, db, mF, hP, f9 int64
	var hQ, Y, dc, mG, hR, hS, dd, hT, ga, de, hU, Z, gb, df, mH, hV int64
	var gc, hW, aa, dg, mI, hX, hY, gd, ab, aU, cc, ac, dh, mJ, ad, mK int64
	var ge, mL, mM, gf, gg, aV, di, hZ, aW, dj, mN, h0, h1, A, dk, mO int64
	var h2, g, dl, h3, aX, dm, h4, aY, dn, h5, aZ, do, mP, h6, dp, dq int64
	var h7, a0, dr, h8, a1, ds, mQ, h9, gh, p, dt, ia, a2, du, mR, ib int64
	var ic, B, dv, mS, id, ae, dw, ie, a3, gi, dx, ig, a4, a5, dy, ih int64
	var a6, dz, ii, a7, dA, ij, a8, dB, mT, ik, cd, q, af, r, dC, mU int64
	var il, mV, ag, dD, im, ce, dE, in, cf, dF, mW, cg, dG, io, ch, dH int64
	var mX, ip, mY, ah, dI, mZ, iq, m0, ai, dJ, ir, ci, dK, is, cj, dL int64
	var it, ck, dM, iu, cl, dN, iv, cm, dO, m1, iw, m2, a9, dP, m3, ix int64
	var m4, ba, dQ, m5, e, bb, dR, iy, bc, iz, dS, iA, bd, iB, iC, dT int64
	var m6, iD, iE, iF, iG, iH, gj, s, dU, C, dV, m7, iI, dW, gk, be int64
	var dX, iJ, cn, dY, iK, co, dZ, iL, cp, d0, iM, cq, d1, m8, m9, bf int64
	var d2, na, iN, cr, aj, gl, d3, nb, iO, gm, iP, ak, d4, iQ, bg, d5 int64
	var nc, iR, gn, al, gp, d6, iS, bh, d7, iT, bi, d8, nd, iU, gq, gr int64
	var t, gs, cs, d9, ne, iV, ea, D, eb, iW, bj, iX, ec, iY, bk, ed int64
	var iZ, bl, ee, i0, bm, ef, nf, i1, eg, am, eh, i2, bn, ei, ng, i3 int64
	var i4, E, ej, nh, i5, an, ek, i6, bo, el, i7, gt, i8, ao, gu, em int64
	var ni, i9, F, ja, ct, en, jb, bp, eo, nj, jc, jd, gv, u, gw, cu int64
	var ep, nk, je, eq, G, er, jf, bq, es, nl, jg, jh, ap, nm, et, ji int64
	var br, eu, nn, jj, jk, H, ev, no, jl, aq, ew, jm, bs, ex, jn, gx int64
	var jo, ar, gy, ey, np, jp, I, jq, ez, nq, jr, cv, as, eA, js, bt int64
	var eB, nr, jt, ju, at, eC, jv, bu, eD, ns, jw, jx, J, jy, eE, nt int64
	var jz, au, eF, jA, bv, eG, jB, gz, jC, av, gA, eH, nu, jD, K, jE int64
	var eI, jF, bw, eJ, nv, jG, bx, aw, eK, jH, by, eL, nw, jI, jJ, ax int64
	var eM, jK, bz, eN, nx, jL, jM, ay, eO, ny, jN, bA, eP, jO, cw, eQ int64
	var jP, jQ, jR, gB, az, eR, nz, jS, aA, jT, eS, jU, cx, eT, jV, cy int64
	var eU, jW, cz, eV, jX, cA, eW, jY, cB, eX, nA, nB, bB, eY, nC, jZ int64
	var cC, aB, gC, eZ, nD, j0, gD, j1, aC, e0, j2, bC, e1, nE, j3, gE int64
	var aD, e2, j4, bD, e3, j5, bE, e4, nF, j6, gF, gG, v, gH, cD, e5 int64
	var nG, j7, e6, L, e7, j8, bF, e8, nH, j9, ka, aE, e9, kb, bG, fa int64
	var kc, bH, fb, nI, kd, gI, aF, fc, ke, bI, kf, fd, kg, bJ, kh, fe int64
	var nJ, ki, kj, kk, gJ, kl, N, ff, fg, nK, km, fh, gK, aG, fi, kn int64
	var bK, fj, nL, ko, kp, bL, fk, kq, cE, fl, kr, cF, fm, nM, nN, nO int64
	var cG, aH, gL, gM, nP, ks, n, gN, bM, w, gO, bN, nQ, bO, nR, c int64
	var nS, kt, ku, j, bP, nT, bQ, nU, nV, x, fn, bR, k, kv, kw, gP int64
	var kx, fo, aI, ky, h, i, kz, cH, fp, cI, kA, O, P, nW, nX, bS int64
	var fq, kB, bT, kC, nY, fr, kD, bU, nZ, kE, fs, n0, kF, kG, kH, gQ int64
	var kI, ft, Q, fu, n1, kJ, y, gR, fv, kK, bV, fw, n2, kL, kM, bW int64
	var fx, kN, cJ, fy, kO, cK, fz, kP, cL, fA, n3, R, n4, n5, kQ, z int64
	var gS, gT, fB, n6, n7, n8, gU, kR, kS, S, kT, gV, n9, cM, cN, gW int64
	var fC, oa, kU, bX, fD, ob, kV, cO, aJ, gX, fE, oc, kW, gY, kX, fF int64
	var kY, fG, cP, gZ, fH, od, kZ, k0, g0, k1, k2, oe, k3, cQ, cR, g1 int64
	var fI, of, k4, bY, fJ, og, k5, cS, aK, g2, fK, oh, k6, g3, k7, fL int64
	var cT, fM, k8, bZ, fN, oi, k9, cU, g4, la, b0, fO, oj int64
	var ok, ol, om, on, lb, oo, op, oq, or, os, ot, ou, ov, ow, ox, oy int32
	var oz, oA, oB, lc, ld, oC, oD, le, lf, oE, lg, lh, oF, oG, li, lj int32
	var oH, lk, ll, lm, oI, oJ, ln, lo, oK, oL, oM, oN, oO, oP, oQ, oR int32
	var oS, oT, oU, oV, oW, oX, oY, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var o8, o9, pa, pb, pc, pd, pe, pf, pg, ph, pi, pj, pk, pl, pm, pn int32
	var po, pp, pq, pr, ps, pt, pu, pv, pw, px, py, pz, pA, pB, pC, pD int32
	var pE, pF, pG, pH, pI, pJ, pK, pL, pM, lp, pN, g5, pO, lq, pP, cV int32
	var lr, g6, pQ, pR, fP, ls, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1 int32
	var p2, fQ, lt, p3, p4, lu, lv, p5, p6, p7, p8, p9, qa, qb, qc, cW int32
	var g7, lw, g8, fR, lx, qd, qe, fS, g9, ha, qf, qg, qh, qi, qj, qk int32
	var ql, qm, qn, qo, qp, qq, qr, qs, qt, qu, ly, qv, qw, lz, qx, qy int32
	var lA, qz, lB, qA, b1, lC, hb, fT, lD, qB, qC, fU, hc, hd, qD, qE int32
	var qF, qG, qH, qI, qJ, qK, qL, qM, qN, lE, qO, qP, lF, qQ, qR, qS int32
	var qT, qU, qV, qW, qX, qY, qZ, q0, q1, q2, lG, q3, q4, lH, q5, q6 int32
	var q7, q8, q9, ra, rb, rc, rd, re, rf, rg, rh, ri, lI, rj, rk, lJ int32
	var rl, rm, rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, fV, lK, rx, ry int32
	var lL, lM, rz, rA, rB, rC, rD, rE, rF, rG, he, fW, lN, rH, rI, fX int32
	var hf, hg, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, lO, rV int32
	var hh, rW, lP, rX, cX, lQ, hi, rY, rZ, fY, lR, r0, r1, r2, r3, r4 int32
	var r5, r6, r7, r8, lS, hj, cY, lT, hk, lU, r9, sa, lV, f, sb, hl int32
	var aL, b2, b3, cZ, hm, lW, lX, sc, sd, lY, lZ, se, sf, sg, sh, si int32
	var l5, l6, sj, sk, sl, sm, sn, so, sp, sq, l7, l8, sr, ss, l9, ma int32
	var mb, st, su, sv, sw, sx, sy, sz, mc, md, c0, hn, me, aM, aN, l int32
	var b4, mf, mg, mh, ho, fZ, aO, mi, mj, b5, b6, hp, mk, ml, mm, T int32
	var mn, sA, sB, sC, sD, sE, sF, sG, hq, sH, sI, f0, sJ, sK, sL, sM int32
	var sN, sO, sP, sQ, sR, mo, mp, mq, hr, sS, sT, mr, ms, sU, sV, sW int32
	var f1, mt, sX, sY, mu, mv, sZ, s0, s1, f2, mw, s2, s3, mx, my, mz int32
	var s4, s5, s6, s7, s8, s9 int32
	f3 = m.G0
	d = f3 - 160
	m.G0 = d
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	b7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(b7) {
		goto C
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ok = 3
	if guarded && uint64(c1+b7) >= m.MaxMem || !guarded && uint64(c1+b7)|(m.MemSize.Load()-uint64(c1+b7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c1+b7))) = uint8(ok)
	hs = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	b8 = hs + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = b8
	if 32766 < uint64(hs) {
		goto C
	}
	c2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ol = 64
	if guarded && uint64(c2+b8) >= m.MaxMem || !guarded && uint64(c2+b8)|(m.MemSize.Load()-uint64(c2+b8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c2+b8))) = uint8(ol)
	mA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mA + 1
at:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+132)) >= 1<<48 {
		panic(oob{})
	}
	on = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	lb = on + 1
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = lb
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+92)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2)+88)) = lb
	o = l4 << 1
	oo = base.B2i32(l4 == 0)
	if l4 == 0 {
		goto D
	}
	ht = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(ht) <= 32767 {
		goto au
	}
	ot = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(ot)
	ou = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	hC = 1
	if uint64(o) <= uint64(hC) {
		goto av
	}
	hD = o
aw:
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = ou + base.I32_wrap_i64(hD)
D:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+136)) >= 1<<48 {
		panic(oob{})
	}
	ov = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(ov) < 8 {
		goto ax
	}
ay:
	aQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(aQ) <= 32767 {
		goto az
	}
	hF = aQ
aA:
	ox = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(ox)
	f4 = hF
E:
	oB = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oB)
	b9 = f4
aB:
	lc = base.I32_wrap_i64(o)
	if 64 <= uint64(l4) {
		goto aC
	}
	W = b9
	lf = lc
aD:
	if 32767 < uint64(W) {
		hM = W
		goto F
	}
	da = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(da+W) >= m.MaxMem || !guarded && uint64(da+W)|(m.MemSize.Load()-uint64(da+W+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(da+W))) = uint8(lf)
	mE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hL = mE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hL
	f7 = hL
aE:
	if l4 == 0 {
		goto aF
	}
	hN = 1
	if uint64(o) <= uint64(hN) {
		goto aG
	}
	hO = o
aH:
	ca = f7
	cb = 0
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = base.I32_wrap_i64(cb)
	if 128 <= uint64(cb) {
		goto aJ
	}
	Y = ca
	lj = lg
aK:
	if 32767 < uint64(Y) {
		hS = Y
		goto G
	}
	dc = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dc+Y) >= m.MaxMem || !guarded && uint64(dc+Y)|(m.MemSize.Load()-uint64(dc+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dc+Y))) = uint8(lj)
	mG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hR = mG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hR
	dd = hR
aL:
	hT = cb + 1
	if hT != hO {
		ca = dd
		cb = hT
		goto aI
	}
	ga = o - 1
	lk = base.I32_wrap_i64(ga)
	if uint64(ga) < 128 {
		aa = dd
		lo = lk
		goto aM
	}
	de = dd
	hU = ga
	ll = lk
aN:
	if 32767 < uint64(de) {
		hY = de
		goto H
	}
	Z = de
	gb = hU
	lm = ll
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(Z) <= 32767 {
		goto aP
	}
	oJ = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oJ)
	gc = Z
aQ:
	hW = int64(uint64(gb) >> 7)
	ln = base.I32_wrap_i64(hW)
	if base.B2i32(uint64(gb) < 16384) == 0 {
		Z = gc
		gb = hW
		lm = ln
		goto aO
	}
	aa = gc
	lo = ln
aM:
	if 32767 < uint64(aa) {
		hY = aa
		goto H
	}
	dg = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(dg+aa) >= m.MaxMem || !guarded && uint64(dg+aa)|(m.MemSize.Load()-uint64(dg+aa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dg+aa))) = uint8(lo)
	mI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hX = mI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hX
	gd = hX
aR:
	if oo == 0 {
		goto aS
	}
	b0 = gd
aT:
	if uint64(b0) <= 32767 {
		goto aU
	}
	s8 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(s8)
aV:
	s9 = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = s9 - 1
	m.G0 = d + 160
	m.StepsLeft = b
	return
C:
	om = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(om)
	goto at
au:
	hu = 1
	if uint64(o) <= uint64(hu) {
		goto aW
	}
	hv = o
aX:
	U = ht
	hw = hv
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 32767 < uint64(U) {
		hz = U
		goto I
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	op = 2
	if guarded && uint64(c3+U) >= m.MaxMem || !guarded && uint64(c3+U)|(m.MemSize.Load()-uint64(c3+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c3+U))) = uint8(op)
	hx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aP = hx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aP
	if 32766 < uint64(hx) {
		hz = aP
		goto I
	}
	c4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oq = 64
	if guarded && uint64(c4+aP) >= m.MaxMem || !guarded && uint64(c4+aP)|(m.MemSize.Load()-uint64(c4+aP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c4+aP))) = uint8(oq)
	mB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hy = mB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hy
	hA = hy
aZ:
	os = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = os + 1
	hB = hw - 1
	if hB != 0 {
		U = hA
		hw = hB
		goto aY
	}
	goto D
aW:
	hv = hu
	goto aX
I:
	or = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(or)
	hA = hz
	goto aZ
av:
	hD = hC
	goto aw
ax:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 8
	goto ay
a0:
	c6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oy = 8
	if guarded && uint64(c6+aR) >= m.MaxMem || !guarded && uint64(c6+aR)|(m.MemSize.Load()-uint64(c6+aR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c6+aR))) = uint8(oy)
	hG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aS = hG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aS
	if 32766 < uint64(hG) {
		f4 = aS
		goto E
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oz = 167
	if guarded && uint64(c7+aS) >= m.MaxMem || !guarded && uint64(c7+aS)|(m.MemSize.Load()-uint64(c7+aS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c7+aS))) = uint8(oz)
	hH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aT = hH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aT
	if 32766 < uint64(hH) {
		f4 = aT
		goto E
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oA = 14
	if guarded && uint64(c8+aT) >= m.MaxMem || !guarded && uint64(c8+aT)|(m.MemSize.Load()-uint64(c8+aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c8+aT))) = uint8(oA)
	mC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hI = mC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hI
	b9 = hI
	goto aB
az:
	c5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	ow = 32
	if guarded && uint64(c5+aQ) >= m.MaxMem || !guarded && uint64(c5+aQ)|(m.MemSize.Load()-uint64(c5+aQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c5+aQ))) = uint8(ow)
	hE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aR = hE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aR
	if uint64(hE) < 32767 {
		goto a0
	}
	hF = aR
	goto aA
F:
	oE = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oE)
	f7 = hM
	goto aE
aC:
	if 32767 < uint64(b9) {
		hM = b9
		goto F
	}
	V = b9
	f5 = o
	ld = lc
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(V) <= 32767 {
		goto a2
	}
	oD = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oD)
	f6 = V
a3:
	hK = int64(uint64(f5) >> 7)
	le = base.I32_wrap_i64(hK)
	if base.B2i32(uint64(f5) < 16384) == 0 {
		V = f6
		f5 = hK
		ld = le
		goto a1
	}
	W = f6
	lf = le
	goto aD
a2:
	c9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	oC = ld | 128
	if guarded && uint64(c9+V) >= m.MaxMem || !guarded && uint64(c9+V)|(m.MemSize.Load()-uint64(c9+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c9+V))) = uint8(oC)
	mD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hJ = mD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hJ
	f6 = hJ
	goto a3
H:
	oK = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oK)
	gd = hY
	goto aR
aF:
	de = f7
	hU = -1
	ll = 255
	goto aN
aG:
	hO = hN
	goto aH
G:
	oH = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oH)
	dd = hS
	goto aL
aJ:
	if 32767 < uint64(ca) {
		hS = ca
		goto G
	}
	X = ca
	f8 = cb
	lh = lg
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(X) <= 32767 {
		goto a5
	}
	oG = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oG)
	f9 = X
a6:
	hQ = int64(uint64(f8) >> 7)
	li = base.I32_wrap_i64(hQ)
	if base.B2i32(uint64(f8) < 16384) == 0 {
		X = f9
		f8 = hQ
		lh = li
		goto a4
	}
	Y = f9
	lj = li
	goto aK
a5:
	db = *(*int64)(unsafe.Add(a, uint64(l0)))
	oF = lh | 128
	if guarded && uint64(db+X) >= m.MaxMem || !guarded && uint64(db+X)|(m.MemSize.Load()-uint64(db+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(db+X))) = uint8(oF)
	mF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hP = mF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hP
	f9 = hP
	goto a6
aP:
	df = *(*int64)(unsafe.Add(a, uint64(l0)))
	oI = lm | 128
	if guarded && uint64(df+Z) >= m.MaxMem || !guarded && uint64(df+Z)|(m.MemSize.Load()-uint64(df+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(df+Z))) = uint8(oI)
	mH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	hV = mH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = hV
	gc = hV
	goto aQ
aS:
	ab = l2 + 24
	if guarded {
		if uint64(l3) >= m.MaxMem {
			panic(oob{})
		}
	}
	aU = gd
	cc = 0
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(l3+cc)|(m.MemSize.Load()-uint64(l3+cc+1)) >= 1<<48 {
		panic(oob{})
	}
	ac = int64(*(*uint8)(unsafe.Add(a, uint64(l3+cc))))
	if uint64(aU) <= 32767 {
		goto a8
	}
	oM = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oM)
a9:
	oN = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = oN - 1
	ad = ab + ac<<2
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	mK = int64(*(*uint32)(unsafe.Add(a, uint64(ad))))
	ge = mK * 56
	mL = *(*int64)(unsafe.Add(a, uint64(l2)))
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+144)) >= 1<<48 {
		panic(oob{})
	}
	oO = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+143)))
	if oO != 0 {
		goto ba
	}
	gf = ac
bb:
	gg = mL + ge
	oP = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(oP) < 2 {
		goto bc
	}
bd:
	aV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(aV) {
		h1 = aV
		goto J
	}
	di = *(*int64)(unsafe.Add(a, uint64(l0)))
	oQ = 32
	if guarded && uint64(di+aV) >= m.MaxMem || !guarded && uint64(di+aV)|(m.MemSize.Load()-uint64(di+aV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(di+aV))) = uint8(oQ)
	hZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aW = hZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aW
	if 32766 < uint64(hZ) {
		h1 = aW
		goto J
	}
	dj = *(*int64)(unsafe.Add(a, uint64(l0)))
	oR = 2
	if guarded && uint64(dj+aW) >= m.MaxMem || !guarded && uint64(dj+aW)|(m.MemSize.Load()-uint64(dj+aW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dj+aW))) = uint8(oR)
	mN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h0 = mN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h0
	A = h0
be:
	oT = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+137)))
	if oT == 0 {
		g = A
		goto K
	}
	if uint64(A) <= 32767 {
		goto bf
	}
	oV = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oV)
	g = A
K:
	oW = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+138)))
	if oW != 0 {
		goto bg
	}
	if 32767 < uint64(g) {
		gh = g
		goto q
	}
	dq = *(*int64)(unsafe.Add(a, uint64(l0)))
	o2 = 40
	if guarded && uint64(dq+g) >= m.MaxMem || !guarded && uint64(dq+g)|(m.MemSize.Load()-uint64(dq+g+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dq+g))) = uint8(o2)
	h7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a0 = h7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a0
	if 32766 < uint64(h7) {
		gh = a0
		goto q
	}
	dr = *(*int64)(unsafe.Add(a, uint64(l0)))
	o3 = 2
	if guarded && uint64(dr+a0) >= m.MaxMem || !guarded && uint64(dr+a0)|(m.MemSize.Load()-uint64(dr+a0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dr+a0))) = uint8(o3)
	h8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a1 = h8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a1
	if 32766 < uint64(h8) {
		gh = a1
		goto q
	}
	ds = *(*int64)(unsafe.Add(a, uint64(l0)))
	o4 = 0
	if guarded && uint64(ds+a1) >= m.MaxMem || !guarded && uint64(ds+a1)|(m.MemSize.Load()-uint64(ds+a1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ds+a1))) = uint8(o4)
	mQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h9 = mQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h9
	p = h9
r:
	o6 = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if o6 == 0 {
		goto bh
	}
bi:
	if 32767 < uint64(p) {
		ic = p
		goto L
	}
	dt = *(*int64)(unsafe.Add(a, uint64(l0)))
	o7 = 32
	if guarded && uint64(dt+p) >= m.MaxMem || !guarded && uint64(dt+p)|(m.MemSize.Load()-uint64(dt+p+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dt+p))) = uint8(o7)
	ia = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a2 = ia + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a2
	if 32766 < uint64(ia) {
		ic = a2
		goto L
	}
	du = *(*int64)(unsafe.Add(a, uint64(l0)))
	o8 = 1
	if guarded && uint64(du+a2) >= m.MaxMem || !guarded && uint64(du+a2)|(m.MemSize.Load()-uint64(du+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(du+a2))) = uint8(o8)
	mR = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ib = mR + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ib
	B = ib
bj:
	pa = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+137)))
	if pa != 0 {
		goto bk
	}
	ae = B
bl:
	if 32767 < uint64(ae) {
		gi = ae
		goto M
	}
	dw = *(*int64)(unsafe.Add(a, uint64(l0)))
	pc = 41
	if guarded && uint64(dw+ae) >= m.MaxMem || !guarded && uint64(dw+ae)|(m.MemSize.Load()-uint64(dw+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dw+ae))) = uint8(pc)
	ie = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a3 = ie + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a3
	if uint64(ie) < 32767 {
		goto bm
	}
	gi = a3
M:
	pd = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pd)
	cd = gi
	q = l0 + 136
l:
	pk = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q))) = uint8(pk)
	af = cd
	r = q
bn:
	pl = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+137)))
	if pl == 0 {
		ag = af
		goto N
	}
	if uint64(af) <= 32767 {
		goto bo
	}
	pn = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pn)
	mV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ag = mV
N:
	if 32767 < uint64(ag) {
		goto s
	}
	dD = *(*int64)(unsafe.Add(a, uint64(l0)))
	po = 41
	if guarded && uint64(dD+ag) >= m.MaxMem || !guarded && uint64(dD+ag)|(m.MemSize.Load()-uint64(dD+ag+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dD+ag))) = uint8(po)
	im = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ce = im + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ce
	if 32766 < uint64(im) {
		goto s
	}
	dE = *(*int64)(unsafe.Add(a, uint64(l0)))
	pp = 3
	if guarded && uint64(dE+ce) >= m.MaxMem || !guarded && uint64(dE+ce)|(m.MemSize.Load()-uint64(dE+ce+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dE+ce))) = uint8(pp)
	in = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cf = in + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cf
	if 32766 < uint64(in) {
		goto s
	}
	dF = *(*int64)(unsafe.Add(a, uint64(l0)))
	pq = 0
	if guarded && uint64(dF+cf) >= m.MaxMem || !guarded && uint64(dF+cf)|(m.MemSize.Load()-uint64(dF+cf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dF+cf))) = uint8(pq)
	mW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mW + 1
bp:
	ps = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if ps == 0 {
		goto bq
	}
br:
	cg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if 32767 < uint64(cg) {
		goto O
	}
	dG = *(*int64)(unsafe.Add(a, uint64(l0)))
	pt = 32
	if guarded && uint64(dG+cg) >= m.MaxMem || !guarded && uint64(dG+cg)|(m.MemSize.Load()-uint64(dG+cg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dG+cg))) = uint8(pt)
	io = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ch = io + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ch
	if 32766 < uint64(io) {
		goto O
	}
	dH = *(*int64)(unsafe.Add(a, uint64(l0)))
	pu = 1
	if guarded && uint64(dH+ch) >= m.MaxMem || !guarded && uint64(dH+ch)|(m.MemSize.Load()-uint64(dH+ch+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dH+ch))) = uint8(pu)
	mX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ip = mX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ip
	ah = ip
bs:
	pw = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+137)))
	if pw == 0 {
		ai = ah
		goto P
	}
	if uint64(ah) <= 32767 {
		goto bt
	}
	py = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(py)
	m0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ai = m0
P:
	if 32767 < uint64(ai) {
		goto g
	}
	dJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	pz = 41
	if guarded && uint64(dJ+ai) >= m.MaxMem || !guarded && uint64(dJ+ai)|(m.MemSize.Load()-uint64(dJ+ai+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dJ+ai))) = uint8(pz)
	ir = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ci = ir + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ci
	if 32766 < uint64(ir) {
		goto g
	}
	dK = *(*int64)(unsafe.Add(a, uint64(l0)))
	pA = 3
	if guarded && uint64(dK+ci) >= m.MaxMem || !guarded && uint64(dK+ci)|(m.MemSize.Load()-uint64(dK+ci+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dK+ci))) = uint8(pA)
	is = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cj = is + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cj
	if 32767 <= uint64(is) {
		goto g
	}
	dL = *(*int64)(unsafe.Add(a, uint64(l0)))
	pB = 248
	if guarded && uint64(dL+cj) >= m.MaxMem || !guarded && uint64(dL+cj)|(m.MemSize.Load()-uint64(dL+cj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dL+cj))) = uint8(pB)
	it = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ck = it + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ck
	if 32766 < uint64(it) {
		goto g
	}
	dM = *(*int64)(unsafe.Add(a, uint64(l0)))
	pC = 183
	if guarded && uint64(dM+ck) >= m.MaxMem || !guarded && uint64(dM+ck)|(m.MemSize.Load()-uint64(dM+ck+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dM+ck))) = uint8(pC)
	iu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cl = iu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cl
	if 32766 < uint64(iu) {
		goto g
	}
	dN = *(*int64)(unsafe.Add(a, uint64(l0)))
	pD = 191
	if guarded && uint64(dN+cl) >= m.MaxMem || !guarded && uint64(dN+cl)|(m.MemSize.Load()-uint64(dN+cl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dN+cl))) = uint8(pD)
	iv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cm = iv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cm
	if 32767 <= uint64(iv) {
		goto g
	}
	dO = *(*int64)(unsafe.Add(a, uint64(l0)))
	pE = 4
	if guarded && uint64(dO+cm) >= m.MaxMem || !guarded && uint64(dO+cm)|(m.MemSize.Load()-uint64(dO+cm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dO+cm))) = uint8(pE)
	m1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iw = m1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iw
	a9 = iw
bu:
	if uint64(a9) <= 32767 {
		goto bv
	}
	pH = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pH)
	m4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ba = m4
bw:
	if uint64(ba) <= 32767 {
		goto bx
	}
	pJ = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r))) = uint8(pJ)
by:
	pK = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(pK) < 3 {
		goto bz
	}
bA:
	e = gg + 674064
	bb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bb) <= 32767 {
		goto bB
	}
	iz = bb
bC:
	pM = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pM)
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+40)) >= 1<<48 {
		panic(oob{})
	}
	lp = int32(*(*uint16)(unsafe.Add(a, uint64(e)+38)))
	iE = base.I64_extend_i32_u(lp) & 65535
	iF = iz
	iG = gg + 674102
	lq = lp
bD:
	pP = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pP)
	iH = iE
	gj = iF
	s = iG
	cV = lq
bE:
	lr = 0
	if base.B2i32(cV&64 == lr)&base.B2i32(uint32(cV&65535) <= 127) == lr {
		goto bF
	}
	be = gj
	ls = cV
bG:
	if uint64(be) < 32768 {
		goto bH
	}
bI:
	pT = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pT)
t:
	pY = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pY)
bJ:
	pZ = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = pZ + 1
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	m9 = *(*int64)(unsafe.Add(a, uint64(e)))
	m.StepsLeft = b - 1
	Fn17093(m, l0, m9, 66)
	a = m.M
	b = m.StepsLeft
	bf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bf) <= 32767 {
		goto bK
	}
	p1 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(p1)
	cr = bf
bL:
	p2 = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	fQ = p2 - 1
	if 128 <= uint32(fQ) {
		goto bM
	}
	ak = cr
	lv = fQ
bN:
	if 32768 <= uint64(ak) {
		gn = ak
		goto u
	}
	d4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(d4+ak) >= m.MaxMem || !guarded && uint64(d4+ak)|(m.MemSize.Load()-uint64(d4+ak+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d4+ak))) = uint8(lv)
	iQ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bg = iQ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bg
	if 32766 < uint64(iQ) {
		gn = bg
		goto u
	}
	d5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	p5 = 11
	if guarded && uint64(d5+bg) >= m.MaxMem || !guarded && uint64(d5+bg)|(m.MemSize.Load()-uint64(d5+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d5+bg))) = uint8(p5)
	nc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iR = nc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iR
	al = iR
bO:
	p7 = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = p7 - 1
	p8 = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(p8) < 11 {
		goto bP
	}
bQ:
	gp = int64(1) << (uint(gf) % 64)
	if 32767 < uint64(al) {
		gq = al
		goto v
	}
	d6 = *(*int64)(unsafe.Add(a, uint64(l0)))
	p9 = 32
	if guarded && uint64(d6+al) >= m.MaxMem || !guarded && uint64(d6+al)|(m.MemSize.Load()-uint64(d6+al+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d6+al))) = uint8(p9)
	iS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bh = iS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bh
	if 32767 <= uint64(iS) {
		gq = bh
		goto v
	}
	d7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qa = 11
	if guarded && uint64(d7+bh) >= m.MaxMem || !guarded && uint64(d7+bh)|(m.MemSize.Load()-uint64(d7+bh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d7+bh))) = uint8(qa)
	iT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bi = iT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bi
	if 32766 < uint64(iT) {
		gq = bi
		goto v
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qb = 66
	if guarded && uint64(d8+bi) >= m.MaxMem || !guarded && uint64(d8+bi)|(m.MemSize.Load()-uint64(d8+bi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d8+bi))) = uint8(qb)
	nd = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iU = nd + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iU
	gr = iU
bR:
	cW = base.I32_wrap_i64(gp)
	g7 = cW & 64
	lw = base.B2i32(g7 == 0) & base.B2i32(uint64(gf) < 7)
	if lw != 0 {
		goto bS
	}
	t = gr
	gs = gp
	g8 = g7
	fR = cW
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = gs >> 7
	if cs == -1 {
		goto bT
	}
	lx = 0
bU:
	if lx != 0 {
		D = t
		ha = fR
		goto R
	}
	if uint64(t) <= 32767 {
		goto bV
	}
	qe = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qe)
	ea = t
bW:
	fS = base.I32_wrap_i64(cs)
	g9 = fS & 64
	if 127 < uint64(cs) {
		t = ea
		gs = cs
		g8 = g9
		fR = fS
		goto Q
	}
	if g9 != 0 {
		t = ea
		gs = cs
		g8 = g9
		fR = fS
		goto Q
	}
	D = ea
	ha = fS
R:
	if uint64(D) < 32768 {
		goto bX
	}
	iX = D
bY:
	qg = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qg)
	eg = iX
w:
	ql = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(ql)
	am = eg
bZ:
	qm = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = qm + 1
	qn = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if qn == 0 {
		goto b0
	}
b1:
	if 32767 < uint64(am) {
		i4 = am
		goto S
	}
	eh = *(*int64)(unsafe.Add(a, uint64(l0)))
	qo = 32
	if guarded && uint64(eh+am) >= m.MaxMem || !guarded && uint64(eh+am)|(m.MemSize.Load()-uint64(eh+am+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eh+am))) = uint8(qo)
	i2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bn = i2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bn
	if 32766 < uint64(i2) {
		i4 = bn
		goto S
	}
	ei = *(*int64)(unsafe.Add(a, uint64(l0)))
	qp = 1
	if guarded && uint64(ei+bn) >= m.MaxMem || !guarded && uint64(ei+bn)|(m.MemSize.Load()-uint64(ei+bn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ei+bn))) = uint8(qp)
	ng = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i3 = ng + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i3
	E = i3
b2:
	qr = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+137)))
	if qr != 0 {
		goto b3
	}
	an = E
b4:
	if 32767 < uint64(an) {
		ct = an
		goto m
	}
	ek = *(*int64)(unsafe.Add(a, uint64(l0)))
	qt = 40
	if guarded && uint64(ek+an) >= m.MaxMem || !guarded && uint64(ek+an)|(m.MemSize.Load()-uint64(ek+an+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ek+an))) = uint8(qt)
	i6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bo = i6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bo
	if 32766 < uint64(i6) {
		ct = bo
		goto m
	}
	el = *(*int64)(unsafe.Add(a, uint64(l0)))
	qu = 2
	if guarded && uint64(el+bo) >= m.MaxMem || !guarded && uint64(el+bo)|(m.MemSize.Load()-uint64(el+bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(el+bo))) = uint8(qu)
	i7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gt = i7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gt
	if 32766 < uint64(i7) {
		ct = gt
		goto m
	}
	i8 = ge + 674096
	ao = gt
	gu = i8
	ly = base.I32_wrap_i64(i8)
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(ao) <= 32767 {
		goto b6
	}
	qw = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qw)
	F = ao
b7:
	ja = int64(uint64(gu) >> 7)
	lz = base.I32_wrap_i64(ja)
	if base.B2i32(uint64(gu) < 16384) == 0 {
		ao = F
		gu = ja
		ly = lz
		goto b5
	}
	if uint64(F) < 32768 {
		goto b8
	}
	ct = F
m:
	qx = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qx)
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+36)) >= 1<<48 {
		panic(oob{})
	}
	qy = *(*int32)(unsafe.Add(a, uint64(e)+32))
	jd = ct
	lB = qy
b9:
	qA = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qA)
	gv = jd
	b1 = lB
ca:
	lC = b1 & 64
	if base.B2i32(lC == 0)&base.B2i32(uint32(b1) <= 127) != 0 {
		G = gv
		hd = b1
		goto T
	}
	u = gv
	gw = base.I64_extend_i32_s(b1)
	hb = lC
	fT = b1
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = gw >> 7
	if cu == -1 {
		goto cb
	}
	lD = 0
cc:
	if lD != 0 {
		G = u
		hd = fT
		goto T
	}
	if uint64(u) <= 32767 {
		goto cd
	}
	qC = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qC)
	eq = u
ce:
	fU = base.I32_wrap_i64(cu)
	hc = fU & 64
	if 127 < uint64(cu) {
		u = eq
		gw = cu
		hb = hc
		fT = fU
		goto U
	}
	if hc != 0 {
		u = eq
		gw = cu
		hb = hc
		fT = fU
		goto U
	}
	G = eq
	hd = fU
T:
	if 32768 <= uint64(G) {
		jh = G
		goto V
	}
	er = *(*int64)(unsafe.Add(a, uint64(l0)))
	qD = hd & 127
	if guarded && uint64(er+G) >= m.MaxMem || !guarded && uint64(er+G)|(m.MemSize.Load()-uint64(er+G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(er+G))) = uint8(qD)
	jf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bq = jf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bq
	if 32766 < uint64(jf) {
		jh = bq
		goto V
	}
	es = *(*int64)(unsafe.Add(a, uint64(l0)))
	qE = 71
	if guarded && uint64(es+bq) >= m.MaxMem || !guarded && uint64(es+bq)|(m.MemSize.Load()-uint64(es+bq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(es+bq))) = uint8(qE)
	nl = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jg = nl + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jg
	ap = jg
cf:
	nm = *(*int64)(unsafe.Add(a, uint64(e)))
	qG = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if qG == 0 {
		goto cg
	}
ch:
	if 32767 < uint64(ap) {
		jk = ap
		goto W
	}
	et = *(*int64)(unsafe.Add(a, uint64(l0)))
	qH = 32
	if guarded && uint64(et+ap) >= m.MaxMem || !guarded && uint64(et+ap)|(m.MemSize.Load()-uint64(et+ap+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(et+ap))) = uint8(qH)
	ji = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	br = ji + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = br
	if 32766 < uint64(ji) {
		jk = br
		goto W
	}
	eu = *(*int64)(unsafe.Add(a, uint64(l0)))
	qI = 1
	if guarded && uint64(eu+br) >= m.MaxMem || !guarded && uint64(eu+br)|(m.MemSize.Load()-uint64(eu+br+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eu+br))) = uint8(qI)
	nn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jj = nn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jj
	H = jj
ci:
	qK = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+137)))
	if qK != 0 {
		goto cj
	}
	aq = H
ck:
	if 32767 < uint64(aq) {
		cv = aq
		goto i
	}
	ew = *(*int64)(unsafe.Add(a, uint64(l0)))
	qM = 41
	if guarded && uint64(ew+aq) >= m.MaxMem || !guarded && uint64(ew+aq)|(m.MemSize.Load()-uint64(ew+aq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ew+aq))) = uint8(qM)
	jm = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bs = jm + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bs
	if 32766 < uint64(jm) {
		cv = bs
		goto i
	}
	ex = *(*int64)(unsafe.Add(a, uint64(l0)))
	qN = 3
	if guarded && uint64(ex+bs) >= m.MaxMem || !guarded && uint64(ex+bs)|(m.MemSize.Load()-uint64(ex+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ex+bs))) = uint8(qN)
	jn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gx = jn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gx
	if 32766 < uint64(jn) {
		cv = gx
		goto i
	}
	jo = ge + 674072
	ar = gx
	gy = jo
	lE = base.I32_wrap_i64(jo)
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(ar) <= 32767 {
		goto cm
	}
	qP = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qP)
	I = ar
cn:
	jq = int64(uint64(gy) >> 7)
	lF = base.I32_wrap_i64(jq)
	if base.B2i32(uint64(gy) < 16384) == 0 {
		ar = I
		gy = jq
		lE = lF
		goto cl
	}
	if 32767 < uint64(I) {
		cv = I
		goto i
	}
	ez = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(ez+I) >= m.MaxMem || !guarded && uint64(ez+I)|(m.MemSize.Load()-uint64(ez+I+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ez+I))) = uint8(lF)
	nq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jr = nq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jr
	as = jr
co:
	qR = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(qR) < 10 {
		goto cp
	}
cq:
	if 32767 < uint64(as) {
		ju = as
		goto X
	}
	eA = *(*int64)(unsafe.Add(a, uint64(l0)))
	qS = 34
	if guarded && uint64(eA+as) >= m.MaxMem || !guarded && uint64(eA+as)|(m.MemSize.Load()-uint64(eA+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eA+as))) = uint8(qS)
	js = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bt = js + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bt
	if 32766 < uint64(js) {
		ju = bt
		goto X
	}
	eB = *(*int64)(unsafe.Add(a, uint64(l0)))
	qT = 10
	if guarded && uint64(eB+bt) >= m.MaxMem || !guarded && uint64(eB+bt)|(m.MemSize.Load()-uint64(eB+bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eB+bt))) = uint8(qT)
	nr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jt = nr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jt
	at = jt
cr:
	qV = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if qV == 0 {
		goto cs
	}
ct:
	if 32767 < uint64(at) {
		jx = at
		goto Y
	}
	eC = *(*int64)(unsafe.Add(a, uint64(l0)))
	qW = 32
	if guarded && uint64(eC+at) >= m.MaxMem || !guarded && uint64(eC+at)|(m.MemSize.Load()-uint64(eC+at+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eC+at))) = uint8(qW)
	jv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bu = jv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bu
	if 32766 < uint64(jv) {
		jx = bu
		goto Y
	}
	eD = *(*int64)(unsafe.Add(a, uint64(l0)))
	qX = 1
	if guarded && uint64(eD+bu) >= m.MaxMem || !guarded && uint64(eD+bu)|(m.MemSize.Load()-uint64(eD+bu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eD+bu))) = uint8(qX)
	ns = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jw = ns + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jw
	J = jw
cu:
	jy = int64(uint64(nm)>>6) & 16320
	qZ = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+137)))
	if qZ != 0 {
		goto cv
	}
	au = J
cw:
	if 32767 < uint64(au) {
		bx = au
		goto h
	}
	eF = *(*int64)(unsafe.Add(a, uint64(l0)))
	q1 = 41
	if guarded && uint64(eF+au) >= m.MaxMem || !guarded && uint64(eF+au)|(m.MemSize.Load()-uint64(eF+au+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eF+au))) = uint8(q1)
	jA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bv = jA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bv
	if 32766 < uint64(jA) {
		bx = bv
		goto h
	}
	eG = *(*int64)(unsafe.Add(a, uint64(l0)))
	q2 = 3
	if guarded && uint64(eG+bv) >= m.MaxMem || !guarded && uint64(eG+bv)|(m.MemSize.Load()-uint64(eG+bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eG+bv))) = uint8(q2)
	jB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	gz = jB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = gz
	if 32766 < uint64(jB) {
		bx = gz
		goto h
	}
	jC = jy + 592160
	av = gz
	gA = jC
	lG = base.I32_wrap_i64(jC)
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(av) <= 32767 {
		goto cy
	}
	q4 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(q4)
	K = av
cz:
	jE = int64(uint64(gA) >> 7)
	lH = base.I32_wrap_i64(jE)
	if base.B2i32(uint64(gA) < 16384) == 0 {
		av = K
		gA = jE
		lG = lH
		goto cx
	}
	if 32768 <= uint64(K) {
		bx = K
		goto h
	}
	eI = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eI+K) >= m.MaxMem || !guarded && uint64(eI+K)|(m.MemSize.Load()-uint64(eI+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eI+K))) = uint8(lH)
	jF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bw = jF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bw
	if 32766 < uint64(jF) {
		bx = bw
		goto h
	}
	eJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	q5 = 82
	if guarded && uint64(eJ+bw) >= m.MaxMem || !guarded && uint64(eJ+bw)|(m.MemSize.Load()-uint64(eJ+bw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eJ+bw))) = uint8(q5)
	nv = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jG = nv + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jG
	aw = jG
cA:
	q7 = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(q7) < 10 {
		goto cB
	}
cC:
	if 32767 < uint64(aw) {
		jJ = aw
		goto Z
	}
	eK = *(*int64)(unsafe.Add(a, uint64(l0)))
	q8 = 32
	if guarded && uint64(eK+aw) >= m.MaxMem || !guarded && uint64(eK+aw)|(m.MemSize.Load()-uint64(eK+aw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eK+aw))) = uint8(q8)
	jH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	by = jH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = by
	if 32766 < uint64(jH) {
		jJ = by
		goto Z
	}
	eL = *(*int64)(unsafe.Add(a, uint64(l0)))
	q9 = 10
	if guarded && uint64(eL+by) >= m.MaxMem || !guarded && uint64(eL+by)|(m.MemSize.Load()-uint64(eL+by+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eL+by))) = uint8(q9)
	nw = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jI = nw + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jI
	ax = jI
cD:
	rb = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if rb == 0 {
		goto cE
	}
cF:
	if 32767 < uint64(ax) {
		jM = ax
		goto aa
	}
	eM = *(*int64)(unsafe.Add(a, uint64(l0)))
	rc = 32
	if guarded && uint64(eM+ax) >= m.MaxMem || !guarded && uint64(eM+ax)|(m.MemSize.Load()-uint64(eM+ax+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eM+ax))) = uint8(rc)
	jK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bz = jK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bz
	if 32766 < uint64(jK) {
		jM = bz
		goto aa
	}
	eN = *(*int64)(unsafe.Add(a, uint64(l0)))
	rd = 1
	if guarded && uint64(eN+bz) >= m.MaxMem || !guarded && uint64(eN+bz)|(m.MemSize.Load()-uint64(eN+bz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eN+bz))) = uint8(rd)
	nx = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jL = nx + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jL
	ay = jL
cG:
	rf = int32(*(*uint8)(unsafe.Add(a, uint64(l0)+137)))
	if rf != 0 {
		goto cH
	}
	bA = ay
cI:
	if 32767 < uint64(bA) {
		goto j
	}
	eP = *(*int64)(unsafe.Add(a, uint64(l0)))
	rh = 41
	if guarded && uint64(eP+bA) >= m.MaxMem || !guarded && uint64(eP+bA)|(m.MemSize.Load()-uint64(eP+bA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eP+bA))) = uint8(rh)
	jO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cw = jO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cw
	if 32766 < uint64(jO) {
		goto j
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	ri = 3
	if guarded && uint64(eQ+cw) >= m.MaxMem || !guarded && uint64(eQ+cw)|(m.MemSize.Load()-uint64(eQ+cw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eQ+cw))) = uint8(ri)
	jP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jQ = jP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jQ
	if 32766 < uint64(jP) {
		goto j
	}
	jR = jy + 592192
	gB = jR
	az = jQ
	lI = base.I32_wrap_i64(jR)
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(az) <= 32767 {
		goto cK
	}
	rk = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rk)
	aA = az
cL:
	jT = int64(uint64(gB) >> 7)
	lJ = base.I32_wrap_i64(jT)
	if base.B2i32(uint64(gB) < 16384) == 0 {
		gB = jT
		az = aA
		lI = lJ
		goto cJ
	}
	if 32768 <= uint64(aA) {
		goto j
	}
	eS = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(eS+aA) >= m.MaxMem || !guarded && uint64(eS+aA)|(m.MemSize.Load()-uint64(eS+aA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eS+aA))) = uint8(lJ)
	jU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cx = jU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cx
	if uint64(jU) < 32767 {
		goto cM
	}
j:
	rl = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rl)
ab:
	ro = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(ro)
ac:
	rs = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rs)
cN:
	rt = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = rt + 1
	nB = *(*int64)(unsafe.Add(a, uint64(e)))
	m.StepsLeft = b - 1
	Fn17093(m, l0, nB, 66)
	a = m.M
	b = m.StepsLeft
	bB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bB) <= 32767 {
		goto cO
	}
	rv = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rv)
	cC = bB
cP:
	rw = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	fV = rw - 1
	if 128 <= uint32(fV) {
		goto cQ
	}
	aC = cC
	lM = fV
cR:
	if 32768 <= uint64(aC) {
		gE = aC
		goto x
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(e0+aC) >= m.MaxMem || !guarded && uint64(e0+aC)|(m.MemSize.Load()-uint64(e0+aC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e0+aC))) = uint8(lM)
	j2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bC = j2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bC
	if 32766 < uint64(j2) {
		gE = bC
		goto x
	}
	e1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rz = 11
	if guarded && uint64(e1+bC) >= m.MaxMem || !guarded && uint64(e1+bC)|(m.MemSize.Load()-uint64(e1+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e1+bC))) = uint8(rz)
	nE = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j3 = nE + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j3
	aD = j3
cS:
	rB = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = rB - 1
	rC = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(rC) < 11 {
		goto cT
	}
cU:
	if 32767 < uint64(aD) {
		gF = aD
		goto y
	}
	e2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rD = 32
	if guarded && uint64(e2+aD) >= m.MaxMem || !guarded && uint64(e2+aD)|(m.MemSize.Load()-uint64(e2+aD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e2+aD))) = uint8(rD)
	j4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bD = j4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bD
	if 32767 <= uint64(j4) {
		gF = bD
		goto y
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rE = 11
	if guarded && uint64(e3+bD) >= m.MaxMem || !guarded && uint64(e3+bD)|(m.MemSize.Load()-uint64(e3+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e3+bD))) = uint8(rE)
	j5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bE = j5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bE
	if 32766 < uint64(j5) {
		gF = bE
		goto y
	}
	e4 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rF = 66
	if guarded && uint64(e4+bE) >= m.MaxMem || !guarded && uint64(e4+bE)|(m.MemSize.Load()-uint64(e4+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e4+bE))) = uint8(rF)
	nF = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j6 = nF + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j6
	gG = j6
cV:
	if lw != 0 {
		L = gG
		hg = cW
		goto ad
	}
	v = gG
	gH = gp
	he = g7
	fW = cW
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = gH >> 7
	if cD == -1 {
		goto cW
	}
	lN = 0
cX:
	if lN != 0 {
		L = v
		hg = fW
		goto ad
	}
	if uint64(v) <= 32767 {
		goto cY
	}
	rI = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rI)
	e6 = v
cZ:
	fX = base.I32_wrap_i64(cD)
	hf = fX & 64
	if 127 < uint64(cD) {
		v = e6
		gH = cD
		he = hf
		fW = fX
		goto ae
	}
	if hf != 0 {
		v = e6
		gH = cD
		he = hf
		fW = fX
		goto ae
	}
	L = e6
	hg = fX
ad:
	if 32768 <= uint64(L) {
		ka = L
		goto af
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rJ = hg & 127
	if guarded && uint64(e7+L) >= m.MaxMem || !guarded && uint64(e7+L)|(m.MemSize.Load()-uint64(e7+L+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e7+L))) = uint8(rJ)
	j8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bF = j8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bF
	if 32766 < uint64(j8) {
		ka = bF
		goto af
	}
	e8 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rK = 132
	if guarded && uint64(e8+bF) >= m.MaxMem || !guarded && uint64(e8+bF)|(m.MemSize.Load()-uint64(e8+bF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e8+bF))) = uint8(rK)
	nH = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j9 = nH + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j9
	aE = j9
c0:
	rM = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(rM) < 11 {
		goto c1
	}
c2:
	if 32767 < uint64(aE) {
		gI = aE
		goto z
	}
	e9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rN = 33
	if guarded && uint64(e9+aE) >= m.MaxMem || !guarded && uint64(e9+aE)|(m.MemSize.Load()-uint64(e9+aE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e9+aE))) = uint8(rN)
	kb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bG = kb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bG
	if 32767 <= uint64(kb) {
		gI = bG
		goto z
	}
	fa = *(*int64)(unsafe.Add(a, uint64(l0)))
	rO = 11
	if guarded && uint64(fa+bG) >= m.MaxMem || !guarded && uint64(fa+bG)|(m.MemSize.Load()-uint64(fa+bG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fa+bG))) = uint8(rO)
	kc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bH = kc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bH
	if 32766 < uint64(kc) {
		gI = bH
		goto z
	}
	fb = *(*int64)(unsafe.Add(a, uint64(l0)))
	rP = 11
	if guarded && uint64(fb+bH) >= m.MaxMem || !guarded && uint64(fb+bH)|(m.MemSize.Load()-uint64(fb+bH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fb+bH))) = uint8(rP)
	nI = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kd = nI + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kd
	aF = kd
c3:
	rR = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = rR - 1
	rS = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(rS) < 3 {
		goto c4
	}
c5:
	if uint64(aF) <= 32767 {
		goto c6
	}
	kf = aF
c7:
	rU = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rU)
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+2)) >= 1<<48 {
		panic(oob{})
	}
	lO = int32(*(*uint16)(unsafe.Add(a, uint64(s))))
	kj = kf
	kk = base.I64_extend_i32_u(lO) & 65535
	lP = lO
c8:
	rX = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rX)
	gJ = kj
	kl = kk
	cX = lP
c9:
	lQ = 0
	if base.B2i32(cX&64 == lQ)&base.B2i32(uint32(cX&65535) <= 127) == lQ {
		goto da
	}
	aG = gJ
	lR = cX
db:
	if 32768 <= uint64(aG) {
		kp = aG
		goto ag
	}
	fi = *(*int64)(unsafe.Add(a, uint64(l0)))
	r0 = lR & 127
	if guarded && uint64(fi+aG) >= m.MaxMem || !guarded && uint64(fi+aG)|(m.MemSize.Load()-uint64(fi+aG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fi+aG))) = uint8(r0)
	kn = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bK = kn + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bK
	if 32766 < uint64(kn) {
		kp = bK
		goto ag
	}
	fj = *(*int64)(unsafe.Add(a, uint64(l0)))
	r1 = 125
	if guarded && uint64(fj+bK) >= m.MaxMem || !guarded && uint64(fj+bK)|(m.MemSize.Load()-uint64(fj+bK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fj+bK))) = uint8(r1)
	nL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ko = nL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ko
	bL = ko
dc:
	r3 = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(r3) < 3 {
		goto dd
	}
de:
	if 32767 < uint64(bL) {
		goto A
	}
	fk = *(*int64)(unsafe.Add(a, uint64(l0)))
	r4 = 33
	if guarded && uint64(fk+bL) >= m.MaxMem || !guarded && uint64(fk+bL)|(m.MemSize.Load()-uint64(fk+bL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fk+bL))) = uint8(r4)
	kq = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cE = kq + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cE
	if 32767 <= uint64(kq) {
		goto A
	}
	fl = *(*int64)(unsafe.Add(a, uint64(l0)))
	r5 = 3
	if guarded && uint64(fl+cE) >= m.MaxMem || !guarded && uint64(fl+cE)|(m.MemSize.Load()-uint64(fl+cE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fl+cE))) = uint8(r5)
	kr = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cF = kr + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cF
	if 32766 < uint64(kr) {
		goto A
	}
	fm = *(*int64)(unsafe.Add(a, uint64(l0)))
	r6 = 11
	if guarded && uint64(fm+cF) >= m.MaxMem || !guarded && uint64(fm+cF)|(m.MemSize.Load()-uint64(fm+cF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fm+cF))) = uint8(r6)
	nM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = nM + 1
df:
	r8 = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = r8 - 1
	nN = *(*int64)(unsafe.Add(a, uint64(l2)))
	nO = int64(*(*uint32)(unsafe.Add(a, uint64(ad))))
	cG = nN + nO*56
	aH = cG + 674064
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+int64(_consts[95]))) >= 1<<48 {
		panic(oob{})
	}
	gL = int64(*(*uint32)(unsafe.Add(a, uint64(cG)+uint64(_consts[96]))))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+152)) >= 1<<48 {
		panic(oob{})
	}
	gM = *(*int64)(unsafe.Add(a, uint64(l1)+144))
	if uint64(gM) <= uint64(gL) {
		goto dg
	}
	ks = gL
dh:
	n = l1 + 2525456 + ks<<4
	lS = 0
	gN = 0
	if !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+38)) >= 1<<48 {
		panic(oob{})
	}
	bM = int64(*(*uint16)(unsafe.Add(a, uint64(aH)+36)))
	if bM == gN {
		j = gN
		hn = lS
		goto ah
	}
	if guarded {
		if uint64(n)+8 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(f3)+uint64(_consts[97]) >= m.MaxMem {
			panic(oob{})
		}
	}
	w = n
	gO = gN
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 8
	if !guarded && uint64(w+bN)|(m.MemSize.Load()-uint64(w+bN+8)) >= 1<<48 {
		panic(oob{})
	}
	nQ = *(*int64)(unsafe.Add(a, uint64(w+bN)))
	if !guarded && uint64(d+bN)|(m.MemSize.Load()-uint64(d+bN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+bN))) = nQ
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	bO = *(*int64)(unsafe.Add(a, uint64(w)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d))) = bO
	hj = base.I32_wrap_i64(bO)
	cY = int32(*(*uint8)(unsafe.Add(a, uint64(d)+4)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint64(d)+7)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint64(d)+5)))
	if guarded && uint64(bO&255) >= m.MaxMem || !guarded && uint64(bO&255)|(m.MemSize.Load()-uint64(bO&255+int64(_consts[98]))) >= 1<<48 {
		panic(oob{})
	}
	nR = int64(*(*uint8)(unsafe.Add(a, uint64(bO&255)+uint64(_consts[99]))))
	switch base.I32_wrap_i64(nR&7) - 2 {
	case 0:
		goto dj
	case 1:
		goto dk
	case 2:
		goto dl
	default:
	}
b:
	ku = gO + 1
	if bM != ku {
		w = w + 16
		gO = ku
		goto di
	}
	j = bM
	hn = lS
ah:
	*(*int64)(unsafe.Add(a, uint64(l2)+16)) = ac
	bP = 0
	me = 0
	nT = m.G0
	bQ = nT - 16
	m.G0 = bQ
	*(*uint8)(unsafe.Add(a, uint64(l0)+120)) = uint8(me)
	*(*int64)(unsafe.Add(a, uint64(l0)+56)) = bP
	*(*int64)(unsafe.Add(a, uint64(l0)+48)) = j
	*(*int64)(unsafe.Add(a, uint64(l0)+40)) = n
	if !guarded && m.MemSize.Load() < uint64(_consts[100]) {
		panic(oob{})
	}
	nU = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint64(l0)+104)) = nU
	if !guarded && m.MemSize.Load() < uint64(_consts[102]) {
		panic(oob{})
	}
	nV = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint64(l0+112))) = nV
	aM = int32(*(*uint8)(unsafe.Add(a, _consts[103])))
	if j == bP {
		goto dm
	}
	x = j<<4 + n - 16
	fn = j - 1
	bR = bP
	k = bP
	aN = 1
	l = me
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+1)) >= 1<<48 {
		panic(oob{})
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint64(x))))
	if guarded && uint64(base.I64_extend_i32_u(b4)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(b4))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(b4)+int64(_consts[98]))) >= 1<<48 {
		panic(oob{})
	}
	mf = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(b4))+uint64(_consts[99]))))
	mg = 29
	if mf<<(uint(mg)%32)>>(uint(mg)%32) < 0 {
		aI = k
		aO = l
		goto e
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(mf)&7) - 1 {
	case 0:
		h = bR
		i = k
		b5 = aN
		b6 = l
		goto k
	case 1:
		aI = k
		aO = l
		goto e
	case 2:
		goto do
	default:
	}
	if !guarded && uint64(x+7)|(m.MemSize.Load()-uint64(x+7+1)) >= 1<<48 {
		panic(oob{})
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint64(x+7))))
	switch b4 - 5 {
	case 0, 2, 4, 6, 8:
		goto dp
	default:
		h = bR
		i = k
		b5 = aN
		b6 = l
	case 18:
		aI = k
		aO = l
		goto e
	case 19:
		ho = 2
		goto B
	case 27:
		goto dq
	}
k:
	kz = fn - 1
	if kz != -1 {
		x = x - 16
		fn = kz
		bR = h
		k = i
		aN = b5
		l = b6
		goto dn
	}
	if guarded {
		if uint64(n) >= m.MaxMem {
			panic(oob{})
		}
	}
	cH = n
	fp = 1
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+1)) >= 1<<48 {
		panic(oob{})
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint64(cH))))
	cI = base.I64_extend_i32_u(hp)
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+int64(_consts[98]))) >= 1<<48 {
		panic(oob{})
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint64(cI)+uint64(_consts[99]))))
	ml = 29
	if mk<<(uint(ml)%32)>>(uint(ml)%32) < 0 {
		O = h
		P = i
		T = aM
		goto f
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(mk)&7) - 1 {
	case 0:
		goto ai
	case 1:
		O = h
		P = i
		T = aM
		goto f
	case 2:
		goto ds
	default:
	}
	if 32 < uint32(hp) {
		goto ai
	}
	kA = int64(1) << (uint(cI) % 64)
	if kA&10912 != 0 {
		goto dt
	}
	if kA&4320133120 != 0 {
		O = h
		P = i
		T = aM
		goto f
	}
ai:
	if uint64(fp) < uint64(j) {
		goto aj
	}
	O = h
	P = i
	T = aM
f:
	mn = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+101)) = uint16(mn)
	*(*uint8)(unsafe.Add(a, uint64(l0)+100)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint64(l0)+88)) = P
	*(*int64)(unsafe.Add(a, uint64(l0)+80)) = O
	nW = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint64(l0+72))) = nW
	nX = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint64(l0)+64)) = nX
	sA = *(*int32)(unsafe.Add(a, _consts[106]))
	*(*int32)(unsafe.Add(a, uint64(l0)+96)) = sA
	*(*uint8)(unsafe.Add(a, uint64(l0+103))) = uint8(mn)
	m.G0 = bQ + 16
	sB = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if sB == 0 {
		goto du
	}
dv:
	bS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bS) <= 32767 {
		goto dw
	}
	kC = bS
dx:
	sD = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(sD)
	nY = int64(*(*uint32)(unsafe.Add(a, uint64(ad))))
	kG = nY*56 + 674064
	kH = kC
dy:
	sG = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(sG)
	gQ = kG
	kI = kH
dz:
	ft = gQ
	Q = kI
	hq = base.I32_wrap_i64(gQ)
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(Q) < 32768 {
		goto dA
	}
	sI = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(sI)
	y = Q
dB:
	gR = int64(uint64(ft) >> 7)
	f0 = base.I32_wrap_i64(gR)
	if 16383 < uint64(ft) {
		ft = gR
		Q = y
		hq = f0
		goto ak
	}
	if f0&64 != 0 {
		ft = gR
		Q = y
		hq = f0
		goto ak
	}
	if 32768 <= uint64(y) {
		kM = y
		goto al
	}
	fv = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(fv+y) >= m.MaxMem || !guarded && uint64(fv+y)|(m.MemSize.Load()-uint64(fv+y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fv+y))) = uint8(f0)
	kK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bV = kK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bV
	if 32766 < uint64(kK) {
		kM = bV
		goto al
	}
	fw = *(*int64)(unsafe.Add(a, uint64(l0)))
	sJ = 124
	if guarded && uint64(fw+bV) >= m.MaxMem || !guarded && uint64(fw+bV)|(m.MemSize.Load()-uint64(fw+bV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fw+bV))) = uint8(sJ)
	n2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kL = n2 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kL
	bW = kL
dC:
	sL = *(*int32)(unsafe.Add(a, uint64(l0)+132))
	if uint32(sL) < 9 {
		goto dD
	}
dE:
	if 32767 < uint64(bW) {
		goto n
	}
	fx = *(*int64)(unsafe.Add(a, uint64(l0)))
	sM = 33
	if guarded && uint64(fx+bW) >= m.MaxMem || !guarded && uint64(fx+bW)|(m.MemSize.Load()-uint64(fx+bW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fx+bW))) = uint8(sM)
	kN = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cJ = kN + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cJ
	if 32767 <= uint64(kN) {
		goto n
	}
	fy = *(*int64)(unsafe.Add(a, uint64(l0)))
	sN = 9
	if guarded && uint64(fy+cJ) >= m.MaxMem || !guarded && uint64(fy+cJ)|(m.MemSize.Load()-uint64(fy+cJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fy+cJ))) = uint8(sN)
	kO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cK = kO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cK
	if 32766 < uint64(kO) {
		goto n
	}
	fz = *(*int64)(unsafe.Add(a, uint64(l0)))
	sO = 3
	if guarded && uint64(fz+cK) >= m.MaxMem || !guarded && uint64(fz+cK)|(m.MemSize.Load()-uint64(fz+cK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fz+cK))) = uint8(sO)
	kP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cL = kP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cL
	if 32766 < uint64(kP) {
		goto n
	}
	fA = *(*int64)(unsafe.Add(a, uint64(l0)))
	sP = 64
	if guarded && uint64(fA+cL) >= m.MaxMem || !guarded && uint64(fA+cL)|(m.MemSize.Load()-uint64(fA+cL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fA+cL))) = uint8(sP)
	n3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = n3 + 1
dF:
	sR = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	mo = sR + 1
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = mo
	if !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2)+92)) = mo
	mp = 0
	if j != bM {
		hr = mp
		goto am
	}
	R = n + bM<<4
	if guarded && uint64(R-16) >= m.MaxMem || !guarded && uint64(R-16)|(m.MemSize.Load()-uint64(R-16+1)) >= 1<<48 {
		panic(oob{})
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint64(R-16))))
	if base.B2i32(5 <= uint32(mq-81))&base.B2i32(mq != 88) != 0 {
		hr = mp
		goto am
	}
	if guarded && uint64(R-8) >= m.MaxMem || !guarded && uint64(R-8)|(m.MemSize.Load()-uint64(R-8+8)) >= 1<<48 {
		panic(oob{})
	}
	n4 = *(*int64)(unsafe.Add(a, uint64(R-8)))
	n5 = *(*int64)(unsafe.Add(a, uint64(aH)))
	hr = base.B2i32(n4 == n5)
am:
	kQ = *(*int64)(unsafe.Add(a, uint64(aH)))
	if j != 0 {
		goto dG
	}
	kS = kQ
dH:
	if hn == 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	Fn17093(m, l0, kS, j)
	a = m.M
	b = m.StepsLeft
	bX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bX) <= 32767 {
		goto dJ
	}
	sV = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(sV)
	cO = bX
dK:
	sW = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	f1 = sW - 1
	if 128 <= uint32(f1) {
		goto dL
	}
	fF = cO
	mv = f1
dM:
	if uint64(fF) < 32768 {
		cT = fF
		mz = mv
		goto an
	}
	cU = fF
o:
	s5 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(s5)
	g4 = cU
dN:
	s6 = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	*(*int32)(unsafe.Add(a, uint64(l0)+128)) = s6 - 1
	la = cc + 1
	if la != l4 {
		aU = g4
		cc = la
		goto a7
	}
	b0 = g4
	goto aT
a8:
	dh = *(*int64)(unsafe.Add(a, uint64(l0)))
	oL = 11
	if guarded && uint64(dh+aU) >= m.MaxMem || !guarded && uint64(dh+aU)|(m.MemSize.Load()-uint64(dh+aU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dh+aU))) = uint8(oL)
	mJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = mJ + 1
	goto a9
ba:
	if guarded && uint64(ac+(l2+112)) >= m.MaxMem || !guarded && uint64(ac+(l2+112))|(m.MemSize.Load()-uint64(ac+(l2+112)+1)) >= 1<<48 {
		panic(oob{})
	}
	mM = int64(*(*uint8)(unsafe.Add(a, uint64(ac+(l2+112)))))
	gf = mM
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 2
	goto bd
J:
	oS = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(oS)
	A = h1
	goto be
bf:
	dk = *(*int64)(unsafe.Add(a, uint64(l0)))
	oU = 167
	if guarded && uint64(dk+A) >= m.MaxMem || !guarded && uint64(dk+A)|(m.MemSize.Load()-uint64(dk+A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dk+A))) = uint8(oU)
	mO = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h2 = mO + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h2
	g = h2
	goto K
bg:
	if 32767 < uint64(g) {
		dp = g
		goto p
	}
	dl = *(*int64)(unsafe.Add(a, uint64(l0)))
	oX = 254
	if guarded && uint64(dl+g) >= m.MaxMem || !guarded && uint64(dl+g)|(m.MemSize.Load()-uint64(dl+g+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dl+g))) = uint8(oX)
	h3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aX = h3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aX
	if 32766 < uint64(h3) {
		dp = aX
		goto p
	}
	dm = *(*int64)(unsafe.Add(a, uint64(l0)))
	oY = 16
	if guarded && uint64(dm+aX) >= m.MaxMem || !guarded && uint64(dm+aX)|(m.MemSize.Load()-uint64(dm+aX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dm+aX))) = uint8(oY)
	h4 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aY = h4 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aY
	if 32766 < uint64(h4) {
		dp = aY
		goto p
	}
	dn = *(*int64)(unsafe.Add(a, uint64(l0)))
	oZ = 2
	if guarded && uint64(dn+aY) >= m.MaxMem || !guarded && uint64(dn+aY)|(m.MemSize.Load()-uint64(dn+aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dn+aY))) = uint8(oZ)
	h5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	aZ = h5 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aZ
	if 32766 < uint64(h5) {
		dp = aZ
		goto p
	}
	do = *(*int64)(unsafe.Add(a, uint64(l0)))
	o0 = 0
	if guarded && uint64(do+aZ) >= m.MaxMem || !guarded && uint64(do+aZ)|(m.MemSize.Load()-uint64(do+aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(do+aZ))) = uint8(o0)
	mP = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	h6 = mP + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = h6
	p = h6
	goto r
p:
	o1 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(o1)
	p = dp
	goto r
q:
	o5 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(o5)
	p = gh
	goto r
bh:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 1
	goto bi
L:
	o9 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(o9)
	B = ic
	goto bj
bm:
	dx = *(*int64)(unsafe.Add(a, uint64(l0)))
	pe = 3
	if guarded && uint64(dx+a3) >= m.MaxMem || !guarded && uint64(dx+a3)|(m.MemSize.Load()-uint64(dx+a3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dx+a3))) = uint8(pe)
	ig = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a4 = ig + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a4
	a5 = l0 + 136
	if 32767 <= uint64(ig) {
		cd = a4
		q = a5
		goto l
	}
	dy = *(*int64)(unsafe.Add(a, uint64(l0)))
	pf = 128
	if guarded && uint64(dy+a4) >= m.MaxMem || !guarded && uint64(dy+a4)|(m.MemSize.Load()-uint64(dy+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dy+a4))) = uint8(pf)
	ih = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a6 = ih + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a6
	if 32767 <= uint64(ih) {
		goto dO
	}
	dz = *(*int64)(unsafe.Add(a, uint64(l0)))
	ph = 184
	if guarded && uint64(dz+a6) >= m.MaxMem || !guarded && uint64(dz+a6)|(m.MemSize.Load()-uint64(dz+a6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dz+a6))) = uint8(ph)
	ii = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a7 = ii + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a7
	if 32766 < uint64(ii) {
		cd = a7
		q = a5
		goto l
	}
	dA = *(*int64)(unsafe.Add(a, uint64(l0)))
	pi = 191
	if guarded && uint64(dA+a7) >= m.MaxMem || !guarded && uint64(dA+a7)|(m.MemSize.Load()-uint64(dA+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dA+a7))) = uint8(pi)
	ij = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a8 = ij + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = a8
	if 32767 <= uint64(ij) {
		cd = a8
		q = a5
		goto l
	}
	dB = *(*int64)(unsafe.Add(a, uint64(l0)))
	pj = 4
	if guarded && uint64(dB+a8) >= m.MaxMem || !guarded && uint64(dB+a8)|(m.MemSize.Load()-uint64(dB+a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dB+a8))) = uint8(pj)
	mT = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ik = mT + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ik
	af = ik
	r = a5
	goto bn
bk:
	if 32767 < uint64(B) {
		gi = B
		goto M
	}
	dv = *(*int64)(unsafe.Add(a, uint64(l0)))
	pb = 167
	if guarded && uint64(dv+B) >= m.MaxMem || !guarded && uint64(dv+B)|(m.MemSize.Load()-uint64(dv+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dv+B))) = uint8(pb)
	mS = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	id = mS + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = id
	ae = id
	goto bl
dO:
	pg = 0
	*(*uint8)(unsafe.Add(a, uint64(a5))) = uint8(pg)
	cd = a6
	q = a5
	goto l
bo:
	dC = *(*int64)(unsafe.Add(a, uint64(l0)))
	pm = 167
	if guarded && uint64(dC+af) >= m.MaxMem || !guarded && uint64(dC+af)|(m.MemSize.Load()-uint64(dC+af+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dC+af))) = uint8(pm)
	mU = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	il = mU + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = il
	ag = il
	goto N
s:
	pr = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r))) = uint8(pr)
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 1
	goto br
O:
	pv = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pv)
	mY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ah = mY
	goto bs
bt:
	dI = *(*int64)(unsafe.Add(a, uint64(l0)))
	px = 167
	if guarded && uint64(dI+ah) >= m.MaxMem || !guarded && uint64(dI+ah)|(m.MemSize.Load()-uint64(dI+ah+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dI+ah))) = uint8(px)
	mZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iq = mZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iq
	ai = iq
	goto P
g:
	pF = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pF)
	m2 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	a9 = m2
	goto bu
bv:
	dP = *(*int64)(unsafe.Add(a, uint64(l0)))
	pG = 82
	if guarded && uint64(dP+a9) >= m.MaxMem || !guarded && uint64(dP+a9)|(m.MemSize.Load()-uint64(dP+a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dP+a9))) = uint8(pG)
	m3 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ix = m3 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ix
	ba = ix
	goto bw
bx:
	dQ = *(*int64)(unsafe.Add(a, uint64(l0)))
	pI = 114
	if guarded && uint64(dQ+ba) >= m.MaxMem || !guarded && uint64(dQ+ba)|(m.MemSize.Load()-uint64(dQ+ba+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dQ+ba))) = uint8(pI)
	m5 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = m5 + 1
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 3
	goto bA
dP:
	dS = *(*int64)(unsafe.Add(a, uint64(l0)))
	pN = 3
	if guarded && uint64(dS+bc) >= m.MaxMem || !guarded && uint64(dS+bc)|(m.MemSize.Load()-uint64(dS+bc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dS+bc))) = uint8(pN)
	iA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bd = iA + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bd
	iB = gg + 674102
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+40)) >= 1<<48 {
		panic(oob{})
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint64(e)+38)))
	iC = base.I64_extend_i32_u(g5) & 65535
	if 32766 < uint64(iA) {
		iE = iC
		iF = bd
		iG = iB
		lq = g5
		goto bD
	}
	dT = *(*int64)(unsafe.Add(a, uint64(l0)))
	pO = 66
	if guarded && uint64(dT+bd) >= m.MaxMem || !guarded && uint64(dT+bd)|(m.MemSize.Load()-uint64(dT+bd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dT+bd))) = uint8(pO)
	m6 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iD = m6 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iD
	iH = iC
	gj = iD
	s = iB
	cV = g5
	goto bE
bB:
	dR = *(*int64)(unsafe.Add(a, uint64(l0)))
	pL = 32
	if guarded && uint64(dR+bb) >= m.MaxMem || !guarded && uint64(dR+bb)|(m.MemSize.Load()-uint64(dR+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dR+bb))) = uint8(pL)
	iy = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bc = iy + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bc
	if uint64(iy) < 32767 {
		goto dP
	}
	iz = bc
	goto bC
bF:
	dU = iH
	C = gj
	g6 = cV
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(C) < 32768 {
		goto dQ
	}
	pR = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(pR)
	dW = C
dR:
	gk = int64(uint64(dU) >> 7)
	fP = base.I32_wrap_i64(gk)
	if 16383 < uint64(dU) {
		dU = gk
		C = dW
		g6 = fP
		goto ao
	}
	if fP&64 != 0 {
		dU = gk
		C = dW
		g6 = fP
		goto ao
	}
	be = dW
	ls = fP
	goto bG
dQ:
	dV = *(*int64)(unsafe.Add(a, uint64(l0)))
	pQ = g6 | 128
	if guarded && uint64(dV+C) >= m.MaxMem || !guarded && uint64(dV+C)|(m.MemSize.Load()-uint64(dV+C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dV+C))) = uint8(pQ)
	m7 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iI = m7 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iI
	dW = iI
	goto dR
dS:
	dY = *(*int64)(unsafe.Add(a, uint64(l0)))
	pU = 84
	if guarded && uint64(dY+cn) >= m.MaxMem || !guarded && uint64(dY+cn)|(m.MemSize.Load()-uint64(dY+cn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dY+cn))) = uint8(pU)
	iK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	co = iK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = co
	if 32766 < uint64(iK) {
		goto t
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	pV = 114
	if guarded && uint64(dZ+co) >= m.MaxMem || !guarded && uint64(dZ+co)|(m.MemSize.Load()-uint64(dZ+co+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dZ+co))) = uint8(pV)
	iL = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cp = iL + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cp
	if 32766 < uint64(iL) {
		goto t
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(l0)))
	pW = 4
	if guarded && uint64(d0+cp) >= m.MaxMem || !guarded && uint64(d0+cp)|(m.MemSize.Load()-uint64(d0+cp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d0+cp))) = uint8(pW)
	iM = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cq = iM + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cq
	if 32766 < uint64(iM) {
		goto t
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(l0)))
	pX = 64
	if guarded && uint64(d1+cq) >= m.MaxMem || !guarded && uint64(d1+cq)|(m.MemSize.Load()-uint64(d1+cq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d1+cq))) = uint8(pX)
	m8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = m8 + 1
	goto bJ
bH:
	dX = *(*int64)(unsafe.Add(a, uint64(l0)))
	pS = ls & 127
	if guarded && uint64(dX+be) >= m.MaxMem || !guarded && uint64(dX+be)|(m.MemSize.Load()-uint64(dX+be+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dX+be))) = uint8(pS)
	iJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cn = iJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cn
	if uint64(iJ) < 32767 {
		goto dS
	}
	goto bI
bK:
	d2 = *(*int64)(unsafe.Add(a, uint64(l0)))
	p0 = 12
	if guarded && uint64(d2+bf) >= m.MaxMem || !guarded && uint64(d2+bf)|(m.MemSize.Load()-uint64(d2+bf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d2+bf))) = uint8(p0)
	na = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iN = na + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iN
	cr = iN
	goto bL
u:
	p6 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(p6)
	al = gn
	goto bO
bM:
	if 32767 < uint64(cr) {
		gn = cr
		goto u
	}
	aj = cr
	gl = base.I64_extend_i32_u(fQ)
	lt = fQ
dT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aj) <= 32767 {
		goto dU
	}
	p4 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(p4)
	gm = aj
dV:
	iP = int64(uint64(gl) >> 7)
	lu = base.I32_wrap_i64(iP)
	if base.B2i32(uint64(gl) < 16384) == 0 {
		aj = gm
		gl = iP
		lt = lu
		goto dT
	}
	ak = gm
	lv = lu
	goto bN
dU:
	d3 = *(*int64)(unsafe.Add(a, uint64(l0)))
	p3 = lt | 128
	if guarded && uint64(d3+aj) >= m.MaxMem || !guarded && uint64(d3+aj)|(m.MemSize.Load()-uint64(d3+aj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d3+aj))) = uint8(p3)
	nb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iO = nb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iO
	gm = iO
	goto dV
bP:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 11
	goto bQ
v:
	qc = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qc)
	gr = gq
	goto bR
bS:
	D = gr
	ha = cW
	goto R
bT:
	lx = g8 & 255
	goto bU
bV:
	d9 = *(*int64)(unsafe.Add(a, uint64(l0)))
	qd = fR | 128
	if guarded && uint64(d9+t) >= m.MaxMem || !guarded && uint64(d9+t)|(m.MemSize.Load()-uint64(d9+t+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d9+t))) = uint8(qd)
	ne = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	iV = ne + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iV
	ea = iV
	goto bW
dW:
	ec = *(*int64)(unsafe.Add(a, uint64(l0)))
	qh = 131
	if guarded && uint64(ec+bj) >= m.MaxMem || !guarded && uint64(ec+bj)|(m.MemSize.Load()-uint64(ec+bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ec+bj))) = uint8(qh)
	iY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bk = iY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bk
	if 32766 < uint64(iY) {
		eg = bk
		goto w
	}
	ed = *(*int64)(unsafe.Add(a, uint64(l0)))
	qi = 80
	if guarded && uint64(ed+bk) >= m.MaxMem || !guarded && uint64(ed+bk)|(m.MemSize.Load()-uint64(ed+bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ed+bk))) = uint8(qi)
	iZ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bl = iZ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bl
	if 32766 < uint64(iZ) {
		eg = bl
		goto w
	}
	ee = *(*int64)(unsafe.Add(a, uint64(l0)))
	qj = 4
	if guarded && uint64(ee+bl) >= m.MaxMem || !guarded && uint64(ee+bl)|(m.MemSize.Load()-uint64(ee+bl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ee+bl))) = uint8(qj)
	i0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bm = i0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bm
	if 32766 < uint64(i0) {
		eg = bm
		goto w
	}
	ef = *(*int64)(unsafe.Add(a, uint64(l0)))
	qk = 64
	if guarded && uint64(ef+bm) >= m.MaxMem || !guarded && uint64(ef+bm)|(m.MemSize.Load()-uint64(ef+bm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ef+bm))) = uint8(qk)
	nf = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i1 = nf + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i1
	am = i1
	goto bZ
bX:
	eb = *(*int64)(unsafe.Add(a, uint64(l0)))
	qf = ha & 127
	if guarded && uint64(eb+D) >= m.MaxMem || !guarded && uint64(eb+D)|(m.MemSize.Load()-uint64(eb+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eb+D))) = uint8(qf)
	iW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bj = iW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bj
	if uint64(iW) < 32767 {
		goto dW
	}
	iX = bj
	goto bY
b0:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 1
	goto b1
S:
	qq = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qq)
	E = i4
	goto b2
b8:
	en = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(en+F) >= m.MaxMem || !guarded && uint64(en+F)|(m.MemSize.Load()-uint64(en+F+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(en+F))) = uint8(lz)
	jb = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bp = jb + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bp
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+36)) >= 1<<48 {
		panic(oob{})
	}
	lA = *(*int32)(unsafe.Add(a, uint64(e)+32))
	if 32766 < uint64(jb) {
		jd = bp
		lB = lA
		goto b9
	}
	eo = *(*int64)(unsafe.Add(a, uint64(l0)))
	qz = 65
	if guarded && uint64(eo+bp) >= m.MaxMem || !guarded && uint64(eo+bp)|(m.MemSize.Load()-uint64(eo+bp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eo+bp))) = uint8(qz)
	nj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jc = nj + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jc
	gv = jc
	b1 = lA
	goto ca
b3:
	if 32767 < uint64(E) {
		ct = E
		goto m
	}
	ej = *(*int64)(unsafe.Add(a, uint64(l0)))
	qs = 167
	if guarded && uint64(ej+E) >= m.MaxMem || !guarded && uint64(ej+E)|(m.MemSize.Load()-uint64(ej+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ej+E))) = uint8(qs)
	nh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i5 = nh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i5
	an = i5
	goto b4
b6:
	em = *(*int64)(unsafe.Add(a, uint64(l0)))
	qv = ly | 128
	if guarded && uint64(em+ao) >= m.MaxMem || !guarded && uint64(em+ao)|(m.MemSize.Load()-uint64(em+ao+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(em+ao))) = uint8(qv)
	ni = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	i9 = ni + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = i9
	F = i9
	goto b7
cb:
	lD = hb & 255
	goto cc
cd:
	ep = *(*int64)(unsafe.Add(a, uint64(l0)))
	qB = fT | 128
	if guarded && uint64(ep+u) >= m.MaxMem || !guarded && uint64(ep+u)|(m.MemSize.Load()-uint64(ep+u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ep+u))) = uint8(qB)
	nk = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	je = nk + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = je
	eq = je
	goto ce
V:
	qF = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qF)
	ap = jh
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 1
	goto ch
W:
	qJ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qJ)
	H = jk
	goto ci
i:
	qQ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qQ)
	as = cv
	goto co
cj:
	if 32767 < uint64(H) {
		cv = H
		goto i
	}
	ev = *(*int64)(unsafe.Add(a, uint64(l0)))
	qL = 167
	if guarded && uint64(ev+H) >= m.MaxMem || !guarded && uint64(ev+H)|(m.MemSize.Load()-uint64(ev+H+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ev+H))) = uint8(qL)
	no = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jl = no + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jl
	aq = jl
	goto ck
cm:
	ey = *(*int64)(unsafe.Add(a, uint64(l0)))
	qO = lE | 128
	if guarded && uint64(ey+ar) >= m.MaxMem || !guarded && uint64(ey+ar)|(m.MemSize.Load()-uint64(ey+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ey+ar))) = uint8(qO)
	np = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jp = np + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jp
	I = jp
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 10
	goto cq
X:
	qU = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qU)
	at = ju
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 1
	goto ct
Y:
	qY = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(qY)
	J = jx
	goto cu
h:
	q6 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(q6)
	aw = bx
	goto cA
cv:
	if 32767 < uint64(J) {
		bx = J
		goto h
	}
	eE = *(*int64)(unsafe.Add(a, uint64(l0)))
	q0 = 167
	if guarded && uint64(eE+J) >= m.MaxMem || !guarded && uint64(eE+J)|(m.MemSize.Load()-uint64(eE+J+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eE+J))) = uint8(q0)
	nt = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jz = nt + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jz
	au = jz
	goto cw
cy:
	eH = *(*int64)(unsafe.Add(a, uint64(l0)))
	q3 = lG | 128
	if guarded && uint64(eH+av) >= m.MaxMem || !guarded && uint64(eH+av)|(m.MemSize.Load()-uint64(eH+av+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eH+av))) = uint8(q3)
	nu = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jD = nu + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jD
	K = jD
	goto cz
cB:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 10
	goto cC
Z:
	ra = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(ra)
	ax = jJ
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 1
	goto cF
aa:
	re = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(re)
	ay = jM
	goto cG
dX:
	eV = *(*int64)(unsafe.Add(a, uint64(l0)))
	rp = 114
	if guarded && uint64(eV+cz) >= m.MaxMem || !guarded && uint64(eV+cz)|(m.MemSize.Load()-uint64(eV+cz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eV+cz))) = uint8(rp)
	jX = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cA = jX + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cA
	if 32766 < uint64(jX) {
		goto ac
	}
	eW = *(*int64)(unsafe.Add(a, uint64(l0)))
	rq = 4
	if guarded && uint64(eW+cA) >= m.MaxMem || !guarded && uint64(eW+cA)|(m.MemSize.Load()-uint64(eW+cA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eW+cA))) = uint8(rq)
	jY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cB = jY + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cB
	if 32766 < uint64(jY) {
		goto ac
	}
	eX = *(*int64)(unsafe.Add(a, uint64(l0)))
	rr = 64
	if guarded && uint64(eX+cB) >= m.MaxMem || !guarded && uint64(eX+cB)|(m.MemSize.Load()-uint64(eX+cB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eX+cB))) = uint8(rr)
	nA = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = nA + 1
	goto cN
cM:
	eT = *(*int64)(unsafe.Add(a, uint64(l0)))
	rm = 82
	if guarded && uint64(eT+cx) >= m.MaxMem || !guarded && uint64(eT+cx)|(m.MemSize.Load()-uint64(eT+cx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eT+cx))) = uint8(rm)
	jV = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cy = jV + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cy
	if 32766 < uint64(jV) {
		goto ab
	}
	eU = *(*int64)(unsafe.Add(a, uint64(l0)))
	rn = 113
	if guarded && uint64(eU+cy) >= m.MaxMem || !guarded && uint64(eU+cy)|(m.MemSize.Load()-uint64(eU+cy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eU+cy))) = uint8(rn)
	jW = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	cz = jW + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cz
	if uint64(jW) < 32767 {
		goto dX
	}
	goto ab
cH:
	if 32767 < uint64(ay) {
		goto j
	}
	eO = *(*int64)(unsafe.Add(a, uint64(l0)))
	rg = 167
	if guarded && uint64(eO+ay) >= m.MaxMem || !guarded && uint64(eO+ay)|(m.MemSize.Load()-uint64(eO+ay+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eO+ay))) = uint8(rg)
	ny = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jN = ny + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jN
	bA = jN
	goto cI
cK:
	eR = *(*int64)(unsafe.Add(a, uint64(l0)))
	rj = lI | 128
	if guarded && uint64(eR+az) >= m.MaxMem || !guarded && uint64(eR+az)|(m.MemSize.Load()-uint64(eR+az+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eR+az))) = uint8(rj)
	nz = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jS = nz + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jS
	aA = jS
	goto cL
cO:
	eY = *(*int64)(unsafe.Add(a, uint64(l0)))
	ru = 12
	if guarded && uint64(eY+bB) >= m.MaxMem || !guarded && uint64(eY+bB)|(m.MemSize.Load()-uint64(eY+bB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eY+bB))) = uint8(ru)
	nC = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	jZ = nC + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = jZ
	cC = jZ
	goto cP
x:
	rA = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rA)
	aD = gE
	goto cS
cQ:
	if 32767 < uint64(cC) {
		gE = cC
		goto x
	}
	aB = cC
	gC = base.I64_extend_i32_u(fV)
	lK = fV
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aB) <= 32767 {
		goto dZ
	}
	ry = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(ry)
	gD = aB
d0:
	j1 = int64(uint64(gC) >> 7)
	lL = base.I32_wrap_i64(j1)
	if base.B2i32(uint64(gC) < 16384) == 0 {
		aB = gD
		gC = j1
		lK = lL
		goto dY
	}
	aC = gD
	lM = lL
	goto cR
dZ:
	eZ = *(*int64)(unsafe.Add(a, uint64(l0)))
	rx = lK | 128
	if guarded && uint64(eZ+aB) >= m.MaxMem || !guarded && uint64(eZ+aB)|(m.MemSize.Load()-uint64(eZ+aB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eZ+aB))) = uint8(rx)
	nD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j0 = nD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j0
	gD = j0
	goto d0
cT:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 11
	goto cU
y:
	rG = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rG)
	gG = gF
	goto cV
cW:
	lN = he & 255
	goto cX
cY:
	e5 = *(*int64)(unsafe.Add(a, uint64(l0)))
	rH = fW | 128
	if guarded && uint64(e5+v) >= m.MaxMem || !guarded && uint64(e5+v)|(m.MemSize.Load()-uint64(e5+v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e5+v))) = uint8(rH)
	nG = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	j7 = nG + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = j7
	e6 = j7
	goto cZ
af:
	rL = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rL)
	aE = ka
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 11
	goto c2
z:
	rQ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rQ)
	aF = gI
	goto c3
c4:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 3
	goto c5
d1:
	fd = *(*int64)(unsafe.Add(a, uint64(l0)))
	rV = 3
	if guarded && uint64(fd+bI) >= m.MaxMem || !guarded && uint64(fd+bI)|(m.MemSize.Load()-uint64(fd+bI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fd+bI))) = uint8(rV)
	kg = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bJ = kg + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bJ
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+2)) >= 1<<48 {
		panic(oob{})
	}
	hh = int32(*(*uint16)(unsafe.Add(a, uint64(s))))
	kh = base.I64_extend_i32_u(hh) & 65535
	if 32766 < uint64(kg) {
		kj = bJ
		kk = kh
		lP = hh
		goto c8
	}
	fe = *(*int64)(unsafe.Add(a, uint64(l0)))
	rW = 66
	if guarded && uint64(fe+bJ) >= m.MaxMem || !guarded && uint64(fe+bJ)|(m.MemSize.Load()-uint64(fe+bJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fe+bJ))) = uint8(rW)
	nJ = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	ki = nJ + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ki
	gJ = ki
	kl = kh
	cX = hh
	goto c9
c6:
	fc = *(*int64)(unsafe.Add(a, uint64(l0)))
	rT = 32
	if guarded && uint64(fc+aF) >= m.MaxMem || !guarded && uint64(fc+aF)|(m.MemSize.Load()-uint64(fc+aF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fc+aF))) = uint8(rT)
	ke = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bI = ke + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bI
	if uint64(ke) < 32767 {
		goto d1
	}
	kf = bI
	goto c7
da:
	N = gJ
	ff = kl
	hi = cX
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(N) < 32768 {
		goto d2
	}
	rZ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(rZ)
	fh = N
d3:
	gK = int64(uint64(ff) >> 7)
	fY = base.I32_wrap_i64(gK)
	if 16383 < uint64(ff) {
		N = fh
		ff = gK
		hi = fY
		goto ap
	}
	if fY&64 != 0 {
		N = fh
		ff = gK
		hi = fY
		goto ap
	}
	aG = fh
	lR = fY
	goto db
d2:
	fg = *(*int64)(unsafe.Add(a, uint64(l0)))
	rY = hi | 128
	if guarded && uint64(fg+N) >= m.MaxMem || !guarded && uint64(fg+N)|(m.MemSize.Load()-uint64(fg+N+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fg+N))) = uint8(rY)
	nK = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	km = nK + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = km
	fh = km
	goto d3
ag:
	r2 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(r2)
	bL = kp
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 3
	goto de
A:
	r7 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(r7)
	goto df
dg:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+176)) >= 1<<48 {
		panic(oob{})
	}
	nP = *(*int64)(unsafe.Add(a, uint64(l1)+168))
	ks = nP&(gL-gM) + gM
	goto dh
d:
	j = gO
	hn = 1
	goto ah
d4:
	if cY != 0 {
		goto d5
	}
d6:
	if 2 <= uint32(lT) {
		goto d
	}
	goto b
dl:
	if !guarded && m.MemSize.Load() < uint64(_consts[107]) {
		panic(oob{})
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, _consts[108])))
	if r9 != 0 {
		goto b
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint64(d)+6)))
	lV = lT << 24
	f = hk<<8 | cY | sa<<16 | lV
	m.StepsLeft = b - 1
	Fn17080(m, d+16, f)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+57)) >= 1<<48 {
		panic(oob{})
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint64(d)+56)))
	if sb != 0 {
		goto b
	}
	c = d + 65
	hl = 31
	aL = f & hl
	b2 = int32(uint32(f) >> 30)
	b3 = int32(uint32(f)>>5) & hl
	cZ = int32(uint32(f)>>16) & hl
	if f&1056964608 == 134217728 {
		goto d7
	}
	l6 = f & -3841
	if l6 == -721211297 {
		goto d8
	}
	if f&-3873 == -721211233 {
		goto d9
	}
	if l6 == -721211169 {
		goto ea
	}
	if f&-32 == -720669664 {
		goto eb
	}
	if f&1073740800 == 952090624 {
		goto ec
	}
	if f&1059064832 == 941621248 {
		goto ed
	}
	l9 = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = l9
	if !guarded && uint64(d+68)|(m.MemSize.Load()-uint64(d+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+68))) = l9
a:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+72)) >= 1<<48 {
		panic(oob{})
	}
	sx = int32(*(*uint8)(unsafe.Add(a, uint64(d)+71)))
	if sx != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17082(m, d+72, d)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+89)) >= 1<<48 {
		panic(oob{})
	}
	sy = int32(*(*uint8)(unsafe.Add(a, uint64(d)+88)))
	if sy != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn17083(m, d+96, f)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+153)) >= 1<<48 {
		panic(oob{})
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint64(d)+152)))
	if sz != 0 {
		goto b
	}
	if f&2145443840 != 448806912 {
		goto d
	}
	mc = 12
	md = 0
	if base.B2i32(hk&mc == mc)^base.B2i32(lV < md) == md {
		goto b
	}
	goto d
dk:
	if 13 <= uint32((hj-76)&255) {
		goto d
	}
	goto b
dj:
	lU = hj & 255
	if uint32(lU-33) < 12 {
		goto d4
	}
	switch lU - 57 {
	case 0, 2:
	default:
		goto b
	case 8:
		goto ee
	}
	if cY&223 != 0 {
		goto d
	}
	goto b
ee:
	if 3 < uint32(cY) {
		goto d
	}
	if 3 <= uint32(hk) {
		goto d
	}
	goto b
d8:
	sv = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(sv)
	*(*int32)(unsafe.Add(a, uint64(c))) = 522125318
	sw = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sw)
	goto a
ef:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+5)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(b2)
	st = 3
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(st)
	su = 256
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+5)) = uint16(su)
	goto a
eg:
	mb = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = mb
	if !guarded && uint64(d+68)|(m.MemSize.Load()-uint64(d+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+68))) = mb
	goto a
d7:
	hm = int32(uint32(f)>>10) & 31
	lW = f & 2097152
	lX = f & 4194304
	if f&8388608 != 0 {
		goto eh
	}
	if base.B2i32(lW == 0)&base.B2i32(hm == 31) == 0 {
		lY = 0
		if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(c))) = lY
		if !guarded && uint64(d+68)|(m.MemSize.Load()-uint64(d+68+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(d+68))) = lY
		goto a
	}
	if lX == 0 {
		goto ef
	}
	if cZ == 31 {
		goto ei
	}
	l5 = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = l5
	if !guarded && uint64(d+68)|(m.MemSize.Load()-uint64(d+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+68))) = l5
	goto a
ej:
	if hm != 31 {
		goto aq
	}
	if f&32768 == 0 {
		goto aq
	}
	if cZ == 31 {
		goto ek
	}
aq:
	lZ = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = lZ
	if !guarded && uint64(d+68)|(m.MemSize.Load()-uint64(d+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+68))) = lZ
	goto a
eh:
	if lW == 0 {
		goto ej
	}
	if hm != 31 {
		goto eg
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+5)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(b2)
	sc = 5
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(sc)
	sd = 256
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+5)) = uint16(sd)
	goto a
ek:
	se = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(se)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(b2)
	sf = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sf)
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(base.B2i32(lX == 0))
	goto a
ei:
	sg = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(sg)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(b2)
	sh = 2
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(sh)
	si = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(si)
	goto a
d9:
	sj = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(sj)
	*(*int32)(unsafe.Add(a, uint64(c))) = 522125320
	sk = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sk)
	goto a
ea:
	sl = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(sl)
	*(*int32)(unsafe.Add(a, uint64(c))) = 522125321
	sm = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sm)
	goto a
eb:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	sn = 775
	*(*uint16)(unsafe.Add(a, uint64(c))) = uint16(sn)
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c)+3)) = 16785183
	goto a
ec:
	so = 31
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+4)) = uint16(so)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(b2)
	sp = 0
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(sp)
	sq = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(sq)
	goto a
el:
	ma = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(c))) = ma
	if !guarded && uint64(d+68)|(m.MemSize.Load()-uint64(d+68+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d+68))) = ma
	goto a
ed:
	l7 = int32(uint32(f)>>12) & 7
	if f&32768 != 0 {
		goto em
	}
	l8 = l7
en:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(l8)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(cZ)
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aL)
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(b2)
	sr = 4
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(sr)
	ss = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+6)) = uint8(ss)
	goto a
em:
	if l7 != 0 {
		goto el
	}
	l8 = 8
	goto en
d5:
	c0 = hj - 33
	if uint32(c0&255) <= 10 {
		goto eo
	}
	kt = 0
ep:
	if kt != base.I64_extend_i32_u(cY) {
		goto d
	}
	goto d6
eo:
	if guarded && uint64(base.I64_extend_i32_u(c0)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(c0)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(c0)&255<<3+int64(_consts[109]))) >= 1<<48 {
		panic(oob{})
	}
	nS = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(c0)&255<<3)+uint64(_consts[110])))
	kt = nS
	goto ep
dm:
	O = bP
	P = bP
	T = aM
	goto f
ar:
	h = bR
	i = ky
	b5 = mj
	b6 = mi
	goto k
e:
	ky = aI
	mi = aO
	mj = 1
	goto ar
B:
	if 63 < uint64(fn) {
		aI = k
		aO = l
		goto e
	}
	kv = int64(1) << (uint(fn) % 64)
	kw = kv | bR
	if aN&1 != 0 {
		goto eq
	}
	gP = kw
er:
	if l != 0 {
		goto es
	}
	kx = kv
et:
	fo = kx | k
	fZ = 1
	switch ho - 2 {
	case 0:
		goto eu
	case 1:
		goto ev
	default:
		h = gP
		i = fo
		b5 = 0
		b6 = fZ
		goto k
	}
dp:
	ho = 1
	goto B
dq:
	if mh&2 == 0 {
		aI = k
		aO = l
		goto e
	}
	ho = 3
	goto B
do:
	if 2 <= uint32((b4-79)&255) {
		aI = k
		aO = l
		goto e
	}
	ky = k
	mi = l
	mj = aN
	goto ar
eq:
	gP = bR
	goto er
es:
	kx = 0
	goto et
ev:
	if aN&1 != 0 {
		aI = fo
		aO = fZ
		goto e
	}
	h = kw
	i = fo
	b5 = int32(uint32(mh&4) >> 2)
	b6 = fZ
	goto k
eu:
	h = gP
	i = fo
	b5 = aN
	b6 = fZ
	goto k
dt:
	mm = 1
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+13)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bQ)+12)) = uint8(mm)
	O = h
	P = i
	T = mm
	goto f
aj:
	cH = cH + 16
	fp = fp + 1
	goto dr
ds:
	if 1 < uint32((hp-79)&255) {
		O = h
		P = i
		T = aM
		goto f
	}
	if uint64(j) <= uint64(fp) {
		O = h
		P = i
		T = aM
		goto f
	}
	goto aj
du:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 1
	goto dv
ew:
	fr = *(*int64)(unsafe.Add(a, uint64(l0)))
	sE = 1
	if guarded && uint64(fr+bT) >= m.MaxMem || !guarded && uint64(fr+bT)|(m.MemSize.Load()-uint64(fr+bT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fr+bT))) = uint8(sE)
	kD = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bU = kD + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bU
	nZ = int64(*(*uint32)(unsafe.Add(a, uint64(ad))))
	kE = nZ*56 + 674064
	if 32766 < uint64(kD) {
		kG = kE
		kH = bU
		goto dy
	}
	fs = *(*int64)(unsafe.Add(a, uint64(l0)))
	sF = 66
	if guarded && uint64(fs+bU) >= m.MaxMem || !guarded && uint64(fs+bU)|(m.MemSize.Load()-uint64(fs+bU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fs+bU))) = uint8(sF)
	n0 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kF = n0 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kF
	gQ = kE
	kI = kF
	goto dz
dw:
	fq = *(*int64)(unsafe.Add(a, uint64(l0)))
	sC = 32
	if guarded && uint64(fq+bS) >= m.MaxMem || !guarded && uint64(fq+bS)|(m.MemSize.Load()-uint64(fq+bS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fq+bS))) = uint8(sC)
	kB = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bT = kB + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bT
	if uint64(kB) < 32767 {
		goto ew
	}
	kC = bT
	goto dx
dA:
	fu = *(*int64)(unsafe.Add(a, uint64(l0)))
	sH = hq | 128
	if guarded && uint64(fu+Q) >= m.MaxMem || !guarded && uint64(fu+Q)|(m.MemSize.Load()-uint64(fu+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fu+Q))) = uint8(sH)
	n1 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kJ = n1 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kJ
	y = kJ
	goto dB
al:
	sK = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(sK)
	bW = kM
	goto dC
dD:
	*(*int32)(unsafe.Add(a, uint64(l0)+132)) = 9
	goto dE
n:
	sQ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(sQ)
	goto dF
dG:
	if guarded {
		if uint64(n)+8 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(f3)+uint64(_consts[111]) >= m.MaxMem {
			panic(oob{})
		}
	}
	z = n
	gS = 0
	gT = kQ
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = d + 104
	if !guarded && uint64(z+8)|(m.MemSize.Load()-uint64(z+8+8)) >= 1<<48 {
		panic(oob{})
	}
	n6 = *(*int64)(unsafe.Add(a, uint64(z+8)))
	if !guarded && uint64(fB)|(m.MemSize.Load()-uint64(fB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(fB))) = n6
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(z)))
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+104)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = n7
	m.StepsLeft = b - 1
	Fn17092(m, l0, d+96, gS, gT, aH, hr)
	a = m.M
	b = m.StepsLeft
	n8 = *(*int64)(unsafe.Add(a, uint64(fB)))
	sS = int32(*(*uint8)(unsafe.Add(a, uint64(d)+96)))
	if uint32((sS-79)&255) < 2 {
		goto ey
	}
	gU = gT + 4
ez:
	kR = gS + 1
	if j != kR {
		z = z + 16
		gS = kR
		gT = gU
		goto ex
	}
	kS = gU
	goto dH
ey:
	gU = n8
	goto ez
an:
	fM = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(fM+cT) >= m.MaxMem || !guarded && uint64(fM+cT)|(m.MemSize.Load()-uint64(fM+cT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fM+cT))) = uint8(mz)
	k8 = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	bZ = k8 + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = bZ
	if 32766 < uint64(k8) {
		cU = bZ
		goto o
	}
	fN = *(*int64)(unsafe.Add(a, uint64(l0)))
	s4 = 11
	if guarded && uint64(fN+bZ) >= m.MaxMem || !guarded && uint64(fN+bZ)|(m.MemSize.Load()-uint64(fN+bZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fN+bZ))) = uint8(s4)
	oi = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	k9 = oi + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = k9
	g4 = k9
	goto dN
c:
	bY = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	if uint64(bY) <= 32767 {
		goto eA
	}
	s0 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(s0)
	cS = bY
eB:
	s1 = *(*int32)(unsafe.Add(a, uint64(l0)+128))
	f2 = s1 - 1
	if 128 <= uint32(f2) {
		goto eC
	}
	fL = cS
	my = f2
eD:
	if 32768 <= uint64(fL) {
		cU = fL
		goto o
	}
	cT = fL
	mz = my
	goto an
as:
	if guarded {
		if uint64(ab) >= m.MaxMem {
			panic(oob{})
		}
	}
	cR = ab
	g1 = 0
eE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+4)) >= 1<<48 {
		panic(oob{})
	}
	fI = int64(*(*uint32)(unsafe.Add(a, uint64(cR))))
	if guarded && uint64(cQ+674064+fI*56) >= m.MaxMem || !guarded && uint64(cQ+674064+fI*56)|(m.MemSize.Load()-uint64(cQ+674064+fI*56+8)) >= 1<<48 {
		panic(oob{})
	}
	of = *(*int64)(unsafe.Add(a, uint64(cQ+674064+fI*56)))
	if n9 != of {
		goto eF
	}
	m.StepsLeft = b - 1
	Fn17129(m, l0, l2, g1)
	a = m.M
	b = m.StepsLeft
	goto c
eG:
	m.StepsLeft = b - 1
	Fn17129(m, l0, l2, gW)
	a = m.M
	b = m.StepsLeft
	k2 = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if k2 == 0 {
		goto c
	}
	oe = *(*int64)(unsafe.Add(a, uint64(l2)))
	k3 = k2
	cQ = oe
	goto as
eH:
	if ms&152 != 0 {
		goto eI
	}
	k0 = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if k0 == 0 {
		goto c
	}
	g0 = 0
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn17129(m, l0, l2, g0)
	a = m.M
	b = m.StepsLeft
	k1 = g0 + 1
	if k0 != k1 {
		g0 = k1
		goto eJ
	}
	goto c
dI:
	S = n + bM<<4
	if guarded && uint64(S-16) >= m.MaxMem || !guarded && uint64(S-16)|(m.MemSize.Load()-uint64(S-16+1)) >= 1<<48 {
		panic(oob{})
	}
	sT = int32(*(*uint8)(unsafe.Add(a, uint64(S-16))))
	mr = sT - 81
	if 7 < uint32(mr) {
		goto c
	}
	if guarded && uint64(S-8) >= m.MaxMem || !guarded && uint64(S-8)|(m.MemSize.Load()-uint64(S-8+8)) >= 1<<48 {
		panic(oob{})
	}
	kT = *(*int64)(unsafe.Add(a, uint64(S-8)))
	ms = int32(1) << (uint(mr) % 32)
	if ms&7 == 0 {
		goto eH
	}
	gV = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if gV == 0 {
		goto c
	}
	n9 = *(*int64)(unsafe.Add(a, uint64(aH)+24))
	cM = *(*int64)(unsafe.Add(a, uint64(l2)))
	if guarded {
		if uint64(ab) >= m.MaxMem {
			panic(oob{})
		}
	}
	cN = ab
	gW = 0
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+4)) >= 1<<48 {
		panic(oob{})
	}
	fC = int64(*(*uint32)(unsafe.Add(a, uint64(cN))))
	if guarded && uint64(cM+674064+fC*56) >= m.MaxMem || !guarded && uint64(cM+674064+fC*56)|(m.MemSize.Load()-uint64(cM+674064+fC*56+8)) >= 1<<48 {
		panic(oob{})
	}
	oa = *(*int64)(unsafe.Add(a, uint64(cM+674064+fC*56)))
	if oa == kT {
		goto eG
	}
	kU = gW + 1
	if gV != kU {
		cN = cN + 4
		gW = kU
		goto eK
	}
	k3 = gV
	cQ = cM
	goto as
dJ:
	fD = *(*int64)(unsafe.Add(a, uint64(l0)))
	sU = 12
	if guarded && uint64(fD+bX) >= m.MaxMem || !guarded && uint64(fD+bX)|(m.MemSize.Load()-uint64(fD+bX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fD+bX))) = uint8(sU)
	ob = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kV = ob + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kV
	cO = kV
	goto dK
dL:
	if 32767 < uint64(cO) {
		cU = cO
		goto o
	}
	aJ = cO
	gX = base.I64_extend_i32_u(f1)
	mt = f1
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aJ) <= 32767 {
		goto eM
	}
	sY = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(sY)
	gY = aJ
eN:
	kX = int64(uint64(gX) >> 7)
	mu = base.I32_wrap_i64(kX)
	if base.B2i32(uint64(gX) < 16384) == 0 {
		aJ = gY
		gX = kX
		mt = mu
		goto eL
	}
	fF = gY
	mv = mu
	goto dM
eM:
	fE = *(*int64)(unsafe.Add(a, uint64(l0)))
	sX = mt | 128
	if guarded && uint64(fE+aJ) >= m.MaxMem || !guarded && uint64(fE+aJ)|(m.MemSize.Load()-uint64(fE+aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fE+aJ))) = uint8(sX)
	oc = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	kW = oc + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = kW
	gY = kW
	goto eN
eO:
	m.StepsLeft = b - 1
	Fn17130(m, l0, l2, gZ)
	a = m.M
	b = m.StepsLeft
	goto c
eI:
	kY = *(*int64)(unsafe.Add(a, uint64(l2)+8))
	if kY == 0 {
		goto c
	}
	fG = *(*int64)(unsafe.Add(a, uint64(l2)))
	if guarded {
		if uint64(ab) >= m.MaxMem {
			panic(oob{})
		}
	}
	cP = ab
	gZ = 0
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cP)|(m.MemSize.Load()-uint64(cP+4)) >= 1<<48 {
		panic(oob{})
	}
	fH = int64(*(*uint32)(unsafe.Add(a, uint64(cP))))
	if guarded && uint64(fG+674064+fH*56) >= m.MaxMem || !guarded && uint64(fG+674064+fH*56)|(m.MemSize.Load()-uint64(fG+674064+fH*56+8)) >= 1<<48 {
		panic(oob{})
	}
	od = *(*int64)(unsafe.Add(a, uint64(fG+674064+fH*56)))
	if od == kT {
		goto eO
	}
	kZ = gZ + 1
	if kY != kZ {
		cP = cP + 4
		gZ = kZ
		goto eP
	}
	goto c
eF:
	k4 = g1 + 1
	if k3 != k4 {
		cR = cR + 4
		g1 = k4
		goto eE
	}
	goto c
eA:
	fJ = *(*int64)(unsafe.Add(a, uint64(l0)))
	sZ = 12
	if guarded && uint64(fJ+bY) >= m.MaxMem || !guarded && uint64(fJ+bY)|(m.MemSize.Load()-uint64(fJ+bY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fJ+bY))) = uint8(sZ)
	og = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	k5 = og + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = k5
	cS = k5
	goto eB
eC:
	if 32767 < uint64(cS) {
		cU = cS
		goto o
	}
	aK = cS
	g2 = base.I64_extend_i32_u(f2)
	mw = f2
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint64(aK) <= 32767 {
		goto eR
	}
	s3 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+136)) = uint8(s3)
	g3 = aK
eS:
	k7 = int64(uint64(g2) >> 7)
	mx = base.I32_wrap_i64(k7)
	if base.B2i32(uint64(g2) < 16384) == 0 {
		aK = g3
		g2 = k7
		mw = mx
		goto eQ
	}
	fL = g3
	my = mx
	goto eD
eR:
	fK = *(*int64)(unsafe.Add(a, uint64(l0)))
	s2 = mw | 128
	if guarded && uint64(fK+aK) >= m.MaxMem || !guarded && uint64(fK+aK)|(m.MemSize.Load()-uint64(fK+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fK+aK))) = uint8(s2)
	oh = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	k6 = oh + 1
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = k6
	g3 = k6
	goto eS
aU:
	fO = *(*int64)(unsafe.Add(a, uint64(l0)))
	s7 = 11
	if guarded && uint64(fO+b0) >= m.MaxMem || !guarded && uint64(fO+b0)|(m.MemSize.Load()-uint64(fO+b0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fO+b0))) = uint8(s7)
	oj = *(*int64)(unsafe.Add(a, uint64(l0)+8))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = oj + 1
	goto aV
}
