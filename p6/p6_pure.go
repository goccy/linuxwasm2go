//go:build !(linux || darwin) || !arm64 && !amd64

package p6

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p5"
	"unsafe"
)

func Fn603(m *base.Module, l0 int64, l1 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var v, g, w, x, y, z, j, A, n, h, e, B, C, o, f, i int64
	var p, q, D, r, E, c, s, t, F, G, l, H, I, b, J, u int64
	var K, k, L, N, O, P int64
	var Q, R, S, T, U, V int32
	_, _, _ = G, N, P
	v = m.G0
	g = v - 16
	m.G0 = g
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	w = *(*int64)(unsafe.Add(a, uint64(l0)))
	if w&2 == 0 {
		goto b
	}
	if !guarded && uint64(l0+1008)|(m.MemSize.Load()-uint64(l0+1008+4)) >= 1<<48 {
		panic(oob{})
	}
	Q = *(*int32)(unsafe.Add(a, uint64(l0+1008)))
	if 0 <= Q {
		goto g
	}
h:
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	z = *(*int64)(unsafe.Add(a, uint64(l1)))
	j = m.G1
	if guarded && uint64(j+1624) >= m.MaxMem || !guarded && uint64(j+1624)|(m.MemSize.Load()-uint64(j+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	A = *(*int64)(unsafe.Add(a, uint64(j+1624)))
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = z & (A ^ -1)
	n = m.G0
	h = n - 16
	m.G0 = h
	if !guarded && uint64(l0+1608)|(m.MemSize.Load()-uint64(l0+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	e = *(*int64)(unsafe.Add(a, uint64(l0+1608)))
	if guarded && uint64(e+116) >= m.MaxMem || !guarded && uint64(e+116)|(m.MemSize.Load()-uint64(e+116+1)) >= 1<<48 {
		panic(oob{})
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint64(e+116))))
	if R&4 != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint64(g+8)))
	if guarded && uint64(e+80) >= m.MaxMem || !guarded && uint64(e+80)|(m.MemSize.Load()-uint64(e+80+8)) >= 1<<48 {
		panic(oob{})
	}
	C = *(*int64)(unsafe.Add(a, uint64(e+80)))
	o = B & C
	if o == 0 {
		goto a
	}
	if guarded {
		if uint64(n)+uint64(_consts[0]) >= m.MaxMem {
			panic(oob{})
		}
	}
	f = l0
	i = o
	p = e
i:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if guarded && uint64(f+1272) >= m.MaxMem || !guarded && uint64(f+1272)|(m.MemSize.Load()-uint64(f+1272+8)) >= 1<<48 {
		panic(oob{})
	}
	q = *(*int64)(unsafe.Add(a, uint64(f+1272)))
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = q
	if p+16 != q {
		goto j
	}
k:
	if guarded && uint64(f+1160) >= m.MaxMem || !guarded && uint64(f+1160)|(m.MemSize.Load()-uint64(f+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	E = *(*int64)(unsafe.Add(a, uint64(f+1160)))
	c = E
l:
	if l0 == c {
		goto a
	}
	if guarded && uint64(c+44) >= m.MaxMem || !guarded && uint64(c+44)|(m.MemSize.Load()-uint64(c+44+1)) >= 1<<48 {
		panic(oob{})
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint64(c+44))))
	if S&4 != 0 {
		l = i
		goto d
	}
	if !guarded && uint64(c+1624)|(m.MemSize.Load()-uint64(c+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	s = *(*int64)(unsafe.Add(a, uint64(c+1624)))
	if i&(s^-1) == 0 {
		l = i
		goto d
	}
	t = s & i
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	F = *(*int64)(unsafe.Add(a, uint64(c)))
	if F&2 != 0 {
		goto e
	}
	G = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(c))), base.Ui64(int64(2))))
	m.StepsLeft = d - 1
	T = Fn1094(m, c, 1)
	a = m.M
	d = m.StepsLeft
	if T != 0 {
		goto e
	}
	m.StepsLeft = d - 1
	Fn1087(m, c)
	a = m.M
	d = m.StepsLeft
e:
	if t == 0 {
		goto a
	}
	l = t
d:
	if !guarded && uint64(c+1608)|(m.MemSize.Load()-uint64(c+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int64)(unsafe.Add(a, uint64(c+1608)))
	f = c
	i = l
	p = H
	goto i
b:
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+8)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int64)(unsafe.Add(a, uint64(l1)))
	if !guarded && uint64(l0+1624)|(m.MemSize.Load()-uint64(l0+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+1624))) = I
	b = m.G1
	if guarded && uint64(b+1018) >= m.MaxMem || !guarded && uint64(b+1018)|(m.MemSize.Load()-uint64(b+1018+1)) >= 1<<48 {
		panic(oob{})
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint64(b+1018))))
	if U&154 != 0 {
		goto c
	}
	if !guarded && uint64(b+1624)|(m.MemSize.Load()-uint64(b+1624+8)) >= 1<<48 {
		panic(oob{})
	}
	J = *(*int64)(unsafe.Add(a, uint64(b+1624)))
	u = J ^ -1
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	K = *(*int64)(unsafe.Add(a, uint64(b+1664)))
	if u&K != 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint64(b+1608)))
	if guarded && uint64(k+80) >= m.MaxMem || !guarded && uint64(k+80)|(m.MemSize.Load()-uint64(k+80+8)) >= 1<<48 {
		panic(oob{})
	}
	L = *(*int64)(unsafe.Add(a, uint64(k+80)))
	if L&u != 0 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint64(b+1032))))
	if V&64 == 0 {
		goto m
	}
c:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	N = int64(base.AtomicRmwOrU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(2))))
f:
	m.G0 = g + 16
	m.StepsLeft = d
	return
g:
	if !guarded && uint64(l0+1272)|(m.MemSize.Load()-uint64(l0+1272+8)) >= 1<<48 {
		panic(oob{})
	}
	x = *(*int64)(unsafe.Add(a, uint64(l0+1272)))
	if !guarded && uint64(l0+1608)|(m.MemSize.Load()-uint64(l0+1608+8)) >= 1<<48 {
		panic(oob{})
	}
	y = *(*int64)(unsafe.Add(a, uint64(l0+1608)))
	if x == y+16 {
		goto b
	}
	goto h
a:
	m.G0 = h + 16
	goto b
j:
	D = *(*int64)(unsafe.Add(a, uint64(h)+8))
	r = D - 1272
	if r != 0 {
		c = r
		goto l
	}
	goto k
m:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+8)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, uint64(b)))
	if O&2 == 0 {
		goto f
	}
	P = int64(base.AtomicRmwAndU64((*uint64)(unsafe.Add(a, uint64(b))), base.Ui64(int64(-3))))
	goto f
}
func Fn16635(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var es, n, c, oy, oz, oA, cD, k, j, et, oB, oC, oD, oE, oF, oG int64
	var gN, gO, gP, gQ, gR, cc, fI, a8, oH, oI, oJ, oK, gS, fJ, fK, eu int64
	var gT, fL, cE, gU, oL, gV, gW, gX, fM, oM, oN, oO, gY, gZ, g0, g1 int64
	var g2, cd, fN, a9, oP, oQ, oR, oS, g3, fO, fP, ev, g4, fQ, cF, g5 int64
	var oT, g6, g7, g8, fR, g9, ha, hb, hc, hd, ce, fS, ba, oU, oV, oW int64
	var oX, he, fT, fU, ew, hf, fV, cG, hg, oY, hh, hi, hj, fW, ex, oZ int64
	var o0, o1, hk, hl, hm, hn, ho, cf, fX, bb, o2, o3, o4, o5, hp, fY int64
	var fZ, ey, hq, f0, cH, hr, o6, hs, ht, hu, f1, ez, o7, o8, o9, hv int64
	var hw, hx, hy, hz, cg, f2, bc, pa, pb, pc, pd, hA, f3, f4, eA, hB int64
	var f5, cI, hC, pe, hD, hE, hF, f6, eB, eC, pf, hG, eD, f7, eE, f int64
	var cJ, ag, w, ah, pg, ph, pi, aV, x, ai, pj, pk, pl, aK, K, aj int64
	var pm, pn, po, eF, eG, eH, eI, pp, pq, pr, hH, hI, hJ, hK, ch, hL int64
	var f8, bd, ps, pt, pu, pv, hM, f9, ga, eJ, gb, cK, hN, hO, pw, hP int64
	var hQ, hR, gc, cL, e, i, d, cM, l, px, py, Y, pz, ak, pA, pB int64
	var pC, eK, hS, hT, hU, L, hV, cN, be, pD, hW, bH, pE, bI, pF, pG int64
	var pH, y, hX, aL, hY, hZ, gd, pI, pJ, cO, pK, pL, pM, aW, ci, bJ int64
	var pN, pO, pP, h0, bf, bg, cP, pQ, cQ, pR, cR, pS, cS, pT, cT, pU int64
	var cU, pV, cV, pW, cW, pX, cX, cY, al, eL, z, am, pY, pZ, p0, eM int64
	var h1, h2, h3, N, h4, cZ, bh, p1, h5, bK, p2, bL, p3, p4, o, p5 int64
	var A, h6, aM, h7, h8, ge, p6, p7, c0, p8, p9, qa, aX, cj, bM, qb int64
	var qc, qd, h9, bi, bj, c1, qe, c2, qf, c3, qg, c4, qh, c5, qi, c6 int64
	var qj, c7, qk, c8, ql, c9, ck, eN, ia, qm, da, gf, eO, gg, an, aY int64
	var cl, qn, qo, qp, eP, ib, ic, id, p, bk, qq, ie, bN, qr, bO, qs int64
	var qt, q, qu, B, ig, aN, ih, ii, gh, qv, qw, db, qx, qy, qz, aZ int64
	var cm, bP, qA, qB, qC, ij, bl, bm, dc, qD, dd, qE, de, qF, df, qG int64
	var dg, qH, dh, qI, di, qJ, dj, qK, dk, qL, ik, dl, qM, dm, ao, C int64
	var ap, qN, qO, qP, eQ, il, im, in, O, io, dn, bn, qQ, ip, bQ, qR int64
	var bR, qS, qT, iq, r, qU, D, ir, aO, is, it, gi, qV, qW, do, qX int64
	var qY, qZ, a0, cn, bS, q0, q1, q2, iu, bo, bp, dp, q3, dq, q4, dr int64
	var q5, ds, q6, dt, q7, du, q8, dv, q9, dw, ra, dx, rb, dy, co, gj int64
	var iv, iw, eR, dz, E, aq, ar, rc, rd, re, eS, ix, iy, iz, P, iA int64
	var dA, bq, rf, iB, bT, rg, bU, rh, ri, s, rj, F, iC, aP, iD, iE int64
	var gk, rk, rl, dB, rm, rn, dC, cp, bV, ro, rp, rq, iF, eT, eU, dD int64
	var dE, dF, dG, dH, dI, eV, eW, iG, g, T, iH, iI, aQ, br, bs, ae int64
	var cq, rr, rs, rt, eX, iJ, iK, iL, X, iM, bW, ru, t, rv, G, iN int64
	var aR, iO, iP, gl, rw, rx, dJ, ry, rz, rA, a1, cr, bX, rB, rC, rD int64
	var iQ, bt, bu, dK, rE, dL, rF, dM, rG, dN, rH, dO, rI, dP, rJ, dQ int64
	var rK, dR, rL, rM, dS, rN, iR, Z, bY, rO, u, rP, H, iS, aS, iT int64
	var iU, gm, rQ, rR, dT, rS, rT, rU, a2, cs, bZ, rV, rW, rX, iV, bv int64
	var bw, dU, rY, dV, rZ, dW, r0, dX, r1, dY, r2, dZ, r3, d0, r4, d1 int64
	var r5, r6, d2, r7, iW, h, iX, U, iY, r8, r9, sa, iZ, i0, i1, i2 int64
	var ct, i3, gn, bx, sb, sc, sd, se, i4, gp, gq, eY, gr, d3, i5, i6 int64
	var sf, i7, i8, i9, gs, d4, sg, sh, si, ja, jb, jc, jd, cu, je, gt int64
	var by, sj, sk, sl, sm, jf, gu, gv, eZ, gw, d5, jg, jh, sn, ji, jj int64
	var jk, gx, d6, d7, aa, so, v, as, sp, sq, sr, e0, jl, jm, jn, Q int64
	var jo, d8, ss, bz, st, jp, b0, su, b1, sv, sw, V, sx, I, jq, aT int64
	var jr, js, gy, sy, sz, d9, sA, sB, ea, cv, b2, sC, sD, sE, jt, e1 int64
	var e2, eb, ec, ed, ee, ef, eg, ju, b3, R, at, sF, sG, sH, e3, jv int64
	var jw, jx, bA, sI, cw, sJ, e4, gz, au, sK, a3, sL, bB, b4, sM, sN int64
	var sO, eh, e5, jy, jz, jA, av, jB, ei, sP, bC, sQ, jC, b5, sR, b6 int64
	var sS, e6, e7, jD, jE, jF, S, jG, ej, sT, bD, sU, jH, b7, sV, b8 int64
	var sW, sX, W, sY, J, jI, aU, jJ, jK, gA, sZ, s0, ek, s1, s2, el int64
	var cx, b9, s3, s4, s5, jL, e8, e9, em, en, eo, ep, eq, er, s6, jM int64
	var jN, jO, jP, bE, jQ, bF, jR int64
	var gB, a4, cy, cz, cA, bG, gC, jS, jT, ca, cb, jU, s7, fa, jV, fb int32
	var s8, s9, jW, jX, ta, tb, fc, jY, jZ, tc, td, j0, j1, te, tf, tg int32
	var fd, j2, j3, th, ti, tj, fe, j4, j5, tk, tl, ff, tm, tn, to, tp int32
	var tq, gD, j6, tr, j7, gE, ts, j8, j9, ka, kb, a5, kc, kd, ke, tt int32
	var kf, gF, kg, tu, tv, ax, fg, fh, kh, ki, ay, kj, fi, fj, kk, kl int32
	var km, kn, a6, gG, fk, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky int32
	var kz, kA, kB, kC, kD, tw, tx, ty, kE, kF, kG, kH, gH, kI, fl, kJ int32
	var kK, tz, tA, gI, az, fm, fn, kL, kM, kN, kO, kP, kQ, kR, kS, kT int32
	var kU, kV, kW, kX, tB, kY, tC, kZ, k0, tD, k1, tE, k2, k3, k4, tF int32
	var k5, aA, fo, fp, k6, k7, k8, k9, la, lb, lc, ld, le, lf, lg, lh int32
	var li, tG, lj, tH, lk, ll, tI, lm, tJ, ln, lo, lp, tK, lq, tL, tM int32
	var tN, aB, fq, fr, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, lC int32
	var lD, tO, lE, tP, lF, lG, tQ, lH, tR, lI, lJ, lK, tS, lL, tT, tU int32
	var aC, fs, ft, lM, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW, lX, lY int32
	var tV, lZ, tW, l4, l5, tX, l6, tY, l7, l8, l9, tZ, ma, t0, t1, fu int32
	var mb, mc, fv, md, me, mf, t2, t3, fw, aD, mg, mh, mi, fx, mj, mk int32
	var ml, mm, mn, mo, mp, mq, mr, ms, mt, t4, mu, t5, mv, mw, mx, t6 int32
	var t7, my, mz, mA, t8, t9, ua, ub, uc, mB, mC, ud, ue, uf, mD, fy int32
	var aE, mE, mF, mG, fz, mH, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR int32
	var mS, ug, mT, mU, mV, uh, mW, ui, mX, mY, uj, mZ, m0, m1, uk, m2 int32
	var m3, m4, a7, ul, m5, m6, aF, fA, m7, m8, fB, m9, na, um, fC, nb int32
	var nc, un, uo, gJ, nd, fD, ne, nf, up, uq, gK, aG, af, fE, ng, nh int32
	var ni, nj, nk, nl, nm, nn, no, np, nq, nr, ns, nt, ur, fF, nu, nv int32
	var nw, us, ut, nx, ny, nz, uu, uv, uw, ux, uy, nA, fG, nB, nC, nD int32
	var uz, nE, nF, nG, ab, ac, gL, aH, gM, fH, nH, nI, nJ, nK, nL, nM int32
	var nN, nO, nP, nQ, nR, nS, nT, nU, nV, nW, nX, nY, nZ, n0, aw, n1 int32
	var n2, n3, n4, n5, uA, uB, n6, n7, n8, cB, n9, oa, ob, oc, uC, od int32
	var oe, of, og, oh, aI, oi, oj, ok, ol, uD, om, on, oo, uE, uF, op int32
	var oq, or, uG, uH, uI, uJ, uK, os, ot, uL, uM, uN, ou, ov, aJ, uO int32
	var cC, ow, ox, ad, uP, uQ, uR int32
	_ = s8
	es = 0
	n = m.G0
	c = (n - 1696) & -32
	m.G0 = c
	if guarded && uint64(l2+57) >= m.MaxMem || !guarded && uint64(l2+57)|(m.MemSize.Load()-uint64(l2+57+8)) >= 1<<48 {
		panic(oob{})
	}
	oy = *(*int64)(unsafe.Add(a, uint64(l2+57)))
	if guarded && uint64(c+24) >= m.MaxMem || !guarded && uint64(c+24)|(m.MemSize.Load()-uint64(c+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+24))) = oy
	if guarded && uint64(l2 - -64) >= m.MaxMem || !guarded && uint64(l2 - -64)|(m.MemSize.Load()-uint64(l2 - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	oz = *(*int64)(unsafe.Add(a, uint64(l2 - -64)))
	if !guarded && uint64(c+31)|(m.MemSize.Load()-uint64(c+31+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+31))) = oz
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+57)) >= 1<<48 {
		panic(oob{})
	}
	oA = *(*int64)(unsafe.Add(a, uint64(l2)+49))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = oA
	cD = l2 + 49
	gB = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+48)))
	a4 = int32(uint32(gB) >> 3)
	cy = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+47)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+38)))
	cA = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+36)))
	bG = int32(*(*uint16)(unsafe.Add(a, uint64(l2)+34)))
	gC = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+33)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+32)))
	jT = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+30)))
	ca = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+29)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+28)))
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+16)) >= 1<<48 {
		panic(oob{})
	}
	k = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	j = *(*int64)(unsafe.Add(a, uint64(l1)))
	if 192 <= uint32(gB) {
		goto a6
	}
	if jS&1 != 0 {
		goto Y
	}
	if gC&1 != 0 {
		goto Y
	}
	jV = 7
	if base.B2i32(a4&jV != jV)&jT == 0 {
		goto a7
	}
Y:
	if !guarded && uint64(l2+64)|(m.MemSize.Load()-uint64(l2+64+8)) >= 1<<48 {
		panic(oob{})
	}
	oE = *(*int64)(unsafe.Add(a, uint64(l2+64)))
	if !guarded && uint64(c+248)|(m.MemSize.Load()-uint64(c+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+248))) = oE
	oF = *(*int64)(unsafe.Add(a, uint64(l2+57)))
	*(*int64)(unsafe.Add(a, uint64(c+241))) = oF
	oG = *(*int64)(unsafe.Add(a, uint64(cD)))
	*(*int64)(unsafe.Add(a, uint64(c)+233)) = oG
	fb = int32(uint32(bG)>>8) & 255
	if fb != 0 {
		goto a8
	}
	fW = 0
Z:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = fW
	*(*int32)(unsafe.Add(a, uint64(k)+8)) = 3
	te = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(te)
	tf = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(tf)
	m.G0 = n
	m.StepsLeft = b
	return
aa:
	ox = 7
	ad = gB&ox | ow<<3
	if uint32(a4&ox) <= 1 {
		goto ab
	}
	if guarded && uint64(j+base.I64_extend_i32_u(ad)<<3) >= m.MaxMem || !guarded && uint64(j+base.I64_extend_i32_u(ad)<<3)|(m.MemSize.Load()-uint64(j+base.I64_extend_i32_u(ad)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	s6 = *(*int64)(unsafe.Add(a, uint64(j+base.I64_extend_i32_u(ad)<<3)))
	if cC&base.B2i32(uint64(s6-140737488355328) < 18446462598732840960) == 0 {
		goto ab
	}
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint64(k)+8)) = 8
	uP = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(uP)
	uQ = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(uQ)
	m.G0 = n
	m.StepsLeft = b
	return
a9:
	uO = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+44)))
	cC = cz
	ow = uO & 1
	goto aa
D:
	eB = c + 400
	ff = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+48)))
	tm = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+46)))
	tn = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+37)))
	to = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+27)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+24)) >= 1<<48 {
		panic(oob{})
	}
	eC = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	pf = *(*int64)(unsafe.Add(a, uint64(l1)))
	tp = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+50)))
	if tp&3 != 0 {
		goto ac
	}
	tq = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+49)))
	if tq != 141 {
		goto ac
	}
	a5 = 0
h:
	if guarded && uint64(eC) >= m.MaxMem || !guarded && uint64(eC)|(m.MemSize.Load()-uint64(eC+int64(_consts[1]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eC)+uint64(_consts[2]))) = uint8(a5)
	m.StepsLeft = b - 1
	hG = Fn16501(m, pf, l2, l3)
	a = m.M
	b = m.StepsLeft
	eD = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(eD) >= m.MaxMem || !guarded && uint64(eD)|(m.MemSize.Load()-uint64(eD+184)) >= 1<<48 {
		panic(oob{})
	}
	kc = *(*int32)(unsafe.Add(a, uint64(eD)+180))
	if kc != 0 {
		goto ba
	}
	f7 = hG
bb:
	kd = 0
	if kc != 0 {
		gF = kd
		goto ad
	}
	if 18446462598732840959 < uint64(f7-140737488355328) {
		gF = kd
		goto ad
	}
	ke = 3
	eE = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(eE+9419456) >= m.MaxMem || !guarded && uint64(eE+9419456)|(m.MemSize.Load()-uint64(eE+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint64(eE+9419456))))
	if tt == ke {
		goto bc
	}
	kf = 2
bd:
	gF = kf
ad:
	if !guarded && uint64(eB)|(m.MemSize.Load()-uint64(eB+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eB)+8)) = uint16(gF)
	*(*int64)(unsafe.Add(a, uint64(eB))) = f7
	kg = int32(*(*uint16)(unsafe.Add(a, uint64(c)+408)))
	if kg != 0 {
		goto be
	}
	f = *(*int64)(unsafe.Add(a, uint64(c)+400))
	if base.B2i32(uint32(a4&7) <= 1)&base.B2i32(f&15 != 0) != 0 {
		goto ae
	}
	if f&63 == 0 {
		goto bf
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(a4)&7) - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3, 4, 5:
		goto ae
	case 6:
		goto ai
	default:
	}
bg:
	if cy&1 != 0 {
		gL = 0
		goto aj
	}
	if cA&1 != 0 {
		goto bh
	}
	gL = cb & int32(uint32(ca&8)>>3)
aj:
	b3 = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(b3+9419456) >= m.MaxMem || !guarded && uint64(b3+9419456)|(m.MemSize.Load()-uint64(b3+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint64(b3+9419456))))
	R = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(R) >= m.MaxMem || !guarded && uint64(R)|(m.MemSize.Load()-uint64(R+184)) >= 1<<48 {
		panic(oob{})
	}
	gM = *(*int32)(unsafe.Add(a, uint64(R)+180))
	if gM == 0 {
		goto ak
	}
	if aH == 0 {
		goto ak
	}
	at = base.I64_extend_i32_u(aH-1) & 255
	if guarded && uint64(R+at<<2) >= m.MaxMem || !guarded && uint64(R+at<<2)|(m.MemSize.Load()-uint64(R+at<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	fH = *(*int32)(unsafe.Add(a, uint64(R+at<<2)+260))
	if fH&32768 == 0 {
		goto bi
	}
	if fH&2560 != 512 {
		goto bj
	}
	switch aH - 5 {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
	if 4 < uint32(aH) {
		e3 = es
		goto E
	}
	if guarded && uint64(R+at<<2) >= m.MaxMem || !guarded && uint64(R+at<<2)|(m.MemSize.Load()-uint64(R+at<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	sH = int64(*(*uint32)(unsafe.Add(a, uint64(R+at<<2)+220)))
	e3 = sH
E:
	jv = (f - e3) & 4294967295
	jw = jv + 511
	if guarded && uint64(R+at<<2) >= m.MaxMem || !guarded && uint64(R+at<<2)|(m.MemSize.Load()-uint64(R+at<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	nR = *(*int32)(unsafe.Add(a, uint64(R+at<<2)+236))
	if fH&1024 != 0 {
		goto bm
	}
	if uint64(base.I64_extend_i32_u(nR)) < uint64(jw) {
		goto bn
	}
F:
	bA = b3 + 263944
	if guarded && uint64(bA+int64(uint64(f)>>8)&262128) >= m.MaxMem || !guarded && uint64(bA+int64(uint64(f)>>8)&262128)|(m.MemSize.Load()-uint64(bA+int64(uint64(f)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	sI = *(*int64)(unsafe.Add(a, uint64(bA+int64(uint64(f)>>8)&262128)))
	if sI&9223372036854775807 != int64(uint64(f)>>12) {
		goto bo
	}
bp:
	cw = f + 511
	if guarded && uint64(bA+int64(uint64(cw)>>8)&262128) >= m.MaxMem || !guarded && uint64(bA+int64(uint64(cw)>>8)&262128)|(m.MemSize.Load()-uint64(bA+int64(uint64(cw)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	sJ = *(*int64)(unsafe.Add(a, uint64(bA+int64(uint64(cw)>>8)&262128)))
	if sJ&9223372036854775807 != int64(uint64(cw)>>12) {
		goto bq
	}
br:
	m.StepsLeft = b - 1
	nW = Fn16583(m, l1, f, gL)
	a = m.M
	b = m.StepsLeft
	if nW&65535 != 0 {
		aw = nW
		goto c
	}
	m.StepsLeft = b - 1
	nX = Fn16585(m, l1, f)
	a = m.M
	b = m.StepsLeft
	if nX&65535 != 0 {
		aw = nX
		goto c
	}
	m.StepsLeft = b - 1
	nY = Fn16584(m, l1, f)
	a = m.M
	b = m.StepsLeft
	if nY&65535 != 0 {
		aw = nY
		goto c
	}
i:
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	uN = *(*int32)(unsafe.Add(a, _consts[4]))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = uN
	m.G0 = n
	m.StepsLeft = b
	return
bs:
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ez = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(ez) >= m.MaxMem || !guarded && uint64(ez)|(m.MemSize.Load()-uint64(ez+int64(_consts[5]))) >= 1<<48 {
		panic(oob{})
	}
	tj = int32(*(*uint8)(unsafe.Add(a, uint64(ez)+uint64(_consts[6]))))
	if tj&32 != 0 {
		goto D
	}
	if !guarded && uint64(l2+64)|(m.MemSize.Load()-uint64(l2+64+8)) >= 1<<48 {
		panic(oob{})
	}
	o7 = *(*int64)(unsafe.Add(a, uint64(l2+64)))
	if !guarded && uint64(c+392)|(m.MemSize.Load()-uint64(c+392+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+392))) = o7
	o8 = *(*int64)(unsafe.Add(a, uint64(l2+57)))
	*(*int64)(unsafe.Add(a, uint64(c+385))) = o8
	o9 = *(*int64)(unsafe.Add(a, uint64(cD)))
	*(*int64)(unsafe.Add(a, uint64(c)+377)) = o9
	fe = int32(uint32(bG)>>8) & 255
	if fe == 0 {
		goto bt
	}
	j4 = 8
	if uint32(j4) <= uint32(fe) {
		goto bu
	}
	j5 = fe
bv:
	hv = base.I64_extend_i32_u(j5)
	hw = hv & 3
	if uint32(fe) < 4 {
		goto bw
	}
	hy = 0
	if guarded {
		if uint64(c)+382 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c)+379 >= m.MaxMem {
			panic(oob{})
		}
	}
	hz = hy
	cg = 24
	f2 = hy
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = c + 328 + f2
	if !guarded && uint64(bc+54)|(m.MemSize.Load()-uint64(bc+54+1)) >= 1<<48 {
		panic(oob{})
	}
	pa = int64(*(*uint8)(unsafe.Add(a, uint64(bc+54))))
	if !guarded && uint64(bc+51)|(m.MemSize.Load()-uint64(bc+51+1)) >= 1<<48 {
		panic(oob{})
	}
	pb = int64(*(*uint8)(unsafe.Add(a, uint64(bc+51))))
	pc = int64(*(*uint8)(unsafe.Add(a, uint64(bc+52))))
	pd = int64(*(*uint8)(unsafe.Add(a, uint64(bc+53))))
	hA = pa<<(uint(cg)%64) | (pb<<(uint(cg-24)%64) | hz | pc<<(uint(cg-16)%64) | pd<<(uint(cg-8)%64))
	f3 = f2 + 4
	if hv&12 != f3 {
		hz = hA
		cg = cg + 32
		f2 = f3
		goto bx
	}
	f4 = hA
	eA = f3
by:
	if hw == 0 {
		f6 = f4
		goto al
	}
	if guarded {
		if uint64(eA+c+379) >= m.MaxMem {
			panic(oob{})
		}
	}
	hB = f4
	f5 = eA << 3
	cI = eA + c + 379
	hC = hw
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cI)|(m.MemSize.Load()-uint64(cI+1)) >= 1<<48 {
		panic(oob{})
	}
	pe = int64(*(*uint8)(unsafe.Add(a, uint64(cI))))
	hD = pe<<(uint(f5)%64) | hB
	hE = 1
	hF = hC - hE
	if hF != 0 {
		hB = hD
		f5 = f5 + 8
		cI = cI + hE
		hC = hF
		goto bz
	}
	f6 = hD
al:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = f6
	*(*int32)(unsafe.Add(a, uint64(k)+8)) = 3
	tk = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(tk)
	tl = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(tl)
	m.G0 = n
	m.StepsLeft = b
	return
bA:
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ex = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(ex) >= m.MaxMem || !guarded && uint64(ex)|(m.MemSize.Load()-uint64(ex+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	tg = int32(*(*uint8)(unsafe.Add(a, uint64(ex)+uint64(_consts[7]))))
	if tg&4 != 0 {
		goto D
	}
	if !guarded && uint64(l2+64)|(m.MemSize.Load()-uint64(l2+64+8)) >= 1<<48 {
		panic(oob{})
	}
	oZ = *(*int64)(unsafe.Add(a, uint64(l2+64)))
	if !guarded && uint64(c+320)|(m.MemSize.Load()-uint64(c+320+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+320))) = oZ
	o0 = *(*int64)(unsafe.Add(a, uint64(l2+57)))
	*(*int64)(unsafe.Add(a, uint64(c+313))) = o0
	o1 = *(*int64)(unsafe.Add(a, uint64(cD)))
	*(*int64)(unsafe.Add(a, uint64(c)+305)) = o1
	fd = int32(uint32(bG)>>8) & 255
	if fd == 0 {
		goto bB
	}
	j2 = 8
	if uint32(j2) <= uint32(fd) {
		goto bC
	}
	j3 = fd
bD:
	hk = base.I64_extend_i32_u(j3)
	hl = hk & 3
	if uint32(fd) < 4 {
		goto bE
	}
	hn = 0
	if guarded {
		if uint64(c)+310 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c)+307 >= m.MaxMem {
			panic(oob{})
		}
	}
	ho = hn
	cf = 24
	fX = hn
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = c + 256 + fX
	if !guarded && uint64(bb+54)|(m.MemSize.Load()-uint64(bb+54+1)) >= 1<<48 {
		panic(oob{})
	}
	o2 = int64(*(*uint8)(unsafe.Add(a, uint64(bb+54))))
	if !guarded && uint64(bb+51)|(m.MemSize.Load()-uint64(bb+51+1)) >= 1<<48 {
		panic(oob{})
	}
	o3 = int64(*(*uint8)(unsafe.Add(a, uint64(bb+51))))
	o4 = int64(*(*uint8)(unsafe.Add(a, uint64(bb+52))))
	o5 = int64(*(*uint8)(unsafe.Add(a, uint64(bb+53))))
	hp = o2<<(uint(cf)%64) | (o3<<(uint(cf-24)%64) | ho | o4<<(uint(cf-16)%64) | o5<<(uint(cf-8)%64))
	fY = fX + 4
	if hk&12 != fY {
		ho = hp
		cf = cf + 32
		fX = fY
		goto bF
	}
	fZ = hp
	ey = fY
bG:
	if hl == 0 {
		f1 = fZ
		goto am
	}
	if guarded {
		if uint64(ey+c+307) >= m.MaxMem {
			panic(oob{})
		}
	}
	hq = fZ
	f0 = ey << 3
	cH = ey + c + 307
	hr = hl
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cH)|(m.MemSize.Load()-uint64(cH+1)) >= 1<<48 {
		panic(oob{})
	}
	o6 = int64(*(*uint8)(unsafe.Add(a, uint64(cH))))
	hs = o6<<(uint(f0)%64) | hq
	ht = 1
	hu = hr - ht
	if hu != 0 {
		hq = hs
		f0 = f0 + 8
		cH = cH + ht
		hr = hu
		goto bH
	}
	f1 = hs
am:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = f1
	*(*int32)(unsafe.Add(a, uint64(k)+8)) = 3
	th = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(th)
	ti = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(ti)
	m.G0 = n
	m.StepsLeft = b
	return
an:
	if ha == 0 {
		fW = fU
		goto Z
	}
	if guarded {
		if uint64(ew+c+235) >= m.MaxMem {
			panic(oob{})
		}
	}
	hf = fU
	fV = ew << 3
	cG = ew + c + 235
	hg = ha
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cG)|(m.MemSize.Load()-uint64(cG+1)) >= 1<<48 {
		panic(oob{})
	}
	oY = int64(*(*uint8)(unsafe.Add(a, uint64(cG))))
	hh = oY<<(uint(fV)%64) | hf
	hi = 1
	hj = hg - hi
	if hj != 0 {
		hf = hh
		fV = fV + 8
		cG = cG + hi
		hg = hj
		goto bI
	}
	fW = hh
	goto Z
bJ:
	hc = 0
	if guarded {
		if uint64(c)+238 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c)+235 >= m.MaxMem {
			panic(oob{})
		}
	}
	hd = hc
	ce = 24
	fS = hc
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ba = c + 184 + fS
	if !guarded && uint64(ba+54)|(m.MemSize.Load()-uint64(ba+54+1)) >= 1<<48 {
		panic(oob{})
	}
	oU = int64(*(*uint8)(unsafe.Add(a, uint64(ba+54))))
	if !guarded && uint64(ba+51)|(m.MemSize.Load()-uint64(ba+51+1)) >= 1<<48 {
		panic(oob{})
	}
	oV = int64(*(*uint8)(unsafe.Add(a, uint64(ba+51))))
	oW = int64(*(*uint8)(unsafe.Add(a, uint64(ba+52))))
	oX = int64(*(*uint8)(unsafe.Add(a, uint64(ba+53))))
	he = oU<<(uint(ce)%64) | (oV<<(uint(ce-24)%64) | hd | oW<<(uint(ce-16)%64) | oX<<(uint(ce-8)%64))
	fT = fS + 4
	if g9&12 != fT {
		hd = he
		ce = ce + 32
		fS = fT
		goto bK
	}
	fU = he
	ew = fT
	goto an
a7:
	switch a4&7 - 4 {
	case 0, 1:
		goto bA
	case 2:
		goto bs
	default:
		goto D
	}
a8:
	j0 = 8
	if uint32(j0) <= uint32(fb) {
		goto bL
	}
	j1 = fb
bM:
	g9 = base.I64_extend_i32_u(j1)
	ha = g9 & 3
	if 4 <= uint32(fb) {
		goto bJ
	}
	hb = 0
	fU = hb
	ew = hb
	goto an
G:
	if !guarded && uint64(l2+64)|(m.MemSize.Load()-uint64(l2+64+8)) >= 1<<48 {
		panic(oob{})
	}
	oM = *(*int64)(unsafe.Add(a, uint64(l2+64)))
	if !guarded && uint64(c+176)|(m.MemSize.Load()-uint64(c+176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+176))) = oM
	oN = *(*int64)(unsafe.Add(a, uint64(l2+57)))
	*(*int64)(unsafe.Add(a, uint64(c+169))) = oN
	oO = *(*int64)(unsafe.Add(a, uint64(cD)))
	*(*int64)(unsafe.Add(a, uint64(c)+161)) = oO
	fc = int32(uint32(bG)>>8) & 255
	if fc == 0 {
		goto bN
	}
	jY = 8
	if uint32(jY) <= uint32(fc) {
		goto bO
	}
	jZ = fc
bP:
	gY = base.I64_extend_i32_u(jZ)
	gZ = gY & 3
	if uint32(fc) < 4 {
		goto bQ
	}
	g1 = 0
	if guarded {
		if uint64(c)+166 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c)+163 >= m.MaxMem {
			panic(oob{})
		}
	}
	g2 = g1
	cd = 24
	fN = g1
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = c + 112 + fN
	if !guarded && uint64(a9+54)|(m.MemSize.Load()-uint64(a9+54+1)) >= 1<<48 {
		panic(oob{})
	}
	oP = int64(*(*uint8)(unsafe.Add(a, uint64(a9+54))))
	if !guarded && uint64(a9+51)|(m.MemSize.Load()-uint64(a9+51+1)) >= 1<<48 {
		panic(oob{})
	}
	oQ = int64(*(*uint8)(unsafe.Add(a, uint64(a9+51))))
	oR = int64(*(*uint8)(unsafe.Add(a, uint64(a9+52))))
	oS = int64(*(*uint8)(unsafe.Add(a, uint64(a9+53))))
	g3 = oP<<(uint(cd)%64) | (oQ<<(uint(cd-24)%64) | g2 | oR<<(uint(cd-16)%64) | oS<<(uint(cd-8)%64))
	fO = fN + 4
	if gY&12 != fO {
		g2 = g3
		cd = cd + 32
		fN = fO
		goto bR
	}
	fP = g3
	ev = fO
bS:
	if gZ == 0 {
		fR = fP
		goto ao
	}
	if guarded {
		if uint64(ev+c+163) >= m.MaxMem {
			panic(oob{})
		}
	}
	g4 = fP
	fQ = ev << 3
	cF = ev + c + 163
	g5 = gZ
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cF)|(m.MemSize.Load()-uint64(cF+1)) >= 1<<48 {
		panic(oob{})
	}
	oT = int64(*(*uint8)(unsafe.Add(a, uint64(cF))))
	g6 = oT<<(uint(fQ)%64) | g4
	g7 = 1
	g8 = g5 - g7
	if g8 != 0 {
		g4 = g6
		fQ = fQ + 8
		cF = cF + g7
		g5 = g8
		goto bT
	}
	fR = g6
ao:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = fR
	*(*int32)(unsafe.Add(a, uint64(k)+8)) = 3
	tc = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(tc)
	td = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(td)
	m.G0 = n
	m.StepsLeft = b
	return
bU:
	if cA&1 != 0 {
		goto a9
	}
	cC = cb & int32(uint32(ca&8)>>3)
	ow = ca & cb & 1
	goto aa
H:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+16)) = fM
	*(*int32)(unsafe.Add(a, uint64(k)+8)) = 3
	ta = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ta)
	tb = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(tb)
	m.G0 = n
	m.StepsLeft = b
	return
bV:
	jW = 8
	if uint32(jW) <= uint32(fa) {
		goto bW
	}
	jX = fa
bX:
	gN = base.I64_extend_i32_u(jX)
	gO = gN & 3
	if uint32(fa) < 4 {
		goto bY
	}
	gQ = 0
	if guarded {
		if uint64(c)+94 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c)+91 >= m.MaxMem {
			panic(oob{})
		}
	}
	gR = gQ
	cc = 24
	fI = gQ
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = c + 40 + fI
	if !guarded && uint64(a8+54)|(m.MemSize.Load()-uint64(a8+54+1)) >= 1<<48 {
		panic(oob{})
	}
	oH = int64(*(*uint8)(unsafe.Add(a, uint64(a8+54))))
	if !guarded && uint64(a8+51)|(m.MemSize.Load()-uint64(a8+51+1)) >= 1<<48 {
		panic(oob{})
	}
	oI = int64(*(*uint8)(unsafe.Add(a, uint64(a8+51))))
	oJ = int64(*(*uint8)(unsafe.Add(a, uint64(a8+52))))
	oK = int64(*(*uint8)(unsafe.Add(a, uint64(a8+53))))
	gS = oH<<(uint(cc)%64) | (oI<<(uint(cc-24)%64) | gR | oJ<<(uint(cc-16)%64) | oK<<(uint(cc-8)%64))
	fJ = fI + 4
	if gN&12 != fJ {
		gR = gS
		cc = cc + 32
		fI = fJ
		goto bZ
	}
	fK = gS
	eu = fJ
b0:
	if gO == 0 {
		fM = fK
		goto H
	}
	if guarded {
		if uint64(eu+c+91) >= m.MaxMem {
			panic(oob{})
		}
	}
	gT = fK
	fL = eu << 3
	cE = eu + c + 91
	gU = gO
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+1)) >= 1<<48 {
		panic(oob{})
	}
	oL = int64(*(*uint8)(unsafe.Add(a, uint64(cE))))
	gV = oL<<(uint(fL)%64) | gT
	gW = 1
	gX = gU - gW
	if gX != 0 {
		gT = gV
		fL = fL + 8
		cE = cE + gW
		gU = gX
		goto b1
	}
	fM = gV
	goto H
ap:
	if uint32(a4&7) < 5 {
		goto G
	}
	if jT&1 != 0 {
		goto G
	}
	if (gC|jS)&1 != 0 {
		goto G
	}
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+36)) >= 1<<48 {
		panic(oob{})
	}
	s8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint64(k)+32)), base.Ui32(int32(0))))
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	s9 = *(*int32)(unsafe.Add(a, _consts[4]))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = s9
	m.G0 = n
	m.StepsLeft = b
	return
a6:
	jU = 29
	if a4<<(uint(jU)%32)>>(uint(jU)%32) < 0 {
		goto ap
	}
	if gC&1 == 0 {
		goto ap
	}
	if cy&1 == 0 {
		goto b2
	}
b3:
	if !guarded && uint64(l2+64)|(m.MemSize.Load()-uint64(l2+64+8)) >= 1<<48 {
		panic(oob{})
	}
	oB = *(*int64)(unsafe.Add(a, uint64(l2+64)))
	if !guarded && uint64(c+104)|(m.MemSize.Load()-uint64(c+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+104))) = oB
	oC = *(*int64)(unsafe.Add(a, uint64(l2+57)))
	*(*int64)(unsafe.Add(a, uint64(c+97))) = oC
	oD = *(*int64)(unsafe.Add(a, uint64(cD)))
	*(*int64)(unsafe.Add(a, uint64(c)+89)) = oD
	fa = int32(uint32(bG)>>8) & 255
	if fa != 0 {
		goto bV
	}
	fM = 0
	goto H
b2:
	if !guarded && uint64(l1+16)|(m.MemSize.Load()-uint64(l1+16+8)) >= 1<<48 {
		panic(oob{})
	}
	et = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(et) >= m.MaxMem || !guarded && uint64(et)|(m.MemSize.Load()-uint64(et+int64(_consts[5]))) >= 1<<48 {
		panic(oob{})
	}
	s7 = int32(*(*uint8)(unsafe.Add(a, uint64(et)+uint64(_consts[6]))))
	if s7&128 != 0 {
		goto bU
	}
	goto b3
bW:
	jX = jW
	goto bX
bY:
	gP = 0
	fK = gP
	eu = gP
	goto b0
bN:
	fR = 0
	goto ao
bO:
	jZ = jY
	goto bP
bQ:
	g0 = 0
	fP = g0
	ev = g0
	goto bS
bL:
	j1 = j0
	goto bM
bB:
	f1 = 0
	goto am
bC:
	j3 = j2
	goto bD
bE:
	hm = 0
	fZ = hm
	ey = hm
	goto bG
bt:
	f6 = 0
	goto al
bu:
	j5 = j4
	goto bv
bw:
	hx = 0
	f4 = hx
	eA = hx
	goto by
ac:
	gD = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+24)))
	j6 = 4
	tr = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+47)))
	j7 = tr&base.B2i32(gD != 0) | base.B2i32(uint32(j6) < uint32(gD))
	if j7 != 0 {
		goto b4
	}
	gE = j6
b5:
	if j7 != 0 {
		a5 = gE
		goto h
	}
	ts = int32(*(*uint8)(unsafe.Add(a, uint64(l2)+26)))
	if ts&1 == 0 {
		a5 = gE
		goto h
	}
	if tm == 16 {
		goto b6
	}
	if to&1 != 0 {
		goto b7
	}
	j8 = ff
b8:
	j9 = j8 & 7
	switch j9 - 4 {
	case 0:
		a5 = 3
		goto h
	case 1:
		goto b9
	default:
	}
ca:
	if j9 == 5 {
		goto cb
	}
	kb = 4
cc:
	a5 = kb
	goto h
b4:
	gE = gD
	goto b5
b9:
	if 64 <= uint32(ff&255) {
		goto ca
	}
	a5 = 4
	goto h
cd:
	if 63 < uint32(ff&255) {
		goto ce
	}
	ka = 4
cf:
	a5 = ka
	goto h
cg:
	a5 = 4
	goto h
b6:
	switch ff&7 - 2 {
	case 0, 1:
		a5 = 3
		goto h
	default:
		goto cg
	case 4:
		goto cd
	}
b7:
	j8 = tn
	goto b8
ce:
	ka = 3
	goto cf
cb:
	kb = 3
	goto cc
ba:
	f7 = hG & 4294967295
	goto bb
bc:
	kf = ke
	goto bd
be:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(kg)
	m.G0 = n
	m.StepsLeft = b
	return
d:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(aJ)
	m.G0 = n
	m.StepsLeft = b
	return
ch:
	ou = 3
	if ax == ou {
		goto ci
	}
	ov = 2
cj:
	aJ = ov
	goto d
I:
	jG = int64(uint64(S) >> 12)
	ej = jG & 16383
	if S&3 == 0 {
		goto aq
	}
	sT = *(*int64)(unsafe.Add(a, uint64(w)+136))
	if sT&262144 == 0 {
		goto aq
	}
	bD = ag + 1800
	if guarded && uint64(bD+ej<<4) >= m.MaxMem || !guarded && uint64(bD+ej<<4)|(m.MemSize.Load()-uint64(bD+ej<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	sU = *(*int64)(unsafe.Add(a, uint64(bD+ej<<4)))
	if jG != sU {
		goto ck
	}
	om = fg
cl:
	jH = S + 3
	if om != 0 {
		goto cm
	}
	b7 = jH
cn:
	if guarded && uint64(bD+int64(uint64(b7)>>8)&262128) >= m.MaxMem || !guarded && uint64(bD+int64(uint64(b7)>>8)&262128)|(m.MemSize.Load()-uint64(bD+int64(uint64(b7)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	sV = *(*int64)(unsafe.Add(a, uint64(bD+int64(uint64(b7)>>8)&262128)))
	if sV != int64(uint64(b7)>>12) {
		goto co
	}
cp:
	aJ = 4
	goto d
l:
	jD = (f - e7) & 4294967295
	jE = jD + 3
	if guarded && uint64(w+ah<<2) >= m.MaxMem || !guarded && uint64(w+ah<<2)|(m.MemSize.Load()-uint64(w+ah<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	oi = *(*int32)(unsafe.Add(a, uint64(w+ah<<2)+236))
	if fh&3072 == 1024 {
		goto cq
	}
	if uint64(base.I64_extend_i32_u(oi)) < uint64(jE) {
		goto ch
	}
cr:
	S = f & 4294967295
	goto I
e:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(aI)
	m.G0 = n
	m.StepsLeft = b
	return
cs:
	og = 3
	if ay == og {
		goto ct
	}
	oh = 2
cu:
	aI = oh
	goto e
J:
	jB = int64(uint64(av) >> 12)
	ei = jB & 16383
	if av&3 == 0 {
		goto ar
	}
	sP = *(*int64)(unsafe.Add(a, uint64(x)+136))
	if sP&262144 == 0 {
		goto ar
	}
	bC = aV + 263944
	if guarded && uint64(bC+ei<<4) >= m.MaxMem || !guarded && uint64(bC+ei<<4)|(m.MemSize.Load()-uint64(bC+ei<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	sQ = *(*int64)(unsafe.Add(a, uint64(bC+ei<<4)))
	if jB != sQ&9223372036854775807 {
		goto cv
	}
	od = fi
cw:
	jC = av + 3
	if od != 0 {
		goto cx
	}
	b5 = jC
cy:
	if guarded && uint64(bC+int64(uint64(b5)>>8)&262128) >= m.MaxMem || !guarded && uint64(bC+int64(uint64(b5)>>8)&262128)|(m.MemSize.Load()-uint64(bC+int64(uint64(b5)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	sR = *(*int64)(unsafe.Add(a, uint64(bC+int64(uint64(b5)>>8)&262128)))
	if sR&9223372036854775807 != int64(uint64(b5)>>12) {
		goto cz
	}
cA:
	aI = 4
	goto e
m:
	jy = (f - e5) & 4294967295
	jz = jy + 3
	if guarded && uint64(x+ai<<2) >= m.MaxMem || !guarded && uint64(x+ai<<2)|(m.MemSize.Load()-uint64(x+ai<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	n9 = *(*int32)(unsafe.Add(a, uint64(x+ai<<2)+236))
	if fj&1024 != 0 {
		goto cB
	}
	if uint64(base.I64_extend_i32_u(n9)) < uint64(jz) {
		goto cs
	}
cC:
	av = f & 4294967295
	goto J
j:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(cB)
	m.G0 = n
	m.StepsLeft = b
	return
cD:
	n7 = 3
	if a6 == n7 {
		goto cE
	}
	n8 = 2
cF:
	cB = n8
	goto j
K:
	if guarded && uint64(aK+int64(uint64(au)>>8)&262128) >= m.MaxMem || !guarded && uint64(aK+int64(uint64(au)>>8)&262128)|(m.MemSize.Load()-uint64(aK+int64(uint64(au)>>8)&262128+1808)) >= 1<<48 {
		panic(oob{})
	}
	sK = *(*int64)(unsafe.Add(a, uint64(aK+int64(uint64(au)>>8)&262128)+1800))
	if sK == int64(uint64(au)>>12) {
		goto i
	}
	a3 = c + 660
	sL = m.G0
	bB = sL - 16
	m.G0 = bB
	b4 = aK + int64(uint64(au)>>8)&262128
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+1808)) >= 1<<48 {
		panic(oob{})
	}
	sM = *(*int64)(unsafe.Add(a, uint64(b4)+1800))
	if sM == int64(uint64(au)>>12) {
		goto cG
	}
	m.StepsLeft = b - 1
	Fn16485(m, bB, aK, au, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(bB) >= m.MaxMem || !guarded && uint64(bB)|(m.MemSize.Load()-uint64(bB+10)) >= 1<<48 {
		panic(oob{})
	}
	n5 = int32(*(*uint16)(unsafe.Add(a, uint64(bB)+8)))
	if n5 != 0 {
		goto cH
	}
	sO = *(*int64)(unsafe.Add(a, uint64(bB)))
	eh = sO + au&4095
cI:
	uA = 0
	if !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a3))) = uint16(uA)
	if guarded && uint64(eh) >= m.MaxMem || !guarded && uint64(eh)|(m.MemSize.Load()-uint64(eh+1)) >= 1<<48 {
		panic(oob{})
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint64(eh))))
	if !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a3)+2)) = uint8(uB)
cJ:
	m.G0 = bB + 16
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+662)) >= 1<<48 {
		panic(oob{})
	}
	n6 = int32(*(*uint16)(unsafe.Add(a, uint64(c)+660)))
	if n6 == 0 {
		goto i
	}
	cB = n6
	goto j
n:
	gz = (f - e4) & 4294967295
	if guarded && uint64(K+aj<<2) >= m.MaxMem || !guarded && uint64(K+aj<<2)|(m.MemSize.Load()-uint64(K+aj<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	n1 = *(*int32)(unsafe.Add(a, uint64(K+aj<<2)+236))
	if fk&3072 == 1024 {
		goto cK
	}
	if uint64(base.I64_extend_i32_u(n1)) < uint64(gz) {
		goto cD
	}
cL:
	au = f & 4294967295
	goto K
L:
	d7 = f + 24
	aa = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(aa+9419456) >= m.MaxMem || !guarded && uint64(aa+9419456)|(m.MemSize.Load()-uint64(aa+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint64(aa+9419456))))
	so = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	v = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+184)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int32)(unsafe.Add(a, uint64(v)+180))
	if af == 0 {
		goto as
	}
	if aG == 0 {
		goto as
	}
	as = base.I64_extend_i32_u(aG-1) & 255
	if guarded && uint64(v+as<<2) >= m.MaxMem || !guarded && uint64(v+as<<2)|(m.MemSize.Load()-uint64(v+as<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	fE = *(*int32)(unsafe.Add(a, uint64(v+as<<2)+260))
	if fE&32768 == 0 {
		goto cM
	}
	if fE&2560 != 2048 {
		goto cN
	}
	ni = 3
	if aG == ni {
		goto cO
	}
	nj = 2
cP:
	ab = nj
	ac = af
b:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ac)
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(ab)
	m.G0 = n
	m.StepsLeft = b
	return
cQ:
	sg = *(*int64)(unsafe.Add(a, uint64(c+31)))
	if !guarded && uint64(c+496)|(m.MemSize.Load()-uint64(c+496+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+496))) = sg
	sh = *(*int64)(unsafe.Add(a, uint64(c+24)))
	*(*int64)(unsafe.Add(a, uint64(c+489))) = sh
	si = *(*int64)(unsafe.Add(a, uint64(c)+16))
	*(*int64)(unsafe.Add(a, uint64(c)+481)) = si
	fD = int32(uint32(bG)>>8) & 255
	if fD == 0 {
		goto cR
	}
	ne = 8
	if uint32(ne) <= uint32(fD) {
		goto cS
	}
	nf = fD
cT:
	ja = base.I64_extend_i32_u(nf)
	jb = ja & 3
	if uint32(fD) < 4 {
		goto cU
	}
	jd = 0
	if guarded {
		if uint64(c)+486 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c)+483 >= m.MaxMem {
			panic(oob{})
		}
	}
	cu = 24
	je = jd
	gt = jd
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = c + 432 + gt
	if !guarded && uint64(by+54)|(m.MemSize.Load()-uint64(by+54+1)) >= 1<<48 {
		panic(oob{})
	}
	sj = int64(*(*uint8)(unsafe.Add(a, uint64(by+54))))
	if !guarded && uint64(by+51)|(m.MemSize.Load()-uint64(by+51+1)) >= 1<<48 {
		panic(oob{})
	}
	sk = int64(*(*uint8)(unsafe.Add(a, uint64(by+51))))
	sl = int64(*(*uint8)(unsafe.Add(a, uint64(by+52))))
	sm = int64(*(*uint8)(unsafe.Add(a, uint64(by+53))))
	jf = sj<<(uint(cu)%64) | (sk<<(uint(cu-24)%64) | je | sl<<(uint(cu-16)%64) | sm<<(uint(cu-8)%64))
	gu = gt + 4
	if ja&12 != gu {
		cu = cu + 32
		je = jf
		gt = gu
		goto cV
	}
	gv = jf
	eZ = gu
cW:
	if jb == 0 {
		gx = gv
		goto at
	}
	if guarded {
		if uint64(c+eZ+483) >= m.MaxMem {
			panic(oob{})
		}
	}
	gw = eZ << 3
	d5 = c + eZ + 483
	jg = gv
	jh = jb
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+1)) >= 1<<48 {
		panic(oob{})
	}
	sn = int64(*(*uint8)(unsafe.Add(a, uint64(d5))))
	ji = sn<<(uint(gw)%64) | jg
	jj = 1
	jk = jh - jj
	if jk != 0 {
		gw = gw + 8
		d5 = d5 + jj
		jg = ji
		jh = jk
		goto cX
	}
	gx = ji
at:
	up = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(up)
	uq = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(uq)
	d6 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(d6) >= m.MaxMem || !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d6)+16)) = gx
	*(*int32)(unsafe.Add(a, uint64(d6)+8)) = 3
	m.G0 = n
	m.StepsLeft = b
	return
M:
	m.StepsLeft = b - 1
	nd = Fn16636(m, l1, f, gJ)
	a = m.M
	b = m.StepsLeft
	if nd&65535 == 0 {
		goto i
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(nd)
	m.G0 = n
	m.StepsLeft = b
	return
cY:
	r8 = *(*int64)(unsafe.Add(a, uint64(c+31)))
	if !guarded && uint64(c+568)|(m.MemSize.Load()-uint64(c+568+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+568))) = r8
	r9 = *(*int64)(unsafe.Add(a, uint64(c+24)))
	*(*int64)(unsafe.Add(a, uint64(c+561))) = r9
	sa = *(*int64)(unsafe.Add(a, uint64(c)+16))
	*(*int64)(unsafe.Add(a, uint64(c)+553)) = sa
	fC = int32(uint32(bG)>>8) & 255
	if fC == 0 {
		goto cZ
	}
	nb = 8
	if uint32(nb) <= uint32(fC) {
		goto c0
	}
	nc = fC
c1:
	iZ = base.I64_extend_i32_u(nc)
	i0 = iZ & 3
	if uint32(fC) < 4 {
		goto c2
	}
	i2 = 0
	if guarded {
		if uint64(c)+558 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c)+555 >= m.MaxMem {
			panic(oob{})
		}
	}
	ct = 24
	i3 = i2
	gn = i2
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bx = c + 504 + gn
	if !guarded && uint64(bx+54)|(m.MemSize.Load()-uint64(bx+54+1)) >= 1<<48 {
		panic(oob{})
	}
	sb = int64(*(*uint8)(unsafe.Add(a, uint64(bx+54))))
	if !guarded && uint64(bx+51)|(m.MemSize.Load()-uint64(bx+51+1)) >= 1<<48 {
		panic(oob{})
	}
	sc = int64(*(*uint8)(unsafe.Add(a, uint64(bx+51))))
	sd = int64(*(*uint8)(unsafe.Add(a, uint64(bx+52))))
	se = int64(*(*uint8)(unsafe.Add(a, uint64(bx+53))))
	i4 = sb<<(uint(ct)%64) | (sc<<(uint(ct-24)%64) | i3 | sd<<(uint(ct-16)%64) | se<<(uint(ct-8)%64))
	gp = gn + 4
	if iZ&12 != gp {
		ct = ct + 32
		i3 = i4
		gn = gp
		goto c3
	}
	gq = i4
	eY = gp
c4:
	if i0 == 0 {
		gs = gq
		goto au
	}
	if guarded {
		if uint64(c+eY+555) >= m.MaxMem {
			panic(oob{})
		}
	}
	gr = eY << 3
	d3 = c + eY + 555
	i5 = gq
	i6 = i0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(d3)|(m.MemSize.Load()-uint64(d3+1)) >= 1<<48 {
		panic(oob{})
	}
	sf = int64(*(*uint8)(unsafe.Add(a, uint64(d3))))
	i7 = sf<<(uint(gr)%64) | i5
	i8 = 1
	i9 = i6 - i8
	if i9 != 0 {
		gr = gr + 8
		d3 = d3 + i8
		i5 = i7
		i6 = i9
		goto c5
	}
	gs = i7
au:
	un = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(un)
	uo = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(uo)
	d4 = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(d4) >= m.MaxMem || !guarded && uint64(d4)|(m.MemSize.Load()-uint64(d4+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d4)+16)) = gs
	*(*int32)(unsafe.Add(a, uint64(d4)+8)) = 3
	m.G0 = n
	m.StepsLeft = b
	return
N:
	e = c + 580
	i = m.G0
	d = (i - 1152) & -32
	m.G0 = d
	cM = f + 512
	l = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+296)) >= 1<<48 {
		panic(oob{})
	}
	px = *(*int64)(unsafe.Add(a, uint64(l)+288))
	py = *(*int64)(unsafe.Add(a, uint64(l)))
	Y = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(Y+9419456) >= m.MaxMem || !guarded && uint64(Y+9419456)|(m.MemSize.Load()-uint64(Y+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint64(Y+9419456))))
	pz = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	fm = *(*int32)(unsafe.Add(a, uint64(l)+180))
	if fm == 0 {
		goto av
	}
	if az == 0 {
		goto av
	}
	ak = base.I64_extend_i32_u(az-1) & 255
	if guarded && uint64(l+ak<<2) >= m.MaxMem || !guarded && uint64(l+ak<<2)|(m.MemSize.Load()-uint64(l+ak<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	fn = *(*int32)(unsafe.Add(a, uint64(l+ak<<2)+260))
	if fn&32768 == 0 {
		goto c6
	}
	if fn&2560 == 2048 {
		goto c7
	}
	switch az - 5 {
	case 0:
		goto c8
	case 1:
		goto c9
	default:
	}
	if 4 < uint32(az) {
		eK = es
		goto O
	}
	if guarded && uint64(l+ak<<2) >= m.MaxMem || !guarded && uint64(l+ak<<2)|(m.MemSize.Load()-uint64(l+ak<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	pC = int64(*(*uint32)(unsafe.Add(a, uint64(l+ak<<2)+220)))
	eK = pC
O:
	hS = (cM - eK) & 4294967295
	hT = hS + 7
	if guarded && uint64(l+ak<<2) >= m.MaxMem || !guarded && uint64(l+ak<<2)|(m.MemSize.Load()-uint64(l+ak<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	kV = *(*int32)(unsafe.Add(a, uint64(l+ak<<2)+236))
	if fn&3072 == 1024 {
		goto da
	}
	if uint64(base.I64_extend_i32_u(kV)) < uint64(hT) {
		goto db
	}
dc:
	L = cM & 4294967295
aw:
	hV = int64(uint64(L) >> 12)
	cN = hV & 16383
	tB = int32(*(*uint8)(unsafe.Add(a, uint64(l)+138)))
	if tB&4 == 0 {
		goto ax
	}
	if L&7 == 0 {
		goto ax
	}
	be = Y + 1800
	if guarded && uint64(be+cN<<4) >= m.MaxMem || !guarded && uint64(be+cN<<4)|(m.MemSize.Load()-uint64(be+cN<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	pD = *(*int64)(unsafe.Add(a, uint64(be+cN<<4)))
	if hV != pD {
		goto dd
	}
	kZ = fm
de:
	hW = L + 7
	if kZ != 0 {
		goto df
	}
	bH = hW
dg:
	if guarded && uint64(be+int64(uint64(bH)>>8)&262128) >= m.MaxMem || !guarded && uint64(be+int64(uint64(bH)>>8)&262128)|(m.MemSize.Load()-uint64(be+int64(uint64(bH)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	pE = *(*int64)(unsafe.Add(a, uint64(be+int64(uint64(bH)>>8)&262128)))
	if pE != int64(uint64(bH)>>12) {
		goto dh
	}
di:
	tD = 4
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(tD)
	m.G0 = i
a:
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+584)) >= 1<<48 {
		panic(oob{})
	}
	um = *(*int32)(unsafe.Add(a, uint64(c)+580))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = um
	m.G0 = n
	m.StepsLeft = b
	return
dj:
	pp = *(*int64)(unsafe.Add(a, uint64(c+31)))
	if !guarded && uint64(c+648)|(m.MemSize.Load()-uint64(c+648+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c+648))) = pp
	pq = *(*int64)(unsafe.Add(a, uint64(c+24)))
	*(*int64)(unsafe.Add(a, uint64(c+641))) = pq
	pr = *(*int64)(unsafe.Add(a, uint64(c)+16))
	*(*int64)(unsafe.Add(a, uint64(c)+633)) = pr
	fl = int32(uint32(bG)>>8) & 255
	if fl == 0 {
		goto dk
	}
	kJ = 8
	if uint32(kJ) <= uint32(fl) {
		goto dl
	}
	kK = fl
dm:
	hH = base.I64_extend_i32_u(kK)
	hI = hH & 3
	if uint32(fl) < 4 {
		goto dn
	}
	hK = 0
	if guarded {
		if uint64(c)+638 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(c)+635 >= m.MaxMem {
			panic(oob{})
		}
	}
	ch = 24
	hL = hK
	f8 = hK
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = c + 584 + f8
	if !guarded && uint64(bd+54)|(m.MemSize.Load()-uint64(bd+54+1)) >= 1<<48 {
		panic(oob{})
	}
	ps = int64(*(*uint8)(unsafe.Add(a, uint64(bd+54))))
	if !guarded && uint64(bd+51)|(m.MemSize.Load()-uint64(bd+51+1)) >= 1<<48 {
		panic(oob{})
	}
	pt = int64(*(*uint8)(unsafe.Add(a, uint64(bd+51))))
	pu = int64(*(*uint8)(unsafe.Add(a, uint64(bd+52))))
	pv = int64(*(*uint8)(unsafe.Add(a, uint64(bd+53))))
	hM = ps<<(uint(ch)%64) | (pt<<(uint(ch-24)%64) | hL | pu<<(uint(ch-16)%64) | pv<<(uint(ch-8)%64))
	f9 = f8 + 4
	if hH&12 != f9 {
		ch = ch + 32
		hL = hM
		f8 = f9
		goto do
	}
	ga = hM
	eJ = f9
dp:
	if hI == 0 {
		gc = ga
		goto ay
	}
	if guarded {
		if uint64(c+eJ+635) >= m.MaxMem {
			panic(oob{})
		}
	}
	gb = eJ << 3
	cK = c + eJ + 635
	hN = ga
	hO = hI
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+1)) >= 1<<48 {
		panic(oob{})
	}
	pw = int64(*(*uint8)(unsafe.Add(a, uint64(cK))))
	hP = pw<<(uint(gb)%64) | hN
	hQ = 1
	hR = hO - hQ
	if hR != 0 {
		gb = gb + 8
		cK = cK + hQ
		hN = hP
		hO = hR
		goto dq
	}
	gc = hP
ay:
	tz = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(tz)
	tA = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(tA)
	cL = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cL)+16)) = gc
	*(*int32)(unsafe.Add(a, uint64(cL)+8)) = 3
	m.G0 = n
	m.StepsLeft = b
	return
P:
	m.StepsLeft = b - 1
	kI = Fn16636(m, l1, f, gH)
	a = m.M
	b = m.StepsLeft
	if kI&65535 == 0 {
		goto i
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(kI)
	m.G0 = n
	m.StepsLeft = b
	return
dr:
	kG = 3
	if a6 == kG {
		goto ds
	}
	kH = 2
dt:
	cB = kH
	goto j
az:
	if gG != 0 {
		goto du
	}
	eI = f
dv:
	if gG != 0 {
		au = eI
		goto K
	}
	if 18446462598732840959 < uint64(eI-140737488355328) {
		au = eI
		goto K
	}
	kE = 3
	if a6 == kE {
		goto dw
	}
	kF = 2
dx:
	cB = kF
	goto j
dy:
	eH = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(eH) >= m.MaxMem || !guarded && uint64(eH)|(m.MemSize.Load()-uint64(eH+int64(_consts[5]))) >= 1<<48 {
		panic(oob{})
	}
	ty = int32(*(*uint8)(unsafe.Add(a, uint64(eH)+uint64(_consts[6]))))
	if ty&32 == 0 {
		goto dj
	}
	if cy&1 != 0 {
		gH = 0
		goto P
	}
	if cA&1 != 0 {
		goto dz
	}
	gH = cb & int32(uint32(ca&8)>>3)
	goto P
dA:
	eG = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	tx = int32(*(*uint8)(unsafe.Add(a, uint64(eG)+uint64(_consts[7]))))
	if tx&4 == 0 {
		goto cY
	}
	if cy&1 != 0 {
		gI = 0
		goto N
	}
	if cA&1 != 0 {
		goto dB
	}
	gI = cb & int32(uint32(ca&8)>>3)
	goto N
dC:
	eF = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(eF) >= m.MaxMem || !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	tw = int32(*(*uint8)(unsafe.Add(a, uint64(eF)+uint64(_consts[7]))))
	if tw&4 == 0 {
		goto cQ
	}
	if cy&1 != 0 {
		gJ = 0
		goto M
	}
	if cA&1 != 0 {
		goto dD
	}
	gJ = cb & int32(uint32(ca&8)>>3)
	goto M
aA:
	if fi != 0 {
		goto aB
	}
	if 18446462598732840959 < uint64(f-140737488355328) {
		goto aB
	}
	ky = 3
	if ay == ky {
		goto dE
	}
	kz = 2
dF:
	aI = kz
	goto e
dG:
	kw = 3
	if ax == kw {
		goto dH
	}
	kx = 2
dI:
	aJ = kx
	goto d
aC:
	if fg != 0 {
		goto aD
	}
	if 18446462598732840959 < uint64(f-140737488355328) {
		goto aD
	}
	kq = 3
	if ax == kq {
		goto dJ
	}
	kr = 2
dK:
	aJ = kr
	goto d
af:
	if cy&1 != 0 {
		gK = 0
		goto L
	}
	if cA&1 != 0 {
		goto dL
	}
	gK = cb & int32(uint32(ca&8)>>3)
	goto L
ai:
	aK = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(aK+9419456) >= m.MaxMem || !guarded && uint64(aK+9419456)|(m.MemSize.Load()-uint64(aK+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint64(aK+9419456))))
	K = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+184)) >= 1<<48 {
		panic(oob{})
	}
	gG = *(*int32)(unsafe.Add(a, uint64(K)+180))
	if gG == 0 {
		goto az
	}
	if a6 == 0 {
		goto az
	}
	aj = base.I64_extend_i32_u(a6-1) & 255
	if guarded && uint64(K+aj<<2) >= m.MaxMem || !guarded && uint64(K+aj<<2)|(m.MemSize.Load()-uint64(K+aj<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	fk = *(*int32)(unsafe.Add(a, uint64(K+aj<<2)+260))
	if fk&32768 == 0 {
		goto dM
	}
	if fk&2560 == 2048 {
		goto dr
	}
	switch a6 - 5 {
	case 0:
		goto dN
	case 1:
		goto dO
	default:
	}
	if 4 < uint32(a6) {
		e4 = 0
		goto n
	}
	if guarded && uint64(K+aj<<2) >= m.MaxMem || !guarded && uint64(K+aj<<2)|(m.MemSize.Load()-uint64(K+aj<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	po = int64(*(*uint32)(unsafe.Add(a, uint64(K+aj<<2)+220)))
	e4 = po
	goto n
ah:
	aV = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(aV+9419456) >= m.MaxMem || !guarded && uint64(aV+9419456)|(m.MemSize.Load()-uint64(aV+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint64(aV+9419456))))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+288)) >= 1<<48 {
		panic(oob{})
	}
	kj = *(*int32)(unsafe.Add(a, uint64(j)+284))
	x = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+184)) >= 1<<48 {
		panic(oob{})
	}
	fi = *(*int32)(unsafe.Add(a, uint64(x)+180))
	if fi == 0 {
		goto aA
	}
	if ay == 0 {
		goto aA
	}
	ai = base.I64_extend_i32_u(ay-1) & 255
	if guarded && uint64(x+ai<<2) >= m.MaxMem || !guarded && uint64(x+ai<<2)|(m.MemSize.Load()-uint64(x+ai<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	fj = *(*int32)(unsafe.Add(a, uint64(x+ai<<2)+260))
	if fj&32768 == 0 {
		goto dP
	}
	if fj&2560 == 512 {
		goto dQ
	}
	km = 3
	if ay == km {
		goto dR
	}
	kn = 2
dS:
	aI = kn
	goto e
ag:
	ag = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(ag+9419456) >= m.MaxMem || !guarded && uint64(ag+9419456)|(m.MemSize.Load()-uint64(ag+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint64(ag+9419456))))
	w = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+184)) >= 1<<48 {
		panic(oob{})
	}
	fg = *(*int32)(unsafe.Add(a, uint64(w)+180))
	if fg == 0 {
		goto aC
	}
	if ax == 0 {
		goto aC
	}
	ah = base.I64_extend_i32_u(ax-1) & 255
	if guarded && uint64(w+ah<<2) >= m.MaxMem || !guarded && uint64(w+ah<<2)|(m.MemSize.Load()-uint64(w+ah<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	fh = *(*int32)(unsafe.Add(a, uint64(w+ah<<2)+260))
	if fh&32768 == 0 {
		goto dT
	}
	if fh&2560 == 2048 {
		goto dG
	}
	switch ax - 5 {
	case 0:
		goto dU
	case 1:
		goto dV
	default:
	}
	if 4 < uint32(ax) {
		e7 = 0
		goto l
	}
	if guarded && uint64(w+ah<<2) >= m.MaxMem || !guarded && uint64(w+ah<<2)|(m.MemSize.Load()-uint64(w+ah<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	pi = int64(*(*uint32)(unsafe.Add(a, uint64(w+ah<<2)+220)))
	e7 = pi
	goto l
bf:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(a4)&7) - 1 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2:
		goto ah
	case 3:
		goto dC
	case 4:
		goto dA
	case 5:
		goto dy
	case 6:
		goto ai
	default:
		goto bg
	}
ae:
	tu = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(tu)
	tv = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(tv)
	cJ = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(cJ) >= m.MaxMem || !guarded && uint64(cJ)|(m.MemSize.Load()-uint64(cJ+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cJ)+16)) = 0
	*(*int32)(unsafe.Add(a, uint64(cJ)+8)) = 8
	m.G0 = n
	m.StepsLeft = b
	return
dT:
	kh = 3
	if ax == kh {
		goto dW
	}
	ki = 2
dX:
	aJ = ki
	goto d
dW:
	ki = kh
	goto dX
dV:
	ph = *(*int64)(unsafe.Add(a, uint64(w)+160))
	e7 = ph
	goto l
dU:
	pg = *(*int64)(unsafe.Add(a, uint64(w)+152))
	e7 = pg
	goto l
dP:
	kk = 3
	if ay == kk {
		goto dY
	}
	kl = 2
dZ:
	aI = kl
	goto e
dY:
	kl = kk
	goto dZ
d0:
	if 4 < uint32(ay) {
		e5 = 0
		goto m
	}
	if guarded && uint64(x+ai<<2) >= m.MaxMem || !guarded && uint64(x+ai<<2)|(m.MemSize.Load()-uint64(x+ai<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	pl = int64(*(*uint32)(unsafe.Add(a, uint64(x+ai<<2)+220)))
	e5 = pl
	goto m
d1:
	pk = *(*int64)(unsafe.Add(a, uint64(x)+160))
	e5 = pk
	goto m
d2:
	pj = *(*int64)(unsafe.Add(a, uint64(x)+152))
	e5 = pj
	goto m
dQ:
	switch ay - 5 {
	case 0:
		goto d2
	case 1:
		goto d1
	default:
		goto d0
	}
dR:
	kn = km
	goto dS
dM:
	ko = 3
	if a6 == ko {
		goto d3
	}
	kp = 2
d4:
	cB = kp
	goto j
d3:
	kp = ko
	goto d4
dO:
	pn = *(*int64)(unsafe.Add(a, uint64(K)+160))
	e4 = pn
	goto n
dN:
	pm = *(*int64)(unsafe.Add(a, uint64(K)+152))
	e4 = pm
	goto n
bh:
	gL = cz
	goto aj
dL:
	gK = cz
	goto L
aD:
	if fg != 0 {
		goto d5
	}
	if 18446744073709551613 <= uint64(f) {
		goto d6
	}
	if 18446462598732840959 < uint64(f-140737488355325) {
		S = f
		goto I
	}
	ku = 3
	if ax == ku {
		goto d7
	}
	kv = 2
d8:
	aJ = kv
	goto d
dJ:
	kr = kq
	goto dK
d5:
	S = f & 4294967295
	goto I
d6:
	ks = 3
	if ax == ks {
		goto d9
	}
	kt = 2
ea:
	aJ = kt
	goto d
d9:
	kt = ks
	goto ea
d7:
	kv = ku
	goto d8
dH:
	kx = kw
	goto dI
aB:
	if fi != 0 {
		goto eb
	}
	if 18446744073709551613 <= uint64(f) {
		goto ec
	}
	if 18446462598732840959 < uint64(f-140737488355325) {
		av = f
		goto J
	}
	kC = 3
	if ay == kC {
		goto ed
	}
	kD = 2
ee:
	aI = kD
	goto e
dE:
	kz = ky
	goto dF
eb:
	av = f & 4294967295
	goto J
ec:
	kA = 3
	if ay == kA {
		goto ef
	}
	kB = 2
eg:
	aI = kB
	goto e
ef:
	kB = kA
	goto eg
ed:
	kD = kC
	goto ee
dD:
	gJ = cz
	goto M
dB:
	gI = cz
	goto N
dz:
	gH = cz
	goto P
du:
	eI = f & 4294967295
	goto dv
dw:
	kF = kE
	goto dx
ds:
	kH = kG
	goto dt
dk:
	gc = 0
	goto ay
dl:
	kK = kJ
	goto dm
dn:
	hJ = 0
	ga = hJ
	eJ = hJ
	goto dp
db:
	m9 = 3
	if az == m9 {
		goto eh
	}
	na = 2
ei:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(na)
	m.G0 = i
	goto a
o:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(fB)
	m.G0 = i
	goto a
c7:
	kT = 3
	if az == kT {
		goto ej
	}
	kU = 2
ek:
	fB = kU
	goto o
av:
	if fm != 0 {
		goto aE
	}
	if 18446462598732840959 < uint64(f-140737488354816) {
		goto aE
	}
	kN = 3
	if az == kN {
		goto el
	}
	kO = 2
em:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(kO)
	m.G0 = i
	goto a
c6:
	kL = 3
	if az == kL {
		goto en
	}
	kM = 2
eo:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(kM)
	m.G0 = i
	goto a
en:
	kM = kL
	goto eo
c9:
	pB = *(*int64)(unsafe.Add(a, uint64(l)+160))
	eK = pB
	goto O
c8:
	pA = *(*int64)(unsafe.Add(a, uint64(l)+152))
	eK = pA
	goto O
aE:
	if fm != 0 {
		goto ep
	}
	if 18446744073709551609 <= uint64(cM) {
		goto eq
	}
	if 18446462598732840959 < uint64(f-140737488354809) {
		L = cM
		goto aw
	}
	kR = 3
	if az == kR {
		goto er
	}
	kS = 2
es:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(kS)
	m.G0 = i
	goto a
el:
	kO = kN
	goto em
ep:
	L = cM & 4294967295
	goto aw
eq:
	kP = 3
	if az == kP {
		goto et
	}
	kQ = 2
eu:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(kQ)
	m.G0 = i
	goto a
et:
	kQ = kP
	goto eu
er:
	kS = kR
	goto es
ej:
	kU = kT
	goto ek
da:
	if uint64(base.I64_extend_i32_u(kV)) < uint64(hS) {
		goto ev
	}
ew:
	kW = 3
	if az == kW {
		goto ex
	}
	kX = 2
ey:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(kX)
	m.G0 = i
	goto a
ev:
	if fn&4194304 != 0 {
		goto ez
	}
	hU = 65535
eA:
	if uint64(hT) <= uint64(hU) {
		goto dc
	}
	goto ew
ez:
	hU = 4294967295
	goto eA
ex:
	kX = kW
	goto ey
ax:
	bI = Y + cN<<4
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+1808)) >= 1<<48 {
		panic(oob{})
	}
	pF = *(*int64)(unsafe.Add(a, uint64(bI)+1800))
	if pF == int64(uint64(L+7)>>12) {
		goto eB
	}
	pH = m.G0
	y = pH - 48
	m.G0 = y
	hX = Y + 1800
	aL = hX + int64(uint64(L)>>8)&262128
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+8)) >= 1<<48 {
		panic(oob{})
	}
	hY = *(*int64)(unsafe.Add(a, uint64(aL)))
	hZ = int64(uint64(L) >> 12)
	gd = L & 4095
	if uint64(gd) <= 4088 {
		goto eC
	}
	if hZ != hY {
		goto eD
	}
	if !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+16)) >= 1<<48 {
		panic(oob{})
	}
	pM = *(*int64)(unsafe.Add(a, uint64(aL)+8))
	aW = pM + L
eE:
	ci = L | 4095 + 1
	bJ = hX + int64(uint64(ci)>>8)&262128
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+8)) >= 1<<48 {
		panic(oob{})
	}
	pN = *(*int64)(unsafe.Add(a, uint64(bJ)))
	if pN == int64(uint64(ci)>>12) {
		goto eF
	}
	m.StepsLeft = b - 1
	Fn16485(m, y+32, Y, ci, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+42)) >= 1<<48 {
		panic(oob{})
	}
	k4 = int32(*(*uint16)(unsafe.Add(a, uint64(y)+40)))
	if k4 != 0 {
		goto eG
	}
	pP = *(*int64)(unsafe.Add(a, uint64(y)+32))
	h0 = pP
eH:
	tF = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(tF)
	bf = ci - L
	bg = h0 - bf
	if 7 < uint64(bf) {
		goto eI
	}
	cP = bg
eJ:
	if guarded && uint64(cP+7) >= m.MaxMem || !guarded && uint64(cP+7)|(m.MemSize.Load()-uint64(cP+7+1)) >= 1<<48 {
		panic(oob{})
	}
	pQ = int64(*(*uint8)(unsafe.Add(a, uint64(cP+7))))
	if 6 < uint64(bf) {
		goto eK
	}
	cQ = bg
eL:
	if guarded && uint64(cQ+6) >= m.MaxMem || !guarded && uint64(cQ+6)|(m.MemSize.Load()-uint64(cQ+6+1)) >= 1<<48 {
		panic(oob{})
	}
	pR = int64(*(*uint8)(unsafe.Add(a, uint64(cQ+6))))
	if 5 < uint64(bf) {
		goto eM
	}
	cR = bg
eN:
	if guarded && uint64(cR+5) >= m.MaxMem || !guarded && uint64(cR+5)|(m.MemSize.Load()-uint64(cR+5+1)) >= 1<<48 {
		panic(oob{})
	}
	pS = int64(*(*uint8)(unsafe.Add(a, uint64(cR+5))))
	if 4 < uint64(bf) {
		goto eO
	}
	cS = bg
eP:
	if guarded && uint64(cS+4) >= m.MaxMem || !guarded && uint64(cS+4)|(m.MemSize.Load()-uint64(cS+4+1)) >= 1<<48 {
		panic(oob{})
	}
	pT = int64(*(*uint8)(unsafe.Add(a, uint64(cS+4))))
	if 3 < uint64(bf) {
		goto eQ
	}
	cT = bg
eR:
	if guarded && uint64(cT+3) >= m.MaxMem || !guarded && uint64(cT+3)|(m.MemSize.Load()-uint64(cT+3+1)) >= 1<<48 {
		panic(oob{})
	}
	pU = int64(*(*uint8)(unsafe.Add(a, uint64(cT+3))))
	if 2 < uint64(bf) {
		goto eS
	}
	cU = bg
eT:
	if guarded && uint64(cU+2) >= m.MaxMem || !guarded && uint64(cU+2)|(m.MemSize.Load()-uint64(cU+2+1)) >= 1<<48 {
		panic(oob{})
	}
	pV = int64(*(*uint8)(unsafe.Add(a, uint64(cU+2))))
	if 1 < uint64(bf) {
		goto eU
	}
	cV = bg
eV:
	if guarded && uint64(cV+1) >= m.MaxMem || !guarded && uint64(cV+1)|(m.MemSize.Load()-uint64(cV+1+1)) >= 1<<48 {
		panic(oob{})
	}
	pW = int64(*(*uint8)(unsafe.Add(a, uint64(cV+1))))
	if L == ci {
		goto eW
	}
	cW = aW
eX:
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+1)) >= 1<<48 {
		panic(oob{})
	}
	pX = int64(*(*uint8)(unsafe.Add(a, uint64(cW))))
	*(*int64)(unsafe.Add(a, uint64(d))) = pQ<<56 | pR<<48 | pS<<40 | pT<<32 | pU<<24 | pV<<16 | pW<<8 | pX
p:
	m.G0 = y + 48
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	k5 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+8)))
	if k5 != 0 {
		fB = k5
		goto o
	}
	cX = d
eY:
	cY = f + 520
	al = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(al+9419456) >= m.MaxMem || !guarded && uint64(al+9419456)|(m.MemSize.Load()-uint64(al+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint64(al+9419456))))
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	eL = *(*int64)(unsafe.Add(a, uint64(cX)))
	z = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+184)) >= 1<<48 {
		panic(oob{})
	}
	fo = *(*int32)(unsafe.Add(a, uint64(z)+180))
	if fo == 0 {
		goto aF
	}
	if aA == 0 {
		goto aF
	}
	am = base.I64_extend_i32_u(aA-1) & 255
	if guarded && uint64(z+am<<2) >= m.MaxMem || !guarded && uint64(z+am<<2)|(m.MemSize.Load()-uint64(z+am<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	fp = *(*int32)(unsafe.Add(a, uint64(z+am<<2)+260))
	if fp&32768 == 0 {
		goto eZ
	}
	if fp&2560 == 2048 {
		goto e0
	}
	switch aA - 5 {
	case 0:
		goto e1
	case 1:
		goto e2
	default:
	}
	if 4 < uint32(aA) {
		eM = es
		goto Q
	}
	if guarded && uint64(z+am<<2) >= m.MaxMem || !guarded && uint64(z+am<<2)|(m.MemSize.Load()-uint64(z+am<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	p0 = int64(*(*uint32)(unsafe.Add(a, uint64(z+am<<2)+220)))
	eM = p0
Q:
	h1 = (cY - eM) & 4294967295
	h2 = h1 + 7
	if guarded && uint64(z+am<<2) >= m.MaxMem || !guarded && uint64(z+am<<2)|(m.MemSize.Load()-uint64(z+am<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	lg = *(*int32)(unsafe.Add(a, uint64(z+am<<2)+236))
	if fp&3072 == 1024 {
		goto e3
	}
	if uint64(base.I64_extend_i32_u(lg)) < uint64(h2) {
		goto e4
	}
e5:
	N = cY & 4294967295
aG:
	h4 = int64(uint64(N) >> 12)
	cZ = h4 & 16383
	tG = int32(*(*uint8)(unsafe.Add(a, uint64(z)+138)))
	if tG&4 == 0 {
		goto aH
	}
	if N&7 == 0 {
		goto aH
	}
	bh = al + 1800
	if guarded && uint64(bh+cZ<<4) >= m.MaxMem || !guarded && uint64(bh+cZ<<4)|(m.MemSize.Load()-uint64(bh+cZ<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	p1 = *(*int64)(unsafe.Add(a, uint64(bh+cZ<<4)))
	if h4 != p1 {
		goto e6
	}
	lk = fo
e7:
	h5 = N + 7
	if lk != 0 {
		goto e8
	}
	bK = h5
e9:
	if guarded && uint64(bh+int64(uint64(bK)>>8)&262128) >= m.MaxMem || !guarded && uint64(bh+int64(uint64(bK)>>8)&262128)|(m.MemSize.Load()-uint64(bh+int64(uint64(bK)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	p2 = *(*int64)(unsafe.Add(a, uint64(bh+int64(uint64(bK)>>8)&262128)))
	if p2 != int64(uint64(bK)>>12) {
		goto fa
	}
fb:
	tI = 4
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(tI)
	m.G0 = i
	goto a
dd:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, Y, L, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	kY = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if kY != 0 {
		fB = kY
		goto o
	}
	tC = *(*int32)(unsafe.Add(a, uint64(l)+180))
	kZ = tC
	goto de
df:
	bH = hW & 4294967295
	goto dg
dh:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, Y, bH, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	k0 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if k0 != 0 {
		fB = k0
		goto o
	}
	goto di
eB:
	if !guarded && uint64(bI+1800)|(m.MemSize.Load()-uint64(bI+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	pG = *(*int64)(unsafe.Add(a, uint64(bI+1800)+8))
	cX = pG + L
	goto eY
eG:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(k4)
	goto p
fc:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(k1)
	goto p
eC:
	if hZ == hY {
		goto fd
	}
	m.StepsLeft = b - 1
	Fn16485(m, y, Y, L, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+10)) >= 1<<48 {
		panic(oob{})
	}
	k1 = int32(*(*uint16)(unsafe.Add(a, uint64(y)+8)))
	if k1 != 0 {
		goto fc
	}
	pJ = *(*int64)(unsafe.Add(a, uint64(y)))
	cO = pJ + gd
fe:
	tE = 0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(tE)
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+8)) >= 1<<48 {
		panic(oob{})
	}
	pK = *(*int64)(unsafe.Add(a, uint64(cO)))
	*(*int64)(unsafe.Add(a, uint64(d))) = pK
	goto p
fd:
	if !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+16)) >= 1<<48 {
		panic(oob{})
	}
	pI = *(*int64)(unsafe.Add(a, uint64(aL)+8))
	cO = pI + L
	goto fe
eD:
	k2 = 0
	m.StepsLeft = b - 1
	Fn16485(m, y+16, Y, L, k2)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(y) >= m.MaxMem || !guarded && uint64(y)|(m.MemSize.Load()-uint64(y+26)) >= 1<<48 {
		panic(oob{})
	}
	k3 = int32(*(*uint16)(unsafe.Add(a, uint64(y)+24)))
	if k3 != k2 {
		if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(d)+8)) = uint16(k3)
		goto p
	}
	pL = *(*int64)(unsafe.Add(a, uint64(y)+16))
	aW = pL + gd
	goto eE
eF:
	if !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+16)) >= 1<<48 {
		panic(oob{})
	}
	pO = *(*int64)(unsafe.Add(a, uint64(bJ)+8))
	h0 = pO + ci
	goto eH
eI:
	cP = aW
	goto eJ
eK:
	cQ = aW
	goto eL
eM:
	cR = aW
	goto eN
eO:
	cS = aW
	goto eP
eQ:
	cT = aW
	goto eR
eS:
	cU = aW
	goto eT
eU:
	cV = aW
	goto eV
eW:
	cW = bg
	goto eX
e4:
	m7 = 3
	if aA == m7 {
		goto ff
	}
	m8 = 2
fg:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(m8)
	m.G0 = i
	goto a
q:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(fA)
	m.G0 = i
	goto a
e0:
	le = 3
	if aA == le {
		goto fh
	}
	lf = 2
fi:
	fA = lf
	goto q
aF:
	if fo != 0 {
		goto aI
	}
	if 18446462598732840959 < uint64(f-140737488354808) {
		goto aI
	}
	k8 = 3
	if aA == k8 {
		goto fj
	}
	k9 = 2
fk:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(k9)
	m.G0 = i
	goto a
eZ:
	k6 = 3
	if aA == k6 {
		goto fl
	}
	k7 = 2
fm:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(k7)
	m.G0 = i
	goto a
fl:
	k7 = k6
	goto fm
e2:
	pZ = *(*int64)(unsafe.Add(a, uint64(z)+160))
	eM = pZ
	goto Q
e1:
	pY = *(*int64)(unsafe.Add(a, uint64(z)+152))
	eM = pY
	goto Q
aI:
	if fo != 0 {
		goto fn
	}
	if 18446744073709551609 <= uint64(cY) {
		goto fo
	}
	if 18446462598732840959 < uint64(f-140737488354801) {
		N = cY
		goto aG
	}
	lc = 3
	if aA == lc {
		goto fp
	}
	ld = 2
fq:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(ld)
	m.G0 = i
	goto a
fj:
	k9 = k8
	goto fk
fn:
	N = cY & 4294967295
	goto aG
fo:
	la = 3
	if aA == la {
		goto fr
	}
	lb = 2
fs:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lb)
	m.G0 = i
	goto a
fr:
	lb = la
	goto fs
fp:
	ld = lc
	goto fq
fh:
	lf = le
	goto fi
e3:
	if uint64(base.I64_extend_i32_u(lg)) < uint64(h1) {
		goto ft
	}
fu:
	lh = 3
	if aA == lh {
		goto fv
	}
	li = 2
fw:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(li)
	m.G0 = i
	goto a
ft:
	if fp&4194304 != 0 {
		goto fx
	}
	h3 = 65535
fy:
	if uint64(h2) <= uint64(h3) {
		goto e5
	}
	goto fu
fx:
	h3 = 4294967295
	goto fy
fv:
	li = lh
	goto fw
aH:
	bL = al + cZ<<4
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+1808)) >= 1<<48 {
		panic(oob{})
	}
	p3 = *(*int64)(unsafe.Add(a, uint64(bL)+1800))
	if p3 == int64(uint64(N+7)>>12) {
		goto fz
	}
	o = d + 16
	p5 = m.G0
	A = p5 - 48
	m.G0 = A
	h6 = al + 1800
	aM = h6 + int64(uint64(N)>>8)&262128
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+8)) >= 1<<48 {
		panic(oob{})
	}
	h7 = *(*int64)(unsafe.Add(a, uint64(aM)))
	h8 = int64(uint64(N) >> 12)
	ge = N & 4095
	if uint64(ge) <= 4088 {
		goto fA
	}
	if h8 != h7 {
		goto fB
	}
	if !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+16)) >= 1<<48 {
		panic(oob{})
	}
	qa = *(*int64)(unsafe.Add(a, uint64(aM)+8))
	aX = qa + N
fC:
	cj = N | 4095 + 1
	bM = h6 + int64(uint64(cj)>>8)&262128
	if guarded && uint64(bM) >= m.MaxMem || !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+8)) >= 1<<48 {
		panic(oob{})
	}
	qb = *(*int64)(unsafe.Add(a, uint64(bM)))
	if qb == int64(uint64(cj)>>12) {
		goto fD
	}
	m.StepsLeft = b - 1
	Fn16485(m, A+32, al, cj, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+42)) >= 1<<48 {
		panic(oob{})
	}
	lp = int32(*(*uint16)(unsafe.Add(a, uint64(A)+40)))
	if lp != 0 {
		goto fE
	}
	qd = *(*int64)(unsafe.Add(a, uint64(A)+32))
	h9 = qd
fF:
	tK = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(tK)
	bi = cj - N
	bj = h9 - bi
	if 7 < uint64(bi) {
		goto fG
	}
	c1 = bj
fH:
	if guarded && uint64(c1+7) >= m.MaxMem || !guarded && uint64(c1+7)|(m.MemSize.Load()-uint64(c1+7+1)) >= 1<<48 {
		panic(oob{})
	}
	qe = int64(*(*uint8)(unsafe.Add(a, uint64(c1+7))))
	if 6 < uint64(bi) {
		goto fI
	}
	c2 = bj
fJ:
	if guarded && uint64(c2+6) >= m.MaxMem || !guarded && uint64(c2+6)|(m.MemSize.Load()-uint64(c2+6+1)) >= 1<<48 {
		panic(oob{})
	}
	qf = int64(*(*uint8)(unsafe.Add(a, uint64(c2+6))))
	if 5 < uint64(bi) {
		goto fK
	}
	c3 = bj
fL:
	if guarded && uint64(c3+5) >= m.MaxMem || !guarded && uint64(c3+5)|(m.MemSize.Load()-uint64(c3+5+1)) >= 1<<48 {
		panic(oob{})
	}
	qg = int64(*(*uint8)(unsafe.Add(a, uint64(c3+5))))
	if 4 < uint64(bi) {
		goto fM
	}
	c4 = bj
fN:
	if guarded && uint64(c4+4) >= m.MaxMem || !guarded && uint64(c4+4)|(m.MemSize.Load()-uint64(c4+4+1)) >= 1<<48 {
		panic(oob{})
	}
	qh = int64(*(*uint8)(unsafe.Add(a, uint64(c4+4))))
	if 3 < uint64(bi) {
		goto fO
	}
	c5 = bj
fP:
	if guarded && uint64(c5+3) >= m.MaxMem || !guarded && uint64(c5+3)|(m.MemSize.Load()-uint64(c5+3+1)) >= 1<<48 {
		panic(oob{})
	}
	qi = int64(*(*uint8)(unsafe.Add(a, uint64(c5+3))))
	if 2 < uint64(bi) {
		goto fQ
	}
	c6 = bj
fR:
	if guarded && uint64(c6+2) >= m.MaxMem || !guarded && uint64(c6+2)|(m.MemSize.Load()-uint64(c6+2+1)) >= 1<<48 {
		panic(oob{})
	}
	qj = int64(*(*uint8)(unsafe.Add(a, uint64(c6+2))))
	if 1 < uint64(bi) {
		goto fS
	}
	c7 = bj
fT:
	if guarded && uint64(c7+1) >= m.MaxMem || !guarded && uint64(c7+1)|(m.MemSize.Load()-uint64(c7+1+1)) >= 1<<48 {
		panic(oob{})
	}
	qk = int64(*(*uint8)(unsafe.Add(a, uint64(c7+1))))
	if N == cj {
		goto fU
	}
	c8 = aX
fV:
	if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+1)) >= 1<<48 {
		panic(oob{})
	}
	ql = int64(*(*uint8)(unsafe.Add(a, uint64(c8))))
	*(*int64)(unsafe.Add(a, uint64(o))) = qe<<56 | qf<<48 | qg<<40 | qh<<32 | qi<<24 | qj<<16 | qk<<8 | ql
r:
	m.G0 = A + 48
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+26)) >= 1<<48 {
		panic(oob{})
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint64(d)+24)))
	if lq != 0 {
		fA = lq
		goto q
	}
	c9 = d + 16
fW:
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	ck = *(*int64)(unsafe.Add(a, uint64(c9)))
	if ck < 0 {
		goto fX
	}
	if ck != 0 {
		goto R
	}
	qM = *(*int64)(unsafe.Add(a, uint64(l)+288))
	if eL&(qM^-1) != 0 {
		goto R
	}
	dm = f + 528
	ao = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(ao+9419456) >= m.MaxMem || !guarded && uint64(ao+9419456)|(m.MemSize.Load()-uint64(ao+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint64(ao+9419456))))
	C = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+184)) >= 1<<48 {
		panic(oob{})
	}
	fs = *(*int32)(unsafe.Add(a, uint64(C)+180))
	if fs == 0 {
		goto aJ
	}
	if aC == 0 {
		goto aJ
	}
	ap = base.I64_extend_i32_u(aC-1) & 255
	if guarded && uint64(C+ap<<2) >= m.MaxMem || !guarded && uint64(C+ap<<2)|(m.MemSize.Load()-uint64(C+ap<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	ft = *(*int32)(unsafe.Add(a, uint64(C+ap<<2)+260))
	if ft&32768 == 0 {
		goto fY
	}
	if ft&2560 == 2048 {
		goto fZ
	}
	switch aC - 5 {
	case 0:
		goto f0
	case 1:
		goto f1
	default:
	}
	if 4 < uint32(aC) {
		eQ = 0
		goto S
	}
	if guarded && uint64(C+ap<<2) >= m.MaxMem || !guarded && uint64(C+ap<<2)|(m.MemSize.Load()-uint64(C+ap<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	qP = int64(*(*uint32)(unsafe.Add(a, uint64(C+ap<<2)+220)))
	eQ = qP
S:
	il = (dm - eQ) & 4294967295
	im = il + 7
	if guarded && uint64(C+ap<<2) >= m.MaxMem || !guarded && uint64(C+ap<<2)|(m.MemSize.Load()-uint64(C+ap<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	lW = *(*int32)(unsafe.Add(a, uint64(C+ap<<2)+236))
	if ft&3072 == 1024 {
		goto f2
	}
	if uint64(base.I64_extend_i32_u(lW)) < uint64(im) {
		goto f3
	}
f4:
	O = dm & 4294967295
aK:
	io = int64(uint64(O) >> 12)
	dn = io & 16383
	tV = int32(*(*uint8)(unsafe.Add(a, uint64(C)+138)))
	if tV&4 == 0 {
		goto aL
	}
	if O&7 == 0 {
		goto aL
	}
	bn = ao + 1800
	if guarded && uint64(bn+dn<<4) >= m.MaxMem || !guarded && uint64(bn+dn<<4)|(m.MemSize.Load()-uint64(bn+dn<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	qQ = *(*int64)(unsafe.Add(a, uint64(bn+dn<<4)))
	if io != qQ {
		goto f5
	}
	l4 = fs
f6:
	ip = O + 7
	if l4 != 0 {
		goto f7
	}
	bQ = ip
f8:
	if guarded && uint64(bn+int64(uint64(bQ)>>8)&262128) >= m.MaxMem || !guarded && uint64(bn+int64(uint64(bQ)>>8)&262128)|(m.MemSize.Load()-uint64(bn+int64(uint64(bQ)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	qR = *(*int64)(unsafe.Add(a, uint64(bn+int64(uint64(bQ)>>8)&262128)))
	if qR != int64(uint64(bQ)>>12) {
		goto f9
	}
ga:
	tX = 4
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(tX)
	m.G0 = i
	goto a
e6:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, al, N, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	lj = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if lj != 0 {
		fA = lj
		goto q
	}
	tH = *(*int32)(unsafe.Add(a, uint64(z)+180))
	lk = tH
	goto e7
e8:
	bK = h5 & 4294967295
	goto e9
fa:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, al, bK, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	ll = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if ll != 0 {
		fA = ll
		goto q
	}
	goto fb
fz:
	if !guarded && uint64(bL+1800)|(m.MemSize.Load()-uint64(bL+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	p4 = *(*int64)(unsafe.Add(a, uint64(bL+1800)+8))
	c9 = p4 + N
	goto fW
fE:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(lp)
	goto r
gb:
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(lm)
	goto r
fA:
	if h8 == h7 {
		goto gc
	}
	m.StepsLeft = b - 1
	Fn16485(m, A, al, N, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+10)) >= 1<<48 {
		panic(oob{})
	}
	lm = int32(*(*uint16)(unsafe.Add(a, uint64(A)+8)))
	if lm != 0 {
		goto gb
	}
	p7 = *(*int64)(unsafe.Add(a, uint64(A)))
	c0 = p7 + ge
gd:
	tJ = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(tJ)
	if guarded && uint64(c0) >= m.MaxMem || !guarded && uint64(c0)|(m.MemSize.Load()-uint64(c0+8)) >= 1<<48 {
		panic(oob{})
	}
	p8 = *(*int64)(unsafe.Add(a, uint64(c0)))
	*(*int64)(unsafe.Add(a, uint64(o))) = p8
	goto r
gc:
	if !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+16)) >= 1<<48 {
		panic(oob{})
	}
	p6 = *(*int64)(unsafe.Add(a, uint64(aM)+8))
	c0 = p6 + N
	goto gd
fB:
	ln = 0
	m.StepsLeft = b - 1
	Fn16485(m, A+16, al, N, ln)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+26)) >= 1<<48 {
		panic(oob{})
	}
	lo = int32(*(*uint16)(unsafe.Add(a, uint64(A)+24)))
	if lo != ln {
		if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(lo)
		goto r
	}
	p9 = *(*int64)(unsafe.Add(a, uint64(A)+16))
	aX = p9 + ge
	goto fC
fD:
	if !guarded && uint64(bM)|(m.MemSize.Load()-uint64(bM+16)) >= 1<<48 {
		panic(oob{})
	}
	qc = *(*int64)(unsafe.Add(a, uint64(bM)+8))
	h9 = qc + cj
	goto fF
fG:
	c1 = aX
	goto fH
fI:
	c2 = aX
	goto fJ
fK:
	c3 = aX
	goto fL
fM:
	c4 = aX
	goto fN
fO:
	c5 = aX
	goto fP
fQ:
	c6 = aX
	goto fR
fS:
	c7 = aX
	goto fT
fU:
	c8 = bj
	goto fV
aM:
	base.MemoryCopy64(m, d - -64, l, int64(992))
	co = px & py
	gj = eL & co
	if base.I32_wrap_i64(gj&1) != 0 {
		goto ge
	}
	if co&1 == 0 {
		goto aN
	}
	iv = 0
	if guarded && uint64(d+374) >= m.MaxMem || !guarded && uint64(d+374)|(m.MemSize.Load()-uint64(d+374+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d+374))) = iv
	t2 = 0
	if !guarded && uint64(d+382)|(m.MemSize.Load()-uint64(d+382+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d+382))) = uint16(t2)
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+374)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+366)) = iv
	t3 = 65535
	*(*uint16)(unsafe.Add(a, uint64(d)+364)) = uint16(t3)
	*(*int32)(unsafe.Add(a, uint64(d)+360)) = 895
aN:
	iw = 0
	if base.B2i32(co&6 != iw)&base.B2i32(iw <= ck) == 0 {
		goto gf
	}
gg:
	dz = f + 24
	E = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(E) >= m.MaxMem || !guarded && uint64(E)|(m.MemSize.Load()-uint64(E+184)) >= 1<<48 {
		panic(oob{})
	}
	fw = *(*int32)(unsafe.Add(a, uint64(E)+180))
	aq = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(aq+9419456) >= m.MaxMem || !guarded && uint64(aq+9419456)|(m.MemSize.Load()-uint64(aq+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint64(aq+9419456))))
	if aD != 0 {
		goto gh
	}
	mg = 0
gi:
	if mg == 0 {
		goto gj
	}
	ar = base.I64_extend_i32_u(aD-1) & 255
	if guarded && uint64(E+ar<<2) >= m.MaxMem || !guarded && uint64(E+ar<<2)|(m.MemSize.Load()-uint64(E+ar<<2+264)) >= 1<<48 {
		panic(oob{})
	}
	fx = *(*int32)(unsafe.Add(a, uint64(E+ar<<2)+260))
	if fx&32768 == 0 {
		goto gk
	}
	if fx&2560 == 2048 {
		goto gl
	}
	switch aD - 5 {
	case 0:
		goto gm
	case 1:
		goto gn
	default:
	}
	if 4 < uint32(aD) {
		eS = 0
		goto T
	}
	if guarded && uint64(E+ar<<2) >= m.MaxMem || !guarded && uint64(E+ar<<2)|(m.MemSize.Load()-uint64(E+ar<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	re = int64(*(*uint32)(unsafe.Add(a, uint64(E+ar<<2)+220)))
	eS = re
T:
	ix = (dz - eS) & 4294967295
	iy = ix + 3
	if guarded && uint64(E+ar<<2) >= m.MaxMem || !guarded && uint64(E+ar<<2)|(m.MemSize.Load()-uint64(E+ar<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	mr = *(*int32)(unsafe.Add(a, uint64(E+ar<<2)+236))
	if fx&3072 == 1024 {
		goto gp
	}
	if uint64(base.I64_extend_i32_u(mr)) < uint64(iy) {
		goto gq
	}
gr:
	P = dz & 4294967295
aO:
	iA = int64(uint64(P) >> 12)
	dA = iA & 16383
	t4 = int32(*(*uint8)(unsafe.Add(a, uint64(E)+138)))
	if t4&4 == 0 {
		goto aP
	}
	if P&3 == 0 {
		goto aP
	}
	bq = aq + 1800
	if guarded && uint64(bq+dA<<4) >= m.MaxMem || !guarded && uint64(bq+dA<<4)|(m.MemSize.Load()-uint64(bq+dA<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	rf = *(*int64)(unsafe.Add(a, uint64(bq+dA<<4)))
	if iA != rf {
		goto gs
	}
	mv = fw
gt:
	iB = P + 3
	if mv != 0 {
		goto gu
	}
	bT = iB
gv:
	if guarded && uint64(bq+int64(uint64(bT)>>8)&262128) >= m.MaxMem || !guarded && uint64(bq+int64(uint64(bT)>>8)&262128)|(m.MemSize.Load()-uint64(bq+int64(uint64(bT)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	rg = *(*int64)(unsafe.Add(a, uint64(bq+int64(uint64(bT)>>8)&262128)))
	if rg != int64(uint64(bT)>>12) {
		goto gw
	}
gx:
	aF = 4
f:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(aF)
	m.G0 = i
	goto a
gy:
	md = 3
	if aB == md {
		goto gz
	}
	me = 2
gA:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(me)
	m.G0 = i
	goto a
s:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(fv)
	m.G0 = i
	goto a
fX:
	eN = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(eN) >= m.MaxMem || !guarded && uint64(eN)|(m.MemSize.Load()-uint64(eN+int64(_consts[5]))) >= 1<<48 {
		panic(oob{})
	}
	tL = int32(*(*uint8)(unsafe.Add(a, uint64(eN)+uint64(_consts[6]))))
	if tL&64 == 0 {
		goto U
	}
	ia = ck & 9223372036854775807
	qm = *(*int64)(unsafe.Add(a, uint64(l)+288))
	if ia&(qm^-1) != 0 {
		goto U
	}
	if eL&(ia^-1) != 0 {
		goto U
	}
	gf = -48
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = gf + f
	gg = eO + 576
	an = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(an+9419456) >= m.MaxMem || !guarded && uint64(an+9419456)|(m.MemSize.Load()-uint64(an+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint64(an+9419456))))
	aY = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+184)) >= 1<<48 {
		panic(oob{})
	}
	fq = *(*int32)(unsafe.Add(a, uint64(aY)+180))
	if fq == 0 {
		goto aQ
	}
	if aB == 0 {
		goto aQ
	}
	cl = aY + base.I64_extend_i32_u(aB-1)&255<<2
	if guarded && uint64(cl) >= m.MaxMem || !guarded && uint64(cl)|(m.MemSize.Load()-uint64(cl+264)) >= 1<<48 {
		panic(oob{})
	}
	fr = *(*int32)(unsafe.Add(a, uint64(cl)+260))
	if fr&32768 == 0 {
		goto gC
	}
	if fr&2560 == 2048 {
		goto gD
	}
	switch aB - 5 {
	case 0:
		goto gE
	case 1:
		goto gF
	default:
	}
	if 4 < uint32(aB) {
		eP = 0
		goto V
	}
	qp = int64(*(*uint32)(unsafe.Add(a, uint64(cl)+220)))
	eP = qp
V:
	ib = (eO - eP + 576) & 4294967295
	ic = ib + 7
	lB = *(*int32)(unsafe.Add(a, uint64(cl)+236))
	if fr&3072 == 1024 {
		goto gG
	}
	if uint64(base.I64_extend_i32_u(lB)) < uint64(ic) {
		goto gy
	}
aR:
	p = gg & 4294967295
gH:
	tO = int32(*(*uint8)(unsafe.Add(a, uint64(aY)+138)))
	if tO&4 == 0 {
		goto aS
	}
	if p&7 == 0 {
		goto aS
	}
	bk = an + 1800
	if guarded && uint64(bk+int64(uint64(p)>>8)&262128) >= m.MaxMem || !guarded && uint64(bk+int64(uint64(p)>>8)&262128)|(m.MemSize.Load()-uint64(bk+int64(uint64(p)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	qq = *(*int64)(unsafe.Add(a, uint64(bk+int64(uint64(p)>>8)&262128)))
	if qq != int64(uint64(p)>>12) {
		goto gI
	}
	lF = fq
gJ:
	ie = p + 7
	if lF != 0 {
		goto gK
	}
	bN = ie
gL:
	if guarded && uint64(bk+int64(uint64(bN)>>8)&262128) >= m.MaxMem || !guarded && uint64(bk+int64(uint64(bN)>>8)&262128)|(m.MemSize.Load()-uint64(bk+int64(uint64(bN)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	qr = *(*int64)(unsafe.Add(a, uint64(bk+int64(uint64(bN)>>8)&262128)))
	if qr != int64(uint64(bN)>>12) {
		goto gM
	}
gN:
	tQ = 4
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(tQ)
	m.G0 = i
	goto a
U:
	tM = 2
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(tM)
	tN = 0
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(tN)
	da = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(da)+16)) = 0
	*(*int32)(unsafe.Add(a, uint64(da)+8)) = 8
	m.G0 = i
	goto a
gO:
	tT = 2
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(tT)
	tU = 0
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(tU)
	dl = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(dl) >= m.MaxMem || !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dl)+16)) = 0
	*(*int32)(unsafe.Add(a, uint64(dl)+8)) = 8
	m.G0 = i
	goto a
gD:
	lz = 3
	if aB == lz {
		goto gP
	}
	lA = 2
gQ:
	fv = lA
	goto s
aQ:
	if fq != 0 {
		goto aT
	}
	if 18446462598732840959 < uint64(eO-140737488354752) {
		goto aT
	}
	lt = 3
	if aB == lt {
		goto gR
	}
	lu = 2
gS:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lu)
	m.G0 = i
	goto a
gC:
	lr = 3
	if aB == lr {
		goto gT
	}
	ls = 2
gU:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(ls)
	m.G0 = i
	goto a
gT:
	ls = lr
	goto gU
gF:
	qo = *(*int64)(unsafe.Add(a, uint64(aY)+160))
	eP = qo
	goto V
gE:
	qn = *(*int64)(unsafe.Add(a, uint64(aY)+152))
	eP = qn
	goto V
aT:
	if fq != 0 {
		goto aR
	}
	if 18446744073709551609 <= uint64(gg) {
		goto gV
	}
	if 18446462598732840959 < uint64(eO-140737488354745) {
		p = gg
		goto gH
	}
	lx = 3
	if aB == lx {
		goto gW
	}
	ly = 2
gX:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(ly)
	m.G0 = i
	goto a
gR:
	lu = lt
	goto gS
gV:
	lv = 3
	if aB == lv {
		goto gY
	}
	lw = 2
gZ:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lw)
	m.G0 = i
	goto a
gY:
	lw = lv
	goto gZ
gW:
	ly = lx
	goto gX
gP:
	lA = lz
	goto gQ
gG:
	if uint64(base.I64_extend_i32_u(lB)) < uint64(ib) {
		goto g0
	}
g1:
	lC = 3
	if aB == lC {
		goto g2
	}
	lD = 2
g3:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lD)
	m.G0 = i
	goto a
g0:
	if fr&4194304 != 0 {
		goto g4
	}
	id = 65535
g5:
	if uint64(ic) <= uint64(id) {
		goto aR
	}
	goto g1
g4:
	id = 4294967295
	goto g5
g2:
	lD = lC
	goto g3
aS:
	bO = an + int64(uint64(p)>>8)&262128
	if guarded && uint64(bO) >= m.MaxMem || !guarded && uint64(bO)|(m.MemSize.Load()-uint64(bO+1808)) >= 1<<48 {
		panic(oob{})
	}
	qs = *(*int64)(unsafe.Add(a, uint64(bO)+1800))
	if qs == int64(uint64(p+7)>>12) {
		goto g6
	}
	q = d + 32
	qu = m.G0
	B = qu - 48
	m.G0 = B
	ig = an + 1800
	aN = ig + int64(uint64(p)>>8)&262128
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	ih = *(*int64)(unsafe.Add(a, uint64(aN)))
	ii = int64(uint64(p) >> 12)
	gh = p & 4095
	if uint64(gh) <= 4088 {
		goto g7
	}
	if ii != ih {
		goto g8
	}
	if !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+16)) >= 1<<48 {
		panic(oob{})
	}
	qz = *(*int64)(unsafe.Add(a, uint64(aN)+8))
	aZ = qz + p
g9:
	cm = p | 4095 + 1
	bP = ig + int64(uint64(cm)>>8)&262128
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+8)) >= 1<<48 {
		panic(oob{})
	}
	qA = *(*int64)(unsafe.Add(a, uint64(bP)))
	if qA == int64(uint64(cm)>>12) {
		goto ha
	}
	m.StepsLeft = b - 1
	Fn16485(m, B+32, an, cm, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+42)) >= 1<<48 {
		panic(oob{})
	}
	lK = int32(*(*uint16)(unsafe.Add(a, uint64(B)+40)))
	if lK != 0 {
		goto hb
	}
	qC = *(*int64)(unsafe.Add(a, uint64(B)+32))
	ij = qC
hc:
	tS = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(tS)
	bl = cm - p
	bm = ij - bl
	if 7 < uint64(bl) {
		goto hd
	}
	dc = bm
he:
	if guarded && uint64(dc+7) >= m.MaxMem || !guarded && uint64(dc+7)|(m.MemSize.Load()-uint64(dc+7+1)) >= 1<<48 {
		panic(oob{})
	}
	qD = int64(*(*uint8)(unsafe.Add(a, uint64(dc+7))))
	if 6 < uint64(bl) {
		goto hf
	}
	dd = bm
hg:
	if guarded && uint64(dd+6) >= m.MaxMem || !guarded && uint64(dd+6)|(m.MemSize.Load()-uint64(dd+6+1)) >= 1<<48 {
		panic(oob{})
	}
	qE = int64(*(*uint8)(unsafe.Add(a, uint64(dd+6))))
	if 5 < uint64(bl) {
		goto hh
	}
	de = bm
hi:
	if guarded && uint64(de+5) >= m.MaxMem || !guarded && uint64(de+5)|(m.MemSize.Load()-uint64(de+5+1)) >= 1<<48 {
		panic(oob{})
	}
	qF = int64(*(*uint8)(unsafe.Add(a, uint64(de+5))))
	if 4 < uint64(bl) {
		goto hj
	}
	df = bm
hk:
	if guarded && uint64(df+4) >= m.MaxMem || !guarded && uint64(df+4)|(m.MemSize.Load()-uint64(df+4+1)) >= 1<<48 {
		panic(oob{})
	}
	qG = int64(*(*uint8)(unsafe.Add(a, uint64(df+4))))
	if 3 < uint64(bl) {
		goto hl
	}
	dg = bm
hm:
	if guarded && uint64(dg+3) >= m.MaxMem || !guarded && uint64(dg+3)|(m.MemSize.Load()-uint64(dg+3+1)) >= 1<<48 {
		panic(oob{})
	}
	qH = int64(*(*uint8)(unsafe.Add(a, uint64(dg+3))))
	if 2 < uint64(bl) {
		goto hn
	}
	dh = bm
ho:
	if guarded && uint64(dh+2) >= m.MaxMem || !guarded && uint64(dh+2)|(m.MemSize.Load()-uint64(dh+2+1)) >= 1<<48 {
		panic(oob{})
	}
	qI = int64(*(*uint8)(unsafe.Add(a, uint64(dh+2))))
	if 1 < uint64(bl) {
		goto hp
	}
	di = bm
hq:
	if guarded && uint64(di+1) >= m.MaxMem || !guarded && uint64(di+1)|(m.MemSize.Load()-uint64(di+1+1)) >= 1<<48 {
		panic(oob{})
	}
	qJ = int64(*(*uint8)(unsafe.Add(a, uint64(di+1))))
	if p == cm {
		goto hr
	}
	dj = aZ
hs:
	if guarded && uint64(dj) >= m.MaxMem || !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+1)) >= 1<<48 {
		panic(oob{})
	}
	qK = int64(*(*uint8)(unsafe.Add(a, uint64(dj))))
	*(*int64)(unsafe.Add(a, uint64(q))) = qD<<56 | qE<<48 | qF<<40 | qG<<32 | qH<<24 | qI<<16 | qJ<<8 | qK
t:
	m.G0 = B + 48
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+42)) >= 1<<48 {
		panic(oob{})
	}
	lL = int32(*(*uint16)(unsafe.Add(a, uint64(d)+40)))
	if lL != 0 {
		fv = lL
		goto s
	}
	dk = d + 32
ht:
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	qL = *(*int64)(unsafe.Add(a, uint64(dk)))
	if qL == 0 {
		goto hu
	}
	goto gO
gI:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, an, p, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	lE = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if lE != 0 {
		fv = lE
		goto s
	}
	tP = *(*int32)(unsafe.Add(a, uint64(aY)+180))
	lF = tP
	goto gJ
gK:
	bN = ie & 4294967295
	goto gL
gM:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, an, bN, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if lG != 0 {
		fv = lG
		goto s
	}
	goto gN
g6:
	if !guarded && uint64(bO+1800)|(m.MemSize.Load()-uint64(bO+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	qt = *(*int64)(unsafe.Add(a, uint64(bO+1800)+8))
	dk = qt + p
	goto ht
hb:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(lK)
	goto t
hv:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(lH)
	goto t
g7:
	if ii == ih {
		goto hw
	}
	m.StepsLeft = b - 1
	Fn16485(m, B, an, p, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+10)) >= 1<<48 {
		panic(oob{})
	}
	lH = int32(*(*uint16)(unsafe.Add(a, uint64(B)+8)))
	if lH != 0 {
		goto hv
	}
	qw = *(*int64)(unsafe.Add(a, uint64(B)))
	db = qw + gh
hx:
	tR = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(tR)
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	qx = *(*int64)(unsafe.Add(a, uint64(db)))
	*(*int64)(unsafe.Add(a, uint64(q))) = qx
	goto t
hw:
	if !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+16)) >= 1<<48 {
		panic(oob{})
	}
	qv = *(*int64)(unsafe.Add(a, uint64(aN)+8))
	db = qv + p
	goto hx
g8:
	lI = 0
	m.StepsLeft = b - 1
	Fn16485(m, B+16, an, p, lI)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+26)) >= 1<<48 {
		panic(oob{})
	}
	lJ = int32(*(*uint16)(unsafe.Add(a, uint64(B)+24)))
	if lJ != lI {
		if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(q)+8)) = uint16(lJ)
		goto t
	}
	qy = *(*int64)(unsafe.Add(a, uint64(B)+16))
	aZ = qy + gh
	goto g9
ha:
	if !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+16)) >= 1<<48 {
		panic(oob{})
	}
	qB = *(*int64)(unsafe.Add(a, uint64(bP)+8))
	ij = qB + cm
	goto hc
hd:
	dc = aZ
	goto he
hf:
	dd = aZ
	goto hg
hh:
	de = aZ
	goto hi
hj:
	df = aZ
	goto hk
hl:
	dg = aZ
	goto hm
hn:
	dh = aZ
	goto ho
hp:
	di = aZ
	goto hq
hr:
	dj = bm
	goto hs
hu:
	ik = gf + 8
	if ik == 0 {
		goto aM
	}
	gf = ik
	goto gB
f3:
	mb = 3
	if aC == mb {
		goto hy
	}
	mc = 2
hz:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(mc)
	m.G0 = i
	goto a
u:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(fu)
	m.G0 = i
	goto a
R:
	t0 = 2
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(t0)
	t1 = 0
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(t1)
	dy = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(dy) >= m.MaxMem || !guarded && uint64(dy)|(m.MemSize.Load()-uint64(dy+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dy)+16)) = 0
	*(*int32)(unsafe.Add(a, uint64(dy)+8)) = 8
	m.G0 = i
	goto a
fZ:
	lU = 3
	if aC == lU {
		goto hA
	}
	lV = 2
hB:
	fu = lV
	goto u
aJ:
	if fs != 0 {
		goto aU
	}
	if 18446462598732840959 < uint64(f-140737488354800) {
		goto aU
	}
	lO = 3
	if aC == lO {
		goto hC
	}
	lP = 2
hD:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lP)
	m.G0 = i
	goto a
fY:
	lM = 3
	if aC == lM {
		goto hE
	}
	lN = 2
hF:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lN)
	m.G0 = i
	goto a
hE:
	lN = lM
	goto hF
f1:
	qO = *(*int64)(unsafe.Add(a, uint64(C)+160))
	eQ = qO
	goto S
f0:
	qN = *(*int64)(unsafe.Add(a, uint64(C)+152))
	eQ = qN
	goto S
aU:
	if fs != 0 {
		goto hG
	}
	if 18446744073709551609 <= uint64(dm) {
		goto hH
	}
	if 18446462598732840959 < uint64(f-140737488354793) {
		O = dm
		goto aK
	}
	lS = 3
	if aC == lS {
		goto hI
	}
	lT = 2
hJ:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lT)
	m.G0 = i
	goto a
hC:
	lP = lO
	goto hD
hG:
	O = dm & 4294967295
	goto aK
hH:
	lQ = 3
	if aC == lQ {
		goto hK
	}
	lR = 2
hL:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lR)
	m.G0 = i
	goto a
hK:
	lR = lQ
	goto hL
hI:
	lT = lS
	goto hJ
hA:
	lV = lU
	goto hB
f2:
	if uint64(base.I64_extend_i32_u(lW)) < uint64(il) {
		goto hM
	}
hN:
	lX = 3
	if aC == lX {
		goto hO
	}
	lY = 2
hP:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(lY)
	m.G0 = i
	goto a
hM:
	if ft&4194304 != 0 {
		goto hQ
	}
	in = 65535
hR:
	if uint64(im) <= uint64(in) {
		goto f4
	}
	goto hN
hQ:
	in = 4294967295
	goto hR
hO:
	lY = lX
	goto hP
aL:
	bR = ao + dn<<4
	if guarded && uint64(bR) >= m.MaxMem || !guarded && uint64(bR)|(m.MemSize.Load()-uint64(bR+1808)) >= 1<<48 {
		panic(oob{})
	}
	qS = *(*int64)(unsafe.Add(a, uint64(bR)+1800))
	if qS == int64(uint64(O+7)>>12) {
		goto hS
	}
	iq = 48
	r = d + iq
	qU = m.G0
	D = qU - iq
	m.G0 = D
	ir = ao + 1800
	aO = ir + int64(uint64(O)>>8)&262128
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	is = *(*int64)(unsafe.Add(a, uint64(aO)))
	it = int64(uint64(O) >> 12)
	gi = O & 4095
	if uint64(gi) <= 4088 {
		goto hT
	}
	if it != is {
		goto hU
	}
	if !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+16)) >= 1<<48 {
		panic(oob{})
	}
	qZ = *(*int64)(unsafe.Add(a, uint64(aO)+8))
	a0 = qZ + O
hV:
	cn = O | 4095 + 1
	bS = ir + int64(uint64(cn)>>8)&262128
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	q0 = *(*int64)(unsafe.Add(a, uint64(bS)))
	if q0 == int64(uint64(cn)>>12) {
		goto hW
	}
	m.StepsLeft = b - 1
	Fn16485(m, D+32, ao, cn, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+42)) >= 1<<48 {
		panic(oob{})
	}
	l9 = int32(*(*uint16)(unsafe.Add(a, uint64(D)+40)))
	if l9 != 0 {
		goto hX
	}
	q2 = *(*int64)(unsafe.Add(a, uint64(D)+32))
	iu = q2
hY:
	tZ = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+8)) = uint16(tZ)
	bo = cn - O
	bp = iu - bo
	if 7 < uint64(bo) {
		goto hZ
	}
	dp = bp
h0:
	if guarded && uint64(dp+7) >= m.MaxMem || !guarded && uint64(dp+7)|(m.MemSize.Load()-uint64(dp+7+1)) >= 1<<48 {
		panic(oob{})
	}
	q3 = int64(*(*uint8)(unsafe.Add(a, uint64(dp+7))))
	if 6 < uint64(bo) {
		goto h1
	}
	dq = bp
h2:
	if guarded && uint64(dq+6) >= m.MaxMem || !guarded && uint64(dq+6)|(m.MemSize.Load()-uint64(dq+6+1)) >= 1<<48 {
		panic(oob{})
	}
	q4 = int64(*(*uint8)(unsafe.Add(a, uint64(dq+6))))
	if 5 < uint64(bo) {
		goto h3
	}
	dr = bp
h4:
	if guarded && uint64(dr+5) >= m.MaxMem || !guarded && uint64(dr+5)|(m.MemSize.Load()-uint64(dr+5+1)) >= 1<<48 {
		panic(oob{})
	}
	q5 = int64(*(*uint8)(unsafe.Add(a, uint64(dr+5))))
	if 4 < uint64(bo) {
		goto h5
	}
	ds = bp
h6:
	if guarded && uint64(ds+4) >= m.MaxMem || !guarded && uint64(ds+4)|(m.MemSize.Load()-uint64(ds+4+1)) >= 1<<48 {
		panic(oob{})
	}
	q6 = int64(*(*uint8)(unsafe.Add(a, uint64(ds+4))))
	if 3 < uint64(bo) {
		goto h7
	}
	dt = bp
h8:
	if guarded && uint64(dt+3) >= m.MaxMem || !guarded && uint64(dt+3)|(m.MemSize.Load()-uint64(dt+3+1)) >= 1<<48 {
		panic(oob{})
	}
	q7 = int64(*(*uint8)(unsafe.Add(a, uint64(dt+3))))
	if 2 < uint64(bo) {
		goto h9
	}
	du = bp
ia:
	if guarded && uint64(du+2) >= m.MaxMem || !guarded && uint64(du+2)|(m.MemSize.Load()-uint64(du+2+1)) >= 1<<48 {
		panic(oob{})
	}
	q8 = int64(*(*uint8)(unsafe.Add(a, uint64(du+2))))
	if 1 < uint64(bo) {
		goto ib
	}
	dv = bp
ic:
	if guarded && uint64(dv+1) >= m.MaxMem || !guarded && uint64(dv+1)|(m.MemSize.Load()-uint64(dv+1+1)) >= 1<<48 {
		panic(oob{})
	}
	q9 = int64(*(*uint8)(unsafe.Add(a, uint64(dv+1))))
	if O == cn {
		goto id
	}
	dw = a0
ie:
	if guarded && uint64(dw) >= m.MaxMem || !guarded && uint64(dw)|(m.MemSize.Load()-uint64(dw+1)) >= 1<<48 {
		panic(oob{})
	}
	ra = int64(*(*uint8)(unsafe.Add(a, uint64(dw))))
	*(*int64)(unsafe.Add(a, uint64(r))) = q3<<56 | q4<<48 | q5<<40 | q6<<32 | q7<<24 | q8<<16 | q9<<8 | ra
v:
	m.G0 = D + 48
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+58)) >= 1<<48 {
		panic(oob{})
	}
	ma = int32(*(*uint16)(unsafe.Add(a, uint64(d)+56)))
	if ma != 0 {
		fu = ma
		goto u
	}
	dx = d + 48
ig:
	if guarded && uint64(dx) >= m.MaxMem || !guarded && uint64(dx)|(m.MemSize.Load()-uint64(dx+8)) >= 1<<48 {
		panic(oob{})
	}
	rb = *(*int64)(unsafe.Add(a, uint64(dx)))
	if rb == 0 {
		goto aM
	}
	goto R
f5:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, ao, O, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	lZ = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if lZ != 0 {
		fu = lZ
		goto u
	}
	tW = *(*int32)(unsafe.Add(a, uint64(C)+180))
	l4 = tW
	goto f6
f7:
	bQ = ip & 4294967295
	goto f8
f9:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, ao, bQ, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	l5 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if l5 != 0 {
		fu = l5
		goto u
	}
	goto ga
hS:
	if !guarded && uint64(bR+1800)|(m.MemSize.Load()-uint64(bR+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	qT = *(*int64)(unsafe.Add(a, uint64(bR+1800)+8))
	dx = qT + O
	goto ig
hX:
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+8)) = uint16(l9)
	goto v
ih:
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+8)) = uint16(l6)
	goto v
hT:
	if it == is {
		goto ii
	}
	m.StepsLeft = b - 1
	Fn16485(m, D, ao, O, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+10)) >= 1<<48 {
		panic(oob{})
	}
	l6 = int32(*(*uint16)(unsafe.Add(a, uint64(D)+8)))
	if l6 != 0 {
		goto ih
	}
	qW = *(*int64)(unsafe.Add(a, uint64(D)))
	do = qW + gi
ij:
	tY = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(r)+8)) = uint16(tY)
	if guarded && uint64(do) >= m.MaxMem || !guarded && uint64(do)|(m.MemSize.Load()-uint64(do+8)) >= 1<<48 {
		panic(oob{})
	}
	qX = *(*int64)(unsafe.Add(a, uint64(do)))
	*(*int64)(unsafe.Add(a, uint64(r))) = qX
	goto v
ii:
	if !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+16)) >= 1<<48 {
		panic(oob{})
	}
	qV = *(*int64)(unsafe.Add(a, uint64(aO)+8))
	do = qV + O
	goto ij
hU:
	l7 = 0
	m.StepsLeft = b - 1
	Fn16485(m, D+16, ao, O, l7)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+26)) >= 1<<48 {
		panic(oob{})
	}
	l8 = int32(*(*uint16)(unsafe.Add(a, uint64(D)+24)))
	if l8 != l7 {
		if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(r)+8)) = uint16(l8)
		goto v
	}
	qY = *(*int64)(unsafe.Add(a, uint64(D)+16))
	a0 = qY + gi
	goto hV
hW:
	if !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+16)) >= 1<<48 {
		panic(oob{})
	}
	q1 = *(*int64)(unsafe.Add(a, uint64(bS)+8))
	iu = q1 + cn
	goto hY
hZ:
	dp = a0
	goto h0
h1:
	dq = a0
	goto h2
h3:
	dr = a0
	goto h4
h5:
	ds = a0
	goto h6
h7:
	dt = a0
	goto h8
h9:
	du = a0
	goto ia
ib:
	dv = a0
	goto ic
id:
	dw = bp
	goto ie
hy:
	mc = mb
	goto hz
gz:
	me = md
	goto gA
ge:
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1096)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+1088)) = Y
	*(*int64)(unsafe.Add(a, uint64(d)+1080)) = pz
	*(*int64)(unsafe.Add(a, uint64(d)+1072)) = d - -64
	m.StepsLeft = b - 1
	mf = Fn16637(m, d+1072, f, gI)
	a = m.M
	b = m.StepsLeft
	if mf&65535 == 0 {
		goto aN
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(mf)
	m.G0 = i
	goto a
gq:
	m5 = 3
	if aD == m5 {
		goto ik
	}
	m6 = 2
il:
	aF = m6
	goto f
w:
	uf = *(*int32)(unsafe.Add(a, uint64(l)+180))
	if uf != 0 {
		goto im
	}
	eW = 16
in:
	if eV != 0 {
		goto io
	}
	if co&2 == 0 {
		goto aV
	}
	if guarded {
		if uint64(d - -64)+456 >= m.MaxMem {
			panic(oob{})
		}
	}
	iG = eW
	g = d - -64
ip:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = 0
	if !guarded && uint64(g+456)|(m.MemSize.Load()-uint64(g+456+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+456))) = T
	if guarded && uint64(g+448) >= m.MaxMem || !guarded && uint64(g+448)|(m.MemSize.Load()-uint64(g+448+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+448))) = T
	if !guarded && uint64(g+480)|(m.MemSize.Load()-uint64(g+480+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+480))) = T
	if !guarded && uint64(g+488)|(m.MemSize.Load()-uint64(g+488+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+488))) = T
	if !guarded && uint64(g+512)|(m.MemSize.Load()-uint64(g+512+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+512))) = T
	if !guarded && uint64(g+520)|(m.MemSize.Load()-uint64(g+520+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+520))) = T
	if !guarded && uint64(g+544)|(m.MemSize.Load()-uint64(g+544+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+544))) = T
	if !guarded && uint64(g+552)|(m.MemSize.Load()-uint64(g+552+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+552))) = T
	if !guarded && uint64(g+576)|(m.MemSize.Load()-uint64(g+576+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+576))) = T
	if !guarded && uint64(g+584)|(m.MemSize.Load()-uint64(g+584+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+584))) = T
	if !guarded && uint64(g+608)|(m.MemSize.Load()-uint64(g+608+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+608))) = T
	if !guarded && uint64(g+616)|(m.MemSize.Load()-uint64(g+616+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+616))) = T
	if !guarded && uint64(g+640)|(m.MemSize.Load()-uint64(g+640+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+640))) = T
	if !guarded && uint64(g+648)|(m.MemSize.Load()-uint64(g+648+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+648))) = T
	if !guarded && uint64(g+680)|(m.MemSize.Load()-uint64(g+680+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+680))) = T
	*(*int64)(unsafe.Add(a, uint64(g+672))) = T
	iH = iG - 8
	if iH != T {
		iG = iH
		g = g + 256
		goto ip
	}
aV:
	if co&4 == 0 {
		goto aW
	}
	if eL&4 != 0 {
		goto iq
	}
	if guarded {
		if uint64(d - -64)+472 >= m.MaxMem {
			panic(oob{})
		}
	}
	h = d - -64
	iX = eW
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = 0
	if !guarded && uint64(h+472)|(m.MemSize.Load()-uint64(h+472+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+472))) = U
	if guarded && uint64(h+464) >= m.MaxMem || !guarded && uint64(h+464)|(m.MemSize.Load()-uint64(h+464+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+464))) = U
	if !guarded && uint64(h+496)|(m.MemSize.Load()-uint64(h+496+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+496))) = U
	if !guarded && uint64(h+504)|(m.MemSize.Load()-uint64(h+504+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+504))) = U
	if !guarded && uint64(h+528)|(m.MemSize.Load()-uint64(h+528+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+528))) = U
	if !guarded && uint64(h+536)|(m.MemSize.Load()-uint64(h+536+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+536))) = U
	if !guarded && uint64(h+560)|(m.MemSize.Load()-uint64(h+560+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+560))) = U
	if !guarded && uint64(h+568)|(m.MemSize.Load()-uint64(h+568+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+568))) = U
	if !guarded && uint64(h+592)|(m.MemSize.Load()-uint64(h+592+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+592))) = U
	if !guarded && uint64(h+600)|(m.MemSize.Load()-uint64(h+600+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+600))) = U
	if !guarded && uint64(h+624)|(m.MemSize.Load()-uint64(h+624+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+624))) = U
	if !guarded && uint64(h+632)|(m.MemSize.Load()-uint64(h+632+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+632))) = U
	if !guarded && uint64(h+656)|(m.MemSize.Load()-uint64(h+656+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+656))) = U
	if !guarded && uint64(h+664)|(m.MemSize.Load()-uint64(h+664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+664))) = U
	if !guarded && uint64(h+696)|(m.MemSize.Load()-uint64(h+696+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+696))) = U
	*(*int64)(unsafe.Add(a, uint64(h+688))) = U
	iY = iX - 8
	if iY != U {
		h = h + 256
		iX = iY
		goto ir
	}
aW:
	base.MemoryCopy64(m, l, d - -64, int64(992))
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	ul = *(*int32)(unsafe.Add(a, _consts[4]))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e))) = ul
	m.G0 = i
	goto a
gl:
	mp = 3
	if aD == mp {
		goto is
	}
	mq = 2
it:
	aF = mq
	goto f
aX:
	if fw != 0 {
		goto iu
	}
	if 18446744073709551613 <= uint64(dz) {
		goto iv
	}
	if 18446462598732840959 < uint64(f-140737488355301) {
		P = dz
		goto aO
	}
	mn = 3
	if aD == mn {
		goto iw
	}
	mo = 2
ix:
	aF = mo
	goto f
aY:
	if 0 <= ck {
		eV = eR
		goto w
	}
	if co&2 == 0 {
		eV = eR
		goto w
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+352)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+348)) = 8064
	eV = eR
	goto w
gf:
	eR = gj & 2
	if eR == 0 {
		goto aY
	}
	if 0 <= ck {
		goto aY
	}
	goto gg
gh:
	mg = fw
	goto gi
gj:
	if fw != 0 {
		goto aX
	}
	if 18446462598732840959 < uint64(f-140737488355304) {
		goto aX
	}
	mh = 3
	if aD == mh {
		goto iy
	}
	mi = 2
iz:
	aF = mi
	goto f
iy:
	mi = mh
	goto iz
gk:
	mj = 3
	if aD == mj {
		goto iA
	}
	mk = 2
iB:
	aF = mk
	goto f
iA:
	mk = mj
	goto iB
gn:
	rd = *(*int64)(unsafe.Add(a, uint64(E)+160))
	eS = rd
	goto T
gm:
	rc = *(*int64)(unsafe.Add(a, uint64(E)+152))
	eS = rc
	goto T
iu:
	P = dz & 4294967295
	goto aO
iv:
	ml = 3
	if aD == ml {
		goto iC
	}
	mm = 2
iD:
	aF = mm
	goto f
iC:
	mm = ml
	goto iD
iw:
	mo = mn
	goto ix
is:
	mq = mp
	goto it
gp:
	if uint64(base.I64_extend_i32_u(mr)) < uint64(ix) {
		goto iE
	}
iF:
	ms = 3
	if aD == ms {
		goto iG
	}
	mt = 2
iH:
	aF = mt
	goto f
iE:
	if fx&4194304 != 0 {
		goto iI
	}
	iz = 65535
iJ:
	if uint64(iy) <= uint64(iz) {
		goto gr
	}
	goto iF
iI:
	iz = 4294967295
	goto iJ
iG:
	mt = ms
	goto iH
aP:
	bU = aq + dA<<4
	if guarded && uint64(bU) >= m.MaxMem || !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+1808)) >= 1<<48 {
		panic(oob{})
	}
	rh = *(*int64)(unsafe.Add(a, uint64(bU)+1800))
	if rh == int64(uint64(P+3)>>12) {
		goto iK
	}
	s = d + 1096
	rj = m.G0
	F = rj - 48
	m.G0 = F
	iC = aq + 1800
	aP = iC + int64(uint64(P)>>8)&262128
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	iD = *(*int64)(unsafe.Add(a, uint64(aP)))
	iE = int64(uint64(P) >> 12)
	gk = P & 4095
	if uint64(gk) <= 4092 {
		goto iL
	}
	if iD != iE {
		goto iM
	}
	if !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+16)) >= 1<<48 {
		panic(oob{})
	}
	rn = *(*int64)(unsafe.Add(a, uint64(aP)+8))
	dC = rn + P
iN:
	cp = P | 4095 + 1
	bV = iC + int64(uint64(cp)>>8)&262128
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	ro = *(*int64)(unsafe.Add(a, uint64(bV)))
	if ro == int64(uint64(cp)>>12) {
		goto iO
	}
	m.StepsLeft = b - 1
	Fn16485(m, F+32, aq, cp, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+42)) >= 1<<48 {
		panic(oob{})
	}
	mA = int32(*(*uint16)(unsafe.Add(a, uint64(F)+40)))
	if mA != 0 {
		goto iP
	}
	rq = *(*int64)(unsafe.Add(a, uint64(F)+32))
	iF = rq
iQ:
	t8 = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+4)) = uint16(t8)
	eT = cp - P
	eU = iF - eT
	if 3 < uint64(eT) {
		goto iR
	}
	dD = eU
iS:
	if guarded && uint64(dD+3) >= m.MaxMem || !guarded && uint64(dD+3)|(m.MemSize.Load()-uint64(dD+3+1)) >= 1<<48 {
		panic(oob{})
	}
	t9 = int32(*(*uint8)(unsafe.Add(a, uint64(dD+3))))
	if 2 < uint64(eT) {
		goto iT
	}
	dE = eU
iU:
	if guarded && uint64(dE+2) >= m.MaxMem || !guarded && uint64(dE+2)|(m.MemSize.Load()-uint64(dE+2+1)) >= 1<<48 {
		panic(oob{})
	}
	ua = int32(*(*uint8)(unsafe.Add(a, uint64(dE+2))))
	if 1 < uint64(eT) {
		goto iV
	}
	dF = eU
iW:
	if guarded && uint64(dF+1) >= m.MaxMem || !guarded && uint64(dF+1)|(m.MemSize.Load()-uint64(dF+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint64(dF+1))))
	if P == cp {
		goto iX
	}
	dG = dC
iY:
	if guarded && uint64(dG) >= m.MaxMem || !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+1)) >= 1<<48 {
		panic(oob{})
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint64(dG))))
	*(*int32)(unsafe.Add(a, uint64(s))) = t9<<24 | ua<<16 | ub<<8 | uc
x:
	m.G0 = F + 48
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1102)) >= 1<<48 {
		panic(oob{})
	}
	mB = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1100)))
	if mB != 0 {
		aF = mB
		goto f
	}
	dH = d + 1096
iZ:
	if guarded && uint64(dH) >= m.MaxMem || !guarded && uint64(dH)|(m.MemSize.Load()-uint64(dH+4)) >= 1<<48 {
		panic(oob{})
	}
	mC = *(*int32)(unsafe.Add(a, uint64(dH)))
	if 65536 <= uint32(mC) {
		goto i0
	}
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+352)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(d)+348)) = mC
	eV = gj & 2
	goto w
gs:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, aq, P, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	mu = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if mu != 0 {
		aF = mu
		goto f
	}
	t5 = *(*int32)(unsafe.Add(a, uint64(E)+180))
	mv = t5
	goto gt
gu:
	bT = iB & 4294967295
	goto gv
gw:
	m.StepsLeft = b - 1
	Fn16485(m, d+1136, aq, bT, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1146)) >= 1<<48 {
		panic(oob{})
	}
	mw = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1144)))
	if mw != 0 {
		aF = mw
		goto f
	}
	goto gx
iK:
	if !guarded && uint64(bU+1800)|(m.MemSize.Load()-uint64(bU+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	ri = *(*int64)(unsafe.Add(a, uint64(bU+1800)+8))
	dH = ri + P
	goto iZ
iP:
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+4)) = uint16(mA)
	goto x
i1:
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+4)) = uint16(mx)
	goto x
iL:
	if iD == iE {
		goto i2
	}
	m.StepsLeft = b - 1
	Fn16485(m, F, aq, P, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+10)) >= 1<<48 {
		panic(oob{})
	}
	mx = int32(*(*uint16)(unsafe.Add(a, uint64(F)+8)))
	if mx != 0 {
		goto i1
	}
	rl = *(*int64)(unsafe.Add(a, uint64(F)))
	dB = rl + gk
i3:
	t6 = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(s)+4)) = uint16(t6)
	if guarded && uint64(dB) >= m.MaxMem || !guarded && uint64(dB)|(m.MemSize.Load()-uint64(dB+4)) >= 1<<48 {
		panic(oob{})
	}
	t7 = *(*int32)(unsafe.Add(a, uint64(dB)))
	*(*int32)(unsafe.Add(a, uint64(s))) = t7
	goto x
i2:
	if !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+16)) >= 1<<48 {
		panic(oob{})
	}
	rk = *(*int64)(unsafe.Add(a, uint64(aP)+8))
	dB = rk + P
	goto i3
iM:
	my = 0
	m.StepsLeft = b - 1
	Fn16485(m, F+16, aq, P, my)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+26)) >= 1<<48 {
		panic(oob{})
	}
	mz = int32(*(*uint16)(unsafe.Add(a, uint64(F)+24)))
	if mz != my {
		if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+6)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(s)+4)) = uint16(mz)
		goto x
	}
	rm = *(*int64)(unsafe.Add(a, uint64(F)+16))
	dC = rm + gk
	goto iN
iO:
	if !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+16)) >= 1<<48 {
		panic(oob{})
	}
	rp = *(*int64)(unsafe.Add(a, uint64(bV)+8))
	iF = rp + cp
	goto iQ
iR:
	dD = dC
	goto iS
iT:
	dE = dC
	goto iU
iV:
	dF = dC
	goto iW
iX:
	dG = eU
	goto iY
i0:
	ud = 2
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(ud)
	ue = 0
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(ue)
	dI = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(dI) >= m.MaxMem || !guarded && uint64(dI)|(m.MemSize.Load()-uint64(dI+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dI)+16)) = 0
	*(*int32)(unsafe.Add(a, uint64(dI)+8)) = 8
	m.G0 = i
	goto a
im:
	eW = 8
	goto in
i4:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(mD)
	m.G0 = i
	goto a
io:
	m.StepsLeft = b - 1
	mD = Fn16638(m, d - -64, Y, f)
	a = m.M
	b = m.StepsLeft
	if mD&65535 != 0 {
		goto i4
	}
	goto aV
iq:
	iI = eW
	aQ = d + 536
	br = f + 576
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = *(*int64)(unsafe.Add(a, uint64(l1)))
	if guarded && uint64(bs) >= m.MaxMem || !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+184)) >= 1<<48 {
		panic(oob{})
	}
	fy = *(*int32)(unsafe.Add(a, uint64(bs)+180))
	ae = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	if guarded && uint64(ae+9419456) >= m.MaxMem || !guarded && uint64(ae+9419456)|(m.MemSize.Load()-uint64(ae+9419456+1)) >= 1<<48 {
		panic(oob{})
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint64(ae+9419456))))
	if aE != 0 {
		goto i6
	}
	mE = 0
i7:
	if mE == 0 {
		goto i8
	}
	cq = bs + base.I64_extend_i32_u(aE-1)&255<<2
	if guarded && uint64(cq) >= m.MaxMem || !guarded && uint64(cq)|(m.MemSize.Load()-uint64(cq+264)) >= 1<<48 {
		panic(oob{})
	}
	fz = *(*int32)(unsafe.Add(a, uint64(cq)+260))
	if fz&32768 == 0 {
		goto i9
	}
	if fz&2560 == 2048 {
		goto ja
	}
	switch aE - 5 {
	case 0:
		goto jb
	case 1:
		goto jc
	default:
	}
	if 4 < uint32(aE) {
		eX = 0
		goto W
	}
	rt = int64(*(*uint32)(unsafe.Add(a, uint64(cq)+220)))
	eX = rt
W:
	iJ = (br - eX) & 4294967295
	iK = iJ + 15
	mP = *(*int32)(unsafe.Add(a, uint64(cq)+236))
	if fz&3072 == 1024 {
		goto jd
	}
	if uint64(base.I64_extend_i32_u(mP)) < uint64(iK) {
		goto je
	}
aZ:
	X = br & 4294967295
jf:
	iM = ae + 1800
	bW = iM + int64(uint64(X)>>8)&262128
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+8)) >= 1<<48 {
		panic(oob{})
	}
	ru = *(*int64)(unsafe.Add(a, uint64(bW)))
	if ru != int64(uint64(X+7)>>12) {
		goto jg
	}
	if !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+16)) >= 1<<48 {
		panic(oob{})
	}
	rM = *(*int64)(unsafe.Add(a, uint64(bW)+8))
	mX = fy
	dS = rM + X
jh:
	if guarded && uint64(dS) >= m.MaxMem || !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+8)) >= 1<<48 {
		panic(oob{})
	}
	rN = *(*int64)(unsafe.Add(a, uint64(dS)))
	iR = X + 8
	if mX != 0 {
		goto ji
	}
	Z = iR
jj:
	bY = iM + int64(uint64(Z)>>8)&262128
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+8)) >= 1<<48 {
		panic(oob{})
	}
	rO = *(*int64)(unsafe.Add(a, uint64(bY)))
	if rO != int64(uint64(Z+7)>>12) {
		goto jk
	}
	if !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+16)) >= 1<<48 {
		panic(oob{})
	}
	r6 = *(*int64)(unsafe.Add(a, uint64(bY)+8))
	d2 = r6 + Z
jl:
	if guarded && uint64(d2) >= m.MaxMem || !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+8)) >= 1<<48 {
		panic(oob{})
	}
	r7 = *(*int64)(unsafe.Add(a, uint64(d2)))
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ))) = r7
	if guarded && uint64(aQ-8) >= m.MaxMem || !guarded && uint64(aQ-8)|(m.MemSize.Load()-uint64(aQ-8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ-8))) = rN
	iW = iI - 1
	if iW != 0 {
		iI = iW
		aQ = aQ + 32
		br = br + 16
		goto i5
	}
	goto aW
g:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(a7)
	m.G0 = i
	goto a
je:
	m3 = 3
	if aE == m3 {
		goto jm
	}
	m4 = 2
jn:
	a7 = m4
	goto g
ja:
	mN = 3
	if aE == mN {
		goto jo
	}
	mO = 2
jp:
	a7 = mO
	goto g
a0:
	if fy != 0 {
		goto aZ
	}
	if 18446744073709551601 <= uint64(br) {
		goto jq
	}
	if 18446462598732840959 < uint64(br-140737488355313) {
		X = br
		goto jf
	}
	mL = 3
	if aE == mL {
		goto jr
	}
	mM = 2
js:
	a7 = mM
	goto g
i6:
	mE = fy
	goto i7
i8:
	if fy != 0 {
		goto a0
	}
	if 18446462598732840959 < uint64(br-140737488355328) {
		goto a0
	}
	mF = 3
	if aE == mF {
		goto jt
	}
	mG = 2
ju:
	a7 = mG
	goto g
jt:
	mG = mF
	goto ju
i9:
	mH = 3
	if aE == mH {
		goto jv
	}
	mI = 2
jw:
	a7 = mI
	goto g
jv:
	mI = mH
	goto jw
jc:
	rs = *(*int64)(unsafe.Add(a, uint64(bs)+160))
	eX = rs
	goto W
jb:
	rr = *(*int64)(unsafe.Add(a, uint64(bs)+152))
	eX = rr
	goto W
jq:
	mJ = 3
	if aE == mJ {
		goto jx
	}
	mK = 2
jy:
	a7 = mK
	goto g
jx:
	mK = mJ
	goto jy
jr:
	mM = mL
	goto js
jo:
	mO = mN
	goto jp
jd:
	if uint64(base.I64_extend_i32_u(mP)) < uint64(iJ) {
		goto jz
	}
jA:
	mQ = 3
	if aE == mQ {
		goto jB
	}
	mR = 2
jC:
	a7 = mR
	goto g
jz:
	if fz&4194304 != 0 {
		goto jD
	}
	iL = 65535
jE:
	if uint64(iK) <= uint64(iL) {
		goto aZ
	}
	goto jA
jD:
	iL = 4294967295
	goto jE
jB:
	mR = mQ
	goto jC
jg:
	t = d + 1104
	rv = m.G0
	G = rv - 48
	m.G0 = G
	iN = ae + 1800
	aR = iN + int64(uint64(X)>>8)&262128
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	iO = *(*int64)(unsafe.Add(a, uint64(aR)))
	iP = int64(uint64(X) >> 12)
	gl = X & 4095
	if uint64(gl) <= 4088 {
		goto jF
	}
	if iP != iO {
		goto jG
	}
	if !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+16)) >= 1<<48 {
		panic(oob{})
	}
	rA = *(*int64)(unsafe.Add(a, uint64(aR)+8))
	a1 = rA + X
jH:
	cr = X | 4095 + 1
	bX = iN + int64(uint64(cr)>>8)&262128
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	rB = *(*int64)(unsafe.Add(a, uint64(bX)))
	if rB == int64(uint64(cr)>>12) {
		goto jI
	}
	m.StepsLeft = b - 1
	Fn16485(m, G+32, ae, cr, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+42)) >= 1<<48 {
		panic(oob{})
	}
	mV = int32(*(*uint16)(unsafe.Add(a, uint64(G)+40)))
	if mV != 0 {
		goto jJ
	}
	rD = *(*int64)(unsafe.Add(a, uint64(G)+32))
	iQ = rD
jK:
	uh = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(uh)
	bt = cr - X
	bu = iQ - bt
	if 7 < uint64(bt) {
		goto jL
	}
	dK = bu
jM:
	if guarded && uint64(dK+7) >= m.MaxMem || !guarded && uint64(dK+7)|(m.MemSize.Load()-uint64(dK+7+1)) >= 1<<48 {
		panic(oob{})
	}
	rE = int64(*(*uint8)(unsafe.Add(a, uint64(dK+7))))
	if 6 < uint64(bt) {
		goto jN
	}
	dL = bu
jO:
	if guarded && uint64(dL+6) >= m.MaxMem || !guarded && uint64(dL+6)|(m.MemSize.Load()-uint64(dL+6+1)) >= 1<<48 {
		panic(oob{})
	}
	rF = int64(*(*uint8)(unsafe.Add(a, uint64(dL+6))))
	if 5 < uint64(bt) {
		goto jP
	}
	dM = bu
jQ:
	if guarded && uint64(dM+5) >= m.MaxMem || !guarded && uint64(dM+5)|(m.MemSize.Load()-uint64(dM+5+1)) >= 1<<48 {
		panic(oob{})
	}
	rG = int64(*(*uint8)(unsafe.Add(a, uint64(dM+5))))
	if 4 < uint64(bt) {
		goto jR
	}
	dN = bu
jS:
	if guarded && uint64(dN+4) >= m.MaxMem || !guarded && uint64(dN+4)|(m.MemSize.Load()-uint64(dN+4+1)) >= 1<<48 {
		panic(oob{})
	}
	rH = int64(*(*uint8)(unsafe.Add(a, uint64(dN+4))))
	if 3 < uint64(bt) {
		goto jT
	}
	dO = bu
jU:
	if guarded && uint64(dO+3) >= m.MaxMem || !guarded && uint64(dO+3)|(m.MemSize.Load()-uint64(dO+3+1)) >= 1<<48 {
		panic(oob{})
	}
	rI = int64(*(*uint8)(unsafe.Add(a, uint64(dO+3))))
	if 2 < uint64(bt) {
		goto jV
	}
	dP = bu
jW:
	if guarded && uint64(dP+2) >= m.MaxMem || !guarded && uint64(dP+2)|(m.MemSize.Load()-uint64(dP+2+1)) >= 1<<48 {
		panic(oob{})
	}
	rJ = int64(*(*uint8)(unsafe.Add(a, uint64(dP+2))))
	if 1 < uint64(bt) {
		goto jX
	}
	dQ = bu
jY:
	if guarded && uint64(dQ+1) >= m.MaxMem || !guarded && uint64(dQ+1)|(m.MemSize.Load()-uint64(dQ+1+1)) >= 1<<48 {
		panic(oob{})
	}
	rK = int64(*(*uint8)(unsafe.Add(a, uint64(dQ+1))))
	if X == cr {
		goto jZ
	}
	dR = a1
j0:
	if guarded && uint64(dR) >= m.MaxMem || !guarded && uint64(dR)|(m.MemSize.Load()-uint64(dR+1)) >= 1<<48 {
		panic(oob{})
	}
	rL = int64(*(*uint8)(unsafe.Add(a, uint64(dR))))
	*(*int64)(unsafe.Add(a, uint64(t))) = rE<<56 | rF<<48 | rG<<40 | rH<<32 | rI<<24 | rJ<<16 | rK<<8 | rL
y:
	m.G0 = G + 48
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1114)) >= 1<<48 {
		panic(oob{})
	}
	mW = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1112)))
	if mW != 0 {
		a7 = mW
		goto g
	}
	ui = *(*int32)(unsafe.Add(a, uint64(bs)+180))
	mX = ui
	dS = d + 1104
	goto jh
jJ:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(mV)
	goto y
j1:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(mS)
	goto y
jF:
	if iP == iO {
		goto j2
	}
	m.StepsLeft = b - 1
	Fn16485(m, G, ae, X, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+10)) >= 1<<48 {
		panic(oob{})
	}
	mS = int32(*(*uint16)(unsafe.Add(a, uint64(G)+8)))
	if mS != 0 {
		goto j1
	}
	rx = *(*int64)(unsafe.Add(a, uint64(G)))
	dJ = rx + gl
j3:
	ug = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(ug)
	if guarded && uint64(dJ) >= m.MaxMem || !guarded && uint64(dJ)|(m.MemSize.Load()-uint64(dJ+8)) >= 1<<48 {
		panic(oob{})
	}
	ry = *(*int64)(unsafe.Add(a, uint64(dJ)))
	*(*int64)(unsafe.Add(a, uint64(t))) = ry
	goto y
j2:
	if !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+16)) >= 1<<48 {
		panic(oob{})
	}
	rw = *(*int64)(unsafe.Add(a, uint64(aR)+8))
	dJ = rw + X
	goto j3
jG:
	mT = 0
	m.StepsLeft = b - 1
	Fn16485(m, G+16, ae, X, mT)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+26)) >= 1<<48 {
		panic(oob{})
	}
	mU = int32(*(*uint16)(unsafe.Add(a, uint64(G)+24)))
	if mU != mT {
		if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(mU)
		goto y
	}
	rz = *(*int64)(unsafe.Add(a, uint64(G)+16))
	a1 = rz + gl
	goto jH
jI:
	if !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+16)) >= 1<<48 {
		panic(oob{})
	}
	rC = *(*int64)(unsafe.Add(a, uint64(bX)+8))
	iQ = rC + cr
	goto jK
jL:
	dK = a1
	goto jM
jN:
	dL = a1
	goto jO
jP:
	dM = a1
	goto jQ
jR:
	dN = a1
	goto jS
jT:
	dO = a1
	goto jU
jV:
	dP = a1
	goto jW
jX:
	dQ = a1
	goto jY
jZ:
	dR = bu
	goto j0
ji:
	Z = iR & 4294967295
	goto jj
jk:
	u = d + 1120
	rP = m.G0
	H = rP - 48
	m.G0 = H
	iS = ae + 1800
	aS = iS + int64(uint64(Z)>>8)&262128
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	iT = *(*int64)(unsafe.Add(a, uint64(aS)))
	iU = int64(uint64(Z) >> 12)
	gm = Z & 4095
	if uint64(gm) <= 4088 {
		goto j4
	}
	if iU != iT {
		goto j5
	}
	if !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+16)) >= 1<<48 {
		panic(oob{})
	}
	rU = *(*int64)(unsafe.Add(a, uint64(aS)+8))
	a2 = rU + Z
j6:
	cs = Z | 4095 + 1
	bZ = iS + int64(uint64(cs)>>8)&262128
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	rV = *(*int64)(unsafe.Add(a, uint64(bZ)))
	if rV == int64(uint64(cs)>>12) {
		goto j7
	}
	m.StepsLeft = b - 1
	Fn16485(m, H+32, ae, cs, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+42)) >= 1<<48 {
		panic(oob{})
	}
	m1 = int32(*(*uint16)(unsafe.Add(a, uint64(H)+40)))
	if m1 != 0 {
		goto j8
	}
	rX = *(*int64)(unsafe.Add(a, uint64(H)+32))
	iV = rX
j9:
	uk = 0
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(u)+8)) = uint16(uk)
	bv = cs - Z
	bw = iV - bv
	if 7 < uint64(bv) {
		goto ka
	}
	dU = bw
kb:
	if guarded && uint64(dU+7) >= m.MaxMem || !guarded && uint64(dU+7)|(m.MemSize.Load()-uint64(dU+7+1)) >= 1<<48 {
		panic(oob{})
	}
	rY = int64(*(*uint8)(unsafe.Add(a, uint64(dU+7))))
	if 6 < uint64(bv) {
		goto kc
	}
	dV = bw
kd:
	if guarded && uint64(dV+6) >= m.MaxMem || !guarded && uint64(dV+6)|(m.MemSize.Load()-uint64(dV+6+1)) >= 1<<48 {
		panic(oob{})
	}
	rZ = int64(*(*uint8)(unsafe.Add(a, uint64(dV+6))))
	if 5 < uint64(bv) {
		goto ke
	}
	dW = bw
kf:
	if guarded && uint64(dW+5) >= m.MaxMem || !guarded && uint64(dW+5)|(m.MemSize.Load()-uint64(dW+5+1)) >= 1<<48 {
		panic(oob{})
	}
	r0 = int64(*(*uint8)(unsafe.Add(a, uint64(dW+5))))
	if 4 < uint64(bv) {
		goto kg
	}
	dX = bw
kh:
	if guarded && uint64(dX+4) >= m.MaxMem || !guarded && uint64(dX+4)|(m.MemSize.Load()-uint64(dX+4+1)) >= 1<<48 {
		panic(oob{})
	}
	r1 = int64(*(*uint8)(unsafe.Add(a, uint64(dX+4))))
	if 3 < uint64(bv) {
		goto ki
	}
	dY = bw
kj:
	if guarded && uint64(dY+3) >= m.MaxMem || !guarded && uint64(dY+3)|(m.MemSize.Load()-uint64(dY+3+1)) >= 1<<48 {
		panic(oob{})
	}
	r2 = int64(*(*uint8)(unsafe.Add(a, uint64(dY+3))))
	if 2 < uint64(bv) {
		goto kk
	}
	dZ = bw
kl:
	if guarded && uint64(dZ+2) >= m.MaxMem || !guarded && uint64(dZ+2)|(m.MemSize.Load()-uint64(dZ+2+1)) >= 1<<48 {
		panic(oob{})
	}
	r3 = int64(*(*uint8)(unsafe.Add(a, uint64(dZ+2))))
	if 1 < uint64(bv) {
		goto km
	}
	d0 = bw
kn:
	if guarded && uint64(d0+1) >= m.MaxMem || !guarded && uint64(d0+1)|(m.MemSize.Load()-uint64(d0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	r4 = int64(*(*uint8)(unsafe.Add(a, uint64(d0+1))))
	if Z == cs {
		goto ko
	}
	d1 = a2
kp:
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+1)) >= 1<<48 {
		panic(oob{})
	}
	r5 = int64(*(*uint8)(unsafe.Add(a, uint64(d1))))
	*(*int64)(unsafe.Add(a, uint64(u))) = rY<<56 | rZ<<48 | r0<<40 | r1<<32 | r2<<24 | r3<<16 | r4<<8 | r5
z:
	m.G0 = H + 48
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+1130)) >= 1<<48 {
		panic(oob{})
	}
	m2 = int32(*(*uint16)(unsafe.Add(a, uint64(d)+1128)))
	if m2 != 0 {
		a7 = m2
		goto g
	}
	d2 = d + 1120
	goto jl
j8:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(u)+8)) = uint16(m1)
	goto z
kq:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(u)+8)) = uint16(mY)
	goto z
j4:
	if iU == iT {
		goto kr
	}
	m.StepsLeft = b - 1
	Fn16485(m, H, ae, Z, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+10)) >= 1<<48 {
		panic(oob{})
	}
	mY = int32(*(*uint16)(unsafe.Add(a, uint64(H)+8)))
	if mY != 0 {
		goto kq
	}
	rR = *(*int64)(unsafe.Add(a, uint64(H)))
	dT = rR + gm
ks:
	uj = 0
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+10)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(u)+8)) = uint16(uj)
	if guarded && uint64(dT) >= m.MaxMem || !guarded && uint64(dT)|(m.MemSize.Load()-uint64(dT+8)) >= 1<<48 {
		panic(oob{})
	}
	rS = *(*int64)(unsafe.Add(a, uint64(dT)))
	*(*int64)(unsafe.Add(a, uint64(u))) = rS
	goto z
kr:
	if !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+16)) >= 1<<48 {
		panic(oob{})
	}
	rQ = *(*int64)(unsafe.Add(a, uint64(aS)+8))
	dT = rQ + Z
	goto ks
j5:
	mZ = 0
	m.StepsLeft = b - 1
	Fn16485(m, H+16, ae, Z, mZ)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(H) >= m.MaxMem || !guarded && uint64(H)|(m.MemSize.Load()-uint64(H+26)) >= 1<<48 {
		panic(oob{})
	}
	m0 = int32(*(*uint16)(unsafe.Add(a, uint64(H)+24)))
	if m0 != mZ {
		if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+10)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(u)+8)) = uint16(m0)
		goto z
	}
	rT = *(*int64)(unsafe.Add(a, uint64(H)+16))
	a2 = rT + gm
	goto j6
j7:
	if !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+16)) >= 1<<48 {
		panic(oob{})
	}
	rW = *(*int64)(unsafe.Add(a, uint64(bZ)+8))
	iV = rW + cs
	goto j9
ka:
	dU = a2
	goto kb
kc:
	dV = a2
	goto kd
ke:
	dW = a2
	goto kf
kg:
	dX = a2
	goto kh
ki:
	dY = a2
	goto kj
kk:
	dZ = a2
	goto kl
km:
	d0 = a2
	goto kn
ko:
	d1 = bw
	goto kp
jm:
	m4 = m3
	goto jn
ik:
	m6 = m5
	goto il
ff:
	m8 = m7
	goto fg
eh:
	na = m9
	goto ei
cZ:
	gs = 0
	goto au
c0:
	nc = nb
	goto c1
c2:
	i1 = 0
	gq = i1
	eY = i1
	goto c4
cR:
	gx = 0
	goto at
cS:
	nf = ne
	goto cT
cU:
	jc = 0
	gv = jc
	eZ = jc
	goto cW
kt:
	nF = 3
	if aG == nF {
		goto ku
	}
	nG = 2
kv:
	ab = nG
	ac = af
	goto b
X:
	jo = int64(uint64(Q) >> 12)
	d8 = jo & 16383
	if Q&3 == 0 {
		goto a1
	}
	ss = *(*int64)(unsafe.Add(a, uint64(v)+136))
	if ss&262144 == 0 {
		goto a1
	}
	bz = aa + 1800
	if guarded && uint64(bz+d8<<4) >= m.MaxMem || !guarded && uint64(bz+d8<<4)|(m.MemSize.Load()-uint64(bz+d8<<4+8)) >= 1<<48 {
		panic(oob{})
	}
	st = *(*int64)(unsafe.Add(a, uint64(bz+d8<<4)))
	if jo != st {
		goto kw
	}
	fF = af
kx:
	jp = Q + 3
	if fF != 0 {
		goto ky
	}
	b0 = jp
kz:
	if guarded && uint64(bz+int64(uint64(b0)>>8)&262128) >= m.MaxMem || !guarded && uint64(bz+int64(uint64(b0)>>8)&262128)|(m.MemSize.Load()-uint64(bz+int64(uint64(b0)>>8)&262128+8)) >= 1<<48 {
		panic(oob{})
	}
	su = *(*int64)(unsafe.Add(a, uint64(bz+int64(uint64(b0)>>8)&262128)))
	if su == int64(uint64(b0)>>12) {
		goto a2
	}
	nu = 0
	m.StepsLeft = b - 1
	Fn16485(m, c+672, aa, b0, nu)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+682)) >= 1<<48 {
		panic(oob{})
	}
	nv = int32(*(*uint16)(unsafe.Add(a, uint64(c)+680)))
	if nv == nu {
		goto a2
	}
	ab = nv
	ac = fF
	goto b
A:
	jl = (d7 - e0) & 4294967295
	jm = jl + 3
	if guarded && uint64(v+as<<2) >= m.MaxMem || !guarded && uint64(v+as<<2)|(m.MemSize.Load()-uint64(v+as<<2+240)) >= 1<<48 {
		panic(oob{})
	}
	nq = *(*int32)(unsafe.Add(a, uint64(v+as<<2)+236))
	if fE&3072 == 1024 {
		goto kA
	}
	if uint64(base.I64_extend_i32_u(nq)) < uint64(jm) {
		goto kt
	}
kB:
	Q = d7 & 4294967295
	goto X
as:
	if 18446462598732840959 < uint64(f-140737488355304) {
		goto a3
	}
	if af != 0 {
		goto a3
	}
	nk = 3
	if aG == nk {
		goto kC
	}
	nl = 2
kD:
	ab = nl
	ac = af
	goto b
cM:
	ng = 3
	if aG == ng {
		goto kE
	}
	nh = 2
kF:
	ab = nh
	ac = af
	goto b
kE:
	nh = ng
	goto kF
kG:
	if 4 < uint32(aG) {
		e0 = es
		goto A
	}
	if guarded && uint64(v+as<<2) >= m.MaxMem || !guarded && uint64(v+as<<2)|(m.MemSize.Load()-uint64(v+as<<2+224)) >= 1<<48 {
		panic(oob{})
	}
	sr = int64(*(*uint32)(unsafe.Add(a, uint64(v+as<<2)+220)))
	e0 = sr
	goto A
kH:
	sq = *(*int64)(unsafe.Add(a, uint64(v)+160))
	e0 = sq
	goto A
kI:
	sp = *(*int64)(unsafe.Add(a, uint64(v)+152))
	e0 = sp
	goto A
cN:
	switch aG - 5 {
	case 0:
		goto kI
	case 1:
		goto kH
	default:
		goto kG
	}
cO:
	nj = ni
	goto cP
a3:
	if af != 0 {
		goto kJ
	}
	if 18446744073709551613 <= uint64(d7) {
		goto kK
	}
	if 18446462598732840959 < uint64(f-140737488355301) {
		Q = d7
		goto X
	}
	no = 3
	if aG == no {
		goto kL
	}
	np = 2
kM:
	ab = np
	ac = af
	goto b
kC:
	nl = nk
	goto kD
kJ:
	Q = d7 & 4294967295
	goto X
kK:
	nm = 3
	if aG == nm {
		goto kN
	}
	nn = 2
kO:
	ab = nn
	ac = af
	goto b
kN:
	nn = nm
	goto kO
kL:
	np = no
	goto kM
kA:
	if uint64(base.I64_extend_i32_u(nq)) < uint64(jl) {
		goto kP
	}
kQ:
	nr = 3
	if aG == nr {
		goto kR
	}
	ns = 2
kS:
	ab = ns
	ac = af
	goto b
kP:
	if fE&4194304 != 0 {
		goto kT
	}
	jn = 65535
kU:
	if uint64(jm) <= uint64(jn) {
		goto kB
	}
	goto kQ
kT:
	jn = 4294967295
	goto kU
kR:
	ns = nr
	goto kS
a1:
	b1 = aa + d8<<4
	if guarded && uint64(b1) >= m.MaxMem || !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+1808)) >= 1<<48 {
		panic(oob{})
	}
	sv = *(*int64)(unsafe.Add(a, uint64(b1)+1800))
	if sv == int64(uint64(Q+3)>>12) {
		goto kV
	}
	V = c + 664
	sx = m.G0
	I = sx - 48
	m.G0 = I
	jq = aa + 1800
	aT = jq + int64(uint64(Q)>>8)&262128
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+8)) >= 1<<48 {
		panic(oob{})
	}
	jr = *(*int64)(unsafe.Add(a, uint64(aT)))
	js = int64(uint64(Q) >> 12)
	gy = Q & 4095
	if uint64(gy) <= 4092 {
		goto kW
	}
	if jr != js {
		goto kX
	}
	if !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+16)) >= 1<<48 {
		panic(oob{})
	}
	sB = *(*int64)(unsafe.Add(a, uint64(aT)+8))
	ea = sB + Q
kY:
	cv = Q | 4095 + 1
	b2 = jq + int64(uint64(cv)>>8)&262128
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	sC = *(*int64)(unsafe.Add(a, uint64(b2)))
	if sC == int64(uint64(cv)>>12) {
		goto kZ
	}
	m.StepsLeft = b - 1
	Fn16485(m, I+32, aa, cv, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+42)) >= 1<<48 {
		panic(oob{})
	}
	nz = int32(*(*uint16)(unsafe.Add(a, uint64(I)+40)))
	if nz != 0 {
		goto k0
	}
	sE = *(*int64)(unsafe.Add(a, uint64(I)+32))
	jt = sE
k1:
	uu = 0
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(V)+4)) = uint16(uu)
	e1 = cv - Q
	e2 = jt - e1
	if 3 < uint64(e1) {
		goto k2
	}
	eb = e2
k3:
	if guarded && uint64(eb+3) >= m.MaxMem || !guarded && uint64(eb+3)|(m.MemSize.Load()-uint64(eb+3+1)) >= 1<<48 {
		panic(oob{})
	}
	uv = int32(*(*uint8)(unsafe.Add(a, uint64(eb+3))))
	if 2 < uint64(e1) {
		goto k4
	}
	ec = e2
k5:
	if guarded && uint64(ec+2) >= m.MaxMem || !guarded && uint64(ec+2)|(m.MemSize.Load()-uint64(ec+2+1)) >= 1<<48 {
		panic(oob{})
	}
	uw = int32(*(*uint8)(unsafe.Add(a, uint64(ec+2))))
	if 1 < uint64(e1) {
		goto k6
	}
	ed = e2
k7:
	if guarded && uint64(ed+1) >= m.MaxMem || !guarded && uint64(ed+1)|(m.MemSize.Load()-uint64(ed+1+1)) >= 1<<48 {
		panic(oob{})
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint64(ed+1))))
	if Q == cv {
		goto k8
	}
	ee = ea
k9:
	if guarded && uint64(ee) >= m.MaxMem || !guarded && uint64(ee)|(m.MemSize.Load()-uint64(ee+1)) >= 1<<48 {
		panic(oob{})
	}
	uy = int32(*(*uint8)(unsafe.Add(a, uint64(ee))))
	*(*int32)(unsafe.Add(a, uint64(V))) = uv<<24 | uw<<16 | ux<<8 | uy
B:
	m.G0 = I + 48
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+670)) >= 1<<48 {
		panic(oob{})
	}
	nA = int32(*(*uint16)(unsafe.Add(a, uint64(c)+668)))
	if nA == 0 {
		ef = c + 664
		goto a4
	}
	ab = nA
	ac = af
	goto b
kw:
	m.StepsLeft = b - 1
	Fn16485(m, c+672, aa, Q, 0)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+682)) >= 1<<48 {
		panic(oob{})
	}
	nt = int32(*(*uint16)(unsafe.Add(a, uint64(c)+680)))
	if nt != 0 {
		ab = nt
		ac = af
		goto b
	}
	ur = *(*int32)(unsafe.Add(a, uint64(v)+180))
	fF = ur
	goto kx
a2:
	ab = 4
	ac = fF
	goto b
ky:
	b0 = jp & 4294967295
	goto kz
a4:
	if guarded && uint64(ef) >= m.MaxMem || !guarded && uint64(ef)|(m.MemSize.Load()-uint64(ef+4)) >= 1<<48 {
		panic(oob{})
	}
	fG = *(*int32)(unsafe.Add(a, uint64(ef)))
	if 65536 <= uint32(fG) {
		goto la
	}
	ju = c + 672
	base.MemoryCopy64(m, ju, v, int64(992))
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+1696)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+1688)) = aa
	*(*int64)(unsafe.Add(a, uint64(c)+1680)) = so
	*(*int64)(unsafe.Add(a, uint64(c)+1672)) = ju
	m.StepsLeft = b - 1
	nC = Fn16637(m, c+1672, f, gK)
	a = m.M
	b = m.StepsLeft
	if nC&65535 != 0 {
		ab = nC
		ac = fG
		goto b
	}
	m.StepsLeft = b - 1
	nD = Fn16638(m, c+672, aa, f)
	a = m.M
	b = m.StepsLeft
	if nD&65535 != 0 {
		ab = nD
		ac = fG
		goto b
	}
	*(*int32)(unsafe.Add(a, uint64(c)+956)) = fG
	base.MemoryCopy64(m, v, c+672, int64(992))
	if !guarded && m.MemSize.Load() < uint64(_consts[8]) {
		panic(oob{})
	}
	uz = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	nE = uz
lb:
	ab = 0
	ac = nE
	goto b
kV:
	if !guarded && uint64(b1+1800)|(m.MemSize.Load()-uint64(b1+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	sw = *(*int64)(unsafe.Add(a, uint64(b1+1800)+8))
	ef = sw + Q
	goto a4
k0:
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(V)+4)) = uint16(nz)
	goto B
lc:
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(V)+4)) = uint16(nw)
	goto B
kW:
	if jr == js {
		goto ld
	}
	m.StepsLeft = b - 1
	Fn16485(m, I, aa, Q, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+10)) >= 1<<48 {
		panic(oob{})
	}
	nw = int32(*(*uint16)(unsafe.Add(a, uint64(I)+8)))
	if nw != 0 {
		goto lc
	}
	sz = *(*int64)(unsafe.Add(a, uint64(I)))
	d9 = sz + gy
le:
	us = 0
	if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(V)+4)) = uint16(us)
	if guarded && uint64(d9) >= m.MaxMem || !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+4)) >= 1<<48 {
		panic(oob{})
	}
	ut = *(*int32)(unsafe.Add(a, uint64(d9)))
	*(*int32)(unsafe.Add(a, uint64(V))) = ut
	goto B
ld:
	if !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+16)) >= 1<<48 {
		panic(oob{})
	}
	sy = *(*int64)(unsafe.Add(a, uint64(aT)+8))
	d9 = sy + Q
	goto le
kX:
	nx = 0
	m.StepsLeft = b - 1
	Fn16485(m, I+16, aa, Q, nx)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(I) >= m.MaxMem || !guarded && uint64(I)|(m.MemSize.Load()-uint64(I+26)) >= 1<<48 {
		panic(oob{})
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint64(I)+24)))
	if ny != nx {
		if !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+6)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(V)+4)) = uint16(ny)
		goto B
	}
	sA = *(*int64)(unsafe.Add(a, uint64(I)+16))
	ea = sA + gy
	goto kY
kZ:
	if !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+16)) >= 1<<48 {
		panic(oob{})
	}
	sD = *(*int64)(unsafe.Add(a, uint64(b2)+8))
	jt = sD + cv
	goto k1
k2:
	eb = ea
	goto k3
k4:
	ec = ea
	goto k5
k6:
	ed = ea
	goto k7
k8:
	ee = e2
	goto k9
la:
	eg = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(eg) >= m.MaxMem || !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eg)+16)) = 0
	*(*int32)(unsafe.Add(a, uint64(eg)+8)) = 8
	nB = 2
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+423)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+422)) = uint8(nB)
	nE = nB
	goto lb
ku:
	nG = nF
	goto kv
c:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(aw)
	m.G0 = n
	m.StepsLeft = b
	return
bn:
	nZ = 3
	if aH == nZ {
		goto lf
	}
	n0 = 2
lg:
	aw = n0
	goto c
bj:
	nP = 3
	if aH == nP {
		goto lh
	}
	nQ = 2
li:
	aw = nQ
	goto c
ak:
	if 18446462598732840959 < uint64(f-140737488355328) {
		goto a5
	}
	if gM != 0 {
		goto a5
	}
	nJ = 3
	if aH == nJ {
		goto lj
	}
	nK = 2
lk:
	aw = nK
	goto c
bi:
	nH = 3
	if aH == nH {
		goto ll
	}
	nI = 2
lm:
	aw = nI
	goto c
ll:
	nI = nH
	goto lm
bl:
	sG = *(*int64)(unsafe.Add(a, uint64(R)+160))
	e3 = sG
	goto E
bk:
	sF = *(*int64)(unsafe.Add(a, uint64(R)+152))
	e3 = sF
	goto E
a5:
	if gM != 0 {
		goto F
	}
	if 18446744073709551105 <= uint64(f) {
		goto ln
	}
	if 18446462598732840959 < uint64(f-140737488354817) {
		goto F
	}
	nN = 3
	if aH == nN {
		goto lo
	}
	nO = 2
lp:
	aw = nO
	goto c
lj:
	nK = nJ
	goto lk
ln:
	nL = 3
	if aH == nL {
		goto lq
	}
	nM = 2
lr:
	aw = nM
	goto c
lq:
	nM = nL
	goto lr
lo:
	nO = nN
	goto lp
lh:
	nQ = nP
	goto li
bm:
	if uint64(base.I64_extend_i32_u(nR)) < uint64(jv) {
		goto ls
	}
lt:
	nS = 3
	if aH == nS {
		goto lu
	}
	nT = 2
lv:
	aw = nT
	goto c
ls:
	if fH&4194304 != 0 {
		goto lw
	}
	jx = 65535
lx:
	if uint64(jw) <= uint64(jx) {
		goto F
	}
	goto lt
lw:
	jx = 4294967295
	goto lx
lu:
	nT = nS
	goto lv
bo:
	m.StepsLeft = b - 1
	Fn16485(m, c+672, b3, f, 1)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+682)) >= 1<<48 {
		panic(oob{})
	}
	nU = int32(*(*uint16)(unsafe.Add(a, uint64(c)+680)))
	if nU != 0 {
		aw = nU
		goto c
	}
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn16485(m, c+672, b3, cw, 1)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+682)) >= 1<<48 {
		panic(oob{})
	}
	nV = int32(*(*uint16)(unsafe.Add(a, uint64(c)+680)))
	if nV != 0 {
		aw = nV
		goto c
	}
	goto br
lf:
	n0 = nZ
	goto lg
cK:
	if uint64(base.I64_extend_i32_u(n1)) < uint64(gz) {
		goto ly
	}
lz:
	n3 = 3
	if a6 == n3 {
		goto lA
	}
	n4 = 2
lB:
	cB = n4
	goto j
ly:
	n2 = 0
	if base.B2i32(fk&4194304 == n2)&base.B2i32(65535 < uint64(gz)) == n2 {
		goto cL
	}
	goto lz
lA:
	n4 = n3
	goto lB
cH:
	if !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(a3))) = uint16(n5)
	goto cJ
cG:
	if !guarded && uint64(b4+1800)|(m.MemSize.Load()-uint64(b4+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	sN = *(*int64)(unsafe.Add(a, uint64(b4+1800)+8))
	eh = sN + au
	goto cI
cE:
	n8 = n7
	goto cF
cB:
	if uint64(base.I64_extend_i32_u(n9)) < uint64(jy) {
		goto lC
	}
lD:
	oa = 3
	if ay == oa {
		goto lE
	}
	ob = 2
lF:
	aI = ob
	goto e
lC:
	if fj&4194304 != 0 {
		goto lG
	}
	jA = 65535
lH:
	if uint64(jz) <= uint64(jA) {
		goto cC
	}
	goto lD
lG:
	jA = 4294967295
	goto lH
lE:
	ob = oa
	goto lF
ar:
	b6 = aV + ei<<4
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+int64(_consts[10]))) >= 1<<48 {
		panic(oob{})
	}
	sS = *(*int64)(unsafe.Add(a, uint64(b6)+uint64(_consts[11])))
	if sS == int64(uint64(av+3)>>12) {
		goto lI
	}
	m.StepsLeft = b - 1
	of = Fn16487(m, aV, av, kj)
	a = m.M
	b = m.StepsLeft
	if of&65535 == 0 {
		goto i
	}
	aI = of
	goto e
cv:
	m.StepsLeft = b - 1
	Fn16485(m, c+672, aV, av, 1)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+682)) >= 1<<48 {
		panic(oob{})
	}
	oc = int32(*(*uint16)(unsafe.Add(a, uint64(c)+680)))
	if oc != 0 {
		aI = oc
		goto e
	}
	uC = *(*int32)(unsafe.Add(a, uint64(x)+180))
	od = uC
	goto cw
cx:
	b5 = jC & 4294967295
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn16485(m, c+672, aV, b5, 1)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+682)) >= 1<<48 {
		panic(oob{})
	}
	oe = int32(*(*uint16)(unsafe.Add(a, uint64(c)+680)))
	if oe != 0 {
		aI = oe
		goto e
	}
	goto cA
lI:
	if !guarded && uint64(b6+263944)|(m.MemSize.Load()-uint64(b6+263944+16)) >= 1<<48 {
		panic(oob{})
	}
	e6 = *(*int64)(unsafe.Add(a, uint64(b6+263944)+8))
	if guarded && uint64(e6+av) >= m.MaxMem || !guarded && uint64(e6+av)|(m.MemSize.Load()-uint64(e6+av+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e6+av))) = kj
	goto i
ct:
	oh = og
	goto cu
cq:
	if uint64(base.I64_extend_i32_u(oi)) < uint64(jD) {
		goto lJ
	}
lK:
	oj = 3
	if ax == oj {
		goto lL
	}
	ok = 2
lM:
	aJ = ok
	goto d
lJ:
	if fh&4194304 != 0 {
		goto lN
	}
	jF = 65535
lO:
	if uint64(jE) <= uint64(jF) {
		goto cr
	}
	goto lK
lN:
	jF = 4294967295
	goto lO
lL:
	ok = oj
	goto lM
aq:
	b8 = ag + ej<<4
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+1808)) >= 1<<48 {
		panic(oob{})
	}
	sW = *(*int64)(unsafe.Add(a, uint64(b8)+1800))
	if sW == int64(uint64(S+3)>>12) {
		goto lP
	}
	W = c + 424
	sY = m.G0
	J = sY - 48
	m.G0 = J
	jI = ag + 1800
	aU = jI + int64(uint64(S)>>8)&262128
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	jJ = *(*int64)(unsafe.Add(a, uint64(aU)))
	jK = int64(uint64(S) >> 12)
	gA = S & 4095
	if uint64(gA) <= 4092 {
		goto lQ
	}
	if jJ != jK {
		goto lR
	}
	if !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+16)) >= 1<<48 {
		panic(oob{})
	}
	s2 = *(*int64)(unsafe.Add(a, uint64(aU)+8))
	el = s2 + S
lS:
	cx = S | 4095 + 1
	b9 = jI + int64(uint64(cx)>>8)&262128
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+8)) >= 1<<48 {
		panic(oob{})
	}
	s3 = *(*int64)(unsafe.Add(a, uint64(b9)))
	if s3 == int64(uint64(cx)>>12) {
		goto lT
	}
	m.StepsLeft = b - 1
	Fn16485(m, J+32, ag, cx, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+42)) >= 1<<48 {
		panic(oob{})
	}
	or = int32(*(*uint16)(unsafe.Add(a, uint64(J)+40)))
	if or != 0 {
		goto lU
	}
	s5 = *(*int64)(unsafe.Add(a, uint64(J)+32))
	jL = s5
lV:
	uG = 0
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(W)+4)) = uint16(uG)
	e8 = cx - S
	e9 = jL - e8
	if 3 < uint64(e8) {
		goto lW
	}
	em = e9
lX:
	if guarded && uint64(em+3) >= m.MaxMem || !guarded && uint64(em+3)|(m.MemSize.Load()-uint64(em+3+1)) >= 1<<48 {
		panic(oob{})
	}
	uH = int32(*(*uint8)(unsafe.Add(a, uint64(em+3))))
	if 2 < uint64(e8) {
		goto lY
	}
	en = e9
lZ:
	if guarded && uint64(en+2) >= m.MaxMem || !guarded && uint64(en+2)|(m.MemSize.Load()-uint64(en+2+1)) >= 1<<48 {
		panic(oob{})
	}
	uI = int32(*(*uint8)(unsafe.Add(a, uint64(en+2))))
	if 1 < uint64(e8) {
		goto l0
	}
	eo = e9
l1:
	if guarded && uint64(eo+1) >= m.MaxMem || !guarded && uint64(eo+1)|(m.MemSize.Load()-uint64(eo+1+1)) >= 1<<48 {
		panic(oob{})
	}
	uJ = int32(*(*uint8)(unsafe.Add(a, uint64(eo+1))))
	if S == cx {
		goto l2
	}
	ep = el
l3:
	if guarded && uint64(ep) >= m.MaxMem || !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+1)) >= 1<<48 {
		panic(oob{})
	}
	uK = int32(*(*uint8)(unsafe.Add(a, uint64(ep))))
	*(*int32)(unsafe.Add(a, uint64(W))) = uH<<24 | uI<<16 | uJ<<8 | uK
C:
	m.G0 = J + 48
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+430)) >= 1<<48 {
		panic(oob{})
	}
	os = int32(*(*uint16)(unsafe.Add(a, uint64(c)+428)))
	if os != 0 {
		aJ = os
		goto d
	}
	eq = c + 424
l4:
	if guarded && uint64(eq) >= m.MaxMem || !guarded && uint64(eq)|(m.MemSize.Load()-uint64(eq+4)) >= 1<<48 {
		panic(oob{})
	}
	ot = *(*int32)(unsafe.Add(a, uint64(eq)))
	if 65536 <= uint32(ot) {
		goto l5
	}
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+288)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j)+284)) = ot
	goto i
ck:
	m.StepsLeft = b - 1
	Fn16485(m, c+672, ag, S, 0)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+682)) >= 1<<48 {
		panic(oob{})
	}
	ol = int32(*(*uint16)(unsafe.Add(a, uint64(c)+680)))
	if ol != 0 {
		aJ = ol
		goto d
	}
	uD = *(*int32)(unsafe.Add(a, uint64(w)+180))
	om = uD
	goto cl
cm:
	b7 = jH & 4294967295
	goto cn
co:
	m.StepsLeft = b - 1
	Fn16485(m, c+672, ag, b7, 0)
	a = m.M
	b = m.StepsLeft
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+682)) >= 1<<48 {
		panic(oob{})
	}
	on = int32(*(*uint16)(unsafe.Add(a, uint64(c)+680)))
	if on != 0 {
		aJ = on
		goto d
	}
	goto cp
lP:
	if !guarded && uint64(b8+1800)|(m.MemSize.Load()-uint64(b8+1800+16)) >= 1<<48 {
		panic(oob{})
	}
	sX = *(*int64)(unsafe.Add(a, uint64(b8+1800)+8))
	eq = sX + S
	goto l4
lU:
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(W)+4)) = uint16(or)
	goto C
l6:
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(W)+4)) = uint16(oo)
	goto C
lQ:
	if jJ == jK {
		goto l7
	}
	m.StepsLeft = b - 1
	Fn16485(m, J, ag, S, 0)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+10)) >= 1<<48 {
		panic(oob{})
	}
	oo = int32(*(*uint16)(unsafe.Add(a, uint64(J)+8)))
	if oo != 0 {
		goto l6
	}
	s0 = *(*int64)(unsafe.Add(a, uint64(J)))
	ek = s0 + gA
l8:
	uE = 0
	if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(W)+4)) = uint16(uE)
	if guarded && uint64(ek) >= m.MaxMem || !guarded && uint64(ek)|(m.MemSize.Load()-uint64(ek+4)) >= 1<<48 {
		panic(oob{})
	}
	uF = *(*int32)(unsafe.Add(a, uint64(ek)))
	*(*int32)(unsafe.Add(a, uint64(W))) = uF
	goto C
l7:
	if !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+16)) >= 1<<48 {
		panic(oob{})
	}
	sZ = *(*int64)(unsafe.Add(a, uint64(aU)+8))
	ek = sZ + S
	goto l8
lR:
	op = 0
	m.StepsLeft = b - 1
	Fn16485(m, J+16, ag, S, op)
	a = m.M
	b = m.StepsLeft
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+26)) >= 1<<48 {
		panic(oob{})
	}
	oq = int32(*(*uint16)(unsafe.Add(a, uint64(J)+24)))
	if oq != op {
		if !guarded && uint64(W)|(m.MemSize.Load()-uint64(W+6)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint16)(unsafe.Add(a, uint64(W)+4)) = uint16(oq)
		goto C
	}
	s1 = *(*int64)(unsafe.Add(a, uint64(J)+16))
	el = s1 + gA
	goto lS
lT:
	if !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+16)) >= 1<<48 {
		panic(oob{})
	}
	s4 = *(*int64)(unsafe.Add(a, uint64(b9)+8))
	jL = s4 + cx
	goto lV
lW:
	em = el
	goto lX
lY:
	en = el
	goto lZ
l0:
	eo = el
	goto l1
l2:
	ep = e9
	goto l3
l5:
	uL = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(uL)
	uM = 0
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(uM)
	er = *(*int64)(unsafe.Add(a, uint64(l1)+8))
	if guarded && uint64(er) >= m.MaxMem || !guarded && uint64(er)|(m.MemSize.Load()-uint64(er+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(er)+16)) = 0
	*(*int32)(unsafe.Add(a, uint64(er)+8)) = 8
	m.G0 = n
	m.StepsLeft = b
	return
ci:
	ov = ou
	goto cj
ab:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(a4)&3) - 1 {
	case 0:
		goto l9
	case 1:
		goto ma
	case 2:
		goto mb
	default:
	}
	bE = j + base.I64_extend_i32_u(ad)<<3
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+160)) >= 1<<48 {
		panic(oob{})
	}
	jQ = *(*int64)(unsafe.Add(a, uint64(j)+152))
	if cC&1 == 0 {
		goto mc
	}
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bE))) = jQ
k:
	if !guarded && m.MemSize.Load() < uint64(_consts[3]) {
		panic(oob{})
	}
	uR = *(*int32)(unsafe.Add(a, _consts[4]))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l0))) = uR
	m.G0 = n
	m.StepsLeft = b
	return
l9:
	bF = j + base.I64_extend_i32_u(ad)<<3
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+168)) >= 1<<48 {
		panic(oob{})
	}
	jR = *(*int64)(unsafe.Add(a, uint64(j)+160))
	if cC&1 == 0 {
		goto md
	}
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bF))) = jR
	goto k
mb:
	if guarded && uint64(j+base.I64_extend_i32_u(ad)<<3) >= m.MaxMem || !guarded && uint64(j+base.I64_extend_i32_u(ad)<<3)|(m.MemSize.Load()-uint64(j+base.I64_extend_i32_u(ad)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	jO = *(*int64)(unsafe.Add(a, uint64(j+base.I64_extend_i32_u(ad)<<3)))
	if cC&1 != 0 {
		goto me
	}
	jP = jO & 4294967295
mf:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+168)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+160)) = jP
	goto k
ma:
	if guarded && uint64(j+base.I64_extend_i32_u(ad)<<3) >= m.MaxMem || !guarded && uint64(j+base.I64_extend_i32_u(ad)<<3)|(m.MemSize.Load()-uint64(j+base.I64_extend_i32_u(ad)<<3+8)) >= 1<<48 {
		panic(oob{})
	}
	jM = *(*int64)(unsafe.Add(a, uint64(j+base.I64_extend_i32_u(ad)<<3)))
	if cC&1 != 0 {
		goto mg
	}
	jN = jM & 4294967295
mh:
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+160)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+152)) = jN
	goto k
mg:
	jN = jM
	goto mh
me:
	jP = jO
	goto mf
mc:
	if guarded && uint64(bE) >= m.MaxMem || !guarded && uint64(bE)|(m.MemSize.Load()-uint64(bE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bE))) = jQ & 4294967295
	goto k
md:
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bF))) = jR & 4294967295
	goto k
}
func Fn17962(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) {
	q := m.StepsLeft
	if q < 0 {
		q = base.StepsOut(m, q)
	}
	a := m.M
	var f, aA, j, g, K, fA, r, x, A, O, Q, L, cQ, bM, aZ, a0 int32
	var I, iw, n, p, b1, k, co, y, Z, YP, YQ, rL, fB, fC, YR, YS int32
	var YT, YU, u, bB, ix, aB, a1, YV, YW, C, rM, rN, rO, rP, rQ, rR int32
	var rS, rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7 int32
	var r8, iy, r9, sa, sb, aa, aY, sc, cB, sd, se, sf, iz, sg, sh, si int32
	var o, iA, a2, sj, sk, YX, fD, sl, sm, sn, YY, YZ, cR, Y0, so, iB int32
	var sp, Y1, sq, sr, ss, iC, st, Y2, su, fE, sv, sw, sx, sy, sz, Y3 int32
	var sA, sB, sC, sD, sE, sF, sG, fF, iD, iE, iF, iG, sH, sI, cS, Y4 int32
	var Y5, sJ, Y6, Y7, iH, sK, sL, sM, fG, cT, cU, Y8, cV, fH, Y9, Za int32
	var sN, sO, sP, sQ, sR, aT, cC, bN, Zb, iI, iJ, sS, iK, cb, Zc, fI int32
	var Zd, cW, sT, sU, aC, aD, cD, cc, cX, sV, sW, sX, sY, sZ, iL, iM int32
	var iN, s0, s1, fJ, Ze, s2, iO, s3, Zf, s4, s5, s6, iP, s7, Zg, s8 int32
	var fK, s9, ta, tb, tc, td, Zh, te, tf, tg, th, ti, tj, tk, fL, iQ int32
	var iR, iS, iT, tl, tm, cY, Zi, Zj, tn, Zk, Zl, aE, aF, Zm, to, Zn int32
	var tp, tq, tr, ts, iU, Zo, tt, iV, tu, Zp, tv, tw, tx, iW, ty, Zq int32
	var tz, fM, tA, tB, tC, tD, tE, Zr, tF, tG, tH, tI, tJ, tK, tL, fN int32
	var iX, iY, iZ, i0, tM, tN, cZ, Zs, Zt, tO, Zu, Zv, Zw, Zx, Zy, tP int32
	var Zz, ZA, tQ, i1, i2, a3, tR, fO, ZB, tS, ZC, i3, tT, tU, ZD, tV int32
	var i4, i5, i6, tW, tX, ZE, tY, tZ, t0, ZF, t1, ZG, ZH, ZI, i7, ZJ int32
	var t2, i8, t3, ZK, t4, t5, t6, i9, t7, ZL, t8, fP, t9, ua, ub, uc int32
	var ud, ZM, ue, uf, ug, uh, ui, uj, uk, fQ, ja, jb, jc, jd, ul, um int32
	var c0, ZN, ZO, un, ZP, ZQ, ZR, ZS, ZT, ZU, ZV, ZW, uo, ZX, je, ZY int32
	var up, jf, uq, ZZ, Z0, ur, us, jg, ut, Z1, uu, fR, uv, uw, ux, uy int32
	var uz, Z2, uA, uB, uC, uD, uE, uF, uG, jh, ji, jj, Z3, Z4, uH, Z5 int32
	var Z6, Z7, Z8, Z9, aaa, uI, aab, jk, aac, uJ, jl, c1, aad, jm, aae, uK int32
	var jn, uL, aaf, uM, uN, uO, jo, uP, aag, uQ, fS, uR, uS, uT, uU, uV int32
	var aah, uW, uX, uY, uZ, u0, u1, u2, fT, jp, jq, jr, js, u3, u4, c2 int32
	var aai, aaj, u5, aak, aal, aam, aan, aao, aap, u6, u7, c3, u8, jt, aaq, u9 int32
	var ju, va, aar, vb, vc, vd, jv, ve, aas, vf, fU, vg, vh, vi, vj, vk int32
	var aat, vl, vm, vn, vo, vp, vq, vr, fV, jw, jx, jy, jz, vs, vt, c4 int32
	var aau, aav, vu, aaw, aax, aay, aaz, aaA, vv, vw, vx, aaB, vy, vz, vA, vB int32
	var aaC, vC, aaD, vD, vE, vF, vG, aaE, vH, vI, jA, aaF, vJ, jB, vK, aaG int32
	var vL, vM, vN, jC, vO, aaH, vP, fW, vQ, vR, vS, vT, vU, aaI, vV, vW int32
	var vX, vY, vZ, v0, v1, fX, jD, jE, jF, jG, v2, v3, c5, aaJ, aaK, v4 int32
	var aaL, aaM, aaN, aaO, aaP, aaQ, v5, jH, aaR, v6, jI, v7, aaS, v8, v9, wa int32
	var jJ, wb, aaT, wc, fY, wd, we, wf, wg, wh, aaU, wi, wj, wk, wl, wm int32
	var wn, wo, fZ, jK, jL, jM, jN, wp, wq, c6, aaV, aaW, wr, aaX, aaY, aaZ int32
	var aa0, ws, aa1, wt, wu, aa2, wv, aa3, aa4, jO, aa5, aa6, jP, aa7, aa8, ww int32
	var aa9, aba, wx, abb, abc, wy, wz, wA, abd, abe, abf, wB, wC, c7, jQ, abg int32
	var wD, jR, wE, abh, wF, wG, wH, jS, wI, abi, wJ, f0, wK, wL, wM, wN int32
	var wO, abj, wP, wQ, wR, wS, wT, wU, wV, f1, jT, jU, jV, jW, wW, wX int32
	var c8, abk, abl, wY, abm, abn, abo, abp, wZ, abq, w0, jX, c9, abr, jY, abs int32
	var w1, w2, jZ, da, j0, db, dc, dd, abt, w3, f2, de, j1, abu, w4, j2 int32
	var w5, abv, w6, w7, w8, j3, w9, abw, xa, f3, xb, xc, xd, xe, xf, abx int32
	var xg, xh, xi, xj, xk, xl, xm, f4, j4, j5, j6, j7, xn, xo, df, aby int32
	var abz, xp, abA, abB, abC, abD, abE, abF, j8, xq, f5, cE, dg, j9, abG, xr int32
	var ka, xs, abH, xt, xu, xv, kb, xw, abI, xx, f6, xy, xz, xA, xB, xC int32
	var abJ, xD, xE, xF, xG, xH, xI, xJ, f7, kc, kd, ke, kf, xK, xL, dh int32
	var abK, abL, xM, abM, abN, abO, abP, abQ, xN, abR, xO, abS, xP, xQ, abT, kg int32
	var abU, xR, kh, xS, abV, xT, xU, xV, ki, xW, abW, xX, f8, xY, xZ, x0 int32
	var x1, x2, abX, x3, x4, x5, x6, x7, x8, x9, f9, kj, kk, kl, km, ya int32
	var yb, di, abY, abZ, yc, ab0, ab1, ab2, ab3, ab4, ab5, ab6, yd, ga, dj, kn int32
	var ab7, ye, ko, yf, ab8, yg, yh, yi, kp, yj, ab9, yk, gb, yl, ym, yn int32
	var yo, yp, aca, yq, yr, ys, yt, yu, yv, yw, gc, kq, kr, ks, kt, yx int32
	var yy, dk, acb, acc, yz, acd, ace, acf, acg, yA, ach, aci, acj, yB, gd, cF int32
	var ge, ku, yC, yD, yE, yF, kv, ack, yG, kw, yH, acl, yI, yJ, yK, kx int32
	var yL, acm, yM, gf, yN, yO, yP, yQ, yR, acn, yS, yT, yU, yV, yW, yX int32
	var yY, gg, ky, kz, kA, kB, yZ, y0, dl, aco, acp, y1, acq, acr, y2, y3 int32
	var y4, y5, gh, y6, kC, acs, y7, kD, y8, act, y9, za, zb, kE, zc, acu int32
	var zd, gi, ze, zf, zg, zh, zi, acv, zj, zk, zl, zm, zn, zo, zp, gj int32
	var kF, kG, kH, kI, zq, zr, dm, acw, acx, zs, acy, acz, acA, acB, zt, acC int32
	var acD, acE, acF, zu, gk, kJ, zv, aq, kK, acG, zw, kL, zx, acH, zy, zz int32
	var zA, kM, zB, acI, zC, gl, zD, zE, zF, zG, zH, acJ, zI, zJ, zK, zL int32
	var zM, zN, zO, gm, kN, kO, kP, kQ, zP, zQ, dn, acK, acL, zR, acM, acN int32
	var zS, acO, acP, acQ, zT, zU, acR, kR, acS, acT, zV, zW, acU, zX, zY, acV int32
	var acW, acX, acY, zZ, z0, z1, acZ, z2, z3, ac0, ac1, ac2, z4, z5, kS, do int32
	var ac3, z6, z7, kT, dp, z8, kU, ac4, z9, kV, Aa, ac5, Ab, Ac, Ad, kW int32
	var Ae, ac6, Af, gn, Ag, Ah, Ai, Aj, Ak, ac7, Al, Am, An, Ao, Ap, Aq int32
	var Ar, gp, kX, kY, kZ, k0, As, At, dq, ac8, ac9, Au, ada, adb, adc, add int32
	var ade, Av, Aw, Ax, adf, adg, Ay, Az, adh, adi, adj, AA, AB, adk, AC, AD int32
	var AE, adl, adm, bC, AF, AG, k1, AH, AI, AJ, k2, adn, AK, k3, AL, ado int32
	var AM, AN, AO, k4, AP, adp, AQ, gq, AR, AS, AT, AU, AV, adq, AW, AX int32
	var AY, AZ, A0, A1, A2, gr, k5, k6, k7, k8, A3, A4, dr, adr, ads, A5 int32
	var adt, adu, k9, adv, adw, adx, A6, A7, ady, A8, adz, A9, Ba, Bb, adA, Bc int32
	var Bd, adB, Be, Bf, Bg, Bh, adC, adD, adE, adF, adG, adH, adI, adJ, adK, adL int32
	var adM, Bi, Bj, adN, adO, Bk, adP, adQ, Bl, Bm, la, adR, adS, Bn, Bo, adT int32
	var Bp, Bq, adU, adV, adW, adX, adY, Br, Bs, Bt, adZ, ad0, ad1, lb, ad2, ad3 int32
	var ad4, ad5, ad6, ad7, ad8, ad9, aea, aeb, aec, Bu, Bv, aed, aee, Bw, aef, aeg int32
	var lc, aeh, Bx, ld, By, aei, Bz, BA, BB, le, BC, aej, BD, gs, BE, BF int32
	var BG, BH, BI, aek, BJ, BK, BL, BM, BN, BO, BP, gt, lf, lg, lh, li int32
	var BQ, BR, ds, ael, aem, BS, aen, aeo, aep, aeq, aer, aes, aet, aeu, aev, lj int32
	var dt, aew, aex, lk, BT, aey, BU, aez, BV, BW, aeA, aeB, aeC, gu, BX, BY int32
	var BZ, B0, aeD, ll, aeE, B1, lm, B2, aeF, B3, B4, B5, ln, B6, aeG, B7 int32
	var gv, B8, B9, Ca, Cb, Cc, aeH, Cd, Ce, Cf, Cg, Ch, Ci, Cj, gw, lo int32
	var lp, lq, lr, Ck, Cl, du, aeI, aeJ, Cm, aeK, aeL, Cn, aeM, aeN, aeO, Co int32
	var aeP, Cp, Cq, aeQ, aeR, gx, aeS, Cr, Cs, Ct, aeT, ls, aeU, Cu, lt, Cv int32
	var aeV, Cw, Cx, Cy, lu, Cz, aeW, CA, gy, CB, CC, CD, CE, CF, aeX, CG int32
	var CH, CI, CJ, CK, CL, CM, gz, lv, lw, lx, ly, CN, CO, dv, aeY, aeZ int32
	var CP, ae0, ae1, CQ, ae2, ae3, ae4, CR, ae5, CS, CT, ae6, CU, CV, CW, CX int32
	var lz, ae7, CY, lA, CZ, ae8, C0, C1, C2, lB, C3, ae9, C4, gA, C5, C6 int32
	var C7, C8, C9, afa, Da, Db, Dc, Dd, De, Df, Dg, gB, lC, lD, lE, lF int32
	var Dh, Di, dw, afb, afc, Dj, afd, afe, aff, afg, afh, afi, dx, Dk, lG, Dl int32
	var Dm, Dn, lH, afj, Do, lI, Dp, afk, Dq, Dr, Ds, lJ, Dt, afl, Du, gC int32
	var Dv, Dw, Dx, Dy, Dz, afm, DA, DB, DC, DD, DE, DF, DG, gD, lK, lL int32
	var lM, lN, DH, DI, dy, afn, afo, DJ, afp, afq, DK, DL, lO, DM, DN, afr int32
	var afs, aft, afu, afv, afw, afx, afy, afz, DO, DP, DQ, DR, afA, lP, DS, DT int32
	var DU, DV, DW, DX, lQ, DY, DZ, gE, afB, D0, afC, afD, lR, afE, D1, lS int32
	var D2, afF, D3, D4, D5, lT, D6, afG, D7, gF, D8, D9, Ea, Eb, Ec, afH int32
	var Ed, Ee, Ef, Eg, Eh, Ei, Ej, gG, lU, lV, lW, lX, Ek, El, dz, afI int32
	var afJ, Em, afK, afL, afM, afN, afO, afP, afQ, En, Eo, Ep, afR, Eq, Er, Es int32
	var Et, Eu, dA, afS, afT, afU, afV, Ev, dB, lY, afW, Ew, Ex, Ey, afX, afY int32
	var Ez, EA, EB, EC, ED, EE, lZ, EF, afZ, af0, EG, af1, af2, af3, EH, l6 int32
	var af4, EI, l7, EJ, af5, EK, EL, EM, l8, EN, af6, EO, gH, EP, EQ, ER int32
	var ES, ET, af7, EU, EV, EW, EX, EY, EZ, E0, gI, l9, ma, mb, mc, E1 int32
	var E2, dC, af8, af9, E3, aga, agb, agc, agd, age, agf, E4, E5, E6, E7, agg int32
	var agh, md, E8, E9, agi, Fa, Fb, agj, agk, agl, agm, Fc, Fd, Fe, agn, Ff int32
	var Fg, ago, agp, me, agq, agr, Fh, Fi, ags, agt, agu, agv, Fj, agw, cp, agx int32
	var agy, Fk, dD, agz, agA, Fl, Fm, Fn, Fo, Fp, Fq, Fr, Fs, Ft, Fu, agB int32
	var Fv, Fw, Fx, agC, agD, agE, agF, agG, agH, agI, agJ, Fy, Fz, FA, FB, FC int32
	var agK, agL, agM, agN, agO, agP, agQ, agR, agS, agT, agU, FD, FE, mf, FF, mg int32
	var FG, agV, agW, FH, FI, cq, cr, agX, agY, FJ, dE, agZ, ag0, FK, ag1, ag2 int32
	var FL, mh, FM, ag3, ag4, FN, ag5, ag6, FO, mi, FP, ag7, ag8, ag9, aha, FQ int32
	var ahb, ahc, ahd, ahe, FR, ahf, ahg, ahh, FS, mj, FT, ahi, ahj, ahk, ahl, ahm int32
	var FU, mk, FV, ahn, aho, ahp, ahq, FW, FX, FY, FZ, ml, F0, ahr, ahs, F1 int32
	var bO, F2, aht, F3, F4, ahu, F5, F6, F7, ahv, ahw, ahx, ahy, ahz, ahA, ahB int32
	var ahC, ahD, ahE, ahF, F8, F9, ahG, ahH, Ga, ahI, ahJ, Gb, mm, ahK, ahL, Gc int32
	var mn, Gd, ahM, ahN, ahO, ahP, ahQ, ahR, ahS, ahT, ahU, ahV, ahW, ahX, ahY, Ge int32
	var Gf, ahZ, ah0, Gg, ah1, ah2, Gh, Gi, mo, dF, ah3, ah4, ah5, Gj, ah6, ah7 int32
	var Gk, Gl, mp, Gm, Gn, Go, Gp, Gq, ah8, Gr, Gs, mq, Gt, ah9, aia, aib int32
	var aic, aid, aie, Gu, mr, Gv, aif, aig, aih, Gw, Gx, Gy, Gz, GA, GB, aii int32
	var aij, aik, ail, aim, ain, aio, GC, GD, aip, aiq, GE, GF, air, ais, GG, ait int32
	var aiu, ms, GH, aiv, aiw, aix, GI, GJ, aiy, GK, aiz, aiA, dG, GL, mt, GM int32
	var GN, GO, GP, GQ, GR, aiB, aiC, aiD, aiE, GS, aiF, aiG, mu, aiH, GT, mv int32
	var GU, aiI, GV, GW, GX, mw, GY, aiJ, GZ, gJ, G1, G2, G3, G4, G5, aiK int32
	var G6, G7, G8, G9, Ha, Hb, Hc, gK, mx, my, mz, mA, Hd, He, dH, aiL int32
	var aiM, Hf, aiN, aiO, aiP, aiQ, aiR, Hg, Hh, Hi, Hj, aiS, mB, Hk, Hl, Hm int32
	var mC, Hn, Ho, Hp, aiT, aiU, Hq, aiV, aiW, mD, aiX, Hr, mE, Hs, aiY, Ht int32
	var Hu, Hv, mF, Hw, aiZ, Hx, gL, Hy, Hz, HA, HB, HC, ai0, HD, HE, HF int32
	var HG, HH, HI, HJ, gM, mG, mH, mI, mJ, HK, HL, dI, ai1, ai2, HM, ai3 int32
	var ai4, ai5, ai6, ai7, ai8, HN, HO, HP, ai9, HQ, dJ, HR, aja, HS, ajb, HT int32
	var mK, HU, ajc, ajd, aje, HV, HW, mL, HX, HY, gN, ajf, ajg, ajh, HZ, aji int32
	var ajj, ajk, ajl, H0, ajm, H1, H2, mM, H3, ajn, ajo, ajp, bD, H4, H5, H6 int32
	var H7, ajq, ajr, H8, H9, mN, Ia, ajs, ajt, aju, Ib, mO, ab, ac, Ic, ajv int32
	var ajw, Id, ajx, ajy, Ie, ajz, ajA, If, ajB, ajC, Ig, ajD, ajE, Ih, ajF, ajG int32
	var Ii, ajH, ajI, Ij, ajJ, ajK, Ik, ajL, ajM, Il, ajN, ajO, Im, ajP, ajQ, In int32
	var ajR, ajS, Io, ajT, ajU, Ip, ajV, ajW, Iq, ajX, ajY, Ir, ajZ, aj0, Is, aj1 int32
	var aj2, It, aj3, aj4, Iu, aj5, aj6, Iv, aj7, aj8, mP, aj9, aka, Iw, akb, akc int32
	var mQ, akd, ake, Ix, akf, akg, mR, akh, aki, Iy, akj, akk, mS, akl, akm, Iz int32
	var akn, ako, mT, akp, akq, IA, akr, aks, IB, akt, IC, aku, akv, ID, akw, IE int32
	var akx, IF, aky, akz, IG, akA, IH, akB, II, akC, akD, IJ, akE, IK, akF, IL int32
	var akG, akH, IM, akI, akJ, akK, akL, IN, mU, IO, akM, akN, akO, mV, akP, akQ int32
	var IP, mW, IQ, akR, akS, akT, IR, mX, akU, IS, IT, akV, akW, IU, akX, akY int32
	var IV, akZ, ak0, ak1, ak2, ak3, ak4, ak5, IW, ak6, IX, ak7, ak8, IY, IZ, I0 int32
	var I1, I2, I3, I4, P, I5, aG, mY, ak9, ala, alb, alc, mZ, ald, ale, alf int32
	var alg, m0, alh, ali, alj, alk, m1, all, alm, aln, alo, m2, alp, alq, alr, als int32
	var m3, alt, alu, alv, alw, m4, alx, aly, alz, alA, m5, alB, alC, alD, alE, m6 int32
	var alF, alG, alH, alI, m7, alJ, alK, alL, alM, I6, I7, I8, cs, I9, m8, m9 int32
	var alN, alO, alP, alQ, na, alR, alS, alT, alU, nb, alV, alW, alX, alY, nc, alZ int32
	var al0, al1, al2, nd, al3, al4, al5, al6, ne, al7, al8, al9, ama, nf, amb, amc int32
	var amd, ame, ng, amf, amg, amh, ami, amj, amk, aml, Ja, Jb, Jc, amm, amn, nh int32
	var ni, amo, Jd, nj, Je, amp, Jf, Jg, Jh, nk, Ji, amq, Jj, gO, Jk, Jl int32
	var Jm, Jn, Jo, amr, Jp, Jq, Jr, Js, Jt, Ju, Jv, gP, nl, nm, nn, no int32
	var Jw, Jx, dK, ams, amt, Jy, amu, amv, np, amw, amx, amy, Jz, JA, amz, amA int32
	var JB, JC, JD, amB, JE, JF, amC, nq, JG, amD, gQ, amE, amF, amG, amH, amI int32
	var amJ, amK, JH, JI, amL, amM, JJ, JK, amN, amO, JL, amP, amQ, amR, JM, JN int32
	var JO, JP, JQ, amS, nr, amT, JR, amU, ns, JS, JT, JU, JV, JW, JX, gR int32
	var amV, amW, JY, amX, JZ, amY, J0, J1, amZ, J2, J3, am0, nt, am1, J4, nu int32
	var J5, am2, J6, J7, J8, nv, J9, am3, Ka, gS, Kb, Kc, Kd, Ke, Kf, am4 int32
	var Kg, Kh, Ki, Kj, Kk, Kl, Km, gT, nw, nx, ny, nz, Kn, Ko, dL, am5 int32
	var am6, Kp, am7, am8, Kq, am9, ana, anb, Kr, Ks, anc, nA, and, Kt, Ku, Kv int32
	var ane, Kw, Kx, anf, nB, dM, ang, gU, Ky, Kz, KA, KB, KC, KD, nC, dN int32
	var KE, nD, nE, anh, ani, anj, nF, ank, KF, anl, KG, KH, cG, nG, nH, anm int32
	var gV, ann, ano, dO, anp, KI, dP, anq, gW, anr, dQ, ans, gX, KJ, ant, gY int32
	var nI, anu, dR, KK, KL, nJ, KM, KN, nK, KO, anv, KP, KQ, KR, KS, KT int32
	var KU, anw, anx, KV, KW, anz, KX, KY, anA, anB, KZ, anC, gZ, nL, anD, g0 int32
	var nM, K0, K1, nN, dS, K2, K3, K4, K5, K6, K7, K8, anE, dT, nO, g1 int32
	var anF, K9, nP, La, anG, Lb, Lc, Ld, nQ, Le, anH, Lf, g2, Lg, Lh, Li int32
	var Lj, Lk, anI, Ll, Lm, Ln, Lo, Lp, Lq, Lr, g3, nR, nS, nT, nU, Ls int32
	var Lt, dU, anJ, anK, Lu, anL, anM, anN, anO, Lv, Lw, Lx, g4, g5, anP, anQ int32
	var Ly, Lz, anR, g6, anS, anT, anU, LA, LB, anV, g7, anW, LC, anX, anY, LD int32
	var LE, nV, LF, dV, anZ, g8, LG, LH, an0, LI, LJ, an1, an2, LK, LL, an3 int32
	var LM, an4, nW, an5, an6, nX, LN, an7, an8, T, ae, dW, aU, an, a4, bP int32
	var LO, LP, LQ, LR, LS, an9, g9, aoa, aob, nY, aoc, LT, aod, nZ, aoe, aof int32
	var aog, aoh, aoi, LU, aoj, n0, aok, LV, LW, LX, aol, aom, n1, aon, LY, LZ int32
	var aoo, n2, dX, L0, L7, L8, L9, ha, dY, aop, n3, aoq, Ma, n4, Mb, aor int32
	var Mc, Md, Me, n5, Mf, aos, Mg, hb, Mh, Mi, Mj, Mk, Ml, aot, Mm, Mn int32
	var Mo, Mp, Mq, Mr, Ms, hc, n6, n7, n8, n9, Mt, Mu, dZ, aou, aov, Mv int32
	var aow, aox, aoy, aoz, aoA, aoB, Mw, hd, Mx, My, Mz, MA, MB, he, d0, oa int32
	var aoC, MC, ob, MD, aoD, ME, MF, MG, oc, MH, aoE, MI, hf, MJ, MK, ML int32
	var MM, MN, aoF, MO, MP, MQ, MR, MS, MT, MU, hg, od, oe, of, og, MV int32
	var MW, d1, aoG, aoH, MX, aoI, aoJ, aoK, aoL, aoM, aoN, aoO, aoP, aoQ, MY, aoR int32
	var aoS, oh, aoT, aoU, MZ, aoV, M0, oi, M1, cH, oj, M2, M3, M4, M5, M6 int32
	var ok, d2, M7, M8, M9, hh, hi, ol, aoW, aoX, d3, aoY, Na, Nb, Nc, om int32
	var aoZ, Nd, on, Ne, ao0, Nf, Ng, Nh, oo, Ni, ao1, Nj, hj, Nk, Nl, Nm int32
	var Nn, No, ao2, Np, Nq, Nr, Ns, Nt, Nu, Nv, hk, op, oq, or, os, Nw int32
	var Nx, d4, ao3, ao4, Ny, ao5, ao6, ao7, ao8, ao9, Nz, apa, NA, apb, NB, NC int32
	var apc, apd, ape, hl, ND, apf, apg, aph, NE, api, apj, hm, ot, apk, apl, ou int32
	var apm, apn, NF, apo, NG, app, NH, NI, NJ, apq, NK, NL, apr, aps, ov, apt int32
	var NM, ow, NN, apu, NO, NP, NQ, ox, NR, apv, NS, hn, NT, NU, NV, NW int32
	var NX, apw, NY, NZ, N0, N1, N2, N3, N4, ho, oy, oz, oA, oB, N5, N6 int32
	var d5, apx, apy, N7, apz, apA, N8, N9, Oa, apB, Ob, Oc, apC, apD, apE, Od int32
	var Oe, Of, apF, apG, apH, apI, apJ, apK, aH, bQ, apL, oC, apM, apN, Og, oD int32
	var hp, oE, apO, apP, oF, oG, oH, Oh, Oi, apQ, Oj, Ok, Ol, b2, Om, d6 int32
	var bR, ad, cd, On, ar, ce, Oo, Op, Oq, oI, Or, Os, Ot, Ou, Ov, Ow int32
	var Ox, Oy, Oz, OA, OB, OC, OD, OE, OF, OG, OH, OI, d7, apR, OJ, OK int32
	var OL, OM, ON, apS, apT, apU, apV, apW, H, oJ, S, D, OO, apX, apY, apZ int32
	var oK, OP, ap0, bE, E, OQ, ap1, OR, ap2, OS, ap3, OT, OU, OV, oL, OW int32
	var OX, ap4, w, F, N, OY, OZ, J, O0, d8, af, cf, d9, O1, ap5, ap6 int32
	var ap7, ap8, ap9, aqa, aqb, aqc, aqd, O2, aqe, aqf, aqg, O3, O4, aqh, O5, aqi int32
	var O6, aqj, aqk, aql, aqm, aqn, aqo, aqp, aqq, aqr, O7, aqs, aqt, aqu, O8, O9 int32
	var aqv, Pa, aqw, Pb, Pc, aqx, aqy, Pd, Pe, aqz, aqA, Pf, Pg, aqB, aqC, Ph int32
	var Pi, aqD, aqE, Pj, Pk, aqF, aqG, Pl, Pm, Pn, aqH, aqI, Po, Pp, aqJ, aqK int32
	var Pq, Pr, aqL, aqM, Ps, oM, Pt, aqN, aqO, Pu, Pv, aqP, aqQ, oN, Pw, aqR int32
	var aqS, Px, Py, aqT, aqU, Pz, aqV, PA, aqW, aqX, aqY, PB, PC, aqZ, aq0, PD int32
	var PE, PF, aq1, aq2, PG, aq3, PH, ea, PI, PJ, aq4, PK, PL, aq5, aq6, PM int32
	var oO, aq7, aq8, PN, PO, aq9, ara, PP, arb, arc, ard, are, arf, arg, arh, ari int32
	var arj, PQ, ark, PR, PS, arl, arm, PT, arn, PU, aro, arp, PV, PW, arq, arr int32
	var PX, ars, art, PY, PZ, aru, arv, P0, arw, arx, P1, ary, arz, arA, arB, P2 int32
	var P3, arC, arD, P4, arE, P5, P6, P7, arF, arG, arH, arI, arJ, P8, arK, P9 int32
	var arL, arM, arN, arO, arP, arQ, arR, arS, arT, Qa, arU, arV, Qb, Qc, Qd, Qe int32
	var Qf, arW, Qg, arX, arY, Qh, arZ, Qi, Qj, Qk, ar0, Ql, Qm, ar1, ar2, Qn int32
	var ar3, Qo, ar4, Qp, ar5, Qq, ar6, ar7, ar8, ar9, asa, Qr, Qs, asb, Qt, asc int32
	var Qu, asd, ase, asf, asg, Qv, ash, Qw, Qx, Qy, asi, asj, ask, asl, asm, asn int32
	var aso, asp, asq, asr, ass, Qz, ast, asu, QA, QB, asv, asw, QC, asx, asy, QD int32
	var asz, asA, QE, asB, QF, asC, asD, QG, asE, QH, asF, asG, QI, asH, asI, asJ int32
	var asK, asL, asM, asN, asO, asP, asQ, asR, asS, asT, asU, asV, asW, QJ, asX, asY int32
	var QK, asZ, QL, as0, as1, QM, as2, QN, as3, as4, QO, QP, as5, as6, QQ, as7 int32
	var as8, QR, as9, ata, atb, atc, QS, QT, atd, ate, atf, atg, ath, ati, atj, atk int32
	var atl, atm, atn, QU, ato, atp, QV, QW, QX, QY, QZ, atq, atr, ats, att, atu int32
	var atv, atw, atx, hq, aty, R, Q0, atz, atA, eb, atB, cI, aV, atC, atD, atE int32
	var oP, Q1, Q2, W, Q3, Q4, Q5, Q6, Q7, Q8, oQ, Q9, oR, a5, aI, oS int32
	var Ra, Rb, aJ, Rc, bS, cg, ch, oT, atF, atG, atH, atI, Rd, Re, Rf, atJ int32
	var atK, atL, oU, atM, atN, Rg, Rh, Ri, atO, Rj, hr, Rk, atP, atQ, Rl, atR int32
	var Rm, atS, atT, atU, Rn, atV, Ro, Rp, atW, atX, Rq, atY, Rr, atZ, at0, Rs int32
	var at1, Rt, at2, at3, Ru, Rv, at4, at5, Rw, at6, oV, at7, at8, Rx, Ry, Rz int32
	var at9, RA, aua, aub, auc, aud, RB, RC, aue, RD, auf, aug, auh, aui, auj, auk int32
	var oW, aul, aum, RE, RF, RG, aun, RH, RI, auo, aup, RJ, auq, RK, aur, aus int32
	var RL, aut, RM, RN, auu, RO, RP, RQ, RR, auv, RS, auw, aux, auy, ct, auz int32
	var hs, RT, ht, auA, auB, RU, auC, auD, RV, oX, auE, cJ, RW, auF, cK, RX int32
	var RY, RZ, R0, oY, cL, R1, ec, oZ, ed, R2, R3, R4, R5, R6, R7, o0 int32
	var R8, R9, o1, Sa, ee, Sb, hu, hv, hw, auG, auH, auI, auJ, hx, auK, auL int32
	var auM, hy, Sc, o2, Sd, o3, Se, Sf, hz, auN, auO, Sg, Sh, Si, auP, hA int32
	var Sj, Sk, auQ, auR, o4, auS, Sl, o5, Sm, auT, Sn, So, Sp, o6, Sq, auU int32
	var Sr, hB, Ss, St, Su, Sv, Sw, auV, Sx, Sy, Sz, SA, SB, SC, SD, hC int32
	var o7, o8, o9, pa, SE, SF, ef, auW, auX, SG, auY, auZ, SH, au0, au1, au2 int32
	var SI, SJ, au3, SK, au4, au5, au6, eg, pb, SL, au7, au8, SM, SN, au9, ava int32
	var SO, avb, avc, SP, b3, pc, avd, SQ, pd, SR, ave, SS, ST, SU, pe, SV int32
	var avf, SW, hD, SX, SY, SZ, S0, S1, avg, S2, S3, S4, S5, S6, S7, S8 int32
	var hE, pf, pg, ph, pi, S9, Ta, eh, avh, avi, Tb, avj, avk, Tc, Td, Te int32
	var Tf, Tg, avl, avm, avn, avo, Th, avp, Ti, Tj, Tk, Tl, Tm, Tn, cu, avq int32
	var avr, pj, To, ci, Tp, cv, Tq, Tr, Ts, Tt, Tu, Tv, Tw, Tx, Ty, Tz int32
	var TA, TB, TC, TD, TE, TF, cj, avs, TG, b4, TH, TI, cw, avt, hF, TJ int32
	var cM, TK, pk, hG, TL, TM, TN, TO, TP, TQ, hH, b5, TR, TS, TT, TU int32
	var TV, a6, TW, avu, avv, TX, TY, TZ, avw, avx, T0, avy, T1, T2, cx, pl int32
	var T3, hI, avz, cN, ei, avA, hJ, T4, T5, avB, T6, T7, T8, avC, avD, T9 int32
	var Ua, avE, avF, avG, avH, Ub, Uc, Ud, Ue, pm, pn, po, pp, avI, avJ, hK int32
	var hL, hM, Uf, avK int32
	var avL, b, B, cy, Ug, avM, avN, pq, pr, z, Uh, bT, avO, avP, avQ, avR int64
	var avS, avT, avU, avV, avW, a7, aW, ps, hN, Ui, pt, pu, pv, Uj, ej, aK int64
	var pw, hO, Uk, px, py, Ul, pz, pA, a8, pB, hP, Um, pC, pD, Un, Uo int64
	var pE, Up, Uq, Ur, Us, a9, pF, hQ, Ut, pG, pH, avX, b6, pI, hR, Uu int64
	var pJ, avY, ba, pK, hS, Uv, pL, pM, avZ, bb, pN, hT, Uw, pO, pP, av0 int64
	var Ux, Uy, bc, pQ, hU, Uz, pR, pS, av1, bd, pT, hV, UA, pU, pV, av2 int64
	var UB, UC, UD, av3, av4, UE, UF, be, pW, hW, UG, pX, pY, av5, bf, pZ int64
	var hX, UH, p0, p1, bg, p2, hY, UI, p3, p4, av6, UJ, bh, p5, hZ, UK int64
	var p6, p7, av7, bi, p8, h0, UL, p9, qa, bj, qb, h1, UM, qc, qd, UN int64
	var qe, bk, qf, h2, UO, qg, qh, bl, qi, h3, UP, qj, qk, av8, UQ, UR int64
	var US, UT, bm, ql, h4, UU, qm, qn, av9, bn, qo, h5, UV, qp, qq, UW int64
	var as, awa, bU, awb, ek, awc, awd, awe, awf, UX, UY, UZ, U0, qr, at, awg int64
	var bV, awh, el, awi, awj, awk, awl, bo, qs, h6, U1, qt, qu, awm, U2, qv int64
	var U3, bp, qw, h7, U4, qx, qy, awn, U5, bq, qz, h8, U6, qA, qB, awo int64
	var br, qC, h9, U7, qD, qE, awp, bs, qF, ia, U8, qG, qH, qI, awq, U9 int64
	var bt, qJ, ib, Va, qK, qL, awr, aws, Vb, Vc, Vd, Ve, Vf, Vg, Vh, bu int64
	var qM, ic, Vi, qN, qO, awt, Vj, Vk, Vl, Vm, qP, Vn, Vo, em, Vp, Vq int64
	var Vr, ck, awu, Vs, Vt, Vu, Vv, awv, aL, Vw, au, aww, b7, awx, qQ, en int64
	var awy, awz, awA, awB, av, awC, b8, awD, qR, eo, awE, awF, awG, awH, ep, Vx int64
	var Vy, Vz, cl, awI, VA, VB, VC, VD, awJ, aM, VE, VF, awK, cO, VG, VH int64
	var VI, VJ, qS, aw, awL, bW, awM, eq, awN, awO, awP, awQ, VK, ax, awR, bX int64
	var awS, er, awT, awU, awV, awW, awX, VL, VM, VN, VO, VP, VQ, VR, qT, ay int64
	var awY, bY, awZ, es, aw0, aw1, aw2, aw3, VS, VT, qU, bv, qV, id, VU, qW int64
	var qX, aw4, VV, bw, qY, ie, VW, qZ, q0, aw5, VX, VY, VZ, V0, V1, V2 int64
	var V3, V4, V5, V6, V7, V8, V9, Wa, Wb, Wc, Wd, We, Wf, Wg, Wh, Wi int64
	var Wj, Wk, q1, Wl, U, ig, aw6, aw7, b9, Wm, Wn, Wo, Wp, Wq, Wr, Ws int64
	var Wt, Wu, Wv, Ww, Wx, Wy, Wz, WA, WB, WC, WD, aw8, aw9, ca, WE, bx int64
	var q2, ih, WF, q3, q4, WG, WH, az, axa, bZ, axb, et, axc, axd, axe, axf int64
	var V, ii, WI, WJ, q5, by, q6, ij, WK, q7, q8, axg, WL, WM, WN, WO int64
	var WP, WQ, WR, WS, bz, q9, ik, WT, ra, rb, axh, WU, WV, WW, e, axi int64
	var l, eu, ev, axj, WX, WY, WZ, W0, W1, W2, ew, aN, rc, il, W3, rd int64
	var re, axk, ex, rf, ey, aO, rg, im, W4, rh, ri, W5, axl, W6, ez, W7 int64
	var W8, W9, eA, aP, rj, in, Xa, rk, rl, eB, axm, Xb, Xc, Xd, eC, eD int64
	var Xe, aQ, rm, io, Xf, rn, ro, axn, axo, eE, axp, axq, axr, axs, s, axt int64
	var d, eF, axu, eG, eH, eI, eJ, eK, axv, axw, axx, axy, axz, eL, eM, axA int64
	var axB, axC, axD, axE, axF, axG, axH, axI, axJ, axK, axL, axM, axN, axO, axP, axQ int64
	var axR, axS, axT, axU, axV, axW, axX, axY, axZ, ax0, ax1, ax2, ax3, ax4, ax5, ax6 int64
	var ax7, ax8, ax9, aya, ayb, ayc, ayd, eN, aye, ayf, ayg, ayh, ayi, Xg, ayj, ayk int64
	var ayl, aym, ayn, ayo, ayp, ayq, ayr, ays, Xh, ayt, ayu, ayv, ayw, ayx, ayy, ayz int64
	var ayA, ayB, ayC, ayD, ayE, ayF, ayG, ayH, ayI, ayJ, ayK, ayL, ayM, ayN, ayO, ayP int64
	var ayQ, ayR, ayS, ayT, ayU, ayV, ayW, eO, Xi, Xj, ayX, ayY, ayZ, ay0, c, ay1 int64
	var i, eP, Y, eQ, eR, Xk, cz, cm, eS, Xl, ag, ay2, bF, ay3, eT, ay4 int64
	var ay5, ay6, ay7, ay8, ah, ay9, bG, aza, eU, azb, azc, azd, aze, azf, Xm, Xn int64
	var Xo, Xp, Xq, Xr, Xs, Xt, rp, Xu, rq, Xv, Xw, Xx, rr, Xy, Xz, azg int64
	var XA, XB, XC, XD, XE, ai, azh, bH, azi, eV, azj, azk, azl, azm, azn, rs int64
	var rt, eW, ru, rv, XF, rw, aj, azo, bI, azp, eX, azq, azr, azs, azt, azu int64
	var ip, XG, XH, XI, XJ, XK, eY, XL, XM, XN, ak, azv, bJ, azw, eZ, azx int64
	var azy, azz, azA, azB, e0, e1, XO, XP, XQ, XR, XS, XT, XU, XV, rx, XW int64
	var XX, XY, ry, rz, XZ, al, azC, bK, azD, e2, azE, azF, azG, azH, azI, X0 int64
	var e3, azJ, azK, azL, azM, h, azN, X1, e4, b0, e5, X2, e6, e7, e8, e9 int64
	var fa, X3, X4, X5, X6, X7, X8, X9, Ya, Yb, aX, Yc, Yd, Ye, Yf, fb int64
	var Yg, rA, rB, rC, fc, Yh, cn, fd, Yi, Yj, fe, Yk, Yl, Ym, Yn, X int64
	var Yo, ff, iq, fg, fh, azO, azP, azQ, azR, am, azS, cP, fi, azT, fj, fk int64
	var fl, fm, ir, Yp, Yq, Yr, Ys, Yt, Yu, Yv, fn, Yw, is, ao, bA, azU int64
	var azV, azW, azX, azY, azZ, az0, az1, az2, G, az3, ap, fo, fp, az4, Yx, az5 int64
	var Yy, Yz, YA, YB, az6, aR, YC, YD, rD, it, YE, rE, rF, fq, az7, az8 int64
	var az9, aAa, t, aAb, v, YF, fr, aS, YG, YH, rG, iu, YI, rH, rI, YJ int64
	var aAc, aAd, aAe, aAf, aAg, aAh, aAi, bL, fs, ft, fu, fv, fw, fx, fy, fz int64
	var YK, YL, aAj, aAk, aAl, aAm, YM, aAn, aAo, YN, YO, rJ, aAp, rK, iv, cA int64
	_, _, _, _, _, _ = af3, amn, aoP, aph, apo, avB
	f = l3
	aA = 0
	avL = m.G0
	b = avL - 2080
	m.G0 = b
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+36)) >= 1<<48 {
		panic(oob{})
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+49)) >= 1<<48 {
		panic(oob{})
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	K = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	fA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	r = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+45)))
	x = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	A = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	O = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+40)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	L = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+33)))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+32)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+30)))
	I = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+25)))
	iw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	B = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	cy = int64(*(*uint32)(unsafe.Add(a, uint64(l1))))
	n = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	p = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+38)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+50)) >= 1<<48 {
		panic(oob{})
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	if !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+51)) >= 1<<48 {
		panic(oob{})
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	y = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	YP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if YP&1 != 0 {
		goto fj
	}
	YR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	if YR&1 == 0 {
		goto fk
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	bB = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+38)))
	ix = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+25)))
	a1 = aB ^ ix
	YV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+41)))
	YW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+40)))
	C = YV & base.B2i32(YW&15 == 0)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(co)&3) - ix {
	case 0:
		goto fl
	case 1:
		goto fm
	case 2:
		goto fn
	default:
		aa = aA
	}
k:
	o = aa
c:
	if o&1 != 0 {
		goto fo
	}
fp:
	Ug = 8
	m.StepsLeft = q - 1
	Fn17963(m, b+Ug, l1, f, l4)
	a = m.M
	q = m.StepsLeft
	YX = 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(YX)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if guarded && uint64(b+16) >= m.MaxMem || !guarded && uint64(b+16)|(m.MemSize.Load()-uint64(b+16+8)) >= 1<<48 {
		panic(oob{})
	}
	avM = *(*int64)(unsafe.Add(a, uint64(b+16)))
	*(*int64)(unsafe.Add(a, uint64(l0+Ug))) = avM
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+16)) >= 1<<48 {
		panic(oob{})
	}
	avN = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(l0))) = avN
b:
	m.G0 = b + 2080
	m.StepsLeft = q
	return
aX:
	pq = base.I64_extend_i32_u(k)
	fD = 1
	pr = l2 + base.I64_extend_i32_u(j)&255
	if K&fD != 0 {
		goto fq
	}
	z = pr
fr:
	sl = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	sm = L & 1
	if sm != 0 {
		goto A
	}
	if sl&1 == 0 {
		goto A
	}
	if 191 < uint32(g&255) {
		goto A
	}
	sn = 30
	if a2<<(uint(sn)%32)>>(uint(sn)%32) < 0 {
		bT = 1063782
		goto ax
	}
	if base.I32_wrap_i64(base.I64_extend_i32_u(a2)&3) != 1 {
		goto fs
	}
	switch k - 176 {
	case 0, 1:
		goto ft
	default:
	case 16, 17:
		bT = 1051670
		goto ax
	}
	bT = 1063782
ax:
	if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+2)) >= 1<<48 {
		panic(oob{})
	}
	YY = int32(*(*uint8)(unsafe.Add(a, uint64(bT)+1)))
	if YY|cQ&1 == 0 {
		goto A
	}
	YZ = int32(*(*uint16)(unsafe.Add(a, uint64(l1+32))))
	if guarded && uint64(b+1968) >= m.MaxMem || !guarded && uint64(b+1968)|(m.MemSize.Load()-uint64(b+1968+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+1968))) = uint16(YZ)
	avO = *(*int64)(unsafe.Add(a, uint64(l1+24)))
	if guarded && uint64(b+1960) >= m.MaxMem || !guarded && uint64(b+1960)|(m.MemSize.Load()-uint64(b+1960+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1960))) = avO
	avP = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if guarded && uint64(b+1952) >= m.MaxMem || !guarded && uint64(b+1952)|(m.MemSize.Load()-uint64(b+1952+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1952))) = avP
	avQ = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	if guarded && uint64(b+1944) >= m.MaxMem || !guarded && uint64(b+1944)|(m.MemSize.Load()-uint64(b+1944+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = avQ
	avR = *(*int64)(unsafe.Add(a, uint64(l1+43)))
	if !guarded && uint64(b+1979)|(m.MemSize.Load()-uint64(b+1979+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1979))) = avR
	if !guarded && uint64(l1+51)|(m.MemSize.Load()-uint64(l1+51+8)) >= 1<<48 {
		panic(oob{})
	}
	avS = *(*int64)(unsafe.Add(a, uint64(l1+51)))
	if !guarded && uint64(b+1987)|(m.MemSize.Load()-uint64(b+1987+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1987))) = avS
	if !guarded && uint64(l1+59)|(m.MemSize.Load()-uint64(l1+59+8)) >= 1<<48 {
		panic(oob{})
	}
	avT = *(*int64)(unsafe.Add(a, uint64(l1+59)))
	if !guarded && uint64(b+1995)|(m.MemSize.Load()-uint64(b+1995+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1995))) = avT
	if !guarded && uint64(l1+64)|(m.MemSize.Load()-uint64(l1+64+8)) >= 1<<48 {
		panic(oob{})
	}
	avU = *(*int64)(unsafe.Add(a, uint64(l1+64)))
	if !guarded && uint64(b+2000)|(m.MemSize.Load()-uint64(b+2000+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2000))) = avU
	cR = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1935)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1934)) = uint8(cR)
	*(*uint8)(unsafe.Add(a, uint64(b)+1970)) = uint8(cR)
	avV = *(*int64)(unsafe.Add(a, uint64(l1)))
	*(*int64)(unsafe.Add(a, uint64(b)+1936)) = avV
	avW = *(*int64)(unsafe.Add(a, uint64(l1+35)))
	*(*int64)(unsafe.Add(a, uint64(b)+1971)) = avW
	a7 = b + 2008
	aW = b + 1936
	Y0 = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+26)))
	if Y0&1 == cR {
		goto aY
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+48)))
	iB = int32(uint32(so) >> 6)
	if iB == 3 {
		goto aY
	}
	sp = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+46)))
	if sp == 16 {
		goto aY
	}
	Y1 = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+34)))
	if Y1&1 == 0 {
		goto fu
	}
aY:
	ps = 0
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a7))) = ps
	if !guarded && uint64(b+2024)|(m.MemSize.Load()-uint64(b+2024+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2024))) = ps
	*(*int64)(unsafe.Add(a, uint64(b+2016))) = ps
b0:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+2025)) >= 1<<48 {
		panic(oob{})
	}
	Y7 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+2024)))
	if Y7 == 0 {
		goto A
	}
	iH = int32(uint32(g)>>3) & 7
	sK = n & 1
	if sK != 0 {
		goto fv
	}
	sL = 0
fw:
	if int32(uint32(p&4)>>2) != 0 {
		goto fx
	}
	sM = 0
fy:
	fG = iH | sM
	if k&1 != 0 {
		goto fz
	}
	cT = 8
fA:
	if cT != 8 {
		cV = fG
		goto aZ
	}
	if sK != 0 {
		cV = fG
		goto aZ
	}
	cU = fG ^ 8
	if 12 <= uint32(cU) {
		goto fB
	}
	if guarded && uint64(base.I64_extend_i32_u(cU)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(cU))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(cU)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	Y8 = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(cU))+uint64(_consts[13]))))
	cV = Y8
aZ:
	fH = int32(*(*uint8)(unsafe.Add(a, uint64(b)+2017)))
	Y9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+2016)))
	pv = *(*int64)(unsafe.Add(a, uint64(b)+2008))
	Za = int32(*(*uint8)(unsafe.Add(a, uint64(bT)+1)))
	if Za != 0 {
		goto fC
	}
	if a2&3 != 0 {
		goto A
	}
	switch k {
	case 0, 1, 8, 9, 16, 17, 24, 25, 32, 33, 40, 41, 48, 49:
		goto fD
	case 2, 3, 4, 5, 6, 7, 10, 11, 12, 13, 14, 15, 18, 19, 20, 21, 22, 23, 26, 27, 28, 29, 30, 31, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 47, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 130:
		goto E
	case 128, 129, 131:
		goto fE
	default:
	}
	sQ = k - 246
	if 9 < uint32(sQ) {
		goto E
	}
	if int32(1)<<(uint(sQ)%32)&771 == 0 {
		goto E
	}
	iv = pv
	hK = iH << 5
	hL = fH | -128
	hM = cT
	cA = b + 2056
a0:
	Uf = 0
	if guarded && uint64(cA) >= m.MaxMem || !guarded && uint64(cA)|(m.MemSize.Load()-uint64(cA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cA))) = uint8(Uf)
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Uf)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = iv
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(hL)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(hM)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(Y9)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(hK)
	avK = 48
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(avK)
	goto b
a1:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(co)&3) - 1 {
	case 0:
		goto fF
	case 1:
		goto fG
	case 2:
		goto fH
	default:
	}
s:
	o = 1
	goto c
fj:
	YQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if YQ&1 == 0 {
		aa = aA
		goto k
	}
	if 192 <= uint32(Z) {
		aa = aA
		goto k
	}
	rL = 30
	if co<<(uint(rL)%32)>>(uint(rL)%32) < 0 {
		aa = aA
		goto k
	}
	fB = int32(uint32(Z)>>3) & 7
	if base.I32_wrap_i64(base.I64_extend_i32_u(co)&3) != 1 {
		goto fI
	}
	fC = y - 171
	if 28 < uint32(fC) {
		aa = aA
		goto k
	}
	if int32(1)<<(uint(fC)%32)&6357345 != 0 {
		goto fJ
	}
	if fC == 15 {
		goto fK
	}
	if fC != 28 {
		aa = aA
		goto k
	}
	o = base.B2i32(fB == 1)
	goto c
fK:
	o = base.B2i32(4 < uint32(fB))
	goto c
b1:
	o = base.B2i32(fB != 7) & base.B2i32(base.I32_extend8_s(y) < -124)
	goto c
fL:
	o = base.B2i32(uint32(fB) < 2)
	goto c
fM:
	o = base.B2i32(Z&48 == 16)
	goto c
fI:
	switch y {
	case 0, 1, 8, 9, 16, 17, 24, 25, 32, 33, 40, 41, 48, 49, 134, 135:
		aa = 1
		goto k
	case 2, 3, 4, 5, 6, 7, 10, 11, 12, 13, 14, 15, 18, 19, 20, 21, 22, 23, 26, 27, 28, 29, 30, 31, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 47, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133:
		goto b1
	default:
	}
	switch y - 246 {
	case 0, 1:
		goto fM
	default:
		goto b1
	case 8, 9:
		goto fL
	}
fJ:
	o = 1
	goto c
fk:
	YS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+32)))
	if YS&1 != 0 {
		goto fN
	}
	YT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+33)))
	if YT&1 != 0 {
		goto fO
	}
	YU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+30)))
	aY = YU & 1
	goto a1
fN:
	aY = 3
	goto a1
fO:
	aY = 2
	goto a1
a2:
	if iy == 0 {
		goto b2
	}
	if y != 119 {
		goto b2
	}
	o = base.B2i32(u&3 == 0) & C
	goto c
e:
	iy = base.B2i32(co&3 == 1)
	goto a2
fP:
	r8 = 30
	if 0 <= u<<(uint(r8)%32)>>(uint(r8)%32) {
		goto fQ
	}
	if 191 < uint32(Z) {
		goto e
	}
	o = 0
	goto c
F:
	iy = base.B2i32(co&3 == 1)
	goto a2
fR:
	if 6 <= uint32((r2-32)&255) {
		goto F
	}
	if base.B2i32(u&3 == 1)&C != 0 {
		goto e
	}
	o = 0
	goto c
fS:
	if base.B2i32(u&3 == 1)&C&a1 != 0 {
		goto e
	}
	o = 0
	goto c
fT:
	if u&3 != 1 {
		goto fU
	}
	if bB&1 == 0 {
		goto e
	}
	o = 0
	goto c
fV:
	if base.B2i32(u&3 == 1)&C&a1 != 0 {
		goto e
	}
	o = 0
	goto c
fW:
	if 192 <= uint32(Z) {
		aa = aA
		goto k
	}
	o = (base.B2i32(Z&48 != 16) | base.B2i32(u&3 != 0) | aB ^ 1) & C
	goto c
fX:
	if C == 0 {
		goto fP
	}
	goto F
fY:
	r6 = 30
	r7 = 0
	if C|base.B2i32(u<<(uint(r6)%32)>>(uint(r6)%32) < r7) == r7 {
		aa = aA
		goto k
	}
	goto e
a3:
	if aB&1 == 0 {
		goto e
	}
	o = 0
	goto c
b3:
	r5 = y & 252
	if r5 == 20 {
		goto fS
	}
	if uint32((y-74)&255) < 3 {
		goto fT
	}
	if r5 == 96 {
		goto fV
	}
	goto F
fZ:
	if base.B2i32(u&3 == 1)&C != 0 {
		goto e
	}
	o = 0
	goto c
f0:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto f1
	}
	if aB&1 == 0 {
		goto f2
	}
	if bB&1 == 0 {
		goto e
	}
	o = 0
	goto c
f3:
	if u&3 != 1 {
		goto f4
	}
	if aB&1 == 0 {
		goto f5
	}
	if bB&1 == 0 {
		goto e
	}
	o = 0
	goto c
f6:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto f7
	}
	if aB&1 == 0 {
		goto f8
	}
	if bB&1 != 0 {
		goto e
	}
	o = 0
	goto c
f9:
	if base.B2i32(u&3 == 1)&C&a1 != 0 {
		goto e
	}
	o = 0
	goto c
ga:
	r4 = 3
	if base.B2i32(u&r4 == r4)&C&a1 != 0 {
		goto e
	}
	o = 0
	goto c
gb:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto gc
	}
	if bB&1 == 0 {
		goto e
	}
	o = 0
	goto c
gd:
	r3 = 3
	if uint32(int32(uint32(Z)>>(uint(r3)%32))&7-1) < uint32(r3) {
		goto e
	}
	o = 0
	goto c
ge:
	if 247 < uint32(y) {
		goto gf
	}
	if uint32((y+32)&255) < 18 {
		goto gg
	}
	if uint32((y - -64)&255) < 27 {
		goto gh
	}
	r2 = y & 238
	if uint32((r2+96)&255) < 6 {
		goto gi
	}
	if uint32((y-122)&255) < 18 {
		goto gj
	}
	if uint32((y-91)&255) < 29 {
		goto gk
	}
	if uint32((y-72)&255) < 16 {
		goto gl
	}
	if uint32((y-16)&255) < 3 {
		goto gm
	}
	if 3 <= uint32((y-66)&255) {
		goto fR
	}
	o = 0
	goto c
gn:
	if u&3 != 1 {
		goto gp
	}
	if aB&1 == 0 {
		goto gq
	}
	if bB&1 == 0 {
		goto e
	}
	o = 0
	goto c
gr:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto gs
	}
	if bB&1 != 0 {
		goto gt
	}
	if aB&1 == 0 {
		goto gu
	}
	if uint32(Z) < 192 {
		goto e
	}
	o = 0
	goto c
gv:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto gw
	}
	if bB&1 == 0 {
		goto e
	}
	o = 0
	goto c
gx:
	if base.B2i32(u&3 == 1)&C&a1 != 0 {
		goto e
	}
	o = 0
	goto c
gy:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto gz
	}
	if uint32(Z) < 192 {
		goto e
	}
	o = 0
	goto c
gA:
	if base.B2i32(u&3 == 1)&C != 0 {
		goto e
	}
	o = 0
	goto c
gB:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto gC
	}
	if bB&1 != 0 {
		goto gD
	}
	if aB&1 != 0 {
		goto e
	}
	o = 0
	goto c
gE:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto gF
	}
	if bB&1 == 0 {
		goto e
	}
	o = 0
	goto c
gG:
	r1 = 3
	if u&r1 != r1 {
		goto gH
	}
	if aB&1 == 0 {
		goto e
	}
	o = 0
	goto c
gI:
	if u&3 == 1 {
		goto gJ
	}
	if aB&1 == 0 {
		goto e
	}
	o = 0
	goto c
gK:
	if u&3 != 0 {
		goto gL
	}
	if aB&1 == 0 {
		goto gd
	}
	o = 0
	goto c
gM:
	if u&3 != 0 {
		goto gN
	}
	if aB&1 == 0 {
		goto e
	}
	o = 0
	goto c
gO:
	r0 = int32(uint32(Z)>>3) & 7
	if 6 < uint32(r0) {
		goto gP
	}
	if int32(1)<<(uint(r0)%32)&84 != 0 {
		goto F
	}
	o = 0
	goto c
gQ:
	if C != 0 {
		goto e
	}
	o = 0
	goto c
gR:
	if C != 0 {
		goto e
	}
	o = 0
	goto c
gS:
	if aB&1 != 0 {
		goto gT
	}
	if uint32(Z) <= 191 {
		goto e
	}
	o = 0
	goto c
gU:
	if C != 0 {
		goto e
	}
	o = 0
	goto c
gV:
	if aB&1 != 0 {
		goto gW
	}
	if uint32(Z) <= 191 {
		goto e
	}
	o = 0
	goto c
gX:
	if u&3 == 1 {
		goto e
	}
	o = 0
	goto c
gY:
	if u&3 == 1 {
		goto e
	}
	o = 0
	goto c
gZ:
	if u&3 != 1 {
		goto g0
	}
	if 191 < uint32(Z) {
		goto gO
	}
	o = 0
	goto c
g1:
	rZ = 30
	if base.B2i32(0 <= (u<<(uint(rZ)%32)-1073741824)>>(uint(rZ)%32))&C != 0 {
		goto e
	}
	o = 0
	goto c
g2:
	rY = 3
	if u&rY == rY {
		goto g3
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(u)&3) - 1 {
	case 0:
		aa = aA
		goto k
	case 1:
		goto F
	default:
		goto gQ
	}
g4:
	rX = 30
	if base.B2i32(u<<(uint(rX)%32)>>(uint(rX)%32) < 0)&C != 0 {
		goto e
	}
	aa = aA
	goto k
g5:
	rW = 30
	if base.B2i32(0 <= u<<(uint(rW)%32)>>(uint(rW)%32))&C != 0 {
		goto e
	}
	o = 0
	goto c
g6:
	rU = 30
	rV = 0
	if a1&(base.B2i32(rV <= u<<(uint(rU)%32)>>(uint(rU)%32))&C) == rV {
		goto g7
	}
	if uint32(Z) < 192 {
		goto e
	}
	o = 0
	goto c
g8:
	if base.B2i32(u&3 != 0)&C != 0 {
		goto e
	}
	aa = aA
	goto k
g9:
	rT = 30
	if C|base.B2i32(u<<(uint(rT)%32)>>(uint(rT)%32) < 0) != 0 {
		goto e
	}
	aa = aA
	goto k
ha:
	if C&base.B2i32(u&3 == 1) == 0 {
		goto hb
	}
	if 191 < uint32(Z) {
		goto e
	}
	o = 0
	goto c
hc:
	if a1&(base.B2i32(u&3 == 1)&C) == 0 {
		goto hd
	}
	if 191 < uint32(Z) {
		goto e
	}
	o = 0
	goto c
he:
	if u&3 != 1 {
		goto hf
	}
	rS = 208
	if Z&rS == rS {
		goto e
	}
	o = 0
	goto c
hg:
	if base.B2i32(u&3 != 0)&C != 0 {
		goto e
	}
	aa = aA
	goto k
hh:
	rR = 30
	if base.B2i32(0 <= (u<<(uint(rR)%32)-1073741824)>>(uint(rR)%32))&C&a1 != 0 {
		goto e
	}
	o = 0
	goto c
hi:
	if base.B2i32(u&3 == 1)&C&a1 != 0 {
		goto e
	}
	o = 0
	goto c
hj:
	if a1&(base.B2i32(u&3 == 1)&C) == 0 {
		goto hk
	}
	if 191 < uint32(Z) {
		goto e
	}
	o = 0
	goto c
hl:
	if base.B2i32(u&3 == 1)&C&a1 != 0 {
		goto e
	}
	o = 0
	goto c
hm:
	rQ = 3
	if base.B2i32(u&rQ != rQ)&C != 0 {
		goto e
	}
	o = 0
	goto c
hn:
	rO = 30
	rP = 0
	if C&base.B2i32(rP <= u<<(uint(rO)%32)>>(uint(rO)%32)) == rP {
		goto ho
	}
	if 191 < uint32(Z) {
		goto e
	}
	o = 0
	goto c
hp:
	rM = 30
	rN = 0
	if C&base.B2i32(rN <= u<<(uint(rM)%32)>>(uint(rM)%32)) == rN {
		goto hq
	}
	if uint32(Z) < 192 {
		goto e
	}
	o = 0
	goto c
hr:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(u)&3) - 1 {
	case 0:
		goto gS
	case 1:
		goto gR
	case 2:
		aa = aA
		goto k
	default:
		goto a3
	}
hs:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(u)&3) - 1 {
	case 0:
		goto gV
	case 1, 2:
		goto gU
	default:
		goto a3
	}
fn:
	switch y {
	case 0, 1:
		goto f6
	case 2, 3, 4, 5, 7, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 26, 27, 28, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		goto b3
	case 6, 24, 56:
		goto f3
	case 8, 9:
		goto fZ
	case 25, 57:
		goto f0
	case 29:
		goto gb
	default:
	}
	switch y - 223 {
	case 0:
		goto f9
	default:
		goto b3
	case 17:
		goto ga
	}
fm:
	switch y - 19 {
	case 0:
		goto gE
	case 1, 2, 8, 12, 19, 20, 122, 124, 129, 130, 225:
		aa = aA
		goto k
	case 3, 35:
		goto gn
	case 4:
		goto gA
	case 5, 69, 70, 101, 102:
		goto gv
	case 6:
		goto gB
	case 7, 71:
		goto gr
	default:
		goto ge
	case 23:
		goto gy
	case 200:
		goto gx
	case 223:
		goto gM
	case 224:
		goto gK
	case 226:
		goto gI
	case 227:
		goto gG
	case 228:
		goto a3
	}
fl:
	switch y - 16 {
	case 0, 1:
		goto fX
	case 2:
		goto hs
	case 3, 7:
		goto g6
	default:
		iy = ix
		goto a2
	case 6:
		goto hr
	case 24, 25:
		goto g5
	case 27:
		goto hp
	case 28, 29:
		goto g4
	case 64:
		goto hn
	case 65:
		goto fY
	case 66, 67:
		goto g2
	case 74:
		goto g9
	case 75:
		goto hm
	case 94:
		goto hi
	case 95, 111:
		goto g1
	case 96:
		goto hg
	case 97, 98:
		goto gZ
	case 99:
		goto he
	case 110:
		goto hh
	case 158:
		goto fW
	case 181:
		goto hc
	case 198:
		goto hl
	case 199:
		goto ha
	case 200, 201, 204, 205, 216, 217, 220, 221:
		goto gX
	case 214:
		goto g8
	case 228, 229:
		goto gY
	case 231:
		goto hj
	}
hq:
	o = 0
	goto c
ho:
	o = 0
	goto c
hk:
	o = 0
	goto c
hf:
	o = 0
	goto c
hd:
	o = 0
	goto c
hb:
	o = 0
	goto c
g7:
	o = 0
	goto c
g3:
	o = 0
	goto c
g0:
	o = 0
	goto c
gW:
	o = 0
	goto c
gT:
	o = 0
	goto c
gP:
	o = 0
	goto c
gN:
	o = 0
	goto c
gL:
	o = 0
	goto c
gJ:
	o = 0
	goto c
gH:
	o = 0
	goto c
gF:
	o = 0
	goto c
gC:
	o = 0
	goto c
gD:
	o = 0
	goto c
gz:
	o = 0
	goto c
gw:
	o = 0
	goto c
gs:
	o = 0
	goto c
gt:
	o = 0
	goto c
gu:
	o = 0
	goto c
gp:
	o = 0
	goto c
gq:
	o = 0
	goto c
gf:
	o = 0
	goto c
gg:
	o = 0
	goto c
gh:
	o = 0
	goto c
gi:
	o = 0
	goto c
gj:
	o = 0
	goto c
gk:
	o = 0
	goto c
gl:
	o = 0
	goto c
gm:
	o = 0
	goto c
gc:
	o = 0
	goto c
f7:
	o = 0
	goto c
f8:
	o = 0
	goto c
f4:
	o = 0
	goto c
f5:
	o = 0
	goto c
f1:
	o = 0
	goto c
f2:
	o = 0
	goto c
fU:
	o = 0
	goto c
fQ:
	o = 0
	goto c
b2:
	r9 = co & 3
	if r9 != 2 {
		goto b4
	}
	if y&254 != 14 {
		goto b4
	}
	sa = 0
	if base.B2i32(u&3 == 1)&C == sa {
		aa = sa
		goto k
	}
	o = bB ^ 1
	goto c
b4:
	sb = 1
	if r9 != 3 {
		aa = sb
		goto k
	}
	if 3 <= uint32((y-32)&255) {
		aa = sb
		goto k
	}
	aa = base.B2i32(u&3 == 1) & a1
	goto k
G:
	if aY == 1 {
		goto s
	}
	o = 0
	goto c
a4:
	si = 30
	if 0 <= aY<<(uint(si)%32)>>(uint(si)%32) {
		goto s
	}
	o = 0
	goto c
b5:
	sh = 30
	if 0 <= aY<<(uint(sh)%32)>>(uint(sh)%32) {
		goto s
	}
	o = 0
	goto c
b6:
	sf = y & 252
	iz = 255
	sg = 253
	if base.B2i32(sf != 96)&(base.B2i32(uint32((y-15)&iz) < 249)&base.B2i32(uint32((y-35)&iz) < uint32(sg))&base.B2i32(sf != 20)&base.B2i32(uint32((y-67)&iz) < uint32(sg))) != 0 {
		goto s
	}
	if aY == 1 {
		goto s
	}
	o = 0
	goto c
ht:
	if aY == 0 {
		goto s
	}
	o = 0
	goto c
hu:
	se = 30
	if 0 <= aY<<(uint(se)%32)>>(uint(se)%32) {
		goto s
	}
	o = 0
	goto c
b7:
	if uint32(y) < 12 {
		goto b5
	}
	if uint32((y-28)&255) < 3 {
		goto b5
	}
	if uint32((y+37)&255) < 5 {
		goto G
	}
	if uint32((y-55)&255) < 11 {
		goto G
	}
	if y&252 == 40 {
		goto G
	}
	if uint32((y&238-32)&255) < 6 {
		goto G
	}
	if uint32((y+50)&255) < 250 {
		goto s
	}
	if aY == 0 {
		goto s
	}
	o = 0
	goto c
b8:
	if y&252 == 84 {
		goto a4
	}
	cB = 255
	if base.B2i32(uint32((y-108)&cB) < 244)&base.B2i32(uint32((y-119)&cB) < 250)&base.B2i32(uint32((y+42)&cB) < 251)&base.B2i32(uint32((y+26)&cB) < 241)&base.B2i32(uint32((y+16)&cB) < 247)&base.B2i32(uint32((y+1)&cB) < 242) != 0 {
		goto s
	}
	sd = 30
	if 0 <= aY<<(uint(sd)%32)>>(uint(sd)%32) {
		goto s
	}
	o = 0
	goto c
hv:
	if y == 198 {
		goto a4
	}
	goto b8
hw:
	if aY == 1 {
		goto s
	}
	o = 0
	goto c
hx:
	sc = 30
	if 0 <= aY<<(uint(sc)%32)>>(uint(sc)%32) {
		goto s
	}
	o = 0
	goto c
fH:
	switch y - 204 {
	case 0:
		goto ht
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		goto b6
	case 19:
		goto hy
	default:
	}
	if y == 15 {
		goto hu
	}
	if y != 68 {
		goto b6
	}
hy:
	if aY == 1 {
		goto s
	}
	o = 0
	goto c
fG:
	if 23 < uint32(y) {
		goto b7
	}
	if int32(1)<<(uint(y)%32)&11599872 == 0 {
		goto b7
	}
	goto G
fF:
	switch y - 20 {
	case 0, 1, 20, 21, 23, 26, 27, 60:
		goto a4
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 22, 24, 25, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87:
		goto b8
	case 88, 89:
		goto hw
	case 90:
		goto hx
	default:
		goto hv
	}
fo:
	iA = L ^ 1
	a2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	sj = 0
	sk = iA & base.B2i32(a2&3 == sj)
	if sk == sj {
		goto aX
	}
	if k != 130 {
		goto aX
	}
	if K&1 != 0 {
		goto aX
	}
	goto fp
fq:
	z = pr & 4294967295
	goto fr
hz:
	iv = pv
	hK = cV | k<<2&992
	hL = fH
	hM = cT
	cA = b + 2040
	goto a0
a5:
	avI = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(avI)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = rK
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(pn)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(pp)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(po)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(pm)
	avJ = 59
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(avJ)
	goto b
b9:
	rK = 0
	pm = Ub
	pn = Uc
	po = Ue
	pp = Ud & 127
	goto a5
hA:
	avF = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(avF)
	avG = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1945)))
	avH = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1944)))
	aAp = *(*int64)(unsafe.Add(a, uint64(b)+1936))
	rK = aAp
	pm = int32(uint32(g)>>3) & 7
	pn = avG
	po = avH
	pp = cc | -128
	goto a5
q:
	Zm = 0
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+24)) = uint8(Zm)
	if sk != 0 {
		goto hB
	}
	if aF == 0 {
		goto hC
	}
	EA = a2 & 3
	if iA&base.B2i32(EA == 2) != 0 {
		goto hD
	}
	if iA&base.B2i32(EA == 3) == 0 {
		goto ca
	}
	if k != 15 {
		goto ca
	}
	if a0&1 == 0 {
		goto a
	}
	if aZ&1 != 0 {
		goto a
	}
	if bM&1 != 0 {
		goto a
	}
	if uint32(g&255) < 192 {
		goto a
	}
	if l5&4 == 0 {
		goto a
	}
	if L&1 != 0 {
		goto hE
	}
	EC = n & 1
	if EC != 0 {
		goto hF
	}
	ED = 0
hG:
	if int32(uint32(p&4)>>2) != 0 {
		goto hH
	}
	EE = 0
hI:
	lZ = int32(uint32(g)>>3)&7 | EE
	EF = EC & p
hJ:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	afZ = 62
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(afZ)
	af0 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(af0)
	EG = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(EG)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = B & 255
	af1 = lZ & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(af1)
	af2 = g&7 | EF<<3 | lZ<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(af2)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1065)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1064)) = uint8(EG)
	goto b
A:
	aT = base.B2i32(a2&3 != 1)
	if sm != 0 {
		aE = aT
		aF = fD
		goto q
	}
	if a2&3 != 1 {
		aE = aT
		aF = fD
		goto q
	}
	cC = 0
	if a0&1 != 0 {
		aE = aT
		aF = cC
		goto q
	}
	if aZ&1 != 0 {
		aE = aT
		aF = cC
		goto q
	}
	if bM&1 != 0 {
		aE = aT
		aF = cC
		goto q
	}
	if cQ&1 != 0 {
		aE = aT
		aF = cC
		goto q
	}
	bN = 0
	if k == 119 {
		rK = 0
		pm = bN
		pn = bN
		po = bN
		pp = 29
		goto a5
	}
	if sl&1 == 0 {
		aE = aT
		aF = cC
		goto q
	}
	Zb = int32(*(*uint16)(unsafe.Add(a, uint64(l1)+27)))
	iI = Zb & 256
	if K&1 == 0 {
		goto hK
	}
	iJ = cC
hL:
	switch k - 110 {
	case 0:
		goto hM
	case 1:
		aC = bN
		aD = 4
		goto r
	case 2, 86, 87, 105:
		goto hN
	case 3, 4, 5:
		goto hO
	case 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 88, 89, 90, 91, 92, 93, 94, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104:
		goto hP
	case 16:
		goto hQ
	case 17:
		goto hR
	default:
	}
	if k == 231 {
		goto hS
	}
hP:
	ej = pq << 1
	if guarded && uint64(ej) >= m.MaxMem || !guarded && uint64(ej)|(m.MemSize.Load()-uint64(ej+int64(_consts[14]))) >= 1<<48 {
		panic(oob{})
	}
	Zc = int32(*(*uint8)(unsafe.Add(a, uint64(ej)+uint64(_consts[15]))))
	if Zc != 0 {
		goto hT
	}
	aE = aT
	aF = 0
	goto q
fs:
	if k&254 == 134 {
		goto hU
	}
	Uh = 1063782
hV:
	bT = Uh
	goto ax
hU:
	Uh = 1051668
	goto hV
ft:
	bT = 1051672
	goto ax
fu:
	sq = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+47)))
	sr = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+44)))
	ss = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+36)))
	iC = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+29)))
	st = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+28)))
	hN = *(*int64)(unsafe.Add(a, uint64(aW)))
	Y2 = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+27)))
	if Y2&1 == 0 {
		goto hW
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+37)))
	if ss&1 != 0 {
		goto hX
	}
	if int32(uint32(iC&2)>>1) != 0 {
		goto hY
	}
	sv = 0
hZ:
	sw = st & 1
	if sw != 0 {
		goto h0
	}
	sx = 0
h1:
	sA = int32(uint32(fE)>>3)&7 | sx
	sB = sw & iC
h2:
	sC = 3
	sD = fE & 7
	sE = sB<<(uint(sC)%32) | sD
	if iB&sC != 0 {
		goto h3
	}
	sF = 16
h4:
	if sD == 5 {
		goto h5
	}
	sG = sE
h6:
	fF = sG
	iD = int32(uint32(fE)>>1) & 96
	pt = hN
	iE = sA & 15
cb:
	iF = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+24)))
	switch iF {
	case 0:
		cS = iF
		goto H
	default:
	case 5:
		goto h7
	case 6:
		goto h8
	}
	iG = 0
	if sq&1 == iG {
		cS = iG
		goto H
	}
	sH = 4
	if fF&30 == sH {
		goto h9
	}
	sI = sH
ia:
	if iF == sI {
		cS = iG
		goto H
	}
	pu = 0
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a7))) = pu
	if !guarded && uint64(b+2024)|(m.MemSize.Load()-uint64(b+2024+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+2024))) = pu
	*(*int64)(unsafe.Add(a, uint64(b+2016))) = pu
	goto b0
hX:
	sz = 3
	Y3 = int32(*(*uint8)(unsafe.Add(a, uint64(aW)+43)))
	sA = int32(uint32(fE)>>(uint(sz)%32))&7 | Y3<<(uint(sz)%32)
	sB = sr & 1
	goto h2
cc:
	if ss&1 != 0 {
		goto ib
	}
	sy = iC & st & 1
ic:
	fF = sy<<3 | su
	iD = cR
	pt = hN
	iE = 4
	goto cb
hW:
	su = so & 7
	if iB != 0 {
		goto cc
	}
	if su != 5 {
		goto cc
	}
	if sq&1 != 0 {
		goto id
	}
	Ui = z + hN
ie:
	fF = 17
	iD = cR
	pt = Ui
	iE = 4
	goto cb
id:
	Ui = hN & 4294967295
	goto ie
hY:
	sv = 8
	goto hZ
h0:
	sx = sv
	goto h1
ib:
	sy = sr & 1
	goto ic
h3:
	sF = sE
	goto h4
h5:
	sG = sF
	goto h6
H:
	Y4 = 1
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a7)+16)) = uint8(Y4)
	*(*int64)(unsafe.Add(a, uint64(a7))) = pt
	Y5 = cS | iE
	*(*uint8)(unsafe.Add(a, uint64(a7)+9)) = uint8(Y5)
	if sp == 32 {
		goto ig
	}
	sJ = 0
ih:
	Y6 = sJ | iD | fF
	*(*uint8)(unsafe.Add(a, uint64(a7)+8)) = uint8(Y6)
	goto b0
h8:
	cS = 16
	goto H
h7:
	cS = 32
	goto H
h9:
	sI = 3
	goto ia
ig:
	sJ = -128
	goto ih
fv:
	sL = 8
	goto fw
fx:
	sM = sL
	goto fy
fz:
	cT = r
	goto fA
fB:
	cV = fG + 12
	goto aZ
fC:
	sN = int32(*(*uint8)(unsafe.Add(a, uint64(bT))))
	if cQ&1 != 0 {
		goto ii
	}
	sO = 0
ij:
	if sN != 0 {
		goto ik
	}
	sP = -128
il:
	iv = pv
	hK = sN<<5 | sP | cV
	hL = fH | -64
	hM = cT
	cA = b + 2032
	goto a0
ii:
	sO = -128
	goto ij
ik:
	sP = sO
	goto il
E:
	aE = 1
	aF = fD
	goto q
fD:
	if k&240 != 16 {
		goto hz
	}
	goto E
fE:
	if g&48 == 16 {
		goto E
	}
	if k == 131 {
		goto im
	}
	Uj = B << 32
in:
	if k == 128 {
		goto io
	}
	sR = r
ip:
	iv = Uj | cy
	hK = iH << 5
	hL = fH | 64
	hM = sR
	cA = b + 2048
	goto a0
im:
	Uj = B << 56 >> 24
	goto in
io:
	sR = 8
	goto ip
hK:
	iJ = int32(uint32(p&8)>>3) & base.B2i32(iI != 0)
	goto hL
iq:
	fJ = 0
	aK = b + 1936
	Ze = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if Ze&1 == fJ {
		goto a6
	}
	s2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	iO = int32(uint32(s2) >> 6)
	if iO == 3 {
		goto a6
	}
	s3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if s3 == 16 {
		goto a6
	}
	Zf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if Zf&1 == 0 {
		goto ir
	}
a6:
	pw = 0
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK))) = pw
	if !guarded && uint64(b+1952)|(m.MemSize.Load()-uint64(b+1952+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1952))) = pw
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = pw
cd:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1953)) >= 1<<48 {
		panic(oob{})
	}
	Zl = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1952)))
	if Zl != 0 {
		goto hA
	}
	aE = aT
	aF = fJ
	goto q
a7:
	if p&1 != 0 {
		goto is
	}
	s0 = 0
it:
	if iI != 0 {
		goto iu
	}
	s1 = 0
iv:
	Ub = iL
	Uc = iM
	Ud = iN
	Ue = g&7 | s1
	goto b9
ay:
	if uint32(g&255) < 192 {
		goto iq
	}
	if 2 <= uint32((cc+57)&127) {
		goto iw
	}
	if int32(uint32(p&4)>>2) != 0 {
		goto ix
	}
	sW = 0
iy:
	if iI != 0 {
		goto iz
	}
	sX = 0
iA:
	sY = int32(uint32(g)>>3)&7 | sX
	if cX != 0 {
		iL = sY
		iM = cD
		iN = cc
		goto a7
	}
	sZ = sY
iB:
	Ub = sZ
	Uc = cD
	Ud = cc
	Ue = g & 7
	goto b9
r:
	cD = aC
	cc = aD
	cX = 0
	goto ay
iC:
	aC = cb
	aD = 68
	goto r
iD:
	aC = cb
	aD = 16
	goto r
iE:
	aC = cb
	aD = 15
	goto r
ce:
	sT = 1
	sU = cW & 127
	if uint32(sU) < 4 {
		cD = bN
		cc = cW
		cX = sT
		goto ay
	}
	if sU != 73 {
		aC = bN
		aD = cW
		goto r
	}
	cD = bN
	cc = cW
	cX = sT
	goto ay
hS:
	if 191 < uint32(g&255) {
		goto iF
	}
	aC = bN
	aD = 74
	goto r
iG:
	iL = int32(uint32(g)>>3) & 7
	iM = fI
	iN = 73
	goto a7
iH:
	aC = cb
	aD = 25
	goto r
iI:
	aC = cb
	aD = 26
	goto r
hT:
	Zd = int32(*(*uint8)(unsafe.Add(a, uint64(ej+1051156))))
	cW = Zd
	goto ce
iJ:
	fI = base.I32_wrap_i64(B)
	switch k - 196 {
	case 0:
		goto iG
	case 1:
		goto iK
	default:
	}
	if k != 112 {
		goto iL
	}
	aC = fI
	aD = 70
	goto r
iM:
	switch k - 114 {
	case 0:
		goto iE
	case 1:
		aC = cb
		aD = 13
		goto r
	default:
		goto iH
	}
iN:
	switch k - 113 {
	case 0:
		goto iC
	case 1:
		aC = cb
		aD = 69
		goto r
	default:
		aE = aT
		aF = iK
		goto q
	}
iO:
	switch k - 114 {
	case 0:
		goto iD
	case 1:
		aC = cb
		aD = 14
		goto r
	default:
		goto iI
	}
hN:
	if 192 <= uint32(g&255) {
		goto iJ
	}
	aE = aT
	aF = 0
	goto q
hO:
	iK = 0
	if uint32(g&255) < 192 {
		aE = aT
		aF = iK
		goto q
	}
	cb = base.I32_wrap_i64(B)
	switch int32(uint32(g)>>3)&7 - 2 {
	case 0:
		goto iO
	default:
		aE = aT
		aF = iK
		goto q
	case 2:
		goto iN
	case 4:
		goto iM
	}
hR:
	aC = bN
	aD = 5
	goto r
hQ:
	if iJ != 0 {
		goto iP
	}
	sS = 2
iQ:
	cD = bN
	cc = sS
	cX = 1
	goto ay
hM:
	cW = iJ
	goto ce
iP:
	sS = 3
	goto iQ
iL:
	aC = fI
	aD = 71
	goto r
iK:
	aC = fI
	aD = 72
	goto r
iF:
	aE = aT
	aF = 0
	goto q
iw:
	sV = int32(uint32(g)>>3) & 7
	if cX == 0 {
		sZ = sV
		goto iB
	}
	iL = sV
	iM = cD
	iN = cc
	goto a7
ix:
	sW = 8
	goto iy
iz:
	sX = sW
	goto iA
is:
	s0 = 8
	goto it
iu:
	s1 = s0
	goto iv
ir:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	s5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	s6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	iP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	s7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hO = *(*int64)(unsafe.Add(a, uint64(l1)))
	Zg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if Zg&1 == 0 {
		goto iR
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if s6&1 != 0 {
		goto iS
	}
	if int32(uint32(iP&2)>>1) != 0 {
		goto iT
	}
	s9 = 0
iU:
	ta = s7 & 1
	if ta != 0 {
		goto iV
	}
	tb = 0
iW:
	te = int32(uint32(fK)>>3)&7 | tb
	tf = ta & iP
iX:
	tg = 3
	th = fK & 7
	ti = tf<<(uint(tg)%32) | th
	if iO&tg != 0 {
		goto iY
	}
	tj = 16
iZ:
	if th == 5 {
		goto i0
	}
	tk = ti
i1:
	fL = tk
	iQ = int32(uint32(fK)>>1) & 96
	px = hO
	iR = te & 15
cf:
	iS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch iS {
	case 0:
		cY = iS
		goto I
	default:
	case 5:
		goto i2
	case 6:
		goto i3
	}
	iT = 0
	if s4&1 == iT {
		cY = iT
		goto I
	}
	tl = 4
	if fL&30 == tl {
		goto i4
	}
	tm = tl
i5:
	if iS == tm {
		cY = iT
		goto I
	}
	py = 0
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK))) = py
	if !guarded && uint64(b+1952)|(m.MemSize.Load()-uint64(b+1952+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1952))) = py
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = py
	goto cd
iS:
	td = 3
	Zh = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	te = int32(uint32(fK)>>(uint(td)%32))&7 | Zh<<(uint(td)%32)
	tf = s5 & 1
	goto iX
cg:
	if s6&1 != 0 {
		goto i6
	}
	tc = iP & s7 & 1
i7:
	fL = tc<<3 | s8
	iQ = fJ
	px = hO
	iR = 4
	goto cf
iR:
	s8 = s2 & 7
	if iO != 0 {
		goto cg
	}
	if s8 != 5 {
		goto cg
	}
	if s4&1 != 0 {
		goto i8
	}
	Uk = z + hO
i9:
	fL = 17
	iQ = fJ
	px = Uk
	iR = 4
	goto cf
i8:
	Uk = hO & 4294967295
	goto i9
iT:
	s9 = 8
	goto iU
iV:
	tb = s9
	goto iW
i6:
	tc = s5 & 1
	goto i7
iY:
	tj = ti
	goto iZ
i0:
	tk = tj
	goto i1
I:
	Zi = 1
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aK)+16)) = uint8(Zi)
	*(*int64)(unsafe.Add(a, uint64(aK))) = px
	Zj = cY | iR
	*(*uint8)(unsafe.Add(a, uint64(aK)+9)) = uint8(Zj)
	if s3 == 32 {
		goto ja
	}
	tn = 0
jb:
	Zk = tn | iQ | fL
	*(*uint8)(unsafe.Add(a, uint64(aK)+8)) = uint8(Zk)
	goto cd
i3:
	cY = 16
	goto I
i2:
	cY = 32
	goto I
i4:
	tm = 3
	goto i5
ja:
	tn = -128
	goto jb
jc:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	avD = 28
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(avD)
	T9 = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(T9)
	Ua = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Ua)
	*(*uint16)(unsafe.Add(a, uint64(l0)+2)) = uint16(Ua)
	avE = k & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(avE)
	YO = z + base.I64_extend8_s(B)
	if K&T9 != 0 {
		goto jd
	}
	rJ = YO
je:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = rJ
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = rJ
	goto b
az:
	T4 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(T4)
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(nX)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(T4)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if 161 < uint32(k) {
		goto jf
	}
	T5 = 19
jg:
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(T5)
	avB = base.B2i32(fA == 32)
	if fA == 32 {
		goto jh
	}
	YN = B
ji:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = YN
	if fA == 32 {
		goto jj
	}
	T6 = 16
jk:
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(T6)
	if iw == 6 {
		goto jl
	}
	T7 = 4
jm:
	if iw == 5 {
		goto jn
	}
	T8 = T7
jo:
	avC = T8 | hJ
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(avC)
	goto b
a:
	e = b + 1632
	LN = 0
	axi = m.G0
	l = axi - 240
	m.G0 = l
	an7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	if an7&1 == LN {
		goto jp
	}
jq:
	eu = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = eu
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = eu
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = eu
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = eu
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = eu
j:
	m.G0 = l + 240
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1665)) >= 1<<48 {
		panic(oob{})
	}
	apH = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1664)))
	if apH != 0 {
		goto jr
	}
	s = b + 1672
	axt = m.G0
	d = axt - 720
	m.G0 = d
	apI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if apI&1 != 0 {
		goto js
	}
jt:
	eF = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eF
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eF
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eF
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eF
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eF
h:
	m.G0 = d + 720
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1705)) >= 1<<48 {
		panic(oob{})
	}
	apU = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1704)))
	if apU != 0 {
		goto ju
	}
	c = b + 1712
	ay1 = m.G0
	i = ay1 - 528
	m.G0 = i
	apV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if apV&1 != 0 {
		goto jv
	}
jw:
	eP = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = eP
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = eP
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = eP
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = eP
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = eP
f:
	m.G0 = i + 528
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1745)) >= 1<<48 {
		panic(oob{})
	}
	atw = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1744)))
	if atw != 0 {
		goto jx
	}
	h = b + 1752
	azN = m.G0
	X1 = azN - 112
	m.G0 = X1
	atx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if atx&1 != 0 {
		goto jy
	}
jz:
	e4 = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = e4
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = e4
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = e4
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = e4
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = e4
i:
	m.G0 = X1 + 112
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1785)) >= 1<<48 {
		panic(oob{})
	}
	aux = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1784)))
	if aux != 0 {
		goto jA
	}
	am = b + 1792
	azS = m.G0
	cP = azS - 192
	m.G0 = cP
	auy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if auy&1 == 0 {
		goto ch
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	if uint32(ct) < 192 {
		goto ch
	}
	auz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	if auz&3 == 1 {
		goto jB
	}
ch:
	fi = 0
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am))) = fi
	if !guarded && uint64(b+1824)|(m.MemSize.Load()-uint64(b+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1824))) = fi
	*(*int64)(unsafe.Add(a, uint64(b+1816))) = fi
	*(*int64)(unsafe.Add(a, uint64(b+1808))) = fi
	*(*int64)(unsafe.Add(a, uint64(b+1800))) = fi
J:
	m.G0 = cP + 192
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1825)) >= 1<<48 {
		panic(oob{})
	}
	auJ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1824)))
	if auJ != 0 {
		goto jC
	}
	G = b + 1832
	az3 = m.G0
	ap = az3 - 32
	m.G0 = ap
	hx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	if hx&1 == 0 {
		goto aA
	}
	auK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	if auK&3 != 2 {
		goto aA
	}
	auL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	if auL&3 != 1 {
		goto aA
	}
	auM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if auM&1 == 0 {
		goto aA
	}
	if l5&8 != 0 {
		goto jD
	}
aA:
	fo = 0
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = fo
	if !guarded && uint64(b+1864)|(m.MemSize.Load()-uint64(b+1864+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1864))) = fo
	*(*int64)(unsafe.Add(a, uint64(b+1856))) = fo
	*(*int64)(unsafe.Add(a, uint64(b+1848))) = fo
	*(*int64)(unsafe.Add(a, uint64(b+1840))) = fo
aB:
	m.G0 = ap + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1865)) >= 1<<48 {
		panic(oob{})
	}
	au5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1864)))
	if au5 != 0 {
		goto jE
	}
	t = b + 1872
	aAb = m.G0
	v = aAb - 144
	m.G0 = v
	au6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if au6&1 == 0 {
		goto ci
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	if 191 < uint32(eg) {
		goto ci
	}
	pb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	SL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	au7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	au8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	SM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	SN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+40)))
	au9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	ava = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+38)))
	SO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	avb = int32(*(*uint16)(unsafe.Add(a, uint64(l1)+27)))
	avc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+25)))
	YF = int64(*(*uint32)(unsafe.Add(a, uint64(l1))))
	SP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	if b3&1 != 0 {
		goto cj
	}
	if SP&3 != 0 {
		goto cj
	}
ci:
	fr = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = fr
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = fr
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = fr
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = fr
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = fr
w:
	m.G0 = v + 144
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1905)) >= 1<<48 {
		panic(oob{})
	}
	avx = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1904)))
	if avx != 0 {
		goto jF
	}
	T0 = 0
	avy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	if avy&1 != 0 {
		cN = T0
		goto B
	}
	T1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	T2 = 30
	if T1<<(uint(T2)%32)>>(uint(T2)%32) < 0 {
		cN = T0
		goto B
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	pl = base.I32_extend8_s(cx)
	if base.I32_wrap_i64(base.I64_extend_i32_u(T1)&3) != 1 {
		goto jG
	}
	hI = 1
	if uint32(cx) <= 184 {
		goto jH
	}
	if cx == 185 {
		cN = hI
		goto B
	}
	if cx == 255 {
		cN = hI
		goto B
	}
ck:
	ei = base.B2i32(pl < -112)
aC:
	m.StepsLeft = q - 1
	Fn17963(m, b+1912, l1, f, l4)
	a = m.M
	q = m.StepsLeft
	avA = ei & 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(avA)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if !guarded && uint64(b+1920)|(m.MemSize.Load()-uint64(b+1920+8)) >= 1<<48 {
		panic(oob{})
	}
	aAn = *(*int64)(unsafe.Add(a, uint64(b+1920)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = aAn
	aAo = *(*int64)(unsafe.Add(a, uint64(b)+1912))
	*(*int64)(unsafe.Add(a, uint64(l0))) = aAo
	goto b
jI:
	if fA == 16 {
		goto a
	}
	if cQ&1 != 0 {
		goto a
	}
	if K&1 != 0 {
		goto jJ
	}
jK:
	if k&1 != 0 {
		goto jL
	}
	nX = 8
jM:
	switch nX - 8 {
	case 0:
		hJ = 0
		goto az
	default:
	case 8:
		goto jN
	case 24:
		goto jO
	}
	hJ = 192
	goto az
a8:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(jk)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(nW)
	WW = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WW
	an5 = 2048
	*(*uint16)(unsafe.Add(a, uint64(l0)+2)) = uint16(an5)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WW
	an6 = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(an6)
	goto b
jP:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	an2 = 14
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(an2)
	WV = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WV
	LK = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(LK)
	LL = 1
	an3 = c3 & LL
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(an3)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WV
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(LK)
	if L&LL != 0 {
		goto jQ
	}
	LM = n & p
jR:
	an4 = (g&7 | LM<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(an4)
	goto b
cl:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = pA
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	LJ = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(LJ)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(LJ)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	an1 = g&7 | LI<<3
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(an1)
	goto b
jS:
	LH = 3
	an0 = (int32(uint32(g)>>(uint(LH)%32))&7 | A<<(uint(LH)%32)) & 15
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(an0)
	LI = x & 1
	goto cl
aD:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(g8)
	WU = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WU
	LG = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(LG)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WU
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(LG)
	goto b
cm:
	LE = 3
	nV = int32(uint32(g)>>(uint(LE)%32))&7 | LD<<(uint(LE)%32)
	if n&1 != 0 {
		g8 = nV
		goto aD
	}
	LF = 12
	dV = nV ^ 8
	if uint32(LF) <= uint32(dV) {
		g8 = nV + LF
		goto aD
	}
	if guarded && uint64(base.I64_extend_i32_u(dV)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dV))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dV)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	anZ = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dV))+uint64(_consts[13]))))
	g8 = anZ
	goto aD
aE:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av5
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(abp)
	anW = 42
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(anW)
	LC = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(LC)
	anX = abo | 64
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(anX)
	anY = g7 | 128
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(anY)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+257)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+256)) = uint8(LC)
	goto b
jT:
	if guarded && uint64(base.I64_extend_i32_u(da)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(da))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(da)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	anV = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(da))+uint64(_consts[13]))))
	g7 = anV
	goto aE
cn:
	LB = 3
	g7 = int32(uint32(g)>>(uint(LB)%32))&7 | LA<<(uint(LB)%32)
	goto aE
jU:
	LA = A & 1
	goto cn
aF:
	anS = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(anS)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = axh
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(db)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(anO)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(nO)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	anT = anN | g6
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(anT)
	anU = 21 - j0
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(anU)
	goto b
jV:
	g6 = 192
	goto aF
jW:
	g6 = 128
	goto aF
jX:
	g6 = 64
	goto aF
a9:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(db)
	anP = 1
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(anP)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = 0
	anQ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(anQ)
	if j0 != 0 {
		goto jY
	}
	Ly = g4
jZ:
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(Ly)
	if j0 != 0 {
		goto j0
	}
	Lz = g5
j1:
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(Lz)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = 0
	anR = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(anR)
	goto b
j2:
	if L&1 != 0 {
		goto j3
	}
	Lv = n & p
j4:
	Lw = g&7 | Lv<<3
	if n&1 != 0 {
		goto co
	}
	Lx = Lw & 15
	if int32(1)<<(uint(Lx)%32)&65295 != 0 {
		goto co
	}
	g4 = dT
	g5 = Lx + 12
	goto a9
ba:
	g1 = 0
	bz = b + 264
	anF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if anF&1 == g1 {
		goto bb
	}
	K9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	nP = int32(uint32(K9) >> 6)
	if nP == 3 {
		goto bb
	}
	La = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if La == 16 {
		goto bb
	}
	anG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if anG&1 == 0 {
		goto j5
	}
bb:
	q9 = 0
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bz))) = q9
	if !guarded && uint64(b+280)|(m.MemSize.Load()-uint64(b+280+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+280))) = q9
	*(*int64)(unsafe.Add(a, uint64(b+272))) = q9
cp:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+281)) >= 1<<48 {
		panic(oob{})
	}
	anM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+280)))
	if anM == 0 {
		goto a
	}
	anN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+273)))
	anO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+272)))
	axh = *(*int64)(unsafe.Add(a, uint64(b)+264))
	switch db - 8 {
	case 0:
		g6 = g1
		goto aF
	default:
		goto jV
	case 8:
		goto jX
	case 24:
		goto jW
	}
bc:
	if 191 < uint32(g&255) {
		goto j2
	}
	nO = dT
	goto ba
j6:
	if guarded && uint64(base.I64_extend_i32_u(dS)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dS))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dS)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	anE = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dS))+uint64(_consts[13]))))
	dT = anE
	goto bc
cq:
	g4 = K7
	g5 = g&7 | K8<<3
	goto a9
j7:
	K5 = 3
	K6 = (int32(uint32(g)>>(uint(K5)%32))&7 | A<<(uint(K5)%32)) & 15
	if uint32(g&255) <= 191 {
		nO = K6
		goto ba
	}
	K7 = K6
	K8 = x & 1
	goto cq
j8:
	if n&1 != 0 {
		goto j9
	}
	K2 = 0
ka:
	if int32(uint32(p&4)>>2) != 0 {
		goto kb
	}
	K3 = 0
kc:
	K4 = int32(uint32(g)>>3)&7 | K3
	if uint32(g&255) <= 191 {
		nO = K4
		goto ba
	}
	K7 = K4
	K8 = n & p & 1
	goto cq
cr:
	K1 = 3
	nN = int32(uint32(g)>>(uint(K1)%32))&7 | K0<<(uint(K1)%32)
	if n&1 != 0 {
		dT = nN
		goto bc
	}
	dS = nN ^ 8
	if uint32(dS) < 12 {
		goto j6
	}
	dT = nN + 12
	goto bc
kd:
	K0 = A & 1
	goto cr
aG:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = B
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(i5)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(g0)
	nM = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(nM)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nM)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(nM)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	goto b
ke:
	if guarded && uint64(base.I64_extend_i32_u(dc)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dc))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dc)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	anD = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dc))+uint64(_consts[13]))))
	g0 = anD
	goto aG
aH:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(dd)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(gZ)
	nL = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(nL)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nL)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(nL)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if dd == 64 {
		goto kf
	}
	WS = B
kg:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WS
	goto b
kh:
	if guarded && uint64(base.I64_extend_i32_u(de)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(de)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(de)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	anC = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(de)&15)+uint64(_consts[13]))))
	gZ = anC
	goto aH
aI:
	KK = int32(uint32(g) >> 3)
	if int32(1)<<(uint(KK&7)%32)&243 == 0 {
		goto a
	}
	KL = KK & 31
	nJ = KL & 7
	if uint32(nJ) < 2 {
		goto ki
	}
	if nJ == 7 {
		goto kj
	}
	KM = 0
kk:
	if nJ == 5 {
		goto kl
	}
	KN = KM
km:
	nK = KN
kn:
	KO = k & 254
	if KO == 210 {
		goto ko
	}
	if cE == 64 {
		goto kp
	}
	KQ = 31
kq:
	if KO == 208 {
		goto kr
	}
	KR = base.I32_wrap_i64(B)
ks:
	KS = KQ & KR
	if KS == 0 {
		goto kt
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nK)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(dR)
	anx = 9
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(anx)
	KV = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(KV)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(KV)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = base.I64_extend_i32_u(KS)
	goto b
ku:
	if guarded && uint64(base.I64_extend_i32_u(dg)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dg)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dg)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	anu = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dg)&15)+uint64(_consts[13]))))
	dR = anu
	goto aI
aJ:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(gY)
	nI = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(nI)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nI)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(nI)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if a3 == 64 {
		goto kv
	}
	WP = B
kw:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WP
	goto b
kx:
	if guarded && uint64(base.I64_extend_i32_u(dj)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dj)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dj)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	ant = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dj)&15)+uint64(_consts[13]))))
	gY = ant
	goto aJ
aK:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(gX)
	WO = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WO
	KJ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(KJ)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WO
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(KJ)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(base.B2i32(fO&7 == 3))
	goto b
ky:
	if n&1 == 0 {
		goto kz
	}
	gX = gd & 15
	goto aK
bd:
	anm = 5
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(anm)
	gV = nH&7 | nG<<3
	if cF != 8 {
		goto kA
	}
	if n&1 != 0 {
		goto kB
	}
	dO = cG ^ 8
	if 12 <= uint32(dO&15) {
		goto kC
	}
	if guarded && uint64(base.I64_extend_i32_u(dO)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dO)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dO)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	anp = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dO)&15)+uint64(_consts[13]))))
	KI = anp
kD:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(KI)
	dP = gV ^ 8
	if 12 <= uint32(dP) {
		goto kE
	}
	if guarded && uint64(base.I64_extend_i32_u(dP)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dP))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dP)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	anq = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dP))+uint64(_consts[13]))))
	gW = anq
be:
	WN = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WN
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ku)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(gW)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WN
	anr = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(anr)
	goto b
cs:
	cG = KH
	nG = KG
	nH = int32(uint32(g&248) >> 3)
	goto bd
kF:
	KG = A & 1
	KH = g&7 | x<<3
	goto cs
bf:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UN
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(y2)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(y3)
	ank = 42
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ank)
	KF = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(KF)
	anl = nF + ku<<5
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(anl)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+425)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+424)) = uint8(KF)
	goto b
bg:
	anh = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(anh)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UN
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(y2)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cF)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(y3)
	ani = 39
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ani)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	anj = nE | ku<<5
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(anj)
	goto b
ct:
	KD = 3
	nC = int32(uint32(g)>>(uint(KD)%32))&7 | KC<<(uint(KD)%32)
	if n&1 == 0 {
		goto kG
	}
	nD = nC
kH:
	if ge == 0 {
		nF = nD
		goto bf
	}
	nE = nD
	goto bg
cu:
	KA = 3
	KB = int32(uint32(g)>>(uint(KA)%32))&7 | Kz<<(uint(KA)%32)
	if ge != 0 {
		nE = KB
		goto bg
	}
	nF = KB
	goto bf
kI:
	Kz = A & 1
	goto cu
aL:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = qe
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(y6)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(gh)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(gU)
	Ky = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Ky)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(Ky)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	goto b
kJ:
	if n&1 == 0 {
		goto kK
	}
	gU = gk & 15
	goto aL
cv:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	nB = 0
	*(*int32)(unsafe.Add(a, uint64(l0))) = nB
	WM = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WM
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nB)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WM
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(nB)
	goto b
kL:
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto kM
	}
	WL = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WL
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	nA = 15
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(nA)
	and = k & nA
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(and)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WL
	Kt = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(Kt)
	Ku = 7
	Kv = 3
	ane = (g&Ku | n&p<<(uint(Kv)%32)) & nA
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ane)
	if n&1 != 0 {
		goto kN
	}
	Kw = Kt
kO:
	if int32(uint32(p&4)>>2) != 0 {
		goto kP
	}
	Kx = 0
kQ:
	anf = int32(uint32(g)>>(uint(Kv)%32))&Ku | Kx
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(anf)
	goto b
kR:
	J1 = 1
	if a0&J1&(K&J1) != 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	amZ = 28
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(amZ)
	J2 = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(J2)
	J3 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(J3)
	*(*uint16)(unsafe.Add(a, uint64(l0)+2)) = uint16(J3)
	am0 = k & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(am0)
	WJ = z + base.I64_extend32_s(B)
	if K&J2 != 0 {
		goto kS
	}
	q5 = WJ
kT:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = q5
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = q5
	goto b
kU:
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	WI = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WI
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	JZ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(JZ)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	amY = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(amY)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WI
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(JZ)
	J0 = (k&7 | n&p<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(J0)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(J0)
	goto b
cw:
	if aq != 1 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto a
	}
	ns = 3
	JS = 7
	if n&1 != 0 {
		goto kV
	}
	JT = 0
kW:
	if int32(uint32(p&4)>>2) != 0 {
		goto kX
	}
	JU = 0
kY:
	JV = int32(uint32(g)>>(uint(ns)%32))&JS | JU
	if k == 108 {
		gR = ns
		goto cx
	}
	JW = k - 96
	if uint32(JW&255) < 3 {
		gR = JW
		goto cx
	}
	if 3 <= uint32((k-104)&255) {
		goto kZ
	}
	JX = k - 100
k0:
	gR = JX
cx:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(gR)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	amV = 59
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(amV)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(JV)
	amW = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(amW)
	JY = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(JY)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = base.I64_extend_i32_u(gR) & 255
	amX = (g&JS|n&p<<(uint(ns)%32))&15 | JV<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(amX)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+889)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+888)) = uint8(JY)
	goto b
l:
	if guarded && uint64(V) >= m.MaxMem || !guarded && uint64(V)|(m.MemSize.Load()-uint64(V+2)) >= 1<<48 {
		panic(oob{})
	}
	amR = int32(*(*uint8)(unsafe.Add(a, uint64(V)+1)))
	if amR == 0 {
		goto a
	}
	JM = 7
	JN = 3
	if n&1 != 0 {
		goto k1
	}
	JO = 0
k2:
	if int32(uint32(p&4)>>2) != 0 {
		goto k3
	}
	JP = 0
k4:
	JQ = int32(uint32(g)>>(uint(JN)%32))&JM | JP
	amS = int32(*(*uint8)(unsafe.Add(a, uint64(V))))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	nr = k - 216
	if 21 < uint32(nr) {
		goto cy
	}
	if int32(1)<<(uint(nr)%32)&51 != 0 {
		ii = 1
		goto cz
	}
	if int32(1)<<(uint(nr)%32)&3342336 == 0 {
		goto cy
	}
	ii = 2
cz:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ii
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ii)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(amS)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(JQ)
	amT = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(amT)
	JR = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(JR)
	amU = (g&JM|n&p<<(uint(JN)%32))&15 | JQ<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(amU)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+913)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+912)) = uint8(JR)
	goto b
cA:
	V = 1051126
	goto l
aM:
	az = b + 568
	axa = m.G0
	bZ = axa - 32
	m.G0 = bZ
	amE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	amF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	amG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	amH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	amI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	amJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bZ+8, l1, z, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+25)) >= 1<<48 {
		panic(oob{})
	}
	amK = int32(*(*uint8)(unsafe.Add(a, uint64(bZ)+24)))
	if amK != 0 {
		goto k5
	}
	et = 0
	if !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az))) = et
	if !guarded && uint64(b+600)|(m.MemSize.Load()-uint64(b+600+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+600))) = et
	*(*int64)(unsafe.Add(a, uint64(b+592))) = et
	*(*int64)(unsafe.Add(a, uint64(b+584))) = et
	*(*int64)(unsafe.Add(a, uint64(b+576))) = et
k6:
	m.G0 = bZ + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+601)) >= 1<<48 {
		panic(oob{})
	}
	amQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+600)))
	if amQ == 0 {
		goto a
	}
	axc = *(*int64)(unsafe.Add(a, uint64(b)+568))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = axc
	axd = *(*int64)(unsafe.Add(a, uint64(b+592)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = axd
	axe = *(*int64)(unsafe.Add(a, uint64(b+584)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = axe
	axf = *(*int64)(unsafe.Add(a, uint64(b+576)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = axf
	goto b
cB:
	gQ = 8
	goto aM
k7:
	if p&8 == 0 {
		gQ = lb
		goto aM
	}
	if n&1 == 0 {
		gQ = lb
		goto aM
	}
	goto cB
bh:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(nq)
	WH = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WH
	JG = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+2)) = uint16(JG)
	amD = k & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(amD)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WH
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(JG)
	goto b
k8:
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	amn = base.B2i32(k == 188)
	if k == 188 {
		goto k9
	}
	WE = 524288
la:
	if WE&l5 == 0 {
		goto a
	}
	if k == 188 {
		goto lb
	}
	nh = 2
lc:
	if uint32(g&255) <= 191 {
		goto ld
	}
	WG = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WG
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nh)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	amA = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(amA)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WG
	JB = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(JB)
	JC = 7
	JD = 3
	amB = (g&JC | n&p<<(uint(JD)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(amB)
	if n&1 != 0 {
		goto le
	}
	JE = JB
lf:
	if int32(uint32(p&4)>>2) != 0 {
		goto lg
	}
	JF = 0
lh:
	amC = int32(uint32(g)>>(uint(JD)%32))&JC | JF
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(amC)
	goto b
K:
	if guarded && uint64(ca) >= m.MaxMem || !guarded && uint64(ca)|(m.MemSize.Load()-uint64(ca+2)) >= 1<<48 {
		panic(oob{})
	}
	amj = int32(*(*uint8)(unsafe.Add(a, uint64(ca)+1)))
	if amj == 0 {
		goto a
	}
	amk = int32(*(*uint8)(unsafe.Add(a, uint64(ca))))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = B & 255
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(amk)
	aml = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aml)
	Ja = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Ja)
	Jb = g&7 | n&p<<3
	Jc = Jb & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(Jc)
	amm = Jb<<4 | Jc
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(amm)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+905)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+904)) = uint8(Ja)
	goto b
li:
	if guarded && uint64(base.I64_extend_i32_u(bC^4)&7<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(bC^4)&7<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(bC^4)&7<<3+int64(_consts[16]))) >= 1<<48 {
		panic(oob{})
	}
	aw9 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(bC^4)&7<<3)+uint64(_consts[17])))
	ca = aw9
	goto K
lj:
	if guarded && uint64(base.I64_extend_i32_u(bC^4)&7<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(bC^4)&7<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(bC^4)&7<<3+int64(_consts[18]))) >= 1<<48 {
		panic(oob{})
	}
	aw8 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(bC^4)&7<<3)+uint64(_consts[19])))
	ca = aw8
	goto K
hD:
	IY = g & 7
	IZ = a0 & 1
	if IZ == 0 {
		goto cC
	}
	if uint32(g&255) <= 191 {
		goto cC
	}
	if L&1 == 0 {
		goto lk
	}
	I0 = 3
	P = int32(uint32(g)>>(uint(I0)%32))&7 | A<<(uint(I0)%32)
	I5 = x & 1
ll:
	aG = IY | I5<<3
	switch k {
	case 0:
		goto lm
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 58, 62:
		goto a
	case 41:
		goto ln
	case 55:
		goto lo
	case 56:
		goto lp
	case 57:
		goto lq
	case 59:
		goto lr
	case 60:
		goto ls
	case 61:
		goto lt
	case 63:
		goto lu
	case 64:
		goto lv
	default:
	}
	switch k - 219 {
	case 0:
		goto lw
	case 1:
		goto lx
	case 2:
		goto ly
	case 3:
		goto lz
	case 4:
		goto lA
	default:
		goto a
	}
C:
	if a2&3 != 2 {
		goto cD
	}
	if 192 <= uint32(g&255) {
		goto cD
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	em = 1063782
	agx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	switch agx - 242 {
	case 0:
		goto lB
	case 1:
		goto lC
	default:
		aL = em
	case 3:
		goto lD
	case 5:
		goto lE
	}
t:
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+2)) >= 1<<48 {
		panic(oob{})
	}
	agz = int32(*(*uint16)(unsafe.Add(a, uint64(aL))))
	if !guarded && uint64(b+1102)|(m.MemSize.Load()-uint64(b+1102+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+1102))) = uint16(agz)
	agA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1103)))
	if agA == 0 {
		goto m
	}
	Fl = 32
	if b1&1 != 0 {
		goto lF
	}
	Fm = Fl
lG:
	if K&1 != 0 {
		goto lH
	}
	Fn = Fm
lI:
	Fo = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1102)))
	if 3 <= uint32((Fo-9)&255) {
		goto lJ
	}
	Fp = O & 15
	FA = Fp
	FB = Fp
lK:
	av = b + 1104
	FC = 0
	awC = m.G0
	b8 = awC - 32
	m.G0 = b8
	agK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	awD = int64(*(*uint32)(unsafe.Add(a, uint64(l1))))
	m.StepsLeft = q - 1
	Fn17806(m, b8+8, l1, z, FC)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+25)) >= 1<<48 {
		panic(oob{})
	}
	agL = int32(*(*uint8)(unsafe.Add(a, uint64(b8)+24)))
	if agL != 0 {
		goto lL
	}
	eo = 0
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av))) = eo
	if !guarded && uint64(b+1136)|(m.MemSize.Load()-uint64(b+1136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1136))) = eo
	*(*int64)(unsafe.Add(a, uint64(b+1128))) = eo
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = eo
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = eo
lM:
	m.G0 = b8 + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1137)) >= 1<<48 {
		panic(oob{})
	}
	agR = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1136)))
	if agR == 0 {
		goto m
	}
	awE = *(*int64)(unsafe.Add(a, uint64(b)+1104))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = awE
	awF = *(*int64)(unsafe.Add(a, uint64(b+1128)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = awF
	awG = *(*int64)(unsafe.Add(a, uint64(b+1120)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = awG
	awH = *(*int64)(unsafe.Add(a, uint64(b+1112)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = awH
	goto b
lN:
	V = 1063782
	goto l
lO:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(CX)
	agv = 54
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(agv)
	Vo = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Vo
	Fj = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Fj)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Vo
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(Fj)
	agw = (g&7 | n&p<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(agw)
	goto b
lP:
	Vn = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Vn
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	me = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(me)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	agq = 60
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(agq)
	agr = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(agr)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(me)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Vn
	if n&1 != 0 {
		goto lQ
	}
	Fh = me
lR:
	if int32(uint32(p&4)>>2) != 0 {
		goto lS
	}
	Fi = 0
lT:
	ags = int32(uint32(g)>>3)&7 | Fi
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ags)
	agt = (g&7 | n&p<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(agt)
	agu = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+609)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+608)) = uint8(agu)
	goto b
lU:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	agk = 47
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(agk)
	agl = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(agl)
	agm = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(agm)
	Vk = 32
	Fc = n & 1
	if Fc != 0 {
		goto lV
	}
	Vl = Vk
lW:
	if int32(uint32(p&8)>>3) != 0 {
		goto lX
	}
	Vm = 32
lY:
	if K&1 != 0 {
		goto lZ
	}
	qP = Vm
l0:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = qP
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(qP)
	Fd = 7
	Fe = 3
	agn = (g&Fd | n&p<<(uint(Fe)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(agn)
	if Fc != 0 {
		goto l1
	}
	Ff = 0
l2:
	if int32(uint32(p&4)>>2) != 0 {
		goto l3
	}
	Fg = 0
l4:
	ago = int32(uint32(g)>>(uint(Fe)%32))&Fd | Fg
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ago)
	agp = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+505)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+504)) = uint8(agp)
	goto b
l5:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	agh = 11
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(agh)
	Vj = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Vj
	md = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(md)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Vj
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(md)
	E8 = 7
	E9 = 3
	agi = (g&E8 | n&p<<(uint(E9)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(agi)
	if n&1 != 0 {
		goto l6
	}
	Fa = md
l7:
	if int32(uint32(p&4)>>2) != 0 {
		goto l8
	}
	Fb = 0
l9:
	agj = int32(uint32(g)>>(uint(E9)%32))&E8 | Fb
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(agj)
	goto b
ma:
	LD = int32(uint32(p&4)>>2) & n
	goto cm
hB:
	switch k {
	case 0, 1, 2, 3, 8, 9, 10, 11, 16, 17, 18, 19, 24, 25, 26, 27, 32, 33, 34, 35, 40, 41, 42, 43, 48, 49, 50, 51, 56, 57, 58, 59:
		goto mb
	case 4, 5, 12, 13, 20, 21, 28, 29, 36, 37, 44, 45, 52, 53, 60, 61:
		goto mc
	default:
	case 99:
		goto md
	case 105, 107:
		goto me
	case 128, 129, 130, 131:
		goto mf
	case 132, 133:
		goto mg
	case 141:
		goto mh
	case 144:
		goto mi
	case 168, 169:
		goto mj
	case 192, 193, 208, 209, 210, 211:
		goto mk
	case 194, 195:
		goto ml
	case 198, 199:
		goto mm
	case 232:
		goto mn
	case 233, 235:
		goto mo
	case 246, 247:
		goto mp
	case 254:
		goto mq
	case 255:
		goto mr
	}
	tT = k & 240
	if tT == 64 {
		goto ms
	}
	switch k&248 - 80 {
	case 0:
		goto mt
	default:
	case 8:
		goto mu
	}
	if 111 < base.I32_extend8_s(k) {
		goto jc
	}
	tU = k & 252
	if tU == 136 {
		goto mv
	}
	if tU == 160 {
		goto jI
	}
	if tT != 176 {
		goto a
	}
	ZD = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ZD)
	tV = k & 7
	i4 = tV | n&p<<3
	if uint32(k) < 184 {
		goto mw
	}
	i5 = r
mx:
	if i5 == 8 {
		goto my
	}
	g0 = i4 & 15
	goto aG
mf:
	y4 = 8
	if k == 130 {
		goto mz
	}
	y5 = r
mA:
	if k == 128 {
		goto mB
	}
	gh = y5
mC:
	if k == 131 {
		goto mD
	}
	qe = base.I64_extend32_s(B)
mE:
	y6 = int32(uint32(g)>>3) & 7
	if uint32(g&255) <= 191 {
		goto mF
	}
	acF = 6
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(acF)
	if L&1 != 0 {
		goto mG
	}
	zu = n & p
mH:
	gk = g&7 | zu<<3
	if gh == 8 {
		goto kJ
	}
	gU = gk & 15
	goto aL
mb:
	if cQ&1 != 0 {
		goto a
	}
	if k&1 != 0 {
		goto mI
	}
	cF = 8
mJ:
	ge = k & 2
	ku = int32(uint32(k) >> 3)
	if 192 <= uint32(g&255) {
		goto mK
	}
	bj = b + 400
	kv = 0
	ack = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if ack&1 == kv {
		goto bi
	}
	yG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	kw = int32(uint32(yG) >> 6)
	if kw == 3 {
		goto bi
	}
	yH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if yH == 16 {
		goto bi
	}
	acl = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if acl&1 == 0 {
		goto mL
	}
bi:
	qb = 0
	if !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bj))) = qb
	if !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = qb
	*(*int64)(unsafe.Add(a, uint64(b+408))) = qb
cE:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+417)) >= 1<<48 {
		panic(oob{})
	}
	acr = int32(*(*uint8)(unsafe.Add(a, uint64(b)+416)))
	if acr == 0 {
		goto a
	}
	y2 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+409)))
	y3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+408)))
	UN = *(*int64)(unsafe.Add(a, uint64(b)+400))
	if cF == 8 {
		goto mM
	}
	if L&1 != 0 {
		goto kI
	}
	Kz = int32(uint32(p&4)>>2) & n
	goto cu
mN:
	acj = 13
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(acj)
	if L&1 != 0 {
		goto mO
	}
	yB = n & p
mP:
	gd = g&7 | yB<<3
	if a3 == 8 {
		goto ky
	}
	gX = gd & 15
	goto aK
mQ:
	if 2 <= uint32(fO&7) {
		goto a
	}
	if 191 < uint32(g&255) {
		goto mR
	}
	bi = b + 368
	kn = 0
	ab7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if ab7&1 == kn {
		goto bj
	}
	ye = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ko = int32(uint32(ye) >> 6)
	if ko == 3 {
		goto bj
	}
	yf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if yf == 16 {
		goto bj
	}
	ab8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if ab8&1 == 0 {
		goto mS
	}
bj:
	p8 = 0
	if !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bi))) = p8
	if !guarded && uint64(b+384)|(m.MemSize.Load()-uint64(b+384+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+384))) = p8
	*(*int64)(unsafe.Add(a, uint64(b+376))) = p8
cF:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+385)) >= 1<<48 {
		panic(oob{})
	}
	ace = int32(*(*uint8)(unsafe.Add(a, uint64(b)+384)))
	if ace == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(a3)
	acf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+376)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(acf)
	acg = 32810
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(acg)
	yA = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(yA)
	ach = int32(*(*uint8)(unsafe.Add(a, uint64(b)+377)))
	aci = ach | 192
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aci)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cy | B<<32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+393)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+392)) = uint8(yA)
	goto b
mT:
	if base.B2i32(a3 != 64)&base.B2i32(a3 != 32) != 0 {
		goto a
	}
	xO = base.B2i32(fO&7 == 5)
	if 192 <= uint32(g&255) {
		goto mU
	}
	bh = b + 344
	kg = 0
	abU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if abU&1 == kg {
		goto bk
	}
	xR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	kh = int32(uint32(xR) >> 6)
	if kh == 3 {
		goto bk
	}
	xS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if xS == 16 {
		goto bk
	}
	abV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if abV&1 == 0 {
		goto mV
	}
bk:
	p5 = 0
	if !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bh))) = p5
	if !guarded && uint64(b+360)|(m.MemSize.Load()-uint64(b+360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+360))) = p5
	*(*int64)(unsafe.Add(a, uint64(b+352))) = p5
cG:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+361)) >= 1<<48 {
		panic(oob{})
	}
	ab1 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+360)))
	if ab1 == 0 {
		goto a
	}
	ab2 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ab2)
	av7 = *(*int64)(unsafe.Add(a, uint64(b)+344))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av7
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	ab3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+353)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ab3)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(a3)
	ab4 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+352)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ab4)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(xO)
	ab5 = 47
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ab5)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	goto b
mW:
	if 191 < uint32(g&255) {
		goto mN
	}
	bg = b + 312
	j9 = 0
	abG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if abG&1 == j9 {
		goto bl
	}
	xr = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ka = int32(uint32(xr) >> 6)
	if ka == 3 {
		goto bl
	}
	xs = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if xs == 16 {
		goto bl
	}
	abH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if abH&1 == 0 {
		goto mX
	}
bl:
	p2 = 0
	if !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bg))) = p2
	if !guarded && uint64(b+328)|(m.MemSize.Load()-uint64(b+328+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+328))) = p2
	*(*int64)(unsafe.Add(a, uint64(b+320))) = p2
cH:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+329)) >= 1<<48 {
		panic(oob{})
	}
	abN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+328)))
	if abN == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	av6 = *(*int64)(unsafe.Add(a, uint64(b)+312))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av6
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	abO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+321)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(abO)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(a3)
	abP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+320)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(abP)
	abQ = 44
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(abQ)
	xN = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(xN)
	abR = fO & 7
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(abR)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(xN)
	goto b
mk:
	if uint32(g&255) <= 191 {
		goto a
	}
	j8 = n & p
	if L&1 != 0 {
		goto mY
	}
	xq = j8
mZ:
	f5 = g&7 | xq<<3
	if k&1 != 0 {
		goto m0
	}
	cE = 8
m1:
	if cE != 8 {
		dR = f5 & 15
		goto aI
	}
	if n&1 == 0 {
		goto m2
	}
	dR = f5 & 15
	goto aI
mm:
	if g&56 != 0 {
		goto a
	}
	if k == 198 {
		goto m3
	}
	dd = r
m4:
	if 192 <= uint32(g&255) {
		goto m5
	}
	bf = b + 288
	j1 = 0
	abu = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if abu&1 == j1 {
		goto bm
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	j2 = int32(uint32(w4) >> 6)
	if j2 == 3 {
		goto bm
	}
	w5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if w5 == 16 {
		goto bm
	}
	abv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if abv&1 == 0 {
		goto m6
	}
bm:
	pZ = 0
	if !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bf))) = pZ
	if !guarded && uint64(b+304)|(m.MemSize.Load()-uint64(b+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+304))) = pZ
	*(*int64)(unsafe.Add(a, uint64(b+296))) = pZ
cI:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+305)) >= 1<<48 {
		panic(oob{})
	}
	abB = int32(*(*uint8)(unsafe.Add(a, uint64(b)+304)))
	if abB == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	abC = int32(*(*uint8)(unsafe.Add(a, uint64(b)+297)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(abC)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(dd)
	abD = int32(*(*uint8)(unsafe.Add(a, uint64(b)+296)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(abD)
	abE = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(abE)
	abF = 43
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(abF)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = B<<32 | cy
	goto b
my:
	if n&1 == 0 {
		goto m7
	}
	g0 = i4 & 15
	goto aG
mv:
	j0 = k & 2
	if k&1 != 0 {
		goto m8
	}
	db = 8
m9:
	if db != 8 {
		goto na
	}
	if L&1 != 0 {
		goto kd
	}
	K0 = int32(uint32(p&4)>>2) & n
	goto cr
mg:
	if k == 132 {
		goto nb
	}
	c7 = r
nc:
	if uint32(g&255) <= 191 {
		goto nd
	}
	wZ = 7
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(wZ)
	if c7 != 8 {
		goto ne
	}
	if L&1 != 0 {
		goto nf
	}
	w0 = n & p
ng:
	jX = g&7 | w0<<3
	if n&1 == 0 {
		goto nh
	}
	jY = jX & 15
cJ:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(jY)
	if L&1 == 0 {
		goto ma
	}
	LD = A & 1
	goto cm
ml:
	if a0&1 != 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	abe = 32
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(abe)
	abf = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(abf)
	wB = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(wB)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(wB)
	UE = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = UE
	if k == 194 {
		goto ni
	}
	UF = UE
nj:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UF
	if K&1 != 0 {
		goto nk
	}
	wC = 64
nl:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(wC)
	goto b
nm:
	abc = 12
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(abc)
	if L&1 != 0 {
		goto jS
	}
	wy = n & 1
	if wy != 0 {
		goto nn
	}
	wz = 0
no:
	if int32(uint32(p&4)>>2) != 0 {
		goto np
	}
	wA = 0
nq:
	abd = int32(uint32(g)>>3)&7 | wA
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(abd)
	LI = wy & p
	goto cl
cK:
	aa9 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aa9)
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(Zy)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	aba = Zx | 128
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aba)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = pA<<32 | cy
	wx = 3
	abb = int32(uint32(g)>>(uint(wx)%32))&7 | ww<<(uint(wx)%32)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(abb)
	goto b
nr:
	ww = int32(uint32(p&4)>>2) & n
	goto cK
ns:
	m.StepsLeft = q - 1
	Fn17963(m, b+216, l1, f, l4)
	a = m.M
	q = m.StepsLeft
	aa8 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aa8)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if !guarded && uint64(b+224)|(m.MemSize.Load()-uint64(b+224+8)) >= 1<<48 {
		panic(oob{})
	}
	av3 = *(*int64)(unsafe.Add(a, uint64(b+224)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = av3
	av4 = *(*int64)(unsafe.Add(a, uint64(b)+216))
	*(*int64)(unsafe.Add(a, uint64(l0))) = av4
	goto b
mu:
	if r == 16 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	aa6 = 24
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aa6)
	UD = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UD
	jP = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(jP)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(jP)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = UD
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(jP)
	aa7 = (k&7 | n&p<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aa7)
	goto b
mt:
	if r == 16 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	aa4 = 22
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aa4)
	UC = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UC
	jO = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(jO)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(jO)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = UC
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(jO)
	aa5 = (n&p<<3 | k) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aa5)
	goto b
ms:
	if K&1 == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	aa2 = 14
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aa2)
	UB = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UB
	wv = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(wv)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(base.B2i32(71 < uint32(k)))
	aa3 = k & 7
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aa3)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = UB
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(wv)
	goto b
mr:
	u7 = g & 255
	c3 = int32(uint32(u7) >> 3)
	if uint32(u7) <= 191 {
		goto nt
	}
	vw = c3 & 7
	if uint32(vw) < 2 {
		goto jP
	}
	switch vw - 2 {
	case 0:
		goto nu
	default:
		goto a
	case 2:
		goto nv
	}
mq:
	jk = int32(uint32(g)>>3) & 7
	if 2 <= uint32(jk) {
		goto a
	}
	if 192 <= uint32(g&255) {
		goto nw
	}
	ba = b + 80
	jm = 0
	aae = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aae&1 == jm {
		goto bn
	}
	uK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	jn = int32(uint32(uK) >> 6)
	if jn == 3 {
		goto bn
	}
	uL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if uL == 16 {
		goto bn
	}
	aaf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aaf&1 == 0 {
		goto nx
	}
bn:
	pK = 0
	if !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba))) = pK
	if !guarded && uint64(b+96)|(m.MemSize.Load()-uint64(b+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+96))) = pK
	*(*int64)(unsafe.Add(a, uint64(b+88))) = pK
cL:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+97)) >= 1<<48 {
		panic(oob{})
	}
	aal = int32(*(*uint8)(unsafe.Add(a, uint64(b)+96)))
	if aal == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	avZ = *(*int64)(unsafe.Add(a, uint64(b)+80))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = avZ
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	aam = int32(*(*uint8)(unsafe.Add(a, uint64(b)+89)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aam)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aan = 8
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(aan)
	aao = int32(*(*uint8)(unsafe.Add(a, uint64(b)+88)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aao)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(jk)
	aap = 44
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aap)
	u6 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(u6)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+105)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+104)) = uint8(u6)
	goto b
mh:
	if 192 <= uint32(g&255) {
		goto a
	}
	if base.B2i32(r != 64)&base.B2i32(r != 32) != 0 {
		goto a
	}
	b6 = b + 56
	je = 0
	ZY = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if ZY&1 == je {
		goto bo
	}
	up = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	jf = int32(uint32(up) >> 6)
	if jf == 3 {
		goto bo
	}
	uq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if uq == 16 {
		goto bo
	}
	ZZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if ZZ&1 == 0 {
		goto ny
	}
bo:
	pI = 0
	if !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b6))) = pI
	if !guarded && uint64(b+72)|(m.MemSize.Load()-uint64(b+72+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+72))) = pI
	*(*int64)(unsafe.Add(a, uint64(b+64))) = pI
nz:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+73)) >= 1<<48 {
		panic(oob{})
	}
	Z6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+72)))
	if Z6 == 0 {
		goto a
	}
	Z7 = 18
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(Z7)
	Z8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+65)))
	Z9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+64)))
	avY = *(*int64)(unsafe.Add(a, uint64(b)+56))
	aaa = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aaa)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = avY
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Z8)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(Z9)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if L&1 != 0 {
		goto nA
	}
	uI = int32(uint32(p&4)>>2) & n
nB:
	aab = int32(uint32(g)>>3)&7 | uI<<3
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aab)
	goto b
md:
	if K&1 != 0 {
		goto a
	}
	if base.B2i32(r != 64)&base.B2i32(r != 32) != 0 {
		goto a
	}
	if 192 <= uint32(g&255) {
		goto nC
	}
	if r != 64 {
		goto a
	}
	a9 = b + 32
	i7 = 0
	ZJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if ZJ&1 == i7 {
		goto bp
	}
	t2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	i8 = int32(uint32(t2) >> 6)
	if i8 == 3 {
		goto bp
	}
	t3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if t3 == 16 {
		goto bp
	}
	ZK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if ZK&1 == 0 {
		goto nD
	}
bp:
	pF = 0
	if !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9))) = pF
	if !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+48))) = pF
	*(*int64)(unsafe.Add(a, uint64(b+40))) = pF
cM:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+49)) >= 1<<48 {
		panic(oob{})
	}
	ZQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+48)))
	if ZQ == 0 {
		goto a
	}
	ZR = 20
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ZR)
	ZS = int32(*(*uint8)(unsafe.Add(a, uint64(b)+41)))
	ZT = int32(*(*uint8)(unsafe.Add(a, uint64(b)+40)))
	avX = *(*int64)(unsafe.Add(a, uint64(b)+32))
	ZU = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ZU)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = avX
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ZV = 64
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ZV)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ZT)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	ZW = ZS | 128
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ZW)
	if L&1 != 0 {
		goto nE
	}
	uo = int32(uint32(p&4)>>2) & n
nF:
	ZX = int32(uint32(g)>>3)&7 | uo<<3
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ZX)
	goto b
mi:
	if n&p&1 != 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	i6 = 0
	*(*int32)(unsafe.Add(a, uint64(l0))) = i6
	Ur = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Ur
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(i6)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Ur
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(i6)
	goto b
mc:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ZB = 6
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(ZB)
	tS = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(tS)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(tS)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	ZC = int32(uint32(k) >> 3)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ZC)
	if k&1 != 0 {
		goto nG
	}
	i3 = 8
nH:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(i3)
	if i3 == 64 {
		goto nI
	}
	Uq = B
nJ:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Uq
	goto b
mp:
	if k == 246 {
		goto nK
	}
	a3 = r
nL:
	tR = int32(uint32(g) >> 3)
	fO = tR & 31
	switch tR&7 - 2 {
	case 0, 1:
		goto mW
	case 2, 3:
		goto mT
	default:
		goto mQ
	}
mj:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	tQ = 8
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(tQ)
	i1 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(i1)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(i1)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(i1)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if k == 168 {
		goto nM
	}
	i2 = r
nN:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(i2)
	if i2 == 64 {
		goto nO
	}
	Up = B
nP:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Up
	goto b
mo:
	tP = 1
	if a0&tP&(K&tP) != 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint64(l0))) = 30
	Zz = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Zz)
	ZA = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ZA)
	if k == 235 {
		goto nQ
	}
	Un = base.I64_extend32_s(B)
nR:
	Uo = z + Un
	if K&1 != 0 {
		goto nS
	}
	pE = Uo
nT:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = pE
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = pE
	goto b
me:
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	if k == 107 {
		goto nU
	}
	pA = base.I64_extend32_s(B)
nV:
	if 191 < uint32(g&255) {
		goto nm
	}
	a8 = b + 192
	iU = 0
	Zo = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if Zo&1 == iU {
		goto bq
	}
	tt = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	iV = int32(uint32(tt) >> 6)
	if iV == 3 {
		goto bq
	}
	tu = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if tu == 16 {
		goto bq
	}
	Zp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if Zp&1 == 0 {
		goto nW
	}
bq:
	pB = 0
	if !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a8))) = pB
	if !guarded && uint64(b+208)|(m.MemSize.Load()-uint64(b+208+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+208))) = pB
	*(*int64)(unsafe.Add(a, uint64(b+200))) = pB
cN:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+209)) >= 1<<48 {
		panic(oob{})
	}
	Zv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+208)))
	if Zv == 0 {
		goto ns
	}
	Zw = 45
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(Zw)
	Zx = int32(*(*uint8)(unsafe.Add(a, uint64(b)+201)))
	Zy = int32(*(*uint8)(unsafe.Add(a, uint64(b)+200)))
	if L&1 == 0 {
		goto nr
	}
	ww = A & 1
	goto cK
mn:
	to = 1
	if a0&to&(K&to) != 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	Zn = 31
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(Zn)
	tp = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(tp)
	tq = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(tq)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(tq)
	tr = K & tp
	if tr != 0 {
		goto nX
	}
	ts = 64
nY:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ts)
	Ul = z + base.I64_extend32_s(B)
	if tr != 0 {
		goto nZ
	}
	pz = Ul
n0:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = pz
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = pz
	goto b
nX:
	ts = 32
	goto nY
nZ:
	pz = Ul & 4294967295
	goto n0
nU:
	pA = base.I64_extend8_s(B)
	goto nV
nW:
	tv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	tw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	tx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	iW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	ty = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hP = *(*int64)(unsafe.Add(a, uint64(l1)))
	Zq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if Zq&1 == 0 {
		goto n1
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if tx&1 != 0 {
		goto n2
	}
	if int32(uint32(iW&2)>>1) != 0 {
		goto n3
	}
	tA = 0
n4:
	tB = ty & 1
	if tB != 0 {
		goto n5
	}
	tC = 0
n6:
	tF = int32(uint32(fM)>>3)&7 | tC
	tG = tB & iW
n7:
	tH = 3
	tI = fM & 7
	tJ = tG<<(uint(tH)%32) | tI
	if iV&tH != 0 {
		goto n8
	}
	tK = 16
n9:
	if tI == 5 {
		goto oa
	}
	tL = tJ
ob:
	fN = tL
	iX = int32(uint32(fM)>>1) & 96
	pC = hP
	iY = tF & 15
cO:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch iZ {
	case 0:
		cZ = iZ
		goto L
	default:
	case 5:
		goto oc
	case 6:
		goto od
	}
	i0 = 0
	if tv&1 == i0 {
		cZ = i0
		goto L
	}
	tM = 4
	if fN&30 == tM {
		goto oe
	}
	tN = tM
of:
	if iZ == tN {
		cZ = i0
		goto L
	}
	pD = 0
	if !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a8))) = pD
	if !guarded && uint64(b+208)|(m.MemSize.Load()-uint64(b+208+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+208))) = pD
	*(*int64)(unsafe.Add(a, uint64(b+200))) = pD
	goto cN
n2:
	tE = 3
	Zr = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	tF = int32(uint32(fM)>>(uint(tE)%32))&7 | Zr<<(uint(tE)%32)
	tG = tw & 1
	goto n7
cP:
	if tx&1 != 0 {
		goto og
	}
	tD = iW & ty & 1
oh:
	fN = tD<<3 | tz
	iX = iU
	pC = hP
	iY = 4
	goto cO
n1:
	tz = tt & 7
	if iV != 0 {
		goto cP
	}
	if tz != 5 {
		goto cP
	}
	if tv&1 != 0 {
		goto oi
	}
	Um = z + hP
oj:
	fN = 17
	iX = iU
	pC = Um
	iY = 4
	goto cO
oi:
	Um = hP & 4294967295
	goto oj
n3:
	tA = 8
	goto n4
n5:
	tC = tA
	goto n6
og:
	tD = tw & 1
	goto oh
n8:
	tK = tJ
	goto n9
oa:
	tL = tK
	goto ob
L:
	Zs = 1
	if !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a8)+16)) = uint8(Zs)
	*(*int64)(unsafe.Add(a, uint64(a8))) = pC
	Zt = cZ | iY
	*(*uint8)(unsafe.Add(a, uint64(a8)+9)) = uint8(Zt)
	if tu == 32 {
		goto ok
	}
	tO = 0
ol:
	Zu = tO | iX | fN
	*(*uint8)(unsafe.Add(a, uint64(a8)+8)) = uint8(Zu)
	goto cN
od:
	cZ = 16
	goto L
oc:
	cZ = 32
	goto L
oe:
	tN = 3
	goto of
ok:
	tO = -128
	goto ol
nQ:
	Un = base.I64_extend8_s(B)
	goto nR
nS:
	pE = Uo & 4294967295
	goto nT
nM:
	i2 = tQ
	goto nN
nO:
	Up = base.I64_extend32_s(B)
	goto nP
nK:
	a3 = 8
	goto nL
nG:
	i3 = r
	goto nH
nI:
	Uq = base.I64_extend32_s(B)
	goto nJ
mw:
	i5 = 8
	goto mx
nC:
	if r == 64 {
		goto om
	}
	tW = 1
on:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(tW)
	if L&1 != 0 {
		goto oo
	}
	tY = n & 1
	if tY != 0 {
		goto op
	}
	tZ = 0
oq:
	if int32(uint32(p&4)>>2) != 0 {
		goto or
	}
	t0 = 0
os:
	ZF = int32(uint32(g)>>3)&7 | t0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ZF)
	t1 = tY & p
ot:
	Us = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Us
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	ZG = 32
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ZG)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Us
	ZH = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(ZH)
	ZI = g&7 | t1<<3
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ZI)
	goto b
om:
	tW = 4
	goto on
oo:
	tX = 3
	ZE = (int32(uint32(g)>>(uint(tX)%32))&7 | A<<(uint(tX)%32)) & 15
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ZE)
	t1 = x & 1
	goto ot
op:
	tZ = 8
	goto oq
or:
	t0 = tZ
	goto os
nD:
	t4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	t5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	t6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hQ = *(*int64)(unsafe.Add(a, uint64(l1)))
	ZL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if ZL&1 == 0 {
		goto ou
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if t6&1 != 0 {
		goto ov
	}
	if int32(uint32(i9&2)>>1) != 0 {
		goto ow
	}
	t9 = 0
ox:
	ua = t7 & 1
	if ua != 0 {
		goto oy
	}
	ub = 0
oz:
	ue = int32(uint32(fP)>>3)&7 | ub
	uf = ua & i9
oA:
	ug = 3
	uh = fP & 7
	ui = uf<<(uint(ug)%32) | uh
	if i8&ug != 0 {
		goto oB
	}
	uj = 16
oC:
	if uh == 5 {
		goto oD
	}
	uk = ui
oE:
	fQ = uk
	ja = int32(uint32(fP)>>1) & 96
	pG = hQ
	jb = ue & 15
cQ:
	jc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch jc {
	case 0:
		c0 = jc
		goto M
	default:
	case 5:
		goto oF
	case 6:
		goto oG
	}
	jd = 0
	if t4&1 == jd {
		c0 = jd
		goto M
	}
	ul = 4
	if fQ&30 == ul {
		goto oH
	}
	um = ul
oI:
	if jc == um {
		c0 = jd
		goto M
	}
	pH = 0
	if !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(a9))) = pH
	if !guarded && uint64(b+48)|(m.MemSize.Load()-uint64(b+48+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+48))) = pH
	*(*int64)(unsafe.Add(a, uint64(b+40))) = pH
	goto cM
ov:
	ud = 3
	ZM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	ue = int32(uint32(fP)>>(uint(ud)%32))&7 | ZM<<(uint(ud)%32)
	uf = t5 & 1
	goto oA
cR:
	if t6&1 != 0 {
		goto oJ
	}
	uc = i9 & t7 & 1
oK:
	fQ = uc<<3 | t8
	ja = i7
	pG = hQ
	jb = 4
	goto cQ
ou:
	t8 = t2 & 7
	if i8 != 0 {
		goto cR
	}
	if t8 != 5 {
		goto cR
	}
	if t4&1 != 0 {
		goto oL
	}
	Ut = pr + hQ
oM:
	fQ = 17
	ja = i7
	pG = Ut
	jb = 4
	goto cQ
oL:
	Ut = hQ & 4294967295
	goto oM
ow:
	t9 = 8
	goto ox
oy:
	ub = t9
	goto oz
oJ:
	uc = t5 & 1
	goto oK
oB:
	uj = ui
	goto oC
oD:
	uk = uj
	goto oE
M:
	ZN = 1
	if !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a9)+16)) = uint8(ZN)
	*(*int64)(unsafe.Add(a, uint64(a9))) = pG
	ZO = c0 | jb
	*(*uint8)(unsafe.Add(a, uint64(a9)+9)) = uint8(ZO)
	if t3 == 32 {
		goto oN
	}
	un = 0
oO:
	ZP = un | ja | fQ
	*(*uint8)(unsafe.Add(a, uint64(a9)+8)) = uint8(ZP)
	goto cM
oG:
	c0 = 16
	goto M
oF:
	c0 = 32
	goto M
oH:
	um = 3
	goto oI
oN:
	un = -128
	goto oO
nE:
	uo = A & 1
	goto nF
ny:
	Z0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	ur = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	us = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	jg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	ut = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hR = *(*int64)(unsafe.Add(a, uint64(l1)))
	Z1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if Z1&1 == 0 {
		goto oP
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if us&1 != 0 {
		goto oQ
	}
	if int32(uint32(jg&2)>>1) != 0 {
		goto oR
	}
	uv = 0
oS:
	uw = ut & 1
	if uw != 0 {
		goto oT
	}
	ux = 0
oU:
	uA = int32(uint32(fR)>>3)&7 | ux
	uB = uw & jg
oV:
	uC = 3
	uD = fR & 7
	uE = uB<<(uint(uC)%32) | uD
	if jf&uC != 0 {
		goto oW
	}
	uF = 16
oX:
	if uD == 5 {
		goto oY
	}
	uG = uE
oZ:
	jh = uG
	ji = int32(uint32(fR)>>1) & 96
	pJ = hR
	jj = uA & 15
cS:
	Z3 = 1
	if !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b6)+16)) = uint8(Z3)
	*(*int64)(unsafe.Add(a, uint64(b6))) = pJ
	Z4 = 0 | jj
	*(*uint8)(unsafe.Add(a, uint64(b6)+9)) = uint8(Z4)
	if uq == 32 {
		goto o0
	}
	uH = 0
o1:
	Z5 = uH | ji | jh
	*(*uint8)(unsafe.Add(a, uint64(b6)+8)) = uint8(Z5)
	goto nz
oQ:
	uz = 3
	Z2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	uA = int32(uint32(fR)>>(uint(uz)%32))&7 | Z2<<(uint(uz)%32)
	uB = ur & 1
	goto oV
cT:
	if us&1 != 0 {
		goto o2
	}
	uy = jg & ut & 1
o3:
	jh = uy<<3 | uu
	ji = je
	pJ = hR
	jj = 4
	goto cS
oP:
	uu = up & 7
	if jf != 0 {
		goto cT
	}
	if uu != 5 {
		goto cT
	}
	if Z0&1 != 0 {
		goto o4
	}
	Uu = z + hR
o5:
	jh = 17
	ji = je
	pJ = Uu
	jj = 4
	goto cS
o4:
	Uu = hR & 4294967295
	goto o5
oR:
	uv = 8
	goto oS
oT:
	ux = uv
	goto oU
o2:
	uy = ur & 1
	goto o3
oW:
	uF = uE
	goto oX
oY:
	uG = uF
	goto oZ
o0:
	uH = -128
	goto o1
nA:
	uI = A & 1
	goto nB
nw:
	aac = 14
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aac)
	if L&1 != 0 {
		goto o6
	}
	uJ = n & p
o7:
	jl = g&7 | uJ<<3
	if n&1 == 0 {
		goto o8
	}
	nW = jl & 15
	goto a8
o6:
	uJ = x
	goto o7
o8:
	c1 = jl ^ 8
	if !(uint32(c1&15) <= 11) {
		nW = jl&15 + 12
		goto a8
	}
	if guarded && uint64(base.I64_extend_i32_u(c1)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(c1)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(c1)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	aad = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(c1)&15)+uint64(_consts[13]))))
	nW = aad
	goto a8
nx:
	uM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	uN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	uO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	jo = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	uP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hS = *(*int64)(unsafe.Add(a, uint64(l1)))
	aag = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aag&1 == 0 {
		goto o9
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if uO&1 != 0 {
		goto pa
	}
	if int32(uint32(jo&2)>>1) != 0 {
		goto pb
	}
	uR = 0
pc:
	uS = uP & 1
	if uS != 0 {
		goto pd
	}
	uT = 0
pe:
	uW = int32(uint32(fS)>>3)&7 | uT
	uX = uS & jo
pf:
	uY = 3
	uZ = fS & 7
	u0 = uX<<(uint(uY)%32) | uZ
	if jn&uY != 0 {
		goto pg
	}
	u1 = 16
ph:
	if uZ == 5 {
		goto pi
	}
	u2 = u0
pj:
	fT = u2
	jp = int32(uint32(fS)>>1) & 96
	pL = hS
	jq = uW & 15
cU:
	jr = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch jr {
	case 0:
		c2 = jr
		goto N
	default:
	case 5:
		goto pk
	case 6:
		goto pl
	}
	js = 0
	if uM&1 == js {
		c2 = js
		goto N
	}
	u3 = 4
	if fT&30 == u3 {
		goto pm
	}
	u4 = u3
pn:
	if jr == u4 {
		c2 = js
		goto N
	}
	pM = 0
	if !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ba))) = pM
	if !guarded && uint64(b+96)|(m.MemSize.Load()-uint64(b+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+96))) = pM
	*(*int64)(unsafe.Add(a, uint64(b+88))) = pM
	goto cL
pa:
	uV = 3
	aah = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	uW = int32(uint32(fS)>>(uint(uV)%32))&7 | aah<<(uint(uV)%32)
	uX = uN & 1
	goto pf
cV:
	if uO&1 != 0 {
		goto po
	}
	uU = jo & uP & 1
pp:
	fT = uU<<3 | uQ
	jp = jm
	pL = hS
	jq = 4
	goto cU
o9:
	uQ = uK & 7
	if jn != 0 {
		goto cV
	}
	if uQ != 5 {
		goto cV
	}
	if uM&1 != 0 {
		goto pq
	}
	Uv = z + hS
pr:
	fT = 17
	jp = jm
	pL = Uv
	jq = 4
	goto cU
pq:
	Uv = hS & 4294967295
	goto pr
pb:
	uR = 8
	goto pc
pd:
	uT = uR
	goto pe
po:
	uU = uN & 1
	goto pp
pg:
	u1 = u0
	goto ph
pi:
	u2 = u1
	goto pj
N:
	aai = 1
	if !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ba)+16)) = uint8(aai)
	*(*int64)(unsafe.Add(a, uint64(ba))) = pL
	aaj = c2 | jq
	*(*uint8)(unsafe.Add(a, uint64(ba)+9)) = uint8(aaj)
	if uL == 32 {
		goto ps
	}
	u5 = 0
pt:
	aak = u5 | jp | fT
	*(*uint8)(unsafe.Add(a, uint64(ba)+8)) = uint8(aak)
	goto cL
pl:
	c2 = 16
	goto N
pk:
	c2 = 32
	goto N
pm:
	u4 = 3
	goto pn
ps:
	u5 = -128
	goto pt
pu:
	vH = 1
	if a0&vH&(K&vH) != 0 {
		goto a
	}
	vI = c3 & 7
	switch vI - 2 {
	case 0, 2:
		goto pv
	default:
	}
	if vI != 6 {
		goto a
	}
	if a0&1 != 0 {
		goto a
	}
	bc = b + 168
	jA = 0
	aaF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aaF&1 == jA {
		goto br
	}
	vJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	jB = int32(uint32(vJ) >> 6)
	if jB == 3 {
		goto br
	}
	vK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if vK == 16 {
		goto br
	}
	aaG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aaG&1 == 0 {
		goto pw
	}
br:
	pQ = 0
	if !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc))) = pQ
	if !guarded && uint64(b+184)|(m.MemSize.Load()-uint64(b+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+184))) = pQ
	*(*int64)(unsafe.Add(a, uint64(b+176))) = pQ
cW:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+185)) >= 1<<48 {
		panic(oob{})
	}
	aaM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+184)))
	if aaM == 0 {
		goto a
	}
	av1 = *(*int64)(unsafe.Add(a, uint64(b)+168))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av1
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	aaN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+177)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aaN)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aaO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+176)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aaO)
	aaP = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aaP)
	aaQ = 23
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(aaQ)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if K&1 != 0 {
		goto px
	}
	v5 = 64
py:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(v5)
	goto b
nt:
	u8 = c3 & 7
	if 2 <= uint32(u8) {
		goto pu
	}
	bb = b + 112
	jt = 0
	aaq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aaq&1 == jt {
		goto bs
	}
	u9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ju = int32(uint32(u9) >> 6)
	if ju == 3 {
		goto bs
	}
	va = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if va == 16 {
		goto bs
	}
	aar = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aar&1 == 0 {
		goto pz
	}
bs:
	pN = 0
	if !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bb))) = pN
	if !guarded && uint64(b+128)|(m.MemSize.Load()-uint64(b+128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+128))) = pN
	*(*int64)(unsafe.Add(a, uint64(b+120))) = pN
cX:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+129)) >= 1<<48 {
		panic(oob{})
	}
	aax = int32(*(*uint8)(unsafe.Add(a, uint64(b)+128)))
	if aax == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	av0 = *(*int64)(unsafe.Add(a, uint64(b)+112))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	aay = int32(*(*uint8)(unsafe.Add(a, uint64(b)+121)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aay)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	aaz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+120)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aaz)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(u8)
	aaA = 44
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aaA)
	vv = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(vv)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+136)) = uint8(vv)
	goto b
pz:
	vb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	vc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	vd = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	jv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	ve = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hT = *(*int64)(unsafe.Add(a, uint64(l1)))
	aas = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aas&1 == 0 {
		goto pA
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if vd&1 != 0 {
		goto pB
	}
	if int32(uint32(jv&2)>>1) != 0 {
		goto pC
	}
	vg = 0
pD:
	vh = ve & 1
	if vh != 0 {
		goto pE
	}
	vi = 0
pF:
	vl = int32(uint32(fU)>>3)&7 | vi
	vm = vh & jv
pG:
	vn = 3
	vo = fU & 7
	vp = vm<<(uint(vn)%32) | vo
	if ju&vn != 0 {
		goto pH
	}
	vq = 16
pI:
	if vo == 5 {
		goto pJ
	}
	vr = vp
pK:
	fV = vr
	jw = int32(uint32(fU)>>1) & 96
	pO = hT
	jx = vl & 15
cY:
	jy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch jy {
	case 0:
		c4 = jy
		goto O
	default:
	case 5:
		goto pL
	case 6:
		goto pM
	}
	jz = 0
	if vb&1 == jz {
		c4 = jz
		goto O
	}
	vs = 4
	if fV&30 == vs {
		goto pN
	}
	vt = vs
pO:
	if jy == vt {
		c4 = jz
		goto O
	}
	pP = 0
	if !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bb))) = pP
	if !guarded && uint64(b+128)|(m.MemSize.Load()-uint64(b+128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+128))) = pP
	*(*int64)(unsafe.Add(a, uint64(b+120))) = pP
	goto cX
pB:
	vk = 3
	aat = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	vl = int32(uint32(fU)>>(uint(vk)%32))&7 | aat<<(uint(vk)%32)
	vm = vc & 1
	goto pG
cZ:
	if vd&1 != 0 {
		goto pP
	}
	vj = jv & ve & 1
pQ:
	fV = vj<<3 | vf
	jw = jt
	pO = hT
	jx = 4
	goto cY
pA:
	vf = u9 & 7
	if ju != 0 {
		goto cZ
	}
	if vf != 5 {
		goto cZ
	}
	if vb&1 != 0 {
		goto pR
	}
	Uw = z + hT
pS:
	fV = 17
	jw = jt
	pO = Uw
	jx = 4
	goto cY
pR:
	Uw = hT & 4294967295
	goto pS
pC:
	vg = 8
	goto pD
pE:
	vi = vg
	goto pF
pP:
	vj = vc & 1
	goto pQ
pH:
	vq = vp
	goto pI
pJ:
	vr = vq
	goto pK
O:
	aau = 1
	if !guarded && uint64(bb)|(m.MemSize.Load()-uint64(bb+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bb)+16)) = uint8(aau)
	*(*int64)(unsafe.Add(a, uint64(bb))) = pO
	aav = c4 | jx
	*(*uint8)(unsafe.Add(a, uint64(bb)+9)) = uint8(aav)
	if va == 32 {
		goto pT
	}
	vu = 0
pU:
	aaw = vu | jw | fV
	*(*uint8)(unsafe.Add(a, uint64(bb)+8)) = uint8(aaw)
	goto cX
pM:
	c4 = 16
	goto O
pL:
	c4 = 32
	goto O
pN:
	vt = 3
	goto pO
pT:
	vu = -128
	goto pU
nv:
	vC = 1
	if a0&vC&(K&vC) != 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aaD = 33
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aaD)
	vD = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(vD)
	Uy = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Uy
	vE = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(vE)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(vE)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = Uy
	if K&vD != 0 {
		goto pV
	}
	vF = 64
pW:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(vF)
	if L&1 != 0 {
		goto pX
	}
	vG = n & p
pY:
	aaE = (g&7 | vG<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aaE)
	goto b
nu:
	vx = 1
	if a0&vx&(K&vx) != 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aaB = 34
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aaB)
	vy = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(vy)
	Ux = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Ux
	vz = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(vz)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(vz)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = Ux
	if K&vy != 0 {
		goto pZ
	}
	vA = 64
p0:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(vA)
	if L&1 != 0 {
		goto p1
	}
	vB = n & p
p2:
	aaC = (g&7 | vB<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aaC)
	goto b
pZ:
	vA = 32
	goto p0
p1:
	vB = x
	goto p2
pV:
	vF = 32
	goto pW
pX:
	vG = x
	goto pY
pv:
	bd = b + 144
	jH = 0
	aaR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aaR&1 == jH {
		goto bt
	}
	v6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	jI = int32(uint32(v6) >> 6)
	if jI == 3 {
		goto bt
	}
	v7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if v7 == 16 {
		goto bt
	}
	aaS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aaS&1 == 0 {
		goto p3
	}
bt:
	pT = 0
	if !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd))) = pT
	if !guarded && uint64(b+160)|(m.MemSize.Load()-uint64(b+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+160))) = pT
	*(*int64)(unsafe.Add(a, uint64(b+152))) = pT
c0:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+161)) >= 1<<48 {
		panic(oob{})
	}
	aaY = int32(*(*uint8)(unsafe.Add(a, uint64(b)+160)))
	if aaY == 0 {
		goto a
	}
	av2 = *(*int64)(unsafe.Add(a, uint64(b)+144))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av2
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	aaZ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+153)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aaZ)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aa0 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+152)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aa0)
	ws = 1
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ws)
	aa1 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aa1)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if K&ws != 0 {
		goto p4
	}
	wt = 64
p5:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(wt)
	if c3&7 == 2 {
		goto p6
	}
	wu = 40
p7:
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(wu)
	goto b
pw:
	vL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	vM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	vN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	jC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	vO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hU = *(*int64)(unsafe.Add(a, uint64(l1)))
	aaH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aaH&1 == 0 {
		goto p8
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if vN&1 != 0 {
		goto p9
	}
	if int32(uint32(jC&2)>>1) != 0 {
		goto qa
	}
	vQ = 0
qb:
	vR = vO & 1
	if vR != 0 {
		goto qc
	}
	vS = 0
qd:
	vV = int32(uint32(fW)>>3)&7 | vS
	vW = vR & jC
qe:
	vX = 3
	vY = fW & 7
	vZ = vW<<(uint(vX)%32) | vY
	if jB&vX != 0 {
		goto qf
	}
	v0 = 16
qg:
	if vY == 5 {
		goto qh
	}
	v1 = vZ
qi:
	fX = v1
	jD = int32(uint32(fW)>>1) & 96
	pR = hU
	jE = vV & 15
c1:
	jF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch jF {
	case 0:
		c5 = jF
		goto P
	default:
	case 5:
		goto qj
	case 6:
		goto qk
	}
	jG = 0
	if vL&1 == jG {
		c5 = jG
		goto P
	}
	v2 = 4
	if fX&30 == v2 {
		goto ql
	}
	v3 = v2
qm:
	if jF == v3 {
		c5 = jG
		goto P
	}
	pS = 0
	if !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bc))) = pS
	if !guarded && uint64(b+184)|(m.MemSize.Load()-uint64(b+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+184))) = pS
	*(*int64)(unsafe.Add(a, uint64(b+176))) = pS
	goto cW
p9:
	vU = 3
	aaI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	vV = int32(uint32(fW)>>(uint(vU)%32))&7 | aaI<<(uint(vU)%32)
	vW = vM & 1
	goto qe
c2:
	if vN&1 != 0 {
		goto qn
	}
	vT = jC & vO & 1
qo:
	fX = vT<<3 | vP
	jD = jA
	pR = hU
	jE = 4
	goto c1
p8:
	vP = vJ & 7
	if jB != 0 {
		goto c2
	}
	if vP != 5 {
		goto c2
	}
	if vL&1 != 0 {
		goto qp
	}
	Uz = z + hU
qq:
	fX = 17
	jD = jA
	pR = Uz
	jE = 4
	goto c1
qp:
	Uz = hU & 4294967295
	goto qq
qa:
	vQ = 8
	goto qb
qc:
	vS = vQ
	goto qd
qn:
	vT = vM & 1
	goto qo
qf:
	v0 = vZ
	goto qg
qh:
	v1 = v0
	goto qi
P:
	aaJ = 1
	if !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bc)+16)) = uint8(aaJ)
	*(*int64)(unsafe.Add(a, uint64(bc))) = pR
	aaK = c5 | jE
	*(*uint8)(unsafe.Add(a, uint64(bc)+9)) = uint8(aaK)
	if vK == 32 {
		goto qr
	}
	v4 = 0
qs:
	aaL = v4 | jD | fX
	*(*uint8)(unsafe.Add(a, uint64(bc)+8)) = uint8(aaL)
	goto cW
qk:
	c5 = 16
	goto P
qj:
	c5 = 32
	goto P
ql:
	v3 = 3
	goto qm
qr:
	v4 = -128
	goto qs
px:
	v5 = 32
	goto py
p3:
	v8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	v9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	wa = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	wb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hV = *(*int64)(unsafe.Add(a, uint64(l1)))
	aaT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aaT&1 == 0 {
		goto qt
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if wa&1 != 0 {
		goto qu
	}
	if int32(uint32(jJ&2)>>1) != 0 {
		goto qv
	}
	wd = 0
qw:
	we = wb & 1
	if we != 0 {
		goto qx
	}
	wf = 0
qy:
	wi = int32(uint32(fY)>>3)&7 | wf
	wj = we & jJ
qz:
	wk = 3
	wl = fY & 7
	wm = wj<<(uint(wk)%32) | wl
	if jI&wk != 0 {
		goto qA
	}
	wn = 16
qB:
	if wl == 5 {
		goto qC
	}
	wo = wm
qD:
	fZ = wo
	jK = int32(uint32(fY)>>1) & 96
	pU = hV
	jL = wi & 15
c3:
	jM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch jM {
	case 0:
		c6 = jM
		goto Q
	default:
	case 5:
		goto qE
	case 6:
		goto qF
	}
	jN = 0
	if v8&1 == jN {
		c6 = jN
		goto Q
	}
	wp = 4
	if fZ&30 == wp {
		goto qG
	}
	wq = wp
qH:
	if jM == wq {
		c6 = jN
		goto Q
	}
	pV = 0
	if !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bd))) = pV
	if !guarded && uint64(b+160)|(m.MemSize.Load()-uint64(b+160+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+160))) = pV
	*(*int64)(unsafe.Add(a, uint64(b+152))) = pV
	goto c0
qu:
	wh = 3
	aaU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	wi = int32(uint32(fY)>>(uint(wh)%32))&7 | aaU<<(uint(wh)%32)
	wj = v9 & 1
	goto qz
c4:
	if wa&1 != 0 {
		goto qI
	}
	wg = jJ & wb & 1
qJ:
	fZ = wg<<3 | wc
	jK = jH
	pU = hV
	jL = 4
	goto c3
qt:
	wc = v6 & 7
	if jI != 0 {
		goto c4
	}
	if wc != 5 {
		goto c4
	}
	if v8&1 != 0 {
		goto qK
	}
	UA = z + hV
qL:
	fZ = 17
	jK = jH
	pU = UA
	jL = 4
	goto c3
qK:
	UA = hV & 4294967295
	goto qL
qv:
	wd = 8
	goto qw
qx:
	wf = wd
	goto qy
qI:
	wg = v9 & 1
	goto qJ
qA:
	wn = wm
	goto qB
qC:
	wo = wn
	goto qD
Q:
	aaV = 1
	if !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bd)+16)) = uint8(aaV)
	*(*int64)(unsafe.Add(a, uint64(bd))) = pU
	aaW = c6 | jL
	*(*uint8)(unsafe.Add(a, uint64(bd)+9)) = uint8(aaW)
	if v7 == 32 {
		goto qM
	}
	wr = 0
qN:
	aaX = wr | jK | fZ
	*(*uint8)(unsafe.Add(a, uint64(bd)+8)) = uint8(aaX)
	goto c0
qF:
	c6 = 16
	goto Q
qE:
	c6 = 32
	goto Q
qG:
	wq = 3
	goto qH
qM:
	wr = -128
	goto qN
p4:
	wt = 32
	goto p5
p6:
	wu = 41
	goto p7
nn:
	wz = 8
	goto no
np:
	wA = wz
	goto nq
ni:
	UF = B & 65535
	goto nj
nk:
	wC = 32
	goto nl
nb:
	c7 = 8
	goto nc
qO:
	if L&1 != 0 {
		goto jU
	}
	LA = int32(uint32(p&4)>>2) & n
	goto cn
c5:
	jZ = int32(uint32(g)>>3)&7 | w2<<3
	if n&1 != 0 {
		g7 = jZ
		goto aE
	}
	da = jZ ^ 8
	if uint32(da) < 12 {
		goto jT
	}
	g7 = jZ + 12
	goto aE
qP:
	w2 = int32(uint32(p&4)>>2) & n
	goto c5
nd:
	be = b + 232
	jQ = 0
	abg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if abg&1 == jQ {
		goto bu
	}
	wD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	jR = int32(uint32(wD) >> 6)
	if jR == 3 {
		goto bu
	}
	wE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if wE == 16 {
		goto bu
	}
	abh = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if abh&1 == 0 {
		goto qQ
	}
bu:
	pW = 0
	if !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(be))) = pW
	if !guarded && uint64(b+248)|(m.MemSize.Load()-uint64(b+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+248))) = pW
	*(*int64)(unsafe.Add(a, uint64(b+240))) = pW
c6:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+249)) >= 1<<48 {
		panic(oob{})
	}
	abn = int32(*(*uint8)(unsafe.Add(a, uint64(b)+248)))
	if abn == 0 {
		goto a
	}
	abo = int32(*(*uint8)(unsafe.Add(a, uint64(b)+241)))
	abp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+240)))
	av5 = *(*int64)(unsafe.Add(a, uint64(b)+232))
	if c7 != 8 {
		goto qO
	}
	if L&1 == 0 {
		goto qP
	}
	w2 = A & 1
	goto c5
qQ:
	wF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	wG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	wH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	jS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	wI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hW = *(*int64)(unsafe.Add(a, uint64(l1)))
	abi = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if abi&1 == 0 {
		goto qR
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if wH&1 != 0 {
		goto qS
	}
	if int32(uint32(jS&2)>>1) != 0 {
		goto qT
	}
	wK = 0
qU:
	wL = wI & 1
	if wL != 0 {
		goto qV
	}
	wM = 0
qW:
	wP = int32(uint32(f0)>>3)&7 | wM
	wQ = wL & jS
qX:
	wR = 3
	wS = f0 & 7
	wT = wQ<<(uint(wR)%32) | wS
	if jR&wR != 0 {
		goto qY
	}
	wU = 16
qZ:
	if wS == 5 {
		goto q0
	}
	wV = wT
q1:
	f1 = wV
	jT = int32(uint32(f0)>>1) & 96
	pX = hW
	jU = wP & 15
c7:
	jV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch jV {
	case 0:
		c8 = jV
		goto R
	default:
	case 5:
		goto q2
	case 6:
		goto q3
	}
	jW = 0
	if wF&1 == jW {
		c8 = jW
		goto R
	}
	wW = 4
	if f1&30 == wW {
		goto q4
	}
	wX = wW
q5:
	if jV == wX {
		c8 = jW
		goto R
	}
	pY = 0
	if !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(be))) = pY
	if !guarded && uint64(b+248)|(m.MemSize.Load()-uint64(b+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+248))) = pY
	*(*int64)(unsafe.Add(a, uint64(b+240))) = pY
	goto c6
qS:
	wO = 3
	abj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	wP = int32(uint32(f0)>>(uint(wO)%32))&7 | abj<<(uint(wO)%32)
	wQ = wG & 1
	goto qX
c8:
	if wH&1 != 0 {
		goto q6
	}
	wN = jS & wI & 1
q7:
	f1 = wN<<3 | wJ
	jT = jQ
	pX = hW
	jU = 4
	goto c7
qR:
	wJ = wD & 7
	if jR != 0 {
		goto c8
	}
	if wJ != 5 {
		goto c8
	}
	if wF&1 != 0 {
		goto q8
	}
	UG = z + hW
q9:
	f1 = 17
	jT = jQ
	pX = UG
	jU = 4
	goto c7
q8:
	UG = hW & 4294967295
	goto q9
qT:
	wK = 8
	goto qU
qV:
	wM = wK
	goto qW
q6:
	wN = wG & 1
	goto q7
qY:
	wU = wT
	goto qZ
q0:
	wV = wU
	goto q1
R:
	abk = 1
	if !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(be)+16)) = uint8(abk)
	*(*int64)(unsafe.Add(a, uint64(be))) = pX
	abl = c8 | jU
	*(*uint8)(unsafe.Add(a, uint64(be)+9)) = uint8(abl)
	if wE == 32 {
		goto ra
	}
	wY = 0
rb:
	abm = wY | jT | f1
	*(*uint8)(unsafe.Add(a, uint64(be)+8)) = uint8(abm)
	goto c6
q3:
	c8 = 16
	goto R
q2:
	c8 = 32
	goto R
q4:
	wX = 3
	goto q5
ra:
	wY = -128
	goto rb
c9:
	g8 = int32(uint32(g)>>3)&wZ | w1<<3
	goto aD
rc:
	abs = (g&7 | n&p<<3) & 15
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(abs)
	w1 = int32(uint32(p&4)>>2) & n
	goto c9
ne:
	if L&1 == 0 {
		goto rc
	}
	abq = (g&7 | x<<3) & 15
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(abq)
	w1 = A & 1
	goto c9
nf:
	w0 = x
	goto ng
rd:
	if guarded && uint64(base.I64_extend_i32_u(c9)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(c9)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(c9)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	abr = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(c9)&15)+uint64(_consts[13]))))
	jY = abr
	goto cJ
nh:
	c9 = jX ^ 8
	if uint32(c9&15) < 12 {
		goto rd
	}
	jY = jX&15 + 12
	goto cJ
m8:
	db = r
	goto m9
na:
	if L&1 != 0 {
		goto j7
	}
	goto j8
m7:
	dc = tV | 8
	if uint32(dc) < 12 {
		goto ke
	}
	g0 = i4&15 + 12
	goto aG
m3:
	dd = 8
	goto m4
m5:
	abt = 2
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(abt)
	if L&1 != 0 {
		goto re
	}
	w3 = n & p
rf:
	f2 = w3<<3 | g
	if dd != 8 {
		gZ = f2 & 15
		goto aH
	}
	if n&1 == 0 {
		goto rg
	}
	gZ = f2 & 15
	goto aH
re:
	w3 = x
	goto rf
rg:
	de = f2 ^ 8
	if uint32(de&15) < 12 {
		goto kh
	}
	gZ = f2&15 + 12
	goto aH
m6:
	w6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	w7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	w9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hX = *(*int64)(unsafe.Add(a, uint64(l1)))
	abw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if abw&1 == 0 {
		goto rh
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if w8&1 != 0 {
		goto ri
	}
	if int32(uint32(j3&2)>>1) != 0 {
		goto rj
	}
	xb = 0
rk:
	xc = w9 & 1
	if xc != 0 {
		goto rl
	}
	xd = 0
rm:
	xg = int32(uint32(f3)>>3)&7 | xd
	xh = xc & j3
rn:
	xi = 3
	xj = f3 & 7
	xk = xh<<(uint(xi)%32) | xj
	if j2&xi != 0 {
		goto ro
	}
	xl = 16
rp:
	if xj == 5 {
		goto rq
	}
	xm = xk
rr:
	f4 = xm
	j4 = int32(uint32(f3)>>1) & 96
	p0 = hX
	j5 = xg & 15
da:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch j6 {
	case 0:
		df = j6
		goto S
	default:
	case 5:
		goto rs
	case 6:
		goto rt
	}
	j7 = 0
	if w6&1 == j7 {
		df = j7
		goto S
	}
	xn = 4
	if f4&30 == xn {
		goto ru
	}
	xo = xn
rv:
	if j6 == xo {
		df = j7
		goto S
	}
	p1 = 0
	if !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bf))) = p1
	if !guarded && uint64(b+304)|(m.MemSize.Load()-uint64(b+304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+304))) = p1
	*(*int64)(unsafe.Add(a, uint64(b+296))) = p1
	goto cI
ri:
	xf = 3
	abx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	xg = int32(uint32(f3)>>(uint(xf)%32))&7 | abx<<(uint(xf)%32)
	xh = w7 & 1
	goto rn
db:
	if w8&1 != 0 {
		goto rw
	}
	xe = j3 & w9 & 1
rx:
	f4 = xe<<3 | xa
	j4 = j1
	p0 = hX
	j5 = 4
	goto da
rh:
	xa = w4 & 7
	if j2 != 0 {
		goto db
	}
	if xa != 5 {
		goto db
	}
	if w6&1 != 0 {
		goto ry
	}
	UH = z + hX
rz:
	f4 = 17
	j4 = j1
	p0 = UH
	j5 = 4
	goto da
ry:
	UH = hX & 4294967295
	goto rz
rj:
	xb = 8
	goto rk
rl:
	xd = xb
	goto rm
rw:
	xe = w7 & 1
	goto rx
ro:
	xl = xk
	goto rp
rq:
	xm = xl
	goto rr
S:
	aby = 1
	if !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bf)+16)) = uint8(aby)
	*(*int64)(unsafe.Add(a, uint64(bf))) = p0
	abz = df | j5
	*(*uint8)(unsafe.Add(a, uint64(bf)+9)) = uint8(abz)
	if w5 == 32 {
		goto rA
	}
	xp = 0
rB:
	abA = xp | j4 | f4
	*(*uint8)(unsafe.Add(a, uint64(bf)+8)) = uint8(abA)
	goto cI
rt:
	df = 16
	goto S
rs:
	df = 32
	goto S
ru:
	xo = 3
	goto rv
rA:
	xp = -128
	goto rB
mY:
	xq = x
	goto mZ
m0:
	cE = r
	goto m1
m2:
	dg = f5 ^ 8
	if uint32(dg&15) < 12 {
		goto ku
	}
	dR = f5&15 + 12
	goto aI
mX:
	xt = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	xu = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	xv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	kb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	xw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hY = *(*int64)(unsafe.Add(a, uint64(l1)))
	abI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if abI&1 == 0 {
		goto rC
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if xv&1 != 0 {
		goto rD
	}
	if int32(uint32(kb&2)>>1) != 0 {
		goto rE
	}
	xy = 0
rF:
	xz = xw & 1
	if xz != 0 {
		goto rG
	}
	xA = 0
rH:
	xD = int32(uint32(f6)>>3)&7 | xA
	xE = xz & kb
rI:
	xF = 3
	xG = f6 & 7
	xH = xE<<(uint(xF)%32) | xG
	if ka&xF != 0 {
		goto rJ
	}
	xI = 16
rK:
	if xG == 5 {
		goto rL
	}
	xJ = xH
rM:
	f7 = xJ
	kc = int32(uint32(f6)>>1) & 96
	p3 = hY
	kd = xD & 15
dc:
	ke = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch ke {
	case 0:
		dh = ke
		goto T
	default:
	case 5:
		goto rN
	case 6:
		goto rO
	}
	kf = 0
	if xt&1 == kf {
		dh = kf
		goto T
	}
	xK = 4
	if f7&30 == xK {
		goto rP
	}
	xL = xK
rQ:
	if ke == xL {
		dh = kf
		goto T
	}
	p4 = 0
	if !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bg))) = p4
	if !guarded && uint64(b+328)|(m.MemSize.Load()-uint64(b+328+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+328))) = p4
	*(*int64)(unsafe.Add(a, uint64(b+320))) = p4
	goto cH
rD:
	xC = 3
	abJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	xD = int32(uint32(f6)>>(uint(xC)%32))&7 | abJ<<(uint(xC)%32)
	xE = xu & 1
	goto rI
dd:
	if xv&1 != 0 {
		goto rR
	}
	xB = kb & xw & 1
rS:
	f7 = xB<<3 | xx
	kc = j9
	p3 = hY
	kd = 4
	goto dc
rC:
	xx = xr & 7
	if ka != 0 {
		goto dd
	}
	if xx != 5 {
		goto dd
	}
	if xt&1 != 0 {
		goto rT
	}
	UI = z + hY
rU:
	f7 = 17
	kc = j9
	p3 = UI
	kd = 4
	goto dc
rT:
	UI = hY & 4294967295
	goto rU
rE:
	xy = 8
	goto rF
rG:
	xA = xy
	goto rH
rR:
	xB = xu & 1
	goto rS
rJ:
	xI = xH
	goto rK
rL:
	xJ = xI
	goto rM
T:
	abK = 1
	if !guarded && uint64(bg)|(m.MemSize.Load()-uint64(bg+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bg)+16)) = uint8(abK)
	*(*int64)(unsafe.Add(a, uint64(bg))) = p3
	abL = dh | kd
	*(*uint8)(unsafe.Add(a, uint64(bg)+9)) = uint8(abL)
	if xs == 32 {
		goto rV
	}
	xM = 0
rW:
	abM = xM | kc | f7
	*(*uint8)(unsafe.Add(a, uint64(bg)+8)) = uint8(abM)
	goto cH
rO:
	dh = 16
	goto T
rN:
	dh = 32
	goto T
rP:
	xL = 3
	goto rQ
rV:
	xM = -128
	goto rW
mU:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(xO)
	abS = 46
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(abS)
	UJ = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UJ
	xP = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(xP)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = UJ
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(xP)
	if L&1 != 0 {
		goto rX
	}
	xQ = n & p
rY:
	abT = (g&7 | xQ<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(abT)
	goto b
rX:
	xQ = x
	goto rY
mV:
	xT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	xU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	xV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ki = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	xW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	hZ = *(*int64)(unsafe.Add(a, uint64(l1)))
	abW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if abW&1 == 0 {
		goto rZ
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if xV&1 != 0 {
		goto r0
	}
	if int32(uint32(ki&2)>>1) != 0 {
		goto r1
	}
	xY = 0
r2:
	xZ = xW & 1
	if xZ != 0 {
		goto r3
	}
	x0 = 0
r4:
	x3 = int32(uint32(f8)>>3)&7 | x0
	x4 = xZ & ki
r5:
	x5 = 3
	x6 = f8 & 7
	x7 = x4<<(uint(x5)%32) | x6
	if kh&x5 != 0 {
		goto r6
	}
	x8 = 16
r7:
	if x6 == 5 {
		goto r8
	}
	x9 = x7
r9:
	f9 = x9
	kj = int32(uint32(f8)>>1) & 96
	p6 = hZ
	kk = x3 & 15
de:
	kl = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch kl {
	case 0:
		di = kl
		goto U
	default:
	case 5:
		goto sa
	case 6:
		goto sb
	}
	km = 0
	if xT&1 == km {
		di = km
		goto U
	}
	ya = 4
	if f9&30 == ya {
		goto sc
	}
	yb = ya
sd:
	if kl == yb {
		di = km
		goto U
	}
	p7 = 0
	if !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bh))) = p7
	if !guarded && uint64(b+360)|(m.MemSize.Load()-uint64(b+360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+360))) = p7
	*(*int64)(unsafe.Add(a, uint64(b+352))) = p7
	goto cG
r0:
	x2 = 3
	abX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	x3 = int32(uint32(f8)>>(uint(x2)%32))&7 | abX<<(uint(x2)%32)
	x4 = xU & 1
	goto r5
df:
	if xV&1 != 0 {
		goto se
	}
	x1 = ki & xW & 1
sf:
	f9 = x1<<3 | xX
	kj = kg
	p6 = hZ
	kk = 4
	goto de
rZ:
	xX = xR & 7
	if kh != 0 {
		goto df
	}
	if xX != 5 {
		goto df
	}
	if xT&1 != 0 {
		goto sg
	}
	UK = z + hZ
sh:
	f9 = 17
	kj = kg
	p6 = UK
	kk = 4
	goto de
sg:
	UK = hZ & 4294967295
	goto sh
r1:
	xY = 8
	goto r2
r3:
	x0 = xY
	goto r4
se:
	x1 = xU & 1
	goto sf
r6:
	x8 = x7
	goto r7
r8:
	x9 = x8
	goto r9
U:
	abY = 1
	if !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bh)+16)) = uint8(abY)
	*(*int64)(unsafe.Add(a, uint64(bh))) = p6
	abZ = di | kk
	*(*uint8)(unsafe.Add(a, uint64(bh)+9)) = uint8(abZ)
	if xS == 32 {
		goto si
	}
	yc = 0
sj:
	ab0 = yc | kj | f9
	*(*uint8)(unsafe.Add(a, uint64(bh)+8)) = uint8(ab0)
	goto cG
sb:
	di = 16
	goto U
sa:
	di = 32
	goto U
sc:
	yb = 3
	goto sd
si:
	yc = -128
	goto sj
mR:
	ab6 = 8
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ab6)
	if L&1 != 0 {
		goto sk
	}
	yd = n & p
sl:
	ga = g&7 | yd<<3
	if a3 != 8 {
		gY = ga & 15
		goto aJ
	}
	if n&1 == 0 {
		goto sm
	}
	gY = ga & 15
	goto aJ
sk:
	yd = x
	goto sl
sm:
	dj = ga ^ 8
	if uint32(dj&15) < 12 {
		goto kx
	}
	gY = ga&15 + 12
	goto aJ
mS:
	yg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	yh = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	yi = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	kp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	yj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h0 = *(*int64)(unsafe.Add(a, uint64(l1)))
	ab9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if ab9&1 == 0 {
		goto sn
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if yi&1 != 0 {
		goto so
	}
	if int32(uint32(kp&2)>>1) != 0 {
		goto sp
	}
	yl = 0
sq:
	ym = yj & 1
	if ym != 0 {
		goto sr
	}
	yn = 0
ss:
	yq = int32(uint32(gb)>>3)&7 | yn
	yr = ym & kp
st:
	ys = 3
	yt = gb & 7
	yu = yr<<(uint(ys)%32) | yt
	if ko&ys != 0 {
		goto su
	}
	yv = 16
sv:
	if yt == 5 {
		goto sw
	}
	yw = yu
sx:
	gc = yw
	kq = int32(uint32(gb)>>1) & 96
	p9 = h0
	kr = yq & 15
dg:
	ks = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch ks {
	case 0:
		dk = ks
		goto V
	default:
	case 5:
		goto sy
	case 6:
		goto sz
	}
	kt = 0
	if yg&1 == kt {
		dk = kt
		goto V
	}
	yx = 4
	if gc&30 == yx {
		goto sA
	}
	yy = yx
sB:
	if ks == yy {
		dk = kt
		goto V
	}
	qa = 0
	if !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bi))) = qa
	if !guarded && uint64(b+384)|(m.MemSize.Load()-uint64(b+384+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+384))) = qa
	*(*int64)(unsafe.Add(a, uint64(b+376))) = qa
	goto cF
so:
	yp = 3
	aca = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	yq = int32(uint32(gb)>>(uint(yp)%32))&7 | aca<<(uint(yp)%32)
	yr = yh & 1
	goto st
dh:
	if yi&1 != 0 {
		goto sC
	}
	yo = kp & yj & 1
sD:
	gc = yo<<3 | yk
	kq = kn
	p9 = h0
	kr = 4
	goto dg
sn:
	yk = ye & 7
	if ko != 0 {
		goto dh
	}
	if yk != 5 {
		goto dh
	}
	if yg&1 != 0 {
		goto sE
	}
	UL = z + h0
sF:
	gc = 17
	kq = kn
	p9 = UL
	kr = 4
	goto dg
sE:
	UL = h0 & 4294967295
	goto sF
sp:
	yl = 8
	goto sq
sr:
	yn = yl
	goto ss
sC:
	yo = yh & 1
	goto sD
su:
	yv = yu
	goto sv
sw:
	yw = yv
	goto sx
V:
	acb = 1
	if !guarded && uint64(bi)|(m.MemSize.Load()-uint64(bi+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bi)+16)) = uint8(acb)
	*(*int64)(unsafe.Add(a, uint64(bi))) = p9
	acc = dk | kr
	*(*uint8)(unsafe.Add(a, uint64(bi)+9)) = uint8(acc)
	if yf == 32 {
		goto sG
	}
	yz = 0
sH:
	acd = yz | kq | gc
	*(*uint8)(unsafe.Add(a, uint64(bi)+8)) = uint8(acd)
	goto cF
sz:
	dk = 16
	goto V
sy:
	dk = 32
	goto V
sA:
	yy = 3
	goto sB
sG:
	yz = -128
	goto sH
mO:
	yB = x
	goto mP
mI:
	cF = r
	goto mJ
mK:
	if ge != 0 {
		goto sI
	}
	if L&1 != 0 {
		goto kF
	}
	KG = int32(uint32(p&4)>>2) & n
	KH = g&7 | n&p<<3
	goto cs
sI:
	if L&1 != 0 {
		goto sJ
	}
	yD = n & 1
	if yD != 0 {
		goto sK
	}
	yE = 0
sL:
	if int32(uint32(p&4)>>2) != 0 {
		goto sM
	}
	yF = 0
sN:
	cG = int32(uint32(g)>>3)&7 | yF
	nG = yD & p
	nH = g
	goto bd
sJ:
	yC = 3
	cG = int32(uint32(g)>>(uint(yC)%32))&7 | A<<(uint(yC)%32)
	nG = x & 1
	nH = g
	goto bd
sK:
	yE = 8
	goto sL
sM:
	yF = yE
	goto sN
mL:
	yI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	yJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	yK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	kx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	yL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h1 = *(*int64)(unsafe.Add(a, uint64(l1)))
	acm = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if acm&1 == 0 {
		goto sO
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if yK&1 != 0 {
		goto sP
	}
	if int32(uint32(kx&2)>>1) != 0 {
		goto sQ
	}
	yN = 0
sR:
	yO = yL & 1
	if yO != 0 {
		goto sS
	}
	yP = 0
sT:
	yS = int32(uint32(gf)>>3)&7 | yP
	yT = yO & kx
sU:
	yU = 3
	yV = gf & 7
	yW = yT<<(uint(yU)%32) | yV
	if kw&yU != 0 {
		goto sV
	}
	yX = 16
sW:
	if yV == 5 {
		goto sX
	}
	yY = yW
sY:
	gg = yY
	ky = int32(uint32(gf)>>1) & 96
	qc = h1
	kz = yS & 15
di:
	kA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch kA {
	case 0:
		dl = kA
		goto W
	default:
	case 5:
		goto sZ
	case 6:
		goto s0
	}
	kB = 0
	if yI&1 == kB {
		dl = kB
		goto W
	}
	yZ = 4
	if gg&30 == yZ {
		goto s1
	}
	y0 = yZ
s2:
	if kA == y0 {
		dl = kB
		goto W
	}
	qd = 0
	if !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bj))) = qd
	if !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = qd
	*(*int64)(unsafe.Add(a, uint64(b+408))) = qd
	goto cE
sP:
	yR = 3
	acn = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	yS = int32(uint32(gf)>>(uint(yR)%32))&7 | acn<<(uint(yR)%32)
	yT = yJ & 1
	goto sU
dj:
	if yK&1 != 0 {
		goto s3
	}
	yQ = kx & yL & 1
s4:
	gg = yQ<<3 | yM
	ky = kv
	qc = h1
	kz = 4
	goto di
sO:
	yM = yG & 7
	if kw != 0 {
		goto dj
	}
	if yM != 5 {
		goto dj
	}
	if yI&1 != 0 {
		goto s5
	}
	UM = z + h1
s6:
	gg = 17
	ky = kv
	qc = UM
	kz = 4
	goto di
s5:
	UM = h1 & 4294967295
	goto s6
sQ:
	yN = 8
	goto sR
sS:
	yP = yN
	goto sT
s3:
	yQ = yJ & 1
	goto s4
sV:
	yX = yW
	goto sW
sX:
	yY = yX
	goto sY
W:
	aco = 1
	if !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bj)+16)) = uint8(aco)
	*(*int64)(unsafe.Add(a, uint64(bj))) = qc
	acp = dl | kz
	*(*uint8)(unsafe.Add(a, uint64(bj)+9)) = uint8(acp)
	if yH == 32 {
		goto s7
	}
	y1 = 0
s8:
	acq = y1 | ky | gg
	*(*uint8)(unsafe.Add(a, uint64(bj)+8)) = uint8(acq)
	goto cE
s0:
	dl = 16
	goto W
sZ:
	dl = 32
	goto W
s1:
	y0 = 3
	goto s2
s7:
	y1 = -128
	goto s8
mM:
	if L&1 == 0 {
		KC = int32(uint32(p&4)>>2) & n
		goto ct
	}
	KC = A & 1
	goto ct
mz:
	y5 = y4
	goto mA
mB:
	gh = y4
	goto mC
mD:
	qe = base.I64_extend8_s(B)
	goto mE
mF:
	bk = b + 432
	kC = 0
	acs = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if acs&1 == kC {
		goto bv
	}
	y7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	kD = int32(uint32(y7) >> 6)
	if kD == 3 {
		goto bv
	}
	y8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if y8 == 16 {
		goto bv
	}
	act = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if act&1 == 0 {
		goto s9
	}
bv:
	qf = 0
	if !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bk))) = qf
	if !guarded && uint64(b+448)|(m.MemSize.Load()-uint64(b+448+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+448))) = qf
	*(*int64)(unsafe.Add(a, uint64(b+440))) = qf
dk:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+449)) >= 1<<48 {
		panic(oob{})
	}
	acz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+448)))
	if acz == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(gh)
	acA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+440)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(acA)
	acB = 42
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(acB)
	zt = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(zt)
	acC = int32(*(*uint8)(unsafe.Add(a, uint64(b)+441)))
	acD = acC | 128
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(acD)
	acE = y6 << 5
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(acE)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cy | qe<<32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+457)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+456)) = uint8(zt)
	goto b
s9:
	y9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	za = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	zb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	kE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	zc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h2 = *(*int64)(unsafe.Add(a, uint64(l1)))
	acu = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if acu&1 == 0 {
		goto ta
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if zb&1 != 0 {
		goto tb
	}
	if int32(uint32(kE&2)>>1) != 0 {
		goto tc
	}
	ze = 0
td:
	zf = zc & 1
	if zf != 0 {
		goto te
	}
	zg = 0
tf:
	zj = int32(uint32(gi)>>3)&7 | zg
	zk = zf & kE
tg:
	zl = 3
	zm = gi & 7
	zn = zk<<(uint(zl)%32) | zm
	if kD&zl != 0 {
		goto th
	}
	zo = 16
ti:
	if zm == 5 {
		goto tj
	}
	zp = zn
tk:
	gj = zp
	kF = int32(uint32(gi)>>1) & 96
	qg = h2
	kG = zj & 15
dl:
	kH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch kH {
	case 0:
		dm = kH
		goto X
	default:
	case 5:
		goto tl
	case 6:
		goto tm
	}
	kI = 0
	if y9&1 == kI {
		dm = kI
		goto X
	}
	zq = 4
	if gj&30 == zq {
		goto tn
	}
	zr = zq
to:
	if kH == zr {
		dm = kI
		goto X
	}
	qh = 0
	if !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bk))) = qh
	if !guarded && uint64(b+448)|(m.MemSize.Load()-uint64(b+448+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+448))) = qh
	*(*int64)(unsafe.Add(a, uint64(b+440))) = qh
	goto dk
tb:
	zi = 3
	acv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	zj = int32(uint32(gi)>>(uint(zi)%32))&7 | acv<<(uint(zi)%32)
	zk = za & 1
	goto tg
dm:
	if zb&1 != 0 {
		goto tp
	}
	zh = kE & zc & 1
tq:
	gj = zh<<3 | zd
	kF = kC
	qg = h2
	kG = 4
	goto dl
ta:
	zd = y7 & 7
	if kD != 0 {
		goto dm
	}
	if zd != 5 {
		goto dm
	}
	if y9&1 != 0 {
		goto tr
	}
	UO = z + h2
ts:
	gj = 17
	kF = kC
	qg = UO
	kG = 4
	goto dl
tr:
	UO = h2 & 4294967295
	goto ts
tc:
	ze = 8
	goto td
te:
	zg = ze
	goto tf
tp:
	zh = za & 1
	goto tq
th:
	zo = zn
	goto ti
tj:
	zp = zo
	goto tk
X:
	acw = 1
	if !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bk)+16)) = uint8(acw)
	*(*int64)(unsafe.Add(a, uint64(bk))) = qg
	acx = dm | kG
	*(*uint8)(unsafe.Add(a, uint64(bk)+9)) = uint8(acx)
	if y8 == 32 {
		goto tt
	}
	zs = 0
tu:
	acy = zs | kF | gj
	*(*uint8)(unsafe.Add(a, uint64(bk)+8)) = uint8(acy)
	goto dk
tm:
	dm = 16
	goto X
tl:
	dm = 32
	goto X
tn:
	zr = 3
	goto to
tt:
	zs = -128
	goto tu
mG:
	zu = x
	goto mH
hC:
	kJ = 1
	if bM&kJ != 0 {
		goto tv
	}
	zv = a0 & kJ
tw:
	if aZ&1 != 0 {
		goto tx
	}
	aq = zv
ty:
	switch k - 13 {
	case 0, 11:
		goto cv
	default:
	case 3, 27, 98:
		goto tz
	case 4, 28, 114:
		dx = kJ
		goto dn
	case 71, 72, 73, 74, 206, 210, 222, 226:
		goto tA
	case 75, 76, 79, 81:
		goto tB
	case 95, 96:
		goto cw
	case 97:
		goto tC
	case 99:
		goto tD
	case 100, 101, 102:
		goto tE
	case 113:
		goto tF
	case 151, 152, 159, 160:
		goto tG
	case 162:
		goto tH
	case 169, 170:
		goto tI
	case 171:
		goto tJ
	case 175, 176:
		goto tK
	case 177, 178:
		goto tL
	case 199:
		goto tM
	case 201:
		goto tN
	case 202:
		goto tO
	case 231, 232:
		goto tP
	}
	if k&252 == 28 {
		goto cv
	}
	AF = k & 240
	if AF == 64 {
		goto kL
	}
	if base.I32_extend8_s(k) < -112 {
		goto kR
	}
	if AF == 144 {
		goto tQ
	}
	if k&248 == 200 {
		goto kU
	}
	AG = 247
	if uint32((k&AG-96)&AG) < 3 {
		goto cw
	}
	k1 = 251
	AH = k & k1
	AI = 2
	if uint32(AI) < uint32((AH+40)&k1) {
		goto tR
	}
	AJ = 0
tS:
	if base.B2i32(uint32(AI) < uint32((AH+24)&k1))&AJ&base.B2i32(6 < uint32((k+8)&255)) != 0 {
		goto a
	}
	if aq != 1 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto a
	}
	switch k - 100 {
	case 0:
		goto tT
	case 1:
		goto tU
	case 2:
		goto tV
	default:
		goto lN
	case 16:
		goto tW
	case 17:
		goto tX
	case 18:
		goto tY
	case 112:
		goto cA
	case 116, 132, 148:
		goto tZ
	case 117, 133, 149:
		goto t0
	case 118:
		goto t1
	case 120, 136, 152:
		goto t2
	case 121, 137, 153:
		goto t3
	case 122:
		goto t4
	case 134:
		goto t5
	case 138:
		goto t6
	case 150:
		goto t7
	case 151:
		goto t8
	case 154:
		V = 1051104
		goto l
	}
tv:
	zv = 2
	goto tw
tx:
	aq = 3
	goto ty
t0:
	V = 1051130
	goto l
tZ:
	V = 1051128
	goto l
t3:
	V = 1051152
	goto l
t2:
	V = 1051154
	goto l
t6:
	V = 1051120
	goto l
t5:
	V = 1051118
	goto l
t4:
	V = 1051112
	goto l
t1:
	V = 1051110
	goto l
tV:
	V = 1051046
	goto l
tU:
	V = 1051044
	goto l
tT:
	V = 1051106
	goto l
tY:
	V = 1051144
	goto l
tX:
	V = 1051146
	goto l
tW:
	V = 1051148
	goto l
t8:
	V = 1051138
	goto l
t7:
	V = 1051142
	goto l
t9:
	Ez = bC & 7
	if Ez == 6 {
		goto ua
	}
	Vg = 1063782
ub:
	if Ez == 2 {
		goto uc
	}
	Vh = Vg
ud:
	ca = Vh
	goto K
ue:
	if bC&7 != 3 {
		goto lj
	}
	ca = 1063782
	goto K
uf:
	if bC&7 != 3 {
		goto li
	}
	ca = 1063782
	goto K
tA:
	if uint32(g&255) <= 191 {
		goto a
	}
	if base.B2i32(aq != 1)&base.B2i32(219 <= uint32(k)) != 0 {
		goto a
	}
	Ev = 2
	switch k - 84 {
	case 0:
		dB = Ev
		goto aN
	case 1:
		goto do
	case 2:
		goto dp
	default:
	}
	switch k - 219 {
	case 0:
		dB = Ev
		goto aN
	default:
	case 4:
		goto do
	case 16:
		goto dp
	}
	dB = 5
aN:
	Vf = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Vf
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	lY = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(lY)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(dB)
	afW = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(afW)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(lY)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Vf
	if n&1 != 0 {
		goto ug
	}
	Ew = lY
uh:
	if int32(uint32(p&4)>>2) != 0 {
		goto ui
	}
	Ex = 0
uj:
	Ey = int32(uint32(g)>>3)&7 | Ex
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(Ey)
	afX = (g&7|n&p<<3)&15 | Ey<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(afX)
	afY = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+881)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+880)) = uint8(afY)
	goto b
uk:
	Eq = 7
	Er = 3
	if n&1 != 0 {
		goto ul
	}
	Es = 0
um:
	if int32(uint32(p&4)>>2) != 0 {
		goto un
	}
	Et = 0
uo:
	Eu = int32(uint32(g)>>(uint(Er)%32))&Eq | Et
	dA = k - 88
	if uint32(dA&255) <= 4 {
		goto up
	}
	Vb = 3
uq:
	afS = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(afS)
	Vc = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = Vc
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	afT = 58
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(afT)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(Eu)
	afU = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(afU)
	afV = (g&Eq|n&p<<(uint(Er)%32))&15 | Eu<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(afV)
	if aZ&1 != 0 {
		goto ur
	}
	Vd = Vc
us:
	Ve = Vb | Vd
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Ve
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Ve)
	goto b
dn:
	if k&254 == 40 {
		lP = 128
		goto bw
	}
	if aq&3 == 1 {
		goto ut
	}
	Dk = 0
uu:
	if k&239 == 111 {
		goto uv
	}
	lG = 0
uw:
	if 17 < uint32(k) {
		lP = lG
		goto bw
	}
	if (bM|aZ)&1 == 0 {
		lP = lG
		goto bw
	}
	if 191 < uint32(g&255) {
		goto ux
	}
	bs = b + 800
	lH = 0
	afj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if afj&1 == lH {
		goto bx
	}
	Do = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	lI = int32(uint32(Do) >> 6)
	if lI == 3 {
		goto bx
	}
	Dp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if Dp == 16 {
		goto bx
	}
	afk = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if afk&1 == 0 {
		goto uy
	}
bx:
	qF = 0
	if !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bs))) = qF
	if !guarded && uint64(b+816)|(m.MemSize.Load()-uint64(b+816+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+816))) = qF
	*(*int64)(unsafe.Add(a, uint64(b+808))) = qF
dq:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+817)) >= 1<<48 {
		panic(oob{})
	}
	afq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+816)))
	if afq != 0 {
		goto uz
	}
	goto a
tz:
	dx = 0
	goto dn
tK:
	if bM&1 != 0 {
		goto k8
	}
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	if n&1 != 0 {
		goto uA
	}
	CU = 0
uB:
	if int32(uint32(p&4)>>2) != 0 {
		goto uC
	}
	CV = 0
uD:
	if k == 189 {
		goto uE
	}
	CW = 0
uF:
	CX = int32(uint32(g)>>3)&7 | CV | CW
	if 191 < uint32(g&255) {
		goto lO
	}
	br = b + 768
	lz = 0
	ae7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if ae7&1 == lz {
		goto by
	}
	CY = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	lA = int32(uint32(CY) >> 6)
	if lA == 3 {
		goto by
	}
	CZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if CZ == 16 {
		goto by
	}
	ae8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if ae8&1 == 0 {
		goto uG
	}
by:
	qC = 0
	if !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(br))) = qC
	if !guarded && uint64(b+784)|(m.MemSize.Load()-uint64(b+784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+784))) = qC
	*(*int64)(unsafe.Add(a, uint64(b+776))) = qC
dr:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+785)) >= 1<<48 {
		panic(oob{})
	}
	afe = int32(*(*uint8)(unsafe.Add(a, uint64(b)+784)))
	if afe == 0 {
		goto a
	}
	aff = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aff)
	awp = *(*int64)(unsafe.Add(a, uint64(b)+768))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = awp
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	afg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+777)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(afg)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	afh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+776)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(afh)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(CX)
	afi = 55
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(afi)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	goto b
uH:
	bq = b + 736
	ls = 0
	aeU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aeU&1 == ls {
		goto bz
	}
	Cu = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	lt = int32(uint32(Cu) >> 6)
	if lt == 3 {
		goto bz
	}
	Cv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if Cv == 16 {
		goto bz
	}
	aeV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aeV&1 == 0 {
		goto uI
	}
bz:
	qz = 0
	if !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bq))) = qz
	if !guarded && uint64(b+752)|(m.MemSize.Load()-uint64(b+752+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+752))) = qz
	*(*int64)(unsafe.Add(a, uint64(b+744))) = qz
ds:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+753)) >= 1<<48 {
		panic(oob{})
	}
	ae1 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+752)))
	if ae1 == 0 {
		goto a
	}
	CQ = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(CQ)
	awo = *(*int64)(unsafe.Add(a, uint64(b)+736))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = awo
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	ae2 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+744)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ae2)
	ae3 = 20
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ae3)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	ae4 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+745)))
	if k != 190 {
		goto uJ
	}
	CR = CQ
uK:
	ae5 = ae4 | CR
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ae5)
	if n&1 != 0 {
		goto uL
	}
	CS = 0
uM:
	if int32(uint32(p&4)>>2) != 0 {
		goto uN
	}
	CT = 0
uO:
	ae6 = int32(uint32(g)>>3)&7 | CT
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ae6)
	goto b
aO:
	U5 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = U5
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(z6)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(gx)
	aeS = 4
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aeS)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = U5
	Cr = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(Cr)
	if n&1 != 0 {
		goto uP
	}
	Cs = Cr
uQ:
	if int32(uint32(p&4)>>2) != 0 {
		goto uR
	}
	Ct = 0
uS:
	aeT = int32(uint32(g)>>3)&7 | Ct
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aeT)
	goto b
uT:
	if guarded && uint64(base.I64_extend_i32_u(dp)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dp))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dp)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	aeR = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dp))+uint64(_consts[13]))))
	gx = aeR
	goto aO
uU:
	gx = kT & 15
	goto aO
uV:
	gx = kT & 15
	goto aO
uW:
	bp = b + 712
	ll = 0
	aeE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aeE&1 == ll {
		goto bA
	}
	B1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	lm = int32(uint32(B1) >> 6)
	if lm == 3 {
		goto bA
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if B2 == 16 {
		goto bA
	}
	aeF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aeF&1 == 0 {
		goto uX
	}
bA:
	qw = 0
	if !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bp))) = qw
	if !guarded && uint64(b+728)|(m.MemSize.Load()-uint64(b+728+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+728))) = qw
	*(*int64)(unsafe.Add(a, uint64(b+720))) = qw
dt:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+729)) >= 1<<48 {
		panic(oob{})
	}
	aeL = int32(*(*uint8)(unsafe.Add(a, uint64(b)+728)))
	if aeL == 0 {
		goto a
	}
	Cn = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Cn)
	awn = *(*int64)(unsafe.Add(a, uint64(b)+712))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = awn
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	aeM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+720)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aeM)
	aeN = 19
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aeN)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	aeO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+721)))
	if k != 182 {
		goto uY
	}
	Co = Cn
uZ:
	aeP = aeO | Co
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aeP)
	if n&1 != 0 {
		goto u0
	}
	Cp = 0
u1:
	if int32(uint32(p&4)>>2) != 0 {
		goto u2
	}
	Cq = 0
u3:
	aeQ = int32(uint32(g)>>3)&7 | Cq
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aeQ)
	goto b
aP:
	U3 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = U3
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(z4)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(gu)
	BX = 3
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(BX)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = U3
	BY = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(BY)
	if n&1 != 0 {
		goto u4
	}
	BZ = BY
u5:
	if int32(uint32(p&4)>>2) != 0 {
		goto u6
	}
	B0 = 0
u7:
	aeD = int32(uint32(g)>>(uint(BX)%32))&7 | B0
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aeD)
	goto b
u8:
	if guarded && uint64(base.I64_extend_i32_u(do)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(do))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(do)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	aeC = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(do))+uint64(_consts[13]))))
	gu = aeC
	goto aP
u9:
	gu = kS & 15
	goto aP
va:
	gu = kS & 15
	goto aP
tG:
	if uint32(g&255) <= 191 {
		goto a
	}
	aex = base.B2i32(r == 64)
	if base.B2i32(aex == 0)&base.B2i32(r != 32) != 0 {
		goto a
	}
	if r == 64 {
		goto vb
	}
	U2 = 31
vc:
	lk = k & 1
	if lk != 0 {
		goto vd
	}
	qv = U2 & B
ve:
	if base.B2i32(lk == 0)&base.B2i32(qv == 0) != 0 {
		goto a
	}
	BT = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(BT)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = qv
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	aey = 52
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aey)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	BU = 1
	aez = lk<<(uint(BU)%32) | base.B2i32(171 < uint32(k))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aez)
	if n&BU != 0 {
		goto vf
	}
	BV = BT
vg:
	if int32(uint32(p&4)>>2) != 0 {
		goto vh
	}
	BW = 0
vi:
	aeA = int32(uint32(g)>>3)&7 | BW
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aeA)
	aeB = (g&7 | n&p<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aeB)
	goto b
tQ:
	if uint32(g&255) <= 191 {
		goto vj
	}
	aev = 16
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aev)
	lj = g&7 | n&p<<3
	if n&1 == 0 {
		goto vk
	}
	nq = lj & 15
	goto bh
tN:
	if aq != 1 {
		goto a
	}
	if 191 < uint32(g&255) {
		goto lP
	}
	at = b + 616
	awg = m.G0
	bV = awg - 32
	m.G0 = bV
	ad2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ad3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	ad4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ad5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	ad6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	ad7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bV+8, l1, z, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+25)) >= 1<<48 {
		panic(oob{})
	}
	ad8 = int32(*(*uint8)(unsafe.Add(a, uint64(bV)+24)))
	if ad8 != 0 {
		goto vl
	}
	el = 0
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(at))) = el
	if !guarded && uint64(b+648)|(m.MemSize.Load()-uint64(b+648+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+648))) = el
	*(*int64)(unsafe.Add(a, uint64(b+640))) = el
	*(*int64)(unsafe.Add(a, uint64(b+632))) = el
	*(*int64)(unsafe.Add(a, uint64(b+624))) = el
vm:
	m.G0 = bV + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+649)) >= 1<<48 {
		panic(oob{})
	}
	aeg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+648)))
	if aeg == 0 {
		goto a
	}
	awi = *(*int64)(unsafe.Add(a, uint64(b)+616))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = awi
	awj = *(*int64)(unsafe.Add(a, uint64(b+640)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = awj
	awk = *(*int64)(unsafe.Add(a, uint64(b+632)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = awk
	awl = *(*int64)(unsafe.Add(a, uint64(b+624)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = awl
	goto b
tF:
	Bl = 30
	if (aq<<(uint(Bl)%32)-1073741824)>>(uint(Bl)%32) < 0 {
		goto a
	}
	Bm = (aZ ^ 1) & bM
	if 192 <= uint32(g&255) {
		goto vn
	}
	if Bm&1 != 0 {
		goto cB
	}
	lb = 4
	if K&1 == 0 {
		goto k7
	}
	gQ = lb
	goto aM
tC:
	if aq != 1 {
		goto a
	}
	if 191 < uint32(g&255) {
		goto lU
	}
	as = b + 512
	Be = 4
	if n&1 != 0 {
		goto vo
	}
	Bf = Be
vp:
	if int32(uint32(p&8)>>3) != 0 {
		goto vq
	}
	Bg = 4
vr:
	if K&1 != 0 {
		goto vs
	}
	Bh = Bg
vt:
	awa = m.G0
	bU = awa - 32
	m.G0 = bU
	adC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	adD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	adE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	adF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	adG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	adH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bU+8, l1, z, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bU) >= m.MaxMem || !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+25)) >= 1<<48 {
		panic(oob{})
	}
	adI = int32(*(*uint8)(unsafe.Add(a, uint64(bU)+24)))
	if adI != 0 {
		goto vu
	}
	ek = 0
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as))) = ek
	if !guarded && uint64(b+544)|(m.MemSize.Load()-uint64(b+544+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+544))) = ek
	*(*int64)(unsafe.Add(a, uint64(b+536))) = ek
	*(*int64)(unsafe.Add(a, uint64(b+528))) = ek
	*(*int64)(unsafe.Add(a, uint64(b+520))) = ek
vv:
	m.G0 = bU + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+545)) >= 1<<48 {
		panic(oob{})
	}
	adQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+544)))
	if adQ == 0 {
		goto a
	}
	awc = *(*int64)(unsafe.Add(a, uint64(b)+512))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = awc
	awd = *(*int64)(unsafe.Add(a, uint64(b+536)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = awd
	awe = *(*int64)(unsafe.Add(a, uint64(b+528)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = awe
	awf = *(*int64)(unsafe.Add(a, uint64(b+520)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = awf
	goto b
tJ:
	if bM&1 == 0 {
		goto a
	}
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	if l5&256 == 0 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto vw
	}
	UW = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UW
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	A8 = 1
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(A8)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	adz = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(adz)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = UW
	A9 = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(A9)
	Ba = 7
	Bb = 3
	adA = (g&Ba | n&p<<(uint(Bb)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(adA)
	if n&A8 != 0 {
		goto vx
	}
	Bc = A9
vy:
	if int32(uint32(p&4)>>2) != 0 {
		goto vz
	}
	Bd = 0
vA:
	adB = int32(uint32(g)>>(uint(Bb)%32))&Ba | Bd
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(adB)
	goto b
tM:
	if aq != 1 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto a
	}
	goto cA
tE:
	if aq != 1 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto a
	}
	bC = int32(uint32(g&248) >> 3)
	switch k - 113 {
	case 0:
		goto uf
	case 1:
		goto ue
	default:
		goto t9
	}
tP:
	if aq != 1 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	adi = 63
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(adi)
	adj = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(adj)
	AA = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(AA)
	AB = 1
	adk = k & AB
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(adk)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = pq & 1
	if n&AB != 0 {
		goto vB
	}
	AC = AA
vC:
	if int32(uint32(p&4)>>2) != 0 {
		goto vD
	}
	AD = 0
vE:
	AE = int32(uint32(g)>>3)&7 | AD
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(AE)
	adl = (g&7|n&p<<3)&15 | AE<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(adl)
	adm = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+897)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+896)) = uint8(adm)
	goto b
tB:
	z8 = 1
	if aZ&z8|bM&z8 == 0 {
		goto a
	}
	if 191 < uint32(g&255) {
		goto uk
	}
	bm = b + 856
	kU = 0
	ac4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if ac4&1 == kU {
		goto bB
	}
	z9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	kV = int32(uint32(z9) >> 6)
	if kV == 3 {
		goto bB
	}
	Aa = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if Aa == 16 {
		goto bB
	}
	ac5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if ac5&1 == 0 {
		goto vF
	}
bB:
	ql = 0
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm))) = ql
	if !guarded && uint64(b+872)|(m.MemSize.Load()-uint64(b+872+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+872))) = ql
	*(*int64)(unsafe.Add(a, uint64(b+864))) = ql
du:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+873)) >= 1<<48 {
		panic(oob{})
	}
	adb = int32(*(*uint8)(unsafe.Add(a, uint64(b)+872)))
	if adb == 0 {
		goto a
	}
	adc = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(adc)
	av9 = *(*int64)(unsafe.Add(a, uint64(b)+856))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av9
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	add = int32(*(*uint8)(unsafe.Add(a, uint64(b)+864)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(add)
	ade = 25
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ade)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if aZ&1 != 0 {
		goto vG
	}
	Av = 68
vH:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Av)
	if n&1 != 0 {
		goto vI
	}
	Aw = 0
vJ:
	if int32(uint32(p&4)>>2) != 0 {
		goto vK
	}
	Ax = 0
vL:
	adf = int32(uint32(g)>>3)&7 | Ax
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(adf)
	adg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+865)))
	Ay = k - 88
	if 5 <= uint32(Ay&255) {
		goto vM
	}
	Az = base.I32_wrap_i64(int64(base.Ui64(int64(278111748096)) >> (uint(base.I64_extend_i32_u(Ay)&255<<3) % 64)))
vN:
	adh = adg | Az
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(adh)
	goto b
tL:
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	if uint32(g&255) < 192 {
		goto uH
	}
	ac3 = base.B2i32(k == 190)
	if k == 190 {
		goto vO
	}
	z6 = 16
vP:
	z7 = g & 7
	kT = z7 | n&p<<3
	if ac3 == 0 {
		goto uU
	}
	if n&1 != 0 {
		goto uV
	}
	dp = z7 | 8
	if uint32(dp) < 12 {
		goto uT
	}
	gx = kT&15 + 12
	goto aO
tI:
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	if uint32(g&255) < 192 {
		goto uW
	}
	ac2 = base.B2i32(k == 182)
	if k == 182 {
		goto vQ
	}
	z4 = 16
vR:
	z5 = g & 7
	kS = z5 | n&p<<3
	if ac2 == 0 {
		goto u9
	}
	if n&1 != 0 {
		goto va
	}
	do = z5 | 8
	if uint32(do) < 12 {
		goto u8
	}
	gu = kS&15 + 12
	goto aP
tD:
	if aq == 0 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	acX = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(acX)
	acY = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(acY)
	if aq == 1 {
		goto vS
	}
	zZ = 61
vT:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(zZ)
	UR = 0
	if bM&1 != 0 {
		goto vU
	}
	US = UR
vV:
	if aZ&1 != 0 {
		goto vW
	}
	UT = US
vX:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = B&255 | UT
	z0 = 7
	z1 = 3
	acZ = (g&z0 | n&p<<(uint(z1)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(acZ)
	if n&1 != 0 {
		goto vY
	}
	z2 = 0
vZ:
	if int32(uint32(p&4)>>2) != 0 {
		goto v0
	}
	z3 = 0
v1:
	ac0 = int32(uint32(g)>>(uint(z1)%32))&z0 | z3
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ac0)
	ac1 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+657)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+656)) = uint8(ac1)
	goto b
tO:
	if aq != 1 {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto a
	}
	UQ = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UQ
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	kR = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(kR)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	acS = 32
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(acS)
	acT = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(acT)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(kR)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = UQ
	zV = 7
	zW = 3
	acU = (g&zV | n&p<<(uint(zW)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(acU)
	if n&1 != 0 {
		goto v2
	}
	zX = kR
v3:
	if int32(uint32(p&4)>>2) != 0 {
		goto v4
	}
	zY = 0
v5:
	acV = int32(uint32(g)>>(uint(zW)%32))&zV | zY
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(acV)
	acW = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+497)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+496)) = uint8(acW)
	goto b
tH:
	if base.B2i32(r != 32)&base.B2i32(r != 64) != 0 {
		goto a
	}
	if 191 < uint32(g&255) {
		goto l5
	}
	bl = b + 464
	kK = 0
	acG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if acG&1 == kK {
		goto bC
	}
	zw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	kL = int32(uint32(zw) >> 6)
	if kL == 3 {
		goto bC
	}
	zx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if zx == 16 {
		goto bC
	}
	acH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if acH&1 == 0 {
		goto v6
	}
bC:
	qi = 0
	if !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bl))) = qi
	if !guarded && uint64(b+480)|(m.MemSize.Load()-uint64(b+480+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+480))) = qi
	*(*int64)(unsafe.Add(a, uint64(b+472))) = qi
dv:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+481)) >= 1<<48 {
		panic(oob{})
	}
	acN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+480)))
	if acN == 0 {
		goto a
	}
	zS = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(zS)
	av8 = *(*int64)(unsafe.Add(a, uint64(b)+464))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = av8
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	acO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+473)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(acO)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	acP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+472)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(acP)
	acQ = 45
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(acQ)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if n&1 != 0 {
		goto v7
	}
	zT = zS
v8:
	if int32(uint32(p&4)>>2) != 0 {
		goto v9
	}
	zU = 0
wa:
	acR = int32(uint32(g)>>3)&7 | zU
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(acR)
	goto b
v6:
	zy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	zz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	zA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	zB = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h3 = *(*int64)(unsafe.Add(a, uint64(l1)))
	acI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if acI&1 == 0 {
		goto wb
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if zA&1 != 0 {
		goto wc
	}
	if int32(uint32(kM&2)>>1) != 0 {
		goto wd
	}
	zD = 0
we:
	zE = zB & 1
	if zE != 0 {
		goto wf
	}
	zF = 0
wg:
	zI = int32(uint32(gl)>>3)&7 | zF
	zJ = zE & kM
wh:
	zK = 3
	zL = gl & 7
	zM = zJ<<(uint(zK)%32) | zL
	if kL&zK != 0 {
		goto wi
	}
	zN = 16
wj:
	if zL == 5 {
		goto wk
	}
	zO = zM
wl:
	gm = zO
	kN = int32(uint32(gl)>>1) & 96
	qj = h3
	kO = zI & 15
dw:
	kP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch kP {
	case 0:
		dn = kP
		goto Y
	default:
	case 5:
		goto wm
	case 6:
		goto wn
	}
	kQ = 0
	if zy&1 == kQ {
		dn = kQ
		goto Y
	}
	zP = 4
	if gm&30 == zP {
		goto wo
	}
	zQ = zP
wp:
	if kP == zQ {
		dn = kQ
		goto Y
	}
	qk = 0
	if !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bl))) = qk
	if !guarded && uint64(b+480)|(m.MemSize.Load()-uint64(b+480+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+480))) = qk
	*(*int64)(unsafe.Add(a, uint64(b+472))) = qk
	goto dv
wc:
	zH = 3
	acJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	zI = int32(uint32(gl)>>(uint(zH)%32))&7 | acJ<<(uint(zH)%32)
	zJ = zz & 1
	goto wh
dx:
	if zA&1 != 0 {
		goto wq
	}
	zG = kM & zB & 1
wr:
	gm = zG<<3 | zC
	kN = kK
	qj = h3
	kO = 4
	goto dw
wb:
	zC = zw & 7
	if kL != 0 {
		goto dx
	}
	if zC != 5 {
		goto dx
	}
	if zy&1 != 0 {
		goto ws
	}
	UP = z + h3
wt:
	gm = 17
	kN = kK
	qj = UP
	kO = 4
	goto dw
ws:
	UP = h3 & 4294967295
	goto wt
wd:
	zD = 8
	goto we
wf:
	zF = zD
	goto wg
wq:
	zG = zz & 1
	goto wr
wi:
	zN = zM
	goto wj
wk:
	zO = zN
	goto wl
Y:
	acK = 1
	if !guarded && uint64(bl)|(m.MemSize.Load()-uint64(bl+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bl)+16)) = uint8(acK)
	*(*int64)(unsafe.Add(a, uint64(bl))) = qj
	acL = dn | kO
	*(*uint8)(unsafe.Add(a, uint64(bl)+9)) = uint8(acL)
	if zx == 32 {
		goto wu
	}
	zR = 0
wv:
	acM = zR | kN | gm
	*(*uint8)(unsafe.Add(a, uint64(bl)+8)) = uint8(acM)
	goto dv
wn:
	dn = 16
	goto Y
wm:
	dn = 32
	goto Y
wo:
	zQ = 3
	goto wp
wu:
	zR = -128
	goto wv
v7:
	zT = 8
	goto v8
v9:
	zU = zT
	goto wa
v2:
	zX = 8
	goto v3
v4:
	zY = zX
	goto v5
vS:
	zZ = 34
	goto vT
vU:
	US = 256
	goto vV
vW:
	UT = UR
	goto vX
vY:
	z2 = 8
	goto vZ
v0:
	z3 = z2
	goto v1
vQ:
	z4 = 8
	goto vR
vO:
	z6 = 8
	goto vP
vF:
	Ab = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	Ac = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Ae = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h4 = *(*int64)(unsafe.Add(a, uint64(l1)))
	ac6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if ac6&1 == 0 {
		goto ww
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Ad&1 != 0 {
		goto wx
	}
	if int32(uint32(kW&2)>>1) != 0 {
		goto wy
	}
	Ag = 0
wz:
	Ah = Ae & 1
	if Ah != 0 {
		goto wA
	}
	Ai = 0
wB:
	Al = int32(uint32(gn)>>3)&7 | Ai
	Am = Ah & kW
wC:
	An = 3
	Ao = gn & 7
	Ap = Am<<(uint(An)%32) | Ao
	if kV&An != 0 {
		goto wD
	}
	Aq = 16
wE:
	if Ao == 5 {
		goto wF
	}
	Ar = Ap
wG:
	gp = Ar
	kX = int32(uint32(gn)>>1) & 96
	qm = h4
	kY = Al & 15
dy:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch kZ {
	case 0:
		dq = kZ
		goto Z
	default:
	case 5:
		goto wH
	case 6:
		goto wI
	}
	k0 = 0
	if Ab&1 == k0 {
		dq = k0
		goto Z
	}
	As = 4
	if gp&30 == As {
		goto wJ
	}
	At = As
wK:
	if kZ == At {
		dq = k0
		goto Z
	}
	qn = 0
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bm))) = qn
	if !guarded && uint64(b+872)|(m.MemSize.Load()-uint64(b+872+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+872))) = qn
	*(*int64)(unsafe.Add(a, uint64(b+864))) = qn
	goto du
wx:
	Ak = 3
	ac7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Al = int32(uint32(gn)>>(uint(Ak)%32))&7 | ac7<<(uint(Ak)%32)
	Am = Ac & 1
	goto wC
dz:
	if Ad&1 != 0 {
		goto wL
	}
	Aj = kW & Ae & 1
wM:
	gp = Aj<<3 | Af
	kX = kU
	qm = h4
	kY = 4
	goto dy
ww:
	Af = z9 & 7
	if kV != 0 {
		goto dz
	}
	if Af != 5 {
		goto dz
	}
	if Ab&1 != 0 {
		goto wN
	}
	UU = z + h4
wO:
	gp = 17
	kX = kU
	qm = UU
	kY = 4
	goto dy
wN:
	UU = h4 & 4294967295
	goto wO
wy:
	Ag = 8
	goto wz
wA:
	Ai = Ag
	goto wB
wL:
	Aj = Ac & 1
	goto wM
wD:
	Aq = Ap
	goto wE
wF:
	Ar = Aq
	goto wG
Z:
	ac8 = 1
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bm)+16)) = uint8(ac8)
	*(*int64)(unsafe.Add(a, uint64(bm))) = qm
	ac9 = dq | kY
	*(*uint8)(unsafe.Add(a, uint64(bm)+9)) = uint8(ac9)
	if Aa == 32 {
		goto wP
	}
	Au = 0
wQ:
	ada = Au | kX | gp
	*(*uint8)(unsafe.Add(a, uint64(bm)+8)) = uint8(ada)
	goto du
wI:
	dq = 16
	goto Z
wH:
	dq = 32
	goto Z
wJ:
	At = 3
	goto wK
wP:
	Au = -128
	goto wQ
vG:
	Av = 72
	goto vH
vI:
	Aw = 8
	goto vJ
vK:
	Ax = Aw
	goto vL
vM:
	Az = -64
	goto vN
vB:
	AC = 8
	goto vC
vD:
	AD = AC
	goto vE
tR:
	AJ = base.B2i32(2 < uint32((k&239-100)&255))
	goto tS
vw:
	bn = b + 1936
	k2 = 0
	adn = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if adn&1 == k2 {
		goto bD
	}
	AK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	k3 = int32(uint32(AK) >> 6)
	if k3 == 3 {
		goto bD
	}
	AL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if AL == 16 {
		goto bD
	}
	ado = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if ado&1 == 0 {
		goto wR
	}
bD:
	qo = 0
	if !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bn))) = qo
	if !guarded && uint64(b+1952)|(m.MemSize.Load()-uint64(b+1952+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1952))) = qo
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = qo
dA:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1953)) >= 1<<48 {
		panic(oob{})
	}
	adu = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1952)))
	if adu == 0 {
		goto a
	}
	k9 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+488)) = uint8(k9)
	adv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1944)))
	adw = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1945)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(k9)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cy | 4294967296
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(adw)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(adv)
	adx = 73
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(adx)
	if n&1 != 0 {
		goto wS
	}
	A6 = k9
wT:
	if int32(uint32(p&4)>>2) != 0 {
		goto wU
	}
	A7 = 0
wV:
	ady = int32(uint32(g)>>3)&7 | A7
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ady)
	goto b
wR:
	AM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	AN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	AO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	AP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h5 = *(*int64)(unsafe.Add(a, uint64(l1)))
	adp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if adp&1 == 0 {
		goto wW
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if AO&1 != 0 {
		goto wX
	}
	if int32(uint32(k4&2)>>1) != 0 {
		goto wY
	}
	AR = 0
wZ:
	AS = AP & 1
	if AS != 0 {
		goto w0
	}
	AT = 0
w1:
	AW = int32(uint32(gq)>>3)&7 | AT
	AX = AS & k4
w2:
	AY = 3
	AZ = gq & 7
	A0 = AX<<(uint(AY)%32) | AZ
	if k3&AY != 0 {
		goto w3
	}
	A1 = 16
w4:
	if AZ == 5 {
		goto w5
	}
	A2 = A0
w6:
	gr = A2
	k5 = int32(uint32(gq)>>1) & 96
	qp = h5
	k6 = AW & 15
dB:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch k7 {
	case 0:
		dr = k7
		goto aa
	default:
	case 5:
		goto w7
	case 6:
		goto w8
	}
	k8 = 0
	if AM&1 == k8 {
		dr = k8
		goto aa
	}
	A3 = 4
	if gr&30 == A3 {
		goto w9
	}
	A4 = A3
xa:
	if k7 == A4 {
		dr = k8
		goto aa
	}
	qq = 0
	if !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bn))) = qq
	if !guarded && uint64(b+1952)|(m.MemSize.Load()-uint64(b+1952+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1952))) = qq
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = qq
	goto dA
wX:
	AV = 3
	adq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	AW = int32(uint32(gq)>>(uint(AV)%32))&7 | adq<<(uint(AV)%32)
	AX = AN & 1
	goto w2
dC:
	if AO&1 != 0 {
		goto xb
	}
	AU = k4 & AP & 1
xc:
	gr = AU<<3 | AQ
	k5 = k2
	qp = h5
	k6 = 4
	goto dB
wW:
	AQ = AK & 7
	if k3 != 0 {
		goto dC
	}
	if AQ != 5 {
		goto dC
	}
	if AM&1 != 0 {
		goto xd
	}
	UV = z + h5
xe:
	gr = 17
	k5 = k2
	qp = UV
	k6 = 4
	goto dB
xd:
	UV = h5 & 4294967295
	goto xe
wY:
	AR = 8
	goto wZ
w0:
	AT = AR
	goto w1
xb:
	AU = AN & 1
	goto xc
w3:
	A1 = A0
	goto w4
w5:
	A2 = A1
	goto w6
aa:
	adr = 1
	if !guarded && uint64(bn)|(m.MemSize.Load()-uint64(bn+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bn)+16)) = uint8(adr)
	*(*int64)(unsafe.Add(a, uint64(bn))) = qp
	ads = dr | k6
	*(*uint8)(unsafe.Add(a, uint64(bn)+9)) = uint8(ads)
	if AL == 32 {
		goto xf
	}
	A5 = 0
xg:
	adt = A5 | k5 | gr
	*(*uint8)(unsafe.Add(a, uint64(bn)+8)) = uint8(adt)
	goto dA
w8:
	dr = 16
	goto aa
w7:
	dr = 32
	goto aa
w9:
	A4 = 3
	goto xa
xf:
	A5 = -128
	goto xg
wS:
	A6 = 8
	goto wT
wU:
	A7 = A6
	goto wV
vx:
	Bc = 8
	goto vy
vz:
	Bd = Bc
	goto vA
vo:
	Bf = 8
	goto vp
vq:
	Bg = Bf
	goto vr
vs:
	Bh = Be
	goto vt
dD:
	adN = 0
	*(*uint8)(unsafe.Add(a, uint64(as)+24)) = uint8(adN)
	*(*int64)(unsafe.Add(a, uint64(as)+8)) = awb
	*(*uint16)(unsafe.Add(a, uint64(as)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(as)+5)) = uint8(adL)
	*(*uint8)(unsafe.Add(a, uint64(as)+4)) = uint8(adF)
	*(*uint8)(unsafe.Add(a, uint64(as)+2)) = uint8(adM)
	*(*int64)(unsafe.Add(a, uint64(as)+16)) = 0
	adO = Bh | Bj
	*(*uint8)(unsafe.Add(a, uint64(as)+3)) = uint8(adO)
	Bk = 3
	adP = int32(uint32(adC)>>(uint(Bk)%32))&7 | Bi<<(uint(Bk)%32)
	*(*uint8)(unsafe.Add(a, uint64(as)+1)) = uint8(adP)
	goto vv
xh:
	Bi = adH & int32(uint32(adG&4)>>2)
	Bj = 0
	goto dD
vu:
	adJ = 1
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(as)+32)) = uint8(adJ)
	adK = 25
	*(*uint8)(unsafe.Add(a, uint64(as))) = uint8(adK)
	adL = int32(*(*uint8)(unsafe.Add(a, uint64(bU)+17)))
	adM = int32(*(*uint8)(unsafe.Add(a, uint64(bU)+16)))
	awb = *(*int64)(unsafe.Add(a, uint64(bU)+8))
	if adE&1 == 0 {
		goto xh
	}
	Bi = adD & 1
	Bj = 128
	goto dD
vn:
	if Bm&1 != 0 {
		goto xi
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	adW = 48
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(adW)
	adX = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(adX)
	adY = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(adY)
	UY = 32
	Br = n & 1
	if Br != 0 {
		goto xj
	}
	UZ = UY
xk:
	if int32(uint32(p&8)>>3) != 0 {
		goto xl
	}
	U0 = 32
xm:
	if K&1 != 0 {
		goto xn
	}
	qr = U0
xo:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = qr
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(qr)
	if Br != 0 {
		goto xp
	}
	Bs = 0
xq:
	if int32(uint32(p&4)>>2) != 0 {
		goto xr
	}
	Bt = 0
xs:
	adZ = int32(uint32(g)>>3)&7 | Bt
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(adZ)
	ad0 = (g&7 | n&p<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ad0)
	ad1 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+561)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+560)) = uint8(ad1)
	goto b
xi:
	UX = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = UX
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	la = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(la)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	adR = 60
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(adR)
	adS = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(adS)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(la)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = UX
	Bn = 7
	Bo = 3
	adT = (g&Bn | n&p<<(uint(Bo)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(adT)
	if n&1 != 0 {
		goto xt
	}
	Bp = la
xu:
	if int32(uint32(p&4)>>2) != 0 {
		goto xv
	}
	Bq = 0
xw:
	adU = int32(uint32(g)>>(uint(Bo)%32))&Bn | Bq
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(adU)
	adV = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+553)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+552)) = uint8(adV)
	goto b
xt:
	Bp = 8
	goto xu
xv:
	Bq = Bp
	goto xw
xj:
	UZ = 64
	goto xk
xl:
	U0 = UZ
	goto xm
xn:
	qr = UY
	goto xo
xp:
	Bs = 8
	goto xq
xr:
	Bt = Bs
	goto xs
dE:
	aed = 0
	*(*uint8)(unsafe.Add(a, uint64(at)+24)) = uint8(aed)
	*(*int64)(unsafe.Add(a, uint64(at)+8)) = awh
	*(*uint16)(unsafe.Add(a, uint64(at)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(at)+5)) = uint8(aeb)
	*(*uint8)(unsafe.Add(a, uint64(at)+4)) = uint8(ad5)
	*(*uint8)(unsafe.Add(a, uint64(at)+2)) = uint8(aec)
	*(*int64)(unsafe.Add(a, uint64(at)+16)) = 0
	aee = 8 | Bv
	*(*uint8)(unsafe.Add(a, uint64(at)+3)) = uint8(aee)
	Bw = 3
	aef = int32(uint32(ad2)>>(uint(Bw)%32))&7 | Bu<<(uint(Bw)%32)
	*(*uint8)(unsafe.Add(a, uint64(at)+1)) = uint8(aef)
	goto vm
xx:
	Bu = ad7 & int32(uint32(ad6&4)>>2)
	Bv = 0
	goto dE
vl:
	ad9 = 1
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(at)+32)) = uint8(ad9)
	aea = 26
	*(*uint8)(unsafe.Add(a, uint64(at))) = uint8(aea)
	aeb = int32(*(*uint8)(unsafe.Add(a, uint64(bV)+17)))
	aec = int32(*(*uint8)(unsafe.Add(a, uint64(bV)+16)))
	awh = *(*int64)(unsafe.Add(a, uint64(bV)+8))
	if ad4&1 == 0 {
		goto xx
	}
	Bu = ad3 & 1
	Bv = 128
	goto dE
vj:
	bo = b + 688
	lc = 0
	aeh = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aeh&1 == lc {
		goto bE
	}
	Bx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ld = int32(uint32(Bx) >> 6)
	if ld == 3 {
		goto bE
	}
	By = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if By == 16 {
		goto bE
	}
	aei = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aei&1 == 0 {
		goto xy
	}
bE:
	qs = 0
	if !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bo))) = qs
	if !guarded && uint64(b+704)|(m.MemSize.Load()-uint64(b+704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+704))) = qs
	*(*int64)(unsafe.Add(a, uint64(b+696))) = qs
dF:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+705)) >= 1<<48 {
		panic(oob{})
	}
	aeo = int32(*(*uint8)(unsafe.Add(a, uint64(b)+704)))
	if aeo == 0 {
		goto a
	}
	aep = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aep)
	awm = *(*int64)(unsafe.Add(a, uint64(b)+688))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = awm
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	aeq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+697)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aeq)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aer = 8
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(aer)
	aes = int32(*(*uint8)(unsafe.Add(a, uint64(b)+696)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aes)
	aet = 51
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aet)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	aeu = k & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aeu)
	goto b
xy:
	Bz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	BA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	BB = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	le = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	BC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h6 = *(*int64)(unsafe.Add(a, uint64(l1)))
	aej = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aej&1 == 0 {
		goto xz
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if BB&1 != 0 {
		goto xA
	}
	if int32(uint32(le&2)>>1) != 0 {
		goto xB
	}
	BE = 0
xC:
	BF = BC & 1
	if BF != 0 {
		goto xD
	}
	BG = 0
xE:
	BJ = int32(uint32(gs)>>3)&7 | BG
	BK = BF & le
xF:
	BL = 3
	BM = gs & 7
	BN = BK<<(uint(BL)%32) | BM
	if ld&BL != 0 {
		goto xG
	}
	BO = 16
xH:
	if BM == 5 {
		goto xI
	}
	BP = BN
xJ:
	gt = BP
	lf = int32(uint32(gs)>>1) & 96
	qt = h6
	lg = BJ & 15
dG:
	lh = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch lh {
	case 0:
		ds = lh
		goto ab
	default:
	case 5:
		goto xK
	case 6:
		goto xL
	}
	li = 0
	if Bz&1 == li {
		ds = li
		goto ab
	}
	BQ = 4
	if gt&30 == BQ {
		goto xM
	}
	BR = BQ
xN:
	if lh == BR {
		ds = li
		goto ab
	}
	qu = 0
	if !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bo))) = qu
	if !guarded && uint64(b+704)|(m.MemSize.Load()-uint64(b+704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+704))) = qu
	*(*int64)(unsafe.Add(a, uint64(b+696))) = qu
	goto dF
xA:
	BI = 3
	aek = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	BJ = int32(uint32(gs)>>(uint(BI)%32))&7 | aek<<(uint(BI)%32)
	BK = BA & 1
	goto xF
dH:
	if BB&1 != 0 {
		goto xO
	}
	BH = le & BC & 1
xP:
	gt = BH<<3 | BD
	lf = lc
	qt = h6
	lg = 4
	goto dG
xz:
	BD = Bx & 7
	if ld != 0 {
		goto dH
	}
	if BD != 5 {
		goto dH
	}
	if Bz&1 != 0 {
		goto xQ
	}
	U1 = z + h6
xR:
	gt = 17
	lf = lc
	qt = U1
	lg = 4
	goto dG
xQ:
	U1 = h6 & 4294967295
	goto xR
xB:
	BE = 8
	goto xC
xD:
	BG = BE
	goto xE
xO:
	BH = BA & 1
	goto xP
xG:
	BO = BN
	goto xH
xI:
	BP = BO
	goto xJ
ab:
	ael = 1
	if !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bo)+16)) = uint8(ael)
	*(*int64)(unsafe.Add(a, uint64(bo))) = qt
	aem = ds | lg
	*(*uint8)(unsafe.Add(a, uint64(bo)+9)) = uint8(aem)
	if By == 32 {
		goto xS
	}
	BS = 0
xT:
	aen = BS | lf | gt
	*(*uint8)(unsafe.Add(a, uint64(bo)+8)) = uint8(aen)
	goto dF
xL:
	ds = 16
	goto ab
xK:
	ds = 32
	goto ab
xM:
	BR = 3
	goto xN
xS:
	BS = -128
	goto xT
vk:
	dt = lj ^ 8
	if !(uint32(dt&15) <= 11) {
		nq = lj&15 + 12
		goto bh
	}
	if guarded && uint64(base.I64_extend_i32_u(dt)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dt)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dt)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	aew = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dt)&15)+uint64(_consts[13]))))
	nq = aew
	goto bh
vb:
	U2 = 63
	goto vc
vd:
	qv = 0
	goto ve
vf:
	BV = 8
	goto vg
vh:
	BW = BV
	goto vi
u4:
	BZ = 8
	goto u5
u6:
	B0 = BZ
	goto u7
uX:
	B3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	B4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	B5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ln = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h7 = *(*int64)(unsafe.Add(a, uint64(l1)))
	aeG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aeG&1 == 0 {
		goto xU
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if B5&1 != 0 {
		goto xV
	}
	if int32(uint32(ln&2)>>1) != 0 {
		goto xW
	}
	B8 = 0
xX:
	B9 = B6 & 1
	if B9 != 0 {
		goto xY
	}
	Ca = 0
xZ:
	Cd = int32(uint32(gv)>>3)&7 | Ca
	Ce = B9 & ln
x0:
	Cf = 3
	Cg = gv & 7
	Ch = Ce<<(uint(Cf)%32) | Cg
	if lm&Cf != 0 {
		goto x1
	}
	Ci = 16
x2:
	if Cg == 5 {
		goto x3
	}
	Cj = Ch
x4:
	gw = Cj
	lo = int32(uint32(gv)>>1) & 96
	qx = h7
	lp = Cd & 15
dI:
	lq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch lq {
	case 0:
		du = lq
		goto ac
	default:
	case 5:
		goto x5
	case 6:
		goto x6
	}
	lr = 0
	if B3&1 == lr {
		du = lr
		goto ac
	}
	Ck = 4
	if gw&30 == Ck {
		goto x7
	}
	Cl = Ck
x8:
	if lq == Cl {
		du = lr
		goto ac
	}
	qy = 0
	if !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bp))) = qy
	if !guarded && uint64(b+728)|(m.MemSize.Load()-uint64(b+728+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+728))) = qy
	*(*int64)(unsafe.Add(a, uint64(b+720))) = qy
	goto dt
xV:
	Cc = 3
	aeH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Cd = int32(uint32(gv)>>(uint(Cc)%32))&7 | aeH<<(uint(Cc)%32)
	Ce = B4 & 1
	goto x0
dJ:
	if B5&1 != 0 {
		goto x9
	}
	Cb = ln & B6 & 1
ya:
	gw = Cb<<3 | B7
	lo = ll
	qx = h7
	lp = 4
	goto dI
xU:
	B7 = B1 & 7
	if lm != 0 {
		goto dJ
	}
	if B7 != 5 {
		goto dJ
	}
	if B3&1 != 0 {
		goto yb
	}
	U4 = z + h7
yc:
	gw = 17
	lo = ll
	qx = U4
	lp = 4
	goto dI
yb:
	U4 = h7 & 4294967295
	goto yc
xW:
	B8 = 8
	goto xX
xY:
	Ca = B8
	goto xZ
x9:
	Cb = B4 & 1
	goto ya
x1:
	Ci = Ch
	goto x2
x3:
	Cj = Ci
	goto x4
ac:
	aeI = 1
	if !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bp)+16)) = uint8(aeI)
	*(*int64)(unsafe.Add(a, uint64(bp))) = qx
	aeJ = du | lp
	*(*uint8)(unsafe.Add(a, uint64(bp)+9)) = uint8(aeJ)
	if B2 == 32 {
		goto yd
	}
	Cm = 0
ye:
	aeK = Cm | lo | gw
	*(*uint8)(unsafe.Add(a, uint64(bp)+8)) = uint8(aeK)
	goto dt
x6:
	du = 16
	goto ac
x5:
	du = 32
	goto ac
x7:
	Cl = 3
	goto x8
yd:
	Cm = -128
	goto ye
uY:
	Co = 64
	goto uZ
u0:
	Cp = 8
	goto u1
u2:
	Cq = Cp
	goto u3
uP:
	Cs = 8
	goto uQ
uR:
	Ct = Cs
	goto uS
uI:
	Cw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	Cx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Cy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	lu = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Cz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h8 = *(*int64)(unsafe.Add(a, uint64(l1)))
	aeW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aeW&1 == 0 {
		goto yf
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Cy&1 != 0 {
		goto yg
	}
	if int32(uint32(lu&2)>>1) != 0 {
		goto yh
	}
	CB = 0
yi:
	CC = Cz & 1
	if CC != 0 {
		goto yj
	}
	CD = 0
yk:
	CG = int32(uint32(gy)>>3)&7 | CD
	CH = CC & lu
yl:
	CI = 3
	CJ = gy & 7
	CK = CH<<(uint(CI)%32) | CJ
	if lt&CI != 0 {
		goto ym
	}
	CL = 16
yn:
	if CJ == 5 {
		goto yo
	}
	CM = CK
yp:
	gz = CM
	lv = int32(uint32(gy)>>1) & 96
	qA = h8
	lw = CG & 15
dK:
	lx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch lx {
	case 0:
		dv = lx
		goto ad
	default:
	case 5:
		goto yq
	case 6:
		goto yr
	}
	ly = 0
	if Cw&1 == ly {
		dv = ly
		goto ad
	}
	CN = 4
	if gz&30 == CN {
		goto ys
	}
	CO = CN
yt:
	if lx == CO {
		dv = ly
		goto ad
	}
	qB = 0
	if !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bq))) = qB
	if !guarded && uint64(b+752)|(m.MemSize.Load()-uint64(b+752+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+752))) = qB
	*(*int64)(unsafe.Add(a, uint64(b+744))) = qB
	goto ds
yg:
	CF = 3
	aeX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	CG = int32(uint32(gy)>>(uint(CF)%32))&7 | aeX<<(uint(CF)%32)
	CH = Cx & 1
	goto yl
dL:
	if Cy&1 != 0 {
		goto yu
	}
	CE = lu & Cz & 1
yv:
	gz = CE<<3 | CA
	lv = ls
	qA = h8
	lw = 4
	goto dK
yf:
	CA = Cu & 7
	if lt != 0 {
		goto dL
	}
	if CA != 5 {
		goto dL
	}
	if Cw&1 != 0 {
		goto yw
	}
	U6 = z + h8
yx:
	gz = 17
	lv = ls
	qA = U6
	lw = 4
	goto dK
yw:
	U6 = h8 & 4294967295
	goto yx
yh:
	CB = 8
	goto yi
yj:
	CD = CB
	goto yk
yu:
	CE = Cx & 1
	goto yv
ym:
	CL = CK
	goto yn
yo:
	CM = CL
	goto yp
ad:
	aeY = 1
	if !guarded && uint64(bq)|(m.MemSize.Load()-uint64(bq+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bq)+16)) = uint8(aeY)
	*(*int64)(unsafe.Add(a, uint64(bq))) = qA
	aeZ = dv | lw
	*(*uint8)(unsafe.Add(a, uint64(bq)+9)) = uint8(aeZ)
	if Cv == 32 {
		goto yy
	}
	CP = 0
yz:
	ae0 = CP | lv | gz
	*(*uint8)(unsafe.Add(a, uint64(bq)+8)) = uint8(ae0)
	goto ds
yr:
	dv = 16
	goto ad
yq:
	dv = 32
	goto ad
ys:
	CO = 3
	goto yt
yy:
	CP = -128
	goto yz
uJ:
	CR = 64
	goto uK
uL:
	CS = 8
	goto uM
uN:
	CT = CS
	goto uO
uA:
	CU = 8
	goto uB
uC:
	CV = CU
	goto uD
uE:
	CW = 16
	goto uF
uG:
	C0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	C1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	C2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	lB = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	C3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	h9 = *(*int64)(unsafe.Add(a, uint64(l1)))
	ae9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if ae9&1 == 0 {
		goto yA
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if C2&1 != 0 {
		goto yB
	}
	if int32(uint32(lB&2)>>1) != 0 {
		goto yC
	}
	C5 = 0
yD:
	C6 = C3 & 1
	if C6 != 0 {
		goto yE
	}
	C7 = 0
yF:
	Da = int32(uint32(gA)>>3)&7 | C7
	Db = C6 & lB
yG:
	Dc = 3
	Dd = gA & 7
	De = Db<<(uint(Dc)%32) | Dd
	if lA&Dc != 0 {
		goto yH
	}
	Df = 16
yI:
	if Dd == 5 {
		goto yJ
	}
	Dg = De
yK:
	gB = Dg
	lC = int32(uint32(gA)>>1) & 96
	qD = h9
	lD = Da & 15
dM:
	lE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch lE {
	case 0:
		dw = lE
		goto ae
	default:
	case 5:
		goto yL
	case 6:
		goto yM
	}
	lF = 0
	if C0&1 == lF {
		dw = lF
		goto ae
	}
	Dh = 4
	if gB&30 == Dh {
		goto yN
	}
	Di = Dh
yO:
	if lE == Di {
		dw = lF
		goto ae
	}
	qE = 0
	if !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(br))) = qE
	if !guarded && uint64(b+784)|(m.MemSize.Load()-uint64(b+784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+784))) = qE
	*(*int64)(unsafe.Add(a, uint64(b+776))) = qE
	goto dr
yB:
	C9 = 3
	afa = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Da = int32(uint32(gA)>>(uint(C9)%32))&7 | afa<<(uint(C9)%32)
	Db = C1 & 1
	goto yG
dN:
	if C2&1 != 0 {
		goto yP
	}
	C8 = lB & C3 & 1
yQ:
	gB = C8<<3 | C4
	lC = lz
	qD = h9
	lD = 4
	goto dM
yA:
	C4 = CY & 7
	if lA != 0 {
		goto dN
	}
	if C4 != 5 {
		goto dN
	}
	if C0&1 != 0 {
		goto yR
	}
	U7 = z + h9
yS:
	gB = 17
	lC = lz
	qD = U7
	lD = 4
	goto dM
yR:
	U7 = h9 & 4294967295
	goto yS
yC:
	C5 = 8
	goto yD
yE:
	C7 = C5
	goto yF
yP:
	C8 = C1 & 1
	goto yQ
yH:
	Df = De
	goto yI
yJ:
	Dg = Df
	goto yK
ae:
	afb = 1
	if !guarded && uint64(br)|(m.MemSize.Load()-uint64(br+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(br)+16)) = uint8(afb)
	*(*int64)(unsafe.Add(a, uint64(br))) = qD
	afc = dw | lD
	*(*uint8)(unsafe.Add(a, uint64(br)+9)) = uint8(afc)
	if CZ == 32 {
		goto yT
	}
	Dj = 0
yU:
	afd = Dj | lC | gB
	*(*uint8)(unsafe.Add(a, uint64(br)+8)) = uint8(afd)
	goto dr
yM:
	dw = 16
	goto ae
yL:
	dw = 32
	goto ae
yN:
	Di = 3
	goto yO
yT:
	Dj = -128
	goto yU
bw:
	DS = 30
	if (aq-base.B2i32(k&239 == 111))<<(uint(DS)%32)>>(uint(DS)%32) < 0 {
		goto a
	}
	if 192 <= uint32(g&255) {
		goto yV
	}
	bt = b + 832
	lR = 0
	afE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if afE&1 == lR {
		goto bF
	}
	D1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	lS = int32(uint32(D1) >> 6)
	if lS == 3 {
		goto bF
	}
	D2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if D2 == 16 {
		goto bF
	}
	afF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if afF&1 == 0 {
		goto yW
	}
bF:
	qJ = 0
	if !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bt))) = qJ
	if !guarded && uint64(b+848)|(m.MemSize.Load()-uint64(b+848+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+848))) = qJ
	*(*int64)(unsafe.Add(a, uint64(b+840))) = qJ
dO:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+849)) >= 1<<48 {
		panic(oob{})
	}
	afL = int32(*(*uint8)(unsafe.Add(a, uint64(b)+848)))
	if afL == 0 {
		goto a
	}
	afM = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(afM)
	awr = *(*int64)(unsafe.Add(a, uint64(b)+832))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = awr
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	afN = 16
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(afN)
	afO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+840)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(afO)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	afP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+841)))
	afQ = afP | lP
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(afQ)
	if dx != 0 {
		goto yX
	}
	En = 25
yY:
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(En)
	if n&1 != 0 {
		goto yZ
	}
	Eo = 0
y0:
	if int32(uint32(p&4)>>2) != 0 {
		goto y1
	}
	Ep = 0
y2:
	afR = int32(uint32(g)>>3)&7 | Ep
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(afR)
	goto b
ut:
	Dk = -128
	goto uu
uv:
	lG = Dk
	goto uw
uz:
	afx = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(afx)
	awq = *(*int64)(unsafe.Add(a, uint64(b)+800))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = awq
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	afy = int32(*(*uint8)(unsafe.Add(a, uint64(b)+809)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(afy)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	afz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+808)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(afz)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if dx != 0 {
		goto y3
	}
	DO = 25
y4:
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(DO)
	if aZ&1 != 0 {
		goto y5
	}
	DP = 4
y6:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(DP)
	if n&1 != 0 {
		goto y7
	}
	DQ = 0
y8:
	if int32(uint32(p&4)>>2) != 0 {
		goto y9
	}
	DR = 0
za:
	afA = int32(uint32(g)>>3)&7 | DR
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(afA)
	goto b
dP:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	afr = 58
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(afr)
	afs = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(afs)
	aft = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aft)
	afu = lO & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(afu)
	if aZ&1 != 0 {
		goto zb
	}
	qI = 8
zc:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = qI
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(qI)
	afv = (DN|DM&7)&15 | lO<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(afv)
	afw = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+793)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+792)) = uint8(afw)
	goto b
zd:
	if n&1 != 0 {
		goto ze
	}
	DK = 0
zf:
	if int32(uint32(p&4)>>2) != 0 {
		goto zg
	}
	DL = 0
zh:
	lO = int32(uint32(g)>>3)&7 | DL
	DM = g
	DN = n & p << 3
	goto dP
ux:
	if dx == 0 {
		goto zd
	}
	Dl = 3
	if n&1 != 0 {
		goto zi
	}
	Dm = 0
zj:
	if int32(uint32(p&4)>>2) != 0 {
		goto zk
	}
	Dn = 0
zl:
	lO = g&7 | n&p<<(uint(Dl)%32)
	DM = int32(uint32(g&248) >> (uint(Dl) % 32))
	DN = Dn
	goto dP
zi:
	Dm = -8
	goto zj
zk:
	Dn = Dm
	goto zl
uy:
	Dq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	Dr = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Ds = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	lJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Dt = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	ia = *(*int64)(unsafe.Add(a, uint64(l1)))
	afl = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if afl&1 == 0 {
		goto zm
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Ds&1 != 0 {
		goto zn
	}
	if int32(uint32(lJ&2)>>1) != 0 {
		goto zo
	}
	Dv = 0
zp:
	Dw = Dt & 1
	if Dw != 0 {
		goto zq
	}
	Dx = 0
zr:
	DA = int32(uint32(gC)>>3)&7 | Dx
	DB = Dw & lJ
zs:
	DC = 3
	DD = gC & 7
	DE = DB<<(uint(DC)%32) | DD
	if lI&DC != 0 {
		goto zt
	}
	DF = 16
zu:
	if DD == 5 {
		goto zv
	}
	DG = DE
zw:
	gD = DG
	lK = int32(uint32(gC)>>1) & 96
	qG = ia
	lL = DA & 15
dQ:
	lM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch lM {
	case 0:
		dy = lM
		goto af
	default:
	case 5:
		goto zx
	case 6:
		goto zy
	}
	lN = 0
	if Dq&1 == lN {
		dy = lN
		goto af
	}
	DH = 4
	if gD&30 == DH {
		goto zz
	}
	DI = DH
zA:
	if lM == DI {
		dy = lN
		goto af
	}
	qH = 0
	if !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bs))) = qH
	if !guarded && uint64(b+816)|(m.MemSize.Load()-uint64(b+816+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+816))) = qH
	*(*int64)(unsafe.Add(a, uint64(b+808))) = qH
	goto dq
zn:
	Dz = 3
	afm = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	DA = int32(uint32(gC)>>(uint(Dz)%32))&7 | afm<<(uint(Dz)%32)
	DB = Dr & 1
	goto zs
dR:
	if Ds&1 != 0 {
		goto zB
	}
	Dy = lJ & Dt & 1
zC:
	gD = Dy<<3 | Du
	lK = lH
	qG = ia
	lL = 4
	goto dQ
zm:
	Du = Do & 7
	if lI != 0 {
		goto dR
	}
	if Du != 5 {
		goto dR
	}
	if Dq&1 != 0 {
		goto zD
	}
	U8 = z + ia
zE:
	gD = 17
	lK = lH
	qG = U8
	lL = 4
	goto dQ
zD:
	U8 = ia & 4294967295
	goto zE
zo:
	Dv = 8
	goto zp
zq:
	Dx = Dv
	goto zr
zB:
	Dy = Dr & 1
	goto zC
zt:
	DF = DE
	goto zu
zv:
	DG = DF
	goto zw
af:
	afn = 1
	if !guarded && uint64(bs)|(m.MemSize.Load()-uint64(bs+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bs)+16)) = uint8(afn)
	*(*int64)(unsafe.Add(a, uint64(bs))) = qG
	afo = dy | lL
	*(*uint8)(unsafe.Add(a, uint64(bs)+9)) = uint8(afo)
	if Dp == 32 {
		goto zF
	}
	DJ = 0
zG:
	afp = DJ | lK | gD
	*(*uint8)(unsafe.Add(a, uint64(bs)+8)) = uint8(afp)
	goto dq
zy:
	dy = 16
	goto af
zx:
	dy = 32
	goto af
zz:
	DI = 3
	goto zA
zF:
	DJ = -128
	goto zG
ze:
	DK = 8
	goto zf
zg:
	DL = DK
	goto zh
zb:
	qI = 12
	goto zc
y3:
	DO = 26
	goto y4
y5:
	DP = 8
	goto y6
y7:
	DQ = 8
	goto y8
y9:
	DR = DQ
	goto za
yV:
	if dx != 0 {
		goto zH
	}
	if n&1 != 0 {
		goto zI
	}
	DW = 0
zJ:
	if int32(uint32(p&4)>>2) != 0 {
		goto zK
	}
	DX = 0
zL:
	lQ = int32(uint32(g)>>3)&7 | DX
	DY = g
	DZ = n & p << 3
zM:
	U9 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = U9
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	gE = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(gE)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(gE)
	afB = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(afB)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(gE)
	D0 = 15
	afC = lQ & D0
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(afC)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = U9
	afD = (DZ|DY&7)&D0 | lQ<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(afD)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+825)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+824)) = uint8(gE)
	goto b
zH:
	DT = 3
	if n&1 != 0 {
		goto zN
	}
	DU = 0
zO:
	if int32(uint32(p&4)>>2) != 0 {
		goto zP
	}
	DV = 0
zQ:
	lQ = g&7 | n&p<<(uint(DT)%32)
	DY = int32(uint32(g&248) >> (uint(DT) % 32))
	DZ = DV
	goto zM
zN:
	DU = -8
	goto zO
zP:
	DV = DU
	goto zQ
zI:
	DW = 8
	goto zJ
zK:
	DX = DW
	goto zL
yW:
	D3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	D4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	D5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	lT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	D6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	ib = *(*int64)(unsafe.Add(a, uint64(l1)))
	afG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if afG&1 == 0 {
		goto zR
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if D5&1 != 0 {
		goto zS
	}
	if int32(uint32(lT&2)>>1) != 0 {
		goto zT
	}
	D8 = 0
zU:
	D9 = D6 & 1
	if D9 != 0 {
		goto zV
	}
	Ea = 0
zW:
	Ed = int32(uint32(gF)>>3)&7 | Ea
	Ee = D9 & lT
zX:
	Ef = 3
	Eg = gF & 7
	Eh = Ee<<(uint(Ef)%32) | Eg
	if lS&Ef != 0 {
		goto zY
	}
	Ei = 16
zZ:
	if Eg == 5 {
		goto z0
	}
	Ej = Eh
z1:
	gG = Ej
	lU = int32(uint32(gF)>>1) & 96
	qK = ib
	lV = Ed & 15
dS:
	lW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch lW {
	case 0:
		dz = lW
		goto ag
	default:
	case 5:
		goto z2
	case 6:
		goto z3
	}
	lX = 0
	if D3&1 == lX {
		dz = lX
		goto ag
	}
	Ek = 4
	if gG&30 == Ek {
		goto z4
	}
	El = Ek
z5:
	if lW == El {
		dz = lX
		goto ag
	}
	qL = 0
	if !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bt))) = qL
	if !guarded && uint64(b+848)|(m.MemSize.Load()-uint64(b+848+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+848))) = qL
	*(*int64)(unsafe.Add(a, uint64(b+840))) = qL
	goto dO
zS:
	Ec = 3
	afH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Ed = int32(uint32(gF)>>(uint(Ec)%32))&7 | afH<<(uint(Ec)%32)
	Ee = D4 & 1
	goto zX
dT:
	if D5&1 != 0 {
		goto z6
	}
	Eb = lT & D6 & 1
z7:
	gG = Eb<<3 | D7
	lU = lR
	qK = ib
	lV = 4
	goto dS
zR:
	D7 = D1 & 7
	if lS != 0 {
		goto dT
	}
	if D7 != 5 {
		goto dT
	}
	if D3&1 != 0 {
		goto z8
	}
	Va = z + ib
z9:
	gG = 17
	lU = lR
	qK = Va
	lV = 4
	goto dS
z8:
	Va = ib & 4294967295
	goto z9
zT:
	D8 = 8
	goto zU
zV:
	Ea = D8
	goto zW
z6:
	Eb = D4 & 1
	goto z7
zY:
	Ei = Eh
	goto zZ
z0:
	Ej = Ei
	goto z1
ag:
	afI = 1
	if !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bt)+16)) = uint8(afI)
	*(*int64)(unsafe.Add(a, uint64(bt))) = qK
	afJ = dz | lV
	*(*uint8)(unsafe.Add(a, uint64(bt)+9)) = uint8(afJ)
	if D2 == 32 {
		goto Aa
	}
	Em = 0
Ab:
	afK = Em | lU | gG
	*(*uint8)(unsafe.Add(a, uint64(bt)+8)) = uint8(afK)
	goto dO
z3:
	dz = 16
	goto ag
z2:
	dz = 32
	goto ag
z4:
	El = 3
	goto z5
Aa:
	Em = -128
	goto Ab
yX:
	En = 26
	goto yY
yZ:
	Eo = 8
	goto y0
y1:
	Ep = Eo
	goto y2
ul:
	Es = 8
	goto um
un:
	Et = Es
	goto uo
up:
	if guarded && uint64(base.I64_extend_i32_u(dA)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dA)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dA)&255<<3+int64(_consts[20]))) >= 1<<48 {
		panic(oob{})
	}
	aws = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dA)&255<<3)+uint64(_consts[21])))
	Vb = aws
	goto uq
ur:
	Vd = 4
	goto us
dp:
	dB = 4
	goto aN
do:
	dB = 3
	goto aN
ug:
	Ew = 8
	goto uh
ui:
	Ex = Ew
	goto uj
ua:
	Vg = 1051042
	goto ub
uc:
	Vh = 1051040
	goto ud
ca:
	if L&1 == 0 {
		goto a
	}
	af3 = base.B2i32(a2&3 != 2)
	if a2&3 != 2 {
		goto C
	}
	if k != 246 {
		goto C
	}
	EH = 3
	if Q&EH != EH {
		goto C
	}
	if 191 < uint32(g&255) {
		goto C
	}
	if l5&65536 == 0 {
		goto C
	}
	bu = b + 1072
	l6 = 0
	af4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if af4&1 == l6 {
		goto bG
	}
	EI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	l7 = int32(uint32(EI) >> 6)
	if l7 == 3 {
		goto bG
	}
	EJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if EJ == 16 {
		goto bG
	}
	af5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if af5&1 == 0 {
		goto Ac
	}
bG:
	qM = 0
	if !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bu))) = qM
	if !guarded && uint64(b+1088)|(m.MemSize.Load()-uint64(b+1088+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1088))) = qM
	*(*int64)(unsafe.Add(a, uint64(b+1080))) = qM
dU:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1089)) >= 1<<48 {
		panic(oob{})
	}
	agb = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1088)))
	if agb == 0 {
		goto C
	}
	agc = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(agc)
	awt = *(*int64)(unsafe.Add(a, uint64(b)+1072))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = awt
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	agd = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1081)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(agd)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	age = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1080)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(age)
	agf = 53
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(agf)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	E4 = 32
	if b1&1 != 0 {
		goto Ad
	}
	E5 = E4
Ae:
	if K&1 != 0 {
		goto Af
	}
	E6 = E5
Ag:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(E6)
	E7 = 3
	agg = (int32(uint32(g)>>(uint(E7)%32))&7|A<<(uint(E7)%32))&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(agg)
	goto b
hE:
	EB = 3
	lZ = int32(uint32(g)>>(uint(EB)%32))&7 | A<<(uint(EB)%32)
	EF = x & 1
	goto hJ
hF:
	ED = 8
	goto hG
hH:
	EE = ED
	goto hI
Ac:
	EK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	EL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	EM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	EN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	ic = *(*int64)(unsafe.Add(a, uint64(l1)))
	af6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if af6&1 == 0 {
		goto Ah
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if EM&1 != 0 {
		goto Ai
	}
	if int32(uint32(l8&2)>>1) != 0 {
		goto Aj
	}
	EP = 0
Ak:
	EQ = EN & 1
	if EQ != 0 {
		goto Al
	}
	ER = 0
Am:
	EU = int32(uint32(gH)>>3)&7 | ER
	EV = EQ & l8
An:
	EW = 3
	EX = gH & 7
	EY = EV<<(uint(EW)%32) | EX
	if l7&EW != 0 {
		goto Ao
	}
	EZ = 16
Ap:
	if EX == 5 {
		goto Aq
	}
	E0 = EY
Ar:
	gI = E0
	l9 = int32(uint32(gH)>>1) & 96
	qN = ic
	ma = EU & 15
dV:
	mb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch mb {
	case 0:
		dC = mb
		goto ah
	default:
	case 5:
		goto As
	case 6:
		goto At
	}
	mc = 0
	if EK&1 == mc {
		dC = mc
		goto ah
	}
	E1 = 4
	if gI&30 == E1 {
		goto Au
	}
	E2 = E1
Av:
	if mb == E2 {
		dC = mc
		goto ah
	}
	qO = 0
	if !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bu))) = qO
	if !guarded && uint64(b+1088)|(m.MemSize.Load()-uint64(b+1088+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1088))) = qO
	*(*int64)(unsafe.Add(a, uint64(b+1080))) = qO
	goto dU
Ai:
	ET = 3
	af7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	EU = int32(uint32(gH)>>(uint(ET)%32))&7 | af7<<(uint(ET)%32)
	EV = EL & 1
	goto An
dW:
	if EM&1 != 0 {
		goto Aw
	}
	ES = l8 & EN & 1
Ax:
	gI = ES<<3 | EO
	l9 = l6
	qN = ic
	ma = 4
	goto dV
Ah:
	EO = EI & 7
	if l7 != 0 {
		goto dW
	}
	if EO != 5 {
		goto dW
	}
	if EK&1 != 0 {
		goto Ay
	}
	Vi = z + ic
Az:
	gI = 17
	l9 = l6
	qN = Vi
	ma = 4
	goto dV
Ay:
	Vi = ic & 4294967295
	goto Az
Aj:
	EP = 8
	goto Ak
Al:
	ER = EP
	goto Am
Aw:
	ES = EL & 1
	goto Ax
Ao:
	EZ = EY
	goto Ap
Aq:
	E0 = EZ
	goto Ar
ah:
	af8 = 1
	if !guarded && uint64(bu)|(m.MemSize.Load()-uint64(bu+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bu)+16)) = uint8(af8)
	*(*int64)(unsafe.Add(a, uint64(bu))) = qN
	af9 = dC | ma
	*(*uint8)(unsafe.Add(a, uint64(bu)+9)) = uint8(af9)
	if EJ == 32 {
		goto AA
	}
	E3 = 0
AB:
	aga = E3 | l9 | gI
	*(*uint8)(unsafe.Add(a, uint64(bu)+8)) = uint8(aga)
	goto dU
At:
	dC = 16
	goto ah
As:
	dC = 32
	goto ah
Au:
	E2 = 3
	goto Av
AA:
	E3 = -128
	goto AB
Ad:
	E5 = 64
	goto Ae
Af:
	E6 = E4
	goto Ag
l6:
	Fa = 8
	goto l7
l8:
	Fb = Fa
	goto l9
lV:
	Vl = 64
	goto lW
lX:
	Vm = Vl
	goto lY
lZ:
	qP = Vk
	goto l0
l1:
	Ff = 8
	goto l2
l3:
	Fg = Ff
	goto l4
lQ:
	Fh = 8
	goto lR
lS:
	Fi = Fh
	goto lT
m:
	if l5&2048 == 0 {
		goto a
	}
	F1 = 1
	qS = l5 & 32768
	bO = base.I32_wrap_i64(int64(uint64(qS)>>15)) | (I ^ F1)
	if aE == 0 {
		goto AC
	}
	H5 = a2 & 3
	if H5 != 2 {
		goto AD
	}
	if base.B2i32(Q&3 == 1)&base.B2i32(191 < uint32(g&255))&bO == 0 {
		goto a
	}
	Ib = 7
	mO = 3
	ab = g&Ib | x<<(uint(mO)%32)
	ac = int32(uint32(g)>>(uint(mO)%32))&Ib | A<<(uint(mO)%32)
	switch k - 24 {
	case 0, 64:
		goto AE
	case 1, 65:
		goto AF
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 34, 38, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 95, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127, 128, 129, 130, 131, 132, 133, 134, 135, 136, 137, 138, 139, 140, 141, 142, 143, 144, 145, 146, 147, 148, 149, 150, 151, 152, 153, 154, 155, 156, 157, 158, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170, 171, 172, 173, 174, 175, 176, 177, 178, 179, 180, 181, 182, 183, 184, 185, 186, 187, 188, 189, 190, 191, 192, 193, 194:
		goto a
	case 17:
		goto AG
	case 31:
		goto AH
	case 32:
		goto AI
	case 33:
		goto AJ
	case 35:
		goto AK
	case 36:
		goto AL
	case 37:
		goto AM
	case 39:
		goto AN
	case 40:
		goto AO
	case 96:
		goto AP
	case 97:
		goto AQ
	case 195:
		goto AR
	case 196:
		goto AS
	case 197:
		goto AT
	case 198:
		goto AU
	case 199:
		goto AV
	default:
	}
	if k != 0 {
		goto a
	}
	V0 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Ic = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Ic)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajv = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajv)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Ic)
	ajw = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajw)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V0
	if I&1 != 0 {
		goto AW
	}
	Id = -95
AX:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Id)
	ajx = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajx)
	ajy = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1473)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1472)) = uint8(ajy)
	goto b
bH:
	if Fr != 2 {
		goto m
	}
	if uint32(g&255) <= 191 {
		goto m
	}
	FH = 32
	if b1&1 != 0 {
		goto AY
	}
	FI = FH
AZ:
	if K&1 != 0 {
		goto A0
	}
	cq = FI
A1:
	switch k - 242 {
	case 0:
		goto A2
	case 1:
		goto A3
	default:
		goto m
	case 3, 5:
		goto A4
	case 4:
		goto dX
	}
dY:
	if uint32(Ft) < 192 {
		goto m
	}
	if Vw == 0 {
		goto m
	}
	agS = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(agS)
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	agT = 8
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(agT)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	agU = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(agU)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	FD = 32
	if b1&1 != 0 {
		goto A5
	}
	FE = FD
A6:
	if K&1 != 0 {
		goto A7
	}
	mf = FE
A8:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(mf)
	FF = 7
	mg = 3
	FG = 15
	agV = (g&FF | x<<(uint(mg)%32)) & FG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(agV)
	agW = (int32(uint32(g)>>(uint(mg)%32))&FF | A<<(uint(mg)%32)) & FG
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(agW)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = base.I64_extend_i32_u(mf-1) & B & 255
	goto b
lJ:
	Fy = 15
	Fz = 3
	FA = O & Fy
	FB = (int32(uint32(g)>>(uint(Fz)%32))&7 | A<<(uint(Fz)%32)) & Fy
	goto lK
cD:
	Fq = 3
	Fr = a2 & Fq
	if Fr != Fq {
		goto bH
	}
	if k != 240 {
		goto bH
	}
	Fs = 3
	if Q&Fs != Fs {
		goto bH
	}
	Vw = l5 & 65536
	Ft = g & 255
	if 191 < uint32(Ft) {
		goto dY
	}
	if Vw == 0 {
		goto dY
	}
	au = b + 1144
	Fu = 3
	agB = (int32(uint32(g)>>(uint(Fu)%32))&7 | A<<(uint(Fu)%32)) & 15
	Fv = (K ^ -1) & b1 & 1
	if Fv != 0 {
		goto A9
	}
	Fw = 32
Ba:
	if Fv != 0 {
		goto Bb
	}
	Fx = 31
Bc:
	aww = m.G0
	b7 = aww - 32
	m.G0 = b7
	agC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	awx = int64(*(*uint32)(unsafe.Add(a, uint64(l1))))
	m.StepsLeft = q - 1
	Fn17806(m, b7+8, l1, z, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+25)) >= 1<<48 {
		panic(oob{})
	}
	agD = int32(*(*uint8)(unsafe.Add(a, uint64(b7)+24)))
	if agD != 0 {
		goto Bd
	}
	en = 0
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au))) = en
	if !guarded && uint64(b+1176)|(m.MemSize.Load()-uint64(b+1176+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1176))) = en
	*(*int64)(unsafe.Add(a, uint64(b+1168))) = en
	*(*int64)(unsafe.Add(a, uint64(b+1160))) = en
	*(*int64)(unsafe.Add(a, uint64(b+1152))) = en
Be:
	m.G0 = b7 + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1177)) >= 1<<48 {
		panic(oob{})
	}
	agJ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1176)))
	if agJ == 0 {
		goto m
	}
	awy = *(*int64)(unsafe.Add(a, uint64(b)+1144))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = awy
	awz = *(*int64)(unsafe.Add(a, uint64(b+1168)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = awz
	awA = *(*int64)(unsafe.Add(a, uint64(b+1160)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = awA
	awB = *(*int64)(unsafe.Add(a, uint64(b+1152)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = awB
	goto b
Bf:
	if guarded && uint64(base.I64_extend_i32_s(dD)<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(dD)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(dD)<<3+int64(_consts[22]))) >= 1<<48 {
		panic(oob{})
	}
	awv = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(dD)<<3)+uint64(_consts[23])))
	aL = awv
	goto t
lE:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(cp)&3) - 1 {
	case 0:
		goto Bg
	case 1:
		goto Bh
	case 2:
		goto Bi
	default:
	}
	if l5&16384 == 0 {
		goto Bj
	}
	Vv = 1051148
Bk:
	aL = Vv
	goto t
lD:
	if l5&65536 == 0 {
		aL = em
		goto t
	}
	ck = 3
	if guarded && uint64(base.I64_extend_i32_u(cp^2)&ck<<(uint(ck)%64)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(cp^2)&ck<<(uint(ck)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(cp^2)&ck<<(uint(ck)%64)+int64(_consts[24]))) >= 1<<48 {
		panic(oob{})
	}
	awu = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(cp^2)&ck<<(uint(ck)%64))+uint64(_consts[25])))
	aL = awu
	goto t
lC:
	if cp&3 != 0 {
		aL = em
		goto t
	}
	if l5&16384 == 0 {
		aL = em
		goto t
	}
	agy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	Fk = 3
	dD = int32(uint32(agy)>>(uint(Fk)%32))&7 - 1
	if uint32(dD) < uint32(Fk) {
		goto Bf
	}
	aL = em
	goto t
lB:
	Vp = 1063782
	if base.I32_wrap_i64(int64(uint64(l5&16384)>>14)) != 0 {
		goto Bl
	}
	Vq = Vp
Bm:
	if cp&3 != 0 {
		goto Bn
	}
	Vr = Vq
Bo:
	aL = Vr
	goto t
Bl:
	Vq = 1051140
	goto Bm
Bn:
	Vr = Vp
	goto Bo
Bg:
	if l5&65536 == 0 {
		goto Bp
	}
	Vu = 1051150
Bq:
	aL = Vu
	goto t
Bh:
	if l5&65536 == 0 {
		goto Br
	}
	Vt = 1051152
Bs:
	aL = Vt
	goto t
Bi:
	if l5&65536 == 0 {
		goto Bt
	}
	Vs = 1051154
Bu:
	aL = Vs
	goto t
Bt:
	Vs = 1063782
	goto Bu
Br:
	Vt = 1063782
	goto Bs
Bp:
	Vu = 1063782
	goto Bq
Bj:
	Vv = 1063782
	goto Bk
lF:
	Fm = 64
	goto lG
lH:
	Fn = Fl
	goto lI
A9:
	Fw = 64
	goto Ba
Bb:
	Fx = 63
	goto Bc
Bd:
	agE = 1
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(au)+32)) = uint8(agE)
	agF = 0
	*(*uint8)(unsafe.Add(a, uint64(au)+24)) = uint8(agF)
	*(*uint16)(unsafe.Add(a, uint64(au)+6)) = uint16(f)
	agG = int32(*(*uint8)(unsafe.Add(a, uint64(b7)+17)))
	*(*uint8)(unsafe.Add(a, uint64(au)+5)) = uint8(agG)
	*(*uint8)(unsafe.Add(a, uint64(au)+4)) = uint8(agC)
	*(*uint8)(unsafe.Add(a, uint64(au)+3)) = uint8(Fw)
	agH = int32(*(*uint8)(unsafe.Add(a, uint64(b7)+16)))
	*(*uint8)(unsafe.Add(a, uint64(au)+2)) = uint8(agH)
	*(*uint8)(unsafe.Add(a, uint64(au)+1)) = uint8(agB)
	agI = 73
	*(*uint8)(unsafe.Add(a, uint64(au))) = uint8(agI)
	*(*int64)(unsafe.Add(a, uint64(au)+16)) = 0
	qQ = 255
	*(*int64)(unsafe.Add(a, uint64(au)+8)) = awx | base.I64_extend_i32_u(int32(8))&qQ<<32 | base.I64_extend_i32_u(int32(0))&qQ<<40 | base.I64_extend_i32_u(base.I32_wrap_i64(B)&Fx)&qQ<<44
	goto Be
lL:
	agM = 1
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(av)+32)) = uint8(agM)
	agN = 0
	*(*uint8)(unsafe.Add(a, uint64(av)+24)) = uint8(agN)
	*(*uint16)(unsafe.Add(a, uint64(av)+6)) = uint16(f)
	agO = int32(*(*uint8)(unsafe.Add(a, uint64(b8)+17)))
	*(*uint8)(unsafe.Add(a, uint64(av)+5)) = uint8(agO)
	*(*uint8)(unsafe.Add(a, uint64(av)+4)) = uint8(agK)
	*(*uint8)(unsafe.Add(a, uint64(av)+3)) = uint8(Fn)
	agP = int32(*(*uint8)(unsafe.Add(a, uint64(b8)+16)))
	*(*uint8)(unsafe.Add(a, uint64(av)+2)) = uint8(agP)
	*(*uint8)(unsafe.Add(a, uint64(av)+1)) = uint8(FB)
	agQ = 73
	*(*uint8)(unsafe.Add(a, uint64(av))) = uint8(agQ)
	*(*int64)(unsafe.Add(a, uint64(av)+16)) = 0
	qR = 255
	*(*int64)(unsafe.Add(a, uint64(av)+8)) = awD | base.I64_extend_i32_u(Fo)&qR<<32 | base.I64_extend_i32_u(FA)&qR<<40 | base.I64_extend_i32_u(FC)&qR<<44
	goto lM
A5:
	FE = 64
	goto A6
A7:
	mf = FD
	goto A8
AY:
	FI = 64
	goto AZ
A0:
	cq = FH
	goto A1
Bv:
	if Q&3 == 0 {
		goto m
	}
	if l5&65536 == 0 {
		goto m
	}
	VJ = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VJ
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cq)
	ahp = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ahp)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VJ
	ahq = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(ahq)
	FW = Q & 3
	if FW == 2 {
		goto Bw
	}
	FX = 6
Bx:
	if FW == 1 {
		goto By
	}
	FY = FX
Bz:
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(FY)
	FZ = 7
	ml = 3
	F0 = 15
	ahr = (g&FZ|x<<(uint(ml)%32))&F0 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ahr)
	ahs = (int32(uint32(g)>>(uint(ml)%32))&FZ | A<<(uint(ml)%32)) & F0
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ahs)
	goto b
BA:
	if Q&3 != 0 {
		goto m
	}
	if l5&65536 == 0 {
		goto m
	}
	VI = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VI
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	ahk = 12
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ahk)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cq)
	ahl = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ahl)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VI
	ahm = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(ahm)
	FU = 7
	mk = 3
	FV = 15
	ahn = (g&FU|x<<(uint(mk)%32))&FV | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ahn)
	aho = (int32(uint32(g)>>(uint(mk)%32))&FU | A<<(uint(mk)%32)) & FV
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aho)
	goto b
dX:
	FR = 3
	if Q&FR != FR {
		goto m
	}
	if l5&65536 == 0 {
		goto m
	}
	VH = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VH
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	ahf = 13
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ahf)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cq)
	ahg = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ahg)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VH
	ahh = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(ahh)
	FS = 7
	mj = 3
	FT = 15
	ahi = (g&FS|x<<(uint(mj)%32))&FT | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ahi)
	ahj = (int32(uint32(g)>>(uint(mj)%32))&FS | A<<(uint(mj)%32)) & FT
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ahj)
	goto b
dZ:
	switch k - 246 {
	case 0:
		goto dX
	case 1:
		goto Bv
	default:
		goto BA
	}
A3:
	if Q&3 != 0 {
		goto m
	}
	if l5&16384 == 0 {
		goto m
	}
	if g<<26>>29 <= 0 {
		goto BB
	}
	if guarded && uint64(base.I64_extend_i32_u(int32(uint32(g)>>3)&31-1)&7<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(int32(uint32(g)>>3)&31-1)&7<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(int32(uint32(g)>>3)&31-1)&7<<3+int64(_consts[22]))) >= 1<<48 {
		panic(oob{})
	}
	awK = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(int32(uint32(g)>>3)&31-1)&7<<3)+uint64(_consts[23])))
	cO = awK
BC:
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+2)) >= 1<<48 {
		panic(oob{})
	}
	ag9 = int32(*(*uint8)(unsafe.Add(a, uint64(cO)+1)))
	if ag9 == 0 {
		goto m
	}
	aha = int32(*(*uint8)(unsafe.Add(a, uint64(cO))))
	VG = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VG
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aha)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cq)
	FQ = 15
	ahb = O & FQ
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ahb)
	ahc = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ahc)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VG
	ahd = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(ahd)
	ahe = (g&7 | x<<3) & FQ
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ahe)
	goto b
A2:
	if Q&3 != 0 {
		goto m
	}
	if l5&16384 == 0 {
		goto m
	}
	VF = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VF
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	FN = 4
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(FN)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cq)
	ag5 = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ag5)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VF
	ag6 = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(ag6)
	FO = 7
	mi = 3
	FP = 15
	ag7 = (g&FO|x<<(uint(mi)%32))&FP | O<<(uint(FN)%32)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ag7)
	ag8 = (int32(uint32(g)>>(uint(mi)%32))&FO | A<<(uint(mi)%32)) & FP
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ag8)
	goto b
A4:
	cr = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	ep = 1063782
	agX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	switch agX - 242 {
	case 0:
		goto BD
	case 1:
		goto BE
	default:
		aM = ep
	case 3:
		goto BF
	case 5:
		goto BG
	}
u:
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+2)) >= 1<<48 {
		panic(oob{})
	}
	agZ = int32(*(*uint16)(unsafe.Add(a, uint64(aM))))
	if !guarded && uint64(b+1190)|(m.MemSize.Load()-uint64(b+1190+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+1190))) = uint16(agZ)
	ag0 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1191)))
	if ag0 == 0 {
		goto dZ
	}
	FK = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1190)))
	if 2 < uint32((FK-14)&255) {
		goto dZ
	}
	VE = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VE
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(FK)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cq)
	ag1 = 17
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ag1)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VE
	ag2 = 0
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(ag2)
	FL = 7
	mh = 3
	FM = 15
	ag3 = (g&FL|x<<(uint(mh)%32))&FM | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ag3)
	ag4 = (int32(uint32(g)>>(uint(mh)%32))&FL | A<<(uint(mh)%32)) & FM
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ag4)
	goto b
BH:
	if guarded && uint64(base.I64_extend_i32_s(dE)<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_s(dE)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_s(dE)<<3+int64(_consts[22]))) >= 1<<48 {
		panic(oob{})
	}
	awJ = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_s(dE)<<3)+uint64(_consts[23])))
	aM = awJ
	goto u
BG:
	switch base.I32_wrap_i64(base.I64_extend_i32_u(cr)&3) - 1 {
	case 0:
		goto BI
	case 1:
		goto BJ
	case 2:
		goto BK
	default:
	}
	if l5&16384 == 0 {
		goto BL
	}
	VD = 1051148
BM:
	aM = VD
	goto u
BF:
	if l5&65536 == 0 {
		aM = ep
		goto u
	}
	cl = 3
	if guarded && uint64(base.I64_extend_i32_u(cr^2)&cl<<(uint(cl)%64)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(cr^2)&cl<<(uint(cl)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(cr^2)&cl<<(uint(cl)%64)+int64(_consts[24]))) >= 1<<48 {
		panic(oob{})
	}
	awI = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(cr^2)&cl<<(uint(cl)%64))+uint64(_consts[25])))
	aM = awI
	goto u
BE:
	if cr&3 != 0 {
		aM = ep
		goto u
	}
	if l5&16384 == 0 {
		aM = ep
		goto u
	}
	agY = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	FJ = 3
	dE = int32(uint32(agY)>>(uint(FJ)%32))&7 - 1
	if uint32(dE) < uint32(FJ) {
		goto BH
	}
	aM = ep
	goto u
BD:
	Vx = 1063782
	if base.I32_wrap_i64(int64(uint64(l5&16384)>>14)) != 0 {
		goto BN
	}
	Vy = Vx
BO:
	if cr&3 != 0 {
		goto BP
	}
	Vz = Vy
BQ:
	aM = Vz
	goto u
BN:
	Vy = 1051140
	goto BO
BP:
	Vz = Vx
	goto BQ
BI:
	if l5&65536 == 0 {
		goto BR
	}
	VC = 1051150
BS:
	aM = VC
	goto u
BJ:
	if l5&65536 == 0 {
		goto BT
	}
	VB = 1051152
BU:
	aM = VB
	goto u
BK:
	if l5&65536 == 0 {
		goto BV
	}
	VA = 1051154
BW:
	aM = VA
	goto u
BV:
	VA = 1063782
	goto BW
BT:
	VB = 1063782
	goto BU
BR:
	VC = 1063782
	goto BS
BL:
	VD = 1063782
	goto BM
BB:
	cO = 1063782
	goto BC
Bw:
	FX = 7
	goto Bx
By:
	FY = 5
	goto Bz
ai:
	if guarded && uint64(b9) >= m.MaxMem || !guarded && uint64(b9)|(m.MemSize.Load()-uint64(b9+2)) >= 1<<48 {
		panic(oob{})
	}
	ak1 = int32(*(*uint8)(unsafe.Add(a, uint64(b9)+1)))
	if ak1 == 0 {
		goto a
	}
	ak2 = int32(*(*uint8)(unsafe.Add(a, uint64(b9))))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = B & 255
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ak3 = O & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ak3)
	ak4 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ak4)
	ak5 = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ak5)
	if I&1 != 0 {
		goto BX
	}
	IW = -128
BY:
	ak6 = ak2 | IW
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ak6)
	IX = g&7 | x<<3
	ak7 = IX<<4 | IX&15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ak7)
	ak8 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1457)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1456)) = uint8(ak8)
	goto b
BZ:
	if guarded && uint64(base.I64_extend_i32_u(bD^4)&7<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(bD^4)&7<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(bD^4)&7<<3+int64(_consts[16]))) >= 1<<48 {
		panic(oob{})
	}
	aw7 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(bD^4)&7<<3)+uint64(_consts[17])))
	b9 = aw7
	goto ai
B0:
	if guarded && uint64(base.I64_extend_i32_u(bD^4)&7<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(bD^4)&7<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(bD^4)&7<<3+int64(_consts[18]))) >= 1<<48 {
		panic(oob{})
	}
	aw6 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(bD^4)&7<<3)+uint64(_consts[19])))
	b9 = aw6
	goto ai
n:
	if guarded && uint64(U) >= m.MaxMem || !guarded && uint64(U)|(m.MemSize.Load()-uint64(U+2)) >= 1<<48 {
		panic(oob{})
	}
	akT = int32(*(*uint8)(unsafe.Add(a, uint64(U)+1)))
	if akT == 0 {
		goto a
	}
	IR = 7
	mX = 3
	akU = int32(*(*uint8)(unsafe.Add(a, uint64(U))))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	IS = k - 216
	if 21 < uint32(IS) {
		goto d0
	}
	IT = int32(1) << (uint(IS) % 32)
	if IT&51 != 0 {
		ig = 1
		goto d1
	}
	if IT&3342336 == 0 {
		goto d0
	}
	ig = 2
d1:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = ig
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ig)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akV = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akV)
	akW = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(akW)
	IU = 15
	akX = (int32(uint32(g)>>(uint(mX)%32))&IR | A<<(uint(mX)%32)) & IU
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akX)
	akY = (g&IR|x<<(uint(mX)%32))&IU | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(akY)
	if I&1 != 0 {
		goto B1
	}
	IV = -128
B2:
	akZ = akU | IV
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(akZ)
	ak0 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1465)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1464)) = uint8(ak0)
	goto b
B3:
	U = 1063782
	goto n
B4:
	Wl = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wl
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mV = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mV)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akP = 188
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(akP)
	akQ = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akQ)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mV)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wl
	IP = 7
	mW = 3
	IQ = 15
	akR = (g&IP | x<<(uint(mW)%32)) & IQ
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akR)
	akS = (int32(uint32(g)>>(uint(mW)%32))&IP | A<<(uint(mW)%32)) & IQ
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(akS)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1313)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1312)) = uint8(mV)
	goto b
B5:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akJ = 175
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(akJ)
	akK = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akK)
	akL = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(akL)
	Wj = 32
	if b1&1 != 0 {
		goto B6
	}
	Wk = Wj
B7:
	if K&1 != 0 {
		goto B8
	}
	q1 = Wk
B9:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = q1
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(q1)
	IN = 7
	mU = 3
	IO = 15
	akM = (g&IN | x<<(uint(mU)%32)) & IO
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(akM)
	akN = (int32(uint32(g)>>(uint(mU)%32))&IN | A<<(uint(mU)%32)) & IO
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akN)
	akO = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1209)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1208)) = uint8(akO)
	goto b
AC:
	switch k - 16 {
	case 0, 24, 95:
		goto Ca
	case 1, 25, 111:
		dG = F1
		goto d2
	default:
	case 68, 69, 70, 71, 203, 207, 219, 223:
		goto Cb
	case 72, 73, 76, 78:
		goto Cc
	case 92, 93:
		goto d3
	case 94:
		goto Cd
	case 96:
		goto Ce
	case 97, 98, 99:
		goto Cf
	case 103:
		goto Cg
	case 110:
		goto Ch
	case 196:
		goto Ci
	case 198:
		goto Cj
	case 199:
		goto Ck
	case 228, 229:
		goto Cl
	}
	Gl = 247
	if uint32((k&Gl-96)&Gl) < 3 {
		goto d3
	}
	mp = 251
	Gm = k & mp
	Gn = 3
	if uint32((Gm+40)&mp) < uint32(Gn) {
		goto Cm
	}
	Go = base.B2i32(uint32((k&239-100)&255) < 3)
Cn:
	Gp = 255
	if (base.B2i32(uint32((Gm+24)&mp) < uint32(Gn))|Go|base.B2i32(uint32((k+8)&Gp) < 7))&base.B2i32(Q&3 == 1)&base.B2i32(191 < uint32(g&Gp))&bO == 0 {
		goto a
	}
	switch k - 100 {
	case 0:
		goto Co
	case 1:
		goto Cp
	case 2:
		goto Cq
	default:
		goto B3
	case 16:
		goto Cr
	case 17:
		goto Cs
	case 18:
		goto Ct
	case 112:
		goto d4
	case 116, 132, 148:
		goto Cu
	case 117, 133, 149:
	case 118:
		goto Cv
	case 120, 136, 152:
		goto Cw
	case 121, 137, 153:
		goto Cx
	case 122:
		goto Cy
	case 134:
		goto Cz
	case 138:
		goto CA
	case 150:
		goto CB
	case 151:
		goto CC
	case 154:
		U = 1051104
		goto n
	}
	U = 1051130
	goto n
Cu:
	U = 1051128
	goto n
Cx:
	U = 1051152
	goto n
Cw:
	U = 1051154
	goto n
CA:
	U = 1051120
	goto n
Cz:
	U = 1051118
	goto n
Cy:
	U = 1051112
	goto n
Cv:
	U = 1051110
	goto n
Cq:
	U = 1051046
	goto n
Cp:
	U = 1051044
	goto n
Co:
	U = 1051106
	goto n
Ct:
	U = 1051144
	goto n
Cs:
	U = 1051146
	goto n
Cr:
	U = 1051148
	goto n
CC:
	U = 1051138
	goto n
CB:
	U = 1051142
	goto n
d4:
	U = 1051126
	goto n
Ci:
	if base.B2i32(Q&3 == 1)&base.B2i32(191 < uint32(g&255))&bO == 0 {
		goto a
	}
	goto d4
Cf:
	if base.B2i32(Q&3 == 1)&base.B2i32(191 < uint32(g&255))&bO == 0 {
		goto a
	}
	bD = int32(uint32(g&248) >> 3)
	switch k - 113 {
	case 0:
		goto CD
	case 1:
		goto CE
	default:
	}
	H4 = bD & 7
	if H4 == 6 {
		goto CF
	}
	VY = 1063782
CG:
	if H4 == 2 {
		goto CH
	}
	VZ = VY
CI:
	b9 = VZ
	goto ai
Cl:
	if base.B2i32(Q&3 == 1)&base.B2i32(191 < uint32(g&255))&bO == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajk = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajk)
	ajl = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ajl)
	H0 = 1
	ajm = k & H0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ajm)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = pq & 1
	if I&H0 != 0 {
		goto CJ
	}
	H1 = -65
CK:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(H1)
	H2 = 7
	mM = 3
	H3 = 15
	ajn = (g&H2|x<<(uint(mM)%32))&H3 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajn)
	ajo = (int32(uint32(g)>>(uint(mM)%32))&H2 | A<<(uint(mM)%32)) & H3
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajo)
	ajp = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1449)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1448)) = uint8(ajp)
	goto b
d3:
	HV = 3
	if base.B2i32(Q&HV == 1)&base.B2i32(191 < uint32(g&255))&bO == 0 {
		goto a
	}
	HW = 7
	mL = 3
	if k == 108 {
		gN = HV
		goto d5
	}
	HX = k - 96
	if uint32(HX&255) < 3 {
		gN = HX
		goto d5
	}
	if 3 <= uint32((k-104)&255) {
		goto CL
	}
	HY = k - 100
CM:
	gN = HY
d5:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(gN)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajf = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajf)
	ajg = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ajg)
	ajh = (int32(uint32(g)>>(uint(mL)%32))&HW | A<<(uint(mL)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajh)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = base.I64_extend_i32_u(gN) & 255
	if I&1 != 0 {
		goto CN
	}
	HZ = -69
CO:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(HZ)
	aji = (g&HW|x<<(uint(mL)%32))&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aji)
	ajj = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1441)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1440)) = uint8(ajj)
	goto b
Cb:
	if uint32(g&255) <= 191 {
		goto a
	}
	if 219 <= uint32(k) {
		goto CP
	}
CQ:
	HQ = 2
	switch k - 84 {
	case 0:
		dJ = HQ
		goto aQ
	case 1:
		goto d6
	case 2:
		goto d7
	default:
	}
	switch k - 219 {
	case 0:
		dJ = HQ
		goto aQ
	default:
	case 4:
		goto d6
	case 16:
		goto d7
	}
	dJ = 5
aQ:
	VX = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VX
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	HR = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(HR)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aja = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aja)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(HR)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VX
	if I&1 != 0 {
		goto CR
	}
	HS = -128
CS:
	ajb = dJ | HS
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ajb)
	HT = 7
	mK = 3
	HU = 15
	ajc = (g&HT|x<<(uint(mK)%32))&HU | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajc)
	ajd = (int32(uint32(g)>>(uint(mK)%32))&HT | A<<(uint(mK)%32)) & HU
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajd)
	aje = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1433)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1432)) = uint8(aje)
	goto b
d2:
	if k&254 == 40 {
		mB = 128
		goto bI
	}
	if Q&3 == 1 {
		goto CT
	}
	GL = 0
CU:
	if k&239 == 111 {
		goto CV
	}
	mt = 0
CW:
	if 17 < uint32(k) {
		mB = mt
		goto bI
	}
	GM = 30
	if 0 <= Q<<(uint(GM)%32)>>(uint(GM)%32) {
		mB = mt
		goto bI
	}
	if 191 < uint32(g&255) {
		goto CX
	}
	if O&15 != 0 {
		goto a
	}
	bv = b + 1376
	mu = 0
	aiH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aiH&1 == mu {
		goto bJ
	}
	GT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	mv = int32(uint32(GT) >> 6)
	if mv == 3 {
		goto bJ
	}
	GU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if GU == 16 {
		goto bJ
	}
	aiI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aiI&1 == 0 {
		goto CY
	}
bJ:
	qV = 0
	if !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bv))) = qV
	if !guarded && uint64(b+1392)|(m.MemSize.Load()-uint64(b+1392+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1392))) = qV
	*(*int64)(unsafe.Add(a, uint64(b+1384))) = qV
d8:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1393)) >= 1<<48 {
		panic(oob{})
	}
	aiO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1392)))
	if aiO == 0 {
		goto a
	}
	aiP = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aiP)
	aw4 = *(*int64)(unsafe.Add(a, uint64(b)+1376))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aw4
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	aiQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1385)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(aiQ)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aiR = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1384)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aiR)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if dG != 0 {
		goto CZ
	}
	Hg = 25
C0:
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(Hg)
	Hh = 3
	if Q&Hh == Hh {
		goto C1
	}
	Hi = -124
C2:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Hi)
	Hj = 3
	aiS = (int32(uint32(g)>>(uint(Hj)%32))&7 | A<<(uint(Hj)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aiS)
	goto b
Ca:
	dG = 0
	goto d2
Ce:
	ms = Q & 3
	GH = 0
	if base.B2i32(ms != GH)&base.B2i32(191 < uint32(g&255))&bO == GH {
		goto a
	}
	VS = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = VS
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aiv = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aiv)
	aiw = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aiw)
	aix = (g&7 | x<<3) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aix)
	if ms == 2 {
		goto C3
	}
	VT = VS
C4:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = B&255 | VT
	if ms == 1 {
		goto C5
	}
	GI = 61
C6:
	if I&1 != 0 {
		goto C7
	}
	GJ = -128
C8:
	aiy = GI | GJ
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(aiy)
	GK = 3
	aiz = (int32(uint32(g)>>(uint(GK)%32))&7 | A<<(uint(GK)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aiz)
	aiA = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1361)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1360)) = uint8(aiA)
	goto b
C9:
	ay = b + 1272
	Gw = 8
	Gx = 4
	if b1&1 != 0 {
		goto Da
	}
	Gy = Gx
Db:
	if K&1 != 0 {
		goto Dc
	}
	Gz = Gy
Dd:
	GA = Q & 3
	if GA == 2 {
		goto De
	}
	GB = Gz
Df:
	awY = m.G0
	bY = awY - 32
	m.G0 = bY
	aii = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	aij = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	aik = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ail = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	aim = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	ain = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bY+8, l1, z, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+25)) >= 1<<48 {
		panic(oob{})
	}
	aio = int32(*(*uint8)(unsafe.Add(a, uint64(bY)+24)))
	if aio != 0 {
		goto Dg
	}
	es = 0
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay))) = es
	if !guarded && uint64(b+1304)|(m.MemSize.Load()-uint64(b+1304+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1304))) = es
	*(*int64)(unsafe.Add(a, uint64(b+1296))) = es
	*(*int64)(unsafe.Add(a, uint64(b+1288))) = es
	*(*int64)(unsafe.Add(a, uint64(b+1280))) = es
Dh:
	m.G0 = bY + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1305)) >= 1<<48 {
		panic(oob{})
	}
	aiu = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1304)))
	if aiu == 0 {
		goto a
	}
	aw0 = *(*int64)(unsafe.Add(a, uint64(b)+1272))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = aw0
	aw1 = *(*int64)(unsafe.Add(a, uint64(b+1296)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = aw1
	aw2 = *(*int64)(unsafe.Add(a, uint64(b+1288)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = aw2
	aw3 = *(*int64)(unsafe.Add(a, uint64(b+1280)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = aw3
	goto b
Di:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aic = 176
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(aic)
	aid = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aid)
	aie = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aie)
	VQ = 32
	if b1&1 != 0 {
		goto Dj
	}
	VR = VQ
Dk:
	if K&1 != 0 {
		goto Dl
	}
	qT = VR
Dm:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = qT
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(qT)
	Gu = 7
	mr = 3
	Gv = 15
	aif = (g&Gu | x<<(uint(mr)%32)) & Gv
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aif)
	aig = (int32(uint32(g)>>(uint(mr)%32))&Gu | A<<(uint(mr)%32)) & Gv
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aig)
	aih = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1265)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1264)) = uint8(aih)
	goto b
Ck:
	if base.B2i32(Q&3 == 1)&base.B2i32(191 < uint32(g&255))&bO == 0 {
		goto a
	}
	VP = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VP
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Gq = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Gq)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ah8 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ah8)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Gq)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VP
	if I&1 != 0 {
		goto Dn
	}
	Gr = -96
Do:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Gr)
	Gs = 7
	mq = 3
	Gt = 15
	ah9 = (g&Gs | x<<(uint(mq)%32)) & Gt
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ah9)
	aia = (int32(uint32(g)>>(uint(mq)%32))&Gs | A<<(uint(mq)%32)) & Gt
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aia)
	aib = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1201)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1200)) = uint8(aib)
	goto b
Cc:
	Gh = 30
	if 0 <= Q<<(uint(Gh)%32)>>(uint(Gh)%32) {
		goto a
	}
	if uint32(g&255) <= 191 {
		goto a
	}
	Gi = 7
	mo = 3
	dF = k - 88
	if uint32(dF&255) <= 4 {
		goto Dp
	}
	VL = 3
Dq:
	ah3 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ah3)
	VM = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = VM
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ah4 = 186
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ah4)
	ah5 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ah5)
	Gj = 15
	ah6 = (int32(uint32(g)>>(uint(mo)%32))&Gi | A<<(uint(mo)%32)) & Gj
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ah6)
	ah7 = (g&Gi|x<<(uint(mo)%32))&Gj | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ah7)
	Gk = 3
	if Q&Gk == Gk {
		goto Dr
	}
	VN = VM
Ds:
	VO = VL | VN
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VO
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(VO)
	goto b
Cj:
	if Q&3 != 1 {
		goto a
	}
	if I&1 != 0 {
		goto a
	}
	if 191 < uint32(g&255) {
		goto B4
	}
	ax = b + 1320
	awR = m.G0
	bX = awR - 32
	m.G0 = bX
	ahO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ahP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	ahQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ahR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	ahS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	ahT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bX+8, l1, z, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+25)) >= 1<<48 {
		panic(oob{})
	}
	ahU = int32(*(*uint8)(unsafe.Add(a, uint64(bX)+24)))
	if ahU != 0 {
		goto Dt
	}
	er = 0
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax))) = er
	if !guarded && uint64(b+1352)|(m.MemSize.Load()-uint64(b+1352+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1352))) = er
	*(*int64)(unsafe.Add(a, uint64(b+1344))) = er
	*(*int64)(unsafe.Add(a, uint64(b+1336))) = er
	*(*int64)(unsafe.Add(a, uint64(b+1328))) = er
Du:
	m.G0 = bX + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1353)) >= 1<<48 {
		panic(oob{})
	}
	ah2 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1352)))
	if ah2 == 0 {
		goto a
	}
	awT = *(*int64)(unsafe.Add(a, uint64(b)+1320))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = awT
	awU = *(*int64)(unsafe.Add(a, uint64(b+1344)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = awU
	awV = *(*int64)(unsafe.Add(a, uint64(b+1336)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = awV
	awW = *(*int64)(unsafe.Add(a, uint64(b+1328)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = awW
	goto b
Ch:
	Gb = 30
	if (Q<<(uint(Gb)%32)-1073741824)>>(uint(Gb)%32) < 0 {
		goto a
	}
	if I&1 != 0 {
		goto a
	}
	if uint32(g&255) < 192 {
		goto C9
	}
	if Q&3 != 2 {
		goto Di
	}
	VK = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VK
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mm = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mm)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ahK = 188
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ahK)
	ahL = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ahL)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mm)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VK
	Gc = 7
	mn = 3
	Gd = 15
	ahM = (g&Gc | x<<(uint(mn)%32)) & Gd
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ahM)
	ahN = (int32(uint32(g)>>(uint(mn)%32))&Gc | A<<(uint(mn)%32)) & Gd
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ahN)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1257)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1256)) = uint8(mm)
	goto b
Cd:
	if Q&3 != 1 {
		goto a
	}
	if I&1 != 0 {
		goto a
	}
	if 191 < uint32(g&255) {
		goto B5
	}
	aw = b + 1216
	F5 = 4
	if b1&1 != 0 {
		goto Dv
	}
	F6 = F5
Dw:
	if K&1 != 0 {
		goto Dx
	}
	F7 = F6
Dy:
	awL = m.G0
	bW = awL - 32
	m.G0 = bW
	ahv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ahw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	ahx = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ahy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	ahz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	ahA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bW+8, l1, z, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+25)) >= 1<<48 {
		panic(oob{})
	}
	ahB = int32(*(*uint8)(unsafe.Add(a, uint64(bW)+24)))
	if ahB != 0 {
		goto Dz
	}
	eq = 0
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw))) = eq
	if !guarded && uint64(b+1248)|(m.MemSize.Load()-uint64(b+1248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1248))) = eq
	*(*int64)(unsafe.Add(a, uint64(b+1240))) = eq
	*(*int64)(unsafe.Add(a, uint64(b+1232))) = eq
	*(*int64)(unsafe.Add(a, uint64(b+1224))) = eq
DA:
	m.G0 = bW + 32
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1249)) >= 1<<48 {
		panic(oob{})
	}
	ahJ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1248)))
	if ahJ == 0 {
		goto a
	}
	awN = *(*int64)(unsafe.Add(a, uint64(b)+1216))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = awN
	awO = *(*int64)(unsafe.Add(a, uint64(b+1240)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = awO
	awP = *(*int64)(unsafe.Add(a, uint64(b+1232)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = awP
	awQ = *(*int64)(unsafe.Add(a, uint64(b+1224)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = awQ
	goto b
Cg:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	F2 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(F2)
	aht = 27
	*(*uint16)(unsafe.Add(a, uint64(l0))) = uint16(aht)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(F2)
	F3 = I & 1
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(F3)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = base.I64_extend_i32_u(I) & 1
	if F3 != 0 {
		goto DB
	}
	F4 = -127
DC:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(F4)
	ahu = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1193)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1192)) = uint8(ahu)
	goto b
DB:
	F4 = -63
	goto DC
Dv:
	F6 = 8
	goto Dw
Dx:
	F7 = F5
	goto Dy
d9:
	ahG = 0
	*(*uint8)(unsafe.Add(a, uint64(aw)+24)) = uint8(ahG)
	*(*int64)(unsafe.Add(a, uint64(aw)+8)) = awM
	*(*uint16)(unsafe.Add(a, uint64(aw)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(aw)+5)) = uint8(ahE)
	*(*uint8)(unsafe.Add(a, uint64(aw)+4)) = uint8(ahy)
	*(*uint8)(unsafe.Add(a, uint64(aw)+2)) = uint8(ahF)
	*(*int64)(unsafe.Add(a, uint64(aw)+16)) = 0
	ahH = F7 | F9
	*(*uint8)(unsafe.Add(a, uint64(aw)+3)) = uint8(ahH)
	Ga = 3
	ahI = int32(uint32(ahv)>>(uint(Ga)%32))&7 | F8<<(uint(Ga)%32)
	*(*uint8)(unsafe.Add(a, uint64(aw)+1)) = uint8(ahI)
	goto DA
DD:
	F8 = ahA & int32(uint32(ahz&4)>>2)
	F9 = 0
	goto d9
Dz:
	ahC = 1
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aw)+32)) = uint8(ahC)
	ahD = 25
	*(*uint8)(unsafe.Add(a, uint64(aw))) = uint8(ahD)
	ahE = int32(*(*uint8)(unsafe.Add(a, uint64(bW)+17)))
	ahF = int32(*(*uint8)(unsafe.Add(a, uint64(bW)+16)))
	awM = *(*int64)(unsafe.Add(a, uint64(bW)+8))
	if ahx&1 == 0 {
		goto DD
	}
	F8 = ahw & 1
	F9 = 128
	goto d9
ea:
	ahZ = 0
	*(*uint8)(unsafe.Add(a, uint64(ax)+24)) = uint8(ahZ)
	*(*int64)(unsafe.Add(a, uint64(ax)+8)) = awS
	*(*uint16)(unsafe.Add(a, uint64(ax)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(ax)+5)) = uint8(ahX)
	*(*uint8)(unsafe.Add(a, uint64(ax)+4)) = uint8(ahR)
	*(*uint8)(unsafe.Add(a, uint64(ax)+2)) = uint8(ahY)
	*(*int64)(unsafe.Add(a, uint64(ax)+16)) = 0
	ah0 = 8 | Gf
	*(*uint8)(unsafe.Add(a, uint64(ax)+3)) = uint8(ah0)
	Gg = 3
	ah1 = int32(uint32(ahO)>>(uint(Gg)%32))&7 | Ge<<(uint(Gg)%32)
	*(*uint8)(unsafe.Add(a, uint64(ax)+1)) = uint8(ah1)
	goto Du
DE:
	Ge = ahT & int32(uint32(ahS&4)>>2)
	Gf = 0
	goto ea
Dt:
	ahV = 1
	if !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ax)+32)) = uint8(ahV)
	ahW = 26
	*(*uint8)(unsafe.Add(a, uint64(ax))) = uint8(ahW)
	ahX = int32(*(*uint8)(unsafe.Add(a, uint64(bX)+17)))
	ahY = int32(*(*uint8)(unsafe.Add(a, uint64(bX)+16)))
	awS = *(*int64)(unsafe.Add(a, uint64(bX)+8))
	if ahQ&1 == 0 {
		goto DE
	}
	Ge = ahP & 1
	Gf = 128
	goto ea
Dp:
	if guarded && uint64(base.I64_extend_i32_u(dF)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dF)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dF)&255<<3+int64(_consts[20]))) >= 1<<48 {
		panic(oob{})
	}
	awX = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dF)&255<<3)+uint64(_consts[21])))
	VL = awX
	goto Dq
Dr:
	VN = 4
	goto Ds
Cm:
	Go = 1
	goto Cn
Dn:
	Gr = -32
	goto Do
Dj:
	VR = 64
	goto Dk
Dl:
	qT = VQ
	goto Dm
Da:
	Gy = Gw
	goto Db
Dc:
	Gz = Gx
	goto Dd
De:
	GB = Gw
	goto Df
eb:
	air = 0
	*(*uint8)(unsafe.Add(a, uint64(ay)+24)) = uint8(air)
	*(*int64)(unsafe.Add(a, uint64(ay)+8)) = awZ
	*(*uint16)(unsafe.Add(a, uint64(ay)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(ay)+5)) = uint8(aip)
	*(*uint8)(unsafe.Add(a, uint64(ay)+4)) = uint8(ail)
	*(*uint8)(unsafe.Add(a, uint64(ay)+2)) = uint8(aiq)
	*(*int64)(unsafe.Add(a, uint64(ay)+16)) = 0
	ais = GB | GF
	*(*uint8)(unsafe.Add(a, uint64(ay)+3)) = uint8(ais)
	GG = 3
	ait = int32(uint32(aii)>>(uint(GG)%32))&7 | GE<<(uint(GG)%32)
	*(*uint8)(unsafe.Add(a, uint64(ay)+1)) = uint8(ait)
	goto Dh
DF:
	GE = ain & int32(uint32(aim&4)>>2)
	GF = 0
	goto eb
Dg:
	GC = 1
	if !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ay)+32)) = uint8(GC)
	if base.B2i32(GA == 1)&GC != 0 {
		goto DG
	}
	GD = 25
DH:
	*(*uint8)(unsafe.Add(a, uint64(ay))) = uint8(GD)
	aip = int32(*(*uint8)(unsafe.Add(a, uint64(bY)+17)))
	aiq = int32(*(*uint8)(unsafe.Add(a, uint64(bY)+16)))
	awZ = *(*int64)(unsafe.Add(a, uint64(bY)+8))
	if aik&1 == 0 {
		goto DF
	}
	GE = aij & 1
	GF = 128
	goto eb
DG:
	GD = 26
	goto DH
C3:
	VT = 256
	goto C4
C5:
	GI = 34
	goto C6
C7:
	GJ = -64
	goto C8
bI:
	Hk = 30
	if (Q-base.B2i32(k&239 == 111))<<(uint(Hk)%32)>>(uint(Hk)%32) < 0 {
		goto a
	}
	if 192 <= uint32(g&255) {
		goto DI
	}
	bw = b + 1408
	mD = 0
	aiX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aiX&1 == mD {
		goto bK
	}
	Hr = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	mE = int32(uint32(Hr) >> 6)
	if mE == 3 {
		goto bK
	}
	Hs = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if Hs == 16 {
		goto bK
	}
	aiY = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aiY&1 == 0 {
		goto DJ
	}
bK:
	qY = 0
	if !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bw))) = qY
	if !guarded && uint64(b+1424)|(m.MemSize.Load()-uint64(b+1424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1424))) = qY
	*(*int64)(unsafe.Add(a, uint64(b+1416))) = qY
ec:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1425)) >= 1<<48 {
		panic(oob{})
	}
	ai4 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1424)))
	if ai4 == 0 {
		goto a
	}
	ai5 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ai5)
	aw5 = *(*int64)(unsafe.Add(a, uint64(b)+1408))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = aw5
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ai6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1416)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ai6)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	ai7 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1417)))
	ai8 = ai7 | mB
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ai8)
	if dG != 0 {
		goto DK
	}
	HN = 25
DL:
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(HN)
	if I&1 != 0 {
		goto DM
	}
	HO = -112
DN:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(HO)
	HP = 3
	ai9 = (int32(uint32(g)>>(uint(HP)%32))&7 | A<<(uint(HP)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ai9)
	goto b
CT:
	GL = -128
	goto CU
CV:
	mt = GL
	goto CW
CX:
	if dG != 0 {
		goto DO
	}
	GO = 3
	GP = int32(uint32(g)>>(uint(GO)%32))&7 | A<<(uint(GO)%32)
	GQ = g
	GR = x
DP:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aiB = 186
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(aiB)
	aiC = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aiC)
	aiD = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(aiD)
	aiE = GP & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aiE)
	GS = 3
	if Q&GS == GS {
		goto DQ
	}
	qU = 8
DR:
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = qU
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(qU)
	aiF = (GQ&7|GR<<3)&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aiF)
	aiG = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1369)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1368)) = uint8(aiG)
	goto b
DO:
	GN = 3
	GP = g&7 | x<<(uint(GN)%32)
	GQ = int32(uint32(g&248) >> (uint(GN) % 32))
	GR = A
	goto DP
DQ:
	qU = 12
	goto DR
CY:
	GV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	GW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	GX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	mw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	GY = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	id = *(*int64)(unsafe.Add(a, uint64(l1)))
	aiJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aiJ&1 == 0 {
		goto DS
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if GX&1 != 0 {
		goto DT
	}
	if int32(uint32(mw&2)>>1) != 0 {
		goto DU
	}
	G1 = 0
DV:
	G2 = GY & 1
	if G2 != 0 {
		goto DW
	}
	G3 = 0
DX:
	G6 = int32(uint32(gJ)>>3)&7 | G3
	G7 = G2 & mw
DY:
	G8 = 3
	G9 = gJ & 7
	Ha = G7<<(uint(G8)%32) | G9
	if mv&G8 != 0 {
		goto DZ
	}
	Hb = 16
D0:
	if G9 == 5 {
		goto D1
	}
	Hc = Ha
D2:
	gK = Hc
	mx = int32(uint32(gJ)>>1) & 96
	qW = id
	my = G6 & 15
ed:
	mz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch mz {
	case 0:
		dH = mz
		goto aj
	default:
	case 5:
		goto D3
	case 6:
		goto D4
	}
	mA = 0
	if GV&1 == mA {
		dH = mA
		goto aj
	}
	Hd = 4
	if gK&30 == Hd {
		goto D5
	}
	He = Hd
D6:
	if mz == He {
		dH = mA
		goto aj
	}
	qX = 0
	if !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bv))) = qX
	if !guarded && uint64(b+1392)|(m.MemSize.Load()-uint64(b+1392+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1392))) = qX
	*(*int64)(unsafe.Add(a, uint64(b+1384))) = qX
	goto d8
DT:
	G5 = 3
	aiK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	G6 = int32(uint32(gJ)>>(uint(G5)%32))&7 | aiK<<(uint(G5)%32)
	G7 = GW & 1
	goto DY
ee:
	if GX&1 != 0 {
		goto D7
	}
	G4 = mw & GY & 1
D8:
	gK = G4<<3 | GZ
	mx = mu
	qW = id
	my = 4
	goto ed
DS:
	GZ = GT & 7
	if mv != 0 {
		goto ee
	}
	if GZ != 5 {
		goto ee
	}
	if GV&1 != 0 {
		goto D9
	}
	VU = z + id
Ea:
	gK = 17
	mx = mu
	qW = VU
	my = 4
	goto ed
D9:
	VU = id & 4294967295
	goto Ea
DU:
	G1 = 8
	goto DV
DW:
	G3 = G1
	goto DX
D7:
	G4 = GW & 1
	goto D8
DZ:
	Hb = Ha
	goto D0
D1:
	Hc = Hb
	goto D2
aj:
	aiL = 1
	if !guarded && uint64(bv)|(m.MemSize.Load()-uint64(bv+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bv)+16)) = uint8(aiL)
	*(*int64)(unsafe.Add(a, uint64(bv))) = qW
	aiM = dH | my
	*(*uint8)(unsafe.Add(a, uint64(bv)+9)) = uint8(aiM)
	if GU == 32 {
		goto Eb
	}
	Hf = 0
Ec:
	aiN = Hf | mx | gK
	*(*uint8)(unsafe.Add(a, uint64(bv)+8)) = uint8(aiN)
	goto d8
D4:
	dH = 16
	goto aj
D3:
	dH = 32
	goto aj
D5:
	He = 3
	goto D6
Eb:
	Hf = -128
	goto Ec
CZ:
	Hg = 26
	goto C0
C1:
	Hi = -120
	goto C2
DI:
	if dG != 0 {
		goto Ed
	}
	Hm = 3
	mC = int32(uint32(g)>>(uint(Hm)%32))&7 | A<<(uint(Hm)%32)
	Hn = g
	Ho = x
Ee:
	VV = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = VV
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Hp = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Hp)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aiT = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aiT)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Hp)
	aiU = mC & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aiU)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = VV
	if I&1 != 0 {
		goto Ef
	}
	Hq = -128
Eg:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Hq)
	aiV = (Hn&7|Ho<<3)&15 | mC<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aiV)
	aiW = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1401)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1400)) = uint8(aiW)
	goto b
Ed:
	Hl = 3
	mC = g&7 | x<<(uint(Hl)%32)
	Hn = int32(uint32(g&248) >> (uint(Hl) % 32))
	Ho = A
	goto Ee
Ef:
	Hq = -64
	goto Eg
DJ:
	Ht = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	Hu = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Hv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	mF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Hw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	ie = *(*int64)(unsafe.Add(a, uint64(l1)))
	aiZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aiZ&1 == 0 {
		goto Eh
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Hv&1 != 0 {
		goto Ei
	}
	if int32(uint32(mF&2)>>1) != 0 {
		goto Ej
	}
	Hy = 0
Ek:
	Hz = Hw & 1
	if Hz != 0 {
		goto El
	}
	HA = 0
Em:
	HD = int32(uint32(gL)>>3)&7 | HA
	HE = Hz & mF
En:
	HF = 3
	HG = gL & 7
	HH = HE<<(uint(HF)%32) | HG
	if mE&HF != 0 {
		goto Eo
	}
	HI = 16
Ep:
	if HG == 5 {
		goto Eq
	}
	HJ = HH
Er:
	gM = HJ
	mG = int32(uint32(gL)>>1) & 96
	qZ = ie
	mH = HD & 15
ef:
	mI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch mI {
	case 0:
		dI = mI
		goto ak
	default:
	case 5:
		goto Es
	case 6:
		goto Et
	}
	mJ = 0
	if Ht&1 == mJ {
		dI = mJ
		goto ak
	}
	HK = 4
	if gM&30 == HK {
		goto Eu
	}
	HL = HK
Ev:
	if mI == HL {
		dI = mJ
		goto ak
	}
	q0 = 0
	if !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bw))) = q0
	if !guarded && uint64(b+1424)|(m.MemSize.Load()-uint64(b+1424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1424))) = q0
	*(*int64)(unsafe.Add(a, uint64(b+1416))) = q0
	goto ec
Ei:
	HC = 3
	ai0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	HD = int32(uint32(gL)>>(uint(HC)%32))&7 | ai0<<(uint(HC)%32)
	HE = Hu & 1
	goto En
eg:
	if Hv&1 != 0 {
		goto Ew
	}
	HB = mF & Hw & 1
Ex:
	gM = HB<<3 | Hx
	mG = mD
	qZ = ie
	mH = 4
	goto ef
Eh:
	Hx = Hr & 7
	if mE != 0 {
		goto eg
	}
	if Hx != 5 {
		goto eg
	}
	if Ht&1 != 0 {
		goto Ey
	}
	VW = z + ie
Ez:
	gM = 17
	mG = mD
	qZ = VW
	mH = 4
	goto ef
Ey:
	VW = ie & 4294967295
	goto Ez
Ej:
	Hy = 8
	goto Ek
El:
	HA = Hy
	goto Em
Ew:
	HB = Hu & 1
	goto Ex
Eo:
	HI = HH
	goto Ep
Eq:
	HJ = HI
	goto Er
ak:
	ai1 = 1
	if !guarded && uint64(bw)|(m.MemSize.Load()-uint64(bw+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bw)+16)) = uint8(ai1)
	*(*int64)(unsafe.Add(a, uint64(bw))) = qZ
	ai2 = dI | mH
	*(*uint8)(unsafe.Add(a, uint64(bw)+9)) = uint8(ai2)
	if Hs == 32 {
		goto EA
	}
	HM = 0
EB:
	ai3 = HM | mG | gM
	*(*uint8)(unsafe.Add(a, uint64(bw)+8)) = uint8(ai3)
	goto ec
Et:
	dI = 16
	goto ak
Es:
	dI = 32
	goto ak
Eu:
	HL = 3
	goto Ev
EA:
	HM = -128
	goto EB
DK:
	HN = 26
	goto DL
DM:
	HO = -96
	goto DN
CP:
	if base.B2i32(Q&3 == 1)&bO == 0 {
		goto a
	}
	goto CQ
d7:
	dJ = 4
	goto aQ
d6:
	dJ = 3
	goto aQ
CR:
	HS = -64
	goto CS
CL:
	HY = 7
	goto CM
CN:
	HZ = -5
	goto CO
CJ:
	H1 = -1
	goto CK
CE:
	if bD&7 != 3 {
		goto B0
	}
	b9 = 1063782
	goto ai
CD:
	if bD&7 != 3 {
		goto BZ
	}
	b9 = 1063782
	goto ai
CF:
	VY = 1051042
	goto CG
CH:
	VZ = 1051040
	goto CI
AD:
	H6 = 3
	H7 = 255
	if base.B2i32(H5 == H6)&base.B2i32(k&H7 == 15)&base.B2i32(Q&H6 == 1)&base.B2i32(191 < uint32(g&H7))&bO == 0 {
		goto a
	}
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajq = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajq)
	ajr = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ajr)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = B & 255
	if I&1 != 0 {
		goto EC
	}
	H8 = -66
ED:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(H8)
	H9 = 7
	mN = 3
	Ia = 15
	ajs = (g&H9|x<<(uint(mN)%32))&Ia | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajs)
	ajt = (int32(uint32(g)>>(uint(mN)%32))&H9 | A<<(uint(mN)%32)) & Ia
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajt)
	aju = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1625)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1624)) = uint8(aju)
	goto b
EC:
	H8 = -2
	goto ED
AQ:
	if qS == 0 {
		goto a
	}
	Wi = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wi
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	IK = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(IK)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akF = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akF)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(IK)
	IL = 15
	akG = ab & IL
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(akG)
	akH = ac & IL
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akH)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wi
	if I&1 != 0 {
		goto EE
	}
	IM = -84
EF:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(IM)
	akI = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1489)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1488)) = uint8(akI)
	goto b
AP:
	if qS == 0 {
		goto a
	}
	Wh = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wh
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	IH = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(IH)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akB = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akB)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(IH)
	II = 15
	akC = ab & II
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(akC)
	akD = ac & II
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akD)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wh
	if I&1 != 0 {
		goto EG
	}
	IJ = -85
EH:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(IJ)
	akE = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1481)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1480)) = uint8(akE)
	goto b
AF:
	Wg = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wg
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	IE = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(IE)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akx = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akx)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(IE)
	IF = 15
	aky = ab & IF
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aky)
	akz = ac & IF
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akz)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wg
	if I&1 != 0 {
		goto EI
	}
	IG = -82
EJ:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(IG)
	akA = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1617)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1616)) = uint8(akA)
	goto b
AE:
	Wf = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wf
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	IB = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(IB)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akt = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akt)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(IB)
	IC = 15
	aku = ab & IC
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aku)
	akv = ac & IC
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akv)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wf
	if I&1 != 0 {
		goto EK
	}
	ID = -83
EL:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ID)
	akw = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1609)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1608)) = uint8(akw)
	goto b
AV:
	if l5&512 == 0 {
		goto a
	}
	if I&1 != 0 {
		goto a
	}
	We = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = We
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mT = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mT)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akp = 180
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(akp)
	akq = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akq)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mT)
	IA = 15
	akr = ac & IA
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akr)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = We
	aks = ab&IA | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aks)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1601)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1600)) = uint8(mT)
	goto b
AU:
	if l5&512 == 0 {
		goto a
	}
	if I&1 != 0 {
		goto a
	}
	Wd = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wd
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mS = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mS)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akl = 179
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(akl)
	akm = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(akm)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mS)
	Iz = 15
	akn = ac & Iz
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akn)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wd
	ako = ab&Iz | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ako)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1593)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1592)) = uint8(mS)
	goto b
AT:
	if l5&512 == 0 {
		goto a
	}
	if I&1 != 0 {
		goto a
	}
	Wc = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wc
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mR = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mR)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akh = 178
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(akh)
	aki = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aki)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mR)
	Iy = 15
	akj = ac & Iy
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akj)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wc
	akk = ab&Iy | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(akk)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1585)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1584)) = uint8(mR)
	goto b
AS:
	if l5&512 == 0 {
		goto a
	}
	if I&1 != 0 {
		goto a
	}
	Wb = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wb
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mQ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mQ)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	akd = 177
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(akd)
	ake = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ake)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mQ)
	Ix = 15
	akf = ac & Ix
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akf)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wb
	akg = ab&Ix | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(akg)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1577)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1576)) = uint8(mQ)
	goto b
AR:
	if l5&512 == 0 {
		goto a
	}
	if I&1 != 0 {
		goto a
	}
	Wa = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wa
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mP = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mP)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aj9 = 181
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(aj9)
	aka = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aka)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mP)
	Iw = 15
	akb = ab & Iw
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(akb)
	akc = ac & Iw
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(akc)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wa
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1569)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1568)) = uint8(mP)
	goto b
AO:
	V9 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V9
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Iu = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Iu)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aj5 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aj5)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Iu)
	aj6 = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aj6)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V9
	if I&1 != 0 {
		goto EM
	}
	Iv = -71
EN:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Iv)
	aj7 = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aj7)
	aj8 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1561)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1560)) = uint8(aj8)
	goto b
AN:
	V8 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V8
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Is = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Is)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	aj1 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aj1)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Is)
	aj2 = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aj2)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V8
	if I&1 != 0 {
		goto EO
	}
	It = -99
EP:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(It)
	aj3 = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(aj3)
	aj4 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1553)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1552)) = uint8(aj4)
	goto b
AM:
	V7 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V7
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Iq = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Iq)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajX = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajX)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Iq)
	ajY = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajY)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V7
	if I&1 != 0 {
		goto EQ
	}
	Ir = -97
ER:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Ir)
	ajZ = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajZ)
	aj0 = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1545)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1544)) = uint8(aj0)
	goto b
AL:
	V6 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V6
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Io = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Io)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajT = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajT)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Io)
	ajU = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajU)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V6
	if I&1 != 0 {
		goto ES
	}
	Ip = -103
ET:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Ip)
	ajV = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajV)
	ajW = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1537)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1536)) = uint8(ajW)
	goto b
AK:
	V5 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V5
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Im = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Im)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajP = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajP)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Im)
	ajQ = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajQ)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V5
	if I&1 != 0 {
		goto EU
	}
	In = -100
EV:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(In)
	ajR = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajR)
	ajS = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1529)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1528)) = uint8(ajS)
	goto b
AJ:
	V4 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V4
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Ik = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Ik)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajL = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajL)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Ik)
	ajM = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajM)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V4
	if I&1 != 0 {
		goto EW
	}
	Il = -98
EX:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Il)
	ajN = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajN)
	ajO = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1521)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1520)) = uint8(ajO)
	goto b
AI:
	V3 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V3
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Ii = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Ii)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajH = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajH)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Ii)
	ajI = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajI)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V3
	if I&1 != 0 {
		goto EY
	}
	Ij = -104
EZ:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Ij)
	ajJ = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajJ)
	ajK = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1513)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1512)) = uint8(ajK)
	goto b
AH:
	V2 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V2
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Ig = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Ig)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajD = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajD)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Ig)
	ajE = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajE)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V2
	if I&1 != 0 {
		goto E0
	}
	Ih = -107
E1:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(Ih)
	ajF = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajF)
	ajG = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1505)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1504)) = uint8(ajG)
	goto b
AG:
	V1 = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = V1
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	Ie = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(Ie)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ajz = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ajz)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Ie)
	ajA = ac & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ajA)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = V1
	if I&1 != 0 {
		goto E2
	}
	If = -111
E3:
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(If)
	ajB = ab&15 | O<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ajB)
	ajC = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1497)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1496)) = uint8(ajC)
	goto b
AW:
	Id = -31
	goto AX
E2:
	If = -47
	goto E3
E0:
	Ih = -43
	goto E1
EY:
	Ij = -40
	goto EZ
EW:
	Il = -34
	goto EX
EU:
	In = -36
	goto EV
ES:
	Ip = -39
	goto ET
EQ:
	Ir = -33
	goto ER
EO:
	It = -35
	goto EP
EM:
	Iv = -7
	goto EN
EK:
	ID = -19
	goto EL
EI:
	IG = -18
	goto EJ
EG:
	IJ = -21
	goto EH
EE:
	IM = -20
	goto EF
B6:
	Wk = 64
	goto B7
B8:
	q1 = Wj
	goto B9
d0:
	ig = 0
	goto d1
B1:
	IV = -64
	goto B2
BX:
	IW = -64
	goto BY
eh:
	m8 = IY | I9<<3
	switch k - 203 {
	case 0:
		goto E4
	case 1:
		goto E5
	case 2:
		goto E6
	default:
		goto a
	}
E7:
	I6 = n & 1
	if I6 != 0 {
		goto E8
	}
	I7 = 0
E9:
	if int32(uint32(p&4)>>2) != 0 {
		goto Fa
	}
	I8 = 0
Fb:
	cs = int32(uint32(g)>>3)&7 | I8
	I9 = I6 & p
	goto eh
lk:
	I2 = n & 1
	if I2 != 0 {
		goto Fc
	}
	I3 = 0
Fd:
	if int32(uint32(p&4)>>2) != 0 {
		goto Fe
	}
	I4 = 0
Ff:
	P = int32(uint32(g)>>3)&7 | I4
	I5 = I2 & p
	goto ll
cC:
	if IZ != 0 {
		goto a
	}
	if aZ&1 != 0 {
		goto a
	}
	if bM&1 != 0 {
		goto a
	}
	if uint32(g&255) < 192 {
		goto a
	}
	if l5&262144 == 0 {
		goto a
	}
	if L&1 == 0 {
		goto E7
	}
	I1 = 3
	cs = int32(uint32(g)>>(uint(I1)%32))&7 | A<<(uint(I1)%32)
	I9 = x & 1
	goto eh
Fc:
	I3 = 8
	goto Fd
Fe:
	I4 = I3
	goto Ff
lv:
	if l5&32 == 0 {
		goto a
	}
	Wv = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wv
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m7 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m7)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alJ = 57
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alJ)
	alK = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alK)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m7)
	alL = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alL)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wv
	alM = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alM)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+993)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+992)) = uint8(m7)
	goto b
lu:
	if l5&32 == 0 {
		goto a
	}
	Wu = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wu
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m6 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m6)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alF = 29
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alF)
	alG = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alG)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m6)
	alH = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alH)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wu
	alI = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alI)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+985)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+984)) = uint8(m6)
	goto b
lt:
	if l5&32 == 0 {
		goto a
	}
	Wt = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wt
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m5 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m5)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alB = 31
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alB)
	alC = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alC)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m5)
	alD = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alD)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wt
	alE = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alE)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+977)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+976)) = uint8(m5)
	goto b
ls:
	if l5&32 == 0 {
		goto a
	}
	Ws = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Ws
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m4 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m4)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alx = 25
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alx)
	aly = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(aly)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m4)
	alz = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alz)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Ws
	alA = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alA)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+969)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+968)) = uint8(m4)
	goto b
lr:
	if l5&32 == 0 {
		goto a
	}
	Wr = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wr
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m3 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m3)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alt = 28
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alt)
	alu = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alu)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m3)
	alv = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alv)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wr
	alw = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alw)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+961)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+960)) = uint8(m3)
	goto b
lq:
	if l5&32 == 0 {
		goto a
	}
	Wq = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wq
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m2 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m2)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alp = 30
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alp)
	alq = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alq)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m2)
	alr = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alr)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wq
	als = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(als)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+953)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+952)) = uint8(m2)
	goto b
lp:
	if l5&32 == 0 {
		goto a
	}
	Wp = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wp
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m1)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	all = 24
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(all)
	alm = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alm)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m1)
	aln = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(aln)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wp
	alo = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alo)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+945)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+944)) = uint8(m1)
	goto b
lo:
	if l5&64 == 0 {
		goto a
	}
	Wo = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wo
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m0 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m0)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alh = 21
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alh)
	ali = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ali)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m0)
	alj = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alj)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wo
	alk = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alk)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+937)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+936)) = uint8(m0)
	goto b
ln:
	if l5&32 == 0 {
		goto a
	}
	Wn = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wn
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mZ = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mZ)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ald = 17
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ald)
	ale = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ale)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mZ)
	alf = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alf)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wn
	alg = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alg)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+929)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+928)) = uint8(mZ)
	goto b
lm:
	if l5&4 == 0 {
		goto a
	}
	Wm = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wm
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	mY = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(mY)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	ak9 = 33
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(ak9)
	ala = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(ala)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(mY)
	alb = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alb)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wm
	alc = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alc)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+921)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+920)) = uint8(mY)
	goto b
E8:
	I7 = 8
	goto E9
Fa:
	I8 = I7
	goto Fb
E6:
	Wy = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wy
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	nb = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nb)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alV = 56
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alV)
	alW = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alW)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(nb)
	alX = cs & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alX)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wy
	alY = cs<<4 | m8
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alY)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1057)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1056)) = uint8(nb)
	goto b
E5:
	Wx = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wx
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	na = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(na)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alR = 55
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alR)
	alS = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alS)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(na)
	alT = cs & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alT)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wx
	alU = cs<<4 | m8
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alU)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1049)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1048)) = uint8(na)
	goto b
E4:
	Ww = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Ww
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	m9 = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(m9)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alN = 54
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alN)
	alO = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(alO)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(m9)
	alP = cs & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(alP)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Ww
	alQ = cs<<4 | m8
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(alQ)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1041)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1040)) = uint8(m9)
	goto b
lA:
	if l5&512 == 0 {
		goto a
	}
	WD = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WD
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	ng = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ng)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	amf = 52
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(amf)
	amg = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(amg)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ng)
	amh = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(amh)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WD
	ami = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ami)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1033)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1032)) = uint8(ng)
	goto b
lz:
	if l5&512 == 0 {
		goto a
	}
	WC = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WC
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	nf = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nf)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	amb = 51
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(amb)
	amc = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(amc)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(nf)
	amd = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(amd)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WC
	ame = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ame)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1025)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1024)) = uint8(nf)
	goto b
ly:
	if l5&512 == 0 {
		goto a
	}
	WB = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WB
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	ne = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(ne)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	al7 = 50
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(al7)
	al8 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(al8)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(ne)
	al9 = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(al9)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WB
	ama = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ama)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1017)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1016)) = uint8(ne)
	goto b
lx:
	if l5&512 == 0 {
		goto a
	}
	WA = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WA
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	nd = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nd)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	al3 = 49
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(al3)
	al4 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(al4)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(nd)
	al5 = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(al5)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WA
	al6 = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(al6)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1009)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1008)) = uint8(nd)
	goto b
lw:
	if l5&512 == 0 {
		goto a
	}
	Wz = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = Wz
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	nc = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nc)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	alZ = 53
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(alZ)
	al0 = 27
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(al0)
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(nc)
	al1 = P & 15
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(al1)
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = Wz
	al2 = P<<4 | aG
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(al2)
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1001)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1000)) = uint8(nc)
	goto b
k9:
	WE = 16384
	goto la
lb:
	nh = 3
	goto lc
ld:
	bx = b + 1936
	ni = 0
	amo = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if amo&1 == ni {
		goto bL
	}
	Jd = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	nj = int32(uint32(Jd) >> 6)
	if nj == 3 {
		goto bL
	}
	Je = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if Je == 16 {
		goto bL
	}
	amp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if amp&1 == 0 {
		goto Fg
	}
bL:
	q2 = 0
	if !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bx))) = q2
	if !guarded && uint64(b+1952)|(m.MemSize.Load()-uint64(b+1952+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1952))) = q2
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = q2
ei:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1953)) >= 1<<48 {
		panic(oob{})
	}
	amv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1952)))
	if amv == 0 {
		goto a
	}
	np = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(np)
	amw = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1944)))
	amx = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1945)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(np)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(amx)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(amw)
	amy = 73
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(amy)
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = cy | base.I64_extend_i32_u(nh)<<32
	if n&1 != 0 {
		goto Fh
	}
	Jz = np
Fi:
	if int32(uint32(p&4)>>2) != 0 {
		goto Fj
	}
	JA = 0
Fk:
	amz = int32(uint32(g)>>3)&7 | JA
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(amz)
	goto b
Fg:
	Jf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	Jg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Jh = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	nk = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Ji = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	ih = *(*int64)(unsafe.Add(a, uint64(l1)))
	amq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if amq&1 == 0 {
		goto Fl
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Jh&1 != 0 {
		goto Fm
	}
	if int32(uint32(nk&2)>>1) != 0 {
		goto Fn
	}
	Jk = 0
Fo:
	Jl = Ji & 1
	if Jl != 0 {
		goto Fp
	}
	Jm = 0
Fq:
	Jp = int32(uint32(gO)>>3)&7 | Jm
	Jq = Jl & nk
Fr:
	Jr = 3
	Js = gO & 7
	Jt = Jq<<(uint(Jr)%32) | Js
	if nj&Jr != 0 {
		goto Fs
	}
	Ju = 16
Ft:
	if Js == 5 {
		goto Fu
	}
	Jv = Jt
Fv:
	gP = Jv
	nl = int32(uint32(gO)>>1) & 96
	q3 = ih
	nm = Jp & 15
ej:
	nn = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch nn {
	case 0:
		dK = nn
		goto al
	default:
	case 5:
		goto Fw
	case 6:
		goto Fx
	}
	no = 0
	if Jf&1 == no {
		dK = no
		goto al
	}
	Jw = 4
	if gP&30 == Jw {
		goto Fy
	}
	Jx = Jw
Fz:
	if nn == Jx {
		dK = no
		goto al
	}
	q4 = 0
	if !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bx))) = q4
	if !guarded && uint64(b+1952)|(m.MemSize.Load()-uint64(b+1952+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1952))) = q4
	*(*int64)(unsafe.Add(a, uint64(b+1944))) = q4
	goto ei
Fm:
	Jo = 3
	amr = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Jp = int32(uint32(gO)>>(uint(Jo)%32))&7 | amr<<(uint(Jo)%32)
	Jq = Jg & 1
	goto Fr
ek:
	if Jh&1 != 0 {
		goto FA
	}
	Jn = nk & Ji & 1
FB:
	gP = Jn<<3 | Jj
	nl = ni
	q3 = ih
	nm = 4
	goto ej
Fl:
	Jj = Jd & 7
	if nj != 0 {
		goto ek
	}
	if Jj != 5 {
		goto ek
	}
	if Jf&1 != 0 {
		goto FC
	}
	WF = z + ih
FD:
	gP = 17
	nl = ni
	q3 = WF
	nm = 4
	goto ej
FC:
	WF = ih & 4294967295
	goto FD
Fn:
	Jk = 8
	goto Fo
Fp:
	Jm = Jk
	goto Fq
FA:
	Jn = Jg & 1
	goto FB
Fs:
	Ju = Jt
	goto Ft
Fu:
	Jv = Ju
	goto Fv
al:
	ams = 1
	if !guarded && uint64(bx)|(m.MemSize.Load()-uint64(bx+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bx)+16)) = uint8(ams)
	*(*int64)(unsafe.Add(a, uint64(bx))) = q3
	amt = dK | nm
	*(*uint8)(unsafe.Add(a, uint64(bx)+9)) = uint8(amt)
	if Je == 32 {
		goto FE
	}
	Jy = 0
FF:
	amu = Jy | nl | gP
	*(*uint8)(unsafe.Add(a, uint64(bx)+8)) = uint8(amu)
	goto ei
Fx:
	dK = 16
	goto al
Fw:
	dK = 32
	goto al
Fy:
	Jx = 3
	goto Fz
FE:
	Jy = -128
	goto FF
Fh:
	Jz = 8
	goto Fi
Fj:
	JA = Jz
	goto Fk
le:
	JE = 8
	goto lf
lg:
	JF = JE
	goto lh
el:
	amN = 0
	*(*uint8)(unsafe.Add(a, uint64(az)+24)) = uint8(amN)
	*(*int64)(unsafe.Add(a, uint64(az)+8)) = axb
	*(*uint16)(unsafe.Add(a, uint64(az)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(az)+5)) = uint8(amL)
	*(*uint8)(unsafe.Add(a, uint64(az)+4)) = uint8(amH)
	*(*uint8)(unsafe.Add(a, uint64(az)+2)) = uint8(amM)
	*(*int64)(unsafe.Add(a, uint64(az)+16)) = 0
	amO = gQ | JK
	*(*uint8)(unsafe.Add(a, uint64(az)+3)) = uint8(amO)
	JL = 3
	amP = int32(uint32(amE)>>(uint(JL)%32))&7 | JJ<<(uint(JL)%32)
	*(*uint8)(unsafe.Add(a, uint64(az)+1)) = uint8(amP)
	goto k6
FG:
	JJ = amJ & int32(uint32(amI&4)>>2)
	JK = 0
	goto el
k5:
	JH = 1
	if !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(az)+32)) = uint8(JH)
	if base.B2i32(aq == 1)&JH != 0 {
		goto FH
	}
	JI = 25
FI:
	*(*uint8)(unsafe.Add(a, uint64(az))) = uint8(JI)
	amL = int32(*(*uint8)(unsafe.Add(a, uint64(bZ)+17)))
	amM = int32(*(*uint8)(unsafe.Add(a, uint64(bZ)+16)))
	axb = *(*int64)(unsafe.Add(a, uint64(bZ)+8))
	if amG&1 == 0 {
		goto FG
	}
	JJ = amF & 1
	JK = 128
	goto el
FH:
	JI = 26
	goto FI
k1:
	JO = 8
	goto k2
k3:
	JP = JO
	goto k4
cy:
	ii = 0
	goto cz
kV:
	JT = 8
	goto kW
kX:
	JU = JT
	goto kY
kZ:
	JX = 7
	goto k0
kS:
	q5 = WJ & 4294967295
	goto kT
kM:
	by = b + 664
	nt = 0
	am1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if am1&1 == nt {
		goto bM
	}
	J4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	nu = int32(uint32(J4) >> 6)
	if nu == 3 {
		goto bM
	}
	J5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if J5 == 16 {
		goto bM
	}
	am2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if am2&1 == 0 {
		goto FJ
	}
bM:
	q6 = 0
	if !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(by))) = q6
	if !guarded && uint64(b+680)|(m.MemSize.Load()-uint64(b+680+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+680))) = q6
	*(*int64)(unsafe.Add(a, uint64(b+672))) = q6
em:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+681)) >= 1<<48 {
		panic(oob{})
	}
	am8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+680)))
	if am8 == 0 {
		goto a
	}
	Kq = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(Kq)
	axg = *(*int64)(unsafe.Add(a, uint64(b)+664))
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = axg
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	am9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+673)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(am9)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(r)
	ana = int32(*(*uint8)(unsafe.Add(a, uint64(b)+672)))
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(ana)
	anb = 50
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(anb)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = 0
	if n&1 != 0 {
		goto FK
	}
	Kr = Kq
FL:
	if int32(uint32(p&4)>>2) != 0 {
		goto FM
	}
	Ks = 0
FN:
	anc = int32(uint32(g)>>3)&7 | Ks | k<<4
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(anc)
	goto b
FJ:
	J6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	J7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	J8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	nv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	J9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	ij = *(*int64)(unsafe.Add(a, uint64(l1)))
	am3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if am3&1 == 0 {
		goto FO
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if J8&1 != 0 {
		goto FP
	}
	if int32(uint32(nv&2)>>1) != 0 {
		goto FQ
	}
	Kb = 0
FR:
	Kc = J9 & 1
	if Kc != 0 {
		goto FS
	}
	Kd = 0
FT:
	Kg = int32(uint32(gS)>>3)&7 | Kd
	Kh = Kc & nv
FU:
	Ki = 3
	Kj = gS & 7
	Kk = Kh<<(uint(Ki)%32) | Kj
	if nu&Ki != 0 {
		goto FV
	}
	Kl = 16
FW:
	if Kj == 5 {
		goto FX
	}
	Km = Kk
FY:
	gT = Km
	nw = int32(uint32(gS)>>1) & 96
	q7 = ij
	nx = Kg & 15
en:
	ny = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch ny {
	case 0:
		dL = ny
		goto am
	default:
	case 5:
		goto FZ
	case 6:
		goto F0
	}
	nz = 0
	if J6&1 == nz {
		dL = nz
		goto am
	}
	Kn = 4
	if gT&30 == Kn {
		goto F1
	}
	Ko = Kn
F2:
	if ny == Ko {
		dL = nz
		goto am
	}
	q8 = 0
	if !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(by))) = q8
	if !guarded && uint64(b+680)|(m.MemSize.Load()-uint64(b+680+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+680))) = q8
	*(*int64)(unsafe.Add(a, uint64(b+672))) = q8
	goto em
FP:
	Kf = 3
	am4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Kg = int32(uint32(gS)>>(uint(Kf)%32))&7 | am4<<(uint(Kf)%32)
	Kh = J7 & 1
	goto FU
eo:
	if J8&1 != 0 {
		goto F3
	}
	Ke = nv & J9 & 1
F4:
	gT = Ke<<3 | Ka
	nw = nt
	q7 = ij
	nx = 4
	goto en
FO:
	Ka = J4 & 7
	if nu != 0 {
		goto eo
	}
	if Ka != 5 {
		goto eo
	}
	if J6&1 != 0 {
		goto F5
	}
	WK = z + ij
F6:
	gT = 17
	nw = nt
	q7 = WK
	nx = 4
	goto en
F5:
	WK = ij & 4294967295
	goto F6
FQ:
	Kb = 8
	goto FR
FS:
	Kd = Kb
	goto FT
F3:
	Ke = J7 & 1
	goto F4
FV:
	Kl = Kk
	goto FW
FX:
	Km = Kl
	goto FY
am:
	am5 = 1
	if !guarded && uint64(by)|(m.MemSize.Load()-uint64(by+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(by)+16)) = uint8(am5)
	*(*int64)(unsafe.Add(a, uint64(by))) = q7
	am6 = dL | nx
	*(*uint8)(unsafe.Add(a, uint64(by)+9)) = uint8(am6)
	if J5 == 32 {
		goto F7
	}
	Kp = 0
F8:
	am7 = Kp | nw | gT
	*(*uint8)(unsafe.Add(a, uint64(by)+8)) = uint8(am7)
	goto em
F0:
	dL = 16
	goto am
FZ:
	dL = 32
	goto am
F1:
	Ko = 3
	goto F2
F7:
	Kp = -128
	goto F8
FK:
	Kr = 8
	goto FL
FM:
	Ks = Kr
	goto FN
kN:
	Kw = 8
	goto kO
kP:
	Kx = Kw
	goto kQ
F9:
	if guarded && uint64(base.I64_extend_i32_u(dM)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dM)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dM)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	ang = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dM)&15)+uint64(_consts[13]))))
	gU = ang
	goto aL
kK:
	dM = gk ^ 8
	if uint32(dM&15) < 12 {
		goto F9
	}
	gU = gk&15 + 12
	goto aL
kG:
	dN = nC ^ 8
	if !(uint32(dN) < 12) {
		nD = nC + 12
		goto kH
	}
	if guarded && uint64(base.I64_extend_i32_u(dN)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dN))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dN)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	KE = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dN))+uint64(_consts[13]))))
	if ge != 0 {
		nE = KE
		goto bg
	}
	nF = KE
	goto bf
kA:
	ann = cG & 15
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ann)
	gW = gV
	goto be
kB:
	ano = cG & 15
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(ano)
	gW = gV
	goto be
kC:
	KI = cG&15 + 12
	goto kD
kE:
	gW = gV + 12
	goto be
Ga:
	if guarded && uint64(base.I64_extend_i32_u(dQ)&15) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dQ)&15)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dQ)&15+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	ans = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dQ)&15)+uint64(_consts[13]))))
	gX = ans
	goto aK
kz:
	dQ = gd ^ 8
	if uint32(dQ&15) < 12 {
		goto Ga
	}
	gX = gd&15 + 12
	goto aK
kv:
	WP = base.I64_extend32_s(B)
	goto kw
ki:
	nK = KL&1 + 3
	goto kn
kj:
	KM = 2
	goto kk
kl:
	KN = 1
	goto km
ko:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(nK)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(cE)
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(dR)
	anv = 10
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(anv)
	WQ = 0
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WQ
	KP = 0
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(KP)
	if !guarded && uint64(l0+16)|(m.MemSize.Load()-uint64(l0+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = WQ
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0+24))) = uint8(KP)
	goto b
ep:
	KZ = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+24)) = uint8(KZ)
	WR = 0
	*(*int64)(unsafe.Add(a, uint64(l0)+8)) = WR
	*(*uint8)(unsafe.Add(a, uint64(l0)+5)) = uint8(KZ)
	*(*int64)(unsafe.Add(a, uint64(l0)+16)) = WR
	goto b
eq:
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	anA = 32
	*(*uint8)(unsafe.Add(a, uint64(l0)+3)) = uint8(anA)
	anB = KY<<3 | KX
	*(*uint8)(unsafe.Add(a, uint64(l0)+2)) = uint8(anB)
	goto ep
Gb:
	KW = g & 7
	anz = (KW | j8<<3) & 15
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(anz)
	KX = KW
	KY = j8 & 1
	goto eq
Gc:
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(l0)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(l0)+4)) = uint8(j)
	*(*int32)(unsafe.Add(a, uint64(l0))) = 0
	goto ep
kp:
	KQ = 63
	goto kq
kr:
	KR = 1
	goto ks
kt:
	if cE != 32 {
		goto Gc
	}
	KT = 1
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0))) = uint8(KT)
	if L&KT == 0 {
		goto Gb
	}
	KU = g & 7
	anw = (KU | x<<3) & 15
	if !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l0)+1)) = uint8(anw)
	KX = KU
	KY = x & 1
	goto eq
kf:
	WS = base.I64_extend32_s(B)
	goto kg
j9:
	K2 = 8
	goto ka
kb:
	K3 = K2
	goto kc
j5:
	Lb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	Lc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Ld = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	nQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Le = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	ik = *(*int64)(unsafe.Add(a, uint64(l1)))
	anH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if anH&1 == 0 {
		goto Gd
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Ld&1 != 0 {
		goto Ge
	}
	if int32(uint32(nQ&2)>>1) != 0 {
		goto Gf
	}
	Lg = 0
Gg:
	Lh = Le & 1
	if Lh != 0 {
		goto Gh
	}
	Li = 0
Gi:
	Ll = int32(uint32(g2)>>3)&7 | Li
	Lm = Lh & nQ
Gj:
	Ln = 3
	Lo = g2 & 7
	Lp = Lm<<(uint(Ln)%32) | Lo
	if nP&Ln != 0 {
		goto Gk
	}
	Lq = 16
Gl:
	if Lo == 5 {
		goto Gm
	}
	Lr = Lp
Gn:
	g3 = Lr
	nR = int32(uint32(g2)>>1) & 96
	ra = ik
	nS = Ll & 15
er:
	nT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch nT {
	case 0:
		dU = nT
		goto an
	default:
	case 5:
		goto Go
	case 6:
		goto Gp
	}
	nU = 0
	if Lb&1 == nU {
		dU = nU
		goto an
	}
	Ls = 4
	if g3&30 == Ls {
		goto Gq
	}
	Lt = Ls
Gr:
	if nT == Lt {
		dU = nU
		goto an
	}
	rb = 0
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bz))) = rb
	if !guarded && uint64(b+280)|(m.MemSize.Load()-uint64(b+280+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+280))) = rb
	*(*int64)(unsafe.Add(a, uint64(b+272))) = rb
	goto cp
Ge:
	Lk = 3
	anI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Ll = int32(uint32(g2)>>(uint(Lk)%32))&7 | anI<<(uint(Lk)%32)
	Lm = Lc & 1
	goto Gj
es:
	if Ld&1 != 0 {
		goto Gs
	}
	Lj = nQ & Le & 1
Gt:
	g3 = Lj<<3 | Lf
	nR = g1
	ra = ik
	nS = 4
	goto er
Gd:
	Lf = K9 & 7
	if nP != 0 {
		goto es
	}
	if Lf != 5 {
		goto es
	}
	if Lb&1 != 0 {
		goto Gu
	}
	WT = z + ik
Gv:
	g3 = 17
	nR = g1
	ra = WT
	nS = 4
	goto er
Gu:
	WT = ik & 4294967295
	goto Gv
Gf:
	Lg = 8
	goto Gg
Gh:
	Li = Lg
	goto Gi
Gs:
	Lj = Lc & 1
	goto Gt
Gk:
	Lq = Lp
	goto Gl
Gm:
	Lr = Lq
	goto Gn
an:
	anJ = 1
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bz)+16)) = uint8(anJ)
	*(*int64)(unsafe.Add(a, uint64(bz))) = ra
	anK = dU | nS
	*(*uint8)(unsafe.Add(a, uint64(bz)+9)) = uint8(anK)
	if La == 32 {
		goto Gw
	}
	Lu = 0
Gx:
	anL = Lu | nR | g3
	*(*uint8)(unsafe.Add(a, uint64(bz)+8)) = uint8(anL)
	goto cp
Gp:
	dU = 16
	goto an
Go:
	dU = 32
	goto an
Gq:
	Lt = 3
	goto Gr
Gw:
	Lu = -128
	goto Gx
j3:
	Lv = x
	goto j4
co:
	g4 = dT
	g5 = Lw & 15
	goto a9
jY:
	Ly = g5
	goto jZ
j0:
	Lz = g4
	goto j1
jQ:
	LM = x
	goto jR
jJ:
	if uint32((iw-1)&255) < 3 {
		goto a
	}
	goto jK
jO:
	hJ = 128
	goto az
jN:
	hJ = 64
	goto az
jL:
	nX = r
	goto jM
Gy:
	T = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	dW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+45)))
	an = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	ev = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	bP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	axj = int64(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	switch base.I32_wrap_i64(axj&3) - 1 {
	case 0:
		goto Gz
	case 1:
		goto GA
	case 2:
		goto p
	default:
	}
	LO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+30)))
	switch T - 104 {
	case 0, 2:
		goto GB
	default:
	case 30, 31:
		goto GC
	case 40:
		goto GD
	case 48:
		goto GE
	case 49:
		goto GF
	case 54, 55:
		goto GG
	case 88, 89, 104, 105, 106, 107:
		goto GH
	case 97:
		goto GI
	case 141:
		d3 = LN
		goto ao
	case 142, 143:
		goto GJ
	case 144:
		goto GK
	case 145:
		goto GL
	case 148:
		goto GM
	case 149:
		goto GN
	}
	if 7 <= uint32((T+111)&255) {
		goto p
	}
	W1 = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = W1
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	n0 = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(n0)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(aU)
	aok = 70
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(aok)
	LV = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(LV)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(n0)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = W1
	if a4&LV != 0 {
		goto GO
	}
	LW = n0
GP:
	if bP&1 != 0 {
		goto GQ
	}
	LX = 0
GR:
	aol = (LX | T) & 15
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(aol)
	aom = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+137)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+136)) = uint8(aom)
	goto j
jp:
	an8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if an8&1 == 0 {
		goto Gy
	}
	goto jq
et:
	if uint32(ae&255) < 192 {
		goto GS
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(aU)
	apm = 65
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(apm)
	apn = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(apn)
	NF = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(NF)
	apo = base.B2i32(T != 186)
	if T != 186 {
		goto GT
	}
	NG = 4
GU:
	app = ou | NG
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(app)
	if a4&1 != 0 {
		goto GV
	}
	NH = 0
GW:
	NI = bP & 1
	if NI != 0 {
		goto GX
	}
	NJ = 0
GY:
	apq = ae&7 | NJ
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(apq)
	if T != 186 {
		goto GZ
	}
	Xe = base.I64_extend_i32_u(aU-1) & ev & 255
G0:
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = Xe
	if int32(uint32(a4&4)>>2) != 0 {
		goto G1
	}
	NK = 0
G2:
	if NI != 0 {
		goto G3
	}
	NL = 0
G4:
	apr = int32(uint32(ae)>>3)&7 | NL
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(apr)
	aps = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+161)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+160)) = uint8(aps)
	goto j
p:
	eC = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = eC
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = eC
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = eC
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = eC
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = eC
	goto j
aR:
	Xd = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = Xd
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	ot = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(ot)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(dX)
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(hm)
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(L0)
	apk = 60
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(apk)
	apl = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(apl)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(ot)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = Xd
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+41)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+40)) = uint8(ot)
	goto j
aS:
	Xb = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = Xb
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(hd)
	ND = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(ND)
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(hl)
	apf = 63
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(apf)
	apg = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(apg)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(ND)
	aph = base.B2i32(209 < uint32(T))
	if 209 < uint32(T) {
		goto G5
	}
	Xc = rf
G6:
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = Xc
	if 209 < uint32(T) {
		goto G7
	}
	NE = 0
G8:
	api = My&1 | NE
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(api)
	apj = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+81)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+80)) = uint8(apj)
	goto j
G9:
	if guarded && uint64(base.I64_extend_i32_u(d0)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(d0))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(d0)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	ape = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(d0))+uint64(_consts[13]))))
	hl = ape
	goto aS
Ha:
	aP = l + 208
	om = 0
	aoZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aoZ&1 == om {
		goto bN
	}
	Nd = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	on = int32(uint32(Nd) >> 6)
	if on == 3 {
		goto bN
	}
	Ne = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if Ne == 16 {
		goto bN
	}
	ao0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if ao0&1 == 0 {
		goto Hb
	}
bN:
	rj = 0
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP))) = rj
	if !guarded && uint64(l+224)|(m.MemSize.Load()-uint64(l+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+224))) = rj
	*(*int64)(unsafe.Add(a, uint64(l+216))) = rj
eu:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+225)) >= 1<<48 {
		panic(oob{})
	}
	ao6 = int32(*(*uint8)(unsafe.Add(a, uint64(l)+224)))
	if ao6 == 0 {
		goto Hc
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = 0
	axm = *(*int64)(unsafe.Add(a, uint64(l)+208))
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = axm
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(aU)
	ao7 = int32(*(*uint8)(unsafe.Add(a, uint64(l)+216)))
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(ao7)
	ao8 = 69
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(ao8)
	ao9 = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(ao9)
	Nz = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(Nz)
	apa = int32(*(*uint8)(unsafe.Add(a, uint64(l)+217)))
	if T == 241 {
		goto Hd
	}
	NA = Nz
He:
	apb = apa | NA
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(apb)
	if int32(uint32(a4&4)>>2) != 0 {
		goto Hf
	}
	NB = 0
Hg:
	if bP&1 != 0 {
		goto Hh
	}
	NC = 0
Hi:
	apc = int32(uint32(ae)>>3)&7 | NC
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(apc)
	apd = 0
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+233)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+232)) = uint8(apd)
	goto j
Hj:
	Nb = 3
	Nc = int32(uint32(ae)>>(uint(Nb)%32)) & 7
	if uint32(Nc) <= uint32(Nb) {
		goto Hk
	}
	ou = Nc - 4
	goto et
ao:
	W9 = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = W9
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(d3)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint64(e))) = 71
	aoY = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(aoY)
	Na = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(Na)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = W9
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+145)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+144)) = uint8(Na)
	goto j
GN:
	d3 = 4
	goto ao
GM:
	d3 = 3
	goto ao
GL:
	d3 = 2
	goto ao
GK:
	d3 = 1
	goto ao
GC:
	if uint32(ae&255) < 192 {
		goto p
	}
	if int32(uint32(a4&4)>>2) != 0 {
		goto Hl
	}
	M0 = 0
Hm:
	oi = bP & 1
	if oi != 0 {
		goto Hn
	}
	M1 = 0
Ho:
	cH = int32(uint32(ae)>>3)&7 | M1
	if T == 134 {
		goto Hp
	}
	oj = aU
Hq:
	if oj&255 == 8 {
		goto Hr
	}
	if a4&1 != 0 {
		goto Hs
	}
	M8 = 0
Ht:
	if oi != 0 {
		goto Hu
	}
	M9 = 0
Hv:
	hh = cH
	hi = ae&7 | M9
bO:
	W8 = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = W8
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	ol = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(ol)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(oj)
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(hi)
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(hh)
	aoW = 70
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(aoW)
	aoX = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(aoX)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(ol)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = W8
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+129)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+128)) = uint8(ol)
	goto j
GB:
	if LO&1 != 0 {
		goto Hw
	}
Hx:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	oh = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(oh)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(oh)
	aoT = 67
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(aoT)
	aoU = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(aoU)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(oh)
	if T == 106 {
		goto Hy
	}
	W7 = base.I64_extend32_s(ev)
Hz:
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = W7
	if dW&1 != 0 {
		goto HA
	}
	MZ = 64
HB:
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(MZ)
	aoV = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+121)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+120)) = uint8(aoV)
	goto j
GH:
	if 207 < uint32(T) {
		goto HC
	}
	rf = ev & 255
HD:
	if T&1 != 0 {
		goto HE
	}
	hd = 8
HF:
	Mx = ae & 255
	My = int32(uint32(Mx) >> 3)
	if 192 <= uint32(Mx) {
		goto HG
	}
	aO = l + 88
	oa = 0
	aoC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aoC&1 == oa {
		goto bP
	}
	MC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ob = int32(uint32(MC) >> 6)
	if ob == 3 {
		goto bP
	}
	MD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if MD == 16 {
		goto bP
	}
	aoD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aoD&1 == 0 {
		goto HH
	}
bP:
	rg = 0
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO))) = rg
	if !guarded && uint64(l+104)|(m.MemSize.Load()-uint64(l+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+104))) = rg
	*(*int64)(unsafe.Add(a, uint64(l+96))) = rg
ev:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+105)) >= 1<<48 {
		panic(oob{})
	}
	aoJ = int32(*(*uint8)(unsafe.Add(a, uint64(l)+104)))
	if aoJ != 0 {
		goto HI
	}
	ez = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = ez
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = ez
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = ez
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = ez
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = ez
	goto j
GJ:
	n2 = int32(uint32(ae)>>3) & 7
	if 4 <= uint32(n2) {
		goto HJ
	}
HK:
	ew = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = ew
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = ew
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = ew
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = ew
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = ew
	goto j
GI:
	if LO&1 != 0 {
		goto p
	}
	W2 = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = W2
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	n1 = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(n1)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(n1)
	aon = 68
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(aon)
	LY = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(LY)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(n1)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = W2
	if dW&LY != 0 {
		goto HL
	}
	LZ = 64
HM:
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(LZ)
	aoo = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+24)) = uint8(aoo)
	goto j
GG:
	if base.B2i32(dW&1 == 0)&base.B2i32(l5&1048576 == 0) != 0 {
		goto p
	}
	W0 = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = W0
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*int32)(unsafe.Add(a, uint64(e))) = 71
	aoh = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(aoh)
	aoi = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(aoi)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = W0
	if T == 159 {
		goto HN
	}
	LU = 6
HO:
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(LU)
	aoj = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+153)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+152)) = uint8(aoj)
	goto j
GD:
	if bP&1 == 0 {
		goto p
	}
	if a4&1 == 0 {
		goto p
	}
	WZ = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = WZ
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	nZ = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(nZ)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(aU)
	aoe = 8
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(aoe)
	aof = 70
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(aof)
	aog = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(aog)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(nZ)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = WZ
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+32)) = uint8(nZ)
	goto j
GE:
	WY = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = WY
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(aU)
	nY = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(nY)
	aoc = 4
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(aoc)
	LT = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(LT)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(nY)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = WY
	aod = int32(uint32(aU&254) >> (uint(LT) % 32))
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(aod)
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+16)) = uint8(nY)
	goto j
GF:
	WX = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = WX
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	g9 = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(g9)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(g9)
	aoa = 64
	*(*uint16)(unsafe.Add(a, uint64(e))) = uint16(aoa)
	aob = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(aob)
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(g9)
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = WX
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+8)) = uint8(g9)
	goto j
GA:
	if T&254 != 240 {
		goto p
	}
	an9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+32)))
	if an9&1 != 0 {
		goto p
	}
	if 191 < uint32(ae&255) {
		goto p
	}
	if l5&128 != 0 {
		goto Ha
	}
	goto p
Gz:
	LP = T - 163
	if 24 < uint32(LP) {
		goto p
	}
	if int32(1)<<(uint(LP)%32)&25231617 == 0 {
		goto p
	}
	LQ = T + 93
	LR = 3
	LS = LQ<<5 | int32(uint32(LQ&248)>>(uint(LR)%32))
	if uint32(LR) < uint32(LS&255) {
		goto Hj
	}
	ou = LS
	goto et
HN:
	LU = 5
	goto HO
GO:
	LW = 8
	goto GP
GQ:
	LX = LW
	goto GR
HL:
	LZ = 32
	goto HM
ew:
	L0 = n2 - 4
	if 192 <= uint32(ae&255) {
		goto HP
	}
	aN = l + 48
	n3 = 0
	aoq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if aoq&1 == n3 {
		goto bQ
	}
	Ma = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	n4 = int32(uint32(Ma) >> 6)
	if n4 == 3 {
		goto bQ
	}
	Mb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if Mb == 16 {
		goto bQ
	}
	aor = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if aor&1 == 0 {
		goto HQ
	}
bQ:
	rc = 0
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = rc
	if !guarded && uint64(l+64)|(m.MemSize.Load()-uint64(l+64+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+64))) = rc
	*(*int64)(unsafe.Add(a, uint64(l+56))) = rc
ex:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+65)) >= 1<<48 {
		panic(oob{})
	}
	aox = int32(*(*uint8)(unsafe.Add(a, uint64(l)+64)))
	if aox != 0 {
		goto HR
	}
	ex = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = ex
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = ex
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = ex
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = ex
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = ex
	goto j
HJ:
	if T == 246 {
		goto HS
	}
	dX = aU
HT:
	if 5 < uint32(n2) {
		goto ew
	}
	if uint32(dX&255) < 32 {
		goto ew
	}
	goto HK
HS:
	dX = 8
	goto HT
HP:
	if a4&1 != 0 {
		goto HU
	}
	L7 = 0
HV:
	L8 = bP & 1
	if L8 != 0 {
		goto HW
	}
	L9 = 0
HX:
	ha = ae&7 | L9
	if dX&255 != 8 {
		hm = ha
		goto aR
	}
	if L8 != 0 {
		hm = ha
		goto aR
	}
	dY = ha ^ 8
	if uint32(dY) < 12 {
		goto HY
	}
	hm = ha + 12
	goto aR
HU:
	L7 = 8
	goto HV
HW:
	L9 = L7
	goto HX
HY:
	if guarded && uint64(base.I64_extend_i32_u(dY)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dY))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dY)+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	aop = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dY))+uint64(_consts[13]))))
	hm = aop
	goto aR
HQ:
	Mc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	Md = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Me = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	n5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Mf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	il = *(*int64)(unsafe.Add(a, uint64(l1)))
	aos = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aos&1 == 0 {
		goto HZ
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Me&1 != 0 {
		goto H0
	}
	if int32(uint32(n5&2)>>1) != 0 {
		goto H1
	}
	Mh = 0
H2:
	Mi = Mf & 1
	if Mi != 0 {
		goto H3
	}
	Mj = 0
H4:
	Mm = int32(uint32(hb)>>3)&7 | Mj
	Mn = Mi & n5
H5:
	Mo = 3
	Mp = hb & 7
	Mq = Mn<<(uint(Mo)%32) | Mp
	if n4&Mo != 0 {
		goto H6
	}
	Mr = 16
H7:
	if Mp == 5 {
		goto H8
	}
	Ms = Mq
H9:
	hc = Ms
	n6 = int32(uint32(hb)>>1) & 96
	rd = il
	n7 = Mm & 15
ey:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch n8 {
	case 0:
		dZ = n8
		goto ap
	default:
	case 5:
		goto Ia
	case 6:
		goto Ib
	}
	n9 = 0
	if Mc&1 == n9 {
		dZ = n9
		goto ap
	}
	Mt = 4
	if hc&30 == Mt {
		goto Ic
	}
	Mu = Mt
Id:
	if n8 == Mu {
		dZ = n9
		goto ap
	}
	re = 0
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = re
	if !guarded && uint64(l+64)|(m.MemSize.Load()-uint64(l+64+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+64))) = re
	*(*int64)(unsafe.Add(a, uint64(l+56))) = re
	goto ex
H0:
	Ml = 3
	aot = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Mm = int32(uint32(hb)>>(uint(Ml)%32))&7 | aot<<(uint(Ml)%32)
	Mn = Md & 1
	goto H5
ez:
	if Me&1 != 0 {
		goto Ie
	}
	Mk = n5 & Mf & 1
If:
	hc = Mk<<3 | Mg
	n6 = n3
	rd = il
	n7 = 4
	goto ey
HZ:
	Mg = Ma & 7
	if n4 != 0 {
		goto ez
	}
	if Mg != 5 {
		goto ez
	}
	if Mc&1 != 0 {
		goto Ig
	}
	W3 = z + il
Ih:
	hc = 17
	n6 = n3
	rd = W3
	n7 = 4
	goto ey
Ig:
	W3 = il & 4294967295
	goto Ih
H1:
	Mh = 8
	goto H2
H3:
	Mj = Mh
	goto H4
Ie:
	Mk = Md & 1
	goto If
H6:
	Mr = Mq
	goto H7
H8:
	Ms = Mr
	goto H9
ap:
	aou = 1
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aN)+16)) = uint8(aou)
	*(*int64)(unsafe.Add(a, uint64(aN))) = rd
	aov = dZ | n7
	*(*uint8)(unsafe.Add(a, uint64(aN)+9)) = uint8(aov)
	if Mb == 32 {
		goto Ii
	}
	Mv = 0
Ij:
	aow = Mv | n6 | hc
	*(*uint8)(unsafe.Add(a, uint64(aN)+8)) = uint8(aow)
	goto ex
Ib:
	dZ = 16
	goto ap
Ia:
	dZ = 32
	goto ap
Ic:
	Mu = 3
	goto Id
Ii:
	Mv = -128
	goto Ij
HR:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = 0
	axk = *(*int64)(unsafe.Add(a, uint64(l)+48))
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = axk
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	aoy = int32(*(*uint8)(unsafe.Add(a, uint64(l)+57)))
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(aoy)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(dX)
	aoz = int32(*(*uint8)(unsafe.Add(a, uint64(l)+56)))
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(aoz)
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(L0)
	aoA = 61
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(aoA)
	aoB = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(aoB)
	Mw = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(Mw)
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+72)) = uint8(Mw)
	goto j
HC:
	rf = 1
	goto HD
HE:
	hd = aU
	goto HF
HG:
	if ae&48 != 16 {
		goto Ik
	}
	if a4&1 != 0 {
		goto Il
	}
	Mz = 0
Im:
	MA = bP & 1
	if MA != 0 {
		goto In
	}
	MB = 0
Io:
	he = ae&7 | MB
	if hd&255 != 8 {
		hl = he
		goto aS
	}
	if MA != 0 {
		hl = he
		goto aS
	}
	d0 = he ^ 8
	if uint32(d0) < 12 {
		goto G9
	}
	hl = he + 12
	goto aS
Ik:
	ey = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = ey
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = ey
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = ey
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = ey
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = ey
	goto j
Il:
	Mz = 8
	goto Im
In:
	MB = Mz
	goto Io
HH:
	ME = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	MF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	MG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	oc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	MH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	im = *(*int64)(unsafe.Add(a, uint64(l1)))
	aoE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if aoE&1 == 0 {
		goto Ip
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if MG&1 != 0 {
		goto Iq
	}
	if int32(uint32(oc&2)>>1) != 0 {
		goto Ir
	}
	MJ = 0
Is:
	MK = MH & 1
	if MK != 0 {
		goto It
	}
	ML = 0
Iu:
	MO = int32(uint32(hf)>>3)&7 | ML
	MP = MK & oc
Iv:
	MQ = 3
	MR = hf & 7
	MS = MP<<(uint(MQ)%32) | MR
	if ob&MQ != 0 {
		goto Iw
	}
	MT = 16
Ix:
	if MR == 5 {
		goto Iy
	}
	MU = MS
Iz:
	hg = MU
	od = int32(uint32(hf)>>1) & 96
	rh = im
	oe = MO & 15
eA:
	of = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch of {
	case 0:
		d1 = of
		goto aq
	default:
	case 5:
		goto IA
	case 6:
		goto IB
	}
	og = 0
	if ME&1 == og {
		d1 = og
		goto aq
	}
	MV = 4
	if hg&30 == MV {
		goto IC
	}
	MW = MV
ID:
	if of == MW {
		d1 = og
		goto aq
	}
	ri = 0
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO))) = ri
	if !guarded && uint64(l+104)|(m.MemSize.Load()-uint64(l+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+104))) = ri
	*(*int64)(unsafe.Add(a, uint64(l+96))) = ri
	goto ev
Iq:
	MN = 3
	aoF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	MO = int32(uint32(hf)>>(uint(MN)%32))&7 | aoF<<(uint(MN)%32)
	MP = MF & 1
	goto Iv
eB:
	if MG&1 != 0 {
		goto IE
	}
	MM = oc & MH & 1
IF:
	hg = MM<<3 | MI
	od = oa
	rh = im
	oe = 4
	goto eA
Ip:
	MI = MC & 7
	if ob != 0 {
		goto eB
	}
	if MI != 5 {
		goto eB
	}
	if ME&1 != 0 {
		goto IG
	}
	W4 = z + im
IH:
	hg = 17
	od = oa
	rh = W4
	oe = 4
	goto eA
IG:
	W4 = im & 4294967295
	goto IH
Ir:
	MJ = 8
	goto Is
It:
	ML = MJ
	goto Iu
IE:
	MM = MF & 1
	goto IF
Iw:
	MT = MS
	goto Ix
Iy:
	MU = MT
	goto Iz
aq:
	aoG = 1
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aO)+16)) = uint8(aoG)
	*(*int64)(unsafe.Add(a, uint64(aO))) = rh
	aoH = d1 | oe
	*(*uint8)(unsafe.Add(a, uint64(aO)+9)) = uint8(aoH)
	if MD == 32 {
		goto II
	}
	MX = 0
IJ:
	aoI = MX | od | hg
	*(*uint8)(unsafe.Add(a, uint64(aO)+8)) = uint8(aoI)
	goto ev
IB:
	d1 = 16
	goto aq
IA:
	d1 = 32
	goto aq
IC:
	MW = 3
	goto ID
II:
	MX = -128
	goto IJ
HI:
	W5 = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = W5
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(hd)
	aoK = int32(*(*uint8)(unsafe.Add(a, uint64(l)+96)))
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(aoK)
	aoL = My & 7
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(aoL)
	aoM = 62
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(aoM)
	aoN = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(aoN)
	aoO = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(aoO)
	axl = int64(*(*uint32)(unsafe.Add(a, uint64(l1))))
	aoP = base.B2i32(209 < uint32(T))
	if 209 < uint32(T) {
		goto IK
	}
	W6 = rf << 32
IL:
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = axl | W6
	aoQ = int32(*(*uint8)(unsafe.Add(a, uint64(l)+97)))
	if 209 < uint32(T) {
		goto IM
	}
	MY = 0
IN:
	aoR = aoQ | MY
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(aoR)
	aoS = 0
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+113)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+112)) = uint8(aoS)
	goto j
IK:
	W6 = W5
	goto IL
IM:
	MY = 64
	goto IN
Hw:
	if dW&1 != 0 {
		goto p
	}
	if bP&1 == 0 {
		goto p
	}
	if a4&8 == 0 {
		goto p
	}
	goto Hx
Hy:
	W7 = base.I64_extend8_s(ev)
	goto Hz
HA:
	MZ = 32
	goto HB
Hl:
	M0 = 8
	goto Hm
Hn:
	M1 = M0
	goto Ho
Hp:
	oj = 8
	goto Hq
Hr:
	if oi != 0 {
		goto eC
	}
	if int32(1)<<(uint(cH)%32)&65295 != 0 {
		goto IO
	}
	M2 = 0
IP:
	if M2 != 0 {
		goto eC
	}
	ok = cH + 12
	d2 = ae & 7
IQ:
	if int32(1)<<(uint(d2)%32)&65295 != 0 {
		goto IR
	}
	M7 = 0
IS:
	if M7 != 0 {
		hh = ok
		hi = d2
		goto bO
	}
	hh = ok
	hi = d2 + 12
	goto bO
eC:
	if a4&1 != 0 {
		goto IT
	}
	M3 = 0
IU:
	M4 = bP & 1
	if M4 != 0 {
		goto IV
	}
	M5 = 0
IW:
	M6 = ae&7 | M5
	if M4 != 0 {
		hh = cH
		hi = M6
		goto bO
	}
	ok = cH
	d2 = M6
	goto IQ
IO:
	M2 = base.B2i32(uint32(cH) <= 15)
	goto IP
IT:
	M3 = 8
	goto IU
IV:
	M5 = M3
	goto IW
IR:
	M7 = base.B2i32(uint32(d2) <= 15)
	goto IS
Hs:
	M8 = 8
	goto Ht
Hu:
	M9 = M8
	goto Hv
Hk:
	eA = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = eA
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = eA
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = eA
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = eA
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = eA
	goto j
Hb:
	Nf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	Ng = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Nh = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	oo = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Ni = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	in = *(*int64)(unsafe.Add(a, uint64(l1)))
	ao1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if ao1&1 == 0 {
		goto IX
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Nh&1 != 0 {
		goto IY
	}
	if int32(uint32(oo&2)>>1) != 0 {
		goto IZ
	}
	Nk = 0
I0:
	Nl = Ni & 1
	if Nl != 0 {
		goto I1
	}
	Nm = 0
I2:
	Np = int32(uint32(hj)>>3)&7 | Nm
	Nq = Nl & oo
I3:
	Nr = 3
	Ns = hj & 7
	Nt = Nq<<(uint(Nr)%32) | Ns
	if on&Nr != 0 {
		goto I4
	}
	Nu = 16
I5:
	if Ns == 5 {
		goto I6
	}
	Nv = Nt
I7:
	hk = Nv
	op = int32(uint32(hj)>>1) & 96
	rk = in
	oq = Np & 15
eD:
	or = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch or {
	case 0:
		d4 = or
		goto ar
	default:
	case 5:
		goto I8
	case 6:
		goto I9
	}
	os = 0
	if Nf&1 == os {
		d4 = os
		goto ar
	}
	Nw = 4
	if hk&30 == Nw {
		goto Ja
	}
	Nx = Nw
Jb:
	if or == Nx {
		d4 = os
		goto ar
	}
	rl = 0
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP))) = rl
	if !guarded && uint64(l+224)|(m.MemSize.Load()-uint64(l+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+224))) = rl
	*(*int64)(unsafe.Add(a, uint64(l+216))) = rl
	goto eu
IY:
	No = 3
	ao2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Np = int32(uint32(hj)>>(uint(No)%32))&7 | ao2<<(uint(No)%32)
	Nq = Ng & 1
	goto I3
eE:
	if Nh&1 != 0 {
		goto Jc
	}
	Nn = oo & Ni & 1
Jd:
	hk = Nn<<3 | Nj
	op = om
	rk = in
	oq = 4
	goto eD
IX:
	Nj = Nd & 7
	if on != 0 {
		goto eE
	}
	if Nj != 5 {
		goto eE
	}
	if Nf&1 != 0 {
		goto Je
	}
	Xa = z + in
Jf:
	hk = 17
	op = om
	rk = Xa
	oq = 4
	goto eD
Je:
	Xa = in & 4294967295
	goto Jf
IZ:
	Nk = 8
	goto I0
I1:
	Nm = Nk
	goto I2
Jc:
	Nn = Ng & 1
	goto Jd
I4:
	Nu = Nt
	goto I5
I6:
	Nv = Nu
	goto I7
ar:
	ao3 = 1
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aP)+16)) = uint8(ao3)
	*(*int64)(unsafe.Add(a, uint64(aP))) = rk
	ao4 = d4 | oq
	*(*uint8)(unsafe.Add(a, uint64(aP)+9)) = uint8(ao4)
	if Ne == 32 {
		goto Jg
	}
	Ny = 0
Jh:
	ao5 = Ny | op | hk
	*(*uint8)(unsafe.Add(a, uint64(aP)+8)) = uint8(ao5)
	goto eu
I9:
	d4 = 16
	goto ar
I8:
	d4 = 32
	goto ar
Ja:
	Nx = 3
	goto Jb
Jg:
	Ny = -128
	goto Jh
Hc:
	eB = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = eB
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = eB
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = eB
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = eB
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = eB
	goto j
Hd:
	NA = 64
	goto He
Hf:
	NB = 8
	goto Hg
Hh:
	NC = NB
	goto Hi
G5:
	Xc = Xb
	goto G6
G7:
	NE = 2
	goto G8
eF:
	aQ = l + 168
	ov = 0
	apt = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if apt&1 == ov {
		goto bR
	}
	NM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ow = int32(uint32(NM) >> 6)
	if ow == 3 {
		goto bR
	}
	NN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if NN == 16 {
		goto bR
	}
	apu = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if apu&1 == 0 {
		goto Ji
	}
bR:
	rm = 0
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ))) = rm
	if !guarded && uint64(l+184)|(m.MemSize.Load()-uint64(l+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+184))) = rm
	*(*int64)(unsafe.Add(a, uint64(l+176))) = rm
eG:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+185)) >= 1<<48 {
		panic(oob{})
	}
	apA = int32(*(*uint8)(unsafe.Add(a, uint64(l)+184)))
	if apA != 0 {
		goto Jj
	}
	eE = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = eE
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = eE
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = eE
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = eE
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = eE
	goto j
GS:
	if T == 186 {
		goto eF
	}
	if dW&1 == 0 {
		goto eF
	}
	eD = 0
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = eD
	if !guarded && uint64(b+1664)|(m.MemSize.Load()-uint64(b+1664+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1664))) = eD
	*(*int64)(unsafe.Add(a, uint64(b+1656))) = eD
	*(*int64)(unsafe.Add(a, uint64(b+1648))) = eD
	*(*int64)(unsafe.Add(a, uint64(b+1640))) = eD
	goto j
GT:
	NG = NF
	goto GU
GV:
	NH = 8
	goto GW
GX:
	NJ = NH
	goto GY
GZ:
	Xe = 0
	goto G0
G1:
	NK = 8
	goto G2
G3:
	NL = NK
	goto G4
Ji:
	NO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	NP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	NQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ox = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	NR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	io = *(*int64)(unsafe.Add(a, uint64(l1)))
	apv = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if apv&1 == 0 {
		goto Jk
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if NQ&1 != 0 {
		goto Jl
	}
	if int32(uint32(ox&2)>>1) != 0 {
		goto Jm
	}
	NT = 0
Jn:
	NU = NR & 1
	if NU != 0 {
		goto Jo
	}
	NV = 0
Jp:
	NY = int32(uint32(hn)>>3)&7 | NV
	NZ = NU & ox
Jq:
	N0 = 3
	N1 = hn & 7
	N2 = NZ<<(uint(N0)%32) | N1
	if ow&N0 != 0 {
		goto Jr
	}
	N3 = 16
Js:
	if N1 == 5 {
		goto Jt
	}
	N4 = N2
Ju:
	ho = N4
	oy = int32(uint32(hn)>>1) & 96
	rn = io
	oz = NY & 15
eH:
	oA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch oA {
	case 0:
		d5 = oA
		goto as
	default:
	case 5:
		goto Jv
	case 6:
		goto Jw
	}
	oB = 0
	if NO&1 == oB {
		d5 = oB
		goto as
	}
	N5 = 4
	if ho&30 == N5 {
		goto Jx
	}
	N6 = N5
Jy:
	if oA == N6 {
		d5 = oB
		goto as
	}
	ro = 0
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ))) = ro
	if !guarded && uint64(l+184)|(m.MemSize.Load()-uint64(l+184+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l+184))) = ro
	*(*int64)(unsafe.Add(a, uint64(l+176))) = ro
	goto eG
Jl:
	NX = 3
	apw = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	NY = int32(uint32(hn)>>(uint(NX)%32))&7 | apw<<(uint(NX)%32)
	NZ = NP & 1
	goto Jq
eI:
	if NQ&1 != 0 {
		goto Jz
	}
	NW = ox & NR & 1
JA:
	ho = NW<<3 | NS
	oy = ov
	rn = io
	oz = 4
	goto eH
Jk:
	NS = NM & 7
	if ow != 0 {
		goto eI
	}
	if NS != 5 {
		goto eI
	}
	if NO&1 != 0 {
		goto JB
	}
	Xf = z + io
JC:
	ho = 17
	oy = ov
	rn = Xf
	oz = 4
	goto eH
JB:
	Xf = io & 4294967295
	goto JC
Jm:
	NT = 8
	goto Jn
Jo:
	NV = NT
	goto Jp
Jz:
	NW = NP & 1
	goto JA
Jr:
	N3 = N2
	goto Js
Jt:
	N4 = N3
	goto Ju
as:
	apx = 1
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aQ)+16)) = uint8(apx)
	*(*int64)(unsafe.Add(a, uint64(aQ))) = rn
	apy = d5 | oz
	*(*uint8)(unsafe.Add(a, uint64(aQ)+9)) = uint8(apy)
	if NN == 32 {
		goto JD
	}
	N7 = 0
JE:
	apz = N7 | oy | ho
	*(*uint8)(unsafe.Add(a, uint64(aQ)+8)) = uint8(apz)
	goto eG
Jw:
	d5 = 16
	goto as
Jv:
	d5 = 32
	goto as
Jx:
	N6 = 3
	goto Jy
JD:
	N7 = -128
	goto JE
Jj:
	N8 = ou << 5
	N9 = int32(*(*uint8)(unsafe.Add(a, uint64(l)+177)))
	Oa = int32(*(*uint8)(unsafe.Add(a, uint64(l)+176)))
	if T == 186 {
		goto JF
	}
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = 0
	axo = *(*int64)(unsafe.Add(a, uint64(l)+168))
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = axo
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(N9)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(Oa)
	apD = 66
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(apD)
	apE = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(apE)
	Od = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(Od)
	if int32(uint32(a4&4)>>2) != 0 {
		goto JG
	}
	Oe = Od
JH:
	if bP&1 != 0 {
		goto JI
	}
	Of = 0
JJ:
	apF = N8 | (int32(uint32(ae)>>3)&7 | Of)
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(apF)
	apG = 0
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+201)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+200)) = uint8(apG)
	goto j
JF:
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(e)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(e)+4)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint64(e)+3)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint64(e)+2)) = uint8(Oa)
	*(*uint8)(unsafe.Add(a, uint64(e)+1)) = uint8(N8)
	apB = 66
	*(*uint8)(unsafe.Add(a, uint64(e))) = uint8(apB)
	Ob = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+32)) = uint8(Ob)
	Oc = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+24)) = uint8(Oc)
	apC = N9 | 128
	*(*uint8)(unsafe.Add(a, uint64(e)+5)) = uint8(apC)
	axn = int64(*(*uint32)(unsafe.Add(a, uint64(l1))))
	*(*int64)(unsafe.Add(a, uint64(e)+8)) = axn | base.I64_extend_i32_u(aU-Ob)&ev&255<<32
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+193)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+192)) = uint8(Oc)
	goto j
JG:
	Oe = 8
	goto JH
JI:
	Of = Oe
	goto JJ
jr:
	axp = *(*int64)(unsafe.Add(a, uint64(b)+1632))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = axp
	axq = *(*int64)(unsafe.Add(a, uint64(b+1656)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = axq
	axr = *(*int64)(unsafe.Add(a, uint64(b+1648)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = axr
	axs = *(*int64)(unsafe.Add(a, uint64(b+1640)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = axs
	goto b
JK:
	apK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	aH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	apL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	oC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	apM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	apN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Og = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	oD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+40)))
	hp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	oE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+38)))
	apO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	apP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	oF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+33)))
	oG = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+32)))
	oH = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+30)))
	Oh = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Oi = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	apQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	Oj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+25)))
	Ok = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	axu = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	Ol = 1
	b2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	if b2&Ol != 0 {
		goto JL
	}
	Om = 1
	d6 = oG | oH | oF
	bR = oH & (oG ^ Om) & (oF ^ Om)
JM:
	ad = b2 & Oj
	cd = b2 & base.B2i32(oD&15 == 0)
	On = 1
	ar = b2 & base.B2i32(hp&3 == On)
	switch base.I32_wrap_i64(base.I64_extend_i32_u(apK)&3) - On {
	case 0:
		goto JN
	case 1:
		goto JO
	case 2:
		goto JP
	default:
	}
g:
	eO = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eO
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eO
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eO
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eO
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eO
	goto h
js:
	apJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if apJ&1 == 0 {
		goto JK
	}
	goto jt
JL:
	if l5&2048 != 0 {
		d6 = Ol
		bR = 0
		goto JM
	}
	eG = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eG
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eG
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eG
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eG
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eG
	goto h
at:
	apR = 74
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s))) = uint8(apR)
	OJ = 1
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s)+32)) = uint8(OJ)
	if b2&OJ != 0 {
		goto JQ
	}
	OK = 22
	OL = Oi & int32(uint32(Oh&4)>>2)
JR:
	*(*uint16)(unsafe.Add(a, uint64(s)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(s)+5)) = uint8(d7)
	*(*uint8)(unsafe.Add(a, uint64(s)+4)) = uint8(apP)
	*(*uint8)(unsafe.Add(a, uint64(s)+3)) = uint8(OK)
	if oC == 32 {
		goto JS
	}
	OM = 7
JT:
	*(*uint8)(unsafe.Add(a, uint64(s)+2)) = uint8(OM)
	ON = 3
	apS = int32(uint32(bQ)>>(uint(ON)%32))&7 | OL<<(uint(ON)%32)
	*(*uint8)(unsafe.Add(a, uint64(s)+1)) = uint8(apS)
	apT = 0
	*(*uint8)(unsafe.Add(a, uint64(s)+24)) = uint8(apT)
	*(*int64)(unsafe.Add(a, uint64(s)+16)) = 0
	Xi = 1
	if b2&1 != 0 {
		goto JU
	}
	Xj = base.I64_extend_i32_u(Oi&Oh) & Xi
JV:
	*(*int64)(unsafe.Add(a, uint64(s)+8)) = Xj<<52 | base.I64_extend_i32_u(bQ)&7<<49
	goto h
bS:
	m.StepsLeft = q - 1
	Fn17969(m, d+560, l1, l2, 11, 0, ce, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+592) >= m.MaxMem || !guarded && uint64(d+592)|(m.MemSize.Load()-uint64(d+592+8)) >= 1<<48 {
		panic(oob{})
	}
	ayS = *(*int64)(unsafe.Add(a, uint64(d+592)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ayS
	if guarded && uint64(d+584) >= m.MaxMem || !guarded && uint64(d+584)|(m.MemSize.Load()-uint64(d+584+8)) >= 1<<48 {
		panic(oob{})
	}
	ayT = *(*int64)(unsafe.Add(a, uint64(d+584)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayT
	if guarded && uint64(d+576) >= m.MaxMem || !guarded && uint64(d+576)|(m.MemSize.Load()-uint64(d+576+8)) >= 1<<48 {
		panic(oob{})
	}
	ayU = *(*int64)(unsafe.Add(a, uint64(d+576)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayU
	if guarded && uint64(d+568) >= m.MaxMem || !guarded && uint64(d+568)|(m.MemSize.Load()-uint64(d+568+8)) >= 1<<48 {
		panic(oob{})
	}
	ayV = *(*int64)(unsafe.Add(a, uint64(d+568)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayV
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+568)) >= 1<<48 {
		panic(oob{})
	}
	ayW = *(*int64)(unsafe.Add(a, uint64(d)+560))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayW
	goto h
JW:
	if l5&32 != 0 {
		goto bS
	}
	if ar&(ad^1) == 0 {
		goto g
	}
	goto bS
JX:
	if bR&base.I32_wrap_i64(int64(uint64(l5&64)>>6)) == 0 {
		goto JY
	}
JZ:
	if 3 <= uint32((aH-96)&255) {
		goto J0
	}
	OI = aH - 95
J1:
	m.StepsLeft = q - 1
	Fn17969(m, d+680, l1, l2, OI, 0, ce, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+712) >= m.MaxMem || !guarded && uint64(d+712)|(m.MemSize.Load()-uint64(d+712+8)) >= 1<<48 {
		panic(oob{})
	}
	ayN = *(*int64)(unsafe.Add(a, uint64(d+712)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ayN
	if guarded && uint64(d+704) >= m.MaxMem || !guarded && uint64(d+704)|(m.MemSize.Load()-uint64(d+704+8)) >= 1<<48 {
		panic(oob{})
	}
	ayO = *(*int64)(unsafe.Add(a, uint64(d+704)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayO
	if guarded && uint64(d+696) >= m.MaxMem || !guarded && uint64(d+696)|(m.MemSize.Load()-uint64(d+696+8)) >= 1<<48 {
		panic(oob{})
	}
	ayP = *(*int64)(unsafe.Add(a, uint64(d+696)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayP
	if guarded && uint64(d+688) >= m.MaxMem || !guarded && uint64(d+688)|(m.MemSize.Load()-uint64(d+688+8)) >= 1<<48 {
		panic(oob{})
	}
	ayQ = *(*int64)(unsafe.Add(a, uint64(d+688)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayQ
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+688)) >= 1<<48 {
		panic(oob{})
	}
	ayR = *(*int64)(unsafe.Add(a, uint64(d)+680))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayR
	goto h
J2:
	m.StepsLeft = q - 1
	Fn17969(m, d+640, l1, l2, 15, ad, ce, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+672) >= m.MaxMem || !guarded && uint64(d+672)|(m.MemSize.Load()-uint64(d+672+8)) >= 1<<48 {
		panic(oob{})
	}
	ayI = *(*int64)(unsafe.Add(a, uint64(d+672)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ayI
	if guarded && uint64(d+664) >= m.MaxMem || !guarded && uint64(d+664)|(m.MemSize.Load()-uint64(d+664+8)) >= 1<<48 {
		panic(oob{})
	}
	ayJ = *(*int64)(unsafe.Add(a, uint64(d+664)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayJ
	if guarded && uint64(d+656) >= m.MaxMem || !guarded && uint64(d+656)|(m.MemSize.Load()-uint64(d+656+8)) >= 1<<48 {
		panic(oob{})
	}
	ayK = *(*int64)(unsafe.Add(a, uint64(d+656)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayK
	if guarded && uint64(d+648) >= m.MaxMem || !guarded && uint64(d+648)|(m.MemSize.Load()-uint64(d+648+8)) >= 1<<48 {
		panic(oob{})
	}
	ayL = *(*int64)(unsafe.Add(a, uint64(d+648)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayL
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+648)) >= 1<<48 {
		panic(oob{})
	}
	ayM = *(*int64)(unsafe.Add(a, uint64(d)+640))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayM
	goto h
J3:
	if bR&base.I32_wrap_i64(int64(uint64(l5&32)>>5)) == 0 {
		goto J4
	}
J5:
	m.StepsLeft = q - 1
	Fn17969(m, d+600, l1, l2, 13, ad, ce, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+632) >= m.MaxMem || !guarded && uint64(d+632)|(m.MemSize.Load()-uint64(d+632+8)) >= 1<<48 {
		panic(oob{})
	}
	ayD = *(*int64)(unsafe.Add(a, uint64(d+632)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ayD
	if guarded && uint64(d+624) >= m.MaxMem || !guarded && uint64(d+624)|(m.MemSize.Load()-uint64(d+624+8)) >= 1<<48 {
		panic(oob{})
	}
	ayE = *(*int64)(unsafe.Add(a, uint64(d+624)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayE
	if guarded && uint64(d+616) >= m.MaxMem || !guarded && uint64(d+616)|(m.MemSize.Load()-uint64(d+616+8)) >= 1<<48 {
		panic(oob{})
	}
	ayF = *(*int64)(unsafe.Add(a, uint64(d+616)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayF
	if guarded && uint64(d+608) >= m.MaxMem || !guarded && uint64(d+608)|(m.MemSize.Load()-uint64(d+608+8)) >= 1<<48 {
		panic(oob{})
	}
	ayG = *(*int64)(unsafe.Add(a, uint64(d+608)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayG
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+608)) >= 1<<48 {
		panic(oob{})
	}
	ayH = *(*int64)(unsafe.Add(a, uint64(d)+600))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayH
	goto h
J6:
	if bR&1 != 0 {
		goto JW
	}
	if (ar^-1|ad)&1 != 0 {
		goto g
	}
	goto bS
J7:
	if bR&1 == 0 {
		goto J8
	}
	if (int32(uint32(base.I32_wrap_i64(l5))>>5)|ar)&1 == 0 {
		goto g
	}
J9:
	m.StepsLeft = q - 1
	Fn17969(m, d+520, l1, l2, 10, ad, ce, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+552) >= m.MaxMem || !guarded && uint64(d+552)|(m.MemSize.Load()-uint64(d+552+8)) >= 1<<48 {
		panic(oob{})
	}
	ayy = *(*int64)(unsafe.Add(a, uint64(d+552)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ayy
	if guarded && uint64(d+544) >= m.MaxMem || !guarded && uint64(d+544)|(m.MemSize.Load()-uint64(d+544+8)) >= 1<<48 {
		panic(oob{})
	}
	ayz = *(*int64)(unsafe.Add(a, uint64(d+544)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayz
	if guarded && uint64(d+536) >= m.MaxMem || !guarded && uint64(d+536)|(m.MemSize.Load()-uint64(d+536+8)) >= 1<<48 {
		panic(oob{})
	}
	ayA = *(*int64)(unsafe.Add(a, uint64(d+536)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayA
	if guarded && uint64(d+528) >= m.MaxMem || !guarded && uint64(d+528)|(m.MemSize.Load()-uint64(d+528+8)) >= 1<<48 {
		panic(oob{})
	}
	ayB = *(*int64)(unsafe.Add(a, uint64(d+528)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayB
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+528)) >= 1<<48 {
		panic(oob{})
	}
	ayC = *(*int64)(unsafe.Add(a, uint64(d)+520))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayC
	goto h
Ka:
	Xh = l5 & 512
	if bR&base.I32_wrap_i64(int64(uint64(Xh)>>9)) == 0 {
		goto Kb
	}
Kc:
	m.StepsLeft = q - 1
	Fn17969(m, d+480, l1, l2, 9, 0, ce, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+512) >= m.MaxMem || !guarded && uint64(d+512)|(m.MemSize.Load()-uint64(d+512+8)) >= 1<<48 {
		panic(oob{})
	}
	ayt = *(*int64)(unsafe.Add(a, uint64(d+512)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ayt
	if guarded && uint64(d+504) >= m.MaxMem || !guarded && uint64(d+504)|(m.MemSize.Load()-uint64(d+504+8)) >= 1<<48 {
		panic(oob{})
	}
	ayu = *(*int64)(unsafe.Add(a, uint64(d+504)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayu
	if guarded && uint64(d+496) >= m.MaxMem || !guarded && uint64(d+496)|(m.MemSize.Load()-uint64(d+496+8)) >= 1<<48 {
		panic(oob{})
	}
	ayv = *(*int64)(unsafe.Add(a, uint64(d+496)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayv
	if guarded && uint64(d+488) >= m.MaxMem || !guarded && uint64(d+488)|(m.MemSize.Load()-uint64(d+488+8)) >= 1<<48 {
		panic(oob{})
	}
	ayw = *(*int64)(unsafe.Add(a, uint64(d+488)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayw
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+488)) >= 1<<48 {
		panic(oob{})
	}
	ayx = *(*int64)(unsafe.Add(a, uint64(d)+480))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayx
	goto h
Kd:
	if (d6|base.B2i32(l5&262144 == 0))&1 != 0 {
		goto g
	}
	m.StepsLeft = q - 1
	Fn17969(m, d+440, l1, l2, 5, 0, ce, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+472) >= m.MaxMem || !guarded && uint64(d+472)|(m.MemSize.Load()-uint64(d+472+8)) >= 1<<48 {
		panic(oob{})
	}
	ayo = *(*int64)(unsafe.Add(a, uint64(d+472)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ayo
	if guarded && uint64(d+464) >= m.MaxMem || !guarded && uint64(d+464)|(m.MemSize.Load()-uint64(d+464+8)) >= 1<<48 {
		panic(oob{})
	}
	ayp = *(*int64)(unsafe.Add(a, uint64(d+464)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayp
	if guarded && uint64(d+456) >= m.MaxMem || !guarded && uint64(d+456)|(m.MemSize.Load()-uint64(d+456+8)) >= 1<<48 {
		panic(oob{})
	}
	ayq = *(*int64)(unsafe.Add(a, uint64(d+456)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayq
	if guarded && uint64(d+448) >= m.MaxMem || !guarded && uint64(d+448)|(m.MemSize.Load()-uint64(d+448+8)) >= 1<<48 {
		panic(oob{})
	}
	ayr = *(*int64)(unsafe.Add(a, uint64(d+448)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayr
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+448)) >= 1<<48 {
		panic(oob{})
	}
	ays = *(*int64)(unsafe.Add(a, uint64(d)+440))
	*(*int64)(unsafe.Add(a, uint64(s))) = ays
	goto h
Ke:
	Xg = l5 & 2
	if bR&base.I32_wrap_i64(int64(uint64(Xg)>>1)) == 0 {
		goto Kf
	}
Kg:
	OG = 0
	m.StepsLeft = q - 1
	Fn17969(m, d+400, l1, l2, OG, OG, ce, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+432) >= m.MaxMem || !guarded && uint64(d+432)|(m.MemSize.Load()-uint64(d+432+8)) >= 1<<48 {
		panic(oob{})
	}
	ayj = *(*int64)(unsafe.Add(a, uint64(d+432)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ayj
	if guarded && uint64(d+424) >= m.MaxMem || !guarded && uint64(d+424)|(m.MemSize.Load()-uint64(d+424+8)) >= 1<<48 {
		panic(oob{})
	}
	ayk = *(*int64)(unsafe.Add(a, uint64(d+424)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayk
	if guarded && uint64(d+416) >= m.MaxMem || !guarded && uint64(d+416)|(m.MemSize.Load()-uint64(d+416+8)) >= 1<<48 {
		panic(oob{})
	}
	ayl = *(*int64)(unsafe.Add(a, uint64(d+416)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayl
	if guarded && uint64(d+408) >= m.MaxMem || !guarded && uint64(d+408)|(m.MemSize.Load()-uint64(d+408+8)) >= 1<<48 {
		panic(oob{})
	}
	aym = *(*int64)(unsafe.Add(a, uint64(d+408)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = aym
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+408)) >= 1<<48 {
		panic(oob{})
	}
	ayn = *(*int64)(unsafe.Add(a, uint64(d)+400))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayn
	goto h
Kh:
	if ar&cd == 0 {
		goto g
	}
	if oE&1 != 0 {
		goto g
	}
	if l5&4096 != 0 {
		goto J2
	}
	goto g
Ki:
	if ar&base.B2i32(uint32(bQ) < 192) == 0 {
		goto g
	}
	if apQ&1 == 0 {
		goto g
	}
	if oC == 16 {
		goto g
	}
	if l5&32768 == 0 {
		goto g
	}
	OA = 3
	OB = 15
	OC = (int32(uint32(bQ)>>(uint(OA)%32))&7 | Og<<(uint(OA)%32)) & OB
	if OC == oD&OB {
		goto eJ
	}
	OD = 3
	OE = int32(uint32(apO)>>(uint(OD)%32))&7 | apN<<(uint(OD)%32)
	if OC == OE&15 {
		goto eJ
	}
	OF = 15
	if OE&OF != oD&OF {
		goto Kj
	}
eJ:
	eN = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eN
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eN
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eN
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eN
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eN
	goto h
Kk:
	if (d6|base.B2i32(l5&262144 == 0))&1 != 0 {
		goto g
	}
	if aH == 201 {
		goto Kl
	}
	Ox = 8
Km:
	if aH == 200 {
		goto Kn
	}
	Oy = Ox
Ko:
	Oz = 0
	m.StepsLeft = q - 1
	Fn17969(m, d+240, l1, l2, Oy, Oz, Oz, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+272) >= m.MaxMem || !guarded && uint64(d+272)|(m.MemSize.Load()-uint64(d+272+8)) >= 1<<48 {
		panic(oob{})
	}
	ax9 = *(*int64)(unsafe.Add(a, uint64(d+272)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ax9
	if guarded && uint64(d+264) >= m.MaxMem || !guarded && uint64(d+264)|(m.MemSize.Load()-uint64(d+264+8)) >= 1<<48 {
		panic(oob{})
	}
	aya = *(*int64)(unsafe.Add(a, uint64(d+264)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = aya
	if guarded && uint64(d+256) >= m.MaxMem || !guarded && uint64(d+256)|(m.MemSize.Load()-uint64(d+256+8)) >= 1<<48 {
		panic(oob{})
	}
	ayb = *(*int64)(unsafe.Add(a, uint64(d+256)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayb
	if guarded && uint64(d+248) >= m.MaxMem || !guarded && uint64(d+248)|(m.MemSize.Load()-uint64(d+248+8)) >= 1<<48 {
		panic(oob{})
	}
	ayc = *(*int64)(unsafe.Add(a, uint64(d+248)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayc
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+248)) >= 1<<48 {
		panic(oob{})
	}
	ayd = *(*int64)(unsafe.Add(a, uint64(d)+240))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayd
	goto h
Kp:
	if bR&base.I32_wrap_i64(int64(uint64(l5&4)>>2)) == 0 {
		goto Kq
	}
Kr:
	m.StepsLeft = q - 1
	Fn17969(m, d+200, l1, l2, 27, ad, aH, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+232) >= m.MaxMem || !guarded && uint64(d+232)|(m.MemSize.Load()-uint64(d+232+8)) >= 1<<48 {
		panic(oob{})
	}
	ax4 = *(*int64)(unsafe.Add(a, uint64(d+232)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = ax4
	if guarded && uint64(d+224) >= m.MaxMem || !guarded && uint64(d+224)|(m.MemSize.Load()-uint64(d+224+8)) >= 1<<48 {
		panic(oob{})
	}
	ax5 = *(*int64)(unsafe.Add(a, uint64(d+224)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ax5
	if guarded && uint64(d+216) >= m.MaxMem || !guarded && uint64(d+216)|(m.MemSize.Load()-uint64(d+216+8)) >= 1<<48 {
		panic(oob{})
	}
	ax6 = *(*int64)(unsafe.Add(a, uint64(d+216)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ax6
	if guarded && uint64(d+208) >= m.MaxMem || !guarded && uint64(d+208)|(m.MemSize.Load()-uint64(d+208+8)) >= 1<<48 {
		panic(oob{})
	}
	ax7 = *(*int64)(unsafe.Add(a, uint64(d+208)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ax7
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+208)) >= 1<<48 {
		panic(oob{})
	}
	ax8 = *(*int64)(unsafe.Add(a, uint64(d)+200))
	*(*int64)(unsafe.Add(a, uint64(s))) = ax8
	goto h
Ks:
	if bR&base.I32_wrap_i64(int64(uint64(l5&32)>>5)) == 0 {
		goto Kt
	}
Ku:
	Ow = 0
	m.StepsLeft = q - 1
	Fn17969(m, d+120, l1, l2, 12, Ow, Ow, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+152) >= m.MaxMem || !guarded && uint64(d+152)|(m.MemSize.Load()-uint64(d+152+8)) >= 1<<48 {
		panic(oob{})
	}
	axZ = *(*int64)(unsafe.Add(a, uint64(d+152)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = axZ
	if guarded && uint64(d+144) >= m.MaxMem || !guarded && uint64(d+144)|(m.MemSize.Load()-uint64(d+144+8)) >= 1<<48 {
		panic(oob{})
	}
	ax0 = *(*int64)(unsafe.Add(a, uint64(d+144)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ax0
	if guarded && uint64(d+136) >= m.MaxMem || !guarded && uint64(d+136)|(m.MemSize.Load()-uint64(d+136+8)) >= 1<<48 {
		panic(oob{})
	}
	ax1 = *(*int64)(unsafe.Add(a, uint64(d+136)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ax1
	if guarded && uint64(d+128) >= m.MaxMem || !guarded && uint64(d+128)|(m.MemSize.Load()-uint64(d+128+8)) >= 1<<48 {
		panic(oob{})
	}
	ax2 = *(*int64)(unsafe.Add(a, uint64(d+128)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ax2
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+128)) >= 1<<48 {
		panic(oob{})
	}
	ax3 = *(*int64)(unsafe.Add(a, uint64(d)+120))
	*(*int64)(unsafe.Add(a, uint64(s))) = ax3
	goto h
Kv:
	if ar&base.B2i32(uint32(bQ) < 192) == 0 {
		goto g
	}
	if l5&32768 == 0 {
		goto g
	}
	if aH == 140 {
		goto Kw
	}
	Ov = 21
Kx:
	m.StepsLeft = q - 1
	Fn17969(m, d+320, l1, l2, Ov, ad, 0, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+352) >= m.MaxMem || !guarded && uint64(d+352)|(m.MemSize.Load()-uint64(d+352+8)) >= 1<<48 {
		panic(oob{})
	}
	axU = *(*int64)(unsafe.Add(a, uint64(d+352)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = axU
	if guarded && uint64(d+344) >= m.MaxMem || !guarded && uint64(d+344)|(m.MemSize.Load()-uint64(d+344+8)) >= 1<<48 {
		panic(oob{})
	}
	axV = *(*int64)(unsafe.Add(a, uint64(d+344)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = axV
	if guarded && uint64(d+336) >= m.MaxMem || !guarded && uint64(d+336)|(m.MemSize.Load()-uint64(d+336+8)) >= 1<<48 {
		panic(oob{})
	}
	axW = *(*int64)(unsafe.Add(a, uint64(d+336)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = axW
	if guarded && uint64(d+328) >= m.MaxMem || !guarded && uint64(d+328)|(m.MemSize.Load()-uint64(d+328+8)) >= 1<<48 {
		panic(oob{})
	}
	axX = *(*int64)(unsafe.Add(a, uint64(d+328)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = axX
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+328)) >= 1<<48 {
		panic(oob{})
	}
	axY = *(*int64)(unsafe.Add(a, uint64(d)+320))
	*(*int64)(unsafe.Add(a, uint64(s))) = axY
	goto h
Ky:
	if ar&base.B2i32(uint32(bQ) < 192) == 0 {
		goto g
	}
	if oE&1 != 0 {
		goto g
	}
	Ot = (aH - 44) & 255
	if 3 <= uint32(Ot) {
		goto Kz
	}
	Ou = int32(base.Ui32(int32(78928)) >> (uint(Ot*6) % 32))
KA:
	m.StepsLeft = q - 1
	Fn17969(m, d+280, l1, l2, Ou, ad, 0, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+312) >= m.MaxMem || !guarded && uint64(d+312)|(m.MemSize.Load()-uint64(d+312+8)) >= 1<<48 {
		panic(oob{})
	}
	axP = *(*int64)(unsafe.Add(a, uint64(d+312)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = axP
	if guarded && uint64(d+304) >= m.MaxMem || !guarded && uint64(d+304)|(m.MemSize.Load()-uint64(d+304+8)) >= 1<<48 {
		panic(oob{})
	}
	axQ = *(*int64)(unsafe.Add(a, uint64(d+304)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = axQ
	if guarded && uint64(d+296) >= m.MaxMem || !guarded && uint64(d+296)|(m.MemSize.Load()-uint64(d+296+8)) >= 1<<48 {
		panic(oob{})
	}
	axR = *(*int64)(unsafe.Add(a, uint64(d+296)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = axR
	if guarded && uint64(d+288) >= m.MaxMem || !guarded && uint64(d+288)|(m.MemSize.Load()-uint64(d+288+8)) >= 1<<48 {
		panic(oob{})
	}
	axS = *(*int64)(unsafe.Add(a, uint64(d+288)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = axS
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+288)) >= 1<<48 {
		panic(oob{})
	}
	axT = *(*int64)(unsafe.Add(a, uint64(d)+280))
	*(*int64)(unsafe.Add(a, uint64(s))) = axT
	goto h
KB:
	if ar&cd == 0 {
		goto g
	}
	if oE&1 != 0 {
		goto g
	}
	if l5&4096 == 0 {
		goto g
	}
	m.StepsLeft = q - 1
	Fn17969(m, d+160, l1, l2, 14, ad, 0, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+192) >= m.MaxMem || !guarded && uint64(d+192)|(m.MemSize.Load()-uint64(d+192+8)) >= 1<<48 {
		panic(oob{})
	}
	axK = *(*int64)(unsafe.Add(a, uint64(d+192)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = axK
	if guarded && uint64(d+184) >= m.MaxMem || !guarded && uint64(d+184)|(m.MemSize.Load()-uint64(d+184+8)) >= 1<<48 {
		panic(oob{})
	}
	axL = *(*int64)(unsafe.Add(a, uint64(d+184)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = axL
	if guarded && uint64(d+176) >= m.MaxMem || !guarded && uint64(d+176)|(m.MemSize.Load()-uint64(d+176+8)) >= 1<<48 {
		panic(oob{})
	}
	axM = *(*int64)(unsafe.Add(a, uint64(d+176)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = axM
	if guarded && uint64(d+168) >= m.MaxMem || !guarded && uint64(d+168)|(m.MemSize.Load()-uint64(d+168+8)) >= 1<<48 {
		panic(oob{})
	}
	axN = *(*int64)(unsafe.Add(a, uint64(d+168)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = axN
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+168)) >= 1<<48 {
		panic(oob{})
	}
	axO = *(*int64)(unsafe.Add(a, uint64(d)+160))
	*(*int64)(unsafe.Add(a, uint64(s))) = axO
	goto h
KC:
	Or = base.B2i32(aH == 83)
	if d6&1 != 0 {
		goto KD
	}
KE:
	m.StepsLeft = q - 1
	Fn17969(m, d+40, l1, l2, 26, ad, Or, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+72) >= m.MaxMem || !guarded && uint64(d+72)|(m.MemSize.Load()-uint64(d+72+8)) >= 1<<48 {
		panic(oob{})
	}
	axA = *(*int64)(unsafe.Add(a, uint64(d+72)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = axA
	if guarded && uint64(d - -64) >= m.MaxMem || !guarded && uint64(d - -64)|(m.MemSize.Load()-uint64(d - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	axB = *(*int64)(unsafe.Add(a, uint64(d - -64)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = axB
	if guarded && uint64(d+56) >= m.MaxMem || !guarded && uint64(d+56)|(m.MemSize.Load()-uint64(d+56+8)) >= 1<<48 {
		panic(oob{})
	}
	axC = *(*int64)(unsafe.Add(a, uint64(d+56)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = axC
	if guarded && uint64(d+48) >= m.MaxMem || !guarded && uint64(d+48)|(m.MemSize.Load()-uint64(d+48+8)) >= 1<<48 {
		panic(oob{})
	}
	axD = *(*int64)(unsafe.Add(a, uint64(d+48)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = axD
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+48)) >= 1<<48 {
		panic(oob{})
	}
	axE = *(*int64)(unsafe.Add(a, uint64(d)+40))
	*(*int64)(unsafe.Add(a, uint64(s))) = axE
	goto h
eK:
	if oC == 16 {
		goto KF
	}
	oI = 132
	switch Ok {
	case 0:
		d7 = oI
		goto at
	default:
	case 5:
		goto KG
	case 6:
		goto KH
	}
	if apL&1 == 0 {
		d7 = oI
		goto at
	}
	if Ok == 4 {
		d7 = oI
		goto at
	}
	eM = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eM
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eM
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eM
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eM
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eM
	goto h
KI:
	if 192 <= uint32(bQ) {
		goto KJ
	}
	if bQ&48 != 16 {
		goto KK
	}
	if d6&1 == 0 {
		goto eL
	}
	if b2&base.B2i32(hp&3 == 0)&(ad^1)&cd != 0 {
		goto eL
	}
	eK = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eK
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eK
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eK
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eK
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eK
	goto h
JP:
	ce = base.I32_wrap_i64(axu)
	switch aH - 29 {
	case 0:
		goto Kh
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 38, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66:
		goto g
	case 35:
		goto J7
	case 36:
		goto J6
	case 37:
		goto J3
	case 39:
		goto Ke
	case 67, 68, 69, 70:
		goto JX
	default:
	}
	switch aH - 204 {
	case 0:
		goto Kd
	default:
		goto g
	case 19:
		goto Ka
	}
JO:
	switch aH - 1 {
	case 0, 1, 2, 4, 5, 6:
		goto Kp
	default:
		goto g
	case 18:
		goto KB
	case 43, 44, 45, 46:
		goto Ky
	case 64:
		goto Ks
	case 139, 141:
		goto Kv
	case 143, 144, 145, 146:
		goto Ki
	case 199, 200, 201:
		goto Kk
	}
JN:
	if uint32(aH-82) < 2 {
		goto KC
	}
	if aH == 174 {
		goto KI
	}
	if aH != 247 {
		goto g
	}
	if 192 <= uint32(bQ) {
		goto KL
	}
KM:
	eH = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eH
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eH
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eH
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eH
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eH
	goto h
KL:
	if bR&1 != 0 {
		goto eK
	}
	if (ar&cd^-1|ad)&1 == 0 {
		goto eK
	}
	goto KM
KJ:
	eI = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eI
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eI
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eI
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eI
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eI
	goto h
KK:
	eJ = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eJ
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eJ
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eJ
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eJ
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eJ
	goto h
eL:
	Oo = 24
	if bQ&Oo == 16 {
		goto KN
	}
	Op = 25
KO:
	Oq = 0
	m.StepsLeft = q - 1
	Fn17969(m, d, l1, l2, Op, Oq, Oq, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+32) >= m.MaxMem || !guarded && uint64(d+32)|(m.MemSize.Load()-uint64(d+32+8)) >= 1<<48 {
		panic(oob{})
	}
	axv = *(*int64)(unsafe.Add(a, uint64(d+32)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = axv
	if guarded && uint64(d+24) >= m.MaxMem || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+8)) >= 1<<48 {
		panic(oob{})
	}
	axw = *(*int64)(unsafe.Add(a, uint64(d+24)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = axw
	if guarded && uint64(d+16) >= m.MaxMem || !guarded && uint64(d+16)|(m.MemSize.Load()-uint64(d+16+8)) >= 1<<48 {
		panic(oob{})
	}
	axx = *(*int64)(unsafe.Add(a, uint64(d+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = axx
	if guarded && uint64(d+8) >= m.MaxMem || !guarded && uint64(d+8)|(m.MemSize.Load()-uint64(d+8+8)) >= 1<<48 {
		panic(oob{})
	}
	axy = *(*int64)(unsafe.Add(a, uint64(d+8)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = axy
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+8)) >= 1<<48 {
		panic(oob{})
	}
	axz = *(*int64)(unsafe.Add(a, uint64(d)))
	*(*int64)(unsafe.Add(a, uint64(s))) = axz
	goto h
KN:
	Op = Oo
	goto KO
KF:
	eL = 0
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = eL
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = eL
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = eL
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = eL
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = eL
	goto h
KH:
	d7 = 148
	goto at
KG:
	d7 = 164
	goto at
KP:
	if b2&1 == 0 {
		goto KQ
	}
	if hp&3 != 2 {
		goto g
	}
	if Oj&1 != 0 {
		goto g
	}
KR:
	m.StepsLeft = q - 1
	Fn17969(m, d+80, l1, l2, 26, 0, Or|2, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+112) >= m.MaxMem || !guarded && uint64(d+112)|(m.MemSize.Load()-uint64(d+112+8)) >= 1<<48 {
		panic(oob{})
	}
	axF = *(*int64)(unsafe.Add(a, uint64(d+112)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = axF
	if guarded && uint64(d+104) >= m.MaxMem || !guarded && uint64(d+104)|(m.MemSize.Load()-uint64(d+104+8)) >= 1<<48 {
		panic(oob{})
	}
	axG = *(*int64)(unsafe.Add(a, uint64(d+104)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = axG
	if guarded && uint64(d+96) >= m.MaxMem || !guarded && uint64(d+96)|(m.MemSize.Load()-uint64(d+96+8)) >= 1<<48 {
		panic(oob{})
	}
	axH = *(*int64)(unsafe.Add(a, uint64(d+96)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = axH
	if guarded && uint64(d+88) >= m.MaxMem || !guarded && uint64(d+88)|(m.MemSize.Load()-uint64(d+88+8)) >= 1<<48 {
		panic(oob{})
	}
	axI = *(*int64)(unsafe.Add(a, uint64(d+88)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = axI
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+88)) >= 1<<48 {
		panic(oob{})
	}
	axJ = *(*int64)(unsafe.Add(a, uint64(d)+80))
	*(*int64)(unsafe.Add(a, uint64(s))) = axJ
	goto h
KD:
	Os = 0
	if b2&base.B2i32(hp&3 == Os)&cd == Os {
		goto KP
	}
	goto KE
KQ:
	if oF&1 == 0 {
		goto g
	}
	if oH&1 != 0 {
		goto g
	}
	if oG&1 == 0 {
		goto KR
	}
	goto g
Kz:
	Ou = 20
	goto KA
Kw:
	Ov = 18
	goto Kx
Kt:
	if ar&(ad^1)&cd == 0 {
		goto g
	}
	goto Ku
Kq:
	if ar == 0 {
		goto g
	}
	if ad&base.B2i32(l5&32768 == 0) != 0 {
		goto g
	}
	goto Kr
Kl:
	Ox = 7
	goto Km
Kn:
	Oy = 6
	goto Ko
Kj:
	m.StepsLeft = q - 1
	Fn17969(m, d+360, l1, l2, 23, ad, aH&1, f)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(d+392) >= m.MaxMem || !guarded && uint64(d+392)|(m.MemSize.Load()-uint64(d+392+8)) >= 1<<48 {
		panic(oob{})
	}
	aye = *(*int64)(unsafe.Add(a, uint64(d+392)))
	if !guarded && uint64(b+1704)|(m.MemSize.Load()-uint64(b+1704+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1704))) = aye
	if guarded && uint64(d+384) >= m.MaxMem || !guarded && uint64(d+384)|(m.MemSize.Load()-uint64(d+384+8)) >= 1<<48 {
		panic(oob{})
	}
	ayf = *(*int64)(unsafe.Add(a, uint64(d+384)))
	*(*int64)(unsafe.Add(a, uint64(b+1696))) = ayf
	if guarded && uint64(d+376) >= m.MaxMem || !guarded && uint64(d+376)|(m.MemSize.Load()-uint64(d+376+8)) >= 1<<48 {
		panic(oob{})
	}
	ayg = *(*int64)(unsafe.Add(a, uint64(d+376)))
	*(*int64)(unsafe.Add(a, uint64(b+1688))) = ayg
	if guarded && uint64(d+368) >= m.MaxMem || !guarded && uint64(d+368)|(m.MemSize.Load()-uint64(d+368+8)) >= 1<<48 {
		panic(oob{})
	}
	ayh = *(*int64)(unsafe.Add(a, uint64(d+368)))
	*(*int64)(unsafe.Add(a, uint64(b+1680))) = ayh
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+368)) >= 1<<48 {
		panic(oob{})
	}
	ayi = *(*int64)(unsafe.Add(a, uint64(d)+360))
	*(*int64)(unsafe.Add(a, uint64(s))) = ayi
	goto h
Kf:
	if ar&(ad^1) == 0 {
		goto g
	}
	if Xg == 0 {
		goto g
	}
	goto Kg
Kb:
	if ar&cd == 0 {
		goto g
	}
	OH = 1
	if (ad^OH)&OH == 0 {
		goto g
	}
	if Xh == 0 {
		goto g
	}
	goto Kc
J8:
	if ar == 0 {
		goto g
	}
	goto J9
J4:
	if ar == 0 {
		goto g
	}
	if ad&base.B2i32(l5&32768 == 0) != 0 {
		goto g
	}
	goto J5
JY:
	if (ar&cd^-1|ad)&1 != 0 {
		goto g
	}
	goto JZ
J0:
	OI = 4
	goto J1
JQ:
	OK = 150
	OL = Og & 1
	goto JR
JS:
	OM = -121
	goto JT
JU:
	Xj = base.I64_extend_i32_u(apM) & Xi
	goto JV
ju:
	ayX = *(*int64)(unsafe.Add(a, uint64(b)+1672))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = ayX
	ayY = *(*int64)(unsafe.Add(a, uint64(b+1696)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = ayY
	ayZ = *(*int64)(unsafe.Add(a, uint64(b+1688)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = ayZ
	ay0 = *(*int64)(unsafe.Add(a, uint64(b+1680)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = ay0
	goto b
KS:
	H = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	S = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	D = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	OO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	apX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	apY = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	apZ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+40)))
	oK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	OP = int32(*(*uint16)(unsafe.Add(a, uint64(l1)+27)))
	ap0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+25)))
	Y = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	bE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+38)))
	E = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	OQ = E & 1
	if OQ == 0 {
		goto eM
	}
	if l5&2048 != 0 {
		goto eM
	}
	eQ = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = eQ
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = eQ
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = eQ
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = eQ
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = eQ
	goto f
jv:
	apW = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if apW&1 == 0 {
		goto KS
	}
	goto jw
eM:
	if OQ != 0 {
		goto KT
	}
	if oJ&3 == 0 {
		eR = 0
		if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(c))) = eR
		if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(b+1744))) = eR
		*(*int64)(unsafe.Add(a, uint64(b+1736))) = eR
		*(*int64)(unsafe.Add(a, uint64(b+1728))) = eR
		*(*int64)(unsafe.Add(a, uint64(b+1720))) = eR
		goto f
	}
KT:
	Xk = l2 + base.I64_extend_i32_u(H)&255
	if OO&1 != 0 {
		goto KU
	}
	cz = Xk
KV:
	if E&1 == 0 {
		goto KW
	}
	OX = 3
	ap4 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	w = int32(uint32(D)>>(uint(OX)%32))&7 | apY<<(uint(OX)%32)
	F = ap0
	N = ap4
	OY = int32(uint32(OP&256) >> 8)
	OZ = apX & 1
KX:
	J = D&7 | OZ<<3
	O0 = F & 1
	if O0 != 0 {
		goto KY
	}
	d8 = 16
KZ:
	if E&1 != 0 {
		goto K0
	}
	af = w
K1:
	cm = l5 & 32768
	if O0 == 0 {
		goto bT
	}
	if cm != 0 {
		goto bT
	}
	if oJ&3 != 1 {
		goto bT
	}
	if uint32(S) <= 207 {
		goto K2
	}
K3:
	eS = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = eS
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = eS
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = eS
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = eS
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = eS
	goto f
KU:
	cz = Xk & 4294967295
	goto KV
KW:
	ap1 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+30)))
	OR = 1
	ap2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+33)))
	if ap2&OR != 0 {
		goto K4
	}
	OS = ap1 & OR
K5:
	ap3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+32)))
	if ap3&1 != 0 {
		goto K6
	}
	OT = OS
K7:
	OU = 0
	if int32(uint32(oK&4)>>2) != 0 {
		goto K8
	}
	OV = OU
K9:
	oL = int32(uint32(OP)>>8) & 1
	if oL != 0 {
		goto La
	}
	OW = 0
Lb:
	w = int32(uint32(D)>>3)&7 | OW
	F = OU
	N = OT
	OY = oL
	OZ = oK & oL
	goto KX
K4:
	OS = 2
	goto K5
K6:
	OT = 3
	goto K7
K8:
	OV = 8
	goto K9
La:
	OW = OV
	goto Lb
KY:
	d8 = 32
	goto KZ
K0:
	af = apZ
	goto K1
d:
	e3 = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = e3
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = e3
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = e3
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = e3
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = e3
	goto f
Lc:
	if N&3 != 1 {
		goto Ld
	}
	e1 = Y & 255
	switch S {
	case 0, 1:
		goto Le
	default:
		goto d
	case 4:
		goto Lf
	case 5:
		goto Lg
	case 6, 70:
		goto Lh
	case 8, 9:
		goto Li
	case 10, 11:
		goto Lj
	case 12, 13:
		goto Lk
	case 23:
		goto Ll
	case 24, 56:
		goto Lm
	case 25, 57:
		goto Ln
	case 33:
		goto Lo
	case 74, 75:
		goto Lp
	}
Lq:
	if N&3 != 1 {
		goto Lr
	}
	switch S - 12 {
	case 0, 1:
		goto Ls
	case 2, 3:
		goto Lt
	default:
		goto d
	case 8, 9:
		goto Lu
	case 10, 42:
		goto Lv
	case 11:
		goto Lw
	case 30:
		goto Lx
	}
eN:
	d9 = E | base.I32_wrap_i64(l5)
	switch S - 18 {
	case 0, 4:
		goto Ly
	case 1, 5:
		goto Lz
	case 2, 3:
		goto LA
	default:
		goto d
	case 25:
		goto LB
	case 26, 27:
		goto LC
	case 28, 29:
		goto LD
	case 62:
		goto LE
	case 63:
		goto LF
	case 70, 71, 74, 76:
		goto LG
	case 72:
		goto LH
	case 73:
		goto LI
	case 75, 77:
		goto LJ
	case 106, 107:
		goto LK
	case 176:
		goto LL
	case 180:
		goto LM
	case 190:
		goto LN
	case 212:
		goto LO
	case 213:
		goto LP
	case 222:
		goto LQ
	}
bT:
	cf = E | base.I32_wrap_i64(int64(uint64(l5&32)>>5))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(oJ)&3) - 1 {
	case 0:
		goto eN
	case 1:
		goto Lq
	case 2:
		goto Lc
	default:
		goto d
	}
K2:
	if 22 < uint32((S-96)&255) {
		goto eN
	}
	goto K3
LK:
	if uint32(D) <= 191 {
		goto d
	}
	if d9&N&1 == 0 {
		goto d
	}
	Qj = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Qj)
	Qk = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(Qk)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	ar0 = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(ar0)
	if F&Qj != 0 {
		goto LR
	}
	Ql = Qk
LS:
	if E&1 != 0 {
		goto LT
	}
	Qm = 0
LU:
	ar1 = Ql | Qm
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(ar1)
	ar2 = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(ar2)
	if N&3 == 1 {
		goto LV
	}
	XI = 0
LW:
	if S == 124 {
		goto LX
	}
	XJ = 6
LY:
	XK = XI | XJ
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XK
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XK)
	goto f
aT:
	Qg = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Qg)
	arX = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(arX)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	arY = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(arY)
	if E&Qg != 0 {
		goto LZ
	}
	Qh = 4
L0:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(Qh)
	arZ = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(arZ)
	Qi = 3
	if N&Qi == Qi {
		goto L1
	}
	XG = 0
L2:
	XH = XG | base.I64_extend_i32_u(base.B2i32(S == 44)) | ip
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XH
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XH)
	goto f
eO:
	ip = 2
	goto aT
L3:
	if OY&int32(uint32(oK&8)>>3) == 0 {
		ip = rr
		goto aT
	}
	goto eO
Lz:
	P9 = 30
	if (base.B2i32(N<<(uint(P9)%32)>>(uint(P9)%32) < 0)|base.B2i32(191 < uint32(D))|F)&1 != 0 {
		goto d
	}
	aj = i + 136
	azo = m.G0
	bI = azo - 32
	m.G0 = bI
	arL = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	arM = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	arN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	arO = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	arP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	arQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bI+8, l1, cz, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+25)) >= 1<<48 {
		panic(oob{})
	}
	arR = int32(*(*uint8)(unsafe.Add(a, uint64(bI)+24)))
	if arR != 0 {
		goto L4
	}
	eX = 0
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj))) = eX
	if !guarded && uint64(i+168)|(m.MemSize.Load()-uint64(i+168+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+168))) = eX
	*(*int64)(unsafe.Add(a, uint64(i+160))) = eX
	*(*int64)(unsafe.Add(a, uint64(i+152))) = eX
	*(*int64)(unsafe.Add(a, uint64(i+144))) = eX
L5:
	m.G0 = bI + 32
	if guarded && uint64(i+168) >= m.MaxMem || !guarded && uint64(i+168)|(m.MemSize.Load()-uint64(i+168+8)) >= 1<<48 {
		panic(oob{})
	}
	azq = *(*int64)(unsafe.Add(a, uint64(i+168)))
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = azq
	if guarded && uint64(i+160) >= m.MaxMem || !guarded && uint64(i+160)|(m.MemSize.Load()-uint64(i+160+8)) >= 1<<48 {
		panic(oob{})
	}
	azr = *(*int64)(unsafe.Add(a, uint64(i+160)))
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = azr
	if guarded && uint64(i+152) >= m.MaxMem || !guarded && uint64(i+152)|(m.MemSize.Load()-uint64(i+152+8)) >= 1<<48 {
		panic(oob{})
	}
	azs = *(*int64)(unsafe.Add(a, uint64(i+152)))
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = azs
	if guarded && uint64(i+144) >= m.MaxMem || !guarded && uint64(i+144)|(m.MemSize.Load()-uint64(i+144+8)) >= 1<<48 {
		panic(oob{})
	}
	azt = *(*int64)(unsafe.Add(a, uint64(i+144)))
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = azt
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+144)) >= 1<<48 {
		panic(oob{})
	}
	azu = *(*int64)(unsafe.Add(a, uint64(i)+136))
	*(*int64)(unsafe.Add(a, uint64(c))) = azu
	goto f
Ly:
	if uint32(D) <= 191 {
		goto d
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(N)&3) - 2 {
	case 0:
		goto L6
	case 1:
		goto L7
	default:
	}
	if F&1 != 0 {
		goto d
	}
	arH = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(arH)
	arI = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(arI)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	arJ = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(arJ)
	if S == 18 {
		goto L8
	}
	rw = 1
L9:
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = rw
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(rw)
	if E&1 != 0 {
		goto Ma
	}
	P8 = 9
Mb:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(P8)
	arK = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(arK)
	goto f
LH:
	if uint32(D) <= 191 {
		goto d
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(N)&3) - 1 {
	case 0:
		goto Mc
	case 1:
		rt = 8
		goto eP
	case 2:
		goto Md
	default:
		ru = 6
	}
Me:
	PX = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(PX)
	ars = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(ars)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = ru
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(ru)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	art = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(art)
	if E&PX != 0 {
		goto Mf
	}
	PY = 6
Mg:
	if F&1 != 0 {
		goto Mh
	}
	PZ = 0
Mi:
	aru = PY | PZ
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aru)
	arv = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(arv)
	goto f
LN:
	if uint32(D) <= 191 {
		goto d
	}
	if d9&N&1 == 0 {
		goto d
	}
	PU = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(PU)
	aro = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aro)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	arp = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(arp)
	if N&3 == PU {
		goto Mj
	}
	rs = 4
Mk:
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = rs
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(rs)
	if F&1 != 0 {
		goto Ml
	}
	PV = 0
Mm:
	if E&1 != 0 {
		goto Mn
	}
	PW = 0
Mo:
	arq = PV | PW
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(arq)
	arr = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(arr)
	goto f
LQ:
	PP = 3
	if base.B2i32(N&PP == PP)&base.B2i32(uint32(D) < 192)&d9 == 0 {
		goto d
	}
	ai = i + 88
	azh = m.G0
	bH = azh - 32
	m.G0 = bH
	arb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	arc = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	ard = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	are = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	arf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	arg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bH+8, l1, cz, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+25)) >= 1<<48 {
		panic(oob{})
	}
	arh = int32(*(*uint8)(unsafe.Add(a, uint64(bH)+24)))
	if arh != 0 {
		goto Mp
	}
	eV = 0
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ai))) = eV
	if !guarded && uint64(i+120)|(m.MemSize.Load()-uint64(i+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+120))) = eV
	*(*int64)(unsafe.Add(a, uint64(i+112))) = eV
	*(*int64)(unsafe.Add(a, uint64(i+104))) = eV
	*(*int64)(unsafe.Add(a, uint64(i+96))) = eV
Mq:
	m.G0 = bH + 32
	if guarded && uint64(i+120) >= m.MaxMem || !guarded && uint64(i+120)|(m.MemSize.Load()-uint64(i+120+8)) >= 1<<48 {
		panic(oob{})
	}
	azj = *(*int64)(unsafe.Add(a, uint64(i+120)))
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = azj
	if guarded && uint64(i+112) >= m.MaxMem || !guarded && uint64(i+112)|(m.MemSize.Load()-uint64(i+112+8)) >= 1<<48 {
		panic(oob{})
	}
	azk = *(*int64)(unsafe.Add(a, uint64(i+112)))
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = azk
	if guarded && uint64(i+104) >= m.MaxMem || !guarded && uint64(i+104)|(m.MemSize.Load()-uint64(i+104+8)) >= 1<<48 {
		panic(oob{})
	}
	azl = *(*int64)(unsafe.Add(a, uint64(i+104)))
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = azl
	if guarded && uint64(i+96) >= m.MaxMem || !guarded && uint64(i+96)|(m.MemSize.Load()-uint64(i+96+8)) >= 1<<48 {
		panic(oob{})
	}
	azm = *(*int64)(unsafe.Add(a, uint64(i+96)))
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = azm
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+96)) >= 1<<48 {
		panic(oob{})
	}
	azn = *(*int64)(unsafe.Add(a, uint64(i)+88))
	*(*int64)(unsafe.Add(a, uint64(c))) = azn
	goto f
LJ:
	if uint32(D) < 192 {
		goto d
	}
	PM = 30
	if N<<(uint(PM)%32)>>(uint(PM)%32) < 0 {
		goto d
	}
	oO = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(oO)
	aq7 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aq7)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aq8 = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aq8)
	if E&oO != 0 {
		goto Mr
	}
	PN = oO
Ms:
	if F&1 != 0 {
		goto Mt
	}
	PO = 0
Mu:
	aq9 = PN | PO
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aq9)
	ara = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(ara)
	XD = 3
	XE = base.I64_extend_i32_u(base.B2i32(S == 95)) | base.I64_extend_i32_u(N)&XD<<(uint(XD)%64)
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XE
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XE)
	goto f
LG:
	if uint32(D) < 192 {
		goto d
	}
	PH = 30
	if N<<(uint(PH)%32)>>(uint(PH)%32) < 0 {
		goto d
	}
	ea = S - 88
	if uint32(ea&255) <= 4 {
		goto Mv
	}
	XA = 3
Mw:
	PI = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(PI)
	PJ = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(PJ)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aq4 = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aq4)
	if F&PI != 0 {
		goto Mx
	}
	PK = PJ
My:
	if E&1 != 0 {
		goto Mz
	}
	PL = 0
MA:
	aq5 = PK | PL
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aq5)
	aq6 = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(aq6)
	XB = 3
	XC = XA | base.I64_extend_i32_u(N)&XB<<(uint(XB)%64)
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XC
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XC)
	goto f
LD:
	if uint32(D) < 192 {
		goto d
	}
	PE = 30
	if N<<(uint(PE)%32)>>(uint(PE)%32) < 0 {
		goto d
	}
	PF = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(PF)
	aq1 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aq1)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aq2 = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aq2)
	if E&PF != 0 {
		goto MB
	}
	PG = 5
MC:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(PG)
	aq3 = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(aq3)
	Xy = 3
	Xz = base.I64_extend_i32_u(base.B2i32(S == 47)) | base.I64_extend_i32_u(N)&Xy<<(uint(Xy)%64)
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Xz
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Xz)
	goto f
LC:
	if uint32(D) < 192 {
		goto d
	}
	PD = 30
	if 0 <= N<<(uint(PD)%32)>>(uint(PD)%32) {
		goto d
	}
	rr = 0
	if OO&1 != 0 {
		ip = rr
		goto aT
	}
	if E&1 == 0 {
		goto L3
	}
	if bE&1 != 0 {
		goto eO
	}
	ip = rr
	goto aT
LA:
	Pz = 30
	if N<<(uint(Pz)%32)>>(uint(Pz)%32) < 0 {
		goto d
	}
	if uint32(D) <= 191 {
		goto d
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aqV = 27
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aqV)
	PA = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(PA)
	aqW = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aqW)
	aqX = w & 15
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(aqX)
	aqY = af<<4 | J
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(aqY)
	if E&PA != 0 {
		goto MD
	}
	PB = 59
ME:
	if F&1 != 0 {
		goto MF
	}
	PC = 0
MG:
	aqZ = PB | PC
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aqZ)
	if N&3 == 1 {
		goto MH
	}
	Xv = 2
MI:
	if S == 21 {
		goto MJ
	}
	Xw = 0
MK:
	Xx = Xv | Xw
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Xx
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Xx)
	aq0 = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+129)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i)+128)) = uint8(aq0)
	goto f
LO:
	if uint32(D) < 192 {
		goto d
	}
	oN = N & 3
	if oN == 0 {
		goto d
	}
	Pw = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Pw)
	aqR = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aqR)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aqS = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aqS)
	if E&Pw != 0 {
		goto ML
	}
	Px = 6
MM:
	if F&1 != 0 {
		goto MN
	}
	Py = 0
MO:
	aqT = Px | Py
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aqT)
	aqU = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(aqU)
	if oN == 2 {
		goto MP
	}
	Xu = 5
MQ:
	if oN == 1 {
		goto MR
	}
	rq = Xu
MS:
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = rq
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(rq)
	goto f
LI:
	if uint32(D) < 192 {
		goto d
	}
	Ps = 3
	oM = N & Ps
	if oM == Ps {
		goto d
	}
	Pt = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Pt)
	aqN = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aqN)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aqO = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aqO)
	if E&Pt != 0 {
		goto MT
	}
	Pu = 6
MU:
	if F&1 != 0 {
		goto MV
	}
	Pv = 0
MW:
	aqP = Pu | Pv
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aqP)
	aqQ = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(aqQ)
	if oM == 1 {
		goto MX
	}
	Xt = 1
MY:
	if oM != 0 {
		goto MZ
	}
	rp = 0
M0:
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = rp
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(rp)
	goto f
LM:
	if uint32(D) < 192 {
		goto d
	}
	Po = 30
	if N<<(uint(Po)%32)>>(uint(Po)%32) < 0 {
		goto d
	}
	Pp = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Pp)
	aqJ = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aqJ)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aqK = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aqK)
	if E&Pp != 0 {
		goto M1
	}
	Pq = 8
M2:
	if F&1 != 0 {
		goto M3
	}
	Pr = 0
M4:
	aqL = Pq | Pr
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aqL)
	aqM = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(aqM)
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Y&255 | base.I64_extend_i32_u(N)&3<<8
	goto f
LL:
	if uint32(D) < 192 {
		goto d
	}
	Pj = 30
	if N<<(uint(Pj)%32)>>(uint(Pj)%32) < 0 {
		goto d
	}
	Pk = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Pk)
	aqF = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aqF)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aqG = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aqG)
	Pl = E & Pk
	if Pl != 0 {
		goto M5
	}
	Pm = 3
M6:
	if F&1 != 0 {
		goto M7
	}
	Pn = 0
M8:
	aqH = Pm | Pn
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aqH)
	aqI = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(aqI)
	Xq = 3
	if Pl != 0 {
		goto M9
	}
	Xr = 7
Na:
	Xs = base.I64_extend_i32_u(N)&Xq<<(uint(Xq)%64) | Xr&Y<<4
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Xs
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Xs)
	goto f
LF:
	if uint32(D) < 192 {
		goto d
	}
	Pf = 30
	if N<<(uint(Pf)%32)>>(uint(Pf)%32) < 0 {
		goto d
	}
	Pg = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Pg)
	aqB = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aqB)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aqC = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aqC)
	Xo = 3
	Xp = base.I64_extend_i32_u(N) & Xo << (uint(Xo) % 64)
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Xp
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Xp)
	if E&Pg != 0 {
		goto Nb
	}
	Ph = 2
Nc:
	if F&1 != 0 {
		goto Nd
	}
	Pi = 0
Ne:
	aqD = Ph | Pi
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aqD)
	aqE = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(aqE)
	goto f
LE:
	if uint32(D) < 192 {
		goto d
	}
	Pb = 30
	if N<<(uint(Pb)%32)>>(uint(Pb)%32) < 0 {
		goto d
	}
	Pc = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Pc)
	aqx = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(aqx)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	aqy = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(aqy)
	Xm = 3
	Xn = base.I64_extend_i32_u(N) & Xm << (uint(Xm) % 64)
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Xn
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Xn)
	if E&Pc != 0 {
		goto Nf
	}
	Pd = 11
Ng:
	if F&1 != 0 {
		goto Nh
	}
	Pe = 0
Ni:
	aqz = Pd | Pe
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(aqz)
	aqA = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(aqA)
	goto f
LP:
	if 191 < uint32(D) {
		goto d
	}
	if N&3 != 1 {
		goto d
	}
	O6 = 1
	if (F^O6|base.B2i32(cm != 0))&O6 == 0 {
		goto d
	}
	ah = i + 48
	ay9 = m.G0
	bG = ay9 - 32
	m.G0 = bG
	aqj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	aqk = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	aql = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	aqm = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	aqn = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	aqo = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bG+8, l1, cz, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bG) >= m.MaxMem || !guarded && uint64(bG)|(m.MemSize.Load()-uint64(bG+25)) >= 1<<48 {
		panic(oob{})
	}
	aqp = int32(*(*uint8)(unsafe.Add(a, uint64(bG)+24)))
	if aqp != 0 {
		goto Nj
	}
	eU = 0
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ah))) = eU
	if !guarded && uint64(i+80)|(m.MemSize.Load()-uint64(i+80+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+80))) = eU
	*(*int64)(unsafe.Add(a, uint64(i+72))) = eU
	*(*int64)(unsafe.Add(a, uint64(i+64))) = eU
	*(*int64)(unsafe.Add(a, uint64(i+56))) = eU
Nk:
	m.G0 = bG + 32
	if guarded && uint64(i+80) >= m.MaxMem || !guarded && uint64(i+80)|(m.MemSize.Load()-uint64(i+80+8)) >= 1<<48 {
		panic(oob{})
	}
	azb = *(*int64)(unsafe.Add(a, uint64(i+80)))
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = azb
	if guarded && uint64(i+72) >= m.MaxMem || !guarded && uint64(i+72)|(m.MemSize.Load()-uint64(i+72+8)) >= 1<<48 {
		panic(oob{})
	}
	azc = *(*int64)(unsafe.Add(a, uint64(i+72)))
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = azc
	if guarded && uint64(i - -64) >= m.MaxMem || !guarded && uint64(i - -64)|(m.MemSize.Load()-uint64(i - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	azd = *(*int64)(unsafe.Add(a, uint64(i - -64)))
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = azd
	if guarded && uint64(i+56) >= m.MaxMem || !guarded && uint64(i+56)|(m.MemSize.Load()-uint64(i+56+8)) >= 1<<48 {
		panic(oob{})
	}
	aze = *(*int64)(unsafe.Add(a, uint64(i+56)))
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = aze
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+56)) >= 1<<48 {
		panic(oob{})
	}
	azf = *(*int64)(unsafe.Add(a, uint64(i)+48))
	*(*int64)(unsafe.Add(a, uint64(c))) = azf
	goto f
LB:
	if 191 < uint32(D) {
		goto d
	}
	O1 = 30
	if N<<(uint(O1)%32)>>(uint(O1)%32) < 0 {
		goto d
	}
	Xl = 8
	ag = i + Xl
	ay2 = m.G0
	bF = ay2 - 32
	m.G0 = bF
	ap5 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ap6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	ap7 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ap8 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	ap9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	aqa = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bF+Xl, l1, cz, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+25)) >= 1<<48 {
		panic(oob{})
	}
	aqb = int32(*(*uint8)(unsafe.Add(a, uint64(bF)+24)))
	if aqb != 0 {
		goto Nl
	}
	eT = 0
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ag))) = eT
	if !guarded && uint64(i+40)|(m.MemSize.Load()-uint64(i+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+40))) = eT
	*(*int64)(unsafe.Add(a, uint64(i+32))) = eT
	*(*int64)(unsafe.Add(a, uint64(i+24))) = eT
	*(*int64)(unsafe.Add(a, uint64(i+16))) = eT
Nm:
	m.G0 = bF + 32
	if guarded && uint64(i+40) >= m.MaxMem || !guarded && uint64(i+40)|(m.MemSize.Load()-uint64(i+40+8)) >= 1<<48 {
		panic(oob{})
	}
	ay4 = *(*int64)(unsafe.Add(a, uint64(i+40)))
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = ay4
	if guarded && uint64(i+32) >= m.MaxMem || !guarded && uint64(i+32)|(m.MemSize.Load()-uint64(i+32+8)) >= 1<<48 {
		panic(oob{})
	}
	ay5 = *(*int64)(unsafe.Add(a, uint64(i+32)))
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = ay5
	if guarded && uint64(i+24) >= m.MaxMem || !guarded && uint64(i+24)|(m.MemSize.Load()-uint64(i+24+8)) >= 1<<48 {
		panic(oob{})
	}
	ay6 = *(*int64)(unsafe.Add(a, uint64(i+24)))
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = ay6
	if guarded && uint64(i+16) >= m.MaxMem || !guarded && uint64(i+16)|(m.MemSize.Load()-uint64(i+16+8)) >= 1<<48 {
		panic(oob{})
	}
	ay7 = *(*int64)(unsafe.Add(a, uint64(i+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = ay7
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+16)) >= 1<<48 {
		panic(oob{})
	}
	ay8 = *(*int64)(unsafe.Add(a, uint64(i)+8))
	*(*int64)(unsafe.Add(a, uint64(c))) = ay8
	goto f
Nl:
	aqc = int32(*(*uint8)(unsafe.Add(a, uint64(bF)+17)))
	aqd = int32(*(*uint8)(unsafe.Add(a, uint64(bF)+16)))
	ay3 = *(*int64)(unsafe.Add(a, uint64(bF)+8))
	O2 = 0
	*(*uint8)(unsafe.Add(a, uint64(bF))) = uint8(O2)
	aqe = 1
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ag)+32)) = uint8(aqe)
	*(*uint8)(unsafe.Add(a, uint64(ag)+24)) = uint8(O2)
	*(*int64)(unsafe.Add(a, uint64(ag)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(ag)+8)) = ay3
	*(*uint16)(unsafe.Add(a, uint64(ag)+6)) = uint16(f)
	aqf = aqc | 128
	*(*uint8)(unsafe.Add(a, uint64(ag)+5)) = uint8(aqf)
	*(*uint8)(unsafe.Add(a, uint64(ag)+4)) = uint8(ap8)
	*(*uint8)(unsafe.Add(a, uint64(ag)+2)) = uint8(aqd)
	aqg = 26
	*(*uint8)(unsafe.Add(a, uint64(ag))) = uint8(aqg)
	if ap7&1 != 0 {
		goto Nn
	}
	O3 = aqa & int32(uint32(ap9&4)>>2)
	O4 = 0
No:
	aqh = O4 | d8
	*(*uint8)(unsafe.Add(a, uint64(ag)+3)) = uint8(aqh)
	O5 = 3
	aqi = int32(uint32(ap5)>>(uint(O5)%32))&7 | O3<<(uint(O5)%32)
	*(*uint8)(unsafe.Add(a, uint64(ag)+1)) = uint8(aqi)
	goto Nm
Nn:
	O3 = ap6 & 1
	O4 = 128
	goto No
Nj:
	aqq = int32(*(*uint8)(unsafe.Add(a, uint64(bG)+17)))
	aqr = int32(*(*uint8)(unsafe.Add(a, uint64(bG)+16)))
	aza = *(*int64)(unsafe.Add(a, uint64(bG)+8))
	O7 = 0
	*(*uint8)(unsafe.Add(a, uint64(bG))) = uint8(O7)
	aqs = 1
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ah)+32)) = uint8(aqs)
	*(*uint8)(unsafe.Add(a, uint64(ah)+24)) = uint8(O7)
	*(*int64)(unsafe.Add(a, uint64(ah)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(ah)+8)) = aza
	*(*uint16)(unsafe.Add(a, uint64(ah)+6)) = uint16(f)
	aqt = aqq | 128
	*(*uint8)(unsafe.Add(a, uint64(ah)+5)) = uint8(aqt)
	*(*uint8)(unsafe.Add(a, uint64(ah)+4)) = uint8(aqm)
	*(*uint8)(unsafe.Add(a, uint64(ah)+2)) = uint8(aqr)
	aqu = 26
	*(*uint8)(unsafe.Add(a, uint64(ah))) = uint8(aqu)
	if aql&1 != 0 {
		goto Np
	}
	O8 = aqo & int32(uint32(aqn&4)>>2)
	O9 = 0
Nq:
	aqv = O9 | d8
	*(*uint8)(unsafe.Add(a, uint64(ah)+3)) = uint8(aqv)
	Pa = 3
	aqw = int32(uint32(aqj)>>(uint(Pa)%32))&7 | O8<<(uint(Pa)%32)
	*(*uint8)(unsafe.Add(a, uint64(ah)+1)) = uint8(aqw)
	goto Nk
Np:
	O8 = aqk & 1
	O9 = 128
	goto Nq
Nf:
	Pd = -117
	goto Ng
Nh:
	Pe = 64
	goto Ni
Nb:
	Ph = -126
	goto Nc
Nd:
	Pi = 64
	goto Ne
M5:
	Pm = -125
	goto M6
M7:
	Pn = 64
	goto M8
M9:
	Xr = 31
	goto Na
M1:
	Pq = -120
	goto M2
M3:
	Pr = 64
	goto M4
MT:
	Pu = -122
	goto MU
MV:
	Pv = 64
	goto MW
MX:
	Xt = 2
	goto MY
MZ:
	rp = Xt
	goto M0
ML:
	Px = -122
	goto MM
MN:
	Py = 64
	goto MO
MP:
	Xu = 3
	goto MQ
MR:
	rq = 4
	goto MS
MD:
	PB = -69
	goto ME
MF:
	PC = 64
	goto MG
MH:
	Xv = 3
	goto MI
MJ:
	Xw = 4
	goto MK
MB:
	PG = -123
	goto MC
Mv:
	if guarded && uint64(base.I64_extend_i32_u(ea)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ea)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ea)&255<<3+int64(_consts[20]))) >= 1<<48 {
		panic(oob{})
	}
	azg = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ea)&255<<3)+uint64(_consts[21])))
	XA = azg
	goto Mw
Mx:
	PK = 64
	goto My
Mz:
	PL = -128
	goto MA
Mr:
	PN = -127
	goto Ms
Mt:
	PO = 64
	goto Mu
Mp:
	ari = int32(*(*uint8)(unsafe.Add(a, uint64(bH)+17)))
	arj = int32(*(*uint8)(unsafe.Add(a, uint64(bH)+16)))
	azi = *(*int64)(unsafe.Add(a, uint64(bH)+8))
	PQ = 0
	*(*uint8)(unsafe.Add(a, uint64(bH))) = uint8(PQ)
	ark = 1
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ai)+32)) = uint8(ark)
	*(*uint8)(unsafe.Add(a, uint64(ai)+24)) = uint8(PQ)
	*(*int64)(unsafe.Add(a, uint64(ai)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(ai)+8)) = azi
	*(*uint16)(unsafe.Add(a, uint64(ai)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(ai)+5)) = uint8(ari)
	*(*uint8)(unsafe.Add(a, uint64(ai)+4)) = uint8(are)
	if ard&1 != 0 {
		goto Nr
	}
	PR = arg & int32(uint32(arf&4)>>2)
	PS = 0
Ns:
	arl = PS | d8
	*(*uint8)(unsafe.Add(a, uint64(ai)+3)) = uint8(arl)
	*(*uint8)(unsafe.Add(a, uint64(ai)+2)) = uint8(arj)
	arm = 25
	*(*uint8)(unsafe.Add(a, uint64(ai))) = uint8(arm)
	PT = 3
	arn = int32(uint32(arb)>>(uint(PT)%32))&7 | PR<<(uint(PT)%32)
	*(*uint8)(unsafe.Add(a, uint64(ai)+1)) = uint8(arn)
	goto Mq
Nr:
	PR = arc & 1
	PS = 128
	goto Ns
Mj:
	rs = 12
	goto Mk
Ml:
	PV = 64
	goto Mm
Mn:
	PW = -128
	goto Mo
Nt:
	P0 = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(P0)
	arw = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(arw)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = rt
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(rt)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	arx = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(arx)
	if E&P0 != 0 {
		goto Nu
	}
	P1 = 6
Nv:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(P1)
	ary = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(ary)
	goto f
Mc:
	ru = 7
	goto Me
eP:
	if F&1 == 0 {
		goto Nt
	}
	eW = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = eW
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = eW
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = eW
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = eW
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = eW
	goto f
Md:
	rt = 9
	goto eP
Mf:
	PY = -122
	goto Mg
Mh:
	PZ = 64
	goto Mi
Nu:
	P1 = -122
	goto Nv
L7:
	if base.B2i32(S == 18)&d9 == 0 {
		goto d
	}
	XF = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XF
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	P4 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(P4)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	arE = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(arE)
	if !guarded && uint64(b+1728)|(m.MemSize.Load()-uint64(b+1728+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = XF
	P5 = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(P5)
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(P4)
	if E&P5 != 0 {
		goto Nw
	}
	P6 = 10
Nx:
	if F&1 != 0 {
		goto Ny
	}
	P7 = 0
Nz:
	arF = P6 | P7
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(arF)
	arG = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(arG)
	goto f
L6:
	if d9&1 == 0 {
		goto d
	}
	arz = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(arz)
	arA = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(arA)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	arB = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(arB)
	if S == 18 {
		goto NA
	}
	rv = 2
NB:
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = rv
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(rv)
	if E&1 != 0 {
		goto NC
	}
	P2 = 10
ND:
	if F&1 != 0 {
		goto NE
	}
	P3 = 0
NF:
	arC = P2 | P3
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(arC)
	arD = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(arD)
	goto f
NA:
	rv = 1
	goto NB
NC:
	P2 = -118
	goto ND
NE:
	P3 = 64
	goto NF
Nw:
	P6 = -118
	goto Nx
Ny:
	P7 = 64
	goto Nz
L8:
	rw = 2
	goto L9
Ma:
	P8 = -119
	goto Mb
L4:
	arS = int32(*(*uint8)(unsafe.Add(a, uint64(bI)+17)))
	arT = int32(*(*uint8)(unsafe.Add(a, uint64(bI)+16)))
	azp = *(*int64)(unsafe.Add(a, uint64(bI)+8))
	Qa = 0
	*(*uint8)(unsafe.Add(a, uint64(bI))) = uint8(Qa)
	arU = 1
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aj)+32)) = uint8(arU)
	*(*uint8)(unsafe.Add(a, uint64(aj)+24)) = uint8(Qa)
	*(*int64)(unsafe.Add(a, uint64(aj)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(aj)+8)) = azp
	*(*uint16)(unsafe.Add(a, uint64(aj)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(aj)+5)) = uint8(arS)
	*(*uint8)(unsafe.Add(a, uint64(aj)+4)) = uint8(arO)
	*(*uint8)(unsafe.Add(a, uint64(aj)+2)) = uint8(arT)
	arV = 26
	*(*uint8)(unsafe.Add(a, uint64(aj))) = uint8(arV)
	if arN&1 != 0 {
		goto NG
	}
	Qb = arQ & int32(uint32(arP&4)>>2)
	Qc = 0
NH:
	Qd = Qc | 8
	if base.B2i32(S == 23)&1 != 0 {
		goto NI
	}
	Qe = Qd
NJ:
	*(*uint8)(unsafe.Add(a, uint64(aj)+3)) = uint8(Qe)
	Qf = 3
	arW = int32(uint32(arL)>>(uint(Qf)%32))&7 | Qb<<(uint(Qf)%32)
	*(*uint8)(unsafe.Add(a, uint64(aj)+1)) = uint8(arW)
	goto L5
NG:
	Qb = arM & 1
	Qc = 128
	goto NH
NI:
	Qe = Qd | 64
	goto NJ
LZ:
	Qh = -124
	goto L0
L1:
	XG = 8
	goto L2
LR:
	Ql = 64
	goto LS
LT:
	Qm = -128
	goto LU
LV:
	XI = 8
	goto LW
LX:
	XJ = 5
	goto LY
Lr:
	eY = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = eY
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = eY
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = eY
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = eY
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = eY
	goto f
Lx:
	if 191 < uint32(D) {
		goto d
	}
	if (F^-1|base.B2i32(cm != 0))&cf&1 == 0 {
		goto d
	}
	ak = i + 176
	azv = m.G0
	bJ = azv - 32
	m.G0 = bJ
	ask = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	asl = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	asm = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	asn = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	aso = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	asp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bJ+8, l1, cz, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+25)) >= 1<<48 {
		panic(oob{})
	}
	asq = int32(*(*uint8)(unsafe.Add(a, uint64(bJ)+24)))
	if asq != 0 {
		goto NK
	}
	eZ = 0
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ak))) = eZ
	if !guarded && uint64(i+208)|(m.MemSize.Load()-uint64(i+208+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+208))) = eZ
	*(*int64)(unsafe.Add(a, uint64(i+200))) = eZ
	*(*int64)(unsafe.Add(a, uint64(i+192))) = eZ
	*(*int64)(unsafe.Add(a, uint64(i+184))) = eZ
NL:
	m.G0 = bJ + 32
	if guarded && uint64(i+208) >= m.MaxMem || !guarded && uint64(i+208)|(m.MemSize.Load()-uint64(i+208+8)) >= 1<<48 {
		panic(oob{})
	}
	azx = *(*int64)(unsafe.Add(a, uint64(i+208)))
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = azx
	if guarded && uint64(i+200) >= m.MaxMem || !guarded && uint64(i+200)|(m.MemSize.Load()-uint64(i+200+8)) >= 1<<48 {
		panic(oob{})
	}
	azy = *(*int64)(unsafe.Add(a, uint64(i+200)))
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = azy
	if guarded && uint64(i+192) >= m.MaxMem || !guarded && uint64(i+192)|(m.MemSize.Load()-uint64(i+192+8)) >= 1<<48 {
		panic(oob{})
	}
	azz = *(*int64)(unsafe.Add(a, uint64(i+192)))
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = azz
	if guarded && uint64(i+184) >= m.MaxMem || !guarded && uint64(i+184)|(m.MemSize.Load()-uint64(i+184+8)) >= 1<<48 {
		panic(oob{})
	}
	azA = *(*int64)(unsafe.Add(a, uint64(i+184)))
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = azA
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+184)) >= 1<<48 {
		panic(oob{})
	}
	azB = *(*int64)(unsafe.Add(a, uint64(i)+176))
	*(*int64)(unsafe.Add(a, uint64(c))) = azB
	goto f
Lw:
	if base.B2i32(191 < uint32(D))&cf == 0 {
		goto d
	}
	XN = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XN
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	Qv = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Qv)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	ash = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(ash)
	if !guarded && uint64(b+1728)|(m.MemSize.Load()-uint64(b+1728+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = XN
	Qw = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Qw)
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(Qv)
	if E&Qw != 0 {
		goto NM
	}
	Qx = 12
NN:
	if F&1 != 0 {
		goto NO
	}
	Qy = 0
NP:
	asi = Qx | Qy
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(asi)
	asj = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asj)
	goto f
Lv:
	if E&(bE^-1)&base.B2i32(191 < uint32(D))&F == 0 {
		goto d
	}
	if cm == 0 {
		goto d
	}
	XM = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XM
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	Qu = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Qu)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	asd = 207
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(asd)
	ase = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(ase)
	if !guarded && uint64(b+1728)|(m.MemSize.Load()-uint64(b+1728+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = XM
	asf = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(asf)
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(Qu)
	asg = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asg)
	goto f
Ls:
	if uint32(D) < 192 {
		goto d
	}
	if E&1 == 0 {
		goto d
	}
	if bE&1 != 0 {
		goto d
	}
	Qr = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Qr)
	Qs = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(Qs)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Qs)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	asb = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(asb)
	if F&Qr != 0 {
		goto NQ
	}
	Qt = -111
NR:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(Qt)
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = base.I64_extend_i32_u(S) & 1 << 8
	asc = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asc)
	goto f
Lu:
	if E&1 != 0 {
		goto d
	}
	if uint32(D) < 192 {
		goto d
	}
	Qq = 1
	if (cf^Qq)&Qq != 0 {
		goto d
	}
	ar6 = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(ar6)
	ar7 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(ar7)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	ar8 = 31
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(ar8)
	ar9 = 57
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(ar9)
	asa = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asa)
	XL = base.I64_extend_i32_u(S-19) & 255 << 4
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XL
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XL)
	goto f
Lt:
	if uint32(D) < 192 {
		goto d
	}
	if E&1 == 0 {
		goto d
	}
	if bE&1 != 0 {
		goto d
	}
	Qn = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(Qn)
	ar3 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(ar3)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	Qo = S - 13
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Qo)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	ar4 = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(ar4)
	if F&Qn != 0 {
		goto NS
	}
	Qp = -116
NT:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(Qp)
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = base.I64_extend_i32_u(Qo) & 255
	ar5 = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(ar5)
	goto f
NS:
	Qp = -52
	goto NT
NQ:
	Qt = -47
	goto NR
NM:
	Qx = -116
	goto NN
NO:
	Qy = 64
	goto NP
NK:
	asr = int32(*(*uint8)(unsafe.Add(a, uint64(bJ)+17)))
	ass = int32(*(*uint8)(unsafe.Add(a, uint64(bJ)+16)))
	azw = *(*int64)(unsafe.Add(a, uint64(bJ)+8))
	Qz = 0
	*(*uint8)(unsafe.Add(a, uint64(bJ))) = uint8(Qz)
	ast = 1
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak)+32)) = uint8(ast)
	*(*uint8)(unsafe.Add(a, uint64(ak)+24)) = uint8(Qz)
	*(*int64)(unsafe.Add(a, uint64(ak)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(ak)+8)) = azw
	*(*uint16)(unsafe.Add(a, uint64(ak)+6)) = uint16(f)
	asu = asr | 128
	*(*uint8)(unsafe.Add(a, uint64(ak)+5)) = uint8(asu)
	*(*uint8)(unsafe.Add(a, uint64(ak)+4)) = uint8(asn)
	if asm&1 != 0 {
		goto NU
	}
	QA = asp & int32(uint32(aso&4)>>2)
	QB = 0
NV:
	asv = QB | d8
	*(*uint8)(unsafe.Add(a, uint64(ak)+3)) = uint8(asv)
	*(*uint8)(unsafe.Add(a, uint64(ak)+2)) = uint8(ass)
	asw = 25
	*(*uint8)(unsafe.Add(a, uint64(ak))) = uint8(asw)
	QC = 3
	asx = int32(uint32(ask)>>(uint(QC)%32))&7 | QA<<(uint(QC)%32)
	*(*uint8)(unsafe.Add(a, uint64(ak)+1)) = uint8(asx)
	goto NL
NU:
	QA = asl & 1
	QB = 128
	goto NV
Ld:
	e0 = 0
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = e0
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = e0
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = e0
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = e0
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = e0
	goto f
NW:
	XZ = Y & 1
	if uint32(D) <= 191 {
		goto NX
	}
	atr = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(atr)
	ats = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(ats)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	X0 = XZ | 64
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = X0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(X0)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	att = 205
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(att)
	atu = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(atu)
	atv = w&15*4352 | J
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(atv)
	goto f
Lk:
	if base.B2i32(191 < uint32(D))&cf == 0 {
		goto d
	}
	ata = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(ata)
	atb = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(atb)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	if S == 13 {
		goto NY
	}
	rz = e1
NZ:
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = rz
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(rz)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	atc = 57
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(atc)
	if E&1 != 0 {
		goto N0
	}
	QS = 30
N1:
	if F&1 != 0 {
		goto N2
	}
	QT = 0
N3:
	atd = QS | QT
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(atd)
	ate = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(ate)
	goto f
Lj:
	if (F|(cf^-1|base.B2i32(uint32(D) < 192)))&1 != 0 {
		goto d
	}
	QQ = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(QQ)
	as7 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(as7)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	as8 = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(as8)
	if E&QQ != 0 {
		goto N4
	}
	QR = 7
N5:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(QR)
	as9 = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(as9)
	XY = base.I64_extend_i32_u(S<<4&16) | Y&15 | 32
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XY
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XY)
	goto f
Li:
	if base.B2i32(191 < uint32(D))&cf == 0 {
		goto d
	}
	QN = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(QN)
	as3 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(as3)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	as4 = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(as4)
	if E&QN != 0 {
		goto N6
	}
	QO = 7
N7:
	if F&1 != 0 {
		goto N8
	}
	QP = 0
N9:
	as5 = QO | QP
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(as5)
	as6 = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(as6)
	XX = base.I64_extend_i32_u(S<<4&16) | Y&15
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XX
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XX)
	goto f
Lo:
	if (F|(cf^-1|base.B2i32(uint32(D) < 192)))&1 != 0 {
		goto d
	}
	QL = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(QL)
	as0 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(as0)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = e1
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	as1 = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(as1)
	if E&QL != 0 {
		goto Oa
	}
	QM = 18
Ob:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(QM)
	as2 = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(as2)
	goto f
Ll:
	if (F|(cf^-1|base.B2i32(uint32(D) < 192)))&1 != 0 {
		goto d
	}
	QJ = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(QJ)
	asX = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(asX)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	asY = 57
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(asY)
	XW = Y&3 | 32
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XW
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XW)
	if E&QJ != 0 {
		goto Oc
	}
	QK = 38
Od:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(QK)
	asZ = w&15<<8 | J
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asZ)
	goto f
Ln:
	if F&(bE^-1)&1 == 0 {
		goto d
	}
	if base.B2i32(S == 25)|base.B2i32(cm != 0) != 0 {
		goto NW
	}
	goto d
Lm:
	if E&(bE^-1)&base.B2i32(191 < uint32(D))&F == 0 {
		goto d
	}
	if base.B2i32(S == 24)|base.B2i32(cm != 0) == 0 {
		goto d
	}
	asS = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(asS)
	asT = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(asT)
	XV = 0
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = XV
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	asU = 205
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(asU)
	asV = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(asV)
	if Y&1 == XV {
		goto Oe
	}
	rx = 288
Of:
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = rx
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(rx)
	asW = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asW)
	goto f
Lh:
	if E&(bE^-1)&base.B2i32(191 < uint32(D))&F == 0 {
		goto d
	}
	if base.B2i32(S == 6)|base.B2i32(cm != 0) == 0 {
		goto d
	}
	asN = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(asN)
	asO = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(asO)
	XR = 0
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = XR
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	asP = 205
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(asP)
	asQ = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(asQ)
	asR = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asR)
	if Y&8 == XR {
		goto Og
	}
	XS = 4
Oh:
	if Y&128 == 0 {
		goto Oi
	}
	XT = 64
Oj:
	XU = XS | XT
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XU
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XU)
	goto f
Le:
	if bE&E&base.B2i32(191 < uint32(D))&F == 0 {
		goto d
	}
	if cm == 0 {
		goto d
	}
	asI = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(asI)
	asJ = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(asJ)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = e1
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	asK = 206
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(asK)
	asL = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(asL)
	asM = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asM)
	goto f
Lp:
	if uint32(D) < 192 {
		goto d
	}
	if E&1 == 0 {
		goto d
	}
	if bE&1 != 0 {
		goto d
	}
	QH = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(QH)
	asF = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(asF)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	asG = 57
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(asG)
	if F&QH != 0 {
		goto Ok
	}
	QI = -97
Ol:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(QI)
	asH = w&15 | (af<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asH)
	XP = 4
	XQ = base.I64_extend_i32_u(S-73)&255<<(uint(XP)%64) | int64(uint64(e1)>>(uint(XP)%64))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XQ
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XQ)
	goto f
Lg:
	if uint32(D) < 192 {
		goto d
	}
	if E&1 == 0 {
		goto d
	}
	if bE&1 != 0 {
		goto d
	}
	QF = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(QF)
	asC = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(asC)
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	XO = Y & 15
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = XO
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(XO)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	asD = 72
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(asD)
	if F&QF != 0 {
		goto Om
	}
	QG = -112
On:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(QG)
	asE = w&15 | (w<<12 | J<<8)
	*(*uint16)(unsafe.Add(a, uint64(c)+1)) = uint16(asE)
	goto f
Lf:
	if uint32(D) < 192 {
		goto d
	}
	if E&1 == 0 {
		goto d
	}
	if bE&1 != 0 {
		goto d
	}
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = e1
	*(*uint16)(unsafe.Add(a, uint64(c)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(c)+5)) = uint8(Y)
	*(*uint8)(unsafe.Add(a, uint64(c)+4)) = uint8(H)
	*(*uint8)(unsafe.Add(a, uint64(c)+2)) = uint8(J)
	asy = 27
	*(*uint8)(unsafe.Add(a, uint64(c))) = uint8(asy)
	QD = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+32)) = uint8(QD)
	asz = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+24)) = uint8(asz)
	asA = w & 15
	*(*uint8)(unsafe.Add(a, uint64(c)+1)) = uint8(asA)
	if F&QD != 0 {
		goto Oo
	}
	QE = -94
Op:
	*(*uint8)(unsafe.Add(a, uint64(c)+3)) = uint8(QE)
	asB = 0
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+217)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i)+216)) = uint8(asB)
	goto f
Oo:
	QE = -30
	goto Op
Om:
	QG = -48
	goto On
Ok:
	QI = -33
	goto Ol
Og:
	XS = Y & 3
	goto Oh
Oi:
	XT = Y & 48
	goto Oj
Oe:
	rx = 274
	goto Of
Oc:
	QK = -90
	goto Od
Oa:
	QM = -110
	goto Ob
N6:
	QO = -121
	goto N7
N8:
	QP = 64
	goto N9
N4:
	QR = -121
	goto N5
NY:
	ry = 63
	rz = Y<<60>>(uint(ry)%64)&192 | (Y<<61>>(uint(ry)%64)&48 | (Y<<62>>(uint(ry)%64)&12 | (0-Y&1)&3))
	goto NZ
N0:
	QS = -98
	goto N1
N2:
	QT = 64
	goto N3
NX:
	al = i + 224
	azC = m.G0
	bK = azC - 32
	m.G0 = bK
	atf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	atg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	ath = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	ati = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	atj = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	atk = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	m.StepsLeft = q - 1
	Fn17806(m, bK+8, l1, cz, 0)
	a = m.M
	q = m.StepsLeft
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+25)) >= 1<<48 {
		panic(oob{})
	}
	atl = int32(*(*uint8)(unsafe.Add(a, uint64(bK)+24)))
	if atl != 0 {
		goto Oq
	}
	e2 = 0
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(al))) = e2
	if !guarded && uint64(i+256)|(m.MemSize.Load()-uint64(i+256+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+256))) = e2
	*(*int64)(unsafe.Add(a, uint64(i+248))) = e2
	*(*int64)(unsafe.Add(a, uint64(i+240))) = e2
	*(*int64)(unsafe.Add(a, uint64(i+232))) = e2
Or:
	m.G0 = bK + 32
	if guarded && uint64(i+256) >= m.MaxMem || !guarded && uint64(i+256)|(m.MemSize.Load()-uint64(i+256+8)) >= 1<<48 {
		panic(oob{})
	}
	azE = *(*int64)(unsafe.Add(a, uint64(i+256)))
	if !guarded && uint64(b+1744)|(m.MemSize.Load()-uint64(b+1744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1744))) = azE
	if guarded && uint64(i+248) >= m.MaxMem || !guarded && uint64(i+248)|(m.MemSize.Load()-uint64(i+248+8)) >= 1<<48 {
		panic(oob{})
	}
	azF = *(*int64)(unsafe.Add(a, uint64(i+248)))
	*(*int64)(unsafe.Add(a, uint64(b+1736))) = azF
	if guarded && uint64(i+240) >= m.MaxMem || !guarded && uint64(i+240)|(m.MemSize.Load()-uint64(i+240+8)) >= 1<<48 {
		panic(oob{})
	}
	azG = *(*int64)(unsafe.Add(a, uint64(i+240)))
	*(*int64)(unsafe.Add(a, uint64(b+1728))) = azG
	if guarded && uint64(i+232) >= m.MaxMem || !guarded && uint64(i+232)|(m.MemSize.Load()-uint64(i+232+8)) >= 1<<48 {
		panic(oob{})
	}
	azH = *(*int64)(unsafe.Add(a, uint64(i+232)))
	*(*int64)(unsafe.Add(a, uint64(b+1720))) = azH
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+232)) >= 1<<48 {
		panic(oob{})
	}
	azI = *(*int64)(unsafe.Add(a, uint64(i)+224))
	*(*int64)(unsafe.Add(a, uint64(c))) = azI
	goto f
Oq:
	atm = int32(*(*uint8)(unsafe.Add(a, uint64(bK)+17)))
	atn = int32(*(*uint8)(unsafe.Add(a, uint64(bK)+16)))
	azD = *(*int64)(unsafe.Add(a, uint64(bK)+8))
	QU = 0
	*(*uint8)(unsafe.Add(a, uint64(bK))) = uint8(QU)
	ato = 1
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al)+32)) = uint8(ato)
	*(*uint8)(unsafe.Add(a, uint64(al)+24)) = uint8(QU)
	*(*int64)(unsafe.Add(a, uint64(al)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(al)+8)) = azD
	*(*uint16)(unsafe.Add(a, uint64(al)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(al)+5)) = uint8(atm)
	*(*uint8)(unsafe.Add(a, uint64(al)+4)) = uint8(ati)
	*(*uint8)(unsafe.Add(a, uint64(al)+2)) = uint8(atn)
	atp = 26
	*(*uint8)(unsafe.Add(a, uint64(al))) = uint8(atp)
	if ath&1 != 0 {
		goto Os
	}
	QV = atk & int32(uint32(atj&4)>>2)
	QW = 0
Ot:
	QX = QW | 16
	if base.I32_wrap_i64(XZ)&1 != 0 {
		goto Ou
	}
	QY = QX
Ov:
	*(*uint8)(unsafe.Add(a, uint64(al)+3)) = uint8(QY)
	QZ = 3
	atq = int32(uint32(atf)>>(uint(QZ)%32))&7 | QV<<(uint(QZ)%32)
	*(*uint8)(unsafe.Add(a, uint64(al)+1)) = uint8(atq)
	goto Or
Os:
	QV = atg & 1
	QW = 128
	goto Ot
Ou:
	QY = QX | 64
	goto Ov
jx:
	azJ = *(*int64)(unsafe.Add(a, uint64(b)+1712))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = azJ
	azK = *(*int64)(unsafe.Add(a, uint64(b+1736)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = azK
	azL = *(*int64)(unsafe.Add(a, uint64(b+1728)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = azL
	azM = *(*int64)(unsafe.Add(a, uint64(b+1720)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = azM
	goto b
Ow:
	aty = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+50)))
	R = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	Q0 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	atz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	atA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	eb = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+40)))
	atB = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	cI = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+38)))
	aV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	atC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+33)))
	atD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+32)))
	atE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+30)))
	oP = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Q1 = int32(*(*uint16)(unsafe.Add(a, uint64(l1)+27)))
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+25)))
	b0 = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	W = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	Q3 = W & 1
	if Q3 == 0 {
		goto eQ
	}
	if l5&2048 != 0 {
		goto eQ
	}
	e5 = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = e5
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = e5
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = e5
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = e5
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = e5
	goto i
jy:
	hq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	if 191 < uint32(hq) {
		goto Ow
	}
	goto jz
eQ:
	if Q3 != 0 {
		goto Ox
	}
	if atD&1 != 0 {
		goto bU
	}
	if atC&1 != 0 {
		goto bU
	}
	if atE&1 != 0 {
		goto Oy
	}
bU:
	e7 = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = e7
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = e7
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = e7
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = e7
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = e7
	goto i
eR:
	aJ = hq&7 | Rb<<3
	Rc = W & 1
	if Rc != 0 {
		goto Oz
	}
	bS = aI
OA:
	cg = W | base.I32_wrap_i64(int64(uint64(l5&32)>>5))
	switch base.I32_wrap_i64(base.I64_extend_i32_u(aty)&3) - 1 {
	case 0:
		goto OB
	case 1:
		goto OC
	case 2:
		goto OD
	default:
	}
au:
	fh = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = fh
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = fh
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = fh
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = fh
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = fh
	goto i
Oy:
	Q6 = 0
	Q7 = int32(uint32(hq)>>3) & 7
	if int32(uint32(oP&4)>>2) != 0 {
		goto OE
	}
	Q8 = Q6
OF:
	oQ = int32(uint32(Q1)>>8) & 1
	if oQ != 0 {
		goto OG
	}
	Q9 = 0
OH:
	oR = base.I32_wrap_i64(int64(uint64(l5&32768) >> 15))
	a5 = Q6
	aI = Q7 | Q9
	oS = Q7
	Ra = oQ
	Rb = oP & oQ
	goto eR
eS:
	Q4 = 3
	Q5 = int32(uint32(hq)>>(uint(Q4)%32)) & 7
	oR = base.I32_wrap_i64(int64(uint64(X2) >> 15))
	a5 = Q2
	aI = atA<<(uint(Q4)%32) | Q5
	oS = Q5
	Ra = int32(uint32(Q1&256) >> 8)
	Rb = atz & 1
	goto eR
Ox:
	if atB&3 != 1 {
		goto bU
	}
	X2 = l5 & 32768
	if Q2&1 == 0 {
		goto eS
	}
	if X2 != 0 {
		goto eS
	}
	e6 = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = e6
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = e6
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = e6
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = e6
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = e6
	goto i
OE:
	Q8 = 8
	goto OF
OG:
	Q9 = Q8
	goto OH
Oz:
	bS = eb
	goto OA
o:
	if guarded && uint64(X) >= m.MaxMem || !guarded && uint64(X)|(m.MemSize.Load()-uint64(X+2)) >= 1<<48 {
		panic(oob{})
	}
	auj = int32(*(*uint8)(unsafe.Add(a, uint64(X)+1)))
	if auj != 0 {
		goto OI
	}
	if R&254 == 196 {
		goto OJ
	}
	if R != 115 {
		goto au
	}
	switch oS - 3 {
	case 0, 4:
		goto OK
	default:
	}
	fg = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = fg
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = fg
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = fg
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = fg
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = fg
	goto i
aU:
	if guarded && uint64(cn) >= m.MaxMem || !guarded && uint64(cn)|(m.MemSize.Load()-uint64(cn+2)) >= 1<<48 {
		panic(oob{})
	}
	Rw = int32(*(*uint8)(unsafe.Add(a, uint64(cn)+1)))
	if W&1 == 0 {
		goto eT
	}
	if eb&15 == 0 {
		goto eT
	}
	if Rw&255 == 0 {
		goto OL
	}
OM:
	fd = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = fd
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = fd
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = fd
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = fd
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = fd
	goto i
ON:
	Rt = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(Rt)
	at2 = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(at2)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = b0 & 255
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	at3 = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(at3)
	if W&Rt != 0 {
		goto OO
	}
	Ru = 29
OP:
	if a5&1 != 0 {
		goto OQ
	}
	Rv = 0
OR:
	at4 = Ru | Rv
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(at4)
	at5 = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(at5)
	goto i
OS:
	X = 1063782
	goto o
eU:
	if base.B2i32(R == 14)&cg != 0 {
		goto ON
	}
	Ro = cI ^ 1
	if W&base.B2i32(R == 2)&oR == 0 {
		goto eV
	}
	if Ro&1 == 0 {
		goto eV
	}
	Rp = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(Rp)
	atW = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(atW)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = b0 & 255
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	atX = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(atX)
	if a5&Rp != 0 {
		goto OT
	}
	Rq = -98
OU:
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(Rq)
	atY = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(atY)
	goto i
OV:
	if W&1 == 0 {
		goto bV
	}
	if cI&1 == 0 {
		goto bV
	}
	if Q0&1 == 0 {
		goto OW
	}
OX:
	fb = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = fb
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = fb
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = fb
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = fb
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = fb
	goto i
x:
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+2)) >= 1<<48 {
		panic(oob{})
	}
	atK = int32(*(*uint8)(unsafe.Add(a, uint64(aX)+1)))
	if atK != 0 {
		goto OY
	}
	switch R - 28 {
	case 0:
		goto OZ
	case 1:
		goto O0
	case 2:
		goto O1
	default:
		cn = 1063782
		goto aU
	}
O2:
	if ch&1 != 0 {
		goto O3
	}
	Yb = 1063782
O4:
	aX = Yb
	goto x
O5:
	if ch&1 != 0 {
		goto O6
	}
	Ya = 1063782
O7:
	aX = Ya
	goto x
O8:
	if ch&1 != 0 {
		goto O9
	}
	X9 = 1063782
Pa:
	aX = X9
	goto x
Pb:
	if ch&1 != 0 {
		goto Pc
	}
	X8 = 1063782
Pd:
	aX = X8
	goto x
Pe:
	if ch&1 != 0 {
		goto Pf
	}
	X7 = 1063782
Pg:
	aX = X7
	goto x
Ph:
	if cg&1 != 0 {
		goto Pi
	}
	X6 = 1063782
Pj:
	aX = X6
	goto x
Pk:
	if cg&1 != 0 {
		goto Pl
	}
	X5 = 1063782
Pm:
	aX = X5
	goto x
Pn:
	if cg&1 != 0 {
		goto Po
	}
	X4 = 1063782
Pp:
	aX = X4
	goto x
Pq:
	if cg&1 != 0 {
		goto Pr
	}
	X3 = 1063782
Ps:
	aX = X3
	goto x
Pt:
	if R != 70 {
		goto eW
	}
	if cI&1 == 0 {
		goto eW
	}
	fa = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = fa
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = fa
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = fa
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = fa
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = fa
	goto i
eX:
	ch = W | base.I32_wrap_i64(int64(uint64(l5&4)>>2))
	switch R - 4 {
	case 0:
		goto O2
	default:
		aX = 1063782
		goto x
	case 4:
		goto Pe
	case 5:
		goto Pb
	case 6:
		goto O8
	case 7:
		goto O5
	case 36:
		goto Pn
	case 39:
		goto Pq
	case 54:
		goto Pk
	case 58:
		goto Ph
	}
Pu:
	X = 1051122
	goto o
Pv:
	X = 1051120
	goto o
Pw:
	X = 1051118
	goto o
Px:
	X = 1051116
	goto o
Py:
	X = 1051114
	goto o
Pz:
	X = 1051112
	goto o
PA:
	X = 1051110
	goto o
PB:
	X = 1051108
	goto o
PC:
	X = 1051106
	goto o
PD:
	X = 1051104
	goto o
PE:
	X = 1051152
	goto o
PF:
	X = 1051154
	goto o
PG:
	X = 1051150
	goto o
PH:
	X = 1051140
	goto o
PI:
	X = 1051672
	goto o
PJ:
	X = 1051670
	goto o
OD:
	if 34 < uint32(R) {
		goto eU
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(R))%64)&21482176512 == 0 {
		goto eU
	}
	if (a5|(cg^-1))&1 == 0 {
		goto OV
	}
	e9 = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = e9
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = e9
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = e9
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = e9
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = e9
	goto i
OC:
	if Rc == 0 {
		goto eX
	}
	if 3 <= uint32((R-69)&255) {
		goto eX
	}
	if oR != 0 {
		goto Pt
	}
	e8 = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = e8
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = e8
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = e8
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = e8
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = e8
	goto i
OB:
	switch R - 99 {
	case 0:
		X = 1051668
		goto o
	default:
		goto OS
	case 4:
		goto PI
	case 8:
		goto PJ
	case 110:
		goto PB
	case 111:
		goto PA
	case 112:
		goto Pz
	case 114:
		goto PF
	case 125:
		goto PH
	case 126:
		goto Py
	case 127:
		goto Px
	case 128:
		goto PG
	case 129:
		goto PD
	case 130:
		goto PE
	case 142:
		goto Pw
	case 143:
		goto Pv
	case 144:
		goto Pu
	case 147:
		goto PC
	}
eW:
	oT = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(oT)
	atF = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(atF)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	atG = cI & oT
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(atG)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	atH = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(atH)
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = base.I64_extend_i32_u(cI) & 1
	atI = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(atI)
	if a5&oT != 0 {
		goto PK
	}
	Rd = -128
PL:
	if R == 70 {
		goto PM
	}
	Re = 33
PN:
	if R == 69 {
		goto PO
	}
	Rf = Re
PP:
	atJ = Rd | Rf
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(atJ)
	goto i
PK:
	Rd = -64
	goto PL
PM:
	Re = 35
	goto PN
PO:
	Rf = 34
	goto PP
Pr:
	X3 = 1051124
	goto Ps
Po:
	X4 = 1051126
	goto Pp
Pl:
	X5 = 1051128
	goto Pm
Pi:
	X6 = 1051130
	goto Pj
Pf:
	X7 = 1051146
	goto Pg
Pc:
	X8 = 1051144
	goto Pd
O9:
	X9 = 1051132
	goto Pa
O6:
	Ya = 1051134
	goto O7
O3:
	Yb = 1051136
	goto O4
OY:
	atL = int32(*(*uint8)(unsafe.Add(a, uint64(aX))))
	Yc = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = Yc
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	oU = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(oU)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	atM = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(atM)
	atN = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(atN)
	if !guarded && uint64(b+1768)|(m.MemSize.Load()-uint64(b+1768+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = Yc
	Rg = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(Rg)
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(oU)
	if a5&Rg != 0 {
		goto PQ
	}
	Rh = oU
PR:
	if W&1 != 0 {
		goto PS
	}
	Ri = 0
PT:
	atO = atL | (Rh | Ri)
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(atO)
	goto i
PQ:
	Rh = 64
	goto PR
PS:
	Ri = -128
	goto PT
O1:
	if ch&1 != 0 {
		goto PU
	}
	Yf = 1063782
PV:
	cn = Yf
	goto aU
O0:
	if ch&1 != 0 {
		goto PW
	}
	Ye = 1063782
PX:
	cn = Ye
	goto aU
OZ:
	if ch&1 != 0 {
		goto PY
	}
	Yd = 1063782
PZ:
	cn = Yd
	goto aU
PY:
	Yd = 1051142
	goto PZ
PW:
	Ye = 1051138
	goto PX
PU:
	Yf = 1051148
	goto PV
bV:
	switch R - 22 {
	case 0, 12:
		goto P0
	default:
		hr = 0
	}
bW:
	switch R - 20 {
	case 0, 12:
		rA = 0
		goto P1
	case 1:
		goto P2
	default:
	}
	if hr&1 != 0 {
		goto P3
	}
	Yg = 2
P4:
	rA = Yg
P1:
	rB = (int64(base.Ui64(int64(16))>>(uint(rA)%64))-1)&b0 | rA<<4
	if uint32(R) < 23 {
		rC = rB
		goto eY
	}
	Rk = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(Rk)
	atP = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(atP)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = rB
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(rB)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	atQ = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(atQ)
	if W&Rk != 0 {
		goto P5
	}
	Rl = 39
P6:
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(Rl)
	atR = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(atR)
	goto i
OW:
	if base.B2i32(R != 22)&base.B2i32(R != 34) == 0 {
		goto bV
	}
	goto OX
P0:
	Rj = cI & W
	if W&1 != 0 {
		hr = Rj
		goto bW
	}
	if Q0&1 != 0 {
		hr = Rj
		goto bW
	}
	hr = Ra & int32(uint32(oP&8)>>3)
	goto bW
eY:
	Rm = W & 1
	if Rm == 0 {
		goto eZ
	}
	if eb&15 == 0 {
		goto eZ
	}
	fc = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = fc
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = fc
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = fc
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = fc
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = fc
	goto i
P2:
	rC = b0&7 | 16
	goto eY
P3:
	Yg = 3
	goto P4
P5:
	Rl = -89
	goto P6
eZ:
	atS = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(atS)
	atT = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(atT)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = rC
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(rC)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	atU = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(atU)
	if Rm != 0 {
		goto P7
	}
	Rn = 38
P8:
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(Rn)
	atV = aI&15<<8 | aJ
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(atV)
	goto i
P7:
	Rn = -90
	goto P8
eV:
	if W&base.B2i32(R == 76)&Ro == 0 {
		goto au
	}
	Rr = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(Rr)
	atZ = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(atZ)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	at0 = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(at0)
	Yh = int64(uint64(b0)>>4) & 15
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = Yh
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(Yh)
	if a5&Rr != 0 {
		goto P9
	}
	Rs = -97
Qa:
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(Rs)
	at1 = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(at1)
	goto i
OT:
	Rq = -34
	goto OU
P9:
	Rs = -33
	goto Qa
OO:
	Ru = -99
	goto OP
OQ:
	Rv = 64
	goto OR
e0:
	if 53 < uint32(R) {
		goto e1
	}
	Yj = base.I64_extend_i32_u(R)
	if int64(1)<<(uint(Yj)%64)&17733194115710976 == 0 {
		goto e1
	}
	if cg&1 != 0 {
		goto Qb
	}
	fe = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h))) = fe
	if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1784))) = fe
	*(*int64)(unsafe.Add(a, uint64(b+1776))) = fe
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = fe
	*(*int64)(unsafe.Add(a, uint64(b+1760))) = fe
	goto i
eT:
	if Rw&255 == 0 {
		goto e0
	}
	at6 = int32(*(*uint8)(unsafe.Add(a, uint64(cn))))
	Yi = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = Yi
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	oV = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(oV)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	at7 = aI&15 | aJ<<8
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(at7)
	at8 = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(at8)
	if !guarded && uint64(b+1768)|(m.MemSize.Load()-uint64(b+1768+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = Yi
	Rx = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(Rx)
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(oV)
	if a5&Rx != 0 {
		goto Qc
	}
	Ry = oV
Qd:
	if W&1 != 0 {
		goto Qe
	}
	Rz = 0
Qf:
	at9 = at6 | (Ry | Rz)
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(at9)
	goto i
OL:
	if 21 < uint32((R-32)&255) {
		goto e0
	}
	goto OM
Qc:
	Ry = 64
	goto Qd
Qe:
	Rz = -128
	goto Qf
Qg:
	Yn = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = Yn
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	RD = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(RD)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	auf = 31
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(auf)
	aug = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aug)
	if !guarded && uint64(b+1768)|(m.MemSize.Load()-uint64(b+1768+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = Yn
	auh = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(auh)
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(RD)
	aui = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(aui)
	goto i
Qb:
	aua = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(aua)
	aub = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(aub)
	Yk = 0
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = Yk
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	auc = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(auc)
	aud = aI&15 | aJ<<8
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(aud)
	if 47 < uint32(R) {
		goto Qh
	}
	Yl = Yk
Qi:
	Ym = Yj&7 | Yl
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = Ym
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(Ym)
	if W&1 != 0 {
		goto Qj
	}
	RB = 32
Qk:
	if a5&1 != 0 {
		goto Ql
	}
	RC = 0
Qm:
	aue = RB | RC
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(aue)
	goto i
e1:
	if R != 16 {
		goto au
	}
	if W&1 != 0 {
		goto au
	}
	RA = 1
	if (cg^RA)&RA == 0 {
		goto Qg
	}
	goto au
Qh:
	Yl = 8
	goto Qi
Qj:
	RB = -96
	goto Qk
Ql:
	RC = 64
	goto Qm
OI:
	auk = int32(*(*uint8)(unsafe.Add(a, uint64(X))))
	Yo = 0
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = Yo
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	oW = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(oW)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	aul = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(aul)
	aum = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aum)
	if !guarded && uint64(b+1768)|(m.MemSize.Load()-uint64(b+1768+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1768))) = Yo
	RE = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(RE)
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(oW)
	if a5&RE != 0 {
		goto Qn
	}
	RF = oW
Qo:
	if W&1 != 0 {
		goto Qp
	}
	RG = 0
Qq:
	aun = auk | (RF | RG)
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(aun)
	goto i
Qn:
	RF = 64
	goto Qo
Qp:
	RG = -128
	goto Qq
OJ:
	if W&1 == 0 {
		goto Qr
	}
	RH = 0
	if (a5|base.B2i32(R == 197)&base.B2i32(eb&15 != RH))&1 != RH {
		ff = 0
		if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(h))) = ff
		if !guarded && uint64(b+1784)|(m.MemSize.Load()-uint64(b+1784+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(b+1784))) = ff
		*(*int64)(unsafe.Add(a, uint64(b+1776))) = ff
		*(*int64)(unsafe.Add(a, uint64(b+1768))) = ff
		*(*int64)(unsafe.Add(a, uint64(b+1760))) = ff
		goto i
	}
Qr:
	iq = b0&7 | 16
	if R == 197 {
		goto Qs
	}
	RK = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(RK)
	aur = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(aur)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = iq
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(iq)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	aus = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aus)
	if W&RK != 0 {
		goto Qt
	}
	RL = 39
Qu:
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(RL)
	aut = aI&15 | (bS<<12 | aJ<<8)
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(aut)
	goto i
Qs:
	RI = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(RI)
	auo = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(auo)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = iq
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(iq)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	aup = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aup)
	if W&RI != 0 {
		goto Qv
	}
	RJ = 38
Qw:
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(RJ)
	auq = aI&15 | aJ<<8
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(auq)
	goto i
Qv:
	RJ = -90
	goto Qw
Qt:
	RL = -89
	goto Qu
OK:
	RM = 1
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+32)) = uint8(RM)
	RN = 0
	*(*uint8)(unsafe.Add(a, uint64(h)+24)) = uint8(RN)
	*(*int64)(unsafe.Add(a, uint64(h)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(h)+8)) = b0 & 255
	*(*uint16)(unsafe.Add(a, uint64(h)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(h)+5)) = uint8(b0)
	*(*uint8)(unsafe.Add(a, uint64(h)+4)) = uint8(aV)
	auu = 57
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(auu)
	RO = W & RM
	if RO != 0 {
		goto Qx
	}
	RP = RN
Qy:
	if oS == 7 {
		goto Qz
	}
	RQ = 20
QA:
	if a5&1 != 0 {
		goto QB
	}
	RR = 0
QC:
	auv = RP | RQ | RR
	*(*uint8)(unsafe.Add(a, uint64(h)+3)) = uint8(auv)
	if RO != 0 {
		goto QD
	}
	RS = aJ
QE:
	auw = aJ*4352 | RS&15
	*(*uint16)(unsafe.Add(a, uint64(h)+1)) = uint16(auw)
	goto i
Qx:
	RP = -128
	goto Qy
Qz:
	RQ = 19
	goto QA
QB:
	RR = 64
	goto QC
QD:
	RS = eb
	goto QE
jA:
	azO = *(*int64)(unsafe.Add(a, uint64(b)+1752))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = azO
	azP = *(*int64)(unsafe.Add(a, uint64(b+1776)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = azP
	azQ = *(*int64)(unsafe.Add(a, uint64(b+1768)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = azQ
	azR = *(*int64)(unsafe.Add(a, uint64(b+1760)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = azR
	goto b
jB:
	hs = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	RT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	auA = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	auB = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+40)))
	RU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+39)))
	auC = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+38)))
	auD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	RV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+33)))
	oX = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+32)))
	auE = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+30)))
	cJ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	RW = int32(*(*uint16)(unsafe.Add(a, uint64(l1)+27)))
	auF = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+25)))
	azT = *(*int64)(unsafe.Add(a, uint64(l1)+16))
	cK = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	if cK&1 == 0 {
		goto QF
	}
	if l5&2048 == 0 {
		fj = 0
		if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(am))) = fj
		if !guarded && uint64(b+1824)|(m.MemSize.Load()-uint64(b+1824+8)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(b+1824))) = fj
		*(*int64)(unsafe.Add(a, uint64(b+1816))) = fj
		*(*int64)(unsafe.Add(a, uint64(b+1808))) = fj
		*(*int64)(unsafe.Add(a, uint64(b+1800))) = fj
		goto J
	}
QF:
	if cK&1 != 0 {
		goto QG
	}
	if oX&1 != 0 {
		goto e2
	}
	if RV&1 != 0 {
		goto e2
	}
QH:
	fl = 0
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am))) = fl
	if !guarded && uint64(b+1824)|(m.MemSize.Load()-uint64(b+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1824))) = fl
	*(*int64)(unsafe.Add(a, uint64(b+1816))) = fl
	*(*int64)(unsafe.Add(a, uint64(b+1808))) = fl
	*(*int64)(unsafe.Add(a, uint64(b+1800))) = fl
	goto J
e3:
	ec = int32(uint32(ct)>>3)&7 | R1<<3
	oZ = cK & 1
	if oZ != 0 {
		goto QI
	}
	ed = ec
QJ:
	ir = base.I64_extend_i32_u(oY) & 1
	Yp = 1051064
	switch hs - 81 {
	case 0:
		goto QK
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13:
		bA = Yp
		goto e4
	case 12, 14:
		goto QL
	default:
	}
	if hs != 42 {
		goto QM
	}
	if cK&1 != 0 {
		goto QN
	}
	if cJ&1 != 0 {
		goto QO
	}
	R6 = 0
QP:
	if cL != 0 {
		goto QQ
	}
	R7 = 0
QR:
	o0 = ct&7 | R7
	Ys = 0
	if RT&1 != 0 {
		fn = Ys
		ee = o0
		goto aV
	}
	if cL&int32(uint32(cJ&8)>>3) == 0 {
		fn = Ys
		ee = o0
		goto aV
	}
	Sa = o0
QS:
	fn = 2
	ee = Sa
aV:
	if cK&1 != 0 {
		goto QT
	}
	Sb = 42
QU:
	Yw = ir | fn
	is = Yw
	hu = ed<<12 | ee&15<<8 | ec
	hv = base.I32_wrap_i64(Yw)
	hw = Sb
	ao = cP + 40
bX:
	auG = 1
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ao)+32)) = uint8(auG)
	auH = 0
	*(*uint8)(unsafe.Add(a, uint64(ao)+24)) = uint8(auH)
	*(*int64)(unsafe.Add(a, uint64(ao)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(ao)+8)) = is
	*(*uint16)(unsafe.Add(a, uint64(ao)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(ao)+5)) = uint8(hv)
	*(*uint8)(unsafe.Add(a, uint64(ao)+4)) = uint8(auD)
	*(*uint8)(unsafe.Add(a, uint64(ao)+3)) = uint8(hw)
	*(*uint16)(unsafe.Add(a, uint64(ao)+1)) = uint16(hu)
	auI = 57
	*(*uint8)(unsafe.Add(a, uint64(ao))) = uint8(auI)
	bA = ao
e4:
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	azU = *(*int64)(unsafe.Add(a, uint64(bA)))
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am))) = azU
	if !guarded && uint64(bA+32)|(m.MemSize.Load()-uint64(bA+32+8)) >= 1<<48 {
		panic(oob{})
	}
	azV = *(*int64)(unsafe.Add(a, uint64(bA+32)))
	if !guarded && uint64(b+1824)|(m.MemSize.Load()-uint64(b+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1824))) = azV
	azW = *(*int64)(unsafe.Add(a, uint64(bA+24)))
	*(*int64)(unsafe.Add(a, uint64(b+1816))) = azW
	azX = *(*int64)(unsafe.Add(a, uint64(bA+16)))
	*(*int64)(unsafe.Add(a, uint64(b+1808))) = azX
	azY = *(*int64)(unsafe.Add(a, uint64(bA+8)))
	*(*int64)(unsafe.Add(a, uint64(b+1800))) = azY
	goto J
QV:
	R0 = int32(uint32(RW)>>8) & 1
	oY = oX
	cL = R0
	R1 = R0 & int32(uint32(cJ&4)>>2)
	goto e3
QW:
	RZ = 3
	oY = base.B2i32(RU&RZ == RZ)
	cL = int32(uint32(RW&256) >> 8)
	R1 = auA & 1
	goto e3
e2:
	RY = 1
	if auE&RY|oX&RV&RY == 0 {
		goto QV
	}
	fm = 0
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am))) = fm
	if !guarded && uint64(b+1824)|(m.MemSize.Load()-uint64(b+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1824))) = fm
	*(*int64)(unsafe.Add(a, uint64(b+1816))) = fm
	*(*int64)(unsafe.Add(a, uint64(b+1808))) = fm
	*(*int64)(unsafe.Add(a, uint64(b+1800))) = fm
	goto J
QG:
	RX = 30
	if 0 <= RU<<(uint(RX)%32)>>(uint(RX)%32) {
		goto QH
	}
	if auF&1 == 0 {
		goto QW
	}
	fk = 0
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am))) = fk
	if !guarded && uint64(b+1824)|(m.MemSize.Load()-uint64(b+1824+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1824))) = fk
	*(*int64)(unsafe.Add(a, uint64(b+1816))) = fk
	*(*int64)(unsafe.Add(a, uint64(b+1808))) = fk
	*(*int64)(unsafe.Add(a, uint64(b+1800))) = fk
	goto J
QI:
	ed = auB
	goto QJ
e5:
	is = ir
	hu = R4<<11 | ct&7<<8 | ed<<12 | ec
	hv = oY & 1
	hw = R5
	ao = cP
	goto bX
QX:
	R4 = ht & 1
	R5 = 168
	goto e5
QL:
	if oZ == 0 {
		goto QY
	}
	R2 = 169
	R3 = ht & 1
QZ:
	if hs == 95 {
		goto Q0
	}
	Yq = 0
Q1:
	Yr = Yq | ir
	is = Yr
	hu = R3<<11 | ct&7<<8 | ed<<12 | ec
	hv = base.I32_wrap_i64(Yr)
	hw = R2
	ao = cP + 120
	goto bX
QK:
	if oZ != 0 {
		goto QX
	}
	R4 = cL & cJ
	R5 = 40
	goto e5
QY:
	R2 = 41
	R3 = cL & cJ
	goto QZ
Q0:
	Yq = 2
	goto Q1
QN:
	o1 = ct&7 | ht<<3
	Yv = 0
	if RT&1 != 0 {
		fn = Yv
		ee = o1
		goto aV
	}
	if auC&1 == 0 {
		fn = Yv
		ee = o1
		goto aV
	}
	Sa = o1
	goto QS
e6:
	Yu = azT&Yt<<4 | ir
	is = Yu
	hu = R8<<11 | ct&7<<8 | ed<<12 | ec
	hv = base.I32_wrap_i64(Yu)
	hw = R9
	ao = cP + 80
	goto bX
Q2:
	R8 = cL & cJ
	R9 = 43
	Yt = 7
	goto e6
QM:
	if hs != 194 {
		bA = Yp
		goto e4
	}
	if cK&1 == 0 {
		goto Q2
	}
	R8 = ht & 1
	R9 = 171
	Yt = 31
	goto e6
QO:
	R6 = 8
	goto QP
QQ:
	R7 = R6
	goto QR
QT:
	Sb = -86
	goto QU
jC:
	azZ = *(*int64)(unsafe.Add(a, uint64(b)+1792))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = azZ
	az0 = *(*int64)(unsafe.Add(a, uint64(b+1816)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = az0
	az1 = *(*int64)(unsafe.Add(a, uint64(b+1808)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = az1
	az2 = *(*int64)(unsafe.Add(a, uint64(b+1800)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = az2
	goto b
jD:
	hy = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+49)))
	if 214 <= uint32((hy - -64)&255) {
		goto Q3
	}
Q4:
	fp = 0
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = fp
	if !guarded && uint64(b+1864)|(m.MemSize.Load()-uint64(b+1864+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1864))) = fp
	*(*int64)(unsafe.Add(a, uint64(b+1856))) = fp
	*(*int64)(unsafe.Add(a, uint64(b+1848))) = fp
	*(*int64)(unsafe.Add(a, uint64(b+1840))) = fp
	goto aB
Q5:
	o2 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+35)))
	Sd = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+42)))
	o3 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Se = int32(*(*uint16)(unsafe.Add(a, uint64(l1)+27)))
	Sf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+40)))
	az4 = int64(*(*uint8)(unsafe.Add(a, uint64(l1)+38)))
	Yx = 1
	az5 = int64(*(*uint8)(unsafe.Add(a, uint64(l1)+25)))
	Yy = az5 & Yx << 49
	if hy&1 != 0 {
		goto Q6
	}
	Yz = Yy
Q7:
	if Sc != 6 {
		goto Q8
	}
	YA = Yy
Q9:
	YB = base.I64_extend_i32_u(hy)&255<<40 | base.I64_extend_i32_u(Sf)&15<<32 | az4&Yx<<48 | YA
	hz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	if 192 <= uint32(hz) {
		goto Ra
	}
	az6 = int64(*(*uint32)(unsafe.Add(a, uint64(l1))))
	aR = ap + 8
	YC = l2 + base.I64_extend_i32_u(o2)&255
	auR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	if auR&1 != 0 {
		goto Rb
	}
	YD = YC
Rc:
	o4 = 0
	auS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if auS&1 == o4 {
		goto bY
	}
	Sl = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	o5 = int32(uint32(Sl) >> 6)
	if o5 == 3 {
		goto bY
	}
	Sm = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if Sm == 16 {
		goto bY
	}
	auT = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if auT&1 == 0 {
		goto Rd
	}
bY:
	rD = 0
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR))) = rD
	if !guarded && uint64(ap+24)|(m.MemSize.Load()-uint64(ap+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap+24))) = rD
	*(*int64)(unsafe.Add(a, uint64(ap+16))) = rD
e7:
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+25)) >= 1<<48 {
		panic(oob{})
	}
	auZ = int32(*(*uint8)(unsafe.Add(a, uint64(ap)+24)))
	if auZ != 0 {
		goto Re
	}
	fq = 0
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G))) = fq
	if !guarded && uint64(b+1864)|(m.MemSize.Load()-uint64(b+1864+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1864))) = fq
	*(*int64)(unsafe.Add(a, uint64(b+1856))) = fq
	*(*int64)(unsafe.Add(a, uint64(b+1848))) = fq
	*(*int64)(unsafe.Add(a, uint64(b+1840))) = fq
	goto aB
Q3:
	Sc = hy & 14
	if 5 < uint32(Sc) {
		goto Q5
	}
	goto Q4
Q6:
	Yz = 0
	goto Q7
Q8:
	YA = Yz
	goto Q9
Ra:
	auN = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	auO = 58
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G))) = uint8(auO)
	Sg = 1
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G)+32)) = uint8(Sg)
	Sh = Se & 256
	if hx&Sg != 0 {
		goto Rf
	}
	Si = int32(uint32(o3&4)>>2) & base.B2i32(Sh != 0)
Rg:
	auP = int32(uint32(hz)>>3)&7 | Si<<3
	*(*uint8)(unsafe.Add(a, uint64(G)+1)) = uint8(auP)
	*(*int64)(unsafe.Add(a, uint64(G)+8)) = YB
	*(*uint16)(unsafe.Add(a, uint64(G)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(G)+4)) = uint8(o2)
	hA = 0
	*(*uint8)(unsafe.Add(a, uint64(G)+24)) = uint8(hA)
	*(*uint8)(unsafe.Add(a, uint64(G)+5)) = uint8(hA)
	*(*uint8)(unsafe.Add(a, uint64(G)+3)) = uint8(hA)
	*(*int64)(unsafe.Add(a, uint64(G)+16)) = 0
	Sj = 1
	if hx&Sj != 0 {
		goto Rh
	}
	Sk = base.B2i32(Sh != hA) & o3
Ri:
	auQ = hz&7 | Sk<<3 | Sf<<4
	*(*uint8)(unsafe.Add(a, uint64(G)+2)) = uint8(auQ)
	goto aB
Rf:
	Si = Sd & 1
	goto Rg
Rh:
	Sk = auN & Sj
	goto Ri
Rb:
	YD = YC & 4294967295
	goto Rc
Rd:
	Sn = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	So = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	o6 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	Sq = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	it = *(*int64)(unsafe.Add(a, uint64(l1)))
	auU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if auU&1 == 0 {
		goto Rj
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if Sp&1 != 0 {
		goto Rk
	}
	if int32(uint32(o6&2)>>1) != 0 {
		goto Rl
	}
	Ss = 0
Rm:
	St = Sq & 1
	if St != 0 {
		goto Rn
	}
	Su = 0
Ro:
	Sx = int32(uint32(hB)>>3)&7 | Su
	Sy = St & o6
Rp:
	Sz = 3
	SA = hB & 7
	SB = Sy<<(uint(Sz)%32) | SA
	if o5&Sz != 0 {
		goto Rq
	}
	SC = 16
Rr:
	if SA == 5 {
		goto Rs
	}
	SD = SB
Rt:
	hC = SD
	o7 = int32(uint32(hB)>>1) & 96
	rE = it
	o8 = Sx & 15
e8:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch o9 {
	case 0:
		ef = o9
		goto av
	default:
	case 5:
		goto Ru
	case 6:
		goto Rv
	}
	pa = 0
	if Sn&1 == pa {
		ef = pa
		goto av
	}
	SE = 4
	if hC&30 == SE {
		goto Rw
	}
	SF = SE
Rx:
	if o9 == SF {
		ef = pa
		goto av
	}
	rF = 0
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR))) = rF
	if !guarded && uint64(ap+24)|(m.MemSize.Load()-uint64(ap+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap+24))) = rF
	*(*int64)(unsafe.Add(a, uint64(ap+16))) = rF
	goto e7
Rk:
	Sw = 3
	auV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	Sx = int32(uint32(hB)>>(uint(Sw)%32))&7 | auV<<(uint(Sw)%32)
	Sy = So & 1
	goto Rp
e9:
	if Sp&1 != 0 {
		goto Ry
	}
	Sv = o6 & Sq & 1
Rz:
	hC = Sv<<3 | Sr
	o7 = o4
	rE = it
	o8 = 4
	goto e8
Rj:
	Sr = Sl & 7
	if o5 != 0 {
		goto e9
	}
	if Sr != 5 {
		goto e9
	}
	if Sn&1 != 0 {
		goto RA
	}
	YE = YD + it
RB:
	hC = 17
	o7 = o4
	rE = YE
	o8 = 4
	goto e8
RA:
	YE = it & 4294967295
	goto RB
Rl:
	Ss = 8
	goto Rm
Rn:
	Su = Ss
	goto Ro
Ry:
	Sv = So & 1
	goto Rz
Rq:
	SC = SB
	goto Rr
Rs:
	SD = SC
	goto Rt
av:
	auW = 1
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aR)+16)) = uint8(auW)
	*(*int64)(unsafe.Add(a, uint64(aR))) = rE
	auX = ef | o8
	*(*uint8)(unsafe.Add(a, uint64(aR)+9)) = uint8(auX)
	if Sm == 32 {
		goto RC
	}
	SG = 0
RD:
	auY = SG | o7 | hC
	*(*uint8)(unsafe.Add(a, uint64(aR)+8)) = uint8(auY)
	goto e7
Rv:
	ef = 16
	goto av
Ru:
	ef = 32
	goto av
Rw:
	SF = 3
	goto Rx
RC:
	SG = -128
	goto RD
fa:
	*(*uint16)(unsafe.Add(a, uint64(G)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(G)+4)) = uint8(o2)
	*(*uint8)(unsafe.Add(a, uint64(G)+2)) = uint8(au2)
	SJ = 0
	*(*uint8)(unsafe.Add(a, uint64(G)+24)) = uint8(SJ)
	*(*uint8)(unsafe.Add(a, uint64(G)+3)) = uint8(SJ)
	*(*int64)(unsafe.Add(a, uint64(G)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(G)+8)) = az6 | YB
	au3 = au1 | 128
	*(*uint8)(unsafe.Add(a, uint64(G)+5)) = uint8(au3)
	SK = 3
	au4 = int32(uint32(hz)>>(uint(SK)%32))&7 | SI<<(uint(SK)%32)
	*(*uint8)(unsafe.Add(a, uint64(G)+1)) = uint8(au4)
	goto aB
RE:
	SI = int32(uint32(Se)>>8) & int32(uint32(o3&4)>>2)
	goto fa
Re:
	SH = 1
	if !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G)+32)) = uint8(SH)
	au0 = 58
	*(*uint8)(unsafe.Add(a, uint64(G))) = uint8(au0)
	au1 = int32(*(*uint8)(unsafe.Add(a, uint64(ap)+17)))
	au2 = int32(*(*uint8)(unsafe.Add(a, uint64(ap)+16)))
	if hx&SH == 0 {
		goto RE
	}
	SI = Sd & 1
	goto fa
jE:
	az7 = *(*int64)(unsafe.Add(a, uint64(b)+1832))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = az7
	az8 = *(*int64)(unsafe.Add(a, uint64(b+1856)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = az8
	az9 = *(*int64)(unsafe.Add(a, uint64(b+1848)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = az9
	aAa = *(*int64)(unsafe.Add(a, uint64(b+1840)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = aAa
	goto b
cj:
	aS = v + 8
	YG = l2 + base.I64_extend_i32_u(pb)&255
	if au7&1 != 0 {
		goto RF
	}
	YH = YG
RG:
	pc = 0
	avd = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+26)))
	if avd&1 == pc {
		goto bZ
	}
	SQ = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	pd = int32(uint32(SQ) >> 6)
	if pd == 3 {
		goto bZ
	}
	SR = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+46)))
	if SR == 16 {
		goto bZ
	}
	ave = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+34)))
	if ave&1 == 0 {
		goto RH
	}
bZ:
	rG = 0
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS))) = rG
	if !guarded && uint64(v+24)|(m.MemSize.Load()-uint64(v+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+24))) = rG
	*(*int64)(unsafe.Add(a, uint64(v+16))) = rG
fb:
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+25)) >= 1<<48 {
		panic(oob{})
	}
	avk = int32(*(*uint8)(unsafe.Add(a, uint64(v)+24)))
	if avk != 0 {
		goto RI
	}
	fx = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = fx
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = fx
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = fx
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = fx
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = fx
	goto w
RF:
	YH = YG & 4294967295
	goto RG
RH:
	SS = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+47)))
	ST = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+44)))
	SU = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+36)))
	pe = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+29)))
	SV = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+28)))
	iu = *(*int64)(unsafe.Add(a, uint64(l1)))
	avf = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+27)))
	if avf&1 == 0 {
		goto RJ
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+37)))
	if SU&1 != 0 {
		goto RK
	}
	if int32(uint32(pe&2)>>1) != 0 {
		goto RL
	}
	SX = 0
RM:
	SY = SV & 1
	if SY != 0 {
		goto RN
	}
	SZ = 0
RO:
	S2 = int32(uint32(hD)>>3)&7 | SZ
	S3 = SY & pe
RP:
	S4 = 3
	S5 = hD & 7
	S6 = S3<<(uint(S4)%32) | S5
	if pd&S4 != 0 {
		goto RQ
	}
	S7 = 16
RR:
	if S5 == 5 {
		goto RS
	}
	S8 = S6
RT:
	hE = S8
	pf = int32(uint32(hD)>>1) & 96
	rH = iu
	pg = S2 & 15
fc:
	ph = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+24)))
	switch ph {
	case 0:
		eh = ph
		goto aw
	default:
	case 5:
		goto RU
	case 6:
		goto RV
	}
	pi = 0
	if SS&1 == pi {
		eh = pi
		goto aw
	}
	S9 = 4
	if hE&30 == S9 {
		goto RW
	}
	Ta = S9
RX:
	if ph == Ta {
		eh = pi
		goto aw
	}
	rI = 0
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS))) = rI
	if !guarded && uint64(v+24)|(m.MemSize.Load()-uint64(v+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+24))) = rI
	*(*int64)(unsafe.Add(a, uint64(v+16))) = rI
	goto fb
RK:
	S1 = 3
	avg = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+43)))
	S2 = int32(uint32(hD)>>(uint(S1)%32))&7 | avg<<(uint(S1)%32)
	S3 = ST & 1
	goto RP
fd:
	if SU&1 != 0 {
		goto RY
	}
	S0 = pe & SV & 1
RZ:
	hE = S0<<3 | SW
	pf = pc
	rH = iu
	pg = 4
	goto fc
RJ:
	SW = SQ & 7
	if pd != 0 {
		goto fd
	}
	if SW != 5 {
		goto fd
	}
	if SS&1 != 0 {
		goto R0
	}
	YI = YH + iu
R1:
	hE = 17
	pf = pc
	rH = YI
	pg = 4
	goto fc
R0:
	YI = iu & 4294967295
	goto R1
RL:
	SX = 8
	goto RM
RN:
	SZ = SX
	goto RO
RY:
	S0 = ST & 1
	goto RZ
RQ:
	S7 = S6
	goto RR
RS:
	S8 = S7
	goto RT
aw:
	avh = 1
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+17)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aS)+16)) = uint8(avh)
	*(*int64)(unsafe.Add(a, uint64(aS))) = rH
	avi = eh | pg
	*(*uint8)(unsafe.Add(a, uint64(aS)+9)) = uint8(avi)
	if SR == 32 {
		goto R2
	}
	Tb = 0
R3:
	avj = Tb | pf | hE
	*(*uint8)(unsafe.Add(a, uint64(aS)+8)) = uint8(avj)
	goto fb
RV:
	eh = 16
	goto aw
RU:
	eh = 32
	goto aw
RW:
	Ta = 3
	goto RX
R2:
	Tb = -128
	goto R3
v:
	if 4095 < uint64(bL) {
		goto R4
	}
	TW = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t)+24)) = uint8(TW)
	*(*uint16)(unsafe.Add(a, uint64(t)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(t)+4)) = uint8(pb)
	*(*uint8)(unsafe.Add(a, uint64(t)+3)) = uint8(b4)
	*(*uint8)(unsafe.Add(a, uint64(t)+2)) = uint8(Td)
	*(*uint8)(unsafe.Add(a, uint64(t)+1)) = uint8(TI)
	avu = 56
	*(*uint8)(unsafe.Add(a, uint64(t))) = uint8(avu)
	avv = 1
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t)+32)) = uint8(avv)
	*(*int64)(unsafe.Add(a, uint64(t)+16)) = 0
	if a6&255 == 16 {
		goto R5
	}
	TX = TW
R6:
	TY = 0
	if TY <= b4 {
		goto R7
	}
	TZ = TY
R8:
	avw = TZ | Tc
	*(*uint8)(unsafe.Add(a, uint64(t)+5)) = uint8(avw)
	if base.B2i32(cw == 57)|base.B2i32(cw == 72) != 0 {
		goto R9
	}
	YK = 0
Sa:
	if cw == 72 {
		goto Sb
	}
	YL = 0
Sc:
	*(*int64)(unsafe.Add(a, uint64(t)+8)) = bL<<36 | base.I64_extend_i32_u(TJ)<<32 | base.I64_extend_i32_u(a6)&255<<48 | YK | YL | YF
	goto w
Sd:
	if uint32(cM) <= 42 {
		goto Se
	}
Sf:
	if cM != 31 {
		goto fe
	}
	if base.I64_extend_i32_u(hF) != bL&15 {
		goto fe
	}
Sg:
	fy = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = fy
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = fy
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = fy
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = fy
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = fy
	goto w
Sh:
	if b4&64 != 0 {
		goto Si
	}
	TS = 16
Sj:
	a6 = TS
	goto v
RI:
	Tc = int32(*(*uint8)(unsafe.Add(a, uint64(v)+17)))
	Td = int32(*(*uint8)(unsafe.Add(a, uint64(v)+16)))
	Te = b3 & 1
	if Te == 0 {
		goto z
	}
	if SP&3 != 2 {
		goto z
	}
	Tf = SL & 255
	if base.B2i32(Tf != 90)&base.B2i32(Tf != 26) != 0 {
		goto z
	}
	if au9&3 != 1 {
		goto z
	}
	if avc&1 == 0 {
		goto z
	}
	if ava&1 != 0 {
		goto z
	}
	if SN&15 != 0 {
		goto z
	}
	if SL&255 == 90 {
		goto Sk
	}
	YJ = 2048
Sl:
	if YJ&l5 != 0 {
		goto Sm
	}
z:
	if Te == 0 {
		goto Sn
	}
	Tg = 3
	Tl = int32(uint32(eg)>>(uint(Tg)%32))&7 | SM<<(uint(Tg)%32)
	Tm = au8 & 1
So:
	Tn = 15
	cu = SN & Tn
	aAc = *(*int64)(unsafe.Add(a, uint64(l1+16)))
	if !guarded && uint64(v+56)|(m.MemSize.Load()-uint64(v+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+56))) = aAc
	avq = *(*int32)(unsafe.Add(a, uint64(l1+23)))
	if !guarded && uint64(v+63)|(m.MemSize.Load()-uint64(v+63+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+63))) = avq
	aAd = *(*int64)(unsafe.Add(a, uint64(l1+36)))
	if !guarded && uint64(v+76)|(m.MemSize.Load()-uint64(v+76+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+76))) = aAd
	avr = *(*int32)(unsafe.Add(a, uint64(l1+44)))
	if !guarded && uint64(v+84)|(m.MemSize.Load()-uint64(v+84+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+84))) = avr
	if !guarded && uint64(l1+64)|(m.MemSize.Load()-uint64(l1+64+8)) >= 1<<48 {
		panic(oob{})
	}
	aAe = *(*int64)(unsafe.Add(a, uint64(l1+64)))
	if !guarded && uint64(v+104)|(m.MemSize.Load()-uint64(v+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+104))) = aAe
	aAf = *(*int64)(unsafe.Add(a, uint64(l1+57)))
	*(*int64)(unsafe.Add(a, uint64(v+97))) = aAf
	*(*int64)(unsafe.Add(a, uint64(v)+40)) = 0
	pj = 0
	*(*uint8)(unsafe.Add(a, uint64(v)+39)) = uint8(pj)
	*(*uint8)(unsafe.Add(a, uint64(v)+67)) = uint8(pj)
	aAg = *(*int64)(unsafe.Add(a, uint64(l1+8)))
	*(*int64)(unsafe.Add(a, uint64(v)+48)) = aAg
	aAh = *(*int64)(unsafe.Add(a, uint64(l1+28)))
	*(*int64)(unsafe.Add(a, uint64(v)+68)) = aAh
	aAi = *(*int64)(unsafe.Add(a, uint64(l1+49)))
	*(*int64)(unsafe.Add(a, uint64(v)+89)) = aAi
	To = 1
	ci = Tm << 3 & 8
	Tp = ci | To
	cv = Tl & Tn
	if base.B2i32(Tp != cv)&base.B2i32(b3&base.B2i32(cu == Tp) == pj) != 0 {
		cj = To
		goto D
	}
	Tq = 2
	Tr = ci | Tq
	if base.B2i32(cv != Tr)&base.B2i32(b3&base.B2i32(cu == Tr) == 0) != 0 {
		cj = Tq
		goto D
	}
	Ts = 3
	Tt = ci | Ts
	if base.B2i32(cv != Tt)&base.B2i32(b3&base.B2i32(cu == Tt) == 0) != 0 {
		cj = Ts
		goto D
	}
	Tu = 4
	Tv = ci | Tu
	if base.B2i32(cv != Tv)&base.B2i32(b3&base.B2i32(cu == Tv) == 0) != 0 {
		cj = Tu
		goto D
	}
	Tw = 5
	Tx = ci | Tw
	if base.B2i32(cv != Tx)&base.B2i32(b3&base.B2i32(cu == Tx) == 0) != 0 {
		cj = Tw
		goto D
	}
	Ty = 6
	Tz = ci | Ty
	if base.B2i32(cv != Tz)&base.B2i32(b3&base.B2i32(cu == Tz) == 0) != 0 {
		cj = Ty
		goto D
	}
	TA = 8
	TB = 7
	TC = ci | TB
	if cu == TC {
		goto Sp
	}
	TD = TB
Sq:
	if b3&1 != 0 {
		goto Sr
	}
	TE = 7
Ss:
	if TC == cv {
		goto St
	}
	TF = TE
Su:
	cj = TF
D:
	avs = cj | eg&56 | 192
	*(*uint8)(unsafe.Add(a, uint64(v)+88)) = uint8(avs)
	m.StepsLeft = q - 1
	Fn17962(m, v+112, v+40, l2, f, l4, l5)
	a = m.M
	q = m.StepsLeft
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+128)) >= 1<<48 {
		panic(oob{})
	}
	bL = *(*int64)(unsafe.Add(a, uint64(v)+120))
	TG = int32(*(*uint8)(unsafe.Add(a, uint64(v)+117)))
	b4 = int32(*(*int8)(unsafe.Add(a, uint64(v)+115)))
	TH = int32(*(*uint8)(unsafe.Add(a, uint64(v)+114)))
	TI = int32(*(*uint8)(unsafe.Add(a, uint64(v)+113)))
	cw = int32(*(*uint8)(unsafe.Add(a, uint64(v)+112)))
	switch cw - 57 {
	case 0, 15:
		goto Sv
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		goto ff
	default:
	}
	if cw != 27 {
		goto ff
	}
Sv:
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+137)) >= 1<<48 {
		panic(oob{})
	}
	avt = int32(*(*uint8)(unsafe.Add(a, uint64(v)+136)))
	if avt&1 == 0 {
		goto Sw
	}
ff:
	fs = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = fs
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = fs
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = fs
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = fs
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = fs
	goto w
Sn:
	if int32(uint32(SO&4)>>2) != 0 {
		goto Sx
	}
	Ti = 0
Sy:
	Tj = int32(uint32(avb)>>8) & 1
	if Tj != 0 {
		goto Sz
	}
	Tk = 0
SA:
	Tl = int32(uint32(eg)>>3)&7 | Tk
	Tm = Tj & SO
	goto So
Sm:
	avl = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t)+24)) = uint8(avl)
	*(*uint16)(unsafe.Add(a, uint64(t)+6)) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint64(t)+5)) = uint8(Tc)
	*(*uint8)(unsafe.Add(a, uint64(t)+4)) = uint8(pb)
	avm = 192
	*(*uint8)(unsafe.Add(a, uint64(t)+3)) = uint8(avm)
	*(*uint8)(unsafe.Add(a, uint64(t)+2)) = uint8(Td)
	avn = 56
	*(*uint8)(unsafe.Add(a, uint64(t))) = uint8(avn)
	avo = 1
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+33)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t)+32)) = uint8(avo)
	*(*int64)(unsafe.Add(a, uint64(t)+16)) = 0
	*(*int64)(unsafe.Add(a, uint64(t)+8)) = YF | 4503599627370496
	Th = 3
	avp = (int32(uint32(eg)>>(uint(Th)%32))&7 | SM<<(uint(Th)%32)) & 15
	*(*uint8)(unsafe.Add(a, uint64(t)+1)) = uint8(avp)
	goto w
Sk:
	YJ = 32768
	goto Sl
Sx:
	Ti = 8
	goto Sy
Sz:
	Tk = Ti
	goto SA
Sp:
	TD = TA
	goto Sq
Sr:
	TE = TD
	goto Ss
St:
	TF = TA
	goto Su
Sw:
	hF = cj | ci
	if hF != TH&15 {
		goto fg
	}
	TJ = int32(uint32(TH&240) >> 4)
	if TJ == hF {
		goto fg
	}
	if hF != TI {
		goto SB
	}
fg:
	ft = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = ft
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = ft
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = ft
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = ft
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = ft
	goto w
SB:
	cM = b4 & 63
	if cw == 72 {
		goto SC
	}
	if cw == 57 {
		goto Sd
	}
	if uint32(cM) <= 63 {
		goto SD
	}
SE:
	fv = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = fv
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = fv
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = fv
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = fv
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = fv
	goto w
fh:
	switch TK - 43 {
	case 0:
		a6 = 1
		goto v
	case 1:
		goto SF
	case 2:
		goto SG
	case 3:
		goto SH
	default:
		goto Sh
	case 15:
		goto SI
	}
SJ:
	pk = b4 & 64
	if pk != 0 {
		goto SK
	}
	hG = 16
SL:
	switch b4&63 - 4 {
	case 0, 1:
		goto SM
	case 2:
		goto SN
	case 3:
		goto SO
	default:
	case 5:
		hH = 8
		goto aW
	case 6:
		goto SP
	case 9:
		goto SQ
	case 14:
		goto SR
	}
	b5 = hG
y:
	a6 = b5
	goto v
SC:
	if cM != 11 {
		goto SJ
	}
	fu = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = fu
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = fu
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = fu
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = fu
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = fu
	goto w
SS:
	TK = b4 & 63
	if TK != 58 {
		goto fh
	}
	if TG&8 == 0 {
		goto fh
	}
	fw = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = fw
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = fw
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = fw
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = fw
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = fw
	goto w
SD:
	if int64(1)<<(uint(base.I64_extend_i32_u(cM))%64)&-1153352483100164100 != 0 {
		goto SS
	}
	goto SE
SK:
	hG = 32
	goto SL
aW:
	b5 = hH
	goto y
ST:
	b5 = hG
	goto y
SU:
	if pk != 0 {
		goto SV
	}
	TQ = 8
SW:
	b5 = TQ
	goto y
SX:
	b5 = 8
	goto y
SO:
	if bL&32 == 0 {
		hH = hG
		goto aW
	}
	if bL&16 == 0 {
		goto SY
	}
	TP = 8
SZ:
	b5 = TP
	goto y
SM:
	if bL&8 == 0 {
		goto S0
	}
	TO = 8
S1:
	hH = TO
	goto aW
SQ:
	if bL&256 == 0 {
		goto S2
	}
	TN = 16
S3:
	b5 = TN
	goto y
SR:
	b5 = 4
	goto y
SP:
	if bL == 0 {
		goto S4
	}
	TL = 16
S5:
	if pk != 0 {
		goto S6
	}
	TM = TL
S7:
	b5 = TM
	goto y
SN:
	switch base.I32_wrap_i64(bL)&15 - 3 {
	case 0, 3:
		goto SU
	default:
		goto ST
	case 5:
		hH = 4
		goto aW
	case 6:
		goto SX
	}
S4:
	TL = 8
	goto S5
S6:
	TM = 32
	goto S7
S2:
	TN = 32
	goto S3
S0:
	TO = 4
	goto S1
SY:
	TP = 4
	goto SZ
SV:
	TQ = 16
	goto SW
SH:
	a6 = 8
	goto v
SG:
	a6 = 4
	goto v
SF:
	a6 = 2
	goto v
SI:
	TR = 4
	a6 = TG&TR + TR
	goto v
Si:
	TS = 32
	goto Sj
fe:
	TT = b4 & 64
	switch b4&63 - 21 {
	case 0, 1, 2, 3, 4, 5, 6, 7:
		a6 = 16
		goto v
	default:
	case 11:
		goto S8
	case 19, 20, 21, 22:
		goto S9
	}
	if TT != 0 {
		goto Ta
	}
	TV = 16
Tb:
	a6 = TV
	goto v
Se:
	if int64(1)<<(uint(base.I64_extend_i32_u(cM))%64)&5222681804800 != 0 {
		goto Sg
	}
	goto Sf
S9:
	if bL&1 == 0 {
		goto Tc
	}
	TU = 8
Td:
	a6 = TU
	goto v
S8:
	a6 = base.I32_wrap_i64(int64(base.Ui64(int64(144686951436518408))>>(uint(bL<<3)%64))) << (uint(int32(uint32(TT)>>6)) % 32)
	goto v
Tc:
	TU = 4
	goto Td
Ta:
	TV = 32
	goto Tb
R4:
	fz = 0
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = fz
	if !guarded && uint64(b+1904)|(m.MemSize.Load()-uint64(b+1904+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1904))) = fz
	*(*int64)(unsafe.Add(a, uint64(b+1896))) = fz
	*(*int64)(unsafe.Add(a, uint64(b+1888))) = fz
	*(*int64)(unsafe.Add(a, uint64(b+1880))) = fz
	goto w
R5:
	TX = -128
	goto R6
R7:
	TZ = TX
	goto R8
R9:
	YK = 72057594037927936
	goto Sa
Sb:
	YL = 144115188075855872
	goto Sc
jF:
	aAj = *(*int64)(unsafe.Add(a, uint64(b)+1872))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = aAj
	aAk = *(*int64)(unsafe.Add(a, uint64(b+1896)))
	if !guarded && uint64(l0+24)|(m.MemSize.Load()-uint64(l0+24+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = aAk
	aAl = *(*int64)(unsafe.Add(a, uint64(b+1888)))
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = aAl
	aAm = *(*int64)(unsafe.Add(a, uint64(b+1880)))
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = aAm
	goto b
B:
	ei = cN
	goto aC
Te:
	avz = int32(*(*uint8)(unsafe.Add(a, uint64(l1)+48)))
	ei = base.B2i32(uint32(int32(uint32(avz)>>3)&6-2) < 4)
	goto aC
Tf:
	if cx == 52 {
		cN = hI
		goto B
	}
	goto ck
fi:
	ei = base.B2i32(pl&-4 == -32) | base.B2i32(111 < pl)
	goto aC
Tg:
	if YM == 61 {
		goto Te
	}
	goto fi
jG:
	T3 = cx - 194
	if 61 < uint32(T3) {
		goto fi
	}
	YM = base.I64_extend_i32_u(T3)
	if int64(1)<<(uint(YM)%64)&1128923563835139 == 0 {
		goto Tg
	}
	ei = 1
	goto aC
jH:
	switch cx - 5 {
	case 0, 6:
		cN = hI
		goto B
	case 1, 2, 3, 4, 5:
		goto ck
	default:
		goto Tf
	}
jf:
	T5 = 21
	goto jg
jh:
	YN = B & 4294967295
	goto ji
jj:
	T6 = -112
	goto jk
jl:
	T7 = 20
	goto jm
jn:
	T8 = 36
	goto jo
jd:
	rJ = YO & 4294967295
	goto je
}
