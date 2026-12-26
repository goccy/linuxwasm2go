//go:build !(linux || darwin) || !arm64 && !amd64

package p27

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p26"
	"sync/atomic"
	"unsafe"
)

func Fn239(m *base.Module, l0 int64) int64 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	m.Unkernel.Wasm_sync_begin(m)
	a = m.StepsLeft
	m.StepsLeft = a
	return 0
}
func Fn1210(m *base.Module, l0 int64, l1 int32, l2 int32) int32 {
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
	if guarded && uint64(bd<<3+12018992) >= m.MaxMem || !guarded && uint64(bd<<3+12018992)|(m.MemSize.Load()-uint64(bd<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(bd<<3+12018992)))
	if guarded && uint64(eC+118976) >= m.MaxMem || !guarded && uint64(eC+118976)|(m.MemSize.Load()-uint64(eC+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	qm = *(*int32)(unsafe.Add(a, uint64(eC+118976)))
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
	if guarded && uint64(aF<<3+12018992) >= m.MaxMem || !guarded && uint64(aF<<3+12018992)|(m.MemSize.Load()-uint64(aF<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eG = *(*int64)(unsafe.Add(a, uint64(aF<<3+12018992)))
	if guarded && uint64(eG+91840) >= m.MaxMem || !guarded && uint64(eG+91840)|(m.MemSize.Load()-uint64(eG+91840+4)) >= 1<<48 {
		panic(oob{})
	}
	lX = *(*int32)(unsafe.Add(a, uint64(eG+91840)))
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
	bV = base.I64_extend_i32_s(l)<<3 + 12018992
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(bV)))
	if guarded && uint64(O+121872) >= m.MaxMem || !guarded && uint64(O+121872)|(m.MemSize.Load()-uint64(O+121872+8)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int64)(unsafe.Add(a, uint64(O+121872)))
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
	cn = jk<<3 + 12018992
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+8)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(cn)))
	dU = k + 121960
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
	if guarded && uint64(k+119264) >= m.MaxMem || !guarded && uint64(k+119264)|(m.MemSize.Load()-uint64(k+119264+8)) >= 1<<48 {
		panic(oob{})
	}
	ot = *(*int64)(unsafe.Add(a, uint64(k+119264)))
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
	if guarded && uint64(ai+119280) >= m.MaxMem || !guarded && uint64(ai+119280)|(m.MemSize.Load()-uint64(ai+119280+8)) >= 1<<48 {
		panic(oob{})
	}
	gd = *(*int64)(unsafe.Add(a, uint64(ai+119280)))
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
	if !guarded && uint64(ai+119288)|(m.MemSize.Load()-uint64(ai+119288+4)) >= 1<<48 {
		panic(oob{})
	}
	ge = int64(*(*uint32)(unsafe.Add(a, uint64(ai+119288))))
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
	if guarded && uint64(k+119272) >= m.MaxMem || !guarded && uint64(k+119272)|(m.MemSize.Load()-uint64(k+119272+8)) >= 1<<48 {
		panic(oob{})
	}
	oP = *(*int64)(unsafe.Add(a, uint64(k+119272)))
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
	if guarded && uint64(k+118976) >= m.MaxMem || !guarded && uint64(k+118976)|(m.MemSize.Load()-uint64(k+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int32)(unsafe.Add(a, uint64(k+118976)))
	gZ = q1 + (mk - em)
	*(*int32)(unsafe.Add(a, uint64(c)+40)) = gZ
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+48)) >= 1<<48 {
		panic(oob{})
	}
	q2 = *(*int32)(unsafe.Add(a, uint64(c)+44))
	q3 = *(*int32)(unsafe.Add(a, uint64(k+119128)))
	*(*int32)(unsafe.Add(a, uint64(c)+44)) = q2 + (q3 - em)
	if em != mk {
		goto x
	}
	if guarded && uint64(A+118992) >= m.MaxMem || !guarded && uint64(A+118992)|(m.MemSize.Load()-uint64(A+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	jB = *(*int64)(unsafe.Add(a, uint64(A+118992)))
	if z != jB {
		goto bA
	}
bB:
	if guarded && uint64(A+118980) >= m.MaxMem || !guarded && uint64(A+118980)|(m.MemSize.Load()-uint64(A+118980+4)) >= 1<<48 {
		panic(oob{})
	}
	q4 = *(*int32)(unsafe.Add(a, uint64(A+118980)))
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
	if guarded && uint64(A+118984) >= m.MaxMem || !guarded && uint64(A+118984)|(m.MemSize.Load()-uint64(A+118984+8)) >= 1<<48 {
		panic(oob{})
	}
	oV = *(*int64)(unsafe.Add(a, uint64(A+118984)))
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
	if guarded && uint64(base.I64_extend_i32_s(aD)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(aD)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(aD)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	e5 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(aD)<<3+12018992)))
	if guarded && uint64(e5+121872) >= m.MaxMem || !guarded && uint64(e5+121872)|(m.MemSize.Load()-uint64(e5+121872+8)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int64)(unsafe.Add(a, uint64(e5+121872)))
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
	bq = I<<3 + 12018992
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(bq)))
	d1 = ax + 118976
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+4)) >= 1<<48 {
		panic(oob{})
	}
	hb = *(*int32)(unsafe.Add(a, uint64(d1)))
	if !guarded && uint64(ax+118992)|(m.MemSize.Load()-uint64(ax+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pi = *(*int64)(unsafe.Add(a, uint64(ax+118992)))
	if !guarded && uint64(ax+119000)|(m.MemSize.Load()-uint64(ax+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pj = *(*int64)(unsafe.Add(a, uint64(ax+119000)))
	if pi != pj {
		goto P
	}
	if hb != 0 {
		goto P
	}
	rw = *(*int32)(unsafe.Add(a, uint64(ax+118980)))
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
	d3 = base.I64_extend_i32_s(l1)<<3 + 12018992
	if guarded && uint64(d3) >= m.MaxMem || !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+8)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int64)(unsafe.Add(a, uint64(d3)))
	d4 = ay + 118976
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+4)) >= 1<<48 {
		panic(oob{})
	}
	hf = *(*int32)(unsafe.Add(a, uint64(d4)))
	if !guarded && uint64(ay+118992)|(m.MemSize.Load()-uint64(ay+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pp = *(*int64)(unsafe.Add(a, uint64(ay+118992)))
	if !guarded && uint64(ay+119000)|(m.MemSize.Load()-uint64(ay+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pq = *(*int64)(unsafe.Add(a, uint64(ay+119000)))
	if pp != pq {
		goto R
	}
	if hf != 0 {
		goto R
	}
	rI = *(*int32)(unsafe.Add(a, uint64(ay+118980)))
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
	if guarded && uint64(base.I64_extend_i32_u(l1)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l1)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fd = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l1)<<3+12018992)))
	if guarded && uint64(fd+118976) >= m.MaxMem || !guarded && uint64(fd+118976)|(m.MemSize.Load()-uint64(fd+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	rZ = *(*int32)(unsafe.Add(a, uint64(fd+118976)))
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
	if guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bz)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bz)%64)+152408) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bz)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bz)%64)+152408)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1&63)<<(uint(bz)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bz)%64)+152408+2)) >= 1<<48 {
		panic(oob{})
	}
	pw = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l1&63)<<(uint(bz)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bz)%64)+152408))))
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
	if guarded && uint64(base.I64_extend_i32_s(l1)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	fe = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<3+12018992)))
	if guarded && uint64(fe+118984) >= m.MaxMem || !guarded && uint64(fe+118984)|(m.MemSize.Load()-uint64(fe+118984+8)) >= 1<<48 {
		panic(oob{})
	}
	pz = *(*int64)(unsafe.Add(a, uint64(fe+118984)))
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
	if guarded && uint64(O+118992) >= m.MaxMem || !guarded && uint64(O+118992)|(m.MemSize.Load()-uint64(O+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	nO = *(*int64)(unsafe.Add(a, uint64(O+118992)))
	nP = *(*int64)(unsafe.Add(a, uint64(O+119000)))
	if nO != nP {
		goto t
	}
	if guarded && uint64(O+118976) >= m.MaxMem || !guarded && uint64(O+118976)|(m.MemSize.Load()-uint64(O+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	qr = *(*int32)(unsafe.Add(a, uint64(O+118976)))
	if qr != 0 {
		goto t
	}
	qs = *(*int32)(unsafe.Add(a, uint64(O+118980)))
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
	if guarded && uint64(base.I64_extend_i32_s(l1)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<3+12018992)))
	if guarded && uint64(aa+118992) >= m.MaxMem || !guarded && uint64(aa+118992)|(m.MemSize.Load()-uint64(aa+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	nQ = *(*int64)(unsafe.Add(a, uint64(aa+118992)))
	if !guarded && uint64(aa+119000)|(m.MemSize.Load()-uint64(aa+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	nR = *(*int64)(unsafe.Add(a, uint64(aa+119000)))
	if nQ != nR {
		a5 = l
		goto g
	}
	if guarded && uint64(aa+118976) >= m.MaxMem || !guarded && uint64(aa+118976)|(m.MemSize.Load()-uint64(aa+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	qv = *(*int32)(unsafe.Add(a, uint64(aa+118976)))
	if qv != 0 {
		a5 = l
		goto g
	}
	qw = *(*int32)(unsafe.Add(a, uint64(aa+118980)))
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
	if guarded && uint64(eK+119264) >= m.MaxMem || !guarded && uint64(eK+119264)|(m.MemSize.Load()-uint64(eK+119264+8)) >= 1<<48 {
		panic(oob{})
	}
	f3 = *(*int64)(unsafe.Add(a, uint64(eK+119264)))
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
	if n4 == 11867392 {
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
	if guarded && uint64(base.I64_extend_i32_s(l1)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	bW = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<3+12018992)))
	if guarded && uint64(bW+118984) >= m.MaxMem || !guarded && uint64(bW+118984)|(m.MemSize.Load()-uint64(bW+118984+8)) >= 1<<48 {
		panic(oob{})
	}
	oe = *(*int64)(unsafe.Add(a, uint64(bW+118984)))
	if !guarded && uint64(bW+119264)|(m.MemSize.Load()-uint64(bW+119264+8)) >= 1<<48 {
		panic(oob{})
	}
	of = *(*int64)(unsafe.Add(a, uint64(bW+119264)))
	iM = of - iJ
	qG = *(*int32)(unsafe.Add(a, _consts[11]))
	if l6 != 0 {
		goto cO
	}
	iN = iM
cP:
	eN = *(*int64)(unsafe.Add(a, uint64(bV)))
	if guarded && uint64(eN+118984) >= m.MaxMem || !guarded && uint64(eN+118984)|(m.MemSize.Load()-uint64(eN+118984+8)) >= 1<<48 {
		panic(oob{})
	}
	og = *(*int64)(unsafe.Add(a, uint64(eN+118984)))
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
	if guarded && uint64(base.I64_extend_i32_s(l1)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ab = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<3+12018992)))
	if guarded && uint64(ab+118992) >= m.MaxMem || !guarded && uint64(ab+118992)|(m.MemSize.Load()-uint64(ab+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	nS = *(*int64)(unsafe.Add(a, uint64(ab+118992)))
	if !guarded && uint64(ab+119000)|(m.MemSize.Load()-uint64(ab+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	nT = *(*int64)(unsafe.Add(a, uint64(ab+119000)))
	if nS != nT {
		goto cY
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[10]) {
		panic(oob{})
	}
	l4 = *(*int32)(unsafe.Add(a, _consts[11]))
	if guarded && uint64(ab+118976) >= m.MaxMem || !guarded && uint64(ab+118976)|(m.MemSize.Load()-uint64(ab+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int32)(unsafe.Add(a, uint64(ab+118976)))
	if qB != 0 {
		a5 = l4
		goto g
	}
	qC = *(*int32)(unsafe.Add(a, uint64(ab+118980)))
	if qC != 0 {
		goto cZ
	}
	l5 = l1
c0:
	a5 = l5
	goto g
cD:
	bl = 3
	bm = 12018992
	if guarded && uint64(base.I64_extend_i32_s(l)<<(uint(bl)%64)+bm) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l)<<(uint(bl)%64)+bm)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l)<<(uint(bl)%64)+bm+8)) >= 1<<48 {
		panic(oob{})
	}
	eI = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l)<<(uint(bl)%64)+bm)))
	bn = 91648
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
	if guarded && uint64(aG+118976) >= m.MaxMem || !guarded && uint64(aG+118976)|(m.MemSize.Load()-uint64(aG+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	qx = *(*int32)(unsafe.Add(a, uint64(aG+118976)))
	if !guarded && uint64(aG+119124)|(m.MemSize.Load()-uint64(aG+119124+4)) >= 1<<48 {
		panic(oob{})
	}
	qy = *(*int32)(unsafe.Add(a, uint64(aG+119124)))
	if !guarded && uint64(aG+119128)|(m.MemSize.Load()-uint64(aG+119128+4)) >= 1<<48 {
		panic(oob{})
	}
	qz = *(*int32)(unsafe.Add(a, uint64(aG+119128)))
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
	if nU == 11867392 {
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
	if guarded && uint64(dP<<2+168448) >= m.MaxMem || !guarded && uint64(dP<<2+168448)|(m.MemSize.Load()-uint64(dP<<2+168448+4)) >= 1<<48 {
		panic(oob{})
	}
	iY = int64(*(*uint32)(unsafe.Add(a, uint64(dP<<2+168448))))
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
	if guarded && uint64(dQ<<2+168448) >= m.MaxMem || !guarded && uint64(dQ<<2+168448)|(m.MemSize.Load()-uint64(dQ<<2+168448+4)) >= 1<<48 {
		panic(oob{})
	}
	i3 = int64(*(*uint32)(unsafe.Add(a, uint64(dQ<<2+168448))))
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
	if guarded && uint64(dR<<2+168448) >= m.MaxMem || !guarded && uint64(dR<<2+168448)|(m.MemSize.Load()-uint64(dR<<2+168448+4)) >= 1<<48 {
		panic(oob{})
	}
	ol = int64(*(*uint32)(unsafe.Add(a, uint64(dR<<2+168448))))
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
	if guarded && uint64(k+119264) >= m.MaxMem || !guarded && uint64(k+119264)|(m.MemSize.Load()-uint64(k+119264+8)) >= 1<<48 {
		panic(oob{})
	}
	ov = *(*int64)(unsafe.Add(a, uint64(k+119264)))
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
	if ou == 11867392 {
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
	if guarded && uint64(au+119280) >= m.MaxMem || !guarded && uint64(au+119280)|(m.MemSize.Load()-uint64(au+119280+8)) >= 1<<48 {
		panic(oob{})
	}
	jx = *(*int64)(unsafe.Add(a, uint64(au+119280)))
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	qV = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if qV&2 == 0 {
		A = au
		eV = jx
		goto M
	}
	if !guarded && uint64(au+119288)|(m.MemSize.Load()-uint64(au+119288+4)) >= 1<<48 {
		panic(oob{})
	}
	oN = int64(*(*uint32)(unsafe.Add(a, uint64(au+119288))))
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
	if guarded && uint64(k+119272) >= m.MaxMem || !guarded && uint64(k+119272)|(m.MemSize.Load()-uint64(k+119272+8)) >= 1<<48 {
		panic(oob{})
	}
	oQ = *(*int64)(unsafe.Add(a, uint64(k+119272)))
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
	if !guarded && uint64(A+119000)|(m.MemSize.Load()-uint64(A+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	oT = *(*int64)(unsafe.Add(a, uint64(A+119000)))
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
	if guarded && uint64(dW<<3+12018992) >= m.MaxMem || !guarded && uint64(dW<<3+12018992)|(m.MemSize.Load()-uint64(dW<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	t = *(*int64)(unsafe.Add(a, uint64(dW<<3+12018992)))
	if guarded && uint64(t+118976) >= m.MaxMem || !guarded && uint64(t+118976)|(m.MemSize.Load()-uint64(t+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	g4 = *(*int32)(unsafe.Add(a, uint64(t+118976)))
	if g4 == 0 {
		goto ac
	}
	if !guarded && uint64(t+119132)|(m.MemSize.Load()-uint64(t+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	ri = *(*int32)(unsafe.Add(a, uint64(t+119132)))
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
	if !guarded && uint64(t+119264)|(m.MemSize.Load()-uint64(t+119264+8)) >= 1<<48 {
		panic(oob{})
	}
	e4 = *(*int64)(unsafe.Add(a, uint64(t+119264)))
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
	if !guarded && uint64(t+118992)|(m.MemSize.Load()-uint64(t+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pa = *(*int64)(unsafe.Add(a, uint64(t+118992)))
	if !guarded && uint64(t+119000)|(m.MemSize.Load()-uint64(t+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pb = *(*int64)(unsafe.Add(a, uint64(t+119000)))
	if pa != pb {
		goto C
	}
	rk = *(*int32)(unsafe.Add(a, uint64(t+118980)))
	if rk != 0 {
		goto C
	}
	if !guarded && uint64(t+122112)|(m.MemSize.Load()-uint64(t+122112+8)) >= 1<<48 {
		panic(oob{})
	}
	e3 = *(*int64)(unsafe.Add(a, uint64(t+122112)))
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
	if guarded && uint64(dX<<2+168448) >= m.MaxMem || !guarded && uint64(dX<<2+168448)|(m.MemSize.Load()-uint64(dX<<2+168448+4)) >= 1<<48 {
		panic(oob{})
	}
	ka = int64(*(*uint32)(unsafe.Add(a, uint64(dX<<2+168448))))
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
	if guarded && uint64(dY<<2+168448) >= m.MaxMem || !guarded && uint64(dY<<2+168448)|(m.MemSize.Load()-uint64(dY<<2+168448+4)) >= 1<<48 {
		panic(oob{})
	}
	kf = int64(*(*uint32)(unsafe.Add(a, uint64(dY<<2+168448))))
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
	if guarded && uint64(dZ<<2+168448) >= m.MaxMem || !guarded && uint64(dZ<<2+168448)|(m.MemSize.Load()-uint64(dZ<<2+168448+4)) >= 1<<48 {
		panic(oob{})
	}
	pe = int64(*(*uint32)(unsafe.Add(a, uint64(dZ<<2+168448))))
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
	if !guarded && uint64(ax+119132)|(m.MemSize.Load()-uint64(ax+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	rx = *(*int32)(unsafe.Add(a, uint64(ax+119132)))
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
	if guarded && uint64(base.I64_extend_i32_u(d&63)<<(uint(br)%64)-base.I64_extend_i32_u(int32(uint32(d)>>6))<<(uint(br)%64)+152408) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(d&63)<<(uint(br)%64)-base.I64_extend_i32_u(int32(uint32(d)>>6))<<(uint(br)%64)+152408)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(d&63)<<(uint(br)%64)-base.I64_extend_i32_u(int32(uint32(d)>>6))<<(uint(br)%64)+152408+2)) >= 1<<48 {
		panic(oob{})
	}
	pk = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(d&63)<<(uint(br)%64)-base.I64_extend_i32_u(int32(uint32(d)>>6))<<(uint(br)%64)+152408))))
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
	d2 = pn + 118976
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
	if guarded && uint64(base.I64_extend_i32_s(b9)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(b9)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(b9)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(b9)<<3+12018992)))
	if guarded && uint64(ak+118992) >= m.MaxMem || !guarded && uint64(ak+118992)|(m.MemSize.Load()-uint64(ak+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pl = *(*int64)(unsafe.Add(a, uint64(ak+118992)))
	if !guarded && uint64(ak+119000)|(m.MemSize.Load()-uint64(ak+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int64)(unsafe.Add(a, uint64(ak+119000)))
	if pl != pm {
		he = mC
		goto af
	}
	if guarded && uint64(ak+118976) >= m.MaxMem || !guarded && uint64(ak+118976)|(m.MemSize.Load()-uint64(ak+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	rE = *(*int32)(unsafe.Add(a, uint64(ak+118976)))
	if rE != 0 {
		he = mC
		goto af
	}
	rF = *(*int32)(unsafe.Add(a, uint64(ak+118980)))
	he = base.B2i32(rF == 0)
af:
	if he == 0 {
		goto o
	}
	goto et
ck:
	bs = 3
	bt = 12018992
	if guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bs)%64)+bt) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bs)%64)+bt)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<(uint(bs)%64)+bt+8)) >= 1<<48 {
		panic(oob{})
	}
	e9 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<(uint(bs)%64)+bt)))
	bu = 91648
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
	if !guarded && uint64(ay+119132)|(m.MemSize.Load()-uint64(ay+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	rJ = *(*int32)(unsafe.Add(a, uint64(ay+119132)))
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
	if guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bv)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bv)%64)+152408) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bv)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bv)%64)+152408)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1&63)<<(uint(bv)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bv)%64)+152408+2)) >= 1<<48 {
		panic(oob{})
	}
	pr = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l1&63)<<(uint(bv)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bv)%64)+152408))))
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
	d5 = pu + 118976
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
	if guarded && uint64(base.I64_extend_i32_s(ca)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(ca)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(ca)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	al = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(ca)<<3+12018992)))
	if guarded && uint64(al+118992) >= m.MaxMem || !guarded && uint64(al+118992)|(m.MemSize.Load()-uint64(al+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	ps = *(*int64)(unsafe.Add(a, uint64(al+118992)))
	if !guarded && uint64(al+119000)|(m.MemSize.Load()-uint64(al+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pt = *(*int64)(unsafe.Add(a, uint64(al+119000)))
	if ps != pt {
		hi = mF
		goto ag
	}
	if guarded && uint64(al+118976) >= m.MaxMem || !guarded && uint64(al+118976)|(m.MemSize.Load()-uint64(al+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	rQ = *(*int32)(unsafe.Add(a, uint64(al+118976)))
	if rQ != 0 {
		hi = mF
		goto ag
	}
	rR = *(*int32)(unsafe.Add(a, uint64(al+118980)))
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
	bx = 12018992
	if guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bw)%64)+bx) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bw)%64)+bx)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<(uint(bw)%64)+bx+8)) >= 1<<48 {
		panic(oob{})
	}
	fb = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<(uint(bw)%64)+bx)))
	by = 91844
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
	d7 = base.I64_extend_i32_s(i)<<3 + 12018992
	if guarded && uint64(d7) >= m.MaxMem || !guarded && uint64(d7)|(m.MemSize.Load()-uint64(d7+8)) >= 1<<48 {
		panic(oob{})
	}
	az = *(*int64)(unsafe.Add(a, uint64(d7)))
	d8 = az + 118976
	if guarded && uint64(d8) >= m.MaxMem || !guarded && uint64(d8)|(m.MemSize.Load()-uint64(d8+4)) >= 1<<48 {
		panic(oob{})
	}
	hm = *(*int32)(unsafe.Add(a, uint64(d8)))
	if !guarded && uint64(az+118992)|(m.MemSize.Load()-uint64(az+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pA = *(*int64)(unsafe.Add(a, uint64(az+118992)))
	if !guarded && uint64(az+119000)|(m.MemSize.Load()-uint64(az+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pB = *(*int64)(unsafe.Add(a, uint64(az+119000)))
	if pA != pB {
		goto ah
	}
	if hm != 0 {
		goto ah
	}
	r9 = *(*int32)(unsafe.Add(a, uint64(az+118980)))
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
	if guarded && uint64(J+91880) >= m.MaxMem || !guarded && uint64(J+91880)|(m.MemSize.Load()-uint64(J+91880+8)) >= 1<<48 {
		panic(oob{})
	}
	bj = *(*int64)(unsafe.Add(a, uint64(J+91880)))
	if bj == 0 {
		goto aj
	}
	hq = 0
	sn = *(*int32)(unsafe.Add(a, _consts[8]))
	if sn <= hq {
		fS = hq
		goto ak
	}
	if guarded && uint64(J+91856) >= m.MaxMem || !guarded && uint64(J+91856)|(m.MemSize.Load()-uint64(J+91856+8)) >= 1<<48 {
		panic(oob{})
	}
	eb = *(*int64)(unsafe.Add(a, uint64(J+91856)))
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
	if guarded && uint64(fk<<3+12018992) >= m.MaxMem || !guarded && uint64(fk<<3+12018992)|(m.MemSize.Load()-uint64(fk<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	kD = *(*int64)(unsafe.Add(a, uint64(fk<<3+12018992)))
	b3 = kD + 91512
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
	if guarded && uint64(b4<<3+152408) >= m.MaxMem || !guarded && uint64(b4<<3+152408)|(m.MemSize.Load()-uint64(b4<<3+152408+2)) >= 1<<48 {
		panic(oob{})
	}
	pL = int64(*(*uint16)(unsafe.Add(a, uint64(b4<<3+152408))))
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
	if guarded && uint64(base.I64_extend_i32_s(cd)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(cd)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(cd)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ao = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(cd)<<3+12018992)))
	if guarded && uint64(ao+118992) >= m.MaxMem || !guarded && uint64(ao+118992)|(m.MemSize.Load()-uint64(ao+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pM = *(*int64)(unsafe.Add(a, uint64(ao+118992)))
	if !guarded && uint64(ao+119000)|(m.MemSize.Load()-uint64(ao+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pN = *(*int64)(unsafe.Add(a, uint64(ao+119000)))
	if pM != pN {
		hA = mW
		goto ao
	}
	if guarded && uint64(ao+118976) >= m.MaxMem || !guarded && uint64(ao+118976)|(m.MemSize.Load()-uint64(ao+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	sA = *(*int32)(unsafe.Add(a, uint64(ao+118976)))
	if sA != 0 {
		hA = mW
		goto ao
	}
	sB = *(*int32)(unsafe.Add(a, uint64(ao+118980)))
	hA = base.B2i32(sB == 0)
ao:
	if hA != 0 {
		goto an
	}
	b5 = b4
	er = 0
	fU = eq
E:
	if guarded && uint64(b5<<3+12018992) >= m.MaxMem || !guarded && uint64(b5<<3+12018992)|(m.MemSize.Load()-uint64(b5<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	B = *(*int64)(unsafe.Add(a, uint64(b5<<3+12018992)))
	if guarded && uint64(B+118976) >= m.MaxMem || !guarded && uint64(B+118976)|(m.MemSize.Load()-uint64(B+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	hB = *(*int32)(unsafe.Add(a, uint64(B+118976)))
	if !guarded && uint64(B+118984)|(m.MemSize.Load()-uint64(B+118984+8)) >= 1<<48 {
		panic(oob{})
	}
	fo = *(*int64)(unsafe.Add(a, uint64(B+118984)))
	if !guarded && uint64(B+118992)|(m.MemSize.Load()-uint64(B+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(B+118992)))
	if !guarded && uint64(B+119000)|(m.MemSize.Load()-uint64(B+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pP = *(*int64)(unsafe.Add(a, uint64(B+119000)))
	if pO != pP {
		goto ap
	}
	if hB != 0 {
		goto ap
	}
	sC = *(*int32)(unsafe.Add(a, uint64(B+118980)))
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
	if guarded && uint64(fJ+91856) >= m.MaxMem || !guarded && uint64(fJ+91856)|(m.MemSize.Load()-uint64(fJ+91856+8)) >= 1<<48 {
		panic(oob{})
	}
	ej = *(*int64)(unsafe.Add(a, uint64(fJ+91856)))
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
	if guarded && uint64(base.I64_extend_i32_s(cb)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(cb)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(cb)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	am = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(cb)<<3+12018992)))
	if guarded && uint64(am+118992) >= m.MaxMem || !guarded && uint64(am+118992)|(m.MemSize.Load()-uint64(am+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	px = *(*int64)(unsafe.Add(a, uint64(am+118992)))
	if !guarded && uint64(am+119000)|(m.MemSize.Load()-uint64(am+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	py = *(*int64)(unsafe.Add(a, uint64(am+119000)))
	if px != py {
		hl = mI
		goto ar
	}
	if guarded && uint64(am+118976) >= m.MaxMem || !guarded && uint64(am+118976)|(m.MemSize.Load()-uint64(am+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	r5 = *(*int32)(unsafe.Add(a, uint64(am+118976)))
	if r5 != 0 {
		hl = mI
		goto ar
	}
	r6 = *(*int32)(unsafe.Add(a, uint64(am+118980)))
	hl = base.B2i32(r6 == 0)
ar:
	if hl == 0 {
		goto f
	}
	goto cB
eS:
	bA = 3
	bB = 12018992
	if guarded && uint64(base.I64_extend_i32_s(i)<<(uint(bA)%64)+bB) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(i)<<(uint(bA)%64)+bB)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(i)<<(uint(bA)%64)+bB+8)) >= 1<<48 {
		panic(oob{})
	}
	ff = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(i)<<(uint(bA)%64)+bB)))
	bC = 91648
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
	if !guarded && uint64(az+119132)|(m.MemSize.Load()-uint64(az+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	sa = *(*int32)(unsafe.Add(a, uint64(az+119132)))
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
	if guarded && uint64(base.I64_extend_i32_u(i&63)<<(uint(bD)%64)-base.I64_extend_i32_u(int32(uint32(i)>>6))<<(uint(bD)%64)+152408) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(i&63)<<(uint(bD)%64)-base.I64_extend_i32_u(int32(uint32(i)>>6))<<(uint(bD)%64)+152408)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(i&63)<<(uint(bD)%64)-base.I64_extend_i32_u(int32(uint32(i)>>6))<<(uint(bD)%64)+152408+2)) >= 1<<48 {
		panic(oob{})
	}
	pD = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(i&63)<<(uint(bD)%64)-base.I64_extend_i32_u(int32(uint32(i)>>6))<<(uint(bD)%64)+152408))))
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
	ea = pG + 118976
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
	if guarded && uint64(base.I64_extend_i32_s(cc)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(cc)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(cc)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	an = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(cc)<<3+12018992)))
	if guarded && uint64(an+118992) >= m.MaxMem || !guarded && uint64(an+118992)|(m.MemSize.Load()-uint64(an+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pE = *(*int64)(unsafe.Add(a, uint64(an+118992)))
	if !guarded && uint64(an+119000)|(m.MemSize.Load()-uint64(an+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pF = *(*int64)(unsafe.Add(a, uint64(an+119000)))
	if pE != pF {
		hp = mL
		goto as
	}
	if guarded && uint64(an+118976) >= m.MaxMem || !guarded && uint64(an+118976)|(m.MemSize.Load()-uint64(an+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	sh = *(*int32)(unsafe.Add(a, uint64(an+118976)))
	if sh != 0 {
		hp = mL
		goto as
	}
	si = *(*int32)(unsafe.Add(a, uint64(an+118980)))
	hp = base.B2i32(si == 0)
as:
	if hp == 0 {
		ar = bc
		goto c
	}
	goto gl
f1:
	bE = 3
	bF = 12018992
	if guarded && uint64(base.I64_extend_i32_s(i)<<(uint(bE)%64)+bF) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(i)<<(uint(bE)%64)+bF)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(i)<<(uint(bE)%64)+bF+8)) >= 1<<48 {
		panic(oob{})
	}
	fi = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(i)<<(uint(bE)%64)+bF)))
	bG = 91844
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
	if guarded && uint64(J+91656) >= m.MaxMem || !guarded && uint64(J+91656)|(m.MemSize.Load()-uint64(J+91656+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(J+91656)))
	if C == 0 {
		goto gm
	}
	m1 = 0
	sN = *(*int32)(unsafe.Add(a, _consts[8]))
	if sN <= m1 {
		bS = m1
		goto q
	}
	if !guarded && uint64(J+91856)|(m.MemSize.Load()-uint64(J+91856+8)) >= 1<<48 {
		panic(oob{})
	}
	ee = *(*int64)(unsafe.Add(a, uint64(J+91856)))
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
	if guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bL)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bL)%64)+152408) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(l1&63)<<(uint(bL)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bL)%64)+152408)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(l1&63)<<(uint(bL)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bL)%64)+152408+2)) >= 1<<48 {
		panic(oob{})
	}
	pS = int64(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(l1&63)<<(uint(bL)%64)-base.I64_extend_i32_u(int32(uint32(l1)>>6))<<(uint(bL)%64)+152408))))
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
	if guarded && uint64(c4<<3+12018992) >= m.MaxMem || !guarded && uint64(c4<<3+12018992)|(m.MemSize.Load()-uint64(c4<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(c4<<3+12018992)))
	if guarded && uint64(R+118976) >= m.MaxMem || !guarded && uint64(R+118976)|(m.MemSize.Load()-uint64(R+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	hL = *(*int32)(unsafe.Add(a, uint64(R+118976)))
	if !guarded && uint64(R+118992)|(m.MemSize.Load()-uint64(R+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	pV = *(*int64)(unsafe.Add(a, uint64(R+118992)))
	if !guarded && uint64(R+119000)|(m.MemSize.Load()-uint64(R+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	pW = *(*int64)(unsafe.Add(a, uint64(R+119000)))
	if pV != pW {
		goto at
	}
	if hL != 0 {
		goto at
	}
	sU = *(*int32)(unsafe.Add(a, uint64(R+118980)))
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
	if guarded && uint64(fv<<3+12018992) >= m.MaxMem || !guarded && uint64(fv<<3+12018992)|(m.MemSize.Load()-uint64(fv<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(fv<<3+12018992)))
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
	y = k6 + 91512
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
	if guarded && uint64(base.I64_extend_i32_u(aE)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aE)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aE)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aE)<<3+12018992)))
	if guarded && uint64(S+118976) >= m.MaxMem || !guarded && uint64(S+118976)|(m.MemSize.Load()-uint64(S+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	hW = *(*int32)(unsafe.Add(a, uint64(S+118976)))
	if !guarded && uint64(S+118992)|(m.MemSize.Load()-uint64(S+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	p6 = *(*int64)(unsafe.Add(a, uint64(S+118992)))
	if !guarded && uint64(S+119000)|(m.MemSize.Load()-uint64(S+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	p7 = *(*int64)(unsafe.Add(a, uint64(S+119000)))
	if p6 != p7 {
		goto ay
	}
	if hW != 0 {
		goto ay
	}
	th = *(*int32)(unsafe.Add(a, uint64(S+118980)))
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
	if guarded && uint64(dy&15<<3+12018992) >= m.MaxMem || !guarded && uint64(dy&15<<3+12018992)|(m.MemSize.Load()-uint64(dy&15<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	T = *(*int64)(unsafe.Add(a, uint64(dy&15<<3+12018992)))
	if guarded && uint64(T+118976) >= m.MaxMem || !guarded && uint64(T+118976)|(m.MemSize.Load()-uint64(T+118976+4)) >= 1<<48 {
		panic(oob{})
	}
	ii = *(*int32)(unsafe.Add(a, uint64(T+118976)))
	if !guarded && uint64(T+118992)|(m.MemSize.Load()-uint64(T+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	qh = *(*int64)(unsafe.Add(a, uint64(T+118992)))
	if !guarded && uint64(T+119000)|(m.MemSize.Load()-uint64(T+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	qi = *(*int64)(unsafe.Add(a, uint64(T+119000)))
	if qh != qi {
		goto aB
	}
	if ii != 0 {
		goto aB
	}
	tH = *(*int32)(unsafe.Add(a, uint64(T+118980)))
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
	if guarded && uint64(fI+91856) >= m.MaxMem || !guarded && uint64(fI+91856)|(m.MemSize.Load()-uint64(fI+91856+8)) >= 1<<48 {
		panic(oob{})
	}
	ei = *(*int64)(unsafe.Add(a, uint64(fI+91856)))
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
	cK = kD + 91520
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
	if !guarded && uint64(B+119132)|(m.MemSize.Load()-uint64(B+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	sD = *(*int32)(unsafe.Add(a, uint64(B+119132)))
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
	bJ = 12018992
	if guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bI)%64)+bJ) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(l1)<<(uint(bI)%64)+bJ)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(l1)<<(uint(bI)%64)+bJ+8)) >= 1<<48 {
		panic(oob{})
	}
	fs = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(l1)<<(uint(bI)%64)+bJ)))
	bK = 91648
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
	if !guarded && uint64(R+119132)|(m.MemSize.Load()-uint64(R+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	sV = *(*int32)(unsafe.Add(a, uint64(R+119132)))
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
	if guarded && uint64(base.I64_extend_i32_u(aE)<<3+152408) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aE)<<3+152408)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aE)<<3+152408+8)) >= 1<<48 {
		panic(oob{})
	}
	lh = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aE)<<3+152408)))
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
	if guarded && uint64(b7<<3+12018992) >= m.MaxMem || !guarded && uint64(b7<<3+12018992)|(m.MemSize.Load()-uint64(b7<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(b7<<3+12018992)))
	bM = ap + 118976
	if guarded && uint64(ap+118992) >= m.MaxMem || !guarded && uint64(ap+118992)|(m.MemSize.Load()-uint64(ap+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int64)(unsafe.Add(a, uint64(ap+118992)))
	if !guarded && uint64(ap+119000)|(m.MemSize.Load()-uint64(ap+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, uint64(ap+119000)))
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
	tc = *(*int32)(unsafe.Add(a, uint64(ap+118980)))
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
	if !guarded && uint64(ap+119132)|(m.MemSize.Load()-uint64(ap+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	te = *(*int32)(unsafe.Add(a, uint64(ap+119132)))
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
	if !guarded && uint64(S+119132)|(m.MemSize.Load()-uint64(S+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	ti = *(*int32)(unsafe.Add(a, uint64(S+119132)))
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
	dt = k6 + 91520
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
	if guarded && uint64(base.I64_extend_i32_u(cf)<<3+152408) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(cf)<<3+152408)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(cf)<<3+152408+8)) >= 1<<48 {
		panic(oob{})
	}
	lG = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(cf)<<3+152408)))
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
	if guarded && uint64(b8<<3+12018992) >= m.MaxMem || !guarded && uint64(b8<<3+12018992)|(m.MemSize.Load()-uint64(b8<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	aq = *(*int64)(unsafe.Add(a, uint64(b8<<3+12018992)))
	bN = aq + 118976
	if guarded && uint64(aq+118992) >= m.MaxMem || !guarded && uint64(aq+118992)|(m.MemSize.Load()-uint64(aq+118992+8)) >= 1<<48 {
		panic(oob{})
	}
	qc = *(*int64)(unsafe.Add(a, uint64(aq+118992)))
	if !guarded && uint64(aq+119000)|(m.MemSize.Load()-uint64(aq+119000+8)) >= 1<<48 {
		panic(oob{})
	}
	qd = *(*int64)(unsafe.Add(a, uint64(aq+119000)))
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
	tC = *(*int32)(unsafe.Add(a, uint64(aq+118980)))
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
	if !guarded && uint64(aq+119132)|(m.MemSize.Load()-uint64(aq+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	tE = *(*int32)(unsafe.Add(a, uint64(aq+119132)))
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
	if !guarded && uint64(T+119132)|(m.MemSize.Load()-uint64(T+119132+4)) >= 1<<48 {
		panic(oob{})
	}
	tI = *(*int32)(unsafe.Add(a, uint64(T+119132)))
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
func Fn1434(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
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
	aK = Fn3077(m, jl, jl, 3264)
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
	jq = Fn3077(m, jp, jp, 3264)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(d)+48)) = jq
	if jq == 0 {
		goto g
	}
	pG = *(*int64)(unsafe.Add(a, _consts[15]))
	m.StepsLeft = b - 1
	e = Fn3508(m, pG, 3520, 1816)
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
	Fn3084(m, rA)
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
	Fn3084(m, cA)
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
	Fn3084(m, mJ)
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
	Fn3084(m, rJ)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint64(e9))) = e8
	fa = B + 40
	if !guarded && uint64(fa)|(m.MemSize.Load()-uint64(fa+8)) >= 1<<48 {
		panic(oob{})
	}
	rK = *(*int64)(unsafe.Add(a, uint64(fa)))
	m.StepsLeft = b - 1
	Fn3084(m, rK)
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
	Fn427(m, 171040, 3093, ja, ja)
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
	Fn3483(m, ry)
	a = m.M
	b = m.StepsLeft
	rz = *(*int64)(unsafe.Add(a, uint64(X+104)))
	m.StepsLeft = b - 1
	Fn3483(m, rz)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3483(m, X)
	a = m.M
	b = m.StepsLeft
	hx = aA
	aB = G
	gQ = ao
	goto t
w:
	mD = 0
	m.StepsLeft = b - 1
	Fn427(m, 171040, 3142, mD, mD)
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
	ds = my<<3 + 12018992
	if guarded && uint64(ds) >= m.MaxMem || !guarded && uint64(ds)|(m.MemSize.Load()-uint64(ds+8)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int64)(unsafe.Add(a, uint64(ds)))
	if guarded && uint64(cy+g) >= m.MaxMem || !guarded && uint64(cy+g)|(m.MemSize.Load()-uint64(cy+g+8)) >= 1<<48 {
		panic(oob{})
	}
	rr = *(*int64)(unsafe.Add(a, uint64(cy+g)))
	m.StepsLeft = b - 1
	Fn1439(m, rr, rq, gN)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int64)(unsafe.Add(a, uint64(ds)))
	if guarded && uint64(eZ+121872) >= m.MaxMem || !guarded && uint64(eZ+121872)|(m.MemSize.Load()-uint64(eZ+121872+8)) >= 1<<48 {
		panic(oob{})
	}
	mz = *(*int64)(unsafe.Add(a, uint64(eZ+121872)))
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
	hw = cy + 118976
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
	Fn1592(m, 173550, d)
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
	if guarded && uint64(dq<<3+12018992) >= m.MaxMem || !guarded && uint64(dq<<3+12018992)|(m.MemSize.Load()-uint64(dq<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eY = *(*int64)(unsafe.Add(a, uint64(dq<<3+12018992)))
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
	jc = Fn3077(m, jb, jb, 3264)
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
	je = Fn3077(m, jd, jd, 3264)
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
	jg = Fn3077(m, jf, jf, 3264)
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
	ji = Fn3509(m, pA, 3520, 0, 200)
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
	aI = jk<<3 + 12018992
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
	ap = Fn3509(m, pB, 3520, 0, 48)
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
	aJ = Fn3509(m, pC, 3520, 0, 56)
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
	jn = Fn3509(m, pF, 3520, 0, 32)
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
	if guarded && uint64(cT<<3+12018992) >= m.MaxMem || !guarded && uint64(cT<<3+12018992)|(m.MemSize.Load()-uint64(cT<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	dU = *(*int64)(unsafe.Add(a, uint64(cT<<3+12018992)))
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
	d0 = dZ<<3 + 12018992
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
	pQ = Fn2172(m)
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
	Fn427(m, 171040, 1955, 173658, 0)
	a = m.M
	b = m.StepsLeft
	dB = dA
i:
	hL = base.I32_wrap_i64(jL)
	pU = 1737656
	jN = *(*int64)(unsafe.Add(a, _consts[24]))
	if jN != pU {
		goto bW
	}
bX:
	pX = 1737656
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
	Fn427(m, 171040, 1702, jQ, jQ)
	a = m.M
	b = m.StepsLeft
j:
	hO = 0
bY:
	pZ = 1165696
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
	Fn427(m, 171040, 1997, 173698, 0)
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
	p3 = 11874436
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
	Fn1592(m, 173577, jS)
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
	Fn1592(m, 173606, jV)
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
	if guarded && uint64(ab+12018992) >= m.MaxMem || !guarded && uint64(ab+12018992)|(m.MemSize.Load()-uint64(ab+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	qg = *(*int64)(unsafe.Add(a, uint64(ab+12018992)))
	cW = qg + 91648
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
	if guarded && uint64(do<<3+12018992) >= m.MaxMem || !guarded && uint64(do<<3+12018992)|(m.MemSize.Load()-uint64(do<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eX = *(*int64)(unsafe.Add(a, uint64(do<<3+12018992)))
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
	hu = Fn3505(m, base.I64_extend_i32_u(iT)<<2, 3520, 0)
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
	Fn3483(m, hu)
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
	*(*int64)(unsafe.Add(a, uint64(e+136))) = 1045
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
	pI = Fn1097(m, pH*jr, base.I64_extend_i32_u(hD)*jr)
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
	jv = Fn3506(m, pJ<<4, 3520)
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
	Fn3483(m, e)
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
	jA = Fn3506(m, pL<<2, 3520)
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
	Fn3483(m, pN)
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
	if jP != 1737656 {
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
	if guarded && uint64(ab+152408) >= m.MaxMem || !guarded && uint64(ab+152408)|(m.MemSize.Load()-uint64(ab+152408+2)) >= 1<<48 {
		panic(oob{})
	}
	as = int64(*(*uint16)(unsafe.Add(a, uint64(ab+152408))))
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
	if guarded && uint64(base.I64_extend_i32_u(Z)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(Z)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(Z)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(Z)<<3+12018992)))
	if guarded && uint64(d8+91648) >= m.MaxMem || !guarded && uint64(d8+91648)|(m.MemSize.Load()-uint64(d8+91648+4)) >= 1<<48 {
		panic(oob{})
	}
	h0 = *(*int32)(unsafe.Add(a, uint64(d8+91648)))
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
	if guarded && uint64(f<<3+12018992) >= m.MaxMem || !guarded && uint64(f<<3+12018992)|(m.MemSize.Load()-uint64(f<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ec = *(*int64)(unsafe.Add(a, uint64(f<<3+12018992)))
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
	if guarded && uint64(c2<<3+12018992) >= m.MaxMem || !guarded && uint64(c2<<3+12018992)|(m.MemSize.Load()-uint64(c2<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(c2<<3+12018992)))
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
	l = Fn3509(m, qB, 3520, 0, 48)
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
	qE = 11874336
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
	if guarded && uint64(by<<3+12018992) >= m.MaxMem || !guarded && uint64(by<<3+12018992)|(m.MemSize.Load()-uint64(by<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ek = *(*int64)(unsafe.Add(a, uint64(by<<3+12018992)))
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
	Fn427(m, 171040, 1281, kF, kF)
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
	if guarded && uint64(bu<<3+12018992) >= m.MaxMem || !guarded && uint64(bu<<3+12018992)|(m.MemSize.Load()-uint64(bu<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eh = *(*int64)(unsafe.Add(a, uint64(bu<<3+12018992)))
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
	Fn427(m, 171040, 1234, g6, g6)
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
	Fn3483(m, U)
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
	if guarded && uint64(c8<<3+12018992) >= m.MaxMem || !guarded && uint64(c8<<3+12018992)|(m.MemSize.Load()-uint64(c8<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ev = *(*int64)(unsafe.Add(a, uint64(c8<<3+12018992)))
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
	if guarded && uint64(c9<<3+12018992) >= m.MaxMem || !guarded && uint64(c9<<3+12018992)|(m.MemSize.Load()-uint64(c9<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ag = *(*int64)(unsafe.Add(a, uint64(c9<<3+12018992)))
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
	qU = 11874336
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
	Fn427(m, 171040, 1501, lc, lc)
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
	dc = lD<<3 + 12018992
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
	if guarded && uint64(dd<<3+12018992) >= m.MaxMem || !guarded && uint64(dd<<3+12018992)|(m.MemSize.Load()-uint64(dd<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eN = *(*int64)(unsafe.Add(a, uint64(dd<<3+12018992)))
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
	Fn427(m, 171040, 2975, lK, lK)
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
	if guarded && uint64(df<<3+12018992) >= m.MaxMem || !guarded && uint64(df<<3+12018992)|(m.MemSize.Load()-uint64(df<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	eQ = *(*int64)(unsafe.Add(a, uint64(df<<3+12018992)))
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
	Fn427(m, 171040, 2975, lO, lO)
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
	N = D<<3 + 12018992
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
	Fn427(m, 171040, 1884, lS, lS)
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
	Fn427(m, 171040, 1581, lY, lY)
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
	if guarded && uint64(dn<<3+152408) >= m.MaxMem || !guarded && uint64(dn<<3+152408)|(m.MemSize.Load()-uint64(dn<<3+152408+8)) >= 1<<48 {
		panic(oob{})
	}
	rg = *(*int64)(unsafe.Add(a, uint64(dn<<3+152408)))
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
	Fn1181(m, P, base.I32_wrap_i64(D))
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
	if guarded && uint64(base.I64_extend_i32_u(aD)<<3+12018992) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aD)<<3+12018992)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aD)<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	ai = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aD)<<3+12018992)))
	if guarded && uint64(ai+114224) >= m.MaxMem || !guarded && uint64(ai+114224)|(m.MemSize.Load()-uint64(ai+114224+4)) >= 1<<48 {
		panic(oob{})
	}
	iU = *(*int32)(unsafe.Add(a, uint64(ai+114224)))
	if iU == 0 {
		v = cr
		goto f
	}
	if guarded && uint64(ai+114208) >= m.MaxMem || !guarded && uint64(ai+114208)|(m.MemSize.Load()-uint64(ai+114208+8)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(ai+114208)))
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
	Fn3483(m, rp)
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
	hw = cy + 118976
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
	rt = 11874312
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
	*(*int64)(unsafe.Add(a, uint64(aj))) = 171318
	m.StepsLeft = b - 1
	Fn427(m, 171230, 276, 171257, aj)
	a = m.M
	b = m.StepsLeft
	goto k5
aW:
	rv = 11874316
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
	*(*int64)(unsafe.Add(a, uint64(ak))) = 171318
	m.StepsLeft = b - 1
	Fn427(m, 171230, 276, 171257, ak)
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
	if guarded && uint64(dt<<3+12018992) >= m.MaxMem || !guarded && uint64(dt<<3+12018992)|(m.MemSize.Load()-uint64(dt<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	e0 = *(*int64)(unsafe.Add(a, uint64(dt<<3+12018992)))
	if guarded && uint64(e0+cA) >= m.MaxMem || !guarded && uint64(e0+cA)|(m.MemSize.Load()-uint64(e0+cA+8)) >= 1<<48 {
		panic(oob{})
	}
	rC = *(*int64)(unsafe.Add(a, uint64(e0+cA)))
	m.StepsLeft = b - 1
	Fn3483(m, rC)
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
	dv = Q<<3 + 12018992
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
	Fn3483(m, e5)
	a = m.M
	b = m.StepsLeft
	goto ax
lm:
	e5 = 0
	goto s
lo:
	m.StepsLeft = b - 1
	Fn3483(m, Y)
	a = m.M
	b = m.StepsLeft
	goto lp
ay:
	if guarded && uint64(Q<<3+12018992) >= m.MaxMem || !guarded && uint64(Q<<3+12018992)|(m.MemSize.Load()-uint64(Q<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(Q<<3+12018992)))
	if guarded && uint64(e6+dw) >= m.MaxMem || !guarded && uint64(e6+dw)|(m.MemSize.Load()-uint64(e6+dw+8)) >= 1<<48 {
		panic(oob{})
	}
	rG = *(*int64)(unsafe.Add(a, uint64(e6+dw)))
	m.StepsLeft = b - 1
	Fn3483(m, rG)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	if guarded && uint64(Q<<3+12018992) >= m.MaxMem || !guarded && uint64(Q<<3+12018992)|(m.MemSize.Load()-uint64(Q<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	e7 = *(*int64)(unsafe.Add(a, uint64(Q<<3+12018992)))
	if guarded && uint64(e7+dx) >= m.MaxMem || !guarded && uint64(e7+dx)|(m.MemSize.Load()-uint64(e7+dx+8)) >= 1<<48 {
		panic(oob{})
	}
	rH = *(*int64)(unsafe.Add(a, uint64(e7+dx)))
	m.StepsLeft = b - 1
	Fn3483(m, rH)
	a = m.M
	b = m.StepsLeft
	goto aB
}
func Fn7861(m *base.Module, l0 int64, l1 int64, l2 int64) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bH, z, s, dw, dx, bI, dy, d, dz, c, K, dA, aP, bJ, bK, dB int64
	var e, R, a7, D, a8, dC, a9, dD, bL, dE, f, au, dF, u, bM, o int64
	var aQ, av, w, bN, dG, dH, bO, i, ba, S, dI, dJ, dK, dL, bP, bQ int64
	var k, aw, ax, T, L, dM, aR, aS, bR, ay, dN, dO, bS, az, dP, bT int64
	var bU, bb, U, aA, bV, dQ, dR, bW, dS, dT, bc, dU, bX, dV, bY, dW int64
	var bZ, V, b0, dX, b1, W, b2, dY, b3, X, aT, l, aU, Y, dZ, b4 int64
	var bd, aV, aW, N, y, d0, b5, aB, Z, O, P, b6, be, d1, aa, bf int64
	var d2, h, bg, d3, d4, b7, d5, g, aC, ab, ac, ad, ae, b8, d6, aX int64
	var x, bh, d7, E, b9, aD, d8, ca, d9, af, F, cb, ag, ea, A, bi int64
	var t, aE, aY, G, eb, cc, cd, bj, ce, cf, cg, ch, ci, ec, cj, ah int64
	var aF, Q, p, ck, q, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, H int64
	var cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF, cG, cH, cI, cJ, cK int64
	var cL, cM, cN, aG, ed, aH, cO, B, bk, ee, aI, ef, cP, aJ, eg, cQ int64
	var cR, n, C, cS, cT, cU, cV, eh, cW, ai, cX, ei, cY, aj, cZ, ej int64
	var c0, ak, c1, ek, c2, al, c3, el, c4, am, an, em, bl, ao, j, en int64
	var ap, eo, aK, aL, aM, c5, v, aN, ep, c6, c7, c8, c9, eq, aq, da int64
	var er, db, ar int64
	var es, et, bm, aZ, bn, eu, a0, ev, aO, dc, ew, dd, r, ex, ey, ez int32
	var eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ, eK, eL, bo, bp, bq, br int32
	var I, de, df, eM, eN, eO, bs, bt, bu, dg, dh, eP, eQ, eR, di, bv int32
	var eS, bw, eT, eU, dj, dk, eV, eW, eX, eY, bx, by, bz, bA, dl, a1 int32
	var a2, dm, dn, eZ, e0, e1, bB, do, dp, e2, as, a3, J, e3, dq, bC int32
	var a4, at, e4, bD, dr, e5, e6, e7, bE, ds, e8, e9, fa, a5, fb, dt int32
	var bF, du, dv, fc, bG, a6 int32
	_, _, _, _ = eV, eW, eX, eY
	bH = 0
	z = m.G0
	s = z + -64
	m.G0 = s
	if guarded && uint64(l1+8) >= m.MaxMem || !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+2)) >= 1<<48 {
		panic(oob{})
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint64(l1+8))))
	if es != 0 {
		goto v
	}
	c9 = 16
	if guarded && uint64(z+-48) >= m.MaxMem || !guarded && uint64(z+-48)|(m.MemSize.Load()-uint64(z+-48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z+-48))) = 490013
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+12)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s)+8)) = 1323
	*(*int64)(unsafe.Add(a, uint64(s))) = 489989
	eq = m.G0
	aq = eq - c9
	m.G0 = aq
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq)+8)) = s
	m.StepsLeft = b - 1
	Fn1592(m, 489960, s)
	a = m.M
	b = m.StepsLeft
	m.G0 = aq + c9
	m.StepsLeft = b - 1
	Fn424(m, 490030, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	if guarded && uint64(z+-16) >= m.MaxMem || !guarded && uint64(z+-16)|(m.MemSize.Load()-uint64(z+-16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z+-16))) = 490013
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+44)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s)+40)) = 1324
	*(*int64)(unsafe.Add(a, uint64(s)+32)) = 489989
	da = z + -32
	er = m.G0
	db = 16
	ar = er - db
	m.G0 = ar
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar)+8)) = da
	m.StepsLeft = b - 1
	Fn1592(m, 489960, da)
	a = m.M
	b = m.StepsLeft
	m.G0 = ar + db
	m.StepsLeft = b - 1
	Fn424(m, 490030, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+8)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int64)(unsafe.Add(a, uint64(l2)))
	if dw != 0 {
		goto w
	}
	if guarded && uint64(l0+120) >= m.MaxMem || !guarded && uint64(l0+120)|(m.MemSize.Load()-uint64(l0+120+8)) >= 1<<48 {
		panic(oob{})
	}
	dx = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	if dx&2 != 0 {
		a6 = -128
		goto d
	}
	bI = l0 + 200
	dy = m.G0
	d = dy - 400
	m.G0 = d
	if !guarded && m.MemSize.Load() < uint64(_consts[44]) {
		panic(oob{})
	}
	dz = *(*int64)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	c = Fn3508(m, dz, 3520, 336)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto x
	}
y:
	j = -12
e:
	m.G0 = d + 400
	if 18446744073709547521 <= uint64(j) {
		goto z
	}
	if guarded && uint64(j+56) >= m.MaxMem || !guarded && uint64(j+56)|(m.MemSize.Load()-uint64(j+56+8)) >= 1<<48 {
		panic(oob{})
	}
	en = *(*int64)(unsafe.Add(a, uint64(j+56)))
	if en == 0 {
		goto A
	}
B:
	*(*int64)(unsafe.Add(a, uint64(l2))) = j
	a6 = 0
d:
	m.G0 = s - -64
	m.StepsLeft = b
	return a6
f:
	if guarded && uint64(ao+c) >= m.MaxMem || !guarded && uint64(ao+c)|(m.MemSize.Load()-uint64(ao+c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+c))) = bl
	j = c
	goto e
h:
	*(*int64)(unsafe.Add(a, uint64(c+48))) = an
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int64)(unsafe.Add(a, uint64(an)))
	bl = em
	ao = 56
	goto f
C:
	an = D + 24
	goto h
i:
	*(*int64)(unsafe.Add(a, uint64(d+176))) = 523763
	*(*int32)(unsafe.Add(a, uint64(d)+168)) = 713
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = 523589
	c3 = d + 160
	el = m.G0
	c4 = 16
	am = el - c4
	m.G0 = am
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am)+8)) = c3
	m.StepsLeft = b - 1
	Fn1592(m, 523560, c3)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + c4
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if uint32(as) < 16 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint64(d+48))) = 523791
	*(*int32)(unsafe.Add(a, uint64(d)+40)) = 618
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = 523589
	cV = d + 32
	eh = m.G0
	cW = 16
	ai = eh - cW
	m.G0 = ai
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai)+8)) = cV
	m.StepsLeft = b - 1
	Fn1592(m, 523560, cV)
	a = m.M
	b = m.StepsLeft
	m.G0 = ai + cW
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int64)(unsafe.Add(a, uint64(d+304))) = 523814
	*(*int32)(unsafe.Add(a, uint64(d)+296)) = 905
	*(*int64)(unsafe.Add(a, uint64(d)+288)) = 523589
	ci = d + 288
	ec = m.G0
	cj = 16
	ah = ec - cj
	m.G0 = ah
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = ci
	m.StepsLeft = b - 1
	Fn1592(m, 523560, ci)
	a = m.M
	b = m.StepsLeft
	m.G0 = ah + cj
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if guarded && uint64(c+256) >= m.MaxMem || !guarded && uint64(c+256)|(m.MemSize.Load()-uint64(c+256+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+256))) = 1
	K = 0
	if guarded && uint64(c+40) >= m.MaxMem || !guarded && uint64(c+40)|(m.MemSize.Load()-uint64(c+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+40))) = K
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+24))) = 489920
	if guarded && uint64(c+16) >= m.MaxMem || !guarded && uint64(c+16)|(m.MemSize.Load()-uint64(c+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+16))) = bI
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+400)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+392)) = K
	*(*int64)(unsafe.Add(a, uint64(d)+384)) = K
	*(*int64)(unsafe.Add(a, uint64(d)+376)) = K
	*(*int64)(unsafe.Add(a, uint64(d)+368)) = K
	*(*int64)(unsafe.Add(a, uint64(d)+360)) = K
	*(*int64)(unsafe.Add(a, uint64(d)+352)) = K
	m.StepsLeft = b - 1
	et = Fn8831(m, bI, l1, d+352)
	a = m.M
	b = m.StepsLeft
	switch et - 1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
	dA = *(*int64)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	aP = Fn3508(m, dA, 3520, 152)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		*(*int64)(unsafe.Add(a, uint64(c+248))) = aP
		bJ = 16
		*(*int64)(unsafe.Add(a, uint64(c+48))) = aP + bJ
		bK = aP | 1
		if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c - -64))) = bK
		if !guarded && uint64(c+272)|(m.MemSize.Load()-uint64(c+272+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c+272))) = bK
		dB = *(*int64)(unsafe.Add(a, uint64(c+bJ)))
		*(*int64)(unsafe.Add(a, uint64(c+264))) = dB
		j = c
		goto e
	}
b:
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	cf = *(*int64)(unsafe.Add(a, uint64(c - -64)))
	if cf != 0 {
		goto H
	}
I:
	cg = *(*int64)(unsafe.Add(a, uint64(c+72)))
	if cg != 0 {
		goto J
	}
K:
	ch = *(*int64)(unsafe.Add(a, uint64(c+80)))
	if ch != 0 {
		goto L
	}
M:
	m.StepsLeft = b - 1
	Fn3483(m, c)
	a = m.M
	b = m.StepsLeft
	goto y
G:
	bf = *(*int64)(unsafe.Add(a, uint64(d)+392))
	eU = *(*int32)(unsafe.Add(a, uint64(d)+380))
	d2 = *(*int64)(unsafe.Add(a, uint64(d)+384))
	dj = *(*int32)(unsafe.Add(a, uint64(d)+376))
	h = *(*int64)(unsafe.Add(a, uint64(d)+368))
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	bg = *(*int64)(unsafe.Add(a, uint64(h)))
	if bg == 0 {
		goto N
	}
	if bg&2 != 0 {
		goto E
	}
	if !guarded && uint64(h+8)|(m.MemSize.Load()-uint64(h+8+4)) >= 1<<48 {
		panic(oob{})
	}
	d4 = int64(*(*int32)(unsafe.Add(a, uint64(h+8))))
	b7 = bg&-4 + d4<<3 + 16
O:
	*(*int64)(unsafe.Add(a, uint64(c+88))) = h | 3
	if !guarded && uint64(c+264)|(m.MemSize.Load()-uint64(c+264+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+264))) = b7
	d5 = *(*int64)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	g = Fn3508(m, d5, 3520, 152)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint64(c+248))) = g
	aC = g | 1
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c - -64))) = aC
	dk = base.I32_wrap_i64(bf)
	if dk != 0 {
		goto P
	}
	ab = int64(uint64(bf) >> 32)
Q:
	eV = base.B2i32(ab&65535 == 0)
	if ab&65535 == 0 {
		goto R
	}
	ac = ab
S:
	eW = base.B2i32(ac&255 == 0)
	if ac&255 == 0 {
		goto T
	}
	ad = ac
U:
	eX = base.B2i32(ad&15 == 0)
	if ad&15 == 0 {
		goto V
	}
	ae = ad
W:
	eY = base.B2i32(ae&3 == 0)
	if ae&3 == 0 {
		goto X
	}
	b8 = ae
Y:
	if dk != 0 {
		goto Z
	}
	bx = 32
aa:
	if ab&65535 == 0 {
		goto ab
	}
	by = bx
ac:
	if ac&255 == 0 {
		goto ad
	}
	bz = by
ae:
	if ad&15 == 0 {
		goto af
	}
	bA = bz
ag:
	if ae&3 == 0 {
		goto ah
	}
	dl = bA
ai:
	a1 = ((base.I32_wrap_i64(b8)^-1)&1 + dl) & 60
	a2 = a1 | eU&-64
	d6 = *(*int64)(unsafe.Add(a, uint64(h)))
	if d6 == 0 {
		goto aj
	}
	dm = dj + 4
ak:
	if dm < a2 {
		goto al
	}
	if !guarded && uint64(c+272)|(m.MemSize.Load()-uint64(c+272+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+272))) = aC
	d9 = *(*int64)(unsafe.Add(a, uint64(h)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = d9
	af = 8
	if !guarded && uint64(h+af)|(m.MemSize.Load()-uint64(h+af+4)) >= 1<<48 {
		panic(oob{})
	}
	e1 = *(*int32)(unsafe.Add(a, uint64(h+af)))
	if !guarded && uint64(g+af)|(m.MemSize.Load()-uint64(g+af+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g+af))) = uint8(e1)
k:
	F = 144
	if !guarded && uint64(h+16)|(m.MemSize.Load()-uint64(h+16+8)) >= 1<<48 {
		panic(oob{})
	}
	cb = *(*int64)(unsafe.Add(a, uint64(h+16)))
	ag = cb & -4
	if guarded && uint64(ag+F) >= m.MaxMem || !guarded && uint64(ag+F)|(m.MemSize.Load()-uint64(ag+F+8)) >= 1<<48 {
		panic(oob{})
	}
	ea = *(*int64)(unsafe.Add(a, uint64(ag+F)))
	if guarded && uint64(g+F) >= m.MaxMem || !guarded && uint64(g+F)|(m.MemSize.Load()-uint64(g+F+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+F))) = ea
	A = int64(uint64(d2) >> (uint(base.I64_extend_i32_u(a1)) % 64))
	bB = base.I32_wrap_i64(A) & 15
	do = *(*int32)(unsafe.Add(a, uint64(h+12)))
	if a2+4 < do {
		goto am
	}
	if !guarded && uint64(c+304)|(m.MemSize.Load()-uint64(c+304+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c+304))) = uint8(bB)
	*(*int64)(unsafe.Add(a, uint64(c+296))) = ag + 8
	if guarded && uint64(g+A&15<<3+16) >= m.MaxMem || !guarded && uint64(g+A&15<<3+16)|(m.MemSize.Load()-uint64(g+A&15<<3+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+A&15<<3+16))) = cb
	bj = aC
l:
	if !guarded && uint64(c+288)|(m.MemSize.Load()-uint64(c+288+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+288))) = bj
	*(*int64)(unsafe.Add(a, uint64(c+280))) = ag
	if bB != 0 {
		goto an
	}
	ce = 24
ao:
	*(*int64)(unsafe.Add(a, uint64(c+48))) = g + ce
	j = c
	goto e
F:
	e = *(*int64)(unsafe.Add(a, uint64(d)+352))
	R = e + 16
	bm = *(*int32)(unsafe.Add(a, uint64(d)+360))
	if guarded {
		if uint64(e)+16 >= m.MaxMem {
			panic(oob{})
		}
	}
	a7 = bH
	aZ = 1
	bn = -1
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = a7 + e
	if !guarded && uint64(D+16)|(m.MemSize.Load()-uint64(D+16+8)) >= 1<<48 {
		panic(oob{})
	}
	a8 = *(*int64)(unsafe.Add(a, uint64(D+16)))
	if a8 == 0 {
		goto aq
	}
	if base.I32_wrap_i64(a8)&1 != 0 {
		goto ar
	}
	dC = *(*int64)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	eu = m.T0[dC].(func(*base.Module, int64, int64) int32)(m, a8, l1)
	a = m.M
	b = m.StepsLeft
	if eu == 0 {
		a0 = bn
		goto g
	}
	an = D + 16
	goto h
as:
	if 0 <= aO {
		goto at
	}
	dE = *(*int64)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	f = Fn3508(m, dE, 3520, 152)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto b
	}
	au = f | 1
	if guarded && uint64(c - -64) >= m.MaxMem || !guarded && uint64(c - -64)|(m.MemSize.Load()-uint64(c - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c - -64))) = au
	dF = *(*int64)(unsafe.Add(a, _consts[46]))
	m.StepsLeft = b - 1
	u = Fn3508(m, dF, 3520, 152)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto b
	}
	bM = u | 1
	*(*int64)(unsafe.Add(a, uint64(c+72))) = bM
	o = c + 312
	aQ = 0
	dc = 0
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if guarded {
		if uint64(e+16+aQ<<3) >= m.MaxMem {
			panic(oob{})
		}
	}
	av = e + 16 + aQ<<3
	w = aQ
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	bN = *(*int64)(unsafe.Add(a, uint64(av)))
	if base.I32_wrap_i64(bN)&1 != 0 {
		goto aw
	}
	dG = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	dH = m.T0[dG].(func(*base.Module, int64, int32) int64)(m, bN, bm)
	a = m.M
	b = m.StepsLeft
	ew = base.I32_wrap_i64(int64(uint64(dH)>>(uint(base.I64_extend_i32_u(bm&63))%64))) & 15
	if guarded && uint64(w+o) >= m.MaxMem || !guarded && uint64(w+o)|(m.MemSize.Load()-uint64(w+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+o))) = uint8(ew)
	bO = w + 1
	if bO != 16 {
		av = av + 8
		w = bO
		goto av
	}
	i = c + 328
	dd = *(*int32)(unsafe.Add(a, uint64(d)+364))
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(dd)
	if dc&1 != 0 {
		l = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint64(c+312))))
	ex = int32(*(*uint8)(unsafe.Add(a, uint64(c+313))))
	if r != ex {
		l = i
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint64(c+314))))
	if ey != r {
		l = i
		goto a
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint64(c+315))))
	if ez != r {
		l = i
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint64(c+316))))
	if eA != r {
		l = i
		goto a
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint64(c+317))))
	if eB != r {
		l = i
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint64(c+318))))
	if eC != r {
		l = i
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint64(c+319))))
	if eD != r {
		l = i
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint64(c+320))))
	if eE != r {
		l = i
		goto a
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint64(c+321))))
	if eF != r {
		l = i
		goto a
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint64(c+322))))
	if eG != r {
		l = i
		goto a
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint64(c+323))))
	if eH != r {
		l = i
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint64(c+324))))
	if eI != r {
		l = i
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint64(c+325))))
	if eJ != r {
		l = i
		goto a
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint64(c+326))))
	if eK != r {
		l = i
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint64(c+327))))
	if eL != r {
		l = i
		goto a
	}
	if r != dd&255 {
		l = i
		goto a
	}
	if guarded {
		if uint64(e)+16 >= m.MaxMem {
			panic(oob{})
		}
	}
	ba = 0
	bo = 2147483647
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = ba + e
	if !guarded && uint64(S+16)|(m.MemSize.Load()-uint64(S+16+8)) >= 1<<48 {
		panic(oob{})
	}
	dI = *(*int64)(unsafe.Add(a, uint64(S+16)))
	dJ = *(*int64)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	bp = m.T0[dJ].(func(*base.Module, int64, int64) int32)(m, dI&-2, l1)
	a = m.M
	b = m.StepsLeft
	if bp < bo {
		goto ay
	}
	bq = bo
az:
	if !guarded && uint64(S+24)|(m.MemSize.Load()-uint64(S+24+8)) >= 1<<48 {
		panic(oob{})
	}
	dK = *(*int64)(unsafe.Add(a, uint64(S+24)))
	dL = *(*int64)(unsafe.Add(a, _consts[49]))
	m.StepsLeft = b - 1
	br = m.T0[dL].(func(*base.Module, int64, int64) int32)(m, dK&-2, l1)
	a = m.M
	b = m.StepsLeft
	if br < bq {
		goto aA
	}
	I = bq
aB:
	bP = ba + 16
	if bP != 128 {
		ba = bP
		bo = I
		goto ax
	}
	if I != 2147483647 {
		goto aC
	}
	*(*int64)(unsafe.Add(a, uint64(d+208))) = 523763
	*(*int32)(unsafe.Add(a, uint64(d)+200)) = 717
	*(*int64)(unsafe.Add(a, uint64(d)+192)) = 523589
	bY = d + 192
	dW = m.G0
	bZ = 16
	V = dW - bZ
	m.G0 = V
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(V)+8)) = bY
	m.StepsLeft = b - 1
	Fn1592(m, 523560, bY)
	a = m.M
	b = m.StepsLeft
	m.G0 = V + bZ
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if !guarded && uint64(D+24)|(m.MemSize.Load()-uint64(D+24+8)) >= 1<<48 {
		panic(oob{})
	}
	a9 = *(*int64)(unsafe.Add(a, uint64(D+24)))
	if a9 == 0 {
		aO = aZ
		goto m
	}
	if base.I32_wrap_i64(a9)&1 != 0 {
		goto aD
	}
	dD = *(*int64)(unsafe.Add(a, _consts[47]))
	m.StepsLeft = b - 1
	ev = m.T0[dD].(func(*base.Module, int64, int64) int32)(m, a9, l1)
	a = m.M
	b = m.StepsLeft
	if ev != 0 {
		goto C
	}
	aO = a0
m:
	bL = a7 + 16
	if bL != 128 {
		a7 = bL
		aZ = aZ + 2
		bn = aO
		goto ap
	}
	goto as
aq:
	a0 = aZ - 1
	goto g
ar:
	a0 = bn
	goto g
aD:
	aO = a0
	goto m
at:
	*(*int64)(unsafe.Add(a, uint64(c+48))) = R + base.I64_extend_i32_u(aO)<<3
	bl = e
	ao = 248
	goto f
c:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u))) = au
	if !guarded && uint64(c+272)|(m.MemSize.Load()-uint64(c+272+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+272))) = aW
	*(*int64)(unsafe.Add(a, uint64(c+264))) = aV
	y = 144
	if guarded && uint64(e+y) >= m.MaxMem || !guarded && uint64(e+y)|(m.MemSize.Load()-uint64(e+y+8)) >= 1<<48 {
		panic(oob{})
	}
	d0 = *(*int64)(unsafe.Add(a, uint64(e+y)))
	b5 = 0
	if !guarded && uint64(u+y)|(m.MemSize.Load()-uint64(u+y+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u+y))) = b5
	if guarded && uint64(f+y) >= m.MaxMem || !guarded && uint64(f+y)|(m.MemSize.Load()-uint64(f+y+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f+y))) = d0
	if guarded {
		if uint64(c)+312 >= m.MaxMem {
			panic(oob{})
		}
	}
	aB = b5
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = aB + o
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+1)) >= 1<<48 {
		panic(oob{})
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint64(Z))))
	if bv == 255 {
		goto n
	}
	O = aB
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == 16 {
		goto n
	}
	if guarded && uint64(O+(c+313)) >= m.MaxMem || !guarded && uint64(O+(c+313))|(m.MemSize.Load()-uint64(O+(c+313)+1)) >= 1<<48 {
		panic(oob{})
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint64(O+(c+313)))))
	if eS != bv {
		O = O + 1
		goto aF
	}
	as = bv
	goto j
a:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	aU = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = aU
	Y = 8
	if !guarded && uint64(e+Y)|(m.MemSize.Load()-uint64(e+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint64(e+Y))))
	if !guarded && uint64(f+Y)|(m.MemSize.Load()-uint64(f+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f+Y))) = uint8(di)
	if aU == 0 {
		goto aG
	}
	b4 = aU&-4 + 16
	if aU&2 != 0 {
		bd = b4
		goto o
	}
	bd = b4 + base.I64_extend_i32_u(di)&255<<3
o:
	aV = bd
	aW = au
	N = l
	goto c
aH:
	aT = c + 328
	eR = *(*int32)(unsafe.Add(a, uint64(d)+364))
	if !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aT))) = uint8(eR)
	l = aT
	goto a
aw:
	eQ = 255
	if guarded && uint64(w+o) >= m.MaxMem || !guarded && uint64(w+o)|(m.MemSize.Load()-uint64(w+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w+o))) = uint8(eQ)
	if w != 15 {
		aQ = w + 1
		dc = 1
		goto au
	}
	goto aH
ay:
	if bp < 0 {
		goto i
	}
	bq = bp
	goto az
aA:
	if br < 0 {
		goto i
	}
	I = br
	goto aB
aI:
	*(*int64)(unsafe.Add(a, uint64(d+272))) = 523763
	*(*int32)(unsafe.Add(a, uint64(d)+264)) = 750
	*(*int64)(unsafe.Add(a, uint64(d)+256)) = 523589
	b2 = d + 256
	dY = m.G0
	b3 = 16
	X = dY - b3
	m.G0 = X
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+8)) = b2
	m.StepsLeft = b - 1
	Fn1592(m, 523560, b2)
	a = m.M
	b = m.StepsLeft
	m.G0 = X + b3
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	*(*int64)(unsafe.Add(a, uint64(d+240))) = 523763
	*(*int32)(unsafe.Add(a, uint64(d)+232)) = 718
	*(*int64)(unsafe.Add(a, uint64(d)+224)) = 523589
	b0 = d + 224
	dX = m.G0
	b1 = 16
	W = dX - b1
	m.G0 = W
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(W)+8)) = b0
	m.StepsLeft = b - 1
	Fn1592(m, 523560, b0)
	a = m.M
	b = m.StepsLeft
	m.G0 = W + b1
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	if I < bm+4 {
		goto aJ
	}
	de = 1
	df = I - de | 63 + de
	bQ = base.I64_extend_i32_s(df)
	m.StepsLeft = b - 1
	k = Fn3506(m, int64(uint64(bQ)>>3)+24, 3520)
	a = m.M
	b = m.StepsLeft
	if k == 0 {
		goto b
	}
	aw = k | 3
	*(*int64)(unsafe.Add(a, uint64(c+80))) = aw
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	ax = *(*int64)(unsafe.Add(a, uint64(e)))
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k))) = ax
	T = 8
	if !guarded && uint64(e+T)|(m.MemSize.Load()-uint64(e+T+1)) >= 1<<48 {
		panic(oob{})
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint64(e+T))))
	if !guarded && uint64(k+T)|(m.MemSize.Load()-uint64(k+T+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(k+T))) = eM
	if ax == 0 {
		goto p
	}
	if ax&2 == 0 {
		goto p
	}
	L = ax & -4
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	dM = *(*int64)(unsafe.Add(a, uint64(L)))
	*(*int64)(unsafe.Add(a, uint64(k))) = dM
	aR = 8
	if !guarded && uint64(L+aR)|(m.MemSize.Load()-uint64(L+aR+4)) >= 1<<48 {
		panic(oob{})
	}
	eN = *(*int32)(unsafe.Add(a, uint64(L+aR)))
	*(*int64)(unsafe.Add(a, uint64(c+96))) = ax
	*(*int32)(unsafe.Add(a, uint64(k+aR))) = eN
p:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = aw
	eO = 0
	if !guarded && uint64(f+8)|(m.MemSize.Load()-uint64(f+8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f+8))) = uint8(eO)
	aS = k + 16
	if !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS))) = au
	bs = I & 2147483644
	*(*int32)(unsafe.Add(a, uint64(k+12))) = bs
	if uint32(I) < 4 {
		goto aI
	}
	bR = int64(uint64(bQ) >> 6)
	if df != 0 {
		goto aK
	}
aL:
	dg = I & 60
	if dg != 0 {
		goto aM
	}
	bb = bH
aN:
	if guarded {
		if uint64(R) >= m.MaxMem {
			panic(oob{})
		}
	}
	U = 0
	aA = R
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(aA)))
	if base.I32_wrap_i64(bV)&1 != 0 {
		goto aP
	}
	dQ = *(*int64)(unsafe.Add(a, _consts[48]))
	m.StepsLeft = b - 1
	dR = m.T0[dQ].(func(*base.Module, int64, int32) int64)(m, bV, bs)
	a = m.M
	b = m.StepsLeft
	dh = base.I32_wrap_i64(int64(uint64(dR)>>(uint(bb)%64))) & 15
aQ:
	if guarded && uint64(U+o) >= m.MaxMem || !guarded && uint64(U+o)|(m.MemSize.Load()-uint64(U+o+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(U+o))) = uint8(dh)
	bW = U + 1
	if bW != 16 {
		U = bW
		aA = aA + 8
		goto aO
	}
	dS = *(*int64)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	dT = m.T0[dS].(func(*base.Module, int64, int32) int64)(m, l1, bs)
	a = m.M
	b = m.StepsLeft
	eP = base.I32_wrap_i64(int64(uint64(dT)>>(uint(bb)%64))) & 15
	*(*uint8)(unsafe.Add(a, uint64(c+328))) = uint8(eP)
	bc = *(*int64)(unsafe.Add(a, uint64(k)))
	if bc == 0 {
		goto aR
	}
	bX = bc&-4 + 16
	if bc&2 != 0 {
		aV = bX
		aW = aw
		N = i
		goto c
	}
	dV = int64(*(*int32)(unsafe.Add(a, uint64(k+8))))
	aV = bX + dV<<3
	aW = aw
	N = i
	goto c
aK:
	ay = 0
	bt = 0
	bu = 1
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int64)(unsafe.Add(a, _consts[50]))
	m.StepsLeft = b - 1
	dO = m.T0[dN].(func(*base.Module, int64, int32) int64)(m, l1, bt)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(k+24+ay<<3) >= m.MaxMem || !guarded && uint64(k+24+ay<<3)|(m.MemSize.Load()-uint64(k+24+ay<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k+24+ay<<3))) = dO
	bS = base.I64_extend_i32_s(bu)
	if uint64(bS) < uint64(bR) {
		ay = bS
		bt = bt - -64
		bu = bu + 1
		goto aS
	}
	goto aL
aM:
	az = aS + bR<<3
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	dP = *(*int64)(unsafe.Add(a, uint64(az)))
	bT = -1
	bU = base.I64_extend_i32_u(dg)
	*(*int64)(unsafe.Add(a, uint64(az))) = dP & (bT<<(uint(bU)%64) ^ bT)
	bb = bU
	goto aN
aP:
	dh = 255
	goto aQ
aR:
	dU = *(*int64)(unsafe.Add(a, uint64(c+16)))
	aV = dU
	aW = aw
	N = i
	goto c
aG:
	dZ = *(*int64)(unsafe.Add(a, uint64(c+16)))
	bd = dZ
	goto o
aT:
	be = 16
	*(*int64)(unsafe.Add(a, uint64(d+be))) = 523791
	*(*int32)(unsafe.Add(a, uint64(d)+8)) = 616
	*(*int64)(unsafe.Add(a, uint64(d))) = 523589
	d1 = m.G0
	aa = d1 - be
	m.G0 = aa
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+8)) = d
	m.StepsLeft = b - 1
	Fn1592(m, 523560, d)
	a = m.M
	b = m.StepsLeft
	m.G0 = aa + be
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if !guarded && uint64(Z+1)|(m.MemSize.Load()-uint64(Z+1+1)) >= 1<<48 {
		panic(oob{})
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint64(Z+1))))
	if bw == 255 {
		goto q
	}
	P = aB
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == 15 {
		goto q
	}
	if guarded && uint64(P+(c+314)) >= m.MaxMem || !guarded && uint64(P+(c+314))|(m.MemSize.Load()-uint64(P+(c+314)+1)) >= 1<<48 {
		panic(oob{})
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint64(P+(c+314)))))
	if bw != eT {
		P = P + 1
		goto aU
	}
	as = bw
	goto j
q:
	b6 = aB + 2
	if b6 != 16 {
		aB = b6
		goto aE
	}
	goto aT
N:
	d3 = *(*int64)(unsafe.Add(a, uint64(c+16)))
	b7 = d3
	goto O
P:
	ab = bf
	goto Q
R:
	ac = int64(uint64(ab) >> 16)
	goto S
T:
	ad = int64(uint64(ac) >> 8)
	goto U
V:
	ae = int64(uint64(ad) >> 4)
	goto W
X:
	b8 = int64(uint64(ae) >> 2)
	goto Y
Z:
	bx = 0
	goto aa
ab:
	by = bx | 16
	goto ac
ad:
	bz = by | 8
	goto ae
af:
	bA = bz | 4
	goto ag
ah:
	dl = bA + 2
	goto ai
aj:
	dm = dj
	goto ak
al:
	dn = 1
	aX = int64(uint64(base.I64_extend_i32_s(a2-dn|63+dn)) >> 3)
	m.StepsLeft = b - 1
	x = Fn3506(m, aX+24, 3520)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto b
	}
	bh = x | 3
	if !guarded && uint64(c+272)|(m.MemSize.Load()-uint64(c+272+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+272))) = bh
	*(*int64)(unsafe.Add(a, uint64(c+72))) = bh
	d7 = *(*int64)(unsafe.Add(a, uint64(h)))
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x))) = d7
	E = 8
	if !guarded && uint64(h+E)|(m.MemSize.Load()-uint64(h+E+4)) >= 1<<48 {
		panic(oob{})
	}
	eZ = *(*int32)(unsafe.Add(a, uint64(h+E)))
	if !guarded && uint64(x+16)|(m.MemSize.Load()-uint64(x+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+16))) = aC
	*(*int32)(unsafe.Add(a, uint64(x+E))) = eZ
	*(*int32)(unsafe.Add(a, uint64(x+12))) = a2
	e0 = 0
	if guarded && uint64(g+E) >= m.MaxMem || !guarded && uint64(g+E)|(m.MemSize.Load()-uint64(g+E+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g+E))) = uint8(e0)
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = bh
	b9 = x + 24
	if aX != 0 {
		goto aV
	}
aW:
	if a1 == 0 {
		goto k
	}
	aD = aX + b9 - 8
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	d8 = *(*int64)(unsafe.Add(a, uint64(aD)))
	ca = -1
	*(*int64)(unsafe.Add(a, uint64(aD))) = d8 & (ca<<(uint(base.I64_extend_i32_u(a1))%64) ^ ca)
	goto k
aV:
	base.MemoryCopy64(m, b9, h+24, aX)
	goto aW
am:
	dp = 1
	bi = int64(uint64(base.I64_extend_i32_s(do-dp|63+dp)) >> 3)
	m.StepsLeft = b - 1
	t = Fn3506(m, bi+24, 3520)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto b
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = aC
	if !guarded && uint64(t+8)|(m.MemSize.Load()-uint64(t+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(t+8))) = bB
	aE = 3
	aY = t | aE
	*(*int64)(unsafe.Add(a, uint64(c+80))) = aY
	G = 16
	eb = *(*int64)(unsafe.Add(a, uint64(h+G)))
	if !guarded && uint64(t+G)|(m.MemSize.Load()-uint64(t+G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t+G))) = eb
	cc = 12
	e2 = *(*int32)(unsafe.Add(a, uint64(h+cc)))
	if guarded && uint64(g+A&15<<(uint(aE)%64)+G) >= m.MaxMem || !guarded && uint64(g+A&15<<(uint(aE)%64)+G)|(m.MemSize.Load()-uint64(g+A&15<<(uint(aE)%64)+G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+A&15<<(uint(aE)%64)+G))) = aY
	*(*int32)(unsafe.Add(a, uint64(t+cc))) = e2
	if bi == 0 {
		bj = aY
		goto l
	}
	cd = 24
	base.MemoryCopy64(m, t+cd, h+cd, bi)
	bj = aY
	goto l
an:
	ce = 16
	goto ao
H:
	m.StepsLeft = b - 1
	Fn3483(m, cf&-4)
	a = m.M
	b = m.StepsLeft
	goto I
J:
	m.StepsLeft = b - 1
	Fn3483(m, cg&-4)
	a = m.M
	b = m.StepsLeft
	goto K
L:
	m.StepsLeft = b - 1
	Fn3483(m, ch&-4)
	a = m.M
	b = m.StepsLeft
	goto M
r:
	*(*int64)(unsafe.Add(a, uint64(d+112))) = 523791
	*(*int32)(unsafe.Add(a, uint64(d)+104)) = 667
	*(*int64)(unsafe.Add(a, uint64(d)+96)) = 523589
	c1 = d + 96
	ek = m.G0
	c2 = 16
	al = ek - c2
	m.G0 = al
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al)+8)) = c1
	m.StepsLeft = b - 1
	Fn1592(m, 523560, c1)
	a = m.M
	b = m.StepsLeft
	m.G0 = al + c2
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int64)(unsafe.Add(a, uint64(d+80))) = 523791
	*(*int32)(unsafe.Add(a, uint64(d)+72)) = 661
	*(*int64)(unsafe.Add(a, uint64(d)+64)) = 523589
	cZ = d - -64
	ej = m.G0
	c0 = 16
	ak = ej - c0
	m.G0 = ak
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak)+8)) = cZ
	m.StepsLeft = b - 1
	Fn1592(m, 523560, cZ)
	a = m.M
	b = m.StepsLeft
	m.G0 = ak + c0
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int64)(unsafe.Add(a, uint64(d+144))) = 523791
	*(*int32)(unsafe.Add(a, uint64(d)+136)) = 628
	*(*int64)(unsafe.Add(a, uint64(d)+128)) = 523589
	cX = d + 128
	ei = m.G0
	cY = 16
	aj = ei - cY
	m.G0 = aj
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj)+8)) = cX
	m.StepsLeft = b - 1
	Fn1592(m, 523560, cX)
	a = m.M
	b = m.StepsLeft
	m.G0 = aj + cY
	m.StepsLeft = b - 1
	Fn424(m, 523626, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*uint8)(unsafe.Add(a, uint64(u+8))) = uint8(as)
	aF = 16
	Q = f + aF
	p = 0
	if guarded && uint64(e+aF) >= m.MaxMem || !guarded && uint64(e+aF)|(m.MemSize.Load()-uint64(e+aF+8)) >= 1<<48 {
		panic(oob{})
	}
	ck = *(*int64)(unsafe.Add(a, uint64(e+aF)))
	q = 1
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q))) = (p - ck&q) & ck
	cl = 24
	cm = *(*int64)(unsafe.Add(a, uint64(e+cl)))
	*(*int64)(unsafe.Add(a, uint64(f+cl))) = (p - cm&q) & cm
	cn = 32
	co = *(*int64)(unsafe.Add(a, uint64(e+cn)))
	*(*int64)(unsafe.Add(a, uint64(f+cn))) = (p - co&q) & co
	cp = 40
	cq = *(*int64)(unsafe.Add(a, uint64(e+cp)))
	*(*int64)(unsafe.Add(a, uint64(f+cp))) = (p - cq&q) & cq
	cr = 48
	cs = *(*int64)(unsafe.Add(a, uint64(e+cr)))
	*(*int64)(unsafe.Add(a, uint64(f+cr))) = (p - cs&q) & cs
	ct = 56
	cu = *(*int64)(unsafe.Add(a, uint64(e+ct)))
	*(*int64)(unsafe.Add(a, uint64(f+ct))) = (p - cu&q) & cu
	H = -64
	if guarded && uint64(e-H) >= m.MaxMem || !guarded && uint64(e-H)|(m.MemSize.Load()-uint64(e-H+8)) >= 1<<48 {
		panic(oob{})
	}
	cv = *(*int64)(unsafe.Add(a, uint64(e-H)))
	if guarded && uint64(f-H) >= m.MaxMem || !guarded && uint64(f-H)|(m.MemSize.Load()-uint64(f-H+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f-H))) = (p - cv&q) & cv
	cw = 72
	cx = *(*int64)(unsafe.Add(a, uint64(e+cw)))
	*(*int64)(unsafe.Add(a, uint64(f+cw))) = (p - cx&q) & cx
	cy = 80
	cz = *(*int64)(unsafe.Add(a, uint64(e+cy)))
	*(*int64)(unsafe.Add(a, uint64(f+cy))) = (p - cz&q) & cz
	cA = 88
	cB = *(*int64)(unsafe.Add(a, uint64(e+cA)))
	*(*int64)(unsafe.Add(a, uint64(f+cA))) = (p - cB&q) & cB
	cC = 96
	cD = *(*int64)(unsafe.Add(a, uint64(e+cC)))
	*(*int64)(unsafe.Add(a, uint64(f+cC))) = (p - cD&q) & cD
	cE = 104
	cF = *(*int64)(unsafe.Add(a, uint64(e+cE)))
	*(*int64)(unsafe.Add(a, uint64(f+cE))) = (p - cF&q) & cF
	cG = 112
	cH = *(*int64)(unsafe.Add(a, uint64(e+cG)))
	*(*int64)(unsafe.Add(a, uint64(f+cG))) = (p - cH&q) & cH
	cI = 120
	cJ = *(*int64)(unsafe.Add(a, uint64(e+cI)))
	*(*int64)(unsafe.Add(a, uint64(f+cI))) = (p - cJ&q) & cJ
	cK = 128
	cL = *(*int64)(unsafe.Add(a, uint64(e+cK)))
	*(*int64)(unsafe.Add(a, uint64(f+cK))) = (p - cL&q) & cL
	cM = 136
	cN = *(*int64)(unsafe.Add(a, uint64(e+cM)))
	*(*int64)(unsafe.Add(a, uint64(f+cM))) = (p - cN&q) & cN
	aG = Q + base.I64_extend_i32_u(as)<<3
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+8)) >= 1<<48 {
		panic(oob{})
	}
	ed = *(*int64)(unsafe.Add(a, uint64(aG)))
	if ed != p {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint64(aG))) = bM
	aH = u + 16
	cO = u + 144
	if guarded {
		if uint64(e)+16 >= m.MaxMem {
			panic(oob{})
		}
	}
	B = 0
	a3 = -1
	J = 0
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(R+B<<3)|(m.MemSize.Load()-uint64(R+B<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	bk = *(*int64)(unsafe.Add(a, uint64(R+B<<3)))
	if base.I32_wrap_i64(bk)&1 != 0 {
		a4 = a3
		at = J
		goto s
	}
	if guarded && uint64(B+o) >= m.MaxMem || !guarded && uint64(B+o)|(m.MemSize.Load()-uint64(B+o+1)) >= 1<<48 {
		panic(oob{})
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint64(B+o))))
	if e3 == as {
		goto a0
	}
	dq = a3
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = dq + 1
	aI = Q + base.I64_extend_i32_s(bC)<<3
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	ef = *(*int64)(unsafe.Add(a, uint64(aI)))
	if ef != 0 {
		dq = bC
		goto a1
	}
	*(*int64)(unsafe.Add(a, uint64(aI))) = bk
	a4 = bC
	at = J
s:
	cP = B + 1
	if cP != 16 {
		B = cP
		a3 = a4
		J = at
		goto aZ
	}
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+1)) >= 1<<48 {
		panic(oob{})
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint64(N))))
	if e4 != as {
		goto a2
	}
	cQ = aH + base.I64_extend_i32_s(at)<<3
	cR = u
	dr = at + 1
a3:
	*(*int64)(unsafe.Add(a, uint64(c+248))) = cR
	*(*int64)(unsafe.Add(a, uint64(c+48))) = cQ
	if dr <= 1 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint64(c+240))) = au
	if guarded {
		if uint64(c+313)+uint64(_consts[51]) >= m.MaxMem {
			panic(oob{})
		}
	}
	n = -128
	C = c + 313
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(C-1)|(m.MemSize.Load()-uint64(C-1+1)) >= 1<<48 {
		panic(oob{})
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint64(C-1))))
	if e5 == 255 {
		goto a5
	}
a6:
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+1)) >= 1<<48 {
		panic(oob{})
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint64(C))))
	if e6 == 255 {
		goto a7
	}
a8:
	cU = n + 16
	if cU != 0 {
		n = cU
		C = C + 2
		goto a4
	}
	bl = e | 1
	ao = 88
	goto f
a0:
	if guarded && uint64(aH+base.I64_extend_i32_s(J)<<3) >= m.MaxMem || !guarded && uint64(aH+base.I64_extend_i32_s(J)<<3)|(m.MemSize.Load()-uint64(aH+base.I64_extend_i32_s(J)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH+base.I64_extend_i32_s(J)<<3))) = bk
	ee = *(*int64)(unsafe.Add(a, uint64(cO)))
	*(*int64)(unsafe.Add(a, uint64(cO))) = ee + 1
	a4 = a3
	at = J + 1
	goto s
a2:
	bD = a4 + 1
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aJ = Q + base.I64_extend_i32_s(bD)<<3
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	eg = *(*int64)(unsafe.Add(a, uint64(aJ)))
	if eg != 0 {
		bD = bD + 1
		goto a9
	}
	cQ = aJ
	cR = f
	dr = at
	goto a3
a5:
	if guarded && uint64(n+e+144) >= m.MaxMem || !guarded && uint64(n+e+144)|(m.MemSize.Load()-uint64(n+e+144+8)) >= 1<<48 {
		panic(oob{})
	}
	cS = *(*int64)(unsafe.Add(a, uint64(n+e+144)))
	if base.I32_wrap_i64(cS)&1 == 0 {
		goto r
	}
	if guarded && uint64(n+c+240) >= m.MaxMem || !guarded && uint64(n+c+240)|(m.MemSize.Load()-uint64(n+c+240+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+c+240))) = cS & -4
	goto a6
a7:
	if guarded && uint64(n+e+152) >= m.MaxMem || !guarded && uint64(n+e+152)|(m.MemSize.Load()-uint64(n+e+152+8)) >= 1<<48 {
		panic(oob{})
	}
	cT = *(*int64)(unsafe.Add(a, uint64(n+e+152)))
	if cT&1 == 0 {
		goto r
	}
	if guarded && uint64(n+c+248) >= m.MaxMem || !guarded && uint64(n+c+248)|(m.MemSize.Load()-uint64(n+c+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+c+248))) = cT & -4
	goto a8
z:
	a6 = base.I32_wrap_i64(j)
	goto d
ba:
	if guarded && uint64(j - -64) >= m.MaxMem || !guarded && uint64(j - -64)|(m.MemSize.Load()-uint64(j - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	c6 = *(*int64)(unsafe.Add(a, uint64(j - -64)))
	if c6 != 0 {
		goto bb
	}
bc:
	if !guarded && uint64(j+72)|(m.MemSize.Load()-uint64(j+72+8)) >= 1<<48 {
		panic(oob{})
	}
	c7 = *(*int64)(unsafe.Add(a, uint64(j+72)))
	if c7 != 0 {
		goto bd
	}
be:
	if !guarded && uint64(j+80)|(m.MemSize.Load()-uint64(j+80+8)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int64)(unsafe.Add(a, uint64(j+80)))
	if c8 != 0 {
		goto bf
	}
bg:
	m.StepsLeft = b - 1
	Fn3483(m, j)
	a = m.M
	b = m.StepsLeft
	a6 = bG
	goto d
A:
	ap = l0 + 112
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+4)) >= 1<<48 {
		panic(oob{})
	}
	e7 = *(*int32)(unsafe.Add(a, uint64(ap)))
	bE = base.I32_wrap_i64(base.I64_extend_i32_u(e7 + 4))
	ds = *(*int32)(unsafe.Add(a, uint64(ap)))
	if bE == ds {
		goto t
	}
	eo = *(*int64)(unsafe.Add(a, uint64(l0+120)))
	if eo&4 == 0 {
		goto t
	}
	aK = -64
	aL = l0 - aK
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	aM = *(*int64)(unsafe.Add(a, uint64(aL)))
	if guarded && uint64(aM-aK) >= m.MaxMem || !guarded && uint64(aM-aK)|(m.MemSize.Load()-uint64(aM-aK+4)) >= 1<<48 {
		panic(oob{})
	}
	e8 = *(*int32)(unsafe.Add(a, uint64(aM-aK)))
	if !guarded && m.MemSize.Load() < uint64(_consts[52]) {
		panic(oob{})
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[53]))
	fa = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	c5 = Fn1533(m, aM+48)
	a = m.M
	b = m.StepsLeft
	v = *(*int64)(unsafe.Add(a, uint64(aL)))
	a5 = bE - ds
	if a5 <= 0 {
		goto bh
	}
	if guarded && uint64(v+72) >= m.MaxMem || !guarded && uint64(v+72)|(m.MemSize.Load()-uint64(v+72+4)) >= 1<<48 {
		panic(oob{})
	}
	dt = *(*int32)(unsafe.Add(a, uint64(v+72)))
	bF = dt + a5
	if e8 != 0 {
		goto bi
	}
	du = fa
bj:
	if uint32(du) < uint32(bF) {
		goto u
	}
	if bF < dt {
		goto u
	}
	dv = bF
bk:
	if guarded && uint64(v+72) >= m.MaxMem || !guarded && uint64(v+72)|(m.MemSize.Load()-uint64(v+72+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+72))) = dv
	aN = l0 + 108
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+4)) >= 1<<48 {
		panic(oob{})
	}
	fc = *(*int32)(unsafe.Add(a, uint64(aN)))
	*(*int32)(unsafe.Add(a, uint64(aN))) = fc + a5
	if guarded && uint64(l0 - -64) >= m.MaxMem || !guarded && uint64(l0 - -64)|(m.MemSize.Load()-uint64(l0 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	ep = *(*int64)(unsafe.Add(a, uint64(l0 - -64)))
	m.StepsLeft = b - 1
	Fn1536(m, ep+48, c5)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint64(ap))) = bE
	bG = 0
bl:
	if bG < 0 {
		goto ba
	}
	goto B
u:
	m.StepsLeft = b - 1
	Fn1536(m, v+48, c5)
	a = m.M
	b = m.StepsLeft
	bG = -122
	goto bl
bh:
	if guarded && uint64(v+72) >= m.MaxMem || !guarded && uint64(v+72)|(m.MemSize.Load()-uint64(v+72+4)) >= 1<<48 {
		panic(oob{})
	}
	fb = *(*int32)(unsafe.Add(a, uint64(v+72)))
	dv = fb + a5
	goto bk
bi:
	du = e9
	goto bj
bb:
	m.StepsLeft = b - 1
	Fn3483(m, c6&-4)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	m.StepsLeft = b - 1
	Fn3483(m, c7&-4)
	a = m.M
	b = m.StepsLeft
	goto be
bf:
	m.StepsLeft = b - 1
	Fn3483(m, c8&-4)
	a = m.M
	b = m.StepsLeft
	goto bg
}
func Fn9839(m *base.Module, l0 int64) {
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
	ma = Fn1964(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qx = Fn9835(m, l0, eq)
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
	qb = Fn1964(m)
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
	qs = Fn1533(m, k9)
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
	Fn1536(m, k9, qs)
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
	qw = Fn1533(m, lb)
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
	Fn1536(m, lb, qw)
	a = m.M
	b = m.StepsLeft
	l7 = l6
aX:
	if l7 != 0 {
		goto N
	}
	lc = 0
	m.StepsLeft = b - 1
	Fn427(m, 638993, 2802, lc, lc)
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
	Fn9416(m, l0)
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
	md = Fn1374(m, ao+48, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(md) == 0 {
		goto a1
	}
	m.StepsLeft = b - 1
	mf = Fn1374(m, ao+16, 1000)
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
	Fn10037(m, hp, 558725, 0)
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
	*(*int64)(unsafe.Add(a, uint64(X)+16)) = 640313
	*(*int64)(unsafe.Add(a, uint64(X)+8)) = g + eI
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(X)+24)) = X + 8
	m.StepsLeft = b - 1
	Fn10074(m, 653222, hr, X+16)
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
	Fn10037(m, ho, 558692, 0)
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
	mm = Fn1374(m, ap+48, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(mm) == 0 {
		goto ba
	}
	m.StepsLeft = b - 1
	mo = Fn1374(m, ap+16, 1000)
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
	Fn10037(m, hw, 558725, 0)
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
	*(*int64)(unsafe.Add(a, uint64(Z)+16)) = 640363
	*(*int64)(unsafe.Add(a, uint64(Z)+8)) = g + hz
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Z)+24)) = Z + 8
	m.StepsLeft = b - 1
	Fn10074(m, 653222, hy, Z+hz)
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
	Fn10037(m, hv, 558692, 0)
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
	mw = Fn1374(m, aq+48, 1000)
	a = m.M
	b = m.StepsLeft
	if base.I32_wrap_i64(mw) == 0 {
		goto bj
	}
	m.StepsLeft = b - 1
	my = Fn1374(m, aq+16, 1000)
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
	Fn10037(m, hE, 558725, 0)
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
	*(*int64)(unsafe.Add(a, uint64(aa)+16)) = 640418
	*(*int64)(unsafe.Add(a, uint64(aa)+8)) = g
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aa)+24)) = aa + 8
	m.StepsLeft = b - 1
	Fn10074(m, 653222, hG, aa+16)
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
	Fn10037(m, hD, 558692, 0)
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
	se = Fn9788(m, pm, sd)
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
	*(*int64)(unsafe.Add(a, uint64(d+-24))) = 751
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
	pF = Fn1533(m, fW)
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
	Fn1536(m, fW, pF)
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
	pQ = 1165696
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
	Fn1894(m, g0, 1213, 0)
	a = m.M
	b = m.StepsLeft
	kE = cI + pR
	*(*int64)(unsafe.Add(a, uint64(o)+32)) = kE
	m.StepsLeft = b - 1
	Fn1901(m, g0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	sm = Fn1905(m, g0)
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
	p3 = Fn1533(m, fW)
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
	Fn1536(m, fW, p3)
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
	Fn427(m, 638993, 1928, 639841, U)
	a = m.M
	b = m.StepsLeft
Z:
	p5 = *(*int64)(unsafe.Add(a, uint64(v)))
	sq = *(*int32)(unsafe.Add(a, uint64(v+136)))
	m.StepsLeft = b - 1
	Fn9791(m, p5, sq)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	mQ = *(*int64)(unsafe.Add(a, _consts[56]))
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
	Fn8760(m, da, lh)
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
	Fn9448(m, cc)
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
	Fn427(m, 638993, 1220, hN, hN)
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
	*(*int64)(unsafe.Add(a, uint64(z)+16)) = 639525
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z)+24)) = z + 8
	hP = 0
	m.StepsLeft = b - 1
	Fn9707(m, hO, 628829, hP, hP, z+16)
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
	Fn1489(m, bO)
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
	Fn1492(m, bO)
	a = m.M
	b = m.StepsLeft
	goto cZ
cP:
	if 0 < lj {
		goto l
	}
	m.StepsLeft = b - 1
	Fn8760(m, cc, 3)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, _consts[56]))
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
	Fn8760(m, dc, ll)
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
	Fn9448(m, ch)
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
	Fn427(m, 638993, 1358, h7, h7)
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
	*(*int64)(unsafe.Add(a, uint64(A)+16)) = 639661
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(A)+24)) = A + 8
	h9 = 0
	m.StepsLeft = b - 1
	Fn9707(m, h8, 628829, h9, h9, A+16)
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
	Fn1489(m, bQ)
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
	Fn1492(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto dn
df:
	if 0 < ln {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8760(m, ch, 3)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	nj = *(*int64)(unsafe.Add(a, _consts[56]))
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
	he = Fn9788(m, nk, rd)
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
	rh = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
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
	Fn9791(m, nl, rj)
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
	*(*int64)(unsafe.Add(a, uint64(C)+16)) = 639552
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+24)) = C + 8
	ir = 0
	m.StepsLeft = b - 1
	Fn9707(m, iq, 628829, ir, ir, C+16)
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
	rf = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if rf != 0 {
		goto c
	}
	rg = 1
	*(*uint8)(unsafe.Add(a, _consts[58])) = uint8(rg)
	m.StepsLeft = b - 1
	Fn427(m, 638993, 1303, 639576, 0)
	a = m.M
	b = m.StepsLeft
	goto c
dD:
	ri = 1
	*(*uint8)(unsafe.Add(a, _consts[57])) = uint8(ri)
	m.StepsLeft = b - 1
	Fn427(m, 638993, 1306, 639616, 0)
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
	Fn427(m, 638993, 1415, iz, iz)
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
	Fn427(m, 638993, 1438, iD, iD)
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
	Fn9784(m, iK, do+24)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	nI = *(*int64)(unsafe.Add(a, _consts[56]))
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
	*(*int64)(unsafe.Add(a, uint64(F)+16)) = 639701
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+24)) = F + 8
	iP = 0
	m.StepsLeft = b - 1
	Fn9707(m, iO, 628829, iP, iP, F+16)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	nR = *(*int64)(unsafe.Add(a, _consts[56]))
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
	Fn8760(m, du, lt)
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
	Fn9448(m, co)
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
	*(*int64)(unsafe.Add(a, uint64(G)+16)) = 639726
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+24)) = G + 8
	iW = 0
	m.StepsLeft = b - 1
	Fn9707(m, iT, 628829, iW, iW, G+16)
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
	Fn8760(m, dv, lv)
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
	Fn8760(m, cn, 1)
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
	Fn9448(m, dz)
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
	Fn1489(m, dw)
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
	Fn8760(m, cn, 2)
	a = m.M
	b = m.StepsLeft
	dy = fk
	goto E
ee:
	m.StepsLeft = b - 1
	Fn1492(m, dx)
	a = m.M
	b = m.StepsLeft
	goto ef
ed:
	if 0 < lx {
		goto F
	}
	m.StepsLeft = b - 1
	Fn8760(m, dz, 3)
	a = m.M
	b = m.StepsLeft
	goto F
d3:
	if 0 < lz {
		goto o
	}
	m.StepsLeft = b - 1
	Fn8760(m, co, 3)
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
	Fn427(m, 641487, 285, jd, jd)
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
	Fn427(m, 641487, 258, jh, jh)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	oo = *(*int64)(unsafe.Add(a, _consts[56]))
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
	*(*int64)(unsafe.Add(a, uint64(I)+16)) = 639792
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(I)+24)) = I + 8
	js = 0
	m.StepsLeft = b - 1
	Fn9707(m, jr, 628829, js, js, I+16)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	ow = *(*int64)(unsafe.Add(a, _consts[56]))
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
	Fn8760(m, dG, lC)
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
	Fn9448(m, cB)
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
	*(*int64)(unsafe.Add(a, uint64(J)+16)) = 639754
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J)+24)) = J + 8
	jz = 0
	m.StepsLeft = b - 1
	Fn9707(m, jy, 628829, jz, jz, J+16)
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
	Fn1489(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto eJ
eO:
	cA = bs
	goto eP
eQ:
	m.StepsLeft = b - 1
	Fn1492(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto eR
eH:
	if 0 < lE {
		goto q
	}
	m.StepsLeft = b - 1
	Fn8760(m, cB, 3)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[55]) {
		panic(oob{})
	}
	oH = *(*int64)(unsafe.Add(a, _consts[56]))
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
	Fn8760(m, dL, lH)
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
	Fn9448(m, cD)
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
	*(*int64)(unsafe.Add(a, uint64(L)+16)) = 639815
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L)+24)) = L + 8
	jQ = 0
	m.StepsLeft = b - 1
	Fn9707(m, jP, 628829, jQ, jQ, L+16)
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
	Fn8760(m, dM, lJ)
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
	Fn8760(m, cC, 1)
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
	Fn9448(m, dQ)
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
	Fn1489(m, dN)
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
	Fn8760(m, cC, 2)
	a = m.M
	b = m.StepsLeft
	dP = fC
	goto I
fg:
	m.StepsLeft = b - 1
	Fn1492(m, dO)
	a = m.M
	b = m.StepsLeft
	goto fh
ff:
	if 0 < lL {
		goto J
	}
	m.StepsLeft = b - 1
	Fn8760(m, dQ, 3)
	a = m.M
	b = m.StepsLeft
	goto J
e5:
	if 0 < lN {
		goto t
	}
	m.StepsLeft = b - 1
	Fn8760(m, cD, 3)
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
	Fn427(m, 638993, 1608, j4, j4)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[59]) {
		panic(oob{})
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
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
	Fn228(m, at)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[61]) {
		panic(oob{})
	}
	r4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[62]))))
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
	Fn166(m)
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
	Fn226(m, at, lS)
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
	oV = Fn1964(m)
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
	Fn9551(m, cE, f, fH)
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
	oT = Fn9786(m, cE, lT, t+8)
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
	Fn1873(m, t+16, fH)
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
	Fn227(m, dV)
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
	Fn3483(m, cF-8)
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
	Fn8760(m, dY, lX)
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
	o7 = Fn1533(m, kd)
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
	Fn1536(m, kd, o7)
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
	Fn8760(m, cF, 3)
	a = m.M
	b = m.StepsLeft
	goto K
fD:
	lX = 2
	goto fF
fG:
	kc = 0
	m.StepsLeft = b - 1
	Fn427(m, 638993, 2758, kc, kc)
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
	r7 = Fn1058(m, o9, 3, 0)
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
	pd = Fn1533(m, kf)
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
	Fn1536(m, kf, pd)
	a = m.M
	b = m.StepsLeft
	cG = *(*int64)(unsafe.Add(a, uint64(fK)))
	kg = cG + 24
	m.StepsLeft = b - 1
	ph = Fn1533(m, kg)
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
	Fn1536(m, kg, ph)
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
	r8 = Fn1058(m, pf, 3, 0)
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
	r9 = Fn1058(m, pj, 3, 0)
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
	pq = Fn10052(m, pp)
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
	*(*int64)(unsafe.Add(a, uint64(ak+16))) = 630810
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak)+8)) = ko
	*(*int64)(unsafe.Add(a, uint64(ak))) = kl
	m.StepsLeft = b - 1
	Fn427(m, 630765, 401, 630794, ak)
	a = m.M
	b = m.StepsLeft
	kp = km
	goto cd
fR:
	m.StepsLeft = b - 1
	po = Fn10052(m, 0)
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
	pA = Fn10052(m, pz)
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
	*(*int64)(unsafe.Add(a, uint64(al+16))) = 630810
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al)+8)) = ku
	*(*int64)(unsafe.Add(a, uint64(al))) = kr
	m.StepsLeft = b - 1
	Fn427(m, 630765, 401, 630794, al)
	a = m.M
	b = m.StepsLeft
	kv = ks
	goto cg
fV:
	m.StepsLeft = b - 1
	py = Fn10052(m, 0)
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
	pM = Fn10052(m, pL)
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
	*(*int64)(unsafe.Add(a, uint64(am+16))) = 630810
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am)+8)) = kA
	*(*int64)(unsafe.Add(a, uint64(am))) = kx
	m.StepsLeft = b - 1
	Fn427(m, 630765, 401, 630794, am)
	a = m.M
	b = m.StepsLeft
	kB = ky
	goto cl
f4:
	m.StepsLeft = b - 1
	pK = Fn10052(m, 0)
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
	Fn1085(m)
	a = m.M
	b = m.StepsLeft
	ea = kD
	goto ab
cn:
	*(*int64)(unsafe.Add(a, uint64(o)+8)) = cI
	*(*int64)(unsafe.Add(a, uint64(o))) = 194156
	m.StepsLeft = b - 1
	Fn1568(m, 194125, o)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn16254(m, 1026780)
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
	pX = Fn10052(m, pW)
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
	*(*int64)(unsafe.Add(a, uint64(an+16))) = 630810
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an)+8)) = kM
	*(*int64)(unsafe.Add(a, uint64(an))) = kJ
	m.StepsLeft = b - 1
	Fn427(m, 630765, 401, 630794, an)
	a = m.M
	b = m.StepsLeft
	f5 = kK
	goto ct
f8:
	m.StepsLeft = b - 1
	pV = Fn10052(m, 0)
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
	Fn1489(m, b7)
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
	Fn1492(m, b7)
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
	ql = Fn1533(m, k5)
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
	Fn1536(m, k5, ql)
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
	qp = Fn1533(m, k6)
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
	Fn1536(m, k6, qp)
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
	Fn1532(m, cN)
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
	if !guarded && m.MemSize.Load() < uint64(_consts[61]) {
		panic(oob{})
	}
	sz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[62]))))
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
	Fn427(m, 638993, 2789, k4, k4)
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
	sw = Fn1058(m, qn, 3, 0)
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
	Fn427(m, 638993, 2793, k7, k7)
	a = m.M
	b = m.StepsLeft
	goto gx
gy:
	m.StepsLeft = b - 1
	Fn227(m, cN)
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
	sA = Fn1058(m, qu, 3, 0)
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
	Fn8760(m, l0, 3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
}
func Fn16477(m *base.Module, l0 int64, l1 int64, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aW, kr, b, d, fC, fD, aX, q, ks, fE, kt, ku, kv, kw, ca, fF int64
	var dB, aY, r, kx, fG, ky, kz, kA, kB, kC, ek, cb, fH, dC, aZ, s int64
	var kD, fI, kE, kF, kG, kH, kI, el, cc, fJ, dD, a0, t, kJ, fK, kK int64
	var kL, kM, kN, kO, em, cd, fL, dE, a1, u, kP, fM, kQ, kR, kS, kT int64
	var kU, en, ce, fN, dF, a2, v, kV, fO, kW, kX, kY, kZ, k0, eo, cf int64
	var fP, dG, a3, w, k1, fQ, k2, k3, k4, k5, k6, ep, cg, fR, dH, a4 int64
	var x, k7, fS, k8, k9, la, lb, lc, eq, ch, fT, dI, a5, y, ld, fU int64
	var le, lf, lg, lh, li, er, ci, fV, dJ, a6, z, lj, fW, lk, ll, lm int64
	var ln, lo, es, cj, fX, dK, a7, A, lp, fY, lq, lr, ls, lt, lu, et int64
	var ck, fZ, dL, a8, B, lv, f0, lw, lx, ly, lz, lA, eu, cl, f1, dM int64
	var a9, C, lB, f2, lC, lD, lE, lF, lG, ev, cm, f3, dN, ba, D, lH int64
	var f4, lI, lJ, lK, lL, lM, ew, cn, bb, f5, bc, E, lN, f6, lO, lP int64
	var lQ, lR, co, f7, dO, bd, F, lS, f8, lT, lU, lV, lW, lX, ex, cp int64
	var c4, f9, be, G, lY, ga, lZ, l3, l4, l5, l6, ey, cq, gb, gc, bf int64
	var H, l7, gd, l8, l9, ma, mb, mc, ez, cr, aA, ge, bg, I, md, gf int64
	var me, mf, mg, mh, mi, eA, cs, gg, bh, J, mj, gh, mk, ml, mm, mn int64
	var mo, eB, ct, gi, dP, bi, K, mp, gj, mq, mr, ms, mt, mu, eC, cu int64
	var gk, c5, gl, bj, L, mv, gm, mw, mx, my, mz, mA, eD, cv, gn, dQ int64
	var bk, N, mB, gp, mC, mD, mE, mF, mG, eE, cw, O, aq, mH, g, gq int64
	var dR, bl, P, mI, gr, mJ, mK, mL, mM, mN, eF, cx, aF, gs, dS, bm int64
	var Q, mO, gt, mP, mQ, mR, mS, mT, eG, cy, mU, gu, bn, R, mV, gv int64
	var mW, mX, mY, mZ, m0, eH, cz, m1, gw, bo, S, m2, gx, m3, m4, m5 int64
	var m6, m7, eI, cA, c6, m8, gy, bp, T, m9, gz, na, nb, nc, nd, ne int64
	var eJ, cB, nf, ar, ng, h, gA, dT, bq, U, nh, gB, ni, nj, nk, nl int64
	var nm, eK, cC, aG, gC, dU, br, V, nn, gD, no, np, nq, nr, ns, eL int64
	var cD, nt, gE, bs, W, nu, gF, nv, nw, nx, ny, nz, eM, cE, nA, aB int64
	var as, nB, i, gG, dV, bt, X, nC, gH, nD, nE, nF, nG, nH, eN, cF int64
	var aH, gI, dW, bu, Y, nI, gJ, nJ, nK, nL, nM, nN, eO, cG, nO, at int64
	var nP, j, gK, dX, bv, Z, nQ, gL, nR, nS, nT, nU, nV, eP, cH, aI int64
	var gM, dY, bw, aa, nW, gN, nX, nY, nZ, n0, n1, eQ, cI, n2, n3, aJ int64
	var n4, e, cJ, gO, dZ, bx, ab, n5, gP, n6, n7, n8, n9, oa, eR, cK int64
	var gQ, c7, gR, ob, oc, od, oe, au, of, k, gS, d0, by, ac, og, gT int64
	var oh, oi, oj, ok, ol, eS, cL, aK, gU, d1, bz, ad, om, gV, on, oo int64
	var op, oq, or, eT, cM, os, ot, av, ou, l, gW, d2, bA, ae, ov, gX int64
	var ow, ox, oy, oz, oA, eU, cN, aL, gY, d3, bB, af, oB, gZ, oC, oD int64
	var oE, oF, oG, eV, cO, oH, oI, aM, oJ, f, cP, g0, d4, bC, ag, oK int64
	var g1, oL, oM, oN, oO, oP, eW, cQ, g2, c8, g3, oQ, oR, oS, oT, aw int64
	var oU, n, g4, d5, bD, ah, oV, g5, oW, oX, oY, oZ, o0, eX, cR, aN int64
	var g6, d6, bE, ai, o1, g7, o2, o3, o4, o5, o6, eY, cS, o7, g8, d7 int64
	var bF, aj, o8, g9, o9, pa, pb, pc, pd, eZ, cT, c9, ax, pe, o, ha int64
	var d8, bG, ak, pf, hb, pg, ph, pi, pj, pk, e0, cU, aO, hc, d9, bH int64
	var al, pl, hd, pm, pn, po, pp, pq, e1, cV, pr, ps, he, ay, pt, p int64
	var hf, ea, bI, am, pu, hg, pv, pw, px, py, pz, e2, cW, aP, hh, eb int64
	var bJ, an, pA, hi, pB, pC, pD, pE, pF, e3, cX, pG, hj, ec, bK, ao int64
	var pH, hk, pI, pJ, pK, pL, pM, e4, cY, da, pN, pO int64
	var e5, pP, hl, pQ, hm, ed, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, cZ, pR, hn, pS, bL, pT, ho, pU, pV, hp, pW, bM, pX, pY, pZ int32
	var p0, hq, p1, bN, p2, p3, p4, p5, hr, p6, bO, p7, p8, p9, qa, hs int32
	var qb, bP, qc, qd, qe, qf, ht, qg, bQ, qh, qi, qj, qk, hu, ql, bR int32
	var qm, hv, qn, qo, hw, qp, bS, qq, hx, qr, qs, hy, qt, bT, qu, hz int32
	var qv, qw, hA, qx, bU, qy, hB, qz, qA, hC, qB, bV, qC, qD, qE, qF int32
	var hD, qG, bW, qH, hE, qI, qJ, hF, qK, aQ, db, fh, qL, hG, qM, qN int32
	var qO, qP, qQ, qR, qS, c0, qT, hH, qU, aR, dc, fi, qV, hI, qW, bX int32
	var c1, fj, hJ, fk, fl, qX, qY, qZ, hK, fm, q0, hL, fn, q1, q2, hM int32
	var q3, q4, q5, hN, q6, aC, fo, dd, q7, q8, hO, q9, bY, hP, ra, rb int32
	var rc, hQ, hR, rd, hS, re, bZ, hT, rf, hU, rg, hV, rh, b0, c2, fp int32
	var ee, hW, hX, ri, hY, rj, hZ, rk, h0, rl, h1, ef, rm, h2, rn, b1 int32
	var h3, ro, de, h4, h5, h6, h7, rp, rq, c3, h8, h9, rr, ia, eg, fq int32
	var ib, ic, id, ie, ig, rs, rt, fr, ru, rv, ih, rw, df, rx, ii, ij int32
	var ry, rz, rA, ik, rB, rC, fs, rD, rE, il, rF, dg, rG, im, eh, aD int32
	var in, rH, io, rI, b2, ap, ip, iq, ft, ir, is, aS, it, iu, iv, iw int32
	var aT, fu, rJ, fv, rK, ix, rL, az, ei, b3, b4, rM, rN, fw, rO, rP int32
	var rQ, iy, iz, dh, rR, rS, iA, iB, iC, rT, rU, di, rV, iD, iE, rW int32
	var rX, iF, rY, b5, iG, rZ, iH, iI, r0, iJ, r1, aU, fx, fy, iK, iL int32
	var r2, iM, r3, b6, iN, r4, iO, iP, r5, r6, iQ, iR, dj, r7, r8, iS int32
	var iT, iU, r9, sa, dk, sb, iV, sc, iW, sd, b7, iX, se, iY, iZ, sf int32
	var ej, i0, i1, i2, i3, sg, sh, i4, fz, i5, i6, i7, aV, aE, i8, i9 int32
	var si, fA, sj, sk, ja, jb, dl, sl, sm, jc, jd, je, sn, so, dm, sp int32
	var jf, jg, sq, jh, sr, ss, ji, jj, dn, st, su, jk, jl, jm, sv, sw int32
	var do, sx, jn, sy, sz, jo, jp, dp, sA, sB, jq, sC, sD, jr, js, dq int32
	var sE, sF, jt, ju, jv, sG, sH, dr, sI, jw, sJ, sK, jx, jy, ds, sL int32
	var sM, jz, jA, jB, sN, sO, dt, sP, jC, jD, sQ, sR, jE, jF, du, sS int32
	var sT, jG, sU, sV, jH, jI, dv, sW, sX, jJ, jK, jL, sY, sZ, dw, s0 int32
	var jM, fB, s1, jN, s2, b8, jO, s3, s4, jP, s5, s6, jQ, jR, dx, s7 int32
	var s8, jS, jT, jU, s9, ta, dy, tb, jV, tc, td, jW, jX, dz, te, tf int32
	var jY, jZ, j0, tg, th, dA, ti, j1, j2, tj, j3, tk, b9, j4, tl, j5 int32
	var tm, tn, to, j6, tp, tq, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg int32
	var kh, ki, kj, kk, kl, km, kn, ko, kp, kq int32
	aW = 0
	e5 = 0
	kr = m.G0
	b = kr - 688
	m.G0 = b
	if guarded && uint64(b+32) >= m.MaxMem || !guarded && uint64(b+32)|(m.MemSize.Load()-uint64(b+32+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+32))) = aW
	if !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+40))) = 256
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+8))) = aW
	*(*int64)(unsafe.Add(a, uint64(b+16))) = aW
	if !guarded && uint64(b+58)|(m.MemSize.Load()-uint64(b+58+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+58))) = aW
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+51)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+50)) = uint8(e5)
	*(*uint16)(unsafe.Add(a, uint64(b)+48)) = uint16(e5)
	*(*int64)(unsafe.Add(a, uint64(b)+24)) = aW
	pP = 16416
	*(*uint16)(unsafe.Add(a, uint64(b)+45)) = uint16(pP)
	*(*uint8)(unsafe.Add(a, uint64(b)+44)) = uint8(e5)
	*(*int64)(unsafe.Add(a, uint64(b))) = aW
	*(*int64)(unsafe.Add(a, uint64(b)+51)) = aW
	hl = l2 & 1
	*(*uint8)(unsafe.Add(a, uint64(b)+47)) = uint8(hl)
	d = b + 51
	if guarded {
		if uint64(l1) >= m.MaxMem {
			panic(oob{})
		}
	}
a9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	fC = *(*int64)(unsafe.Add(a, uint64(l1)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	fD = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+17)) >= 1<<48 {
		panic(oob{})
	}
	pQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if pQ != 0 {
		goto ba
	}
	aX = fD
bb:
	q = fC + int64(uint64(aX)>>6)&16320 + 592144
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	ks = *(*int64)(unsafe.Add(a, uint64(q)))
	fE = int64(uint64(aX) >> 12)
	if ks == fE {
		goto bc
	}
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+40)) >= 1<<48 {
		panic(oob{})
	}
	ku = *(*int64)(unsafe.Add(a, uint64(q)+32))
	if fE == ku {
		goto bd
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+72, fC, aX, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+82)) >= 1<<48 {
		panic(oob{})
	}
	hm = int32(*(*uint16)(unsafe.Add(a, uint64(b)+80)))
	if hm != 0 {
		goto be
	}
	kw = *(*int64)(unsafe.Add(a, uint64(b)+72))
	ca = kw + aX&4095
C:
	if guarded && uint64(ca) >= m.MaxMem || !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+1)) >= 1<<48 {
		panic(oob{})
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint64(ca))))
	switch ed - 38 {
	case 0:
		goto bf
	case 1, 2, 3, 4, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61:
		goto bg
	case 8:
		goto bh
	case 16:
		goto bi
	case 24:
		goto bj
	case 62:
		goto bk
	case 63:
		goto bl
	case 64:
		goto bm
	case 65:
		goto bn
	default:
	}
	switch ed - 240 {
	case 0:
		goto bo
	default:
	case 2:
		goto bp
	case 3:
		goto bq
	}
bg:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if base.B2i32(hl == 0)&base.B2i32(ed&240 == 64) != 0 {
		goto br
	}
	if uint32(cZ&255) <= 14 {
		goto bs
	}
	kf = 6
bt:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kf)
a:
	m.G0 = b + 688
	m.StepsLeft = c
	return
D:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kq)
	goto a
E:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kp)
	goto a
F:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(ko)
	goto a
G:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kn)
	goto a
H:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(km)
	goto a
I:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kl)
	goto a
J:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kk)
	goto a
K:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kj)
	goto a
L:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(ki)
	goto a
M:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kh)
	goto a
N:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kg)
	goto a
O:
	*(*uint8)(unsafe.Add(a, uint64(b)+29)) = uint8(kd)
	*(*uint8)(unsafe.Add(a, uint64(b)+28)) = uint8(ke)
	goto a9
c:
	kc = 0
	kd = kc
	ke = kc
	goto O
P:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(kb)
	goto a
bs:
	f3 = *(*int64)(unsafe.Add(a, uint64(l1)))
	dN = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qJ != 0 {
		goto bu
	}
	ba = dN
bv:
	D = f3 + int64(uint64(ba)>>6)&16320 + 592144
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	lH = *(*int64)(unsafe.Add(a, uint64(D)))
	f4 = int64(uint64(ba) >> 12)
	if lH == f4 {
		goto bw
	}
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+40)) >= 1<<48 {
		panic(oob{})
	}
	lJ = *(*int64)(unsafe.Add(a, uint64(D)+32))
	if f4 == lJ {
		goto bx
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+280, f3, ba, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+290)) >= 1<<48 {
		panic(oob{})
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint64(b)+288)))
	if hF != 0 {
		kf = hF
		goto bt
	}
	lL = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qK = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	lM = *(*int64)(unsafe.Add(a, uint64(b)+280))
	ew = lL
	aQ = qK
	cn = lM + ba&4095
Q:
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+1)) >= 1<<48 {
		panic(oob{})
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint64(cn))))
	bb = ew + 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = bb
	if guarded && uint64(d+base.I64_extend_i32_u(aQ)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(aQ)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(aQ)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(aQ)&255))) = uint8(db)
	fh = aQ + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(fh)
	if 2 <= uint32(db-196) {
		goto by
	}
	if l2&1 != 0 {
		goto bz
	}
bA:
	qN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+28)))
	if qN != 0 {
		goto m
	}
	qO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+30)))
	if qO&1 != 0 {
		goto m
	}
	qP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+32)))
	if qP != 0 {
		goto m
	}
	qQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+33)))
	if qQ != 0 {
		goto m
	}
	qR = int32(*(*uint8)(unsafe.Add(a, uint64(b)+34)))
	if qR == 0 {
		goto bB
	}
m:
	base.MemoryCopy64(m, l0, int64(1033592), int64(80))
	goto a
br:
	if 14 < uint32(cZ&255) {
		goto bC
	}
	f1 = *(*int64)(unsafe.Add(a, uint64(l1)))
	dM = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qF != 0 {
		goto bD
	}
	a9 = dM
bE:
	C = f1 + int64(uint64(a9)>>6)&16320 + 592144
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+8)) >= 1<<48 {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, uint64(C)))
	f2 = int64(uint64(a9) >> 12)
	if lB == f2 {
		goto bF
	}
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+40)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int64)(unsafe.Add(a, uint64(C)+32))
	if f2 == lD {
		goto bG
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+264, f1, a9, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+274)) >= 1<<48 {
		panic(oob{})
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint64(b)+272)))
	if hD != 0 {
		kb = hD
		goto P
	}
	lF = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qG = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	lG = *(*int64)(unsafe.Add(a, uint64(b)+264))
	ev = lF
	bW = qG
	cm = lG + a9&4095
R:
	if guarded && uint64(cm) >= m.MaxMem || !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+1)) >= 1<<48 {
		panic(oob{})
	}
	qH = int32(*(*uint8)(unsafe.Add(a, uint64(cm))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = ev + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bW)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bW)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bW)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bW)&255))) = uint8(qH)
	hE = 1
	qI = bW + hE
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(qI)
	kd = ed
	ke = hE
	goto O
bH:
	fZ = *(*int64)(unsafe.Add(a, uint64(l1)))
	dL = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qA != 0 {
		goto bI
	}
	a8 = dL
bJ:
	B = fZ + int64(uint64(a8)>>6)&16320 + 592144
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+8)) >= 1<<48 {
		panic(oob{})
	}
	lv = *(*int64)(unsafe.Add(a, uint64(B)))
	f0 = int64(uint64(a8) >> 12)
	if lv == f0 {
		goto bK
	}
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+40)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(B)+32))
	if f0 == lx {
		goto bL
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+248, fZ, a8, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+258)) >= 1<<48 {
		panic(oob{})
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint64(b)+256)))
	if hC != 0 {
		kg = hC
		goto N
	}
	lz = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qB = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	lA = *(*int64)(unsafe.Add(a, uint64(b)+248))
	eu = lz
	bV = qB
	cl = lA + a8&4095
S:
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+1)) >= 1<<48 {
		panic(oob{})
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint64(cl))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eu + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bV)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bV)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bV)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bV)&255))) = uint8(qC)
	qD = bV + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(qD)
	qE = 256
	*(*uint16)(unsafe.Add(a, uint64(b)+32)) = uint16(qE)
	goto c
bM:
	fX = *(*int64)(unsafe.Add(a, uint64(l1)))
	dK = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qw != 0 {
		goto bN
	}
	a7 = dK
bO:
	A = fX + int64(uint64(a7)>>6)&16320 + 592144
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	lp = *(*int64)(unsafe.Add(a, uint64(A)))
	fY = int64(uint64(a7) >> 12)
	if lp == fY {
		goto bP
	}
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+40)) >= 1<<48 {
		panic(oob{})
	}
	lr = *(*int64)(unsafe.Add(a, uint64(A)+32))
	if fY == lr {
		goto bQ
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+232, fX, a7, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+242)) >= 1<<48 {
		panic(oob{})
	}
	hA = int32(*(*uint16)(unsafe.Add(a, uint64(b)+240)))
	if hA != 0 {
		kh = hA
		goto M
	}
	lt = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qx = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	lu = *(*int64)(unsafe.Add(a, uint64(b)+232))
	et = lt
	bU = qx
	ck = lu + a7&4095
T:
	if guarded && uint64(ck) >= m.MaxMem || !guarded && uint64(ck)|(m.MemSize.Load()-uint64(ck+1)) >= 1<<48 {
		panic(oob{})
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint64(ck))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = et + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bU)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bU)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bU)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bU)&255))) = uint8(qy)
	hB = 1
	*(*uint16)(unsafe.Add(a, uint64(b)+32)) = uint16(hB)
	qz = bU + hB
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(qz)
	goto c
bR:
	fV = *(*int64)(unsafe.Add(a, uint64(l1)))
	dJ = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qs = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qs != 0 {
		goto bS
	}
	a6 = dJ
bT:
	z = fV + int64(uint64(a6)>>6)&16320 + 592144
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+8)) >= 1<<48 {
		panic(oob{})
	}
	lj = *(*int64)(unsafe.Add(a, uint64(z)))
	fW = int64(uint64(a6) >> 12)
	if lj == fW {
		goto bU
	}
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+40)) >= 1<<48 {
		panic(oob{})
	}
	ll = *(*int64)(unsafe.Add(a, uint64(z)+32))
	if fW == ll {
		goto bV
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+216, fV, a6, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+226)) >= 1<<48 {
		panic(oob{})
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint64(b)+224)))
	if hy != 0 {
		ki = hy
		goto L
	}
	ln = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qt = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	lo = *(*int64)(unsafe.Add(a, uint64(b)+216))
	es = ln
	bT = qt
	cj = lo + a6&4095
U:
	if guarded && uint64(cj) >= m.MaxMem || !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+1)) >= 1<<48 {
		panic(oob{})
	}
	qu = int32(*(*uint8)(unsafe.Add(a, uint64(cj))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = es + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bT)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bT)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bT)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bT)&255))) = uint8(qu)
	hz = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+34)) = uint8(hz)
	qv = bT + hz
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(qv)
	goto c
bW:
	fT = *(*int64)(unsafe.Add(a, uint64(l1)))
	dI = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qo = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qo != 0 {
		goto bX
	}
	a5 = dI
bY:
	y = fT + int64(uint64(a5)>>6)&16320 + 592144
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+8)) >= 1<<48 {
		panic(oob{})
	}
	ld = *(*int64)(unsafe.Add(a, uint64(y)))
	fU = int64(uint64(a5) >> 12)
	if ld == fU {
		goto bZ
	}
	if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+40)) >= 1<<48 {
		panic(oob{})
	}
	lf = *(*int64)(unsafe.Add(a, uint64(y)+32))
	if fU == lf {
		goto b0
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+200, fT, a5, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+210)) >= 1<<48 {
		panic(oob{})
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint64(b)+208)))
	if hw != 0 {
		kj = hw
		goto K
	}
	lh = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	li = *(*int64)(unsafe.Add(a, uint64(b)+200))
	er = lh
	bS = qp
	ci = li + a5&4095
V:
	if guarded && uint64(ci) >= m.MaxMem || !guarded && uint64(ci)|(m.MemSize.Load()-uint64(ci+1)) >= 1<<48 {
		panic(oob{})
	}
	qq = int32(*(*uint8)(unsafe.Add(a, uint64(ci))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = er + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bS)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bS)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bS)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bS)&255))) = uint8(qq)
	hx = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+31)) = uint8(hx)
	qr = bS + hx
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(qr)
	goto c
b1:
	fR = *(*int64)(unsafe.Add(a, uint64(l1)))
	dH = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qk = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qk != 0 {
		goto b2
	}
	a4 = dH
b3:
	x = fR + int64(uint64(a4)>>6)&16320 + 592144
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	k7 = *(*int64)(unsafe.Add(a, uint64(x)))
	fS = int64(uint64(a4) >> 12)
	if k7 == fS {
		goto b4
	}
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+40)) >= 1<<48 {
		panic(oob{})
	}
	k9 = *(*int64)(unsafe.Add(a, uint64(x)+32))
	if fS == k9 {
		goto b5
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+184, fR, a4, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+194)) >= 1<<48 {
		panic(oob{})
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint64(b)+192)))
	if hu != 0 {
		kk = hu
		goto J
	}
	lb = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	ql = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	lc = *(*int64)(unsafe.Add(a, uint64(b)+184))
	eq = lb
	bR = ql
	ch = lc + a4&4095
W:
	if guarded && uint64(ch) >= m.MaxMem || !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+1)) >= 1<<48 {
		panic(oob{})
	}
	qm = int32(*(*uint8)(unsafe.Add(a, uint64(ch))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eq + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bR)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bR)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bR)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bR)&255))) = uint8(qm)
	hv = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+30)) = uint8(hv)
	qn = bR + hv
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(qn)
	goto c
b6:
	fP = *(*int64)(unsafe.Add(a, uint64(l1)))
	dG = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qf != 0 {
		goto b7
	}
	a3 = dG
b8:
	w = fP + int64(uint64(a3)>>6)&16320 + 592144
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+8)) >= 1<<48 {
		panic(oob{})
	}
	k1 = *(*int64)(unsafe.Add(a, uint64(w)))
	fQ = int64(uint64(a3) >> 12)
	if k1 == fQ {
		goto b9
	}
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+40)) >= 1<<48 {
		panic(oob{})
	}
	k3 = *(*int64)(unsafe.Add(a, uint64(w)+32))
	if fQ == k3 {
		goto ca
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+168, fP, a3, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+178)) >= 1<<48 {
		panic(oob{})
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint64(b)+176)))
	if ht != 0 {
		kl = ht
		goto I
	}
	k5 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	k6 = *(*int64)(unsafe.Add(a, uint64(b)+168))
	ep = k5
	bQ = qg
	cg = k6 + a3&4095
X:
	if guarded && uint64(cg) >= m.MaxMem || !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+1)) >= 1<<48 {
		panic(oob{})
	}
	qh = int32(*(*uint8)(unsafe.Add(a, uint64(cg))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = ep + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bQ)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bQ)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bQ)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bQ)&255))) = uint8(qh)
	qi = bQ + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(qi)
	qj = 6
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(qj)
	goto c
cb:
	fN = *(*int64)(unsafe.Add(a, uint64(l1)))
	dF = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qa = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qa != 0 {
		goto cc
	}
	a2 = dF
cd:
	v = fN + int64(uint64(a2)>>6)&16320 + 592144
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(v)))
	fO = int64(uint64(a2) >> 12)
	if kV == fO {
		goto ce
	}
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+40)) >= 1<<48 {
		panic(oob{})
	}
	kX = *(*int64)(unsafe.Add(a, uint64(v)+32))
	if fO == kX {
		goto cf
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+152, fN, a2, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+162)) >= 1<<48 {
		panic(oob{})
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint64(b)+160)))
	if hs != 0 {
		km = hs
		goto H
	}
	kZ = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qb = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	k0 = *(*int64)(unsafe.Add(a, uint64(b)+152))
	eo = kZ
	bP = qb
	cf = k0 + a2&4095
Y:
	if guarded && uint64(cf) >= m.MaxMem || !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+1)) >= 1<<48 {
		panic(oob{})
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint64(cf))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eo + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bP)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bP)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bP)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bP)&255))) = uint8(qc)
	qd = bP + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(qd)
	qe = 5
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(qe)
	goto c
cg:
	fL = *(*int64)(unsafe.Add(a, uint64(l1)))
	dE = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	p5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if p5 != 0 {
		goto ch
	}
	a1 = dE
ci:
	u = fL + int64(uint64(a1)>>6)&16320 + 592144
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	kP = *(*int64)(unsafe.Add(a, uint64(u)))
	fM = int64(uint64(a1) >> 12)
	if kP == fM {
		goto cj
	}
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+40)) >= 1<<48 {
		panic(oob{})
	}
	kR = *(*int64)(unsafe.Add(a, uint64(u)+32))
	if fM == kR {
		goto ck
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+136, fL, a1, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+146)) >= 1<<48 {
		panic(oob{})
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint64(b)+144)))
	if hr != 0 {
		kn = hr
		goto G
	}
	kT = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	p6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	kU = *(*int64)(unsafe.Add(a, uint64(b)+136))
	en = kT
	bO = p6
	ce = kU + a1&4095
Z:
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+1)) >= 1<<48 {
		panic(oob{})
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint64(ce))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = en + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bO)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bO)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bO)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bO)&255))) = uint8(p7)
	p8 = bO + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(p8)
	p9 = 4
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(p9)
	goto c
cl:
	fJ = *(*int64)(unsafe.Add(a, uint64(l1)))
	dD = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	p0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if p0 != 0 {
		goto cm
	}
	a0 = dD
cn:
	t = fJ + int64(uint64(a0)>>6)&16320 + 592144
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(t)))
	fK = int64(uint64(a0) >> 12)
	if kJ == fK {
		goto co
	}
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+40)) >= 1<<48 {
		panic(oob{})
	}
	kL = *(*int64)(unsafe.Add(a, uint64(t)+32))
	if fK == kL {
		goto cp
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+120, fJ, a0, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+130)) >= 1<<48 {
		panic(oob{})
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint64(b)+128)))
	if hq != 0 {
		ko = hq
		goto F
	}
	kN = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	p1 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	kO = *(*int64)(unsafe.Add(a, uint64(b)+120))
	em = kN
	bN = p1
	cd = kO + a0&4095
aa:
	if guarded && uint64(cd) >= m.MaxMem || !guarded && uint64(cd)|(m.MemSize.Load()-uint64(cd+1)) >= 1<<48 {
		panic(oob{})
	}
	p2 = int32(*(*uint8)(unsafe.Add(a, uint64(cd))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = em + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bN)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bN)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bN)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bN)&255))) = uint8(p2)
	p3 = bN + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(p3)
	p4 = 3
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(p4)
	goto c
cq:
	fH = *(*int64)(unsafe.Add(a, uint64(l1)))
	dC = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	pV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if pV != 0 {
		goto cr
	}
	aZ = dC
cs:
	s = fH + int64(uint64(aZ)>>6)&16320 + 592144
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	kD = *(*int64)(unsafe.Add(a, uint64(s)))
	fI = int64(uint64(aZ) >> 12)
	if kD == fI {
		goto ct
	}
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+40)) >= 1<<48 {
		panic(oob{})
	}
	kF = *(*int64)(unsafe.Add(a, uint64(s)+32))
	if fI == kF {
		goto cu
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+104, fH, aZ, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+114)) >= 1<<48 {
		panic(oob{})
	}
	hp = int32(*(*uint16)(unsafe.Add(a, uint64(b)+112)))
	if hp != 0 {
		kp = hp
		goto E
	}
	kH = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	pW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	kI = *(*int64)(unsafe.Add(a, uint64(b)+104))
	el = kH
	bM = pW
	cc = kI + aZ&4095
ab:
	if guarded && uint64(cc) >= m.MaxMem || !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+1)) >= 1<<48 {
		panic(oob{})
	}
	pX = int32(*(*uint8)(unsafe.Add(a, uint64(cc))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = el + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bM)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bM)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bM)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bM)&255))) = uint8(pX)
	pY = bM + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(pY)
	pZ = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(pZ)
	goto c
cv:
	fF = *(*int64)(unsafe.Add(a, uint64(l1)))
	dB = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	pR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if pR != 0 {
		goto cw
	}
	aY = dB
cx:
	r = fF + int64(uint64(aY)>>6)&16320 + 592144
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	kx = *(*int64)(unsafe.Add(a, uint64(r)))
	fG = int64(uint64(aY) >> 12)
	if kx == fG {
		goto cy
	}
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+40)) >= 1<<48 {
		panic(oob{})
	}
	kz = *(*int64)(unsafe.Add(a, uint64(r)+32))
	if fG == kz {
		goto cz
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+88, fF, aY, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+98)) >= 1<<48 {
		panic(oob{})
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint64(b)+96)))
	if hn != 0 {
		kq = hn
		goto D
	}
	kB = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	pS = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	kC = *(*int64)(unsafe.Add(a, uint64(b)+88))
	ek = kB
	bL = pS
	cb = kC + aY&4095
ac:
	if guarded && uint64(cb) >= m.MaxMem || !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+1)) >= 1<<48 {
		panic(oob{})
	}
	pT = int32(*(*uint8)(unsafe.Add(a, uint64(cb))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = ek + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bL)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bL)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bL)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bL)&255))) = uint8(pT)
	ho = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(ho)
	pU = bL + ho
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(pU)
	goto c
bq:
	fg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(fg) <= 14 {
		goto bH
	}
	kg = 6
	goto N
bp:
	ff = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(ff) <= 14 {
		goto bM
	}
	kh = 6
	goto M
bo:
	fe = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(fe) <= 14 {
		goto bR
	}
	ki = 6
	goto L
bn:
	fd = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(fd) <= 14 {
		goto bW
	}
	kj = 6
	goto K
bm:
	fc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(fc) <= 14 {
		goto b1
	}
	kk = 6
	goto J
bl:
	fb = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(fb) <= 14 {
		goto b6
	}
	kl = 6
	goto I
bk:
	fa = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(fa) <= 14 {
		goto cb
	}
	km = 6
	goto H
bj:
	e9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(e9) <= 14 {
		goto cg
	}
	kn = 6
	goto G
bi:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(e8) <= 14 {
		goto cl
	}
	ko = 6
	goto F
bh:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(e7) <= 14 {
		goto cq
	}
	kp = 6
	goto E
bf:
	e6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(e6) <= 14 {
		goto cv
	}
	kq = 6
	goto D
be:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(hm)
	goto a
ba:
	aX = fD & 4294967295
	goto bb
bc:
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+16)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int64)(unsafe.Add(a, uint64(q)+8))
	ca = kt + aX
	goto C
bd:
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+48)) >= 1<<48 {
		panic(oob{})
	}
	kv = *(*int64)(unsafe.Add(a, uint64(q)+40))
	ca = kv + aX
	goto C
cw:
	aY = dB & 4294967295
	goto cx
cy:
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+16)) >= 1<<48 {
		panic(oob{})
	}
	ky = *(*int64)(unsafe.Add(a, uint64(r)+8))
	ek = dB
	bL = e6
	cb = ky + aY
	goto ac
cz:
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+48)) >= 1<<48 {
		panic(oob{})
	}
	kA = *(*int64)(unsafe.Add(a, uint64(r)+40))
	ek = dB
	bL = e6
	cb = kA + aY
	goto ac
cr:
	aZ = dC & 4294967295
	goto cs
ct:
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+16)) >= 1<<48 {
		panic(oob{})
	}
	kE = *(*int64)(unsafe.Add(a, uint64(s)+8))
	el = dC
	bM = e7
	cc = kE + aZ
	goto ab
cu:
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+48)) >= 1<<48 {
		panic(oob{})
	}
	kG = *(*int64)(unsafe.Add(a, uint64(s)+40))
	el = dC
	bM = e7
	cc = kG + aZ
	goto ab
cm:
	a0 = dD & 4294967295
	goto cn
co:
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+16)) >= 1<<48 {
		panic(oob{})
	}
	kK = *(*int64)(unsafe.Add(a, uint64(t)+8))
	em = dD
	bN = e8
	cd = kK + a0
	goto aa
cp:
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+48)) >= 1<<48 {
		panic(oob{})
	}
	kM = *(*int64)(unsafe.Add(a, uint64(t)+40))
	em = dD
	bN = e8
	cd = kM + a0
	goto aa
ch:
	a1 = dE & 4294967295
	goto ci
cj:
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+16)) >= 1<<48 {
		panic(oob{})
	}
	kQ = *(*int64)(unsafe.Add(a, uint64(u)+8))
	en = dE
	bO = e9
	ce = kQ + a1
	goto Z
ck:
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+48)) >= 1<<48 {
		panic(oob{})
	}
	kS = *(*int64)(unsafe.Add(a, uint64(u)+40))
	en = dE
	bO = e9
	ce = kS + a1
	goto Z
cc:
	a2 = dF & 4294967295
	goto cd
ce:
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+16)) >= 1<<48 {
		panic(oob{})
	}
	kW = *(*int64)(unsafe.Add(a, uint64(v)+8))
	eo = dF
	bP = fa
	cf = kW + a2
	goto Y
cf:
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+48)) >= 1<<48 {
		panic(oob{})
	}
	kY = *(*int64)(unsafe.Add(a, uint64(v)+40))
	eo = dF
	bP = fa
	cf = kY + a2
	goto Y
b7:
	a3 = dG & 4294967295
	goto b8
b9:
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+16)) >= 1<<48 {
		panic(oob{})
	}
	k2 = *(*int64)(unsafe.Add(a, uint64(w)+8))
	ep = dG
	bQ = fb
	cg = k2 + a3
	goto X
ca:
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+48)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(w)+40))
	ep = dG
	bQ = fb
	cg = k4 + a3
	goto X
b2:
	a4 = dH & 4294967295
	goto b3
b4:
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+16)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, uint64(x)+8))
	eq = dH
	bR = fc
	ch = k8 + a4
	goto W
b5:
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+48)) >= 1<<48 {
		panic(oob{})
	}
	la = *(*int64)(unsafe.Add(a, uint64(x)+40))
	eq = dH
	bR = fc
	ch = la + a4
	goto W
bX:
	a5 = dI & 4294967295
	goto bY
bZ:
	if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+16)) >= 1<<48 {
		panic(oob{})
	}
	le = *(*int64)(unsafe.Add(a, uint64(y)+8))
	er = dI
	bS = fd
	ci = le + a5
	goto V
b0:
	if !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+48)) >= 1<<48 {
		panic(oob{})
	}
	lg = *(*int64)(unsafe.Add(a, uint64(y)+40))
	er = dI
	bS = fd
	ci = lg + a5
	goto V
bS:
	a6 = dJ & 4294967295
	goto bT
bU:
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+16)) >= 1<<48 {
		panic(oob{})
	}
	lk = *(*int64)(unsafe.Add(a, uint64(z)+8))
	es = dJ
	bT = fe
	cj = lk + a6
	goto U
bV:
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+48)) >= 1<<48 {
		panic(oob{})
	}
	lm = *(*int64)(unsafe.Add(a, uint64(z)+40))
	es = dJ
	bT = fe
	cj = lm + a6
	goto U
bN:
	a7 = dK & 4294967295
	goto bO
bP:
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+16)) >= 1<<48 {
		panic(oob{})
	}
	lq = *(*int64)(unsafe.Add(a, uint64(A)+8))
	et = dK
	bU = ff
	ck = lq + a7
	goto T
bQ:
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+48)) >= 1<<48 {
		panic(oob{})
	}
	ls = *(*int64)(unsafe.Add(a, uint64(A)+40))
	et = dK
	bU = ff
	ck = ls + a7
	goto T
bI:
	a8 = dL & 4294967295
	goto bJ
bK:
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+16)) >= 1<<48 {
		panic(oob{})
	}
	lw = *(*int64)(unsafe.Add(a, uint64(B)+8))
	eu = dL
	bV = fg
	cl = lw + a8
	goto S
bL:
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+48)) >= 1<<48 {
		panic(oob{})
	}
	ly = *(*int64)(unsafe.Add(a, uint64(B)+40))
	eu = dL
	bV = fg
	cl = ly + a8
	goto S
bC:
	kb = 6
	goto P
bD:
	a9 = dM & 4294967295
	goto bE
bF:
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+16)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int64)(unsafe.Add(a, uint64(C)+8))
	ev = dM
	bW = cZ
	cm = lC + a9
	goto R
bG:
	if !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+48)) >= 1<<48 {
		panic(oob{})
	}
	lE = *(*int64)(unsafe.Add(a, uint64(C)+40))
	ev = dM
	bW = cZ
	cm = lE + a9
	goto R
bu:
	ba = dN & 4294967295
	goto bv
bw:
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	lI = *(*int64)(unsafe.Add(a, uint64(D)+8))
	ew = dN
	aQ = cZ
	cn = lI + ba
	goto Q
bx:
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+48)) >= 1<<48 {
		panic(oob{})
	}
	lK = *(*int64)(unsafe.Add(a, uint64(D)+40))
	ew = dN
	aQ = cZ
	cn = lK + ba
	goto Q
ad:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(ka)
	goto a
ae:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(j9)
	goto a
af:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(j8)
	goto a
j:
	*(*uint8)(unsafe.Add(a, uint64(b)+49)) = uint8(de)
	h4 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+31)))
	if h4 != 0 {
		goto cA
	}
	h5 = 32
cB:
	if h4 != 0 {
		goto cC
	}
	h6 = 64
cD:
	if l2&1 != 0 {
		goto cE
	}
	h7 = h6
cF:
	*(*uint8)(unsafe.Add(a, uint64(b)+46)) = uint8(h7)
	rp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+36)))
	if rp != 0 {
		goto cG
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+47)))
	h8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+50)))
	h9 = 30
	if h8<<(uint(h9)%32)>>(uint(h9)%32) < 0 {
		goto cH
	}
	if base.I32_wrap_i64(base.I64_extend_i32_u(h8)&3)-1 != 0 {
		goto cI
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	id = base.I32_extend8_s(ic)
	if (c3|base.B2i32(-113 < id))&1 == 0 {
		goto cJ
	}
	ie = ic&255 - 160
	if int32(1)<<(uint(ie)%32)&771 != 0 {
		goto cK
	}
	ig = 0
cL:
	if ig != 0 {
		goto ag
	}
	if id < -112 {
		goto ag
	}
cM:
	if c3&1 != 0 {
		goto n
	}
cN:
	ry = int32(*(*uint8)(unsafe.Add(a, uint64(b)+28)))
	if ry == 0 {
		goto n
	}
	rz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+29)))
	if rz&8 == 0 {
		goto n
	}
	aD = 64
e:
	*(*uint8)(unsafe.Add(a, uint64(b)+45)) = uint8(aD)
	in = int32(*(*uint8)(unsafe.Add(a, uint64(b)+50)))
	rH = int32(*(*uint8)(unsafe.Add(a, uint64(b)+36)))
	if rH != 0 {
		goto cO
	}
	b2 = 1
	switch base.I32_wrap_i64(base.I64_extend_i32_u(in)&3) - b2 {
	case 0:
		goto cP
	case 1, 2:
		aT = b2
		goto f
	default:
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	it = aS - 192
	if uint32(it) <= 63 {
		goto cQ
	}
cR:
	iu = aS - 98
	if int32(1)<<(uint(iu)%32)&643 != 0 {
		goto cS
	}
	iv = 0
cT:
	if iv != 0 {
		aT = b2
		goto f
	}
	iw = aS & 252
	fu = base.B2i32(iw == 208) | (base.B2i32(iw == 8) | base.B2i32(aS&244 == 16) | base.B2i32(uint32(aS) < 4) | base.B2i32(aS&228 == 32) | base.B2i32(base.I32_extend8_s(aS) < -112)) | base.B2i32(aS&248 == 216)
ah:
	if fu&1 == 0 {
		goto i
	}
	rJ = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+26)) = uint8(rJ)
	fv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if 14 < uint32(fv) {
		j7 = 6
		goto ai
	}
	gn = *(*int64)(unsafe.Add(a, uint64(l1)))
	dQ = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	rK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if rK != 0 {
		goto cU
	}
	bk = dQ
cV:
	N = gn + int64(uint64(bk)>>6)&16320 + 592144
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	mB = *(*int64)(unsafe.Add(a, uint64(N)))
	gp = int64(uint64(bk) >> 12)
	if mB == gp {
		goto cW
	}
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+40)) >= 1<<48 {
		panic(oob{})
	}
	mD = *(*int64)(unsafe.Add(a, uint64(N)+32))
	if gp == mD {
		goto cX
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+424, gn, bk, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+434)) >= 1<<48 {
		panic(oob{})
	}
	ix = int32(*(*uint16)(unsafe.Add(a, uint64(b)+432)))
	if ix != 0 {
		j7 = ix
		goto ai
	}
	mF = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	rL = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	mG = *(*int64)(unsafe.Add(a, uint64(b)+424))
	eE = mF
	az = rL
	cw = mG + bk&4095
aj:
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+1)) >= 1<<48 {
		panic(oob{})
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint64(cw))))
	O = eE + 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = O
	if guarded && uint64(d+base.I64_extend_i32_u(az)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(az)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(az)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(az)&255))) = uint8(ei)
	*(*uint8)(unsafe.Add(a, uint64(b)+48)) = uint8(ei)
	b3 = az + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(b3)
	b4 = int32(uint32(ei) >> 6)
	if b4 == 3 {
		goto i
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+50)))
	if rM&3 == 1 {
		goto cY
	}
cZ:
	fw = ei & 7
	rO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+46)))
	if rO == 16 {
		goto c0
	}
	if fw != 4 {
		goto c1
	}
	rW = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+27)) = uint8(rW)
	if uint32(az&255) <= 13 {
		goto c2
	}
	iL = 6
c3:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iL)
	goto a
ak:
	if 14 < uint32(ef&255) {
		j8 = 6
		goto af
	}
	gl = *(*int64)(unsafe.Add(a, uint64(l1)))
	rm = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if rm != 0 {
		goto c4
	}
	bj = c5
c5:
	L = gl + int64(uint64(bj)>>6)&16320 + 592144
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	mv = *(*int64)(unsafe.Add(a, uint64(L)))
	gm = int64(uint64(bj) >> 12)
	if mv == gm {
		goto c6
	}
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+40)) >= 1<<48 {
		panic(oob{})
	}
	mx = *(*int64)(unsafe.Add(a, uint64(L)+32))
	if gm == mx {
		goto c7
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+360, gl, bj, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+370)) >= 1<<48 {
		panic(oob{})
	}
	h2 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+368)))
	if h2 != 0 {
		j8 = h2
		goto af
	}
	mz = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	rn = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	mA = *(*int64)(unsafe.Add(a, uint64(b)+360))
	eD = mz
	b1 = rn
	cv = mA + bj&4095
al:
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+1)) >= 1<<48 {
		panic(oob{})
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint64(cv))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eD + 1
	if guarded && uint64(d+base.I64_extend_i32_u(b1)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(b1)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(b1)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(b1)&255))) = uint8(h3)
	ro = b1 + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(ro)
	de = h3
	goto j
am:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(h1)
	goto a
c8:
	gi = *(*int64)(unsafe.Add(a, uint64(l1)))
	dP = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	rg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if rg != 0 {
		goto c9
	}
	bi = dP
da:
	K = gi + int64(uint64(bi)>>6)&16320 + 592144
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	mp = *(*int64)(unsafe.Add(a, uint64(K)))
	gj = int64(uint64(bi) >> 12)
	if mp == gj {
		goto db
	}
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+40)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int64)(unsafe.Add(a, uint64(K)+32))
	if gj == mr {
		goto dc
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+312, gi, bi, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+322)) >= 1<<48 {
		panic(oob{})
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint64(b)+320)))
	if hV != 0 {
		h1 = hV
		goto am
	}
	mt = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	rh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	mu = *(*int64)(unsafe.Add(a, uint64(b)+312))
	eC = mt
	b0 = rh
	cu = mu + bi&4095
an:
	if guarded && uint64(cu) >= m.MaxMem || !guarded && uint64(cu)|(m.MemSize.Load()-uint64(cu+1)) >= 1<<48 {
		panic(oob{})
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint64(cu))))
	gk = eC + 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = gk
	if guarded && uint64(d+base.I64_extend_i32_u(b0)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(b0)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(b0)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(b0)&255))) = uint8(c2)
	fp = 0
	*(*uint16)(unsafe.Add(a, uint64(b)+43)) = uint16(fp)
	*(*uint8)(unsafe.Add(a, uint64(b)+38)) = uint8(fp)
	ee = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+50)) = uint8(ee)
	hW = b0 + ee
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(hW)
	hX = 3
	ri = c2 & hX
	*(*uint8)(unsafe.Add(a, uint64(b)+39)) = uint8(ri)
	hY = 120
	*(*uint8)(unsafe.Add(a, uint64(b)+41)) = uint8(base.B2i32(c2&hY == hY))
	rj = int32(uint32(c2)>>2) & ee
	*(*uint8)(unsafe.Add(a, uint64(b)+25)) = uint8(rj)
	hZ = -1
	rk = (l2 ^ hZ) & base.B2i32(fp <= base.I32_extend8_s(c2))
	*(*uint8)(unsafe.Add(a, uint64(b)+42)) = uint8(rk)
	if l2&ee != 0 {
		goto dd
	}
	h0 = 15
de:
	rl = int32(uint32(c2^hZ)>>(uint(hX)%32)) & h0
	*(*uint8)(unsafe.Add(a, uint64(b)+40)) = uint8(rl)
	c5 = gk
	ef = hW
	goto ak
ao:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(hU)
	goto a
df:
	gg = *(*int64)(unsafe.Add(a, uint64(l1)))
	rd = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if rd != 0 {
		goto dg
	}
	bh = aA
dh:
	J = gg + int64(uint64(bh)>>6)&16320 + 592144
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	mj = *(*int64)(unsafe.Add(a, uint64(J)))
	gh = int64(uint64(bh) >> 12)
	if mj == gh {
		goto di
	}
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+40)) >= 1<<48 {
		panic(oob{})
	}
	ml = *(*int64)(unsafe.Add(a, uint64(J)+32))
	if gh == ml {
		goto dj
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+408, gg, bh, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+418)) >= 1<<48 {
		panic(oob{})
	}
	hS = int32(*(*uint16)(unsafe.Add(a, uint64(b)+416)))
	if hS != 0 {
		hU = hS
		goto ao
	}
	mn = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	re = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	mo = *(*int64)(unsafe.Add(a, uint64(b)+408))
	eB = mn
	bZ = re
	ct = mo + bh&4095
ap:
	if guarded && uint64(ct) >= m.MaxMem || !guarded && uint64(ct)|(m.MemSize.Load()-uint64(ct+1)) >= 1<<48 {
		panic(oob{})
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint64(ct))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eB + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bZ)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bZ)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bZ)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bZ)&255))) = uint8(hT)
	rf = bZ + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(rf)
	de = hT
	goto j
aq:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(hR)
	goto a
ar:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(hQ)
	goto a
dk:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(hG)
	goto a
dl:
	gc = *(*int64)(unsafe.Add(a, uint64(l1)))
	q5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if q5 != 0 {
		goto dm
	}
	bf = bb
dn:
	H = gc + int64(uint64(bf)>>6)&16320 + 592144
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+8)) >= 1<<48 {
		panic(oob{})
	}
	l7 = *(*int64)(unsafe.Add(a, uint64(H)))
	gd = int64(uint64(bf) >> 12)
	if l7 == gd {
		goto do
	}
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+40)) >= 1<<48 {
		panic(oob{})
	}
	l9 = *(*int64)(unsafe.Add(a, uint64(H)+32))
	if gd == l9 {
		goto dp
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+376, gc, bf, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+386)) >= 1<<48 {
		panic(oob{})
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint64(b)+384)))
	if hN != 0 {
		ka = hN
		goto ad
	}
	mb = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	mc = *(*int64)(unsafe.Add(a, uint64(b)+376))
	ez = mb
	aC = q6
	cr = mc + bf&4095
as:
	if guarded && uint64(cr) >= m.MaxMem || !guarded && uint64(cr)|(m.MemSize.Load()-uint64(cr+1)) >= 1<<48 {
		panic(oob{})
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint64(cr))))
	aA = ez + 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = aA
	if guarded && uint64(d+base.I64_extend_i32_u(aC)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(aC)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(aC)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(aC)&255))) = uint8(fo)
	dd = aC + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(dd)
	switch fo - 56 {
	case 0:
		goto dq
	default:
	case 2:
		goto dr
	}
	rb = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+50)) = uint8(rb)
	de = fo
	goto j
at:
	q4 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+50)) = uint8(q4)
	de = db
	goto j
by:
	if db != 15 {
		goto at
	}
	if uint32(aQ&255) <= 13 {
		goto dl
	}
	ka = 6
	goto ad
bz:
	f5 = *(*int64)(unsafe.Add(a, uint64(l1)))
	qL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qL != 0 {
		goto ds
	}
	bc = bb
dt:
	E = f5 + int64(uint64(bc)>>6)&16320 + 592144
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+8)) >= 1<<48 {
		panic(oob{})
	}
	lN = *(*int64)(unsafe.Add(a, uint64(E)))
	f6 = int64(uint64(bc) >> 12)
	if lN == f6 {
		goto du
	}
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+40)) >= 1<<48 {
		panic(oob{})
	}
	lP = *(*int64)(unsafe.Add(a, uint64(E)+32))
	if f6 == lP {
		goto dv
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+296, f5, bc, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+306)) >= 1<<48 {
		panic(oob{})
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint64(b)+304)))
	if hG != 0 {
		goto dk
	}
	lR = *(*int64)(unsafe.Add(a, uint64(b)+296))
	co = lR + bc&4095
au:
	if guarded && uint64(co) >= m.MaxMem || !guarded && uint64(co)|(m.MemSize.Load()-uint64(co+1)) >= 1<<48 {
		panic(oob{})
	}
	qM = int32(*(*uint8)(unsafe.Add(a, uint64(co))))
	if uint32(qM) < 192 {
		goto at
	}
	goto bA
ds:
	bc = bb & 4294967295
	goto dt
du:
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+16)) >= 1<<48 {
		panic(oob{})
	}
	lO = *(*int64)(unsafe.Add(a, uint64(E)+8))
	co = lO + bc
	goto au
dv:
	if !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+48)) >= 1<<48 {
		panic(oob{})
	}
	lQ = *(*int64)(unsafe.Add(a, uint64(E)+40))
	co = lQ + bc
	goto au
bB:
	qS = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+36)) = uint8(qS)
	c0 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if db != 197 {
		goto dw
	}
	if uint32(c0&255) <= 14 {
		goto c8
	}
	h1 = 6
	goto am
dx:
	f7 = *(*int64)(unsafe.Add(a, uint64(l1)))
	dO = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qT != 0 {
		goto dy
	}
	bd = dO
dz:
	F = f7 + int64(uint64(bd)>>6)&16320 + 592144
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	lS = *(*int64)(unsafe.Add(a, uint64(F)))
	f8 = int64(uint64(bd) >> 12)
	if lS == f8 {
		goto dA
	}
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+40)) >= 1<<48 {
		panic(oob{})
	}
	lU = *(*int64)(unsafe.Add(a, uint64(F)+32))
	if f8 == lU {
		goto dB
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+328, f7, bd, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+338)) >= 1<<48 {
		panic(oob{})
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint64(b)+336)))
	if hH != 0 {
		j9 = hH
		goto ae
	}
	lW = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qU = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	lX = *(*int64)(unsafe.Add(a, uint64(b)+328))
	ex = lW
	aR = qU
	cp = lX + bd&4095
av:
	if guarded && uint64(cp) >= m.MaxMem || !guarded && uint64(cp)|(m.MemSize.Load()-uint64(cp+1)) >= 1<<48 {
		panic(oob{})
	}
	dc = int32(*(*int8)(unsafe.Add(a, uint64(cp))))
	c4 = ex + 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = c4
	if guarded && uint64(d+base.I64_extend_i32_u(aR)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(aR)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(aR)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(aR)&255))) = uint8(dc)
	fi = aR + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(fi)
	if 13 < uint32(aR&255) {
		hQ = 6
		goto ar
	}
	f9 = *(*int64)(unsafe.Add(a, uint64(l1)))
	qV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if qV != 0 {
		goto dC
	}
	be = c4
dD:
	G = f9 + int64(uint64(be)>>6)&16320 + 592144
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	lY = *(*int64)(unsafe.Add(a, uint64(G)))
	ga = int64(uint64(be) >> 12)
	if lY == ga {
		goto dE
	}
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+40)) >= 1<<48 {
		panic(oob{})
	}
	l3 = *(*int64)(unsafe.Add(a, uint64(G)+32))
	if ga == l3 {
		goto dF
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+344, f9, be, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+354)) >= 1<<48 {
		panic(oob{})
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint64(b)+352)))
	if hI != 0 {
		hQ = hI
		goto ar
	}
	l5 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	qW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	l6 = *(*int64)(unsafe.Add(a, uint64(b)+344))
	ey = l5
	bX = qW
	cq = l6 + be&4095
aw:
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+1)) >= 1<<48 {
		panic(oob{})
	}
	c1 = int32(*(*int8)(unsafe.Add(a, uint64(cq))))
	gb = ey + 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = gb
	if guarded && uint64(d+base.I64_extend_i32_u(bX)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bX)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bX)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bX)&255))) = uint8(c1)
	fj = 1
	hJ = bX + fj
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(hJ)
	fk = l2 ^ fj
	fl = 0
	qX = fk & base.B2i32(dc&32 == fl)
	*(*uint8)(unsafe.Add(a, uint64(b)+44)) = uint8(qX)
	qY = fk & base.B2i32(dc&64 == fl)
	*(*uint8)(unsafe.Add(a, uint64(b)+43)) = uint8(qY)
	qZ = fk & base.B2i32(fl <= base.I32_extend8_s(dc))
	*(*uint8)(unsafe.Add(a, uint64(b)+42)) = uint8(qZ)
	hK = dc&31 - fj
	if uint32(hK) <= 2 {
		goto dG
	}
	base.MemoryCopy64(m, l0, int64(1033592), int64(80))
	goto a
dw:
	if uint32(c0&255) <= 14 {
		goto dx
	}
	j9 = 6
	goto ae
dy:
	bd = dO & 4294967295
	goto dz
dA:
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+16)) >= 1<<48 {
		panic(oob{})
	}
	lT = *(*int64)(unsafe.Add(a, uint64(F)+8))
	ex = dO
	aR = c0
	cp = lT + bd
	goto av
dB:
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+48)) >= 1<<48 {
		panic(oob{})
	}
	lV = *(*int64)(unsafe.Add(a, uint64(F)+40))
	ex = dO
	aR = c0
	cp = lV + bd
	goto av
dC:
	be = c4 & 4294967295
	goto dD
dE:
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
		panic(oob{})
	}
	lZ = *(*int64)(unsafe.Add(a, uint64(G)+8))
	ey = c4
	bX = fi
	cq = lZ + be
	goto aw
dF:
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+48)) >= 1<<48 {
		panic(oob{})
	}
	l4 = *(*int64)(unsafe.Add(a, uint64(G)+40))
	ey = c4
	bX = fi
	cq = l4 + be
	goto aw
dG:
	*(*uint8)(unsafe.Add(a, uint64(b)+38)) = uint8(base.B2i32(c1 < 0))
	fm = 3
	q0 = c1 & fm
	*(*uint8)(unsafe.Add(a, uint64(b)+39)) = uint8(q0)
	hL = 120
	*(*uint8)(unsafe.Add(a, uint64(b)+41)) = uint8(base.B2i32(c1&hL == hL))
	fn = 1
	q1 = (hK + fn) & fm
	*(*uint8)(unsafe.Add(a, uint64(b)+50)) = uint8(q1)
	q2 = int32(uint32(c1)>>2) & fn
	*(*uint8)(unsafe.Add(a, uint64(b)+25)) = uint8(q2)
	if l2&fn != 0 {
		goto dH
	}
	hM = 15
dI:
	q3 = int32(uint32(c1^-1)>>(uint(fm)%32)) & hM
	*(*uint8)(unsafe.Add(a, uint64(b)+40)) = uint8(q3)
	c5 = gb
	ef = hJ
	goto ak
dH:
	hM = 7
	goto dI
dm:
	bf = bb & 4294967295
	goto dn
do:
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+16)) >= 1<<48 {
		panic(oob{})
	}
	l8 = *(*int64)(unsafe.Add(a, uint64(H)+8))
	ez = bb
	aC = fh
	cr = l8 + bf
	goto as
dp:
	if !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+48)) >= 1<<48 {
		panic(oob{})
	}
	ma = *(*int64)(unsafe.Add(a, uint64(H)+40))
	ez = bb
	aC = fh
	cr = ma + bf
	goto as
dr:
	rc = 3
	*(*uint8)(unsafe.Add(a, uint64(b)+50)) = uint8(rc)
	if uint32(aC&255) <= 13 {
		goto df
	}
	hU = 6
	goto ao
dq:
	q7 = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+50)) = uint8(q7)
	if 13 < uint32(aC&255) {
		hR = 6
		goto aq
	}
	ge = *(*int64)(unsafe.Add(a, uint64(l1)))
	q8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if q8 != 0 {
		goto dJ
	}
	bg = aA
dK:
	I = ge + int64(uint64(bg)>>6)&16320 + 592144
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	md = *(*int64)(unsafe.Add(a, uint64(I)))
	gf = int64(uint64(bg) >> 12)
	if md == gf {
		goto dL
	}
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+40)) >= 1<<48 {
		panic(oob{})
	}
	mf = *(*int64)(unsafe.Add(a, uint64(I)+32))
	if gf == mf {
		goto dM
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+392, ge, bg, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+402)) >= 1<<48 {
		panic(oob{})
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint64(b)+400)))
	if hO != 0 {
		hR = hO
		goto aq
	}
	mh = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	q9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	mi = *(*int64)(unsafe.Add(a, uint64(b)+392))
	eA = mh
	bY = q9
	cs = mi + bg&4095
ax:
	if guarded && uint64(cs) >= m.MaxMem || !guarded && uint64(cs)|(m.MemSize.Load()-uint64(cs+1)) >= 1<<48 {
		panic(oob{})
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint64(cs))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eA + 1
	if guarded && uint64(d+base.I64_extend_i32_u(bY)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(bY)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(bY)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(bY)&255))) = uint8(hP)
	ra = bY + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(ra)
	de = hP
	goto j
dJ:
	bg = aA & 4294967295
	goto dK
dL:
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+16)) >= 1<<48 {
		panic(oob{})
	}
	me = *(*int64)(unsafe.Add(a, uint64(I)+8))
	eA = aA
	bY = dd
	cs = me + bg
	goto ax
dM:
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+48)) >= 1<<48 {
		panic(oob{})
	}
	mg = *(*int64)(unsafe.Add(a, uint64(I)+40))
	eA = aA
	bY = dd
	cs = mg + bg
	goto ax
dg:
	bh = aA & 4294967295
	goto dh
di:
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+16)) >= 1<<48 {
		panic(oob{})
	}
	mk = *(*int64)(unsafe.Add(a, uint64(J)+8))
	eB = aA
	bZ = dd
	ct = mk + bh
	goto ap
dj:
	if !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+48)) >= 1<<48 {
		panic(oob{})
	}
	mm = *(*int64)(unsafe.Add(a, uint64(J)+40))
	eB = aA
	bZ = dd
	ct = mm + bh
	goto ap
c9:
	bi = dP & 4294967295
	goto da
db:
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	mq = *(*int64)(unsafe.Add(a, uint64(K)+8))
	eC = dP
	b0 = c0
	cu = mq + bi
	goto an
dc:
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+48)) >= 1<<48 {
		panic(oob{})
	}
	ms = *(*int64)(unsafe.Add(a, uint64(K)+40))
	eC = dP
	b0 = c0
	cu = ms + bi
	goto an
dd:
	h0 = 7
	goto de
c4:
	bj = c5 & 4294967295
	goto c5
c6:
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+16)) >= 1<<48 {
		panic(oob{})
	}
	mw = *(*int64)(unsafe.Add(a, uint64(L)+8))
	eD = c5
	b1 = ef
	cv = mw + bj
	goto al
c7:
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+48)) >= 1<<48 {
		panic(oob{})
	}
	my = *(*int64)(unsafe.Add(a, uint64(L)+40))
	eD = c5
	b1 = ef
	cv = my + bj
	goto al
cA:
	h5 = 16
	goto cB
cC:
	h6 = 32
	goto cD
cE:
	h7 = h5
	goto cF
o:
	aD = eh
	goto e
k:
	if c3&1 != 0 {
		goto dN
	}
	rB = int32(*(*uint8)(unsafe.Add(a, uint64(b)+47)))
	if rB&1 != 0 {
		goto dO
	}
	rC = int32(*(*uint8)(unsafe.Add(a, uint64(b)+36)))
	if rC&1 == 0 {
		goto dP
	}
	il = 64
	rF = int32(*(*uint8)(unsafe.Add(a, uint64(b)+38)))
	if rF&1 != 0 {
		eh = il
		goto o
	}
	dg = il
p:
	rG = int32(*(*uint8)(unsafe.Add(a, uint64(b)+30)))
	if rG != 0 {
		goto dQ
	}
	im = dg
dR:
	aD = im
	goto e
n:
	rA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+30)))
	if rA != 0 {
		goto dS
	}
	ik = 32
dT:
	aD = ik
	goto e
ay:
	ij = fq - 232
	if base.B2i32(uint32(ij) <= 3)&base.B2i32(ij != 2) != 0 {
		goto k
	}
	switch fq - 104 {
	case 0, 2:
		goto k
	default:
	}
	if eg&240 == 80 {
		goto k
	}
	if eg&252 == 224 {
		goto k
	}
	goto cM
ag:
	if c3&1 != 0 {
		goto dU
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint64(b)+47)))
	if rs&1 != 0 {
		goto dV
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint64(b)+36)))
	if rt&1 == 0 {
		goto dW
	}
	ih = 64
	rw = int32(*(*uint8)(unsafe.Add(a, uint64(b)+38)))
	if rw&1 != 0 {
		eh = ih
		goto o
	}
	df = ih
q:
	rx = int32(*(*uint8)(unsafe.Add(a, uint64(b)+30)))
	if rx != 0 {
		goto dX
	}
	ii = df
dY:
	aD = ii
	goto e
dZ:
	if int64(1)<<(uint(base.I64_extend_i32_u(ib))%64)&6755399441080321 == 0 {
		goto ay
	}
	goto k
cH:
	if c3&1 == 0 {
		goto cN
	}
	goto n
cI:
	eg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	if (c3|base.B2i32(eg&254 != 232))&1 == 0 {
		goto d0
	}
	fq = eg & 255
	ib = fq - 143
	if uint32(ib) <= 52 {
		goto dZ
	}
	goto ay
d1:
	rr = int32(*(*uint8)(unsafe.Add(a, uint64(b)+38)))
	if rr&1 != 0 {
		goto d2
	}
	ia = 32
d3:
	aD = ia
	goto e
cG:
	rq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+47)))
	if rq == 0 {
		goto d1
	}
	aD = 32
	goto e
d2:
	ia = 64
	goto d3
d0:
	aD = 64
	goto e
cJ:
	aD = 64
	goto e
cK:
	ig = base.B2i32(uint32(ie) <= 9)
	goto cL
dU:
	df = 32
	goto q
dV:
	df = 64
	goto q
dW:
	fr = 64
	ru = int32(*(*uint8)(unsafe.Add(a, uint64(b)+28)))
	if ru&1 == 0 {
		df = fr
		goto q
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+29)))
	if rv&8 == 0 {
		df = fr
		goto q
	}
	eh = fr
	goto o
dX:
	ii = 16
	goto dY
dS:
	ik = 16
	goto dT
dN:
	dg = 32
	goto p
dO:
	dg = 64
	goto p
dP:
	fs = 64
	rD = int32(*(*uint8)(unsafe.Add(a, uint64(b)+28)))
	if rD&1 == 0 {
		dg = fs
		goto p
	}
	rE = int32(*(*uint8)(unsafe.Add(a, uint64(b)+29)))
	if rE&8 == 0 {
		dg = fs
		goto p
	}
	eh = fs
	goto o
dQ:
	im = 16
	goto dR
ai:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(j7)
	goto a
i:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+50)))
	sf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+36)))
	if sf != 0 {
		goto d4
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(iZ)&3) - 1 {
	case 0:
		goto d5
	case 1:
		aV = 0
		goto g
	case 2:
		goto l
	default:
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	switch i2 - 4 {
	case 0, 8, 16, 24, 32, 40, 48, 56, 102, 103, 124, 126, 127, 164, 188, 189, 194, 201, 208, 209, 231:
		goto l
	case 1, 9, 17, 25, 33, 41, 49, 57, 100, 101, 125, 165, 195, 228, 229:
		goto d6
	default:
	case 150, 230:
		goto d7
	case 190, 198:
		goto d8
	case 196:
		aV = 7
		goto g
	case 242:
		goto d9
	case 243:
		goto ea
	}
	fz = base.I32_extend8_s(i2)
	if 111 < fz {
		goto l
	}
	i5 = fz & 248
	switch i5 - 176 {
	case 0:
		goto l
	case 1, 2, 3, 4, 5, 6, 7:
		goto eb
	case 8:
		aV = 5
		goto g
	default:
	}
	if i5 == 224 {
		goto l
	}
eb:
	if fz&-4 == -96 {
		goto ec
	}
	i6 = 0
ed:
	aE = i6
h:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(aE)&15) - 1 {
	case 0:
		goto ee
	case 1:
		goto ef
	case 2:
		goto eg
	case 3:
		goto eh
	case 4:
		goto ei
	case 5:
		goto ej
	case 6:
		goto ek
	case 7:
		goto el
	default:
	}
b:
	tm = int32(*(*uint8)(unsafe.Add(a, uint64(b)+47)))
	if tm == 0 {
		goto r
	}
	tn = int32(*(*uint8)(unsafe.Add(a, uint64(b)+36)))
	if tn&1 == 0 {
		goto r
	}
	to = int32(*(*uint8)(unsafe.Add(a, uint64(b)+50)))
	j6 = 3
	if to&j6 != j6 {
		goto r
	}
	tp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	if 3 <= uint32((tp-74)&255) {
		goto r
	}
	pO = *(*int64)(unsafe.Add(a, uint64(b)+16))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = pO & 127
r:
	tq = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(tq)
	base.MemoryCopy64(m, l0, b, int64(72))
	goto a
f:
	fu = aT
	goto ah
cO:
	io = 1
	if in&3 != io {
		aT = io
		goto f
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	fu = base.B2i32(rI != 119)
	goto ah
cP:
	ap = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	ip = ap - 163
	if int32(1)<<(uint(ip)%32)&7943 != 0 {
		goto em
	}
	iq = 0
en:
	if iq != 0 {
		aT = b2
		goto f
	}
	switch ap - 56 {
	case 0, 2:
		aT = b2
		goto f
	case 1:
		goto eo
	default:
	}
	if ap == 13 {
		aT = b2
		goto f
	}
eo:
	ft = ap & 240
	ir = 80
	is = 255
	aT = base.B2i32(ft == 144) | (base.B2i32(ft == 16) | base.B2i32(ap&252 == 32) | base.B2i32(uint32(ap) < 4) | base.B2i32(ap&248 == 40) | base.B2i32(ft == 64) | base.B2i32(uint32((ap-ir)&is) < 39) | base.B2i32(119 < base.I32_extend8_s(ap))) | base.B2i32(uint32((ap+ir)&is) < 24) | base.B2i32(207 < uint32(ap))
	goto f
em:
	iq = base.B2i32(uint32(ip) <= 12)
	goto en
cQ:
	if int64(1)<<(uint(base.I64_extend_i32_u(it))%64)&-4557642822898941709 != 0 {
		aT = b2
		goto f
	}
	goto cR
cS:
	iv = base.B2i32(uint32(iu) <= 9)
	goto cT
cU:
	bk = dQ & 4294967295
	goto cV
cW:
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int64)(unsafe.Add(a, uint64(N)+8))
	eE = dQ
	az = fv
	cw = mC + bk
	goto aj
cX:
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+48)) >= 1<<48 {
		panic(oob{})
	}
	mE = *(*int64)(unsafe.Add(a, uint64(N)+40))
	eE = dQ
	az = fv
	cw = mE + bk
	goto aj
cY:
	rN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	if 251 < uint32((rN-36)&255) {
		goto i
	}
	goto cZ
d:
	*(*int64)(unsafe.Add(a, uint64(b))) = aB
	goto i
ep:
	nA = int64(*(*int16)(unsafe.Add(a, uint64(b)+444)))
	aB = nA
	goto d
eq:
	if 13 < uint32(az&255) {
		iY = 6
		goto az
	}
	gE = *(*int64)(unsafe.Add(a, uint64(l1)))
	sc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sc != 0 {
		goto er
	}
	bs = O
es:
	W = gE + int64(uint64(bs)>>6)&16320 + 592144
	if guarded && uint64(W) >= m.MaxMem || !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+8)) >= 1<<48 {
		panic(oob{})
	}
	nu = *(*int64)(unsafe.Add(a, uint64(W)))
	gF = int64(uint64(bs) >> 12)
	if nu == gF {
		goto et
	}
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+40)) >= 1<<48 {
		panic(oob{})
	}
	nw = *(*int64)(unsafe.Add(a, uint64(W)+32))
	if gF == nw {
		goto eu
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+448, gE, bs, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+458)) >= 1<<48 {
		panic(oob{})
	}
	iW = int32(*(*uint16)(unsafe.Add(a, uint64(b)+456)))
	if iW != 0 {
		iY = iW
		goto az
	}
	ny = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sd = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	nz = *(*int64)(unsafe.Add(a, uint64(b)+448))
	eM = ny
	b7 = sd
	cE = nz + bs&4095
aA:
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+1)) >= 1<<48 {
		panic(oob{})
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint64(cE))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eM + 1
	if guarded && uint64(d+base.I64_extend_i32_u(b7)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(b7)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(b7)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(b7)&255))) = uint8(iX)
	se = b7 + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(se)
	aB = base.I64_extend8_s(base.I64_extend_i32_u(iX))
	goto d
ev:
	ar = b + 468
	ng = m.G0
	h = ng - 16
	m.G0 = h
	r5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(r5) <= 13 {
		goto ew
	}
	if !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ar))) = 393216
aB:
	m.G0 = h + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+472)) >= 1<<48 {
		panic(oob{})
	}
	iV = int32(*(*uint16)(unsafe.Add(a, uint64(b)+470)))
	if iV != 0 {
		goto ex
	}
	nt = int64(*(*int16)(unsafe.Add(a, uint64(b)+468)))
	aB = nt
	goto d
aC:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iP)
	goto a
ey:
	m.StepsLeft = c - 1
	Fn16642(m, b+512, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+518)) >= 1<<48 {
		panic(oob{})
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint64(b)+516)))
	if iO != 0 {
		goto ez
	}
	nf = int64(*(*int32)(unsafe.Add(a, uint64(b)+512)))
	aB = nf
	goto d
eA:
	if 13 < uint32(aU&255) {
		iP = 6
		goto aC
	}
	gy = *(*int64)(unsafe.Add(a, uint64(l1)))
	r2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if r2 != 0 {
		goto eB
	}
	bp = c6
eC:
	T = gy + int64(uint64(bp)>>6)&16320 + 592144
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	m9 = *(*int64)(unsafe.Add(a, uint64(T)))
	gz = int64(uint64(bp) >> 12)
	if m9 == gz {
		goto eD
	}
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+40)) >= 1<<48 {
		panic(oob{})
	}
	nb = *(*int64)(unsafe.Add(a, uint64(T)+32))
	if gz == nb {
		goto eE
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+496, gy, bp, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+506)) >= 1<<48 {
		panic(oob{})
	}
	iM = int32(*(*uint16)(unsafe.Add(a, uint64(b)+504)))
	if iM != 0 {
		iP = iM
		goto aC
	}
	nd = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	r3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	ne = *(*int64)(unsafe.Add(a, uint64(b)+496))
	eJ = nd
	b6 = r3
	cB = ne + bp&4095
aD:
	if guarded && uint64(cB) >= m.MaxMem || !guarded && uint64(cB)|(m.MemSize.Load()-uint64(cB+1)) >= 1<<48 {
		panic(oob{})
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint64(cB))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eJ + 1
	if guarded && uint64(d+base.I64_extend_i32_u(b6)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(b6)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(b6)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(b6)&255))) = uint8(iN)
	r4 = b6 + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(r4)
	aB = base.I64_extend8_s(base.I64_extend_i32_u(iN))
	goto d
eF:
	m8 = int64(*(*int32)(unsafe.Add(a, uint64(b)+488)))
	aB = m8
	goto d
aE:
	switch b4 - 1 {
	case 0:
		goto eA
	case 1:
		goto ey
	default:
		goto i
	}
c2:
	gw = *(*int64)(unsafe.Add(a, uint64(l1)))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if r0 != 0 {
		goto eG
	}
	bo = O
eH:
	S = gw + int64(uint64(bo)>>6)&16320 + 592144
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	m2 = *(*int64)(unsafe.Add(a, uint64(S)))
	gx = int64(uint64(bo) >> 12)
	if m2 == gx {
		goto eI
	}
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+40)) >= 1<<48 {
		panic(oob{})
	}
	m4 = *(*int64)(unsafe.Add(a, uint64(S)+32))
	if gx == m4 {
		goto eJ
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+472, gw, bo, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+482)) >= 1<<48 {
		panic(oob{})
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint64(b)+480)))
	if iJ != 0 {
		iL = iJ
		goto c3
	}
	m6 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	r1 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	m7 = *(*int64)(unsafe.Add(a, uint64(b)+472))
	eI = m6
	aU = r1
	cA = m7 + bo&4095
aF:
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+1)) >= 1<<48 {
		panic(oob{})
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint64(cA))))
	c6 = eI + 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = c6
	if guarded && uint64(d+base.I64_extend_i32_u(aU)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(aU)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(aU)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(aU)&255))) = uint8(fx)
	*(*uint8)(unsafe.Add(a, uint64(b)+37)) = uint8(fx)
	fy = aU + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(fy)
	if b4 != 0 {
		goto aE
	}
	if fx&7 != 5 {
		goto aE
	}
	m.StepsLeft = c - 1
	Fn16642(m, b+488, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+494)) >= 1<<48 {
		panic(oob{})
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint64(b)+492)))
	if iK == 0 {
		goto eF
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iK)
	goto a
aG:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iI)
	goto a
aH:
	switch b4 - 1 {
	case 0:
		goto eq
	case 1:
		goto ev
	default:
		goto i
	}
c0:
	if fw != 6 {
		goto aH
	}
	if b4 != 0 {
		goto aH
	}
	aq = b + 444
	mH = m.G0
	g = mH - 16
	m.G0 = g
	rP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(rP) <= 13 {
		goto eK
	}
	if !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aq))) = 393216
aI:
	m.G0 = g + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+448)) >= 1<<48 {
		panic(oob{})
	}
	iD = int32(*(*uint16)(unsafe.Add(a, uint64(b)+446)))
	if iD == 0 {
		goto ep
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iD)
	goto a
eK:
	gq = *(*int64)(unsafe.Add(a, uint64(l1)))
	dR = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	rQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if rQ != 0 {
		goto eL
	}
	bl = dR
eM:
	P = gq + int64(uint64(bl)>>6)&16320 + 592144
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	mI = *(*int64)(unsafe.Add(a, uint64(P)))
	gr = int64(uint64(bl) >> 12)
	if mI == gr {
		goto eN
	}
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+40)) >= 1<<48 {
		panic(oob{})
	}
	mK = *(*int64)(unsafe.Add(a, uint64(P)+32))
	if gr == mK {
		goto eO
	}
	m.StepsLeft = c - 1
	Fn16485(m, g, gq, bl, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+10)) >= 1<<48 {
		panic(oob{})
	}
	iy = int32(*(*uint16)(unsafe.Add(a, uint64(g)+8)))
	if iy != 0 {
		iB = iy
		goto eP
	}
	mM = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	mN = *(*int64)(unsafe.Add(a, uint64(g)))
	eF = mM
	cx = mN + bl&4095
aJ:
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+1)) >= 1<<48 {
		panic(oob{})
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint64(cx))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eF + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	rR = dh + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(rR)
	aF = b + 51
	if guarded && uint64(aF+base.I64_extend_i32_u(dh)&255) >= m.MaxMem || !guarded && uint64(aF+base.I64_extend_i32_u(dh)&255)|(m.MemSize.Load()-uint64(aF+base.I64_extend_i32_u(dh)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aF+base.I64_extend_i32_u(dh)&255))) = uint8(iz)
	gs = *(*int64)(unsafe.Add(a, uint64(l1)))
	dS = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	rS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if rS != 0 {
		goto eQ
	}
	bm = dS
eR:
	Q = gs + int64(uint64(bm)>>6)&16320 + 592144
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	mO = *(*int64)(unsafe.Add(a, uint64(Q)))
	gt = int64(uint64(bm) >> 12)
	if mO == gt {
		goto eS
	}
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+40)) >= 1<<48 {
		panic(oob{})
	}
	mP = *(*int64)(unsafe.Add(a, uint64(Q)+32))
	if mP == gt {
		goto eT
	}
	m.StepsLeft = c - 1
	Fn16485(m, g, gs, bm, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+10)) >= 1<<48 {
		panic(oob{})
	}
	iA = int32(*(*uint16)(unsafe.Add(a, uint64(g)+8)))
	if iA == 0 {
		goto eU
	}
	iB = iA
eP:
	if !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aq)+2)) = uint16(iB)
	goto aI
s:
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+1)) >= 1<<48 {
		panic(oob{})
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint64(cy))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eG + 1
	rT = 0
	if !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aq)+2)) = uint16(rT)
	rU = iC<<8 | iz
	*(*uint16)(unsafe.Add(a, uint64(aq))) = uint16(rU)
	di = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	rV = di + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(rV)
	if guarded && uint64(aF+base.I64_extend_i32_u(di)&255) >= m.MaxMem || !guarded && uint64(aF+base.I64_extend_i32_u(di)&255)|(m.MemSize.Load()-uint64(aF+base.I64_extend_i32_u(di)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aF+base.I64_extend_i32_u(di)&255))) = uint8(iC)
	goto aI
eS:
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+16)) >= 1<<48 {
		panic(oob{})
	}
	mT = *(*int64)(unsafe.Add(a, uint64(Q)+8))
	eG = dS
	cy = mT + bm
	goto s
eT:
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+48)) >= 1<<48 {
		panic(oob{})
	}
	mS = *(*int64)(unsafe.Add(a, uint64(Q)+40))
	eG = dS
	cy = mS + bm
	goto s
eU:
	mQ = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	mR = *(*int64)(unsafe.Add(a, uint64(g)))
	eG = mQ
	cy = mR + bm&4095
	goto s
eL:
	bl = dR & 4294967295
	goto eM
eN:
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+16)) >= 1<<48 {
		panic(oob{})
	}
	mJ = *(*int64)(unsafe.Add(a, uint64(P)+8))
	eF = dR
	cx = mJ + bl
	goto aJ
eO:
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+48)) >= 1<<48 {
		panic(oob{})
	}
	mL = *(*int64)(unsafe.Add(a, uint64(P)+40))
	eF = dR
	cx = mL + bl
	goto aJ
eQ:
	bm = dS & 4294967295
	goto eR
eV:
	m.StepsLeft = c - 1
	Fn16642(m, b+544, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+550)) >= 1<<48 {
		panic(oob{})
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint64(b)+548)))
	if iH != 0 {
		goto eW
	}
	m1 = int64(*(*int32)(unsafe.Add(a, uint64(b)+544)))
	aB = m1
	goto d
eX:
	if 13 < uint32(az&255) {
		iI = 6
		goto aG
	}
	gu = *(*int64)(unsafe.Add(a, uint64(l1)))
	rX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if rX != 0 {
		goto eY
	}
	bn = O
eZ:
	R = gu + int64(uint64(bn)>>6)&16320 + 592144
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	mV = *(*int64)(unsafe.Add(a, uint64(R)))
	gv = int64(uint64(bn) >> 12)
	if mV == gv {
		goto e0
	}
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+40)) >= 1<<48 {
		panic(oob{})
	}
	mX = *(*int64)(unsafe.Add(a, uint64(R)+32))
	if gv == mX {
		goto e1
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+528, gu, bn, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+538)) >= 1<<48 {
		panic(oob{})
	}
	iF = int32(*(*uint16)(unsafe.Add(a, uint64(b)+536)))
	if iF != 0 {
		iI = iF
		goto aG
	}
	mZ = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	rY = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	m0 = *(*int64)(unsafe.Add(a, uint64(b)+528))
	eH = mZ
	b5 = rY
	cz = m0 + bn&4095
aK:
	if guarded && uint64(cz) >= m.MaxMem || !guarded && uint64(cz)|(m.MemSize.Load()-uint64(cz+1)) >= 1<<48 {
		panic(oob{})
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint64(cz))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eH + 1
	if guarded && uint64(d+base.I64_extend_i32_u(b5)&255) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(b5)&255)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(b5)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(b5)&255))) = uint8(iG)
	rZ = b5 + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(rZ)
	aB = base.I64_extend8_s(base.I64_extend_i32_u(iG))
	goto d
e2:
	mU = int64(*(*int32)(unsafe.Add(a, uint64(b)+520)))
	aB = mU
	goto d
aL:
	switch b4 - 1 {
	case 0:
		goto eX
	case 1:
		goto eV
	default:
		goto i
	}
c1:
	if fw != 5 {
		goto aL
	}
	if b4 != 0 {
		goto aL
	}
	m.StepsLeft = c - 1
	Fn16642(m, b+520, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+526)) >= 1<<48 {
		panic(oob{})
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint64(b)+524)))
	if iE == 0 {
		goto e2
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iE)
	goto a
eY:
	bn = O & 4294967295
	goto eZ
e0:
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+16)) >= 1<<48 {
		panic(oob{})
	}
	mW = *(*int64)(unsafe.Add(a, uint64(R)+8))
	eH = O
	b5 = b3
	cz = mW + bn
	goto aK
e1:
	if !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+48)) >= 1<<48 {
		panic(oob{})
	}
	mY = *(*int64)(unsafe.Add(a, uint64(R)+40))
	eH = O
	b5 = b3
	cz = mY + bn
	goto aK
eW:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iH)
	goto a
eG:
	bo = O & 4294967295
	goto eH
eI:
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+16)) >= 1<<48 {
		panic(oob{})
	}
	m3 = *(*int64)(unsafe.Add(a, uint64(S)+8))
	eI = O
	aU = b3
	cA = m3 + bo
	goto aF
eJ:
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+48)) >= 1<<48 {
		panic(oob{})
	}
	m5 = *(*int64)(unsafe.Add(a, uint64(S)+40))
	eI = O
	aU = b3
	cA = m5 + bo
	goto aF
eB:
	bp = c6 & 4294967295
	goto eC
eD:
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+16)) >= 1<<48 {
		panic(oob{})
	}
	na = *(*int64)(unsafe.Add(a, uint64(T)+8))
	eJ = c6
	b6 = fy
	cB = na + bp
	goto aD
eE:
	if !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+48)) >= 1<<48 {
		panic(oob{})
	}
	nc = *(*int64)(unsafe.Add(a, uint64(T)+40))
	eJ = c6
	b6 = fy
	cB = nc + bp
	goto aD
ez:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iO)
	goto a
ew:
	gA = *(*int64)(unsafe.Add(a, uint64(l1)))
	dT = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	r6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if r6 != 0 {
		goto e3
	}
	bq = dT
e4:
	U = gA + int64(uint64(bq)>>6)&16320 + 592144
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+8)) >= 1<<48 {
		panic(oob{})
	}
	nh = *(*int64)(unsafe.Add(a, uint64(U)))
	gB = int64(uint64(bq) >> 12)
	if nh == gB {
		goto e5
	}
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+40)) >= 1<<48 {
		panic(oob{})
	}
	nj = *(*int64)(unsafe.Add(a, uint64(U)+32))
	if gB == nj {
		goto e6
	}
	m.StepsLeft = c - 1
	Fn16485(m, h, gA, bq, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+10)) >= 1<<48 {
		panic(oob{})
	}
	iQ = int32(*(*uint16)(unsafe.Add(a, uint64(h)+8)))
	if iQ != 0 {
		iT = iQ
		goto e7
	}
	nl = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	nm = *(*int64)(unsafe.Add(a, uint64(h)))
	eK = nl
	cC = nm + bq&4095
aM:
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+1)) >= 1<<48 {
		panic(oob{})
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint64(cC))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eK + 1
	dj = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	r7 = dj + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(r7)
	aG = b + 51
	if guarded && uint64(aG+base.I64_extend_i32_u(dj)&255) >= m.MaxMem || !guarded && uint64(aG+base.I64_extend_i32_u(dj)&255)|(m.MemSize.Load()-uint64(aG+base.I64_extend_i32_u(dj)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aG+base.I64_extend_i32_u(dj)&255))) = uint8(iR)
	gC = *(*int64)(unsafe.Add(a, uint64(l1)))
	dU = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	r8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if r8 != 0 {
		goto e8
	}
	br = dU
e9:
	V = gC + int64(uint64(br)>>6)&16320 + 592144
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+8)) >= 1<<48 {
		panic(oob{})
	}
	nn = *(*int64)(unsafe.Add(a, uint64(V)))
	gD = int64(uint64(br) >> 12)
	if nn == gD {
		goto fa
	}
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+40)) >= 1<<48 {
		panic(oob{})
	}
	no = *(*int64)(unsafe.Add(a, uint64(V)+32))
	if no == gD {
		goto fb
	}
	m.StepsLeft = c - 1
	Fn16485(m, h, gC, br, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+10)) >= 1<<48 {
		panic(oob{})
	}
	iS = int32(*(*uint16)(unsafe.Add(a, uint64(h)+8)))
	if iS == 0 {
		goto fc
	}
	iT = iS
e7:
	if !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ar)+2)) = uint16(iT)
	goto aB
t:
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+1)) >= 1<<48 {
		panic(oob{})
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint64(cD))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eL + 1
	r9 = 0
	if !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ar)+2)) = uint16(r9)
	sa = iU<<8 | iR
	*(*uint16)(unsafe.Add(a, uint64(ar))) = uint16(sa)
	dk = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sb = dk + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sb)
	if guarded && uint64(aG+base.I64_extend_i32_u(dk)&255) >= m.MaxMem || !guarded && uint64(aG+base.I64_extend_i32_u(dk)&255)|(m.MemSize.Load()-uint64(aG+base.I64_extend_i32_u(dk)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aG+base.I64_extend_i32_u(dk)&255))) = uint8(iU)
	goto aB
fa:
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+16)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int64)(unsafe.Add(a, uint64(V)+8))
	eL = dU
	cD = ns + br
	goto t
fb:
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+48)) >= 1<<48 {
		panic(oob{})
	}
	nr = *(*int64)(unsafe.Add(a, uint64(V)+40))
	eL = dU
	cD = nr + br
	goto t
fc:
	np = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	nq = *(*int64)(unsafe.Add(a, uint64(h)))
	eL = np
	cD = nq + br&4095
	goto t
e3:
	bq = dT & 4294967295
	goto e4
e5:
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+16)) >= 1<<48 {
		panic(oob{})
	}
	ni = *(*int64)(unsafe.Add(a, uint64(U)+8))
	eK = dT
	cC = ni + bq
	goto aM
e6:
	if !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+48)) >= 1<<48 {
		panic(oob{})
	}
	nk = *(*int64)(unsafe.Add(a, uint64(U)+40))
	eK = dT
	cC = nk + bq
	goto aM
e8:
	br = dU & 4294967295
	goto e9
ex:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iV)
	goto a
az:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(iY)
	goto a
er:
	bs = O & 4294967295
	goto es
et:
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+16)) >= 1<<48 {
		panic(oob{})
	}
	nv = *(*int64)(unsafe.Add(a, uint64(W)+8))
	eM = O
	b7 = b3
	cE = nv + bs
	goto aA
eu:
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+48)) >= 1<<48 {
		panic(oob{})
	}
	nx = *(*int64)(unsafe.Add(a, uint64(W)+40))
	eM = O
	b7 = b3
	cE = nx + bs
	goto aA
fd:
	pN = int64(*(*uint16)(unsafe.Add(a, uint64(b)+568)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = pN
	goto b
aN:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(j5)
	goto a
fe:
	hj = *(*int64)(unsafe.Add(a, uint64(l1)))
	ec = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	tj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if tj != 0 {
		goto ff
	}
	bK = ec
fg:
	ao = hj + int64(uint64(bK)>>6)&16320 + 592144
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	pH = *(*int64)(unsafe.Add(a, uint64(ao)))
	hk = int64(uint64(bK) >> 12)
	if pH == hk {
		goto fh
	}
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+40)) >= 1<<48 {
		panic(oob{})
	}
	pJ = *(*int64)(unsafe.Add(a, uint64(ao)+32))
	if hk == pJ {
		goto fi
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+552, hj, bK, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+562)) >= 1<<48 {
		panic(oob{})
	}
	j3 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+560)))
	if j3 != 0 {
		j5 = j3
		goto aN
	}
	pL = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	tk = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	pM = *(*int64)(unsafe.Add(a, uint64(b)+552))
	e4 = pL
	b9 = tk
	cY = pM + bK&4095
aO:
	if guarded && uint64(cY) >= m.MaxMem || !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+1)) >= 1<<48 {
		panic(oob{})
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint64(cY))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = e4 + 1
	da = 255
	if guarded && uint64(d+base.I64_extend_i32_u(b9)&da) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(b9)&da)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(b9)&da+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(b9)&da))) = uint8(j4)
	tl = b9 + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(tl)
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = base.I64_extend_i32_u(j4) & da
	goto b
aP:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(j2)
	goto a
el:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+45)))
	if s4 != 16 {
		goto fj
	}
	ax = b + 672
	pe = m.G0
	o = pe - 16
	m.G0 = o
	s5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(s5) <= 13 {
		goto fk
	}
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ax))) = 393216
aQ:
	m.G0 = o + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+676)) >= 1<<48 {
		panic(oob{})
	}
	jV = int32(*(*uint16)(unsafe.Add(a, uint64(b)+674)))
	if jV != 0 {
		goto fl
	}
	pr = int64(*(*uint16)(unsafe.Add(a, uint64(b)+672)))
	he = pr
fm:
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = he
	ay = b + 684
	pt = m.G0
	p = pt - 16
	m.G0 = p
	tc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(tc) <= 13 {
		goto fn
	}
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ay))) = 393216
aR:
	m.G0 = p + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+688)) >= 1<<48 {
		panic(oob{})
	}
	j1 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+686)))
	if j1 != 0 {
		goto fo
	}
	pG = int64(*(*uint16)(unsafe.Add(a, uint64(b)+684)))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pG
	goto b
ek:
	aw = b + 652
	oU = m.G0
	n = oU - 16
	m.G0 = n
	sU = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(sU) <= 13 {
		goto fp
	}
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aw))) = 393216
aS:
	m.G0 = n + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+656)) >= 1<<48 {
		panic(oob{})
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint64(b)+654)))
	if jM != 0 {
		goto fq
	}
	o7 = int64(*(*uint16)(unsafe.Add(a, uint64(b)+652)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = o7
	fB = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if 14 < uint32(fB) {
		j2 = 6
		goto aP
	}
	g8 = *(*int64)(unsafe.Add(a, uint64(l1)))
	d7 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	s1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if s1 != 0 {
		goto fr
	}
	bF = d7
fs:
	aj = g8 + int64(uint64(bF)>>6)&16320 + 592144
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	o8 = *(*int64)(unsafe.Add(a, uint64(aj)))
	g9 = int64(uint64(bF) >> 12)
	if o8 == g9 {
		goto ft
	}
	if !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+40)) >= 1<<48 {
		panic(oob{})
	}
	pa = *(*int64)(unsafe.Add(a, uint64(aj)+32))
	if g9 == pa {
		goto fu
	}
	m.StepsLeft = c - 1
	Fn16485(m, b+656, g8, bF, 2)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+666)) >= 1<<48 {
		panic(oob{})
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint64(b)+664)))
	if jN != 0 {
		j2 = jN
		goto aP
	}
	pc = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	s2 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	pd = *(*int64)(unsafe.Add(a, uint64(b)+656))
	eZ = pc
	b8 = s2
	cT = pd + bF&4095
aT:
	if guarded && uint64(cT) >= m.MaxMem || !guarded && uint64(cT)|(m.MemSize.Load()-uint64(cT+1)) >= 1<<48 {
		panic(oob{})
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint64(cT))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eZ + 1
	c9 = 255
	if guarded && uint64(d+base.I64_extend_i32_u(b8)&c9) >= m.MaxMem || !guarded && uint64(d+base.I64_extend_i32_u(b8)&c9)|(m.MemSize.Load()-uint64(d+base.I64_extend_i32_u(b8)&c9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+base.I64_extend_i32_u(b8)&c9))) = uint8(jO)
	s3 = b8 + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(s3)
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = base.I64_extend_i32_u(jO) & c9
	goto b
fv:
	aM = b + 632
	oJ = m.G0
	f = oJ - 32
	m.G0 = f
	sQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(sQ) <= 7 {
		goto fw
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[63]) {
		panic(oob{})
	}
	oR = *(*int64)(unsafe.Add(a, _consts[64]))
	if !guarded && uint64(b+640)|(m.MemSize.Load()-uint64(b+640+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+640))) = oR
	oS = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint64(aM))) = oS
aU:
	m.G0 = f + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+642)) >= 1<<48 {
		panic(oob{})
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint64(b)+640)))
	if jG != 0 {
		goto fx
	}
	oT = *(*int64)(unsafe.Add(a, uint64(b)+632))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = oT
	goto b
fy:
	m.StepsLeft = c - 1
	Fn16642(m, b+624, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+630)) >= 1<<48 {
		panic(oob{})
	}
	jD = int32(*(*uint16)(unsafe.Add(a, uint64(b)+628)))
	if jD != 0 {
		goto fz
	}
	oI = int64(*(*uint32)(unsafe.Add(a, uint64(b)+624)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = oI
	goto b
fA:
	av = b + 620
	ou = m.G0
	l = ou - 16
	m.G0 = l
	sJ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(sJ) <= 13 {
		goto fB
	}
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(av))) = 393216
aV:
	m.G0 = l + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+624)) >= 1<<48 {
		panic(oob{})
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint64(b)+622)))
	if jC != 0 {
		goto fC
	}
	oH = int64(*(*uint16)(unsafe.Add(a, uint64(b)+620)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = oH
	goto b
fD:
	ot = int64(*(*uint32)(unsafe.Add(a, uint64(b)+612)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = ot
	goto b
fE:
	au = b + 608
	of = m.G0
	k = of - 16
	m.G0 = k
	sC = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(sC) <= 13 {
		goto fF
	}
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(au))) = 393216
aW:
	m.G0 = k + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+612)) >= 1<<48 {
		panic(oob{})
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint64(b)+610)))
	if jw != 0 {
		goto fG
	}
	os = int64(*(*uint16)(unsafe.Add(a, uint64(b)+608)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = os
	goto b
fH:
	aJ = b + 592
	n4 = m.G0
	e = n4 - 32
	m.G0 = e
	sy = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(sy) <= 7 {
		goto fI
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[63]) {
		panic(oob{})
	}
	oc = *(*int64)(unsafe.Add(a, _consts[64]))
	if !guarded && uint64(b+600)|(m.MemSize.Load()-uint64(b+600+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+600))) = oc
	od = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint64(aJ))) = od
aX:
	m.G0 = e + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+602)) >= 1<<48 {
		panic(oob{})
	}
	jq = int32(*(*uint16)(unsafe.Add(a, uint64(b)+600)))
	if jq != 0 {
		goto fJ
	}
	oe = *(*int64)(unsafe.Add(a, uint64(b)+592))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = oe
	goto b
eh:
	sq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+45)))
	if sq != 16 {
		goto fK
	}
	at = b + 580
	nP = m.G0
	j = nP - 16
	m.G0 = j
	sr = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(sr) <= 13 {
		goto fL
	}
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(at))) = 393216
aY:
	m.G0 = j + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+584)) >= 1<<48 {
		panic(oob{})
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint64(b)+582)))
	if jn != 0 {
		goto fM
	}
	n2 = int64(*(*uint16)(unsafe.Add(a, uint64(b)+580)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = n2
	goto b
eg:
	m.StepsLeft = c - 1
	Fn16642(m, b+572, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+578)) >= 1<<48 {
		panic(oob{})
	}
	jg = int32(*(*uint16)(unsafe.Add(a, uint64(b)+576)))
	if jg != 0 {
		goto fN
	}
	nO = int64(*(*uint32)(unsafe.Add(a, uint64(b)+572)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = nO
	goto b
ef:
	as = b + 568
	nB = m.G0
	i = nB - 16
	m.G0 = i
	sj = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(sj) <= 13 {
		goto fO
	}
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(as))) = 393216
aZ:
	m.G0 = i + 16
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+572)) >= 1<<48 {
		panic(oob{})
	}
	jf = int32(*(*uint16)(unsafe.Add(a, uint64(b)+570)))
	if jf == 0 {
		goto fd
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jf)
	goto a
ee:
	fA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	if uint32(fA) <= 14 {
		goto fe
	}
	j5 = 6
	goto aN
ej:
	si = int32(*(*uint8)(unsafe.Add(a, uint64(b)+46)))
	switch si - 16 {
	case 0:
		goto fA
	default:
		goto fv
	case 16:
		goto fy
	}
ei:
	i8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+45)))
	if i8 == 16 {
		goto fE
	}
	if i8 == 64 {
		goto fH
	}
	m.StepsLeft = c - 1
	Fn16642(m, b+612, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+618)) >= 1<<48 {
		panic(oob{})
	}
	i9 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+616)))
	if i9 == 0 {
		goto fD
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(i9)
	goto a
g:
	aE = aV
	goto h
l:
	aV = 1
	goto g
fP:
	if base.I32_extend8_s(i3) < -112 {
		goto fQ
	}
	i7 = 0
fR:
	aE = i7
	goto h
d7:
	aE = 8
	goto h
d8:
	aE = 2
	goto h
d6:
	aE = 4
	goto h
ea:
	sh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+48)))
	if uint32(sh&56) < 9 {
		goto fS
	}
	i4 = 0
fT:
	aE = i4
	goto h
d9:
	sg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+48)))
	aE = base.B2i32(uint32(sg&56) < 9)
	goto h
d5:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	switch i3 - 112 {
	case 0, 1, 2, 3, 52, 60, 74, 82, 84, 85, 86:
		aV = 1
		goto g
	default:
		goto fP
	}
u:
	aE = 0
	goto h
fU:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+49)))
	if uint32(i0-112) < 4 {
		aV = ej
		goto g
	}
	i1 = i0 - 194
	if 4 < uint32(i1) {
		goto u
	}
	if i1 != 1 {
		aV = ej
		goto g
	}
	goto u
d4:
	ej = 1
	switch base.I32_wrap_i64(base.I64_extend_i32_u(iZ)&3) - ej {
	case 0:
		goto fU
	default:
		goto u
	case 2:
		aV = ej
		goto g
	}
fS:
	i4 = 4
	goto fT
ec:
	i6 = 6
	goto ed
fQ:
	i7 = 4
	goto fR
fO:
	gG = *(*int64)(unsafe.Add(a, uint64(l1)))
	dV = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sk = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sk != 0 {
		goto fV
	}
	bt = dV
fW:
	X = gG + int64(uint64(bt)>>6)&16320 + 592144
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+8)) >= 1<<48 {
		panic(oob{})
	}
	nC = *(*int64)(unsafe.Add(a, uint64(X)))
	gH = int64(uint64(bt) >> 12)
	if nC == gH {
		goto fX
	}
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+40)) >= 1<<48 {
		panic(oob{})
	}
	nE = *(*int64)(unsafe.Add(a, uint64(X)+32))
	if gH == nE {
		goto fY
	}
	m.StepsLeft = c - 1
	Fn16485(m, i, gG, bt, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+10)) >= 1<<48 {
		panic(oob{})
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint64(i)+8)))
	if ja != 0 {
		jd = ja
		goto fZ
	}
	nG = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	nH = *(*int64)(unsafe.Add(a, uint64(i)))
	eN = nG
	cF = nH + bt&4095
a0:
	if guarded && uint64(cF) >= m.MaxMem || !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+1)) >= 1<<48 {
		panic(oob{})
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint64(cF))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eN + 1
	dl = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sl = dl + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sl)
	aH = b + 51
	if guarded && uint64(aH+base.I64_extend_i32_u(dl)&255) >= m.MaxMem || !guarded && uint64(aH+base.I64_extend_i32_u(dl)&255)|(m.MemSize.Load()-uint64(aH+base.I64_extend_i32_u(dl)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aH+base.I64_extend_i32_u(dl)&255))) = uint8(jb)
	gI = *(*int64)(unsafe.Add(a, uint64(l1)))
	dW = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sm = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sm != 0 {
		goto f0
	}
	bu = dW
f1:
	Y = gI + int64(uint64(bu)>>6)&16320 + 592144
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+8)) >= 1<<48 {
		panic(oob{})
	}
	nI = *(*int64)(unsafe.Add(a, uint64(Y)))
	gJ = int64(uint64(bu) >> 12)
	if nI == gJ {
		goto f2
	}
	if !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+40)) >= 1<<48 {
		panic(oob{})
	}
	nJ = *(*int64)(unsafe.Add(a, uint64(Y)+32))
	if nJ == gJ {
		goto f3
	}
	m.StepsLeft = c - 1
	Fn16485(m, i, gI, bu, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+10)) >= 1<<48 {
		panic(oob{})
	}
	jc = int32(*(*uint16)(unsafe.Add(a, uint64(i)+8)))
	if jc == 0 {
		goto f4
	}
	jd = jc
fZ:
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(as)+2)) = uint16(jd)
	goto aZ
v:
	if guarded && uint64(cG) >= m.MaxMem || !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+1)) >= 1<<48 {
		panic(oob{})
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint64(cG))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eO + 1
	sn = 0
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(as)+2)) = uint16(sn)
	so = je<<8 | jb
	*(*uint16)(unsafe.Add(a, uint64(as))) = uint16(so)
	dm = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sp = dm + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sp)
	if guarded && uint64(aH+base.I64_extend_i32_u(dm)&255) >= m.MaxMem || !guarded && uint64(aH+base.I64_extend_i32_u(dm)&255)|(m.MemSize.Load()-uint64(aH+base.I64_extend_i32_u(dm)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aH+base.I64_extend_i32_u(dm)&255))) = uint8(je)
	goto aZ
f2:
	if !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+16)) >= 1<<48 {
		panic(oob{})
	}
	nN = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	eO = dW
	cG = nN + bu
	goto v
f3:
	if !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+48)) >= 1<<48 {
		panic(oob{})
	}
	nM = *(*int64)(unsafe.Add(a, uint64(Y)+40))
	eO = dW
	cG = nM + bu
	goto v
f4:
	nK = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	nL = *(*int64)(unsafe.Add(a, uint64(i)))
	eO = nK
	cG = nL + bu&4095
	goto v
fV:
	bt = dV & 4294967295
	goto fW
fX:
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+16)) >= 1<<48 {
		panic(oob{})
	}
	nD = *(*int64)(unsafe.Add(a, uint64(X)+8))
	eN = dV
	cF = nD + bt
	goto a0
fY:
	if !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+48)) >= 1<<48 {
		panic(oob{})
	}
	nF = *(*int64)(unsafe.Add(a, uint64(X)+40))
	eN = dV
	cF = nF + bt
	goto a0
f0:
	bu = dW & 4294967295
	goto f1
fN:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jg)
	goto a
f5:
	n3 = int64(*(*uint32)(unsafe.Add(a, uint64(b)+584)))
	*(*int64)(unsafe.Add(a, uint64(b)+16)) = n3
	goto b
fK:
	m.StepsLeft = c - 1
	Fn16642(m, b+584, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+590)) >= 1<<48 {
		panic(oob{})
	}
	jh = int32(*(*uint16)(unsafe.Add(a, uint64(b)+588)))
	if jh == 0 {
		goto f5
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jh)
	goto a
fL:
	gK = *(*int64)(unsafe.Add(a, uint64(l1)))
	dX = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	ss = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if ss != 0 {
		goto f6
	}
	bv = dX
f7:
	Z = gK + int64(uint64(bv)>>6)&16320 + 592144
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+8)) >= 1<<48 {
		panic(oob{})
	}
	nQ = *(*int64)(unsafe.Add(a, uint64(Z)))
	gL = int64(uint64(bv) >> 12)
	if nQ == gL {
		goto f8
	}
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+40)) >= 1<<48 {
		panic(oob{})
	}
	nS = *(*int64)(unsafe.Add(a, uint64(Z)+32))
	if gL == nS {
		goto f9
	}
	m.StepsLeft = c - 1
	Fn16485(m, j, gK, bv, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+10)) >= 1<<48 {
		panic(oob{})
	}
	ji = int32(*(*uint16)(unsafe.Add(a, uint64(j)+8)))
	if ji != 0 {
		jl = ji
		goto ga
	}
	nU = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	nV = *(*int64)(unsafe.Add(a, uint64(j)))
	eP = nU
	cH = nV + bv&4095
a1:
	if guarded && uint64(cH) >= m.MaxMem || !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+1)) >= 1<<48 {
		panic(oob{})
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint64(cH))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eP + 1
	dn = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	st = dn + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(st)
	aI = b + 51
	if guarded && uint64(aI+base.I64_extend_i32_u(dn)&255) >= m.MaxMem || !guarded && uint64(aI+base.I64_extend_i32_u(dn)&255)|(m.MemSize.Load()-uint64(aI+base.I64_extend_i32_u(dn)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aI+base.I64_extend_i32_u(dn)&255))) = uint8(jj)
	gM = *(*int64)(unsafe.Add(a, uint64(l1)))
	dY = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	su = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if su != 0 {
		goto gb
	}
	bw = dY
gc:
	aa = gM + int64(uint64(bw)>>6)&16320 + 592144
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	nW = *(*int64)(unsafe.Add(a, uint64(aa)))
	gN = int64(uint64(bw) >> 12)
	if nW == gN {
		goto gd
	}
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+40)) >= 1<<48 {
		panic(oob{})
	}
	nX = *(*int64)(unsafe.Add(a, uint64(aa)+32))
	if nX == gN {
		goto ge
	}
	m.StepsLeft = c - 1
	Fn16485(m, j, gM, bw, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+10)) >= 1<<48 {
		panic(oob{})
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint64(j)+8)))
	if jk == 0 {
		goto gf
	}
	jl = jk
ga:
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(at)+2)) = uint16(jl)
	goto aY
w:
	if guarded && uint64(cI) >= m.MaxMem || !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+1)) >= 1<<48 {
		panic(oob{})
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint64(cI))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eQ + 1
	sv = 0
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(at)+2)) = uint16(sv)
	sw = jm<<8 | jj
	*(*uint16)(unsafe.Add(a, uint64(at))) = uint16(sw)
	do = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sx = do + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sx)
	if guarded && uint64(aI+base.I64_extend_i32_u(do)&255) >= m.MaxMem || !guarded && uint64(aI+base.I64_extend_i32_u(do)&255)|(m.MemSize.Load()-uint64(aI+base.I64_extend_i32_u(do)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aI+base.I64_extend_i32_u(do)&255))) = uint8(jm)
	goto aY
gd:
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+16)) >= 1<<48 {
		panic(oob{})
	}
	n1 = *(*int64)(unsafe.Add(a, uint64(aa)+8))
	eQ = dY
	cI = n1 + bw
	goto w
ge:
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+48)) >= 1<<48 {
		panic(oob{})
	}
	n0 = *(*int64)(unsafe.Add(a, uint64(aa)+40))
	eQ = dY
	cI = n0 + bw
	goto w
gf:
	nY = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	nZ = *(*int64)(unsafe.Add(a, uint64(j)))
	eQ = nY
	cI = nZ + bw&4095
	goto w
f6:
	bv = dX & 4294967295
	goto f7
f8:
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+16)) >= 1<<48 {
		panic(oob{})
	}
	nR = *(*int64)(unsafe.Add(a, uint64(Z)+8))
	eP = dX
	cH = nR + bv
	goto a1
f9:
	if !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+48)) >= 1<<48 {
		panic(oob{})
	}
	nT = *(*int64)(unsafe.Add(a, uint64(Z)+40))
	eP = dX
	cH = nT + bv
	goto a1
gb:
	bw = dY & 4294967295
	goto gc
fM:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jn)
	goto a
fI:
	cJ = 0
gg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gO = *(*int64)(unsafe.Add(a, uint64(l1)))
	dZ = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sz != 0 {
		goto gh
	}
	bx = dZ
gi:
	ab = gO + int64(uint64(bx)>>6)&16320 + 592144
	if guarded && uint64(ab) >= m.MaxMem || !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+8)) >= 1<<48 {
		panic(oob{})
	}
	n5 = *(*int64)(unsafe.Add(a, uint64(ab)))
	gP = int64(uint64(bx) >> 12)
	if n5 == gP {
		goto gj
	}
	if !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+40)) >= 1<<48 {
		panic(oob{})
	}
	n7 = *(*int64)(unsafe.Add(a, uint64(ab)+32))
	if gP == n7 {
		goto gk
	}
	m.StepsLeft = c - 1
	Fn16485(m, e+16, gO, bx, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+26)) >= 1<<48 {
		panic(oob{})
	}
	jo = int32(*(*uint16)(unsafe.Add(a, uint64(e)+24)))
	if jo != 0 {
		goto gl
	}
	n9 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	oa = *(*int64)(unsafe.Add(a, uint64(e)+16))
	eR = n9
	cK = oa + bx&4095
a2:
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+1)) >= 1<<48 {
		panic(oob{})
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint64(cK))))
	gQ = 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eR + gQ
	c7 = 8
	if guarded && uint64(e+c7+cJ) >= m.MaxMem || !guarded && uint64(e+c7+cJ)|(m.MemSize.Load()-uint64(e+c7+cJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e+c7+cJ))) = uint8(jp)
	dp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sA = dp + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sA)
	if guarded && uint64(b+51+base.I64_extend_i32_u(dp)&255) >= m.MaxMem || !guarded && uint64(b+51+base.I64_extend_i32_u(dp)&255)|(m.MemSize.Load()-uint64(b+51+base.I64_extend_i32_u(dp)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b+51+base.I64_extend_i32_u(dp)&255))) = uint8(jp)
	gR = cJ + gQ
	if gR != c7 {
		cJ = gR
		goto gg
	}
	sB = 0
	if !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aJ)+8)) = uint16(sB)
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	ob = *(*int64)(unsafe.Add(a, uint64(e)+8))
	*(*int64)(unsafe.Add(a, uint64(aJ))) = ob
	goto aX
gl:
	if !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aJ)+8)) = uint16(jo)
	goto aX
gh:
	bx = dZ & 4294967295
	goto gi
gj:
	if !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+16)) >= 1<<48 {
		panic(oob{})
	}
	n6 = *(*int64)(unsafe.Add(a, uint64(ab)+8))
	eR = dZ
	cK = n6 + bx
	goto a2
gk:
	if !guarded && uint64(ab)|(m.MemSize.Load()-uint64(ab+48)) >= 1<<48 {
		panic(oob{})
	}
	n8 = *(*int64)(unsafe.Add(a, uint64(ab)+40))
	eR = dZ
	cK = n8 + bx
	goto a2
fJ:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jq)
	goto a
fF:
	gS = *(*int64)(unsafe.Add(a, uint64(l1)))
	d0 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sD != 0 {
		goto gm
	}
	by = d0
gn:
	ac = gS + int64(uint64(by)>>6)&16320 + 592144
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+8)) >= 1<<48 {
		panic(oob{})
	}
	og = *(*int64)(unsafe.Add(a, uint64(ac)))
	gT = int64(uint64(by) >> 12)
	if og == gT {
		goto gp
	}
	if !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+40)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int64)(unsafe.Add(a, uint64(ac)+32))
	if gT == oi {
		goto gq
	}
	m.StepsLeft = c - 1
	Fn16485(m, k, gS, by, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+10)) >= 1<<48 {
		panic(oob{})
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint64(k)+8)))
	if jr != 0 {
		ju = jr
		goto gr
	}
	ok = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	ol = *(*int64)(unsafe.Add(a, uint64(k)))
	eS = ok
	cL = ol + by&4095
a3:
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+1)) >= 1<<48 {
		panic(oob{})
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint64(cL))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eS + 1
	dq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sE = dq + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sE)
	aK = b + 51
	if guarded && uint64(aK+base.I64_extend_i32_u(dq)&255) >= m.MaxMem || !guarded && uint64(aK+base.I64_extend_i32_u(dq)&255)|(m.MemSize.Load()-uint64(aK+base.I64_extend_i32_u(dq)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aK+base.I64_extend_i32_u(dq)&255))) = uint8(js)
	gU = *(*int64)(unsafe.Add(a, uint64(l1)))
	d1 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sF != 0 {
		goto gs
	}
	bz = d1
gt:
	ad = gU + int64(uint64(bz)>>6)&16320 + 592144
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	om = *(*int64)(unsafe.Add(a, uint64(ad)))
	gV = int64(uint64(bz) >> 12)
	if om == gV {
		goto gu
	}
	if !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+40)) >= 1<<48 {
		panic(oob{})
	}
	on = *(*int64)(unsafe.Add(a, uint64(ad)+32))
	if on == gV {
		goto gv
	}
	m.StepsLeft = c - 1
	Fn16485(m, k, gU, bz, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+10)) >= 1<<48 {
		panic(oob{})
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint64(k)+8)))
	if jt == 0 {
		goto gw
	}
	ju = jt
gr:
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(au)+2)) = uint16(ju)
	goto aW
x:
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+1)) >= 1<<48 {
		panic(oob{})
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint64(cM))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eT + 1
	sG = 0
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(au)+2)) = uint16(sG)
	sH = jv<<8 | js
	*(*uint16)(unsafe.Add(a, uint64(au))) = uint16(sH)
	dr = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sI = dr + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sI)
	if guarded && uint64(aK+base.I64_extend_i32_u(dr)&255) >= m.MaxMem || !guarded && uint64(aK+base.I64_extend_i32_u(dr)&255)|(m.MemSize.Load()-uint64(aK+base.I64_extend_i32_u(dr)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aK+base.I64_extend_i32_u(dr)&255))) = uint8(jv)
	goto aW
gu:
	if !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+16)) >= 1<<48 {
		panic(oob{})
	}
	or = *(*int64)(unsafe.Add(a, uint64(ad)+8))
	eT = d1
	cM = or + bz
	goto x
gv:
	if !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+48)) >= 1<<48 {
		panic(oob{})
	}
	oq = *(*int64)(unsafe.Add(a, uint64(ad)+40))
	eT = d1
	cM = oq + bz
	goto x
gw:
	oo = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	op = *(*int64)(unsafe.Add(a, uint64(k)))
	eT = oo
	cM = op + bz&4095
	goto x
gm:
	by = d0 & 4294967295
	goto gn
gp:
	if !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+16)) >= 1<<48 {
		panic(oob{})
	}
	oh = *(*int64)(unsafe.Add(a, uint64(ac)+8))
	eS = d0
	cL = oh + by
	goto a3
gq:
	if !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+48)) >= 1<<48 {
		panic(oob{})
	}
	oj = *(*int64)(unsafe.Add(a, uint64(ac)+40))
	eS = d0
	cL = oj + by
	goto a3
gs:
	bz = d1 & 4294967295
	goto gt
fG:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jw)
	goto a
fB:
	gW = *(*int64)(unsafe.Add(a, uint64(l1)))
	d2 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sK != 0 {
		goto gx
	}
	bA = d2
gy:
	ae = gW + int64(uint64(bA)>>6)&16320 + 592144
	if guarded && uint64(ae) >= m.MaxMem || !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+8)) >= 1<<48 {
		panic(oob{})
	}
	ov = *(*int64)(unsafe.Add(a, uint64(ae)))
	gX = int64(uint64(bA) >> 12)
	if ov == gX {
		goto gz
	}
	if !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+40)) >= 1<<48 {
		panic(oob{})
	}
	ox = *(*int64)(unsafe.Add(a, uint64(ae)+32))
	if gX == ox {
		goto gA
	}
	m.StepsLeft = c - 1
	Fn16485(m, l, gW, bA, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+10)) >= 1<<48 {
		panic(oob{})
	}
	jx = int32(*(*uint16)(unsafe.Add(a, uint64(l)+8)))
	if jx != 0 {
		jA = jx
		goto gB
	}
	oz = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	oA = *(*int64)(unsafe.Add(a, uint64(l)))
	eU = oz
	cN = oA + bA&4095
a4:
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+1)) >= 1<<48 {
		panic(oob{})
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint64(cN))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eU + 1
	ds = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sL = ds + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sL)
	aL = b + 51
	if guarded && uint64(aL+base.I64_extend_i32_u(ds)&255) >= m.MaxMem || !guarded && uint64(aL+base.I64_extend_i32_u(ds)&255)|(m.MemSize.Load()-uint64(aL+base.I64_extend_i32_u(ds)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aL+base.I64_extend_i32_u(ds)&255))) = uint8(jy)
	gY = *(*int64)(unsafe.Add(a, uint64(l1)))
	d3 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sM != 0 {
		goto gC
	}
	bB = d3
gD:
	af = gY + int64(uint64(bB)>>6)&16320 + 592144
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+8)) >= 1<<48 {
		panic(oob{})
	}
	oB = *(*int64)(unsafe.Add(a, uint64(af)))
	gZ = int64(uint64(bB) >> 12)
	if oB == gZ {
		goto gE
	}
	if !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+40)) >= 1<<48 {
		panic(oob{})
	}
	oC = *(*int64)(unsafe.Add(a, uint64(af)+32))
	if oC == gZ {
		goto gF
	}
	m.StepsLeft = c - 1
	Fn16485(m, l, gY, bB, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+10)) >= 1<<48 {
		panic(oob{})
	}
	jz = int32(*(*uint16)(unsafe.Add(a, uint64(l)+8)))
	if jz == 0 {
		goto gG
	}
	jA = jz
gB:
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(av)+2)) = uint16(jA)
	goto aV
y:
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+1)) >= 1<<48 {
		panic(oob{})
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint64(cO))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eV + 1
	sN = 0
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(av)+2)) = uint16(sN)
	sO = jB<<8 | jy
	*(*uint16)(unsafe.Add(a, uint64(av))) = uint16(sO)
	dt = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sP = dt + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sP)
	if guarded && uint64(aL+base.I64_extend_i32_u(dt)&255) >= m.MaxMem || !guarded && uint64(aL+base.I64_extend_i32_u(dt)&255)|(m.MemSize.Load()-uint64(aL+base.I64_extend_i32_u(dt)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aL+base.I64_extend_i32_u(dt)&255))) = uint8(jB)
	goto aV
gE:
	if !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+16)) >= 1<<48 {
		panic(oob{})
	}
	oG = *(*int64)(unsafe.Add(a, uint64(af)+8))
	eV = d3
	cO = oG + bB
	goto y
gF:
	if !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+48)) >= 1<<48 {
		panic(oob{})
	}
	oF = *(*int64)(unsafe.Add(a, uint64(af)+40))
	eV = d3
	cO = oF + bB
	goto y
gG:
	oD = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	oE = *(*int64)(unsafe.Add(a, uint64(l)))
	eV = oD
	cO = oE + bB&4095
	goto y
gx:
	bA = d2 & 4294967295
	goto gy
gz:
	if !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+16)) >= 1<<48 {
		panic(oob{})
	}
	ow = *(*int64)(unsafe.Add(a, uint64(ae)+8))
	eU = d2
	cN = ow + bA
	goto a4
gA:
	if !guarded && uint64(ae)|(m.MemSize.Load()-uint64(ae+48)) >= 1<<48 {
		panic(oob{})
	}
	oy = *(*int64)(unsafe.Add(a, uint64(ae)+40))
	eU = d2
	cN = oy + bA
	goto a4
gC:
	bB = d3 & 4294967295
	goto gD
fC:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jC)
	goto a
fz:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jD)
	goto a
fw:
	cP = 0
gH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	g0 = *(*int64)(unsafe.Add(a, uint64(l1)))
	d4 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sR != 0 {
		goto gI
	}
	bC = d4
gJ:
	ag = g0 + int64(uint64(bC)>>6)&16320 + 592144
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	oK = *(*int64)(unsafe.Add(a, uint64(ag)))
	g1 = int64(uint64(bC) >> 12)
	if oK == g1 {
		goto gK
	}
	if !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+40)) >= 1<<48 {
		panic(oob{})
	}
	oM = *(*int64)(unsafe.Add(a, uint64(ag)+32))
	if g1 == oM {
		goto gL
	}
	m.StepsLeft = c - 1
	Fn16485(m, f+16, g0, bC, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+26)) >= 1<<48 {
		panic(oob{})
	}
	jE = int32(*(*uint16)(unsafe.Add(a, uint64(f)+24)))
	if jE != 0 {
		goto gM
	}
	oO = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	oP = *(*int64)(unsafe.Add(a, uint64(f)+16))
	eW = oO
	cQ = oP + bC&4095
a5:
	if guarded && uint64(cQ) >= m.MaxMem || !guarded && uint64(cQ)|(m.MemSize.Load()-uint64(cQ+1)) >= 1<<48 {
		panic(oob{})
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint64(cQ))))
	g2 = 1
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eW + g2
	c8 = 8
	if guarded && uint64(f+c8+cP) >= m.MaxMem || !guarded && uint64(f+c8+cP)|(m.MemSize.Load()-uint64(f+c8+cP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(f+c8+cP))) = uint8(jF)
	du = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sS = du + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sS)
	if guarded && uint64(b+51+base.I64_extend_i32_u(du)&255) >= m.MaxMem || !guarded && uint64(b+51+base.I64_extend_i32_u(du)&255)|(m.MemSize.Load()-uint64(b+51+base.I64_extend_i32_u(du)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b+51+base.I64_extend_i32_u(du)&255))) = uint8(jF)
	g3 = cP + g2
	if g3 != c8 {
		cP = g3
		goto gH
	}
	sT = 0
	if !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aM)+8)) = uint16(sT)
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	oQ = *(*int64)(unsafe.Add(a, uint64(f)+8))
	*(*int64)(unsafe.Add(a, uint64(aM))) = oQ
	goto aU
gM:
	if !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aM)+8)) = uint16(jE)
	goto aU
gI:
	bC = d4 & 4294967295
	goto gJ
gK:
	if !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+16)) >= 1<<48 {
		panic(oob{})
	}
	oL = *(*int64)(unsafe.Add(a, uint64(ag)+8))
	eW = d4
	cQ = oL + bC
	goto a5
gL:
	if !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+48)) >= 1<<48 {
		panic(oob{})
	}
	oN = *(*int64)(unsafe.Add(a, uint64(ag)+40))
	eW = d4
	cQ = oN + bC
	goto a5
fx:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jG)
	goto a
fp:
	g4 = *(*int64)(unsafe.Add(a, uint64(l1)))
	d5 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sV != 0 {
		goto gN
	}
	bD = d5
gO:
	ah = g4 + int64(uint64(bD)>>6)&16320 + 592144
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	oV = *(*int64)(unsafe.Add(a, uint64(ah)))
	g5 = int64(uint64(bD) >> 12)
	if oV == g5 {
		goto gP
	}
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+40)) >= 1<<48 {
		panic(oob{})
	}
	oX = *(*int64)(unsafe.Add(a, uint64(ah)+32))
	if g5 == oX {
		goto gQ
	}
	m.StepsLeft = c - 1
	Fn16485(m, n, g4, bD, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+10)) >= 1<<48 {
		panic(oob{})
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint64(n)+8)))
	if jH != 0 {
		jK = jH
		goto gR
	}
	oZ = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	o0 = *(*int64)(unsafe.Add(a, uint64(n)))
	eX = oZ
	cR = o0 + bD&4095
a6:
	if guarded && uint64(cR) >= m.MaxMem || !guarded && uint64(cR)|(m.MemSize.Load()-uint64(cR+1)) >= 1<<48 {
		panic(oob{})
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint64(cR))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eX + 1
	dv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	sW = dv + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(sW)
	aN = b + 51
	if guarded && uint64(aN+base.I64_extend_i32_u(dv)&255) >= m.MaxMem || !guarded && uint64(aN+base.I64_extend_i32_u(dv)&255)|(m.MemSize.Load()-uint64(aN+base.I64_extend_i32_u(dv)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aN+base.I64_extend_i32_u(dv)&255))) = uint8(jI)
	g6 = *(*int64)(unsafe.Add(a, uint64(l1)))
	d6 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	sX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if sX != 0 {
		goto gS
	}
	bE = d6
gT:
	ai = g6 + int64(uint64(bE)>>6)&16320 + 592144
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+8)) >= 1<<48 {
		panic(oob{})
	}
	o1 = *(*int64)(unsafe.Add(a, uint64(ai)))
	g7 = int64(uint64(bE) >> 12)
	if o1 == g7 {
		goto gU
	}
	if !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+40)) >= 1<<48 {
		panic(oob{})
	}
	o2 = *(*int64)(unsafe.Add(a, uint64(ai)+32))
	if o2 == g7 {
		goto gV
	}
	m.StepsLeft = c - 1
	Fn16485(m, n, g6, bE, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+10)) >= 1<<48 {
		panic(oob{})
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint64(n)+8)))
	if jJ == 0 {
		goto gW
	}
	jK = jJ
gR:
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aw)+2)) = uint16(jK)
	goto aS
z:
	if guarded && uint64(cS) >= m.MaxMem || !guarded && uint64(cS)|(m.MemSize.Load()-uint64(cS+1)) >= 1<<48 {
		panic(oob{})
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint64(cS))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = eY + 1
	sY = 0
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aw)+2)) = uint16(sY)
	sZ = jL<<8 | jI
	*(*uint16)(unsafe.Add(a, uint64(aw))) = uint16(sZ)
	dw = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	s0 = dw + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(s0)
	if guarded && uint64(aN+base.I64_extend_i32_u(dw)&255) >= m.MaxMem || !guarded && uint64(aN+base.I64_extend_i32_u(dw)&255)|(m.MemSize.Load()-uint64(aN+base.I64_extend_i32_u(dw)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aN+base.I64_extend_i32_u(dw)&255))) = uint8(jL)
	goto aS
gU:
	if !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+16)) >= 1<<48 {
		panic(oob{})
	}
	o6 = *(*int64)(unsafe.Add(a, uint64(ai)+8))
	eY = d6
	cS = o6 + bE
	goto z
gV:
	if !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+48)) >= 1<<48 {
		panic(oob{})
	}
	o5 = *(*int64)(unsafe.Add(a, uint64(ai)+40))
	eY = d6
	cS = o5 + bE
	goto z
gW:
	o3 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	o4 = *(*int64)(unsafe.Add(a, uint64(n)))
	eY = o3
	cS = o4 + bE&4095
	goto z
gN:
	bD = d5 & 4294967295
	goto gO
gP:
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+16)) >= 1<<48 {
		panic(oob{})
	}
	oW = *(*int64)(unsafe.Add(a, uint64(ah)+8))
	eX = d5
	cR = oW + bD
	goto a6
gQ:
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+48)) >= 1<<48 {
		panic(oob{})
	}
	oY = *(*int64)(unsafe.Add(a, uint64(ah)+40))
	eX = d5
	cR = oY + bD
	goto a6
gS:
	bE = d6 & 4294967295
	goto gT
fq:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jM)
	goto a
fr:
	bF = d7 & 4294967295
	goto fs
ft:
	if !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+16)) >= 1<<48 {
		panic(oob{})
	}
	o9 = *(*int64)(unsafe.Add(a, uint64(aj)+8))
	eZ = d7
	b8 = fB
	cT = o9 + bF
	goto aT
fu:
	if !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+48)) >= 1<<48 {
		panic(oob{})
	}
	pb = *(*int64)(unsafe.Add(a, uint64(aj)+40))
	eZ = d7
	b8 = fB
	cT = pb + bF
	goto aT
gX:
	ps = int64(*(*uint32)(unsafe.Add(a, uint64(b)+676)))
	he = ps
	goto fm
fj:
	m.StepsLeft = c - 1
	Fn16642(m, b+676, l1, b)
	a = m.M
	c = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+682)) >= 1<<48 {
		panic(oob{})
	}
	jP = int32(*(*uint16)(unsafe.Add(a, uint64(b)+680)))
	if jP == 0 {
		goto gX
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jP)
	goto a
fk:
	ha = *(*int64)(unsafe.Add(a, uint64(l1)))
	d8 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if s6 != 0 {
		goto gY
	}
	bG = d8
gZ:
	ak = ha + int64(uint64(bG)>>6)&16320 + 592144
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+8)) >= 1<<48 {
		panic(oob{})
	}
	pf = *(*int64)(unsafe.Add(a, uint64(ak)))
	hb = int64(uint64(bG) >> 12)
	if pf == hb {
		goto g0
	}
	if !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+40)) >= 1<<48 {
		panic(oob{})
	}
	ph = *(*int64)(unsafe.Add(a, uint64(ak)+32))
	if hb == ph {
		goto g1
	}
	m.StepsLeft = c - 1
	Fn16485(m, o, ha, bG, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint64(o)+8)))
	if jQ != 0 {
		jT = jQ
		goto g2
	}
	pj = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	pk = *(*int64)(unsafe.Add(a, uint64(o)))
	e0 = pj
	cU = pk + bG&4095
a7:
	if guarded && uint64(cU) >= m.MaxMem || !guarded && uint64(cU)|(m.MemSize.Load()-uint64(cU+1)) >= 1<<48 {
		panic(oob{})
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint64(cU))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = e0 + 1
	dx = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	s7 = dx + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(s7)
	aO = b + 51
	if guarded && uint64(aO+base.I64_extend_i32_u(dx)&255) >= m.MaxMem || !guarded && uint64(aO+base.I64_extend_i32_u(dx)&255)|(m.MemSize.Load()-uint64(aO+base.I64_extend_i32_u(dx)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aO+base.I64_extend_i32_u(dx)&255))) = uint8(jR)
	hc = *(*int64)(unsafe.Add(a, uint64(l1)))
	d9 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	s8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if s8 != 0 {
		goto g3
	}
	bH = d9
g4:
	al = hc + int64(uint64(bH)>>6)&16320 + 592144
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+8)) >= 1<<48 {
		panic(oob{})
	}
	pl = *(*int64)(unsafe.Add(a, uint64(al)))
	hd = int64(uint64(bH) >> 12)
	if pl == hd {
		goto g5
	}
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+40)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int64)(unsafe.Add(a, uint64(al)+32))
	if pm == hd {
		goto g6
	}
	m.StepsLeft = c - 1
	Fn16485(m, o, hc, bH, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint64(o)+8)))
	if jS == 0 {
		goto g7
	}
	jT = jS
g2:
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ax)+2)) = uint16(jT)
	goto aQ
A:
	if guarded && uint64(cV) >= m.MaxMem || !guarded && uint64(cV)|(m.MemSize.Load()-uint64(cV+1)) >= 1<<48 {
		panic(oob{})
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint64(cV))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = e1 + 1
	s9 = 0
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ax)+2)) = uint16(s9)
	ta = jU<<8 | jR
	*(*uint16)(unsafe.Add(a, uint64(ax))) = uint16(ta)
	dy = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	tb = dy + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(tb)
	if guarded && uint64(aO+base.I64_extend_i32_u(dy)&255) >= m.MaxMem || !guarded && uint64(aO+base.I64_extend_i32_u(dy)&255)|(m.MemSize.Load()-uint64(aO+base.I64_extend_i32_u(dy)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aO+base.I64_extend_i32_u(dy)&255))) = uint8(jU)
	goto aQ
g5:
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+16)) >= 1<<48 {
		panic(oob{})
	}
	pq = *(*int64)(unsafe.Add(a, uint64(al)+8))
	e1 = d9
	cV = pq + bH
	goto A
g6:
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+48)) >= 1<<48 {
		panic(oob{})
	}
	pp = *(*int64)(unsafe.Add(a, uint64(al)+40))
	e1 = d9
	cV = pp + bH
	goto A
g7:
	pn = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	po = *(*int64)(unsafe.Add(a, uint64(o)))
	e1 = pn
	cV = po + bH&4095
	goto A
gY:
	bG = d8 & 4294967295
	goto gZ
g0:
	if !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+16)) >= 1<<48 {
		panic(oob{})
	}
	pg = *(*int64)(unsafe.Add(a, uint64(ak)+8))
	e0 = d8
	cU = pg + bG
	goto a7
g1:
	if !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+48)) >= 1<<48 {
		panic(oob{})
	}
	pi = *(*int64)(unsafe.Add(a, uint64(ak)+40))
	e0 = d8
	cU = pi + bG
	goto a7
g3:
	bH = d9 & 4294967295
	goto g4
fl:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(jV)
	goto a
fn:
	hf = *(*int64)(unsafe.Add(a, uint64(l1)))
	ea = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	td = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if td != 0 {
		goto g8
	}
	bI = ea
g9:
	am = hf + int64(uint64(bI)>>6)&16320 + 592144
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	pu = *(*int64)(unsafe.Add(a, uint64(am)))
	hg = int64(uint64(bI) >> 12)
	if pu == hg {
		goto ha
	}
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+40)) >= 1<<48 {
		panic(oob{})
	}
	pw = *(*int64)(unsafe.Add(a, uint64(am)+32))
	if hg == pw {
		goto hb
	}
	m.StepsLeft = c - 1
	Fn16485(m, p, hf, bI, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+10)) >= 1<<48 {
		panic(oob{})
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint64(p)+8)))
	if jW != 0 {
		jZ = jW
		goto hc
	}
	py = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	pz = *(*int64)(unsafe.Add(a, uint64(p)))
	e2 = py
	cW = pz + bI&4095
a8:
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+1)) >= 1<<48 {
		panic(oob{})
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint64(cW))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = e2 + 1
	dz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	te = dz + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(te)
	aP = b + 51
	if guarded && uint64(aP+base.I64_extend_i32_u(dz)&255) >= m.MaxMem || !guarded && uint64(aP+base.I64_extend_i32_u(dz)&255)|(m.MemSize.Load()-uint64(aP+base.I64_extend_i32_u(dz)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aP+base.I64_extend_i32_u(dz)&255))) = uint8(jX)
	hh = *(*int64)(unsafe.Add(a, uint64(l1)))
	eb = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	tf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+16)))
	if tf != 0 {
		goto hd
	}
	bJ = eb
he:
	an = hh + int64(uint64(bJ)>>6)&16320 + 592144
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+8)) >= 1<<48 {
		panic(oob{})
	}
	pA = *(*int64)(unsafe.Add(a, uint64(an)))
	hi = int64(uint64(bJ) >> 12)
	if pA == hi {
		goto hf
	}
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+40)) >= 1<<48 {
		panic(oob{})
	}
	pB = *(*int64)(unsafe.Add(a, uint64(an)+32))
	if pB == hi {
		goto hg
	}
	m.StepsLeft = c - 1
	Fn16485(m, p, hh, bJ, 2)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+10)) >= 1<<48 {
		panic(oob{})
	}
	jY = int32(*(*uint16)(unsafe.Add(a, uint64(p)+8)))
	if jY == 0 {
		goto hh
	}
	jZ = jY
hc:
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ay)+2)) = uint16(jZ)
	goto aR
B:
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+1)) >= 1<<48 {
		panic(oob{})
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint64(cX))))
	*(*int64)(unsafe.Add(a, uint64(l1)+8)) = e3 + 1
	tg = 0
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ay)+2)) = uint16(tg)
	th = j0<<8 | jX
	*(*uint16)(unsafe.Add(a, uint64(ay))) = uint16(th)
	dA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+35)))
	ti = dA + 1
	*(*uint8)(unsafe.Add(a, uint64(b)+35)) = uint8(ti)
	if guarded && uint64(aP+base.I64_extend_i32_u(dA)&255) >= m.MaxMem || !guarded && uint64(aP+base.I64_extend_i32_u(dA)&255)|(m.MemSize.Load()-uint64(aP+base.I64_extend_i32_u(dA)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aP+base.I64_extend_i32_u(dA)&255))) = uint8(j0)
	goto aR
hf:
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+16)) >= 1<<48 {
		panic(oob{})
	}
	pF = *(*int64)(unsafe.Add(a, uint64(an)+8))
	e3 = eb
	cX = pF + bJ
	goto B
hg:
	if !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+48)) >= 1<<48 {
		panic(oob{})
	}
	pE = *(*int64)(unsafe.Add(a, uint64(an)+40))
	e3 = eb
	cX = pE + bJ
	goto B
hh:
	pC = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	pD = *(*int64)(unsafe.Add(a, uint64(p)))
	e3 = pC
	cX = pD + bJ&4095
	goto B
g8:
	bI = ea & 4294967295
	goto g9
ha:
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+16)) >= 1<<48 {
		panic(oob{})
	}
	pv = *(*int64)(unsafe.Add(a, uint64(am)+8))
	e2 = ea
	cW = pv + bI
	goto a8
hb:
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+48)) >= 1<<48 {
		panic(oob{})
	}
	px = *(*int64)(unsafe.Add(a, uint64(am)+40))
	e2 = ea
	cW = px + bI
	goto a8
hd:
	bJ = eb & 4294967295
	goto he
fo:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+74)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+72)) = uint16(j1)
	goto a
ff:
	bK = ec & 4294967295
	goto fg
fh:
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+16)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int64)(unsafe.Add(a, uint64(ao)+8))
	e4 = ec
	b9 = fA
	cY = pI + bK
	goto aO
fi:
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+48)) >= 1<<48 {
		panic(oob{})
	}
	pK = *(*int64)(unsafe.Add(a, uint64(ao)+40))
	e4 = ec
	b9 = fA
	cY = pK + bK
	goto aO
}
func Fn16481(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var a7, b, id, ie, ig, bU, G, c, a8, bV, ih, ii, ij, dy, dz, dA int64
	var dB, aN, cF, dC, dD, ac, ik, il, im, in, dE, cG, bW, cH, dF, cI int64
	var a9, dG, dH, io, dI, dJ, dK, cJ, ba, dL, ad, H, bX, bY, ip, dM int64
	var bZ, cK, b0, x, ax, o, y, iq, ir, is, b1, dN, dO, dP, s, dQ int64
	var bb, ae, it, dR, ay, iu, az, iv, iw, t, ix, p, dS, F, dT, dU int64
	var cL, iy, iz, bc, iA, iB, iC, I, aO, aA, iD, iE, iF, dV, af, ag int64
	var bd, iG, be, iH, bf, iI, bg, iJ, bh, iK, bi, iL, bj, iM, bk, iN int64
	var aP, J, K, iO, ah, ai, h, dW, iP, dX, iQ, iR, dY, dZ, aQ, d0 int64
	var cM, aj, iS, iT, iU, iV, d1, cN, cO, b2, d2, cP, d3, bl, d4, iW int64
	var d5, d6, d7, cQ, bm, aR, bn, L, aB, iX, d8, aS, bo, N, cR, d9 int64
	var iY, ea, aT, bp, O, cS, b3, iZ, eb, aU, bq, P, cT, i0, cU, Q int64
	var br, aV, cV, i1, ec, ed, aW, bs, R, cW, i2, ee, ef, aX, aY, eg int64
	var eh, aZ, bt, S, bu, i3, ei, a0, T, bv, cX, i4, cY, cZ, ej, ek int64
	var bw, w, i5, b4, b5, i6, el, b6, c0, b7, U, em, aC, q, z, i7 int64
	var i8, i9, ja, bx, jb, by, c1, b8, b9, jc, en, ca, c2, cb, V, aD int64
	var r, A, jd, je, jf, eo, bz, cc, ep, cd, bA, bB, ak, al, am, c3 int64
	var c4, jg, a1, ce, eq, jh, er, ji, es, jj, et, jk, eu, jl, ev, jm int64
	var ew, jn, c5, ex, ey, ez, eA, c6, eB, eC, eD, eE, eF, jo, eG, jp int64
	var eH, jq, eI, jr, eJ, js, eK, jt, eL, ju, jv, jw, jx, jy, jz, jA int64
	var jB, eM, bC, jC, aE, jD, cf, jE, eN, eO, eP, eQ, eR, eS, eT, a2 int64
	var jF, eU, jG, c7, c8, bD, cg, eV, jH, jI, jJ, bE, jK, eW, jL, eX int64
	var c9, ch, a3, an, aF, a4, jM, jN, jO, ci, cj, da, u, aG, jP, ck int64
	var jQ, aH, bF, D, eY, db, jR, jS, jT, eZ, jU, cl, aI, e0, e1, jV int64
	var e2, jW, e3, jX, e4, jY, e5, jZ, e6, j0, e7, j1, e8, j2, e9, j3 int64
	var fa, j4, fb, j5, fc, j6, fd, j7, fe, j8, cm, ff, fg, fh, B, fi int64
	var bG, ao, j9, fj, aJ, ka, aK, kb, cn, bH, kc, kd, fk, bI, co, fl int64
	var fm, fn, C, fo, bJ, ap, ke, fp, aL, kf, aM, kg, cp, fq, kh, fr int64
	var ki, fs, kj, ft, kk, fu, kl, fv, km, fw, kn, fx, ko, fy, kp, fz int64
	var kq, fA, kr, fB, ks, fC, kt, fD, ku, e, bK int64
	var fE, fF, fG, k, j, dc, bL, bM, dd, bN, kv, kw, kx, fH, fI, cq int32
	var fJ, fK, ky, cr, fL, fM, kz, kA, cs, kB, kC, kD, kE, kF, de, fN int32
	var kG, fO, df, kH, fP, fQ, fR, fS, W, fT, fU, fV, kI, fW, dg, fX int32
	var E, ct, cu, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int32
	var kJ, gb, kK, gc, gd, kL, ge, kM, gf, gg, gh, kN, gi, cv, gj, gk int32
	var kO, cw, gl, gm, kP, kQ, kR, kS, kT, kU, kV, gn, gp, i, dh, aq int32
	var a5, di, bO, cx, kW, kX, kY, kZ, k0, dj, gq, k1, gr, dk, k2, gs int32
	var gt, gu, gv, X, gw, gx, gy, k3, gz, dl, gA, l, cy, gB, gC, gD int32
	var cz, gE, gF, gG, gH, gI, gJ, gK, gL, dm, gM, k4, k5, k6, k7, cA int32
	var k8, k9, la, lb, lc, dn, gN, ld, gO, do, le, gP, gQ, gR, gS, Y int32
	var gT, gU, gV, lf, gW, dp, gX, n, cB, cC, gY, gZ, g0, g1, g2, g3 int32
	var g4, g5, g6, g7, g8, lg, lh, li, lj, bP, g9, ha, hb, ar, hc, hd int32
	var he, hf, Z, hg, aa, a6, lk, hh, ll, hi, hj, hk, bQ, hl, hm, hn int32
	var ab, ho, bR, dq, lm, hp, ln, hq, hr, dr, as, cD, hs, lo, lp, lq int32
	var lr, ls, ht, hu, hv, hw, hx, hy, lt, lu, lv, lw, hz, hA, lx, ds int32
	var dt, ly, lz, lA, lB, lC, lD, bS, hB, v, du, cE, hC, hD, hE, hF int32
	var hG, hH, hI, hJ, hK, hL, dv, hM, lE, dw, hN, hO, at, au, hP, hQ int32
	var hR, lF, hS, lG, hT, hU, hV, hW, hX, lH, lI, lJ, lK, bT, hY, hZ int32
	var h0, lL, lM, lN, lO, h1, h2, h3, lP, h4, lQ, h5, h6, h7, h8, h9 int32
	var lR, lS, ia, ib, av, aw, dx, ic, f, g int32
	_, _, _, _, _ = kv, lk, ll, lm, ln
	a7 = m.G0
	b = a7 - 560
	m.G0 = b
	if guarded && uint64(l2+59) >= m.MaxMem || !guarded && uint64(l2+59)|(m.MemSize.Load()-uint64(l2+59+8)) >= 1<<48 {
		panic(oob{})
	}
	id = *(*int64)(unsafe.Add(a, uint64(l2+59)))
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+8))) = id
	if guarded && uint64(l2 - -64) >= m.MaxMem || !guarded && uint64(l2 - -64)|(m.MemSize.Load()-uint64(l2 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	ie = *(*int64)(unsafe.Add(a, uint64(l2 - -64)))
	if !guarded && uint64(b+13)|(m.MemSize.Load()-uint64(b+13+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+13))) = ie
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+59)) >= 1<<48 {
		panic(oob{})
	}
	ig = *(*int64)(unsafe.Add(a, uint64(l2)+51))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b))) = ig
	fE = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+33)))
	fF = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+30)))
	fG = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+32)))
	bU = *(*int64)(unsafe.Add(a, uint64(l2)+34))
	k = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+49)))
	j = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+48)))
	dc = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+42)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+29)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+28)))
	dd = *(*int32)(unsafe.Add(a, uint64(l2)+24))
	G = *(*int64)(unsafe.Add(a, uint64(l2)+16))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	c = *(*int64)(unsafe.Add(a, uint64(l1)))
	bN = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+50)))
	kv = base.B2i32(bN&3 != 1)
	if bN&3 != 1 {
		goto n
	}
	if k != 119 {
		goto n
	}
	if (fF|fG)&1 != 0 {
		goto n
	}
	if fE&1 != 0 {
		goto n
	}
	kw = 65535
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(kw)
	if !guarded && m.MemSize.Load() < uint64(_consts[66]) {
		panic(oob{})
	}
	kx = *(*int32)(unsafe.Add(a, _consts[67]))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = kx
d:
	m.G0 = b + 560
	m.StepsLeft = d
	return
n:
	fH = 1
	if fE&fH != 0 {
		goto ae
	}
	fI = fF & fH
af:
	if fG&1 != 0 {
		goto ag
	}
	cq = fI
ah:
	a8 = int64(uint64(bU) >> 16)
	if bN&3 != 1 {
		goto F
	}
	if cq != 0 {
		goto F
	}
	fJ = k - 112
	if uint32(fJ) <= 15 {
		goto ai
	}
aj:
	if uint32(k-196) < 2 {
		goto h
	}
	if 240 < uint32(k) {
		goto h
	}
	gn = k & 240
	if gn == 224 {
		goto h
	}
	if uint32((k+41)&255) < 9 {
		goto h
	}
	if uint32((k+47)&255) < 5 {
		goto h
	}
	if gn == 96 {
		goto h
	}
	if 5 < uint32((k-113)&255) {
		goto j
	}
h:
	ek = int64(uint64(bU) >> 32)
	gp = int32(uint32(j) >> 3)
	i = gp & 7
	dh = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+47)))
	switch k - 108 {
	case 0, 1:
		goto ak
	case 2:
		goto al
	case 3:
		goto am
	case 4:
		goto an
	case 5, 6, 7:
		goto ao
	default:
	case 18:
		goto ap
	case 19:
		goto aq
	case 88:
		goto ar
	case 89:
		goto as
	case 107:
		goto at
	case 123:
		goto au
	case 139:
		goto av
	}
	jv = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+58)))
	jw = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+57)))
	jx = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+56)))
	jy = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+55)))
	jz = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+54)))
	jA = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+53)))
	jB = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+52)))
	eM = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+51)))
	cD = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+35)))
	bC = c + base.I64_extend_i32_u(i)<<4
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+328)) >= 1<<48 {
		panic(oob{})
	}
	jC = *(*int64)(unsafe.Add(a, uint64(bC)+320))
	m.StepsLeft = d - 1
	Fn16513(m, b+424, l1, l2, l3)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+434)) >= 1<<48 {
		panic(oob{})
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint64(b)+432)))
	if hs != 0 {
		f = k
		g = hs
		goto b
	}
	aE = 0
	if !guarded && uint64(b+456)|(m.MemSize.Load()-uint64(b+456+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+456))) = aE
	if !guarded && uint64(b+464)|(m.MemSize.Load()-uint64(b+464+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+464))) = aE
	if !guarded && uint64(b+488)|(m.MemSize.Load()-uint64(b+488+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+488))) = aE
	if !guarded && uint64(b+496)|(m.MemSize.Load()-uint64(b+496+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+496))) = aE
	*(*int64)(unsafe.Add(a, uint64(b)+448)) = aE
	*(*int64)(unsafe.Add(a, uint64(b)+440)) = jC
	*(*int64)(unsafe.Add(a, uint64(b)+480)) = aE
	jD = *(*int64)(unsafe.Add(a, uint64(b)+424))
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = jD
	m.StepsLeft = d - 1
	Fn16514(m, b+504, k, b+440, b+472, 8)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+537)) >= 1<<48 {
		panic(oob{})
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint64(b)+536)))
	if lo != 0 {
		goto aw
	}
	ht = cD & 255
	if ht == 0 {
		e = aE
		goto a
	}
	if ht == 1 {
		goto ax
	}
	eN = jB<<8 | eM
	hu = cD & 255
	if hu == 2 {
		e = eN
		goto a
	}
	eO = jA<<16 | eN
	if hu == 3 {
		e = eO
		goto a
	}
	eP = jz<<24 | eO
	hv = cD & 255
	if hv == 4 {
		e = eP
		goto a
	}
	eQ = jy<<32 | eP
	if hv == 5 {
		e = eQ
		goto a
	}
	eR = jx<<40 | eQ
	hw = cD & 255
	if hw == 6 {
		e = eR
		goto a
	}
	eS = jw<<48 | eR
	if hw == 7 {
		e = eS
		goto a
	}
	e = jv<<56 | eS
a:
	if !guarded && uint64(l1+8)|(m.MemSize.Load()-uint64(l1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	bK = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bK)+16)) = e
	*(*int32)(unsafe.Add(a, uint64(bK)+8)) = 3
	dx = 2
G:
	ic = dx & 3
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+23)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+22)) = uint8(ic)
	f = ic
	g = 0
b:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(g)
	goto d
ae:
	fI = 2
	goto af
ag:
	cq = 3
	goto ah
ay:
	aw = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+35)))
	if aw == 0 {
		goto az
	}
	fx = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+51)))
	if aw == 1 {
		e = fx
		goto a
	}
	ko = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+52)))
	fy = ko<<8 | fx
	if aw == 2 {
		e = fy
		goto a
	}
	kp = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+53)))
	fz = kp<<16 | fy
	if aw == 3 {
		e = fz
		goto a
	}
	kq = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+54)))
	fA = kq<<24 | fz
	if aw == 4 {
		e = fA
		goto a
	}
	kr = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+55)))
	fB = kr<<32 | fA
	if aw == 5 {
		e = fB
		goto a
	}
	ks = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+56)))
	fC = ks<<40 | fB
	if aw == 6 {
		e = fC
		goto a
	}
	kt = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+57)))
	fD = kt<<48 | fC
	if aw == 7 {
		e = fD
		goto a
	}
	ku = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+58)))
	e = ku<<56 | fD
	goto a
aA:
	av = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+35)))
	if av == 0 {
		goto aB
	}
	fq = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+51)))
	if av == 1 {
		e = fq
		goto a
	}
	kh = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+52)))
	fr = kh<<8 | fq
	if av == 2 {
		e = fr
		goto a
	}
	ki = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+53)))
	fs = ki<<16 | fr
	if av == 3 {
		e = fs
		goto a
	}
	kj = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+54)))
	ft = kj<<24 | fs
	if av == 4 {
		e = ft
		goto a
	}
	kk = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+55)))
	fu = kk<<32 | ft
	if av == 5 {
		e = fu
		goto a
	}
	kl = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+56)))
	fv = kl<<40 | fu
	if av == 6 {
		e = fv
		goto a
	}
	km = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+57)))
	fw = km<<48 | fv
	if av == 7 {
		e = fw
		goto a
	}
	kn = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+58)))
	e = kn<<56 | fw
	goto a
aC:
	ia = 3
	if l == ia {
		goto aD
	}
	ib = 2
aE:
	f = l
	g = ib
	goto b
c:
	if !guarded && m.MemSize.Load() < uint64(_consts[68]) {
		panic(oob{})
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	if h8&3 != 0 {
		dx = h8
		goto G
	}
	h9 = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(h9)
	lR = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	lS = lR & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(lS)
	dx = h9
	goto G
w:
	fo = int64(uint64(C) >> 12)
	bJ = fo & 16383
	lP = int32(*(*uint8)(unsafe.Add(a, uint64(q)+138)))
	if lP&4 == 0 {
		goto H
	}
	if C&7 == 0 {
		goto H
	}
	ap = U + 263944
	if guarded && uint64(ap+bJ<<4) >= m.MaxMem || !guarded && uint64(ap+bJ<<4)|(m.MemSize.Load()-uint64(ap+bJ<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	ke = *(*int64)(unsafe.Add(a, uint64(ap+bJ<<4)))
	if fo != ke&9223372036854775807 {
		goto aF
	}
	h5 = cy
aG:
	fp = C + 7
	if h5 != 0 {
		goto aH
	}
	aL = fp
aI:
	if guarded && uint64(ap+int64(uint64(aL)>>8)&262128) >= m.MaxMem || !guarded && uint64(ap+int64(uint64(aL)>>8)&262128)|(m.MemSize.Load()-uint64(ap+int64(uint64(aL)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kf = *(*int64)(unsafe.Add(a, uint64(ap+int64(uint64(aL)>>8)&262128)))
	if kf&9223372036854775807 != int64(uint64(aL)>>12) {
		goto aJ
	}
aK:
	f = l
	g = 4
	goto b
o:
	fl = (aC - co) & 4294967295
	fm = fl + 7
	if guarded && uint64(q+z<<2) >= m.MaxMem || !guarded && uint64(q+z<<2)|(m.MemSize.Load()-uint64(q+z<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	h1 = *(*int32)(unsafe.Add(a, uint64(q+z<<2)+236))
	if cz&1024 != 0 {
		goto aL
	}
	if uint64(base.I64_extend_i32_u(h1)) < uint64(fm) {
		goto aC
	}
aM:
	C = aC & 4294967295
	goto w
I:
	lL = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(lL)
	lM = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	lN = lM & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(lN)
	bI = c + base.I64_extend_i32_u(i)<<4
	lO = 65535
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+330)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bI)+328)) = uint16(lO)
	*(*int64)(unsafe.Add(a, uint64(bI)+320)) = fk
	goto c
p:
	m.StepsLeft = d - 1
	Fn16480(m, b+360, l1, l2, l3, 32)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+370)) >= 1<<48 {
		panic(oob{})
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+368)))
	if h0 != 0 {
		f = k
		g = h0
		goto b
	}
	kd = int64(*(*uint32)(unsafe.Add(a, uint64(b)+360)))
	fk = kd
	goto I
aN:
	if base.I32_wrap_i64(a8)&1 == 0 {
		goto aO
	}
	if base.I32_wrap_i64(ek)&1 == 0 {
		goto p
	}
aP:
	m.StepsLeft = d - 1
	Fn16480(m, b+344, l1, l2, l3, 64)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+354)) >= 1<<48 {
		panic(oob{})
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint64(b)+352)))
	if hZ != 0 {
		f = k
		g = hZ
		goto b
	}
	kc = *(*int64)(unsafe.Add(a, uint64(b)+344))
	fk = kc
	goto I
q:
	m.StepsLeft = d - 1
	hY = Fn16483(m, l1, l2, l3, bT, ja)
	a = m.M
	d = m.StepsLeft
	if hY&65535 != 0 {
		f = bT
		g = hY
		goto b
	}
	goto c
J:
	bT = 64
	goto q
aQ:
	if bM&int32(uint32(bL&8)>>3) == 0 {
		bT = dm
		goto q
	}
	goto J
aR:
	lH = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(lH)
	lI = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	lJ = lI & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(lJ)
	bH = by + base.I64_extend_i32_u(j)&7<<4
	lK = 65535
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bH)+8)) = uint16(lK)
	*(*int64)(unsafe.Add(a, uint64(bH))) = c1
	goto c
aS:
	hW = 3
	if n == hW {
		goto aT
	}
	hX = 2
aU:
	f = n
	g = hX
	goto b
x:
	fi = int64(uint64(B) >> 12)
	bG = fi & 16383
	lF = int32(*(*uint8)(unsafe.Add(a, uint64(r)+138)))
	if lF&4 == 0 {
		goto K
	}
	if B&7 == 0 {
		goto K
	}
	ao = V + 263944
	if guarded && uint64(ao+bG<<4) >= m.MaxMem || !guarded && uint64(ao+bG<<4)|(m.MemSize.Load()-uint64(ao+bG<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int64)(unsafe.Add(a, uint64(ao+bG<<4)))
	if fi != j9&9223372036854775807 {
		goto aV
	}
	hT = cB
aW:
	fj = B + 7
	if hT != 0 {
		goto aX
	}
	aJ = fj
aY:
	if guarded && uint64(ao+int64(uint64(aJ)>>8)&262128) >= m.MaxMem || !guarded && uint64(ao+int64(uint64(aJ)>>8)&262128)|(m.MemSize.Load()-uint64(ao+int64(uint64(aJ)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int64)(unsafe.Add(a, uint64(ao+int64(uint64(aJ)>>8)&262128)))
	if ka&9223372036854775807 != int64(uint64(aJ)>>12) {
		goto aZ
	}
a0:
	f = n
	g = 4
	goto b
r:
	ff = (aD - cm) & 4294967295
	fg = ff + 7
	if guarded && uint64(r+A<<2) >= m.MaxMem || !guarded && uint64(r+A<<2)|(m.MemSize.Load()-uint64(r+A<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	hP = *(*int32)(unsafe.Add(a, uint64(r+A<<2)+236))
	if cC&1024 != 0 {
		goto a1
	}
	if uint64(base.I64_extend_i32_u(hP)) < uint64(fg) {
		goto aS
	}
a2:
	B = aD & 4294967295
	goto x
a3:
	au = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+35)))
	if au == 0 {
		goto a4
	}
	e8 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+51)))
	if au == 1 {
		e = e8
		goto a
	}
	j2 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+52)))
	e9 = j2<<8 | e8
	if au == 2 {
		e = e9
		goto a
	}
	j3 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+53)))
	fa = j3<<16 | e9
	if au == 3 {
		e = fa
		goto a
	}
	j4 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+54)))
	fb = j4<<24 | fa
	if au == 4 {
		e = fb
		goto a
	}
	j5 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+55)))
	fc = j5<<32 | fb
	if au == 5 {
		e = fc
		goto a
	}
	j6 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+56)))
	fd = j6<<40 | fc
	if au == 6 {
		e = fd
		goto a
	}
	j7 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+57)))
	fe = j7<<48 | fd
	if au == 7 {
		e = fe
		goto a
	}
	j8 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+58)))
	e = j8<<56 | fe
	goto a
a5:
	at = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+35)))
	if at == 0 {
		goto a6
	}
	e1 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+51)))
	if at == 1 {
		e = e1
		goto a
	}
	jV = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+52)))
	e2 = jV<<8 | e1
	if at == 2 {
		e = e2
		goto a
	}
	jW = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+53)))
	e3 = jW<<16 | e2
	if at == 3 {
		e = e3
		goto a
	}
	jX = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+54)))
	e4 = jX<<24 | e3
	if at == 4 {
		e = e4
		goto a
	}
	jY = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+55)))
	e5 = jY<<32 | e4
	if at == 5 {
		e = e5
		goto a
	}
	jZ = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+56)))
	e6 = jZ<<40 | e5
	if at == 6 {
		e = e6
		goto a
	}
	j0 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+57)))
	e7 = j0<<48 | e6
	if at == 7 {
		e = e7
		goto a
	}
	j1 = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+58)))
	e = j1<<56 | e7
	goto a
k:
	jK = *(*int64)(unsafe.Add(a, uint64(l1)))
	eW = l1 + 16
	jL = *(*int64)(unsafe.Add(a, uint64(eW)))
	eX = bE + c4
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+184)) >= 1<<48 {
		panic(oob{})
	}
	lD = *(*int32)(unsafe.Add(a, uint64(c)+180))
	if lD != 0 {
		goto a7
	}
	c9 = eX
a8:
	bS = base.I32_wrap_i64(a1)
	m.StepsLeft = d - 1
	hB = Fn16516(m, jK, jL, c9, base.I32_wrap_i64(int64(uint64(a1)>>56))&128|(base.I32_wrap_i64(int64(uint64(a1)>>49))&64|(base.I32_wrap_i64(int64(uint64(a1)>>42))&32|(base.I32_wrap_i64(int64(uint64(a1)>>35))&16|(int32(uint32(bS)>>14)&2|int32(uint32(bS)>>7)&1|int32(uint32(bS)>>21)&4|int32(uint32(bS)>>28)&8)))))
	a = m.M
	d = m.StepsLeft
	if hB&65535 != 0 {
		f = bS
		g = hB
		goto b
	}
	ch = 0
	a3 = c9
a9:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if int64(uint64(a1)>>(uint(ch)%64))&128 == 0 {
		goto y
	}
	an = *(*int64)(unsafe.Add(a, uint64(eW)))
	if guarded && uint64(an+9419456) >= m.MaxMem || !guarded && uint64(an+9419456)|(m.MemSize.Load()-uint64(an+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint64(an+9419456))))
	aF = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+184)) >= 1<<48 {
		panic(oob{})
	}
	du = *(*int32)(unsafe.Add(a, uint64(aF)+180))
	if du == 0 {
		goto L
	}
	if v == 0 {
		goto L
	}
	a4 = aF + base.I64_extend_i32_u(v-1)&255<<2
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+264)) >= 1<<48 {
		panic(oob{})
	}
	cE = *(*int32)(unsafe.Add(a, uint64(a4)+260))
	if cE&32768 == 0 {
		goto ba
	}
	if cE&2560 == 512 {
		goto bb
	}
	hE = 3
	if v == hE {
		goto bc
	}
	hF = 2
bd:
	f = v
	g = hF
	goto b
be:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+160)) >= 1<<48 {
		panic(oob{})
	}
	jJ = *(*int64)(unsafe.Add(a, uint64(c)+152))
	bE = jJ
	goto k
bf:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+168)) >= 1<<48 {
		panic(oob{})
	}
	jI = *(*int64)(unsafe.Add(a, uint64(c)+160))
	bE = jI
	goto k
bg:
	eV = 0
	if 3 < uint32((ar-1)&255) {
		bE = eV
		goto k
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+184)) >= 1<<48 {
		panic(oob{})
	}
	lC = *(*int32)(unsafe.Add(a, uint64(c)+180))
	if lC == 0 {
		bE = eV
		goto k
	}
	if guarded && uint64(c+base.I64_extend_i32_u(ar)&255<<2+216) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(ar)&255<<2+216)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(ar)&255<<2+216+4)) >= 1<<48 {
		panic(oob{})
	}
	jH = int64(*(*uint32)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(ar)&255<<2+216))))
	bE = jH
	goto k
l:
	cg = bw + 320
	ly = 65535
	if !guarded && uint64(cg)|(m.MemSize.Load()-uint64(cg+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cg)+8)) = uint16(ly)
	*(*int64)(unsafe.Add(a, uint64(cg))) = bD
	lz = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(lz)
	lA = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	lB = lA & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(lB)
	goto c
z:
	bD = base.I64_extend_i32_u(dt)<<48 | c8
	goto l
A:
	bD = base.I64_extend_i32_u(ds)<<32 | c7
	goto l
j:
	hz = 0
	if base.I32_wrap_i64(a8)&1 != 0 {
		goto bh
	}
	hA = bM & int32(uint32(bL&4)>>2)
bi:
	m.StepsLeft = d - 1
	Fn16515(m, b+308, l1, l2, l3, hz, hz, cq, int32(uint32(j)>>3)&7|hA<<3, 0)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+312)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int32)(unsafe.Add(a, uint64(b)+308))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = lx
	goto d
B:
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(aP)))
	if bN&3 == 2 {
		goto bj
	}
	ah = b + 480
	ai = b + 512
	h = G & 255
	if uint64(h) < 8 {
		goto bk
	}
	dW = 0
	if 15 < uint64(h) {
		aX = dW
		aY = dW
		goto i
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+512)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+504)) = H
	aR = h - 8
	bn = b + 504
	L = ai
bl:
	aB = 0
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L))) = aB
	if !guarded && uint64(L+16)|(m.MemSize.Load()-uint64(L+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(L+16))) = aB
	*(*int64)(unsafe.Add(a, uint64(L+8))) = aB
	if guarded && uint64(bn+aR&-8) >= m.MaxMem || !guarded && uint64(bn+aR&-8)|(m.MemSize.Load()-uint64(bn+aR&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	iX = *(*int64)(unsafe.Add(a, uint64(bn+aR&-8)))
	d8 = int64(uint64(iX)>>(uint(aR<<3)%64)) & 255
	if 7 <= uint64(h) {
		goto bm
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+480)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = J
	aS = h + 1
	bo = b + 472
	N = ah
bn:
	cR = 0
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N))) = cR
	if !guarded && uint64(N+16)|(m.MemSize.Load()-uint64(N+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(N+16))) = cR
	d9 = 8
	*(*int64)(unsafe.Add(a, uint64(N+d9))) = cR
	if guarded && uint64(bo+aS&-8) >= m.MaxMem || !guarded && uint64(bo+aS&-8)|(m.MemSize.Load()-uint64(bo+aS&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	iY = *(*int64)(unsafe.Add(a, uint64(bo+aS&-8)))
	ea = d8 | int64(uint64(iY)>>(uint(aS<<3)%64))<<(uint(d9)%64)&65280
	if 6 <= uint64(h) {
		goto bo
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+480)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = J
	aT = h + 2
	bp = b + 472
	O = ah
bp:
	cS = 0
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O))) = cS
	b3 = 16
	if !guarded && uint64(O+b3)|(m.MemSize.Load()-uint64(O+b3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O+b3))) = cS
	*(*int64)(unsafe.Add(a, uint64(O+8))) = cS
	if guarded && uint64(bp+aT&-8) >= m.MaxMem || !guarded && uint64(bp+aT&-8)|(m.MemSize.Load()-uint64(bp+aT&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	iZ = *(*int64)(unsafe.Add(a, uint64(bp+aT&-8)))
	eb = ea | int64(uint64(iZ)>>(uint(aT<<3)%64))<<(uint(b3)%64)&16711680
	if 5 <= uint64(h) {
		goto bq
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+480)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = J
	aU = h + 3
	bq = b + 472
	P = ah
br:
	cT = 0
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P))) = cT
	if !guarded && uint64(P+16)|(m.MemSize.Load()-uint64(P+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(P+16))) = cT
	*(*int64)(unsafe.Add(a, uint64(P+8))) = cT
	if guarded && uint64(bq+aU&-8) >= m.MaxMem || !guarded && uint64(bq+aU&-8)|(m.MemSize.Load()-uint64(bq+aU&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	i0 = *(*int64)(unsafe.Add(a, uint64(bq+aU&-8)))
	cU = eb | int64(uint64(i0)>>(uint(aU<<3)%64))<<24&4278190080
	if 4 <= uint64(h) {
		goto bs
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+480)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = J
	Q = ah
	br = b + 472
	aV = h | 4
bt:
	cV = 0
	if guarded && uint64(Q) >= m.MaxMem || !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q))) = cV
	if !guarded && uint64(Q+16)|(m.MemSize.Load()-uint64(Q+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q+16))) = cV
	*(*int64)(unsafe.Add(a, uint64(Q+8))) = cV
	if guarded && uint64(br+aV&-8) >= m.MaxMem || !guarded && uint64(br+aV&-8)|(m.MemSize.Load()-uint64(br+aV&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	i1 = *(*int64)(unsafe.Add(a, uint64(br+aV&-8)))
	ec = 3
	ed = int64(uint64(i1)>>(uint(aV<<(uint(ec)%64))%64)) << 32 & 1095216660480
	if uint64(ec) <= uint64(h) {
		goto bu
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+480)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = J
	aW = h + 5
	bs = b + 472
	R = ah
bv:
	cW = 0
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R))) = cW
	if !guarded && uint64(R+16)|(m.MemSize.Load()-uint64(R+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(R+16))) = cW
	*(*int64)(unsafe.Add(a, uint64(R+8))) = cW
	if guarded && uint64(bs+aW&-8) >= m.MaxMem || !guarded && uint64(bs+aW&-8)|(m.MemSize.Load()-uint64(bs+aW&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	i2 = *(*int64)(unsafe.Add(a, uint64(bs+aW&-8)))
	ee = int64(uint64(i2)>>(uint(aW<<3)%64)) << 40 & 280375465082880
	ef = cU | ed
	if uint64(h) < 2 {
		goto bw
	}
	if 9 < uint64(h) {
		eg = ef
		eh = ee
		goto M
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+512)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+504)) = H
	aZ = h - 2
	bt = b + 504
	S = ai
bx:
	bu = 0
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S))) = bu
	if !guarded && uint64(S+16)|(m.MemSize.Load()-uint64(S+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S+16))) = bu
	*(*int64)(unsafe.Add(a, uint64(S+8))) = bu
	if guarded && uint64(bt+aZ&-8) >= m.MaxMem || !guarded && uint64(bt+aZ&-8)|(m.MemSize.Load()-uint64(bt+aZ&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	i3 = *(*int64)(unsafe.Add(a, uint64(bt+aZ&-8)))
	ei = ee | int64(uint64(i3)>>(uint(aZ<<3)%64))<<48&71776119061217280 | ef
	if h != bu {
		goto by
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+480)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = J
	a0 = 7
	T = ah
	bv = b + 472
bz:
	cX = 0
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T))) = cX
	if !guarded && uint64(T+16)|(m.MemSize.Load()-uint64(T+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(T+16))) = cX
	*(*int64)(unsafe.Add(a, uint64(T+8))) = cX
	if guarded && uint64(bv+a0&-8) >= m.MaxMem || !guarded && uint64(bv+a0&-8)|(m.MemSize.Load()-uint64(bv+a0&-8+8)) >= 1<<48 {
		panic(oob{})
	}
	i4 = *(*int64)(unsafe.Add(a, uint64(bv+a0&-8)))
	cY = int64(uint64(i4)>>(uint(a0<<3)%64)) << 56
	cZ = ei
N:
	ej = cY | cZ
bA:
	kR = 65535
	if !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ad)+8)) = uint16(kR)
	*(*int64)(unsafe.Add(a, uint64(ad))) = ej
	kS = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(kS)
	if !guarded && m.MemSize.Load() < uint64(_consts[66]) {
		panic(oob{})
	}
	kT = *(*int32)(unsafe.Add(a, _consts[67]))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = kT
	kU = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	kV = kU & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(kV)
	goto d
bB:
	aP = dL + base.I64_extend_i32_u(j)&7<<4
	goto B
bC:
	gj = 3
	if E == gj {
		goto bD
	}
	gk = 2
bE:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(gk)
	goto d
s:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(cv)
	goto d
C:
	dQ = int64(uint64(s) >> 12)
	bb = dQ & 16383
	kJ = int32(*(*uint8)(unsafe.Add(a, uint64(o)+138)))
	if kJ&4 == 0 {
		goto O
	}
	if s&7 == 0 {
		goto O
	}
	ae = x + 1800
	if guarded && uint64(ae+bb<<4) >= m.MaxMem || !guarded && uint64(ae+bb<<4)|(m.MemSize.Load()-uint64(ae+bb<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	it = *(*int64)(unsafe.Add(a, uint64(ae+bb<<4)))
	if dQ != it {
		goto bF
	}
	gc = ct
bG:
	dR = s + 7
	if gc != 0 {
		goto bH
	}
	ay = dR
bI:
	if guarded && uint64(ae+int64(uint64(ay)>>8)&262128) >= m.MaxMem || !guarded && uint64(ae+int64(uint64(ay)>>8)&262128)|(m.MemSize.Load()-uint64(ae+int64(uint64(ay)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	iu = *(*int64)(unsafe.Add(a, uint64(ae+int64(uint64(ay)>>8)&262128)))
	if iu != int64(uint64(ay)>>12) {
		goto bJ
	}
bK:
	kL = 4
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(kL)
	goto d
t:
	dN = (ax - b1) & 4294967295
	dO = dN + 7
	if guarded && uint64(o+y<<2) >= m.MaxMem || !guarded && uint64(o+y<<2)|(m.MemSize.Load()-uint64(o+y<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	f8 = *(*int32)(unsafe.Add(a, uint64(o+y<<2)+236))
	if cu&3072 == 1024 {
		goto bL
	}
	if uint64(base.I64_extend_i32_u(f8)) < uint64(dO) {
		goto bC
	}
bM:
	s = ax & 4294967295
	goto C
ai:
	if int32(1)<<(uint(fJ)%32)&49153 == 0 {
		goto aj
	}
	goto h
F:
	if cq != 0 {
		goto j
	}
	fK = bN & 3
	if fK == 2 {
		goto bN
	}
	if fK != 3 {
		goto j
	}
	if k != 15 {
		goto j
	}
P:
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	bV = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+int64(_consts[70]))) >= 1<<48 {
		panic(oob{})
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint64(bV)+uint64(_consts[71]))))
	if ky&4 == 0 {
		goto bO
	}
	dL = c + 320
	ad = dL + base.I64_extend_i32_u(int32(uint32(j)>>3)&7)<<4
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(ad)))
	if 191 < uint32(j&255) {
		goto bB
	}
	bX = b + 96
	cs = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+48)))
	kB = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+46)))
	kC = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+37)))
	kD = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+27)))
	bY = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	ip = *(*int64)(unsafe.Add(a, uint64(l1)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+50)))
	if kE&3 != 0 {
		goto Q
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+49)))
	if kF != 141 {
		goto Q
	}
	W = 0
e:
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+int64(_consts[72]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bY)+uint64(_consts[73]))) = uint8(W)
	m.StepsLeft = d - 1
	dM = Fn16501(m, ip, l2, l3)
	a = m.M
	d = m.StepsLeft
	bZ = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+184)) >= 1<<48 {
		panic(oob{})
	}
	fT = *(*int32)(unsafe.Add(a, uint64(bZ)+180))
	if fT != 0 {
		goto bP
	}
	cK = dM
bQ:
	fU = 0
	if fT != 0 {
		dg = fU
		goto R
	}
	if 18446462598732840959 < uint64(cK-140737488355328) {
		dg = fU
		goto R
	}
	fV = 3
	b0 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(b0+9419456) >= m.MaxMem || !guarded && uint64(b0+9419456)|(m.MemSize.Load()-uint64(b0+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint64(b0+9419456))))
	if kI == fV {
		goto bR
	}
	fW = 2
bS:
	dg = fW
R:
	if !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bX)+8)) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint64(bX))) = cK
	fX = int32(*(*uint16)(unsafe.Add(a, uint64(b)+104)))
	if fX != 0 {
		goto bT
	}
	x = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(x+9419456) >= m.MaxMem || !guarded && uint64(x+9419456)|(m.MemSize.Load()-uint64(x+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint64(x+9419456))))
	ax = *(*int64)(unsafe.Add(a, uint64(b)+96))
	o = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+184)) >= 1<<48 {
		panic(oob{})
	}
	ct = *(*int32)(unsafe.Add(a, uint64(o)+180))
	if ct == 0 {
		goto S
	}
	if E == 0 {
		goto S
	}
	y = base.I64_extend_i32_u(E-1) & 255
	if guarded && uint64(o+y<<2) >= m.MaxMem || !guarded && uint64(o+y<<2)|(m.MemSize.Load()-uint64(o+y<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cu = *(*int32)(unsafe.Add(a, uint64(o+y<<2)+260))
	if cu&32768 == 0 {
		goto bU
	}
	if cu&2560 == 2048 {
		goto bV
	}
	switch E - 5 {
	case 0:
		goto bW
	case 1:
		goto bX
	default:
	}
	if 4 < uint32(E) {
		b1 = 0
		goto t
	}
	if guarded && uint64(o+y<<2) >= m.MaxMem || !guarded && uint64(o+y<<2)|(m.MemSize.Load()-uint64(o+y<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	is = int64(*(*uint32)(unsafe.Add(a, uint64(o+y<<2)+220)))
	b1 = is
	goto t
bN:
	if uint32(k) < 12 {
		goto P
	}
	if uint32((k-28)&255) < 3 {
		goto P
	}
	goto j
bO:
	if !guarded && uint64(l2+64)|(m.MemSize.Load()-uint64(l2+64+8)) >= 1<<48 {
		panic(oob{})
	}
	ih = *(*int64)(unsafe.Add(a, uint64(l2+64)))
	if !guarded && uint64(b+88)|(m.MemSize.Load()-uint64(b+88+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+88))) = ih
	ii = *(*int64)(unsafe.Add(a, uint64(l2+59)))
	*(*int64)(unsafe.Add(a, uint64(b+83))) = ii
	ij = *(*int64)(unsafe.Add(a, uint64(l2+51)))
	*(*int64)(unsafe.Add(a, uint64(b)+75)) = ij
	cr = base.I32_wrap_i64(int64(uint64(bU)>>8)) & 255
	if cr == 0 {
		goto bY
	}
	fL = 8
	if uint32(fL) <= uint32(cr) {
		goto bZ
	}
	fM = cr
b0:
	dy = base.I64_extend_i32_u(fM)
	dz = dy & 3
	if uint32(cr) < 4 {
		goto b1
	}
	dB = 0
	if guarded {
		if uint64(a7)+uint64(_consts[74]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(a7)+uint64(_consts[75]) >= m.MaxMem {
			panic(oob{})
		}
	}
	aN = 24
	cF = dB
	dC = dB
b2:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dD = 24
	ac = b + dD + cF
	if !guarded && uint64(ac+54)|(m.MemSize.Load()-uint64(ac+54+1)) >= 1<<48 {
		panic(oob{})
	}
	ik = int64(*(*uint8)(unsafe.Add(a, uint64(ac+54))))
	if !guarded && uint64(ac+51)|(m.MemSize.Load()-uint64(ac+51+1)) >= 1<<48 {
		panic(oob{})
	}
	il = int64(*(*uint8)(unsafe.Add(a, uint64(ac+51))))
	im = int64(*(*uint8)(unsafe.Add(a, uint64(ac+52))))
	in = int64(*(*uint8)(unsafe.Add(a, uint64(ac+53))))
	dE = ik<<(uint(aN)%64) | (il<<(uint(aN-dD)%64) | dC | im<<(uint(aN-16)%64) | in<<(uint(aN-8)%64))
	cG = cF + 4
	if dy&12 != cG {
		aN = aN + 32
		cF = cG
		dC = dE
		goto b2
	}
	bW = cG
	cH = dE
b3:
	if dz == 0 {
		cJ = cH
		goto T
	}
	dF = 3
	if guarded {
		if uint64(bW+b+75) >= m.MaxMem {
			panic(oob{})
		}
	}
	cI = bW << (uint(dF) % 64)
	a9 = bW + b + 75
	dG = cH
	dH = dz << (uint(dF) % 64)
b4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+1)) >= 1<<48 {
		panic(oob{})
	}
	io = int64(*(*uint8)(unsafe.Add(a, uint64(a9))))
	dI = io<<(uint(cI)%64) | dG
	dJ = 8
	dK = dH - dJ
	if dK != 0 {
		cI = cI + dJ
		a9 = a9 + 1
		dG = dI
		dH = dK
		goto b4
	}
	cJ = dI
T:
	kz = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(kz)
	kA = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(kA)
	ba = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba)+16)) = cJ
	*(*int32)(unsafe.Add(a, uint64(ba)+8)) = 3
	goto d
bY:
	cJ = 0
	goto T
bZ:
	fM = fL
	goto b0
b1:
	dA = 0
	bW = dA
	cH = dA
	goto b3
Q:
	de = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+24)))
	fN = 4
	kG = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+47)))
	fO = kG&base.B2i32(de != 0) | base.B2i32(uint32(fN) < uint32(de))
	if fO != 0 {
		goto b5
	}
	df = fN
b6:
	if fO != 0 {
		W = df
		goto e
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+26)))
	if kH&1 == 0 {
		W = df
		goto e
	}
	if kB == 16 {
		goto b7
	}
	if kD&1 != 0 {
		goto b8
	}
	fP = cs
b9:
	fQ = fP & 7
	switch fQ - 4 {
	case 0:
		W = 3
		goto e
	case 1:
		goto ca
	default:
	}
cb:
	if fQ == 5 {
		goto cc
	}
	fS = 4
cd:
	W = fS
	goto e
b5:
	df = de
	goto b6
ca:
	if 64 <= uint32(cs&255) {
		goto cb
	}
	W = 4
	goto e
ce:
	if 63 < uint32(cs&255) {
		goto cf
	}
	fR = 4
cg:
	W = fR
	goto e
ch:
	W = 4
	goto e
b7:
	switch cs&7 - 2 {
	case 0, 1:
		W = 3
		goto e
	default:
		goto ch
	case 4:
		goto ce
	}
b8:
	fP = kC
	goto b9
cf:
	fR = 3
	goto cg
cc:
	fS = 3
	goto cd
bP:
	cK = dM & 4294967295
	goto bQ
bR:
	fW = fV
	goto bS
bT:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(fX)
	goto d
bV:
	f6 = 3
	if E == f6 {
		goto ci
	}
	f7 = 2
cj:
	cv = f7
	goto s
S:
	if ct != 0 {
		goto U
	}
	if 18446462598732840959 < uint64(ax-140737488355328) {
		goto U
	}
	f0 = 3
	if E == f0 {
		goto ck
	}
	f1 = 2
cl:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(f1)
	goto d
bU:
	fY = 3
	if E == fY {
		goto cm
	}
	fZ = 2
cn:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(fZ)
	goto d
cm:
	fZ = fY
	goto cn
bX:
	ir = *(*int64)(unsafe.Add(a, uint64(o)+160))
	b1 = ir
	goto t
bW:
	iq = *(*int64)(unsafe.Add(a, uint64(o)+152))
	b1 = iq
	goto t
U:
	if ct != 0 {
		goto co
	}
	if 18446744073709551609 <= uint64(ax) {
		goto cp
	}
	if 18446462598732840959 < uint64(ax-140737488355321) {
		s = ax
		goto C
	}
	f4 = 3
	if E == f4 {
		goto cq
	}
	f5 = 2
cr:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(f5)
	goto d
ck:
	f1 = f0
	goto cl
co:
	s = ax & 4294967295
	goto C
cp:
	f2 = 3
	if E == f2 {
		goto cs
	}
	f3 = 2
ct:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(f3)
	goto d
cs:
	f3 = f2
	goto ct
cq:
	f5 = f4
	goto cr
ci:
	f7 = f6
	goto cj
bL:
	if uint64(base.I64_extend_i32_u(f8)) < uint64(dN) {
		goto cu
	}
cv:
	f9 = 3
	if E == f9 {
		goto cw
	}
	ga = 2
cx:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(ga)
	goto d
cu:
	if cu&4194304 != 0 {
		goto cy
	}
	dP = 65535
cz:
	if uint64(dO) <= uint64(dP) {
		goto bM
	}
	goto cv
cy:
	dP = 4294967295
	goto cz
cw:
	ga = f9
	goto cx
O:
	az = x + bb<<4
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+1808)) >= 1<<48 {
		panic(oob{})
	}
	iv = *(*int64)(unsafe.Add(a, uint64(az)+1800))
	if iv == int64(uint64(s+7)>>12) {
		goto cA
	}
	t = b + 112
	ix = m.G0
	p = ix - 48
	m.G0 = p
	dS = x + 1800
	F = dS + int64(uint64(s)>>8)&262128
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	dT = *(*int64)(unsafe.Add(a, uint64(F)))
	dU = int64(uint64(s) >> 12)
	cL = s & 4095
	if uint64(cL) <= 4088 {
		goto cB
	}
	if dU != dT {
		goto cC
	}
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+16)) >= 1<<48 {
		panic(oob{})
	}
	iC = *(*int64)(unsafe.Add(a, uint64(F)+8))
	I = iC + s
cD:
	aO = s | 4095 + 1
	aA = dS + int64(uint64(aO)>>8)&262128
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	iD = *(*int64)(unsafe.Add(a, uint64(aA)))
	if iD == int64(uint64(aO)>>12) {
		goto cE
	}
	m.StepsLeft = d - 1
	Fn16485(m, p+32, x, aO, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+42)) >= 1<<48 {
		panic(oob{})
	}
	gh = int32(*(*uint16)(unsafe.Add(a, uint64(p)+40)))
	if gh != 0 {
		goto cF
	}
	iF = *(*int64)(unsafe.Add(a, uint64(p)+32))
	dV = iF
cG:
	kN = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(kN)
	af = aO - s
	ag = dV - af
	if 7 < uint64(af) {
		goto cH
	}
	bd = ag
cI:
	if guarded && uint64(bd+7) >= m.MaxMem || !guarded && uint64(bd+7)|(m.MemSize.Load()-uint64(bd+7+1)) >= 1<<48 {
		panic(oob{})
	}
	iG = int64(*(*uint8)(unsafe.Add(a, uint64(bd+7))))
	if 6 < uint64(af) {
		goto cJ
	}
	be = ag
cK:
	if guarded && uint64(be+6) >= m.MaxMem || !guarded && uint64(be+6)|(m.MemSize.Load()-uint64(be+6+1)) >= 1<<48 {
		panic(oob{})
	}
	iH = int64(*(*uint8)(unsafe.Add(a, uint64(be+6))))
	if 5 < uint64(af) {
		goto cL
	}
	bf = ag
cM:
	if guarded && uint64(bf+5) >= m.MaxMem || !guarded && uint64(bf+5)|(m.MemSize.Load()-uint64(bf+5+1)) >= 1<<48 {
		panic(oob{})
	}
	iI = int64(*(*uint8)(unsafe.Add(a, uint64(bf+5))))
	if 4 < uint64(af) {
		goto cN
	}
	bg = ag
cO:
	if guarded && uint64(bg+4) >= m.MaxMem || !guarded && uint64(bg+4)|(m.MemSize.Load()-uint64(bg+4+1)) >= 1<<48 {
		panic(oob{})
	}
	iJ = int64(*(*uint8)(unsafe.Add(a, uint64(bg+4))))
	if 3 < uint64(af) {
		goto cP
	}
	bh = ag
cQ:
	if guarded && uint64(bh+3) >= m.MaxMem || !guarded && uint64(bh+3)|(m.MemSize.Load()-uint64(bh+3+1)) >= 1<<48 {
		panic(oob{})
	}
	iK = int64(*(*uint8)(unsafe.Add(a, uint64(bh+3))))
	if 2 < uint64(af) {
		goto cR
	}
	bi = ag
cS:
	if guarded && uint64(bi+2) >= m.MaxMem || !guarded && uint64(bi+2)|(m.MemSize.Load()-uint64(bi+2+1)) >= 1<<48 {
		panic(oob{})
	}
	iL = int64(*(*uint8)(unsafe.Add(a, uint64(bi+2))))
	if 1 < uint64(af) {
		goto cT
	}
	bj = ag
cU:
	if guarded && uint64(bj+1) >= m.MaxMem || !guarded && uint64(bj+1)|(m.MemSize.Load()-uint64(bj+1+1)) >= 1<<48 {
		panic(oob{})
	}
	iM = int64(*(*uint8)(unsafe.Add(a, uint64(bj+1))))
	if s == aO {
		goto cV
	}
	bk = I
cW:
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+1)) >= 1<<48 {
		panic(oob{})
	}
	iN = int64(*(*uint8)(unsafe.Add(a, uint64(bk))))
	*(*int64)(unsafe.Add(a, uint64(t))) = iG<<56 | iH<<48 | iI<<40 | iJ<<32 | iK<<24 | iL<<16 | iM<<8 | iN
u:
	m.G0 = p + 48
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+122)) >= 1<<48 {
		panic(oob{})
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint64(b)+120)))
	if gi == 0 {
		aP = b + 112
		goto B
	}
	cv = gi
	goto s
bF:
	m.StepsLeft = d - 1
	Fn16485(m, b+504, x, s, 0)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+514)) >= 1<<48 {
		panic(oob{})
	}
	gb = int32(*(*uint16)(unsafe.Add(a, uint64(b)+512)))
	if gb != 0 {
		cv = gb
		goto s
	}
	kK = *(*int32)(unsafe.Add(a, uint64(o)+180))
	gc = kK
	goto bG
bH:
	ay = dR & 4294967295
	goto bI
bJ:
	m.StepsLeft = d - 1
	Fn16485(m, b+504, x, ay, 0)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+514)) >= 1<<48 {
		panic(oob{})
	}
	gd = int32(*(*uint16)(unsafe.Add(a, uint64(b)+512)))
	if gd != 0 {
		cv = gd
		goto s
	}
	goto bK
cA:
	if !guarded && uint64(az+1800)|(m.MemSize.Load()-uint64(az+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	iw = *(*int64)(unsafe.Add(a, uint64(az+1800)+8))
	aP = iw + s
	goto B
cF:
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(gh)
	goto u
cX:
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(ge)
	goto u
cB:
	if dU == dT {
		goto cY
	}
	m.StepsLeft = d - 1
	Fn16485(m, p, x, s, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+10)) >= 1<<48 {
		panic(oob{})
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint64(p)+8)))
	if ge != 0 {
		goto cX
	}
	iz = *(*int64)(unsafe.Add(a, uint64(p)))
	bc = iz + cL
cZ:
	kM = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(kM)
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	iA = *(*int64)(unsafe.Add(a, uint64(bc)))
	*(*int64)(unsafe.Add(a, uint64(t))) = iA
	goto u
cY:
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+16)) >= 1<<48 {
		panic(oob{})
	}
	iy = *(*int64)(unsafe.Add(a, uint64(F)+8))
	bc = iy + s
	goto cZ
cC:
	gf = 0
	m.StepsLeft = d - 1
	Fn16485(m, p+16, x, s, gf)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+26)) >= 1<<48 {
		panic(oob{})
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint64(p)+24)))
	if gg != gf {
		if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(gg)
		goto u
	}
	iB = *(*int64)(unsafe.Add(a, uint64(p)+16))
	I = iB + cL
	goto cD
cE:
	if !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+16)) >= 1<<48 {
		panic(oob{})
	}
	iE = *(*int64)(unsafe.Add(a, uint64(aA)+8))
	dV = iE + aO
	goto cG
cH:
	bd = I
	goto cI
cJ:
	be = I
	goto cK
cL:
	bf = I
	goto cM
cN:
	bg = I
	goto cO
cP:
	bh = I
	goto cQ
cR:
	bi = I
	goto cS
cT:
	bj = I
	goto cU
cV:
	bk = ag
	goto cW
bD:
	gk = gj
	goto bE
bw:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+480)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = J
	aZ = h | 6
	bt = b + 472
	S = ah
	goto bx
M:
	cY = 0
	cZ = eg | eh
	goto N
i:
	eg = aX | aY
	eh = 0
	goto M
bk:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+480)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+472)) = J
	aR = h
	bn = b + 472
	L = ah
	goto bl
c0:
	iP = *(*int64)(unsafe.Add(a, uint64(b+13)))
	if !guarded && uint64(b+296)|(m.MemSize.Load()-uint64(b+296+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+296))) = iP
	dX = 8
	iQ = *(*int64)(unsafe.Add(a, uint64(b+dX)))
	*(*int64)(unsafe.Add(a, uint64(b+291))) = iQ
	iR = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(b)+283)) = iR
	cw = base.I32_wrap_i64(int64(uint64(bU)>>(uint(dX)%64))) & 255
	if cw == 0 {
		cQ = K
		goto V
	}
	gl = 8
	if uint32(gl) <= uint32(cw) {
		goto c1
	}
	gm = cw
c2:
	dY = base.I64_extend_i32_u(gm)
	dZ = dY & 3
	if uint32(cw) < 4 {
		goto c3
	}
	if guarded {
		if uint64(a7)+uint64(_consts[76]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(a7)+uint64(_consts[77]) >= m.MaxMem {
			panic(oob{})
		}
	}
	aQ = 24
	d0 = K
	cM = 0
c4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aj = b + 232 + cM
	if !guarded && uint64(aj+54)|(m.MemSize.Load()-uint64(aj+54+1)) >= 1<<48 {
		panic(oob{})
	}
	iS = int64(*(*uint8)(unsafe.Add(a, uint64(aj+54))))
	if !guarded && uint64(aj+51)|(m.MemSize.Load()-uint64(aj+51+1)) >= 1<<48 {
		panic(oob{})
	}
	iT = int64(*(*uint8)(unsafe.Add(a, uint64(aj+51))))
	iU = int64(*(*uint8)(unsafe.Add(a, uint64(aj+52))))
	iV = int64(*(*uint8)(unsafe.Add(a, uint64(aj+53))))
	d1 = iS<<(uint(aQ)%64) | (iT<<(uint(aQ-24)%64) | d0 | iU<<(uint(aQ-16)%64) | iV<<(uint(aQ-8)%64))
	cN = cM + 4
	if dY&12 != cN {
		aQ = aQ + 32
		d0 = d1
		cM = cN
		goto c4
	}
	cO = d1
	b2 = cN
c5:
	if dZ == 0 {
		cQ = cO
		goto V
	}
	d2 = 3
	if guarded {
		if uint64(b2+b+283) >= m.MaxMem {
			panic(oob{})
		}
	}
	cP = b2 << (uint(d2) % 64)
	d3 = cO
	bl = b2 + b + 283
	d4 = dZ << (uint(d2) % 64)
c6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+1)) >= 1<<48 {
		panic(oob{})
	}
	iW = int64(*(*uint8)(unsafe.Add(a, uint64(bl))))
	d5 = iW<<(uint(cP)%64) | d3
	d6 = 8
	d7 = d4 - d6
	if d7 != 0 {
		cP = cP + d6
		d3 = d5
		bl = bl + 1
		d4 = d7
		goto c6
	}
	cQ = d5
V:
	kP = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(kP)
	kQ = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(kQ)
	bm = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm)+16)) = cQ
	*(*int32)(unsafe.Add(a, uint64(bm)+8)) = 3
	goto d
bj:
	K = 0
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = K
	if !guarded && uint64(b+152)|(m.MemSize.Load()-uint64(b+152+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+152))) = K
	if !guarded && uint64(b+176)|(m.MemSize.Load()-uint64(b+176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+176))) = K
	if !guarded && uint64(b+184)|(m.MemSize.Load()-uint64(b+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+184))) = K
	*(*int64)(unsafe.Add(a, uint64(b)+136)) = K
	*(*int64)(unsafe.Add(a, uint64(b)+128)) = H
	*(*int64)(unsafe.Add(a, uint64(b)+168)) = K
	*(*int64)(unsafe.Add(a, uint64(b)+160)) = J
	m.StepsLeft = d - 1
	Fn16512(m, b+192, k, b+128, b+160, 8)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+225)) >= 1<<48 {
		panic(oob{})
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+224)))
	if kO == 0 {
		goto c0
	}
	iO = *(*int64)(unsafe.Add(a, uint64(b)+192))
	ej = iO
	goto bA
c1:
	gm = gl
	goto c2
c3:
	cO = K
	b2 = 0
	goto c5
bm:
	if 14 < uint64(h) {
		aX = d8
		aY = aB
		goto i
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+512)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+504)) = H
	aS = h - 7
	bo = b + 504
	N = ai
	goto bn
bo:
	if 13 < uint64(h) {
		aX = ea
		aY = aB
		goto i
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+512)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+504)) = H
	aT = h - 6
	bp = b + 504
	O = ai
	goto bp
bq:
	if 12 < uint64(h) {
		aX = eb
		aY = aB
		goto i
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+512)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+504)) = H
	aU = h - 5
	bq = b + 504
	P = ai
	goto br
bs:
	if 11 < uint64(h) {
		aX = cU
		aY = aB
		goto i
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+512)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+504)) = H
	Q = ai
	br = b + 504
	aV = h - 4
	goto bt
bu:
	if 10 < uint64(h) {
		aX = cU
		aY = ed
		goto i
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+512)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+504)) = H
	aW = h - 3
	bs = b + 504
	R = ai
	goto bv
by:
	if 8 < uint64(h) {
		cY = bu
		cZ = ei
		goto N
	}
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+512)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+504)) = H
	a0 = h - 1
	T = ai
	bv = b + 504
	goto bz
ar:
	if 191 < uint32(j&255) {
		goto c7
	}
	hx = 16
c8:
	m.StepsLeft = d - 1
	Fn16480(m, b+312, l1, l2, l3, hx)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+322)) >= 1<<48 {
		panic(oob{})
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint64(b)+320)))
	if hy != 0 {
		f = k
		g = hy
		goto b
	}
	lt = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(lt)
	lu = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	lv = lu & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(lv)
	eT = 4
	a2 = c + base.I64_extend_i32_u(i)<<(uint(eT)%64)
	lw = 65535
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+330)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a2)+328)) = uint16(lw)
	jF = *(*int64)(unsafe.Add(a, uint64(a2)+320))
	eU = G << (uint(eT) % 64)
	jG = int64(*(*uint16)(unsafe.Add(a, uint64(b)+312)))
	*(*int64)(unsafe.Add(a, uint64(a2)+320)) = jF&(int64(65535)<<(uint(eU)%64)^-1) | jG<<(uint(eU)%64)
	goto c
c9:
	eF = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+51)))
	if as == 1 {
		e = eF
		goto a
	}
	jo = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+52)))
	eG = jo<<8 | eF
	if as == 2 {
		e = eG
		goto a
	}
	jp = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+53)))
	eH = jp<<16 | eG
	if as == 3 {
		e = eH
		goto a
	}
	jq = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+54)))
	eI = jq<<24 | eH
	if as == 4 {
		e = eI
		goto a
	}
	jr = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+55)))
	eJ = jr<<32 | eI
	if as == 5 {
		e = eJ
		goto a
	}
	js = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+56)))
	eK = js<<40 | eJ
	if as == 6 {
		e = eK
		goto a
	}
	jt = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+57)))
	eL = jt<<48 | eK
	if as == 7 {
		e = eL
		goto a
	}
	ju = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+58)))
	e = ju<<56 | eL
	goto a
da:
	eE = G & 63
	if a5&7 == 2 {
		goto db
	}
	bD = w << (uint(eE) % 64)
	goto l
m:
	as = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+35)))
	if as != 0 {
		goto c9
	}
	e = 0
	goto a
dc:
	switch a5&7 - 2 {
	case 0, 4:
		goto dd
	default:
		goto m
	}
de:
	hl = 7
	hm = a5 & hl
	if hm == hl {
		goto m
	}
	if int32(1)<<(uint(hm)%32)&84 == 0 {
		goto m
	}
	hn = 32
	ab = di & 255
	if uint32(hn) <= uint32(ab) {
		goto df
	}
	ho = ab
dg:
	bR = ho & 31
	dq = base.I32_wrap_i64(w)
	switch a5&7 - 2 {
	case 0:
		goto dh
	default:
	case 2:
		goto di
	}
	lm = base.B2i32(31 < uint32(ab))
	if 31 < uint32(ab) {
		goto dj
	}
	eC = base.I64_extend_i32_u(dq << (uint(bR) % 32))
dk:
	if 31 < uint32(ab) {
		goto dl
	}
	hp = base.I32_wrap_i64(int64(uint64(w)>>32)) << (uint(bR) % 32)
dm:
	c7 = eC
	ds = hp
	goto A
dn:
	hd = 7
	he = a5 & hd
	if he == hd {
		goto m
	}
	if int32(1)<<(uint(he)%32)&84 == 0 {
		goto m
	}
	hf = 16
	Z = di & 255
	if uint32(hf) <= uint32(Z) {
		goto do
	}
	hg = Z
dp:
	aa = hg & 15
	a6 = base.I32_wrap_i64(w)
	switch a5&7 - 2 {
	case 0:
		goto dq
	default:
	case 2:
		goto dr
	}
	lk = base.B2i32(15 < uint32(Z))
	if 15 < uint32(Z) {
		goto ds
	}
	hh = base.I32_wrap_i64(int64(uint64(w)>>48)) << (uint(aa) % 32)
dt:
	c5 = 65535
	ex = 32
	if 15 < uint32(Z) {
		goto du
	}
	ey = base.I64_extend_i32_u(a6<<(uint(aa)%32))&c5 | base.I64_extend_i32_u(int32(uint32(a6)>>16)<<(uint(aa)%32))&c5<<16 | base.I64_extend_i32_u(base.I32_wrap_i64(int64(uint64(w)>>(uint(ex)%64)))<<(uint(aa)%32))&c5<<(uint(ex)%64)
dv:
	c8 = ey
	dt = hh
	goto z
dw:
	eq = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+51)))
	if aq == 1 {
		e = eq
		goto a
	}
	jh = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+52)))
	er = jh<<8 | eq
	if aq == 2 {
		e = er
		goto a
	}
	ji = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+53)))
	es = ji<<16 | er
	if aq == 3 {
		e = es
		goto a
	}
	jj = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+54)))
	et = jj<<24 | es
	if aq == 4 {
		e = et
		goto a
	}
	jk = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+55)))
	eu = jk<<32 | et
	if aq == 5 {
		e = eu
		goto a
	}
	jl = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+56)))
	ev = jl<<40 | eu
	if aq == 6 {
		e = ev
		goto a
	}
	jm = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+57)))
	ew = jm<<48 | ev
	if aq == 7 {
		e = ew
		goto a
	}
	jn = int64(*(*uint8)(unsafe.Add(a, uint64(l2)+58)))
	e = jn<<56 | ew
	goto a
av:
	if uint32(j&255) < 192 {
		goto a5
	}
	if dh&1 != 0 {
		goto dx
	}
	g9 = 4
dy:
	ha = dd & 255
	if ha != 0 {
		goto dz
	}
	hb = 4
dA:
	if 4 < uint32(ha) {
		goto dB
	}
	ar = hb
dC:
	al = c + 320
	am = 4
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+64)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int64)(unsafe.Add(a, uint64(c)+56))
	hc = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+46)))
	if hc != 32 {
		goto dD
	}
	c4 = c3 & 4294967295
W:
	if guarded && uint64(al+base.I64_extend_i32_u(i)<<(uint(am)%64)) >= m.MaxMem || !guarded && uint64(al+base.I64_extend_i32_u(i)<<(uint(am)%64))|(m.MemSize.Load()-uint64(al+base.I64_extend_i32_u(i)<<(uint(am)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(al+base.I64_extend_i32_u(i)<<(uint(am)%64))))
	if guarded && uint64(al+base.I64_extend_i32_u(j)&7<<(uint(am)%64)) >= m.MaxMem || !guarded && uint64(al+base.I64_extend_i32_u(j)&7<<(uint(am)%64))|(m.MemSize.Load()-uint64(al+base.I64_extend_i32_u(j)&7<<(uint(am)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	a1 = *(*int64)(unsafe.Add(a, uint64(al+base.I64_extend_i32_u(j)&7<<(uint(am)%64))))
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(ce) >= m.MaxMem || !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+int64(_consts[72]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ce)+uint64(_consts[73]))) = uint8(ar)
	switch ar&255 - 5 {
	case 0:
		goto be
	case 1:
		goto bf
	default:
		goto bg
	}
at:
	if uint32(j&255) < 192 {
		goto a3
	}
	bA = 7
	bB = 4
	if guarded && uint64(c+base.I64_extend_i32_u(j)&bA<<(uint(bB)%64)) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(j)&bA<<(uint(bB)%64))|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(j)&bA<<(uint(bB)%64)+328)) >= 1<<48 {
		panic(oob{})
	}
	ak = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(j)&bA<<(uint(bB)%64))+320))
	if base.I32_wrap_i64(a8)&1 != 0 {
		goto dE
	}
	bP = bM & int32(uint32(bL&4)>>2)
dF:
	if guarded && uint64(c+base.I64_extend_i32_u(bP<<3|i)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(bP<<3|i)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(bP<<3|i)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(bP<<3|i)<<3))) = int64(uint64(ak)>>14)&2 | int64(uint64(ak)>>(uint(bA)%64))&1 | int64(uint64(ak)>>21)&bB | int64(uint64(ak)>>28)&8 | int64(uint64(ak)>>35)&16 | int64(uint64(ak)>>42)&32 | int64(uint64(ak)>>49)&64 | int64(uint64(ak)>>56)&128
	goto c
an:
	m.StepsLeft = d - 1
	Fn16513(m, b+408, l1, l2, l3)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+418)) >= 1<<48 {
		panic(oob{})
	}
	g8 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+416)))
	if g8 != 0 {
		f = k
		g = g8
		goto b
	}
	lg = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(lg)
	lh = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	li = lh & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(li)
	eo = 4
	bz = c + base.I64_extend_i32_u(i)<<(uint(eo)%64)
	lj = 65535
	if guarded && uint64(bz) >= m.MaxMem || !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+330)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bz)+328)) = uint16(lj)
	cc = *(*int64)(unsafe.Add(a, uint64(b)+408))
	ep = 2
	cd = 48
	*(*int64)(unsafe.Add(a, uint64(bz)+320)) = int64(uint64(cc)>>(uint(int64(uint64(G)>>(uint(ep)%64))&cd)%64))<<(uint(cd)%64) | int64(uint64(cc)>>(uint(G<<(uint(eo)%64))%64))&65535 | int64(uint64(cc)>>(uint(G<<(uint(ep)%64)&cd)%64))<<16&4294901760 | int64(uint64(cc)>>(uint(G&cd)%64))<<32&281470681743360
	goto c
aq:
	by = c + 320
	if guarded && uint64(by+base.I64_extend_i32_u(i)<<4) >= m.MaxMem || !guarded && uint64(by+base.I64_extend_i32_u(i)<<4)|(m.MemSize.Load()-uint64(by+base.I64_extend_i32_u(i)<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	c1 = *(*int64)(unsafe.Add(a, uint64(by+base.I64_extend_i32_u(i)<<4)))
	if 191 < uint32(j&255) {
		goto aR
	}
	b8 = b + 392
	cA = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+48)))
	k8 = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+46)))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+37)))
	la = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+27)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	jc = *(*int64)(unsafe.Add(a, uint64(l1)))
	lb = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+50)))
	if lb&3 != 0 {
		goto X
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+49)))
	if lc != 141 {
		goto X
	}
	Y = 0
f:
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+int64(_consts[72]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b9)+uint64(_consts[73]))) = uint8(Y)
	m.StepsLeft = d - 1
	en = Fn16501(m, jc, l2, l3)
	a = m.M
	d = m.StepsLeft
	ca = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(ca) >= m.MaxMem || !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+184)) >= 1<<48 {
		panic(oob{})
	}
	gT = *(*int32)(unsafe.Add(a, uint64(ca)+180))
	if gT != 0 {
		goto dG
	}
	c2 = en
dH:
	gU = 0
	if gT != 0 {
		dp = gU
		goto Y
	}
	if 18446462598732840959 < uint64(c2-140737488355328) {
		dp = gU
		goto Y
	}
	gV = 3
	cb = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(cb+9419456) >= m.MaxMem || !guarded && uint64(cb+9419456)|(m.MemSize.Load()-uint64(cb+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint64(cb+9419456))))
	if lf == gV {
		goto dI
	}
	gW = 2
dJ:
	dp = gW
Y:
	if !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b8)+8)) = uint16(dp)
	*(*int64)(unsafe.Add(a, uint64(b8))) = c2
	gX = int32(*(*uint16)(unsafe.Add(a, uint64(b)+400)))
	if gX != 0 {
		f = k
		g = gX
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(V+9419456) >= m.MaxMem || !guarded && uint64(V+9419456)|(m.MemSize.Load()-uint64(V+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint64(V+9419456))))
	aD = *(*int64)(unsafe.Add(a, uint64(b)+392))
	r = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+184)) >= 1<<48 {
		panic(oob{})
	}
	cB = *(*int32)(unsafe.Add(a, uint64(r)+180))
	if cB == 0 {
		goto Z
	}
	if n == 0 {
		goto Z
	}
	A = base.I64_extend_i32_u(n-1) & 255
	if guarded && uint64(r+A<<2) >= m.MaxMem || !guarded && uint64(r+A<<2)|(m.MemSize.Load()-uint64(r+A<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cC = *(*int32)(unsafe.Add(a, uint64(r+A<<2)+260))
	if cC&32768 == 0 {
		goto dK
	}
	if cC&2560 == 512 {
		goto dL
	}
	g0 = 3
	if n == g0 {
		goto dM
	}
	g1 = 2
dN:
	f = n
	g = g1
	goto b
am:
	m.StepsLeft = d - 1
	Fn16513(m, b+376, l1, l2, l3)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+386)) >= 1<<48 {
		panic(oob{})
	}
	gM = int32(*(*uint16)(unsafe.Add(a, uint64(b)+384)))
	if gM != 0 {
		f = k
		g = gM
		goto b
	}
	k4 = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(k4)
	k5 = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	k6 = k5 & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(k6)
	bx = c + base.I64_extend_i32_u(i)<<4
	k7 = 65535
	if guarded && uint64(bx) >= m.MaxMem || !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+330)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(bx)+328)) = uint16(k7)
	jb = *(*int64)(unsafe.Add(a, uint64(b)+376))
	*(*int64)(unsafe.Add(a, uint64(bx)+320)) = jb
	goto c
ap:
	if guarded && uint64(c+base.I64_extend_i32_u(i)<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(i)<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(i)<<4+328)) >= 1<<48 {
		panic(oob{})
	}
	ja = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(i)<<4)+320))
	dm = 32
	if dh&1 != 0 {
		bT = dm
		goto q
	}
	if base.I32_wrap_i64(a8)&1 == 0 {
		goto aQ
	}
	if base.I32_wrap_i64(ek)&1 != 0 {
		goto J
	}
	bT = dm
	goto q
al:
	if dh&1 == 0 {
		goto aN
	}
	goto p
au:
	if 191 < uint32(j&255) {
		goto aA
	}
	b4 = b + 328
	cx = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+48)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+46)))
	kX = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+37)))
	kY = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+27)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	b5 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	i6 = *(*int64)(unsafe.Add(a, uint64(l1)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+50)))
	if kZ&3 != 0 {
		goto aa
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+49)))
	if k0 != 141 {
		goto aa
	}
	X = 0
g:
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+int64(_consts[72]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b5)+uint64(_consts[73]))) = uint8(X)
	m.StepsLeft = d - 1
	el = Fn16501(m, i6, l2, l3)
	a = m.M
	d = m.StepsLeft
	b6 = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+184)) >= 1<<48 {
		panic(oob{})
	}
	gw = *(*int32)(unsafe.Add(a, uint64(b6)+180))
	if gw != 0 {
		goto dO
	}
	c0 = el
dP:
	gx = 0
	if gw != 0 {
		dl = gx
		goto ab
	}
	if 18446462598732840959 < uint64(c0-140737488355328) {
		dl = gx
		goto ab
	}
	gy = 3
	b7 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(b7+9419456) >= m.MaxMem || !guarded && uint64(b7+9419456)|(m.MemSize.Load()-uint64(b7+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint64(b7+9419456))))
	if k3 == gy {
		goto dQ
	}
	gz = 2
dR:
	dl = gz
ab:
	if !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b4)+8)) = uint16(dl)
	*(*int64)(unsafe.Add(a, uint64(b4))) = c0
	gA = int32(*(*uint16)(unsafe.Add(a, uint64(b)+336)))
	if gA != 0 {
		f = k
		g = gA
		goto b
	}
	U = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(U+9419456) >= m.MaxMem || !guarded && uint64(U+9419456)|(m.MemSize.Load()-uint64(U+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint64(U+9419456))))
	if guarded && uint64(c+base.I64_extend_i32_u(i)<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(i)<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(i)<<4+328)) >= 1<<48 {
		panic(oob{})
	}
	em = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(i)<<4)+320))
	aC = *(*int64)(unsafe.Add(a, uint64(b)+328))
	q = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+184)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int32)(unsafe.Add(a, uint64(q)+180))
	if l != 0 {
		goto dS
	}
	gB = 0
dT:
	if gB == 0 {
		goto dU
	}
	z = base.I64_extend_i32_u(l-1) & 255
	if guarded && uint64(q+z<<2) >= m.MaxMem || !guarded && uint64(q+z<<2)|(m.MemSize.Load()-uint64(q+z<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cz = *(*int32)(unsafe.Add(a, uint64(q+z<<2)+260))
	if cz&32768 == 0 {
		goto dV
	}
	if cz&2560 == 512 {
		goto dW
	}
	gG = 3
	if l == gG {
		goto dX
	}
	gH = 2
dY:
	f = l
	g = gH
	goto b
as:
	if uint32(j&255) < 192 {
		goto ay
	}
	if base.I32_wrap_i64(a8)&1 != 0 {
		goto dZ
	}
	bO = bM & int32(uint32(bL&4)>>2)
d0:
	if guarded && uint64(c+base.I64_extend_i32_u(j)&7<<4) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(j)&7<<4)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(j)&7<<4+328)) >= 1<<48 {
		panic(oob{})
	}
	i5 = *(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(j)&7<<4)+320))
	if guarded && uint64(c+base.I64_extend_i32_u(bO<<3|i)<<3) >= m.MaxMem || !guarded && uint64(c+base.I64_extend_i32_u(bO<<3|i)<<3)|(m.MemSize.Load()-uint64(c+base.I64_extend_i32_u(bO<<3|i)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+base.I64_extend_i32_u(bO<<3|i)<<3))) = int64(uint64(i5)>>(uint(G<<4&48)%64)) & 65535
	goto c
ao:
	a5 = gp & 31
	bw = c + base.I64_extend_i32_u(j)&7<<4
	if guarded && uint64(bw) >= m.MaxMem || !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+328)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(bw)+320))
	di = base.I32_wrap_i64(G)
	switch k - 114 {
	case 0:
		goto de
	case 1:
		goto dc
	default:
		goto dn
	}
ak:
	aq = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+35)))
	if aq != 0 {
		goto dw
	}
	e = 0
	goto a
dZ:
	bO = dc & 1
	goto d0
aa:
	dj = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+24)))
	gq = 4
	k1 = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+47)))
	gr = k1&base.B2i32(dj != 0) | base.B2i32(uint32(gq) < uint32(dj))
	if gr != 0 {
		goto d1
	}
	dk = gq
d2:
	if gr != 0 {
		X = dk
		goto g
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+26)))
	if k2&1 == 0 {
		X = dk
		goto g
	}
	if kW == 16 {
		goto d3
	}
	if kY&1 != 0 {
		goto d4
	}
	gs = cx
d5:
	gt = gs & 7
	switch gt - 4 {
	case 0:
		X = 3
		goto g
	case 1:
		goto d6
	default:
	}
d7:
	if gt == 5 {
		goto d8
	}
	gv = 4
d9:
	X = gv
	goto g
d1:
	dk = dj
	goto d2
d6:
	if 64 <= uint32(cx&255) {
		goto d7
	}
	X = 4
	goto g
ea:
	if 63 < uint32(cx&255) {
		goto eb
	}
	gu = 4
ec:
	X = gu
	goto g
ed:
	X = 4
	goto g
d3:
	switch cx&7 - 2 {
	case 0, 1:
		X = 3
		goto g
	default:
		goto ed
	case 4:
		goto ea
	}
d4:
	gs = kX
	goto d5
eb:
	gu = 3
	goto ec
d8:
	gv = 3
	goto d9
dO:
	c0 = el & 4294967295
	goto dP
dQ:
	gz = gy
	goto dR
ac:
	if cy != 0 {
		goto ee
	}
	if 18446744073709551609 <= uint64(aC) {
		goto ef
	}
	if 18446462598732840959 < uint64(aC-140737488355321) {
		C = aC
		goto w
	}
	gK = 3
	if l == gK {
		goto eg
	}
	gL = 2
eh:
	f = l
	g = gL
	goto b
dS:
	gB = cy
	goto dT
dU:
	if cy != 0 {
		goto ac
	}
	if 18446462598732840959 < uint64(aC-140737488355328) {
		goto ac
	}
	gC = 3
	if l == gC {
		goto ei
	}
	gD = 2
ej:
	f = l
	g = gD
	goto b
ei:
	gD = gC
	goto ej
dV:
	gE = 3
	if l == gE {
		goto ek
	}
	gF = 2
el:
	f = l
	g = gF
	goto b
ek:
	gF = gE
	goto el
em:
	if 4 < uint32(l) {
		co = 0
		goto o
	}
	if guarded && uint64(q+z<<2) >= m.MaxMem || !guarded && uint64(q+z<<2)|(m.MemSize.Load()-uint64(q+z<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	i9 = int64(*(*uint32)(unsafe.Add(a, uint64(q+z<<2)+220)))
	co = i9
	goto o
en:
	i8 = *(*int64)(unsafe.Add(a, uint64(q)+160))
	co = i8
	goto o
eo:
	i7 = *(*int64)(unsafe.Add(a, uint64(q)+152))
	co = i7
	goto o
dW:
	switch l - 5 {
	case 0:
		goto eo
	case 1:
		goto en
	default:
		goto em
	}
dX:
	gH = gG
	goto dY
ee:
	C = aC & 4294967295
	goto w
ef:
	gI = 3
	if l == gI {
		goto ep
	}
	gJ = 2
eq:
	f = l
	g = gJ
	goto b
ep:
	gJ = gI
	goto eq
eg:
	gL = gK
	goto eh
X:
	dn = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+24)))
	gN = 4
	ld = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+47)))
	gO = ld&base.B2i32(dn != 0) | base.B2i32(uint32(gN) < uint32(dn))
	if gO != 0 {
		goto er
	}
	do = gN
es:
	if gO != 0 {
		Y = do
		goto f
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+26)))
	if le&1 == 0 {
		Y = do
		goto f
	}
	if k8 == 16 {
		goto et
	}
	if la&1 != 0 {
		goto eu
	}
	gP = cA
ev:
	gQ = gP & 7
	switch gQ - 4 {
	case 0:
		Y = 3
		goto f
	case 1:
		goto ew
	default:
	}
ex:
	if gQ == 5 {
		goto ey
	}
	gS = 4
ez:
	Y = gS
	goto f
er:
	do = dn
	goto es
ew:
	if 64 <= uint32(cA&255) {
		goto ex
	}
	Y = 4
	goto f
eA:
	if 63 < uint32(cA&255) {
		goto eB
	}
	gR = 4
eC:
	Y = gR
	goto f
eD:
	Y = 4
	goto f
et:
	switch cA&7 - 2 {
	case 0, 1:
		Y = 3
		goto f
	default:
		goto eD
	case 4:
		goto eA
	}
eu:
	gP = k9
	goto ev
eB:
	gR = 3
	goto eC
ey:
	gS = 3
	goto ez
dG:
	c2 = en & 4294967295
	goto dH
dI:
	gW = gV
	goto dJ
Z:
	if cB != 0 {
		goto ad
	}
	if 18446462598732840959 < uint64(aD-140737488355328) {
		goto ad
	}
	g2 = 3
	if n == g2 {
		goto eE
	}
	g3 = 2
eF:
	f = n
	g = g3
	goto b
dK:
	gY = 3
	if n == gY {
		goto eG
	}
	gZ = 2
eH:
	f = n
	g = gZ
	goto b
eG:
	gZ = gY
	goto eH
eI:
	if 4 < uint32(n) {
		cm = 0
		goto r
	}
	if guarded && uint64(r+A<<2) >= m.MaxMem || !guarded && uint64(r+A<<2)|(m.MemSize.Load()-uint64(r+A<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	jf = int64(*(*uint32)(unsafe.Add(a, uint64(r+A<<2)+220)))
	cm = jf
	goto r
eJ:
	je = *(*int64)(unsafe.Add(a, uint64(r)+160))
	cm = je
	goto r
eK:
	jd = *(*int64)(unsafe.Add(a, uint64(r)+152))
	cm = jd
	goto r
dL:
	switch n - 5 {
	case 0:
		goto eK
	case 1:
		goto eJ
	default:
		goto eI
	}
dM:
	g1 = g0
	goto dN
ad:
	if cB != 0 {
		goto eL
	}
	if 18446744073709551609 <= uint64(aD) {
		goto eM
	}
	if 18446462598732840959 < uint64(aD-140737488355321) {
		B = aD
		goto x
	}
	g6 = 3
	if n == g6 {
		goto eN
	}
	g7 = 2
eO:
	f = n
	g = g7
	goto b
eE:
	g3 = g2
	goto eF
eL:
	B = aD & 4294967295
	goto x
eM:
	g4 = 3
	if n == g4 {
		goto eP
	}
	g5 = 2
eQ:
	f = n
	g = g5
	goto b
eP:
	g5 = g4
	goto eQ
eN:
	g7 = g6
	goto eO
dE:
	bP = dc & 1
	goto dF
dx:
	g9 = dd
	goto dy
dz:
	hb = g9
	goto dA
dB:
	ar = dd
	goto dC
dD:
	if hc == 64 {
		c4 = c3
		goto W
	}
	c4 = c3 & 65535
	goto W
do:
	hg = hf
	goto dp
dr:
	hk = 15
	if uint32(hk) < uint32(Z) {
		goto eR
	}
	bQ = aa
eS:
	c6 = 65535
	eB = 32
	c8 = base.I64_extend_i32_u(a6>>16>>(uint(bQ)%32))&c6<<16 | base.I64_extend_i32_u(base.I32_extend16_s(a6)>>(uint(bQ)%32))&c6 | base.I64_extend_i32_u(base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(w)>>(uint(eB)%64))))>>(uint(bQ)%32))&c6<<(uint(eB)%64)
	dt = base.I32_extend16_s(base.I32_wrap_i64(int64(uint64(w)>>48))) >> (uint(bQ) % 32)
	goto z
dq:
	ll = base.B2i32(15 < uint32(Z))
	if 15 < uint32(Z) {
		goto eT
	}
	hi = int32(uint32(base.I32_wrap_i64(int64(uint64(w)>>48))) >> (uint(aa) % 32))
eU:
	hj = 65535
	ez = 32
	if 15 < uint32(Z) {
		goto eV
	}
	eA = base.I64_extend_i32_u(int32(uint32(a6&hj)>>(uint(aa)%32))) | base.I64_extend_i32_u(int32(uint32(int32(uint32(a6)>>16))>>(uint(aa)%32)))<<16 | base.I64_extend_i32_u(int32(uint32(base.I32_wrap_i64(int64(uint64(w)>>(uint(ez)%64)))&hj)>>(uint(aa)%32)))<<(uint(ez)%64)
eW:
	c8 = eA
	dt = hi
	goto z
ds:
	hh = 0
	goto dt
du:
	ey = 0
	goto dv
eT:
	hi = 0
	goto eU
eV:
	eA = 0
	goto eW
eR:
	bQ = hk
	goto eS
df:
	ho = hn
	goto dg
di:
	hr = 31
	if uint32(hr) < uint32(ab) {
		goto eX
	}
	dr = bR
eY:
	c7 = base.I64_extend_i32_u(dq >> (uint(dr) % 32))
	ds = base.I32_wrap_i64(int64(uint64(w)>>32)) >> (uint(dr) % 32)
	goto A
dh:
	ln = base.B2i32(31 < uint32(ab))
	if 31 < uint32(ab) {
		goto eZ
	}
	eD = base.I64_extend_i32_u(int32(uint32(dq) >> (uint(bR) % 32)))
e0:
	if 31 < uint32(ab) {
		goto e1
	}
	hq = int32(uint32(base.I32_wrap_i64(int64(uint64(w)>>32))) >> (uint(bR) % 32))
e2:
	c7 = eD
	ds = hq
	goto A
dj:
	eC = 0
	goto dk
dl:
	hp = 0
	goto dm
eZ:
	eD = 0
	goto e0
e1:
	hq = 0
	goto e2
eX:
	dr = hr
	goto eY
dd:
	if uint32(di&255) <= 63 {
		goto da
	}
	bD = 0
	goto l
db:
	bD = int64(uint64(w) >> (uint(eE) % 64))
	goto l
aw:
	cf = bC + 320
	lp = 65535
	if !guarded && uint64(cf)|(m.MemSize.Load()-uint64(cf+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cf)+8)) = uint16(lp)
	jE = *(*int64)(unsafe.Add(a, uint64(b)+504))
	*(*int64)(unsafe.Add(a, uint64(cf))) = jE
	lq = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+302)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(c)+300)) = uint16(lq)
	lr = int32(*(*uint16)(unsafe.Add(a, uint64(c)+298)))
	ls = lr & 51199
	*(*uint16)(unsafe.Add(a, uint64(c)+298)) = uint16(ls)
	goto c
ax:
	e = eM
	goto a
c7:
	hx = 32
	goto c8
bh:
	hA = dc & 1
	goto bi
a7:
	c9 = eX & 4294967295
	goto a8
y:
	e0 = ch + 8
	if e0 != 64 {
		ch = e0
		a3 = a3 + 1
		goto a9
	}
	goto c
e3:
	hN = 3
	if v == hN {
		goto e4
	}
	hO = 2
e5:
	f = v
	g = hO
	goto b
D:
	dv = base.I32_wrap_i64(int64(uint64(jg) >> (uint(ch) % 64)))
	aG = an + int64(uint64(u)>>8)&262128
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	jP = *(*int64)(unsafe.Add(a, uint64(aG)+uint64(_consts[79])))
	if jP == int64(uint64(u)>>12) {
		goto e6
	}
	jQ = m.G0
	aH = jQ - 16
	m.G0 = aH
	bF = an + int64(uint64(u)>>8)&262128
	D = bF + 263944
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	eY = *(*int64)(unsafe.Add(a, uint64(bF)+uint64(_consts[79])))
	db = int64(uint64(u) >> 12)
	if eY == db {
		goto e7
	}
	if db|int64(-9223372036854775807-1) == eY {
		goto e8
	}
	m.StepsLeft = d - 1
	Fn16485(m, aH, an, u, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+10)) >= 1<<48 {
		panic(oob{})
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint64(aH)+8)))
	if hM != 0 {
		dw = hM
		goto e9
	}
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	jT = *(*int64)(unsafe.Add(a, uint64(D)+8))
	eZ = jT + u
	jU = *(*int64)(unsafe.Add(a, uint64(D)))
	if 0 <= jU {
		aI = eZ
		goto E
	}
	cl = eZ
fa:
	m.StepsLeft = d - 1
	lE = Fn16494(m, an, cl, 1)
	a = m.M
	d = m.StepsLeft
	if lE&1 != 0 {
		aI = cl
		goto E
	}
	*(*int64)(unsafe.Add(a, uint64(D))) = db
	aI = cl
E:
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aI))) = uint8(dv)
	dw = 0
e9:
	m.G0 = aH + 16
	if dw&65535 == 0 {
		goto y
	}
	f = dv
	g = dw
	goto b
v:
	da = (a3 - cj) & 4294967295
	hI = *(*int32)(unsafe.Add(a, uint64(a4)+236))
	if cE&1024 != 0 {
		goto fb
	}
	if uint64(base.I64_extend_i32_u(hI)) < uint64(da) {
		goto e3
	}
fc:
	u = a3 & 4294967295
	goto D
L:
	if du != 0 {
		goto fd
	}
	ci = a3
fe:
	if du != 0 {
		u = ci
		goto D
	}
	if 18446462598732840959 < uint64(ci-140737488355328) {
		u = ci
		goto D
	}
	hG = 3
	if v == hG {
		goto ff
	}
	hH = 2
fg:
	f = v
	g = hH
	goto b
ba:
	hC = 3
	if v == hC {
		goto fh
	}
	hD = 2
fi:
	f = v
	g = hD
	goto b
fh:
	hD = hC
	goto fi
fj:
	if 4 < uint32(v) {
		cj = 0
		goto v
	}
	jO = int64(*(*uint32)(unsafe.Add(a, uint64(a4)+220)))
	cj = jO
	goto v
fk:
	jN = *(*int64)(unsafe.Add(a, uint64(aF)+160))
	cj = jN
	goto v
fl:
	jM = *(*int64)(unsafe.Add(a, uint64(aF)+152))
	cj = jM
	goto v
bb:
	switch v - 5 {
	case 0:
		goto fl
	case 1:
		goto fk
	default:
		goto fj
	}
bc:
	hF = hE
	goto bd
fd:
	ci = a3 & 4294967295
	goto fe
ff:
	hH = hG
	goto fg
fb:
	if uint64(base.I64_extend_i32_u(hI)) < uint64(da) {
		goto fm
	}
fn:
	hK = 3
	if v == hK {
		goto fo
	}
	hL = 2
fp:
	f = v
	g = hL
	goto b
fm:
	hJ = 0
	if base.B2i32(cE&4194304 == hJ)&base.B2i32(65535 < uint64(da)) == hJ {
		goto fc
	}
	goto fn
fo:
	hL = hK
	goto fp
e6:
	if !guarded && uint64(aG+263944)|(m.MemSize.Load()-uint64(aG+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	ck = *(*int64)(unsafe.Add(a, uint64(aG+263944)+8))
	if guarded && uint64(ck+u) >= m.MaxMem || !guarded && uint64(ck+u)|(m.MemSize.Load()-uint64(ck+u+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ck+u))) = uint8(dv)
	goto y
e7:
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int64)(unsafe.Add(a, uint64(D)+8))
	aI = jR + u
	goto E
e8:
	if !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+16)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int64)(unsafe.Add(a, uint64(D)+8))
	cl = jS + u
	goto fa
e4:
	hO = hN
	goto e5
a6:
	e = 0
	goto a
a4:
	e = 0
	goto a
a1:
	if uint64(base.I64_extend_i32_u(hP)) < uint64(ff) {
		goto fq
	}
fr:
	hQ = 3
	if n == hQ {
		goto fs
	}
	hR = 2
ft:
	f = n
	g = hR
	goto b
fq:
	if cC&4194304 != 0 {
		goto fu
	}
	fh = 65535
fv:
	if uint64(fg) <= uint64(fh) {
		goto a2
	}
	goto fr
fu:
	fh = 4294967295
	goto fv
fs:
	hR = hQ
	goto ft
K:
	aK = V + bG<<4
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kb = *(*int64)(unsafe.Add(a, uint64(aK)+uint64(_consts[79])))
	if kb == int64(uint64(B+7)>>12) {
		goto fw
	}
	m.StepsLeft = d - 1
	hV = Fn16486(m, V, B, c1)
	a = m.M
	d = m.StepsLeft
	if hV&65535 != 0 {
		f = n
		g = hV
		goto b
	}
	goto c
aV:
	m.StepsLeft = d - 1
	Fn16485(m, b+544, V, B, 1)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+554)) >= 1<<48 {
		panic(oob{})
	}
	hS = int32(*(*uint16)(unsafe.Add(a, uint64(b)+552)))
	if hS != 0 {
		f = n
		g = hS
		goto b
	}
	lG = *(*int32)(unsafe.Add(a, uint64(r)+180))
	hT = lG
	goto aW
aX:
	aJ = fj & 4294967295
	goto aY
aZ:
	m.StepsLeft = d - 1
	Fn16485(m, b+544, V, aJ, 1)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+554)) >= 1<<48 {
		panic(oob{})
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint64(b)+552)))
	if hU != 0 {
		f = n
		g = hU
		goto b
	}
	goto a0
fw:
	if !guarded && uint64(aK+263944)|(m.MemSize.Load()-uint64(aK+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cn = *(*int64)(unsafe.Add(a, uint64(aK+263944)+8))
	if guarded && uint64(cn+B) >= m.MaxMem || !guarded && uint64(cn+B)|(m.MemSize.Load()-uint64(cn+B+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cn+B))) = c1
	goto c
aT:
	hX = hW
	goto aU
aO:
	if bM&1 == 0 {
		goto p
	}
	if bL&8 != 0 {
		goto aP
	}
	goto p
aL:
	if uint64(base.I64_extend_i32_u(h1)) < uint64(fl) {
		goto fx
	}
fy:
	h2 = 3
	if l == h2 {
		goto fz
	}
	h3 = 2
fA:
	f = l
	g = h3
	goto b
fx:
	if cz&4194304 != 0 {
		goto fB
	}
	fn = 65535
fC:
	if uint64(fm) <= uint64(fn) {
		goto aM
	}
	goto fy
fB:
	fn = 4294967295
	goto fC
fz:
	h3 = h2
	goto fA
H:
	aM = U + bJ<<4
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kg = *(*int64)(unsafe.Add(a, uint64(aM)+uint64(_consts[79])))
	if kg == int64(uint64(C+7)>>12) {
		goto fD
	}
	m.StepsLeft = d - 1
	h7 = Fn16486(m, U, C, em)
	a = m.M
	d = m.StepsLeft
	if h7&65535 == 0 {
		goto c
	}
	f = l
	g = h7
	goto b
aF:
	m.StepsLeft = d - 1
	Fn16485(m, b+544, U, C, 1)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+554)) >= 1<<48 {
		panic(oob{})
	}
	h4 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+552)))
	if h4 != 0 {
		f = l
		g = h4
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint64(q)+180))
	h5 = lQ
	goto aG
aH:
	aL = fp & 4294967295
	goto aI
aJ:
	m.StepsLeft = d - 1
	Fn16485(m, b+544, U, aL, 1)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+554)) >= 1<<48 {
		panic(oob{})
	}
	h6 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+552)))
	if h6 != 0 {
		f = l
		g = h6
		goto b
	}
	goto aK
fD:
	if !guarded && uint64(aM+263944)|(m.MemSize.Load()-uint64(aM+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cp = *(*int64)(unsafe.Add(a, uint64(aM+263944)+8))
	if guarded && uint64(cp+C) >= m.MaxMem || !guarded && uint64(cp+C)|(m.MemSize.Load()-uint64(cp+C+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cp+C))) = em
	goto c
aD:
	ib = ia
	goto aE
aB:
	e = 0
	goto a
az:
	e = 0
	goto a
}
func Fn16583(m *base.Module, l0 int64, l1 int64, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var b2, i2, d, F, e, Q, i3, i4, i5, b3, c9, dn, l, do, bG, aD int64
	var i6, dp, aQ, i7, aR, i8, b4, i9, z, dq, f, bu, dr, ds, ja, jb int64
	var jc, dt, jd, b5, aS, du, je, jf, jg, dv, jh, b6, aT, bv, G, dw int64
	var da, ji, jj, jk, dx, jl, b7, aU, bH, H, q, R, jm, jn, jo, b8 int64
	var db, dy, n, dz, bI, aE, jp, dA, aV, jq, aW, jr, b9, js, A, dB int64
	var g, bw, dC, dD, jt, ju, jv, dE, jw, ca, aX, dF, jx, jy, jz, dG int64
	var jA, cb, aY, bx, I, dH, dc, jB, jC, jD, dI, jE, cc, aZ, bJ, J int64
	var r, S, jF, jG, jH, cd, dd, dJ, o, dK, bK, aF, jI, dL, a0, jJ int64
	var a1, jK, ce, jL, B, dM, h, by, dN, dO, jM, jN, jO, dP, jP, cf int64
	var a2, dQ, jQ, jR, jS, dR, jT, cg, a3, bz, K, dS, de, jU, jV, jW int64
	var dT, jX, ch, a4, bL, L, s, T, jY, jZ, j0, ci, df, dU, p, dV int64
	var bM, aG, j1, dW, a5, j2, a6, j3, cj, j4, C, dX, i, bA, dY, dZ int64
	var j5, j6, j7, d0, j8, ck, a7, d1, j9, ka, kb, d2, kc, cl, a8, bB int64
	var N, d3, dg, kd, ke, kf, d4, kg, cm, a9, as, dh, at, t, U, kh int64
	var ki, kj, au, u, V, kk, kl, km, cn, d5, d6, d7, W, d8, bN, aH int64
	var kn, d9, ba, ko, bb, kp, co, bO, av, v, X, kq, kr, ks, cp, ea int64
	var eb, ec, Y, ed, bP, aI, kt, ee, bc, ku, bd, kv, cq, bQ, aw, w int64
	var Z, kw, kx, ky, cr, ef, eg, eh, aa, ei, bR, aJ, kz, ej, be, kA int64
	var bf, kB, cs, bS, ax, x, ab, kC, kD, kE, ct, ek, el, em, ac, en int64
	var bT, aK, kF, eo, bg, kG, bh, kH, cu, cv, ep, eq, er, ad, es, bU int64
	var aL, kI, et, bi, kJ, bj, kK, cw, bV, ay, eu, y, ae, kL, kM, kN int64
	var cx, ev, ew, ex, af, ey, bW, aM, kO, ez, bk, kP, bl, kQ, cy, eA int64
	var di, dj, az, dk, aA, bm, eB, aB, bC, kR, kS, kT, cz, eC, eD, eE int64
	var E, aN, kU, eF, bn, kV, bo, kW, cA, eG, O, aC, bD, kX, kY, kZ int64
	var cB, dl, eH, k, aO, k0, eI, bp, k1, bq, k2, cC, k3, D, eJ, j int64
	var bE, eK, eL, k4, k5, k6, eM, k7, cD, br, eN, k8, k9, la, eO, lb int64
	var cE, bs, bF, P, eP, dm, lc, ld, le, eQ, lf, cF, bt, eR int64
	var ag, cG, cH, cI, eS, eT, eU, eV, eW, eX, eY, eZ, e0, e1, e2, e3 int32
	var e4, lg, e5, lh, e6, e7, e8, li, e9, lj, fa, lk, ll, bX, ah, cJ int32
	var cK, cL, fb, fc, fd, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, lm int32
	var fo, ln, fp, fq, fr, lo, fs, lp, ft, lq, lr, bY, aP, ai, cM, cN int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, ls, fH, lt int32
	var fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX int32
	var cO, fY, lu, fZ, lv, f0, lw, lx, bZ, aj, cP, cQ, cR, f1, f2, f3 int32
	var f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ly, ge, lz, gf, gg, gh int32
	var lA, gi, lB, gj, lC, lD, b0, ak, cS, cT, gk, gl, gm, gn, al, cU int32
	var cV, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD int32
	var gE, gF, gG, gH, lE, gI, lF, gJ, gK, gL, gM, am, gN, cW, cX, gO int32
	var gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, gZ, g0, lG, g1, lH, g2 int32
	var g3, g4, an, g5, cY, cZ, g6, g7, g8, g9, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, lI, hj, lJ, hk, hl, hm, ao, hn, c0, c1, ho, hp, hq int32
	var hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, lK, hB, lL, hC, hD, hE int32
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, lM, hQ, lN, hR, hS int32
	var hT, ap, c2, c3, hU, hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5 int32
	var h6, lO, h7, lP, h8, h9, ia, aq, lQ, c4, c5, ib, ic, id, ie, ig int32
	var ih, ii, ij, ik, il, im, in, io, lR, ip, lS, iq, ir, is, ar, c6 int32
	var c7, c8, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, lT int32
	var iG, lU, iH, iI, iJ, lV, iK, lW, iL, lX, lY, b1, iM, iN, iO, iP int32
	var iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, b int32
	b2 = 0
	i2 = m.G0
	d = i2 - 16
	m.G0 = d
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(F+9419456) >= m.MaxMem || !guarded && uint64(F+9419456)|(m.MemSize.Load()-uint64(F+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint64(F+9419456))))
	e = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+298)) >= 1<<48 {
		panic(oob{})
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint64(e)+296)))
	cH = *(*int32)(unsafe.Add(a, uint64(e)+180))
	if cH == 0 {
		goto U
	}
	if ag == 0 {
		goto U
	}
	Q = base.I64_extend_i32_u(ag-1) & 255
	if guarded && uint64(e+Q<<2) >= m.MaxMem || !guarded && uint64(e+Q<<2)|(m.MemSize.Load()-uint64(e+Q<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cI = *(*int32)(unsafe.Add(a, uint64(e+Q<<2)+260))
	if cI&32768 == 0 {
		goto aG
	}
	if cI&2560 == 512 {
		goto aH
	}
	eU = 3
	if ag == eU {
		goto aI
	}
	eV = 2
aJ:
	b = eV
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return b
aK:
	i0 = 3
	if ag == i0 {
		goto aL
	}
	i1 = 2
aM:
	b = i1
	goto a
o:
	do = int64(uint64(l) >> 12)
	bG = do & 16383
	lg = int32(*(*uint8)(unsafe.Add(a, uint64(e)+138)))
	if lg&4 == 0 {
		goto V
	}
	if l&1 == 0 {
		goto V
	}
	aD = F + 263944
	if guarded && uint64(aD+bG<<4) >= m.MaxMem || !guarded && uint64(aD+bG<<4)|(m.MemSize.Load()-uint64(aD+bG<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	i6 = *(*int64)(unsafe.Add(a, uint64(aD+bG<<4)))
	if do != i6&9223372036854775807 {
		goto aN
	}
	e6 = cH
aO:
	dp = l + 1
	if e6 != 0 {
		goto aP
	}
	aQ = dp
aQ:
	if guarded && uint64(aD+int64(uint64(aQ)>>8)&262128) >= m.MaxMem || !guarded && uint64(aD+int64(uint64(aQ)>>8)&262128)|(m.MemSize.Load()-uint64(aD+int64(uint64(aQ)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	i7 = *(*int64)(unsafe.Add(a, uint64(aD+int64(uint64(aQ)>>8)&262128)))
	if i7&9223372036854775807 != int64(uint64(aQ)>>12) {
		goto aR
	}
aS:
	b = 4
	goto a
b:
	c9 = (l1 - b3) & 4294967295
	if guarded && uint64(e+Q<<2) >= m.MaxMem || !guarded && uint64(e+Q<<2)|(m.MemSize.Load()-uint64(e+Q<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	e2 = *(*int32)(unsafe.Add(a, uint64(e+Q<<2)+236))
	if cI&1024 != 0 {
		goto aT
	}
	if uint64(base.I64_extend_i32_u(e2)) <= uint64(c9) {
		goto aK
	}
aU:
	l = l1 & 4294967295
	goto o
U:
	if cH != 0 {
		goto W
	}
	if 18446462598732840959 < uint64(l1-140737488355328) {
		goto W
	}
	eW = 3
	if ag == eW {
		goto aV
	}
	eX = 2
aW:
	b = eX
	goto a
aG:
	eS = 3
	if ag == eS {
		goto aX
	}
	eT = 2
aY:
	b = eT
	goto a
aX:
	eT = eS
	goto aY
aZ:
	if 4 < uint32(ag) {
		b3 = b2
		goto b
	}
	if guarded && uint64(e+Q<<2) >= m.MaxMem || !guarded && uint64(e+Q<<2)|(m.MemSize.Load()-uint64(e+Q<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	i5 = int64(*(*uint32)(unsafe.Add(a, uint64(e+Q<<2)+220)))
	b3 = i5
	goto b
a0:
	i4 = *(*int64)(unsafe.Add(a, uint64(e)+160))
	b3 = i4
	goto b
a1:
	i3 = *(*int64)(unsafe.Add(a, uint64(e)+152))
	b3 = i3
	goto b
aH:
	switch ag - 5 {
	case 0:
		goto a1
	case 1:
		goto a0
	default:
		goto aZ
	}
aI:
	eV = eU
	goto aJ
W:
	if cH != 0 {
		goto a2
	}
	if l1 == -1 {
		goto a3
	}
	if 18446462598732840959 < uint64(l1-140737488355327) {
		l = l1
		goto o
	}
	e0 = 3
	if ag == e0 {
		goto a4
	}
	e1 = 2
a5:
	b = e1
	goto a
aV:
	eX = eW
	goto aW
a2:
	l = l1 & 4294967295
	goto o
a3:
	eY = 3
	if ag == eY {
		goto a6
	}
	eZ = 2
a7:
	b = eZ
	goto a
a6:
	eZ = eY
	goto a7
a4:
	e1 = e0
	goto a5
aT:
	if uint64(base.I64_extend_i32_u(e2)) < uint64(c9) {
		goto a8
	}
a9:
	e3 = 3
	if ag == e3 {
		goto ba
	}
	e4 = 2
bb:
	b = e4
	goto a
a8:
	if cI&4194304 != 0 {
		goto bc
	}
	dn = 65535
bd:
	if uint64(c9) < uint64(dn) {
		goto aU
	}
	goto a9
bc:
	dn = 4294967295
	goto bd
ba:
	e4 = e3
	goto bb
V:
	aR = F + bG<<4
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	i8 = *(*int64)(unsafe.Add(a, uint64(aR)+uint64(_consts[79])))
	if i8 == int64(uint64(l+1)>>12) {
		goto be
	}
	i9 = m.G0
	z = i9 - 16
	m.G0 = z
	dq = F + 263944
	f = dq + int64(uint64(l)>>8)&262128
	bu = int64(uint64(l) >> 12)
	dr = 4095
	if l&dr != dr {
		goto bf
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	du = *(*int64)(unsafe.Add(a, uint64(f)))
	if bu == du {
		goto bg
	}
	if bu|int64(-9223372036854775807-1) == du {
		goto bh
	}
	m.StepsLeft = c - 1
	Fn16485(m, z, F, l, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+10)) >= 1<<48 {
		panic(oob{})
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint64(z)+8)))
	if e9 != 0 {
		bX = e9
		goto p
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	jg = *(*int64)(unsafe.Add(a, uint64(f)+8))
	dv = jg + l
	jh = *(*int64)(unsafe.Add(a, uint64(f)))
	if 0 <= jh {
		aT = dv
		goto q
	}
	b6 = dv
bi:
	m.StepsLeft = c - 1
	lj = Fn16494(m, F, b6, 1)
	a = m.M
	c = m.StepsLeft
	if lj&1 != 0 {
		aT = b6
		goto q
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = bu
	aT = b6
q:
	bv = l + 1
	G = dq + int64(uint64(bv)>>8)&262128
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	dw = *(*int64)(unsafe.Add(a, uint64(G)))
	da = int64(uint64(bv) >> 12)
	if dw == da {
		goto bj
	}
	if da|int64(-9223372036854775807-1) == dw {
		goto bk
	}
	m.StepsLeft = c - 1
	Fn16485(m, z, F, bv, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+10)) >= 1<<48 {
		panic(oob{})
	}
	fa = int32(*(*uint16)(unsafe.Add(a, uint64(z)+8)))
	if fa != 0 {
		bX = fa
		goto p
	}
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
		panic(oob{})
	}
	jk = *(*int64)(unsafe.Add(a, uint64(G)+8))
	dx = jk + bv
	jl = *(*int64)(unsafe.Add(a, uint64(G)))
	if 0 <= jl {
		aU = dx
		goto r
	}
	b7 = dx
bl:
	m.StepsLeft = c - 1
	lk = Fn16494(m, F, b7, 1)
	a = m.M
	c = m.StepsLeft
	if lk&1 != 0 {
		aU = b7
		goto r
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = da
	aU = b7
r:
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aT))) = uint8(cG)
	ll = int32(uint32(cG) >> 8)
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aU))) = uint8(ll)
bm:
	bX = 0
p:
	m.G0 = z + 16
	if bX&65535 != 0 {
		b = bX
		goto a
	}
bn:
	bH = l1 + 2
	H = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(H+9419456) >= m.MaxMem || !guarded && uint64(H+9419456)|(m.MemSize.Load()-uint64(H+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint64(H+9419456))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+300)) >= 1<<48 {
		panic(oob{})
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint64(e)+298)))
	q = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+184)) >= 1<<48 {
		panic(oob{})
	}
	cK = *(*int32)(unsafe.Add(a, uint64(q)+180))
	if cK == 0 {
		goto X
	}
	if ah == 0 {
		goto X
	}
	R = base.I64_extend_i32_u(ah-1) & 255
	if guarded && uint64(q+R<<2) >= m.MaxMem || !guarded && uint64(q+R<<2)|(m.MemSize.Load()-uint64(q+R<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cL = *(*int32)(unsafe.Add(a, uint64(q+R<<2)+260))
	if cL&32768 == 0 {
		goto bo
	}
	if cL&2560 == 512 {
		goto bp
	}
	fd = 3
	if ah == fd {
		goto bq
	}
	fe = 2
br:
	b = fe
	goto a
aN:
	m.StepsLeft = c - 1
	Fn16485(m, d, F, l, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	e5 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if e5 != 0 {
		b = e5
		goto a
	}
	lh = *(*int32)(unsafe.Add(a, uint64(e)+180))
	e6 = lh
	goto aO
aP:
	aQ = dp & 4294967294
	goto aQ
aR:
	m.StepsLeft = c - 1
	Fn16485(m, d, F, aQ, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if e7 != 0 {
		b = e7
		goto a
	}
	goto aS
be:
	if !guarded && uint64(aR+263944)|(m.MemSize.Load()-uint64(aR+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	b4 = *(*int64)(unsafe.Add(a, uint64(aR+263944)+8))
	if guarded && uint64(b4+l) >= m.MaxMem || !guarded && uint64(b4+l)|(m.MemSize.Load()-uint64(b4+l+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b4+l))) = uint16(cG)
	goto bn
bf:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	ds = *(*int64)(unsafe.Add(a, uint64(f)))
	if bu == ds {
		goto bs
	}
	if bu|int64(-9223372036854775807-1) == ds {
		goto bt
	}
	m.StepsLeft = c - 1
	Fn16485(m, z, F, l, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+10)) >= 1<<48 {
		panic(oob{})
	}
	e8 = int32(*(*uint16)(unsafe.Add(a, uint64(z)+8)))
	if e8 != 0 {
		bX = e8
		goto p
	}
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	jc = *(*int64)(unsafe.Add(a, uint64(f)+8))
	dt = jc + l
	jd = *(*int64)(unsafe.Add(a, uint64(f)))
	if 0 <= jd {
		aS = dt
		goto s
	}
	b5 = dt
bu:
	m.StepsLeft = c - 1
	li = Fn16494(m, F, b5, 2)
	a = m.M
	c = m.StepsLeft
	if li&1 != 0 {
		aS = b5
		goto s
	}
	*(*int64)(unsafe.Add(a, uint64(f))) = bu
	aS = b5
s:
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aS))) = uint16(cG)
	goto bm
bs:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	ja = *(*int64)(unsafe.Add(a, uint64(f)+8))
	aS = ja + l
	goto s
bt:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	jb = *(*int64)(unsafe.Add(a, uint64(f)+8))
	b5 = jb + l
	goto bu
bg:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	je = *(*int64)(unsafe.Add(a, uint64(f)+8))
	aT = je + l
	goto q
bh:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	jf = *(*int64)(unsafe.Add(a, uint64(f)+8))
	b6 = jf + l
	goto bi
bj:
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
		panic(oob{})
	}
	ji = *(*int64)(unsafe.Add(a, uint64(G)+8))
	aU = ji + bv
	goto r
bk:
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+16)) >= 1<<48 {
		panic(oob{})
	}
	jj = *(*int64)(unsafe.Add(a, uint64(G)+8))
	b7 = jj + bv
	goto bl
bv:
	iY = 3
	if ah == iY {
		goto bw
	}
	iZ = 2
bx:
	b = iZ
	goto a
t:
	dz = int64(uint64(n) >> 12)
	bI = dz & 16383
	lm = int32(*(*uint8)(unsafe.Add(a, uint64(q)+138)))
	if lm&4 == 0 {
		goto Y
	}
	if n&1 == 0 {
		goto Y
	}
	aE = H + 263944
	if guarded && uint64(aE+bI<<4) >= m.MaxMem || !guarded && uint64(aE+bI<<4)|(m.MemSize.Load()-uint64(aE+bI<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	jp = *(*int64)(unsafe.Add(a, uint64(aE+bI<<4)))
	if dz != jp&9223372036854775807 {
		goto by
	}
	fp = cK
bz:
	dA = n + 1
	if fp != 0 {
		goto bA
	}
	aV = dA
bB:
	if guarded && uint64(aE+int64(uint64(aV)>>8)&262128) >= m.MaxMem || !guarded && uint64(aE+int64(uint64(aV)>>8)&262128)|(m.MemSize.Load()-uint64(aE+int64(uint64(aV)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	jq = *(*int64)(unsafe.Add(a, uint64(aE+int64(uint64(aV)>>8)&262128)))
	if jq&9223372036854775807 != int64(uint64(aV)>>12) {
		goto bC
	}
bD:
	b = 4
	goto a
c:
	db = (bH - b8) & 4294967295
	if guarded && uint64(q+R<<2) >= m.MaxMem || !guarded && uint64(q+R<<2)|(m.MemSize.Load()-uint64(q+R<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	fl = *(*int32)(unsafe.Add(a, uint64(q+R<<2)+236))
	if cL&1024 != 0 {
		goto bE
	}
	if uint64(base.I64_extend_i32_u(fl)) <= uint64(db) {
		goto bv
	}
bF:
	n = bH & 4294967295
	goto t
X:
	if cK != 0 {
		goto Z
	}
	if 18446462598732840959 < uint64(l1-140737488355326) {
		goto Z
	}
	ff = 3
	if ah == ff {
		goto bG
	}
	fg = 2
bH:
	b = fg
	goto a
bo:
	fb = 3
	if ah == fb {
		goto bI
	}
	fc = 2
bJ:
	b = fc
	goto a
bI:
	fc = fb
	goto bJ
bK:
	if 4 < uint32(ah) {
		b8 = b2
		goto c
	}
	if guarded && uint64(q+R<<2) >= m.MaxMem || !guarded && uint64(q+R<<2)|(m.MemSize.Load()-uint64(q+R<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	jo = int64(*(*uint32)(unsafe.Add(a, uint64(q+R<<2)+220)))
	b8 = jo
	goto c
bL:
	jn = *(*int64)(unsafe.Add(a, uint64(q)+160))
	b8 = jn
	goto c
bM:
	jm = *(*int64)(unsafe.Add(a, uint64(q)+152))
	b8 = jm
	goto c
bp:
	switch ah - 5 {
	case 0:
		goto bM
	case 1:
		goto bL
	default:
		goto bK
	}
bq:
	fe = fd
	goto br
Z:
	if cK != 0 {
		goto bN
	}
	if bH == -1 {
		goto bO
	}
	if 18446462598732840959 < uint64(l1-140737488355325) {
		n = bH
		goto t
	}
	fj = 3
	if ah == fj {
		goto bP
	}
	fk = 2
bQ:
	b = fk
	goto a
bG:
	fg = ff
	goto bH
bN:
	n = bH & 4294967295
	goto t
bO:
	fh = 3
	if ah == fh {
		goto bR
	}
	fi = 2
bS:
	b = fi
	goto a
bR:
	fi = fh
	goto bS
bP:
	fk = fj
	goto bQ
bE:
	if uint64(base.I64_extend_i32_u(fl)) < uint64(db) {
		goto bT
	}
bU:
	fm = 3
	if ah == fm {
		goto bV
	}
	fn = 2
bW:
	b = fn
	goto a
bT:
	if cL&4194304 != 0 {
		goto bX
	}
	dy = 65535
bY:
	if uint64(db) < uint64(dy) {
		goto bF
	}
	goto bU
bX:
	dy = 4294967295
	goto bY
bV:
	fn = fm
	goto bW
Y:
	aW = H + bI<<4
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	jr = *(*int64)(unsafe.Add(a, uint64(aW)+uint64(_consts[79])))
	if jr == int64(uint64(n+1)>>12) {
		goto bZ
	}
	js = m.G0
	A = js - 16
	m.G0 = A
	dB = H + 263944
	g = dB + int64(uint64(n)>>8)&262128
	bw = int64(uint64(n) >> 12)
	dC = 4095
	if n&dC != dC {
		goto b0
	}
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	dF = *(*int64)(unsafe.Add(a, uint64(g)))
	if bw == dF {
		goto b1
	}
	if bw|int64(-9223372036854775807-1) == dF {
		goto b2
	}
	m.StepsLeft = c - 1
	Fn16485(m, A, H, n, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+10)) >= 1<<48 {
		panic(oob{})
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint64(A)+8)))
	if fs != 0 {
		bY = fs
		goto u
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	jz = *(*int64)(unsafe.Add(a, uint64(g)+8))
	dG = jz + n
	jA = *(*int64)(unsafe.Add(a, uint64(g)))
	if 0 <= jA {
		aY = dG
		goto v
	}
	cb = dG
b3:
	m.StepsLeft = c - 1
	lp = Fn16494(m, H, cb, 1)
	a = m.M
	c = m.StepsLeft
	if lp&1 != 0 {
		aY = cb
		goto v
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = bw
	aY = cb
v:
	bx = n + 1
	I = dB + int64(uint64(bx)>>8)&262128
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+8)) >= 1<<48 {
		panic(oob{})
	}
	dH = *(*int64)(unsafe.Add(a, uint64(I)))
	dc = int64(uint64(bx) >> 12)
	if dH == dc {
		goto b4
	}
	if dc|int64(-9223372036854775807-1) == dH {
		goto b5
	}
	m.StepsLeft = c - 1
	Fn16485(m, A, H, bx, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+10)) >= 1<<48 {
		panic(oob{})
	}
	ft = int32(*(*uint16)(unsafe.Add(a, uint64(A)+8)))
	if ft != 0 {
		bY = ft
		goto u
	}
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+16)) >= 1<<48 {
		panic(oob{})
	}
	jD = *(*int64)(unsafe.Add(a, uint64(I)+8))
	dI = jD + bx
	jE = *(*int64)(unsafe.Add(a, uint64(I)))
	if 0 <= jE {
		aZ = dI
		goto w
	}
	cc = dI
b6:
	m.StepsLeft = c - 1
	lq = Fn16494(m, H, cc, 1)
	a = m.M
	c = m.StepsLeft
	if lq&1 != 0 {
		aZ = cc
		goto w
	}
	*(*int64)(unsafe.Add(a, uint64(I))) = dc
	aZ = cc
w:
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aY))) = uint8(cJ)
	lr = int32(uint32(cJ) >> 8)
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aZ))) = uint8(lr)
b7:
	bY = 0
u:
	m.G0 = A + 16
	if bY&65535 != 0 {
		b = bY
		goto a
	}
b8:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+302)) >= 1<<48 {
		panic(oob{})
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint64(e)+300)))
	bJ = l1 + 4
	J = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(J+9419456) >= m.MaxMem || !guarded && uint64(J+9419456)|(m.MemSize.Load()-uint64(J+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint64(J+9419456))))
	r = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+184)) >= 1<<48 {
		panic(oob{})
	}
	cM = *(*int32)(unsafe.Add(a, uint64(r)+180))
	if cM == 0 {
		goto aa
	}
	if ai == 0 {
		goto aa
	}
	S = base.I64_extend_i32_u(ai-1) & 255
	if guarded && uint64(r+S<<2) >= m.MaxMem || !guarded && uint64(r+S<<2)|(m.MemSize.Load()-uint64(r+S<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cN = *(*int32)(unsafe.Add(a, uint64(r+S<<2)+260))
	if cN&32768 == 0 {
		goto b9
	}
	if cN&2560 == 512 {
		goto ca
	}
	fw = 3
	if ai == fw {
		goto cb
	}
	fx = 2
cc:
	b = fx
	goto a
by:
	m.StepsLeft = c - 1
	Fn16485(m, d, H, n, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	fo = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if fo != 0 {
		b = fo
		goto a
	}
	ln = *(*int32)(unsafe.Add(a, uint64(q)+180))
	fp = ln
	goto bz
bA:
	aV = dA & 4294967294
	goto bB
bC:
	m.StepsLeft = c - 1
	Fn16485(m, d, H, aV, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	fq = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if fq != 0 {
		b = fq
		goto a
	}
	goto bD
bZ:
	if !guarded && uint64(aW+263944)|(m.MemSize.Load()-uint64(aW+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	b9 = *(*int64)(unsafe.Add(a, uint64(aW+263944)+8))
	if guarded && uint64(b9+n) >= m.MaxMem || !guarded && uint64(b9+n)|(m.MemSize.Load()-uint64(b9+n+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b9+n))) = uint16(cJ)
	goto b8
b0:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	dD = *(*int64)(unsafe.Add(a, uint64(g)))
	if bw == dD {
		goto cd
	}
	if bw|int64(-9223372036854775807-1) == dD {
		goto ce
	}
	m.StepsLeft = c - 1
	Fn16485(m, A, H, n, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+10)) >= 1<<48 {
		panic(oob{})
	}
	fr = int32(*(*uint16)(unsafe.Add(a, uint64(A)+8)))
	if fr != 0 {
		bY = fr
		goto u
	}
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	jv = *(*int64)(unsafe.Add(a, uint64(g)+8))
	dE = jv + n
	jw = *(*int64)(unsafe.Add(a, uint64(g)))
	if 0 <= jw {
		aX = dE
		goto x
	}
	ca = dE
cf:
	m.StepsLeft = c - 1
	lo = Fn16494(m, H, ca, 2)
	a = m.M
	c = m.StepsLeft
	if lo&1 != 0 {
		aX = ca
		goto x
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = bw
	aX = ca
x:
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(aX))) = uint16(cJ)
	goto b7
cd:
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	jt = *(*int64)(unsafe.Add(a, uint64(g)+8))
	aX = jt + n
	goto x
ce:
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	ju = *(*int64)(unsafe.Add(a, uint64(g)+8))
	ca = ju + n
	goto cf
b1:
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	jx = *(*int64)(unsafe.Add(a, uint64(g)+8))
	aY = jx + n
	goto v
b2:
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	jy = *(*int64)(unsafe.Add(a, uint64(g)+8))
	cb = jy + n
	goto b3
b4:
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+16)) >= 1<<48 {
		panic(oob{})
	}
	jB = *(*int64)(unsafe.Add(a, uint64(I)+8))
	aZ = jB + bx
	goto w
b5:
	if !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+16)) >= 1<<48 {
		panic(oob{})
	}
	jC = *(*int64)(unsafe.Add(a, uint64(I)+8))
	cc = jC + bx
	goto b6
cg:
	iW = 3
	if ai == iW {
		goto ch
	}
	iX = 2
ci:
	b = iX
	goto a
y:
	dK = int64(uint64(o) >> 12)
	bK = dK & 16383
	ls = int32(*(*uint8)(unsafe.Add(a, uint64(r)+138)))
	if ls&4 == 0 {
		goto ab
	}
	if o&1 == 0 {
		goto ab
	}
	aF = J + 263944
	if guarded && uint64(aF+bK<<4) >= m.MaxMem || !guarded && uint64(aF+bK<<4)|(m.MemSize.Load()-uint64(aF+bK<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	jI = *(*int64)(unsafe.Add(a, uint64(aF+bK<<4)))
	if dK != jI&9223372036854775807 {
		goto cj
	}
	fI = cM
ck:
	dL = o + 1
	if fI != 0 {
		goto cl
	}
	a0 = dL
cm:
	if guarded && uint64(aF+int64(uint64(a0)>>8)&262128) >= m.MaxMem || !guarded && uint64(aF+int64(uint64(a0)>>8)&262128)|(m.MemSize.Load()-uint64(aF+int64(uint64(a0)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	jJ = *(*int64)(unsafe.Add(a, uint64(aF+int64(uint64(a0)>>8)&262128)))
	if jJ&9223372036854775807 != int64(uint64(a0)>>12) {
		goto cn
	}
co:
	b = 4
	goto a
d:
	dd = (bJ - cd) & 4294967295
	if guarded && uint64(r+S<<2) >= m.MaxMem || !guarded && uint64(r+S<<2)|(m.MemSize.Load()-uint64(r+S<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	fE = *(*int32)(unsafe.Add(a, uint64(r+S<<2)+236))
	if cN&1024 != 0 {
		goto cp
	}
	if uint64(base.I64_extend_i32_u(fE)) <= uint64(dd) {
		goto cg
	}
cq:
	o = bJ & 4294967295
	goto y
aa:
	if cM != 0 {
		goto ac
	}
	if 18446462598732840959 < uint64(l1-140737488355324) {
		goto ac
	}
	fy = 3
	if ai == fy {
		goto cr
	}
	fz = 2
cs:
	b = fz
	goto a
b9:
	fu = 3
	if ai == fu {
		goto ct
	}
	fv = 2
cu:
	b = fv
	goto a
ct:
	fv = fu
	goto cu
cv:
	if 4 < uint32(ai) {
		cd = 0
		goto d
	}
	if guarded && uint64(r+S<<2) >= m.MaxMem || !guarded && uint64(r+S<<2)|(m.MemSize.Load()-uint64(r+S<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	jH = int64(*(*uint32)(unsafe.Add(a, uint64(r+S<<2)+220)))
	cd = jH
	goto d
cw:
	jG = *(*int64)(unsafe.Add(a, uint64(r)+160))
	cd = jG
	goto d
cx:
	jF = *(*int64)(unsafe.Add(a, uint64(r)+152))
	cd = jF
	goto d
ca:
	switch ai - 5 {
	case 0:
		goto cx
	case 1:
		goto cw
	default:
		goto cv
	}
cb:
	fx = fw
	goto cc
ac:
	if cM != 0 {
		goto cy
	}
	if bJ == -1 {
		goto cz
	}
	if 18446462598732840959 < uint64(l1-140737488355323) {
		o = bJ
		goto y
	}
	fC = 3
	if ai == fC {
		goto cA
	}
	fD = 2
cB:
	b = fD
	goto a
cr:
	fz = fy
	goto cs
cy:
	o = bJ & 4294967295
	goto y
cz:
	fA = 3
	if ai == fA {
		goto cC
	}
	fB = 2
cD:
	b = fB
	goto a
cC:
	fB = fA
	goto cD
cA:
	fD = fC
	goto cB
cp:
	if uint64(base.I64_extend_i32_u(fE)) < uint64(dd) {
		goto cE
	}
cF:
	fF = 3
	if ai == fF {
		goto cG
	}
	fG = 2
cH:
	b = fG
	goto a
cE:
	if cN&4194304 != 0 {
		goto cI
	}
	dJ = 65535
cJ:
	if uint64(dd) < uint64(dJ) {
		goto cq
	}
	goto cF
cI:
	dJ = 4294967295
	goto cJ
cG:
	fG = fF
	goto cH
ab:
	fK = 3
	if uint32(aP) <= 49151 {
		goto cK
	}
	fL = 0
cL:
	fM = 12
	if aP&fM != fM {
		goto cM
	}
	fN = 0
cN:
	fO = 48
	if aP&fO != fO {
		goto cO
	}
	fP = 0
cP:
	fQ = 192
	if aP&fQ != fQ {
		goto cQ
	}
	fR = 0
cR:
	fS = 768
	if aP&fS != fS {
		goto cS
	}
	fT = 0
cT:
	fU = 3072
	if aP&fU != fU {
		goto cU
	}
	fV = 0
cV:
	fW = 12288
	if aP&fW != fW {
		goto cW
	}
	fX = 0
cX:
	cO = (base.B2i32(aP&fK != fK) | fL | fN | fP | fR | fT | fV | fX) & 255
	a1 = J + bK<<4
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	jK = *(*int64)(unsafe.Add(a, uint64(a1)+uint64(_consts[79])))
	if jK == int64(uint64(o+1)>>12) {
		goto cY
	}
	jL = m.G0
	B = jL - 16
	m.G0 = B
	dM = J + 263944
	h = dM + int64(uint64(o)>>8)&262128
	by = int64(uint64(o) >> 12)
	dN = 4095
	if o&dN != dN {
		goto cZ
	}
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	dQ = *(*int64)(unsafe.Add(a, uint64(h)))
	if by == dQ {
		goto c0
	}
	if by|int64(-9223372036854775807-1) == dQ {
		goto c1
	}
	m.StepsLeft = c - 1
	Fn16485(m, B, J, o, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+10)) >= 1<<48 {
		panic(oob{})
	}
	fZ = int32(*(*uint16)(unsafe.Add(a, uint64(B)+8)))
	if fZ != 0 {
		bZ = fZ
		goto z
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	jS = *(*int64)(unsafe.Add(a, uint64(h)+8))
	dR = jS + o
	jT = *(*int64)(unsafe.Add(a, uint64(h)))
	if 0 <= jT {
		a3 = dR
		goto A
	}
	cg = dR
c2:
	m.StepsLeft = c - 1
	lv = Fn16494(m, J, cg, 1)
	a = m.M
	c = m.StepsLeft
	if lv&1 != 0 {
		a3 = cg
		goto A
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = by
	a3 = cg
A:
	bz = o + 1
	K = dM + int64(uint64(bz)>>8)&262128
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+8)) >= 1<<48 {
		panic(oob{})
	}
	dS = *(*int64)(unsafe.Add(a, uint64(K)))
	de = int64(uint64(bz) >> 12)
	if dS == de {
		goto c3
	}
	if de|int64(-9223372036854775807-1) == dS {
		goto c4
	}
	m.StepsLeft = c - 1
	Fn16485(m, B, J, bz, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+10)) >= 1<<48 {
		panic(oob{})
	}
	f0 = int32(*(*uint16)(unsafe.Add(a, uint64(B)+8)))
	if f0 != 0 {
		bZ = f0
		goto z
	}
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	jW = *(*int64)(unsafe.Add(a, uint64(K)+8))
	dT = jW + bz
	jX = *(*int64)(unsafe.Add(a, uint64(K)))
	if 0 <= jX {
		a4 = dT
		goto B
	}
	ch = dT
c5:
	m.StepsLeft = c - 1
	lw = Fn16494(m, J, ch, 1)
	a = m.M
	c = m.StepsLeft
	if lw&1 != 0 {
		a4 = ch
		goto B
	}
	*(*int64)(unsafe.Add(a, uint64(K))) = de
	a4 = ch
B:
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a3))) = uint8(cO)
	lx = int32(uint32(cO) >> 8)
	if guarded && uint64(a4) >= m.MaxMem || !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a4))) = uint8(lx)
c6:
	bZ = 0
z:
	m.G0 = B + 16
	if bZ&65535 != 0 {
		b = bZ
		goto a
	}
c7:
	bL = l1 + 6
	L = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(L+9419456) >= m.MaxMem || !guarded && uint64(L+9419456)|(m.MemSize.Load()-uint64(L+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint64(L+9419456))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+304)) >= 1<<48 {
		panic(oob{})
	}
	cP = int32(*(*uint16)(unsafe.Add(a, uint64(e)+302)))
	s = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+184)) >= 1<<48 {
		panic(oob{})
	}
	cQ = *(*int32)(unsafe.Add(a, uint64(s)+180))
	if cQ == 0 {
		goto ad
	}
	if aj == 0 {
		goto ad
	}
	T = base.I64_extend_i32_u(aj-1) & 255
	if guarded && uint64(s+T<<2) >= m.MaxMem || !guarded && uint64(s+T<<2)|(m.MemSize.Load()-uint64(s+T<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cR = *(*int32)(unsafe.Add(a, uint64(s+T<<2)+260))
	if cR&32768 == 0 {
		goto c8
	}
	if cR&2560 == 512 {
		goto c9
	}
	f3 = 3
	if aj == f3 {
		goto da
	}
	f4 = 2
db:
	b = f4
	goto a
cj:
	m.StepsLeft = c - 1
	Fn16485(m, d, J, o, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	fH = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if fH != 0 {
		b = fH
		goto a
	}
	lt = *(*int32)(unsafe.Add(a, uint64(r)+180))
	fI = lt
	goto ck
cl:
	a0 = dL & 4294967294
	goto cm
cn:
	m.StepsLeft = c - 1
	Fn16485(m, d, J, a0, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if fJ != 0 {
		b = fJ
		goto a
	}
	goto co
cK:
	fL = -128
	goto cL
cM:
	fN = 2
	goto cN
cO:
	fP = 4
	goto cP
cQ:
	fR = 8
	goto cR
cS:
	fT = 16
	goto cT
cU:
	fV = 32
	goto cV
cW:
	fX = 64
	goto cX
cY:
	if !guarded && uint64(a1+263944)|(m.MemSize.Load()-uint64(a1+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	ce = *(*int64)(unsafe.Add(a, uint64(a1+263944)+8))
	if guarded && uint64(ce+o) >= m.MaxMem || !guarded && uint64(ce+o)|(m.MemSize.Load()-uint64(ce+o+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ce+o))) = uint16(cO)
	goto c7
cZ:
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	dO = *(*int64)(unsafe.Add(a, uint64(h)))
	if by == dO {
		goto dc
	}
	if by|int64(-9223372036854775807-1) == dO {
		goto dd
	}
	m.StepsLeft = c - 1
	Fn16485(m, B, J, o, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+10)) >= 1<<48 {
		panic(oob{})
	}
	fY = int32(*(*uint16)(unsafe.Add(a, uint64(B)+8)))
	if fY != 0 {
		bZ = fY
		goto z
	}
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	jO = *(*int64)(unsafe.Add(a, uint64(h)+8))
	dP = jO + o
	jP = *(*int64)(unsafe.Add(a, uint64(h)))
	if 0 <= jP {
		a2 = dP
		goto C
	}
	cf = dP
de:
	m.StepsLeft = c - 1
	lu = Fn16494(m, J, cf, 2)
	a = m.M
	c = m.StepsLeft
	if lu&1 != 0 {
		a2 = cf
		goto C
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = by
	a2 = cf
C:
	if guarded && uint64(a2) >= m.MaxMem || !guarded && uint64(a2)|(m.MemSize.Load()-uint64(a2+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a2))) = uint16(cO)
	goto c6
dc:
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	jM = *(*int64)(unsafe.Add(a, uint64(h)+8))
	a2 = jM + o
	goto C
dd:
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	jN = *(*int64)(unsafe.Add(a, uint64(h)+8))
	cf = jN + o
	goto de
c0:
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	jQ = *(*int64)(unsafe.Add(a, uint64(h)+8))
	a3 = jQ + o
	goto A
c1:
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int64)(unsafe.Add(a, uint64(h)+8))
	cg = jR + o
	goto c2
c3:
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	jU = *(*int64)(unsafe.Add(a, uint64(K)+8))
	a4 = jU + bz
	goto B
c4:
	if !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+16)) >= 1<<48 {
		panic(oob{})
	}
	jV = *(*int64)(unsafe.Add(a, uint64(K)+8))
	ch = jV + bz
	goto c5
df:
	iU = 3
	if aj == iU {
		goto dg
	}
	iV = 2
dh:
	b = iV
	goto a
D:
	dV = int64(uint64(p) >> 12)
	bM = dV & 16383
	ly = int32(*(*uint8)(unsafe.Add(a, uint64(s)+138)))
	if ly&4 == 0 {
		goto ae
	}
	if p&1 == 0 {
		goto ae
	}
	aG = L + 263944
	if guarded && uint64(aG+bM<<4) >= m.MaxMem || !guarded && uint64(aG+bM<<4)|(m.MemSize.Load()-uint64(aG+bM<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	j1 = *(*int64)(unsafe.Add(a, uint64(aG+bM<<4)))
	if dV != j1&9223372036854775807 {
		goto di
	}
	gf = cQ
dj:
	dW = p + 1
	if gf != 0 {
		goto dk
	}
	a5 = dW
dl:
	if guarded && uint64(aG+int64(uint64(a5)>>8)&262128) >= m.MaxMem || !guarded && uint64(aG+int64(uint64(a5)>>8)&262128)|(m.MemSize.Load()-uint64(aG+int64(uint64(a5)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	j2 = *(*int64)(unsafe.Add(a, uint64(aG+int64(uint64(a5)>>8)&262128)))
	if j2&9223372036854775807 != int64(uint64(a5)>>12) {
		goto dm
	}
dn:
	b = 4
	goto a
e:
	df = (bL - ci) & 4294967295
	if guarded && uint64(s+T<<2) >= m.MaxMem || !guarded && uint64(s+T<<2)|(m.MemSize.Load()-uint64(s+T<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	gb = *(*int32)(unsafe.Add(a, uint64(s+T<<2)+236))
	if cR&1024 != 0 {
		goto do
	}
	if uint64(base.I64_extend_i32_u(gb)) <= uint64(df) {
		goto df
	}
dp:
	p = bL & 4294967295
	goto D
ad:
	if cQ != 0 {
		goto af
	}
	if 18446462598732840959 < uint64(l1-140737488355322) {
		goto af
	}
	f5 = 3
	if aj == f5 {
		goto dq
	}
	f6 = 2
dr:
	b = f6
	goto a
c8:
	f1 = 3
	if aj == f1 {
		goto ds
	}
	f2 = 2
dt:
	b = f2
	goto a
ds:
	f2 = f1
	goto dt
du:
	if 4 < uint32(aj) {
		ci = 0
		goto e
	}
	if guarded && uint64(s+T<<2) >= m.MaxMem || !guarded && uint64(s+T<<2)|(m.MemSize.Load()-uint64(s+T<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	j0 = int64(*(*uint32)(unsafe.Add(a, uint64(s+T<<2)+220)))
	ci = j0
	goto e
dv:
	jZ = *(*int64)(unsafe.Add(a, uint64(s)+160))
	ci = jZ
	goto e
dw:
	jY = *(*int64)(unsafe.Add(a, uint64(s)+152))
	ci = jY
	goto e
c9:
	switch aj - 5 {
	case 0:
		goto dw
	case 1:
		goto dv
	default:
		goto du
	}
da:
	f4 = f3
	goto db
af:
	if cQ != 0 {
		goto dx
	}
	if bL == -1 {
		goto dy
	}
	if 18446462598732840959 < uint64(l1-140737488355321) {
		p = bL
		goto D
	}
	f9 = 3
	if aj == f9 {
		goto dz
	}
	ga = 2
dA:
	b = ga
	goto a
dq:
	f6 = f5
	goto dr
dx:
	p = bL & 4294967295
	goto D
dy:
	f7 = 3
	if aj == f7 {
		goto dB
	}
	f8 = 2
dC:
	b = f8
	goto a
dB:
	f8 = f7
	goto dC
dz:
	ga = f9
	goto dA
do:
	if uint64(base.I64_extend_i32_u(gb)) < uint64(df) {
		goto dD
	}
dE:
	gc = 3
	if aj == gc {
		goto dF
	}
	gd = 2
dG:
	b = gd
	goto a
dD:
	if cR&4194304 != 0 {
		goto dH
	}
	dU = 65535
dI:
	if uint64(df) < uint64(dU) {
		goto dp
	}
	goto dE
dH:
	dU = 4294967295
	goto dI
dF:
	gd = gc
	goto dG
ae:
	a6 = L + bM<<4
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	j3 = *(*int64)(unsafe.Add(a, uint64(a6)+uint64(_consts[79])))
	if j3 == int64(uint64(p+1)>>12) {
		goto dJ
	}
	j4 = m.G0
	C = j4 - 16
	m.G0 = C
	dX = L + 263944
	i = dX + int64(uint64(p)>>8)&262128
	bA = int64(uint64(p) >> 12)
	dY = 4095
	if p&dY != dY {
		goto dK
	}
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	d1 = *(*int64)(unsafe.Add(a, uint64(i)))
	if bA == d1 {
		goto dL
	}
	if bA|int64(-9223372036854775807-1) == d1 {
		goto dM
	}
	m.StepsLeft = c - 1
	Fn16485(m, C, L, p, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+10)) >= 1<<48 {
		panic(oob{})
	}
	gi = int32(*(*uint16)(unsafe.Add(a, uint64(C)+8)))
	if gi != 0 {
		b0 = gi
		goto E
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	kb = *(*int64)(unsafe.Add(a, uint64(i)+8))
	d2 = kb + p
	kc = *(*int64)(unsafe.Add(a, uint64(i)))
	if 0 <= kc {
		a8 = d2
		goto F
	}
	cl = d2
dN:
	m.StepsLeft = c - 1
	lB = Fn16494(m, L, cl, 1)
	a = m.M
	c = m.StepsLeft
	if lB&1 != 0 {
		a8 = cl
		goto F
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = bA
	a8 = cl
F:
	bB = p + 1
	N = dX + int64(uint64(bB)>>8)&262128
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+8)) >= 1<<48 {
		panic(oob{})
	}
	d3 = *(*int64)(unsafe.Add(a, uint64(N)))
	dg = int64(uint64(bB) >> 12)
	if d3 == dg {
		goto dO
	}
	if dg|int64(-9223372036854775807-1) == d3 {
		goto dP
	}
	m.StepsLeft = c - 1
	Fn16485(m, C, L, bB, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+10)) >= 1<<48 {
		panic(oob{})
	}
	gj = int32(*(*uint16)(unsafe.Add(a, uint64(C)+8)))
	if gj != 0 {
		b0 = gj
		goto E
	}
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	kf = *(*int64)(unsafe.Add(a, uint64(N)+8))
	d4 = kf + bB
	kg = *(*int64)(unsafe.Add(a, uint64(N)))
	if 0 <= kg {
		a9 = d4
		goto G
	}
	cm = d4
dQ:
	m.StepsLeft = c - 1
	lC = Fn16494(m, L, cm, 1)
	a = m.M
	c = m.StepsLeft
	if lC&1 != 0 {
		a9 = cm
		goto G
	}
	*(*int64)(unsafe.Add(a, uint64(N))) = dg
	a9 = cm
G:
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a8))) = uint8(cP)
	lD = int32(uint32(cP) >> 8)
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a9))) = uint8(lD)
dR:
	b0 = 0
E:
	m.G0 = C + 16
	if b0&65535 != 0 {
		b = b0
		goto a
	}
dS:
	as = l1 + 8
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+312)) >= 1<<48 {
		panic(oob{})
	}
	dh = *(*int64)(unsafe.Add(a, uint64(e)+304))
	if l2&1 != 0 {
		goto dT
	}
	au = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(au+9419456) >= m.MaxMem || !guarded && uint64(au+9419456)|(m.MemSize.Load()-uint64(au+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint64(au+9419456))))
	u = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+184)) >= 1<<48 {
		panic(oob{})
	}
	cU = *(*int32)(unsafe.Add(a, uint64(u)+180))
	if cU == 0 {
		goto ag
	}
	if al == 0 {
		goto ag
	}
	V = base.I64_extend_i32_u(al-1) & 255
	if guarded && uint64(u+V<<2) >= m.MaxMem || !guarded && uint64(u+V<<2)|(m.MemSize.Load()-uint64(u+V<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cV = *(*int32)(unsafe.Add(a, uint64(u+V<<2)+260))
	if cV&32768 == 0 {
		goto dU
	}
	if cV&2560 == 512 {
		goto dV
	}
	gr = 3
	if al == gr {
		goto dW
	}
	gs = 2
dX:
	b = gs
	goto a
di:
	m.StepsLeft = c - 1
	Fn16485(m, d, L, p, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	ge = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if ge != 0 {
		b = ge
		goto a
	}
	lz = *(*int32)(unsafe.Add(a, uint64(s)+180))
	gf = lz
	goto dj
dk:
	a5 = dW & 4294967294
	goto dl
dm:
	m.StepsLeft = c - 1
	Fn16485(m, d, L, a5, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if gg != 0 {
		b = gg
		goto a
	}
	goto dn
dJ:
	if !guarded && uint64(a6+263944)|(m.MemSize.Load()-uint64(a6+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cj = *(*int64)(unsafe.Add(a, uint64(a6+263944)+8))
	if guarded && uint64(cj+p) >= m.MaxMem || !guarded && uint64(cj+p)|(m.MemSize.Load()-uint64(cj+p+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cj+p))) = uint16(cP)
	goto dS
dK:
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+8)) >= 1<<48 {
		panic(oob{})
	}
	dZ = *(*int64)(unsafe.Add(a, uint64(i)))
	if bA == dZ {
		goto dY
	}
	if bA|int64(-9223372036854775807-1) == dZ {
		goto dZ
	}
	m.StepsLeft = c - 1
	Fn16485(m, C, L, p, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+10)) >= 1<<48 {
		panic(oob{})
	}
	gh = int32(*(*uint16)(unsafe.Add(a, uint64(C)+8)))
	if gh != 0 {
		b0 = gh
		goto E
	}
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	j7 = *(*int64)(unsafe.Add(a, uint64(i)+8))
	d0 = j7 + p
	j8 = *(*int64)(unsafe.Add(a, uint64(i)))
	if 0 <= j8 {
		a7 = d0
		goto H
	}
	ck = d0
d0:
	m.StepsLeft = c - 1
	lA = Fn16494(m, L, ck, 2)
	a = m.M
	c = m.StepsLeft
	if lA&1 != 0 {
		a7 = ck
		goto H
	}
	*(*int64)(unsafe.Add(a, uint64(i))) = bA
	a7 = ck
H:
	if guarded && uint64(a7) >= m.MaxMem || !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a7))) = uint16(cP)
	goto dR
dY:
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	j5 = *(*int64)(unsafe.Add(a, uint64(i)+8))
	a7 = j5 + p
	goto H
dZ:
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	j6 = *(*int64)(unsafe.Add(a, uint64(i)+8))
	ck = j6 + p
	goto d0
dL:
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	j9 = *(*int64)(unsafe.Add(a, uint64(i)+8))
	a8 = j9 + p
	goto F
dM:
	if !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	ka = *(*int64)(unsafe.Add(a, uint64(i)+8))
	cl = ka + p
	goto dN
dO:
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	kd = *(*int64)(unsafe.Add(a, uint64(N)+8))
	a9 = kd + bB
	goto G
dP:
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+16)) >= 1<<48 {
		panic(oob{})
	}
	ke = *(*int64)(unsafe.Add(a, uint64(N)+8))
	cm = ke + bB
	goto dQ
d1:
	iS = 3
	if ak == iS {
		goto d2
	}
	iT = 2
d3:
	b = iT
	goto a
d4:
	iQ = 3
	if ap == iQ {
		goto d5
	}
	iR = 2
d6:
	b = iR
	goto a
f:
	eA = 0
	di = eA
	dj = eA
d7:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	az = l1 + di
	dk = az + 32
	aA = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(aA+9419456) >= m.MaxMem || !guarded && uint64(aA+9419456)|(m.MemSize.Load()-uint64(aA+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint64(aA+9419456))))
	lQ = int32(*(*uint16)(unsafe.Add(a, uint64(e)+298)))
	bm = e + 320 + (dj+base.I64_extend_i32_u(int32(uint32(lQ)>>11)))&7<<4
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	eB = *(*int64)(unsafe.Add(a, uint64(bm)))
	aB = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+184)) >= 1<<48 {
		panic(oob{})
	}
	c4 = *(*int32)(unsafe.Add(a, uint64(aB)+180))
	if c4 == 0 {
		goto ah
	}
	if aq == 0 {
		goto ah
	}
	bC = aB + base.I64_extend_i32_u(aq-1)&255<<2
	if guarded && uint64(bC) >= m.MaxMem || !guarded && uint64(bC)|(m.MemSize.Load()-uint64(bC+264)) >= 1<<48 {
		panic(oob{})
	}
	c5 = *(*int32)(unsafe.Add(a, uint64(bC)+260))
	if c5&32768 == 0 {
		goto d8
	}
	if c5&2560 == 512 {
		goto d9
	}
	id = 3
	if aq == id {
		goto ea
	}
	ie = 2
eb:
	b = ie
	goto a
I:
	es = int64(uint64(ad) >> 12)
	bU = es & 16383
	lM = int32(*(*uint8)(unsafe.Add(a, uint64(t)+138)))
	if lM&4 == 0 {
		goto ai
	}
	if ad&7 == 0 {
		goto ai
	}
	aL = at + 263944
	if guarded && uint64(aL+bU<<4) >= m.MaxMem || !guarded && uint64(aL+bU<<4)|(m.MemSize.Load()-uint64(aL+bU<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	kI = *(*int64)(unsafe.Add(a, uint64(aL+bU<<4)))
	if es != kI&9223372036854775807 {
		goto ec
	}
	hR = cS
ed:
	et = ad + 7
	if hR != 0 {
		goto ee
	}
	bi = et
ef:
	if guarded && uint64(aL+int64(uint64(bi)>>8)&262128) >= m.MaxMem || !guarded && uint64(aL+int64(uint64(bi)>>8)&262128)|(m.MemSize.Load()-uint64(aL+int64(uint64(bi)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kJ = *(*int64)(unsafe.Add(a, uint64(aL+int64(uint64(bi)>>8)&262128)))
	if kJ&9223372036854775807 != int64(uint64(bi)>>12) {
		goto eg
	}
eh:
	b = 4
	goto a
g:
	ep = (as - cv) & 4294967295
	eq = ep + 7
	if guarded && uint64(t+U<<2) >= m.MaxMem || !guarded && uint64(t+U<<2)|(m.MemSize.Load()-uint64(t+U<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	hN = *(*int32)(unsafe.Add(a, uint64(t+U<<2)+236))
	if cT&1024 != 0 {
		goto ei
	}
	if uint64(base.I64_extend_i32_u(hN)) < uint64(eq) {
		goto d1
	}
ej:
	ad = as & 4294967295
	goto I
ek:
	hL = 3
	if al == hL {
		goto el
	}
	hM = 2
em:
	b = hM
	goto a
J:
	d8 = int64(uint64(W) >> 12)
	bN = d8 & 16383
	lE = int32(*(*uint8)(unsafe.Add(a, uint64(u)+138)))
	if lE&4 == 0 {
		goto aj
	}
	if W&3 == 0 {
		goto aj
	}
	aH = au + 263944
	if guarded && uint64(aH+bN<<4) >= m.MaxMem || !guarded && uint64(aH+bN<<4)|(m.MemSize.Load()-uint64(aH+bN<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	kn = *(*int64)(unsafe.Add(a, uint64(aH+bN<<4)))
	if d8 != kn&9223372036854775807 {
		goto en
	}
	gJ = cU
eo:
	d9 = W + 3
	if gJ != 0 {
		goto ep
	}
	ba = d9
eq:
	if guarded && uint64(aH+int64(uint64(ba)>>8)&262128) >= m.MaxMem || !guarded && uint64(aH+int64(uint64(ba)>>8)&262128)|(m.MemSize.Load()-uint64(aH+int64(uint64(ba)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	ko = *(*int64)(unsafe.Add(a, uint64(aH+int64(uint64(ba)>>8)&262128)))
	if ko&9223372036854775807 != int64(uint64(ba)>>12) {
		goto er
	}
es:
	b = 4
	goto a
h:
	d5 = (as - cn) & 4294967295
	d6 = d5 + 3
	if guarded && uint64(u+V<<2) >= m.MaxMem || !guarded && uint64(u+V<<2)|(m.MemSize.Load()-uint64(u+V<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	gF = *(*int32)(unsafe.Add(a, uint64(u+V<<2)+236))
	if cV&1024 != 0 {
		goto et
	}
	if uint64(base.I64_extend_i32_u(gF)) < uint64(d6) {
		goto ek
	}
eu:
	W = as & 4294967295
	goto J
ag:
	if cU != 0 {
		goto ak
	}
	if 18446462598732840959 < uint64(l1-140737488355320) {
		goto ak
	}
	gz = 3
	if al == gz {
		goto ev
	}
	gA = 2
ew:
	b = gA
	goto a
al:
	if cS != 0 {
		goto am
	}
	if 18446462598732840959 < uint64(l1-140737488355320) {
		goto am
	}
	gt = 3
	if ak == gt {
		goto ex
	}
	gu = 2
ey:
	b = gu
	goto a
dT:
	at = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(at+9419456) >= m.MaxMem || !guarded && uint64(at+9419456)|(m.MemSize.Load()-uint64(at+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint64(at+9419456))))
	t = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+184)) >= 1<<48 {
		panic(oob{})
	}
	cS = *(*int32)(unsafe.Add(a, uint64(t)+180))
	if cS == 0 {
		goto al
	}
	if ak == 0 {
		goto al
	}
	U = base.I64_extend_i32_u(ak-1) & 255
	if guarded && uint64(t+U<<2) >= m.MaxMem || !guarded && uint64(t+U<<2)|(m.MemSize.Load()-uint64(t+U<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cT = *(*int32)(unsafe.Add(a, uint64(t+U<<2)+260))
	if cT&32768 == 0 {
		goto ez
	}
	if cT&2560 == 512 {
		goto eA
	}
	gm = 3
	if ak == gm {
		goto eB
	}
	gn = 2
eC:
	b = gn
	goto a
ez:
	gk = 3
	if ak == gk {
		goto eD
	}
	gl = 2
eE:
	b = gl
	goto a
eD:
	gl = gk
	goto eE
eF:
	if 4 < uint32(ak) {
		cv = b2
		goto g
	}
	if guarded && uint64(t+U<<2) >= m.MaxMem || !guarded && uint64(t+U<<2)|(m.MemSize.Load()-uint64(t+U<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	kj = int64(*(*uint32)(unsafe.Add(a, uint64(t+U<<2)+220)))
	cv = kj
	goto g
eG:
	ki = *(*int64)(unsafe.Add(a, uint64(t)+160))
	cv = ki
	goto g
eH:
	kh = *(*int64)(unsafe.Add(a, uint64(t)+152))
	cv = kh
	goto g
eA:
	switch ak - 5 {
	case 0:
		goto eH
	case 1:
		goto eG
	default:
		goto eF
	}
eB:
	gn = gm
	goto eC
dU:
	gp = 3
	if al == gp {
		goto eI
	}
	gq = 2
eJ:
	b = gq
	goto a
eI:
	gq = gp
	goto eJ
eK:
	if 4 < uint32(al) {
		cn = b2
		goto h
	}
	if guarded && uint64(u+V<<2) >= m.MaxMem || !guarded && uint64(u+V<<2)|(m.MemSize.Load()-uint64(u+V<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	km = int64(*(*uint32)(unsafe.Add(a, uint64(u+V<<2)+220)))
	cn = km
	goto h
eL:
	kl = *(*int64)(unsafe.Add(a, uint64(u)+160))
	cn = kl
	goto h
eM:
	kk = *(*int64)(unsafe.Add(a, uint64(u)+152))
	cn = kk
	goto h
dV:
	switch al - 5 {
	case 0:
		goto eM
	case 1:
		goto eL
	default:
		goto eK
	}
dW:
	gs = gr
	goto dX
am:
	if cS != 0 {
		goto eN
	}
	if 18446744073709551609 <= uint64(as) {
		goto eO
	}
	if 18446462598732840959 < uint64(l1-140737488355313) {
		ad = as
		goto I
	}
	gx = 3
	if ak == gx {
		goto eP
	}
	gy = 2
eQ:
	b = gy
	goto a
ex:
	gu = gt
	goto ey
eN:
	ad = as & 4294967295
	goto I
eO:
	gv = 3
	if ak == gv {
		goto eR
	}
	gw = 2
eS:
	b = gw
	goto a
eR:
	gw = gv
	goto eS
eP:
	gy = gx
	goto eQ
ak:
	if cU != 0 {
		goto eT
	}
	if 18446744073709551613 <= uint64(as) {
		goto eU
	}
	if 18446462598732840959 < uint64(l1-140737488355317) {
		W = as
		goto J
	}
	gD = 3
	if al == gD {
		goto eV
	}
	gE = 2
eW:
	b = gE
	goto a
ev:
	gA = gz
	goto ew
eT:
	W = as & 4294967295
	goto J
eU:
	gB = 3
	if al == gB {
		goto eX
	}
	gC = 2
eY:
	b = gC
	goto a
eX:
	gC = gB
	goto eY
eV:
	gE = gD
	goto eW
et:
	if uint64(base.I64_extend_i32_u(gF)) < uint64(d5) {
		goto eZ
	}
e0:
	gG = 3
	if al == gG {
		goto e1
	}
	gH = 2
e2:
	b = gH
	goto a
eZ:
	if cV&4194304 != 0 {
		goto e3
	}
	d7 = 65535
e4:
	if uint64(d6) <= uint64(d7) {
		goto eu
	}
	goto e0
e3:
	d7 = 4294967295
	goto e4
e1:
	gH = gG
	goto e2
aj:
	gL = base.I32_wrap_i64(dh)
	bb = au + bN<<4
	if guarded && uint64(bb) >= m.MaxMem || !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kp = *(*int64)(unsafe.Add(a, uint64(bb)+uint64(_consts[79])))
	if kp == int64(uint64(W+3)>>12) {
		goto e5
	}
	m.StepsLeft = c - 1
	gM = Fn16487(m, au, W, gL)
	a = m.M
	c = m.StepsLeft
	if gM&65535 != 0 {
		b = gM
		goto a
	}
e6:
	bO = l1 + 12
	av = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(av+9419456) >= m.MaxMem || !guarded && uint64(av+9419456)|(m.MemSize.Load()-uint64(av+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint64(av+9419456))))
	gN = int32(*(*uint16)(unsafe.Add(a, uint64(e)+168)))
	v = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+184)) >= 1<<48 {
		panic(oob{})
	}
	cW = *(*int32)(unsafe.Add(a, uint64(v)+180))
	if cW == 0 {
		goto an
	}
	if am == 0 {
		goto an
	}
	X = base.I64_extend_i32_u(am-1) & 255
	if guarded && uint64(v+X<<2) >= m.MaxMem || !guarded && uint64(v+X<<2)|(m.MemSize.Load()-uint64(v+X<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cX = *(*int32)(unsafe.Add(a, uint64(v+X<<2)+260))
	if cX&32768 == 0 {
		goto e7
	}
	if cX&2560 == 512 {
		goto e8
	}
	gQ = 3
	if am == gQ {
		goto e9
	}
	gR = 2
fa:
	b = gR
	goto a
en:
	m.StepsLeft = c - 1
	Fn16485(m, d, au, W, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	gI = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if gI != 0 {
		b = gI
		goto a
	}
	lF = *(*int32)(unsafe.Add(a, uint64(u)+180))
	gJ = lF
	goto eo
ep:
	ba = d9 & 4294967295
	goto eq
er:
	m.StepsLeft = c - 1
	Fn16485(m, d, au, ba, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	gK = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if gK != 0 {
		b = gK
		goto a
	}
	goto es
e5:
	if !guarded && uint64(bb+263944)|(m.MemSize.Load()-uint64(bb+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	co = *(*int64)(unsafe.Add(a, uint64(bb+263944)+8))
	if guarded && uint64(co+W) >= m.MaxMem || !guarded && uint64(co+W)|(m.MemSize.Load()-uint64(co+W+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(co+W))) = gL
	goto e6
fb:
	hJ = 3
	if am == hJ {
		goto fc
	}
	hK = 2
fd:
	b = hK
	goto a
K:
	ed = int64(uint64(Y) >> 12)
	bP = ed & 16383
	lG = int32(*(*uint8)(unsafe.Add(a, uint64(v)+138)))
	if lG&4 == 0 {
		goto ao
	}
	if Y&3 == 0 {
		goto ao
	}
	aI = av + 263944
	if guarded && uint64(aI+bP<<4) >= m.MaxMem || !guarded && uint64(aI+bP<<4)|(m.MemSize.Load()-uint64(aI+bP<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	kt = *(*int64)(unsafe.Add(a, uint64(aI+bP<<4)))
	if ed != kt&9223372036854775807 {
		goto fe
	}
	g2 = cW
ff:
	ee = Y + 3
	if g2 != 0 {
		goto fg
	}
	bc = ee
fh:
	if guarded && uint64(aI+int64(uint64(bc)>>8)&262128) >= m.MaxMem || !guarded && uint64(aI+int64(uint64(bc)>>8)&262128)|(m.MemSize.Load()-uint64(aI+int64(uint64(bc)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	ku = *(*int64)(unsafe.Add(a, uint64(aI+int64(uint64(bc)>>8)&262128)))
	if ku&9223372036854775807 != int64(uint64(bc)>>12) {
		goto fi
	}
fj:
	b = 4
	goto a
i:
	ea = (bO - cp) & 4294967295
	eb = ea + 3
	if guarded && uint64(v+X<<2) >= m.MaxMem || !guarded && uint64(v+X<<2)|(m.MemSize.Load()-uint64(v+X<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	gY = *(*int32)(unsafe.Add(a, uint64(v+X<<2)+236))
	if cX&1024 != 0 {
		goto fk
	}
	if uint64(base.I64_extend_i32_u(gY)) < uint64(eb) {
		goto fb
	}
fl:
	Y = bO & 4294967295
	goto K
an:
	if cW != 0 {
		goto ap
	}
	if 18446462598732840959 < uint64(l1-140737488355316) {
		goto ap
	}
	gS = 3
	if am == gS {
		goto fm
	}
	gT = 2
fn:
	b = gT
	goto a
e7:
	gO = 3
	if am == gO {
		goto fo
	}
	gP = 2
fp:
	b = gP
	goto a
fo:
	gP = gO
	goto fp
fq:
	if 4 < uint32(am) {
		cp = 0
		goto i
	}
	if guarded && uint64(v+X<<2) >= m.MaxMem || !guarded && uint64(v+X<<2)|(m.MemSize.Load()-uint64(v+X<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	ks = int64(*(*uint32)(unsafe.Add(a, uint64(v+X<<2)+220)))
	cp = ks
	goto i
fr:
	kr = *(*int64)(unsafe.Add(a, uint64(v)+160))
	cp = kr
	goto i
fs:
	kq = *(*int64)(unsafe.Add(a, uint64(v)+152))
	cp = kq
	goto i
e8:
	switch am - 5 {
	case 0:
		goto fs
	case 1:
		goto fr
	default:
		goto fq
	}
e9:
	gR = gQ
	goto fa
ap:
	if cW != 0 {
		goto ft
	}
	if 18446744073709551613 <= uint64(bO) {
		goto fu
	}
	if 18446462598732840959 < uint64(l1-140737488355313) {
		Y = bO
		goto K
	}
	gW = 3
	if am == gW {
		goto fv
	}
	gX = 2
fw:
	b = gX
	goto a
fm:
	gT = gS
	goto fn
ft:
	Y = bO & 4294967295
	goto K
fu:
	gU = 3
	if am == gU {
		goto fx
	}
	gV = 2
fy:
	b = gV
	goto a
fx:
	gV = gU
	goto fy
fv:
	gX = gW
	goto fw
fk:
	if uint64(base.I64_extend_i32_u(gY)) < uint64(ea) {
		goto fz
	}
fA:
	gZ = 3
	if am == gZ {
		goto fB
	}
	g0 = 2
fC:
	b = g0
	goto a
fz:
	if cX&4194304 != 0 {
		goto fD
	}
	ec = 65535
fE:
	if uint64(eb) <= uint64(ec) {
		goto fl
	}
	goto fA
fD:
	ec = 4294967295
	goto fE
fB:
	g0 = gZ
	goto fC
ao:
	bd = av + bP<<4
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kv = *(*int64)(unsafe.Add(a, uint64(bd)+uint64(_consts[79])))
	if kv == int64(uint64(Y+3)>>12) {
		goto fF
	}
	m.StepsLeft = c - 1
	g4 = Fn16487(m, av, Y, gN)
	a = m.M
	c = m.StepsLeft
	if g4&65535 != 0 {
		b = g4
		goto a
	}
fG:
	bQ = l1 + 16
	aw = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(aw+9419456) >= m.MaxMem || !guarded && uint64(aw+9419456)|(m.MemSize.Load()-uint64(aw+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint64(aw+9419456))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+316)) >= 1<<48 {
		panic(oob{})
	}
	g5 = *(*int32)(unsafe.Add(a, uint64(e)+312))
	w = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+184)) >= 1<<48 {
		panic(oob{})
	}
	cY = *(*int32)(unsafe.Add(a, uint64(w)+180))
	if cY == 0 {
		goto aq
	}
	if an == 0 {
		goto aq
	}
	Z = base.I64_extend_i32_u(an-1) & 255
	if guarded && uint64(w+Z<<2) >= m.MaxMem || !guarded && uint64(w+Z<<2)|(m.MemSize.Load()-uint64(w+Z<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	cZ = *(*int32)(unsafe.Add(a, uint64(w+Z<<2)+260))
	if cZ&32768 == 0 {
		goto fH
	}
	if cZ&2560 == 512 {
		goto fI
	}
	g8 = 3
	if an == g8 {
		goto fJ
	}
	g9 = 2
fK:
	b = g9
	goto a
fe:
	m.StepsLeft = c - 1
	Fn16485(m, d, av, Y, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if g1 != 0 {
		b = g1
		goto a
	}
	lH = *(*int32)(unsafe.Add(a, uint64(v)+180))
	g2 = lH
	goto ff
fg:
	bc = ee & 4294967295
	goto fh
fi:
	m.StepsLeft = c - 1
	Fn16485(m, d, av, bc, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if g3 != 0 {
		b = g3
		goto a
	}
	goto fj
fF:
	if !guarded && uint64(bd+263944)|(m.MemSize.Load()-uint64(bd+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cq = *(*int64)(unsafe.Add(a, uint64(bd+263944)+8))
	if guarded && uint64(cq+Y) >= m.MaxMem || !guarded && uint64(cq+Y)|(m.MemSize.Load()-uint64(cq+Y+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cq+Y))) = gN
	goto fG
fL:
	hH = 3
	if an == hH {
		goto fM
	}
	hI = 2
fN:
	b = hI
	goto a
L:
	ei = int64(uint64(aa) >> 12)
	bR = ei & 16383
	lI = int32(*(*uint8)(unsafe.Add(a, uint64(w)+138)))
	if lI&4 == 0 {
		goto ar
	}
	if aa&3 == 0 {
		goto ar
	}
	aJ = aw + 263944
	if guarded && uint64(aJ+bR<<4) >= m.MaxMem || !guarded && uint64(aJ+bR<<4)|(m.MemSize.Load()-uint64(aJ+bR<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	kz = *(*int64)(unsafe.Add(a, uint64(aJ+bR<<4)))
	if ei != kz&9223372036854775807 {
		goto fO
	}
	hk = cY
fP:
	ej = aa + 3
	if hk != 0 {
		goto fQ
	}
	be = ej
fR:
	if guarded && uint64(aJ+int64(uint64(be)>>8)&262128) >= m.MaxMem || !guarded && uint64(aJ+int64(uint64(be)>>8)&262128)|(m.MemSize.Load()-uint64(aJ+int64(uint64(be)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kA = *(*int64)(unsafe.Add(a, uint64(aJ+int64(uint64(be)>>8)&262128)))
	if kA&9223372036854775807 != int64(uint64(be)>>12) {
		goto fS
	}
fT:
	b = 4
	goto a
j:
	ef = (bQ - cr) & 4294967295
	eg = ef + 3
	if guarded && uint64(w+Z<<2) >= m.MaxMem || !guarded && uint64(w+Z<<2)|(m.MemSize.Load()-uint64(w+Z<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	hg = *(*int32)(unsafe.Add(a, uint64(w+Z<<2)+236))
	if cZ&1024 != 0 {
		goto fU
	}
	if uint64(base.I64_extend_i32_u(hg)) < uint64(eg) {
		goto fL
	}
fV:
	aa = bQ & 4294967295
	goto L
aq:
	if cY != 0 {
		goto as
	}
	if 18446462598732840959 < uint64(l1-140737488355312) {
		goto as
	}
	ha = 3
	if an == ha {
		goto fW
	}
	hb = 2
fX:
	b = hb
	goto a
fH:
	g6 = 3
	if an == g6 {
		goto fY
	}
	g7 = 2
fZ:
	b = g7
	goto a
fY:
	g7 = g6
	goto fZ
f0:
	if 4 < uint32(an) {
		cr = 0
		goto j
	}
	if guarded && uint64(w+Z<<2) >= m.MaxMem || !guarded && uint64(w+Z<<2)|(m.MemSize.Load()-uint64(w+Z<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	ky = int64(*(*uint32)(unsafe.Add(a, uint64(w+Z<<2)+220)))
	cr = ky
	goto j
f1:
	kx = *(*int64)(unsafe.Add(a, uint64(w)+160))
	cr = kx
	goto j
f2:
	kw = *(*int64)(unsafe.Add(a, uint64(w)+152))
	cr = kw
	goto j
fI:
	switch an - 5 {
	case 0:
		goto f2
	case 1:
		goto f1
	default:
		goto f0
	}
fJ:
	g9 = g8
	goto fK
as:
	if cY != 0 {
		goto f3
	}
	if 18446744073709551613 <= uint64(bQ) {
		goto f4
	}
	if 18446462598732840959 < uint64(l1-140737488355309) {
		aa = bQ
		goto L
	}
	he = 3
	if an == he {
		goto f5
	}
	hf = 2
f6:
	b = hf
	goto a
fW:
	hb = ha
	goto fX
f3:
	aa = bQ & 4294967295
	goto L
f4:
	hc = 3
	if an == hc {
		goto f7
	}
	hd = 2
f8:
	b = hd
	goto a
f7:
	hd = hc
	goto f8
f5:
	hf = he
	goto f6
fU:
	if uint64(base.I64_extend_i32_u(hg)) < uint64(ef) {
		goto f9
	}
ga:
	hh = 3
	if an == hh {
		goto gb
	}
	hi = 2
gc:
	b = hi
	goto a
f9:
	if cZ&4194304 != 0 {
		goto gd
	}
	eh = 65535
ge:
	if uint64(eg) <= uint64(eh) {
		goto fV
	}
	goto ga
gd:
	eh = 4294967295
	goto ge
gb:
	hi = hh
	goto gc
ar:
	bf = aw + bR<<4
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kB = *(*int64)(unsafe.Add(a, uint64(bf)+uint64(_consts[79])))
	if kB == int64(uint64(aa+3)>>12) {
		goto gf
	}
	m.StepsLeft = c - 1
	hm = Fn16487(m, aw, aa, g5)
	a = m.M
	c = m.StepsLeft
	if hm&65535 != 0 {
		b = hm
		goto a
	}
gg:
	bS = l1 + 20
	ax = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(ax+9419456) >= m.MaxMem || !guarded && uint64(ax+9419456)|(m.MemSize.Load()-uint64(ax+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint64(ax+9419456))))
	hn = int32(*(*uint16)(unsafe.Add(a, uint64(e)+172)))
	x = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+184)) >= 1<<48 {
		panic(oob{})
	}
	c0 = *(*int32)(unsafe.Add(a, uint64(x)+180))
	if c0 == 0 {
		goto at
	}
	if ao == 0 {
		goto at
	}
	ab = base.I64_extend_i32_u(ao-1) & 255
	if guarded && uint64(x+ab<<2) >= m.MaxMem || !guarded && uint64(x+ab<<2)|(m.MemSize.Load()-uint64(x+ab<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	c1 = *(*int32)(unsafe.Add(a, uint64(x+ab<<2)+260))
	if c1&32768 == 0 {
		goto gh
	}
	if c1&2560 == 512 {
		goto gi
	}
	hq = 3
	if ao == hq {
		goto gj
	}
	hr = 2
gk:
	b = hr
	goto a
fO:
	m.StepsLeft = c - 1
	Fn16485(m, d, aw, aa, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	hj = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if hj != 0 {
		b = hj
		goto a
	}
	lJ = *(*int32)(unsafe.Add(a, uint64(w)+180))
	hk = lJ
	goto fP
fQ:
	be = ej & 4294967295
	goto fR
fS:
	m.StepsLeft = c - 1
	Fn16485(m, d, aw, be, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if hl != 0 {
		b = hl
		goto a
	}
	goto fT
gf:
	if !guarded && uint64(bf+263944)|(m.MemSize.Load()-uint64(bf+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cs = *(*int64)(unsafe.Add(a, uint64(bf+263944)+8))
	if guarded && uint64(cs+aa) >= m.MaxMem || !guarded && uint64(cs+aa)|(m.MemSize.Load()-uint64(cs+aa+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cs+aa))) = g5
	goto gg
gl:
	hF = 3
	if ao == hF {
		goto gm
	}
	hG = 2
gn:
	b = hG
	goto a
M:
	en = int64(uint64(ac) >> 12)
	bT = en & 16383
	lK = int32(*(*uint8)(unsafe.Add(a, uint64(x)+138)))
	if lK&4 == 0 {
		goto au
	}
	if ac&3 == 0 {
		goto au
	}
	aK = ax + 263944
	if guarded && uint64(aK+bT<<4) >= m.MaxMem || !guarded && uint64(aK+bT<<4)|(m.MemSize.Load()-uint64(aK+bT<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	kF = *(*int64)(unsafe.Add(a, uint64(aK+bT<<4)))
	if en != kF&9223372036854775807 {
		goto gp
	}
	hC = c0
gq:
	eo = ac + 3
	if hC != 0 {
		goto gr
	}
	bg = eo
gs:
	if guarded && uint64(aK+int64(uint64(bg)>>8)&262128) >= m.MaxMem || !guarded && uint64(aK+int64(uint64(bg)>>8)&262128)|(m.MemSize.Load()-uint64(aK+int64(uint64(bg)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kG = *(*int64)(unsafe.Add(a, uint64(aK+int64(uint64(bg)>>8)&262128)))
	if kG&9223372036854775807 != int64(uint64(bg)>>12) {
		goto gt
	}
gu:
	b = 4
	goto a
k:
	ek = (bS - ct) & 4294967295
	el = ek + 3
	if guarded && uint64(x+ab<<2) >= m.MaxMem || !guarded && uint64(x+ab<<2)|(m.MemSize.Load()-uint64(x+ab<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	hy = *(*int32)(unsafe.Add(a, uint64(x+ab<<2)+236))
	if c1&1024 != 0 {
		goto gv
	}
	if uint64(base.I64_extend_i32_u(hy)) < uint64(el) {
		goto gl
	}
gw:
	ac = bS & 4294967295
	goto M
at:
	if c0 != 0 {
		goto av
	}
	if 18446462598732840959 < uint64(l1-140737488355308) {
		goto av
	}
	hs = 3
	if ao == hs {
		goto gx
	}
	ht = 2
gy:
	b = ht
	goto a
gh:
	ho = 3
	if ao == ho {
		goto gz
	}
	hp = 2
gA:
	b = hp
	goto a
gz:
	hp = ho
	goto gA
gB:
	if 4 < uint32(ao) {
		ct = 0
		goto k
	}
	if guarded && uint64(x+ab<<2) >= m.MaxMem || !guarded && uint64(x+ab<<2)|(m.MemSize.Load()-uint64(x+ab<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	kE = int64(*(*uint32)(unsafe.Add(a, uint64(x+ab<<2)+220)))
	ct = kE
	goto k
gC:
	kD = *(*int64)(unsafe.Add(a, uint64(x)+160))
	ct = kD
	goto k
gD:
	kC = *(*int64)(unsafe.Add(a, uint64(x)+152))
	ct = kC
	goto k
gi:
	switch ao - 5 {
	case 0:
		goto gD
	case 1:
		goto gC
	default:
		goto gB
	}
gj:
	hr = hq
	goto gk
av:
	if c0 != 0 {
		goto gE
	}
	if 18446744073709551613 <= uint64(bS) {
		goto gF
	}
	if 18446462598732840959 < uint64(l1-140737488355305) {
		ac = bS
		goto M
	}
	hw = 3
	if ao == hw {
		goto gG
	}
	hx = 2
gH:
	b = hx
	goto a
gx:
	ht = hs
	goto gy
gE:
	ac = bS & 4294967295
	goto M
gF:
	hu = 3
	if ao == hu {
		goto gI
	}
	hv = 2
gJ:
	b = hv
	goto a
gI:
	hv = hu
	goto gJ
gG:
	hx = hw
	goto gH
gv:
	if uint64(base.I64_extend_i32_u(hy)) < uint64(ek) {
		goto gK
	}
gL:
	hz = 3
	if ao == hz {
		goto gM
	}
	hA = 2
gN:
	b = hA
	goto a
gK:
	if c1&4194304 != 0 {
		goto gO
	}
	em = 65535
gP:
	if uint64(el) <= uint64(em) {
		goto gw
	}
	goto gL
gO:
	em = 4294967295
	goto gP
gM:
	hA = hz
	goto gN
au:
	bh = ax + bT<<4
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kH = *(*int64)(unsafe.Add(a, uint64(bh)+uint64(_consts[79])))
	if kH == int64(uint64(ac+3)>>12) {
		goto gQ
	}
	m.StepsLeft = c - 1
	hE = Fn16487(m, ax, ac, hn)
	a = m.M
	c = m.StepsLeft
	if hE&65535 != 0 {
		b = hE
		goto a
	}
	goto f
gp:
	m.StepsLeft = c - 1
	Fn16485(m, d, ax, ac, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if hB != 0 {
		b = hB
		goto a
	}
	lL = *(*int32)(unsafe.Add(a, uint64(x)+180))
	hC = lL
	goto gq
gr:
	bg = eo & 4294967295
	goto gs
gt:
	m.StepsLeft = c - 1
	Fn16485(m, d, ax, bg, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if hD != 0 {
		b = hD
		goto a
	}
	goto gu
gQ:
	if !guarded && uint64(bh+263944)|(m.MemSize.Load()-uint64(bh+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cu = *(*int64)(unsafe.Add(a, uint64(bh+263944)+8))
	if guarded && uint64(cu+ac) >= m.MaxMem || !guarded && uint64(cu+ac)|(m.MemSize.Load()-uint64(cu+ac+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cu+ac))) = hn
	goto f
gm:
	hG = hF
	goto gn
fM:
	hI = hH
	goto fN
fc:
	hK = hJ
	goto fd
el:
	hM = hL
	goto em
ei:
	if uint64(base.I64_extend_i32_u(hN)) < uint64(ep) {
		goto gR
	}
gS:
	hO = 3
	if ak == hO {
		goto gT
	}
	hP = 2
gU:
	b = hP
	goto a
gR:
	if cT&4194304 != 0 {
		goto gV
	}
	er = 65535
gW:
	if uint64(eq) <= uint64(er) {
		goto ej
	}
	goto gS
gV:
	er = 4294967295
	goto gW
gT:
	hP = hO
	goto gU
ai:
	bj = at + bU<<4
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kK = *(*int64)(unsafe.Add(a, uint64(bj)+uint64(_consts[79])))
	if kK == int64(uint64(ad+7)>>12) {
		goto gX
	}
	m.StepsLeft = c - 1
	hT = Fn16486(m, at, ad, dh)
	a = m.M
	c = m.StepsLeft
	if hT&65535 != 0 {
		b = hT
		goto a
	}
gY:
	bV = l1 + 16
	ay = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(ay+9419456) >= m.MaxMem || !guarded && uint64(ay+9419456)|(m.MemSize.Load()-uint64(ay+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint64(ay+9419456))))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+320)) >= 1<<48 {
		panic(oob{})
	}
	eu = *(*int64)(unsafe.Add(a, uint64(e)+312))
	y = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+184)) >= 1<<48 {
		panic(oob{})
	}
	c2 = *(*int32)(unsafe.Add(a, uint64(y)+180))
	if c2 == 0 {
		goto aw
	}
	if ap == 0 {
		goto aw
	}
	ae = base.I64_extend_i32_u(ap-1) & 255
	if guarded && uint64(y+ae<<2) >= m.MaxMem || !guarded && uint64(y+ae<<2)|(m.MemSize.Load()-uint64(y+ae<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	c3 = *(*int32)(unsafe.Add(a, uint64(y+ae<<2)+260))
	if c3&32768 == 0 {
		goto gZ
	}
	if c3&2560 == 512 {
		goto g0
	}
	hW = 3
	if ap == hW {
		goto g1
	}
	hX = 2
g2:
	b = hX
	goto a
ec:
	m.StepsLeft = c - 1
	Fn16485(m, d, at, ad, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if hQ != 0 {
		b = hQ
		goto a
	}
	lN = *(*int32)(unsafe.Add(a, uint64(t)+180))
	hR = lN
	goto ed
ee:
	bi = et & 4294967295
	goto ef
eg:
	m.StepsLeft = c - 1
	Fn16485(m, d, at, bi, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	hS = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if hS != 0 {
		b = hS
		goto a
	}
	goto eh
gX:
	if !guarded && uint64(bj+263944)|(m.MemSize.Load()-uint64(bj+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cw = *(*int64)(unsafe.Add(a, uint64(bj+263944)+8))
	if guarded && uint64(cw+ad) >= m.MaxMem || !guarded && uint64(cw+ad)|(m.MemSize.Load()-uint64(cw+ad+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cw+ad))) = dh
	goto gY
N:
	ey = int64(uint64(af) >> 12)
	bW = ey & 16383
	lO = int32(*(*uint8)(unsafe.Add(a, uint64(y)+138)))
	if lO&4 == 0 {
		goto ax
	}
	if af&7 == 0 {
		goto ax
	}
	aM = ay + 263944
	if guarded && uint64(aM+bW<<4) >= m.MaxMem || !guarded && uint64(aM+bW<<4)|(m.MemSize.Load()-uint64(aM+bW<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	kO = *(*int64)(unsafe.Add(a, uint64(aM+bW<<4)))
	if ey != kO&9223372036854775807 {
		goto g3
	}
	h8 = c2
g4:
	ez = af + 7
	if h8 != 0 {
		goto g5
	}
	bk = ez
g6:
	if guarded && uint64(aM+int64(uint64(bk)>>8)&262128) >= m.MaxMem || !guarded && uint64(aM+int64(uint64(bk)>>8)&262128)|(m.MemSize.Load()-uint64(aM+int64(uint64(bk)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kP = *(*int64)(unsafe.Add(a, uint64(aM+int64(uint64(bk)>>8)&262128)))
	if kP&9223372036854775807 != int64(uint64(bk)>>12) {
		goto g7
	}
g8:
	b = 4
	goto a
l:
	ev = (bV - cx) & 4294967295
	ew = ev + 7
	if guarded && uint64(y+ae<<2) >= m.MaxMem || !guarded && uint64(y+ae<<2)|(m.MemSize.Load()-uint64(y+ae<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	h4 = *(*int32)(unsafe.Add(a, uint64(y+ae<<2)+236))
	if c3&1024 != 0 {
		goto g9
	}
	if uint64(base.I64_extend_i32_u(h4)) < uint64(ew) {
		goto d4
	}
ha:
	af = bV & 4294967295
	goto N
aw:
	if c2 != 0 {
		goto ay
	}
	if 18446462598732840959 < uint64(l1-140737488355312) {
		goto ay
	}
	hY = 3
	if ap == hY {
		goto hb
	}
	hZ = 2
hc:
	b = hZ
	goto a
gZ:
	hU = 3
	if ap == hU {
		goto hd
	}
	hV = 2
he:
	b = hV
	goto a
hd:
	hV = hU
	goto he
hf:
	if 4 < uint32(ap) {
		cx = 0
		goto l
	}
	if guarded && uint64(y+ae<<2) >= m.MaxMem || !guarded && uint64(y+ae<<2)|(m.MemSize.Load()-uint64(y+ae<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	kN = int64(*(*uint32)(unsafe.Add(a, uint64(y+ae<<2)+220)))
	cx = kN
	goto l
hg:
	kM = *(*int64)(unsafe.Add(a, uint64(y)+160))
	cx = kM
	goto l
hh:
	kL = *(*int64)(unsafe.Add(a, uint64(y)+152))
	cx = kL
	goto l
g0:
	switch ap - 5 {
	case 0:
		goto hh
	case 1:
		goto hg
	default:
		goto hf
	}
g1:
	hX = hW
	goto g2
ay:
	if c2 != 0 {
		goto hi
	}
	if 18446744073709551609 <= uint64(bV) {
		goto hj
	}
	if 18446462598732840959 < uint64(l1-140737488355305) {
		af = bV
		goto N
	}
	h2 = 3
	if ap == h2 {
		goto hk
	}
	h3 = 2
hl:
	b = h3
	goto a
hb:
	hZ = hY
	goto hc
hi:
	af = bV & 4294967295
	goto N
hj:
	h0 = 3
	if ap == h0 {
		goto hm
	}
	h1 = 2
hn:
	b = h1
	goto a
hm:
	h1 = h0
	goto hn
hk:
	h3 = h2
	goto hl
g9:
	if uint64(base.I64_extend_i32_u(h4)) < uint64(ev) {
		goto ho
	}
hp:
	h5 = 3
	if ap == h5 {
		goto hq
	}
	h6 = 2
hr:
	b = h6
	goto a
ho:
	if c3&4194304 != 0 {
		goto hs
	}
	ex = 65535
ht:
	if uint64(ew) <= uint64(ex) {
		goto ha
	}
	goto hp
hs:
	ex = 4294967295
	goto ht
hq:
	h6 = h5
	goto hr
ax:
	bl = ay + bW<<4
	if guarded && uint64(bl) >= m.MaxMem || !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kQ = *(*int64)(unsafe.Add(a, uint64(bl)+uint64(_consts[79])))
	if kQ == int64(uint64(af+7)>>12) {
		goto hu
	}
	m.StepsLeft = c - 1
	ia = Fn16486(m, ay, af, eu)
	a = m.M
	c = m.StepsLeft
	if ia&65535 != 0 {
		b = ia
		goto a
	}
	goto f
g3:
	m.StepsLeft = c - 1
	Fn16485(m, d, ay, af, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	h7 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if h7 != 0 {
		b = h7
		goto a
	}
	lP = *(*int32)(unsafe.Add(a, uint64(y)+180))
	h8 = lP
	goto g4
g5:
	bk = ez & 4294967295
	goto g6
g7:
	m.StepsLeft = c - 1
	Fn16485(m, d, ay, bk, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if h9 != 0 {
		b = h9
		goto a
	}
	goto g8
hu:
	if !guarded && uint64(bl+263944)|(m.MemSize.Load()-uint64(bl+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cy = *(*int64)(unsafe.Add(a, uint64(bl+263944)+8))
	if guarded && uint64(cy+af) >= m.MaxMem || !guarded && uint64(cy+af)|(m.MemSize.Load()-uint64(cy+af+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cy+af))) = eu
	goto f
hv:
	iO = 3
	if aq == iO {
		goto hw
	}
	iP = 2
hx:
	b = iP
	goto a
hy:
	iM = 3
	if ar == iM {
		goto hz
	}
	iN = 2
hA:
	b = iN
	goto a
az:
	lR = int32(*(*uint8)(unsafe.Add(a, uint64(aB)+138)))
	if lR&4 == 0 {
		goto aA
	}
	if E&7 == 0 {
		goto aA
	}
	aN = aA + 263944
	if guarded && uint64(aN+int64(uint64(E)>>8)&262128) >= m.MaxMem || !guarded && uint64(aN+int64(uint64(E)>>8)&262128)|(m.MemSize.Load()-uint64(aN+int64(uint64(E)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kU = *(*int64)(unsafe.Add(a, uint64(aN+int64(uint64(E)>>8)&262128)))
	if kU&9223372036854775807 != int64(uint64(E)>>12) {
		goto hB
	}
	iq = c4
hC:
	eF = E + 7
	if iq != 0 {
		goto hD
	}
	bn = eF
hE:
	if guarded && uint64(aN+int64(uint64(bn)>>8)&262128) >= m.MaxMem || !guarded && uint64(aN+int64(uint64(bn)>>8)&262128)|(m.MemSize.Load()-uint64(aN+int64(uint64(bn)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int64)(unsafe.Add(a, uint64(aN+int64(uint64(bn)>>8)&262128)))
	if kV&9223372036854775807 != int64(uint64(bn)>>12) {
		goto hF
	}
hG:
	b = 4
	goto a
O:
	E = dk & 4294967295
	goto az
m:
	eC = (az - cz + 32) & 4294967295
	eD = eC + 7
	im = *(*int32)(unsafe.Add(a, uint64(bC)+236))
	if c5&1024 != 0 {
		goto hH
	}
	if uint64(base.I64_extend_i32_u(im)) < uint64(eD) {
		goto hv
	}
	goto O
ah:
	if c4 != 0 {
		goto aB
	}
	if 18446462598732840959 < uint64(az-140737488355296) {
		goto aB
	}
	ig = 3
	if aq == ig {
		goto hI
	}
	ih = 2
hJ:
	b = ih
	goto a
d8:
	ib = 3
	if aq == ib {
		goto hK
	}
	ic = 2
hL:
	b = ic
	goto a
hK:
	ic = ib
	goto hL
hM:
	if 4 < uint32(aq) {
		cz = 0
		goto m
	}
	kT = int64(*(*uint32)(unsafe.Add(a, uint64(bC)+220)))
	cz = kT
	goto m
hN:
	kS = *(*int64)(unsafe.Add(a, uint64(aB)+160))
	cz = kS
	goto m
hO:
	kR = *(*int64)(unsafe.Add(a, uint64(aB)+152))
	cz = kR
	goto m
d9:
	switch aq - 5 {
	case 0:
		goto hO
	case 1:
		goto hN
	default:
		goto hM
	}
ea:
	ie = id
	goto eb
aB:
	if c4 != 0 {
		goto O
	}
	if 18446744073709551609 <= uint64(dk) {
		goto hP
	}
	if 18446462598732840959 < uint64(az-140737488355289) {
		E = dk
		goto az
	}
	ik = 3
	if aq == ik {
		goto hQ
	}
	il = 2
hR:
	b = il
	goto a
hI:
	ih = ig
	goto hJ
hP:
	ii = 3
	if aq == ii {
		goto hS
	}
	ij = 2
hT:
	b = ij
	goto a
hS:
	ij = ii
	goto hT
hQ:
	il = ik
	goto hR
hH:
	if uint64(base.I64_extend_i32_u(im)) < uint64(eC) {
		goto hU
	}
hV:
	in = 3
	if aq == in {
		goto hW
	}
	io = 2
hX:
	b = io
	goto a
hU:
	if c5&4194304 != 0 {
		goto hY
	}
	eE = 65535
hZ:
	if uint64(eD) <= uint64(eE) {
		goto O
	}
	goto hV
hY:
	eE = 4294967295
	goto hZ
hW:
	io = in
	goto hX
aA:
	bo = aA + int64(uint64(E)>>8)&262128
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	kW = *(*int64)(unsafe.Add(a, uint64(bo)+uint64(_consts[79])))
	if kW == int64(uint64(E+7)>>12) {
		goto h0
	}
	m.StepsLeft = c - 1
	is = Fn16486(m, aA, E, eB)
	a = m.M
	c = m.StepsLeft
	if is&65535 != 0 {
		b = is
		goto a
	}
h1:
	eG = az + 40
	O = *(*int64)(unsafe.Add(a, uint64(l0)+16))
	if guarded && uint64(O+9419456) >= m.MaxMem || !guarded && uint64(O+9419456)|(m.MemSize.Load()-uint64(O+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint64(O+9419456))))
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+10)) >= 1<<48 {
		panic(oob{})
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint64(bm)+8)))
	aC = *(*int64)(unsafe.Add(a, uint64(l0)))
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+184)) >= 1<<48 {
		panic(oob{})
	}
	c7 = *(*int32)(unsafe.Add(a, uint64(aC)+180))
	if c7 == 0 {
		goto aC
	}
	if ar == 0 {
		goto aC
	}
	bD = aC + base.I64_extend_i32_u(ar-1)&255<<2
	if guarded && uint64(bD) >= m.MaxMem || !guarded && uint64(bD)|(m.MemSize.Load()-uint64(bD+264)) >= 1<<48 {
		panic(oob{})
	}
	c8 = *(*int32)(unsafe.Add(a, uint64(bD)+260))
	if c8&32768 == 0 {
		goto h2
	}
	if c8&2560 == 512 {
		goto h3
	}
	iv = 3
	if ar == iv {
		goto h4
	}
	iw = 2
h5:
	b = iw
	goto a
hB:
	m.StepsLeft = c - 1
	Fn16485(m, d, aA, E, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if ip != 0 {
		b = ip
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint64(aB)+180))
	iq = lS
	goto hC
hD:
	bn = eF & 4294967295
	goto hE
hF:
	m.StepsLeft = c - 1
	Fn16485(m, d, aA, bn, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if ir != 0 {
		b = ir
		goto a
	}
	goto hG
h0:
	if !guarded && uint64(bo+263944)|(m.MemSize.Load()-uint64(bo+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cA = *(*int64)(unsafe.Add(a, uint64(bo+263944)+8))
	if guarded && uint64(cA+E) >= m.MaxMem || !guarded && uint64(cA+E)|(m.MemSize.Load()-uint64(cA+E+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cA+E))) = eB
	goto h1
aD:
	lT = int32(*(*uint8)(unsafe.Add(a, uint64(aC)+138)))
	if lT&4 == 0 {
		goto aE
	}
	if k&1 == 0 {
		goto aE
	}
	aO = O + 263944
	if guarded && uint64(aO+int64(uint64(k)>>8)&262128) >= m.MaxMem || !guarded && uint64(aO+int64(uint64(k)>>8)&262128)|(m.MemSize.Load()-uint64(aO+int64(uint64(k)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	k0 = *(*int64)(unsafe.Add(a, uint64(aO+int64(uint64(k)>>8)&262128)))
	if k0&9223372036854775807 != int64(uint64(k)>>12) {
		goto h6
	}
	iH = c7
h7:
	eI = k + 1
	if iH != 0 {
		goto h8
	}
	bp = eI
h9:
	if guarded && uint64(aO+int64(uint64(bp)>>8)&262128) >= m.MaxMem || !guarded && uint64(aO+int64(uint64(bp)>>8)&262128)|(m.MemSize.Load()-uint64(aO+int64(uint64(bp)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	k1 = *(*int64)(unsafe.Add(a, uint64(aO+int64(uint64(bp)>>8)&262128)))
	if k1&9223372036854775807 != int64(uint64(bp)>>12) {
		goto ia
	}
ib:
	b = 4
	goto a
P:
	k = eG & 4294967295
	goto aD
n:
	dl = (az - cB + 40) & 4294967295
	iD = *(*int32)(unsafe.Add(a, uint64(bD)+236))
	if c8&1024 != 0 {
		goto ic
	}
	if uint64(base.I64_extend_i32_u(iD)) <= uint64(dl) {
		goto hy
	}
	goto P
aC:
	if c7 != 0 {
		goto aF
	}
	if 18446462598732840959 < uint64(az-140737488355288) {
		goto aF
	}
	ix = 3
	if ar == ix {
		goto id
	}
	iy = 2
ie:
	b = iy
	goto a
h2:
	it = 3
	if ar == it {
		goto ig
	}
	iu = 2
ih:
	b = iu
	goto a
ig:
	iu = it
	goto ih
ii:
	if 4 < uint32(ar) {
		cB = 0
		goto n
	}
	kZ = int64(*(*uint32)(unsafe.Add(a, uint64(bD)+220)))
	cB = kZ
	goto n
ij:
	kY = *(*int64)(unsafe.Add(a, uint64(aC)+160))
	cB = kY
	goto n
ik:
	kX = *(*int64)(unsafe.Add(a, uint64(aC)+152))
	cB = kX
	goto n
h3:
	switch ar - 5 {
	case 0:
		goto ik
	case 1:
		goto ij
	default:
		goto ii
	}
h4:
	iw = iv
	goto h5
aF:
	if c7 != 0 {
		goto P
	}
	if az == -41 {
		goto il
	}
	if 18446462598732840959 < uint64(az-140737488355287) {
		k = eG
		goto aD
	}
	iB = 3
	if ar == iB {
		goto im
	}
	iC = 2
in:
	b = iC
	goto a
id:
	iy = ix
	goto ie
il:
	iz = 3
	if ar == iz {
		goto io
	}
	iA = 2
ip:
	b = iA
	goto a
io:
	iA = iz
	goto ip
im:
	iC = iB
	goto in
ic:
	if uint64(base.I64_extend_i32_u(iD)) < uint64(dl) {
		goto iq
	}
ir:
	iE = 3
	if ar == iE {
		goto is
	}
	iF = 2
it:
	b = iF
	goto a
iq:
	if c8&4194304 != 0 {
		goto iu
	}
	eH = 65535
iv:
	if uint64(dl) < uint64(eH) {
		goto P
	}
	goto ir
iu:
	eH = 4294967295
	goto iv
is:
	iF = iE
	goto it
aE:
	bq = O + int64(uint64(k)>>8)&262128
	if guarded && uint64(bq) >= m.MaxMem || !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+int64(_consts[78]))) >= 1<<48 {
		panic(oob{})
	}
	k2 = *(*int64)(unsafe.Add(a, uint64(bq)+uint64(_consts[79])))
	if k2 == int64(uint64(k+1)>>12) {
		goto iw
	}
	k3 = m.G0
	D = k3 - 16
	m.G0 = D
	eJ = O + 263944
	j = eJ + int64(uint64(k)>>8)&262128
	bE = int64(uint64(k) >> 12)
	eK = 4095
	if k&eK != eK {
		goto ix
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	eN = *(*int64)(unsafe.Add(a, uint64(j)))
	if bE == eN {
		goto iy
	}
	if bE|int64(-9223372036854775807-1) == eN {
		goto iz
	}
	m.StepsLeft = c - 1
	Fn16485(m, D, O, k, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+10)) >= 1<<48 {
		panic(oob{})
	}
	iK = int32(*(*uint16)(unsafe.Add(a, uint64(D)+8)))
	if iK != 0 {
		b1 = iK
		goto Q
	}
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	la = *(*int64)(unsafe.Add(a, uint64(j)+8))
	eO = la + k
	lb = *(*int64)(unsafe.Add(a, uint64(j)))
	if 0 <= lb {
		bs = eO
		goto R
	}
	cE = eO
iA:
	m.StepsLeft = c - 1
	lW = Fn16494(m, O, cE, 1)
	a = m.M
	c = m.StepsLeft
	if lW&1 != 0 {
		bs = cE
		goto R
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bE
	bs = cE
R:
	bF = k + 1
	P = eJ + int64(uint64(bF)>>8)&262128
	if guarded && uint64(P) >= m.MaxMem || !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+8)) >= 1<<48 {
		panic(oob{})
	}
	eP = *(*int64)(unsafe.Add(a, uint64(P)))
	dm = int64(uint64(bF) >> 12)
	if eP == dm {
		goto iB
	}
	if dm|int64(-9223372036854775807-1) == eP {
		goto iC
	}
	m.StepsLeft = c - 1
	Fn16485(m, D, O, bF, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+10)) >= 1<<48 {
		panic(oob{})
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint64(D)+8)))
	if iL != 0 {
		b1 = iL
		goto Q
	}
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+16)) >= 1<<48 {
		panic(oob{})
	}
	le = *(*int64)(unsafe.Add(a, uint64(P)+8))
	eQ = le + bF
	lf = *(*int64)(unsafe.Add(a, uint64(P)))
	if 0 <= lf {
		bt = eQ
		goto S
	}
	cF = eQ
iD:
	m.StepsLeft = c - 1
	lX = Fn16494(m, O, cF, 1)
	a = m.M
	c = m.StepsLeft
	if lX&1 != 0 {
		bt = cF
		goto S
	}
	*(*int64)(unsafe.Add(a, uint64(P))) = dm
	bt = cF
S:
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bs))) = uint8(c6)
	lY = int32(uint32(c6) >> 8)
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bt))) = uint8(lY)
iE:
	b1 = 0
Q:
	m.G0 = D + 16
	if b1&65535 != 0 {
		b = b1
		goto a
	}
iF:
	eR = di + 16
	if eR != 128 {
		di = eR
		dj = dj + 1
		goto d7
	}
	b = 0
	goto a
h6:
	m.StepsLeft = c - 1
	Fn16485(m, d, O, k, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if iG != 0 {
		b = iG
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint64(aC)+180))
	iH = lU
	goto h7
h8:
	bp = eI & 4294967294
	goto h9
ia:
	m.StepsLeft = c - 1
	Fn16485(m, d, O, bp, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	iI = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if iI != 0 {
		b = iI
		goto a
	}
	goto ib
iw:
	if !guarded && uint64(bq+263944)|(m.MemSize.Load()-uint64(bq+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	cC = *(*int64)(unsafe.Add(a, uint64(bq+263944)+8))
	if guarded && uint64(cC+k) >= m.MaxMem || !guarded && uint64(cC+k)|(m.MemSize.Load()-uint64(cC+k+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(cC+k))) = uint16(c6)
	goto iF
ix:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	eL = *(*int64)(unsafe.Add(a, uint64(j)))
	if bE == eL {
		goto iG
	}
	if bE|int64(-9223372036854775807-1) == eL {
		goto iH
	}
	m.StepsLeft = c - 1
	Fn16485(m, D, O, k, 1)
	a = m.M
	c = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+10)) >= 1<<48 {
		panic(oob{})
	}
	iJ = int32(*(*uint16)(unsafe.Add(a, uint64(D)+8)))
	if iJ != 0 {
		b1 = iJ
		goto Q
	}
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	k6 = *(*int64)(unsafe.Add(a, uint64(j)+8))
	eM = k6 + k
	k7 = *(*int64)(unsafe.Add(a, uint64(j)))
	if 0 <= k7 {
		br = eM
		goto T
	}
	cD = eM
iI:
	m.StepsLeft = c - 1
	lV = Fn16494(m, O, cD, 2)
	a = m.M
	c = m.StepsLeft
	if lV&1 != 0 {
		br = cD
		goto T
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bE
	br = cD
T:
	if guarded && uint64(br) >= m.MaxMem || !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(br))) = uint16(c6)
	goto iE
iG:
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	k4 = *(*int64)(unsafe.Add(a, uint64(j)+8))
	br = k4 + k
	goto T
iH:
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	k5 = *(*int64)(unsafe.Add(a, uint64(j)+8))
	cD = k5 + k
	goto iI
iy:
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	k8 = *(*int64)(unsafe.Add(a, uint64(j)+8))
	bs = k8 + k
	goto R
iz:
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+16)) >= 1<<48 {
		panic(oob{})
	}
	k9 = *(*int64)(unsafe.Add(a, uint64(j)+8))
	cE = k9 + k
	goto iA
iB:
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+16)) >= 1<<48 {
		panic(oob{})
	}
	lc = *(*int64)(unsafe.Add(a, uint64(P)+8))
	bt = lc + bF
	goto S
iC:
	if !guarded && uint64(P)|(m.MemSize.Load()-uint64(P+16)) >= 1<<48 {
		panic(oob{})
	}
	ld = *(*int64)(unsafe.Add(a, uint64(P)+8))
	cF = ld + bF
	goto iD
hz:
	iN = iM
	goto hA
hw:
	iP = iO
	goto hx
d5:
	iR = iQ
	goto d6
d2:
	iT = iS
	goto d3
dg:
	iV = iU
	goto dh
ch:
	iX = iW
	goto ci
bw:
	iZ = iY
	goto bx
aL:
	i1 = i0
	goto aM
}
func Fn17739(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64, l9 int32, l10 int64, l11 int32, l12 int64) {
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
