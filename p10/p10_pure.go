//go:build !(linux || darwin) || !arm64 && !amd64

package p10

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p9"
	"unsafe"
)

func Fn3726(m *base.Module, l0 int64, l1 int32, l2 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, O, L, n, P, Q, b, ah, o, R, d, p, q, ai, S, T int64
	var U, r, V, W, s, aj, e, X, ak, Y, t, D, u, v, Z, aa int64
	var w, al, ab, x, ac, am, y, h, an, ao, ap, E, aq, ad, z, F int64
	var G, ar, k, A, as, ae, at, N, i, f, g, af, B, H, au, I int64
	var av int64
	var aw, ax, J, ay, C, j, K, ag, az, aA, aB, aC, aD int32
	_, _ = ao, ap
	l = 0
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	if aw <= 0 {
		e = l
		goto a
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[2]) {
		panic(oob{})
	}
	O = *(*int64)(unsafe.Add(a, _consts[3]))
	L = O + int64(uint64(l0)>>6)&288230376151711680
	n = L + 8
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+8)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int64)(unsafe.Add(a, uint64(n)))
	Q = 1
	if P&Q == 0 {
		goto g
	}
	b = P - Q
h:
	if guarded && uint64(b+51) >= m.MaxMem || !guarded && uint64(b+51)|(m.MemSize.Load()-uint64(b+51+1)) >= 1<<48 {
		panic(oob{})
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint64(b+51))))
	if ax<<24 != -184549376 {
		goto b
	}
	if b == 0 {
		goto b
	}
	if !guarded && uint64(b+56)|(m.MemSize.Load()-uint64(b+56+8)) >= 1<<48 {
		panic(oob{})
	}
	ah = *(*int64)(unsafe.Add(a, uint64(b+56)))
	o = ah & -8
	if o == 0 {
		e = l
		goto a
	}
	if guarded && uint64(b+40) >= m.MaxMem || !guarded && uint64(b+40)|(m.MemSize.Load()-uint64(b+40+8)) >= 1<<48 {
		panic(oob{})
	}
	R = *(*int64)(unsafe.Add(a, uint64(b+40)))
	if R&8589934592 == 0 {
		e = l
		goto a
	}
	if guarded && uint64(b+8) >= m.MaxMem || !guarded && uint64(b+8)|(m.MemSize.Load()-uint64(b+8+8)) >= 1<<48 {
		panic(oob{})
	}
	d = *(*int64)(unsafe.Add(a, uint64(b+8)))
	if guarded && uint64(d+37) >= m.MaxMem || !guarded && uint64(d+37)|(m.MemSize.Load()-uint64(d+37+1)) >= 1<<48 {
		panic(oob{})
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint64(d+37))))
	if R&4294967296 != 0 {
		goto i
	}
	C = 8
j:
	p = (O-b)<<6 + l0
	q = 32
	if guarded && uint64(d+q) >= m.MaxMem || !guarded && uint64(d+q)|(m.MemSize.Load()-uint64(d+q+4)) >= 1<<48 {
		panic(oob{})
	}
	ai = int64(*(*uint32)(unsafe.Add(a, uint64(d+q))))
	j = base.I32_wrap_i64(int64(uint64(ai*(p&4294967295)) >> (uint(q) % 64)))
	K = int32(*(*uint8)(unsafe.Add(a, uint64(d+36))))
	if guarded && uint64(o+base.I64_extend_i32_u(C*int32(uint32(int32(uint32(base.I32_wrap_i64(p)-j)>>(uint(K)%32))+j)>>(uint(J)%32)))) >= m.MaxMem || !guarded && uint64(o+base.I64_extend_i32_u(C*int32(uint32(int32(uint32(base.I32_wrap_i64(p)-j)>>(uint(K)%32))+j)>>(uint(J)%32))))|(m.MemSize.Load()-uint64(o+base.I64_extend_i32_u(C*int32(uint32(int32(uint32(base.I32_wrap_i64(p)-j)>>(uint(K)%32))+j)>>(uint(J)%32)))+8)) >= 1<<48 {
		panic(oob{})
	}
	S = *(*int64)(unsafe.Add(a, uint64(o+base.I64_extend_i32_u(C*int32(uint32(int32(uint32(base.I32_wrap_i64(p)-j)>>(uint(K)%32))+j)>>(uint(J)%32))))))
	if S != 0 {
		s = S
		goto c
	}
	e = l
a:
	if e == 0 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if aA <= 0 {
		goto l
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	G = int64(*(*int32)(unsafe.Add(a, _consts[5])))
	if guarded && uint64(e+G<<3+1160) >= m.MaxMem || !guarded && uint64(e+G<<3+1160)|(m.MemSize.Load()-uint64(e+G<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	ar = *(*int64)(unsafe.Add(a, uint64(e+G<<3+1160)))
	k = ar - -64
m:
	A = k + 176
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+8)) >= 1<<48 {
		panic(oob{})
	}
	as = *(*int64)(unsafe.Add(a, uint64(A)))
	if as != 2319296 {
		goto n
	}
o:
	ae = k + 176
	at = *(*int64)(unsafe.Add(a, uint64(ae)))
	N = base.I64_extend_i32_s(l2)
	m.StepsLeft = c - 1
	Fn3014(m, at, l1, N)
	a = m.M
	c = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, _consts[1]))
	if 0 < aB {
		goto p
	}
d:
	m.StepsLeft = c
	return
c:
	if guarded && uint64(s+16) >= m.MaxMem || !guarded && uint64(s+16)|(m.MemSize.Load()-uint64(s+16+8)) >= 1<<48 {
		panic(oob{})
	}
	aj = *(*int64)(unsafe.Add(a, uint64(s+16)))
	e = aj
	goto a
b:
	T = *(*int64)(unsafe.Add(a, uint64(n)))
	U = 1
	if T&U == 0 {
		goto q
	}
	r = T - U
r:
	if guarded && uint64(r+56) >= m.MaxMem || !guarded && uint64(r+56)|(m.MemSize.Load()-uint64(r+56+8)) >= 1<<48 {
		panic(oob{})
	}
	V = *(*int64)(unsafe.Add(a, uint64(r+56)))
	if base.I32_wrap_i64(V)&1 != 0 {
		e = l
		goto a
	}
	W = V & -8
	if W == 0 {
		e = l
		goto a
	}
	s = W
	goto c
g:
	b = L
	goto h
i:
	if guarded && uint64(d+24) >= m.MaxMem || !guarded && uint64(d+24)|(m.MemSize.Load()-uint64(d+24+4)) >= 1<<48 {
		panic(oob{})
	}
	ay = *(*int32)(unsafe.Add(a, uint64(d+24)))
	C = ay
	goto j
q:
	r = L
	goto r
k:
	X = base.I64_extend_i32_s(l2)
	ag = m.G2
	m.G2 = 0
	ak = m.G1
	Y = 12
	t = ak + Y
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+4)) >= 1<<48 {
		panic(oob{})
	}
	D = int64(*(*uint32)(unsafe.Add(a, uint64(t))))
	if guarded && uint64(D<<3+12018992) >= m.MaxMem || !guarded && uint64(D<<3+12018992)|(m.MemSize.Load()-uint64(D<<3+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	u = *(*int64)(unsafe.Add(a, uint64(D<<3+12018992)))
	if !guarded && m.MemSize.Load() < uint64(_consts[6]) {
		panic(oob{})
	}
	v = *(*int64)(unsafe.Add(a, _consts[7]))
	Z = base.I64_extend_i32_u(l1)
	aa = v + Z + 1
	w = u + aa
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+1)) >= 1<<48 {
		panic(oob{})
	}
	al = int64(*(*int8)(unsafe.Add(a, uint64(w))))
	if uint32(l1-5) < 2 {
		goto s
	}
	ab = X
t:
	x = al + ab
	ac = x >> 63
	if guarded && uint64(u+v) >= m.MaxMem || !guarded && uint64(u+v)|(m.MemSize.Load()-uint64(u+v+1)) >= 1<<48 {
		panic(oob{})
	}
	am = int64(*(*int8)(unsafe.Add(a, uint64(u+v))))
	if am < x^ac-ac {
		goto u
	}
	ad = x
	z = w
v:
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z))) = uint8(ad)
	if ag != 1 {
		goto e
	}
	F = m.G3
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+4)) >= 1<<48 {
		panic(oob{})
	}
	az = *(*int32)(unsafe.Add(a, uint64(F)))
	if az == 0 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn166(m)
	a = m.M
	c = m.StepsLeft
w:
	m.StepsLeft = c
	return
s:
	ab = X >> (uint(Y) % 64)
	goto t
u:
	y = 3
	h = Z << (uint(y) % 64)
	an = 0
	if guarded && uint64(h+2322760) >= m.MaxMem || !guarded && uint64(h+2322760)|(m.MemSize.Load()-uint64(h+2322760+8)) >= 1<<48 {
		panic(oob{})
	}
	ao = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(h+2322760))), base.Ui64(x)))
	if guarded && uint64(h+1172224) >= m.MaxMem || !guarded && uint64(h+1172224)|(m.MemSize.Load()-uint64(h+1172224+8)) >= 1<<48 {
		panic(oob{})
	}
	ap = int64(base.AtomicRmwAddU64((*uint64)(unsafe.Add(a, uint64(h+1172224))), base.Ui64(x)))
	E = int64(*(*uint32)(unsafe.Add(a, uint64(t))))
	if guarded && uint64(E<<(uint(y)%64)+12018992) >= m.MaxMem || !guarded && uint64(E<<(uint(y)%64)+12018992)|(m.MemSize.Load()-uint64(E<<(uint(y)%64)+12018992+8)) >= 1<<48 {
		panic(oob{})
	}
	aq = *(*int64)(unsafe.Add(a, uint64(E<<(uint(y)%64)+12018992)))
	ad = an
	z = aq + aa
	goto v
e:
	m.G2 = ag
	goto w
l:
	k = 2322496
	goto m
n:
	*(*int64)(unsafe.Add(a, uint64(A))) = 2319296
	goto o
f:
	if guarded && uint64(i+2904) >= m.MaxMem || !guarded && uint64(i+2904)|(m.MemSize.Load()-uint64(i+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	I = int64(*(*int32)(unsafe.Add(a, uint64(i+2904))))
	if guarded && uint64(f+I<<3+1160) >= m.MaxMem || !guarded && uint64(f+I<<3+1160)|(m.MemSize.Load()-uint64(f+I<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	av = *(*int64)(unsafe.Add(a, uint64(f+I<<3+1160)))
	m.StepsLeft = c - 1
	Fn3719(m, av, l1, N)
	a = m.M
	c = m.StepsLeft
	goto d
p:
	i = *(*int64)(unsafe.Add(a, uint64(ae)))
	if guarded && uint64(k+-64) >= m.MaxMem || !guarded && uint64(k+-64)|(m.MemSize.Load()-uint64(k+-64+8)) >= 1<<48 {
		panic(oob{})
	}
	f = *(*int64)(unsafe.Add(a, uint64(k+-64)))
	if f == 0 {
		goto f
	}
	if guarded && uint64(f+76) >= m.MaxMem || !guarded && uint64(f+76)|(m.MemSize.Load()-uint64(f+76+1)) >= 1<<48 {
		panic(oob{})
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint64(f+76))))
	if aC&16 == 0 {
		goto f
	}
	g = f
x:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if guarded && uint64(g+76) >= m.MaxMem || !guarded && uint64(g+76)|(m.MemSize.Load()-uint64(g+76+1)) >= 1<<48 {
		panic(oob{})
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint64(g+76))))
	if aD&16 == 0 {
		B = g
		goto y
	}
	if !guarded && uint64(g+184)|(m.MemSize.Load()-uint64(g+184+8)) >= 1<<48 {
		panic(oob{})
	}
	af = *(*int64)(unsafe.Add(a, uint64(g+184)))
	if af != 0 {
		g = af
		goto x
	}
	B = 0
y:
	if guarded && uint64(i+2904) >= m.MaxMem || !guarded && uint64(i+2904)|(m.MemSize.Load()-uint64(i+2904+4)) >= 1<<48 {
		panic(oob{})
	}
	H = int64(*(*int32)(unsafe.Add(a, uint64(i+2904))))
	if guarded && uint64(B+H<<3+1160) >= m.MaxMem || !guarded && uint64(B+H<<3+1160)|(m.MemSize.Load()-uint64(B+H<<3+1160+8)) >= 1<<48 {
		panic(oob{})
	}
	au = *(*int64)(unsafe.Add(a, uint64(B+H<<3+1160)))
	m.StepsLeft = c - 1
	Fn3719(m, au, l1, N)
	a = m.M
	c = m.StepsLeft
	goto d
}
func Fn8879(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64 {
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
	jW = 528304
	jX = 528448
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
	*(*int64)(unsafe.Add(a, uint64(l0))) = 528496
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
	jY = 529024
	jZ = 529152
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
	*(*int64)(unsafe.Add(a, uint64(a3))) = 529184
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
	j0 = 529456
	j1 = 529680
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
	*(*int64)(unsafe.Add(a, uint64(a5))) = 529744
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
	if guarded && uint64(aW+527308) >= m.MaxMem || !guarded && uint64(aW+527308)|(m.MemSize.Load()-uint64(aW+527308+4)) >= 1<<48 {
		panic(oob{})
	}
	LN = *(*int32)(unsafe.Add(a, uint64(aW+527308)))
	if guarded && uint64(aW+527304) >= m.MaxMem || !guarded && uint64(aW+527304)|(m.MemSize.Load()-uint64(aW+527304+4)) >= 1<<48 {
		panic(oob{})
	}
	LO = *(*int32)(unsafe.Add(a, uint64(aW+527304)))
	AE = AD*LN + LO
	if guarded && uint64(aW+527296) >= m.MaxMem || !guarded && uint64(aW+527296)|(m.MemSize.Load()-uint64(aW+527296+4)) >= 1<<48 {
		panic(oob{})
	}
	LP = *(*int32)(unsafe.Add(a, uint64(aW+527296)))
	LQ = *(*int32)(unsafe.Add(a, uint64(aW+527300)))
	if uint32(int32(uint32(AE)>>5)+AE) < uint32(LP+LQ*AD) {
		goto co
	}
	m.StepsLeft = b - 1
	jS = Fn8857(m, da, gg, o, on)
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
	Dk = Fn8862(m, fa, N, gg+jS, o-jS, da, lM)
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
	C8 = Fn8862(m, aU, N, g, o, an, lM)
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
	a1 = 527552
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
	a1 = 527552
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
	rt = 527552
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
	e6 = 527552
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
	C7 = Fn8861(m, aU, N, g, o, an, lM)
	a = m.M
	b = m.StepsLeft
	rY = C7
	goto ct
cl:
	m.StepsLeft = b - 1
	jL = Fn8857(m, da, gg, o, on)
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
	fj = 527552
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
	jR = Fn8858(m, da, gg, o, on, 2560)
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
	Dj = Fn8861(m, fa, N, gg+jR, o-jR, da, lM)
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
	sT = Fn8885(m, aL, aL+124, aL+120, fo, sJ)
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
	Fn8877(m, fp, aL, Mb, jW, jX, AM, oE)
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
	s2 = Fn8885(m, aM, aM+124, aM+120, fr, sU)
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
	Fn8877(m, fq, aM, Mg, jY, jZ, AR, oE)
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
	tb = Fn8885(m, aN, aN+124, aN+120, ft, s3)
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
	Fn8877(m, fs, aN, Ml, j0, j1, AW, oE)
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
	if guarded && uint64(base.I64_extend_i32_u(lS)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lS)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lS)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	DJ = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lS)<<2+530272))))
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
	if guarded && uint64(base.I64_extend_i32_u(lT)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lT)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lT)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	DK = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lT)<<2+530272))))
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
	if guarded && uint64(base.I64_extend_i32_u(lU)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(lU)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(lU)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	DL = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(lU)<<2+530272))))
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
	bc = 530272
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
	bf = 530272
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
		if uint64(ax+48)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(mZ+40)+uint64(_consts[8]) >= m.MaxMem {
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
	tt = 530400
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
	ty = 530400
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
	tE = 530400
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
	tT = 530400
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
	tY = 530400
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
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = 530400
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
	*(*int64)(unsafe.Add(a, uint64(d)+160)) = 530400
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
	FG = Fn8880(m, h, aY, d+120, d+456, gD, ab, a7, aq)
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
	FC = Fn8881(m, h, aY, uT, d+96, d+456, gD, ab, a7, aq)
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
	Fy = Fn8880(m, aw, aY, d+72, d+456, oT, ab, a7, aq)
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
		if uint64(p+48)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(mX+40)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(l0+30412)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(mV+40)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(p+32)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(C+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fB+530416) >= m.MaxMem || !guarded && uint64(fB+530416)|(m.MemSize.Load()-uint64(fB+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	Ez = int64(*(*uint32)(unsafe.Add(a, uint64(fB+530416))))
	kr = C + Ez
	if guarded && uint64(kr) >= m.MaxMem || !guarded && uint64(kr)|(m.MemSize.Load()-uint64(kr+4)) >= 1<<48 {
		panic(oob{})
	}
	ML = *(*int32)(unsafe.Add(a, uint64(kr)))
	if !guarded && uint64(r+4)|(m.MemSize.Load()-uint64(r+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r+4))) = ML
	if !guarded && uint64(fB+530448)|(m.MemSize.Load()-uint64(fB+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	EA = int64(*(*int32)(unsafe.Add(a, uint64(fB+530448))))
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
		if uint64(D+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fD+530416) >= m.MaxMem || !guarded && uint64(fD+530416)|(m.MemSize.Load()-uint64(fD+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	EX = int64(*(*uint32)(unsafe.Add(a, uint64(fD+530416))))
	kv = D + EX
	if guarded && uint64(kv) >= m.MaxMem || !guarded && uint64(kv)|(m.MemSize.Load()-uint64(kv+4)) >= 1<<48 {
		panic(oob{})
	}
	MQ = *(*int32)(unsafe.Add(a, uint64(kv)))
	if !guarded && uint64(s+4)|(m.MemSize.Load()-uint64(s+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(s+4))) = MQ
	if !guarded && uint64(fD+530448)|(m.MemSize.Load()-uint64(fD+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	EY = int64(*(*int32)(unsafe.Add(a, uint64(fD+530448))))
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
		if uint64(E+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fF+530416) >= m.MaxMem || !guarded && uint64(fF+530416)|(m.MemSize.Load()-uint64(fF+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	Fl = int64(*(*uint32)(unsafe.Add(a, uint64(fF+530416))))
	kA = E + Fl
	if guarded && uint64(kA) >= m.MaxMem || !guarded && uint64(kA)|(m.MemSize.Load()-uint64(kA+4)) >= 1<<48 {
		panic(oob{})
	}
	MV = *(*int32)(unsafe.Add(a, uint64(kA)))
	if !guarded && uint64(t+4)|(m.MemSize.Load()-uint64(t+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(t+4))) = MV
	if !guarded && uint64(fF+530448)|(m.MemSize.Load()-uint64(fF+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	Fm = int64(*(*int32)(unsafe.Add(a, uint64(fF+530448))))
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
		if uint64(az+48)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(m7+40)+uint64(_consts[8]) >= m.MaxMem {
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
	Hc = Fn8880(m, i, aY, d+48, d+456, hr, ab, a7, aq)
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
	G8 = Fn8881(m, i, aY, wb, d+24, d+456, hr, ab, a7, aq)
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
	G4 = Fn8880(m, ay, aY, d, d+456, pf, ab, a7, aq)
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
		if uint64(q+48)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(m5+40)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(l0+30412)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(m3+40)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(q+32)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(F+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fI+530416) >= m.MaxMem || !guarded && uint64(fI+530416)|(m.MemSize.Load()-uint64(fI+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	F4 = int64(*(*uint32)(unsafe.Add(a, uint64(fI+530416))))
	kK = F + F4
	if guarded && uint64(kK) >= m.MaxMem || !guarded && uint64(kK)|(m.MemSize.Load()-uint64(kK+4)) >= 1<<48 {
		panic(oob{})
	}
	Nk = *(*int32)(unsafe.Add(a, uint64(kK)))
	if !guarded && uint64(u+4)|(m.MemSize.Load()-uint64(u+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u+4))) = Nk
	if !guarded && uint64(fI+530448)|(m.MemSize.Load()-uint64(fI+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	F5 = int64(*(*int32)(unsafe.Add(a, uint64(fI+530448))))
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
		if uint64(G+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fK+530416) >= m.MaxMem || !guarded && uint64(fK+530416)|(m.MemSize.Load()-uint64(fK+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	Gs = int64(*(*uint32)(unsafe.Add(a, uint64(fK+530416))))
	kO = G + Gs
	if guarded && uint64(kO) >= m.MaxMem || !guarded && uint64(kO)|(m.MemSize.Load()-uint64(kO+4)) >= 1<<48 {
		panic(oob{})
	}
	Np = *(*int32)(unsafe.Add(a, uint64(kO)))
	if !guarded && uint64(v+4)|(m.MemSize.Load()-uint64(v+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+4))) = Np
	if !guarded && uint64(fK+530448)|(m.MemSize.Load()-uint64(fK+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	Gt = int64(*(*int32)(unsafe.Add(a, uint64(fK+530448))))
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
		if uint64(H+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fM+530416) >= m.MaxMem || !guarded && uint64(fM+530416)|(m.MemSize.Load()-uint64(fM+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	GQ = int64(*(*uint32)(unsafe.Add(a, uint64(fM+530416))))
	kT = H + GQ
	if guarded && uint64(kT) >= m.MaxMem || !guarded && uint64(kT)|(m.MemSize.Load()-uint64(kT+4)) >= 1<<48 {
		panic(oob{})
	}
	Nu = *(*int32)(unsafe.Add(a, uint64(kT)))
	if !guarded && uint64(w+4)|(m.MemSize.Load()-uint64(w+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(w+4))) = Nu
	if !guarded && uint64(fM+530448)|(m.MemSize.Load()-uint64(fM+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	GR = int64(*(*int32)(unsafe.Add(a, uint64(fM+530448))))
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
	if guarded && uint64(base.I64_extend_i32_u(mc)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mc)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mc)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	Hl = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mc)<<2+530272))))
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
	if guarded && uint64(base.I64_extend_i32_u(md)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(md)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(md)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	Hm = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(md)<<2+530272))))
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
	if guarded && uint64(base.I64_extend_i32_u(me)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(me)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(me)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	Hn = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(me)<<2+530272))))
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
		if uint64(aA+48)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(nj+40)+uint64(_consts[8]) >= m.MaxMem {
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
	w4 = 530400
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
	w7 = 530400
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
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 530400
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
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 530400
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
	bm = 530272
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
		if uint64(aD+48)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(np+40)+uint64(_consts[8]) >= m.MaxMem {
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
	IL = Fn8880(m, aB, ex, c+32, c+192, iJ, bg, ia, dq)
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
	IH = Fn8881(m, n, ex, xr, c+56, c+192, nd, bg, ia, dq)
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
		if uint64(l0+30412)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(nm+40)+uint64(_consts[8]) >= m.MaxMem {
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
	bj = 530272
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
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 530400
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
		if uint64(I+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fP+530416) >= m.MaxMem || !guarded && uint64(fP+530416)|(m.MemSize.Load()-uint64(fP+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	H0 = int64(*(*uint32)(unsafe.Add(a, uint64(fP+530416))))
	k9 = I + H0
	if guarded && uint64(k9) >= m.MaxMem || !guarded && uint64(k9)|(m.MemSize.Load()-uint64(k9+4)) >= 1<<48 {
		panic(oob{})
	}
	NC = *(*int32)(unsafe.Add(a, uint64(k9)))
	if !guarded && uint64(x+4)|(m.MemSize.Load()-uint64(x+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(x+4))) = NC
	if !guarded && uint64(fP+530448)|(m.MemSize.Load()-uint64(fP+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	H1 = int64(*(*int32)(unsafe.Add(a, uint64(fP+530448))))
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
		if uint64(af+32)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(J+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fT+530416) >= m.MaxMem || !guarded && uint64(fT+530416)|(m.MemSize.Load()-uint64(fT+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	Iu = int64(*(*uint32)(unsafe.Add(a, uint64(fT+530416))))
	lj = J + Iu
	if guarded && uint64(lj) >= m.MaxMem || !guarded && uint64(lj)|(m.MemSize.Load()-uint64(lj+4)) >= 1<<48 {
		panic(oob{})
	}
	NZ = *(*int32)(unsafe.Add(a, uint64(lj)))
	if !guarded && uint64(y+4)|(m.MemSize.Load()-uint64(y+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(y+4))) = NZ
	if !guarded && uint64(fT+530448)|(m.MemSize.Load()-uint64(fT+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	Iv = int64(*(*int32)(unsafe.Add(a, uint64(fT+530448))))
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
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 530400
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
	*(*int64)(unsafe.Add(a, uint64(c)+96)) = 530400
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
	Jz = Fn8880(m, aC, ex, c+8, c+192, iJ, bg, ia, dq)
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
		if uint64(K+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(fW+530416) >= m.MaxMem || !guarded && uint64(fW+530416)|(m.MemSize.Load()-uint64(fW+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	Jm = int64(*(*uint32)(unsafe.Add(a, uint64(fW+530416))))
	ls = K + Jm
	if guarded && uint64(ls) >= m.MaxMem || !guarded && uint64(ls)|(m.MemSize.Load()-uint64(ls+4)) >= 1<<48 {
		panic(oob{})
	}
	N5 = *(*int32)(unsafe.Add(a, uint64(ls)))
	if !guarded && uint64(z+4)|(m.MemSize.Load()-uint64(z+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+4))) = N5
	if !guarded && uint64(fW+530448)|(m.MemSize.Load()-uint64(fW+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	Jn = int64(*(*int32)(unsafe.Add(a, uint64(fW+530448))))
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
	if guarded && uint64(base.I64_extend_i32_u(mq)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mq)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mq)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	JM = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mq)<<2+530272))))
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
	if guarded && uint64(base.I64_extend_i32_u(mr)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(mr)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(mr)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	JN = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(mr)<<2+530272))))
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
	if guarded && uint64(base.I64_extend_i32_u(ms)<<2+530272) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ms)<<2+530272)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ms)<<2+530272+4)) >= 1<<48 {
		panic(oob{})
	}
	JO = int64(*(*uint32)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ms)<<2+530272))))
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
	bp = 530272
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
		if uint64(aF+48)+uint64(_consts[8]) >= m.MaxMem {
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
		if uint64(nA+40)+uint64(_consts[8]) >= m.MaxMem {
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
	zb = 530400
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
	ze = 530400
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
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = 530400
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
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = 530400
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
	*(*int64)(unsafe.Add(a, uint64(f)+48)) = 530400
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
	KE = Fn8880(m, aE, nt, f+8, f+144, p0, nu, yX, p1)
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
		if uint64(L+32)+uint64(_consts[8]) >= m.MaxMem {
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
	if guarded && uint64(f1+530416) >= m.MaxMem || !guarded && uint64(f1+530416)|(m.MemSize.Load()-uint64(f1+530416+4)) >= 1<<48 {
		panic(oob{})
	}
	Kr = int64(*(*uint32)(unsafe.Add(a, uint64(f1+530416))))
	lH = L + Kr
	if guarded && uint64(lH) >= m.MaxMem || !guarded && uint64(lH)|(m.MemSize.Load()-uint64(lH+4)) >= 1<<48 {
		panic(oob{})
	}
	Oe = *(*int32)(unsafe.Add(a, uint64(lH)))
	if !guarded && uint64(A+4)|(m.MemSize.Load()-uint64(A+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(A+4))) = Oe
	if !guarded && uint64(f1+530448)|(m.MemSize.Load()-uint64(f1+530448+4)) >= 1<<48 {
		panic(oob{})
	}
	Ks = int64(*(*int32)(unsafe.Add(a, uint64(f1+530448))))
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
func Fn17996(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var Od, Oe, Of, Og, Oh, do, oF, cz, oG, vE, O, fG, ig, agA, agB, Oi int32
	var H0, Oj, Ok, Ol, agC, vF, Om, ih, agD, On, agE, Oo, Op, Oq, dp, Or int32
	var H1, H2, agF, oH, agG, H3, Os, Ot, agH, Ou, Ov, H4, ii, agI, oI, ij int32
	var H5, Ow, Ox, agJ, Oy, Oz, H6, ik, agK, dq, OA, H7, oJ, agL, il, OB int32
	var agM, OC, oK, im, OD, agN, OE, agO, OF, OG, agP, vG, OH, oL, agQ, OI int32
	var agR, oM, in, OJ, agS, OK, agT, OL, OM, agU, vH, vI, vJ, ON, agV, oN int32
	var io, OO, agW, OP, agX, OQ, OR, agY, vK, OS, agZ, ag0, ag1, OT, dr, vL int32
	var ds, G, fH, ip, ag2, ag3, H8, fI, iq, ir, oO, H9, OU, OV, ag4, ag5 int32
	var OW, OX, ag6, ag7, ag8, ag9, aha, OY, OZ, ahb, ahc, ahd, ahe, ahf, ahg, ahh int32
	var ahi, O0, O1, ahj, ahk, O2, O3, O4, ahl, ahm, ahn, aho, ahp, ahq, vM, O5 int32
	var is, ahr, O6, ahs, O7, O8, Ia, Ib, O9, Pa, vN, Pb, Pc, aht, Ic, Pd int32
	var Pe, bT, H, dt, it, ahu, ahv, Id, fJ, iu, iv, oP, Ie, Pf, Pg, ahw int32
	var ahx, Ph, Pi, ahy, ahz, ahA, ahB, ahC, Pj, Pk, ahD, ahE, ahF, ahG, ahH, ahI int32
	var ahJ, ahK, Pl, Pm, ahL, ahM, Pn, Po, Pp, ahN, ahO, ahP, ahQ, ahR, ahS, vO int32
	var Pq, iw, ahT, Pr, ahU, Ps, Pt, ahV, ahW, ahX, Pu, Pv, oQ, ahY, Pw, If int32
	var Ig, Px, vP, Ih, ahZ, ah0, Py, fK, cA, Ii, Pz, ah1, PA, ah2, PB, ah3 int32
	var du, ah4, Ij, ah5, ah6, PC, PD, PE, ah7, vQ, fL, cB, Ik, ah8, ah9, ix int32
	var aia, aib, aic, aid, aie, aif, aig, aih, aii, aij, aik, ail, aim, ain, aio, aip int32
	var aiq, air, ais, ait, aiu, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD, aiE, aiF int32
	var aiG, aiH, aiI, aiJ, aiK, aiL, aiM, aiN, aiO, aiP, aiQ, aiR, aiS, aiT, aiU, aiV int32
	var aiW, aiX, aiY, aiZ, ai0, ai1, ai2, ai3, ai4, ai5, ai6, PF, ai7, PG, PH, PI int32
	var ai8, PJ, ai9, aja, ajb, ajc, ajd, aje, ajf, ajg, ajh, aji, ajj, ajk, ajl, ajm int32
	var ajn, ajo, ajp, ajq, ajr, ajs, ajt, aju, PK, ajv, ajw, PL, PM, ajx, ajy, ajz int32
	var ajA, ajB, ajC, PN, ajD, ajE, PO, ajF, ajG, ajH, ajI, ajJ, ajK, ajL, ajM, ajN int32
	var ajO, ajP, ajQ, ajR, ajS, ajT, ajU, ajV, ajW, ajX, ajY, ajZ, PP, aj0, aj1, aj2 int32
	var aj3, aj4, aj5, aj6, aj7, aj8, aj9, aka, akb, vR, akc, PQ, akd, ake, akf, akg int32
	var akh, aki, akj, akk, oR, vS, akl, akm, akn, ako, akp, akq, akr, aks, akt, aku int32
	var akv, akw, akx, aky, akz, akA, akB, akC, akD, akE, akF, akG, akH, akI, akJ, akK int32
	var akL, akM, akN, akO, akP, akQ, akR, akS, akT, akU, PR, akV, akW, akX, akY, akZ int32
	var ak0, ak1, ak2, ak3, ak4, ak5, ak6, ak7, ak8, ak9, ala, alb, alc, Il, ald, ale int32
	var PS, alf, alg, alh, ali, alj, alk, all, alm, aln, PT, alo, PU, alp, alq, alr int32
	var als, alt, alu, alv, alw, alx, aly, alz, alA, alB, alC, alD, alE, alF, alG, alH int32
	var alI, alJ, alK, alL, alM, alN, alO, alP, alQ, alR, alS, alT, alU, alV, alW, alX int32
	var alY, alZ, al0, al1, al2, al3, al4, al5, al6, al7, al8, al9, ama, amb, amc, amd int32
	var ame, amf, amg, amh, PV, PW, ami, amj, PX, PY, amk, PZ, P0, aml, amm, P1 int32
	var P2, amn, P3, P4, P5, amo, amp, P6, P7, amq, Im, In, Io, Ip, Iq, amr int32
	var ams, amt, amu, amv, amw, amx, amy, amz, amA, amB, amC, amD, amE, amF, amG, amH int32
	var amI, amJ, amK, amL, Ir, amM, amN, vT, amO, amP, amQ, amR, amS, amT, P8, amU int32
	var P9, Qa, Is, amV, amW, amX, Qb, amY, amZ, am0, am1, am2, am3, oS, vU, am4 int32
	var am5, am6, am7, am8, P, fM, iy, am9, ana, Qc, It, Qd, Qe, Qf, anb, vV int32
	var Qg, iz, anc, Qh, and, Qi, Qj, dv, dw, Qk, Ql, Qm, Qn, Qo, Qp, Qq int32
	var Qr, ane, Qs, anf, Qt, ang, Qu, anh, Qv, ani, Qw, anj, Qx, ank, Qy, anl int32
	var Qz, QA, QB, QC, QD, QE, QF, QG, QH, anm, ann, dx, QI, QJ, QK, QL int32
	var ano, anp, anq, anr, ans, ant, anu, anv, anw, anx, anz, anA, QM, anB, anC, anD int32
	var anE, anF, anG, QN, anH, anI, anJ, anK, anL, anM, anN, anO, anP, anQ, anR, anS int32
	var anT, anU, anV, anW, anX, anY, anZ, an0, an1, an2, an3, an4, an5, an6, an7, an8 int32
	var an9, aoa, aob, aoc, aod, aoe, aof, aog, aoh, aoi, aoj, aok, aol, aom, aon, aoo int32
	var aop, aoq, aor, Iu, aos, aot, QO, aou, aov, aow, aox, aoy, aoz, aoA, aoB, aoC int32
	var aoD, aoE, aoF, aoG, aoH, aoI, aoJ, aoK, aoL, aoM, aoN, aoO, aoP, aoQ, aoR, aoS int32
	var aoT, aoU, aoV, aoW, aoX, aoY, aoZ, ao0, ao1, ao2, ao3, ao4, ao5, ao6, ao7, ao8 int32
	var ao9, Iv, apa, apb, QP, apc, apd, ape, apf, apg, aph, api, apj, apk, apl, apm int32
	var apn, apo, app, apq, vW, apr, aps, Iw, apt, apu, QQ, apv, apw, apx, apy, apz int32
	var apA, apB, apC, apD, apE, apF, apG, apH, apI, apJ, apK, apL, oT, apM, apN, vX int32
	var apO, apP, Ix, apQ, apR, QR, apS, apT, apU, apV, apW, apX, apY, apZ, ap0, ap1 int32
	var ap2, ap3, ap4, ap5, ap6, ap7, ap8, ap9, aqa, aqb, aqc, aqd, aqe, aqf, aqg, aqh int32
	var Iy, QS, Iz, aqi, aqj, aqk, aql, aqm, aqn, aqo, aqp, aqq, aqr, aqs, aqt, aqu int32
	var aqv, aqw, aqx, aqy, aqz, aqA, aqB, aqC, aqD, aqE, aqF, aqG, aqH, aqI, aqJ, aqK int32
	var aqL, aqM, aqN, aqO, aqP, aqQ, aqR, aqS, aqT, aqU, aqV, aqW, aqX, aqY, aqZ, aq0 int32
	var aq1, aq2, aq3, aq4, aq5, aq6, aq7, QT, QU, vY, aq8, QV, oU, QW, vZ, aq9 int32
	var ara, QX, IA, QY, v0, arb, QZ, Q0, Q1, iA, v1, arc, ard, are, arf, arg int32
	var arh, oV, v2, ari, arj, ark, arl, arm, arn, oW, v3, aro, arp, arq, arr, ars int32
	var art, aru, arv, oX, iB, v4, v5, IB, Q2, arw, IC, ID, v6, IE, Q3, IF int32
	var bU, bV, dy, bW, IG, bn, bX, bY, dz, arx, ary, oY, arz, arA, arB, arC int32
	var arD, arE, arF, arG, arH, arI, arJ, arK, arL, arM, arN, Q4, Q5, Q6, Q7, Q8 int32
	var Q9, Ra, Rb, arO, Rc, arP, Rd, arQ, Re, arR, Rf, arS, Rg, arT, Rh, arU int32
	var Ri, arV, Rj, v7, Rk, bZ, Rl, Rm, arW, arX, arY, arZ, ar0, ar1, ar2, ar3 int32
	var ar4, v8, ar5, IH, ar6, Rn, ar7, ar8, ar9, asa, asb, asc, asd, ase, asf, asg int32
	var ash, asi, asj, ask, asl, asm, asn, aso, asp, asq, asr, ass, ast, asu, asv, asw int32
	var asx, asy, asz, Ro, asA, Rp, Rq, asB, Rr, asC, asD, asE, cP, asF, asG, dA int32
	var asH, fN, asI, iC, asJ, oZ, asK, v9, asL, II, asM, Rs, asN, asO, asP, Rt int32
	var asQ, asR, Ru, Rv, asS, asT, asU, asV, asW, Rw, asX, asY, Rx, asZ, as0, as1 int32
	var as2, IJ, as3, as4, Ry, as5, as6, as7, as8, as9, ata, atb, atc, atd, Rz, ate int32
	var atf, atg, ath, ati, atj, atk, atl, atm, atn, ato, atp, atq, RA, atr, ats, att int32
	var atu, atv, atw, atx, aty, atz, RB, atA, atB, atC, atD, RC, atE, atF, atG, atH int32
	var atI, IK, atJ, RD, atK, atL, atM, atN, atO, atP, atQ, atR, atS, atT, atU, atV int32
	var atW, atX, atY, atZ, at0, at1, at2, at3, at4, at5, at6, at7, at8, at9, aua, aub int32
	var auc, aud, aue, auf, aug, auh, aui, auj, auk, aul, aum, aun, auo, aup, auq, aur int32
	var aus, aut, auu, auv, auw, aux, auy, RE, RF, I, fO, iD, auz, auA, IL, fP int32
	var iE, iF, o0, IM, RG, RH, auB, auC, RI, RJ, auD, auE, auF, auG, auH, RK int32
	var RL, auI, auJ, auK, auL, auM, auN, auO, auP, RM, RN, auQ, auR, RO, RP, RQ int32
	var auS, auT, auU, auV, auW, auX, wa, RR, iG, auY, RS, auZ, RT, RU, b0, au0 int32
	var au1, RV, au2, au3, RW, o1, au4, au5, au6, au7, au8, wb, IN, au9, RX, o2 int32
	var ava, avb, avc, avd, RY, RZ, R0, ave, bi, R1, IO, avf, IP, IQ, avg, avh int32
	var IR, avi, IS, IT, avj, R2, avk, R3, avl, avm, R4, avn, R5, IU, R6, R7 int32
	var avo, iH, R8, avp, R9, IV, avq, Sa, Sb, IW, Sc, avr, E, avs, avt, avu int32
	var avv, avw, avx, avy, avz, avA, avB, avC, avD, avE, avF, avG, avH, avI, avJ, avK int32
	var avL, avM, avN, avO, avP, avQ, avR, avS, avT, avU, avV, avW, avX, avY, avZ, Sd int32
	var Se, av0, Sf, av1, wc, av2, av3, av4, av5, IX, av6, av7, av8, av9, awa, awb int32
	var awc, awd, awe, wd, Sg, awf, awg, Sh, Si, Sj, awh, awi, awj, awk, IY, awl int32
	var awm, awn, we, awo, awp, awq, wf, wg, awr, aws, awt, awu, wh, Sk, wi, awv int32
	var aww, awx, IZ, awy, awz, awA, wj, awB, awC, awD, wk, wl, awE, awF, awG, wm int32
	var wn, awH, awI, awJ, I0, awK, awL, awM, wo, awN, awO, awP, wp, wq, awQ, awR int32
	var awS, wr, ws, awT, awU, awV, I1, awW, awX, awY, wt, awZ, aw0, aw1, wu, wv int32
	var aw2, aw3, aw4, ww, Sl, aw5, aw6, aw7, iI, aw8, aw9, Sm, iJ, Sn, So, axa int32
	var axb, Sp, I2, axc, Sq, Sr, axd, axe, axf, axg, axh, axi, Ss, axj, St, Su int32
	var axk, Sv, by, Sw, axl, Sx, Sy, axm, b1, axn, axo, Sz, axp, axq, SA, o3 int32
	var axr, axs, axt, axu, axv, wx, I3, axw, SB, o4, axx, axy, axz, axA, SC, SD int32
	var SE, axB, bj, SF, SG, SH, axC, SI, SJ, SK, axD, SL, SM, SN, o5, axE int32
	var axF, o6, SO, o7, o8, o9, pa, pb, pc, axG, axH, axI, axJ, axK, axL, axM int32
	var axN, axO, axP, axQ, axR, axS, axT, axU, axV, axW, axX, axY, axZ, ax0, ax1, SP int32
	var ax2, ax3, ax4, ax5, ax6, ax7, ax8, ax9, aya, ayb, ayc, ayd, aye, ayf, ayg, ayh int32
	var ayi, ayj, ayk, ayl, aym, ayn, ayo, ayp, ayq, ayr, ays, ayt, ayu, ayv, ayw, ayx int32
	var ayy, ayz, ayA, ayB, ayC, ayD, fQ, fR, pd, fS, pe, pf, ayE, ayF, ayG, ayH int32
	var ayI, ayJ, ayK, ayL, I4, SQ, I5, ayM, ayN, ayO, ayP, ayQ, ayR, ayS, ayT, ayU int32
	var ayV, ayW, ayX, ayY, ayZ, ay0, ay1, ay2, ay3, ay4, ay5, ay6, ay7, ay8, ay9, aza int32
	var azb, azc, azd, aze, azf, azg, azh, azi, azj, azk, azl, azm, azn, azo, azp, azq int32
	var azr, azs, azt, azu, azv, azw, azx, azy, azz, azA, pg, wy, azB, azC, azD, azE int32
	var azF, azG, SR, SS, wz, azH, ST, ph, SU, wA, azI, azJ, SV, I6, SW, wB int32
	var azK, SX, SY, SZ, iK, wC, azL, azM, azN, azO, azP, azQ, pi, wD, azR, azS int32
	var azT, azU, azV, azW, iL, iM, pj, I7, wE, pk, S0, azX, azY, azZ, pl, az0 int32
	var pm, az1, pn, az2, po, wF, az3, az4, az5, az6, az7, az8, S1, S2, az9, wG int32
	var wH, S3, wI, pp, S4, aAa, S5, S6, S7, S8, S9, Ta, aAb, wJ, aAc, Tb int32
	var Tc, Td, Te, I8, Tf, aAd, aAe, Tg, I9, Th, Ti, Tj, Ja, aAf, Tk, aAg int32
	var aAh, Tl, Jb int32
	var aAi, wK, Tm, aAj, pq, aAk, Tn, To, Tp, Tq, Tr, bo, Ts, Tt, bp, Tu int64
	var Tv, Tw, Tx, Ty, Tz, TA, TB, TC, TD, TE, TF, TG, TH, TI, TJ, TK int64
	var TL, TM, TN, TO, TP, TQ, TR, TS, TT, TU, TV, TW, TX, TY, TZ, T0 int64
	var T1, T2, T3, T4, T5, T6, T7, T8, T9, Ua, Ub, Uc, Ud, Ue, Uf, Ug int64
	var Uh, pr, ps, aAl, Ui, pt, pu, aAm, Uj, pv, pw, aAn, Uk, px, py, aAo int64
	var Ul, pz, pA, aAp, Um, pB, pC, aAq, Un, pD, pE, aAr, aAs, bz, cQ, dB int64
	var dC, dD, j, dE, F, dF, wL, dG, dH, iN, b2, dI, dJ, dK, dL, dM int64
	var dN, b3, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1 int64
	var d2, d3, d4, d5, d6, d7, d8, d9, ea, eb, ec, ed, ee, ef, eg, eh int64
	var ei, ej, ek, el, em, en, eo, ep, eq, er, es, et, eu, ev, ew, ex int64
	var ey, ez, eA, eB, eC, eD, pF, eE, aAt, aAu, pG, iO, Jc, Jd, aAv, Je int64
	var Jf, wM, bA, wN, aAw, aAx, aAy, Uo, aAz, Up, Uq, Jg, aAA, eF, bB, ba int64
	var pH, pI, pJ, Jh, Ji, aAB, aAC, aAD, wO, pK, pL, wP, wQ, aAE, Ur, pM int64
	var pN, pO, wR, aAF, Us, pP, aAG, Ut, Uu, Uv, Jj, eG, bC, iP, pQ, eH int64
	var wS, wT, Uw, iQ, wU, Ux, fT, eI, bD, iR, pR, eJ, wV, wW, wX, Jk int64
	var wY, eK, bE, iS, pS, eL, wZ, w0, Uy, Uz, UA, eM, Jl, eN, w1, bq int64
	var w2, Jm, cR, eO, w3, UB, aAH, aAI, aAJ, r, z, Z, eP, bk, Jn, Jo int64
	var aAK, w4, cS, Jp, w5, UC, UD, iT, UE, w6, Jq, cT, aAL, aAM, o, aAN int64
	var UF, aAO, UG, UH, fU, eQ, aAP, aAQ, pT, ao, aAR, w7, aAS, q, aa, fV int64
	var Jr, aAT, fW, aAU, pU, iU, Js, Jt, aAV, Ju, UI, Jv, fX, w8, aAW, x int64
	var aAX, UJ, aAY, UK, aAZ, aA0, aA1, w9, xa, UL, xb, pV, UM, xc, aA2, UN int64
	var UO, xd, pW, UP, xe, aA3, UQ, UR, US, UT, xf, bF, UU, fY, UV, xg int64
	var Jw, UW, pX, UX, eR, bG, Q, pY, iV, iW, UY, pZ, UZ, Jx, p0, i int64
	var b, c, iX, xh, U0, iY, xi, U1, iZ, xj, U2, i0, xk, U3, i1, xl int64
	var U4, i2, xm, U5, i3, xn, U6, i4, xo, U7, i5, xp, U8, i6, xq, U9 int64
	var i7, Va, xr, Vb, i8, Vc, xs, Vd, i9, Ve, xt, Vf, ja, Vg, xu, Vh int64
	var jb, Vi, xv, Vj, jc, Vk, xw, Vl, jd, Vm, xx, Vn, je, xy, Vo, jf int64
	var xz, Vp, jg, xA, Vq, jh, xB, Vr, ji, xC, Vs, jj, xD, Vt, jk, xE int64
	var Vu, jl, xF, Vv, jm, xG, aA4, Vw, p1, xH, p2, Jy, Vx, Vy, Vz, VA int64
	var eS, xI, VB, jn, xJ, VC, jo, xK, VD, jp, Jz, xL, VE, jq, xM, VF int64
	var jr, VG, xN, VH, js, xO, VI, jt, JA, xP, VJ, ju, VK, xQ, VL, jv int64
	var VM, xR, VN, jw, VO, xS, VP, jx, VQ, xT, VR, jy, VS, xU, VT, jz int64
	var VU, xV, VV, jA, VW, xW, aA5, VX, bb, xX, VY, jB, xY, VZ, jC, V0 int64
	var xZ, V1, jD, x0, V2, jE, JB, x1, V3, jF, x2, aA6, x3, aA7, JC, b4 int64
	var x4, V4, jG, x5, V5, jH, x6, V6, jI, JD, x7, V7, jJ, x8, V8, jK int64
	var JE, x9, V9, jL, ya, Wa, jM, JF, yb, Wb, jN, Wc, yc, Wd, jO, We int64
	var yd, Wf, jP, Wg, ye, Wh, jQ, yf, Wi, jR, yg, Wj, jS, yh, aA8, Wk int64
	var JG, JH, fZ, yi, Wl, eT, yj, Wm, jT, yk, Wn, jU, yl, Wo, jV, ym int64
	var Wp, jW, yn, yo, aA9, Wq, yp, cU, U, p3, JI, yq, aBa, Wr, f0, yr int64
	var aBb, Ws, Wt, JJ, f1, Wu, ys, aBc, Wv, f2, yt, aBd, Ww, JK, Wx, jX int64
	var yu, aBe, Wy, yv, yw, yx, yy, yz, aBf, eU, yA, Wz, jY, yB, WA, jZ int64
	var yC, WB, j0, yD, WC, j1, yE, WD, j2, yF, WE, j3, yG, WF, j4, yH int64
	var aBg, WG, f3, yI, WH, j5, yJ, WI, j6, yK, WJ, j7, yL, WK, j8, yM int64
	var WL, j9, yN, WM, ka, yO, WN, kb, yP, WO, eV, yQ, WP, kc, yR, p4 int64
	var kd, yS, JL, yT, WQ, ke, yU, WR, kf, yV, WS, kg, yW, yX, aBh, WT int64
	var cV, V, yY, aBi, WU, f4, yZ, WV, br, y0, WW, kh, y1, WX, ki, y2 int64
	var WY, kj, y3, WZ, kk, y4, W0, kl, y5, aBj, W1, JM, W2, W3, km, kn int64
	var f5, X, y6, W4, ko, W5, y7, W6, kp, y8, W7, kq, y9, W8, kr, za int64
	var aBk, W9, zb, JN, f6, zc, zd, Xa, ks, ze, Xb, kt, zf, Xc, ku, Xd int64
	var zg, Xe, kv, zh, Xf, kw, Xg, zi, Xh, kx, zj, Xi, ky, kz, zk, Xj int64
	var Xk, kA, Xl, zl, aBl, Xm, Xn, Xo, eW, p5, zm, aBm, Xp, f7, zn, Xq int64
	var kB, zo, aBn, Xr, JO, JP, f8, zp, Xs, kC, Xt, zq, Xu, kD, zr, Xv int64
	var kE, zs, aBo, Xw, JQ, eX, zt, Xx, kF, zu, Xy, kG, JR, zv, Xz, kH int64
	var zw, aBp, XA, p6, f9, XB, zx, XC, kI, zy, aBq, XD, XE, JS, XF, ga int64
	var zz, XG, kJ, zA, aBr, XH, XI, eY, zB, aBs, XJ, gb, zC, XK, kK, zD int64
	var XL, kL, zE, XM, kM, zF, zG, XN, kN, zH, XO, kO, zI, aBt, XP, zJ int64
	var gc, zK, aBu, XQ, kP, zL, XR, p7, zM, XS, p8, zN, XT, p9, zO, XU int64
	var qa, zP, XV, qb, zQ, XW, qc, zR, XX, qd, zS, XY, qe, zT, XZ, qf int64
	var zU, X0, qg, zV, aBv, zW, JT, gd, zX, aBw, X1, JU, X2, ge, zY, aBx int64
	var X3, X4, JV, qh, qi, JW, gf, zZ, aBy, X5, JX, X6, gg, z0, aBz, X7 int64
	var X8, z1, X9, Ya, Yb, z2, JY, gh, z3, aBA, Yc, JZ, Yd, gi, z4, aBB int64
	var Ye, Yf, p, J0, J1, J2, J3, J4, J5, J6, J7, J8, n, ag, J9, Ka int64
	var Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki, Kj, Kk, Kl, Km, Kn, Ko, Kp, Kq int64
	var Kr, Ks, Kt, Ku, Kv, Kw, Kx, Ky, Kz, KA, KB, KC, KD, KE, KF, KG int64
	var KH, KI, KJ, KK, KL, KM, KN, KO, KP, KQ, KR, KS, KT, KU, KV, KW int64
	var KX, KY, KZ, K0, K1, K2, K3, K4, K5, K6, K7, K8, K9, La, Lb, Lc int64
	var Ld, eZ, e0, gj, aL, z5, Yg, kQ, z6, Yh, kR, z7, aBC, Yi, Le, gk int64
	var z8, Yj, kS, z9, aBD, Yk, Yl, gl, Aa, Ym, kT, Ab, aBE, Yn, Yo, gm int64
	var Ac, Yp, kU, Yq, aBF, Ad, Yr, kV, aBG, Ys, Ae, aBH, Yt, Yu, Yv, Yw int64
	var Yx, Af, e1, Ag, aBI, Yy, cW, Lf, Ah, Yz, kW, Ai, aBJ, YA, YB, bs int64
	var Aj, aBK, YC, e2, YD, YE, Ak, aBL, YF, gn, Al, aBM, YG, Am, aBN, YH int64
	var e3, An, aBO, YI, gp, Ao, aBP, YJ, YK, gq, Ap, aBQ, YL, Lg, Aq, YM int64
	var kX, Ar, aBR, YN, As, At, Au, Av, Aw, cC, bt, qj, Ax, qk, gr, kY int64
	var aBS, gs, aBT, YO, aBU, Lh, Li, kZ, e4, aBV, ql, Ay, qm, aBW, Az, aBX int64
	var gt, Lj, Lk, aBY, YP, Ll, qn, AA, bH, aBZ, aB0, aB1, YQ, aB2, YR, YS int64
	var YT, cX, YU, aB3, aB4, YV, YW, Lm, Ln, K, AB, YX, qo, AC, YY, qp int64
	var AD, YZ, qq, AE, Y0, qr, AF, aB5, k0, AG, Y1, e5, b5, Y2, k1, AH int64
	var Y3, qs, AI, Y4, qt, AJ, Y5, qu, AK, Y6, qv, AL, aB6, Lo, cD, qw int64
	var AM, aB7, qx, AN, Y7, qy, AO, Y8, qz, AP, Y9, qA, AQ, Za, qB, AR int64
	var aB8, Zb, aB9, k2, AS, aCa, Zc, aCb, k3, AT, Zd, qC, AU, Ze, qD, AV int64
	var Zf, qE, AW, Zg, qF, AX, aCc, Zh, aCd, k4, AY, aCe, k5, AZ, Zi, k6 int64
	var A0, Zj, k7, Lp, A1, Zk, k8, A2, Zl, k9, Lq, A3, Zm, la, A4, Zn int64
	var lb, A5, Zo, lc, A6, A7, Zp, ld, A8, aCf, Zq, Zr, gu, A9, Zs, le int64
	var Zt, Ba, Zu, lf, Bb, Zv, lg, Zw, Bc, Zx, lh, Bd, Zy, li, Zz, Be int64
	var ZA, lj, Bf, ZB, lk, Bg, ZC, ll, Bh, aCg, ZD, qG, ZE, gv, Bi, ZF int64
	var lm, ZG, Bj, ZH, ln, Bk, ZI, lo, Lr, Bl, ZJ, lp, Bm, ZK, lq, Bn int64
	var aCh, ZL, Ls, gw, Bo, ZM, lr, Bp, aCi, ZN, ZO, gx, Bq, ZP, ls, Br int64
	var aCj, ZQ, ZR, e6, Bs, aCk, ZS, gy, Bt, ZT, lt, Bu, ZU, lu, Bv, ZV int64
	var lv, Bw, Bx, ZW, lw, By, ZX, lx, Bz, aCl, ZY, BA, gz, BB, ZZ, ly int64
	var BC, aCm, Z0, Z1, gA, BD, Z2, lz, BE, Z3, lA, Z4, BF, Z5, lB, BG int64
	var Z6, lC, Z7, BH, Z8, lD, BI, Z9, lE, qH, BJ, aaa, lF, aab, BK, aac int64
	var lG, BL, aCn, aad, aae, gB, BM, aaf, lH, aag, BN, aah, lI, BO, aai, lJ int64
	var aaj, BP, aak, lK, BQ, aal, lL, aam, BR, aan, lM, BS, aao, lN, BT, aap int64
	var lO, BU, aaq, lP, BV, aCo, aar, aas, qI, aat, gC, BW, aau, lQ, BX, aav int64
	var lR, BY, aCp, aaw, Lt, lS, BZ, aax, qJ, B0, aay, qK, B1, aaz, qL, B2 int64
	var aaA, qM, B3, aaB, qN, B4, aaC, qO, B5, aaD, qP, B6, aaE, qQ, B7, aaF int64
	var qR, B8, aaG, qS, B9, aCq, aaH, aCr, gD, Ca, aCs, aaI, lT, Cb, aaJ, qT int64
	var Cc, aCt, aCu, aCv, qU, Cd, aaK, qV, Ce, aCw, qW, Cf, aCx, aCy, aCz, Cg int64
	var Lu, aaL, Lv, aaM, lU, Ch, aaN, lV, Ci, aCA, aaO, aaP, e7, Cj, aCB, aaQ int64
	var gE, Ck, aaR, qX, Cl, aaS, qY, Cm, aaT, qZ, Cn, aaU, q0, Co, aaV, q1 int64
	var Cp, aCC, lW, Cq, aaW, lX, Cr, aCD, aaX, aaY, e8, Cs, aCE, aaZ, gF, Ct int64
	var aa0, q2, Cu, aa1, q3, Cv, aa2, q4, Cw, aa3, q5, gG, Cx, aa4, q6, Cy int64
	var aa5, q7, Cz, aa6, q8, CA, aCF, gH, lY, CB, aa7, lZ, CC, aa8, l6, Lw int64
	var CD, aa9, l7, CE, aba, l8, CF, aCG, abb, Lx, l9, CG, abc, q9, CH, abd int64
	var ra, CI, abe, rb, CJ, aCH, ah, CK, CL, CM, CN, CO, aCI, ai, CP, CQ int64
	var CR, CS, CT, aCJ, aCK, ab, CU, CV, CW, CX, CY, CZ, aCL, C0, C1, C2 int64
	var C3, abf, C4, aCM, C5, C6, C7, C8, aCN, aCO, aCP, aCQ, ma, rc, rd, re int64
	var Ly, rf, Lz, bI, rg, LA, LB, LC, rh, ri, rj, rk, rl, mb, LD, rm int64
	var rn, ro, rp, rq, rr, rs, rt, ru, rv, rw, rx, ry, rz, rA, rB, rC int64
	var rD, rE, rF, rG, rH, rI, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS int64
	var rT, rU, rV, rW, rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8 int64
	var r9, sa, sb, C9, Da, Db, Dc, Dd, De, Df, LE, LF, LG, LH, abg, LI int64
	var LJ, gI, LK, LL, abh, LM, LN, Dg, LO, LP, LQ, LR, LS, LT, LU, LV int64
	var LW, LX, LY, LZ, L0, L5, L7, Ma, Mb, Mc, Md, Me, Mf, Mg, Mh, Mi int64
	var Mj, Mk, Ml, Mm, Mn, Mo, Mp, Mq, Mr, Ms, Mt, Mu, Mv, Mw, Mx, My int64
	var Mz, MA, MB, MC, MD, ME, MF, MG, MH, MI, MJ, MK, ML, MM, MN, MO int64
	var MP, MQ, MR, MS, MT, MU, MV, aCR, e, b6, b7, b8, g, e9, h, f int64
	var ap, C, b9, a2, w, ac, ca, aZ, a0, W, cb, cc, aj, bJ, cd, bl int64
	var aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, aM, aN, aO, aP, aJ, aQ, aR, aS, aK, aT, aU, aV, ce int64
	var cf, cg, ch, ci, cj, ck, bu, cl, bK, bL, cm, bc, cn, co, cp, cq int64
	var cr, cs, ct, MW, abi, cY, Dh, aCS, aCT, mc, md, Di, abj, me, Dj, abk int64
	var mf, Dk, abl, mg, Dl, abm, mh, Dm, abn, mi, Dn, abo, mj, Do, abp, mk int64
	var Dp, abq, ml, Dq, abr, mm, Dr, abs, mn, Ds, abt, mo, Dt, abu, mp, Du int64
	var abv, mq, sc, Dv, abw, mr, Dw, abx, ms, Dx, aby, mt, Dy, abz, mu, Dz int64
	var abA, mv, DA, abB, mw, DB, abC, mx, DC, abD, my, DD, abE, mz, DE, abF int64
	var mA, DF, abG, mB, DG, abH, mC, DH, aCU, abI, MX, DI, DJ, sd, MY, MZ int64
	var abJ, abK, abL, abM, fa, DK, abN, mD, DL, abO, mE, DM, abP, mF, DN, DO int64
	var abQ, mG, DP, abR, mH, abS, DQ, abT, mI, DR, abU, mJ, abV, DS, abW, mK int64
	var DT, abX, mL, DU, abY, mM, DV, abZ, mN, DW, ab0, mO, DX, ab1, mP, DY int64
	var ab2, mQ, DZ, aCV, ab3, Y, D0, ab4, mR, D1, ab5, mS, D2, ab6, mT, D3 int64
	var ab7, mU, D4, D5, ab8, mV, D6, aCW, D7, aCX, M0, cu, D8, ab9, mW, D9 int64
	var aca, mX, Ea, acb, mY, M1, Eb, acc, mZ, Ec, acd, m0, ace, Ed, acf, m1 int64
	var Ee, acg, m2, ach, Ef, aci, m3, Eg, acj, m4, Eh, ack, m5, Ei, acl, m6 int64
	var Ej, acm, m7, Ek, acn, m8, El, aCY, aco, gJ, Em, acp, m9, En, acq, na int64
	var Eo, acr, nb, Ep, acs, nc, Eq, act, nd, Er, acu, ne, Es, acv, nf, Et int64
	var acw, ng, Eu, acx, nh, Ev, acy, ni, Ew, acz, nj, Ex, acA, bv, se, Ey int64
	var M2, sf, gK, Ez, EA, acB, nk, EB, acC, nl, EC, acD, nm, ED, acE, nn int64
	var M3, EE, acF, no, EF, acG, cZ, acH, EG, acI, np, EH, acJ, nq, EI, acK int64
	var nr, EJ, acL, gL, M4, EK, aCZ, acM, acN, gM, bd, be, ns, EL, acO, fb int64
	var sg, acP, nt, EM, acQ, sh, EN, acR, si, EO, acS, sj, EP, acT, sk, EQ int64
	var aC0, M5, cE, sl, ER, aC1, sm, ES, acU, sn, ET, acV, so, EU, acW, sp int64
	var EV, acX, sq, EW, aC2, acY, aC3, nu, EX, aC4, acZ, aC5, nv, EY, ac0, sr int64
	var EZ, ac1, ss, E0, ac2, st, E1, ac3, su, E2, aC6, ac4, aC7, nw, E3, aC8 int64
	var sv, E4, ac5, nx, E5, ac6, ny, M6, E6, ac7, nz, E7, ac8, nA, M7, E8 int64
	var ac9, nB, E9, ada, nC, Fa, adb, nD, Fb, Fc, adc, gN, Fd, aC9, add, ade int64
	var cF, aDa, cG, aDb, sw, Fe, adf, gO, Ff, aDc, adg, adh, cH, c0, adi, adj int64
	var adk, adl, adm, adn, M8, M9, aDd, Fg, aDe, sx, Fh, Na, Nb, aDf, Nc, Nd int64
	var Fi, bM, bN, Fj, aDg, bO, y, aDh, sy, cI, aDi, Fk, Ne, a3, ado, fc int64
	var adp, ad, Nf, gP, cJ, adq, nE, aDj, L, Fl, aDk, Fm, aDl, adr, Fn, aDm int64
	var Fo, ads, Fp, sz, adt, Fq, aDn, adu, Ng, aDo, aDp, fd, sA, adv, Fr, aDq int64
	var adw, Nh, sB, Fs, aDr, Ni, Nj, gQ, adx, Ft, ady, aDs, aDt, aDu, aDv, aDw int64
	var aDx, aDy, aDz, adz, Fu, adA, Fv, bP, Fw, gR, adB, sC, Nk, Nl, adC, sD int64
	var adD, Nm, fe, Nn, adE, adF, No, adG, nF, adH, adI, gS, Fx, aDA, aDB, gT int64
	var Np, Nq, aDC, Nr, Ns, Nt, Fy, c1, Nu, aDD, aDE, adJ, sE, v, l, adK int64
	var adL, Nv, aW, ff, aDF, nG, aDG, adM, cv, aDH, sF, Nw, Nx, bQ, sG, adN int64
	var Ny, sH, adO, Nz, sI, Fz, adP, c2, bR, bw, adQ, sJ, aX, adR, sK, FA int64
	var adS, sL, FB, aDI, aDJ, NA, NB, c3, adT, aDK, aDL, aDM, NC, adU, adV, nH int64
	var FC, aDN, adW, sM, gU, ND, FD, aDO, adX, NE, adY, gV, FE, aDP, NF, NG int64
	var fg, FF, aDQ, adZ, ad0, gW, a4, FG, fh, FH, NH, fi, NI, sN, FI, cK int64
	var aDR, FJ, aDS, gX, a5, FK, fj, FL, NJ, fk, NK, sO, nI, bS, ad1, aDT int64
	var aDU, gY, a6, FM, fl, FN, NL, fm, NM, sP, FO, cL, aDV, FP, aDW, gZ int64
	var a7, FQ, fn, FR, NN, fo, NO, sQ, FS, cM, aDX, ad2, aDY, FT, sR, ad3 int64
	var bx, aDZ, aD0, sS, sT, NP, NQ, aD1, NR, NS, sU, c4, FU, aD2, aD3, ad4 int64
	var NT, c5, ad5, aD4, aD5, sV, aD6, bf, aD7, FV, aD8, FW, ad6, NU, g0, FX int64
	var nJ, nK, aD9, N, FY, aEa, FZ, aEb, ad7, F0, aEc, F1, F2, aEd, ad8, F3 int64
	var sW, F4, F5, aEe, ad9, sX, sY, fp, F6, aEf, aea, sZ, aEg, s0, aEh, s1 int64
	var F7, F8, aEi, aeb, nL, s2, aec, aed, bg, aEj, aee, B, s3, s4, s5, s6 int64
	var s, a8, s7, t, s8, s9, ta, tb, tc, td, te, tf, tg, th, ti, tj int64
	var tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx, ty, tz int64
	var tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN, tO, tP int64
	var tQ, tR, tS, tT, tU, tV, tW, tX, tY, tZ, t0, t1, t2, t3, t4, t5 int64
	var t6, t7, t8, t9, ua, ub, uc, ud, nM, F9, aef, nN, Ga, aEk, aeg, aeh int64
	var fq, Gb, aEl, aei, g1, Gc, aej, nO, Gd, aek, nP, Ge, ael, nQ, Gf, Gg int64
	var aem, nR, Gh, aen, nS, Gi, aEm, aeo, Gj, g2, Gk, aep, nT, Gl, aEn, aeq int64
	var aer, fr, Gm, aEo, aes, g3, Gn, aet, nU, Go, aeu, nV, Gp, Gq, aev, nW int64
	var Gr, aew, nX, Gs, aex, nY, NV, Gt, aey, nZ, Gu, aez, n0, Gv, aeA, n1 int64
	var Gw, aeB, n2, Gx, aEp, aeC, ue, aeD, g4, Gy, aeE, n3, Gz, aeF, n4, GA int64
	var aeG, n5, GB, aEq, aeH, GC, g5, GD, aeI, n6, GE, aeJ, n7, GF, aEr, aeK int64
	var NW, g6, GG, aeL, n8, aeM, GH, aeN, n9, GI, aeO, oa, GJ, aeP, ob, GK int64
	var GL, aeQ, oc, GM, aeR, od, GN, aeS, oe, GO, aEs, aeT, GP, of, GQ, aeU int64
	var uf, GR, aEt, ug, aeV, aeW, g7, fs, GS, aEu, aeX, aEv, aeY, aEw, NX, NY int64
	var aeZ, og, ae0, ae1, aEx, A, g8, g9, ha, c6, R, D, S, T, k, hb int64
	var hc, hd, he, hf, hg, ft, fu, fv, hh, hi, hj, hk, hl, hm, hn, ho int64
	var hp, hq, hr, hs, ht, hu, hv, hw, hx, hy, hz, hA, hB, hC, hD, hE int64
	var hF, hG, hH, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, hS, hT, hU int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, oh, oi, oj, ok int64
	var ol, om, on, GT, aEy, aEz, aEA, GU, NZ, ae2, N0, ae3, oo, GV, ae4, op int64
	var GW, aEB, ae5, ae6, fw, GX, aEC, ae7, h7, GY, ae8, uh, GZ, ae9, ui, G1 int64
	var afa, uj, G2, afb, uk, G3, afc, ul, G4, aED, oq, G5, afd, or, G6, aEE int64
	var afe, aff, fx, G7, aEF, afg, h8, G8, afh, um, G9, afi, un, Ha, afj, uo int64
	var Hb, afk, up, Hc, Hd, afl, uq, He, afm, ur, Hf, afn, us, Hg, aEG, h9 int64
	var aEH, afo, os, Hh, afp, ot, Hi, afq, ou, Hj, afr, ov, Hk, afs, ow, Hl int64
	var aEI, aft, ut, ox, Hm, afu, uu, Hn, afv, uv, Ho, afw, uw, Hp, aEJ, afx int64
	var Hq, Hr, Hs, Ht, Hu, ak, Hv, Hw, Hx, Hy, Hz, aEK, al, HA, HB, HC int64
	var HD, HE, aEL, aEM, ae, HF, HG, HH, HI, HJ, HK, aEN, HL, HM, HN, HO int64
	var af, cw, ux, oy, uy, cx, uz, uA, c7, oz, uB, uC, c8, uD, uE, uF int64
	var uG, uH, uI, uJ, uK, uL, uM, uN, uO, uP, uQ, uR, uS, uT, uU, uV int64
	var uW, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, u7, u8, u9, va, vb int64
	var vc, vd, ve, vf, c9, da, db, dc, dd, de, df, vg, vh, vi, vj, vk int64
	var vl, dg, dh, di, dj, dk, dl, dm, aEO, aEP, aEQ, aER, aES, aET, aEU, aEV int64
	var oA, vm, aEW, aEX, aEY, afy, aEZ, u, a1, N1, afz, vn, afA, cy, afB, bh int64
	var J, afC, afD, afE, bm, N2, afF, aY, vo, afG, HP, HQ, afH, afI, afJ, afK int64
	var afL, afM, afN, afO, afP, afQ, afR, afS, afT, afU, afV, afW, afX, afY, afZ, af0 int64
	var af1, af2, af3, af4, af5, af6, af7, af8, af9, aga, agb, agc, vp, vq, vr, vs int64
	var vt, vu, vv, agd, HR, age, agf, N3, agg, N4, aE0, aE1, aE2, aE3, aE4, aE5 int64
	var aE6, aE7, aE8, agh, agi, vw, aE9, fy, agj, HS, agk, HT, agl, dn, ia, ib int64
	var N5, N6, vx, fz, HU, N7, agm, vy, vz, aFa, cN, HV, HW, agn, ago, vA int64
	var aFb, N8, am, fA, oB, vB, N9, ic, a9, aFc, fB, aFd, fC, aFe, aFf, vC int64
	var vD, agp, aFg, oC, agq, an, agr, HX, oD, HY, ags, Oa, Ob, aFh, agt, agu int64
	var id, aFi, aFj, agv, agw, agx, agy, HZ, fD, cO, aFk, aFl, aFm, fE, agz, aFn int64
	var aFo, aFp, aFq, ie, Oc, oE, aFr, fF int64
	_, _, _ = agG, awk, awr
	Od = 0
	aAi = m.G0
	wK = aAi - 768
	m.G0 = wK
	Tm = l0 + 674064
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+164)) >= 1<<48 {
		panic(oob{})
	}
	aAj = int64(*(*uint32)(unsafe.Add(a, uint64(l1)+160)))
	pq = Tm + aAj*56
	if guarded && uint64(pq) >= m.MaxMem || !guarded && uint64(pq)|(m.MemSize.Load()-uint64(pq+38)) >= 1<<48 {
		panic(oob{})
	}
	aAk = int64(*(*uint16)(unsafe.Add(a, uint64(pq)+36)))
	Tn = l0
	To = l1
	Tp = l2
	Oe = l3
	Of = l4
	Tq = l5
	Tr = l0 + 9419512
	bo = wK
	Ts = l0 + 9419504
	Tt = wK + 224
	bp = l1 + 160
	Tu = aAk
	Tv = l0 + 9426672
	Tw = l0 + 9426656
	Tx = pq
	Ty = l0 + 2517264
	Tz = l0 + 9426698
	TA = l0 + 674096
	TB = l1 + 32
	TC = l0 + 9425888
	TD = l0 + 9386592
	TE = Tm
	TF = l0 + 2517272
	TG = l0 + 9426632
	TH = l0 + 9426608
	TI = l0 + 9426584
	TJ = l0 + 9426560
	TK = l0 + 9426536
	TL = l0 + 9426512
	TM = l0 + 9426488
	TN = l0 + 9426464
	TO = l0 + 9426440
	TP = l0 + 9426416
	TQ = l0 + 9426392
	TR = l0 + 9426368
	TS = l0 + 9426344
	TT = l0 + 9426320
	TU = l0 + 9426296
	TV = l0 + 9426272
	TW = l0 + 9426248
	TX = l0 + 9426224
	TY = l0 + 9426200
	TZ = l0 + 9426176
	T0 = l0 + 9426152
	T1 = l0 + 9426128
	T2 = l0 + 9426104
	T3 = l0 + 9426080
	T4 = l0 + 9426056
	T5 = l0 + 9426032
	T6 = l0 + 9426008
	T7 = l0 + 9425984
	T8 = l0 + 9425960
	T9 = l0 + 9425936
	Ua = l0 + 9425912
	Ub = l0 + 9426676
	Uc = l1 + 164
	Ud = l0 + 9419608
	Ue = l0 + 9419536
	Uf = wK + 96
	Ug = l0 + 9425903
	Og = Od
	Oh = Od
ds:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Uh = 56
	pr = bo + Uh
	ps = bp + Uh
	if guarded && uint64(ps) >= m.MaxMem || !guarded && uint64(ps)|(m.MemSize.Load()-uint64(ps+8)) >= 1<<48 {
		panic(oob{})
	}
	aAl = *(*int64)(unsafe.Add(a, uint64(ps)))
	if guarded && uint64(pr) >= m.MaxMem || !guarded && uint64(pr)|(m.MemSize.Load()-uint64(pr+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pr))) = aAl
	Ui = 48
	pt = bo + Ui
	pu = bp + Ui
	if guarded && uint64(pu) >= m.MaxMem || !guarded && uint64(pu)|(m.MemSize.Load()-uint64(pu+8)) >= 1<<48 {
		panic(oob{})
	}
	aAm = *(*int64)(unsafe.Add(a, uint64(pu)))
	if guarded && uint64(pt) >= m.MaxMem || !guarded && uint64(pt)|(m.MemSize.Load()-uint64(pt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pt))) = aAm
	Uj = 40
	pv = bo + Uj
	pw = bp + Uj
	if guarded && uint64(pw) >= m.MaxMem || !guarded && uint64(pw)|(m.MemSize.Load()-uint64(pw+8)) >= 1<<48 {
		panic(oob{})
	}
	aAn = *(*int64)(unsafe.Add(a, uint64(pw)))
	if guarded && uint64(pv) >= m.MaxMem || !guarded && uint64(pv)|(m.MemSize.Load()-uint64(pv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pv))) = aAn
	Uk = 32
	px = bo + Uk
	py = bp + Uk
	if guarded && uint64(py) >= m.MaxMem || !guarded && uint64(py)|(m.MemSize.Load()-uint64(py+8)) >= 1<<48 {
		panic(oob{})
	}
	aAo = *(*int64)(unsafe.Add(a, uint64(py)))
	if guarded && uint64(px) >= m.MaxMem || !guarded && uint64(px)|(m.MemSize.Load()-uint64(px+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(px))) = aAo
	Ul = 24
	pz = bo + Ul
	pA = bp + Ul
	if guarded && uint64(pA) >= m.MaxMem || !guarded && uint64(pA)|(m.MemSize.Load()-uint64(pA+8)) >= 1<<48 {
		panic(oob{})
	}
	aAp = *(*int64)(unsafe.Add(a, uint64(pA)))
	if guarded && uint64(pz) >= m.MaxMem || !guarded && uint64(pz)|(m.MemSize.Load()-uint64(pz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pz))) = aAp
	Um = 16
	pB = bo + Um
	pC = bp + Um
	if guarded && uint64(pC) >= m.MaxMem || !guarded && uint64(pC)|(m.MemSize.Load()-uint64(pC+8)) >= 1<<48 {
		panic(oob{})
	}
	aAq = *(*int64)(unsafe.Add(a, uint64(pC)))
	if guarded && uint64(pB) >= m.MaxMem || !guarded && uint64(pB)|(m.MemSize.Load()-uint64(pB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pB))) = aAq
	Un = 8
	pD = bo + Un
	pE = bp + Un
	if guarded && uint64(pE) >= m.MaxMem || !guarded && uint64(pE)|(m.MemSize.Load()-uint64(pE+8)) >= 1<<48 {
		panic(oob{})
	}
	aAr = *(*int64)(unsafe.Add(a, uint64(pE)))
	if guarded && uint64(pD) >= m.MaxMem || !guarded && uint64(pD)|(m.MemSize.Load()-uint64(pD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(pD))) = aAr
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+8)) >= 1<<48 {
		panic(oob{})
	}
	aAs = *(*int64)(unsafe.Add(a, uint64(bp)))
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bo))) = aAs
	bz = Tn
	cQ = To
	dB = Tp
	do = Oe
	oF = Of
	dC = Tq
	dD = Tr
	j = bo
	dE = Ts
	F = Tt
	dF = bp
	wL = Tu
	dG = Tv
	dH = Tw
	iN = Tx
	b2 = Ty
	dI = Tz
	dJ = TA
	dK = TB
	dL = TC
	dM = TD
	dN = TE
	b3 = TF
	dO = TG
	dP = TH
	dQ = TI
	dR = TJ
	dS = TK
	dT = TL
	dU = TM
	dV = TN
	dW = TO
	dX = TP
	dY = TQ
	dZ = TR
	d0 = TS
	d1 = TT
	d2 = TU
	d3 = TV
	d4 = TW
	d5 = TX
	d6 = TY
	d7 = TZ
	d8 = T0
	d9 = T1
	ea = T2
	eb = T3
	ec = T4
	ed = T5
	ee = T6
	ef = T7
	eg = T8
	eh = T9
	ei = Ua
	ej = ps
	ek = pu
	el = pw
	em = py
	en = pA
	eo = pC
	ep = pE
	eq = Ub
	er = Uc
	es = Ud
	et = Ue
	eu = Uf
	ev = Ug
	ew = pr
	ex = pt
	ey = pv
	ez = px
	eA = pz
	eB = pB
	eC = pD
	cz = Og
	oG = Oh
ar:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	base.MemoryCopy64(m, j - -64, cQ, int64(264))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+80)) >= 1<<48 {
		panic(oob{})
	}
	eD = *(*int64)(unsafe.Add(a, uint64(j)+72))
	if uint64(eD) <= 1 {
		OT = oG
		goto bo
	}
	pF = 0
	if !guarded && uint64(j+552)|(m.MemSize.Load()-uint64(j+552+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+552))) = pF
	*(*int64)(unsafe.Add(a, uint64(j+512))) = pF
	*(*int64)(unsafe.Add(a, uint64(j)+544)) = pF
	*(*int64)(unsafe.Add(a, uint64(j)+504)) = pF
	if guarded {
		if uint64(F) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(bz) >= m.MaxMem {
			panic(oob{})
		}
	}
	eE = pF
	vE = oG
dt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aAt = *(*int64)(unsafe.Add(a, uint64(j)+64))
	if !guarded && uint64(F+eE<<2)|(m.MemSize.Load()-uint64(F+eE<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	aAu = int64(*(*uint32)(unsafe.Add(a, uint64(F+eE<<2))))
	pG = aAt + aAu*56
	iO = pG + 674064
	if guarded && uint64(pG) >= m.MaxMem || !guarded && uint64(pG)|(m.MemSize.Load()-uint64(pG+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	Jc = int64(*(*uint32)(unsafe.Add(a, uint64(pG)+uint64(_consts[10]))))
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+152)) >= 1<<48 {
		panic(oob{})
	}
	Jd = *(*int64)(unsafe.Add(a, uint64(bz)+144))
	if uint64(Jd) <= uint64(Jc) {
		goto du
	}
	Je = Jc
dv:
	if !guarded && uint64(iO)|(m.MemSize.Load()-uint64(iO+38)) >= 1<<48 {
		panic(oob{})
	}
	Jf = int64(*(*uint16)(unsafe.Add(a, uint64(iO)+36)))
	if Jf == 0 {
		il = vE
		goto as
	}
	wM = Je << 4
	if guarded {
		if uint64(wM+b3)+uint64(_consts[11]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(wM+b3)+uint64(_consts[12]) >= m.MaxMem {
			panic(oob{})
		}
	}
	bA = wM + b3
	wN = 0
dw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(bA-4)|(m.MemSize.Load()-uint64(bA-4+4)) >= 1<<48 {
		panic(oob{})
	}
	O = *(*int32)(unsafe.Add(a, uint64(bA-4)))
	if !guarded && uint64(bA-8)|(m.MemSize.Load()-uint64(bA-8+1)) >= 1<<48 {
		panic(oob{})
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint64(bA-8))))
	if guarded && uint64(base.I64_extend_i32_u(fG)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(fG))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(fG)+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	aAw = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(fG))+uint64(_consts[14]))))
	switch base.I32_wrap_i64(aAw&7) - 2 {
	case 0:
		goto dx
	case 1:
		goto dy
	case 2:
		goto dz
	default:
	}
a:
	Uq = wN + 1
	if Jf != Uq {
		bA = bA + 16
		wN = Uq
		goto dw
	}
	Jg = Jf
dA:
	aAA = *(*int64)(unsafe.Add(a, uint64(j)+64))
	eF = aAA + 674064
	Oq = 1
	bB = j + 328 + eE<<3
	ba = j + 504 + eE
	pH = *(*int64)(unsafe.Add(a, uint64(j)+72))
	if guarded {
		if uint64(b2)+uint64(Je)*16 >= m.MaxMem {
			panic(oob{})
		}
	}
	pI = 0
	dp = Oq << (uint(base.I32_wrap_i64(eE)) % 32)
	Or = Oq
	H1 = vE
bp:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	pJ = b2 + wM + pI<<4
	if !guarded && uint64(pJ)|(m.MemSize.Load()-uint64(pJ+16)) >= 1<<48 {
		panic(oob{})
	}
	Jh = *(*int64)(unsafe.Add(a, uint64(pJ)+8))
	H2 = 1
	Ji = 0
	agF = int32(*(*uint8)(unsafe.Add(a, uint64(pJ))))
	switch agF - 76 {
	case 0, 1, 2, 8, 12:
		wO = Jh
		pK = Ji
		oH = H2
		goto W
	default:
		dq = dp
	case 4:
		goto dB
	case 5, 6, 7, 9:
		goto dC
	case 11:
		goto dD
	}
w:
	Ut = pI + 1
	if Ut != Jg {
		pI = Ut
		dp = dq
		goto bp
	}
	if Or&1 != 0 {
		il = H1
		goto as
	}
	H7 = H1
dE:
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+1)) >= 1<<48 {
		panic(oob{})
	}
	oJ = int32(*(*uint8)(unsafe.Add(a, uint64(ba))))
	agL = oJ + 1
	*(*uint8)(unsafe.Add(a, uint64(ba))) = uint8(agL)
	if guarded && uint64(bB+base.I64_extend_i32_u(oJ)&255) >= m.MaxMem || !guarded && uint64(bB+base.I64_extend_i32_u(oJ)&255)|(m.MemSize.Load()-uint64(bB+base.I64_extend_i32_u(oJ)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bB+base.I64_extend_i32_u(oJ)&255))) = uint8(H7)
	il = H7
as:
	Uv = eE + 1
	if Uv != eD {
		eE = Uv
		vE = il
		goto dt
	}
	Jj = 0
	OB = 0
	agM = int32(*(*uint8)(unsafe.Add(a, uint64(j)+544)))
	if agM == OB {
		goto dF
	}
	Uw = Jj
	OH = OB
dG:
	iQ = eD - 1
	if guarded {
		if uint64(j)+545 >= m.MaxMem {
			panic(oob{})
		}
	}
	wU = Uw
	Ux = Jj
	oL = OH
dH:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fT = Ux + 1
	if !guarded && uint64(fT+(j+544))|(m.MemSize.Load()-uint64(fT+(j+544)+1)) >= 1<<48 {
		panic(oob{})
	}
	agQ = int32(*(*uint8)(unsafe.Add(a, uint64(fT+(j+544)))))
	if agQ != 0 {
		wX = wU
		vI = oL
		goto bq
	}
	OI = int32(1) << (uint(base.I32_wrap_i64(fT)) % 32)
	if OI&oL != 0 {
		wX = wU
		vI = oL
		goto bq
	}
	agR = 0
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+697)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+696)) = uint8(agR)
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+745)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+744)) = uint8(fT)
	eI = wU
	bD = 1
	oM = int32(int64(OI) | int64(oL))
dI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	iR = bD - 1
	pR = iR + (j + 696)
	if guarded && uint64(pR) >= m.MaxMem || !guarded && uint64(pR)|(m.MemSize.Load()-uint64(pR+1)) >= 1<<48 {
		panic(oob{})
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint64(pR))))
	if guarded && uint64(j+744+iR) >= m.MaxMem || !guarded && uint64(j+744+iR)|(m.MemSize.Load()-uint64(j+744+iR+1)) >= 1<<48 {
		panic(oob{})
	}
	OJ = int32(*(*uint8)(unsafe.Add(a, uint64(j+744+iR))))
	eJ = base.I64_extend_i32_u(OJ) & 255
	if guarded && uint64(eJ+(j+504)) >= m.MaxMem || !guarded && uint64(eJ+(j+504))|(m.MemSize.Load()-uint64(eJ+(j+504)+1)) >= 1<<48 {
		panic(oob{})
	}
	agS = int32(*(*uint8)(unsafe.Add(a, uint64(eJ+(j+504)))))
	if uint32(in) < uint32(agS) {
		goto dJ
	}
	if guarded && uint64(j+456+eI) >= m.MaxMem || !guarded && uint64(j+456+eI)|(m.MemSize.Load()-uint64(j+456+eI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+456+eI))) = uint8(OJ)
	wV = eI + 1
	wW = iR
	vH = oM
br:
	if wW != 0 {
		eI = wV
		bD = wW
		oM = vH
		goto dI
	}
	wX = wV
	vI = vH
bq:
	if iQ != fT {
		wU = wX
		Ux = fT
		oL = vI
		goto dH
	}
	Jk = wX
	wY = 0
	vJ = vI
dK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ON = int32(1) << (uint(base.I32_wrap_i64(wY)) % 32)
	if ON&vJ == 0 {
		goto dL
	}
	Uy = Jk
	OS = vJ
dM:
	Uz = wY + 1
	if Uz != eD {
		Jk = Uy
		wY = Uz
		vJ = OS
		goto dK
	}
	if iQ == 0 {
		goto dN
	}
	UA = 0
	if guarded {
		if uint64(j+592) >= m.MaxMem {
			panic(oob{})
		}
	}
	eM = j + 592
	Jl = UA
dO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eN = j + 456 + eD + Jl
	if guarded && uint64(eN-1) >= m.MaxMem || !guarded && uint64(eN-1)|(m.MemSize.Load()-uint64(eN-1+1)) >= 1<<48 {
		panic(oob{})
	}
	w1 = int64(*(*uint8)(unsafe.Add(a, uint64(eN-1))))
	bq = 2
	if guarded && uint64(F+w1<<(uint(bq)%64)) >= m.MaxMem || !guarded && uint64(F+w1<<(uint(bq)%64))|(m.MemSize.Load()-uint64(F+w1<<(uint(bq)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	agZ = *(*int32)(unsafe.Add(a, uint64(F+w1<<(uint(bq)%64))))
	if !guarded && uint64(eM)|(m.MemSize.Load()-uint64(eM+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(eM))) = agZ
	if guarded && uint64(eN-bq) >= m.MaxMem || !guarded && uint64(eN-bq)|(m.MemSize.Load()-uint64(eN-bq+1)) >= 1<<48 {
		panic(oob{})
	}
	w2 = int64(*(*uint8)(unsafe.Add(a, uint64(eN-bq))))
	if guarded && uint64(F+w2<<(uint(bq)%64)) >= m.MaxMem || !guarded && uint64(F+w2<<(uint(bq)%64))|(m.MemSize.Load()-uint64(F+w2<<(uint(bq)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	ag0 = *(*int32)(unsafe.Add(a, uint64(F+w2<<(uint(bq)%64))))
	if !guarded && uint64(eM+4)|(m.MemSize.Load()-uint64(eM+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(eM+4))) = ag0
	Jm = Jl - bq
	if UA-eD&-2 != Jm {
		eM = eM + 8
		Jl = Jm
		goto dO
	}
	cR = 0 - Jm
dP:
	if eD&1 != 0 {
		goto dQ
	}
dR:
	UB = eD << 2
	if UB != 0 {
		goto dS
	}
dT:
	aAH = *(*int64)(unsafe.Add(a, uint64(j)+72))
	if uint64(aAH) <= 1 {
		OT = il
		goto bo
	}
	aAI = *(*int64)(unsafe.Add(a, uint64(j)+64))
	aAJ = int64(*(*uint32)(unsafe.Add(a, uint64(j+224))))
	r = bz
	dr = oF
	z = j
	Z = j - -64
	eP = iN
	vL = il
	ds = 1
	bk = aAI + aAJ*56 + 674064
dU:
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+36)) >= 1<<48 {
		panic(oob{})
	}
	Jn = int64(*(*uint32)(unsafe.Add(a, uint64(bk)+32)))
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+152)) >= 1<<48 {
		panic(oob{})
	}
	Jo = *(*int64)(unsafe.Add(a, uint64(r)+144))
	if uint64(Jo) <= uint64(Jn) {
		goto dV
	}
	w4 = Jn
dW:
	if !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+38)) >= 1<<48 {
		panic(oob{})
	}
	cS = int64(*(*uint16)(unsafe.Add(a, uint64(bk)+36)))
	if ds != 0 {
		goto dX
	}
	Jp = wL
dY:
	if uint64(cS) < uint64(Jp) {
		goto dZ
	}
	w5 = Jp
d0:
	if w5 == 0 {
		ie = r
		Jb = dr
		Oc = z
		oE = eP
		goto at
	}
	UC = 4
	UD = w4 << (uint(UC) % 64)
	iT = b2 + UD
	UE = 0
	if guarded {
		if uint64(r)+uint64(w4)*16+uint64(_consts[15]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(r)+uint64(w4)*16+uint64(_consts[16]) >= m.MaxMem {
			panic(oob{})
		}
	}
	w6 = UE
	Jq = UE
d1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cT = w6 + (r + UD)
	if !guarded && uint64(cT+2517268)|(m.MemSize.Load()-uint64(cT+2517268+4)) >= 1<<48 {
		panic(oob{})
	}
	G = *(*int32)(unsafe.Add(a, uint64(cT+2517268)))
	if !guarded && uint64(cT+2517264)|(m.MemSize.Load()-uint64(cT+2517264+1)) >= 1<<48 {
		panic(oob{})
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint64(cT+2517264))))
	if guarded && uint64(base.I64_extend_i32_u(fH)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(fH))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(fH)+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	aAL = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(fH))+uint64(_consts[14]))))
	switch base.I32_wrap_i64(aAL&7) - 2 {
	case 0:
		goto d2
	case 1:
		goto d3
	case 2:
		goto d4
	default:
	}
c:
	UH = w6 + 16
	if w5<<(uint(UC)%64) != UH {
		w6 = UH
		Jq = Jq + 1
		goto d1
	}
	fU = w5
d5:
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+int64(_consts[17]))) >= 1<<48 {
		panic(oob{})
	}
	Ia = *(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[18])))
	if ds == 0 {
		goto d6
	}
	Pb = 16
	if uint32(Pb) <= uint32(Ia) {
		goto d7
	}
	Pc = Ia
d8:
	pT = base.I64_extend_i32_u(Pc)
	aht = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[19]))))
	if aht&1 == 0 {
		LE = r
		LF = cQ
		LG = dB
		IC = do
		ID = dr
		LH = dC
		abg = pT
		LI = dD
		LJ = iT
		gI = z
		LK = dE
		LL = Z
		abh = cS
		LM = F
		LN = dF
		Dg = fU
		LO = dG
		LP = dH
		LQ = eP
		LR = bk
		LS = b2
		LT = dI
		LU = dJ
		LV = dK
		LW = dL
		LX = dM
		LY = dN
		LZ = b3
		L0 = dO
		L5 = dP
		L7 = dQ
		Ma = dR
		Mb = dS
		Mc = dT
		Md = dU
		Me = dV
		Mf = dW
		Mg = dX
		Mh = dY
		Mi = dZ
		Mj = d0
		Mk = d1
		Ml = d2
		Mm = d3
		Mn = d4
		Mo = d5
		Mp = d6
		Mq = d7
		Mr = d8
		Ms = d9
		Mt = ea
		Mu = eb
		Mv = ec
		Mw = ed
		Mx = ee
		My = ef
		Mz = eg
		MA = eh
		MB = ei
		MC = ej
		MD = ek
		ME = el
		MF = em
		MG = en
		MH = eo
		MI = ep
		MJ = eq
		MK = er
		ML = es
		MM = et
		MN = eu
		MO = ev
		MP = ew
		MQ = ex
		MR = ey
		MS = ez
		MT = eA
		MU = eB
		MV = eC
		v6 = cz
		IE = ds
		goto bs
	}
	ao = z + 456
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+80)) >= 1<<48 {
		panic(oob{})
	}
	aAR = *(*int64)(unsafe.Add(a, uint64(z)+72))
	w7 = 0
	aAS = m.G0
	q = aAS - 368
	m.G0 = q
	if guarded && uint64(Z) >= m.MaxMem || !guarded && uint64(Z)|(m.MemSize.Load()-uint64(Z+16)) >= 1<<48 {
		panic(oob{})
	}
	aa = *(*int64)(unsafe.Add(a, uint64(Z)+8))
	Ic = base.B2i32(aa == w7)
	if aa == w7 {
		fL = 0
		goto bt
	}
	fV = Z + 160
	Pd = -1
	Pe = int32(int64(Pd<<(uint(base.I32_wrap_i64(aa))%32)) ^ int64(Pd))
	if guarded {
		if uint64(Z)+160 >= m.MaxMem {
			panic(oob{})
		}
	}
	Jr = w7
d9:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aAT = *(*int64)(unsafe.Add(a, uint64(Z)))
	fW = Jr << 2
	if !guarded && uint64(fV+fW)|(m.MemSize.Load()-uint64(fV+fW+4)) >= 1<<48 {
		panic(oob{})
	}
	aAU = int64(*(*uint32)(unsafe.Add(a, uint64(fV+fW))))
	pU = aAT + aAU*56
	iU = pU + 674064
	if guarded && uint64(pU) >= m.MaxMem || !guarded && uint64(pU)|(m.MemSize.Load()-uint64(pU+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	Js = int64(*(*uint32)(unsafe.Add(a, uint64(pU)+uint64(_consts[10]))))
	Jt = *(*int64)(unsafe.Add(a, uint64(r)+144))
	if uint64(Jt) <= uint64(Js) {
		goto ea
	}
	Ju = Js
eb:
	if !guarded && uint64(iU)|(m.MemSize.Load()-uint64(iU+38)) >= 1<<48 {
		panic(oob{})
	}
	UI = int64(*(*uint16)(unsafe.Add(a, uint64(iU)+36)))
	if UI == 0 {
		goto ec
	}
	if guarded {
		if uint64(r)+uint64(Ju)*16+uint64(_consts[16]) >= m.MaxMem {
			panic(oob{})
		}
	}
	Jv = 0
	bT = 0
ed:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fX = r + 2517264 + Ju<<4 + Jv<<4
	if !guarded && uint64(fX)|(m.MemSize.Load()-uint64(fX+8)) >= 1<<48 {
		panic(oob{})
	}
	H = *(*int32)(unsafe.Add(a, uint64(fX)+4))
	if !guarded && uint64(fX)|(m.MemSize.Load()-uint64(fX+16)) >= 1<<48 {
		panic(oob{})
	}
	w8 = *(*int64)(unsafe.Add(a, uint64(fX)+8))
	dt = int32(*(*uint8)(unsafe.Add(a, uint64(fX))))
	if guarded && uint64(base.I64_extend_i32_u(dt)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dt))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dt)+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	aAW = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dt))+uint64(_consts[14]))))
	switch base.I32_wrap_i64(aAW&7) - 2 {
	case 0:
		goto ee
	case 1:
		goto ef
	case 2:
		goto eg
	default:
	}
h:
	switch dt - 76 {
	case 0, 1, 2, 8, 12:
		goto eh
	default:
	case 5, 6, 7:
		goto ei
	case 9:
		goto ej
	case 10:
		goto ek
	case 11:
		goto el
	}
em:
	ahZ = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+72)) = uint8(ahZ)
en:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+73)) >= 1<<48 {
		panic(oob{})
	}
	ah0 = int32(*(*uint8)(unsafe.Add(a, uint64(q)+72)))
	if ah0&1 != 0 {
		goto eo
	}
	Py = 0
ep:
	fK = bT | Py
K:
	UR = Jv + 1
	if UR != UI {
		Jv = UR
		bT = fK
		goto ed
	}
	cA = fK
n:
	if guarded && uint64(q+8+fW) >= m.MaxMem || !guarded && uint64(q+8+fW)|(m.MemSize.Load()-uint64(q+8+fW+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q+8+fW))) = cA
	US = Jr + 1
	if US != aa {
		Jr = US
		goto d9
	}
	UT = 1
	xf = 0
eq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Ii = int32(1) << (uint(base.I32_wrap_i64(xf)) % 32)
	bF = q + 8 + xf<<2
	UU = 0
	if base.B2i32(aa == UT) == 0 {
		goto er
	}
	UW = UU
es:
	if aa&UT == 0 {
		goto bu
	}
	pX = q + 8 + UW<<2
	if guarded && uint64(pX) >= m.MaxMem || !guarded && uint64(pX)|(m.MemSize.Load()-uint64(pX+4)) >= 1<<48 {
		panic(oob{})
	}
	PB = *(*int32)(unsafe.Add(a, uint64(pX)))
	if PB&Ii == 0 {
		goto bu
	}
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+4)) >= 1<<48 {
		panic(oob{})
	}
	ah3 = *(*int32)(unsafe.Add(a, uint64(bF)))
	*(*int32)(unsafe.Add(a, uint64(pX))) = ah3 | PB
bu:
	UX = xf + 1
	if UX != aa {
		xf = UX
		goto eq
	}
	eR = Z + 248
	bG = Z + 232
	Q = 0
	du = 0
et:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if Q != 0 {
		goto eu
	}
ev:
	ah6 = 0
	if guarded && uint64(eR+Q) >= m.MaxMem || !guarded && uint64(eR+Q)|(m.MemSize.Load()-uint64(eR+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eR+Q))) = uint8(ah6)
	if guarded && uint64(bG+Q) >= m.MaxMem || !guarded && uint64(bG+Q)|(m.MemSize.Load()-uint64(bG+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bG+Q))) = uint8(du)
	PC = 1
	if guarded && uint64(q+80+base.I64_extend_i32_u(du)&255) >= m.MaxMem || !guarded && uint64(q+80+base.I64_extend_i32_u(du)&255)|(m.MemSize.Load()-uint64(q+80+base.I64_extend_i32_u(du)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q+80+base.I64_extend_i32_u(du)&255))) = uint8(PC)
	vQ = du + PC
ew:
	UZ = Q + 1
	if UZ != aa {
		Q = UZ
		du = vQ
		goto et
	}
	if vQ&255 != 1 {
		fL = vQ
		goto bt
	}
	Jx = 0
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao))) = Jx
	if !guarded && uint64(z+472)|(m.MemSize.Load()-uint64(z+472+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(z+472))) = Jx
	*(*int64)(unsafe.Add(a, uint64(z+464))) = Jx
	ma = r
	rc = cQ
	rd = dB
	oX = do
	iB = dr
	re = dC
	Ly = pT
	rf = dD
	Lz = iT
	bI = z
	rg = dE
	LA = q
	LB = Z
	LC = cS
	rh = F
	ri = dF
	rj = fU
	rk = dG
	rl = dH
	mb = eP
	LD = bk
	rm = b2
	rn = dI
	ro = dJ
	rp = dK
	rq = dL
	rr = dM
	rs = dN
	rt = b3
	ru = dO
	rv = dP
	rw = dQ
	rx = dR
	ry = dS
	rz = dT
	rA = dU
	rB = dV
	rC = dW
	rD = dX
	rE = dY
	rF = dZ
	rG = d0
	rH = d1
	rI = d2
	rJ = d3
	rK = d4
	rL = d5
	rM = d6
	rN = d7
	rO = d8
	rP = d9
	rQ = ea
	rR = eb
	rS = ec
	rT = ed
	rU = ee
	rV = ef
	rW = eg
	rX = eh
	rY = ei
	rZ = ej
	r0 = ek
	r1 = el
	r2 = em
	r3 = en
	r4 = eo
	r5 = ep
	r6 = eq
	r7 = er
	r8 = es
	r9 = et
	sa = eu
	sb = ev
	C9 = ew
	Da = ex
	Db = ey
	Dc = ez
	Dd = eA
	De = eB
	Df = eC
	v4 = cz
	v5 = vL
	IB = ds
bv:
	m.G0 = LA + 368
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+474)) >= 1<<48 {
		panic(oob{})
	}
	Q2 = int32(*(*uint16)(unsafe.Add(a, uint64(bI)+472)))
	if Q2 != 0 {
		goto ex
	}
	arw = int32(*(*uint8)(unsafe.Add(a, uint64(bI)+464)))
	if arw == 0 {
		LE = ma
		LF = rc
		LG = rd
		IC = oX
		ID = iB
		LH = re
		abg = Ly
		LI = rf
		LJ = Lz
		gI = bI
		LK = rg
		LL = LB
		abh = LC
		LM = rh
		LN = ri
		Dg = rj
		LO = rk
		LP = rl
		LQ = mb
		LR = LD
		LS = rm
		LT = rn
		LU = ro
		LV = rp
		LW = rq
		LX = rr
		LY = rs
		LZ = rt
		L0 = ru
		L5 = rv
		L7 = rw
		Ma = rx
		Mb = ry
		Mc = rz
		Md = rA
		Me = rB
		Mf = rC
		Mg = rD
		Mh = rE
		Mi = rF
		Mj = rG
		Mk = rH
		Ml = rI
		Mm = rJ
		Mn = rK
		Mo = rL
		Mp = rM
		Mq = rN
		Mr = rO
		Ms = rP
		Mt = rQ
		Mu = rR
		Mv = rS
		Mw = rT
		Mx = rU
		My = rV
		Mz = rW
		MA = rX
		MB = rY
		MC = rZ
		MD = r0
		ME = r1
		MF = r2
		MG = r3
		MH = r4
		MI = r5
		MJ = r6
		MK = r7
		ML = r8
		MM = r9
		MN = sa
		MO = sb
		MP = C9
		MQ = Da
		MR = Db
		MS = Dc
		MT = Dd
		MU = De
		MV = Df
		v6 = v4
		IE = IB
		goto bs
	}
	u = ma
	a1 = rc
	N1 = rd
	I7 = oX
	wE = iB
	afz = re
	vn = bI + 456
	afA = rf
	cy = bI
	afB = rg
	bh = rh
	J = ri
	afC = rj
	afD = rk
	afE = rl
	bm = mb
	N2 = rm
	afF = rn
	aY = ro
	vo = rp
	afG = rq
	HP = rr
	HQ = rs
	afH = rt
	afI = ru
	afJ = rv
	afK = rw
	afL = rx
	afM = ry
	afN = rz
	afO = rA
	afP = rB
	afQ = rC
	afR = rD
	afS = rE
	afT = rF
	afU = rG
	afV = rH
	afW = rI
	afX = rJ
	afY = rK
	afZ = rL
	af0 = rM
	af1 = rN
	af2 = rO
	af3 = rP
	af4 = rQ
	af5 = rR
	af6 = rS
	af7 = rT
	af8 = rU
	af9 = rV
	aga = rW
	agb = rX
	agc = rY
	vp = rZ
	vq = r0
	vr = r1
	vs = r2
	vt = r3
	vu = r4
	vv = r5
	agd = r6
	HR = r7
	age = r8
	agf = r9
	N3 = sa
	agg = sb
	pk = v4
	S0 = v5
ey:
	if guarded && uint64(vn) >= m.MaxMem || !guarded && uint64(vn)|(m.MemSize.Load()-uint64(vn+8)) >= 1<<48 {
		panic(oob{})
	}
	N4 = *(*int64)(unsafe.Add(a, uint64(vn)))
	if guarded && uint64(cy) >= m.MaxMem || !guarded && uint64(cy)|(m.MemSize.Load()-uint64(cy+80)) >= 1<<48 {
		panic(oob{})
	}
	aE0 = *(*int64)(unsafe.Add(a, uint64(cy)+72))
	if 1 < uint64(aE0) {
		goto ez
	}
eA:
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+16)) >= 1<<48 {
		panic(oob{})
	}
	agh = *(*int64)(unsafe.Add(a, uint64(a1)+8))
	if agh != 0 {
		goto eB
	}
eC:
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+36)) >= 1<<48 {
		panic(oob{})
	}
	azZ = *(*int32)(unsafe.Add(a, uint64(bm)+32))
	if azZ == -1 {
		fF = cy
		goto r
	}
	HS = *(*int64)(unsafe.Add(a, uint64(a1)+8))
	if HS == 0 {
		goto bw
	}
	agk = 1
	HT = 0
	if HS != agk {
		goto eD
	}
	vx = HT
	fz = HT
eE:
	if HS&agk == 0 {
		HU = fz
		goto bx
	}
	if guarded && uint64(J+vx<<2) >= m.MaxMem || !guarded && uint64(J+vx<<2)|(m.MemSize.Load()-uint64(J+vx<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	pn = *(*int32)(unsafe.Add(a, uint64(J+vx<<2)))
	if guarded && uint64(aY+base.I64_extend_i32_u(pn)*56) >= m.MaxMem || !guarded && uint64(aY+base.I64_extend_i32_u(pn)*56)|(m.MemSize.Load()-uint64(aY+base.I64_extend_i32_u(pn)*56+4)) >= 1<<48 {
		panic(oob{})
	}
	az2 = *(*int32)(unsafe.Add(a, uint64(aY+base.I64_extend_i32_u(pn)*56)))
	if az2 == -1 {
		HU = fz
		goto bx
	}
	if guarded && uint64(J+fz<<2) >= m.MaxMem || !guarded && uint64(J+fz<<2)|(m.MemSize.Load()-uint64(J+fz<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J+fz<<2))) = pn
	HU = fz + 1
bx:
	N7 = *(*int64)(unsafe.Add(a, uint64(a1)+8))
	if HU != N7 {
		goto eF
	}
	if uint64(N7) < 2 {
		goto bw
	}
	if guarded {
		if uint64(vo) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(J) >= m.MaxMem {
			panic(oob{})
		}
	}
	agm = N7
	vy = J
	vz = vo
eG:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(vz)|(m.MemSize.Load()-uint64(vz+8)) >= 1<<48 {
		panic(oob{})
	}
	aFa = *(*int64)(unsafe.Add(a, uint64(vz)))
	cN = HP + aFa
	if !guarded && uint64(vy)|(m.MemSize.Load()-uint64(vy+4)) >= 1<<48 {
		panic(oob{})
	}
	HV = int64(*(*uint32)(unsafe.Add(a, uint64(vy))))
	if guarded && uint64(aY+HV*56) >= m.MaxMem || !guarded && uint64(aY+HV*56)|(m.MemSize.Load()-uint64(aY+HV*56+4)) >= 1<<48 {
		panic(oob{})
	}
	po = *(*int32)(unsafe.Add(a, uint64(aY+HV*56)))
	wF = 128
	az3 = po | wF
	if guarded && uint64(cN) >= m.MaxMem || !guarded && uint64(cN)|(m.MemSize.Load()-uint64(cN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cN))) = uint8(az3)
	HW = 4
	az4 = po >> 28 & 127
	if !guarded && uint64(cN+HW)|(m.MemSize.Load()-uint64(cN+HW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cN+HW))) = uint8(az4)
	az5 = int32(uint32(po)>>21) | wF
	*(*uint8)(unsafe.Add(a, uint64(cN+3))) = uint8(az5)
	az6 = int32(uint32(po)>>14) | wF
	*(*uint8)(unsafe.Add(a, uint64(cN+2))) = uint8(az6)
	agn = 1
	az7 = int32(uint32(po)>>7) | wF
	*(*uint8)(unsafe.Add(a, uint64(cN+agn))) = uint8(az7)
	ago = agm - agn
	if ago != 0 {
		agm = ago
		vy = vy + HW
		vz = vz + 8
		goto eG
	}
bw:
	if wE&255 == 0 {
		goto eH
	}
	vA = base.I64_extend_i32_u(I7)
	if guarded && uint64(u+vA<<2) >= m.MaxMem || !guarded && uint64(u+vA<<2)|(m.MemSize.Load()-uint64(u+vA<<2+int64(_consts[20]))) >= 1<<48 {
		panic(oob{})
	}
	az8 = *(*int32)(unsafe.Add(a, uint64(u+vA<<2)+uint64(_consts[21])))
	if az8 == 0 {
		goto eI
	}
	m.StepsLeft = d - 1
	Fn16645(m, u, vA)
	a = m.M
	d = m.StepsLeft
eI:
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+int64(_consts[22]))) >= 1<<48 {
		panic(oob{})
	}
	aFb = *(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[23])))
	*(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[23]))) = aFb + 1
eH:
	N8 = m.G0
	am = N8 - 32
	m.G0 = am
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+int64(_consts[24]))) >= 1<<48 {
		panic(oob{})
	}
	S1 = *(*int32)(unsafe.Add(a, uint64(u)+uint64(_consts[25])))
	S2 = (S1 + 1) & 1023
	fA = u + 9285728
	oB = base.I64_extend_i32_u(S1)
	if guarded && uint64(fA+oB<<2) >= m.MaxMem || !guarded && uint64(fA+oB<<2)|(m.MemSize.Load()-uint64(fA+oB<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	az9 = *(*int32)(unsafe.Add(a, uint64(fA+oB<<2)))
	if az9 != 0 {
		goto eJ
	}
	S5 = S2
	agq = oB
eK:
	*(*int32)(unsafe.Add(a, uint64(u)+uint64(_consts[25]))) = S5
	an = agq
eL:
	m.G0 = am + 32
	agr = *(*int64)(unsafe.Add(a, uint64(a1)+8))
	if agr == 0 {
		fF = cy
		goto r
	}
	HX = agr - 1
	oD = J
	S6 = 0
eM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if S6&1 == 0 {
		goto eN
	}
	if HX == 0 {
		goto by
	}
	Tl = 1
eO:
	HX = HX - 1
	oD = oD + 4
	S6 = Tl
	goto eM
r:
	m.G0 = fF + 768
	m.StepsLeft = d
	return
at:
	if Jb&255 == 0 {
		goto eP
	}
eQ:
	if guarded && uint64(ie) >= m.MaxMem || !guarded && uint64(ie)|(m.MemSize.Load()-uint64(ie+int64(_consts[26]))) >= 1<<48 {
		panic(oob{})
	}
	aFr = *(*int64)(unsafe.Add(a, uint64(ie)+uint64(_consts[27])))
	*(*int64)(unsafe.Add(a, uint64(ie)+uint64(_consts[27]))) = aFr + 1
	fF = Oc
	goto r
bo:
	r = bz
	dr = oF
	z = j
	Z = 0
	eP = iN
	vL = OT
	ds = 0
	bk = iN
	goto dU
du:
	if !guarded && uint64(bz)|(m.MemSize.Load()-uint64(bz+176)) >= 1<<48 {
		panic(oob{})
	}
	aAv = *(*int64)(unsafe.Add(a, uint64(bz)+168))
	Je = aAv&(Jc-Jd) + Jd
	goto dv
s:
	if wN == 0 {
		il = vE
		goto as
	}
	Jg = wN
	goto dA
eR:
	Op = O & 255
	if Op != 0 {
		goto eS
	}
eT:
	if 33554432 <= uint32(O) {
		goto s
	}
	goto a
dz:
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	agA = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if agA != 0 {
		goto a
	}
	if guarded && uint64(bA) >= m.MaxMem || !guarded && uint64(bA)|(m.MemSize.Load()-uint64(bA+8)) >= 1<<48 {
		panic(oob{})
	}
	aAx = *(*int64)(unsafe.Add(a, uint64(bA)))
	m.StepsLeft = d - 1
	Fn17997(m, j+696, O)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+737)) >= 1<<48 {
		panic(oob{})
	}
	agB = int32(*(*uint8)(unsafe.Add(a, uint64(j)+736)))
	if agB != 0 {
		goto a
	}
	if O&1056964608 == 134217728 {
		goto eU
	}
	if O&-3969 == -721211297 {
		goto a
	}
	if O&-3873 == -721211233 {
		goto a
	}
	if O&-32 == -720669664 {
		goto a
	}
	if O&1073740800 == 952090624 {
		goto a
	}
	if O&1059064832 != 941621248 {
		goto o
	}
	if O&32768 == 0 {
		goto a
	}
	if O&28672 != 0 {
		goto o
	}
	goto a
dy:
	if uint32((fG-76)&255) < 13 {
		goto a
	}
	goto s
dx:
	ig = fG - 33
	if uint32(ig) < 12 {
		goto eR
	}
	switch fG - 57 {
	case 0, 2:
	default:
		goto a
	case 8:
		goto eV
	}
	if O&223 != 0 {
		goto s
	}
	goto a
eV:
	if 3 < uint32(O&255) {
		goto s
	}
	if 3 <= uint32(int32(uint32(O)>>8)&255) {
		goto s
	}
	goto a
o:
	m.StepsLeft = d - 1
	Fn17998(m, j+744, O, aAx)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+761)) >= 1<<48 {
		panic(oob{})
	}
	agC = int32(*(*uint8)(unsafe.Add(a, uint64(j)+760)))
	if agC == 0 {
		goto x
	}
	vF = int32(*(*uint8)(unsafe.Add(a, uint64(j)+748)))
	Om = int32(*(*uint8)(unsafe.Add(a, uint64(j)+744)))
	ih = Om - 33
	if 12 <= uint32(ih) {
		goto eW
	}
	On = int32(*(*uint8)(unsafe.Add(a, uint64(j)+751)))
	if vF&255 != 0 {
		goto eX
	}
	if 1 < uint32(On&255) {
		goto x
	}
	goto a
eY:
	if H0 != 31 {
		goto o
	}
	if O&32768 == 0 {
		goto o
	}
	if Oj == 31 {
		goto a
	}
	goto o
eZ:
	if Ok != 0 {
		goto o
	}
	if H0 != 31 {
		goto o
	}
	Ol = 0
	if base.B2i32(O&4194304 == Ol)|base.B2i32(Oj&255 == 31) == Ol {
		goto o
	}
	goto a
eU:
	Oi = 31
	H0 = int32(uint32(O)>>10) & Oi
	Oj = int32(uint32(O)>>16) & Oi
	Ok = O & 2097152
	if O&8388608 == 0 {
		goto eZ
	}
	if Ok == 0 {
		goto eY
	}
	if H0 != 31 {
		goto o
	}
	goto a
x:
	m.StepsLeft = d - 1
	Fn17999(m, j+592, O)
	a = m.M
	d = m.StepsLeft
	agE = int32(*(*uint8)(unsafe.Add(a, uint64(j)+648)))
	if agE != 0 {
		goto a
	}
	if O&2145443840 != 448806912 {
		goto s
	}
	Oo = 3072
	if base.B2i32(O&Oo == Oo)^base.B2i32(O < 0) != 0 {
		goto s
	}
	goto a
e0:
	if vF&223 == 0 {
		goto a
	}
	goto x
eW:
	switch Om - 57 {
	case 0, 2:
		goto e0
	default:
		goto a
	case 8:
	}
	if 3 < uint32(vF&255) {
		goto x
	}
	agD = int32(*(*uint8)(unsafe.Add(a, uint64(j)+749)))
	if 3 <= uint32(agD) {
		goto x
	}
	goto a
eX:
	if uint32(ih&255) <= 10 {
		goto e1
	}
	Uo = 0
e2:
	if Uo != base.I64_extend_i32_u(vF)&255 {
		goto x
	}
	if 2 <= uint32(On&255) {
		goto x
	}
	goto a
e1:
	if guarded && uint64(base.I64_extend_i32_u(ih)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ih)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ih)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aAy = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ih)&255<<3)+uint64(_consts[31])))
	Uo = aAy
	goto e2
eS:
	if uint32(ig&255) <= 10 {
		goto e3
	}
	Up = 0
e4:
	if Up != base.I64_extend_i32_u(Op) {
		goto s
	}
	goto eT
e3:
	if guarded && uint64(base.I64_extend_i32_u(ig)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ig)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ig)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aAz = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ig)&255<<3)+uint64(_consts[31])))
	Up = aAz
	goto e4
e5:
	OA = base.I32_wrap_i64(pO)
	Uu = pI + 1
	if Uu != Jg {
		pI = Uu
		dp = H6
		Or = 0
		H1 = OA
		goto bp
	}
	H7 = OA
	goto dE
W:
	agG = base.B2i32(pH == 0)
	if pH == 0 {
		oI = dp
		goto X
	}
	if guarded {
		if uint64(F) >= m.MaxMem {
			panic(oob{})
		}
	}
	pL = F
	wP = 0
	H3 = 0
e6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(pL)|(m.MemSize.Load()-uint64(pL+4)) >= 1<<48 {
		panic(oob{})
	}
	wQ = int64(*(*uint32)(unsafe.Add(a, uint64(pL))))
	if guarded && uint64(eF+wQ*56) >= m.MaxMem || !guarded && uint64(eF+wQ*56)|(m.MemSize.Load()-uint64(eF+wQ*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aAE = *(*int64)(unsafe.Add(a, uint64(eF+wQ*56)))
	if wO != aAE {
		goto e7
	}
	Os = int32(1) << (uint(H3) % 32)
	if Os&dp != 0 {
		oI = dp
		goto X
	}
	pM = j + 544 + wP
	Ot = 255
	if guarded && uint64(pM) >= m.MaxMem || !guarded && uint64(pM)|(m.MemSize.Load()-uint64(pM+1)) >= 1<<48 {
		panic(oob{})
	}
	agH = int32(*(*uint8)(unsafe.Add(a, uint64(pM))))
	Ou = agH + 1
	if uint32(Ot) <= uint32(Ou) {
		goto e8
	}
	Ov = Ou
e9:
	*(*uint8)(unsafe.Add(a, uint64(pM))) = uint8(Ov)
	H4 = int32(int64(Os) | int64(dp))
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+1)) >= 1<<48 {
		panic(oob{})
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint64(ba))))
	if 6 < uint32(ii) {
		oI = H4
		goto X
	}
	agI = ii + 1
	*(*uint8)(unsafe.Add(a, uint64(ba))) = uint8(agI)
	if guarded && uint64(bB+base.I64_extend_i32_u(ii)) >= m.MaxMem || !guarded && uint64(bB+base.I64_extend_i32_u(ii))|(m.MemSize.Load()-uint64(bB+base.I64_extend_i32_u(ii)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bB+base.I64_extend_i32_u(ii)))) = uint8(wP)
	if oH == 0 {
		ij = H4
		goto bz
	}
	dq = H4
	goto w
dB:
	aAD = int64(*(*uint16)(unsafe.Add(a, uint64(pJ)+4)))
	wO = aAD + Jh&-4096
	pK = Ji
	oH = H2
	goto W
dC:
	aAC = *(*int64)(unsafe.Add(a, uint64(iO)+24))
	wO = Jh
	pK = aAC
	oH = 0
	goto W
dD:
	aAB = *(*int64)(unsafe.Add(a, uint64(iO)+24))
	wO = aAB
	pK = Ji
	oH = H2
	goto W
bz:
	if pH == 0 {
		dq = ij
		goto w
	}
	if guarded {
		if uint64(F) >= m.MaxMem {
			panic(oob{})
		}
	}
	pN = F
	pO = 0
	H5 = 0
fa:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(pN)|(m.MemSize.Load()-uint64(pN+4)) >= 1<<48 {
		panic(oob{})
	}
	wR = int64(*(*uint32)(unsafe.Add(a, uint64(pN))))
	if guarded && uint64(eF+wR*56) >= m.MaxMem || !guarded && uint64(eF+wR*56)|(m.MemSize.Load()-uint64(eF+wR*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aAF = *(*int64)(unsafe.Add(a, uint64(eF+wR*56)))
	if pK != aAF {
		goto fb
	}
	Ow = int32(1) << (uint(H5) % 32)
	if Ow&ij != 0 {
		dq = ij
		goto w
	}
	pP = j + 544 + pO
	Ox = 255
	if guarded && uint64(pP) >= m.MaxMem || !guarded && uint64(pP)|(m.MemSize.Load()-uint64(pP+1)) >= 1<<48 {
		panic(oob{})
	}
	agJ = int32(*(*uint8)(unsafe.Add(a, uint64(pP))))
	Oy = agJ + 1
	if uint32(Ox) <= uint32(Oy) {
		goto fc
	}
	Oz = Oy
fd:
	*(*uint8)(unsafe.Add(a, uint64(pP))) = uint8(Oz)
	H6 = int32(int64(Ow) | int64(ij))
	aAG = *(*int64)(unsafe.Add(a, uint64(iO)+24))
	if pK == aAG {
		goto e5
	}
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+1)) >= 1<<48 {
		panic(oob{})
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint64(ba))))
	if 6 < uint32(ik) {
		dq = H6
		goto w
	}
	agK = ik + 1
	*(*uint8)(unsafe.Add(a, uint64(ba))) = uint8(agK)
	if guarded && uint64(bB+base.I64_extend_i32_u(ik)) >= m.MaxMem || !guarded && uint64(bB+base.I64_extend_i32_u(ik))|(m.MemSize.Load()-uint64(bB+base.I64_extend_i32_u(ik)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bB+base.I64_extend_i32_u(ik)))) = uint8(pO)
	dq = H6
	goto w
X:
	if oH != 0 {
		dq = oI
		goto w
	}
	ij = oI
	goto bz
e7:
	Ur = wP + 1
	if Ur != pH {
		pL = pL + 4
		wP = Ur
		H3 = H3 + 1
		goto e6
	}
	oI = dp
	goto X
e8:
	Ov = Ot
	goto e9
fb:
	Us = pO + 1
	if pH != Us {
		pN = pN + 4
		pO = Us
		H5 = H5 + 1
		goto fa
	}
	dq = ij
	goto w
fc:
	Oz = Ox
	goto fd
dF:
	OC = 0
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+697)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+696)) = uint8(OC)
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+745)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+744)) = uint8(OC)
	eG = Jj
	bC = 1
	oK = 1
fe:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	iP = bC - 1
	pQ = iP + (j + 696)
	if guarded && uint64(pQ) >= m.MaxMem || !guarded && uint64(pQ)|(m.MemSize.Load()-uint64(pQ+1)) >= 1<<48 {
		panic(oob{})
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint64(pQ))))
	if guarded && uint64(j+744+iP) >= m.MaxMem || !guarded && uint64(j+744+iP)|(m.MemSize.Load()-uint64(j+744+iP+1)) >= 1<<48 {
		panic(oob{})
	}
	OD = int32(*(*uint8)(unsafe.Add(a, uint64(j+744+iP))))
	eH = base.I64_extend_i32_u(OD) & 255
	if guarded && uint64(eH+(j+504)) >= m.MaxMem || !guarded && uint64(eH+(j+504))|(m.MemSize.Load()-uint64(eH+(j+504)+1)) >= 1<<48 {
		panic(oob{})
	}
	agN = int32(*(*uint8)(unsafe.Add(a, uint64(eH+(j+504)))))
	if uint32(im) < uint32(agN) {
		goto ff
	}
	if guarded && uint64(j+456+eG) >= m.MaxMem || !guarded && uint64(j+456+eG)|(m.MemSize.Load()-uint64(j+456+eG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+456+eG))) = uint8(OD)
	wS = eG + 1
	wT = iP
	vG = oK
bA:
	if wT != 0 {
		eG = wS
		bC = wT
		oK = vG
		goto fe
	}
	Uw = wS
	OH = vG
	goto dG
ff:
	OE = 1
	agO = im + OE
	*(*uint8)(unsafe.Add(a, uint64(pQ))) = uint8(agO)
	if guarded && uint64(base.I64_extend_i32_u(im)+(j+328+eH<<3)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(im)+(j+328+eH<<3))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(im)+(j+328+eH<<3)+1)) >= 1<<48 {
		panic(oob{})
	}
	OF = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(im)+(j+328+eH<<3)))))
	OG = OE << (uint(OF) % 32)
	if OG&oK != 0 {
		wS = eG
		wT = bC
		vG = oK
		goto bA
	}
	agP = 0
	if guarded && uint64(j+696+bC) >= m.MaxMem || !guarded && uint64(j+696+bC)|(m.MemSize.Load()-uint64(j+696+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+696+bC))) = uint8(agP)
	if guarded && uint64(j+744+bC) >= m.MaxMem || !guarded && uint64(j+744+bC)|(m.MemSize.Load()-uint64(j+744+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+744+bC))) = uint8(OF)
	wS = eG
	wT = bC + 1
	vG = int32(int64(OG) | int64(oK))
	goto bA
dJ:
	OK = 1
	agT = in + OK
	*(*uint8)(unsafe.Add(a, uint64(pR))) = uint8(agT)
	if guarded && uint64(base.I64_extend_i32_u(in)+(j+328+eJ<<3)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(in)+(j+328+eJ<<3))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(in)+(j+328+eJ<<3)+1)) >= 1<<48 {
		panic(oob{})
	}
	OL = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(in)+(j+328+eJ<<3)))))
	OM = OK << (uint(OL) % 32)
	if OM&oM != 0 {
		wV = eI
		wW = bD
		vH = oM
		goto br
	}
	agU = 0
	if guarded && uint64(j+696+bD) >= m.MaxMem || !guarded && uint64(j+696+bD)|(m.MemSize.Load()-uint64(j+696+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+696+bD))) = uint8(agU)
	if guarded && uint64(j+744+bD) >= m.MaxMem || !guarded && uint64(j+744+bD)|(m.MemSize.Load()-uint64(j+744+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+744+bD))) = uint8(OL)
	wV = eI
	wW = bD + 1
	vH = int32(int64(OM) | int64(oM))
	goto br
dL:
	agV = 0
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+697)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+696)) = uint8(agV)
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+745)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+744)) = uint8(wY)
	eK = Jk
	bE = 1
	oN = int32(int64(ON) | int64(vJ))
fg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	iS = bE - 1
	pS = iS + (j + 696)
	if guarded && uint64(pS) >= m.MaxMem || !guarded && uint64(pS)|(m.MemSize.Load()-uint64(pS+1)) >= 1<<48 {
		panic(oob{})
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint64(pS))))
	if guarded && uint64(j+744+iS) >= m.MaxMem || !guarded && uint64(j+744+iS)|(m.MemSize.Load()-uint64(j+744+iS+1)) >= 1<<48 {
		panic(oob{})
	}
	OO = int32(*(*uint8)(unsafe.Add(a, uint64(j+744+iS))))
	eL = base.I64_extend_i32_u(OO) & 255
	if guarded && uint64(eL+(j+504)) >= m.MaxMem || !guarded && uint64(eL+(j+504))|(m.MemSize.Load()-uint64(eL+(j+504)+1)) >= 1<<48 {
		panic(oob{})
	}
	agW = int32(*(*uint8)(unsafe.Add(a, uint64(eL+(j+504)))))
	if uint32(io) < uint32(agW) {
		goto fh
	}
	if guarded && uint64(j+456+eK) >= m.MaxMem || !guarded && uint64(j+456+eK)|(m.MemSize.Load()-uint64(j+456+eK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+456+eK))) = uint8(OO)
	wZ = eK + 1
	w0 = iS
	vK = oN
bB:
	if w0 != 0 {
		eK = wZ
		bE = w0
		oN = vK
		goto fg
	}
	Uy = wZ
	OS = vK
	goto dM
fh:
	OP = 1
	agX = io + OP
	*(*uint8)(unsafe.Add(a, uint64(pS))) = uint8(agX)
	if guarded && uint64(base.I64_extend_i32_u(io)+(j+328+eL<<3)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(io)+(j+328+eL<<3))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(io)+(j+328+eL<<3)+1)) >= 1<<48 {
		panic(oob{})
	}
	OQ = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(io)+(j+328+eL<<3)))))
	OR = OP << (uint(OQ) % 32)
	if OR&oN != 0 {
		wZ = eK
		w0 = bE
		vK = oN
		goto bB
	}
	agY = 0
	if guarded && uint64(j+696+bE) >= m.MaxMem || !guarded && uint64(j+696+bE)|(m.MemSize.Load()-uint64(j+696+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+696+bE))) = uint8(agY)
	if guarded && uint64(j+744+bE) >= m.MaxMem || !guarded && uint64(j+744+bE)|(m.MemSize.Load()-uint64(j+744+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+744+bE))) = uint8(OQ)
	wZ = eK
	w0 = bE + 1
	vK = int32(int64(OR) | int64(oN))
	goto bB
dN:
	cR = 0
	goto dP
dQ:
	eO = 2
	if guarded && uint64(j+456+(iQ-cR)) >= m.MaxMem || !guarded && uint64(j+456+(iQ-cR))|(m.MemSize.Load()-uint64(j+456+(iQ-cR)+1)) >= 1<<48 {
		panic(oob{})
	}
	w3 = int64(*(*uint8)(unsafe.Add(a, uint64(j+456+(iQ-cR)))))
	if guarded && uint64(F+w3<<(uint(eO)%64)) >= m.MaxMem || !guarded && uint64(F+w3<<(uint(eO)%64))|(m.MemSize.Load()-uint64(F+w3<<(uint(eO)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	ag1 = *(*int32)(unsafe.Add(a, uint64(F+w3<<(uint(eO)%64))))
	if guarded && uint64(j+592+cR<<(uint(eO)%64)) >= m.MaxMem || !guarded && uint64(j+592+cR<<(uint(eO)%64))|(m.MemSize.Load()-uint64(j+592+cR<<(uint(eO)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(j+592+cR<<(uint(eO)%64)))) = ag1
	goto dR
dS:
	base.MemoryCopy64(m, F, j+592, UB)
	goto dT
dV:
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+176)) >= 1<<48 {
		panic(oob{})
	}
	aAK = *(*int64)(unsafe.Add(a, uint64(r)+168))
	w4 = aAK&(Jn-Jo) + Jo
	goto dW
dX:
	Jp = cS
	goto dY
dZ:
	w5 = cS
	goto d0
t:
	if w6 == 0 {
		ie = r
		Jb = dr
		Oc = z
		oE = eP
		goto at
	}
	fU = Jq
	goto d5
fi:
	O8 = G & 255
	if O8 != 0 {
		goto fj
	}
fk:
	if 33554432 <= uint32(G) {
		goto t
	}
	goto c
d4:
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	ag2 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if ag2 != 0 {
		goto c
	}
	if !guarded && uint64(cT+2517272)|(m.MemSize.Load()-uint64(cT+2517272+8)) >= 1<<48 {
		panic(oob{})
	}
	aAM = *(*int64)(unsafe.Add(a, uint64(cT+2517272)))
	m.StepsLeft = d - 1
	Fn17997(m, z+592, G)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(z) >= m.MaxMem || !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+633)) >= 1<<48 {
		panic(oob{})
	}
	ag3 = int32(*(*uint8)(unsafe.Add(a, uint64(z)+632)))
	if ag3 != 0 {
		goto c
	}
	o = z + 744
	H8 = 31
	fI = G & H8
	iq = int32(uint32(G) >> 30)
	ir = int32(uint32(G)>>5) & H8
	oO = int32(uint32(G)>>16) & H8
	if G&1056964608 == 134217728 {
		goto fl
	}
	OZ = G & -3841
	if OZ == -721211297 {
		goto fm
	}
	if G&-3873 == -721211233 {
		goto fn
	}
	if OZ == -721211169 {
		goto fo
	}
	if G&-32 == -720669664 {
		goto fp
	}
	if G&1073740800 == 952090624 {
		goto fq
	}
	if G&1059064832 == 941621248 {
		goto fr
	}
	O2 = 0
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(o))) = O2
	if !guarded && uint64(z+747)|(m.MemSize.Load()-uint64(z+747+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+747))) = O2
d:
	if !guarded && uint64(z)|(m.MemSize.Load()-uint64(z+751)) >= 1<<48 {
		panic(oob{})
	}
	ahp = int32(*(*uint8)(unsafe.Add(a, uint64(z)+750)))
	if ahp != 0 {
		goto c
	}
	m.StepsLeft = d - 1
	Fn17998(m, z+696, G, aAM)
	a = m.M
	d = m.StepsLeft
	ahq = int32(*(*uint8)(unsafe.Add(a, uint64(z)+712)))
	if ahq == 0 {
		goto y
	}
	vM = int32(*(*uint8)(unsafe.Add(a, uint64(z)+700)))
	O5 = int32(*(*uint8)(unsafe.Add(a, uint64(z)+696)))
	is = O5 - 33
	if 12 <= uint32(is) {
		goto fs
	}
	O6 = int32(*(*uint8)(unsafe.Add(a, uint64(z)+703)))
	if vM&255 != 0 {
		goto ft
	}
	if 1 < uint32(O6&255) {
		goto y
	}
	goto c
d3:
	if uint32((fH-76)&255) < 13 {
		goto c
	}
	goto t
d2:
	ip = fH - 33
	if uint32(ip) < 12 {
		goto fi
	}
	switch fH - 57 {
	case 0, 2:
	default:
		goto c
	case 8:
		goto fu
	}
	if G&223 != 0 {
		goto t
	}
	goto c
fu:
	if 3 < uint32(G&255) {
		goto t
	}
	if 3 <= uint32(int32(uint32(G)>>8)&255) {
		goto t
	}
	goto c
fm:
	ahn = 31
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+4)) = uint16(ahn)
	*(*int32)(unsafe.Add(a, uint64(o))) = 522125318
	aho = 1
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+6)) = uint8(aho)
	goto d
fv:
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+5)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+4)) = uint8(oO)
	*(*uint8)(unsafe.Add(a, uint64(o)+3)) = uint8(ir)
	*(*uint8)(unsafe.Add(a, uint64(o)+2)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint64(o)+1)) = uint8(iq)
	ahl = 3
	*(*uint8)(unsafe.Add(a, uint64(o))) = uint8(ahl)
	ahm = 256
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+5)) = uint16(ahm)
	goto d
fw:
	O4 = 0
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(o))) = O4
	if !guarded && uint64(z+747)|(m.MemSize.Load()-uint64(z+747+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+747))) = O4
	goto d
fl:
	H9 = int32(uint32(G)>>10) & 31
	OU = G & 2097152
	OV = G & 4194304
	if G&8388608 != 0 {
		goto fx
	}
	if base.B2i32(OU == 0)&base.B2i32(H9 == 31) == 0 {
		OW = 0
		if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(o))) = OW
		if !guarded && uint64(z+747)|(m.MemSize.Load()-uint64(z+747+4)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(z+747))) = OW
		goto d
	}
	if OV == 0 {
		goto fv
	}
	if oO == 31 {
		goto fy
	}
	OY = 0
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(o))) = OY
	if !guarded && uint64(z+747)|(m.MemSize.Load()-uint64(z+747+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+747))) = OY
	goto d
fz:
	if H9 != 31 {
		goto bC
	}
	if G&32768 == 0 {
		goto bC
	}
	if oO == 31 {
		goto fA
	}
bC:
	OX = 0
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(o))) = OX
	if !guarded && uint64(z+747)|(m.MemSize.Load()-uint64(z+747+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+747))) = OX
	goto d
fx:
	if OU == 0 {
		goto fz
	}
	if H9 != 31 {
		goto fw
	}
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+5)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+4)) = uint8(oO)
	*(*uint8)(unsafe.Add(a, uint64(o)+3)) = uint8(ir)
	*(*uint8)(unsafe.Add(a, uint64(o)+2)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint64(o)+1)) = uint8(iq)
	ag4 = 5
	*(*uint8)(unsafe.Add(a, uint64(o))) = uint8(ag4)
	ag5 = 256
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+5)) = uint16(ag5)
	goto d
fA:
	ag6 = 31
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+4)) = uint16(ag6)
	*(*uint8)(unsafe.Add(a, uint64(o)+3)) = uint8(ir)
	*(*uint8)(unsafe.Add(a, uint64(o)+2)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint64(o)+1)) = uint8(iq)
	ag7 = 1
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+6)) = uint8(ag7)
	*(*uint8)(unsafe.Add(a, uint64(o))) = uint8(base.B2i32(OV == 0))
	goto d
fy:
	ag8 = 31
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+4)) = uint16(ag8)
	*(*uint8)(unsafe.Add(a, uint64(o)+3)) = uint8(ir)
	*(*uint8)(unsafe.Add(a, uint64(o)+2)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint64(o)+1)) = uint8(iq)
	ag9 = 2
	*(*uint8)(unsafe.Add(a, uint64(o))) = uint8(ag9)
	aha = 1
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+6)) = uint8(aha)
	goto d
fn:
	ahb = 31
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+4)) = uint16(ahb)
	*(*int32)(unsafe.Add(a, uint64(o))) = 522125320
	ahc = 1
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+6)) = uint8(ahc)
	goto d
fo:
	ahd = 31
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+4)) = uint16(ahd)
	*(*int32)(unsafe.Add(a, uint64(o))) = 522125321
	ahe = 1
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+6)) = uint8(ahe)
	goto d
fp:
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+3)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+2)) = uint8(fI)
	ahf = 775
	*(*uint16)(unsafe.Add(a, uint64(o))) = uint16(ahf)
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(o)+3)) = 16785183
	goto d
fq:
	ahg = 31
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+4)) = uint16(ahg)
	*(*uint8)(unsafe.Add(a, uint64(o)+3)) = uint8(ir)
	*(*uint8)(unsafe.Add(a, uint64(o)+2)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint64(o)+1)) = uint8(iq)
	ahh = 0
	*(*uint8)(unsafe.Add(a, uint64(o))) = uint8(ahh)
	ahi = 1
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+6)) = uint8(ahi)
	goto d
fB:
	O3 = 0
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(o))) = O3
	if !guarded && uint64(z+747)|(m.MemSize.Load()-uint64(z+747+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(z+747))) = O3
	goto d
fr:
	O0 = int32(uint32(G)>>12) & 7
	if G&32768 != 0 {
		goto fC
	}
	O1 = O0
fD:
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+6)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+5)) = uint8(O1)
	*(*uint8)(unsafe.Add(a, uint64(o)+4)) = uint8(oO)
	*(*uint8)(unsafe.Add(a, uint64(o)+3)) = uint8(ir)
	*(*uint8)(unsafe.Add(a, uint64(o)+2)) = uint8(fI)
	*(*uint8)(unsafe.Add(a, uint64(o)+1)) = uint8(iq)
	ahj = 4
	*(*uint8)(unsafe.Add(a, uint64(o))) = uint8(ahj)
	ahk = 1
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+7)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+6)) = uint8(ahk)
	goto d
fC:
	if O0 != 0 {
		goto fB
	}
	O1 = 8
	goto fD
y:
	m.StepsLeft = d - 1
	Fn17999(m, z+328, G)
	a = m.M
	d = m.StepsLeft
	ahs = int32(*(*uint8)(unsafe.Add(a, uint64(z)+384)))
	if ahs != 0 {
		goto c
	}
	if G&2145443840 != 448806912 {
		goto t
	}
	O7 = 3072
	if base.B2i32(G&O7 == O7)^base.B2i32(G < 0) != 0 {
		goto t
	}
	goto c
fE:
	if vM&223 == 0 {
		goto c
	}
	goto y
fs:
	switch O5 - 57 {
	case 0, 2:
		goto fE
	default:
		goto c
	case 8:
	}
	if 3 < uint32(vM&255) {
		goto y
	}
	ahr = int32(*(*uint8)(unsafe.Add(a, uint64(z)+701)))
	if 3 <= uint32(ahr) {
		goto y
	}
	goto c
ft:
	if uint32(is&255) <= 10 {
		goto fF
	}
	UF = 0
fG:
	if UF != base.I64_extend_i32_u(vM)&255 {
		goto y
	}
	if 2 <= uint32(O6&255) {
		goto y
	}
	goto c
fF:
	if guarded && uint64(base.I64_extend_i32_u(is)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(is)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(is)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aAN = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(is)&255<<3)+uint64(_consts[31])))
	UF = aAN
	goto fG
fj:
	if uint32(ip&255) <= 10 {
		goto fH
	}
	UG = 0
fI:
	if UG != base.I64_extend_i32_u(O8) {
		goto t
	}
	goto fk
fH:
	if guarded && uint64(base.I64_extend_i32_u(ip)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(ip)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(ip)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aAO = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(ip)&255<<3)+uint64(_consts[31])))
	UG = aAO
	goto fI
au:
	if guarded && uint64(cx) >= m.MaxMem || !guarded && uint64(cx)|(m.MemSize.Load()-uint64(cx+8)) >= 1<<48 {
		panic(oob{})
	}
	aEO = *(*int64)(unsafe.Add(a, uint64(cx)))
	if guarded && uint64(c7) >= m.MaxMem || !guarded && uint64(c7)|(m.MemSize.Load()-uint64(c7+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c7))) = aEO
	if guarded && uint64(dg) >= m.MaxMem || !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	aEP = *(*int64)(unsafe.Add(a, uint64(dg)))
	if guarded && uint64(c9) >= m.MaxMem || !guarded && uint64(c9)|(m.MemSize.Load()-uint64(c9+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c9))) = aEP
	if guarded && uint64(dh) >= m.MaxMem || !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+8)) >= 1<<48 {
		panic(oob{})
	}
	aEQ = *(*int64)(unsafe.Add(a, uint64(dh)))
	if guarded && uint64(da) >= m.MaxMem || !guarded && uint64(da)|(m.MemSize.Load()-uint64(da+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(da))) = aEQ
	if guarded && uint64(di) >= m.MaxMem || !guarded && uint64(di)|(m.MemSize.Load()-uint64(di+8)) >= 1<<48 {
		panic(oob{})
	}
	aER = *(*int64)(unsafe.Add(a, uint64(di)))
	if guarded && uint64(db) >= m.MaxMem || !guarded && uint64(db)|(m.MemSize.Load()-uint64(db+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(db))) = aER
	if guarded && uint64(dj) >= m.MaxMem || !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+8)) >= 1<<48 {
		panic(oob{})
	}
	aES = *(*int64)(unsafe.Add(a, uint64(dj)))
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dc))) = aES
	if guarded && uint64(dk) >= m.MaxMem || !guarded && uint64(dk)|(m.MemSize.Load()-uint64(dk+8)) >= 1<<48 {
		panic(oob{})
	}
	aET = *(*int64)(unsafe.Add(a, uint64(dk)))
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(dd))) = aET
	if guarded && uint64(dl) >= m.MaxMem || !guarded && uint64(dl)|(m.MemSize.Load()-uint64(dl+8)) >= 1<<48 {
		panic(oob{})
	}
	aEU = *(*int64)(unsafe.Add(a, uint64(dl)))
	if guarded && uint64(de) >= m.MaxMem || !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(de))) = aEU
	if guarded && uint64(dm) >= m.MaxMem || !guarded && uint64(dm)|(m.MemSize.Load()-uint64(dm+8)) >= 1<<48 {
		panic(oob{})
	}
	aEV = *(*int64)(unsafe.Add(a, uint64(dm)))
	if guarded && uint64(df) >= m.MaxMem || !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(df))) = aEV
	if guarded && uint64(cw) >= m.MaxMem || !guarded && uint64(cw)|(m.MemSize.Load()-uint64(cw+16)) >= 1<<48 {
		panic(oob{})
	}
	oA = *(*int64)(unsafe.Add(a, uint64(cw)+8))
	if iM&255 != 0 {
		goto fJ
	}
	if uint64(oA) <= 1 {
		goto fK
	}
	if 4 < uint64(oA) {
		goto fL
	}
	afy = oA - 1
fM:
	*(*int64)(unsafe.Add(a, uint64(cw)+8)) = afy
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	aEZ = *(*int64)(unsafe.Add(a, uint64(af)+uint64(_consts[32])))
	*(*int64)(unsafe.Add(a, uint64(af)+uint64(_consts[32]))) = aEZ + 1
	bz = af
	cQ = cw
	dB = ux
	do = iL
	oF = iM
	dC = oy
	dD = uy
	j = cx
	dE = uz
	F = uA
	dF = c7
	wL = oz
	dG = uB
	dH = uC
	iN = c8
	b2 = uD
	dI = uE
	dJ = uF
	dK = uG
	dL = uH
	dM = uI
	dN = uJ
	b3 = uK
	dO = uL
	dP = uM
	dQ = uN
	dR = uO
	dS = uP
	dT = uQ
	dU = uR
	dV = uS
	dW = uT
	dX = uU
	dY = uV
	dZ = uW
	d0 = uX
	d1 = uY
	d2 = uZ
	d3 = u0
	d4 = u1
	d5 = u2
	d6 = u3
	d7 = u4
	d8 = u5
	d9 = u6
	ea = u7
	eb = u8
	ec = u9
	ed = va
	ee = vb
	ef = vc
	eg = vd
	eh = ve
	ei = vf
	ej = c9
	ek = da
	el = db
	em = dc
	en = dd
	eo = de
	ep = df
	eq = vg
	er = vh
	es = vi
	et = vj
	eu = vk
	ev = vl
	ew = dg
	ex = dh
	ey = di
	ez = dj
	eA = dk
	eB = dl
	eC = dm
	cz = 1
	oG = pj
	goto ar
av:
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+int64(_consts[33]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[34]))) = bJ
	MW = 0
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g))) = MW
	if !guarded && uint64(g+8)|(m.MemSize.Load()-uint64(g+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g+8))) = MW
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+int64(_consts[35]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[36]))) = ap
	bY = 0
	if guarded && uint64(h) >= m.MaxMem || !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+661)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+660)) = uint8(bY)
	*(*uint8)(unsafe.Add(a, uint64(h)+591)) = uint8(bY)
	dz = 1
	*(*uint8)(unsafe.Add(a, uint64(h)+328)) = uint8(dz)
	arx = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[37]))))
	ary = arx & dz
	*(*uint8)(unsafe.Add(a, uint64(h)+590)) = uint8(ary)
	oY = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[38])))
	arz = int32(uint32(oY)>>(uint(dz)%32)) & dz
	*(*uint8)(unsafe.Add(a, uint64(h)+592)) = uint8(arz)
	arA = int32(uint32(oY)>>3) & dz
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+697)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+696)) = uint8(arA)
	arB = int32(uint32(oY)>>4) & dz
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+745)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h)+744)) = uint8(arB)
	arC = int32(uint32(oY)>>5) & dz
	*(*uint8)(unsafe.Add(a, uint64(h)+680)) = uint8(arC)
	arD = int32(uint32(oY)>>10) & dz
	*(*uint8)(unsafe.Add(a, uint64(h)+664)) = uint8(arD)
	arE = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[39])))
	base.MemoryCopy64(m, bL, int64(1055912), int64(7824))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+int64(_consts[40]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[41]))) = arE
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[42]))) = MW
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+int64(_consts[43]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[44]))) = uint8(bY)
	arF = int32(*(*uint8)(unsafe.Add(a, uint64(h)+328)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(arF)
	arG = int32(*(*uint8)(unsafe.Add(a, uint64(h)+592)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[45]))) = uint8(arG)
	arH = int32(*(*uint8)(unsafe.Add(a, uint64(h)+696)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[46]))) = uint8(arH)
	arI = int32(*(*uint8)(unsafe.Add(a, uint64(h)+744)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[47]))) = uint8(arI)
	arJ = int32(*(*uint8)(unsafe.Add(a, uint64(h)+680)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[48]))) = uint8(arJ)
	arK = int32(*(*uint8)(unsafe.Add(a, uint64(h)+664)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[49]))) = uint8(arK)
	arL = int32(*(*uint8)(unsafe.Add(a, uint64(h)+660)))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+int64(_consts[50]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[43]))) = uint8(arL)
	arM = int32(*(*uint8)(unsafe.Add(a, uint64(h)+591)))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+int64(_consts[51]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[50]))) = uint8(arM)
	arN = int32(*(*uint8)(unsafe.Add(a, uint64(h)+590)))
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+int64(_consts[52]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[51]))) = uint8(arN)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[53]))) = uint8(dy)
	m.StepsLeft = d - 1
	Fn18001(m, f, e9, a2)
	a = m.M
	d = m.StepsLeft
	if guarded {
		if uint64(e9)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	abi = a2
	cY = e9
	Q4 = bY
	Q5 = bY
	Q6 = bY
	Q7 = bY
	Q8 = bY
	Q9 = bY
	Ra = bY
	Rb = bY
fN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Dh = h + 600
	if !guarded && uint64(cY+8)|(m.MemSize.Load()-uint64(cY+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aCS = *(*int64)(unsafe.Add(a, uint64(cY+8)))
	*(*int64)(unsafe.Add(a, uint64(Dh))) = aCS
	if guarded && uint64(cY) >= m.MaxMem || !guarded && uint64(cY)|(m.MemSize.Load()-uint64(cY+8)) >= 1<<48 {
		panic(oob{})
	}
	aCT = *(*int64)(unsafe.Add(a, uint64(cY)))
	*(*int64)(unsafe.Add(a, uint64(h)+592)) = aCT
	m.StepsLeft = d - 1
	Fn18002(m, h+328, h+592)
	a = m.M
	d = m.StepsLeft
	arO = *(*int32)(unsafe.Add(a, uint64(h)+340))
	Rc = arO | Q7
	arP = *(*int32)(unsafe.Add(a, uint64(h)+336))
	Rd = arP | Q6
	arQ = *(*int32)(unsafe.Add(a, uint64(h)+332))
	Re = arQ | Q5
	arR = *(*int32)(unsafe.Add(a, uint64(h)+328))
	Rf = arR | Q4
	arS = int32(*(*uint8)(unsafe.Add(a, uint64(h)+347)))
	Rg = Ra | arS
	arT = int32(*(*uint8)(unsafe.Add(a, uint64(h)+346)))
	Rh = Rb | arT
	arU = int32(*(*uint8)(unsafe.Add(a, uint64(h)+345)))
	Ri = Q8 | arU
	arV = int32(*(*uint8)(unsafe.Add(a, uint64(h)+344)))
	Rj = Q9 | arV
	mc = abi - 1
	if mc != 0 {
		abi = mc
		cY = cY + 16
		Q4 = Rf
		Q5 = Re
		Q6 = Rd
		Q7 = Rc
		Q8 = Ri
		Q9 = Rj
		Ra = Rg
		Rb = Rh
		goto fN
	}
	v7 = 1
	Rk = Ri & v7
	*(*uint8)(unsafe.Add(a, uint64(h)+744)) = uint8(Rk)
	bZ = Rh & v7
	*(*uint8)(unsafe.Add(a, uint64(h)+680)) = uint8(bZ)
	Rl = Rg & v7
	*(*uint8)(unsafe.Add(a, uint64(h)+664)) = uint8(Rl)
	Rm = Rj & v7
	*(*uint8)(unsafe.Add(a, uint64(h)+696)) = uint8(Rm)
	*(*int32)(unsafe.Add(a, uint64(h)+496)) = Rc
	*(*int32)(unsafe.Add(a, uint64(h)+492)) = Rd
	*(*int32)(unsafe.Add(a, uint64(h)+488)) = Re
	*(*int32)(unsafe.Add(a, uint64(h)+484)) = Rf
	*(*uint8)(unsafe.Add(a, uint64(h)+503)) = uint8(Rl)
	*(*uint8)(unsafe.Add(a, uint64(h)+502)) = uint8(bZ)
	*(*uint8)(unsafe.Add(a, uint64(h)+501)) = uint8(Rk)
	*(*uint8)(unsafe.Add(a, uint64(h)+500)) = uint8(Rm)
	if bn != 0 {
		goto fO
	}
fP:
	md = *(*int64)(unsafe.Add(a, uint64(g)))
	if 32767 < uint64(md) {
		sd = md
		goto Y
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	Di = *(*int64)(unsafe.Add(a, uint64(f)))
	arW = 0
	if guarded && uint64(Di+md) >= m.MaxMem || !guarded && uint64(Di+md)|(m.MemSize.Load()-uint64(Di+md+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Di+md))) = uint8(arW)
	abj = *(*int64)(unsafe.Add(a, uint64(g)))
	me = abj + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = me
	if 32766 < uint64(abj) {
		MX = me
		goto bD
	}
	Dj = *(*int64)(unsafe.Add(a, uint64(f)))
	arX = 97
	if guarded && uint64(Dj+me) >= m.MaxMem || !guarded && uint64(Dj+me)|(m.MemSize.Load()-uint64(Dj+me+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dj+me))) = uint8(arX)
	abk = *(*int64)(unsafe.Add(a, uint64(g)))
	mf = abk + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mf
	if 32766 < uint64(abk) {
		DI = mf
		goto aw
	}
	Dk = *(*int64)(unsafe.Add(a, uint64(f)))
	arY = 115
	if guarded && uint64(Dk+mf) >= m.MaxMem || !guarded && uint64(Dk+mf)|(m.MemSize.Load()-uint64(Dk+mf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dk+mf))) = uint8(arY)
	abl = *(*int64)(unsafe.Add(a, uint64(g)))
	mg = abl + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mg
	if 32766 < uint64(abl) {
		DI = mg
		goto aw
	}
	Dl = *(*int64)(unsafe.Add(a, uint64(f)))
	arZ = 109
	if guarded && uint64(Dl+mg) >= m.MaxMem || !guarded && uint64(Dl+mg)|(m.MemSize.Load()-uint64(Dl+mg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dl+mg))) = uint8(arZ)
	abm = *(*int64)(unsafe.Add(a, uint64(g)))
	mh = abm + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mh
	if 32766 < uint64(abm) {
		DJ = mh
		goto ax
	}
	Dm = *(*int64)(unsafe.Add(a, uint64(f)))
	ar0 = 1
	if guarded && uint64(Dm+mh) >= m.MaxMem || !guarded && uint64(Dm+mh)|(m.MemSize.Load()-uint64(Dm+mh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dm+mh))) = uint8(ar0)
	abn = *(*int64)(unsafe.Add(a, uint64(g)))
	mi = abn + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mi
	if 32766 < uint64(abn) {
		DJ = mi
		goto ax
	}
	Dn = *(*int64)(unsafe.Add(a, uint64(f)))
	ar1 = 0
	if guarded && uint64(Dn+mi) >= m.MaxMem || !guarded && uint64(Dn+mi)|(m.MemSize.Load()-uint64(Dn+mi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dn+mi))) = uint8(ar1)
	abo = *(*int64)(unsafe.Add(a, uint64(g)))
	mj = abo + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mj
	if 32766 < uint64(abo) {
		sd = mj
		goto Y
	}
	Do = *(*int64)(unsafe.Add(a, uint64(f)))
	ar2 = 0
	if guarded && uint64(Do+mj) >= m.MaxMem || !guarded && uint64(Do+mj)|(m.MemSize.Load()-uint64(Do+mj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Do+mj))) = uint8(ar2)
	abp = *(*int64)(unsafe.Add(a, uint64(g)))
	mk = abp + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mk
	if 32766 < uint64(abp) {
		sd = mk
		goto Y
	}
	Dp = *(*int64)(unsafe.Add(a, uint64(f)))
	ar3 = 0
	if guarded && uint64(Dp+mk) >= m.MaxMem || !guarded && uint64(Dp+mk)|(m.MemSize.Load()-uint64(Dp+mk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dp+mk))) = uint8(ar3)
	abq = *(*int64)(unsafe.Add(a, uint64(g)))
	ml = abq + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = ml
	if 32766 < uint64(abq) {
		MY = ml
		goto bE
	}
	Dq = *(*int64)(unsafe.Add(a, uint64(f)))
	ar4 = 1
	if guarded && uint64(Dq+ml) >= m.MaxMem || !guarded && uint64(Dq+ml)|(m.MemSize.Load()-uint64(Dq+ml+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dq+ml))) = uint8(ar4)
	abr = *(*int64)(unsafe.Add(a, uint64(g)))
	mm = abr + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mm
	if 32767 <= uint64(abr) {
		goto fQ
	}
	Dr = *(*int64)(unsafe.Add(a, uint64(f)))
	ar5 = 16
	if guarded && uint64(Dr+mm) >= m.MaxMem || !guarded && uint64(Dr+mm)|(m.MemSize.Load()-uint64(Dr+mm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dr+mm))) = uint8(ar5)
	abs = *(*int64)(unsafe.Add(a, uint64(g)))
	mn = abs + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mn
	if 32767 <= uint64(abs) {
		goto fR
	}
	Ds = *(*int64)(unsafe.Add(a, uint64(f)))
	ar6 = 2
	if guarded && uint64(Ds+mn) >= m.MaxMem || !guarded && uint64(Ds+mn)|(m.MemSize.Load()-uint64(Ds+mn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ds+mn))) = uint8(ar6)
	abt = *(*int64)(unsafe.Add(a, uint64(g)))
	mo = abt + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mo
	if 32767 <= uint64(abt) {
		goto fS
	}
	Dt = *(*int64)(unsafe.Add(a, uint64(f)))
	ar7 = 96
	if guarded && uint64(Dt+mo) >= m.MaxMem || !guarded && uint64(Dt+mo)|(m.MemSize.Load()-uint64(Dt+mo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dt+mo))) = uint8(ar7)
	abu = *(*int64)(unsafe.Add(a, uint64(g)))
	mp = abu + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mp
	if 32767 <= uint64(abu) {
		goto fT
	}
	Du = *(*int64)(unsafe.Add(a, uint64(f)))
	ar9 = 4
	if guarded && uint64(Du+mp) >= m.MaxMem || !guarded && uint64(Du+mp)|(m.MemSize.Load()-uint64(Du+mp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Du+mp))) = uint8(ar9)
	abv = *(*int64)(unsafe.Add(a, uint64(g)))
	mq = abv + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mq
	if uint64(abv) < 32767 {
		goto fU
	}
	sc = mq
Z:
	asa = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asa)
	MX = sc
bD:
	asp = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asp)
	DI = MX
aw:
	asq = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asq)
	DJ = DI
ax:
	asr = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asr)
	sd = DJ
Y:
	ass = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(ass)
	MY = sd
bE:
	ast = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(ast)
	MZ = MY
bF:
	asu = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asu)
	abJ = MZ
fV:
	asv = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asv)
	abK = abJ
fW:
	asw = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asw)
	abL = abK
fX:
	asx = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asx)
	abM = abL
fY:
	asy = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asy)
	fa = abM
bG:
	if 32767 < uint64(fa) {
		DN = fa
		goto ay
	}
	asz = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[46]))))
	Ro = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[47]))))
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	DK = *(*int64)(unsafe.Add(a, uint64(f)))
	asA = 2
	if guarded && uint64(DK+fa) >= m.MaxMem || !guarded && uint64(DK+fa)|(m.MemSize.Load()-uint64(DK+fa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DK+fa))) = uint8(asA)
	abN = *(*int64)(unsafe.Add(a, uint64(g)))
	mD = abN + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mD
	if 32766 < uint64(abN) {
		DN = mD
		goto ay
	}
	DL = *(*int64)(unsafe.Add(a, uint64(f)))
	if Ro != 0 {
		goto fZ
	}
	Rp = 0
f0:
	if asz != 0 {
		goto f1
	}
	Rq = 15
f2:
	asB = Rp + Rq
	if guarded && uint64(DL+mD) >= m.MaxMem || !guarded && uint64(DL+mD)|(m.MemSize.Load()-uint64(DL+mD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DL+mD))) = uint8(asB)
	abO = *(*int64)(unsafe.Add(a, uint64(g)))
	mE = abO + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mE
	if 32766 < uint64(abO) {
		DN = mE
		goto ay
	}
	DM = *(*int64)(unsafe.Add(a, uint64(f)))
	if Ro != 0 {
		goto f3
	}
	Rr = 1
f4:
	if guarded && uint64(DM+mE) >= m.MaxMem || !guarded && uint64(DM+mE)|(m.MemSize.Load()-uint64(DM+mE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DM+mE))) = uint8(Rr)
	abP = *(*int64)(unsafe.Add(a, uint64(g)))
	mF = abP + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mF
	if uint64(abP) < 32767 {
		goto f5
	}
	DN = mF
ay:
	asC = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asC)
	Y = DN
m:
	Rt = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[45]))))
	asQ = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[46]))))
	if asQ != 0 {
		goto f6
	}
	if 32768 <= uint64(Y) {
		goto f7
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	D5 = *(*int64)(unsafe.Add(a, uint64(f)))
	if Rt&1 != 0 {
		goto f8
	}
	Rw = 4
f9:
	if guarded && uint64(D5+Y) >= m.MaxMem || !guarded && uint64(D5+Y)|(m.MemSize.Load()-uint64(D5+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D5+Y))) = uint8(Rw)
	ab8 = *(*int64)(unsafe.Add(a, uint64(g)))
	mV = ab8 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mV
	if 32767 <= uint64(ab8) {
		goto ga
	}
	D6 = *(*int64)(unsafe.Add(a, uint64(f)))
	asY = 0
	if guarded && uint64(D6+mV) >= m.MaxMem || !guarded && uint64(D6+mV)|(m.MemSize.Load()-uint64(D6+mV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D6+mV))) = uint8(asY)
	aCW = *(*int64)(unsafe.Add(a, uint64(g)))
	M0 = aCW + 1
gb:
	*(*int64)(unsafe.Add(a, uint64(g))) = M0
	cu = M0
aa:
	asZ = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[47]))))
	if asZ != 0 {
		goto gc
	}
	gJ = cu
gd:
	if 32767 < uint64(gJ) {
		gK = gJ
		goto z
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	Em = *(*int64)(unsafe.Add(a, uint64(f)))
	atf = 3
	if guarded && uint64(Em+gJ) >= m.MaxMem || !guarded && uint64(Em+gJ)|(m.MemSize.Load()-uint64(Em+gJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Em+gJ))) = uint8(atf)
	acp = *(*int64)(unsafe.Add(a, uint64(g)))
	m9 = acp + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m9
	if 32766 < uint64(acp) {
		sf = m9
		goto L
	}
	En = *(*int64)(unsafe.Add(a, uint64(f)))
	atg = 2
	if guarded && uint64(En+m9) >= m.MaxMem || !guarded && uint64(En+m9)|(m.MemSize.Load()-uint64(En+m9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(En+m9))) = uint8(atg)
	acq = *(*int64)(unsafe.Add(a, uint64(g)))
	na = acq + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = na
	if 32766 < uint64(acq) {
		gK = na
		goto z
	}
	Eo = *(*int64)(unsafe.Add(a, uint64(f)))
	ath = 1
	if guarded && uint64(Eo+na) >= m.MaxMem || !guarded && uint64(Eo+na)|(m.MemSize.Load()-uint64(Eo+na+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eo+na))) = uint8(ath)
	acr = *(*int64)(unsafe.Add(a, uint64(g)))
	nb = acr + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nb
	if 32766 < uint64(acr) {
		gK = nb
		goto z
	}
	Ep = *(*int64)(unsafe.Add(a, uint64(f)))
	ati = 0
	if guarded && uint64(Ep+nb) >= m.MaxMem || !guarded && uint64(Ep+nb)|(m.MemSize.Load()-uint64(Ep+nb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ep+nb))) = uint8(ati)
	acs = *(*int64)(unsafe.Add(a, uint64(g)))
	nc = acs + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nc
	if 32766 < uint64(acs) {
		Ez = nc
		goto az
	}
	Eq = *(*int64)(unsafe.Add(a, uint64(f)))
	atj = 7
	if guarded && uint64(Eq+nc) >= m.MaxMem || !guarded && uint64(Eq+nc)|(m.MemSize.Load()-uint64(Eq+nc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eq+nc))) = uint8(atj)
	act = *(*int64)(unsafe.Add(a, uint64(g)))
	nd = act + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nd
	if 32766 < uint64(act) {
		se = nd
		goto M
	}
	Er = *(*int64)(unsafe.Add(a, uint64(f)))
	atk = 5
	if guarded && uint64(Er+nd) >= m.MaxMem || !guarded && uint64(Er+nd)|(m.MemSize.Load()-uint64(Er+nd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Er+nd))) = uint8(atk)
	acu = *(*int64)(unsafe.Add(a, uint64(g)))
	ne = acu + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = ne
	if 32766 < uint64(acu) {
		Ey = ne
		goto ab
	}
	Es = *(*int64)(unsafe.Add(a, uint64(f)))
	atl = 1
	if guarded && uint64(Es+ne) >= m.MaxMem || !guarded && uint64(Es+ne)|(m.MemSize.Load()-uint64(Es+ne+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Es+ne))) = uint8(atl)
	acv = *(*int64)(unsafe.Add(a, uint64(g)))
	nf = acv + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nf
	if 32766 < uint64(acv) {
		Ey = nf
		goto ab
	}
	Et = *(*int64)(unsafe.Add(a, uint64(f)))
	atm = 1
	if guarded && uint64(Et+nf) >= m.MaxMem || !guarded && uint64(Et+nf)|(m.MemSize.Load()-uint64(Et+nf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Et+nf))) = uint8(atm)
	acw = *(*int64)(unsafe.Add(a, uint64(g)))
	ng = acw + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = ng
	if 32766 < uint64(acw) {
		M2 = ng
		goto aA
	}
	Eu = *(*int64)(unsafe.Add(a, uint64(f)))
	atn = 102
	if guarded && uint64(Eu+ng) >= m.MaxMem || !guarded && uint64(Eu+ng)|(m.MemSize.Load()-uint64(Eu+ng+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eu+ng))) = uint8(atn)
	acx = *(*int64)(unsafe.Add(a, uint64(g)))
	nh = acx + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nh
	if 32766 < uint64(acx) {
		sf = nh
		goto L
	}
	Ev = *(*int64)(unsafe.Add(a, uint64(f)))
	ato = 0
	if guarded && uint64(Ev+nh) >= m.MaxMem || !guarded && uint64(Ev+nh)|(m.MemSize.Load()-uint64(Ev+nh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ev+nh))) = uint8(ato)
	acy = *(*int64)(unsafe.Add(a, uint64(g)))
	ni = acy + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = ni
	if 32766 < uint64(acy) {
		gK = ni
		goto z
	}
	Ew = *(*int64)(unsafe.Add(a, uint64(f)))
	atp = 0
	if guarded && uint64(Ew+ni) >= m.MaxMem || !guarded && uint64(Ew+ni)|(m.MemSize.Load()-uint64(Ew+ni+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ew+ni))) = uint8(atp)
	acz = *(*int64)(unsafe.Add(a, uint64(g)))
	nj = acz + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nj
	if 32767 <= uint64(acz) {
		Ez = nj
		goto az
	}
	Ex = *(*int64)(unsafe.Add(a, uint64(f)))
	atq = 10
	if guarded && uint64(Ex+nj) >= m.MaxMem || !guarded && uint64(Ex+nj)|(m.MemSize.Load()-uint64(Ex+nj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ex+nj))) = uint8(atq)
	acA = *(*int64)(unsafe.Add(a, uint64(g)))
	bv = acA + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = bv
	if uint64(acA) <= 32766 {
		goto ge
	}
	RA = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(RA)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(RA)
	gM = mc
	bd = bv
	be = bv
E:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+16)) >= 1<<48 {
		panic(oob{})
	}
	ns = *(*int64)(unsafe.Add(a, uint64(f)+8))
	if 32768 <= uint64(ns) {
		goto gf
	}
	EL = *(*int64)(unsafe.Add(a, uint64(f)))
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+int64(_consts[54]))) >= 1<<48 {
		panic(oob{})
	}
	atJ = int32(*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[55]))))
	if atJ != 0 {
		goto gg
	}
	RD = 1
gh:
	if guarded && uint64(EL+ns) >= m.MaxMem || !guarded && uint64(EL+ns)|(m.MemSize.Load()-uint64(EL+ns+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EL+ns))) = uint8(RD)
	acO = *(*int64)(unsafe.Add(a, uint64(f)+8))
	fb = acO + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = fb
	sg = f + 7868
	if uint64(acO) < 32767 {
		goto gi
	}
	acP = fb
	nt = sg
gj:
	atK = 0
	if guarded && uint64(nt) >= m.MaxMem || !guarded && uint64(nt)|(m.MemSize.Load()-uint64(nt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(nt))) = uint8(atK)
	M5 = acP
	cE = nt
bH:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(f)+32)) = M5
	sl = *(*int64)(unsafe.Add(a, uint64(f)+8))
	if uint64(sl) <= 32767 {
		goto gk
	}
	atT = 0
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cE))) = uint8(atT)
gl:
	if !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+int64(_consts[54]))) >= 1<<48 {
		panic(oob{})
	}
	atU = int32(*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[55]))))
	if atU != 0 {
		goto gm
	}
bI:
	aub = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[56])))
	if aub == 0 {
		goto gn
	}
gp:
	sv = *(*int64)(unsafe.Add(a, uint64(g)))
	if 32767 < uint64(sv) {
		M6 = gM
		goto bJ
	}
	E4 = *(*int64)(unsafe.Add(a, uint64(f)))
	auc = 32
	if guarded && uint64(E4+sv) >= m.MaxMem || !guarded && uint64(E4+sv)|(m.MemSize.Load()-uint64(E4+sv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E4+sv))) = uint8(auc)
	ac5 = *(*int64)(unsafe.Add(a, uint64(g)))
	nx = ac5 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nx
	if 32767 <= uint64(ac5) {
		M6 = nx
		goto bJ
	}
	E5 = *(*int64)(unsafe.Add(a, uint64(f)))
	aud = 1
	if guarded && uint64(E5+nx) >= m.MaxMem || !guarded && uint64(E5+nx)|(m.MemSize.Load()-uint64(E5+nx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E5+nx))) = uint8(aud)
	ac6 = *(*int64)(unsafe.Add(a, uint64(g)))
	ny = ac6 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = ny
	if uint64(ac6) < 32767 {
		goto gq
	}
	M6 = ny
bJ:
	aue = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(aue)
	M7 = M6
bK:
	auh = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42]))) = auh + 1
	aui = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(aui)
	Fb = M7
aB:
	auo = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(auo)
	add = Fb
gr:
	aur = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(aur)
	ade = add
gs:
	aus = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42]))) = aus - 1
	cF = h + 492
	aDa = *(*int64)(unsafe.Add(a, uint64(cF)))
	*(*int64)(unsafe.Add(a, uint64(h+512))) = aDa
	cG = h + 500
	aut = *(*int32)(unsafe.Add(a, uint64(cG)))
	*(*int32)(unsafe.Add(a, uint64(h+520))) = aut
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[57]))) = h + 484
	aDb = *(*int64)(unsafe.Add(a, uint64(h)+484))
	*(*int64)(unsafe.Add(a, uint64(h)+504)) = aDb
	m.StepsLeft = d - 1
	Fn18005(m, f, h+504)
	a = m.M
	d = m.StepsLeft
	sw = *(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[33])))
	if 32767 < uint64(sw) {
		adg = ade
		goto bL
	}
	Fe = *(*int64)(unsafe.Add(a, uint64(f)))
	auu = 2
	if guarded && uint64(Fe+sw) >= m.MaxMem || !guarded && uint64(Fe+sw)|(m.MemSize.Load()-uint64(Fe+sw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fe+sw))) = uint8(auu)
	adf = *(*int64)(unsafe.Add(a, uint64(g)))
	gO = adf + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = gO
	if 32766 < uint64(adf) {
		adg = gO
		goto bL
	}
	Ff = *(*int64)(unsafe.Add(a, uint64(f)))
	auv = 64
	if guarded && uint64(Ff+gO) >= m.MaxMem || !guarded && uint64(Ff+gO)|(m.MemSize.Load()-uint64(Ff+gO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ff+gO))) = uint8(auv)
	aDc = *(*int64)(unsafe.Add(a, uint64(g)))
	*(*int64)(unsafe.Add(a, uint64(g))) = aDc + 1
	adh = gO
gt:
	aux = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42]))) = aux + 1
	if bn != 0 {
		goto gu
	}
	if dy != 0 {
		goto gv
	}
gw:
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	aDJ = *(*int64)(unsafe.Add(a, uint64(aZ)))
	if guarded {
		if uint64(e9)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	NA = 0
	NB = aDJ
	c3 = e9
gx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	adT = h + 536
	if !guarded && uint64(c3+8)|(m.MemSize.Load()-uint64(c3+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aDK = *(*int64)(unsafe.Add(a, uint64(c3+8)))
	*(*int64)(unsafe.Add(a, uint64(adT))) = aDK
	if guarded && uint64(c3) >= m.MaxMem || !guarded && uint64(c3)|(m.MemSize.Load()-uint64(c3+8)) >= 1<<48 {
		panic(oob{})
	}
	aDL = *(*int64)(unsafe.Add(a, uint64(c3)))
	*(*int64)(unsafe.Add(a, uint64(h)+528)) = aDL
	m.StepsLeft = d - 1
	Fn18010(m, f, h+528, NA, NB, aZ, dy)
	a = m.M
	d = m.StepsLeft
	aDM = *(*int64)(unsafe.Add(a, uint64(adT)))
	awb = int32(*(*uint8)(unsafe.Add(a, uint64(h)+528)))
	if uint32((awb-79)&255) < 2 {
		goto gy
	}
	NC = NB + 4
gz:
	adU = NA + 1
	if a2 != adU {
		NA = adU
		NB = NC
		c3 = c3 + 16
		goto gx
	}
	if IG != 0 {
		goto gA
	}
	m.StepsLeft = d - 1
	Fn18011(m, f, NC, a2)
	a = m.M
	d = m.StepsLeft
	nH = *(*int64)(unsafe.Add(a, uint64(g)))
	if uint64(nH) <= 32767 {
		goto gB
	}
	awd = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(awd)
	sM = nH
gC:
	awe = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42])))
	wd = awe - 1
	if 128 <= uint32(wd) {
		goto gD
	}
	gV = sM
	Si = wd
gE:
	if 32767 < uint64(gV) {
		NG = gV
		goto bM
	}
	FE = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(FE+gV) >= m.MaxMem || !guarded && uint64(FE+gV)|(m.MemSize.Load()-uint64(FE+gV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(FE+gV))) = uint8(Si)
	aDP = *(*int64)(unsafe.Add(a, uint64(g)))
	NF = aDP + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = NF
	if dy == 0 {
		A = e
		g8 = b6
		g9 = b7
		fQ = bU
		fR = bV
		ha = b8
		c6 = NF
		R = bd
		D = g
		S = h
		T = be
		k = f
		hb = C
		hc = b9
		hd = a2
		he = w
		hf = ac
		hg = ca
		ft = aZ
		fu = cF
		fv = cG
		hh = a0
		hi = W
		hj = cb
		hk = cc
		hl = aj
		hm = bJ
		hn = cd
		ho = bl
		hp = aq
		hq = ar
		hr = as
		hs = at
		ht = au
		hu = av
		hv = aw
		hw = ax
		hx = ay
		hy = az
		hz = aA
		hA = aB
		hB = aC
		hC = aD
		hD = aE
		hE = aF
		hF = aG
		hG = aH
		hH = aI
		hI = aM
		hJ = aN
		hK = aO
		hL = aP
		hM = aJ
		hN = aQ
		hO = aR
		hP = aS
		hQ = aK
		hR = aT
		hS = aU
		hT = aV
		hU = ce
		hV = cf
		hW = cg
		hX = ch
		hY = ci
		hZ = cj
		h0 = ck
		h1 = bu
		h2 = cl
		h3 = bK
		h4 = bL
		h5 = cm
		h6 = bc
		oh = cn
		oi = co
		oj = cp
		ok = cq
		ol = cr
		om = cs
		on = ct
		pd = bW
		fS = bZ
		pe = bn
		pf = bX
		goto ac
	}
	fg = NF
bN:
	if uint64(fg) <= 32767 {
		goto gF
	}
	awi = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(awi)
	ad0 = fg
gG:
	awj = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42]))) = awj - 1
	A = e
	g8 = b6
	g9 = b7
	fQ = bU
	fR = bV
	ha = b8
	c6 = ad0
	R = bd
	D = g
	S = h
	T = be
	k = f
	hb = C
	hc = b9
	hd = a2
	he = w
	hf = ac
	hg = ca
	ft = aZ
	fu = cF
	fv = cG
	hh = a0
	hi = W
	hj = cb
	hk = cc
	hl = aj
	hm = bJ
	hn = cd
	ho = bl
	hp = aq
	hq = ar
	hr = as
	hs = at
	ht = au
	hu = av
	hv = aw
	hw = ax
	hx = ay
	hy = az
	hz = aA
	hA = aB
	hB = aC
	hC = aD
	hD = aE
	hE = aF
	hF = aG
	hG = aH
	hH = aI
	hI = aM
	hJ = aN
	hK = aO
	hL = aP
	hM = aJ
	hN = aQ
	hO = aR
	hP = aS
	hQ = aK
	hR = aT
	hS = aU
	hT = aV
	hU = ce
	hV = cf
	hW = cg
	hX = ch
	hY = ci
	hZ = cj
	h0 = ck
	h1 = bu
	h2 = cl
	h3 = bK
	h4 = bL
	h5 = cm
	h6 = bc
	oh = cn
	oi = co
	oj = cp
	ok = cq
	ol = cr
	om = cs
	on = ct
	pd = bW
	fS = bZ
	pe = bn
	pf = bX
ac:
	if uint64(c6) <= 32767 {
		goto gH
	}
	ayF = 0
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+int64(_consts[45]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A)+uint64(_consts[40]))) = uint8(ayF)
gI:
	if guarded && uint64(A) >= m.MaxMem || !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+int64(_consts[56]))) >= 1<<48 {
		panic(oob{})
	}
	ayG = *(*int32)(unsafe.Add(a, uint64(A)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(A)+uint64(_consts[42]))) = ayG - 1
	if guarded && uint64(fu) >= m.MaxMem || !guarded && uint64(fu)|(m.MemSize.Load()-uint64(fu+8)) >= 1<<48 {
		panic(oob{})
	}
	aEz = *(*int64)(unsafe.Add(a, uint64(fu)))
	if guarded && uint64(S+552) >= m.MaxMem || !guarded && uint64(S+552)|(m.MemSize.Load()-uint64(S+552+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(S+552))) = aEz
	if guarded && uint64(fv) >= m.MaxMem || !guarded && uint64(fv)|(m.MemSize.Load()-uint64(fv+4)) >= 1<<48 {
		panic(oob{})
	}
	ayH = *(*int32)(unsafe.Add(a, uint64(fv)))
	if !guarded && uint64(S+560)|(m.MemSize.Load()-uint64(S+560+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(S+560))) = ayH
	if guarded && uint64(S) >= m.MaxMem || !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+492)) >= 1<<48 {
		panic(oob{})
	}
	aEA = *(*int64)(unsafe.Add(a, uint64(S)+484))
	*(*int64)(unsafe.Add(a, uint64(S)+544)) = aEA
	GU = S + 544
	ayI = int32(*(*uint8)(unsafe.Add(a, uint64(GU)+19)))
	ayJ = int32(*(*uint8)(unsafe.Add(a, uint64(GU)+17)))
	ayK = *(*int32)(unsafe.Add(a, uint64(GU)+12))
	ayL = *(*int32)(unsafe.Add(a, uint64(GU)+4))
	NZ = 0
	I4 = 0
gJ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if int32(uint32(ayL)>>(uint(I4)%32))&1 != 0 {
		goto gK
	}
gL:
	ae2 = NZ + 1
	if ae2 != 32 {
		NZ = ae2
		I4 = I4 + 1
		goto gJ
	}
	N0 = 0
	I5 = 0
gM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if int32(uint32(ayK)>>(uint(I5)%32))&1 != 0 {
		goto gN
	}
gO:
	ae3 = N0 + 1
	if ae3 != 32 {
		N0 = ae3
		I5 = I5 + 1
		goto gM
	}
	if ayJ&1 != 0 {
		goto gP
	}
gQ:
	if ayI&1 != 0 {
		goto gR
	}
gS:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+16)) >= 1<<48 {
		panic(oob{})
	}
	oo = *(*int64)(unsafe.Add(a, uint64(k)+8))
	if 32767 < uint64(oo) {
		ae6 = oo
		goto bO
	}
	GV = *(*int64)(unsafe.Add(a, uint64(k)))
	ayM = 32
	if guarded && uint64(GV+oo) >= m.MaxMem || !guarded && uint64(GV+oo)|(m.MemSize.Load()-uint64(GV+oo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GV+oo))) = uint8(ayM)
	ae4 = *(*int64)(unsafe.Add(a, uint64(k)+8))
	op = ae4 + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = op
	if 32766 < uint64(ae4) {
		ae6 = op
		goto bO
	}
	GW = *(*int64)(unsafe.Add(a, uint64(k)))
	ayN = 0
	if guarded && uint64(GW+op) >= m.MaxMem || !guarded && uint64(GW+op)|(m.MemSize.Load()-uint64(GW+op+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GW+op))) = uint8(ayN)
	aEB = *(*int64)(unsafe.Add(a, uint64(k)+8))
	ae5 = aEB + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = ae5
	fw = ae5
gT:
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[58]))) >= 1<<48 {
		panic(oob{})
	}
	ayP = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[59]))))
	if ayP == 0 {
		h7 = fw
		goto bP
	}
	if uint64(fw) <= 32767 {
		goto gU
	}
	ayR = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(ayR)
	h7 = fw
bP:
	ayS = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[61])))
	if uint32(ayS) < 4 {
		goto gV
	}
gW:
	if 32768 <= uint64(h7) {
		goto gX
	}
	GY = *(*int64)(unsafe.Add(a, uint64(k)))
	ayU = 32
	if guarded && uint64(GY+h7) >= m.MaxMem || !guarded && uint64(GY+h7)|(m.MemSize.Load()-uint64(GY+h7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GY+h7))) = uint8(ayU)
	ae8 = *(*int64)(unsafe.Add(a, uint64(k)+8))
	uh = ae8 + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = uh
	if 32767 <= uint64(ae8) {
		goto aC
	}
	GZ = *(*int64)(unsafe.Add(a, uint64(k)))
	ayV = 4
	if guarded && uint64(GZ+uh) >= m.MaxMem || !guarded && uint64(GZ+uh)|(m.MemSize.Load()-uint64(GZ+uh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GZ+uh))) = uint8(ayV)
	ae9 = *(*int64)(unsafe.Add(a, uint64(k)+8))
	ui = ae9 + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = ui
	if 32766 < uint64(ae9) {
		goto aC
	}
	G1 = *(*int64)(unsafe.Add(a, uint64(k)))
	ayW = 55
	if guarded && uint64(G1+ui) >= m.MaxMem || !guarded && uint64(G1+ui)|(m.MemSize.Load()-uint64(G1+ui+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G1+ui))) = uint8(ayW)
	afa = *(*int64)(unsafe.Add(a, uint64(k)+8))
	uj = afa + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = uj
	if uint64(afa) < 32767 {
		goto gY
	}
aC:
	ayX = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(ayX)
bQ:
	ay1 = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(ay1)
gZ:
	if pe != 0 {
		goto g0
	}
	azm = 1
	if !guarded && uint64(S)|(m.MemSize.Load()-uint64(S+577)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(S)+576)) = uint8(azm)
	if guarded && uint64(ft) >= m.MaxMem || !guarded && uint64(ft)|(m.MemSize.Load()-uint64(ft+40)) >= 1<<48 {
		panic(oob{})
	}
	aEH = int64(*(*uint16)(unsafe.Add(a, uint64(ft)+38)))
	*(*int64)(unsafe.Add(a, uint64(S)+568)) = aEH
	afo = S + 568
g1:
	m.StepsLeft = d - 1
	Fn18017(m, k, afo, pf)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+int64(_consts[41]))) >= 1<<48 {
		panic(oob{})
	}
	azn = *(*int32)(unsafe.Add(a, uint64(A)+uint64(_consts[56])))
	if uint32(azn) < 3 {
		goto g2
	}
g3:
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	os = *(*int64)(unsafe.Add(a, uint64(D)))
	if 32767 < uint64(os) {
		ut = os
		goto N
	}
	Hh = *(*int64)(unsafe.Add(a, uint64(k)))
	azo = 32
	if guarded && uint64(Hh+os) >= m.MaxMem || !guarded && uint64(Hh+os)|(m.MemSize.Load()-uint64(Hh+os+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hh+os))) = uint8(azo)
	afp = *(*int64)(unsafe.Add(a, uint64(D)))
	ot = afp + 1
	*(*int64)(unsafe.Add(a, uint64(D))) = ot
	if 32767 <= uint64(afp) {
		ut = ot
		goto N
	}
	Hi = *(*int64)(unsafe.Add(a, uint64(k)))
	azp = 3
	if guarded && uint64(Hi+ot) >= m.MaxMem || !guarded && uint64(Hi+ot)|(m.MemSize.Load()-uint64(Hi+ot+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hi+ot))) = uint8(azp)
	afq = *(*int64)(unsafe.Add(a, uint64(D)))
	ou = afq + 1
	*(*int64)(unsafe.Add(a, uint64(D))) = ou
	if 32766 < uint64(afq) {
		ut = ou
		goto N
	}
	Hj = *(*int64)(unsafe.Add(a, uint64(k)))
	azq = 66
	if guarded && uint64(Hj+ou) >= m.MaxMem || !guarded && uint64(Hj+ou)|(m.MemSize.Load()-uint64(Hj+ou+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hj+ou))) = uint8(azq)
	afr = *(*int64)(unsafe.Add(a, uint64(D)))
	ov = afr + 1
	*(*int64)(unsafe.Add(a, uint64(D))) = ov
	if 32766 < uint64(afr) {
		ut = ov
		goto N
	}
	Hk = *(*int64)(unsafe.Add(a, uint64(k)))
	azr = 8
	if guarded && uint64(Hk+ov) >= m.MaxMem || !guarded && uint64(Hk+ov)|(m.MemSize.Load()-uint64(Hk+ov+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hk+ov))) = uint8(azr)
	afs = *(*int64)(unsafe.Add(a, uint64(D)))
	ow = afs + 1
	*(*int64)(unsafe.Add(a, uint64(D))) = ow
	if 32766 < uint64(afs) {
		ut = ow
		goto N
	}
	Hl = *(*int64)(unsafe.Add(a, uint64(k)))
	azs = 134
	if guarded && uint64(Hl+ow) >= m.MaxMem || !guarded && uint64(Hl+ow)|(m.MemSize.Load()-uint64(Hl+ow+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hl+ow))) = uint8(azs)
	aEI = *(*int64)(unsafe.Add(a, uint64(D)))
	aft = aEI + 1
	*(*int64)(unsafe.Add(a, uint64(D))) = aft
	ox = aft
g4:
	azu = *(*int32)(unsafe.Add(a, uint64(A)+uint64(_consts[56])))
	if uint32(azu) < 5 {
		goto g5
	}
g6:
	if 32767 < uint64(ox) {
		goto aD
	}
	Hm = *(*int64)(unsafe.Add(a, uint64(k)))
	azv = 32
	if guarded && uint64(Hm+ox) >= m.MaxMem || !guarded && uint64(Hm+ox)|(m.MemSize.Load()-uint64(Hm+ox+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hm+ox))) = uint8(azv)
	afu = *(*int64)(unsafe.Add(a, uint64(D)))
	uu = afu + 1
	*(*int64)(unsafe.Add(a, uint64(D))) = uu
	if 32767 <= uint64(afu) {
		goto aD
	}
	Hn = *(*int64)(unsafe.Add(a, uint64(k)))
	azw = 5
	if guarded && uint64(Hn+uu) >= m.MaxMem || !guarded && uint64(Hn+uu)|(m.MemSize.Load()-uint64(Hn+uu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hn+uu))) = uint8(azw)
	afv = *(*int64)(unsafe.Add(a, uint64(D)))
	uv = afv + 1
	*(*int64)(unsafe.Add(a, uint64(D))) = uv
	if 32766 < uint64(afv) {
		goto aD
	}
	Ho = *(*int64)(unsafe.Add(a, uint64(k)))
	azx = 132
	if guarded && uint64(Ho+uv) >= m.MaxMem || !guarded && uint64(Ho+uv)|(m.MemSize.Load()-uint64(Ho+uv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ho+uv))) = uint8(azx)
	afw = *(*int64)(unsafe.Add(a, uint64(D)))
	uw = afw + 1
	*(*int64)(unsafe.Add(a, uint64(D))) = uw
	if uint64(afw) < 32767 {
		goto g7
	}
aD:
	azy = 0
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+int64(_consts[45]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A)+uint64(_consts[40]))) = uint8(azy)
bR:
	azG = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))))
	if azG != 0 {
		goto g8
	}
g9:
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+int64(_consts[45]))) >= 1<<48 {
		panic(oob{})
	}
	azQ = int32(*(*uint8)(unsafe.Add(a, uint64(A)+uint64(_consts[40]))))
	if azQ == 0 {
		af = A
		cw = g8
		ux = g9
		iL = fQ
		iM = fR
		oy = ha
		uy = D
		cx = S
		uz = k
		uA = hb
		c7 = hc
		oz = hd
		uB = he
		uC = hf
		c8 = hg
		uD = hh
		uE = hi
		uF = hj
		uG = hk
		uH = hl
		uI = hm
		uJ = hn
		uK = ho
		uL = hp
		uM = hq
		uN = hr
		uO = hs
		uP = ht
		uQ = hu
		uR = hv
		uS = hw
		uT = hx
		uU = hy
		uV = hz
		uW = hA
		uX = hB
		uY = hC
		uZ = hD
		u0 = hE
		u1 = hF
		u2 = hG
		u3 = hH
		u4 = hI
		u5 = hJ
		u6 = hK
		u7 = hL
		u8 = hM
		u9 = hN
		va = hO
		vb = hP
		vc = hQ
		vd = hR
		ve = hS
		vf = hT
		c9 = hU
		da = hV
		db = hW
		dc = hX
		dd = hY
		de = hZ
		df = h0
		vg = h1
		vh = h2
		vi = h3
		vj = h4
		vk = h5
		vl = h6
		dg = oh
		dh = oi
		di = oj
		dj = ok
		dk = ol
		dl = om
		dm = on
		pj = fS
		goto au
	}
	HK = *(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[34])))
	aEN = *(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[33])))
	pi = base.I32_wrap_i64(aEN-R) - 5
	wD = 128
	azR = pi | wD
	if guarded && uint64(HK+R) >= m.MaxMem || !guarded && uint64(HK+R)|(m.MemSize.Load()-uint64(HK+R+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HK+R))) = uint8(azR)
	HL = *(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[34])))
	azS = int32(uint32(pi)>>7) | wD
	if guarded && uint64(HL+R+1) >= m.MaxMem || !guarded && uint64(HL+R+1)|(m.MemSize.Load()-uint64(HL+R+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HL+R+1))) = uint8(azS)
	HM = *(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[34])))
	azT = int32(uint32(pi)>>14) | wD
	if guarded && uint64(HM+R+2) >= m.MaxMem || !guarded && uint64(HM+R+2)|(m.MemSize.Load()-uint64(HM+R+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HM+R+2))) = uint8(azT)
	HN = *(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[34])))
	azU = int32(uint32(pi)>>21) | wD
	if guarded && uint64(HN+R+3) >= m.MaxMem || !guarded && uint64(HN+R+3)|(m.MemSize.Load()-uint64(HN+R+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HN+R+3))) = uint8(azU)
	HO = *(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[34])))
	azV = int32(uint32(pi) >> 28)
	if guarded && uint64(HO+R+4) >= m.MaxMem || !guarded && uint64(HO+R+4)|(m.MemSize.Load()-uint64(HO+R+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HO+R+4))) = uint8(azV)
	azW = int32(*(*uint8)(unsafe.Add(a, uint64(A)+uint64(_consts[40]))))
	if azW == 0 {
		af = A
		cw = g8
		ux = g9
		iL = fQ
		iM = fR
		oy = ha
		uy = D
		cx = S
		uz = k
		uA = hb
		c7 = hc
		oz = hd
		uB = he
		uC = hf
		c8 = hg
		uD = hh
		uE = hi
		uF = hj
		uG = hk
		uH = hl
		uI = hm
		uJ = hn
		uK = ho
		uL = hp
		uM = hq
		uN = hr
		uO = hs
		uP = ht
		uQ = hu
		uR = hv
		uS = hw
		uT = hx
		uU = hy
		uV = hz
		uW = hA
		uX = hB
		uY = hC
		uZ = hD
		u0 = hE
		u1 = hF
		u2 = hG
		u3 = hH
		u4 = hI
		u5 = hJ
		u6 = hK
		u7 = hL
		u8 = hM
		u9 = hN
		va = hO
		vb = hP
		vc = hQ
		vd = hR
		ve = hS
		vf = hT
		c9 = hU
		da = hV
		db = hW
		dc = hX
		dd = hY
		de = hZ
		df = h0
		vg = h1
		vh = h2
		vi = h3
		vj = h4
		vk = h5
		vl = h6
		dg = oh
		dh = oi
		di = oj
		dj = ok
		dk = ol
		dl = om
		dm = on
		pj = fS
		goto au
	}
	u = A
	a1 = g8
	N1 = g9
	I7 = fQ
	wE = fR
	afz = ha
	vn = D
	afA = D
	cy = S
	afB = k
	bh = hb
	J = hc
	afC = hd
	afD = he
	afE = hf
	bm = hg
	N2 = hh
	afF = hi
	aY = hj
	vo = hk
	afG = hl
	HP = hm
	HQ = hn
	afH = ho
	afI = hp
	afJ = hq
	afK = hr
	afL = hs
	afM = ht
	afN = hu
	afO = hv
	afP = hw
	afQ = hx
	afR = hy
	afS = hz
	afT = hA
	afU = hB
	afV = hC
	afW = hD
	afX = hE
	afY = hF
	afZ = hG
	af0 = hH
	af1 = hI
	af2 = hJ
	af3 = hK
	af4 = hL
	af5 = hM
	af6 = hN
	af7 = hO
	af8 = hP
	af9 = hQ
	aga = hR
	agb = hS
	agc = hT
	vp = hU
	vq = hV
	vr = hW
	vs = hX
	vt = hY
	vu = hZ
	vv = h0
	agd = h1
	HR = h2
	age = h3
	agf = h4
	N3 = h5
	agg = h6
	pk = pd
	S0 = fS
	goto ey
d6:
	Ib = 0
	O9 = base.B2i32(cS == fU)
	if O9 == Ib {
		vN = Ib
		goto bS
	}
	eQ = iT + cS<<4
	if guarded && uint64(eQ-16) >= m.MaxMem || !guarded && uint64(eQ-16)|(m.MemSize.Load()-uint64(eQ-16+1)) >= 1<<48 {
		panic(oob{})
	}
	Pa = int32(*(*uint8)(unsafe.Add(a, uint64(eQ-16))))
	if base.B2i32(5 <= uint32(Pa-81))&base.B2i32(Pa != 88) != 0 {
		vN = Ib
		goto bS
	}
	if guarded && uint64(eQ-8) >= m.MaxMem || !guarded && uint64(eQ-8)|(m.MemSize.Load()-uint64(eQ-8+8)) >= 1<<48 {
		panic(oob{})
	}
	aAP = *(*int64)(unsafe.Add(a, uint64(eQ-8)))
	aAQ = *(*int64)(unsafe.Add(a, uint64(bk)))
	vN = base.B2i32(aAP == aAQ)
bS:
	e = r
	b6 = cQ
	b7 = dB
	bU = do
	bV = dr
	b8 = dC
	g = dD
	e9 = iT
	h = z
	f = dE
	ap = Z
	C = F
	b9 = dF
	a2 = fU
	w = dG
	ac = dH
	ca = eP
	aZ = bk
	a0 = b2
	W = dI
	cb = dJ
	cc = dK
	aj = dL
	bJ = dM
	cd = dN
	bl = b3
	aq = dO
	ar = dP
	as = dQ
	at = dR
	au = dS
	av = dT
	aw = dU
	ax = dV
	ay = dW
	az = dX
	aA = dY
	aB = dZ
	aC = d0
	aD = d1
	aE = d2
	aF = d3
	aG = d4
	aH = d5
	aI = d6
	aM = d7
	aN = d8
	aO = d9
	aP = ea
	aJ = eb
	aQ = ec
	aR = ed
	aS = ee
	aK = ef
	aT = eg
	aU = eh
	aV = ei
	ce = ej
	cf = ek
	cg = el
	ch = em
	ci = en
	cj = eo
	ck = ep
	bu = eq
	cl = er
	bK = es
	bL = et
	cm = eu
	bc = ev
	cn = ew
	co = ex
	cp = ey
	cq = ez
	cr = eA
	cs = eB
	ct = eC
	dy = vN
	bW = cz
	IG = O9
	bn = ds
	bX = (vN | cz ^ -1) & base.B2i32(1 < uint32(Ia))
	goto av
d7:
	Pc = Pb
	goto d8
ha:
	if guarded && uint64(gI) >= m.MaxMem || !guarded && uint64(gI)|(m.MemSize.Load()-uint64(gI+80)) >= 1<<48 {
		panic(oob{})
	}
	aCR = *(*int64)(unsafe.Add(a, uint64(gI)+72))
	e = LE
	b6 = LF
	b7 = LG
	bU = IC
	bV = ID
	b8 = LH
	g = LI
	e9 = LJ
	h = gI
	f = LK
	ap = LL
	C = LM
	b9 = LN
	a2 = Dg
	w = LO
	ac = LP
	ca = LQ
	aZ = LR
	a0 = LS
	W = LT
	cb = LU
	cc = LV
	aj = LW
	bJ = LX
	cd = LY
	bl = LZ
	aq = L0
	ar = L5
	as = L7
	at = Ma
	au = Mb
	av = Mc
	aw = Md
	ax = Me
	ay = Mf
	az = Mg
	aA = Mh
	aB = Mi
	aC = Mj
	aD = Mk
	aE = Ml
	aF = Mm
	aG = Mn
	aH = Mo
	aI = Mp
	aM = Mq
	aN = Mr
	aO = Ms
	aP = Mt
	aJ = Mu
	aQ = Mv
	aR = Mw
	aS = Mx
	aK = My
	aT = Mz
	aU = MA
	aV = MB
	ce = MC
	cf = MD
	cg = ME
	ch = MF
	ci = MG
	cj = MH
	ck = MI
	bu = MJ
	cl = MK
	bK = ML
	bL = MM
	cm = MN
	bc = MO
	cn = MP
	co = MQ
	cp = MR
	cq = MS
	cr = MT
	cs = MU
	ct = MV
	dy = IF
	bW = v6
	IG = Q3
	bn = IE
	bX = base.B2i32(uint64(aCR) < uint64(abg))
	goto av
ex:
	if Q2 != 8 {
		ie = ma
		Jb = iB
		Oc = bI
		oE = mb
		goto at
	}
	af = ma
	cw = rc
	ux = rd
	iL = oX
	iM = iB
	oy = re
	uy = rf
	cx = bI
	uz = rg
	uA = rh
	c7 = ri
	oz = rj
	uB = rk
	uC = rl
	c8 = mb
	uD = rm
	uE = rn
	uF = ro
	uG = rp
	uH = rq
	uI = rr
	uJ = rs
	uK = rt
	uL = ru
	uM = rv
	uN = rw
	uO = rx
	uP = ry
	uQ = rz
	uR = rA
	uS = rB
	uT = rC
	uU = rD
	uV = rE
	uW = rF
	uX = rG
	uY = rH
	uZ = rI
	u0 = rJ
	u1 = rK
	u2 = rL
	u3 = rM
	u4 = rN
	u5 = rO
	u6 = rP
	u7 = rQ
	u8 = rR
	u9 = rS
	va = rT
	vb = rU
	vc = rV
	vd = rW
	ve = rX
	vf = rY
	c9 = rZ
	da = r0
	db = r1
	dc = r2
	dd = r3
	de = r4
	df = r5
	vg = r6
	vh = r7
	vi = r8
	vj = r9
	vk = sa
	vl = sb
	dg = C9
	dh = Da
	di = Db
	dj = Dc
	dk = Dd
	dl = De
	dm = Df
	pj = v5
	goto au
bs:
	Q3 = base.B2i32(abh == Dg)
	IF = 0
	if v6&1 == IF {
		goto ha
	}
	e = LE
	b6 = LF
	b7 = LG
	bU = IC
	bV = ID
	b8 = LH
	g = LI
	e9 = LJ
	h = gI
	f = LK
	ap = LL
	C = LM
	b9 = LN
	a2 = Dg
	w = LO
	ac = LP
	ca = LQ
	aZ = LR
	a0 = LS
	W = LT
	cb = LU
	cc = LV
	aj = LW
	bJ = LX
	cd = LY
	bl = LZ
	aq = L0
	ar = L5
	as = L7
	at = Ma
	au = Mb
	av = Mc
	aw = Md
	ax = Me
	ay = Mf
	az = Mg
	aA = Mh
	aB = Mi
	aC = Mj
	aD = Mk
	aE = Ml
	aF = Mm
	aG = Mn
	aH = Mo
	aI = Mp
	aM = Mq
	aN = Mr
	aO = Ms
	aP = Mt
	aJ = Mu
	aQ = Mv
	aR = Mw
	aS = Mx
	aK = My
	aT = Mz
	aU = MA
	aV = MB
	ce = MC
	cf = MD
	cg = ME
	ch = MF
	ci = MG
	cj = MH
	ck = MI
	bu = MJ
	cl = MK
	bK = ML
	bL = MM
	cm = MN
	bc = MO
	cn = MP
	co = MQ
	cp = MR
	cq = MS
	cr = MT
	cs = MU
	ct = MV
	dy = IF
	bW = v6
	IG = Q3
	bn = IE
	bX = 0
	goto av
bt:
	p0 = 0
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+int64(_consts[57]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+uint64(_consts[33]))) = p0
	*(*int64)(unsafe.Add(a, uint64(r)+uint64(_consts[34]))) = r + 9386592
	if !guarded && uint64(r+9419520)|(m.MemSize.Load()-uint64(r+9419520+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r+9419520))) = p0
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+int64(_consts[35]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+uint64(_consts[36]))) = Z
	cB = 1
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+265)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+264)) = uint8(cB)
	Ik = 0
	*(*uint8)(unsafe.Add(a, uint64(q)+214)) = uint8(Ik)
	ah8 = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[37]))))
	ah9 = ah8 & cB
	*(*uint8)(unsafe.Add(a, uint64(q)+212)) = uint8(ah9)
	ix = *(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[38])))
	aia = int32(uint32(ix)>>(uint(cB)%32)) & cB
	*(*uint8)(unsafe.Add(a, uint64(q)+216)) = uint8(aia)
	aib = int32(uint32(ix)>>3) & cB
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+345)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+344)) = uint8(aib)
	aic = int32(uint32(ix)>>4) & cB
	*(*uint8)(unsafe.Add(a, uint64(q)+205)) = uint8(aic)
	aid = int32(uint32(ix)>>5) & cB
	*(*uint8)(unsafe.Add(a, uint64(q)+336)) = uint8(aid)
	aie = int32(uint32(ix)>>10) & cB
	*(*uint8)(unsafe.Add(a, uint64(q)+335)) = uint8(aie)
	aif = *(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[39])))
	base.MemoryCopy64(m, r+9419536, int64(1055912), int64(7824))
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+int64(_consts[40]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[41]))) = aif
	*(*int64)(unsafe.Add(a, uint64(r)+uint64(_consts[42]))) = p0
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+int64(_consts[43]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[44]))) = uint8(Ik)
	aig = int32(*(*uint8)(unsafe.Add(a, uint64(q)+264)))
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[40]))) = uint8(aig)
	aih = int32(*(*uint8)(unsafe.Add(a, uint64(q)+216)))
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[45]))) = uint8(aih)
	aii = int32(*(*uint8)(unsafe.Add(a, uint64(q)+344)))
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[46]))) = uint8(aii)
	aij = int32(*(*uint8)(unsafe.Add(a, uint64(q)+205)))
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[47]))) = uint8(aij)
	aik = int32(*(*uint8)(unsafe.Add(a, uint64(q)+336)))
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[48]))) = uint8(aik)
	ail = int32(*(*uint8)(unsafe.Add(a, uint64(q)+335)))
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[49]))) = uint8(ail)
	aim = int32(*(*uint8)(unsafe.Add(a, uint64(q)+214)))
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[53]))) = uint8(aim)
	ain = int32(*(*uint8)(unsafe.Add(a, uint64(q)+212)))
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+int64(_consts[52]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[51]))) = uint8(ain)
	*(*int64)(unsafe.Add(a, uint64(q+104))) = p0
	*(*int32)(unsafe.Add(a, uint64(q+112))) = Ik
	aio = int32(uint32(ix)>>7) & cB
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[50]))) = uint8(aio)
	*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[43]))) = uint8(cB)
	*(*int64)(unsafe.Add(a, uint64(q)+96)) = p0
	m.StepsLeft = d - 1
	Fn18003(m, r, Z, q+96)
	a = m.M
	d = m.StepsLeft
	i = r + 9427372
	b = r + 9419512
	c = r + 9419504
	iX = *(*int64)(unsafe.Add(a, uint64(r)+uint64(_consts[33])))
	if 32767 < uint64(iX) {
		p2 = iX
		goto ad
	}
	xh = *(*int64)(unsafe.Add(a, uint64(c)))
	aip = 0
	if guarded && uint64(xh+iX) >= m.MaxMem || !guarded && uint64(xh+iX)|(m.MemSize.Load()-uint64(xh+iX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xh+iX))) = uint8(aip)
	U0 = *(*int64)(unsafe.Add(a, uint64(b)))
	iY = U0 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = iY
	if 32766 < uint64(U0) {
		p1 = iY
		goto ae
	}
	xi = *(*int64)(unsafe.Add(a, uint64(c)))
	aiq = 97
	if guarded && uint64(xi+iY) >= m.MaxMem || !guarded && uint64(xi+iY)|(m.MemSize.Load()-uint64(xi+iY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xi+iY))) = uint8(aiq)
	U1 = *(*int64)(unsafe.Add(a, uint64(b)))
	iZ = U1 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = iZ
	if 32766 < uint64(U1) {
		p1 = iZ
		goto ae
	}
	xj = *(*int64)(unsafe.Add(a, uint64(c)))
	air = 115
	if guarded && uint64(xj+iZ) >= m.MaxMem || !guarded && uint64(xj+iZ)|(m.MemSize.Load()-uint64(xj+iZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xj+iZ))) = uint8(air)
	U2 = *(*int64)(unsafe.Add(a, uint64(b)))
	i0 = U2 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i0
	if 32766 < uint64(U2) {
		p1 = i0
		goto ae
	}
	xk = *(*int64)(unsafe.Add(a, uint64(c)))
	ais = 109
	if guarded && uint64(xk+i0) >= m.MaxMem || !guarded && uint64(xk+i0)|(m.MemSize.Load()-uint64(xk+i0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xk+i0))) = uint8(ais)
	U3 = *(*int64)(unsafe.Add(a, uint64(b)))
	i1 = U3 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i1
	if 32766 < uint64(U3) {
		xH = i1
		goto aE
	}
	xl = *(*int64)(unsafe.Add(a, uint64(c)))
	ait = 1
	if guarded && uint64(xl+i1) >= m.MaxMem || !guarded && uint64(xl+i1)|(m.MemSize.Load()-uint64(xl+i1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xl+i1))) = uint8(ait)
	U4 = *(*int64)(unsafe.Add(a, uint64(b)))
	i2 = U4 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i2
	if 32766 < uint64(U4) {
		xH = i2
		goto aE
	}
	xm = *(*int64)(unsafe.Add(a, uint64(c)))
	aiu = 0
	if guarded && uint64(xm+i2) >= m.MaxMem || !guarded && uint64(xm+i2)|(m.MemSize.Load()-uint64(xm+i2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xm+i2))) = uint8(aiu)
	U5 = *(*int64)(unsafe.Add(a, uint64(b)))
	i3 = U5 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i3
	if 32766 < uint64(U5) {
		p2 = i3
		goto ad
	}
	xn = *(*int64)(unsafe.Add(a, uint64(c)))
	aiv = 0
	if guarded && uint64(xn+i3) >= m.MaxMem || !guarded && uint64(xn+i3)|(m.MemSize.Load()-uint64(xn+i3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xn+i3))) = uint8(aiv)
	U6 = *(*int64)(unsafe.Add(a, uint64(b)))
	i4 = U6 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i4
	if 32766 < uint64(U6) {
		p2 = i4
		goto ad
	}
	xo = *(*int64)(unsafe.Add(a, uint64(c)))
	aiw = 0
	if guarded && uint64(xo+i4) >= m.MaxMem || !guarded && uint64(xo+i4)|(m.MemSize.Load()-uint64(xo+i4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xo+i4))) = uint8(aiw)
	U7 = *(*int64)(unsafe.Add(a, uint64(b)))
	i5 = U7 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i5
	if 32766 < uint64(U7) {
		Jy = i5
		goto bT
	}
	xp = *(*int64)(unsafe.Add(a, uint64(c)))
	aix = 1
	if guarded && uint64(xp+i5) >= m.MaxMem || !guarded && uint64(xp+i5)|(m.MemSize.Load()-uint64(xp+i5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xp+i5))) = uint8(aix)
	U8 = *(*int64)(unsafe.Add(a, uint64(b)))
	i6 = U8 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i6
	if 32767 <= uint64(U8) {
		goto hb
	}
	xq = *(*int64)(unsafe.Add(a, uint64(c)))
	aiz = 16
	if guarded && uint64(xq+i6) >= m.MaxMem || !guarded && uint64(xq+i6)|(m.MemSize.Load()-uint64(xq+i6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xq+i6))) = uint8(aiz)
	U9 = *(*int64)(unsafe.Add(a, uint64(b)))
	i7 = U9 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i7
	if uint64(U9) < 32767 {
		goto hc
	}
	Va = i7
hd:
	aiA = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiA)
	Vc = Va
he:
	aiC = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiC)
	Ve = Vc
hf:
	aiE = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiE)
	Vg = Ve
hg:
	aiG = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiG)
	Vi = Vg
hh:
	aiI = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiI)
	Vk = Vi
hi:
	aiK = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiK)
	Vm = Vk
hj:
	aiM = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiM)
	p1 = Vm
ae:
	aiY = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiY)
	xH = p1
aE:
	aiZ = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiZ)
	p2 = xH
ad:
	ai0 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ai0)
	Jy = p2
bT:
	ai1 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ai1)
	Vx = Jy
hk:
	ai2 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ai2)
	Vy = Vx
hl:
	ai3 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ai3)
	Vz = Vy
hm:
	ai4 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ai4)
	VA = Vz
hn:
	ai5 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ai5)
	eS = VA
bU:
	if 32767 < uint64(eS) {
		Jz = eS
		goto bV
	}
	ai6 = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[46]))))
	PF = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[47]))))
	xI = *(*int64)(unsafe.Add(a, uint64(c)))
	ai7 = 2
	if guarded && uint64(xI+eS) >= m.MaxMem || !guarded && uint64(xI+eS)|(m.MemSize.Load()-uint64(xI+eS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xI+eS))) = uint8(ai7)
	VB = *(*int64)(unsafe.Add(a, uint64(b)))
	jn = VB + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jn
	if 32767 <= uint64(VB) {
		goto ho
	}
	xJ = *(*int64)(unsafe.Add(a, uint64(c)))
	if PF != 0 {
		goto hp
	}
	PH = 0
hq:
	if ai6 != 0 {
		goto hr
	}
	PI = 15
hs:
	ai8 = PH + PI
	if guarded && uint64(xJ+jn) >= m.MaxMem || !guarded && uint64(xJ+jn)|(m.MemSize.Load()-uint64(xJ+jn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xJ+jn))) = uint8(ai8)
	VC = *(*int64)(unsafe.Add(a, uint64(b)))
	jo = VC + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jo
	if 32766 < uint64(VC) {
		Jz = jo
		goto bV
	}
	xK = *(*int64)(unsafe.Add(a, uint64(c)))
	if PF != 0 {
		goto ht
	}
	PJ = 1
hu:
	if guarded && uint64(xK+jo) >= m.MaxMem || !guarded && uint64(xK+jo)|(m.MemSize.Load()-uint64(xK+jo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xK+jo))) = uint8(PJ)
	VD = *(*int64)(unsafe.Add(a, uint64(b)))
	jp = VD + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jp
	if uint64(VD) < 32767 {
		goto hv
	}
	Jz = jp
bV:
	ai9 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ai9)
	bb = Jz
aF:
	PK = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[45]))))
	ajv = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[46]))))
	if ajv != 0 {
		goto hw
	}
	if 32768 <= uint64(bb) {
		goto hx
	}
	x1 = *(*int64)(unsafe.Add(a, uint64(c)))
	if PK&1 != 0 {
		goto hy
	}
	PN = 4
hz:
	if guarded && uint64(x1+bb) >= m.MaxMem || !guarded && uint64(x1+bb)|(m.MemSize.Load()-uint64(x1+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x1+bb))) = uint8(PN)
	V3 = *(*int64)(unsafe.Add(a, uint64(b)))
	jF = V3 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jF
	if 32767 <= uint64(V3) {
		goto hA
	}
	x2 = *(*int64)(unsafe.Add(a, uint64(c)))
	ajE = 0
	if guarded && uint64(x2+jF) >= m.MaxMem || !guarded && uint64(x2+jF)|(m.MemSize.Load()-uint64(x2+jF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x2+jF))) = uint8(ajE)
	aA6 = *(*int64)(unsafe.Add(a, uint64(b)))
	JC = aA6 + 1
hB:
	*(*int64)(unsafe.Add(a, uint64(b))) = JC
	b4 = JC
af:
	ajF = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[47]))))
	if ajF == 0 {
		fZ = b4
		goto bW
	}
	if 32767 < uint64(b4) {
		JG = b4
		goto bX
	}
	x4 = *(*int64)(unsafe.Add(a, uint64(c)))
	ajG = 3
	if guarded && uint64(x4+b4) >= m.MaxMem || !guarded && uint64(x4+b4)|(m.MemSize.Load()-uint64(x4+b4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x4+b4))) = uint8(ajG)
	V4 = *(*int64)(unsafe.Add(a, uint64(b)))
	jG = V4 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jG
	if 32767 <= uint64(V4) {
		goto hC
	}
	x5 = *(*int64)(unsafe.Add(a, uint64(c)))
	ajI = 101
	if guarded && uint64(x5+jG) >= m.MaxMem || !guarded && uint64(x5+jG)|(m.MemSize.Load()-uint64(x5+jG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x5+jG))) = uint8(ajI)
	V5 = *(*int64)(unsafe.Add(a, uint64(b)))
	jH = V5 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jH
	if 32766 < uint64(V5) {
		JD = jH
		goto bY
	}
	x6 = *(*int64)(unsafe.Add(a, uint64(c)))
	ajJ = 110
	if guarded && uint64(x6+jH) >= m.MaxMem || !guarded && uint64(x6+jH)|(m.MemSize.Load()-uint64(x6+jH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x6+jH))) = uint8(ajJ)
	V6 = *(*int64)(unsafe.Add(a, uint64(b)))
	jI = V6 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jI
	if uint64(V6) < 32767 {
		goto hD
	}
	JD = jI
bY:
	ajK = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajK)
	JE = JD
bZ:
	ajN = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajN)
	JF = JE
b0:
	ajQ = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajQ)
	Wc = JF
hE:
	ajS = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajS)
	We = Wc
hF:
	ajU = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajU)
	Wg = We
hG:
	ajW = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajW)
	JG = Wg
bX:
	aj1 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aj1)
	JH = JG
b1:
	aj2 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aj2)
	yp = JH
b2:
	akb = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akb)
	cU = yp
	U = yp
b3:
	p3 = base.I64_extend_i32_u(fL) & 255
	JI = p3 + 1
	vR = base.I32_wrap_i64(JI)
	if uint32(fL&255) < 127 {
		goto hH
	}
	if 32768 <= uint64(cU) {
		Wt = cU
		goto b4
	}
	yq = *(*int64)(unsafe.Add(a, uint64(c)))
	akc = vR | 128
	if guarded && uint64(yq+cU) >= m.MaxMem || !guarded && uint64(yq+cU)|(m.MemSize.Load()-uint64(yq+cU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yq+cU))) = uint8(akc)
	aBa = *(*int64)(unsafe.Add(a, uint64(b)))
	Wr = aBa + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Wr
	f0 = Wr
	PQ = base.I32_wrap_i64(int64(uint64(JI) >> 7))
hI:
	if 32767 < uint64(f0) {
		Wt = f0
		goto b4
	}
	yr = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(yr+f0) >= m.MaxMem || !guarded && uint64(yr+f0)|(m.MemSize.Load()-uint64(yr+f0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yr+f0))) = uint8(PQ)
	aBb = *(*int64)(unsafe.Add(a, uint64(b)))
	Ws = aBb + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Ws
	JJ = Ws
hJ:
	if fL&255 != 0 {
		goto hK
	}
	jX = JJ
hL:
	if base.I32_wrap_i64(p3)&1 != 0 {
		goto b5
	}
	if 32768 <= uint64(jX) {
		goto hM
	}
	yu = *(*int64)(unsafe.Add(a, uint64(c)))
	akj = 0
	if guarded && uint64(yu+jX) >= m.MaxMem || !guarded && uint64(yu+jX)|(m.MemSize.Load()-uint64(yu+jX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yu+jX))) = uint8(akj)
	aBe = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(b))) = aBe + 1
b5:
	Wy = *(*int64)(unsafe.Add(a, uint64(b)))
	akk = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if akk != 0 {
		goto hN
	}
	eU = Wy
hO:
	akq = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[50]))))
	if akq == 0 {
		goto hP
	}
	f3 = eU
hQ:
	if 32767 < uint64(f3) {
		yS = f3
		goto ag
	}
	yI = *(*int64)(unsafe.Add(a, uint64(c)))
	akA = 7
	if guarded && uint64(yI+f3) >= m.MaxMem || !guarded && uint64(yI+f3)|(m.MemSize.Load()-uint64(yI+f3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yI+f3))) = uint8(akA)
	WH = *(*int64)(unsafe.Add(a, uint64(b)))
	j5 = WH + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j5
	if 32766 < uint64(WH) {
		yR = j5
		goto ah
	}
	yJ = *(*int64)(unsafe.Add(a, uint64(c)))
	akB = 5
	if guarded && uint64(yJ+j5) >= m.MaxMem || !guarded && uint64(yJ+j5)|(m.MemSize.Load()-uint64(yJ+j5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yJ+j5))) = uint8(akB)
	WI = *(*int64)(unsafe.Add(a, uint64(b)))
	j6 = WI + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j6
	if 32766 < uint64(WI) {
		p4 = j6
		goto O
	}
	yK = *(*int64)(unsafe.Add(a, uint64(c)))
	akC = 1
	if guarded && uint64(yK+j6) >= m.MaxMem || !guarded && uint64(yK+j6)|(m.MemSize.Load()-uint64(yK+j6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yK+j6))) = uint8(akC)
	WJ = *(*int64)(unsafe.Add(a, uint64(b)))
	j7 = WJ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j7
	if 32766 < uint64(WJ) {
		p4 = j7
		goto O
	}
	yL = *(*int64)(unsafe.Add(a, uint64(c)))
	akD = 1
	if guarded && uint64(yL+j7) >= m.MaxMem || !guarded && uint64(yL+j7)|(m.MemSize.Load()-uint64(yL+j7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yL+j7))) = uint8(akD)
	WK = *(*int64)(unsafe.Add(a, uint64(b)))
	j8 = WK + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j8
	if 32766 < uint64(WK) {
		kd = j8
		goto F
	}
	yM = *(*int64)(unsafe.Add(a, uint64(c)))
	akE = 102
	if guarded && uint64(yM+j8) >= m.MaxMem || !guarded && uint64(yM+j8)|(m.MemSize.Load()-uint64(yM+j8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yM+j8))) = uint8(akE)
	WL = *(*int64)(unsafe.Add(a, uint64(b)))
	j9 = WL + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j9
	if 32766 < uint64(WL) {
		kd = j9
		goto F
	}
	yN = *(*int64)(unsafe.Add(a, uint64(c)))
	akF = 0
	if guarded && uint64(yN+j9) >= m.MaxMem || !guarded && uint64(yN+j9)|(m.MemSize.Load()-uint64(yN+j9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yN+j9))) = uint8(akF)
	WM = *(*int64)(unsafe.Add(a, uint64(b)))
	ka = WM + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ka
	if 32766 < uint64(WM) {
		yS = ka
		goto ag
	}
	yO = *(*int64)(unsafe.Add(a, uint64(c)))
	akG = 0
	if guarded && uint64(yO+ka) >= m.MaxMem || !guarded && uint64(yO+ka)|(m.MemSize.Load()-uint64(yO+ka+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yO+ka))) = uint8(akG)
	WN = *(*int64)(unsafe.Add(a, uint64(b)))
	kb = WN + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kb
	if 32767 <= uint64(WN) {
		yS = kb
		goto ag
	}
	yP = *(*int64)(unsafe.Add(a, uint64(c)))
	akH = 10
	if guarded && uint64(yP+kb) >= m.MaxMem || !guarded && uint64(yP+kb)|(m.MemSize.Load()-uint64(yP+kb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yP+kb))) = uint8(akH)
	WO = *(*int64)(unsafe.Add(a, uint64(b)))
	eV = WO + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = eV
	if 32767 <= uint64(WO) {
		JL = eV
		goto b6
	}
	yQ = *(*int64)(unsafe.Add(a, uint64(c)))
	akI = 128
	if guarded && uint64(yQ+eV) >= m.MaxMem || !guarded && uint64(yQ+eV)|(m.MemSize.Load()-uint64(yQ+eV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yQ+eV))) = uint8(akI)
	WP = *(*int64)(unsafe.Add(a, uint64(b)))
	kc = WP + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kc
	if uint64(WP) < 32767 {
		goto hR
	}
	akJ = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akJ)
	yW = kc
aG:
	akS = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akS)
	cV = yW
	V = eV
b7:
	if 127 <= uint32(fL&255) {
		goto hS
	}
	f4 = cV
	PR = vR
hT:
	if 32768 <= uint64(f4) {
		JM = f4
		goto b8
	}
	yZ = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(yZ+f4) >= m.MaxMem || !guarded && uint64(yZ+f4)|(m.MemSize.Load()-uint64(yZ+f4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yZ+f4))) = uint8(PR)
	WV = *(*int64)(unsafe.Add(a, uint64(b)))
	br = WV + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = br
	if 32766 < uint64(WV) {
		goto hU
	}
	y0 = *(*int64)(unsafe.Add(a, uint64(c)))
	akV = 128
	if guarded && uint64(y0+br) >= m.MaxMem || !guarded && uint64(y0+br)|(m.MemSize.Load()-uint64(y0+br+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y0+br))) = uint8(akV)
	WW = *(*int64)(unsafe.Add(a, uint64(b)))
	kh = WW + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kh
	if 32766 < uint64(WW) {
		W2 = kh
		W3 = br
		goto b9
	}
	y1 = *(*int64)(unsafe.Add(a, uint64(c)))
	akW = 128
	if guarded && uint64(y1+kh) >= m.MaxMem || !guarded && uint64(y1+kh)|(m.MemSize.Load()-uint64(y1+kh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y1+kh))) = uint8(akW)
	WX = *(*int64)(unsafe.Add(a, uint64(b)))
	ki = WX + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ki
	if 32766 < uint64(WX) {
		km = ki
		kn = br
		goto G
	}
	y2 = *(*int64)(unsafe.Add(a, uint64(c)))
	akX = 128
	if guarded && uint64(y2+ki) >= m.MaxMem || !guarded && uint64(y2+ki)|(m.MemSize.Load()-uint64(y2+ki+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y2+ki))) = uint8(akX)
	WY = *(*int64)(unsafe.Add(a, uint64(b)))
	kj = WY + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kj
	if 32766 < uint64(WY) {
		km = kj
		kn = br
		goto G
	}
	y3 = *(*int64)(unsafe.Add(a, uint64(c)))
	akY = 128
	if guarded && uint64(y3+kj) >= m.MaxMem || !guarded && uint64(y3+kj)|(m.MemSize.Load()-uint64(y3+kj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y3+kj))) = uint8(akY)
	WZ = *(*int64)(unsafe.Add(a, uint64(b)))
	kk = WZ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kk
	if 32767 <= uint64(WZ) {
		km = kk
		kn = br
		goto G
	}
	y4 = *(*int64)(unsafe.Add(a, uint64(c)))
	akZ = 0
	if guarded && uint64(y4+kk) >= m.MaxMem || !guarded && uint64(y4+kk)|(m.MemSize.Load()-uint64(y4+kk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y4+kk))) = uint8(akZ)
	W0 = *(*int64)(unsafe.Add(a, uint64(b)))
	kl = W0 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kl
	if 32766 < uint64(W0) {
		km = kl
		kn = br
		goto G
	}
	y5 = *(*int64)(unsafe.Add(a, uint64(c)))
	ak0 = 0
	if guarded && uint64(y5+kl) >= m.MaxMem || !guarded && uint64(y5+kl)|(m.MemSize.Load()-uint64(y5+kl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y5+kl))) = uint8(ak0)
	aBj = *(*int64)(unsafe.Add(a, uint64(b)))
	W1 = aBj + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = W1
	f5 = W1
	X = br
hV:
	ak3 = *(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[56])))
	if ak3 == 0 {
		goto hW
	}
hX:
	if uint64(f5) <= 32767 {
		goto hY
	}
	W5 = f5
hZ:
	ak5 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ak5)
	zb = W5
aH:
	ala = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ala)
	JN = zb
h0:
	alb = *(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[42]))) = alb + 1
	if fL&255 != 0 {
		goto h1
	}
	f8 = JN
h2:
	if uint64(f8) <= 32767 {
		goto h3
	}
	Xt = f8
h4:
	als = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(als)
	JQ = Xt
ca:
	alw = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alw)
	eX = JQ
h5:
	alx = *(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[42]))) = alx - 1
	aly = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[50]))))
	if aly != 0 {
		p6 = eX
		goto aI
	}
	if 32768 <= uint64(eX) {
		goto h6
	}
	zt = *(*int64)(unsafe.Add(a, uint64(c)))
	alA = 65
	if guarded && uint64(zt+eX) >= m.MaxMem || !guarded && uint64(zt+eX)|(m.MemSize.Load()-uint64(zt+eX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zt+eX))) = uint8(alA)
	Xx = *(*int64)(unsafe.Add(a, uint64(b)))
	kF = Xx + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kF
	if 32766 < uint64(Xx) {
		JR = kF
		goto cb
	}
	zu = *(*int64)(unsafe.Add(a, uint64(c)))
	alB = 0
	if guarded && uint64(zu+kF) >= m.MaxMem || !guarded && uint64(zu+kF)|(m.MemSize.Load()-uint64(zu+kF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zu+kF))) = uint8(alB)
	Xy = *(*int64)(unsafe.Add(a, uint64(b)))
	kG = Xy + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kG
	if uint64(Xy) < 32767 {
		goto h7
	}
	JR = kG
cb:
	alC = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alC)
	p6 = JR
aI:
	if Ic == 0 {
		goto h8
	}
	ga = p6
h9:
	alK = *(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[56])))
	if alK == 0 {
		goto ia
	}
ib:
	if 32767 < uint64(ga) {
		XI = ga
		goto cc
	}
	zz = *(*int64)(unsafe.Add(a, uint64(c)))
	alL = 32
	if guarded && uint64(zz+ga) >= m.MaxMem || !guarded && uint64(zz+ga)|(m.MemSize.Load()-uint64(zz+ga+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zz+ga))) = uint8(alL)
	XG = *(*int64)(unsafe.Add(a, uint64(b)))
	kJ = XG + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kJ
	if 32766 < uint64(XG) {
		XI = kJ
		goto cc
	}
	zA = *(*int64)(unsafe.Add(a, uint64(c)))
	alM = 1
	if guarded && uint64(zA+kJ) >= m.MaxMem || !guarded && uint64(zA+kJ)|(m.MemSize.Load()-uint64(zA+kJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zA+kJ))) = uint8(alM)
	aBr = *(*int64)(unsafe.Add(a, uint64(b)))
	XH = aBr + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = XH
	eY = XH
ic:
	alO = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[45]))))
	if alO != 0 {
		goto id
	}
	gb = eY
ie:
	if 32767 < uint64(gb) {
		zF = gb
		goto aJ
	}
	zC = *(*int64)(unsafe.Add(a, uint64(c)))
	alQ = 41
	if guarded && uint64(zC+gb) >= m.MaxMem || !guarded && uint64(zC+gb)|(m.MemSize.Load()-uint64(zC+gb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zC+gb))) = uint8(alQ)
	XK = *(*int64)(unsafe.Add(a, uint64(b)))
	kK = XK + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kK
	if 32766 < uint64(XK) {
		zF = kK
		goto aJ
	}
	zD = *(*int64)(unsafe.Add(a, uint64(c)))
	alR = 3
	if guarded && uint64(zD+kK) >= m.MaxMem || !guarded && uint64(zD+kK)|(m.MemSize.Load()-uint64(zD+kK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zD+kK))) = uint8(alR)
	XL = *(*int64)(unsafe.Add(a, uint64(b)))
	kL = XL + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kL
	if 32767 <= uint64(XL) {
		zJ = kL
		goto aK
	}
	zE = *(*int64)(unsafe.Add(a, uint64(c)))
	alS = 128
	if guarded && uint64(zE+kL) >= m.MaxMem || !guarded && uint64(zE+kL)|(m.MemSize.Load()-uint64(zE+kL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zE+kL))) = uint8(alS)
	XM = *(*int64)(unsafe.Add(a, uint64(b)))
	kM = XM + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kM
	if uint64(XM) <= 32766 {
		goto ig
	}
	zF = kM
aJ:
	alT = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alT)
	zJ = zF
aK:
	alX = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alX)
	gc = zJ
ih:
	alY = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[45]))))
	if alY != 0 {
		goto ii
	}
	kP = gc
ij:
	if 32767 < uint64(kP) {
		goto ai
	}
	zL = *(*int64)(unsafe.Add(a, uint64(c)))
	al0 = 40
	if guarded && uint64(zL+kP) >= m.MaxMem || !guarded && uint64(zL+kP)|(m.MemSize.Load()-uint64(zL+kP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zL+kP))) = uint8(al0)
	XR = *(*int64)(unsafe.Add(a, uint64(b)))
	p7 = XR + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = p7
	if 32766 < uint64(XR) {
		goto ai
	}
	zM = *(*int64)(unsafe.Add(a, uint64(c)))
	al1 = 2
	if guarded && uint64(zM+p7) >= m.MaxMem || !guarded && uint64(zM+p7)|(m.MemSize.Load()-uint64(zM+p7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zM+p7))) = uint8(al1)
	XS = *(*int64)(unsafe.Add(a, uint64(b)))
	p8 = XS + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = p8
	if 32767 <= uint64(XS) {
		goto ai
	}
	zN = *(*int64)(unsafe.Add(a, uint64(c)))
	al2 = 48
	if guarded && uint64(zN+p8) >= m.MaxMem || !guarded && uint64(zN+p8)|(m.MemSize.Load()-uint64(zN+p8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zN+p8))) = uint8(al2)
	XT = *(*int64)(unsafe.Add(a, uint64(b)))
	p9 = XT + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = p9
	if 32766 < uint64(XT) {
		goto aL
	}
	zO = *(*int64)(unsafe.Add(a, uint64(c)))
	al3 = 65
	if guarded && uint64(zO+p9) >= m.MaxMem || !guarded && uint64(zO+p9)|(m.MemSize.Load()-uint64(zO+p9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zO+p9))) = uint8(al3)
	XU = *(*int64)(unsafe.Add(a, uint64(b)))
	qa = XU + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qa
	if 32767 <= uint64(XU) {
		goto aL
	}
	zP = *(*int64)(unsafe.Add(a, uint64(c)))
	al4 = 16
	if guarded && uint64(zP+qa) >= m.MaxMem || !guarded && uint64(zP+qa)|(m.MemSize.Load()-uint64(zP+qa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zP+qa))) = uint8(al4)
	XV = *(*int64)(unsafe.Add(a, uint64(b)))
	qb = XV + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qb
	if 32766 < uint64(XV) {
		goto aM
	}
	zQ = *(*int64)(unsafe.Add(a, uint64(c)))
	al5 = 118
	if guarded && uint64(zQ+qb) >= m.MaxMem || !guarded && uint64(zQ+qb)|(m.MemSize.Load()-uint64(zQ+qb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zQ+qb))) = uint8(al5)
	XW = *(*int64)(unsafe.Add(a, uint64(b)))
	qc = XW + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qc
	if 32767 <= uint64(XW) {
		goto aM
	}
	zR = *(*int64)(unsafe.Add(a, uint64(c)))
	al6 = 65
	if guarded && uint64(zR+qc) >= m.MaxMem || !guarded && uint64(zR+qc)|(m.MemSize.Load()-uint64(zR+qc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zR+qc))) = uint8(al6)
	XX = *(*int64)(unsafe.Add(a, uint64(b)))
	qd = XX + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qd
	if 32767 <= uint64(XX) {
		goto aN
	}
	zS = *(*int64)(unsafe.Add(a, uint64(c)))
	al7 = 255
	if guarded && uint64(zS+qd) >= m.MaxMem || !guarded && uint64(zS+qd)|(m.MemSize.Load()-uint64(zS+qd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zS+qd))) = uint8(al7)
	XY = *(*int64)(unsafe.Add(a, uint64(b)))
	qe = XY + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qe
	if 32766 < uint64(XY) {
		goto aN
	}
	zT = *(*int64)(unsafe.Add(a, uint64(c)))
	al8 = 1
	if guarded && uint64(zT+qe) >= m.MaxMem || !guarded && uint64(zT+qe)|(m.MemSize.Load()-uint64(zT+qe+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zT+qe))) = uint8(al8)
	XZ = *(*int64)(unsafe.Add(a, uint64(b)))
	qf = XZ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qf
	if 32767 <= uint64(XZ) {
		goto cd
	}
	zU = *(*int64)(unsafe.Add(a, uint64(c)))
	al9 = 113
	if guarded && uint64(zU+qf) >= m.MaxMem || !guarded && uint64(zU+qf)|(m.MemSize.Load()-uint64(zU+qf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zU+qf))) = uint8(al9)
	X0 = *(*int64)(unsafe.Add(a, uint64(b)))
	qg = X0 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qg
	if 32766 < uint64(X0) {
		goto ce
	}
	zV = *(*int64)(unsafe.Add(a, uint64(c)))
	ama = 14
	if guarded && uint64(zV+qg) >= m.MaxMem || !guarded && uint64(zV+qg)|(m.MemSize.Load()-uint64(zV+qg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zV+qg))) = uint8(ama)
	aBv = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(b))) = aBv + 1
ik:
	zW = *(*int64)(unsafe.Add(a, uint64(b)))
	PV = base.I32_wrap_i64(aa)
	if 128 <= uint64(aa) {
		goto il
	}
	ge = zW
	PY = PV
im:
	if 32767 < uint64(ge) {
		X4 = ge
		goto cf
	}
	zY = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(zY+ge) >= m.MaxMem || !guarded && uint64(zY+ge)|(m.MemSize.Load()-uint64(zY+ge+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zY+ge))) = uint8(PY)
	aBx = *(*int64)(unsafe.Add(a, uint64(b)))
	X3 = aBx + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = X3
	JV = X3
in:
	if aa == w7 {
		goto io
	}
	qh = JV
	qi = 0
ip:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	PZ = base.I32_wrap_i64(qi)
	if 128 <= uint64(qi) {
		goto iq
	}
	gg = qh
	P2 = PZ
ir:
	if 32767 < uint64(gg) {
		X8 = gg
		goto cg
	}
	z0 = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(z0+gg) >= m.MaxMem || !guarded && uint64(z0+gg)|(m.MemSize.Load()-uint64(z0+gg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z0+gg))) = uint8(P2)
	aBz = *(*int64)(unsafe.Add(a, uint64(b)))
	X7 = aBz + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = X7
	z1 = X7
is:
	X9 = qi + 1
	if X9 != aa {
		qh = z1
		qi = X9
		goto ip
	}
	Ya = aa - 1
	P3 = base.I32_wrap_i64(Ya)
	if uint64(aa) < 129 {
		gi = z1
		P7 = P3
		goto it
	}
	Yb = Ya
	z2 = z1
	P4 = P3
iu:
	if 32767 < uint64(z2) {
		Yf = z2
		goto ch
	}
	JY = Yb
	gh = z2
	P5 = P4
iv:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint64(gh) <= 32767 {
		goto iw
	}
	amp = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amp)
	JZ = gh
ix:
	Yd = int64(uint64(JY) >> 7)
	P6 = base.I32_wrap_i64(Yd)
	if base.B2i32(uint64(JY) < 16384) == 0 {
		JY = Yd
		gh = JZ
		P5 = P6
		goto iv
	}
	gi = JZ
	P7 = P6
it:
	if 32767 < uint64(gi) {
		Yf = gi
		goto ch
	}
	z4 = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(z4+gi) >= m.MaxMem || !guarded && uint64(z4+gi)|(m.MemSize.Load()-uint64(z4+gi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z4+gi))) = uint8(P7)
	aBB = *(*int64)(unsafe.Add(a, uint64(b)))
	Ye = aBB + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Ye
	p = r
	J0 = cQ
	J1 = dB
	Im = do
	In = dr
	J2 = dC
	J3 = pT
	J4 = Ye
	J5 = dD
	J6 = iT
	J7 = z
	J8 = dE
	n = q
	ag = Z
	J9 = cS
	Ka = F
	Kb = dF
	Kc = fU
	Kd = dG
	Ke = dH
	Kf = eP
	Kg = bk
	Kh = b2
	Ki = dI
	Kj = dJ
	Kk = dK
	Kl = dL
	Km = dM
	Kn = dN
	Ko = b3
	Kp = dO
	Kq = dP
	Kr = dQ
	Ks = dR
	Kt = dS
	Ku = dT
	Kv = dU
	Kw = dV
	Kx = dW
	Ky = dX
	Kz = dY
	KA = dZ
	KB = d0
	KC = d1
	KD = d2
	KE = d3
	KF = d4
	KG = d5
	KH = d6
	KI = d7
	KJ = d8
	KK = d9
	KL = ea
	KM = eb
	KN = ec
	KO = ed
	KP = ee
	KQ = ef
	KR = eg
	KS = eh
	KT = ei
	KU = ej
	KV = ek
	KW = el
	KX = em
	KY = en
	KZ = eo
	K0 = ep
	K1 = eq
	K2 = er
	K3 = es
	K4 = et
	K5 = eu
	K6 = ev
	K7 = ew
	K8 = ex
	K9 = ey
	La = ez
	Lb = eA
	Lc = eB
	Ld = eC
	Io = cz
	Ip = vL
	Iq = ds
iy:
	if Ic == 0 {
		goto iz
	}
	kX = J4
iA:
	if 32768 <= uint64(kX) {
		goto iB
	}
	Ar = *(*int64)(unsafe.Add(a, uint64(c)))
	am2 = 11
	if guarded && uint64(Ar+kX) >= m.MaxMem || !guarded && uint64(Ar+kX)|(m.MemSize.Load()-uint64(Ar+kX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ar+kX))) = uint8(am2)
	aBR = *(*int64)(unsafe.Add(a, uint64(b)))
	YN = aBR + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YN
	am3 = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if am3 == 0 {
		goto ci
	}
	As = *(*int64)(unsafe.Add(a, uint64(c)))
	oS = base.I32_wrap_i64(YN-X) - 5
	vU = 128
	am4 = oS | vU
	if guarded && uint64(As+X) >= m.MaxMem || !guarded && uint64(As+X)|(m.MemSize.Load()-uint64(As+X+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(As+X))) = uint8(am4)
	At = *(*int64)(unsafe.Add(a, uint64(c)))
	am5 = int32(uint32(oS)>>7) | vU
	if guarded && uint64(At+X+1) >= m.MaxMem || !guarded && uint64(At+X+1)|(m.MemSize.Load()-uint64(At+X+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(At+X+1))) = uint8(am5)
	Au = *(*int64)(unsafe.Add(a, uint64(c)))
	am6 = int32(uint32(oS)>>14) | vU
	if guarded && uint64(Au+X+2) >= m.MaxMem || !guarded && uint64(Au+X+2)|(m.MemSize.Load()-uint64(Au+X+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Au+X+2))) = uint8(am6)
	Av = *(*int64)(unsafe.Add(a, uint64(c)))
	am7 = int32(uint32(oS)>>21) | vU
	if guarded && uint64(Av+X+3) >= m.MaxMem || !guarded && uint64(Av+X+3)|(m.MemSize.Load()-uint64(Av+X+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Av+X+3))) = uint8(am7)
	Aw = *(*int64)(unsafe.Add(a, uint64(c)))
	am8 = int32(uint32(oS) >> 28)
	if guarded && uint64(Aw+X+4) >= m.MaxMem || !guarded && uint64(Aw+X+4)|(m.MemSize.Load()-uint64(Aw+X+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Aw+X+4))) = uint8(am8)
ci:
	if fL&255 != 0 {
		goto iC
	}
iD:
	arn = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if arn != 0 {
		goto iE
	}
iF:
	if !guarded && m.MemSize.Load() < uint64(_consts[62]) {
		panic(oob{})
	}
	aCN = *(*int64)(unsafe.Add(a, _consts[63]))
	if guarded && uint64(ao+16) >= m.MaxMem || !guarded && uint64(ao+16)|(m.MemSize.Load()-uint64(ao+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+16))) = aCN
	aCO = *(*int64)(unsafe.Add(a, _consts[64]))
	if guarded && uint64(ao+8) >= m.MaxMem || !guarded && uint64(ao+8)|(m.MemSize.Load()-uint64(ao+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao+8))) = aCO
	aCP = *(*int64)(unsafe.Add(a, _consts[65]))
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ao))) = aCP
	ma = p
	rc = J0
	rd = J1
	oX = Im
	iB = In
	re = J2
	Ly = J3
	rf = J5
	Lz = J6
	bI = J7
	rg = J8
	LA = n
	LB = ag
	LC = J9
	rh = Ka
	ri = Kb
	rj = Kc
	rk = Kd
	rl = Ke
	mb = Kf
	LD = Kg
	rm = Kh
	rn = Ki
	ro = Kj
	rp = Kk
	rq = Kl
	rr = Km
	rs = Kn
	rt = Ko
	ru = Kp
	rv = Kq
	rw = Kr
	rx = Ks
	ry = Kt
	rz = Ku
	rA = Kv
	rB = Kw
	rC = Kx
	rD = Ky
	rE = Kz
	rF = KA
	rG = KB
	rH = KC
	rI = KD
	rJ = KE
	rK = KF
	rL = KG
	rM = KH
	rN = KI
	rO = KJ
	rP = KK
	rQ = KL
	rR = KM
	rS = KN
	rT = KO
	rU = KP
	rV = KQ
	rW = KR
	rX = KS
	rY = KT
	rZ = KU
	r0 = KV
	r1 = KW
	r2 = KX
	r3 = KY
	r4 = KZ
	r5 = K0
	r6 = K1
	r7 = K2
	r8 = K3
	r9 = K4
	sa = K5
	sb = K6
	C9 = K7
	Da = K8
	Db = K9
	Dc = La
	Dd = Lb
	De = Lc
	Df = Ld
	v4 = Io
	v5 = Ip
	IB = Iq
	goto bv
ea:
	aAV = *(*int64)(unsafe.Add(a, uint64(r)+168))
	Ju = aAV&(Js-Jt) + Jt
	goto eb
ec:
	cA = 0
	goto n
iG:
	Pt = H & 255
	if Pt != 0 {
		goto iH
	}
iI:
	if 33554432 <= uint32(H) {
		cA = bT
		goto n
	}
	goto h
eg:
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	ahu = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if ahu != 0 {
		goto h
	}
	m.StepsLeft = d - 1
	Fn17997(m, q+216, H)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+257)) >= 1<<48 {
		panic(oob{})
	}
	ahv = int32(*(*uint8)(unsafe.Add(a, uint64(q)+256)))
	if ahv != 0 {
		goto h
	}
	x = q + 205
	Id = 31
	fJ = H & Id
	iu = int32(uint32(H) >> 30)
	iv = int32(uint32(H)>>5) & Id
	oP = int32(uint32(H)>>16) & Id
	if H&1056964608 == 134217728 {
		goto iJ
	}
	Pk = H & -3841
	if Pk == -721211297 {
		goto iK
	}
	if H&-3873 == -721211233 {
		goto iL
	}
	if Pk == -721211169 {
		goto iM
	}
	if H&-32 == -720669664 {
		goto iN
	}
	if H&1073740800 == 952090624 {
		goto iO
	}
	if H&1059064832 == 941621248 {
		goto iP
	}
	Pn = 0
	*(*int32)(unsafe.Add(a, uint64(x))) = Pn
	*(*int32)(unsafe.Add(a, uint64(q+208))) = Pn
e:
	ahR = int32(*(*uint8)(unsafe.Add(a, uint64(q)+211)))
	if ahR != 0 {
		goto h
	}
	m.StepsLeft = d - 1
	Fn17998(m, q+344, H, w8)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+361)) >= 1<<48 {
		panic(oob{})
	}
	ahS = int32(*(*uint8)(unsafe.Add(a, uint64(q)+360)))
	if ahS == 0 {
		goto A
	}
	vO = int32(*(*uint8)(unsafe.Add(a, uint64(q)+348)))
	Pq = int32(*(*uint8)(unsafe.Add(a, uint64(q)+344)))
	iw = Pq - 33
	if 12 <= uint32(iw) {
		goto iQ
	}
	Pr = int32(*(*uint8)(unsafe.Add(a, uint64(q)+351)))
	if vO&255 != 0 {
		goto iR
	}
	if 1 < uint32(Pr&255) {
		goto A
	}
	goto h
ef:
	if 13 <= uint32((dt-76)&255) {
		cA = bT
		goto n
	}
	goto h
ee:
	it = dt - 33
	if uint32(it) < 12 {
		goto iG
	}
	switch dt - 57 {
	case 0, 2:
	default:
		goto h
	case 8:
		goto iS
	}
	if H&223 != 0 {
		cA = bT
		goto n
	}
	goto h
iS:
	if 3 < uint32(H&255) {
		cA = bT
		goto n
	}
	if 3 <= uint32(int32(uint32(H)>>8)&255) {
		cA = bT
		goto n
	}
	goto em
iK:
	ahP = 31
	*(*uint16)(unsafe.Add(a, uint64(x)+4)) = uint16(ahP)
	*(*int32)(unsafe.Add(a, uint64(x))) = 522125318
	ahQ = 1
	*(*uint8)(unsafe.Add(a, uint64(x)+6)) = uint8(ahQ)
	goto e
iT:
	*(*uint8)(unsafe.Add(a, uint64(x)+4)) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint64(x)+3)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint64(x)+2)) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint64(x)+1)) = uint8(iu)
	ahN = 3
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(ahN)
	ahO = 256
	*(*uint16)(unsafe.Add(a, uint64(x)+5)) = uint16(ahO)
	goto e
iU:
	Pp = 0
	*(*int32)(unsafe.Add(a, uint64(x))) = Pp
	*(*int32)(unsafe.Add(a, uint64(q+208))) = Pp
	goto e
iJ:
	Ie = int32(uint32(H)>>10) & 31
	Pf = H & 2097152
	Pg = H & 4194304
	if H&8388608 != 0 {
		goto iV
	}
	if base.B2i32(Pf == 0)&base.B2i32(Ie == 31) == 0 {
		Ph = 0
		*(*int32)(unsafe.Add(a, uint64(x))) = Ph
		*(*int32)(unsafe.Add(a, uint64(q+208))) = Ph
		goto e
	}
	if Pg == 0 {
		goto iT
	}
	if oP == 31 {
		goto iW
	}
	Pj = 0
	*(*int32)(unsafe.Add(a, uint64(x))) = Pj
	*(*int32)(unsafe.Add(a, uint64(q+208))) = Pj
	goto e
iX:
	if Ie != 31 {
		goto cj
	}
	if H&32768 == 0 {
		goto cj
	}
	if oP == 31 {
		goto iY
	}
cj:
	Pi = 0
	*(*int32)(unsafe.Add(a, uint64(x))) = Pi
	*(*int32)(unsafe.Add(a, uint64(q+208))) = Pi
	goto e
iV:
	if Pf == 0 {
		goto iX
	}
	if Ie != 31 {
		goto iU
	}
	*(*uint8)(unsafe.Add(a, uint64(x)+4)) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint64(x)+3)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint64(x)+2)) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint64(x)+1)) = uint8(iu)
	ahw = 5
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(ahw)
	ahx = 256
	*(*uint16)(unsafe.Add(a, uint64(x)+5)) = uint16(ahx)
	goto e
iY:
	ahy = 31
	*(*uint16)(unsafe.Add(a, uint64(x)+4)) = uint16(ahy)
	*(*uint8)(unsafe.Add(a, uint64(x)+3)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint64(x)+2)) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint64(x)+1)) = uint8(iu)
	ahz = 1
	*(*uint8)(unsafe.Add(a, uint64(x)+6)) = uint8(ahz)
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(base.B2i32(Pg == 0))
	goto e
iW:
	ahA = 31
	*(*uint16)(unsafe.Add(a, uint64(x)+4)) = uint16(ahA)
	*(*uint8)(unsafe.Add(a, uint64(x)+3)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint64(x)+2)) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint64(x)+1)) = uint8(iu)
	ahB = 2
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(ahB)
	ahC = 1
	*(*uint8)(unsafe.Add(a, uint64(x)+6)) = uint8(ahC)
	goto e
iL:
	ahD = 31
	*(*uint16)(unsafe.Add(a, uint64(x)+4)) = uint16(ahD)
	*(*int32)(unsafe.Add(a, uint64(x))) = 522125320
	ahE = 1
	*(*uint8)(unsafe.Add(a, uint64(x)+6)) = uint8(ahE)
	goto e
iM:
	ahF = 31
	*(*uint16)(unsafe.Add(a, uint64(x)+4)) = uint16(ahF)
	*(*int32)(unsafe.Add(a, uint64(x))) = 522125321
	ahG = 1
	*(*uint8)(unsafe.Add(a, uint64(x)+6)) = uint8(ahG)
	goto e
iN:
	*(*uint8)(unsafe.Add(a, uint64(x)+2)) = uint8(fJ)
	ahH = 775
	*(*uint16)(unsafe.Add(a, uint64(x))) = uint16(ahH)
	*(*int32)(unsafe.Add(a, uint64(x)+3)) = 16785183
	goto e
iO:
	ahI = 31
	*(*uint16)(unsafe.Add(a, uint64(x)+4)) = uint16(ahI)
	*(*uint8)(unsafe.Add(a, uint64(x)+3)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint64(x)+2)) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint64(x)+1)) = uint8(iu)
	ahJ = 0
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(ahJ)
	ahK = 1
	*(*uint8)(unsafe.Add(a, uint64(x)+6)) = uint8(ahK)
	goto e
iZ:
	Po = 0
	*(*int32)(unsafe.Add(a, uint64(x))) = Po
	*(*int32)(unsafe.Add(a, uint64(q+208))) = Po
	goto e
iP:
	Pl = int32(uint32(H)>>12) & 7
	if H&32768 != 0 {
		goto i0
	}
	Pm = Pl
i1:
	*(*uint8)(unsafe.Add(a, uint64(x)+5)) = uint8(Pm)
	*(*uint8)(unsafe.Add(a, uint64(x)+4)) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint64(x)+3)) = uint8(iv)
	*(*uint8)(unsafe.Add(a, uint64(x)+2)) = uint8(fJ)
	*(*uint8)(unsafe.Add(a, uint64(x)+1)) = uint8(iu)
	ahL = 4
	*(*uint8)(unsafe.Add(a, uint64(x))) = uint8(ahL)
	ahM = 1
	*(*uint8)(unsafe.Add(a, uint64(x)+6)) = uint8(ahM)
	goto e
i0:
	if Pl != 0 {
		goto iZ
	}
	Pm = 8
	goto i1
A:
	m.StepsLeft = d - 1
	Fn17999(m, q+264, H)
	a = m.M
	d = m.StepsLeft
	ahU = int32(*(*uint8)(unsafe.Add(a, uint64(q)+320)))
	if ahU != 0 {
		goto h
	}
	if H&2145443840 != 448806912 {
		cA = bT
		goto n
	}
	Ps = 3072
	if base.B2i32(H&Ps == Ps)^base.B2i32(H < 0) != 0 {
		cA = bT
		goto n
	}
	goto h
i2:
	if vO&223 == 0 {
		goto h
	}
	goto A
iQ:
	switch Pq - 57 {
	case 0, 2:
		goto i2
	default:
		goto h
	case 8:
	}
	if 3 < uint32(vO&255) {
		goto A
	}
	ahT = int32(*(*uint8)(unsafe.Add(a, uint64(q)+349)))
	if 3 <= uint32(ahT) {
		goto A
	}
	goto h
iR:
	if uint32(iw&255) <= 10 {
		goto i3
	}
	UJ = 0
i4:
	if UJ != base.I64_extend_i32_u(vO)&255 {
		goto A
	}
	if 2 <= uint32(Pr&255) {
		goto A
	}
	goto h
i3:
	if guarded && uint64(base.I64_extend_i32_u(iw)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(iw)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(iw)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aAX = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(iw)&255<<3)+uint64(_consts[31])))
	UJ = aAX
	goto i4
iH:
	if uint32(it&255) <= 10 {
		goto i5
	}
	UK = 0
i6:
	if UK != base.I64_extend_i32_u(Pt) {
		cA = bT
		goto n
	}
	goto iI
i5:
	if guarded && uint64(base.I64_extend_i32_u(it)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(it)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(it)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aAY = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(it)&255<<3)+uint64(_consts[31])))
	UK = aAY
	goto i6
aj:
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+73)) >= 1<<48 {
		panic(oob{})
	}
	ahY = int32(*(*uint8)(unsafe.Add(a, uint64(q)+72)))
	if ahY&1 != 0 {
		goto i7
	}
	Pw = 0
i8:
	If = bT | Pw
	UL = *(*int64)(unsafe.Add(a, uint64(Z)+8))
	if UL == 0 {
		goto ck
	}
	xb = *(*int64)(unsafe.Add(a, uint64(Z)))
	if guarded {
		if uint64(fV) >= m.MaxMem {
			panic(oob{})
		}
	}
	pV = fV
	UM = 0
	Ig = 0
i9:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(pV)|(m.MemSize.Load()-uint64(pV+4)) >= 1<<48 {
		panic(oob{})
	}
	xc = int64(*(*uint32)(unsafe.Add(a, uint64(pV))))
	if guarded && uint64(xb+674064+xc*56) >= m.MaxMem || !guarded && uint64(xb+674064+xc*56)|(m.MemSize.Load()-uint64(xb+674064+xc*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aA2 = *(*int64)(unsafe.Add(a, uint64(xb+674064+xc*56)))
	if xa != aA2 {
		goto ja
	}
	Px = int32(int64(int32(1)<<(uint(Ig)%32)) | int64(If))
	if oQ == 0 {
		vP = Px
		goto cl
	}
	fK = Px
	goto K
ej:
	Pv = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+72)) = uint8(Pv)
	aA1 = *(*int64)(unsafe.Add(a, uint64(iU)+24))
	w9 = w8
	xa = aA1
	oQ = Pv
	goto aj
ei:
	Pu = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+72)) = uint8(Pu)
	aA0 = *(*int64)(unsafe.Add(a, uint64(iU)+24))
	w9 = aA0
	xa = w8
	oQ = Pu
	goto aj
eh:
	ahX = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+72)) = uint8(ahX)
	w9 = 0
	xa = w8
	oQ = 1
	goto aj
ek:
	ahW = 1
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+72)) = uint8(ahW)
	goto en
el:
	ahV = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+72)) = uint8(ahV)
	aAZ = *(*int64)(unsafe.Add(a, uint64(iU)+24))
	w9 = 0
	xa = aAZ
	oQ = 1
	goto aj
i7:
	Pw = Pe
	goto i8
cl:
	UO = *(*int64)(unsafe.Add(a, uint64(Z)+8))
	if UO == 0 {
		fK = vP
		goto K
	}
	xd = *(*int64)(unsafe.Add(a, uint64(Z)))
	if guarded {
		if uint64(fV) >= m.MaxMem {
			panic(oob{})
		}
	}
	pW = fV
	UP = 0
	Ih = 0
jb:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(pW)|(m.MemSize.Load()-uint64(pW+4)) >= 1<<48 {
		panic(oob{})
	}
	xe = int64(*(*uint32)(unsafe.Add(a, uint64(pW))))
	if guarded && uint64(xd+674064+xe*56) >= m.MaxMem || !guarded && uint64(xd+674064+xe*56)|(m.MemSize.Load()-uint64(xd+674064+xe*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aA3 = *(*int64)(unsafe.Add(a, uint64(xd+674064+xe*56)))
	if w9 != aA3 {
		goto jc
	}
	fK = int32(int64(int32(1)<<(uint(Ih)%32)) | int64(vP))
	goto K
ck:
	if oQ != 0 {
		fK = If
		goto K
	}
	vP = If
	goto cl
ja:
	UN = UM + 1
	if UN != UL {
		pV = pV + 4
		UM = UN
		Ig = Ig + 1
		goto i9
	}
	goto ck
jc:
	UQ = UP + 1
	if UO != UQ {
		pW = pW + 4
		UP = UQ
		Ih = Ih + 1
		goto jb
	}
	fK = vP
	goto K
eo:
	Py = Pe
	goto ep
er:
	if guarded {
		if uint64(q+8) >= m.MaxMem {
			panic(oob{})
		}
	}
	fY = q + 8
	UV = UU
jd:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(fY)|(m.MemSize.Load()-uint64(fY+4)) >= 1<<48 {
		panic(oob{})
	}
	Pz = *(*int32)(unsafe.Add(a, uint64(fY)))
	if Pz&Ii != 0 {
		goto je
	}
jf:
	xg = fY + 4
	if !guarded && uint64(xg)|(m.MemSize.Load()-uint64(xg+4)) >= 1<<48 {
		panic(oob{})
	}
	PA = *(*int32)(unsafe.Add(a, uint64(xg)))
	if PA&Ii != 0 {
		goto jg
	}
jh:
	Jw = UV + 2
	if aa&-2 != Jw {
		fY = fY + 8
		UV = Jw
		goto jd
	}
	UW = Jw
	goto es
je:
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+4)) >= 1<<48 {
		panic(oob{})
	}
	ah1 = *(*int32)(unsafe.Add(a, uint64(bF)))
	*(*int32)(unsafe.Add(a, uint64(fY))) = ah1 | Pz
	goto jf
jg:
	if guarded && uint64(bF) >= m.MaxMem || !guarded && uint64(bF)|(m.MemSize.Load()-uint64(bF+4)) >= 1<<48 {
		panic(oob{})
	}
	ah2 = *(*int32)(unsafe.Add(a, uint64(bF)))
	*(*int32)(unsafe.Add(a, uint64(xg))) = ah2 | PA
	goto jh
ji:
	if guarded && uint64(iW+bG) >= m.MaxMem || !guarded && uint64(iW+bG)|(m.MemSize.Load()-uint64(iW+bG+1)) >= 1<<48 {
		panic(oob{})
	}
	PD = int32(*(*uint8)(unsafe.Add(a, uint64(iW+bG))))
	if guarded && uint64(bG+Q) >= m.MaxMem || !guarded && uint64(bG+Q)|(m.MemSize.Load()-uint64(bG+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bG+Q))) = uint8(PD)
	pZ = q + 80 + base.I64_extend_i32_u(PD)&255
	if guarded && uint64(pZ) >= m.MaxMem || !guarded && uint64(pZ)|(m.MemSize.Load()-uint64(pZ+1)) >= 1<<48 {
		panic(oob{})
	}
	PE = int32(*(*uint8)(unsafe.Add(a, uint64(pZ))))
	if guarded && uint64(eR+Q) >= m.MaxMem || !guarded && uint64(eR+Q)|(m.MemSize.Load()-uint64(eR+Q+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eR+Q))) = uint8(PE)
	ah7 = PE + 1
	*(*uint8)(unsafe.Add(a, uint64(pZ))) = uint8(ah7)
	vQ = du
	goto ew
eu:
	pY = q + 8
	if guarded && uint64(pY+Q<<2) >= m.MaxMem || !guarded && uint64(pY+Q<<2)|(m.MemSize.Load()-uint64(pY+Q<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	ah4 = *(*int32)(unsafe.Add(a, uint64(pY+Q<<2)))
	iV = pY
	iW = 0
	Ij = 0
jj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if int32(uint32(ah4)>>(uint(Ij)%32))&1 != 0 {
		goto jk
	}
jl:
	UY = iW + 1
	if Q != UY {
		iV = iV + 4
		iW = UY
		Ij = Ij + 1
		goto jj
	}
	goto ev
jk:
	if guarded && uint64(iV) >= m.MaxMem || !guarded && uint64(iV)|(m.MemSize.Load()-uint64(iV+4)) >= 1<<48 {
		panic(oob{})
	}
	ah5 = *(*int32)(unsafe.Add(a, uint64(iV)))
	if ah5&(int32(1)<<(uint(base.I32_wrap_i64(Q))%32)) != 0 {
		goto ji
	}
	goto jl
jm:
	xx = *(*int64)(unsafe.Add(a, uint64(c)))
	aiN = 126
	if guarded && uint64(xx+jd) >= m.MaxMem || !guarded && uint64(xx+jd)|(m.MemSize.Load()-uint64(xx+jd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xx+jd))) = uint8(aiN)
	Vn = *(*int64)(unsafe.Add(a, uint64(b)))
	je = Vn + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = je
	if 32766 < uint64(Vn) {
		p1 = je
		goto ae
	}
	xy = *(*int64)(unsafe.Add(a, uint64(c)))
	aiO = 1
	if guarded && uint64(xy+je) >= m.MaxMem || !guarded && uint64(xy+je)|(m.MemSize.Load()-uint64(xy+je+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xy+je))) = uint8(aiO)
	Vo = *(*int64)(unsafe.Add(a, uint64(b)))
	jf = Vo + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jf
	if 32766 < uint64(Vo) {
		xH = jf
		goto aE
	}
	xz = *(*int64)(unsafe.Add(a, uint64(c)))
	aiP = 126
	if guarded && uint64(xz+jf) >= m.MaxMem || !guarded && uint64(xz+jf)|(m.MemSize.Load()-uint64(xz+jf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xz+jf))) = uint8(aiP)
	Vp = *(*int64)(unsafe.Add(a, uint64(b)))
	jg = Vp + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jg
	if 32766 < uint64(Vp) {
		p2 = jg
		goto ad
	}
	xA = *(*int64)(unsafe.Add(a, uint64(c)))
	aiQ = 96
	if guarded && uint64(xA+jg) >= m.MaxMem || !guarded && uint64(xA+jg)|(m.MemSize.Load()-uint64(xA+jg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xA+jg))) = uint8(aiQ)
	Vq = *(*int64)(unsafe.Add(a, uint64(b)))
	jh = Vq + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jh
	if 32766 < uint64(Vq) {
		Jy = jh
		goto bT
	}
	xB = *(*int64)(unsafe.Add(a, uint64(c)))
	aiR = 3
	if guarded && uint64(xB+jh) >= m.MaxMem || !guarded && uint64(xB+jh)|(m.MemSize.Load()-uint64(xB+jh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xB+jh))) = uint8(aiR)
	Vr = *(*int64)(unsafe.Add(a, uint64(b)))
	ji = Vr + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ji
	if 32767 <= uint64(Vr) {
		Vx = ji
		goto hk
	}
	xC = *(*int64)(unsafe.Add(a, uint64(c)))
	aiS = 126
	if guarded && uint64(xC+ji) >= m.MaxMem || !guarded && uint64(xC+ji)|(m.MemSize.Load()-uint64(xC+ji+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xC+ji))) = uint8(aiS)
	Vs = *(*int64)(unsafe.Add(a, uint64(b)))
	jj = Vs + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jj
	if 32767 <= uint64(Vs) {
		Vy = jj
		goto hl
	}
	xD = *(*int64)(unsafe.Add(a, uint64(c)))
	aiT = 126
	if guarded && uint64(xD+jj) >= m.MaxMem || !guarded && uint64(xD+jj)|(m.MemSize.Load()-uint64(xD+jj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xD+jj))) = uint8(aiT)
	Vt = *(*int64)(unsafe.Add(a, uint64(b)))
	jk = Vt + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jk
	if 32767 <= uint64(Vt) {
		Vz = jk
		goto hm
	}
	xE = *(*int64)(unsafe.Add(a, uint64(c)))
	aiU = 126
	if guarded && uint64(xE+jk) >= m.MaxMem || !guarded && uint64(xE+jk)|(m.MemSize.Load()-uint64(xE+jk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xE+jk))) = uint8(aiU)
	Vu = *(*int64)(unsafe.Add(a, uint64(b)))
	jl = Vu + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jl
	if 32767 <= uint64(Vu) {
		VA = jl
		goto hn
	}
	xF = *(*int64)(unsafe.Add(a, uint64(c)))
	aiV = 1
	if guarded && uint64(xF+jl) >= m.MaxMem || !guarded && uint64(xF+jl)|(m.MemSize.Load()-uint64(xF+jl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xF+jl))) = uint8(aiV)
	Vv = *(*int64)(unsafe.Add(a, uint64(b)))
	jm = Vv + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jm
	if 32767 <= uint64(Vv) {
		goto jn
	}
	xG = *(*int64)(unsafe.Add(a, uint64(c)))
	aiX = 126
	if guarded && uint64(xG+jm) >= m.MaxMem || !guarded && uint64(xG+jm)|(m.MemSize.Load()-uint64(xG+jm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xG+jm))) = uint8(aiX)
	aA4 = *(*int64)(unsafe.Add(a, uint64(b)))
	Vw = aA4 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Vw
	eS = Vw
	goto bU
jo:
	xw = *(*int64)(unsafe.Add(a, uint64(c)))
	aiL = 126
	if guarded && uint64(xw+jc) >= m.MaxMem || !guarded && uint64(xw+jc)|(m.MemSize.Load()-uint64(xw+jc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xw+jc))) = uint8(aiL)
	Vl = *(*int64)(unsafe.Add(a, uint64(b)))
	jd = Vl + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jd
	if uint64(Vl) < 32767 {
		goto jm
	}
	Vm = jd
	goto hj
jp:
	xv = *(*int64)(unsafe.Add(a, uint64(c)))
	aiJ = 126
	if guarded && uint64(xv+jb) >= m.MaxMem || !guarded && uint64(xv+jb)|(m.MemSize.Load()-uint64(xv+jb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xv+jb))) = uint8(aiJ)
	Vj = *(*int64)(unsafe.Add(a, uint64(b)))
	jc = Vj + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jc
	if uint64(Vj) < 32767 {
		goto jo
	}
	Vk = jc
	goto hi
jq:
	xu = *(*int64)(unsafe.Add(a, uint64(c)))
	aiH = 126
	if guarded && uint64(xu+ja) >= m.MaxMem || !guarded && uint64(xu+ja)|(m.MemSize.Load()-uint64(xu+ja+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xu+ja))) = uint8(aiH)
	Vh = *(*int64)(unsafe.Add(a, uint64(b)))
	jb = Vh + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jb
	if uint64(Vh) < 32767 {
		goto jp
	}
	Vi = jb
	goto hh
jr:
	xt = *(*int64)(unsafe.Add(a, uint64(c)))
	aiF = 4
	if guarded && uint64(xt+i9) >= m.MaxMem || !guarded && uint64(xt+i9)|(m.MemSize.Load()-uint64(xt+i9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xt+i9))) = uint8(aiF)
	Vf = *(*int64)(unsafe.Add(a, uint64(b)))
	ja = Vf + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ja
	if uint64(Vf) < 32767 {
		goto jq
	}
	Vg = ja
	goto hg
js:
	xs = *(*int64)(unsafe.Add(a, uint64(c)))
	aiD = 96
	if guarded && uint64(xs+i8) >= m.MaxMem || !guarded && uint64(xs+i8)|(m.MemSize.Load()-uint64(xs+i8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xs+i8))) = uint8(aiD)
	Vd = *(*int64)(unsafe.Add(a, uint64(b)))
	i9 = Vd + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i9
	if uint64(Vd) < 32767 {
		goto jr
	}
	Ve = i9
	goto hf
hc:
	xr = *(*int64)(unsafe.Add(a, uint64(c)))
	aiB = 2
	if guarded && uint64(xr+i7) >= m.MaxMem || !guarded && uint64(xr+i7)|(m.MemSize.Load()-uint64(xr+i7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xr+i7))) = uint8(aiB)
	Vb = *(*int64)(unsafe.Add(a, uint64(b)))
	i8 = Vb + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = i8
	if uint64(Vb) < 32767 {
		goto js
	}
	Vc = i8
	goto he
hb:
	aiy = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiy)
	Va = i6
	goto hd
jn:
	aiW = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aiW)
	eS = jm
	goto bU
hv:
	xL = *(*int64)(unsafe.Add(a, uint64(c)))
	aja = 3
	if guarded && uint64(xL+jp) >= m.MaxMem || !guarded && uint64(xL+jp)|(m.MemSize.Load()-uint64(xL+jp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xL+jp))) = uint8(aja)
	VE = *(*int64)(unsafe.Add(a, uint64(b)))
	jq = VE + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jq
	if uint64(VE) <= 32766 {
		goto jt
	}
	VG = jq
ju:
	ajc = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajc)
	JA = VG
cm:
	ajf = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajf)
	VK = JA
jv:
	ajh = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajh)
	VM = VK
jw:
	ajj = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajj)
	VO = VM
jx:
	ajl = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajl)
	VQ = VO
jy:
	ajn = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajn)
	VS = VQ
jz:
	ajp = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajp)
	VU = VS
jA:
	ajr = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajr)
	VW = VU
jB:
	ajt = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajt)
	bb = VW
	goto aF
ho:
	PG = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(PG)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(PG)
	bb = jn
	goto aF
hp:
	PH = 14
	goto hq
hr:
	PI = 18
	goto hs
ht:
	PJ = 2
	goto hu
jC:
	xW = *(*int64)(unsafe.Add(a, uint64(c)))
	aju = 2
	if guarded && uint64(xW+jA) >= m.MaxMem || !guarded && uint64(xW+jA)|(m.MemSize.Load()-uint64(xW+jA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xW+jA))) = uint8(aju)
	aA5 = *(*int64)(unsafe.Add(a, uint64(b)))
	VX = aA5 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = VX
	bb = VX
	goto aF
jD:
	xV = *(*int64)(unsafe.Add(a, uint64(c)))
	ajs = 121
	if guarded && uint64(xV+jz) >= m.MaxMem || !guarded && uint64(xV+jz)|(m.MemSize.Load()-uint64(xV+jz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xV+jz))) = uint8(ajs)
	VV = *(*int64)(unsafe.Add(a, uint64(b)))
	jA = VV + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jA
	if uint64(VV) < 32767 {
		goto jC
	}
	VW = jA
	goto jB
jE:
	xU = *(*int64)(unsafe.Add(a, uint64(c)))
	ajq = 114
	if guarded && uint64(xU+jy) >= m.MaxMem || !guarded && uint64(xU+jy)|(m.MemSize.Load()-uint64(xU+jy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xU+jy))) = uint8(ajq)
	VT = *(*int64)(unsafe.Add(a, uint64(b)))
	jz = VT + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jz
	if uint64(VT) < 32767 {
		goto jD
	}
	VU = jz
	goto jA
jF:
	xT = *(*int64)(unsafe.Add(a, uint64(c)))
	ajo = 111
	if guarded && uint64(xT+jx) >= m.MaxMem || !guarded && uint64(xT+jx)|(m.MemSize.Load()-uint64(xT+jx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xT+jx))) = uint8(ajo)
	VR = *(*int64)(unsafe.Add(a, uint64(b)))
	jy = VR + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jy
	if uint64(VR) < 32767 {
		goto jE
	}
	VS = jy
	goto jz
jG:
	xS = *(*int64)(unsafe.Add(a, uint64(c)))
	ajm = 109
	if guarded && uint64(xS+jw) >= m.MaxMem || !guarded && uint64(xS+jw)|(m.MemSize.Load()-uint64(xS+jw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xS+jw))) = uint8(ajm)
	VP = *(*int64)(unsafe.Add(a, uint64(b)))
	jx = VP + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jx
	if uint64(VP) < 32767 {
		goto jF
	}
	VQ = jx
	goto jy
jH:
	xR = *(*int64)(unsafe.Add(a, uint64(c)))
	ajk = 101
	if guarded && uint64(xR+jv) >= m.MaxMem || !guarded && uint64(xR+jv)|(m.MemSize.Load()-uint64(xR+jv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xR+jv))) = uint8(ajk)
	VN = *(*int64)(unsafe.Add(a, uint64(b)))
	jw = VN + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jw
	if uint64(VN) < 32767 {
		goto jG
	}
	VO = jw
	goto jx
jI:
	xQ = *(*int64)(unsafe.Add(a, uint64(c)))
	aji = 109
	if guarded && uint64(xQ+ju) >= m.MaxMem || !guarded && uint64(xQ+ju)|(m.MemSize.Load()-uint64(xQ+ju+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xQ+ju))) = uint8(aji)
	VL = *(*int64)(unsafe.Add(a, uint64(b)))
	jv = VL + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jv
	if uint64(VL) < 32767 {
		goto jH
	}
	VM = jv
	goto jw
jJ:
	xP = *(*int64)(unsafe.Add(a, uint64(c)))
	ajg = 6
	if guarded && uint64(xP+jt) >= m.MaxMem || !guarded && uint64(xP+jt)|(m.MemSize.Load()-uint64(xP+jt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xP+jt))) = uint8(ajg)
	VJ = *(*int64)(unsafe.Add(a, uint64(b)))
	ju = VJ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ju
	if uint64(VJ) < 32767 {
		goto jI
	}
	VK = ju
	goto jv
jK:
	xN = *(*int64)(unsafe.Add(a, uint64(c)))
	ajd = 110
	if guarded && uint64(xN+jr) >= m.MaxMem || !guarded && uint64(xN+jr)|(m.MemSize.Load()-uint64(xN+jr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xN+jr))) = uint8(ajd)
	VH = *(*int64)(unsafe.Add(a, uint64(b)))
	js = VH + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = js
	if 32766 < uint64(VH) {
		JA = js
		goto cm
	}
	xO = *(*int64)(unsafe.Add(a, uint64(c)))
	aje = 118
	if guarded && uint64(xO+js) >= m.MaxMem || !guarded && uint64(xO+js)|(m.MemSize.Load()-uint64(xO+js+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xO+js))) = uint8(aje)
	VI = *(*int64)(unsafe.Add(a, uint64(b)))
	jt = VI + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jt
	if uint64(VI) < 32767 {
		goto jJ
	}
	JA = jt
	goto cm
jt:
	xM = *(*int64)(unsafe.Add(a, uint64(c)))
	ajb = 101
	if guarded && uint64(xM+jq) >= m.MaxMem || !guarded && uint64(xM+jq)|(m.MemSize.Load()-uint64(xM+jq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xM+jq))) = uint8(ajb)
	VF = *(*int64)(unsafe.Add(a, uint64(b)))
	jr = VF + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jr
	if uint64(VF) < 32767 {
		goto jK
	}
	VG = jr
	goto ju
jL:
	x3 = *(*int64)(unsafe.Add(a, uint64(c)))
	if PL != 0 {
		goto jM
	}
	PO = 16
jN:
	if guarded && uint64(x3+jE) >= m.MaxMem || !guarded && uint64(x3+jE)|(m.MemSize.Load()-uint64(x3+jE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x3+jE))) = uint8(PO)
	aA7 = *(*int64)(unsafe.Add(a, uint64(b)))
	JC = aA7 + 1
	goto hB
hw:
	if 32768 <= uint64(bb) {
		goto jO
	}
	xX = *(*int64)(unsafe.Add(a, uint64(c)))
	PL = PK & 1
	if PL != 0 {
		goto jP
	}
	PM = 7
jQ:
	if guarded && uint64(xX+bb) >= m.MaxMem || !guarded && uint64(xX+bb)|(m.MemSize.Load()-uint64(xX+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xX+bb))) = uint8(PM)
	VY = *(*int64)(unsafe.Add(a, uint64(b)))
	jB = VY + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jB
	if uint64(VY) <= 32766 {
		goto jR
	}
	V0 = jB
jS:
	ajy = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajy)
	JB = V0
cn:
	ajB = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajB)
	b4 = JB
	goto af
jO:
	ajw = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajw)
	b4 = bb
	goto af
jP:
	PM = 3
	goto jQ
jT:
	xZ = *(*int64)(unsafe.Add(a, uint64(c)))
	ajz = 128
	if guarded && uint64(xZ+jC) >= m.MaxMem || !guarded && uint64(xZ+jC)|(m.MemSize.Load()-uint64(xZ+jC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xZ+jC))) = uint8(ajz)
	V1 = *(*int64)(unsafe.Add(a, uint64(b)))
	jD = V1 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jD
	if 32766 < uint64(V1) {
		JB = jD
		goto cn
	}
	x0 = *(*int64)(unsafe.Add(a, uint64(c)))
	ajA = 128
	if guarded && uint64(x0+jD) >= m.MaxMem || !guarded && uint64(x0+jD)|(m.MemSize.Load()-uint64(x0+jD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x0+jD))) = uint8(ajA)
	V2 = *(*int64)(unsafe.Add(a, uint64(b)))
	jE = V2 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jE
	if uint64(V2) < 32767 {
		goto jL
	}
	JB = jE
	goto cn
jR:
	xY = *(*int64)(unsafe.Add(a, uint64(c)))
	ajx = 0
	if guarded && uint64(xY+jB) >= m.MaxMem || !guarded && uint64(xY+jB)|(m.MemSize.Load()-uint64(xY+jB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xY+jB))) = uint8(ajx)
	VZ = *(*int64)(unsafe.Add(a, uint64(b)))
	jC = VZ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jC
	if uint64(VZ) < 32767 {
		goto jT
	}
	V0 = jC
	goto jS
hx:
	ajC = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajC)
	b4 = bb
	goto af
hy:
	PN = 0
	goto hz
hA:
	ajD = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajD)
	b4 = jF
	goto af
jM:
	PO = 4
	goto jN
bW:
	if 32768 <= uint64(fZ) {
		yp = fZ
		goto b2
	}
	yi = *(*int64)(unsafe.Add(a, uint64(c)))
	aj3 = 3
	if guarded && uint64(yi+fZ) >= m.MaxMem || !guarded && uint64(yi+fZ)|(m.MemSize.Load()-uint64(yi+fZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yi+fZ))) = uint8(aj3)
	Wl = *(*int64)(unsafe.Add(a, uint64(b)))
	eT = Wl + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = eT
	if 32767 <= uint64(Wl) {
		goto jU
	}
	yj = *(*int64)(unsafe.Add(a, uint64(c)))
	aj4 = 128
	if guarded && uint64(yj+eT) >= m.MaxMem || !guarded && uint64(yj+eT)|(m.MemSize.Load()-uint64(yj+eT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yj+eT))) = uint8(aj4)
	Wm = *(*int64)(unsafe.Add(a, uint64(b)))
	jT = Wm + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jT
	if 32767 <= uint64(Wm) {
		goto jV
	}
	yk = *(*int64)(unsafe.Add(a, uint64(c)))
	aj6 = 128
	if guarded && uint64(yk+jT) >= m.MaxMem || !guarded && uint64(yk+jT)|(m.MemSize.Load()-uint64(yk+jT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yk+jT))) = uint8(aj6)
	Wn = *(*int64)(unsafe.Add(a, uint64(b)))
	jU = Wn + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jU
	if 32766 < uint64(Wn) {
		yn = jU
		goto aO
	}
	yl = *(*int64)(unsafe.Add(a, uint64(c)))
	aj7 = 128
	if guarded && uint64(yl+jU) >= m.MaxMem || !guarded && uint64(yl+jU)|(m.MemSize.Load()-uint64(yl+jU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yl+jU))) = uint8(aj7)
	Wo = *(*int64)(unsafe.Add(a, uint64(b)))
	jV = Wo + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jV
	if 32766 < uint64(Wo) {
		yn = jV
		goto aO
	}
	ym = *(*int64)(unsafe.Add(a, uint64(c)))
	aj8 = 128
	if guarded && uint64(ym+jV) >= m.MaxMem || !guarded && uint64(ym+jV)|(m.MemSize.Load()-uint64(ym+jV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ym+jV))) = uint8(aj8)
	Wp = *(*int64)(unsafe.Add(a, uint64(b)))
	jW = Wp + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jW
	if uint64(Wp) < 32767 {
		goto jW
	}
	yn = jW
aO:
	aj9 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aj9)
	cU = yn
	U = eT
	goto b3
jX:
	ye = *(*int64)(unsafe.Add(a, uint64(c)))
	ajX = 1
	if guarded && uint64(ye+jP) >= m.MaxMem || !guarded && uint64(ye+jP)|(m.MemSize.Load()-uint64(ye+jP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ye+jP))) = uint8(ajX)
	Wh = *(*int64)(unsafe.Add(a, uint64(b)))
	jQ = Wh + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jQ
	if 32766 < uint64(Wh) {
		JG = jQ
		goto bX
	}
	yf = *(*int64)(unsafe.Add(a, uint64(c)))
	ajY = 112
	if guarded && uint64(yf+jQ) >= m.MaxMem || !guarded && uint64(yf+jQ)|(m.MemSize.Load()-uint64(yf+jQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yf+jQ))) = uint8(ajY)
	Wi = *(*int64)(unsafe.Add(a, uint64(b)))
	jR = Wi + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jR
	if 32767 <= uint64(Wi) {
		JH = jR
		goto b1
	}
	yg = *(*int64)(unsafe.Add(a, uint64(r)+uint64(_consts[34])))
	ajZ = int32(*(*uint8)(unsafe.Add(a, uint64(r)+uint64(_consts[45]))))
	if ajZ != 0 {
		goto jY
	}
	PP = 4
jZ:
	if guarded && uint64(yg+jR) >= m.MaxMem || !guarded && uint64(yg+jR)|(m.MemSize.Load()-uint64(yg+jR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yg+jR))) = uint8(PP)
	Wj = *(*int64)(unsafe.Add(a, uint64(r)+uint64(_consts[33])))
	jS = Wj + 1
	*(*int64)(unsafe.Add(a, uint64(r)+uint64(_consts[33]))) = jS
	if 32766 < uint64(Wj) {
		JH = jS
		goto b1
	}
	yh = *(*int64)(unsafe.Add(a, uint64(c)))
	aj0 = 0
	if guarded && uint64(yh+jS) >= m.MaxMem || !guarded && uint64(yh+jS)|(m.MemSize.Load()-uint64(yh+jS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yh+jS))) = uint8(aj0)
	aA8 = *(*int64)(unsafe.Add(a, uint64(b)))
	Wk = aA8 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Wk
	fZ = Wk
	goto bW
j0:
	yd = *(*int64)(unsafe.Add(a, uint64(c)))
	ajV = 101
	if guarded && uint64(yd+jO) >= m.MaxMem || !guarded && uint64(yd+jO)|(m.MemSize.Load()-uint64(yd+jO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yd+jO))) = uint8(ajV)
	Wf = *(*int64)(unsafe.Add(a, uint64(b)))
	jP = Wf + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jP
	if uint64(Wf) < 32767 {
		goto jX
	}
	Wg = jP
	goto hG
j1:
	yc = *(*int64)(unsafe.Add(a, uint64(c)))
	ajT = 108
	if guarded && uint64(yc+jN) >= m.MaxMem || !guarded && uint64(yc+jN)|(m.MemSize.Load()-uint64(yc+jN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yc+jN))) = uint8(ajT)
	Wd = *(*int64)(unsafe.Add(a, uint64(b)))
	jO = Wd + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jO
	if uint64(Wd) < 32767 {
		goto j0
	}
	We = jO
	goto hF
j2:
	yb = *(*int64)(unsafe.Add(a, uint64(c)))
	ajR = 98
	if guarded && uint64(yb+jM) >= m.MaxMem || !guarded && uint64(yb+jM)|(m.MemSize.Load()-uint64(yb+jM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yb+jM))) = uint8(ajR)
	Wb = *(*int64)(unsafe.Add(a, uint64(b)))
	jN = Wb + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jN
	if uint64(Wb) < 32767 {
		goto j1
	}
	Wc = jN
	goto hE
j3:
	x9 = *(*int64)(unsafe.Add(a, uint64(c)))
	ajO = 116
	if guarded && uint64(x9+jK) >= m.MaxMem || !guarded && uint64(x9+jK)|(m.MemSize.Load()-uint64(x9+jK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x9+jK))) = uint8(ajO)
	V9 = *(*int64)(unsafe.Add(a, uint64(b)))
	jL = V9 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jL
	if 32766 < uint64(V9) {
		JF = jL
		goto b0
	}
	ya = *(*int64)(unsafe.Add(a, uint64(c)))
	ajP = 97
	if guarded && uint64(ya+jL) >= m.MaxMem || !guarded && uint64(ya+jL)|(m.MemSize.Load()-uint64(ya+jL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ya+jL))) = uint8(ajP)
	Wa = *(*int64)(unsafe.Add(a, uint64(b)))
	jM = Wa + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jM
	if uint64(Wa) < 32767 {
		goto j2
	}
	JF = jM
	goto b0
hD:
	x7 = *(*int64)(unsafe.Add(a, uint64(c)))
	ajL = 118
	if guarded && uint64(x7+jI) >= m.MaxMem || !guarded && uint64(x7+jI)|(m.MemSize.Load()-uint64(x7+jI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x7+jI))) = uint8(ajL)
	V7 = *(*int64)(unsafe.Add(a, uint64(b)))
	jJ = V7 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jJ
	if 32766 < uint64(V7) {
		JE = jJ
		goto bZ
	}
	x8 = *(*int64)(unsafe.Add(a, uint64(c)))
	ajM = 5
	if guarded && uint64(x8+jJ) >= m.MaxMem || !guarded && uint64(x8+jJ)|(m.MemSize.Load()-uint64(x8+jJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x8+jJ))) = uint8(ajM)
	V8 = *(*int64)(unsafe.Add(a, uint64(b)))
	jK = V8 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jK
	if uint64(V8) < 32767 {
		goto j3
	}
	JE = jK
	goto bZ
hC:
	ajH = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ajH)
	JD = jG
	goto bY
jY:
	PP = 0
	goto jZ
jU:
	yp = eT
	goto b2
jW:
	yo = *(*int64)(unsafe.Add(a, uint64(c)))
	aka = 0
	if guarded && uint64(yo+jW) >= m.MaxMem || !guarded && uint64(yo+jW)|(m.MemSize.Load()-uint64(yo+jW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yo+jW))) = uint8(aka)
	aA9 = *(*int64)(unsafe.Add(a, uint64(b)))
	Wq = aA9 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Wq
	cU = Wq
	U = eT
	goto b3
jV:
	aj5 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aj5)
	yn = jT
	goto aO
b4:
	akd = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akd)
	JJ = Wt
	goto hJ
hH:
	f0 = cU
	PQ = vR
	goto hI
hK:
	f1 = JJ
	Wu = (p3 + 1) & 510
j4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint64(f1) <= 32767 {
		goto j5
	}
	akf = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akf)
	f2 = f1
j6:
	if 32768 <= uint64(f2) {
		goto j7
	}
	yt = *(*int64)(unsafe.Add(a, uint64(c)))
	akh = 0
	if guarded && uint64(yt+f2) >= m.MaxMem || !guarded && uint64(yt+f2)|(m.MemSize.Load()-uint64(yt+f2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yt+f2))) = uint8(akh)
	aBd = *(*int64)(unsafe.Add(a, uint64(b)))
	Ww = aBd + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Ww
	JK = Ww
j8:
	Wx = Wu - 2
	if Wx != 0 {
		f1 = JK
		Wu = Wx
		goto j4
	}
	jX = JK
	goto hL
j5:
	ys = *(*int64)(unsafe.Add(a, uint64(c)))
	ake = 0
	if guarded && uint64(ys+f1) >= m.MaxMem || !guarded && uint64(ys+f1)|(m.MemSize.Load()-uint64(ys+f1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ys+f1))) = uint8(ake)
	aBc = *(*int64)(unsafe.Add(a, uint64(b)))
	Wv = aBc + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Wv
	f2 = Wv
	goto j6
j7:
	akg = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akg)
	JK = f2
	goto j8
hM:
	aki = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aki)
	goto b5
hN:
	yv = *(*int64)(unsafe.Add(a, uint64(c)))
	oR = base.I32_wrap_i64(Wy-U) - 5
	vS = 128
	akl = oR | vS
	if guarded && uint64(yv+U) >= m.MaxMem || !guarded && uint64(yv+U)|(m.MemSize.Load()-uint64(yv+U+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yv+U))) = uint8(akl)
	yw = *(*int64)(unsafe.Add(a, uint64(c)))
	akm = int32(uint32(oR)>>7) | vS
	if guarded && uint64(yw+U+1) >= m.MaxMem || !guarded && uint64(yw+U+1)|(m.MemSize.Load()-uint64(yw+U+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yw+U+1))) = uint8(akm)
	yx = *(*int64)(unsafe.Add(a, uint64(c)))
	akn = int32(uint32(oR)>>14) | vS
	if guarded && uint64(yx+U+2) >= m.MaxMem || !guarded && uint64(yx+U+2)|(m.MemSize.Load()-uint64(yx+U+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yx+U+2))) = uint8(akn)
	yy = *(*int64)(unsafe.Add(a, uint64(c)))
	ako = int32(uint32(oR)>>21) | vS
	if guarded && uint64(yy+U+3) >= m.MaxMem || !guarded && uint64(yy+U+3)|(m.MemSize.Load()-uint64(yy+U+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yy+U+3))) = uint8(ako)
	yz = *(*int64)(unsafe.Add(a, uint64(c)))
	akp = int32(uint32(oR) >> 28)
	if guarded && uint64(yz+U+4) >= m.MaxMem || !guarded && uint64(yz+U+4)|(m.MemSize.Load()-uint64(yz+U+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yz+U+4))) = uint8(akp)
	aBf = *(*int64)(unsafe.Add(a, uint64(b)))
	eU = aBf
	goto hO
j9:
	yX = *(*int64)(unsafe.Add(a, uint64(c)))
	akT = 0
	if guarded && uint64(yX+kg) >= m.MaxMem || !guarded && uint64(yX+kg)|(m.MemSize.Load()-uint64(yX+kg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yX+kg))) = uint8(akT)
	aBh = *(*int64)(unsafe.Add(a, uint64(b)))
	WT = aBh + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = WT
	cV = WT
	V = eV
	goto b7
hR:
	yT = *(*int64)(unsafe.Add(a, uint64(c)))
	akP = 128
	if guarded && uint64(yT+kc) >= m.MaxMem || !guarded && uint64(yT+kc)|(m.MemSize.Load()-uint64(yT+kc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yT+kc))) = uint8(akP)
	WQ = *(*int64)(unsafe.Add(a, uint64(b)))
	ke = WQ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ke
	if 32766 < uint64(WQ) {
		yW = ke
		goto aG
	}
	yU = *(*int64)(unsafe.Add(a, uint64(c)))
	akQ = 128
	if guarded && uint64(yU+ke) >= m.MaxMem || !guarded && uint64(yU+ke)|(m.MemSize.Load()-uint64(yU+ke+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yU+ke))) = uint8(akQ)
	WR = *(*int64)(unsafe.Add(a, uint64(b)))
	kf = WR + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kf
	if 32766 < uint64(WR) {
		yW = kf
		goto aG
	}
	yV = *(*int64)(unsafe.Add(a, uint64(c)))
	akR = 128
	if guarded && uint64(yV+kf) >= m.MaxMem || !guarded && uint64(yV+kf)|(m.MemSize.Load()-uint64(yV+kf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yV+kf))) = uint8(akR)
	WS = *(*int64)(unsafe.Add(a, uint64(b)))
	kg = WS + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kg
	if uint64(WS) < 32767 {
		goto j9
	}
	yW = kg
	goto aG
b6:
	akO = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akO)
	cV = JL
	V = JL
	goto b7
ag:
	akN = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akN)
	JL = yS
	goto b6
F:
	akM = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akM)
	yS = kd
	goto ag
O:
	akL = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akL)
	kd = p4
	goto F
ah:
	akK = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(akK)
	p4 = yR
	goto O
hP:
	if 32767 < uint64(eU) {
		kd = eU
		goto F
	}
	yA = *(*int64)(unsafe.Add(a, uint64(c)))
	akr = 6
	if guarded && uint64(yA+eU) >= m.MaxMem || !guarded && uint64(yA+eU)|(m.MemSize.Load()-uint64(yA+eU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yA+eU))) = uint8(akr)
	Wz = *(*int64)(unsafe.Add(a, uint64(b)))
	jY = Wz + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jY
	if 32767 <= uint64(Wz) {
		goto ka
	}
	yB = *(*int64)(unsafe.Add(a, uint64(c)))
	akt = 6
	if guarded && uint64(yB+jY) >= m.MaxMem || !guarded && uint64(yB+jY)|(m.MemSize.Load()-uint64(yB+jY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yB+jY))) = uint8(akt)
	WA = *(*int64)(unsafe.Add(a, uint64(b)))
	jZ = WA + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = jZ
	if 32766 < uint64(WA) {
		yR = jZ
		goto ah
	}
	yC = *(*int64)(unsafe.Add(a, uint64(c)))
	aku = 1
	if guarded && uint64(yC+jZ) >= m.MaxMem || !guarded && uint64(yC+jZ)|(m.MemSize.Load()-uint64(yC+jZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yC+jZ))) = uint8(aku)
	WB = *(*int64)(unsafe.Add(a, uint64(b)))
	j0 = WB + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j0
	if 32766 < uint64(WB) {
		yR = j0
		goto ah
	}
	yD = *(*int64)(unsafe.Add(a, uint64(c)))
	akv = 127
	if guarded && uint64(yD+j0) >= m.MaxMem || !guarded && uint64(yD+j0)|(m.MemSize.Load()-uint64(yD+j0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yD+j0))) = uint8(akv)
	WC = *(*int64)(unsafe.Add(a, uint64(b)))
	j1 = WC + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j1
	if 32766 < uint64(WC) {
		p4 = j1
		goto O
	}
	yE = *(*int64)(unsafe.Add(a, uint64(c)))
	akw = 1
	if guarded && uint64(yE+j1) >= m.MaxMem || !guarded && uint64(yE+j1)|(m.MemSize.Load()-uint64(yE+j1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yE+j1))) = uint8(akw)
	WD = *(*int64)(unsafe.Add(a, uint64(b)))
	j2 = WD + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j2
	if 32766 < uint64(WD) {
		p4 = j2
		goto O
	}
	yF = *(*int64)(unsafe.Add(a, uint64(c)))
	akx = 65
	if guarded && uint64(yF+j2) >= m.MaxMem || !guarded && uint64(yF+j2)|(m.MemSize.Load()-uint64(yF+j2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yF+j2))) = uint8(akx)
	WE = *(*int64)(unsafe.Add(a, uint64(b)))
	j3 = WE + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j3
	if 32766 < uint64(WE) {
		kd = j3
		goto F
	}
	yG = *(*int64)(unsafe.Add(a, uint64(c)))
	aky = 0
	if guarded && uint64(yG+j3) >= m.MaxMem || !guarded && uint64(yG+j3)|(m.MemSize.Load()-uint64(yG+j3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yG+j3))) = uint8(aky)
	WF = *(*int64)(unsafe.Add(a, uint64(b)))
	j4 = WF + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = j4
	if 32766 < uint64(WF) {
		kd = j4
		goto F
	}
	yH = *(*int64)(unsafe.Add(a, uint64(c)))
	akz = 11
	if guarded && uint64(yH+j4) >= m.MaxMem || !guarded && uint64(yH+j4)|(m.MemSize.Load()-uint64(yH+j4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yH+j4))) = uint8(akz)
	aBg = *(*int64)(unsafe.Add(a, uint64(b)))
	WG = aBg + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = WG
	f3 = WG
	goto hQ
ka:
	aks = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aks)
	yR = jY
	goto ah
G:
	ak2 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ak2)
	f5 = km
	X = kn
	goto hV
b9:
	ak1 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ak1)
	km = W2
	kn = W3
	goto G
b8:
	W2 = JM
	W3 = JM
	goto b9
hS:
	if 32768 <= uint64(cV) {
		JM = cV
		goto b8
	}
	yY = *(*int64)(unsafe.Add(a, uint64(c)))
	akU = vR | 128
	if guarded && uint64(yY+cV) >= m.MaxMem || !guarded && uint64(yY+cV)|(m.MemSize.Load()-uint64(yY+cV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yY+cV))) = uint8(akU)
	aBi = *(*int64)(unsafe.Add(a, uint64(b)))
	WU = aBi + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = WU
	f4 = WU
	PR = base.I32_wrap_i64(int64(uint64(JI) >> 7))
	goto hT
hU:
	km = br
	kn = br
	goto G
hW:
	*(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[56]))) = 1
	goto hX
kb:
	y7 = *(*int64)(unsafe.Add(a, uint64(c)))
	ak6 = 1
	if guarded && uint64(y7+ko) >= m.MaxMem || !guarded && uint64(y7+ko)|(m.MemSize.Load()-uint64(y7+ko+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y7+ko))) = uint8(ak6)
	W6 = *(*int64)(unsafe.Add(a, uint64(b)))
	kp = W6 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kp
	if 32766 < uint64(W6) {
		zb = kp
		goto aH
	}
	y8 = *(*int64)(unsafe.Add(a, uint64(c)))
	ak7 = 80
	if guarded && uint64(y8+kp) >= m.MaxMem || !guarded && uint64(y8+kp)|(m.MemSize.Load()-uint64(y8+kp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y8+kp))) = uint8(ak7)
	W7 = *(*int64)(unsafe.Add(a, uint64(b)))
	kq = W7 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kq
	if 32766 < uint64(W7) {
		zb = kq
		goto aH
	}
	y9 = *(*int64)(unsafe.Add(a, uint64(c)))
	ak8 = 4
	if guarded && uint64(y9+kq) >= m.MaxMem || !guarded && uint64(y9+kq)|(m.MemSize.Load()-uint64(y9+kq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y9+kq))) = uint8(ak8)
	W8 = *(*int64)(unsafe.Add(a, uint64(b)))
	kr = W8 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kr
	if 32766 < uint64(W8) {
		zb = kr
		goto aH
	}
	za = *(*int64)(unsafe.Add(a, uint64(c)))
	ak9 = 64
	if guarded && uint64(za+kr) >= m.MaxMem || !guarded && uint64(za+kr)|(m.MemSize.Load()-uint64(za+kr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(za+kr))) = uint8(ak9)
	aBk = *(*int64)(unsafe.Add(a, uint64(b)))
	W9 = aBk + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = W9
	JN = W9
	goto h0
hY:
	y6 = *(*int64)(unsafe.Add(a, uint64(c)))
	ak4 = 32
	if guarded && uint64(y6+f5) >= m.MaxMem || !guarded && uint64(y6+f5)|(m.MemSize.Load()-uint64(y6+f5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y6+f5))) = uint8(ak4)
	W4 = *(*int64)(unsafe.Add(a, uint64(b)))
	ko = W4 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ko
	if uint64(W4) < 32767 {
		goto kb
	}
	W5 = ko
	goto hZ
h1:
	f6 = JN
	zc = 0
kc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if 32768 <= uint64(f6) {
		kz = f6
		goto P
	}
	zd = *(*int64)(unsafe.Add(a, uint64(c)))
	alc = 66
	if guarded && uint64(zd+f6) >= m.MaxMem || !guarded && uint64(zd+f6)|(m.MemSize.Load()-uint64(zd+f6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zd+f6))) = uint8(alc)
	Xa = *(*int64)(unsafe.Add(a, uint64(b)))
	ks = Xa + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ks
	if 32767 <= uint64(Xa) {
		goto kd
	}
	ze = *(*int64)(unsafe.Add(a, uint64(c)))
	ald = 0
	if guarded && uint64(ze+ks) >= m.MaxMem || !guarded && uint64(ze+ks)|(m.MemSize.Load()-uint64(ze+ks+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ze+ks))) = uint8(ald)
	Xb = *(*int64)(unsafe.Add(a, uint64(b)))
	kt = Xb + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kt
	if uint64(Xb) <= 32766 {
		goto ke
	}
	Xd = kt
kf:
	PS = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(PS)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(PS)
	kz = Xd
P:
	alk = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alk)
	Xn = kz
	Xo = zc + 1
kg:
	aln = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aln)
	eW = Xn
	p5 = Xo
kh:
	PT = base.I32_wrap_i64(p5)
	if 127 <= uint64(zc) {
		goto ki
	}
	f7 = eW
	PU = PT
kj:
	if 32768 <= uint64(f7) {
		JO = f7
		goto aP
	}
	zn = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(zn+f7) >= m.MaxMem || !guarded && uint64(zn+f7)|(m.MemSize.Load()-uint64(zn+f7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zn+f7))) = uint8(PU)
	Xq = *(*int64)(unsafe.Add(a, uint64(b)))
	kB = Xq + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kB
	if 32766 < uint64(Xq) {
		JO = kB
		goto aP
	}
	zo = *(*int64)(unsafe.Add(a, uint64(c)))
	alp = 26
	if guarded && uint64(zo+kB) >= m.MaxMem || !guarded && uint64(zo+kB)|(m.MemSize.Load()-uint64(zo+kB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zo+kB))) = uint8(alp)
	aBn = *(*int64)(unsafe.Add(a, uint64(b)))
	Xr = aBn + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Xr
	JP = Xr
kk:
	if p5 != p3 {
		f6 = JP
		zc = p5
		goto kc
	}
	f8 = JP
	goto h2
kl:
	zk = *(*int64)(unsafe.Add(a, uint64(c)))
	all = 0
	if guarded && uint64(zk+ky) >= m.MaxMem || !guarded && uint64(zk+ky)|(m.MemSize.Load()-uint64(zk+ky+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zk+ky))) = uint8(all)
	Xj = *(*int64)(unsafe.Add(a, uint64(b)))
	Xk = 1
	kA = Xj + Xk
	*(*int64)(unsafe.Add(a, uint64(b))) = kA
	Xl = zc + Xk
	if 32766 < uint64(Xj) {
		Xn = kA
		Xo = Xl
		goto kg
	}
	zl = *(*int64)(unsafe.Add(a, uint64(c)))
	alm = 16
	if guarded && uint64(zl+kA) >= m.MaxMem || !guarded && uint64(zl+kA)|(m.MemSize.Load()-uint64(zl+kA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zl+kA))) = uint8(alm)
	aBl = *(*int64)(unsafe.Add(a, uint64(b)))
	Xm = aBl + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Xm
	eW = Xm
	p5 = Xl
	goto kh
kd:
	Il = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Il)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Il)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Il)
	kz = ks
	goto P
km:
	zg = *(*int64)(unsafe.Add(a, uint64(c)))
	alf = 0
	if guarded && uint64(zg+ku) >= m.MaxMem || !guarded && uint64(zg+ku)|(m.MemSize.Load()-uint64(zg+ku+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zg+ku))) = uint8(alf)
	Xe = *(*int64)(unsafe.Add(a, uint64(b)))
	kv = Xe + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kv
	if uint64(Xe) <= 32766 {
		goto kn
	}
	Xg = kv
ko:
	alh = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alh)
	kz = Xg
	goto P
ke:
	zf = *(*int64)(unsafe.Add(a, uint64(c)))
	ale = 66
	if guarded && uint64(zf+kt) >= m.MaxMem || !guarded && uint64(zf+kt)|(m.MemSize.Load()-uint64(zf+kt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zf+kt))) = uint8(ale)
	Xc = *(*int64)(unsafe.Add(a, uint64(b)))
	ku = Xc + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ku
	if uint64(Xc) < 32767 {
		goto km
	}
	Xd = ku
	goto kf
kp:
	zi = *(*int64)(unsafe.Add(a, uint64(c)))
	ali = 0
	if guarded && uint64(zi+kw) >= m.MaxMem || !guarded && uint64(zi+kw)|(m.MemSize.Load()-uint64(zi+kw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zi+kw))) = uint8(ali)
	Xh = *(*int64)(unsafe.Add(a, uint64(b)))
	kx = Xh + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kx
	if 32766 < uint64(Xh) {
		kz = kx
		goto P
	}
	zj = *(*int64)(unsafe.Add(a, uint64(c)))
	alj = 66
	if guarded && uint64(zj+kx) >= m.MaxMem || !guarded && uint64(zj+kx)|(m.MemSize.Load()-uint64(zj+kx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zj+kx))) = uint8(alj)
	Xi = *(*int64)(unsafe.Add(a, uint64(b)))
	ky = Xi + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ky
	if uint64(Xi) < 32767 {
		goto kl
	}
	kz = ky
	goto P
kn:
	zh = *(*int64)(unsafe.Add(a, uint64(c)))
	alg = 66
	if guarded && uint64(zh+kv) >= m.MaxMem || !guarded && uint64(zh+kv)|(m.MemSize.Load()-uint64(zh+kv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zh+kv))) = uint8(alg)
	Xf = *(*int64)(unsafe.Add(a, uint64(b)))
	kw = Xf + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kw
	if uint64(Xf) < 32767 {
		goto kp
	}
	Xg = kw
	goto ko
aP:
	alq = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alq)
	JP = JO
	goto kk
ki:
	if 32768 <= uint64(eW) {
		JO = eW
		goto aP
	}
	zm = *(*int64)(unsafe.Add(a, uint64(c)))
	alo = PT | 128
	if guarded && uint64(zm+eW) >= m.MaxMem || !guarded && uint64(zm+eW)|(m.MemSize.Load()-uint64(zm+eW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zm+eW))) = uint8(alo)
	aBm = *(*int64)(unsafe.Add(a, uint64(b)))
	Xp = aBm + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Xp
	f7 = Xp
	PU = base.I32_wrap_i64(int64(uint64(p5) >> 7))
	goto kj
kq:
	zq = *(*int64)(unsafe.Add(a, uint64(c)))
	alt = 0
	if guarded && uint64(zq+kC) >= m.MaxMem || !guarded && uint64(zq+kC)|(m.MemSize.Load()-uint64(zq+kC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zq+kC))) = uint8(alt)
	Xu = *(*int64)(unsafe.Add(a, uint64(b)))
	kD = Xu + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kD
	if 32766 < uint64(Xu) {
		JQ = kD
		goto ca
	}
	zr = *(*int64)(unsafe.Add(a, uint64(c)))
	alu = 15
	if guarded && uint64(zr+kD) >= m.MaxMem || !guarded && uint64(zr+kD)|(m.MemSize.Load()-uint64(zr+kD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zr+kD))) = uint8(alu)
	Xv = *(*int64)(unsafe.Add(a, uint64(b)))
	kE = Xv + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kE
	if 32766 < uint64(Xv) {
		JQ = kE
		goto ca
	}
	zs = *(*int64)(unsafe.Add(a, uint64(c)))
	alv = 11
	if guarded && uint64(zs+kE) >= m.MaxMem || !guarded && uint64(zs+kE)|(m.MemSize.Load()-uint64(zs+kE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zs+kE))) = uint8(alv)
	aBo = *(*int64)(unsafe.Add(a, uint64(b)))
	Xw = aBo + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Xw
	eX = Xw
	goto h5
h3:
	zp = *(*int64)(unsafe.Add(a, uint64(c)))
	alr = 66
	if guarded && uint64(zp+f8) >= m.MaxMem || !guarded && uint64(zp+f8)|(m.MemSize.Load()-uint64(zp+f8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zp+f8))) = uint8(alr)
	Xs = *(*int64)(unsafe.Add(a, uint64(b)))
	kC = Xs + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kC
	if uint64(Xs) < 32767 {
		goto kq
	}
	Xt = kC
	goto h4
h7:
	zv = *(*int64)(unsafe.Add(a, uint64(c)))
	alD = 36
	if guarded && uint64(zv+kG) >= m.MaxMem || !guarded && uint64(zv+kG)|(m.MemSize.Load()-uint64(zv+kG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zv+kG))) = uint8(alD)
	Xz = *(*int64)(unsafe.Add(a, uint64(b)))
	kH = Xz + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kH
	if 32767 <= uint64(Xz) {
		goto kr
	}
	zw = *(*int64)(unsafe.Add(a, uint64(c)))
	alF = 0
	if guarded && uint64(zw+kH) >= m.MaxMem || !guarded && uint64(zw+kH)|(m.MemSize.Load()-uint64(zw+kH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zw+kH))) = uint8(alF)
	aBp = *(*int64)(unsafe.Add(a, uint64(b)))
	XA = aBp + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = XA
	p6 = XA
	goto aI
h6:
	alz = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alz)
	JR = eX
	goto cb
kr:
	alE = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alE)
	p6 = kH
	goto aI
h8:
	f9 = p6
	XB = aa
ks:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if 32767 < uint64(f9) {
		XE = f9
		goto co
	}
	zx = *(*int64)(unsafe.Add(a, uint64(c)))
	alG = 2
	if guarded && uint64(zx+f9) >= m.MaxMem || !guarded && uint64(zx+f9)|(m.MemSize.Load()-uint64(zx+f9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zx+f9))) = uint8(alG)
	XC = *(*int64)(unsafe.Add(a, uint64(b)))
	kI = XC + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kI
	if 32766 < uint64(XC) {
		XE = kI
		goto co
	}
	zy = *(*int64)(unsafe.Add(a, uint64(c)))
	alH = 64
	if guarded && uint64(zy+kI) >= m.MaxMem || !guarded && uint64(zy+kI)|(m.MemSize.Load()-uint64(zy+kI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zy+kI))) = uint8(alH)
	aBq = *(*int64)(unsafe.Add(a, uint64(b)))
	XD = aBq + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = XD
	JS = XD
kt:
	alJ = *(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[42]))) = alJ + 1
	XF = XB - 1
	if XF != 0 {
		f9 = JS
		XB = XF
		goto ks
	}
	ga = JS
	goto h9
co:
	alI = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alI)
	JS = XE
	goto kt
ia:
	*(*int32)(unsafe.Add(a, uint64(r)+uint64(_consts[56]))) = 1
	goto ib
cc:
	alN = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(alN)
	eY = XI
	goto ic
ig:
	zG = *(*int64)(unsafe.Add(a, uint64(c)))
	alU = 224
	if guarded && uint64(zG+kM) >= m.MaxMem || !guarded && uint64(zG+kM)|(m.MemSize.Load()-uint64(zG+kM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zG+kM))) = uint8(alU)
	XN = *(*int64)(unsafe.Add(a, uint64(b)))
	kN = XN + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kN
	if 32766 < uint64(XN) {
		zJ = kN
		goto aK
	}
	zH = *(*int64)(unsafe.Add(a, uint64(c)))
	alV = 182
	if guarded && uint64(zH+kN) >= m.MaxMem || !guarded && uint64(zH+kN)|(m.MemSize.Load()-uint64(zH+kN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zH+kN))) = uint8(alV)
	XO = *(*int64)(unsafe.Add(a, uint64(b)))
	kO = XO + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kO
	if 32767 <= uint64(XO) {
		zJ = kO
		goto aK
	}
	zI = *(*int64)(unsafe.Add(a, uint64(c)))
	alW = 4
	if guarded && uint64(zI+kO) >= m.MaxMem || !guarded && uint64(zI+kO)|(m.MemSize.Load()-uint64(zI+kO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zI+kO))) = uint8(alW)
	aBt = *(*int64)(unsafe.Add(a, uint64(b)))
	XP = aBt + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = XP
	gc = XP
	goto ih
id:
	if 32767 < uint64(eY) {
		zF = eY
		goto aJ
	}
	zB = *(*int64)(unsafe.Add(a, uint64(c)))
	alP = 167
	if guarded && uint64(zB+eY) >= m.MaxMem || !guarded && uint64(zB+eY)|(m.MemSize.Load()-uint64(zB+eY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zB+eY))) = uint8(alP)
	aBs = *(*int64)(unsafe.Add(a, uint64(b)))
	XJ = aBs + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = XJ
	gb = XJ
	goto ie
ce:
	amh = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amh)
	goto ik
cd:
	amg = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amg)
	goto ce
aN:
	amf = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amf)
	goto cd
aM:
	ame = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ame)
	goto aN
aL:
	amd = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amd)
	goto aM
ai:
	amc = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amc)
	goto aL
ku:
	amb = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amb)
	goto ai
ii:
	if 32767 < uint64(gc) {
		goto ku
	}
	zK = *(*int64)(unsafe.Add(a, uint64(c)))
	alZ = 167
	if guarded && uint64(zK+gc) >= m.MaxMem || !guarded && uint64(zK+gc)|(m.MemSize.Load()-uint64(zK+gc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zK+gc))) = uint8(alZ)
	aBu = *(*int64)(unsafe.Add(a, uint64(b)))
	XQ = aBu + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = XQ
	kP = XQ
	goto ij
cf:
	amk = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amk)
	JV = X4
	goto in
il:
	if 32767 < uint64(zW) {
		X4 = zW
		goto cf
	}
	JT = aa
	gd = zW
	PW = PV
kv:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint64(gd) <= 32767 {
		goto kw
	}
	amj = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amj)
	JU = gd
kx:
	X2 = int64(uint64(JT) >> 7)
	PX = base.I32_wrap_i64(X2)
	if base.B2i32(uint64(JT) < 16384) == 0 {
		JT = X2
		gd = JU
		PW = PX
		goto kv
	}
	ge = JU
	PY = PX
	goto im
kw:
	zX = *(*int64)(unsafe.Add(a, uint64(c)))
	ami = PW | 128
	if guarded && uint64(zX+gd) >= m.MaxMem || !guarded && uint64(zX+gd)|(m.MemSize.Load()-uint64(zX+gd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zX+gd))) = uint8(ami)
	aBw = *(*int64)(unsafe.Add(a, uint64(b)))
	X1 = aBw + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = X1
	JU = X1
	goto kx
ch:
	amq = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amq)
	p = r
	J0 = cQ
	J1 = dB
	Im = do
	In = dr
	J2 = dC
	J3 = pT
	J4 = Yf
	J5 = dD
	J6 = iT
	J7 = z
	J8 = dE
	n = q
	ag = Z
	J9 = cS
	Ka = F
	Kb = dF
	Kc = fU
	Kd = dG
	Ke = dH
	Kf = eP
	Kg = bk
	Kh = b2
	Ki = dI
	Kj = dJ
	Kk = dK
	Kl = dL
	Km = dM
	Kn = dN
	Ko = b3
	Kp = dO
	Kq = dP
	Kr = dQ
	Ks = dR
	Kt = dS
	Ku = dT
	Kv = dU
	Kw = dV
	Kx = dW
	Ky = dX
	Kz = dY
	KA = dZ
	KB = d0
	KC = d1
	KD = d2
	KE = d3
	KF = d4
	KG = d5
	KH = d6
	KI = d7
	KJ = d8
	KK = d9
	KL = ea
	KM = eb
	KN = ec
	KO = ed
	KP = ee
	KQ = ef
	KR = eg
	KS = eh
	KT = ei
	KU = ej
	KV = ek
	KW = el
	KX = em
	KY = en
	KZ = eo
	K0 = ep
	K1 = eq
	K2 = er
	K3 = es
	K4 = et
	K5 = eu
	K6 = ev
	K7 = ew
	K8 = ex
	K9 = ey
	La = ez
	Lb = eA
	Lc = eB
	Ld = eC
	Io = cz
	Ip = vL
	Iq = ds
	goto iy
io:
	Yb = -1
	z2 = JV
	P4 = 255
	goto iu
cg:
	amn = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amn)
	z1 = X8
	goto is
iq:
	if 32767 < uint64(qh) {
		X8 = qh
		goto cg
	}
	JW = qi
	gf = qh
	P0 = PZ
ky:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint64(gf) <= 32767 {
		goto kz
	}
	amm = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amm)
	JX = gf
kA:
	X6 = int64(uint64(JW) >> 7)
	P1 = base.I32_wrap_i64(X6)
	if base.B2i32(uint64(JW) < 16384) == 0 {
		JW = X6
		gf = JX
		P0 = P1
		goto ky
	}
	gg = JX
	P2 = P1
	goto ir
kz:
	zZ = *(*int64)(unsafe.Add(a, uint64(c)))
	aml = P0 | 128
	if guarded && uint64(zZ+gf) >= m.MaxMem || !guarded && uint64(zZ+gf)|(m.MemSize.Load()-uint64(zZ+gf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zZ+gf))) = uint8(aml)
	aBy = *(*int64)(unsafe.Add(a, uint64(b)))
	X5 = aBy + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = X5
	JX = X5
	goto kA
iw:
	z3 = *(*int64)(unsafe.Add(a, uint64(c)))
	amo = P5 | 128
	if guarded && uint64(z3+gh) >= m.MaxMem || !guarded && uint64(z3+gh)|(m.MemSize.Load()-uint64(z3+gh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z3+gh))) = uint8(amo)
	aBA = *(*int64)(unsafe.Add(a, uint64(b)))
	Yc = aBA + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Yc
	JZ = Yc
	goto ix
iz:
	eZ = ag + 232
	e0 = ag + 248
	gj = J4
	aL = 0
kB:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if 32768 <= uint64(gj) {
		goto kC
	}
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[33]))) >= 1<<48 {
		panic(oob{})
	}
	z5 = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[34])))
	amt = 11
	if guarded && uint64(z5+gj) >= m.MaxMem || !guarded && uint64(z5+gj)|(m.MemSize.Load()-uint64(z5+gj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z5+gj))) = uint8(amt)
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[57]))) >= 1<<48 {
		panic(oob{})
	}
	Yg = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33])))
	kQ = Yg + 1
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33]))) = kQ
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[56]))) >= 1<<48 {
		panic(oob{})
	}
	amu = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = amu - 1
	if 32766 < uint64(Yg) {
		Le = kQ
		goto aQ
	}
	z6 = *(*int64)(unsafe.Add(a, uint64(c)))
	amv = 32
	if guarded && uint64(z6+kQ) >= m.MaxMem || !guarded && uint64(z6+kQ)|(m.MemSize.Load()-uint64(z6+kQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z6+kQ))) = uint8(amv)
	Yh = *(*int64)(unsafe.Add(a, uint64(b)))
	kR = Yh + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kR
	if 32766 < uint64(Yh) {
		Le = kR
		goto aQ
	}
	z7 = *(*int64)(unsafe.Add(a, uint64(c)))
	amw = 0
	if guarded && uint64(z7+kR) >= m.MaxMem || !guarded && uint64(z7+kR)|(m.MemSize.Load()-uint64(z7+kR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z7+kR))) = uint8(amw)
	aBC = *(*int64)(unsafe.Add(a, uint64(b)))
	Yi = aBC + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Yi
	gk = Yi
kD:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[41]))) >= 1<<48 {
		panic(oob{})
	}
	amy = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if amy == 0 {
		goto kE
	}
kF:
	if 32767 < uint64(gk) {
		Yl = gk
		goto cp
	}
	z8 = *(*int64)(unsafe.Add(a, uint64(c)))
	amz = 32
	if guarded && uint64(z8+gk) >= m.MaxMem || !guarded && uint64(z8+gk)|(m.MemSize.Load()-uint64(z8+gk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z8+gk))) = uint8(amz)
	Yj = *(*int64)(unsafe.Add(a, uint64(b)))
	kS = Yj + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kS
	if 32766 < uint64(Yj) {
		Yl = kS
		goto cp
	}
	z9 = *(*int64)(unsafe.Add(a, uint64(c)))
	amA = 1
	if guarded && uint64(z9+kS) >= m.MaxMem || !guarded && uint64(z9+kS)|(m.MemSize.Load()-uint64(z9+kS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z9+kS))) = uint8(amA)
	aBD = *(*int64)(unsafe.Add(a, uint64(b)))
	Yk = aBD + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Yk
	gl = Yk
kG:
	amC = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(amC) < 2 {
		goto kH
	}
kI:
	if 32767 < uint64(gl) {
		Yo = gl
		goto cq
	}
	Aa = *(*int64)(unsafe.Add(a, uint64(c)))
	amD = 32
	if guarded && uint64(Aa+gl) >= m.MaxMem || !guarded && uint64(Aa+gl)|(m.MemSize.Load()-uint64(Aa+gl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Aa+gl))) = uint8(amD)
	Ym = *(*int64)(unsafe.Add(a, uint64(b)))
	kT = Ym + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kT
	if 32766 < uint64(Ym) {
		Yo = kT
		goto cq
	}
	Ab = *(*int64)(unsafe.Add(a, uint64(c)))
	amE = 2
	if guarded && uint64(Ab+kT) >= m.MaxMem || !guarded && uint64(Ab+kT)|(m.MemSize.Load()-uint64(Ab+kT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ab+kT))) = uint8(amE)
	aBE = *(*int64)(unsafe.Add(a, uint64(b)))
	Yn = aBE + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Yn
	gm = Yn
kJ:
	amG = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(amG) < 3 {
		goto kK
	}
kL:
	if uint64(gm) <= 32767 {
		goto kM
	}
	Yq = gm
kN:
	amI = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amI)
	if guarded && uint64(aL+e0) >= m.MaxMem || !guarded && uint64(aL+e0)|(m.MemSize.Load()-uint64(aL+e0+1)) >= 1<<48 {
		panic(oob{})
	}
	aBF = int64(*(*uint8)(unsafe.Add(a, uint64(aL+e0))))
	Yu = aBF << 48
	Yv = Yq
kO:
	amL = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amL)
	Yw = Yu
	Yx = Yv
kP:
	Af = Yw | -72057594037927936
	e1 = Yx
	Ir = 0
cr:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint64(e1) <= 32767 {
		goto kQ
	}
	amN = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amN)
	cW = e1
kR:
	vT = base.I32_wrap_i64(Af)
	Lf = Af >> 7
	if vT&64 == 0 {
		Af = Lf
		e1 = cW
		Ir = vT
		goto cr
	}
	if Lf != -1 {
		Af = Lf
		e1 = cW
		Ir = vT
		goto cr
	}
	if 32768 <= uint64(cW) {
		YB = cW
		goto cs
	}
	Ah = *(*int64)(unsafe.Add(a, uint64(c)))
	amO = vT & 127
	if guarded && uint64(Ah+cW) >= m.MaxMem || !guarded && uint64(Ah+cW)|(m.MemSize.Load()-uint64(Ah+cW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ah+cW))) = uint8(amO)
	Yz = *(*int64)(unsafe.Add(a, uint64(b)))
	kW = Yz + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kW
	if 32766 < uint64(Yz) {
		YB = kW
		goto cs
	}
	Ai = *(*int64)(unsafe.Add(a, uint64(c)))
	amP = 132
	if guarded && uint64(Ai+kW) >= m.MaxMem || !guarded && uint64(Ai+kW)|(m.MemSize.Load()-uint64(Ai+kW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ai+kW))) = uint8(amP)
	aBJ = *(*int64)(unsafe.Add(a, uint64(b)))
	YA = aBJ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YA
	bs = YA
kS:
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[51]))) >= 1<<48 {
		panic(oob{})
	}
	amR = int32(*(*uint8)(unsafe.Add(a, uint64(p)+uint64(_consts[50]))))
	if amR != 0 {
		goto kT
	}
	if guarded && uint64(aL+eZ) >= m.MaxMem || !guarded && uint64(aL+eZ)|(m.MemSize.Load()-uint64(aL+eZ+1)) >= 1<<48 {
		panic(oob{})
	}
	Qa = int32(*(*uint8)(unsafe.Add(a, uint64(aL+eZ))))
	Is = Qa + 1
	if uint64(bs) <= 32767 {
		goto kU
	}
	amW = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amW)
	e3 = bs
kV:
	if 127 <= uint32(Qa) {
		goto kW
	}
	gp = e3
	Qb = Is
kX:
	if 32767 < uint64(gp) {
		YK = gp
		goto ct
	}
	Ao = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(Ao+gp) >= m.MaxMem || !guarded && uint64(Ao+gp)|(m.MemSize.Load()-uint64(Ao+gp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ao+gp))) = uint8(Qb)
	aBP = *(*int64)(unsafe.Add(a, uint64(b)))
	YJ = aBP + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YJ
	gq = YJ
kY:
	if 32767 < uint64(gq) {
		Lg = gq
		goto aR
	}
	Ap = *(*int64)(unsafe.Add(a, uint64(c)))
	amZ = 15
	if guarded && uint64(Ap+gq) >= m.MaxMem || !guarded && uint64(Ap+gq)|(m.MemSize.Load()-uint64(Ap+gq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ap+gq))) = uint8(amZ)
	aBQ = *(*int64)(unsafe.Add(a, uint64(b)))
	YL = aBQ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YL
	Aq = YL
cu:
	YM = aL + 1
	if YM != aa {
		gj = Aq
		aL = YM
		goto kB
	}
	kX = Aq
	goto iA
aQ:
	amx = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amx)
	gk = Le
	goto kD
kC:
	amr = 0
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[45]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(p)+uint64(_consts[40]))) = uint8(amr)
	ams = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = ams - 1
	Le = gj
	goto aQ
kE:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 1
	goto kF
cp:
	amB = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amB)
	gl = Yl
	goto kG
kH:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 2
	goto kI
cq:
	amF = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amF)
	gm = Yo
	goto kJ
kK:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 3
	goto kL
kZ:
	Ad = *(*int64)(unsafe.Add(a, uint64(c)))
	amJ = 3
	if guarded && uint64(Ad+kU) >= m.MaxMem || !guarded && uint64(Ad+kU)|(m.MemSize.Load()-uint64(Ad+kU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ad+kU))) = uint8(amJ)
	Yr = *(*int64)(unsafe.Add(a, uint64(b)))
	kV = Yr + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kV
	if guarded && uint64(aL+e0) >= m.MaxMem || !guarded && uint64(aL+e0)|(m.MemSize.Load()-uint64(aL+e0+1)) >= 1<<48 {
		panic(oob{})
	}
	aBG = int64(*(*uint8)(unsafe.Add(a, uint64(aL+e0))))
	Ys = aBG << 48
	if 32766 < uint64(Yr) {
		Yu = Ys
		Yv = kV
		goto kO
	}
	Ae = *(*int64)(unsafe.Add(a, uint64(c)))
	amK = 66
	if guarded && uint64(Ae+kV) >= m.MaxMem || !guarded && uint64(Ae+kV)|(m.MemSize.Load()-uint64(Ae+kV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ae+kV))) = uint8(amK)
	aBH = *(*int64)(unsafe.Add(a, uint64(b)))
	Yt = aBH + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Yt
	Yw = Ys
	Yx = Yt
	goto kP
kM:
	Ac = *(*int64)(unsafe.Add(a, uint64(c)))
	amH = 32
	if guarded && uint64(Ac+gm) >= m.MaxMem || !guarded && uint64(Ac+gm)|(m.MemSize.Load()-uint64(Ac+gm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ac+gm))) = uint8(amH)
	Yp = *(*int64)(unsafe.Add(a, uint64(b)))
	kU = Yp + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = kU
	if uint64(Yp) < 32767 {
		goto kZ
	}
	Yq = kU
	goto kN
kQ:
	Ag = *(*int64)(unsafe.Add(a, uint64(c)))
	amM = Ir | 128
	if guarded && uint64(Ag+e1) >= m.MaxMem || !guarded && uint64(Ag+e1)|(m.MemSize.Load()-uint64(Ag+e1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ag+e1))) = uint8(amM)
	aBI = *(*int64)(unsafe.Add(a, uint64(b)))
	Yy = aBI + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Yy
	cW = Yy
	goto kR
cs:
	amQ = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amQ)
	bs = YB
	goto kS
aR:
	am0 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(am0)
	Aq = Lg
	goto cu
kT:
	if uint64(bs) <= 32767 {
		goto k0
	}
	amT = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amT)
	e2 = bs
k1:
	if guarded && uint64(aL+eZ) >= m.MaxMem || !guarded && uint64(aL+eZ)|(m.MemSize.Load()-uint64(aL+eZ+1)) >= 1<<48 {
		panic(oob{})
	}
	YD = int64(*(*uint8)(unsafe.Add(a, uint64(aL+eZ))))
	YE = YD + 1
	P8 = base.I32_wrap_i64(YE)
	if 127 <= uint64(YD) {
		goto k2
	}
	gn = e2
	P9 = P8
k3:
	if 32767 < uint64(gn) {
		Lg = gn
		goto aR
	}
	Al = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(Al+gn) >= m.MaxMem || !guarded && uint64(Al+gn)|(m.MemSize.Load()-uint64(Al+gn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Al+gn))) = uint8(P9)
	aBM = *(*int64)(unsafe.Add(a, uint64(b)))
	YG = aBM + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YG
	Aq = YG
	goto cu
k0:
	Aj = *(*int64)(unsafe.Add(a, uint64(c)))
	amS = 18
	if guarded && uint64(Aj+bs) >= m.MaxMem || !guarded && uint64(Aj+bs)|(m.MemSize.Load()-uint64(Aj+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Aj+bs))) = uint8(amS)
	aBK = *(*int64)(unsafe.Add(a, uint64(b)))
	YC = aBK + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YC
	e2 = YC
	goto k1
k2:
	if 32768 <= uint64(e2) {
		Lg = e2
		goto aR
	}
	Ak = *(*int64)(unsafe.Add(a, uint64(c)))
	amU = P8 | 128
	if guarded && uint64(Ak+e2) >= m.MaxMem || !guarded && uint64(Ak+e2)|(m.MemSize.Load()-uint64(Ak+e2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ak+e2))) = uint8(amU)
	aBL = *(*int64)(unsafe.Add(a, uint64(b)))
	YF = aBL + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YF
	gn = YF
	P9 = base.I32_wrap_i64(int64(uint64(YE) >> 7))
	goto k3
kU:
	Am = *(*int64)(unsafe.Add(a, uint64(c)))
	amV = 16
	if guarded && uint64(Am+bs) >= m.MaxMem || !guarded && uint64(Am+bs)|(m.MemSize.Load()-uint64(Am+bs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Am+bs))) = uint8(amV)
	aBN = *(*int64)(unsafe.Add(a, uint64(b)))
	YH = aBN + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YH
	e3 = YH
	goto kV
ct:
	amY = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(amY)
	gq = YK
	goto kY
kW:
	if 32768 <= uint64(e3) {
		YK = e3
		goto ct
	}
	An = *(*int64)(unsafe.Add(a, uint64(c)))
	amX = Is | 128
	if guarded && uint64(An+e3) >= m.MaxMem || !guarded && uint64(An+e3)|(m.MemSize.Load()-uint64(An+e3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(An+e3))) = uint8(amX)
	aBO = *(*int64)(unsafe.Add(a, uint64(b)))
	YI = aBO + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = YI
	gp = YI
	Qb = int32(uint32(Is) >> 7)
	goto kX
iB:
	am1 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(am1)
	goto ci
iC:
	cC = n + 152
	bt = n + 144
	qj = 0
k4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if Ic == 0 {
		goto k5
	}
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cC))) = 0
	Lm = 0
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bt))) = Lm
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+136)) = Lm
	Ln = Lm
cv:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[41]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = 0
	K = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33])))
	if 32768 <= uint64(K) {
		goto k6
	}
	AB = *(*int64)(unsafe.Add(a, uint64(c)))
	anA = 128
	if guarded && uint64(AB+K) >= m.MaxMem || !guarded && uint64(AB+K)|(m.MemSize.Load()-uint64(AB+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AB+K))) = uint8(anA)
	YX = *(*int64)(unsafe.Add(a, uint64(b)))
	qo = YX + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qo
	if 32767 <= uint64(YX) {
		goto k7
	}
	AC = *(*int64)(unsafe.Add(a, uint64(c)))
	anB = 128
	if guarded && uint64(AC+qo) >= m.MaxMem || !guarded && uint64(AC+qo)|(m.MemSize.Load()-uint64(AC+qo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AC+qo))) = uint8(anB)
	YY = *(*int64)(unsafe.Add(a, uint64(b)))
	qp = YY + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qp
	if 32766 < uint64(YY) {
		goto cw
	}
	AD = *(*int64)(unsafe.Add(a, uint64(c)))
	anC = 128
	if guarded && uint64(AD+qp) >= m.MaxMem || !guarded && uint64(AD+qp)|(m.MemSize.Load()-uint64(AD+qp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AD+qp))) = uint8(anC)
	YZ = *(*int64)(unsafe.Add(a, uint64(b)))
	qq = YZ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qq
	if 32766 < uint64(YZ) {
		goto cw
	}
	AE = *(*int64)(unsafe.Add(a, uint64(c)))
	anD = 128
	if guarded && uint64(AE+qq) >= m.MaxMem || !guarded && uint64(AE+qq)|(m.MemSize.Load()-uint64(AE+qq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AE+qq))) = uint8(anD)
	Y0 = *(*int64)(unsafe.Add(a, uint64(b)))
	qr = Y0 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qr
	if uint64(Y0) < 32767 {
		goto k8
	}
cw:
	anE = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(anE)
aS:
	k0 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	if 32768 <= uint64(k0) {
		goto k9
	}
	AG = *(*int64)(unsafe.Add(a, uint64(c)))
	anG = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[55]))))
	if anG != 0 {
		goto la
	}
	QN = 1
lb:
	if guarded && uint64(AG+k0) >= m.MaxMem || !guarded && uint64(AG+k0)|(m.MemSize.Load()-uint64(AG+k0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AG+k0))) = uint8(QN)
	Y1 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	e5 = Y1 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = e5
	b5 = c + 7868
	if uint64(Y1) < 32767 {
		goto lc
	}
	Y2 = e5
	k1 = b5
ld:
	anH = 0
	if guarded && uint64(k1) >= m.MaxMem || !guarded && uint64(k1)|(m.MemSize.Load()-uint64(k1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k1))) = uint8(anH)
	Lo = Y2
	cD = k1
cx:
	*(*int64)(unsafe.Add(a, uint64(c)+32)) = Lo
	qw = *(*int64)(unsafe.Add(a, uint64(c)+8))
	if uint64(qw) <= 32767 {
		goto le
	}
	anQ = 0
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cD))) = uint8(anQ)
lf:
	anR = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[55]))))
	if anR != 0 {
		goto lg
	}
cy:
	an8 = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if an8 == 0 {
		goto lh
	}
li:
	k5 = *(*int64)(unsafe.Add(a, uint64(b)))
	if 32767 < uint64(k5) {
		Lp = k5
		goto cz
	}
	AZ = *(*int64)(unsafe.Add(a, uint64(c)))
	an9 = 32
	if guarded && uint64(AZ+k5) >= m.MaxMem || !guarded && uint64(AZ+k5)|(m.MemSize.Load()-uint64(AZ+k5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AZ+k5))) = uint8(an9)
	Zi = *(*int64)(unsafe.Add(a, uint64(b)))
	k6 = Zi + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = k6
	if 32767 <= uint64(Zi) {
		Lp = k6
		goto cz
	}
	A0 = *(*int64)(unsafe.Add(a, uint64(c)))
	aoa = 1
	if guarded && uint64(A0+k6) >= m.MaxMem || !guarded && uint64(A0+k6)|(m.MemSize.Load()-uint64(A0+k6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A0+k6))) = uint8(aoa)
	Zj = *(*int64)(unsafe.Add(a, uint64(b)))
	k7 = Zj + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = k7
	if uint64(Zj) < 32767 {
		goto lj
	}
	Lp = k7
cz:
	aob = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aob)
	Lq = Lp
cA:
	aoe = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = aoe + 1
	aof = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aof)
	A6 = Lq
aT:
	aol = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aol)
	Zr = A6
lk:
	aoo = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoo)
	gu = Zr
ll:
	aop = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = aop - 1
	aoq = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(aoq) < 3 {
		goto lm
	}
ln:
	if uint64(gu) <= 32767 {
		goto lo
	}
	Zt = gu
lp:
	Iu = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iu)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iu)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iu)
	qG = Zt
ak:
	aoB = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoB)
	ZE = qG
lq:
	aoC = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoC)
	gv = ZE
lr:
	aoD = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(aoD) < 3 {
		goto ls
	}
lt:
	if uint64(gv) <= 32767 {
		goto lu
	}
	ZG = gv
lv:
	aoF = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoF)
	Lr = ZG
cB:
	aoI = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoI)
	Ls = Lr
cC:
	aoM = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoM)
	gw = Ls
lw:
	aoN = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(aoN) < 8 {
		goto lx
	}
ly:
	if 32767 < uint64(gw) {
		ZO = gw
		goto cD
	}
	Bo = *(*int64)(unsafe.Add(a, uint64(c)))
	aoO = 33
	if guarded && uint64(Bo+gw) >= m.MaxMem || !guarded && uint64(Bo+gw)|(m.MemSize.Load()-uint64(Bo+gw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bo+gw))) = uint8(aoO)
	ZM = *(*int64)(unsafe.Add(a, uint64(b)))
	lr = ZM + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lr
	if 32766 < uint64(ZM) {
		ZO = lr
		goto cD
	}
	Bp = *(*int64)(unsafe.Add(a, uint64(c)))
	aoP = 8
	if guarded && uint64(Bp+lr) >= m.MaxMem || !guarded && uint64(Bp+lr)|(m.MemSize.Load()-uint64(Bp+lr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bp+lr))) = uint8(aoP)
	aCi = *(*int64)(unsafe.Add(a, uint64(b)))
	ZN = aCi + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ZN
	gx = ZN
lz:
	aoR = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if aoR == 0 {
		goto lA
	}
lB:
	if 32767 < uint64(gx) {
		ZR = gx
		goto cE
	}
	Bq = *(*int64)(unsafe.Add(a, uint64(c)))
	aoS = 32
	if guarded && uint64(Bq+gx) >= m.MaxMem || !guarded && uint64(Bq+gx)|(m.MemSize.Load()-uint64(Bq+gx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bq+gx))) = uint8(aoS)
	ZP = *(*int64)(unsafe.Add(a, uint64(b)))
	ls = ZP + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ls
	if 32766 < uint64(ZP) {
		ZR = ls
		goto cE
	}
	Br = *(*int64)(unsafe.Add(a, uint64(c)))
	aoT = 1
	if guarded && uint64(Br+ls) >= m.MaxMem || !guarded && uint64(Br+ls)|(m.MemSize.Load()-uint64(Br+ls+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Br+ls))) = uint8(aoT)
	aCj = *(*int64)(unsafe.Add(a, uint64(b)))
	ZQ = aCj + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ZQ
	e6 = ZQ
lC:
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	aoV = int32(*(*uint8)(unsafe.Add(a, uint64(p)+uint64(_consts[45]))))
	if aoV != 0 {
		goto lD
	}
	gy = e6
lE:
	if 32767 < uint64(gy) {
		Bw = gy
		goto aU
	}
	Bt = *(*int64)(unsafe.Add(a, uint64(c)))
	aoX = 41
	if guarded && uint64(Bt+gy) >= m.MaxMem || !guarded && uint64(Bt+gy)|(m.MemSize.Load()-uint64(Bt+gy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bt+gy))) = uint8(aoX)
	ZT = *(*int64)(unsafe.Add(a, uint64(b)))
	lt = ZT + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lt
	if 32766 < uint64(ZT) {
		Bw = lt
		goto aU
	}
	Bu = *(*int64)(unsafe.Add(a, uint64(c)))
	aoY = 3
	if guarded && uint64(Bu+lt) >= m.MaxMem || !guarded && uint64(Bu+lt)|(m.MemSize.Load()-uint64(Bu+lt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bu+lt))) = uint8(aoY)
	ZU = *(*int64)(unsafe.Add(a, uint64(b)))
	lu = ZU + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lu
	if 32767 <= uint64(ZU) {
		BA = lu
		goto aV
	}
	Bv = *(*int64)(unsafe.Add(a, uint64(c)))
	aoZ = 128
	if guarded && uint64(Bv+lu) >= m.MaxMem || !guarded && uint64(Bv+lu)|(m.MemSize.Load()-uint64(Bv+lu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bv+lu))) = uint8(aoZ)
	ZV = *(*int64)(unsafe.Add(a, uint64(b)))
	lv = ZV + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lv
	if uint64(ZV) <= 32766 {
		goto lF
	}
	Bw = lv
aU:
	ao0 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ao0)
	BA = Bw
aV:
	ao4 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ao4)
	gz = BA
lG:
	ao5 = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(ao5) < 9 {
		goto lH
	}
lI:
	if 32767 < uint64(gz) {
		Z1 = gz
		goto cF
	}
	BB = *(*int64)(unsafe.Add(a, uint64(c)))
	ao6 = 33
	if guarded && uint64(BB+gz) >= m.MaxMem || !guarded && uint64(BB+gz)|(m.MemSize.Load()-uint64(BB+gz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BB+gz))) = uint8(ao6)
	ZZ = *(*int64)(unsafe.Add(a, uint64(b)))
	ly = ZZ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ly
	if 32766 < uint64(ZZ) {
		Z1 = ly
		goto cF
	}
	BC = *(*int64)(unsafe.Add(a, uint64(c)))
	ao7 = 9
	if guarded && uint64(BC+ly) >= m.MaxMem || !guarded && uint64(BC+ly)|(m.MemSize.Load()-uint64(BC+ly+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BC+ly))) = uint8(ao7)
	aCm = *(*int64)(unsafe.Add(a, uint64(b)))
	Z0 = aCm + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Z0
	gA = Z0
lJ:
	ao9 = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(ao9) < 3 {
		goto lK
	}
lL:
	if 32768 <= uint64(gA) {
		goto lM
	}
	BD = *(*int64)(unsafe.Add(a, uint64(c)))
	apa = 32
	if guarded && uint64(BD+gA) >= m.MaxMem || !guarded && uint64(BD+gA)|(m.MemSize.Load()-uint64(BD+gA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BD+gA))) = uint8(apa)
	Z2 = *(*int64)(unsafe.Add(a, uint64(b)))
	lz = Z2 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lz
	if uint64(Z2) < 32767 {
		goto lN
	}
	Z4 = lz
lO:
	QP = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QP)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QP)
	qH = Z4
al:
	aph = 0
	*(*uint8)(unsafe.Add(a, uint64(p)+uint64(_consts[40]))) = uint8(aph)
	api = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = api + 1
	aab = qH
lP:
	apl = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apl)
	aae = aab
lQ:
	apo = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apo)
	gB = aae
lR:
	app = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(app) < 3 {
		goto lS
	}
lT:
	if uint64(gB) <= 32767 {
		goto lU
	}
	aag = gB
lV:
	vW = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(vW)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(vW)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(vW)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(vW)
	qI = aag
am:
	apB = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apB)
	aat = qI
lW:
	apC = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apC)
	gC = aat
lX:
	apD = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(apD) < 11 {
		goto lY
	}
lZ:
	if 32768 <= uint64(gC) {
		goto l0
	}
	BW = *(*int64)(unsafe.Add(a, uint64(c)))
	apF = 33
	if guarded && uint64(BW+gC) >= m.MaxMem || !guarded && uint64(BW+gC)|(m.MemSize.Load()-uint64(BW+gC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BW+gC))) = uint8(apF)
	aau = *(*int64)(unsafe.Add(a, uint64(b)))
	lQ = aau + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lQ
	if 32767 <= uint64(aau) {
		Lt = lQ
		goto aW
	}
	BX = *(*int64)(unsafe.Add(a, uint64(c)))
	apG = 11
	if guarded && uint64(BX+lQ) >= m.MaxMem || !guarded && uint64(BX+lQ)|(m.MemSize.Load()-uint64(BX+lQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BX+lQ))) = uint8(apG)
	aav = *(*int64)(unsafe.Add(a, uint64(b)))
	lR = aav + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lR
	if 32766 < uint64(aav) {
		Lt = lR
		goto aW
	}
	BY = *(*int64)(unsafe.Add(a, uint64(c)))
	apH = 11
	if guarded && uint64(BY+lR) >= m.MaxMem || !guarded && uint64(BY+lR)|(m.MemSize.Load()-uint64(BY+lR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BY+lR))) = uint8(apH)
	aCp = *(*int64)(unsafe.Add(a, uint64(b)))
	aaw = aCp + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = aaw
	lS = aaw
l1:
	apJ = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = apJ - 1
	apK = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(apK) < 3 {
		goto l2
	}
l3:
	if uint64(lS) <= 32767 {
		goto l4
	}
l5:
	oT = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(oT)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(oT)
Q:
	apV = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apV)
l6:
	apY = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apY)
	aCr = *(*int64)(unsafe.Add(a, uint64(b)))
	gD = aCr
l7:
	if uint64(gD) <= 32767 {
		goto l8
	}
	ap0 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ap0)
	lT = gD
l9:
	ap1 = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(ap1) < 3 {
		goto ma
	}
mb:
	if 32767 < uint64(lT) {
		goto cG
	}
	Cb = *(*int64)(unsafe.Add(a, uint64(c)))
	ap2 = 33
	if guarded && uint64(Cb+lT) >= m.MaxMem || !guarded && uint64(Cb+lT)|(m.MemSize.Load()-uint64(Cb+lT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cb+lT))) = uint8(ap2)
	aaJ = *(*int64)(unsafe.Add(a, uint64(b)))
	qT = aaJ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qT
	if 32766 < uint64(aaJ) {
		goto cG
	}
	Cc = *(*int64)(unsafe.Add(a, uint64(c)))
	ap3 = 3
	if guarded && uint64(Cc+qT) >= m.MaxMem || !guarded && uint64(Cc+qT)|(m.MemSize.Load()-uint64(Cc+qT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cc+qT))) = uint8(ap3)
	aCt = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(b))) = aCt + 1
mc:
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+8)) >= 1<<48 {
		panic(oob{})
	}
	aCu = *(*int64)(unsafe.Add(a, uint64(bt)))
	if !guarded && uint64(n+168)|(m.MemSize.Load()-uint64(n+168+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+168))) = aCu
	ap5 = *(*int32)(unsafe.Add(a, uint64(cC)))
	if !guarded && uint64(n+176)|(m.MemSize.Load()-uint64(n+176+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n+176))) = ap5
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+144)) >= 1<<48 {
		panic(oob{})
	}
	aCv = *(*int64)(unsafe.Add(a, uint64(n)+136))
	*(*int64)(unsafe.Add(a, uint64(n)+160)) = aCv
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[57]))) = n + 136
	m.StepsLeft = d - 1
	Fn18005(m, c, n+160)
	a = m.M
	d = m.StepsLeft
	qU = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33])))
	if 32767 < uint64(qU) {
		goto cH
	}
	Cd = *(*int64)(unsafe.Add(a, uint64(c)))
	ap6 = 2
	if guarded && uint64(Cd+qU) >= m.MaxMem || !guarded && uint64(Cd+qU)|(m.MemSize.Load()-uint64(Cd+qU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cd+qU))) = uint8(ap6)
	aaK = *(*int64)(unsafe.Add(a, uint64(b)))
	qV = aaK + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qV
	if 32766 < uint64(aaK) {
		goto cH
	}
	Ce = *(*int64)(unsafe.Add(a, uint64(c)))
	ap7 = 64
	if guarded && uint64(Ce+qV) >= m.MaxMem || !guarded && uint64(Ce+qV)|(m.MemSize.Load()-uint64(Ce+qV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ce+qV))) = uint8(ap7)
	aCw = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(b))) = aCw + 1
md:
	ap9 = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = ap9 + 1
	m.StepsLeft = d - 1
	Fn18013(m, c, p, ag, n+120, Ln)
	a = m.M
	d = m.StepsLeft
	qW = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33])))
	if uint64(qW) <= 32767 {
		goto me
	}
	aqb = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aqb)
mf:
	aqc = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = aqc - 1
	aCy = *(*int64)(unsafe.Add(a, uint64(bt)))
	if !guarded && uint64(n+192)|(m.MemSize.Load()-uint64(n+192+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+192))) = aCy
	aqd = *(*int32)(unsafe.Add(a, uint64(cC)))
	if !guarded && uint64(n+200)|(m.MemSize.Load()-uint64(n+200+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n+200))) = aqd
	aCz = *(*int64)(unsafe.Add(a, uint64(n)+136))
	*(*int64)(unsafe.Add(a, uint64(n)+184)) = aCz
	Cg = n + 184
	aqe = int32(*(*uint8)(unsafe.Add(a, uint64(Cg)+19)))
	aqf = int32(*(*uint8)(unsafe.Add(a, uint64(Cg)+17)))
	aqg = *(*int32)(unsafe.Add(a, uint64(Cg)+12))
	aqh = *(*int32)(unsafe.Add(a, uint64(Cg)+4))
	Lu = 0
	Iy = 0
mg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if int32(uint32(aqh)>>(uint(Iy)%32))&1 != 0 {
		goto mh
	}
mi:
	aaL = Lu + 1
	if aaL != 32 {
		Lu = aaL
		Iy = Iy + 1
		goto mg
	}
	Lv = 0
	Iz = 0
mj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if int32(uint32(aqg)>>(uint(Iz)%32))&1 != 0 {
		goto mk
	}
ml:
	aaM = Lv + 1
	if aaM != 32 {
		Lv = aaM
		Iz = Iz + 1
		goto mj
	}
	if aqf&1 != 0 {
		goto mm
	}
mn:
	if aqe&1 != 0 {
		goto mo
	}
mp:
	lU = *(*int64)(unsafe.Add(a, uint64(c)+8))
	if 32767 < uint64(lU) {
		aaP = lU
		goto cI
	}
	Ch = *(*int64)(unsafe.Add(a, uint64(c)))
	aqi = 32
	if guarded && uint64(Ch+lU) >= m.MaxMem || !guarded && uint64(Ch+lU)|(m.MemSize.Load()-uint64(Ch+lU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ch+lU))) = uint8(aqi)
	aaN = *(*int64)(unsafe.Add(a, uint64(c)+8))
	lV = aaN + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = lV
	if 32766 < uint64(aaN) {
		aaP = lV
		goto cI
	}
	Ci = *(*int64)(unsafe.Add(a, uint64(c)))
	aqj = 0
	if guarded && uint64(Ci+lV) >= m.MaxMem || !guarded && uint64(Ci+lV)|(m.MemSize.Load()-uint64(Ci+lV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ci+lV))) = uint8(aqj)
	aCA = *(*int64)(unsafe.Add(a, uint64(c)+8))
	aaO = aCA + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aaO
	e7 = aaO
mq:
	aql = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[59]))))
	if aql == 0 {
		gE = e7
		goto cJ
	}
	if uint64(e7) <= 32767 {
		goto mr
	}
	aqn = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqn)
	gE = e7
cJ:
	aqo = *(*int32)(unsafe.Add(a, uint64(c)+uint64(_consts[61])))
	if uint32(aqo) < 4 {
		goto ms
	}
mt:
	if 32768 <= uint64(gE) {
		goto mu
	}
	Ck = *(*int64)(unsafe.Add(a, uint64(c)))
	aqq = 32
	if guarded && uint64(Ck+gE) >= m.MaxMem || !guarded && uint64(Ck+gE)|(m.MemSize.Load()-uint64(Ck+gE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ck+gE))) = uint8(aqq)
	aaR = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qX = aaR + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qX
	if 32767 <= uint64(aaR) {
		goto aX
	}
	Cl = *(*int64)(unsafe.Add(a, uint64(c)))
	aqr = 4
	if guarded && uint64(Cl+qX) >= m.MaxMem || !guarded && uint64(Cl+qX)|(m.MemSize.Load()-uint64(Cl+qX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cl+qX))) = uint8(aqr)
	aaS = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qY = aaS + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qY
	if 32766 < uint64(aaS) {
		goto aX
	}
	Cm = *(*int64)(unsafe.Add(a, uint64(c)))
	aqs = 55
	if guarded && uint64(Cm+qY) >= m.MaxMem || !guarded && uint64(Cm+qY)|(m.MemSize.Load()-uint64(Cm+qY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cm+qY))) = uint8(aqs)
	aaT = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qZ = aaT + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qZ
	if uint64(aaT) < 32767 {
		goto mv
	}
aX:
	aqt = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqt)
cK:
	aqx = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqx)
mw:
	aqy = *(*int32)(unsafe.Add(a, uint64(c)+uint64(_consts[61])))
	if aqy == 0 {
		goto mx
	}
my:
	lW = *(*int64)(unsafe.Add(a, uint64(c)+8))
	if 32767 < uint64(lW) {
		aaY = lW
		goto cL
	}
	Cq = *(*int64)(unsafe.Add(a, uint64(c)))
	aqz = 32
	if guarded && uint64(Cq+lW) >= m.MaxMem || !guarded && uint64(Cq+lW)|(m.MemSize.Load()-uint64(Cq+lW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cq+lW))) = uint8(aqz)
	aaW = *(*int64)(unsafe.Add(a, uint64(c)+8))
	lX = aaW + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = lX
	if 32766 < uint64(aaW) {
		aaY = lX
		goto cL
	}
	Cr = *(*int64)(unsafe.Add(a, uint64(c)))
	aqA = 1
	if guarded && uint64(Cr+lX) >= m.MaxMem || !guarded && uint64(Cr+lX)|(m.MemSize.Load()-uint64(Cr+lX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cr+lX))) = uint8(aqA)
	aCD = *(*int64)(unsafe.Add(a, uint64(c)+8))
	aaX = aCD + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aaX
	e8 = aaX
mz:
	aqC = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[59]))))
	if aqC == 0 {
		gF = e8
		goto cM
	}
	if uint64(e8) <= 32767 {
		goto mA
	}
	aqE = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqE)
	gF = e8
cM:
	aqF = *(*int32)(unsafe.Add(a, uint64(c)+uint64(_consts[61])))
	if uint32(aqF) < 9 {
		goto mB
	}
mC:
	if 32768 <= uint64(gF) {
		goto mD
	}
	Ct = *(*int64)(unsafe.Add(a, uint64(c)))
	aqH = 32
	if guarded && uint64(Ct+gF) >= m.MaxMem || !guarded && uint64(Ct+gF)|(m.MemSize.Load()-uint64(Ct+gF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ct+gF))) = uint8(aqH)
	aa0 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q2 = aa0 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q2
	if 32767 <= uint64(aa0) {
		goto aY
	}
	Cu = *(*int64)(unsafe.Add(a, uint64(c)))
	aqI = 9
	if guarded && uint64(Cu+q2) >= m.MaxMem || !guarded && uint64(Cu+q2)|(m.MemSize.Load()-uint64(Cu+q2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cu+q2))) = uint8(aqI)
	aa1 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q3 = aa1 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q3
	if 32766 < uint64(aa1) {
		goto aY
	}
	Cv = *(*int64)(unsafe.Add(a, uint64(c)))
	aqJ = 55
	if guarded && uint64(Cv+q3) >= m.MaxMem || !guarded && uint64(Cv+q3)|(m.MemSize.Load()-uint64(Cv+q3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cv+q3))) = uint8(aqJ)
	aa2 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q4 = aa2 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q4
	if uint64(aa2) < 32767 {
		goto mE
	}
aY:
	aqK = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqK)
	gH = c + 7868
aZ:
	aqR = 0
	if guarded && uint64(gH) >= m.MaxMem || !guarded && uint64(gH)|(m.MemSize.Load()-uint64(gH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gH))) = uint8(aqR)
mF:
	m.StepsLeft = d - 1
	Fn18017(m, c, 1032768, cz|base.B2i32(uint64(pT) <= uint64(aAR))^1)
	a = m.M
	d = m.StepsLeft
	aqS = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(aqS) < 3 {
		goto mG
	}
mH:
	lY = *(*int64)(unsafe.Add(a, uint64(b)))
	if 32767 < uint64(lY) {
		Lw = lY
		goto cN
	}
	CB = *(*int64)(unsafe.Add(a, uint64(c)))
	aqT = 32
	if guarded && uint64(CB+lY) >= m.MaxMem || !guarded && uint64(CB+lY)|(m.MemSize.Load()-uint64(CB+lY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CB+lY))) = uint8(aqT)
	aa7 = *(*int64)(unsafe.Add(a, uint64(b)))
	lZ = aa7 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lZ
	if 32767 <= uint64(aa7) {
		Lw = lZ
		goto cN
	}
	CC = *(*int64)(unsafe.Add(a, uint64(c)))
	aqU = 3
	if guarded && uint64(CC+lZ) >= m.MaxMem || !guarded && uint64(CC+lZ)|(m.MemSize.Load()-uint64(CC+lZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CC+lZ))) = uint8(aqU)
	aa8 = *(*int64)(unsafe.Add(a, uint64(b)))
	l6 = aa8 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = l6
	if uint64(aa8) < 32767 {
		goto mI
	}
	Lw = l6
cN:
	aqV = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aqV)
	Lx = Lw
cO:
	aqZ = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aqZ)
	l9 = Lx
mJ:
	aq0 = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56])))
	if uint32(aq0) < 5 {
		goto mK
	}
mL:
	if uint64(l9) <= 32767 {
		goto mM
	}
mN:
	aq2 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aq2)
cP:
	aq6 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aq6)
mO:
	aq7 = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))))
	if aq7 != 0 {
		goto mP
	}
mQ:
	arh = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if arh != 0 {
		goto mR
	}
mS:
	abf = qj + 1
	if abf != p3 {
		qj = abf
		goto k4
	}
	goto iD
k5:
	Ax = 0
	if aa != 1 {
		goto mT
	}
	kZ = Ax
	e4 = Ax
mU:
	if aa&1 == 0 {
		ql = e4
		goto cQ
	}
	if guarded && uint64(kZ+(ag+232)) >= m.MaxMem || !guarded && uint64(kZ+(ag+232))|(m.MemSize.Load()-uint64(kZ+(ag+232)+1)) >= 1<<48 {
		panic(oob{})
	}
	aBV = int64(*(*uint8)(unsafe.Add(a, uint64(kZ+(ag+232)))))
	if qj != aBV {
		ql = e4
		goto cQ
	}
	if guarded && uint64(n+120+e4) >= m.MaxMem || !guarded && uint64(n+120+e4)|(m.MemSize.Load()-uint64(n+120+e4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n+120+e4))) = uint8(kZ)
	ql = e4 + 1
cQ:
	if guarded && uint64(cC) >= m.MaxMem || !guarded && uint64(cC)|(m.MemSize.Load()-uint64(cC+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cC))) = 0
	Ay = 0
	if guarded && uint64(bt) >= m.MaxMem || !guarded && uint64(bt)|(m.MemSize.Load()-uint64(bt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bt))) = Ay
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+136)) = Ay
	if ql == Ay {
		Ln = Ay
		goto cv
	}
	if guarded {
		if uint64(ag) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(n)+120 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(p) >= m.MaxMem {
			panic(oob{})
		}
	}
	qm = 0
mV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	aBW = *(*int64)(unsafe.Add(a, uint64(ag)))
	if !guarded && uint64(n+120+qm)|(m.MemSize.Load()-uint64(n+120+qm+1)) >= 1<<48 {
		panic(oob{})
	}
	Az = int64(*(*uint8)(unsafe.Add(a, uint64(n+120+qm))))
	if guarded && uint64(ag+160+Az<<2) >= m.MaxMem || !guarded && uint64(ag+160+Az<<2)|(m.MemSize.Load()-uint64(ag+160+Az<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	aBX = int64(*(*uint32)(unsafe.Add(a, uint64(ag+160+Az<<2))))
	gt = aBW + aBX*56
	if guarded && uint64(gt) >= m.MaxMem || !guarded && uint64(gt)|(m.MemSize.Load()-uint64(gt+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	Lj = int64(*(*uint32)(unsafe.Add(a, uint64(gt)+uint64(_consts[10]))))
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+152)) >= 1<<48 {
		panic(oob{})
	}
	Lk = *(*int64)(unsafe.Add(a, uint64(p)+144))
	if uint64(Lk) <= uint64(Lj) {
		goto mW
	}
	YP = Lj
mX:
	if !guarded && uint64(gt+674064)|(m.MemSize.Load()-uint64(gt+674064+38)) >= 1<<48 {
		panic(oob{})
	}
	Ll = int64(*(*uint16)(unsafe.Add(a, uint64(gt+674064)+36)))
	if Ll != 0 {
		goto mY
	}
mZ:
	dv = 0
	QA = dv
	QB = dv
	QC = dv
	QD = dv
	QE = dv
	QF = dv
	QG = dv
	QH = dv
m0:
	anm = *(*int32)(unsafe.Add(a, uint64(n)+136))
	*(*int32)(unsafe.Add(a, uint64(n)+136)) = anm | QH
	ann = *(*int32)(unsafe.Add(a, uint64(n)+140))
	*(*int32)(unsafe.Add(a, uint64(n)+140)) = ann | QF
	dx = 1
	QI = QA & dx
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+336)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n)+335)) = uint8(QI)
	QJ = QB & dx
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+337)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n)+336)) = uint8(QJ)
	QK = QC & dx
	*(*uint8)(unsafe.Add(a, uint64(n)+205)) = uint8(QK)
	QL = QD & dx
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+345)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n)+344)) = uint8(QL)
	ano = *(*int32)(unsafe.Add(a, uint64(n)+144))
	*(*int32)(unsafe.Add(a, uint64(n)+144)) = ano | QG
	anp = *(*int32)(unsafe.Add(a, uint64(n)+148))
	*(*int32)(unsafe.Add(a, uint64(n)+148)) = anp | QE
	anq = int32(*(*uint8)(unsafe.Add(a, uint64(n)+152)))
	anr = (anq | QL) & dx
	*(*uint8)(unsafe.Add(a, uint64(n)+152)) = uint8(anr)
	ans = int32(*(*uint8)(unsafe.Add(a, uint64(n)+153)))
	ant = (ans | QK) & dx
	*(*uint8)(unsafe.Add(a, uint64(n)+153)) = uint8(ant)
	anu = int32(*(*uint8)(unsafe.Add(a, uint64(n)+154)))
	anv = (anu | QJ) & dx
	*(*uint8)(unsafe.Add(a, uint64(n)+154)) = uint8(anv)
	anw = int32(*(*uint8)(unsafe.Add(a, uint64(n)+155)))
	anx = (anw | QI) & dx
	*(*uint8)(unsafe.Add(a, uint64(n)+155)) = uint8(anx)
	YW = qm + 1
	if YW != ql {
		qm = YW
		goto mV
	}
	Ln = ql
	goto cv
mT:
	if guarded {
		if uint64(ag)+232 >= m.MaxMem {
			panic(oob{})
		}
	}
	qk = Ax
	gr = Ax
m1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	kY = qk + ag
	if !guarded && uint64(kY+232)|(m.MemSize.Load()-uint64(kY+232+1)) >= 1<<48 {
		panic(oob{})
	}
	aBS = int64(*(*uint8)(unsafe.Add(a, uint64(kY+232))))
	if aBS == qj {
		goto m2
	}
	gs = gr
m3:
	if !guarded && uint64(kY+233)|(m.MemSize.Load()-uint64(kY+233+1)) >= 1<<48 {
		panic(oob{})
	}
	aBT = int64(*(*uint8)(unsafe.Add(a, uint64(kY+233))))
	if aBT == qj {
		goto m4
	}
	Lh = gs
m5:
	Li = qk + 2
	if aa&-2 != Li {
		qk = Li
		gr = Lh
		goto m1
	}
	kZ = Li
	e4 = Lh
	goto mU
m2:
	if guarded && uint64(n+120+gr) >= m.MaxMem || !guarded && uint64(n+120+gr)|(m.MemSize.Load()-uint64(n+120+gr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n+120+gr))) = uint8(qk)
	gs = gr + 1
	goto m3
m4:
	YO = 1
	aBU = qk + YO
	if guarded && uint64(n+120+gs) >= m.MaxMem || !guarded && uint64(n+120+gs)|(m.MemSize.Load()-uint64(n+120+gs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n+120+gs))) = uint8(aBU)
	Lh = gs + YO
	goto m5
mW:
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+176)) >= 1<<48 {
		panic(oob{})
	}
	aBY = *(*int64)(unsafe.Add(a, uint64(p)+168))
	YP = aBY&(Lj-Lk) + Lk
	goto mX
cR:
	dw = 0
	if guarded {
		if uint64(p+2517264+qn)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	cX = p + 2517264 + qn
	YU = YT
	Qk = dw
	Ql = dw
	Qm = dw
	Qn = dw
	Qo = dw
	Qp = dw
	Qq = dw
	Qr = dw
m6:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(cX+8)|(m.MemSize.Load()-uint64(cX+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aB3 = *(*int64)(unsafe.Add(a, uint64(cX+8)))
	if !guarded && uint64(n+224)|(m.MemSize.Load()-uint64(n+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n+224))) = aB3
	if guarded && uint64(cX) >= m.MaxMem || !guarded && uint64(cX)|(m.MemSize.Load()-uint64(cX+8)) >= 1<<48 {
		panic(oob{})
	}
	aB4 = *(*int64)(unsafe.Add(a, uint64(cX)))
	*(*int64)(unsafe.Add(a, uint64(n)+216)) = aB4
	m.StepsLeft = d - 1
	Fn18002(m, n+264, n+216)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+280)) >= 1<<48 {
		panic(oob{})
	}
	ane = *(*int32)(unsafe.Add(a, uint64(n)+276))
	Qs = ane | Qo
	anf = *(*int32)(unsafe.Add(a, uint64(n)+272))
	Qt = anf | Qq
	ang = *(*int32)(unsafe.Add(a, uint64(n)+268))
	Qu = ang | Qp
	anh = *(*int32)(unsafe.Add(a, uint64(n)+264))
	Qv = anh | Qr
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+284)) >= 1<<48 {
		panic(oob{})
	}
	ani = int32(*(*uint8)(unsafe.Add(a, uint64(n)+283)))
	Qw = Qk | ani
	anj = int32(*(*uint8)(unsafe.Add(a, uint64(n)+282)))
	Qx = Ql | anj
	ank = int32(*(*uint8)(unsafe.Add(a, uint64(n)+281)))
	Qy = Qm | ank
	anl = int32(*(*uint8)(unsafe.Add(a, uint64(n)+280)))
	Qz = Qn | anl
	YV = YU - 1
	if YV != 0 {
		cX = cX + 16
		YU = YV
		Qk = Qw
		Ql = Qx
		Qm = Qy
		Qn = Qz
		Qo = Qs
		Qp = Qu
		Qq = Qt
		Qr = Qv
		goto m6
	}
	QA = Qw
	QB = Qx
	QC = Qy
	QD = Qz
	QE = Qs
	QF = Qu
	QG = Qt
	QH = Qv
	goto m0
mY:
	qn = YP << 4
	if guarded {
		if uint64(qn+(p+2517272))+uint64(_consts[11]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(qn+(p+2517272))+uint64(_consts[12]) >= m.MaxMem {
			panic(oob{})
		}
	}
	AA = 0
	bH = qn + (p + 2517272)
m7:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(bH-4)|(m.MemSize.Load()-uint64(bH-4+4)) >= 1<<48 {
		panic(oob{})
	}
	P = *(*int32)(unsafe.Add(a, uint64(bH-4)))
	if !guarded && uint64(bH-8)|(m.MemSize.Load()-uint64(bH-8+1)) >= 1<<48 {
		panic(oob{})
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint64(bH-8))))
	if guarded && uint64(base.I64_extend_i32_u(fM)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(fM))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(fM)+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	aBZ = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(fM))+uint64(_consts[14]))))
	switch base.I32_wrap_i64(aBZ&7) - 2 {
	case 0:
		goto m8
	case 1:
		goto m9
	case 2:
		goto na
	default:
	}
b:
	YS = AA + 1
	if Ll != YS {
		AA = YS
		bH = bH + 16
		goto m7
	}
	YT = Ll
	goto cR
u:
	if AA != 0 {
		YT = AA
		goto cR
	}
	goto mZ
nb:
	Qj = P & 255
	if Qj != 0 {
		goto nc
	}
nd:
	if 33554432 <= uint32(P) {
		goto u
	}
	goto b
na:
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	am9 = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if am9 != 0 {
		goto b
	}
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+8)) >= 1<<48 {
		panic(oob{})
	}
	aB0 = *(*int64)(unsafe.Add(a, uint64(bH)))
	m.StepsLeft = d - 1
	Fn17997(m, n+216, P)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+257)) >= 1<<48 {
		panic(oob{})
	}
	ana = int32(*(*uint8)(unsafe.Add(a, uint64(n)+256)))
	if ana != 0 {
		goto b
	}
	if P&1056964608 == 134217728 {
		goto ne
	}
	if P&-3969 == -721211297 {
		goto b
	}
	if P&-3873 == -721211233 {
		goto b
	}
	if P&-32 == -720669664 {
		goto b
	}
	if P&1073740800 == 952090624 {
		goto b
	}
	if P&1059064832 != 941621248 {
		goto p
	}
	if P&32768 == 0 {
		goto b
	}
	if P&28672 != 0 {
		goto p
	}
	goto b
m9:
	if uint32((fM-76)&255) < 13 {
		goto b
	}
	goto u
m8:
	iy = fM - 33
	if uint32(iy) < 12 {
		goto nb
	}
	switch fM - 57 {
	case 0, 2:
	default:
		goto b
	case 8:
		goto nf
	}
	if P&223 != 0 {
		goto u
	}
	goto b
nf:
	if 3 < uint32(P&255) {
		goto u
	}
	if 3 <= uint32(int32(uint32(P)>>8)&255) {
		goto u
	}
	goto b
p:
	m.StepsLeft = d - 1
	Fn17998(m, n+344, P, aB0)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+361)) >= 1<<48 {
		panic(oob{})
	}
	anb = int32(*(*uint8)(unsafe.Add(a, uint64(n)+360)))
	if anb == 0 {
		goto B
	}
	vV = int32(*(*uint8)(unsafe.Add(a, uint64(n)+348)))
	Qg = int32(*(*uint8)(unsafe.Add(a, uint64(n)+344)))
	iz = Qg - 33
	if 12 <= uint32(iz) {
		goto ng
	}
	Qh = int32(*(*uint8)(unsafe.Add(a, uint64(n)+351)))
	if vV&255 != 0 {
		goto nh
	}
	if 1 < uint32(Qh&255) {
		goto B
	}
	goto b
ni:
	if It != 31 {
		goto p
	}
	if P&32768 == 0 {
		goto p
	}
	if Qd == 31 {
		goto b
	}
	goto p
nj:
	if Qe != 0 {
		goto p
	}
	if It != 31 {
		goto p
	}
	Qf = 0
	if base.B2i32(P&4194304 == Qf)|base.B2i32(Qd&255 == 31) == Qf {
		goto p
	}
	goto b
ne:
	Qc = 31
	It = int32(uint32(P)>>10) & Qc
	Qd = int32(uint32(P)>>16) & Qc
	Qe = P & 2097152
	if P&8388608 == 0 {
		goto nj
	}
	if Qe == 0 {
		goto ni
	}
	if It != 31 {
		goto p
	}
	goto b
B:
	m.StepsLeft = d - 1
	Fn17999(m, n+264, P)
	a = m.M
	d = m.StepsLeft
	and = int32(*(*uint8)(unsafe.Add(a, uint64(n)+320)))
	if and != 0 {
		goto b
	}
	if P&2145443840 != 448806912 {
		goto u
	}
	Qi = 3072
	if base.B2i32(P&Qi == Qi)^base.B2i32(P < 0) != 0 {
		goto u
	}
	goto b
nk:
	if vV&223 == 0 {
		goto b
	}
	goto B
ng:
	switch Qg - 57 {
	case 0, 2:
		goto nk
	default:
		goto b
	case 8:
	}
	if 3 < uint32(vV&255) {
		goto B
	}
	anc = int32(*(*uint8)(unsafe.Add(a, uint64(n)+349)))
	if 3 <= uint32(anc) {
		goto B
	}
	goto b
nh:
	if uint32(iz&255) <= 10 {
		goto nl
	}
	YQ = 0
nm:
	if YQ != base.I64_extend_i32_u(vV)&255 {
		goto B
	}
	if 2 <= uint32(Qh&255) {
		goto B
	}
	goto b
nl:
	if guarded && uint64(base.I64_extend_i32_u(iz)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(iz)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(iz)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aB1 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(iz)&255<<3)+uint64(_consts[31])))
	YQ = aB1
	goto nm
nc:
	if uint32(iy&255) <= 10 {
		goto nn
	}
	YR = 0
no:
	if YR != base.I64_extend_i32_u(Qj) {
		goto u
	}
	goto nd
nn:
	if guarded && uint64(base.I64_extend_i32_u(iy)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(iy)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(iy)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aB2 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(iy)&255<<3)+uint64(_consts[31])))
	YR = aB2
	goto no
k6:
	anz = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(anz)
	goto aS
k7:
	QM = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QM)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QM)
	goto aS
k8:
	AF = *(*int64)(unsafe.Add(a, uint64(c)))
	anF = 0
	if guarded && uint64(AF+qr) >= m.MaxMem || !guarded && uint64(AF+qr)|(m.MemSize.Load()-uint64(AF+qr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AF+qr))) = uint8(anF)
	aB5 = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(b))) = aB5 + 1
	goto aS
lc:
	AH = *(*int64)(unsafe.Add(a, uint64(c)))
	anI = 128
	if guarded && uint64(AH+e5) >= m.MaxMem || !guarded && uint64(AH+e5)|(m.MemSize.Load()-uint64(AH+e5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AH+e5))) = uint8(anI)
	Y3 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qs = Y3 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qs
	if 32767 <= uint64(Y3) {
		goto np
	}
	AI = *(*int64)(unsafe.Add(a, uint64(c)))
	anK = 128
	if guarded && uint64(AI+qs) >= m.MaxMem || !guarded && uint64(AI+qs)|(m.MemSize.Load()-uint64(AI+qs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AI+qs))) = uint8(anK)
	Y4 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qt = Y4 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qt
	if 32766 < uint64(Y4) {
		goto a0
	}
	AJ = *(*int64)(unsafe.Add(a, uint64(c)))
	anL = 128
	if guarded && uint64(AJ+qt) >= m.MaxMem || !guarded && uint64(AJ+qt)|(m.MemSize.Load()-uint64(AJ+qt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AJ+qt))) = uint8(anL)
	Y5 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qu = Y5 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qu
	if 32766 < uint64(Y5) {
		goto a0
	}
	AK = *(*int64)(unsafe.Add(a, uint64(c)))
	anM = 128
	if guarded && uint64(AK+qu) >= m.MaxMem || !guarded && uint64(AK+qu)|(m.MemSize.Load()-uint64(AK+qu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AK+qu))) = uint8(anM)
	Y6 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qv = Y6 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qv
	if uint64(Y6) < 32767 {
		goto nq
	}
a0:
	anN = 0
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b5))) = uint8(anN)
	Lo = e5
	cD = b5
	goto cx
k9:
	Y2 = k0
	k1 = c + 7868
	goto ld
la:
	QN = 3
	goto lb
nq:
	AL = *(*int64)(unsafe.Add(a, uint64(c)))
	anO = 0
	if guarded && uint64(AL+qv) >= m.MaxMem || !guarded && uint64(AL+qv)|(m.MemSize.Load()-uint64(AL+qv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AL+qv))) = uint8(anO)
	aB6 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aB6 + 1
	Lo = e5
	cD = b5
	goto cx
np:
	anJ = 0
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b5))) = uint8(anJ)
	goto a0
le:
	AM = *(*int64)(unsafe.Add(a, uint64(c)))
	anP = 126
	if guarded && uint64(AM+qw) >= m.MaxMem || !guarded && uint64(AM+qw)|(m.MemSize.Load()-uint64(AM+qw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AM+qw))) = uint8(anP)
	aB7 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aB7 + 1
	goto lf
lg:
	qx = *(*int64)(unsafe.Add(a, uint64(c)+8))
	if 32767 < uint64(qx) {
		goto R
	}
	AN = *(*int64)(unsafe.Add(a, uint64(c)))
	anS = 128
	if guarded && uint64(AN+qx) >= m.MaxMem || !guarded && uint64(AN+qx)|(m.MemSize.Load()-uint64(AN+qx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AN+qx))) = uint8(anS)
	Y7 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qy = Y7 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qy
	if 32766 < uint64(Y7) {
		goto R
	}
	AO = *(*int64)(unsafe.Add(a, uint64(c)))
	anT = 128
	if guarded && uint64(AO+qy) >= m.MaxMem || !guarded && uint64(AO+qy)|(m.MemSize.Load()-uint64(AO+qy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AO+qy))) = uint8(anT)
	Y8 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qz = Y8 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qz
	if 32766 < uint64(Y8) {
		goto R
	}
	AP = *(*int64)(unsafe.Add(a, uint64(c)))
	anU = 128
	if guarded && uint64(AP+qz) >= m.MaxMem || !guarded && uint64(AP+qz)|(m.MemSize.Load()-uint64(AP+qz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AP+qz))) = uint8(anU)
	Y9 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qA = Y9 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qA
	if 32766 < uint64(Y9) {
		goto R
	}
	AQ = *(*int64)(unsafe.Add(a, uint64(c)))
	anV = 128
	if guarded && uint64(AQ+qA) >= m.MaxMem || !guarded && uint64(AQ+qA)|(m.MemSize.Load()-uint64(AQ+qA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AQ+qA))) = uint8(anV)
	Za = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qB = Za + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qB
	if 32766 < uint64(Za) {
		goto R
	}
	AR = *(*int64)(unsafe.Add(a, uint64(c)))
	anW = 0
	if guarded && uint64(AR+qB) >= m.MaxMem || !guarded && uint64(AR+qB)|(m.MemSize.Load()-uint64(AR+qB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AR+qB))) = uint8(anW)
	aB8 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	Zb = aB8 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Zb
	k2 = Zb
nr:
	if uint64(k2) <= 32767 {
		goto ns
	}
	anZ = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(anZ)
	aCb = *(*int64)(unsafe.Add(a, uint64(c)+8))
	k3 = aCb
nt:
	if 32767 < uint64(k3) {
		goto S
	}
	AT = *(*int64)(unsafe.Add(a, uint64(c)))
	an0 = 128
	if guarded && uint64(AT+k3) >= m.MaxMem || !guarded && uint64(AT+k3)|(m.MemSize.Load()-uint64(AT+k3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AT+k3))) = uint8(an0)
	Zd = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qC = Zd + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qC
	if 32766 < uint64(Zd) {
		goto S
	}
	AU = *(*int64)(unsafe.Add(a, uint64(c)))
	an1 = 128
	if guarded && uint64(AU+qC) >= m.MaxMem || !guarded && uint64(AU+qC)|(m.MemSize.Load()-uint64(AU+qC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AU+qC))) = uint8(an1)
	Ze = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qD = Ze + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qD
	if 32766 < uint64(Ze) {
		goto S
	}
	AV = *(*int64)(unsafe.Add(a, uint64(c)))
	an2 = 128
	if guarded && uint64(AV+qD) >= m.MaxMem || !guarded && uint64(AV+qD)|(m.MemSize.Load()-uint64(AV+qD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AV+qD))) = uint8(an2)
	Zf = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qE = Zf + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qE
	if 32766 < uint64(Zf) {
		goto S
	}
	AW = *(*int64)(unsafe.Add(a, uint64(c)))
	an3 = 128
	if guarded && uint64(AW+qE) >= m.MaxMem || !guarded && uint64(AW+qE)|(m.MemSize.Load()-uint64(AW+qE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AW+qE))) = uint8(an3)
	Zg = *(*int64)(unsafe.Add(a, uint64(c)+8))
	qF = Zg + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = qF
	if 32766 < uint64(Zg) {
		goto S
	}
	AX = *(*int64)(unsafe.Add(a, uint64(c)))
	an4 = 0
	if guarded && uint64(AX+qF) >= m.MaxMem || !guarded && uint64(AX+qF)|(m.MemSize.Load()-uint64(AX+qF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AX+qF))) = uint8(an4)
	aCc = *(*int64)(unsafe.Add(a, uint64(c)+8))
	Zh = aCc + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Zh
	k4 = Zh
nu:
	if uint64(k4) <= 32767 {
		goto nv
	}
	an7 = 0
	if guarded && uint64(cD) >= m.MaxMem || !guarded && uint64(cD)|(m.MemSize.Load()-uint64(cD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cD))) = uint8(an7)
	goto cy
R:
	anX = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(anX)
	aB9 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	k2 = aB9
	goto nr
ns:
	AS = *(*int64)(unsafe.Add(a, uint64(c)))
	anY = 123
	if guarded && uint64(AS+k2) >= m.MaxMem || !guarded && uint64(AS+k2)|(m.MemSize.Load()-uint64(AS+k2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AS+k2))) = uint8(anY)
	aCa = *(*int64)(unsafe.Add(a, uint64(c)+8))
	Zc = aCa + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = Zc
	k3 = Zc
	goto nt
S:
	an5 = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(an5)
	aCd = *(*int64)(unsafe.Add(a, uint64(c)+8))
	k4 = aCd
	goto nu
nv:
	AY = *(*int64)(unsafe.Add(a, uint64(c)))
	an6 = 127
	if guarded && uint64(AY+k4) >= m.MaxMem || !guarded && uint64(AY+k4)|(m.MemSize.Load()-uint64(AY+k4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AY+k4))) = uint8(an6)
	aCe = *(*int64)(unsafe.Add(a, uint64(c)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aCe + 1
	goto cy
lh:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 1
	goto li
nw:
	A7 = *(*int64)(unsafe.Add(a, uint64(c)))
	aom = 15
	if guarded && uint64(A7+lc) >= m.MaxMem || !guarded && uint64(A7+lc)|(m.MemSize.Load()-uint64(A7+lc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A7+lc))) = uint8(aom)
	Zp = *(*int64)(unsafe.Add(a, uint64(b)))
	ld = Zp + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ld
	if 32766 < uint64(Zp) {
		Zr = ld
		goto lk
	}
	A8 = *(*int64)(unsafe.Add(a, uint64(c)))
	aon = 11
	if guarded && uint64(A8+ld) >= m.MaxMem || !guarded && uint64(A8+ld)|(m.MemSize.Load()-uint64(A8+ld+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A8+ld))) = uint8(aon)
	aCf = *(*int64)(unsafe.Add(a, uint64(b)))
	Zq = aCf + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = Zq
	gu = Zq
	goto ll
nx:
	A3 = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[34])))
	aog = 64
	if guarded && uint64(A3+k9) >= m.MaxMem || !guarded && uint64(A3+k9)|(m.MemSize.Load()-uint64(A3+k9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A3+k9))) = uint8(aog)
	Zm = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33])))
	la = Zm + 1
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33]))) = la
	aoh = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = aoh + 1
	if 32767 <= uint64(Zm) {
		goto ny
	}
	A4 = *(*int64)(unsafe.Add(a, uint64(c)))
	aoj = 66
	if guarded && uint64(A4+la) >= m.MaxMem || !guarded && uint64(A4+la)|(m.MemSize.Load()-uint64(A4+la+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A4+la))) = uint8(aoj)
	Zn = *(*int64)(unsafe.Add(a, uint64(b)))
	lb = Zn + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lb
	if 32766 < uint64(Zn) {
		A6 = lb
		goto aT
	}
	A5 = *(*int64)(unsafe.Add(a, uint64(c)))
	aok = 0
	if guarded && uint64(A5+lb) >= m.MaxMem || !guarded && uint64(A5+lb)|(m.MemSize.Load()-uint64(A5+lb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A5+lb))) = uint8(aok)
	Zo = *(*int64)(unsafe.Add(a, uint64(b)))
	lc = Zo + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lc
	if uint64(Zo) < 32767 {
		goto nw
	}
	A6 = lc
	goto aT
lj:
	A1 = *(*int64)(unsafe.Add(a, uint64(c)))
	aoc = 80
	if guarded && uint64(A1+k7) >= m.MaxMem || !guarded && uint64(A1+k7)|(m.MemSize.Load()-uint64(A1+k7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A1+k7))) = uint8(aoc)
	Zk = *(*int64)(unsafe.Add(a, uint64(b)))
	k8 = Zk + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = k8
	if 32766 < uint64(Zk) {
		Lq = k8
		goto cA
	}
	A2 = *(*int64)(unsafe.Add(a, uint64(c)))
	aod = 4
	if guarded && uint64(A2+k8) >= m.MaxMem || !guarded && uint64(A2+k8)|(m.MemSize.Load()-uint64(A2+k8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A2+k8))) = uint8(aod)
	Zl = *(*int64)(unsafe.Add(a, uint64(b)))
	k9 = Zl + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = k9
	if uint64(Zl) < 32767 {
		goto nx
	}
	Lq = k9
	goto cA
ny:
	aoi = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoi)
	A6 = la
	goto aT
lm:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 3
	goto ln
nz:
	Ba = *(*int64)(unsafe.Add(a, uint64(c)))
	aos = 3
	if guarded && uint64(Ba+le) >= m.MaxMem || !guarded && uint64(Ba+le)|(m.MemSize.Load()-uint64(Ba+le+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ba+le))) = uint8(aos)
	Zu = *(*int64)(unsafe.Add(a, uint64(b)))
	lf = Zu + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lf
	if uint64(Zu) <= 32766 {
		goto nA
	}
	Zw = lf
nB:
	QO = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QO)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QO)
	qG = Zw
	goto ak
lo:
	A9 = *(*int64)(unsafe.Add(a, uint64(c)))
	aor = 32
	if guarded && uint64(A9+gu) >= m.MaxMem || !guarded && uint64(A9+gu)|(m.MemSize.Load()-uint64(A9+gu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A9+gu))) = uint8(aor)
	Zs = *(*int64)(unsafe.Add(a, uint64(b)))
	le = Zs + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = le
	if uint64(Zs) < 32767 {
		goto nz
	}
	Zt = le
	goto lp
nC:
	Bc = *(*int64)(unsafe.Add(a, uint64(c)))
	aou = 54
	if guarded && uint64(Bc+lg) >= m.MaxMem || !guarded && uint64(Bc+lg)|(m.MemSize.Load()-uint64(Bc+lg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bc+lg))) = uint8(aou)
	Zx = *(*int64)(unsafe.Add(a, uint64(b)))
	lh = Zx + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lh
	if uint64(Zx) <= 32766 {
		goto nD
	}
	Zz = lh
nE:
	aow = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aow)
	qG = Zz
	goto ak
nA:
	Bb = *(*int64)(unsafe.Add(a, uint64(c)))
	aot = 66
	if guarded && uint64(Bb+lf) >= m.MaxMem || !guarded && uint64(Bb+lf)|(m.MemSize.Load()-uint64(Bb+lf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bb+lf))) = uint8(aot)
	Zv = *(*int64)(unsafe.Add(a, uint64(b)))
	lg = Zv + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lg
	if uint64(Zv) < 32767 {
		goto nC
	}
	Zw = lg
	goto nB
nF:
	Be = *(*int64)(unsafe.Add(a, uint64(c)))
	aox = 66
	if guarded && uint64(Be+li) >= m.MaxMem || !guarded && uint64(Be+li)|(m.MemSize.Load()-uint64(Be+li+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Be+li))) = uint8(aox)
	ZA = *(*int64)(unsafe.Add(a, uint64(b)))
	lj = ZA + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lj
	if 32767 <= uint64(ZA) {
		qG = lj
		goto ak
	}
	Bf = *(*int64)(unsafe.Add(a, uint64(c)))
	aoy = 254
	if guarded && uint64(Bf+lj) >= m.MaxMem || !guarded && uint64(Bf+lj)|(m.MemSize.Load()-uint64(Bf+lj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bf+lj))) = uint8(aoy)
	ZB = *(*int64)(unsafe.Add(a, uint64(b)))
	lk = ZB + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lk
	if 32766 < uint64(ZB) {
		qG = lk
		goto ak
	}
	Bg = *(*int64)(unsafe.Add(a, uint64(c)))
	aoz = 3
	if guarded && uint64(Bg+lk) >= m.MaxMem || !guarded && uint64(Bg+lk)|(m.MemSize.Load()-uint64(Bg+lk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bg+lk))) = uint8(aoz)
	ZC = *(*int64)(unsafe.Add(a, uint64(b)))
	ll = ZC + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ll
	if 32766 < uint64(ZC) {
		ZE = ll
		goto lq
	}
	Bh = *(*int64)(unsafe.Add(a, uint64(c)))
	aoA = 131
	if guarded && uint64(Bh+ll) >= m.MaxMem || !guarded && uint64(Bh+ll)|(m.MemSize.Load()-uint64(Bh+ll+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bh+ll))) = uint8(aoA)
	aCg = *(*int64)(unsafe.Add(a, uint64(b)))
	ZD = aCg + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ZD
	gv = ZD
	goto lr
nD:
	Bd = *(*int64)(unsafe.Add(a, uint64(c)))
	aov = 136
	if guarded && uint64(Bd+lh) >= m.MaxMem || !guarded && uint64(Bd+lh)|(m.MemSize.Load()-uint64(Bd+lh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bd+lh))) = uint8(aov)
	Zy = *(*int64)(unsafe.Add(a, uint64(b)))
	li = Zy + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = li
	if uint64(Zy) < 32767 {
		goto nF
	}
	Zz = li
	goto nE
ls:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 3
	goto lt
nG:
	Bl = *(*int64)(unsafe.Add(a, uint64(c)))
	aoJ = 63
	if guarded && uint64(Bl+lo) >= m.MaxMem || !guarded && uint64(Bl+lo)|(m.MemSize.Load()-uint64(Bl+lo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bl+lo))) = uint8(aoJ)
	ZJ = *(*int64)(unsafe.Add(a, uint64(b)))
	lp = ZJ + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lp
	if 32766 < uint64(ZJ) {
		Ls = lp
		goto cC
	}
	Bm = *(*int64)(unsafe.Add(a, uint64(c)))
	aoK = 136
	if guarded && uint64(Bm+lp) >= m.MaxMem || !guarded && uint64(Bm+lp)|(m.MemSize.Load()-uint64(Bm+lp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bm+lp))) = uint8(aoK)
	ZK = *(*int64)(unsafe.Add(a, uint64(b)))
	lq = ZK + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lq
	if 32766 < uint64(ZK) {
		Ls = lq
		goto cC
	}
	Bn = *(*int64)(unsafe.Add(a, uint64(c)))
	aoL = 132
	if guarded && uint64(Bn+lq) >= m.MaxMem || !guarded && uint64(Bn+lq)|(m.MemSize.Load()-uint64(Bn+lq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bn+lq))) = uint8(aoL)
	aCh = *(*int64)(unsafe.Add(a, uint64(b)))
	ZL = aCh + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ZL
	gw = ZL
	goto lw
nH:
	Bj = *(*int64)(unsafe.Add(a, uint64(c)))
	aoG = 3
	if guarded && uint64(Bj+lm) >= m.MaxMem || !guarded && uint64(Bj+lm)|(m.MemSize.Load()-uint64(Bj+lm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bj+lm))) = uint8(aoG)
	ZH = *(*int64)(unsafe.Add(a, uint64(b)))
	ln = ZH + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ln
	if 32766 < uint64(ZH) {
		Lr = ln
		goto cB
	}
	Bk = *(*int64)(unsafe.Add(a, uint64(c)))
	aoH = 66
	if guarded && uint64(Bk+ln) >= m.MaxMem || !guarded && uint64(Bk+ln)|(m.MemSize.Load()-uint64(Bk+ln+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bk+ln))) = uint8(aoH)
	ZI = *(*int64)(unsafe.Add(a, uint64(b)))
	lo = ZI + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lo
	if uint64(ZI) < 32767 {
		goto nG
	}
	Lr = lo
	goto cB
lu:
	Bi = *(*int64)(unsafe.Add(a, uint64(c)))
	aoE = 32
	if guarded && uint64(Bi+gv) >= m.MaxMem || !guarded && uint64(Bi+gv)|(m.MemSize.Load()-uint64(Bi+gv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bi+gv))) = uint8(aoE)
	ZF = *(*int64)(unsafe.Add(a, uint64(b)))
	lm = ZF + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lm
	if uint64(ZF) < 32767 {
		goto nH
	}
	ZG = lm
	goto lv
lx:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 8
	goto ly
cD:
	aoQ = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoQ)
	gx = ZO
	goto lz
lA:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 1
	goto lB
cE:
	aoU = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(aoU)
	e6 = ZR
	goto lC
lF:
	Bx = *(*int64)(unsafe.Add(a, uint64(c)))
	ao1 = 224
	if guarded && uint64(Bx+lv) >= m.MaxMem || !guarded && uint64(Bx+lv)|(m.MemSize.Load()-uint64(Bx+lv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bx+lv))) = uint8(ao1)
	ZW = *(*int64)(unsafe.Add(a, uint64(b)))
	lw = ZW + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lw
	if 32766 < uint64(ZW) {
		BA = lw
		goto aV
	}
	By = *(*int64)(unsafe.Add(a, uint64(c)))
	ao2 = 182
	if guarded && uint64(By+lw) >= m.MaxMem || !guarded && uint64(By+lw)|(m.MemSize.Load()-uint64(By+lw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(By+lw))) = uint8(ao2)
	ZX = *(*int64)(unsafe.Add(a, uint64(b)))
	lx = ZX + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lx
	if 32767 <= uint64(ZX) {
		BA = lx
		goto aV
	}
	Bz = *(*int64)(unsafe.Add(a, uint64(c)))
	ao3 = 4
	if guarded && uint64(Bz+lx) >= m.MaxMem || !guarded && uint64(Bz+lx)|(m.MemSize.Load()-uint64(Bz+lx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bz+lx))) = uint8(ao3)
	aCl = *(*int64)(unsafe.Add(a, uint64(b)))
	ZY = aCl + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ZY
	gz = ZY
	goto lG
lD:
	if 32767 < uint64(e6) {
		Bw = e6
		goto aU
	}
	Bs = *(*int64)(unsafe.Add(a, uint64(c)))
	aoW = 167
	if guarded && uint64(Bs+e6) >= m.MaxMem || !guarded && uint64(Bs+e6)|(m.MemSize.Load()-uint64(Bs+e6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bs+e6))) = uint8(aoW)
	aCk = *(*int64)(unsafe.Add(a, uint64(b)))
	ZS = aCk + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ZS
	gy = ZS
	goto lE
lH:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 9
	goto lI
cF:
	ao8 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ao8)
	gA = Z1
	goto lJ
lK:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 3
	goto lL
nI:
	BK = *(*int64)(unsafe.Add(a, uint64(c)))
	apm = 66
	if guarded && uint64(BK+lF) >= m.MaxMem || !guarded && uint64(BK+lF)|(m.MemSize.Load()-uint64(BK+lF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BK+lF))) = uint8(apm)
	aac = *(*int64)(unsafe.Add(a, uint64(b)))
	lG = aac + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lG
	if 32766 < uint64(aac) {
		aae = lG
		goto lQ
	}
	BL = *(*int64)(unsafe.Add(a, uint64(c)))
	apn = 1
	if guarded && uint64(BL+lG) >= m.MaxMem || !guarded && uint64(BL+lG)|(m.MemSize.Load()-uint64(BL+lG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BL+lG))) = uint8(apn)
	aCn = *(*int64)(unsafe.Add(a, uint64(b)))
	aad = aCn + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = aad
	gB = aad
	goto lR
nJ:
	BJ = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[34])))
	apj = 64
	if guarded && uint64(BJ+lE) >= m.MaxMem || !guarded && uint64(BJ+lE)|(m.MemSize.Load()-uint64(BJ+lE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BJ+lE))) = uint8(apj)
	aaa = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33])))
	lF = aaa + 1
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[33]))) = lF
	apk = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[42]))) = apk + 1
	if uint64(aaa) < 32767 {
		goto nI
	}
	aab = lF
	goto lP
lM:
	Iv = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iv)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iv)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iv)
	qH = gA
	goto al
nK:
	BF = *(*int64)(unsafe.Add(a, uint64(c)))
	apc = 66
	if guarded && uint64(BF+lA) >= m.MaxMem || !guarded && uint64(BF+lA)|(m.MemSize.Load()-uint64(BF+lA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BF+lA))) = uint8(apc)
	Z5 = *(*int64)(unsafe.Add(a, uint64(b)))
	lB = Z5 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lB
	if uint64(Z5) <= 32766 {
		goto nL
	}
	Z7 = lB
nM:
	ape = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ape)
	qH = Z7
	goto al
lN:
	BE = *(*int64)(unsafe.Add(a, uint64(c)))
	apb = 3
	if guarded && uint64(BE+lz) >= m.MaxMem || !guarded && uint64(BE+lz)|(m.MemSize.Load()-uint64(BE+lz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BE+lz))) = uint8(apb)
	Z3 = *(*int64)(unsafe.Add(a, uint64(b)))
	lA = Z3 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lA
	if uint64(Z3) < 32767 {
		goto nK
	}
	Z4 = lA
	goto lO
nN:
	BH = *(*int64)(unsafe.Add(a, uint64(c)))
	apf = 83
	if guarded && uint64(BH+lC) >= m.MaxMem || !guarded && uint64(BH+lC)|(m.MemSize.Load()-uint64(BH+lC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BH+lC))) = uint8(apf)
	Z8 = *(*int64)(unsafe.Add(a, uint64(b)))
	lD = Z8 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lD
	if 32766 < uint64(Z8) {
		qH = lD
		goto al
	}
	BI = *(*int64)(unsafe.Add(a, uint64(c)))
	apg = 4
	if guarded && uint64(BI+lD) >= m.MaxMem || !guarded && uint64(BI+lD)|(m.MemSize.Load()-uint64(BI+lD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BI+lD))) = uint8(apg)
	Z9 = *(*int64)(unsafe.Add(a, uint64(b)))
	lE = Z9 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lE
	if uint64(Z9) < 32767 {
		goto nJ
	}
	qH = lE
	goto al
nL:
	BG = *(*int64)(unsafe.Add(a, uint64(c)))
	apd = 0
	if guarded && uint64(BG+lB) >= m.MaxMem || !guarded && uint64(BG+lB)|(m.MemSize.Load()-uint64(BG+lB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BG+lB))) = uint8(apd)
	Z6 = *(*int64)(unsafe.Add(a, uint64(b)))
	lC = Z6 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lC
	if uint64(Z6) < 32767 {
		goto nN
	}
	Z7 = lC
	goto nM
lS:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 3
	goto lT
nO:
	BN = *(*int64)(unsafe.Add(a, uint64(c)))
	apr = 3
	if guarded && uint64(BN+lH) >= m.MaxMem || !guarded && uint64(BN+lH)|(m.MemSize.Load()-uint64(BN+lH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BN+lH))) = uint8(apr)
	aah = *(*int64)(unsafe.Add(a, uint64(b)))
	lI = aah + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lI
	if uint64(aah) <= 32766 {
		goto nP
	}
	aaj = lI
nQ:
	Iw = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iw)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iw)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Iw)
	qI = aaj
	goto am
lU:
	BM = *(*int64)(unsafe.Add(a, uint64(c)))
	apq = 32
	if guarded && uint64(BM+gB) >= m.MaxMem || !guarded && uint64(BM+gB)|(m.MemSize.Load()-uint64(BM+gB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BM+gB))) = uint8(apq)
	aaf = *(*int64)(unsafe.Add(a, uint64(b)))
	lH = aaf + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lH
	if uint64(aaf) < 32767 {
		goto nO
	}
	aag = lH
	goto lV
nR:
	BP = *(*int64)(unsafe.Add(a, uint64(c)))
	apt = 55
	if guarded && uint64(BP+lJ) >= m.MaxMem || !guarded && uint64(BP+lJ)|(m.MemSize.Load()-uint64(BP+lJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BP+lJ))) = uint8(apt)
	aak = *(*int64)(unsafe.Add(a, uint64(b)))
	lK = aak + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lK
	if uint64(aak) <= 32766 {
		goto nS
	}
	aam = lK
nT:
	QQ = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QQ)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QQ)
	qI = aam
	goto am
nP:
	BO = *(*int64)(unsafe.Add(a, uint64(c)))
	aps = 66
	if guarded && uint64(BO+lI) >= m.MaxMem || !guarded && uint64(BO+lI)|(m.MemSize.Load()-uint64(BO+lI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BO+lI))) = uint8(aps)
	aai = *(*int64)(unsafe.Add(a, uint64(b)))
	lJ = aai + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lJ
	if uint64(aai) < 32767 {
		goto nR
	}
	aaj = lJ
	goto nQ
nU:
	BR = *(*int64)(unsafe.Add(a, uint64(c)))
	apv = 66
	if guarded && uint64(BR+lL) >= m.MaxMem || !guarded && uint64(BR+lL)|(m.MemSize.Load()-uint64(BR+lL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BR+lL))) = uint8(apv)
	aan = *(*int64)(unsafe.Add(a, uint64(b)))
	lM = aan + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lM
	if 32767 <= uint64(aan) {
		aas = lM
		goto cS
	}
	BS = *(*int64)(unsafe.Add(a, uint64(c)))
	apw = 255
	if guarded && uint64(BS+lM) >= m.MaxMem || !guarded && uint64(BS+lM)|(m.MemSize.Load()-uint64(BS+lM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BS+lM))) = uint8(apw)
	aao = *(*int64)(unsafe.Add(a, uint64(b)))
	lN = aao + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lN
	if 32766 < uint64(aao) {
		aas = lN
		goto cS
	}
	BT = *(*int64)(unsafe.Add(a, uint64(c)))
	apx = 1
	if guarded && uint64(BT+lN) >= m.MaxMem || !guarded && uint64(BT+lN)|(m.MemSize.Load()-uint64(BT+lN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BT+lN))) = uint8(apx)
	aap = *(*int64)(unsafe.Add(a, uint64(b)))
	lO = aap + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lO
	if 32767 <= uint64(aap) {
		qI = lO
		goto am
	}
	BU = *(*int64)(unsafe.Add(a, uint64(c)))
	apy = 131
	if guarded && uint64(BU+lO) >= m.MaxMem || !guarded && uint64(BU+lO)|(m.MemSize.Load()-uint64(BU+lO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BU+lO))) = uint8(apy)
	aaq = *(*int64)(unsafe.Add(a, uint64(b)))
	lP = aaq + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lP
	if 32766 < uint64(aaq) {
		aat = lP
		goto lW
	}
	BV = *(*int64)(unsafe.Add(a, uint64(c)))
	apz = 134
	if guarded && uint64(BV+lP) >= m.MaxMem || !guarded && uint64(BV+lP)|(m.MemSize.Load()-uint64(BV+lP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BV+lP))) = uint8(apz)
	aCo = *(*int64)(unsafe.Add(a, uint64(b)))
	aar = aCo + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = aar
	gC = aar
	goto lX
nS:
	BQ = *(*int64)(unsafe.Add(a, uint64(c)))
	apu = 136
	if guarded && uint64(BQ+lK) >= m.MaxMem || !guarded && uint64(BQ+lK)|(m.MemSize.Load()-uint64(BQ+lK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BQ+lK))) = uint8(apu)
	aal = *(*int64)(unsafe.Add(a, uint64(b)))
	lL = aal + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = lL
	if uint64(aal) < 32767 {
		goto nU
	}
	aam = lL
	goto nT
cS:
	apA = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apA)
	qI = aas
	goto am
lY:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 11
	goto lZ
aW:
	apI = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apI)
	lS = Lt
	goto l1
l0:
	apE = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apE)
	Lt = gC
	goto aW
l2:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 3
	goto l3
nV:
	B8 = *(*int64)(unsafe.Add(a, uint64(c)))
	apW = 255
	if guarded && uint64(B8+qR) >= m.MaxMem || !guarded && uint64(B8+qR)|(m.MemSize.Load()-uint64(B8+qR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B8+qR))) = uint8(apW)
	aaG = *(*int64)(unsafe.Add(a, uint64(b)))
	qS = aaG + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qS
	if 32767 <= uint64(aaG) {
		goto l6
	}
	B9 = *(*int64)(unsafe.Add(a, uint64(c)))
	apX = 63
	if guarded && uint64(B9+qS) >= m.MaxMem || !guarded && uint64(B9+qS)|(m.MemSize.Load()-uint64(B9+qS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B9+qS))) = uint8(apX)
	aCq = *(*int64)(unsafe.Add(a, uint64(b)))
	aaH = aCq + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = aaH
	gD = aaH
	goto l7
nW:
	B0 = *(*int64)(unsafe.Add(a, uint64(c)))
	apM = 3
	if guarded && uint64(B0+qJ) >= m.MaxMem || !guarded && uint64(B0+qJ)|(m.MemSize.Load()-uint64(B0+qJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B0+qJ))) = uint8(apM)
	aay = *(*int64)(unsafe.Add(a, uint64(b)))
	qK = aay + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qK
	if uint64(aay) <= 32766 {
		goto nX
	}
nY:
	vX = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(vX)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(vX)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(vX)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(vX)
	goto Q
l4:
	BZ = *(*int64)(unsafe.Add(a, uint64(c)))
	apL = 32
	if guarded && uint64(BZ+lS) >= m.MaxMem || !guarded && uint64(BZ+lS)|(m.MemSize.Load()-uint64(BZ+lS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BZ+lS))) = uint8(apL)
	aax = *(*int64)(unsafe.Add(a, uint64(b)))
	qJ = aax + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qJ
	if uint64(aax) < 32767 {
		goto nW
	}
	goto l5
nZ:
	B2 = *(*int64)(unsafe.Add(a, uint64(c)))
	apO = 255
	if guarded && uint64(B2+qL) >= m.MaxMem || !guarded && uint64(B2+qL)|(m.MemSize.Load()-uint64(B2+qL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B2+qL))) = uint8(apO)
	aaA = *(*int64)(unsafe.Add(a, uint64(b)))
	qM = aaA + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qM
	if uint64(aaA) <= 32766 {
		goto n0
	}
n1:
	Ix = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Ix)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Ix)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(Ix)
	goto Q
nX:
	B1 = *(*int64)(unsafe.Add(a, uint64(c)))
	apN = 66
	if guarded && uint64(B1+qK) >= m.MaxMem || !guarded && uint64(B1+qK)|(m.MemSize.Load()-uint64(B1+qK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B1+qK))) = uint8(apN)
	aaz = *(*int64)(unsafe.Add(a, uint64(b)))
	qL = aaz + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qL
	if uint64(aaz) < 32767 {
		goto nZ
	}
	goto nY
n2:
	B4 = *(*int64)(unsafe.Add(a, uint64(c)))
	apQ = 255
	if guarded && uint64(B4+qN) >= m.MaxMem || !guarded && uint64(B4+qN)|(m.MemSize.Load()-uint64(B4+qN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B4+qN))) = uint8(apQ)
	aaC = *(*int64)(unsafe.Add(a, uint64(b)))
	qO = aaC + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qO
	if uint64(aaC) <= 32766 {
		goto n3
	}
n4:
	QR = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QR)
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(QR)
	goto Q
n0:
	B3 = *(*int64)(unsafe.Add(a, uint64(c)))
	apP = 255
	if guarded && uint64(B3+qM) >= m.MaxMem || !guarded && uint64(B3+qM)|(m.MemSize.Load()-uint64(B3+qM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B3+qM))) = uint8(apP)
	aaB = *(*int64)(unsafe.Add(a, uint64(b)))
	qN = aaB + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qN
	if uint64(aaB) < 32767 {
		goto n2
	}
	goto n1
n5:
	B6 = *(*int64)(unsafe.Add(a, uint64(c)))
	apS = 255
	if guarded && uint64(B6+qP) >= m.MaxMem || !guarded && uint64(B6+qP)|(m.MemSize.Load()-uint64(B6+qP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B6+qP))) = uint8(apS)
	aaE = *(*int64)(unsafe.Add(a, uint64(b)))
	qQ = aaE + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qQ
	if 32767 <= uint64(aaE) {
		goto n6
	}
	B7 = *(*int64)(unsafe.Add(a, uint64(c)))
	apU = 255
	if guarded && uint64(B7+qQ) >= m.MaxMem || !guarded && uint64(B7+qQ)|(m.MemSize.Load()-uint64(B7+qQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B7+qQ))) = uint8(apU)
	aaF = *(*int64)(unsafe.Add(a, uint64(b)))
	qR = aaF + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qR
	if uint64(aaF) < 32767 {
		goto nV
	}
	goto Q
n3:
	B5 = *(*int64)(unsafe.Add(a, uint64(c)))
	apR = 255
	if guarded && uint64(B5+qO) >= m.MaxMem || !guarded && uint64(B5+qO)|(m.MemSize.Load()-uint64(B5+qO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B5+qO))) = uint8(apR)
	aaD = *(*int64)(unsafe.Add(a, uint64(b)))
	qP = aaD + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = qP
	if uint64(aaD) < 32767 {
		goto n5
	}
	goto n4
n6:
	apT = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(apT)
	goto Q
l8:
	Ca = *(*int64)(unsafe.Add(a, uint64(c)))
	apZ = 131
	if guarded && uint64(Ca+gD) >= m.MaxMem || !guarded && uint64(Ca+gD)|(m.MemSize.Load()-uint64(Ca+gD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ca+gD))) = uint8(apZ)
	aCs = *(*int64)(unsafe.Add(a, uint64(b)))
	aaI = aCs + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = aaI
	lT = aaI
	goto l9
ma:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 3
	goto mb
cG:
	ap4 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ap4)
	goto mc
cH:
	ap8 = 0
	*(*uint8)(unsafe.Add(a, uint64(i))) = uint8(ap8)
	goto md
me:
	Cf = *(*int64)(unsafe.Add(a, uint64(c)))
	aqa = 11
	if guarded && uint64(Cf+qW) >= m.MaxMem || !guarded && uint64(Cf+qW)|(m.MemSize.Load()-uint64(Cf+qW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cf+qW))) = uint8(aqa)
	aCx = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(b))) = aCx + 1
	goto mf
mh:
	QS = base.I32_wrap_i64(Lu)
	m.StepsLeft = d - 1
	Fn18021(m, c, 55, 3, QS, (QS+37)&255)
	a = m.M
	d = m.StepsLeft
	goto mi
mk:
	m.StepsLeft = d - 1
	Fn18022(m, c, base.I32_wrap_i64(Lv))
	a = m.M
	d = m.StepsLeft
	goto ml
mm:
	m.StepsLeft = d - 1
	Fn18021(m, c, 55, 3, 35, 69)
	a = m.M
	d = m.StepsLeft
	goto mn
mo:
	m.StepsLeft = d - 1
	Fn18021(m, c, 62, 2, 33, 12)
	a = m.M
	d = m.StepsLeft
	goto mp
cI:
	aqk = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqk)
	e7 = aaP
	goto mq
mr:
	Cj = *(*int64)(unsafe.Add(a, uint64(c)))
	aqm = 167
	if guarded && uint64(Cj+e7) >= m.MaxMem || !guarded && uint64(Cj+e7)|(m.MemSize.Load()-uint64(Cj+e7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cj+e7))) = uint8(aqm)
	aCB = *(*int64)(unsafe.Add(a, uint64(c)+8))
	aaQ = aCB + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aaQ
	gE = aaQ
	goto cJ
ms:
	*(*int32)(unsafe.Add(a, uint64(c)+uint64(_consts[61]))) = 4
	goto mt
mv:
	Cn = *(*int64)(unsafe.Add(a, uint64(c)))
	aqu = 3
	if guarded && uint64(Cn+qZ) >= m.MaxMem || !guarded && uint64(Cn+qZ)|(m.MemSize.Load()-uint64(Cn+qZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cn+qZ))) = uint8(aqu)
	aaU = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q0 = aaU + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q0
	if 32767 <= uint64(aaU) {
		goto cK
	}
	Co = *(*int64)(unsafe.Add(a, uint64(c)))
	aqv = 128
	if guarded && uint64(Co+q0) >= m.MaxMem || !guarded && uint64(Co+q0)|(m.MemSize.Load()-uint64(Co+q0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Co+q0))) = uint8(aqv)
	aaV = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q1 = aaV + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q1
	if 32767 <= uint64(aaV) {
		goto cK
	}
	Cp = *(*int64)(unsafe.Add(a, uint64(c)))
	aqw = 2
	if guarded && uint64(Cp+q1) >= m.MaxMem || !guarded && uint64(Cp+q1)|(m.MemSize.Load()-uint64(Cp+q1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cp+q1))) = uint8(aqw)
	aCC = *(*int64)(unsafe.Add(a, uint64(c)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aCC + 1
	goto mw
mu:
	aqp = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqp)
	goto aX
mx:
	*(*int32)(unsafe.Add(a, uint64(c)+uint64(_consts[61]))) = 1
	goto my
cL:
	aqB = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqB)
	e8 = aaY
	goto mz
mA:
	Cs = *(*int64)(unsafe.Add(a, uint64(c)))
	aqD = 167
	if guarded && uint64(Cs+e8) >= m.MaxMem || !guarded && uint64(Cs+e8)|(m.MemSize.Load()-uint64(Cs+e8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cs+e8))) = uint8(aqD)
	aCE = *(*int64)(unsafe.Add(a, uint64(c)+8))
	aaZ = aCE + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aaZ
	gF = aaZ
	goto cM
mB:
	*(*int32)(unsafe.Add(a, uint64(c)+uint64(_consts[61]))) = 9
	goto mC
mE:
	Cw = *(*int64)(unsafe.Add(a, uint64(c)))
	aqL = 3
	if guarded && uint64(Cw+q4) >= m.MaxMem || !guarded && uint64(Cw+q4)|(m.MemSize.Load()-uint64(Cw+q4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cw+q4))) = uint8(aqL)
	aa3 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q5 = aa3 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q5
	gG = c + 7868
	if 32767 <= uint64(aa3) {
		gH = gG
		goto aZ
	}
	Cx = *(*int64)(unsafe.Add(a, uint64(c)))
	aqM = 128
	if guarded && uint64(Cx+q5) >= m.MaxMem || !guarded && uint64(Cx+q5)|(m.MemSize.Load()-uint64(Cx+q5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cx+q5))) = uint8(aqM)
	aa4 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q6 = aa4 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q6
	if uint64(aa4) <= 32766 {
		goto n7
	}
n8:
	aqO = 0
	if guarded && uint64(gG) >= m.MaxMem || !guarded && uint64(gG)|(m.MemSize.Load()-uint64(gG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(gG))) = uint8(aqO)
	gH = gG
	goto aZ
mD:
	aqG = 0
	*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[60]))) = uint8(aqG)
	goto aY
n9:
	Cz = *(*int64)(unsafe.Add(a, uint64(c)))
	aqP = 182
	if guarded && uint64(Cz+q7) >= m.MaxMem || !guarded && uint64(Cz+q7)|(m.MemSize.Load()-uint64(Cz+q7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cz+q7))) = uint8(aqP)
	aa6 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q8 = aa6 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q8
	if 32767 <= uint64(aa6) {
		gH = gG
		goto aZ
	}
	CA = *(*int64)(unsafe.Add(a, uint64(c)))
	aqQ = 4
	if guarded && uint64(CA+q8) >= m.MaxMem || !guarded && uint64(CA+q8)|(m.MemSize.Load()-uint64(CA+q8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CA+q8))) = uint8(aqQ)
	aCF = *(*int64)(unsafe.Add(a, uint64(c)+8))
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = aCF + 1
	goto mF
n7:
	Cy = *(*int64)(unsafe.Add(a, uint64(c)))
	aqN = 224
	if guarded && uint64(Cy+q6) >= m.MaxMem || !guarded && uint64(Cy+q6)|(m.MemSize.Load()-uint64(Cy+q6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cy+q6))) = uint8(aqN)
	aa5 = *(*int64)(unsafe.Add(a, uint64(c)+8))
	q7 = aa5 + 1
	*(*int64)(unsafe.Add(a, uint64(c)+8)) = q7
	if uint64(aa5) < 32767 {
		goto n9
	}
	goto n8
mG:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 3
	goto mH
mI:
	CD = *(*int64)(unsafe.Add(a, uint64(c)))
	aqW = 66
	if guarded && uint64(CD+l6) >= m.MaxMem || !guarded && uint64(CD+l6)|(m.MemSize.Load()-uint64(CD+l6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CD+l6))) = uint8(aqW)
	aa9 = *(*int64)(unsafe.Add(a, uint64(b)))
	l7 = aa9 + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = l7
	if 32766 < uint64(aa9) {
		Lx = l7
		goto cO
	}
	CE = *(*int64)(unsafe.Add(a, uint64(c)))
	aqX = 8
	if guarded && uint64(CE+l7) >= m.MaxMem || !guarded && uint64(CE+l7)|(m.MemSize.Load()-uint64(CE+l7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CE+l7))) = uint8(aqX)
	aba = *(*int64)(unsafe.Add(a, uint64(b)))
	l8 = aba + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = l8
	if 32766 < uint64(aba) {
		Lx = l8
		goto cO
	}
	CF = *(*int64)(unsafe.Add(a, uint64(c)))
	aqY = 134
	if guarded && uint64(CF+l8) >= m.MaxMem || !guarded && uint64(CF+l8)|(m.MemSize.Load()-uint64(CF+l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CF+l8))) = uint8(aqY)
	aCG = *(*int64)(unsafe.Add(a, uint64(b)))
	abb = aCG + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = abb
	l9 = abb
	goto mJ
mK:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[56]))) = 5
	goto mL
oa:
	CH = *(*int64)(unsafe.Add(a, uint64(c)))
	aq3 = 5
	if guarded && uint64(CH+q9) >= m.MaxMem || !guarded && uint64(CH+q9)|(m.MemSize.Load()-uint64(CH+q9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CH+q9))) = uint8(aq3)
	abd = *(*int64)(unsafe.Add(a, uint64(b)))
	ra = abd + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = ra
	if 32766 < uint64(abd) {
		goto cP
	}
	CI = *(*int64)(unsafe.Add(a, uint64(c)))
	aq4 = 132
	if guarded && uint64(CI+ra) >= m.MaxMem || !guarded && uint64(CI+ra)|(m.MemSize.Load()-uint64(CI+ra+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CI+ra))) = uint8(aq4)
	abe = *(*int64)(unsafe.Add(a, uint64(b)))
	rb = abe + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = rb
	if 32766 < uint64(abe) {
		goto cP
	}
	CJ = *(*int64)(unsafe.Add(a, uint64(c)))
	aq5 = 11
	if guarded && uint64(CJ+rb) >= m.MaxMem || !guarded && uint64(CJ+rb)|(m.MemSize.Load()-uint64(CJ+rb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CJ+rb))) = uint8(aq5)
	aCH = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(b))) = aCH + 1
	goto mO
mM:
	CG = *(*int64)(unsafe.Add(a, uint64(c)))
	aq1 = 32
	if guarded && uint64(CG+l9) >= m.MaxMem || !guarded && uint64(CG+l9)|(m.MemSize.Load()-uint64(CG+l9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CG+l9))) = uint8(aq1)
	abc = *(*int64)(unsafe.Add(a, uint64(b)))
	q9 = abc + 1
	*(*int64)(unsafe.Add(a, uint64(b))) = q9
	if uint64(abc) < 32767 {
		goto oa
	}
	goto mN
mP:
	QT = 4
	QU = *(*int32)(unsafe.Add(a, uint64(c)+uint64(_consts[61])))
	if uint32(QU) <= uint32(QT) {
		goto ob
	}
	vY = QU
oc:
	aq8 = int32(*(*uint8)(unsafe.Add(a, uint64(c)+uint64(_consts[55]))))
	if aq8 != 0 {
		goto od
	}
	aCK = *(*int64)(unsafe.Add(a, uint64(c)+32))
	iA = vY - 3
	ab = aCK
oe:
	CU = *(*int64)(unsafe.Add(a, uint64(c)))
	v1 = 128
	arc = iA | v1
	if guarded && uint64(ab+CU) >= m.MaxMem || !guarded && uint64(ab+CU)|(m.MemSize.Load()-uint64(ab+CU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ab+CU))) = uint8(arc)
	CV = *(*int64)(unsafe.Add(a, uint64(c)))
	ard = int32(uint32(iA)>>7) | v1
	if guarded && uint64(CV+ab+1) >= m.MaxMem || !guarded && uint64(CV+ab+1)|(m.MemSize.Load()-uint64(CV+ab+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CV+ab+1))) = uint8(ard)
	CW = *(*int64)(unsafe.Add(a, uint64(c)))
	are = int32(uint32(iA)>>14) | v1
	if guarded && uint64(CW+ab+2) >= m.MaxMem || !guarded && uint64(CW+ab+2)|(m.MemSize.Load()-uint64(CW+ab+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CW+ab+2))) = uint8(are)
	CX = *(*int64)(unsafe.Add(a, uint64(c)))
	arf = int32(uint32(iA)>>21) | v1
	if guarded && uint64(CX+ab+3) >= m.MaxMem || !guarded && uint64(CX+ab+3)|(m.MemSize.Load()-uint64(CX+ab+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CX+ab+3))) = uint8(arf)
	CY = *(*int64)(unsafe.Add(a, uint64(c)))
	arg = int32(uint32(iA) >> 28)
	if guarded && uint64(CY+ab+4) >= m.MaxMem || !guarded && uint64(CY+ab+4)|(m.MemSize.Load()-uint64(CY+ab+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CY+ab+4))) = uint8(arg)
	goto mQ
ob:
	vY = QT
	goto oc
od:
	ah = *(*int64)(unsafe.Add(a, uint64(c)+32))
	CK = *(*int64)(unsafe.Add(a, uint64(c)))
	QV = 79
	oU = vY + 1
	if uint32(QV) <= uint32(oU) {
		goto of
	}
	QW = oU
og:
	vZ = 128
	aq9 = QW + 124 | vZ
	if guarded && uint64(ah+CK) >= m.MaxMem || !guarded && uint64(ah+CK)|(m.MemSize.Load()-uint64(ah+CK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ah+CK))) = uint8(aq9)
	CL = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(ah+CL+1) >= m.MaxMem || !guarded && uint64(ah+CL+1)|(m.MemSize.Load()-uint64(ah+CL+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ah+CL+1))) = uint8(vZ)
	CM = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(ah+CM+2) >= m.MaxMem || !guarded && uint64(ah+CM+2)|(m.MemSize.Load()-uint64(ah+CM+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ah+CM+2))) = uint8(vZ)
	CN = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(ah+CN+3) >= m.MaxMem || !guarded && uint64(ah+CN+3)|(m.MemSize.Load()-uint64(ah+CN+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ah+CN+3))) = uint8(vZ)
	CO = *(*int64)(unsafe.Add(a, uint64(c)))
	ara = 0
	if guarded && uint64(ah+CO+4) >= m.MaxMem || !guarded && uint64(ah+CO+4)|(m.MemSize.Load()-uint64(ah+CO+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ah+CO+4))) = uint8(ara)
	aCI = *(*int64)(unsafe.Add(a, uint64(c)+32))
	ai = aCI + 6
	CP = *(*int64)(unsafe.Add(a, uint64(c)))
	QX = 79
	if uint32(oU) <= uint32(QX) {
		goto oh
	}
	IA = oU
oi:
	if 119 <= uint32(IA) {
		goto oj
	}
	QY = IA
ok:
	v0 = 128
	arb = QY + 49 | v0
	if guarded && uint64(ai+CP) >= m.MaxMem || !guarded && uint64(ai+CP)|(m.MemSize.Load()-uint64(ai+CP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ai+CP))) = uint8(arb)
	CQ = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(CQ+ai+1) >= m.MaxMem || !guarded && uint64(CQ+ai+1)|(m.MemSize.Load()-uint64(CQ+ai+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CQ+ai+1))) = uint8(v0)
	CR = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(CR+ai+2) >= m.MaxMem || !guarded && uint64(CR+ai+2)|(m.MemSize.Load()-uint64(CR+ai+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CR+ai+2))) = uint8(v0)
	CS = *(*int64)(unsafe.Add(a, uint64(c)))
	if guarded && uint64(CS+ai+3) >= m.MaxMem || !guarded && uint64(CS+ai+3)|(m.MemSize.Load()-uint64(CS+ai+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CS+ai+3))) = uint8(v0)
	CT = *(*int64)(unsafe.Add(a, uint64(c)))
	QZ = 0
	if guarded && uint64(CT+ai+4) >= m.MaxMem || !guarded && uint64(CT+ai+4)|(m.MemSize.Load()-uint64(CT+ai+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CT+ai+4))) = uint8(QZ)
	Q0 = vY - 118
	if uint32(Q0) <= uint32(oU) {
		goto ol
	}
	Q1 = QZ
om:
	aCJ = *(*int64)(unsafe.Add(a, uint64(c)+32))
	iA = Q1
	ab = aCJ + 12
	goto oe
of:
	QW = QV
	goto og
oh:
	IA = QX
	goto oi
oj:
	QY = 119
	goto ok
ol:
	Q1 = Q0
	goto om
mR:
	CZ = *(*int64)(unsafe.Add(a, uint64(c)))
	aCL = *(*int64)(unsafe.Add(a, uint64(b)))
	oV = base.I32_wrap_i64(aCL-K) - 5
	v2 = 128
	ari = oV | v2
	if guarded && uint64(CZ+K) >= m.MaxMem || !guarded && uint64(CZ+K)|(m.MemSize.Load()-uint64(CZ+K+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CZ+K))) = uint8(ari)
	C0 = *(*int64)(unsafe.Add(a, uint64(c)))
	arj = int32(uint32(oV)>>7) | v2
	if guarded && uint64(C0+K+1) >= m.MaxMem || !guarded && uint64(C0+K+1)|(m.MemSize.Load()-uint64(C0+K+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C0+K+1))) = uint8(arj)
	C1 = *(*int64)(unsafe.Add(a, uint64(c)))
	ark = int32(uint32(oV)>>14) | v2
	if guarded && uint64(C1+K+2) >= m.MaxMem || !guarded && uint64(C1+K+2)|(m.MemSize.Load()-uint64(C1+K+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C1+K+2))) = uint8(ark)
	C2 = *(*int64)(unsafe.Add(a, uint64(c)))
	arl = int32(uint32(oV)>>21) | v2
	if guarded && uint64(C2+K+3) >= m.MaxMem || !guarded && uint64(C2+K+3)|(m.MemSize.Load()-uint64(C2+K+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C2+K+3))) = uint8(arl)
	C3 = *(*int64)(unsafe.Add(a, uint64(c)))
	arm = int32(uint32(oV) >> 28)
	if guarded && uint64(C3+K+4) >= m.MaxMem || !guarded && uint64(C3+K+4)|(m.MemSize.Load()-uint64(C3+K+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C3+K+4))) = uint8(arm)
	goto mS
on:
	aru = 0
	if !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+18)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(ao)+16)) = uint16(aru)
	arv = 1
	*(*uint8)(unsafe.Add(a, uint64(ao)+8)) = uint8(arv)
	aCQ = *(*int64)(unsafe.Add(a, uint64(b)))
	*(*int64)(unsafe.Add(a, uint64(ao))) = aCQ
	ma = p
	rc = J0
	rd = J1
	oX = Im
	iB = In
	re = J2
	Ly = J3
	rf = J5
	Lz = J6
	bI = J7
	rg = J8
	LA = n
	LB = ag
	LC = J9
	rh = Ka
	ri = Kb
	rj = Kc
	rk = Kd
	rl = Ke
	mb = Kf
	LD = Kg
	rm = Kh
	rn = Ki
	ro = Kj
	rp = Kk
	rq = Kl
	rr = Km
	rs = Kn
	rt = Ko
	ru = Kp
	rv = Kq
	rw = Kr
	rx = Ks
	ry = Kt
	rz = Ku
	rA = Kv
	rB = Kw
	rC = Kx
	rD = Ky
	rE = Kz
	rF = KA
	rG = KB
	rH = KC
	rI = KD
	rJ = KE
	rK = KF
	rL = KG
	rM = KH
	rN = KI
	rO = KJ
	rP = KK
	rQ = KL
	rR = KM
	rS = KN
	rT = KO
	rU = KP
	rV = KQ
	rW = KR
	rX = KS
	rY = KT
	rZ = KU
	r0 = KV
	r1 = KW
	r2 = KX
	r3 = KY
	r4 = KZ
	r5 = K0
	r6 = K1
	r7 = K2
	r8 = K3
	r9 = K4
	sa = K5
	sb = K6
	C9 = K7
	Da = K8
	Db = K9
	Dc = La
	Dd = Lb
	De = Lc
	Df = Ld
	v4 = Io
	v5 = Ip
	IB = Iq
	goto bv
iE:
	C4 = *(*int64)(unsafe.Add(a, uint64(c)))
	aCM = *(*int64)(unsafe.Add(a, uint64(b)))
	oW = base.I32_wrap_i64(aCM-V) - 5
	v3 = 128
	aro = oW | v3
	if guarded && uint64(C4+V) >= m.MaxMem || !guarded && uint64(C4+V)|(m.MemSize.Load()-uint64(C4+V+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C4+V))) = uint8(aro)
	C5 = *(*int64)(unsafe.Add(a, uint64(c)))
	arp = int32(uint32(oW)>>7) | v3
	if guarded && uint64(C5+V+1) >= m.MaxMem || !guarded && uint64(C5+V+1)|(m.MemSize.Load()-uint64(C5+V+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C5+V+1))) = uint8(arp)
	C6 = *(*int64)(unsafe.Add(a, uint64(c)))
	arq = int32(uint32(oW)>>14) | v3
	if guarded && uint64(C6+V+2) >= m.MaxMem || !guarded && uint64(C6+V+2)|(m.MemSize.Load()-uint64(C6+V+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C6+V+2))) = uint8(arq)
	C7 = *(*int64)(unsafe.Add(a, uint64(c)))
	arr = int32(uint32(oW)>>21) | v3
	if guarded && uint64(C7+V+3) >= m.MaxMem || !guarded && uint64(C7+V+3)|(m.MemSize.Load()-uint64(C7+V+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C7+V+3))) = uint8(arr)
	C8 = *(*int64)(unsafe.Add(a, uint64(c)))
	ars = int32(uint32(oW) >> 28)
	if guarded && uint64(C8+V+4) >= m.MaxMem || !guarded && uint64(C8+V+4)|(m.MemSize.Load()-uint64(C8+V+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C8+V+4))) = uint8(ars)
	art = int32(*(*uint8)(unsafe.Add(a, uint64(i))))
	if art != 0 {
		goto on
	}
	goto iF
fO:
	m.StepsLeft = d - 1
	Fn18003(m, e, ap, h+484)
	a = m.M
	d = m.StepsLeft
	goto fP
fU:
	Dv = *(*int64)(unsafe.Add(a, uint64(f)))
	asb = 126
	if guarded && uint64(Dv+mq) >= m.MaxMem || !guarded && uint64(Dv+mq)|(m.MemSize.Load()-uint64(Dv+mq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dv+mq))) = uint8(asb)
	abw = *(*int64)(unsafe.Add(a, uint64(g)))
	mr = abw + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mr
	if 32766 < uint64(abw) {
		MX = mr
		goto bD
	}
	Dw = *(*int64)(unsafe.Add(a, uint64(f)))
	asc = 126
	if guarded && uint64(Dw+mr) >= m.MaxMem || !guarded && uint64(Dw+mr)|(m.MemSize.Load()-uint64(Dw+mr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dw+mr))) = uint8(asc)
	abx = *(*int64)(unsafe.Add(a, uint64(g)))
	ms = abx + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = ms
	if 32766 < uint64(abx) {
		DI = ms
		goto aw
	}
	Dx = *(*int64)(unsafe.Add(a, uint64(f)))
	asd = 126
	if guarded && uint64(Dx+ms) >= m.MaxMem || !guarded && uint64(Dx+ms)|(m.MemSize.Load()-uint64(Dx+ms+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dx+ms))) = uint8(asd)
	aby = *(*int64)(unsafe.Add(a, uint64(g)))
	mt = aby + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mt
	if 32766 < uint64(aby) {
		DJ = mt
		goto ax
	}
	Dy = *(*int64)(unsafe.Add(a, uint64(f)))
	ase = 126
	if guarded && uint64(Dy+mt) >= m.MaxMem || !guarded && uint64(Dy+mt)|(m.MemSize.Load()-uint64(Dy+mt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dy+mt))) = uint8(ase)
	abz = *(*int64)(unsafe.Add(a, uint64(g)))
	mu = abz + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mu
	if 32766 < uint64(abz) {
		sd = mu
		goto Y
	}
	Dz = *(*int64)(unsafe.Add(a, uint64(f)))
	asf = 1
	if guarded && uint64(Dz+mu) >= m.MaxMem || !guarded && uint64(Dz+mu)|(m.MemSize.Load()-uint64(Dz+mu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dz+mu))) = uint8(asf)
	abA = *(*int64)(unsafe.Add(a, uint64(g)))
	mv = abA + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mv
	if 32766 < uint64(abA) {
		MY = mv
		goto bE
	}
	DA = *(*int64)(unsafe.Add(a, uint64(f)))
	asg = 126
	if guarded && uint64(DA+mv) >= m.MaxMem || !guarded && uint64(DA+mv)|(m.MemSize.Load()-uint64(DA+mv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DA+mv))) = uint8(asg)
	abB = *(*int64)(unsafe.Add(a, uint64(g)))
	mw = abB + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mw
	if 32767 <= uint64(abB) {
		MZ = mw
		goto bF
	}
	DB = *(*int64)(unsafe.Add(a, uint64(f)))
	ash = 96
	if guarded && uint64(DB+mw) >= m.MaxMem || !guarded && uint64(DB+mw)|(m.MemSize.Load()-uint64(DB+mw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DB+mw))) = uint8(ash)
	abC = *(*int64)(unsafe.Add(a, uint64(g)))
	mx = abC + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mx
	if 32766 < uint64(abC) {
		MZ = mx
		goto bF
	}
	DC = *(*int64)(unsafe.Add(a, uint64(f)))
	asi = 3
	if guarded && uint64(DC+mx) >= m.MaxMem || !guarded && uint64(DC+mx)|(m.MemSize.Load()-uint64(DC+mx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DC+mx))) = uint8(asi)
	abD = *(*int64)(unsafe.Add(a, uint64(g)))
	my = abD + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = my
	if 32767 <= uint64(abD) {
		abJ = my
		goto fV
	}
	DD = *(*int64)(unsafe.Add(a, uint64(f)))
	asj = 126
	if guarded && uint64(DD+my) >= m.MaxMem || !guarded && uint64(DD+my)|(m.MemSize.Load()-uint64(DD+my+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DD+my))) = uint8(asj)
	abE = *(*int64)(unsafe.Add(a, uint64(g)))
	mz = abE + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mz
	if 32767 <= uint64(abE) {
		abK = mz
		goto fW
	}
	DE = *(*int64)(unsafe.Add(a, uint64(f)))
	ask = 126
	if guarded && uint64(DE+mz) >= m.MaxMem || !guarded && uint64(DE+mz)|(m.MemSize.Load()-uint64(DE+mz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DE+mz))) = uint8(ask)
	abF = *(*int64)(unsafe.Add(a, uint64(g)))
	mA = abF + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mA
	if 32767 <= uint64(abF) {
		abL = mA
		goto fX
	}
	DF = *(*int64)(unsafe.Add(a, uint64(f)))
	asl = 126
	if guarded && uint64(DF+mA) >= m.MaxMem || !guarded && uint64(DF+mA)|(m.MemSize.Load()-uint64(DF+mA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DF+mA))) = uint8(asl)
	abG = *(*int64)(unsafe.Add(a, uint64(g)))
	mB = abG + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mB
	if 32767 <= uint64(abG) {
		abM = mB
		goto fY
	}
	DG = *(*int64)(unsafe.Add(a, uint64(f)))
	asm = 1
	if guarded && uint64(DG+mB) >= m.MaxMem || !guarded && uint64(DG+mB)|(m.MemSize.Load()-uint64(DG+mB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DG+mB))) = uint8(asm)
	abH = *(*int64)(unsafe.Add(a, uint64(g)))
	mC = abH + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mC
	if 32767 <= uint64(abH) {
		goto oo
	}
	DH = *(*int64)(unsafe.Add(a, uint64(f)))
	aso = 126
	if guarded && uint64(DH+mC) >= m.MaxMem || !guarded && uint64(DH+mC)|(m.MemSize.Load()-uint64(DH+mC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DH+mC))) = uint8(aso)
	aCU = *(*int64)(unsafe.Add(a, uint64(g)))
	abI = aCU + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = abI
	fa = abI
	goto bG
fQ:
	v8 = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(v8)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(v8)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(v8)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(v8)
	sc = mm
	goto Z
fR:
	IH = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IH)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IH)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IH)
	sc = mn
	goto Z
fS:
	Rn = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(Rn)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(Rn)
	sc = mo
	goto Z
fT:
	ar8 = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(ar8)
	sc = mp
	goto Z
oo:
	asn = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asn)
	fa = mC
	goto bG
f5:
	DO = *(*int64)(unsafe.Add(a, uint64(f)))
	asD = 3
	if guarded && uint64(DO+mF) >= m.MaxMem || !guarded && uint64(DO+mF)|(m.MemSize.Load()-uint64(DO+mF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DO+mF))) = uint8(asD)
	abQ = *(*int64)(unsafe.Add(a, uint64(g)))
	mG = abQ + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mG
	if uint64(abQ) <= 32766 {
		goto op
	}
	abS = mG
oq:
	cP = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(cP)
	Y = abS
	goto m
fZ:
	Rp = 14
	goto f0
f1:
	Rq = 18
	goto f2
f3:
	Rr = 2
	goto f4
or:
	DQ = *(*int64)(unsafe.Add(a, uint64(f)))
	asF = 110
	if guarded && uint64(DQ+mH) >= m.MaxMem || !guarded && uint64(DQ+mH)|(m.MemSize.Load()-uint64(DQ+mH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DQ+mH))) = uint8(asF)
	abT = *(*int64)(unsafe.Add(a, uint64(g)))
	mI = abT + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mI
	if uint64(abT) <= 32766 {
		goto os
	}
	abV = mI
ot:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(dA)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(dA)
	Y = abV
	goto m
op:
	DP = *(*int64)(unsafe.Add(a, uint64(f)))
	asE = 101
	if guarded && uint64(DP+mG) >= m.MaxMem || !guarded && uint64(DP+mG)|(m.MemSize.Load()-uint64(DP+mG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DP+mG))) = uint8(asE)
	abR = *(*int64)(unsafe.Add(a, uint64(g)))
	mH = abR + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mH
	if uint64(abR) < 32767 {
		goto or
	}
	abS = mH
	goto oq
ou:
	DS = *(*int64)(unsafe.Add(a, uint64(f)))
	asH = 6
	if guarded && uint64(DS+mJ) >= m.MaxMem || !guarded && uint64(DS+mJ)|(m.MemSize.Load()-uint64(DS+mJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DS+mJ))) = uint8(asH)
	abW = *(*int64)(unsafe.Add(a, uint64(g)))
	mK = abW + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mK
	if 32767 <= uint64(abW) {
		goto ov
	}
	DT = *(*int64)(unsafe.Add(a, uint64(f)))
	asI = 109
	if guarded && uint64(DT+mK) >= m.MaxMem || !guarded && uint64(DT+mK)|(m.MemSize.Load()-uint64(DT+mK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DT+mK))) = uint8(asI)
	abX = *(*int64)(unsafe.Add(a, uint64(g)))
	mL = abX + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mL
	if 32767 <= uint64(abX) {
		goto ow
	}
	DU = *(*int64)(unsafe.Add(a, uint64(f)))
	asJ = 101
	if guarded && uint64(DU+mL) >= m.MaxMem || !guarded && uint64(DU+mL)|(m.MemSize.Load()-uint64(DU+mL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DU+mL))) = uint8(asJ)
	abY = *(*int64)(unsafe.Add(a, uint64(g)))
	mM = abY + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mM
	if 32767 <= uint64(abY) {
		goto ox
	}
	DV = *(*int64)(unsafe.Add(a, uint64(f)))
	asK = 109
	if guarded && uint64(DV+mM) >= m.MaxMem || !guarded && uint64(DV+mM)|(m.MemSize.Load()-uint64(DV+mM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DV+mM))) = uint8(asK)
	abZ = *(*int64)(unsafe.Add(a, uint64(g)))
	mN = abZ + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mN
	if 32767 <= uint64(abZ) {
		goto oy
	}
	DW = *(*int64)(unsafe.Add(a, uint64(f)))
	asL = 111
	if guarded && uint64(DW+mN) >= m.MaxMem || !guarded && uint64(DW+mN)|(m.MemSize.Load()-uint64(DW+mN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DW+mN))) = uint8(asL)
	ab0 = *(*int64)(unsafe.Add(a, uint64(g)))
	mO = ab0 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mO
	if 32767 <= uint64(ab0) {
		goto oz
	}
	DX = *(*int64)(unsafe.Add(a, uint64(f)))
	asM = 114
	if guarded && uint64(DX+mO) >= m.MaxMem || !guarded && uint64(DX+mO)|(m.MemSize.Load()-uint64(DX+mO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DX+mO))) = uint8(asM)
	ab1 = *(*int64)(unsafe.Add(a, uint64(g)))
	mP = ab1 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mP
	if 32767 <= uint64(ab1) {
		goto oA
	}
	DY = *(*int64)(unsafe.Add(a, uint64(f)))
	asN = 121
	if guarded && uint64(DY+mP) >= m.MaxMem || !guarded && uint64(DY+mP)|(m.MemSize.Load()-uint64(DY+mP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DY+mP))) = uint8(asN)
	ab2 = *(*int64)(unsafe.Add(a, uint64(g)))
	mQ = ab2 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mQ
	if 32767 <= uint64(ab2) {
		goto oB
	}
	DZ = *(*int64)(unsafe.Add(a, uint64(f)))
	asP = 2
	if guarded && uint64(DZ+mQ) >= m.MaxMem || !guarded && uint64(DZ+mQ)|(m.MemSize.Load()-uint64(DZ+mQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DZ+mQ))) = uint8(asP)
	aCV = *(*int64)(unsafe.Add(a, uint64(g)))
	ab3 = aCV + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = ab3
	Y = ab3
	goto m
os:
	DR = *(*int64)(unsafe.Add(a, uint64(f)))
	asG = 118
	if guarded && uint64(DR+mI) >= m.MaxMem || !guarded && uint64(DR+mI)|(m.MemSize.Load()-uint64(DR+mI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DR+mI))) = uint8(asG)
	abU = *(*int64)(unsafe.Add(a, uint64(g)))
	mJ = abU + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mJ
	if uint64(abU) < 32767 {
		goto ou
	}
	abV = mJ
	goto ot
ov:
	fN = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(fN)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(fN)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(fN)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(fN)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(fN)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(fN)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(fN)
	Y = mK
	goto m
ow:
	iC = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(iC)
	Y = mL
	goto m
ox:
	oZ = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(oZ)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(oZ)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(oZ)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(oZ)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(oZ)
	Y = mM
	goto m
oy:
	v9 = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(v9)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(v9)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(v9)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(v9)
	Y = mN
	goto m
oz:
	II = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(II)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(II)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(II)
	Y = mO
	goto m
oA:
	Rs = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(Rs)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(Rs)
	Y = mP
	goto m
oB:
	asO = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asO)
	Y = mQ
	goto m
oC:
	D7 = *(*int64)(unsafe.Add(a, uint64(f)))
	if Ru != 0 {
		goto oD
	}
	Rx = 16
oE:
	if guarded && uint64(D7+mU) >= m.MaxMem || !guarded && uint64(D7+mU)|(m.MemSize.Load()-uint64(D7+mU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D7+mU))) = uint8(Rx)
	aCX = *(*int64)(unsafe.Add(a, uint64(g)))
	M0 = aCX + 1
	goto gb
f6:
	if 32768 <= uint64(Y) {
		goto oF
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	D0 = *(*int64)(unsafe.Add(a, uint64(f)))
	Ru = Rt & 1
	if Ru != 0 {
		goto oG
	}
	Rv = 7
oH:
	if guarded && uint64(D0+Y) >= m.MaxMem || !guarded && uint64(D0+Y)|(m.MemSize.Load()-uint64(D0+Y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D0+Y))) = uint8(Rv)
	ab4 = *(*int64)(unsafe.Add(a, uint64(g)))
	mR = ab4 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mR
	if 32766 < uint64(ab4) {
		D4 = mR
		goto a1
	}
	D1 = *(*int64)(unsafe.Add(a, uint64(f)))
	asS = 0
	if guarded && uint64(D1+mR) >= m.MaxMem || !guarded && uint64(D1+mR)|(m.MemSize.Load()-uint64(D1+mR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D1+mR))) = uint8(asS)
	ab5 = *(*int64)(unsafe.Add(a, uint64(g)))
	mS = ab5 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mS
	if 32766 < uint64(ab5) {
		D4 = mS
		goto a1
	}
	D2 = *(*int64)(unsafe.Add(a, uint64(f)))
	asT = 128
	if guarded && uint64(D2+mS) >= m.MaxMem || !guarded && uint64(D2+mS)|(m.MemSize.Load()-uint64(D2+mS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D2+mS))) = uint8(asT)
	ab6 = *(*int64)(unsafe.Add(a, uint64(g)))
	mT = ab6 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mT
	if 32766 < uint64(ab6) {
		D4 = mT
		goto a1
	}
	D3 = *(*int64)(unsafe.Add(a, uint64(f)))
	asU = 128
	if guarded && uint64(D3+mT) >= m.MaxMem || !guarded && uint64(D3+mT)|(m.MemSize.Load()-uint64(D3+mT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D3+mT))) = uint8(asU)
	ab7 = *(*int64)(unsafe.Add(a, uint64(g)))
	mU = ab7 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mU
	if uint64(ab7) < 32767 {
		goto oC
	}
	D4 = mU
a1:
	asV = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asV)
	cu = D4
	goto aa
oF:
	asR = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asR)
	cu = Y
	goto aa
oG:
	Rv = 3
	goto oH
f7:
	asW = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asW)
	cu = Y
	goto aa
f8:
	Rw = 0
	goto f9
ga:
	asX = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(asX)
	cu = mV
	goto aa
oD:
	Rx = 4
	goto oE
cT:
	IK = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IK)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IK)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IK)
	gM = mc
	bd = acM
	be = acN
	goto E
ge:
	EA = *(*int64)(unsafe.Add(a, uint64(f)))
	atw = 128
	if guarded && uint64(EA+bv) >= m.MaxMem || !guarded && uint64(EA+bv)|(m.MemSize.Load()-uint64(EA+bv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EA+bv))) = uint8(atw)
	acB = *(*int64)(unsafe.Add(a, uint64(g)))
	nk = acB + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nk
	if 32766 < uint64(acB) {
		acM = bv
		acN = nk
		goto cT
	}
	EB = *(*int64)(unsafe.Add(a, uint64(f)))
	atx = 128
	if guarded && uint64(EB+nk) >= m.MaxMem || !guarded && uint64(EB+nk)|(m.MemSize.Load()-uint64(EB+nk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EB+nk))) = uint8(atx)
	acC = *(*int64)(unsafe.Add(a, uint64(g)))
	nl = acC + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nl
	if 32766 < uint64(acC) {
		M3 = nl
		goto cU
	}
	EC = *(*int64)(unsafe.Add(a, uint64(f)))
	aty = 128
	if guarded && uint64(EC+nl) >= m.MaxMem || !guarded && uint64(EC+nl)|(m.MemSize.Load()-uint64(EC+nl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EC+nl))) = uint8(aty)
	acD = *(*int64)(unsafe.Add(a, uint64(g)))
	nm = acD + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nm
	if 32766 < uint64(acD) {
		M3 = nm
		goto cU
	}
	ED = *(*int64)(unsafe.Add(a, uint64(f)))
	atz = 128
	if guarded && uint64(ED+nm) >= m.MaxMem || !guarded && uint64(ED+nm)|(m.MemSize.Load()-uint64(ED+nm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ED+nm))) = uint8(atz)
	acE = *(*int64)(unsafe.Add(a, uint64(g)))
	nn = acE + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nn
	if uint64(acE) < 32767 {
		goto oI
	}
	M3 = nn
cU:
	RB = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(RB)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(RB)
	gM = mc
	bd = bv
	be = M3
	goto E
az:
	acM = Ez
	acN = Ez
	goto cT
z:
	atv = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(atv)
	Ez = gK
	goto az
L:
	atu = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(atu)
	gK = sf
	goto z
aA:
	att = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(att)
	sf = M2
	goto L
ab:
	ats = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(ats)
	M2 = Ey
	goto aA
M:
	atr = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(atr)
	Ey = se
	goto ab
gc:
	if 32767 < uint64(cu) {
		sf = cu
		goto L
	}
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	D8 = *(*int64)(unsafe.Add(a, uint64(f)))
	as0 = 3
	if guarded && uint64(D8+cu) >= m.MaxMem || !guarded && uint64(D8+cu)|(m.MemSize.Load()-uint64(D8+cu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D8+cu))) = uint8(as0)
	ab9 = *(*int64)(unsafe.Add(a, uint64(g)))
	mW = ab9 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mW
	if 32766 < uint64(ab9) {
		M1 = mW
		goto cV
	}
	D9 = *(*int64)(unsafe.Add(a, uint64(f)))
	as1 = 101
	if guarded && uint64(D9+mW) >= m.MaxMem || !guarded && uint64(D9+mW)|(m.MemSize.Load()-uint64(D9+mW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D9+mW))) = uint8(as1)
	aca = *(*int64)(unsafe.Add(a, uint64(g)))
	mX = aca + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mX
	if 32766 < uint64(aca) {
		M1 = mX
		goto cV
	}
	Ea = *(*int64)(unsafe.Add(a, uint64(f)))
	as2 = 110
	if guarded && uint64(Ea+mX) >= m.MaxMem || !guarded && uint64(Ea+mX)|(m.MemSize.Load()-uint64(Ea+mX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ea+mX))) = uint8(as2)
	acb = *(*int64)(unsafe.Add(a, uint64(g)))
	mY = acb + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mY
	if uint64(acb) < 32767 {
		goto oJ
	}
	M1 = mY
cV:
	IJ = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IJ)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IJ)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(IJ)
	se = M1
	goto M
oJ:
	Eb = *(*int64)(unsafe.Add(a, uint64(f)))
	as3 = 118
	if guarded && uint64(Eb+mY) >= m.MaxMem || !guarded && uint64(Eb+mY)|(m.MemSize.Load()-uint64(Eb+mY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eb+mY))) = uint8(as3)
	acc = *(*int64)(unsafe.Add(a, uint64(g)))
	mZ = acc + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = mZ
	if uint64(acc) <= 32766 {
		goto oK
	}
	ace = mZ
oL:
	Ry = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(Ry)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(Ry)
	se = ace
	goto M
oM:
	Ed = *(*int64)(unsafe.Add(a, uint64(f)))
	as5 = 116
	if guarded && uint64(Ed+m0) >= m.MaxMem || !guarded && uint64(Ed+m0)|(m.MemSize.Load()-uint64(Ed+m0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ed+m0))) = uint8(as5)
	acf = *(*int64)(unsafe.Add(a, uint64(g)))
	m1 = acf + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m1
	if uint64(acf) <= 32766 {
		goto oN
	}
	ach = m1
oO:
	as7 = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(as7)
	se = ach
	goto M
oK:
	Ec = *(*int64)(unsafe.Add(a, uint64(f)))
	as4 = 5
	if guarded && uint64(Ec+mZ) >= m.MaxMem || !guarded && uint64(Ec+mZ)|(m.MemSize.Load()-uint64(Ec+mZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ec+mZ))) = uint8(as4)
	acd = *(*int64)(unsafe.Add(a, uint64(g)))
	m0 = acd + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m0
	if uint64(acd) < 32767 {
		goto oM
	}
	ace = m0
	goto oL
oP:
	Ef = *(*int64)(unsafe.Add(a, uint64(f)))
	as8 = 98
	if guarded && uint64(Ef+m2) >= m.MaxMem || !guarded && uint64(Ef+m2)|(m.MemSize.Load()-uint64(Ef+m2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ef+m2))) = uint8(as8)
	aci = *(*int64)(unsafe.Add(a, uint64(g)))
	m3 = aci + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m3
	if 32766 < uint64(aci) {
		se = m3
		goto M
	}
	Eg = *(*int64)(unsafe.Add(a, uint64(f)))
	as9 = 108
	if guarded && uint64(Eg+m3) >= m.MaxMem || !guarded && uint64(Eg+m3)|(m.MemSize.Load()-uint64(Eg+m3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eg+m3))) = uint8(as9)
	acj = *(*int64)(unsafe.Add(a, uint64(g)))
	m4 = acj + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m4
	if 32766 < uint64(acj) {
		Ey = m4
		goto ab
	}
	Eh = *(*int64)(unsafe.Add(a, uint64(f)))
	ata = 101
	if guarded && uint64(Eh+m4) >= m.MaxMem || !guarded && uint64(Eh+m4)|(m.MemSize.Load()-uint64(Eh+m4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eh+m4))) = uint8(ata)
	ack = *(*int64)(unsafe.Add(a, uint64(g)))
	m5 = ack + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m5
	if 32766 < uint64(ack) {
		M2 = m5
		goto aA
	}
	Ei = *(*int64)(unsafe.Add(a, uint64(f)))
	atb = 1
	if guarded && uint64(Ei+m5) >= m.MaxMem || !guarded && uint64(Ei+m5)|(m.MemSize.Load()-uint64(Ei+m5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ei+m5))) = uint8(atb)
	acl = *(*int64)(unsafe.Add(a, uint64(g)))
	m6 = acl + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m6
	if 32766 < uint64(acl) {
		sf = m6
		goto L
	}
	Ej = *(*int64)(unsafe.Add(a, uint64(f)))
	atc = 112
	if guarded && uint64(Ej+m6) >= m.MaxMem || !guarded && uint64(Ej+m6)|(m.MemSize.Load()-uint64(Ej+m6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ej+m6))) = uint8(atc)
	acm = *(*int64)(unsafe.Add(a, uint64(g)))
	m7 = acm + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m7
	if 32766 < uint64(acm) {
		gK = m7
		goto z
	}
	Ek = *(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[34])))
	atd = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[45]))))
	if atd != 0 {
		goto oQ
	}
	Rz = 4
oR:
	if guarded && uint64(Ek+m7) >= m.MaxMem || !guarded && uint64(Ek+m7)|(m.MemSize.Load()-uint64(Ek+m7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ek+m7))) = uint8(Rz)
	acn = *(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[33])))
	m8 = acn + 1
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[33]))) = m8
	if 32766 < uint64(acn) {
		gK = m8
		goto z
	}
	El = *(*int64)(unsafe.Add(a, uint64(f)))
	ate = 0
	if guarded && uint64(El+m8) >= m.MaxMem || !guarded && uint64(El+m8)|(m.MemSize.Load()-uint64(El+m8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(El+m8))) = uint8(ate)
	aCY = *(*int64)(unsafe.Add(a, uint64(g)))
	aco = aCY + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = aco
	gJ = aco
	goto gd
oN:
	Ee = *(*int64)(unsafe.Add(a, uint64(f)))
	as6 = 97
	if guarded && uint64(Ee+m1) >= m.MaxMem || !guarded && uint64(Ee+m1)|(m.MemSize.Load()-uint64(Ee+m1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ee+m1))) = uint8(as6)
	acg = *(*int64)(unsafe.Add(a, uint64(g)))
	m2 = acg + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = m2
	if uint64(acg) < 32767 {
		goto oP
	}
	ach = m2
	goto oO
oQ:
	Rz = 0
	goto oR
oI:
	EE = *(*int64)(unsafe.Add(a, uint64(f)))
	atA = 0
	if guarded && uint64(EE+nn) >= m.MaxMem || !guarded && uint64(EE+nn)|(m.MemSize.Load()-uint64(EE+nn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EE+nn))) = uint8(atA)
	acF = *(*int64)(unsafe.Add(a, uint64(g)))
	no = acF + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = no
	if uint64(acF) <= 32766 {
		goto oS
	}
	acH = no
oT:
	atC = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(atC)
	gM = mc
	bd = bv
	be = acH
	goto E
oU:
	EG = *(*int64)(unsafe.Add(a, uint64(f)))
	atD = 128
	if guarded && uint64(EG+cZ) >= m.MaxMem || !guarded && uint64(EG+cZ)|(m.MemSize.Load()-uint64(EG+cZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EG+cZ))) = uint8(atD)
	acI = *(*int64)(unsafe.Add(a, uint64(g)))
	np = acI + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = np
	if 32767 <= uint64(acI) {
		goto oV
	}
	EH = *(*int64)(unsafe.Add(a, uint64(f)))
	atE = 128
	if guarded && uint64(EH+np) >= m.MaxMem || !guarded && uint64(EH+np)|(m.MemSize.Load()-uint64(EH+np+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EH+np))) = uint8(atE)
	acJ = *(*int64)(unsafe.Add(a, uint64(g)))
	nq = acJ + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nq
	if 32766 < uint64(acJ) {
		M4 = nq
		goto cW
	}
	EI = *(*int64)(unsafe.Add(a, uint64(f)))
	atF = 128
	if guarded && uint64(EI+nq) >= m.MaxMem || !guarded && uint64(EI+nq)|(m.MemSize.Load()-uint64(EI+nq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EI+nq))) = uint8(atF)
	acK = *(*int64)(unsafe.Add(a, uint64(g)))
	nr = acK + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nr
	if 32766 < uint64(acK) {
		M4 = nr
		goto cW
	}
	EJ = *(*int64)(unsafe.Add(a, uint64(f)))
	atG = 128
	if guarded && uint64(EJ+nr) >= m.MaxMem || !guarded && uint64(EJ+nr)|(m.MemSize.Load()-uint64(EJ+nr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EJ+nr))) = uint8(atG)
	acL = *(*int64)(unsafe.Add(a, uint64(g)))
	gL = acL + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = gL
	if uint64(acL) < 32767 {
		goto oW
	}
	M4 = gL
cW:
	atH = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(atH)
	gM = M4
	bd = bv
	be = cZ
	goto E
oS:
	EF = *(*int64)(unsafe.Add(a, uint64(f)))
	atB = 1
	if guarded && uint64(EF+no) >= m.MaxMem || !guarded && uint64(EF+no)|(m.MemSize.Load()-uint64(EF+no+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EF+no))) = uint8(atB)
	acG = *(*int64)(unsafe.Add(a, uint64(g)))
	cZ = acG + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = cZ
	if uint64(acG) < 32767 {
		goto oU
	}
	acH = cZ
	goto oT
oV:
	RC = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(RC)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(RC)
	gM = np
	bd = bv
	be = cZ
	goto E
oW:
	EK = *(*int64)(unsafe.Add(a, uint64(f)))
	atI = 0
	if guarded && uint64(EK+gL) >= m.MaxMem || !guarded && uint64(EK+gL)|(m.MemSize.Load()-uint64(EK+gL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EK+gL))) = uint8(atI)
	aCZ = *(*int64)(unsafe.Add(a, uint64(g)))
	*(*int64)(unsafe.Add(a, uint64(g))) = aCZ + 1
	gM = gL
	bd = bv
	be = cZ
	goto E
gi:
	EM = *(*int64)(unsafe.Add(a, uint64(f)))
	atL = 128
	if guarded && uint64(EM+fb) >= m.MaxMem || !guarded && uint64(EM+fb)|(m.MemSize.Load()-uint64(EM+fb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EM+fb))) = uint8(atL)
	acQ = *(*int64)(unsafe.Add(a, uint64(f)+8))
	sh = acQ + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = sh
	if 32767 <= uint64(acQ) {
		goto oX
	}
	EN = *(*int64)(unsafe.Add(a, uint64(f)))
	atN = 128
	if guarded && uint64(EN+sh) >= m.MaxMem || !guarded && uint64(EN+sh)|(m.MemSize.Load()-uint64(EN+sh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EN+sh))) = uint8(atN)
	acR = *(*int64)(unsafe.Add(a, uint64(f)+8))
	si = acR + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = si
	if 32766 < uint64(acR) {
		goto a2
	}
	EO = *(*int64)(unsafe.Add(a, uint64(f)))
	atO = 128
	if guarded && uint64(EO+si) >= m.MaxMem || !guarded && uint64(EO+si)|(m.MemSize.Load()-uint64(EO+si+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EO+si))) = uint8(atO)
	acS = *(*int64)(unsafe.Add(a, uint64(f)+8))
	sj = acS + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = sj
	if 32766 < uint64(acS) {
		goto a2
	}
	EP = *(*int64)(unsafe.Add(a, uint64(f)))
	atP = 128
	if guarded && uint64(EP+sj) >= m.MaxMem || !guarded && uint64(EP+sj)|(m.MemSize.Load()-uint64(EP+sj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EP+sj))) = uint8(atP)
	acT = *(*int64)(unsafe.Add(a, uint64(f)+8))
	sk = acT + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = sk
	if uint64(acT) < 32767 {
		goto oY
	}
a2:
	atQ = 0
	*(*uint8)(unsafe.Add(a, uint64(sg))) = uint8(atQ)
	M5 = fb
	cE = sg
	goto bH
gf:
	acP = ns
	nt = f + 7868
	goto gj
gg:
	RD = 3
	goto gh
oY:
	EQ = *(*int64)(unsafe.Add(a, uint64(f)))
	atR = 0
	if guarded && uint64(EQ+sk) >= m.MaxMem || !guarded && uint64(EQ+sk)|(m.MemSize.Load()-uint64(EQ+sk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EQ+sk))) = uint8(atR)
	aC0 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = aC0 + 1
	M5 = fb
	cE = sg
	goto bH
oX:
	atM = 0
	*(*uint8)(unsafe.Add(a, uint64(sg))) = uint8(atM)
	goto a2
gk:
	ER = *(*int64)(unsafe.Add(a, uint64(f)))
	atS = 126
	if guarded && uint64(ER+sl) >= m.MaxMem || !guarded && uint64(ER+sl)|(m.MemSize.Load()-uint64(ER+sl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ER+sl))) = uint8(atS)
	aC1 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = aC1 + 1
	goto gl
gm:
	sm = *(*int64)(unsafe.Add(a, uint64(f)+8))
	if 32767 < uint64(sm) {
		goto T
	}
	ES = *(*int64)(unsafe.Add(a, uint64(f)))
	atV = 128
	if guarded && uint64(ES+sm) >= m.MaxMem || !guarded && uint64(ES+sm)|(m.MemSize.Load()-uint64(ES+sm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ES+sm))) = uint8(atV)
	acU = *(*int64)(unsafe.Add(a, uint64(f)+8))
	sn = acU + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = sn
	if 32766 < uint64(acU) {
		goto T
	}
	ET = *(*int64)(unsafe.Add(a, uint64(f)))
	atW = 128
	if guarded && uint64(ET+sn) >= m.MaxMem || !guarded && uint64(ET+sn)|(m.MemSize.Load()-uint64(ET+sn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ET+sn))) = uint8(atW)
	acV = *(*int64)(unsafe.Add(a, uint64(f)+8))
	so = acV + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = so
	if 32766 < uint64(acV) {
		goto T
	}
	EU = *(*int64)(unsafe.Add(a, uint64(f)))
	atX = 128
	if guarded && uint64(EU+so) >= m.MaxMem || !guarded && uint64(EU+so)|(m.MemSize.Load()-uint64(EU+so+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EU+so))) = uint8(atX)
	acW = *(*int64)(unsafe.Add(a, uint64(f)+8))
	sp = acW + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = sp
	if 32766 < uint64(acW) {
		goto T
	}
	EV = *(*int64)(unsafe.Add(a, uint64(f)))
	atY = 128
	if guarded && uint64(EV+sp) >= m.MaxMem || !guarded && uint64(EV+sp)|(m.MemSize.Load()-uint64(EV+sp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EV+sp))) = uint8(atY)
	acX = *(*int64)(unsafe.Add(a, uint64(f)+8))
	sq = acX + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = sq
	if 32766 < uint64(acX) {
		goto T
	}
	EW = *(*int64)(unsafe.Add(a, uint64(f)))
	atZ = 0
	if guarded && uint64(EW+sq) >= m.MaxMem || !guarded && uint64(EW+sq)|(m.MemSize.Load()-uint64(EW+sq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EW+sq))) = uint8(atZ)
	aC2 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	acY = aC2 + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = acY
	nu = acY
oZ:
	if uint64(nu) <= 32767 {
		goto o0
	}
	at2 = 0
	*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[60]))) = uint8(at2)
	aC5 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	nv = aC5
o1:
	if 32767 < uint64(nv) {
		goto U
	}
	EY = *(*int64)(unsafe.Add(a, uint64(f)))
	at3 = 128
	if guarded && uint64(EY+nv) >= m.MaxMem || !guarded && uint64(EY+nv)|(m.MemSize.Load()-uint64(EY+nv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EY+nv))) = uint8(at3)
	ac0 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	sr = ac0 + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = sr
	if 32766 < uint64(ac0) {
		goto U
	}
	EZ = *(*int64)(unsafe.Add(a, uint64(f)))
	at4 = 128
	if guarded && uint64(EZ+sr) >= m.MaxMem || !guarded && uint64(EZ+sr)|(m.MemSize.Load()-uint64(EZ+sr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EZ+sr))) = uint8(at4)
	ac1 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	ss = ac1 + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = ss
	if 32766 < uint64(ac1) {
		goto U
	}
	E0 = *(*int64)(unsafe.Add(a, uint64(f)))
	at5 = 128
	if guarded && uint64(E0+ss) >= m.MaxMem || !guarded && uint64(E0+ss)|(m.MemSize.Load()-uint64(E0+ss+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E0+ss))) = uint8(at5)
	ac2 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	st = ac2 + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = st
	if 32766 < uint64(ac2) {
		goto U
	}
	E1 = *(*int64)(unsafe.Add(a, uint64(f)))
	at6 = 128
	if guarded && uint64(E1+st) >= m.MaxMem || !guarded && uint64(E1+st)|(m.MemSize.Load()-uint64(E1+st+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E1+st))) = uint8(at6)
	ac3 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	su = ac3 + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = su
	if 32766 < uint64(ac3) {
		goto U
	}
	E2 = *(*int64)(unsafe.Add(a, uint64(f)))
	at7 = 0
	if guarded && uint64(E2+su) >= m.MaxMem || !guarded && uint64(E2+su)|(m.MemSize.Load()-uint64(E2+su+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E2+su))) = uint8(at7)
	aC6 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	ac4 = aC6 + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = ac4
	nw = ac4
o2:
	if uint64(nw) <= 32767 {
		goto o3
	}
	aua = 0
	if guarded && uint64(cE) >= m.MaxMem || !guarded && uint64(cE)|(m.MemSize.Load()-uint64(cE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cE))) = uint8(aua)
	goto bI
T:
	at0 = 0
	*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[60]))) = uint8(at0)
	aC3 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	nu = aC3
	goto oZ
o0:
	EX = *(*int64)(unsafe.Add(a, uint64(f)))
	at1 = 123
	if guarded && uint64(EX+nu) >= m.MaxMem || !guarded && uint64(EX+nu)|(m.MemSize.Load()-uint64(EX+nu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EX+nu))) = uint8(at1)
	aC4 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	acZ = aC4 + 1
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = acZ
	nv = acZ
	goto o1
U:
	at8 = 0
	*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[60]))) = uint8(at8)
	aC7 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	nw = aC7
	goto o2
o3:
	E3 = *(*int64)(unsafe.Add(a, uint64(f)))
	at9 = 127
	if guarded && uint64(E3+nw) >= m.MaxMem || !guarded && uint64(E3+nw)|(m.MemSize.Load()-uint64(E3+nw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E3+nw))) = uint8(at9)
	aC8 = *(*int64)(unsafe.Add(a, uint64(f)+8))
	*(*int64)(unsafe.Add(a, uint64(f)+8)) = aC8 + 1
	goto bI
gn:
	*(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[56]))) = 1
	goto gp
o4:
	Fc = *(*int64)(unsafe.Add(a, uint64(f)))
	aup = 15
	if guarded && uint64(Fc+nD) >= m.MaxMem || !guarded && uint64(Fc+nD)|(m.MemSize.Load()-uint64(Fc+nD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fc+nD))) = uint8(aup)
	adc = *(*int64)(unsafe.Add(a, uint64(g)))
	gN = adc + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = gN
	if 32766 < uint64(adc) {
		add = gN
		goto gr
	}
	Fd = *(*int64)(unsafe.Add(a, uint64(f)))
	auq = 11
	if guarded && uint64(Fd+gN) >= m.MaxMem || !guarded && uint64(Fd+gN)|(m.MemSize.Load()-uint64(Fd+gN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fd+gN))) = uint8(auq)
	aC9 = *(*int64)(unsafe.Add(a, uint64(g)))
	*(*int64)(unsafe.Add(a, uint64(g))) = aC9 + 1
	ade = gN
	goto gs
o5:
	E8 = *(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[34])))
	auj = 64
	if guarded && uint64(E8+nA) >= m.MaxMem || !guarded && uint64(E8+nA)|(m.MemSize.Load()-uint64(E8+nA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E8+nA))) = uint8(auj)
	ac9 = *(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[33])))
	nB = ac9 + 1
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[33]))) = nB
	auk = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42]))) = auk + 1
	if 32767 <= uint64(ac9) {
		goto o6
	}
	E9 = *(*int64)(unsafe.Add(a, uint64(f)))
	aum = 66
	if guarded && uint64(E9+nB) >= m.MaxMem || !guarded && uint64(E9+nB)|(m.MemSize.Load()-uint64(E9+nB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E9+nB))) = uint8(aum)
	ada = *(*int64)(unsafe.Add(a, uint64(g)))
	nC = ada + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nC
	if 32766 < uint64(ada) {
		Fb = nC
		goto aB
	}
	Fa = *(*int64)(unsafe.Add(a, uint64(f)))
	aun = 0
	if guarded && uint64(Fa+nC) >= m.MaxMem || !guarded && uint64(Fa+nC)|(m.MemSize.Load()-uint64(Fa+nC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fa+nC))) = uint8(aun)
	adb = *(*int64)(unsafe.Add(a, uint64(g)))
	nD = adb + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nD
	if uint64(adb) < 32767 {
		goto o4
	}
	Fb = nD
	goto aB
gq:
	E6 = *(*int64)(unsafe.Add(a, uint64(f)))
	auf = 80
	if guarded && uint64(E6+ny) >= m.MaxMem || !guarded && uint64(E6+ny)|(m.MemSize.Load()-uint64(E6+ny+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E6+ny))) = uint8(auf)
	ac7 = *(*int64)(unsafe.Add(a, uint64(g)))
	nz = ac7 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nz
	if 32766 < uint64(ac7) {
		M7 = nz
		goto bK
	}
	E7 = *(*int64)(unsafe.Add(a, uint64(f)))
	aug = 4
	if guarded && uint64(E7+nz) >= m.MaxMem || !guarded && uint64(E7+nz)|(m.MemSize.Load()-uint64(E7+nz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E7+nz))) = uint8(aug)
	ac8 = *(*int64)(unsafe.Add(a, uint64(g)))
	nA = ac8 + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = nA
	if uint64(ac8) < 32767 {
		goto o5
	}
	M7 = nA
	goto bK
o6:
	aul = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(aul)
	Fb = nB
	goto aB
bL:
	auw = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(auw)
	adh = adg
	goto gt
an:
	base.MemoryCopy64(m, bK, int64(1055520), int64(392))
	aw8 = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[43]))))
	if aw8 != 0 {
		B = e
		s3 = b6
		s4 = b7
		o7 = bU
		o8 = bV
		s5 = b8
		s6 = bd
		s = g
		a8 = h
		s7 = be
		t = f
		s8 = C
		s9 = b9
		ta = a2
		tb = w
		tc = ac
		td = ca
		te = aZ
		tf = cF
		tg = cG
		th = a0
		ti = W
		tj = cb
		tk = cc
		tl = aj
		tm = bJ
		tn = cd
		to = bl
		tp = aq
		tq = ar
		tr = as
		ts = at
		tt = au
		tu = av
		tv = aw
		tw = ax
		tx = ay
		ty = az
		tz = aA
		tA = aB
		tB = aC
		tC = aD
		tD = aE
		tE = aF
		tF = aG
		tG = aH
		tH = aI
		tI = aM
		tJ = aN
		tK = aO
		tL = aP
		tM = aJ
		tN = aQ
		tO = aR
		tP = aS
		tQ = aK
		tR = aT
		tS = aU
		tT = aV
		tU = ce
		tV = cf
		tW = cg
		tX = ch
		tY = ci
		tZ = cj
		t0 = ck
		t1 = bu
		t2 = cl
		t3 = bK
		t4 = bL
		t5 = cm
		t6 = bc
		t7 = cn
		t8 = co
		t9 = cp
		ua = cq
		ub = cr
		uc = cs
		ud = ct
		o9 = bW
		pa = bZ
		pb = bn
		pc = bX
		goto ao
	}
	FT = *(*int64)(unsafe.Add(a, uint64(h)+72))
	if uint64(FT-17) < 18446744073709551601 {
		B = e
		s3 = b6
		s4 = b7
		o7 = bU
		o8 = bV
		s5 = b8
		s6 = bd
		s = g
		a8 = h
		s7 = be
		t = f
		s8 = C
		s9 = b9
		ta = a2
		tb = w
		tc = ac
		td = ca
		te = aZ
		tf = cF
		tg = cG
		th = a0
		ti = W
		tj = cb
		tk = cc
		tl = aj
		tm = bJ
		tn = cd
		to = bl
		tp = aq
		tq = ar
		tr = as
		ts = at
		tt = au
		tu = av
		tv = aw
		tw = ax
		tx = ay
		ty = az
		tz = aA
		tA = aB
		tB = aC
		tC = aD
		tD = aE
		tE = aF
		tF = aG
		tG = aH
		tH = aI
		tI = aM
		tJ = aN
		tK = aO
		tL = aP
		tM = aJ
		tN = aQ
		tO = aR
		tP = aS
		tQ = aK
		tR = aT
		tS = aU
		tT = aV
		tU = ce
		tV = cf
		tW = cg
		tX = ch
		tY = ci
		tZ = cj
		t0 = ck
		t1 = bu
		t2 = cl
		t3 = bK
		t4 = bL
		t5 = cm
		t6 = bc
		t7 = cn
		t8 = co
		t9 = cp
		ua = cq
		ub = cr
		uc = cs
		ud = ct
		o9 = bW
		pa = bZ
		pb = bn
		pc = bX
		goto ao
	}
	sR = 0
	*(*int64)(unsafe.Add(a, uint64(h+672))) = sR
	*(*int64)(unsafe.Add(a, uint64(h+688))) = sR
	ad3 = -1
	if !guarded && uint64(h+752)|(m.MemSize.Load()-uint64(h+752+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+752))) = ad3
	*(*int64)(unsafe.Add(a, uint64(h)+664)) = sR
	*(*int64)(unsafe.Add(a, uint64(h)+680)) = sR
	*(*int64)(unsafe.Add(a, uint64(h)+744)) = ad3
	if guarded {
		if uint64(ap) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C) >= m.MaxMem {
			panic(oob{})
		}
	}
	bx = sR
o7:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	aDZ = *(*int64)(unsafe.Add(a, uint64(ap)))
	if !guarded && uint64(C+bx<<2)|(m.MemSize.Load()-uint64(C+bx<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	aD0 = int64(*(*uint32)(unsafe.Add(a, uint64(C+bx<<2))))
	sS = aDZ + aD0*56
	sT = sS + 674064
	if guarded && uint64(sS) >= m.MaxMem || !guarded && uint64(sS)|(m.MemSize.Load()-uint64(sS+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	NP = int64(*(*uint32)(unsafe.Add(a, uint64(sS)+uint64(_consts[10]))))
	NQ = *(*int64)(unsafe.Add(a, uint64(e)+144))
	if uint64(NQ) <= uint64(NP) {
		goto o8
	}
	NR = NP
o9:
	if !guarded && uint64(sT)|(m.MemSize.Load()-uint64(sT+38)) >= 1<<48 {
		panic(oob{})
	}
	NS = int64(*(*uint16)(unsafe.Add(a, uint64(sT)+36)))
	if NS == 0 {
		goto cX
	}
	sU = a0 + NR<<4
	if guarded {
		if uint64(sU)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	c4 = sU
	FU = 0
pa:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(c4+8)|(m.MemSize.Load()-uint64(c4+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aD2 = *(*int64)(unsafe.Add(a, uint64(c4+8)))
	*(*int64)(unsafe.Add(a, uint64(h+704))) = aD2
	if guarded && uint64(c4) >= m.MaxMem || !guarded && uint64(c4)|(m.MemSize.Load()-uint64(c4+8)) >= 1<<48 {
		panic(oob{})
	}
	aD3 = *(*int64)(unsafe.Add(a, uint64(c4)))
	*(*int64)(unsafe.Add(a, uint64(h)+696)) = aD3
	m.StepsLeft = d - 1
	aw9 = Fn17994(m, h+696)
	a = m.M
	d = m.StepsLeft
	if aw9&1 == 0 {
		goto pb
	}
	ad4 = FU + 1
	if NS != ad4 {
		c4 = c4 + 16
		FU = ad4
		goto pa
	}
	NT = NS
pc:
	if guarded {
		if uint64(sU)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	c5 = sU
	ad5 = NT
pd:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(c5+8)|(m.MemSize.Load()-uint64(c5+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aD4 = *(*int64)(unsafe.Add(a, uint64(c5+8)))
	*(*int64)(unsafe.Add(a, uint64(Dh))) = aD4
	if guarded && uint64(c5) >= m.MaxMem || !guarded && uint64(c5)|(m.MemSize.Load()-uint64(c5+8)) >= 1<<48 {
		panic(oob{})
	}
	aD5 = *(*int64)(unsafe.Add(a, uint64(c5)))
	*(*int64)(unsafe.Add(a, uint64(h)+592)) = aD5
	sV = h + 592
	aD6 = m.G0
	bf = aD6 + -64
	m.G0 = bf
	Sm = int32(*(*uint8)(unsafe.Add(a, uint64(sV)+7)))
	iJ = int32(*(*uint8)(unsafe.Add(a, uint64(sV))))
	if guarded && uint64(base.I64_extend_i32_u(iJ)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(iJ))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(iJ)+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	aD7 = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(iJ))+uint64(_consts[14]))))
	switch base.I32_wrap_i64(aD7 & 7) {
	case 0:
		goto pe
	case 1:
		by = 0
		goto k
	default:
	case 3:
		goto pf
	case 4:
		goto pg
	}
	by = 4
k:
	m.G0 = bf - -64
	Sw = by & 7
	if Sw != 0 {
		goto ph
	}
	ad6 = ad5 - 1
	if ad6 != 0 {
		c5 = c5 + 16
		ad5 = ad6
		goto pd
	}
cY:
	Sx = base.I32_wrap_i64(bx)
	if guarded {
		if uint64(a0)+uint64(NR)*16+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	NU = 0
pi:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	g0 = sU + NU<<4
	if !guarded && uint64(g0+8)|(m.MemSize.Load()-uint64(g0+8+8)) >= 1<<48 {
		panic(oob{})
	}
	FX = *(*int64)(unsafe.Add(a, uint64(g0+8)))
	*(*int64)(unsafe.Add(a, uint64(h+336))) = FX
	if guarded && uint64(g0) >= m.MaxMem || !guarded && uint64(g0)|(m.MemSize.Load()-uint64(g0+8)) >= 1<<48 {
		panic(oob{})
	}
	nJ = *(*int64)(unsafe.Add(a, uint64(g0)))
	*(*int64)(unsafe.Add(a, uint64(h)+328)) = nJ
	Sy = base.I32_wrap_i64(nJ)
	if Sy&254 == 86 {
		B = e
		s3 = b6
		s4 = b7
		o7 = bU
		o8 = bV
		s5 = b8
		s6 = bd
		s = g
		a8 = h
		s7 = be
		t = f
		s8 = C
		s9 = b9
		ta = a2
		tb = w
		tc = ac
		td = ca
		te = aZ
		tf = cF
		tg = cG
		th = a0
		ti = W
		tj = cb
		tk = cc
		tl = aj
		tm = bJ
		tn = cd
		to = bl
		tp = aq
		tq = ar
		tr = as
		ts = at
		tt = au
		tu = av
		tv = aw
		tw = ax
		tx = ay
		ty = az
		tz = aA
		tA = aB
		tB = aC
		tC = aD
		tD = aE
		tE = aF
		tF = aG
		tG = aH
		tH = aI
		tI = aM
		tJ = aN
		tK = aO
		tL = aP
		tM = aJ
		tN = aQ
		tO = aR
		tP = aS
		tQ = aK
		tR = aT
		tS = aU
		tT = aV
		tU = ce
		tV = cf
		tW = cg
		tX = ch
		tY = ci
		tZ = cj
		t0 = ck
		t1 = bu
		t2 = cl
		t3 = bK
		t4 = bL
		t5 = cm
		t6 = bc
		t7 = cn
		t8 = co
		t9 = cp
		ua = cq
		ub = cr
		uc = cs
		ud = ct
		o9 = bW
		pa = bZ
		pb = bn
		pc = bX
		goto ao
	}
	if guarded && uint64(nJ&255) >= m.MaxMem || !guarded && uint64(nJ&255)|(m.MemSize.Load()-uint64(nJ&255+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	axm = int32(*(*uint8)(unsafe.Add(a, uint64(nJ&255)+uint64(_consts[14]))))
	if axm&7 == 4 {
		goto pj
	}
pk:
	SF = Sy&255 - 76
	if 12 < uint32(SF) {
		goto q
	}
	SG = int32(1) << (uint(SF) % 32)
	if SG&4871 == 0 {
		goto pl
	}
	ad8 = *(*int64)(unsafe.Add(a, uint64(h)+72))
	if ad8 == 0 {
		goto q
	}
	F3 = *(*int64)(unsafe.Add(a, uint64(ap)))
	if guarded {
		if uint64(C) >= m.MaxMem {
			panic(oob{})
		}
	}
	sW = C
	F4 = 0
pm:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(sW)|(m.MemSize.Load()-uint64(sW+4)) >= 1<<48 {
		panic(oob{})
	}
	F5 = int64(*(*uint32)(unsafe.Add(a, uint64(sW))))
	if guarded && uint64(F3+674064+F5*56) >= m.MaxMem || !guarded && uint64(F3+674064+F5*56)|(m.MemSize.Load()-uint64(F3+674064+F5*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aEe = *(*int64)(unsafe.Add(a, uint64(F3+674064+F5*56)))
	if aEe == FX {
		goto pn
	}
	ad9 = F4 + 1
	if ad9 != ad8 {
		sW = sW + 4
		F4 = ad9
		goto pm
	}
q:
	aec = NU + 1
	if aec != NT {
		NU = aec
		goto pi
	}
cX:
	aed = bx + 1
	if aed != FT {
		bx = aed
		goto o7
	}
	SN = 0
	if FT != 1 {
		goto po
	}
	SO = SN
pp:
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[66]))) = uint16(SO)
	B = e
	s3 = b6
	s4 = b7
	o7 = bU
	o8 = bV
	s5 = b8
	s6 = bd
	s = g
	a8 = h
	s7 = be
	t = f
	s8 = C
	s9 = b9
	ta = a2
	tb = w
	tc = ac
	td = ca
	te = aZ
	tf = cF
	tg = cG
	th = a0
	ti = W
	tj = cb
	tk = cc
	tl = aj
	tm = bJ
	tn = cd
	to = bl
	tp = aq
	tq = ar
	tr = as
	ts = at
	tt = au
	tu = av
	tv = aw
	tw = ax
	tx = ay
	ty = az
	tz = aA
	tA = aB
	tB = aC
	tC = aD
	tD = aE
	tE = aF
	tF = aG
	tG = aH
	tH = aI
	tI = aM
	tJ = aN
	tK = aO
	tL = aP
	tM = aJ
	tN = aQ
	tO = aR
	tP = aS
	tQ = aK
	tR = aT
	tS = aU
	tT = aV
	tU = ce
	tV = cf
	tW = cg
	tX = ch
	tY = ci
	tZ = cj
	t0 = ck
	t1 = bu
	t2 = cl
	t3 = bK
	t4 = bL
	t5 = cm
	t6 = bc
	t7 = cn
	t8 = co
	t9 = cp
	ua = cq
	ub = cr
	uc = cs
	ud = ct
	o9 = bW
	pa = bZ
	pb = bn
	pc = bX
ao:
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+int64(_consts[41]))) >= 1<<48 {
		panic(oob{})
	}
	axG = *(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56])))
	if axG == 0 {
		goto pq
	}
pr:
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	nM = *(*int64)(unsafe.Add(a, uint64(s)))
	if 32767 < uint64(nM) {
		aeh = nM
		goto cZ
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	F9 = *(*int64)(unsafe.Add(a, uint64(t)))
	axH = 32
	if guarded && uint64(F9+nM) >= m.MaxMem || !guarded && uint64(F9+nM)|(m.MemSize.Load()-uint64(F9+nM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F9+nM))) = uint8(axH)
	aef = *(*int64)(unsafe.Add(a, uint64(s)))
	nN = aef + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nN
	if 32766 < uint64(aef) {
		aeh = nN
		goto cZ
	}
	Ga = *(*int64)(unsafe.Add(a, uint64(t)))
	axI = 1
	if guarded && uint64(Ga+nN) >= m.MaxMem || !guarded && uint64(Ga+nN)|(m.MemSize.Load()-uint64(Ga+nN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ga+nN))) = uint8(axI)
	aEk = *(*int64)(unsafe.Add(a, uint64(s)))
	aeg = aEk + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aeg
	fq = aeg
ps:
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+int64(_consts[46]))) >= 1<<48 {
		panic(oob{})
	}
	axK = int32(*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[45]))))
	if axK != 0 {
		goto pt
	}
	g1 = fq
pu:
	if 32767 < uint64(g1) {
		Gf = g1
		goto a3
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	Gc = *(*int64)(unsafe.Add(a, uint64(t)))
	axM = 41
	if guarded && uint64(Gc+g1) >= m.MaxMem || !guarded && uint64(Gc+g1)|(m.MemSize.Load()-uint64(Gc+g1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gc+g1))) = uint8(axM)
	aej = *(*int64)(unsafe.Add(a, uint64(s)))
	nO = aej + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nO
	if 32766 < uint64(aej) {
		Gf = nO
		goto a3
	}
	Gd = *(*int64)(unsafe.Add(a, uint64(t)))
	axN = 3
	if guarded && uint64(Gd+nO) >= m.MaxMem || !guarded && uint64(Gd+nO)|(m.MemSize.Load()-uint64(Gd+nO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gd+nO))) = uint8(axN)
	aek = *(*int64)(unsafe.Add(a, uint64(s)))
	nP = aek + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nP
	if 32767 <= uint64(aek) {
		Gj = nP
		goto a4
	}
	Ge = *(*int64)(unsafe.Add(a, uint64(t)))
	axO = 128
	if guarded && uint64(Ge+nP) >= m.MaxMem || !guarded && uint64(Ge+nP)|(m.MemSize.Load()-uint64(Ge+nP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ge+nP))) = uint8(axO)
	ael = *(*int64)(unsafe.Add(a, uint64(s)))
	nQ = ael + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nQ
	if uint64(ael) <= 32766 {
		goto pv
	}
	Gf = nQ
a3:
	axP = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(axP)
	Gj = Gf
a4:
	axT = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(axT)
	g2 = Gj
pw:
	axU = *(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56])))
	if uint32(axU) < 9 {
		goto px
	}
py:
	if 32767 < uint64(g2) {
		aer = g2
		goto c0
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	Gk = *(*int64)(unsafe.Add(a, uint64(t)))
	axV = 34
	if guarded && uint64(Gk+g2) >= m.MaxMem || !guarded && uint64(Gk+g2)|(m.MemSize.Load()-uint64(Gk+g2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gk+g2))) = uint8(axV)
	aep = *(*int64)(unsafe.Add(a, uint64(s)))
	nT = aep + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nT
	if 32766 < uint64(aep) {
		aer = nT
		goto c0
	}
	Gl = *(*int64)(unsafe.Add(a, uint64(t)))
	axW = 9
	if guarded && uint64(Gl+nT) >= m.MaxMem || !guarded && uint64(Gl+nT)|(m.MemSize.Load()-uint64(Gl+nT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gl+nT))) = uint8(axW)
	aEn = *(*int64)(unsafe.Add(a, uint64(s)))
	aeq = aEn + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aeq
	fr = aeq
pz:
	axY = int32(*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[45]))))
	if axY != 0 {
		goto pA
	}
	g3 = fr
pB:
	if 32767 < uint64(g3) {
		Gp = g3
		goto a5
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	Gn = *(*int64)(unsafe.Add(a, uint64(t)))
	ax0 = 53
	if guarded && uint64(Gn+g3) >= m.MaxMem || !guarded && uint64(Gn+g3)|(m.MemSize.Load()-uint64(Gn+g3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gn+g3))) = uint8(ax0)
	aet = *(*int64)(unsafe.Add(a, uint64(s)))
	nU = aet + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nU
	if 32766 < uint64(aet) {
		Gp = nU
		goto a5
	}
	Go = *(*int64)(unsafe.Add(a, uint64(t)))
	ax1 = 2
	if guarded && uint64(Go+nU) >= m.MaxMem || !guarded && uint64(Go+nU)|(m.MemSize.Load()-uint64(Go+nU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Go+nU))) = uint8(ax1)
	aeu = *(*int64)(unsafe.Add(a, uint64(s)))
	nV = aeu + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nV
	if uint64(aeu) < 32767 {
		goto pC
	}
	Gp = nV
a5:
	SP = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(SP)
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(SP)
	ue = Gp
ap:
	ayb = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ayb)
	aeD = ue
pD:
	ayc = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ayc)
	g4 = aeD
pE:
	ayd = *(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56])))
	if uint32(ayd) < 8 {
		goto pF
	}
pG:
	if 32767 < uint64(g4) {
		GC = g4
		goto aq
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	Gy = *(*int64)(unsafe.Add(a, uint64(t)))
	aye = 34
	if guarded && uint64(Gy+g4) >= m.MaxMem || !guarded && uint64(Gy+g4)|(m.MemSize.Load()-uint64(Gy+g4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gy+g4))) = uint8(aye)
	aeE = *(*int64)(unsafe.Add(a, uint64(s)))
	n3 = aeE + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n3
	if 32767 <= uint64(aeE) {
		GC = n3
		goto aq
	}
	Gz = *(*int64)(unsafe.Add(a, uint64(t)))
	ayf = 8
	if guarded && uint64(Gz+n3) >= m.MaxMem || !guarded && uint64(Gz+n3)|(m.MemSize.Load()-uint64(Gz+n3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gz+n3))) = uint8(ayf)
	aeF = *(*int64)(unsafe.Add(a, uint64(s)))
	n4 = aeF + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n4
	if 32766 < uint64(aeF) {
		GC = n4
		goto aq
	}
	GA = *(*int64)(unsafe.Add(a, uint64(t)))
	ayg = 66
	if guarded && uint64(GA+n4) >= m.MaxMem || !guarded && uint64(GA+n4)|(m.MemSize.Load()-uint64(GA+n4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GA+n4))) = uint8(ayg)
	aeG = *(*int64)(unsafe.Add(a, uint64(s)))
	n5 = aeG + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n5
	if 32766 < uint64(aeG) {
		GC = n5
		goto aq
	}
	GB = *(*int64)(unsafe.Add(a, uint64(t)))
	ayh = 1
	if guarded && uint64(GB+n5) >= m.MaxMem || !guarded && uint64(GB+n5)|(m.MemSize.Load()-uint64(GB+n5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GB+n5))) = uint8(ayh)
	aEq = *(*int64)(unsafe.Add(a, uint64(s)))
	aeH = aEq + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aeH
	g5 = aeH
pH:
	ayj = *(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56])))
	if uint32(ayj) < 8 {
		goto pI
	}
pJ:
	if 32767 < uint64(g5) {
		NW = g5
		goto a6
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	GD = *(*int64)(unsafe.Add(a, uint64(t)))
	ayk = 32
	if guarded && uint64(GD+g5) >= m.MaxMem || !guarded && uint64(GD+g5)|(m.MemSize.Load()-uint64(GD+g5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GD+g5))) = uint8(ayk)
	aeI = *(*int64)(unsafe.Add(a, uint64(s)))
	n6 = aeI + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n6
	if 32767 <= uint64(aeI) {
		NW = n6
		goto a6
	}
	GE = *(*int64)(unsafe.Add(a, uint64(t)))
	ayl = 8
	if guarded && uint64(GE+n6) >= m.MaxMem || !guarded && uint64(GE+n6)|(m.MemSize.Load()-uint64(GE+n6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GE+n6))) = uint8(ayl)
	aeJ = *(*int64)(unsafe.Add(a, uint64(s)))
	n7 = aeJ + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n7
	if 32766 < uint64(aeJ) {
		NW = n7
		goto a6
	}
	GF = *(*int64)(unsafe.Add(a, uint64(t)))
	aym = 134
	if guarded && uint64(GF+n7) >= m.MaxMem || !guarded && uint64(GF+n7)|(m.MemSize.Load()-uint64(GF+n7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GF+n7))) = uint8(aym)
	aEr = *(*int64)(unsafe.Add(a, uint64(s)))
	aeK = aEr + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aeK
	g6 = aeK
pK:
	ayo = *(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56])))
	if uint32(ayo) < 11 {
		goto pL
	}
pM:
	if uint64(g6) <= 32767 {
		goto pN
	}
	aeM = g6
pO:
	ayq = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ayq)
	GK = aeM
a7:
	ayu = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ayu)
	GP = GK
a8:
	ayz = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ayz)
	of = GP
pP:
	ayA = *(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56])))
	if uint32(ayA) < 8 {
		goto pQ
	}
pR:
	if 32767 < uint64(of) {
		goto c1
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	GQ = *(*int64)(unsafe.Add(a, uint64(t)))
	ayB = 33
	if guarded && uint64(GQ+of) >= m.MaxMem || !guarded && uint64(GQ+of)|(m.MemSize.Load()-uint64(GQ+of+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GQ+of))) = uint8(ayB)
	aeU = *(*int64)(unsafe.Add(a, uint64(s)))
	uf = aeU + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = uf
	if 32766 < uint64(aeU) {
		goto c1
	}
	GR = *(*int64)(unsafe.Add(a, uint64(t)))
	ayC = 8
	if guarded && uint64(GR+uf) >= m.MaxMem || !guarded && uint64(GR+uf)|(m.MemSize.Load()-uint64(GR+uf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GR+uf))) = uint8(ayC)
	aEt = *(*int64)(unsafe.Add(a, uint64(s)))
	*(*int64)(unsafe.Add(a, uint64(s))) = aEt + 1
pS:
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+80)) >= 1<<48 {
		panic(oob{})
	}
	ug = *(*int64)(unsafe.Add(a, uint64(a8)+72))
	if ug == 0 {
		goto c2
	}
	aeV = ug & 3
	aeW = 0
	if 4 <= uint64(ug) {
		goto pT
	}
	NY = aeW
pU:
	if aeV == 0 {
		goto c2
	}
	if guarded {
		if uint64(NY)+uint64(a8)+328 >= m.MaxMem {
			panic(oob{})
		}
	}
	aeZ = aeV
	og = NY
pV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(a8+328+og)|(m.MemSize.Load()-uint64(a8+328+og+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a8+328+og))) = uint8(og)
	ae0 = 1
	ae1 = aeZ - ae0
	if ae1 != 0 {
		aeZ = ae1
		og = og + ae0
		goto pV
	}
c2:
	m.StepsLeft = d - 1
	Fn18013(m, t, B, ap, a8+328, ug)
	a = m.M
	d = m.StepsLeft
	aEx = *(*int64)(unsafe.Add(a, uint64(B)+uint64(_consts[33])))
	A = B
	g8 = s3
	g9 = s4
	fQ = o7
	fR = o8
	ha = s5
	c6 = aEx
	R = s6
	D = s
	S = a8
	T = s7
	k = t
	hb = s8
	hc = s9
	hd = ta
	he = tb
	hf = tc
	hg = td
	ft = te
	fu = tf
	fv = tg
	hh = th
	hi = ti
	hj = tj
	hk = tk
	hl = tl
	hm = tm
	hn = tn
	ho = to
	hp = tp
	hq = tq
	hr = tr
	hs = ts
	ht = tt
	hu = tu
	hv = tv
	hw = tw
	hx = tx
	hy = ty
	hz = tz
	hA = tA
	hB = tB
	hC = tC
	hD = tD
	hE = tE
	hF = tF
	hG = tG
	hH = tH
	hI = tI
	hJ = tJ
	hK = tK
	hL = tL
	hM = tM
	hN = tN
	hO = tO
	hP = tP
	hQ = tQ
	hR = tR
	hS = tS
	hT = tT
	hU = tU
	hV = tV
	hW = tW
	hX = tX
	hY = tY
	hZ = tZ
	h0 = t0
	h1 = t1
	h2 = t2
	h3 = t3
	h4 = t4
	h5 = t5
	h6 = t6
	oh = t7
	oi = t8
	oj = t9
	ok = ua
	ol = ub
	om = uc
	on = ud
	pd = o9
	fS = pa
	pe = pb
	pf = pc
	goto ac
pW:
	if aX == 0 {
		iI = 0
		goto V
	}
	awk = base.B2i32(aX == 1)
	if aX == 1 {
		goto pX
	}
	if guarded {
		if uint64(W)+uint64(_consts[67]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(W) >= m.MaxMem {
			panic(oob{})
		}
	}
	gW = sJ
	a4 = W
	FG = 0
	IY = 0
pY:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(a4-24)|(m.MemSize.Load()-uint64(a4-24+1)) >= 1<<48 {
		panic(oob{})
	}
	awl = int32(*(*uint8)(unsafe.Add(a, uint64(a4-24))))
	if awl == 0 {
		fh = gW
		we = IY
		goto c3
	}
	if IY&255 != 0 {
		goto pZ
	}
p0:
	fh = FG
	we = 1
c3:
	if !guarded && uint64(a4)|(m.MemSize.Load()-uint64(a4+1)) >= 1<<48 {
		panic(oob{})
	}
	awo = int32(*(*uint8)(unsafe.Add(a, uint64(a4))))
	if awo == 0 {
		FH = fh
		wf = we
		goto c4
	}
	if we&255 != 0 {
		goto p1
	}
p2:
	FH = FG + 1
	wf = 1
c4:
	NH = FG + 2
	if aX&-2 != NH {
		gW = FH
		a4 = a4 + 48
		FG = NH
		IY = wf
		goto pY
	}
	fi = FH
	NI = NH
	wg = wf
p3:
	awr = base.B2i32(aX&1 == 0)
	if aX&1 == 0 {
		FI = fi
		wh = wg
		goto a9
	}
	sN = ac + NI*24
	if guarded && uint64(sN) >= m.MaxMem || !guarded && uint64(sN)|(m.MemSize.Load()-uint64(sN+19)) >= 1<<48 {
		panic(oob{})
	}
	aws = int32(*(*uint8)(unsafe.Add(a, uint64(sN)+18)))
	if aws == 0 {
		FI = fi
		wh = wg
		goto a9
	}
	if wg&255 != 0 {
		goto p4
	}
p5:
	FI = NI
	wh = 1
a9:
	Sk = 0
	if wh&255 == Sk {
		iI = Sk
		goto V
	}
	wi = 0
	cK = ac + FI*24
	if guarded && uint64(cK) >= m.MaxMem || !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+19)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cK)+18)) = uint8(wi)
	aDR = *(*int64)(unsafe.Add(a, uint64(cK)+8))
	if !guarded && uint64(cK)|(m.MemSize.Load()-uint64(cK+21)) >= 1<<48 {
		panic(oob{})
	}
	awv = int32(*(*uint8)(unsafe.Add(a, uint64(cK)+20)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[68]))) = uint8(awv)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[69]))) = uint8(wi)
	FJ = *(*int64)(unsafe.Add(a, uint64(cK)))
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[70]))) = FJ
	aww = int32(*(*uint8)(unsafe.Add(a, uint64(cK)+19)))
	awx = aww & 1
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[71]))) = uint8(awx)
	aDS = aDR - FJ
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[72]))) = uint16(aDS)
	if aX == 1 {
		goto p6
	}
	if guarded {
		if uint64(W)+uint64(_consts[67]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(W) >= m.MaxMem {
			panic(oob{})
		}
	}
	gX = FJ
	a5 = W
	FK = 0
	IZ = wi
p7:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(a5-24)|(m.MemSize.Load()-uint64(a5-24+1)) >= 1<<48 {
		panic(oob{})
	}
	awy = int32(*(*uint8)(unsafe.Add(a, uint64(a5-24))))
	if awy == 0 {
		fj = gX
		wj = IZ
		goto c5
	}
	if IZ&255 != 0 {
		goto p8
	}
p9:
	fj = FK
	wj = 1
c5:
	if !guarded && uint64(a5)|(m.MemSize.Load()-uint64(a5+1)) >= 1<<48 {
		panic(oob{})
	}
	awB = int32(*(*uint8)(unsafe.Add(a, uint64(a5))))
	if awB == 0 {
		FL = fj
		wk = wj
		goto c6
	}
	if wj&255 != 0 {
		goto qa
	}
qb:
	FL = FK + 1
	wk = 1
c6:
	NJ = FK + 2
	if aX&-2 != NJ {
		gX = FL
		a5 = a5 + 48
		FK = NJ
		IZ = wk
		goto p7
	}
	fk = FL
	NK = NJ
	wl = wk
qc:
	if aX&1 == 0 {
		nI = fk
		wm = wl
		goto ba
	}
	sO = ac + NK*24
	if guarded && uint64(sO) >= m.MaxMem || !guarded && uint64(sO)|(m.MemSize.Load()-uint64(sO+19)) >= 1<<48 {
		panic(oob{})
	}
	awE = int32(*(*uint8)(unsafe.Add(a, uint64(sO)+18)))
	if awE == 0 {
		nI = fk
		wm = wl
		goto ba
	}
	if wl&255 != 0 {
		goto qd
	}
qe:
	nI = NK
	wm = 1
ba:
	if wm&255 == 0 {
		iI = 1
		goto V
	}
	wn = 0
	bS = ac + nI*24
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+19)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bS)+18)) = uint8(wn)
	if !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+20)) >= 1<<48 {
		panic(oob{})
	}
	awH = int32(*(*uint8)(unsafe.Add(a, uint64(bS)+19)))
	if !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+21)) >= 1<<48 {
		panic(oob{})
	}
	awI = int32(*(*uint8)(unsafe.Add(a, uint64(bS)+20)))
	ad1 = *(*int64)(unsafe.Add(a, uint64(bS)))
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[73]))) = ad1
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[74]))) = uint8(awI)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[75]))) = uint8(wn)
	awJ = awH & 1
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[76]))) = uint8(awJ)
	aDT = *(*int64)(unsafe.Add(a, uint64(bS)+8))
	aDU = aDT - ad1
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[77]))) = uint16(aDU)
	if aX == 1 {
		goto qf
	}
	if guarded {
		if uint64(W)+uint64(_consts[67]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(W) >= m.MaxMem {
			panic(oob{})
		}
	}
	gY = nI
	a6 = W
	FM = 0
	I0 = wn
qg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(a6-24)|(m.MemSize.Load()-uint64(a6-24+1)) >= 1<<48 {
		panic(oob{})
	}
	awK = int32(*(*uint8)(unsafe.Add(a, uint64(a6-24))))
	if awK == 0 {
		fl = gY
		wo = I0
		goto c7
	}
	if I0&255 != 0 {
		goto qh
	}
qi:
	fl = FM
	wo = 1
c7:
	if !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+1)) >= 1<<48 {
		panic(oob{})
	}
	awN = int32(*(*uint8)(unsafe.Add(a, uint64(a6))))
	if awN == 0 {
		FN = fl
		wp = wo
		goto c8
	}
	if wo&255 != 0 {
		goto qj
	}
qk:
	FN = FM + 1
	wp = 1
c8:
	NL = FM + 2
	if aX&-2 != NL {
		gY = FN
		a6 = a6 + 48
		FM = NL
		I0 = wp
		goto qg
	}
	fm = FN
	NM = NL
	wq = wp
ql:
	if aX&1 == 0 {
		FO = fm
		wr = wq
		goto bb
	}
	sP = ac + NM*24
	if guarded && uint64(sP) >= m.MaxMem || !guarded && uint64(sP)|(m.MemSize.Load()-uint64(sP+19)) >= 1<<48 {
		panic(oob{})
	}
	awQ = int32(*(*uint8)(unsafe.Add(a, uint64(sP)+18)))
	if awQ == 0 {
		FO = fm
		wr = wq
		goto bb
	}
	if wq&255 != 0 {
		goto qm
	}
qn:
	FO = NM
	wr = 1
bb:
	if wr&255 == 0 {
		iI = 2
		goto V
	}
	ws = 0
	cL = ac + FO*24
	if guarded && uint64(cL) >= m.MaxMem || !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+19)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cL)+18)) = uint8(ws)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[78]))) = uint8(ws)
	if !guarded && uint64(cL)|(m.MemSize.Load()-uint64(cL+21)) >= 1<<48 {
		panic(oob{})
	}
	awT = int32(*(*uint8)(unsafe.Add(a, uint64(cL)+20)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[79]))) = uint8(awT)
	aDV = *(*int64)(unsafe.Add(a, uint64(cL)+8))
	FP = *(*int64)(unsafe.Add(a, uint64(cL)))
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[80]))) = FP
	awU = int32(*(*uint8)(unsafe.Add(a, uint64(cL)+19)))
	awV = awU & 1
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[81]))) = uint8(awV)
	aDW = aDV - FP
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[82]))) = uint16(aDW)
	if aX == 1 {
		goto qo
	}
	if guarded {
		if uint64(W)+uint64(_consts[67]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(W) >= m.MaxMem {
			panic(oob{})
		}
	}
	gZ = FP
	a7 = W
	FQ = 0
	I1 = ws
qp:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(a7-24)|(m.MemSize.Load()-uint64(a7-24+1)) >= 1<<48 {
		panic(oob{})
	}
	awW = int32(*(*uint8)(unsafe.Add(a, uint64(a7-24))))
	if awW == 0 {
		fn = gZ
		wt = I1
		goto c9
	}
	if I1&255 != 0 {
		goto qq
	}
qr:
	fn = FQ
	wt = 1
c9:
	if !guarded && uint64(a7)|(m.MemSize.Load()-uint64(a7+1)) >= 1<<48 {
		panic(oob{})
	}
	awZ = int32(*(*uint8)(unsafe.Add(a, uint64(a7))))
	if awZ == 0 {
		FR = fn
		wu = wt
		goto da
	}
	if wt&255 != 0 {
		goto qs
	}
qt:
	FR = FQ + 1
	wu = 1
da:
	NN = FQ + 2
	if aX&-2 != NN {
		gZ = FR
		a7 = a7 + 48
		FQ = NN
		I1 = wu
		goto qp
	}
	fo = FR
	NO = NN
	wv = wu
qu:
	if aX&1 == 0 {
		FS = fo
		ww = wv
		goto bc
	}
	sQ = ac + NO*24
	if guarded && uint64(sQ) >= m.MaxMem || !guarded && uint64(sQ)|(m.MemSize.Load()-uint64(sQ+19)) >= 1<<48 {
		panic(oob{})
	}
	aw2 = int32(*(*uint8)(unsafe.Add(a, uint64(sQ)+18)))
	if aw2 == 0 {
		FS = fo
		ww = wv
		goto bc
	}
	if wv&255 != 0 {
		goto qv
	}
qw:
	FS = NO
	ww = 1
bc:
	if ww&255 == 0 {
		iI = 3
		goto V
	}
	cM = ac + FS*24
	Sl = 0
	if guarded && uint64(cM) >= m.MaxMem || !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+19)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cM)+18)) = uint8(Sl)
	aDX = *(*int64)(unsafe.Add(a, uint64(cM)+8))
	if !guarded && uint64(cM)|(m.MemSize.Load()-uint64(cM+21)) >= 1<<48 {
		panic(oob{})
	}
	aw5 = int32(*(*uint8)(unsafe.Add(a, uint64(cM)+20)))
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[83]))) = uint8(aw5)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[84]))) = uint8(Sl)
	ad2 = *(*int64)(unsafe.Add(a, uint64(cM)))
	*(*int64)(unsafe.Add(a, uint64(e)+uint64(_consts[85]))) = ad2
	aw6 = int32(*(*uint8)(unsafe.Add(a, uint64(cM)+19)))
	aw7 = aw6 & 1
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[86]))) = uint8(aw7)
	aDY = aDX - ad2
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[87]))) = uint16(aDY)
	iI = 4
V:
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[88]))) = uint8(iI)
	goto an
gu:
	auy = *(*int32)(unsafe.Add(a, uint64(h)+488))
	RE = 0
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[89]))) = uint16(RE)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[88]))) = uint8(RE)
	cH = *(*int64)(unsafe.Add(a, uint64(h)+72))
	if uint64(cH-17) < 18446744073709551601 {
		goto an
	}
	c0 = 0
	adi = h + 648
	*(*int64)(unsafe.Add(a, uint64(adi))) = c0
	adj = h + 640
	*(*int64)(unsafe.Add(a, uint64(adj))) = c0
	adk = h + 632
	*(*int64)(unsafe.Add(a, uint64(adk))) = c0
	adl = h + 624
	*(*int64)(unsafe.Add(a, uint64(adl))) = c0
	adm = h + 616
	*(*int64)(unsafe.Add(a, uint64(adm))) = c0
	adn = h + 608
	*(*int64)(unsafe.Add(a, uint64(adn))) = c0
	*(*int64)(unsafe.Add(a, uint64(Dh))) = c0
	*(*int64)(unsafe.Add(a, uint64(h)+592)) = c0
	RF = -1
	if guarded {
		if uint64(ap) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(C) >= m.MaxMem {
			panic(oob{})
		}
	}
	M8 = adh
	M9 = c0
qx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	aDd = *(*int64)(unsafe.Add(a, uint64(ap)))
	Fg = M9 << 2
	if !guarded && uint64(C+Fg)|(m.MemSize.Load()-uint64(C+Fg+4)) >= 1<<48 {
		panic(oob{})
	}
	aDe = int64(*(*uint32)(unsafe.Add(a, uint64(C+Fg))))
	sx = aDd + aDe*56
	Fh = sx + 674064
	if guarded && uint64(sx) >= m.MaxMem || !guarded && uint64(sx)|(m.MemSize.Load()-uint64(sx+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	Na = int64(*(*uint32)(unsafe.Add(a, uint64(sx)+uint64(_consts[10]))))
	Nb = *(*int64)(unsafe.Add(a, uint64(e)+144))
	if uint64(Nb) <= uint64(Na) {
		goto qy
	}
	Nc = Na
qz:
	if !guarded && uint64(Fh)|(m.MemSize.Load()-uint64(Fh+38)) >= 1<<48 {
		panic(oob{})
	}
	Nd = int64(*(*uint16)(unsafe.Add(a, uint64(Fh)+36)))
	if Nd == 0 {
		Ft = M8
		goto db
	}
	Fi = Nc << 4
	if guarded {
		if uint64(Fi+bl)+uint64(_consts[11]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(Fi+bl)+uint64(_consts[12]) >= m.MaxMem {
			panic(oob{})
		}
	}
	bM = M8
	bN = Fi + bl
	Fj = 0
qA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(bN-4)|(m.MemSize.Load()-uint64(bN-4+4)) >= 1<<48 {
		panic(oob{})
	}
	I = *(*int32)(unsafe.Add(a, uint64(bN-4)))
	if !guarded && uint64(bN-8)|(m.MemSize.Load()-uint64(bN-8+1)) >= 1<<48 {
		panic(oob{})
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint64(bN-8))))
	if guarded && uint64(base.I64_extend_i32_u(fO)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(fO))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(fO)+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	aDg = int64(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(fO))+uint64(_consts[14]))))
	switch base.I32_wrap_i64(aDg&7) - 2 {
	case 0:
		goto qB
	case 1:
		goto qC
	case 2:
		goto qD
	default:
		a3 = bM
	}
f:
	ado = Fj + 1
	if Nd != ado {
		bM = a3
		bN = bN + 16
		Fj = ado
		goto qA
	}
	adp = Nd
qE:
	ad = h + 592 + Fg
	if guarded {
		if uint64(a0)+uint64(Nc)*16+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	Nf = 0
qF:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gP = a0 + Fi + Nf<<4
	if !guarded && uint64(gP+8)|(m.MemSize.Load()-uint64(gP+8+8)) >= 1<<48 {
		panic(oob{})
	}
	cJ = *(*int64)(unsafe.Add(a, uint64(gP+8)))
	*(*int64)(unsafe.Add(a, uint64(h+672))) = cJ
	if guarded && uint64(gP) >= m.MaxMem || !guarded && uint64(gP)|(m.MemSize.Load()-uint64(gP+8)) >= 1<<48 {
		panic(oob{})
	}
	adq = *(*int64)(unsafe.Add(a, uint64(gP)))
	*(*int64)(unsafe.Add(a, uint64(h)+664)) = adq
	nE = h + 664
	b0 = 0
	aDj = m.G0
	L = aDj - 144
	m.G0 = L
	Fl = int64(*(*uint8)(unsafe.Add(a, uint64(nE))))
	if guarded && uint64(Fl) >= m.MaxMem || !guarded && uint64(Fl)|(m.MemSize.Load()-uint64(Fl+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	au0 = int32(*(*uint8)(unsafe.Add(a, uint64(Fl)+uint64(_consts[14]))))
	if au0&7 != 4 {
		bi = b0
		goto i
	}
	aDk = *(*int64)(unsafe.Add(a, uint64(nE)+8))
	au1 = int32(*(*uint8)(unsafe.Add(a, uint64(nE)+7)))
	RV = au1 << 24
	au2 = int32(*(*uint8)(unsafe.Add(a, uint64(nE)+4)))
	au3 = int32(*(*uint8)(unsafe.Add(a, uint64(nE)+6)))
	RW = int32(*(*uint8)(unsafe.Add(a, uint64(nE)+5)))
	o1 = RV | (au2 | au3<<16 | RW<<8)
	m.StepsLeft = d - 1
	Fn17997(m, L, o1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(L) >= m.MaxMem || !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+41)) >= 1<<48 {
		panic(oob{})
	}
	au4 = int32(*(*uint8)(unsafe.Add(a, uint64(L)+40)))
	if au4 != 0 {
		bi = b0
		goto i
	}
	m.StepsLeft = d - 1
	Fn18000(m, L+49, o1)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+56)) >= 1<<48 {
		panic(oob{})
	}
	au5 = int32(*(*uint8)(unsafe.Add(a, uint64(L)+55)))
	if au5 != 0 {
		goto qG
	}
qH:
	m.StepsLeft = d - 1
	Fn17998(m, L+56, o1, aDk)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+73)) >= 1<<48 {
		panic(oob{})
	}
	au8 = int32(*(*uint8)(unsafe.Add(a, uint64(L)+72)))
	if au8 == 0 {
		goto H
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint64(L)+60)))
	IN = int32(*(*uint8)(unsafe.Add(a, uint64(L)+56)))
	if 12 <= uint32(IN-33) {
		goto qI
	}
	RX = int32(*(*uint8)(unsafe.Add(a, uint64(L)+63)))
	if wb&255 != 0 {
		goto qJ
	}
	if uint32(RX) < 2 {
		bi = b0
		goto i
	}
H:
	m.StepsLeft = d - 1
	Fn17999(m, L+80, o1)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(L)|(m.MemSize.Load()-uint64(L+137)) >= 1<<48 {
		panic(oob{})
	}
	ava = int32(*(*uint8)(unsafe.Add(a, uint64(L)+136)))
	if ava == 0 {
		goto bd
	}
	avb = int32(*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[55]))))
	if avb == 0 {
		goto bd
	}
	avc = int32(*(*uint8)(unsafe.Add(a, uint64(L)+134)))
	if avc == 0 {
		bi = b0
		goto i
	}
	avd = int32(*(*uint8)(unsafe.Add(a, uint64(L)+133)))
	RY = avd & 63
	if 9 < uint32(RY) {
		goto bd
	}
	Fn = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(Fn+32768) >= m.MaxMem || !guarded && uint64(Fn+32768)|(m.MemSize.Load()-uint64(Fn+32768+8)) >= 1<<48 {
		panic(oob{})
	}
	aDm = *(*int64)(unsafe.Add(a, uint64(Fn+32768)))
	if base.I32_wrap_i64(int64(uint64(aDm)>>(uint(base.I64_extend_i32_u(RY))%64))&1) != 0 {
		bi = b0
		goto i
	}
bd:
	RZ = 1
	if o1&2145443840 != 448806912 {
		bi = RZ
		goto i
	}
	R0 = 12
	if base.B2i32(RW&R0 == R0)^base.B2i32(RV < 0) != 0 {
		bi = RZ
		goto i
	}
	Fo = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(Fo+32768) >= m.MaxMem || !guarded && uint64(Fo+32768)|(m.MemSize.Load()-uint64(Fo+32768+1)) >= 1<<48 {
		panic(oob{})
	}
	ave = int32(*(*uint8)(unsafe.Add(a, uint64(Fo+32768))))
	bi = base.B2i32(ave&16 == 0)
i:
	m.G0 = L + 144
	if bi&1 != 0 {
		goto an
	}
	R1 = base.I32_wrap_i64(adq)&255 - 76
	if 12 < uint32(R1) {
		gQ = cJ
		goto I
	}
	IO = int32(1) << (uint(R1) % 32)
	if IO&4871 == 0 {
		goto qK
	}
	ads = *(*int64)(unsafe.Add(a, uint64(h)+72))
	if ads == 0 {
		gQ = cJ
		goto I
	}
	Fp = *(*int64)(unsafe.Add(a, uint64(ap)))
	if guarded {
		if uint64(C) >= m.MaxMem {
			panic(oob{})
		}
	}
	sz = C
	adt = 0
	IP = 0
qL:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(sz)|(m.MemSize.Load()-uint64(sz+4)) >= 1<<48 {
		panic(oob{})
	}
	Fq = int64(*(*uint32)(unsafe.Add(a, uint64(sz))))
	if guarded && uint64(Fp+674064+Fq*56) >= m.MaxMem || !guarded && uint64(Fp+674064+Fq*56)|(m.MemSize.Load()-uint64(Fp+674064+Fq*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aDn = *(*int64)(unsafe.Add(a, uint64(Fp+674064+Fq*56)))
	if aDn == cJ {
		goto qM
	}
	adu = adt + 1
	if adu != ads {
		sz = sz + 4
		adt = adu
		IP = IP + 1
		goto qL
	}
	gQ = cJ
I:
	adx = Nf + 1
	if adx != adp {
		Nf = adx
		goto qF
	}
	Ft = gQ
db:
	ady = M9 + 1
	if ady != cH {
		M8 = Ft
		M9 = ady
		goto qx
	}
	aDs = *(*int64)(unsafe.Add(a, uint64(adi)))
	*(*int64)(unsafe.Add(a, uint64(h+384))) = aDs
	aDt = *(*int64)(unsafe.Add(a, uint64(adj)))
	*(*int64)(unsafe.Add(a, uint64(h+376))) = aDt
	aDu = *(*int64)(unsafe.Add(a, uint64(adk)))
	*(*int64)(unsafe.Add(a, uint64(h+368))) = aDu
	aDv = *(*int64)(unsafe.Add(a, uint64(adl)))
	*(*int64)(unsafe.Add(a, uint64(h+360))) = aDv
	aDw = *(*int64)(unsafe.Add(a, uint64(adm)))
	*(*int64)(unsafe.Add(a, uint64(h+352))) = aDw
	aDx = *(*int64)(unsafe.Add(a, uint64(adn)))
	*(*int64)(unsafe.Add(a, uint64(h+344))) = aDx
	aDy = *(*int64)(unsafe.Add(a, uint64(Dh)))
	*(*int64)(unsafe.Add(a, uint64(h+336))) = aDy
	aDz = *(*int64)(unsafe.Add(a, uint64(h)+592))
	*(*int64)(unsafe.Add(a, uint64(h)+328)) = aDz
	adz = cH & 30
	Fu = 1
	adA = Ft
	Fv = 0
qN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	IT = int32(1) << (uint(base.I32_wrap_i64(Fv)) % 32)
	bP = h + 328 + Fv<<2
	Fw = 0
	avj = base.B2i32(cH-Fu == Fw)
	if avj == 0 {
		goto qO
	}
	Nl = adA
	adC = Fw
qP:
	avm = base.B2i32(cH&Fu == 0)
	if cH&Fu == 0 {
		goto dc
	}
	sD = h + 328 + adC<<2
	if guarded && uint64(sD) >= m.MaxMem || !guarded && uint64(sD)|(m.MemSize.Load()-uint64(sD+4)) >= 1<<48 {
		panic(oob{})
	}
	R4 = *(*int32)(unsafe.Add(a, uint64(sD)))
	if R4&IT == 0 {
		goto dc
	}
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+4)) >= 1<<48 {
		panic(oob{})
	}
	avn = *(*int32)(unsafe.Add(a, uint64(bP)))
	*(*int32)(unsafe.Add(a, uint64(sD))) = avn | R4
dc:
	adD = Fv + 1
	if adD != cH {
		adA = Nl
		Fv = adD
		goto qN
	}
	if cH-Fu == Fw {
		goto qQ
	}
	R5 = 0
	if guarded {
		if uint64(h+328)+4 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(h+328) >= m.MaxMem {
			panic(oob{})
		}
	}
	Nm = 0
	fe = h + 328
	Nn = 1
	IU = R5
	R6 = R5
qR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	R7 = 0
	if !guarded && uint64(fe+4)|(m.MemSize.Load()-uint64(fe+4+4)) >= 1<<48 {
		panic(oob{})
	}
	avo = *(*int32)(unsafe.Add(a, uint64(fe+4)))
	iH = 1
	R8 = base.I32_wrap_i64(Nn)
	if !guarded && uint64(fe)|(m.MemSize.Load()-uint64(fe+4)) >= 1<<48 {
		panic(oob{})
	}
	avp = *(*int32)(unsafe.Add(a, uint64(fe)))
	R9 = (R7-int32(uint32(avo)>>(uint(base.I32_wrap_i64(Nm)|iH)%32))&iH)&(iH<<(uint(R8)%32)) | ((R7-int32(uint32(avp)>>(uint(IU)%32))&iH)&(iH<<(uint(R8-iH)%32)) | R6)
	adE = 2
	adF = Nn + adE
	No = Nm + adE
	if No != adz {
		Nm = No
		fe = fe + 8
		Nn = adF
		IU = IU + 2
		R6 = R9
		goto qR
	}
	adG = No
	IV = R9
	nF = adF - 1
qS:
	if avm == 0 {
		goto qT
	}
	IW = IV
qU:
	Sc = IW & 65535
	if Sc == 0 {
		goto an
	}
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[89]))) = uint16(IW)
	base.MemoryFill64(m, ac, int32(0), int64(384))
	adH = 0
	adI = adG
	gS = adH
	Fx = adH
qV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if int32(uint32(Sc)>>(uint(base.I32_wrap_i64(gS)&15)%32))&1 == 0 {
		sJ = adI
		aX = Fx
		goto dd
	}
	aDA = *(*int64)(unsafe.Add(a, uint64(ap)))
	if guarded && uint64(C+gS<<2) >= m.MaxMem || !guarded && uint64(C+gS<<2)|(m.MemSize.Load()-uint64(C+gS<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	aDB = int64(*(*uint32)(unsafe.Add(a, uint64(C+gS<<2))))
	gT = aDA + aDB*56
	if guarded && uint64(gT) >= m.MaxMem || !guarded && uint64(gT)|(m.MemSize.Load()-uint64(gT+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	Np = int64(*(*uint32)(unsafe.Add(a, uint64(gT)+uint64(_consts[10]))))
	Nq = *(*int64)(unsafe.Add(a, uint64(e)+144))
	if uint64(Nq) <= uint64(Np) {
		goto qW
	}
	Nr = Np
qX:
	Ns = a0 + Nr<<4
	Nt = 0
	if !guarded && uint64(gT+674064)|(m.MemSize.Load()-uint64(gT+674064+38)) >= 1<<48 {
		panic(oob{})
	}
	Fy = int64(*(*uint16)(unsafe.Add(a, uint64(gT+674064)+36)))
	if Fy == Nt {
		sE = Nt
		goto de
	}
	if guarded {
		if uint64(Ns)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	c1 = Ns
	Nu = Nt
qY:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(c1+8)|(m.MemSize.Load()-uint64(c1+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aDD = *(*int64)(unsafe.Add(a, uint64(c1+8)))
	*(*int64)(unsafe.Add(a, uint64(h+688))) = aDD
	if guarded && uint64(c1) >= m.MaxMem || !guarded && uint64(c1)|(m.MemSize.Load()-uint64(c1+8)) >= 1<<48 {
		panic(oob{})
	}
	aDE = *(*int64)(unsafe.Add(a, uint64(c1)))
	*(*int64)(unsafe.Add(a, uint64(h)+680)) = aDE
	m.StepsLeft = d - 1
	avr = Fn17994(m, h+680)
	a = m.M
	d = m.StepsLeft
	if avr&1 == 0 {
		sE = Nu
		goto de
	}
	adJ = Nu + 1
	if Fy != adJ {
		c1 = c1 + 16
		Nu = adJ
		goto qY
	}
	sE = Fy
de:
	v = 0
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj))) = v
	E = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[90]))) = uint8(E)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[91]))) = uint8(E)
	avs = 1
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[92]))) = uint16(avs)
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[93]))) = uint8(E)
	avt = 2
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[94]))) = uint16(avt)
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[95]))) = uint8(E)
	avu = 3
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[96]))) = uint16(avu)
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aT))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[97]))) = uint8(E)
	avv = 4
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[98]))) = uint16(avv)
	l = 8
	if !guarded && uint64(aj+l)|(m.MemSize.Load()-uint64(aj+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+l))) = v
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bc))) = E
	if !guarded && uint64(aV+l)|(m.MemSize.Load()-uint64(aV+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+l))) = v
	if !guarded && uint64(aU+l)|(m.MemSize.Load()-uint64(aU+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU+l))) = v
	if !guarded && uint64(aT+l)|(m.MemSize.Load()-uint64(aT+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aT+l))) = v
	if guarded && uint64(aK+l) >= m.MaxMem || !guarded && uint64(aK+l)|(m.MemSize.Load()-uint64(aK+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK+l))) = v
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aK))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[99]))) = uint8(E)
	avw = 5
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[100]))) = uint16(avw)
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS))) = v
	if !guarded && uint64(aS+l)|(m.MemSize.Load()-uint64(aS+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS+l))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[101]))) = uint8(E)
	avx = 6
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[102]))) = uint16(avx)
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR))) = v
	if !guarded && uint64(aR+l)|(m.MemSize.Load()-uint64(aR+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR+l))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[103]))) = uint8(E)
	avy = 7
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[104]))) = uint16(avy)
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ))) = v
	if !guarded && uint64(aQ+l)|(m.MemSize.Load()-uint64(aQ+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ+l))) = v
	avz = 8
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[105]))) = uint16(avz)
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[106]))) = uint8(E)
	if guarded && uint64(aJ+l) >= m.MaxMem || !guarded && uint64(aJ+l)|(m.MemSize.Load()-uint64(aJ+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ+l))) = v
	if guarded && uint64(aJ) >= m.MaxMem || !guarded && uint64(aJ)|(m.MemSize.Load()-uint64(aJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aJ))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[107]))) = uint8(E)
	avA = 9
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[108]))) = uint16(avA)
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP))) = v
	if !guarded && uint64(aP+l)|(m.MemSize.Load()-uint64(aP+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aP+l))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[109]))) = uint8(E)
	avB = 10
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[110]))) = uint16(avB)
	if guarded && uint64(aO) >= m.MaxMem || !guarded && uint64(aO)|(m.MemSize.Load()-uint64(aO+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO))) = v
	if !guarded && uint64(aO+l)|(m.MemSize.Load()-uint64(aO+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aO+l))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[111]))) = uint8(E)
	avC = 11
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[112]))) = uint16(avC)
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN))) = v
	if !guarded && uint64(aN+l)|(m.MemSize.Load()-uint64(aN+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aN+l))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[113]))) = uint8(E)
	avD = 12
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[114]))) = uint16(avD)
	if guarded && uint64(aM) >= m.MaxMem || !guarded && uint64(aM)|(m.MemSize.Load()-uint64(aM+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM))) = v
	if !guarded && uint64(aM+l)|(m.MemSize.Load()-uint64(aM+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aM+l))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[115]))) = uint8(E)
	avE = 13
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[116]))) = uint16(avE)
	if guarded && uint64(aI+l) >= m.MaxMem || !guarded && uint64(aI+l)|(m.MemSize.Load()-uint64(aI+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI+l))) = v
	if guarded && uint64(aI) >= m.MaxMem || !guarded && uint64(aI)|(m.MemSize.Load()-uint64(aI+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aI))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[117]))) = uint8(E)
	avF = 14
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[118]))) = uint16(avF)
	if guarded && uint64(aH+l) >= m.MaxMem || !guarded && uint64(aH+l)|(m.MemSize.Load()-uint64(aH+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH+l))) = v
	if guarded && uint64(aH) >= m.MaxMem || !guarded && uint64(aH)|(m.MemSize.Load()-uint64(aH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aH))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[119]))) = uint8(E)
	avG = 15
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[120]))) = uint16(avG)
	if guarded && uint64(aG+l) >= m.MaxMem || !guarded && uint64(aG+l)|(m.MemSize.Load()-uint64(aG+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG+l))) = v
	if guarded && uint64(aG) >= m.MaxMem || !guarded && uint64(aG)|(m.MemSize.Load()-uint64(aG+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aG))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[121]))) = uint8(E)
	avH = 16
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[122]))) = uint16(avH)
	if guarded && uint64(aF+l) >= m.MaxMem || !guarded && uint64(aF+l)|(m.MemSize.Load()-uint64(aF+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF+l))) = v
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aF))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[123]))) = uint8(E)
	avI = 17
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[124]))) = uint16(avI)
	if guarded && uint64(aE+l) >= m.MaxMem || !guarded && uint64(aE+l)|(m.MemSize.Load()-uint64(aE+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE+l))) = v
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[125]))) = uint8(E)
	avJ = 18
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[126]))) = uint16(avJ)
	if guarded && uint64(aD+l) >= m.MaxMem || !guarded && uint64(aD+l)|(m.MemSize.Load()-uint64(aD+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD+l))) = v
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[127]))) = uint8(E)
	avK = 19
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[128]))) = uint16(avK)
	if guarded && uint64(aC+l) >= m.MaxMem || !guarded && uint64(aC+l)|(m.MemSize.Load()-uint64(aC+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC+l))) = v
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[129]))) = uint8(E)
	avL = 20
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[130]))) = uint16(avL)
	if guarded && uint64(aB+l) >= m.MaxMem || !guarded && uint64(aB+l)|(m.MemSize.Load()-uint64(aB+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB+l))) = v
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[131]))) = uint8(E)
	avM = 21
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[132]))) = uint16(avM)
	if guarded && uint64(aA+l) >= m.MaxMem || !guarded && uint64(aA+l)|(m.MemSize.Load()-uint64(aA+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA+l))) = v
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[133]))) = uint8(E)
	avN = 22
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[134]))) = uint16(avN)
	if guarded && uint64(az+l) >= m.MaxMem || !guarded && uint64(az+l)|(m.MemSize.Load()-uint64(az+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az+l))) = v
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[135]))) = uint8(E)
	avO = 23
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[136]))) = uint16(avO)
	if guarded && uint64(ay+l) >= m.MaxMem || !guarded && uint64(ay+l)|(m.MemSize.Load()-uint64(ay+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+l))) = v
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[137]))) = uint8(E)
	avP = 24
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[138]))) = uint16(avP)
	if guarded && uint64(ax+l) >= m.MaxMem || !guarded && uint64(ax+l)|(m.MemSize.Load()-uint64(ax+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax+l))) = v
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[139]))) = uint8(E)
	avQ = 25
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[140]))) = uint16(avQ)
	if guarded && uint64(aw+l) >= m.MaxMem || !guarded && uint64(aw+l)|(m.MemSize.Load()-uint64(aw+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw+l))) = v
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[141]))) = uint8(E)
	avR = 26
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[142]))) = uint16(avR)
	if guarded && uint64(av+l) >= m.MaxMem || !guarded && uint64(av+l)|(m.MemSize.Load()-uint64(av+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av+l))) = v
	if guarded && uint64(av) >= m.MaxMem || !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(av))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[143]))) = uint8(E)
	avS = 27
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[144]))) = uint16(avS)
	if guarded && uint64(au+l) >= m.MaxMem || !guarded && uint64(au+l)|(m.MemSize.Load()-uint64(au+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au+l))) = v
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(au))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[145]))) = uint8(E)
	avT = 28
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[146]))) = uint16(avT)
	if guarded && uint64(at+l) >= m.MaxMem || !guarded && uint64(at+l)|(m.MemSize.Load()-uint64(at+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(at+l))) = v
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(at))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[147]))) = uint8(E)
	avU = 29
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[148]))) = uint16(avU)
	if guarded && uint64(as+l) >= m.MaxMem || !guarded && uint64(as+l)|(m.MemSize.Load()-uint64(as+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as+l))) = v
	if guarded && uint64(as) >= m.MaxMem || !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(as))) = v
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[149]))) = uint8(E)
	avV = 30
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[150]))) = uint16(avV)
	if guarded && uint64(ar+l) >= m.MaxMem || !guarded && uint64(ar+l)|(m.MemSize.Load()-uint64(ar+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar+l))) = v
	if guarded && uint64(ar) >= m.MaxMem || !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ar))) = v
	avW = 31
	*(*uint16)(unsafe.Add(a, uint64(e)+uint64(_consts[151]))) = uint16(avW)
	if guarded && uint64(aq+l) >= m.MaxMem || !guarded && uint64(aq+l)|(m.MemSize.Load()-uint64(aq+l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq+l))) = v
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq))) = v
	avX = 32
	*(*uint16)(unsafe.Add(a, uint64(h)+660)) = uint16(avX)
	if sE == v {
		sJ = Fy
		aX = Fx
		goto dd
	}
	adK = 64
	if uint64(adK) <= uint64(sE) {
		goto qZ
	}
	adL = sE
q0:
	if guarded {
		if uint64(a0)+uint64(Nr)*16+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	Nv = 0
	aW = Fx
q1:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ff = Ns + Nv<<4
	if !guarded && uint64(ff+8)|(m.MemSize.Load()-uint64(ff+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aDF = *(*int64)(unsafe.Add(a, uint64(ff+8)))
	if !guarded && uint64(h+752)|(m.MemSize.Load()-uint64(h+752+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(h+752))) = aDF
	if guarded && uint64(ff) >= m.MaxMem || !guarded && uint64(ff)|(m.MemSize.Load()-uint64(ff+8)) >= 1<<48 {
		panic(oob{})
	}
	nG = *(*int64)(unsafe.Add(a, uint64(ff)))
	*(*int64)(unsafe.Add(a, uint64(h)+744)) = nG
	m.StepsLeft = d - 1
	Fn18007(m, h+696, ff)
	a = m.M
	d = m.StepsLeft
	avY = int32(*(*uint8)(unsafe.Add(a, uint64(h)+720)))
	if avY == 0 {
		bR = nG
		bw = aW
		goto l
	}
	avZ = int32(*(*uint8)(unsafe.Add(a, uint64(h)+716)))
	if avZ&1 != 0 {
		bR = nG
		bw = aW
		goto l
	}
	Sd = int32(*(*uint8)(unsafe.Add(a, uint64(h)+713)))
	if 31 < uint32(Sd) {
		bR = nG
		bw = aW
		goto l
	}
	aDG = int64(*(*uint8)(unsafe.Add(a, uint64(h)+714)))
	Se = int32(*(*uint8)(unsafe.Add(a, uint64(h)+712)))
	adM = *(*int64)(unsafe.Add(a, uint64(h)+696))
	av0 = int32(*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[47]))))
	if av0 == 0 {
		goto df
	}
	Sf = base.I32_wrap_i64(nG)&255 - 65
	if 8 < uint32(Sf) {
		goto df
	}
	if int32(1)<<(uint(Sf)%32)&399 != 0 {
		bR = nG
		bw = aW
		goto l
	}
df:
	cv = aj + base.I64_extend_i32_u(Sd)&255*24
	if guarded && uint64(cv) >= m.MaxMem || !guarded && uint64(cv)|(m.MemSize.Load()-uint64(cv+19)) >= 1<<48 {
		panic(oob{})
	}
	av1 = int32(*(*uint8)(unsafe.Add(a, uint64(cv)+18)))
	if av1 != 0 {
		bR = cv
		bw = aW
		goto l
	}
	wc = int32(*(*uint16)(unsafe.Add(a, uint64(cv)+16)))
	if 31 < uint32(wc) {
		bR = cv
		bw = aW
		goto l
	}
	if int32(uint32(auy)>>(uint(wc)%32))&1 != 0 {
		bR = cv
		bw = aW
		goto l
	}
	if 536870912 < uint64(adM+268435456) {
		bR = cv
		bw = aW
		goto l
	}
	aDH = *(*int64)(unsafe.Add(a, uint64(cv)))
	sF = aDH + adM
	if 536870912 < uint64(sF+268435456) {
		bR = cv
		bw = aW
		goto l
	}
	Nw = aDG + sF - 1
	if aW != 0 {
		goto q2
	}
	adP = aW
q3:
	c2 = ac + aW*24
	if guarded && uint64(c2) >= m.MaxMem || !guarded && uint64(c2)|(m.MemSize.Load()-uint64(c2+21)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c2)+20)) = uint8(wc)
	IX = 1
	av6 = Se & IX
	*(*uint8)(unsafe.Add(a, uint64(c2)+19)) = uint8(av6)
	*(*uint8)(unsafe.Add(a, uint64(c2)+18)) = uint8(IX)
	*(*uint16)(unsafe.Add(a, uint64(c2)+16)) = uint16(IX)
	*(*int64)(unsafe.Add(a, uint64(c2)+8)) = Nw
	*(*int64)(unsafe.Add(a, uint64(c2))) = sF
	bR = adP
	bw = aW + 1
l:
	m.StepsLeft = d - 1
	Fn18008(m, aj, h+744, h+660)
	a = m.M
	d = m.StepsLeft
	adQ = Nv + 1
	if adQ != adL {
		Nv = adQ
		aW = bw
		goto q1
	}
	sJ = bR
	aX = bw
dd:
	adR = gS + 1
	if cH != adR {
		adI = sJ
		gS = adR
		Fx = aX
		goto qV
	}
	goto pW
qy:
	aDf = *(*int64)(unsafe.Add(a, uint64(e)+168))
	Nc = aDf&(Na-Nb) + Nb
	goto qz
v:
	if Fj == 0 {
		Ft = fc
		goto db
	}
	adp = Fj
	goto qE
q4:
	RU = I & 255
	if RU != 0 {
		goto q5
	}
	Ne = bM
q6:
	if 33554432 <= uint32(I) {
		fc = Ne
		goto v
	}
	a3 = Ne
	goto f
qD:
	if !guarded && m.MemSize.Load() < uint64(_consts[28]) {
		panic(oob{})
	}
	auz = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if auz != 0 {
		a3 = bM
		goto f
	}
	if guarded && uint64(bN) >= m.MaxMem || !guarded && uint64(bN)|(m.MemSize.Load()-uint64(bN+8)) >= 1<<48 {
		panic(oob{})
	}
	bO = *(*int64)(unsafe.Add(a, uint64(bN)))
	m.StepsLeft = d - 1
	Fn17997(m, h+696, I)
	a = m.M
	d = m.StepsLeft
	auA = int32(*(*uint8)(unsafe.Add(a, uint64(h)+736)))
	if auA != 0 {
		a3 = bO
		goto f
	}
	y = h + 680
	IL = 31
	fP = I & IL
	iE = int32(uint32(I) >> 30)
	iF = int32(uint32(I)>>5) & IL
	o0 = int32(uint32(I)>>16) & IL
	if I&1056964608 == 134217728 {
		goto q7
	}
	RL = I & -3841
	if RL == -721211297 {
		goto q8
	}
	if I&-3873 == -721211233 {
		goto q9
	}
	if RL == -721211169 {
		goto ra
	}
	if I&-32 == -720669664 {
		goto rb
	}
	if I&1073740800 == 952090624 {
		goto rc
	}
	if I&1059064832 == 941621248 {
		goto rd
	}
	RO = 0
	*(*int32)(unsafe.Add(a, uint64(y))) = RO
	*(*int32)(unsafe.Add(a, uint64(h+683))) = RO
g:
	auW = int32(*(*uint8)(unsafe.Add(a, uint64(h)+686)))
	if auW != 0 {
		a3 = bO
		goto f
	}
	m.StepsLeft = d - 1
	Fn17998(m, h+744, I, bO)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(h)|(m.MemSize.Load()-uint64(h+761)) >= 1<<48 {
		panic(oob{})
	}
	auX = int32(*(*uint8)(unsafe.Add(a, uint64(h)+760)))
	if auX == 0 {
		cI = bO
		goto C
	}
	wa = int32(*(*uint8)(unsafe.Add(a, uint64(h)+748)))
	RR = int32(*(*uint8)(unsafe.Add(a, uint64(h)+744)))
	iG = RR - 33
	if 12 <= uint32(iG) {
		goto re
	}
	RS = int32(*(*uint8)(unsafe.Add(a, uint64(h)+751)))
	if wa&255 != 0 {
		goto rf
	}
	if 1 < uint32(RS&255) {
		cI = bO
		goto C
	}
	a3 = bO
	goto f
qC:
	if uint32((fO-76)&255) < 13 {
		a3 = bM
		goto f
	}
	fc = bM
	goto v
qB:
	iD = fO - 33
	if uint32(iD) < 12 {
		goto q4
	}
	switch fO - 57 {
	case 0, 2:
	default:
		a3 = bM
		goto f
	case 8:
		goto rg
	}
	if I&223 != 0 {
		fc = bM
		goto v
	}
	a3 = bM
	goto f
rg:
	if 3 < uint32(I&255) {
		fc = bM
		goto v
	}
	if 3 <= uint32(int32(uint32(I)>>8)&255) {
		fc = bM
		goto v
	}
	a3 = bM
	goto f
q8:
	auU = 31
	*(*uint16)(unsafe.Add(a, uint64(y)+4)) = uint16(auU)
	*(*int32)(unsafe.Add(a, uint64(y))) = 522125318
	auV = 1
	*(*uint8)(unsafe.Add(a, uint64(y)+6)) = uint8(auV)
	goto g
rh:
	*(*uint8)(unsafe.Add(a, uint64(y)+4)) = uint8(o0)
	*(*uint8)(unsafe.Add(a, uint64(y)+3)) = uint8(iF)
	*(*uint8)(unsafe.Add(a, uint64(y)+2)) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint64(y)+1)) = uint8(iE)
	auS = 3
	*(*uint8)(unsafe.Add(a, uint64(y))) = uint8(auS)
	auT = 256
	*(*uint16)(unsafe.Add(a, uint64(y)+5)) = uint16(auT)
	goto g
ri:
	RQ = 0
	*(*int32)(unsafe.Add(a, uint64(y))) = RQ
	*(*int32)(unsafe.Add(a, uint64(h+683))) = RQ
	goto g
q7:
	IM = int32(uint32(I)>>10) & 31
	RG = I & 2097152
	RH = I & 4194304
	if I&8388608 != 0 {
		goto rj
	}
	if base.B2i32(RG == 0)&base.B2i32(IM == 31) == 0 {
		RI = 0
		*(*int32)(unsafe.Add(a, uint64(y))) = RI
		*(*int32)(unsafe.Add(a, uint64(h+683))) = RI
		goto g
	}
	if RH == 0 {
		goto rh
	}
	if o0 == 31 {
		goto rk
	}
	RK = 0
	*(*int32)(unsafe.Add(a, uint64(y))) = RK
	*(*int32)(unsafe.Add(a, uint64(h+683))) = RK
	goto g
rl:
	if IM != 31 {
		goto dg
	}
	if I&32768 == 0 {
		goto dg
	}
	if o0 == 31 {
		goto rm
	}
dg:
	RJ = 0
	*(*int32)(unsafe.Add(a, uint64(y))) = RJ
	*(*int32)(unsafe.Add(a, uint64(h+683))) = RJ
	goto g
rj:
	if RG == 0 {
		goto rl
	}
	if IM != 31 {
		goto ri
	}
	*(*uint8)(unsafe.Add(a, uint64(y)+4)) = uint8(o0)
	*(*uint8)(unsafe.Add(a, uint64(y)+3)) = uint8(iF)
	*(*uint8)(unsafe.Add(a, uint64(y)+2)) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint64(y)+1)) = uint8(iE)
	auB = 5
	*(*uint8)(unsafe.Add(a, uint64(y))) = uint8(auB)
	auC = 256
	*(*uint16)(unsafe.Add(a, uint64(y)+5)) = uint16(auC)
	goto g
rm:
	auD = 31
	*(*uint16)(unsafe.Add(a, uint64(y)+4)) = uint16(auD)
	*(*uint8)(unsafe.Add(a, uint64(y)+3)) = uint8(iF)
	*(*uint8)(unsafe.Add(a, uint64(y)+2)) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint64(y)+1)) = uint8(iE)
	auE = 1
	*(*uint8)(unsafe.Add(a, uint64(y)+6)) = uint8(auE)
	*(*uint8)(unsafe.Add(a, uint64(y))) = uint8(base.B2i32(RH == 0))
	goto g
rk:
	auF = 31
	*(*uint16)(unsafe.Add(a, uint64(y)+4)) = uint16(auF)
	*(*uint8)(unsafe.Add(a, uint64(y)+3)) = uint8(iF)
	*(*uint8)(unsafe.Add(a, uint64(y)+2)) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint64(y)+1)) = uint8(iE)
	auG = 2
	*(*uint8)(unsafe.Add(a, uint64(y))) = uint8(auG)
	auH = 1
	*(*uint8)(unsafe.Add(a, uint64(y)+6)) = uint8(auH)
	goto g
q9:
	auI = 31
	*(*uint16)(unsafe.Add(a, uint64(y)+4)) = uint16(auI)
	*(*int32)(unsafe.Add(a, uint64(y))) = 522125320
	auJ = 1
	*(*uint8)(unsafe.Add(a, uint64(y)+6)) = uint8(auJ)
	goto g
ra:
	auK = 31
	*(*uint16)(unsafe.Add(a, uint64(y)+4)) = uint16(auK)
	*(*int32)(unsafe.Add(a, uint64(y))) = 522125321
	auL = 1
	*(*uint8)(unsafe.Add(a, uint64(y)+6)) = uint8(auL)
	goto g
rb:
	*(*uint8)(unsafe.Add(a, uint64(y)+2)) = uint8(fP)
	auM = 775
	*(*uint16)(unsafe.Add(a, uint64(y))) = uint16(auM)
	*(*int32)(unsafe.Add(a, uint64(y)+3)) = 16785183
	goto g
rc:
	auN = 31
	*(*uint16)(unsafe.Add(a, uint64(y)+4)) = uint16(auN)
	*(*uint8)(unsafe.Add(a, uint64(y)+3)) = uint8(iF)
	*(*uint8)(unsafe.Add(a, uint64(y)+2)) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint64(y)+1)) = uint8(iE)
	auO = 0
	*(*uint8)(unsafe.Add(a, uint64(y))) = uint8(auO)
	auP = 1
	*(*uint8)(unsafe.Add(a, uint64(y)+6)) = uint8(auP)
	goto g
rn:
	RP = 0
	*(*int32)(unsafe.Add(a, uint64(y))) = RP
	*(*int32)(unsafe.Add(a, uint64(h+683))) = RP
	goto g
rd:
	RM = int32(uint32(I)>>12) & 7
	if I&32768 != 0 {
		goto ro
	}
	RN = RM
rp:
	*(*uint8)(unsafe.Add(a, uint64(y)+5)) = uint8(RN)
	*(*uint8)(unsafe.Add(a, uint64(y)+4)) = uint8(o0)
	*(*uint8)(unsafe.Add(a, uint64(y)+3)) = uint8(iF)
	*(*uint8)(unsafe.Add(a, uint64(y)+2)) = uint8(fP)
	*(*uint8)(unsafe.Add(a, uint64(y)+1)) = uint8(iE)
	auQ = 4
	*(*uint8)(unsafe.Add(a, uint64(y))) = uint8(auQ)
	auR = 1
	*(*uint8)(unsafe.Add(a, uint64(y)+6)) = uint8(auR)
	goto g
ro:
	if RM != 0 {
		goto rn
	}
	RN = 8
	goto rp
C:
	m.StepsLeft = d - 1
	Fn17999(m, h+328, I)
	a = m.M
	d = m.StepsLeft
	auZ = int32(*(*uint8)(unsafe.Add(a, uint64(h)+384)))
	if auZ != 0 {
		a3 = cI
		goto f
	}
	if I&2145443840 != 448806912 {
		fc = cI
		goto v
	}
	RT = 3072
	if base.B2i32(I&RT == RT)^base.B2i32(I < 0) != 0 {
		fc = cI
		goto v
	}
	a3 = cI
	goto f
rq:
	if wa&223 == 0 {
		a3 = bO
		goto f
	}
	cI = bO
	goto C
re:
	switch RR - 57 {
	case 0, 2:
		goto rq
	default:
		a3 = bO
		goto f
	case 8:
	}
	if 3 < uint32(wa&255) {
		cI = bO
		goto C
	}
	auY = int32(*(*uint8)(unsafe.Add(a, uint64(h)+749)))
	if 3 <= uint32(auY) {
		cI = bO
		goto C
	}
	a3 = bO
	goto f
rf:
	if uint32(iG&255) <= 10 {
		goto rr
	}
	sy = 0
rs:
	if sy != base.I64_extend_i32_u(wa)&255 {
		cI = sy
		goto C
	}
	if 2 <= uint32(RS&255) {
		cI = sy
		goto C
	}
	a3 = sy
	goto f
rr:
	if guarded && uint64(base.I64_extend_i32_u(iG)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(iG)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(iG)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aDh = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(iG)&255<<3)+uint64(_consts[31])))
	sy = aDh
	goto rs
q5:
	if uint32(iD&255) <= 10 {
		goto rt
	}
	Fk = 0
ru:
	if Fk != base.I64_extend_i32_u(RU) {
		fc = Fk
		goto v
	}
	Ne = Fk
	goto q6
rt:
	if guarded && uint64(base.I64_extend_i32_u(iD)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(iD)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(iD)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aDi = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(iD)&255<<3)+uint64(_consts[31])))
	Fk = aDi
	goto ru
qG:
	au6 = int32(*(*uint8)(unsafe.Add(a, uint64(L)+49)))
	if au6&254 != 4 {
		bi = b0
		goto i
	}
	Fm = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(Fm+32768) >= m.MaxMem || !guarded && uint64(Fm+32768)|(m.MemSize.Load()-uint64(Fm+32768+1)) >= 1<<48 {
		panic(oob{})
	}
	au7 = int32(*(*uint8)(unsafe.Add(a, uint64(Fm+32768))))
	if au7&32 != 0 {
		bi = b0
		goto i
	}
	goto qH
qI:
	switch IN - 57 {
	case 0, 2:
	default:
		bi = b0
		goto i
	case 8:
		goto rv
	}
	if wb&223 != 0 {
		goto H
	}
	bi = b0
	goto i
rv:
	if 3 < uint32(wb&255) {
		goto H
	}
	au9 = int32(*(*uint8)(unsafe.Add(a, uint64(L)+61)))
	if 3 <= uint32(au9) {
		goto H
	}
	bi = b0
	goto i
qJ:
	o2 = IN - 33
	if uint32(o2&255) <= 10 {
		goto rw
	}
	adr = 0
rx:
	if adr != base.I64_extend_i32_u(wb)&255 {
		goto H
	}
	if 2 <= uint32(RX) {
		goto H
	}
	bi = b0
	goto i
rw:
	if guarded && uint64(base.I64_extend_i32_u(o2)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(o2)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(o2)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aDl = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(o2)&255<<3)+uint64(_consts[31])))
	adr = aDl
	goto rx
be:
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(ad))) = IS
	gQ = Nj
	goto I
dh:
	if guarded {
		if uint64(C) >= m.MaxMem {
			panic(oob{})
		}
	}
	Nh = 0
	sB = C
	IR = 0
ry:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(sB)|(m.MemSize.Load()-uint64(sB+4)) >= 1<<48 {
		panic(oob{})
	}
	Fs = int64(*(*uint32)(unsafe.Add(a, uint64(sB))))
	if guarded && uint64(fd+Fs*56) >= m.MaxMem || !guarded && uint64(fd+Fs*56)|(m.MemSize.Load()-uint64(fd+Fs*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aDr = *(*int64)(unsafe.Add(a, uint64(fd+Fs*56)))
	if aDo != aDr {
		goto rz
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	avi = *(*int32)(unsafe.Add(a, uint64(ad)))
	Nj = Nh
	IS = int32(int64(avi) | int64(int32(1)<<(uint(IR)%32)))
	goto be
qM:
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	avh = *(*int32)(unsafe.Add(a, uint64(ad)))
	Nj = cJ
	IS = int32(int64(avh) | int64(int32(1)<<(uint(IP)%32)))
	goto be
rA:
	Ng = *(*int64)(unsafe.Add(a, uint64(h)+72))
	if Ng == 0 {
		gQ = cJ
		goto I
	}
	aDo = *(*int64)(unsafe.Add(a, uint64(Fh)+24))
	aDp = *(*int64)(unsafe.Add(a, uint64(ap)))
	fd = aDp + 674064
	if guarded {
		if uint64(C) >= m.MaxMem {
			panic(oob{})
		}
	}
	sA = C
	adv = 0
	IQ = 0
rB:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(sA)|(m.MemSize.Load()-uint64(sA+4)) >= 1<<48 {
		panic(oob{})
	}
	Fr = int64(*(*uint32)(unsafe.Add(a, uint64(sA))))
	if guarded && uint64(fd+Fr*56) >= m.MaxMem || !guarded && uint64(fd+Fr*56)|(m.MemSize.Load()-uint64(fd+Fr*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aDq = *(*int64)(unsafe.Add(a, uint64(fd+Fr*56)))
	if cJ != aDq {
		goto rC
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	avg = *(*int32)(unsafe.Add(a, uint64(ad)))
	*(*int32)(unsafe.Add(a, uint64(ad))) = int32(int64(avg) | int64(int32(1)<<(uint(IQ)%32)))
	goto dh
qK:
	if IO&224 != 0 {
		goto rA
	}
	if IO&3072 == 0 {
		gQ = cJ
		goto I
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+4)) >= 1<<48 {
		panic(oob{})
	}
	avf = *(*int32)(unsafe.Add(a, uint64(ad)))
	Nj = cJ
	IS = avf | int32(int64(RF<<(uint(base.I32_wrap_i64(cH))%32))^int64(RF))
	goto be
rC:
	adw = adv + 1
	if Ng != adw {
		sA = sA + 4
		adv = adw
		IQ = IQ + 1
		goto rB
	}
	goto dh
rz:
	Ni = Nh + 1
	if Ni != Ng {
		Nh = Ni
		sB = sB + 4
		IR = IR + 1
		goto ry
	}
	gQ = Ni
	goto I
qO:
	if guarded {
		if uint64(h+328) >= m.MaxMem {
			panic(oob{})
		}
	}
	gR = h + 328
	adB = Fw
rD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(gR)|(m.MemSize.Load()-uint64(gR+4)) >= 1<<48 {
		panic(oob{})
	}
	R2 = *(*int32)(unsafe.Add(a, uint64(gR)))
	if R2&IT != 0 {
		goto rE
	}
rF:
	sC = gR + 4
	if !guarded && uint64(sC)|(m.MemSize.Load()-uint64(sC+4)) >= 1<<48 {
		panic(oob{})
	}
	R3 = *(*int32)(unsafe.Add(a, uint64(sC)))
	if R3&IT != 0 {
		goto rG
	}
rH:
	Nk = adB + 2
	if adz != Nk {
		gR = gR + 8
		adB = Nk
		goto rD
	}
	Nl = sC
	adC = Nk
	goto qP
rE:
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+4)) >= 1<<48 {
		panic(oob{})
	}
	avk = *(*int32)(unsafe.Add(a, uint64(bP)))
	*(*int32)(unsafe.Add(a, uint64(gR))) = avk | R2
	goto rF
rG:
	if guarded && uint64(bP) >= m.MaxMem || !guarded && uint64(bP)|(m.MemSize.Load()-uint64(bP+4)) >= 1<<48 {
		panic(oob{})
	}
	avl = *(*int32)(unsafe.Add(a, uint64(bP)))
	*(*int32)(unsafe.Add(a, uint64(sC))) = avl | R3
	goto rH
qQ:
	adG = Nl
	IV = 0
	nF = 0
	goto qS
qT:
	if guarded && uint64(h+328+nF<<2) >= m.MaxMem || !guarded && uint64(h+328+nF<<2)|(m.MemSize.Load()-uint64(h+328+nF<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	avq = *(*int32)(unsafe.Add(a, uint64(h+328+nF<<2)))
	Sa = base.I32_wrap_i64(nF)
	Sb = 1
	IW = (0-int32(uint32(avq)>>(uint(Sa)%32))&Sb)&(Sb<<(uint(Sa&15)%32)) | IV
	goto qU
qW:
	aDC = *(*int64)(unsafe.Add(a, uint64(e)+168))
	Nr = aDC&(Np-Nq) + Nq
	goto qX
qZ:
	adL = adK
	goto q0
q2:
	if guarded {
		if uint64(bu) >= m.MaxMem {
			panic(oob{})
		}
	}
	Nx = aW
	bQ = bu
rI:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+1)) >= 1<<48 {
		panic(oob{})
	}
	av2 = int32(*(*uint8)(unsafe.Add(a, uint64(bQ))))
	if av2 != wc&255 {
		goto bf
	}
	if guarded && uint64(bQ-1) >= m.MaxMem || !guarded && uint64(bQ-1)|(m.MemSize.Load()-uint64(bQ-1+1)) >= 1<<48 {
		panic(oob{})
	}
	av3 = int32(*(*uint8)(unsafe.Add(a, uint64(bQ-1))))
	if av3 != Se&1 {
		goto bf
	}
	sG = bQ - 12
	if guarded && uint64(sG) >= m.MaxMem || !guarded && uint64(sG)|(m.MemSize.Load()-uint64(sG+8)) >= 1<<48 {
		panic(oob{})
	}
	adN = *(*int64)(unsafe.Add(a, uint64(sG)))
	if Nw < adN {
		goto rJ
	}
	Ny = Nw
rK:
	sH = bQ - 20
	if guarded && uint64(sH) >= m.MaxMem || !guarded && uint64(sH)|(m.MemSize.Load()-uint64(sH+8)) >= 1<<48 {
		panic(oob{})
	}
	adO = *(*int64)(unsafe.Add(a, uint64(sH)))
	if adO < sF {
		goto rL
	}
	Nz = sF
rM:
	if 128 < Ny-Nz {
		goto bf
	}
	*(*int64)(unsafe.Add(a, uint64(sG))) = Ny
	*(*int64)(unsafe.Add(a, uint64(sH))) = Nz
	sI = bQ - 4
	if guarded && uint64(sI) >= m.MaxMem || !guarded && uint64(sI)|(m.MemSize.Load()-uint64(sI+2)) >= 1<<48 {
		panic(oob{})
	}
	av4 = int32(*(*uint16)(unsafe.Add(a, uint64(sI))))
	av5 = av4 + 1
	*(*uint16)(unsafe.Add(a, uint64(sI))) = uint16(av5)
	bR = Nx
	bw = aW
	goto l
rN:
	if 16 <= uint64(aW) {
		bR = Fz
		bw = aW
		goto l
	}
	adP = Fz
	goto q3
bf:
	Fz = Nx - 1
	if Fz != 0 {
		Nx = Fz
		bQ = bQ + 24
		goto rI
	}
	goto rN
rJ:
	Ny = adN
	goto rK
rL:
	Nz = adO
	goto rM
gv:
	m.StepsLeft = d - 1
	Fn18009(m, f, aZ, e9, a2)
	a = m.M
	d = m.StepsLeft
	sK = *(*int64)(unsafe.Add(a, uint64(g)))
	if 32767 < uint64(sK) {
		goto di
	}
	FA = *(*int64)(unsafe.Add(a, uint64(f)))
	av7 = 3
	if guarded && uint64(FA+sK) >= m.MaxMem || !guarded && uint64(FA+sK)|(m.MemSize.Load()-uint64(FA+sK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(FA+sK))) = uint8(av7)
	adS = *(*int64)(unsafe.Add(a, uint64(g)))
	sL = adS + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = sL
	if 32766 < uint64(adS) {
		goto di
	}
	FB = *(*int64)(unsafe.Add(a, uint64(f)))
	av8 = 64
	if guarded && uint64(FB+sL) >= m.MaxMem || !guarded && uint64(FB+sL)|(m.MemSize.Load()-uint64(FB+sL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(FB+sL))) = uint8(av8)
	aDI = *(*int64)(unsafe.Add(a, uint64(g)))
	*(*int64)(unsafe.Add(a, uint64(g))) = aDI + 1
rO:
	awa = *(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42])))
	*(*int32)(unsafe.Add(a, uint64(e)+uint64(_consts[42]))) = awa + 1
	goto gw
di:
	av9 = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(av9)
	goto rO
gy:
	NC = aDM
	goto gz
gA:
	adV = *(*int64)(unsafe.Add(a, uint64(g)))
	if dy == 0 {
		A = e
		g8 = b6
		g9 = b7
		fQ = bU
		fR = bV
		ha = b8
		c6 = adV
		R = bd
		D = g
		S = h
		T = be
		k = f
		hb = C
		hc = b9
		hd = a2
		he = w
		hf = ac
		hg = ca
		ft = aZ
		fu = cF
		fv = cG
		hh = a0
		hi = W
		hj = cb
		hk = cc
		hl = aj
		hm = bJ
		hn = cd
		ho = bl
		hp = aq
		hq = ar
		hr = as
		hs = at
		ht = au
		hu = av
		hv = aw
		hw = ax
		hx = ay
		hy = az
		hz = aA
		hA = aB
		hB = aC
		hC = aD
		hD = aE
		hE = aF
		hF = aG
		hG = aH
		hH = aI
		hI = aM
		hJ = aN
		hK = aO
		hL = aP
		hM = aJ
		hN = aQ
		hO = aR
		hP = aS
		hQ = aK
		hR = aT
		hS = aU
		hT = aV
		hU = ce
		hV = cf
		hW = cg
		hX = ch
		hY = ci
		hZ = cj
		h0 = ck
		h1 = bu
		h2 = cl
		h3 = bK
		h4 = bL
		h5 = cm
		h6 = bc
		oh = cn
		oi = co
		oj = cp
		ok = cq
		ol = cr
		om = cs
		on = ct
		pd = bW
		fS = bZ
		pe = bn
		pf = bX
		goto ac
	}
	fg = adV
	goto bN
gB:
	FC = *(*int64)(unsafe.Add(a, uint64(f)))
	awc = 12
	if guarded && uint64(FC+nH) >= m.MaxMem || !guarded && uint64(FC+nH)|(m.MemSize.Load()-uint64(FC+nH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(FC+nH))) = uint8(awc)
	aDN = *(*int64)(unsafe.Add(a, uint64(g)))
	adW = aDN + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = adW
	sM = adW
	goto gC
bM:
	Sj = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(Sj)
	if dy == Sj {
		A = e
		g8 = b6
		g9 = b7
		fQ = bU
		fR = bV
		ha = b8
		c6 = NG
		R = bd
		D = g
		S = h
		T = be
		k = f
		hb = C
		hc = b9
		hd = a2
		he = w
		hf = ac
		hg = ca
		ft = aZ
		fu = cF
		fv = cG
		hh = a0
		hi = W
		hj = cb
		hk = cc
		hl = aj
		hm = bJ
		hn = cd
		ho = bl
		hp = aq
		hq = ar
		hr = as
		hs = at
		ht = au
		hu = av
		hv = aw
		hw = ax
		hx = ay
		hy = az
		hz = aA
		hA = aB
		hB = aC
		hC = aD
		hD = aE
		hE = aF
		hF = aG
		hG = aH
		hH = aI
		hI = aM
		hJ = aN
		hK = aO
		hL = aP
		hM = aJ
		hN = aQ
		hO = aR
		hP = aS
		hQ = aK
		hR = aT
		hS = aU
		hT = aV
		hU = ce
		hV = cf
		hW = cg
		hX = ch
		hY = ci
		hZ = cj
		h0 = ck
		h1 = bu
		h2 = cl
		h3 = bK
		h4 = bL
		h5 = cm
		h6 = bc
		oh = cn
		oi = co
		oj = cp
		ok = cq
		ol = cr
		om = cs
		on = ct
		pd = bW
		fS = bZ
		pe = bn
		pf = bX
		goto ac
	}
	fg = NG
	goto bN
gD:
	if 32767 < uint64(sM) {
		NG = sM
		goto bM
	}
	gU = sM
	ND = base.I64_extend_i32_u(wd)
	Sg = wd
rP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint64(gU) <= 32767 {
		goto rQ
	}
	awg = 0
	*(*uint8)(unsafe.Add(a, uint64(e)+uint64(_consts[40]))) = uint8(awg)
	NE = gU
rR:
	adY = int64(uint64(ND) >> 7)
	Sh = base.I32_wrap_i64(adY)
	if base.B2i32(uint64(ND) < 16384) == 0 {
		gU = NE
		ND = adY
		Sg = Sh
		goto rP
	}
	gV = NE
	Si = Sh
	goto gE
rQ:
	FD = *(*int64)(unsafe.Add(a, uint64(f)))
	awf = Sg | 128
	if guarded && uint64(FD+gU) >= m.MaxMem || !guarded && uint64(FD+gU)|(m.MemSize.Load()-uint64(FD+gU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(FD+gU))) = uint8(awf)
	aDO = *(*int64)(unsafe.Add(a, uint64(g)))
	adX = aDO + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = adX
	NE = adX
	goto rR
gF:
	FF = *(*int64)(unsafe.Add(a, uint64(f)))
	awh = 11
	if guarded && uint64(FF+fg) >= m.MaxMem || !guarded && uint64(FF+fg)|(m.MemSize.Load()-uint64(FF+fg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(FF+fg))) = uint8(awh)
	aDQ = *(*int64)(unsafe.Add(a, uint64(g)))
	adZ = aDQ + 1
	*(*int64)(unsafe.Add(a, uint64(g))) = adZ
	ad0 = adZ
	goto gG
pX:
	fi = sJ
	NI = 0
	wg = 0
	goto p3
pZ:
	if guarded && uint64(a4-26) >= m.MaxMem || !guarded && uint64(a4-26)|(m.MemSize.Load()-uint64(a4-26+2)) >= 1<<48 {
		panic(oob{})
	}
	awm = int32(*(*uint16)(unsafe.Add(a, uint64(a4-26))))
	if guarded && uint64(w+gW*24) >= m.MaxMem || !guarded && uint64(w+gW*24)|(m.MemSize.Load()-uint64(w+gW*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awn = int32(*(*uint16)(unsafe.Add(a, uint64(w+gW*24))))
	if uint32(awm) <= uint32(awn) {
		fh = gW
		we = 1
		goto c3
	}
	goto p0
p1:
	if guarded && uint64(a4-2) >= m.MaxMem || !guarded && uint64(a4-2)|(m.MemSize.Load()-uint64(a4-2+2)) >= 1<<48 {
		panic(oob{})
	}
	awp = int32(*(*uint16)(unsafe.Add(a, uint64(a4-2))))
	if guarded && uint64(w+fh*24) >= m.MaxMem || !guarded && uint64(w+fh*24)|(m.MemSize.Load()-uint64(w+fh*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awq = int32(*(*uint16)(unsafe.Add(a, uint64(w+fh*24))))
	if uint32(awp) <= uint32(awq) {
		FH = fh
		wf = 1
		goto c4
	}
	goto p2
p4:
	awt = int32(*(*uint16)(unsafe.Add(a, uint64(sN)+16)))
	if guarded && uint64(w+fi*24) >= m.MaxMem || !guarded && uint64(w+fi*24)|(m.MemSize.Load()-uint64(w+fi*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awu = int32(*(*uint16)(unsafe.Add(a, uint64(w+fi*24))))
	if uint32(awt) <= uint32(awu) {
		FI = fi
		wh = 1
		goto a9
	}
	goto p5
p6:
	fk = FJ
	NK = 0
	wl = wi
	goto qc
p8:
	if guarded && uint64(a5-26) >= m.MaxMem || !guarded && uint64(a5-26)|(m.MemSize.Load()-uint64(a5-26+2)) >= 1<<48 {
		panic(oob{})
	}
	awz = int32(*(*uint16)(unsafe.Add(a, uint64(a5-26))))
	if guarded && uint64(w+gX*24) >= m.MaxMem || !guarded && uint64(w+gX*24)|(m.MemSize.Load()-uint64(w+gX*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awA = int32(*(*uint16)(unsafe.Add(a, uint64(w+gX*24))))
	if uint32(awz) <= uint32(awA) {
		fj = gX
		wj = 1
		goto c5
	}
	goto p9
qa:
	if guarded && uint64(a5-2) >= m.MaxMem || !guarded && uint64(a5-2)|(m.MemSize.Load()-uint64(a5-2+2)) >= 1<<48 {
		panic(oob{})
	}
	awC = int32(*(*uint16)(unsafe.Add(a, uint64(a5-2))))
	if guarded && uint64(w+fj*24) >= m.MaxMem || !guarded && uint64(w+fj*24)|(m.MemSize.Load()-uint64(w+fj*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awD = int32(*(*uint16)(unsafe.Add(a, uint64(w+fj*24))))
	if uint32(awC) <= uint32(awD) {
		FL = fj
		wk = 1
		goto c6
	}
	goto qb
qd:
	awF = int32(*(*uint16)(unsafe.Add(a, uint64(sO)+16)))
	if guarded && uint64(w+fk*24) >= m.MaxMem || !guarded && uint64(w+fk*24)|(m.MemSize.Load()-uint64(w+fk*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awG = int32(*(*uint16)(unsafe.Add(a, uint64(w+fk*24))))
	if uint32(awF) <= uint32(awG) {
		nI = fk
		wm = 1
		goto ba
	}
	goto qe
qf:
	fm = nI
	NM = 0
	wq = wn
	goto ql
qh:
	if guarded && uint64(a6-26) >= m.MaxMem || !guarded && uint64(a6-26)|(m.MemSize.Load()-uint64(a6-26+2)) >= 1<<48 {
		panic(oob{})
	}
	awL = int32(*(*uint16)(unsafe.Add(a, uint64(a6-26))))
	if guarded && uint64(w+gY*24) >= m.MaxMem || !guarded && uint64(w+gY*24)|(m.MemSize.Load()-uint64(w+gY*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awM = int32(*(*uint16)(unsafe.Add(a, uint64(w+gY*24))))
	if uint32(awL) <= uint32(awM) {
		fl = gY
		wo = 1
		goto c7
	}
	goto qi
qj:
	if guarded && uint64(a6-2) >= m.MaxMem || !guarded && uint64(a6-2)|(m.MemSize.Load()-uint64(a6-2+2)) >= 1<<48 {
		panic(oob{})
	}
	awO = int32(*(*uint16)(unsafe.Add(a, uint64(a6-2))))
	if guarded && uint64(w+fl*24) >= m.MaxMem || !guarded && uint64(w+fl*24)|(m.MemSize.Load()-uint64(w+fl*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awP = int32(*(*uint16)(unsafe.Add(a, uint64(w+fl*24))))
	if uint32(awO) <= uint32(awP) {
		FN = fl
		wp = 1
		goto c8
	}
	goto qk
qm:
	awR = int32(*(*uint16)(unsafe.Add(a, uint64(sP)+16)))
	if guarded && uint64(w+fm*24) >= m.MaxMem || !guarded && uint64(w+fm*24)|(m.MemSize.Load()-uint64(w+fm*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awS = int32(*(*uint16)(unsafe.Add(a, uint64(w+fm*24))))
	if uint32(awR) <= uint32(awS) {
		FO = fm
		wr = 1
		goto bb
	}
	goto qn
qo:
	fo = FP
	NO = 0
	wv = ws
	goto qu
qq:
	if guarded && uint64(a7-26) >= m.MaxMem || !guarded && uint64(a7-26)|(m.MemSize.Load()-uint64(a7-26+2)) >= 1<<48 {
		panic(oob{})
	}
	awX = int32(*(*uint16)(unsafe.Add(a, uint64(a7-26))))
	if guarded && uint64(w+gZ*24) >= m.MaxMem || !guarded && uint64(w+gZ*24)|(m.MemSize.Load()-uint64(w+gZ*24+2)) >= 1<<48 {
		panic(oob{})
	}
	awY = int32(*(*uint16)(unsafe.Add(a, uint64(w+gZ*24))))
	if uint32(awX) <= uint32(awY) {
		fn = gZ
		wt = 1
		goto c9
	}
	goto qr
qs:
	if guarded && uint64(a7-2) >= m.MaxMem || !guarded && uint64(a7-2)|(m.MemSize.Load()-uint64(a7-2+2)) >= 1<<48 {
		panic(oob{})
	}
	aw0 = int32(*(*uint16)(unsafe.Add(a, uint64(a7-2))))
	if guarded && uint64(w+fn*24) >= m.MaxMem || !guarded && uint64(w+fn*24)|(m.MemSize.Load()-uint64(w+fn*24+2)) >= 1<<48 {
		panic(oob{})
	}
	aw1 = int32(*(*uint16)(unsafe.Add(a, uint64(w+fn*24))))
	if uint32(aw0) <= uint32(aw1) {
		FR = fn
		wu = 1
		goto da
	}
	goto qt
qv:
	aw3 = int32(*(*uint16)(unsafe.Add(a, uint64(sQ)+16)))
	if guarded && uint64(w+fo*24) >= m.MaxMem || !guarded && uint64(w+fo*24)|(m.MemSize.Load()-uint64(w+fo*24+2)) >= 1<<48 {
		panic(oob{})
	}
	aw4 = int32(*(*uint16)(unsafe.Add(a, uint64(w+fo*24))))
	if uint32(aw3) <= uint32(aw4) {
		FS = fo
		ww = 1
		goto bc
	}
	goto qw
o8:
	aD1 = *(*int64)(unsafe.Add(a, uint64(e)+168))
	NR = aD1&(NP-NQ) + NQ
	goto o9
pb:
	if FU == 0 {
		goto cX
	}
	NT = FU
	goto pc
rS:
	axl = 1
	if guarded && uint64(h+664+bx) >= m.MaxMem || !guarded && uint64(h+664+bx)|(m.MemSize.Load()-uint64(h+664+bx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h+664+bx))) = uint8(axl)
	goto cY
bg:
	by = 0
	goto k
bh:
	axd = int32(*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[55]))))
	if axd == 0 {
		goto D
	}
	m.StepsLeft = d - 1
	Fn17999(m, bf, I2)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+57)) >= 1<<48 {
		panic(oob{})
	}
	axe = int32(*(*uint8)(unsafe.Add(a, uint64(bf)+56)))
	if axe == 0 {
		goto D
	}
	axf = int32(*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[55]))))
	if axf == 0 {
		goto D
	}
	axg = int32(*(*uint8)(unsafe.Add(a, uint64(bf)+12)))
	axh = int32(*(*uint8)(unsafe.Add(a, uint64(bf)+54)))
	if axh != 0 {
		goto rT
	}
rU:
	switch axg - 23 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8:
		goto D
	default:
		goto bg
	case 28, 29, 30, 31, 32, 33, 34, 35, 36, 63, 64, 65, 66, 67, 68:
		goto rV
	}
rW:
	by = 1
	goto k
rX:
	by = 4
	goto k
rY:
	if Sm&2 != 0 {
		goto rZ
	}
	Sr = -4
r0:
	by = Sr
	goto k
pg:
	So = Sm << 24
	axa = int32(*(*uint8)(unsafe.Add(a, uint64(sV)+4)))
	axb = int32(*(*uint8)(unsafe.Add(a, uint64(sV)+6)))
	Sp = int32(*(*uint8)(unsafe.Add(a, uint64(sV)+5)))
	I2 = So | (axa | axb<<16 | Sp<<8)
	m.StepsLeft = d - 1
	Fn17997(m, bf, I2)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(bf) >= m.MaxMem || !guarded && uint64(bf)|(m.MemSize.Load()-uint64(bf+41)) >= 1<<48 {
		panic(oob{})
	}
	axc = int32(*(*uint8)(unsafe.Add(a, uint64(bf)+40)))
	if axc == 0 {
		goto bh
	}
	Sq = int32(*(*uint8)(unsafe.Add(a, uint64(bf)+20)))
	if 14 < uint32(Sq) {
		goto bh
	}
	if int32(1)<<(uint(Sq)%32)&24959 == 0 {
		goto bh
	}
	goto bg
pf:
	if 2 <= uint32((iJ-79)&255) {
		goto r1
	}
	Sn = 0
r2:
	by = Sn
	goto k
pe:
	switch iJ - 5 {
	case 0, 2, 4, 6, 8:
		goto rW
	default:
		goto bg
	case 18:
		goto rX
	case 19:
		by = 2
		goto k
	case 27:
		goto rY
	}
r1:
	Sn = -4
	goto r2
rZ:
	Sr = 3
	goto r0
D:
	St = 4
	if I2&2145443840 != 448806912 {
		by = St
		goto k
	}
	Su = 12
	if base.B2i32(Sp&Su == Su)^base.B2i32(So < 0) != 0 {
		by = St
		goto k
	}
	FW = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(FW+32768) >= m.MaxMem || !guarded && uint64(FW+32768)|(m.MemSize.Load()-uint64(FW+32768+1)) >= 1<<48 {
		panic(oob{})
	}
	axk = int32(*(*uint8)(unsafe.Add(a, uint64(FW+32768))))
	if axk&16 != 0 {
		goto r3
	}
	Sv = -4
r4:
	by = Sv
	goto k
rT:
	axi = int32(*(*uint8)(unsafe.Add(a, uint64(bf)+53)))
	Ss = axi & 63
	if 9 < uint32(Ss) {
		goto D
	}
	FV = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(FV+32768) >= m.MaxMem || !guarded && uint64(FV+32768)|(m.MemSize.Load()-uint64(FV+32768+8)) >= 1<<48 {
		panic(oob{})
	}
	aD8 = *(*int64)(unsafe.Add(a, uint64(FV+32768)))
	if int64(uint64(aD8)>>(uint(base.I64_extend_i32_u(Ss))%64))&1 == 0 {
		goto D
	}
	goto rU
rV:
	axj = int32(*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[152]))))
	if axj != 0 {
		by = 0
		goto k
	}
	goto D
r3:
	Sv = 0
	goto r4
ph:
	if Sw == 1 {
		goto rS
	}
	goto cY
pj:
	nK = h + 328
	b1 = 0
	aD9 = m.G0
	N = aD9 - 144
	m.G0 = N
	FY = int64(*(*uint8)(unsafe.Add(a, uint64(nK))))
	if guarded && uint64(FY) >= m.MaxMem || !guarded && uint64(FY)|(m.MemSize.Load()-uint64(FY+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	axn = int32(*(*uint8)(unsafe.Add(a, uint64(FY)+uint64(_consts[14]))))
	if axn&7 != 4 {
		bj = b1
		goto j
	}
	aEa = *(*int64)(unsafe.Add(a, uint64(nK)+8))
	axo = int32(*(*uint8)(unsafe.Add(a, uint64(nK)+7)))
	Sz = axo << 24
	axp = int32(*(*uint8)(unsafe.Add(a, uint64(nK)+4)))
	axq = int32(*(*uint8)(unsafe.Add(a, uint64(nK)+6)))
	SA = int32(*(*uint8)(unsafe.Add(a, uint64(nK)+5)))
	o3 = Sz | (axp | axq<<16 | SA<<8)
	m.StepsLeft = d - 1
	Fn17997(m, N, o3)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(N) >= m.MaxMem || !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+41)) >= 1<<48 {
		panic(oob{})
	}
	axr = int32(*(*uint8)(unsafe.Add(a, uint64(N)+40)))
	if axr != 0 {
		bj = b1
		goto j
	}
	m.StepsLeft = d - 1
	Fn18000(m, N+49, o3)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+56)) >= 1<<48 {
		panic(oob{})
	}
	axs = int32(*(*uint8)(unsafe.Add(a, uint64(N)+55)))
	if axs != 0 {
		goto r5
	}
r6:
	m.StepsLeft = d - 1
	Fn17998(m, N+56, o3, aEa)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+73)) >= 1<<48 {
		panic(oob{})
	}
	axv = int32(*(*uint8)(unsafe.Add(a, uint64(N)+72)))
	if axv == 0 {
		goto J
	}
	wx = int32(*(*uint8)(unsafe.Add(a, uint64(N)+60)))
	I3 = int32(*(*uint8)(unsafe.Add(a, uint64(N)+56)))
	if 12 <= uint32(I3-33) {
		goto r7
	}
	SB = int32(*(*uint8)(unsafe.Add(a, uint64(N)+63)))
	if wx&255 != 0 {
		goto r8
	}
	if uint32(SB) < 2 {
		bj = b1
		goto j
	}
J:
	m.StepsLeft = d - 1
	Fn17999(m, N+80, o3)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(N)|(m.MemSize.Load()-uint64(N+137)) >= 1<<48 {
		panic(oob{})
	}
	axx = int32(*(*uint8)(unsafe.Add(a, uint64(N)+136)))
	if axx == 0 {
		goto bi
	}
	axy = int32(*(*uint8)(unsafe.Add(a, uint64(f)+uint64(_consts[55]))))
	if axy == 0 {
		goto bi
	}
	axz = int32(*(*uint8)(unsafe.Add(a, uint64(N)+134)))
	if axz == 0 {
		bj = b1
		goto j
	}
	axA = int32(*(*uint8)(unsafe.Add(a, uint64(N)+133)))
	SC = axA & 63
	if 9 < uint32(SC) {
		goto bi
	}
	F0 = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(F0+32768) >= m.MaxMem || !guarded && uint64(F0+32768)|(m.MemSize.Load()-uint64(F0+32768+8)) >= 1<<48 {
		panic(oob{})
	}
	aEc = *(*int64)(unsafe.Add(a, uint64(F0+32768)))
	if base.I32_wrap_i64(int64(uint64(aEc)>>(uint(base.I64_extend_i32_u(SC))%64))&1) != 0 {
		bj = b1
		goto j
	}
bi:
	SD = 1
	if o3&2145443840 != 448806912 {
		bj = SD
		goto j
	}
	SE = 12
	if base.B2i32(SA&SE == SE)^base.B2i32(Sz < 0) != 0 {
		bj = SD
		goto j
	}
	F1 = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(F1+32768) >= m.MaxMem || !guarded && uint64(F1+32768)|(m.MemSize.Load()-uint64(F1+32768+1)) >= 1<<48 {
		panic(oob{})
	}
	axB = int32(*(*uint8)(unsafe.Add(a, uint64(F1+32768))))
	bj = base.B2i32(axB&16 == 0)
j:
	m.G0 = N + 144
	if bj&1 != 0 {
		B = e
		s3 = b6
		s4 = b7
		o7 = bU
		o8 = bV
		s5 = b8
		s6 = bd
		s = g
		a8 = h
		s7 = be
		t = f
		s8 = C
		s9 = b9
		ta = a2
		tb = w
		tc = ac
		td = ca
		te = aZ
		tf = cF
		tg = cG
		th = a0
		ti = W
		tj = cb
		tk = cc
		tl = aj
		tm = bJ
		tn = cd
		to = bl
		tp = aq
		tq = ar
		tr = as
		ts = at
		tt = au
		tu = av
		tv = aw
		tw = ax
		tx = ay
		ty = az
		tz = aA
		tA = aB
		tB = aC
		tC = aD
		tD = aE
		tE = aF
		tF = aG
		tG = aH
		tH = aI
		tI = aM
		tJ = aN
		tK = aO
		tL = aP
		tM = aJ
		tN = aQ
		tO = aR
		tP = aS
		tQ = aK
		tR = aT
		tS = aU
		tT = aV
		tU = ce
		tV = cf
		tW = cg
		tX = ch
		tY = ci
		tZ = cj
		t0 = ck
		t1 = bu
		t2 = cl
		t3 = bK
		t4 = bL
		t5 = cm
		t6 = bc
		t7 = cn
		t8 = co
		t9 = cp
		ua = cq
		ub = cr
		uc = cs
		ud = ct
		o9 = bW
		pa = bZ
		pb = bn
		pc = bX
		goto ao
	}
	goto pk
r5:
	axt = int32(*(*uint8)(unsafe.Add(a, uint64(N)+49)))
	if axt&254 != 4 {
		bj = b1
		goto j
	}
	FZ = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(FZ+32768) >= m.MaxMem || !guarded && uint64(FZ+32768)|(m.MemSize.Load()-uint64(FZ+32768+1)) >= 1<<48 {
		panic(oob{})
	}
	axu = int32(*(*uint8)(unsafe.Add(a, uint64(FZ+32768))))
	if axu&32 != 0 {
		bj = b1
		goto j
	}
	goto r6
r7:
	switch I3 - 57 {
	case 0, 2:
	default:
		bj = b1
		goto j
	case 8:
		goto r9
	}
	if wx&223 != 0 {
		goto J
	}
	bj = b1
	goto j
r9:
	if 3 < uint32(wx&255) {
		goto J
	}
	axw = int32(*(*uint8)(unsafe.Add(a, uint64(N)+61)))
	if 3 <= uint32(axw) {
		goto J
	}
	bj = b1
	goto j
r8:
	o4 = I3 - 33
	if uint32(o4&255) <= 10 {
		goto sa
	}
	ad7 = 0
sb:
	if ad7 != base.I64_extend_i32_u(wx)&255 {
		goto J
	}
	if 2 <= uint32(SB) {
		goto J
	}
	bj = b1
	goto j
sa:
	if guarded && uint64(base.I64_extend_i32_u(o4)&255<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(o4)&255<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(o4)&255<<3+int64(_consts[30]))) >= 1<<48 {
		panic(oob{})
	}
	aEb = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(o4)&255<<3)+uint64(_consts[31])))
	ad7 = aEb
	goto sb
dj:
	if guarded && uint64(h+744+nL) >= m.MaxMem || !guarded && uint64(h+744+nL)|(m.MemSize.Load()-uint64(h+744+nL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h+744+nL))) = uint8(Sx)
	s2 = h + 680 + nL
	SK = 255
	if guarded && uint64(s2) >= m.MaxMem || !guarded && uint64(s2)|(m.MemSize.Load()-uint64(s2+1)) >= 1<<48 {
		panic(oob{})
	}
	axD = int32(*(*uint8)(unsafe.Add(a, uint64(s2))))
	SL = axD + 1
	if uint32(SK) <= uint32(SL) {
		goto sc
	}
	SM = SL
sd:
	*(*uint8)(unsafe.Add(a, uint64(s2))) = uint8(SM)
	goto q
dk:
	aEh = *(*int64)(unsafe.Add(a, uint64(sT)+24))
	if guarded {
		if uint64(C) >= m.MaxMem {
			panic(oob{})
		}
	}
	s1 = C
	F7 = 0
se:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(s1)|(m.MemSize.Load()-uint64(s1+4)) >= 1<<48 {
		panic(oob{})
	}
	F8 = int64(*(*uint32)(unsafe.Add(a, uint64(s1))))
	if guarded && uint64(s0+674064+F8*56) >= m.MaxMem || !guarded && uint64(s0+674064+F8*56)|(m.MemSize.Load()-uint64(s0+674064+F8*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aEi = *(*int64)(unsafe.Add(a, uint64(s0+674064+F8*56)))
	if aEh != aEi {
		goto sf
	}
	if bx == F7 {
		goto q
	}
	nL = F7
	goto dj
bj:
	if F2 == 0 {
		goto q
	}
	aEg = *(*int64)(unsafe.Add(a, uint64(ap)))
	s0 = aEg
	goto dk
pn:
	if bx == F4 {
		goto q
	}
	nL = F4
	goto dj
sg:
	if F2 == 0 {
		goto q
	}
	sX = *(*int64)(unsafe.Add(a, uint64(ap)))
	if guarded {
		if uint64(C) >= m.MaxMem {
			panic(oob{})
		}
	}
	sY = C
	fp = 0
sh:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(sY)|(m.MemSize.Load()-uint64(sY+4)) >= 1<<48 {
		panic(oob{})
	}
	F6 = int64(*(*uint32)(unsafe.Add(a, uint64(sY))))
	if guarded && uint64(sX+674064+F6*56) >= m.MaxMem || !guarded && uint64(sX+674064+F6*56)|(m.MemSize.Load()-uint64(sX+674064+F6*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aEf = *(*int64)(unsafe.Add(a, uint64(sX+674064+F6*56)))
	if FX != aEf {
		goto si
	}
	if bx == fp {
		goto bj
	}
	if guarded && uint64(h+744+fp) >= m.MaxMem || !guarded && uint64(h+744+fp)|(m.MemSize.Load()-uint64(h+744+fp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h+744+fp))) = uint8(Sx)
	sZ = h + 680 + fp
	SH = 255
	if guarded && uint64(sZ) >= m.MaxMem || !guarded && uint64(sZ)|(m.MemSize.Load()-uint64(sZ+1)) >= 1<<48 {
		panic(oob{})
	}
	axC = int32(*(*uint8)(unsafe.Add(a, uint64(sZ))))
	SI = axC + 1
	if uint32(SH) <= uint32(SI) {
		goto sj
	}
	SJ = SI
sk:
	*(*uint8)(unsafe.Add(a, uint64(sZ))) = uint8(SJ)
	goto bj
pl:
	if SG&224 == 0 {
		goto q
	}
	F2 = *(*int64)(unsafe.Add(a, uint64(h)+72))
	aEd = *(*int64)(unsafe.Add(a, uint64(sT)))
	if FX != aEd {
		goto sg
	}
	goto bj
si:
	aea = fp + 1
	if aea != F2 {
		sY = sY + 4
		fp = aea
		goto sh
	}
	s0 = sX
	goto dk
sj:
	SJ = SH
	goto sk
sf:
	aeb = F7 + 1
	if F2 != aeb {
		s1 = s1 + 4
		F7 = aeb
		goto se
	}
	goto q
sc:
	SM = SK
	goto sd
po:
	if guarded {
		if uint64(h)+665 >= m.MaxMem {
			panic(oob{})
		}
	}
	bg = 1
	o5 = SN
sl:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(h+664+bg)|(m.MemSize.Load()-uint64(h+664+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	axE = int32(*(*uint8)(unsafe.Add(a, uint64(h+664+bg))))
	if axE == 0 {
		o6 = o5
		goto bk
	}
	if guarded && uint64(h+680+bg) >= m.MaxMem || !guarded && uint64(h+680+bg)|(m.MemSize.Load()-uint64(h+680+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	axF = int32(*(*uint8)(unsafe.Add(a, uint64(h+680+bg))))
	if axF != 1 {
		o6 = o5
		goto bk
	}
	if guarded && uint64(h+744+bg) >= m.MaxMem || !guarded && uint64(h+744+bg)|(m.MemSize.Load()-uint64(h+744+bg+1)) >= 1<<48 {
		panic(oob{})
	}
	aEj = int64(*(*uint8)(unsafe.Add(a, uint64(h+744+bg))))
	if uint64(bg-1) < uint64(aEj) {
		o6 = o5
		goto bk
	}
	o6 = int32(int64(int32(1)<<(uint(base.I32_wrap_i64(bg)&15)%32)) | int64(o5))
bk:
	aee = bg + 1
	if FT != aee {
		bg = aee
		o5 = o6
		goto sl
	}
	SO = o6
	goto pp
pq:
	*(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56]))) = 1
	goto pr
cZ:
	axJ = 0
	if !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+int64(_consts[45]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(axJ)
	fq = aeh
	goto ps
pv:
	Gg = *(*int64)(unsafe.Add(a, uint64(t)))
	axQ = 224
	if guarded && uint64(Gg+nQ) >= m.MaxMem || !guarded && uint64(Gg+nQ)|(m.MemSize.Load()-uint64(Gg+nQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gg+nQ))) = uint8(axQ)
	aem = *(*int64)(unsafe.Add(a, uint64(s)))
	nR = aem + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nR
	if 32766 < uint64(aem) {
		Gj = nR
		goto a4
	}
	Gh = *(*int64)(unsafe.Add(a, uint64(t)))
	axR = 182
	if guarded && uint64(Gh+nR) >= m.MaxMem || !guarded && uint64(Gh+nR)|(m.MemSize.Load()-uint64(Gh+nR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gh+nR))) = uint8(axR)
	aen = *(*int64)(unsafe.Add(a, uint64(s)))
	nS = aen + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nS
	if 32767 <= uint64(aen) {
		Gj = nS
		goto a4
	}
	Gi = *(*int64)(unsafe.Add(a, uint64(t)))
	axS = 4
	if guarded && uint64(Gi+nS) >= m.MaxMem || !guarded && uint64(Gi+nS)|(m.MemSize.Load()-uint64(Gi+nS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gi+nS))) = uint8(axS)
	aEm = *(*int64)(unsafe.Add(a, uint64(s)))
	aeo = aEm + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aeo
	g2 = aeo
	goto pw
pt:
	if 32767 < uint64(fq) {
		Gf = fq
		goto a3
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	Gb = *(*int64)(unsafe.Add(a, uint64(t)))
	axL = 167
	if guarded && uint64(Gb+fq) >= m.MaxMem || !guarded && uint64(Gb+fq)|(m.MemSize.Load()-uint64(Gb+fq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gb+fq))) = uint8(axL)
	aEl = *(*int64)(unsafe.Add(a, uint64(s)))
	aei = aEl + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aei
	g1 = aei
	goto pu
px:
	*(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56]))) = 9
	goto py
c0:
	axX = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(axX)
	fr = aer
	goto pz
pC:
	Gq = *(*int64)(unsafe.Add(a, uint64(t)))
	ax2 = 48
	if guarded && uint64(Gq+nV) >= m.MaxMem || !guarded && uint64(Gq+nV)|(m.MemSize.Load()-uint64(Gq+nV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gq+nV))) = uint8(ax2)
	aev = *(*int64)(unsafe.Add(a, uint64(s)))
	nW = aev + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nW
	if 32766 < uint64(aev) {
		NV = nW
		goto dl
	}
	Gr = *(*int64)(unsafe.Add(a, uint64(t)))
	ax3 = 66
	if guarded && uint64(Gr+nW) >= m.MaxMem || !guarded && uint64(Gr+nW)|(m.MemSize.Load()-uint64(Gr+nW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gr+nW))) = uint8(ax3)
	aew = *(*int64)(unsafe.Add(a, uint64(s)))
	nX = aew + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nX
	if 32766 < uint64(aew) {
		NV = nX
		goto dl
	}
	Gs = *(*int64)(unsafe.Add(a, uint64(t)))
	ax4 = 16
	if guarded && uint64(Gs+nX) >= m.MaxMem || !guarded && uint64(Gs+nX)|(m.MemSize.Load()-uint64(Gs+nX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gs+nX))) = uint8(ax4)
	aex = *(*int64)(unsafe.Add(a, uint64(s)))
	nY = aex + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nY
	if uint64(aex) < 32767 {
		goto sm
	}
	NV = nY
dl:
	ax5 = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ax5)
	ue = NV
	goto ap
pA:
	if 32767 < uint64(fr) {
		Gp = fr
		goto a5
	}
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	Gm = *(*int64)(unsafe.Add(a, uint64(t)))
	axZ = 167
	if guarded && uint64(Gm+fr) >= m.MaxMem || !guarded && uint64(Gm+fr)|(m.MemSize.Load()-uint64(Gm+fr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gm+fr))) = uint8(axZ)
	aEo = *(*int64)(unsafe.Add(a, uint64(s)))
	aes = aEo + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aes
	g3 = aes
	goto pB
sm:
	Gt = *(*int64)(unsafe.Add(a, uint64(t)))
	ax6 = 136
	if guarded && uint64(Gt+nY) >= m.MaxMem || !guarded && uint64(Gt+nY)|(m.MemSize.Load()-uint64(Gt+nY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gt+nY))) = uint8(ax6)
	aey = *(*int64)(unsafe.Add(a, uint64(s)))
	nZ = aey + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = nZ
	if 32766 < uint64(aey) {
		ue = nZ
		goto ap
	}
	Gu = *(*int64)(unsafe.Add(a, uint64(t)))
	ax7 = 66
	if guarded && uint64(Gu+nZ) >= m.MaxMem || !guarded && uint64(Gu+nZ)|(m.MemSize.Load()-uint64(Gu+nZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gu+nZ))) = uint8(ax7)
	aez = *(*int64)(unsafe.Add(a, uint64(s)))
	n0 = aez + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n0
	if 32767 <= uint64(aez) {
		ue = n0
		goto ap
	}
	Gv = *(*int64)(unsafe.Add(a, uint64(t)))
	ax8 = 255
	if guarded && uint64(Gv+n0) >= m.MaxMem || !guarded && uint64(Gv+n0)|(m.MemSize.Load()-uint64(Gv+n0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gv+n0))) = uint8(ax8)
	aeA = *(*int64)(unsafe.Add(a, uint64(s)))
	n1 = aeA + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n1
	if 32766 < uint64(aeA) {
		ue = n1
		goto ap
	}
	Gw = *(*int64)(unsafe.Add(a, uint64(t)))
	ax9 = 1
	if guarded && uint64(Gw+n1) >= m.MaxMem || !guarded && uint64(Gw+n1)|(m.MemSize.Load()-uint64(Gw+n1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gw+n1))) = uint8(ax9)
	aeB = *(*int64)(unsafe.Add(a, uint64(s)))
	n2 = aeB + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n2
	if 32766 < uint64(aeB) {
		aeD = n2
		goto pD
	}
	Gx = *(*int64)(unsafe.Add(a, uint64(t)))
	aya = 131
	if guarded && uint64(Gx+n2) >= m.MaxMem || !guarded && uint64(Gx+n2)|(m.MemSize.Load()-uint64(Gx+n2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Gx+n2))) = uint8(aya)
	aEp = *(*int64)(unsafe.Add(a, uint64(s)))
	aeC = aEp + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aeC
	g4 = aeC
	goto pE
pF:
	*(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56]))) = 8
	goto pG
aq:
	ayi = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ayi)
	g5 = GC
	goto pH
pI:
	*(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56]))) = 8
	goto pJ
a6:
	ayn = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ayn)
	g6 = NW
	goto pK
pL:
	*(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56]))) = 11
	goto pM
sn:
	GL = *(*int64)(unsafe.Add(a, uint64(t)))
	ayv = 134
	if guarded && uint64(GL+ob) >= m.MaxMem || !guarded && uint64(GL+ob)|(m.MemSize.Load()-uint64(GL+ob+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GL+ob))) = uint8(ayv)
	aeQ = *(*int64)(unsafe.Add(a, uint64(s)))
	oc = aeQ + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = oc
	if 32766 < uint64(aeQ) {
		GP = oc
		goto a8
	}
	GM = *(*int64)(unsafe.Add(a, uint64(t)))
	ayw = 66
	if guarded && uint64(GM+oc) >= m.MaxMem || !guarded && uint64(GM+oc)|(m.MemSize.Load()-uint64(GM+oc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GM+oc))) = uint8(ayw)
	aeR = *(*int64)(unsafe.Add(a, uint64(s)))
	od = aeR + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = od
	if 32766 < uint64(aeR) {
		GP = od
		goto a8
	}
	GN = *(*int64)(unsafe.Add(a, uint64(t)))
	ayx = 1
	if guarded && uint64(GN+od) >= m.MaxMem || !guarded && uint64(GN+od)|(m.MemSize.Load()-uint64(GN+od+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GN+od))) = uint8(ayx)
	aeS = *(*int64)(unsafe.Add(a, uint64(s)))
	oe = aeS + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = oe
	if 32766 < uint64(aeS) {
		GP = oe
		goto a8
	}
	GO = *(*int64)(unsafe.Add(a, uint64(t)))
	ayy = 132
	if guarded && uint64(GO+oe) >= m.MaxMem || !guarded && uint64(GO+oe)|(m.MemSize.Load()-uint64(GO+oe+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GO+oe))) = uint8(ayy)
	aEs = *(*int64)(unsafe.Add(a, uint64(s)))
	aeT = aEs + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = aeT
	of = aeT
	goto pP
so:
	GH = *(*int64)(unsafe.Add(a, uint64(t)))
	ayr = 11
	if guarded && uint64(GH+n8) >= m.MaxMem || !guarded && uint64(GH+n8)|(m.MemSize.Load()-uint64(GH+n8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GH+n8))) = uint8(ayr)
	aeN = *(*int64)(unsafe.Add(a, uint64(s)))
	n9 = aeN + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n9
	if 32766 < uint64(aeN) {
		GK = n9
		goto a7
	}
	GI = *(*int64)(unsafe.Add(a, uint64(t)))
	ays = 66
	if guarded && uint64(GI+n9) >= m.MaxMem || !guarded && uint64(GI+n9)|(m.MemSize.Load()-uint64(GI+n9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GI+n9))) = uint8(ays)
	aeO = *(*int64)(unsafe.Add(a, uint64(s)))
	oa = aeO + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = oa
	if 32766 < uint64(aeO) {
		GK = oa
		goto a7
	}
	GJ = *(*int64)(unsafe.Add(a, uint64(t)))
	ayt = 1
	if guarded && uint64(GJ+oa) >= m.MaxMem || !guarded && uint64(GJ+oa)|(m.MemSize.Load()-uint64(GJ+oa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GJ+oa))) = uint8(ayt)
	aeP = *(*int64)(unsafe.Add(a, uint64(s)))
	ob = aeP + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = ob
	if uint64(aeP) < 32767 {
		goto sn
	}
	GK = ob
	goto a7
pN:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	GG = *(*int64)(unsafe.Add(a, uint64(t)))
	ayp = 33
	if guarded && uint64(GG+g6) >= m.MaxMem || !guarded && uint64(GG+g6)|(m.MemSize.Load()-uint64(GG+g6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GG+g6))) = uint8(ayp)
	aeL = *(*int64)(unsafe.Add(a, uint64(s)))
	n8 = aeL + 1
	*(*int64)(unsafe.Add(a, uint64(s))) = n8
	if uint64(aeL) < 32767 {
		goto so
	}
	aeM = n8
	goto pO
pQ:
	*(*int32)(unsafe.Add(a, uint64(B)+uint64(_consts[56]))) = 8
	goto pR
c1:
	ayD = 0
	*(*uint8)(unsafe.Add(a, uint64(B)+uint64(_consts[40]))) = uint8(ayD)
	goto pS
pT:
	if guarded {
		if uint64(a8)+328 >= m.MaxMem {
			panic(oob{})
		}
	}
	g7 = aeW
sp:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fs = a8 + 328 + g7
	if !guarded && uint64(fs)|(m.MemSize.Load()-uint64(fs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fs))) = uint8(g7)
	GS = 3
	aEu = g7 + GS
	if !guarded && uint64(fs+GS)|(m.MemSize.Load()-uint64(fs+GS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fs+GS))) = uint8(aEu)
	aeX = 2
	aEv = g7 + aeX
	*(*uint8)(unsafe.Add(a, uint64(fs+aeX))) = uint8(aEv)
	aeY = 1
	aEw = g7 + aeY
	*(*uint8)(unsafe.Add(a, uint64(fs+aeY))) = uint8(aEw)
	NX = g7 + 4
	if NX != ug&-4 {
		g7 = NX
		goto sp
	}
	NY = NX
	goto pU
gH:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	GT = *(*int64)(unsafe.Add(a, uint64(k)))
	ayE = 11
	if guarded && uint64(GT+c6) >= m.MaxMem || !guarded && uint64(GT+c6)|(m.MemSize.Load()-uint64(GT+c6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GT+c6))) = uint8(ayE)
	if guarded && uint64(D) >= m.MaxMem || !guarded && uint64(D)|(m.MemSize.Load()-uint64(D+8)) >= 1<<48 {
		panic(oob{})
	}
	aEy = *(*int64)(unsafe.Add(a, uint64(D)))
	*(*int64)(unsafe.Add(a, uint64(D))) = aEy + 1
	goto gI
gK:
	SQ = base.I32_wrap_i64(NZ)
	m.StepsLeft = d - 1
	Fn18021(m, k, 55, 3, SQ, (SQ+37)&255)
	a = m.M
	d = m.StepsLeft
	goto gL
gN:
	m.StepsLeft = d - 1
	Fn18022(m, k, base.I32_wrap_i64(N0))
	a = m.M
	d = m.StepsLeft
	goto gO
gP:
	m.StepsLeft = d - 1
	Fn18021(m, k, 55, 3, 35, 69)
	a = m.M
	d = m.StepsLeft
	goto gQ
gR:
	m.StepsLeft = d - 1
	Fn18021(m, k, 62, 2, 33, 12)
	a = m.M
	d = m.StepsLeft
	goto gS
bO:
	ayO = 0
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[59]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(ayO)
	fw = ae6
	goto gT
gU:
	GX = *(*int64)(unsafe.Add(a, uint64(k)))
	ayQ = 167
	if guarded && uint64(GX+fw) >= m.MaxMem || !guarded && uint64(GX+fw)|(m.MemSize.Load()-uint64(GX+fw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(GX+fw))) = uint8(ayQ)
	aEC = *(*int64)(unsafe.Add(a, uint64(k)+8))
	ae7 = aEC + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = ae7
	h7 = ae7
	goto bP
gV:
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[61]))) = 4
	goto gW
gY:
	G2 = *(*int64)(unsafe.Add(a, uint64(k)))
	ayY = 3
	if guarded && uint64(G2+uj) >= m.MaxMem || !guarded && uint64(G2+uj)|(m.MemSize.Load()-uint64(G2+uj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G2+uj))) = uint8(ayY)
	afb = *(*int64)(unsafe.Add(a, uint64(k)+8))
	uk = afb + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = uk
	if 32767 <= uint64(afb) {
		goto bQ
	}
	G3 = *(*int64)(unsafe.Add(a, uint64(k)))
	ayZ = 128
	if guarded && uint64(G3+uk) >= m.MaxMem || !guarded && uint64(G3+uk)|(m.MemSize.Load()-uint64(G3+uk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G3+uk))) = uint8(ayZ)
	afc = *(*int64)(unsafe.Add(a, uint64(k)+8))
	ul = afc + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = ul
	if 32767 <= uint64(afc) {
		goto bQ
	}
	G4 = *(*int64)(unsafe.Add(a, uint64(k)))
	ay0 = 2
	if guarded && uint64(G4+ul) >= m.MaxMem || !guarded && uint64(G4+ul)|(m.MemSize.Load()-uint64(G4+ul+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G4+ul))) = uint8(ay0)
	aED = *(*int64)(unsafe.Add(a, uint64(k)+8))
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = aED + 1
	goto gZ
gX:
	ayT = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(ayT)
	goto aC
g0:
	ay2 = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[61])))
	if ay2 == 0 {
		goto sq
	}
sr:
	oq = *(*int64)(unsafe.Add(a, uint64(k)+8))
	if 32767 < uint64(oq) {
		aff = oq
		goto dm
	}
	G5 = *(*int64)(unsafe.Add(a, uint64(k)))
	ay3 = 32
	if guarded && uint64(G5+oq) >= m.MaxMem || !guarded && uint64(G5+oq)|(m.MemSize.Load()-uint64(G5+oq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G5+oq))) = uint8(ay3)
	afd = *(*int64)(unsafe.Add(a, uint64(k)+8))
	or = afd + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = or
	if 32766 < uint64(afd) {
		aff = or
		goto dm
	}
	G6 = *(*int64)(unsafe.Add(a, uint64(k)))
	ay4 = 1
	if guarded && uint64(G6+or) >= m.MaxMem || !guarded && uint64(G6+or)|(m.MemSize.Load()-uint64(G6+or+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G6+or))) = uint8(ay4)
	aEE = *(*int64)(unsafe.Add(a, uint64(k)+8))
	afe = aEE + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = afe
	fx = afe
ss:
	ay6 = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[59]))))
	if ay6 == 0 {
		h8 = fx
		goto dn
	}
	if uint64(fx) <= 32767 {
		goto st
	}
	ay8 = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(ay8)
	h8 = fx
dn:
	ay9 = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[61])))
	if uint32(ay9) < 9 {
		goto su
	}
sv:
	if 32768 <= uint64(h8) {
		goto sw
	}
	G8 = *(*int64)(unsafe.Add(a, uint64(k)))
	azb = 32
	if guarded && uint64(G8+h8) >= m.MaxMem || !guarded && uint64(G8+h8)|(m.MemSize.Load()-uint64(G8+h8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G8+h8))) = uint8(azb)
	afh = *(*int64)(unsafe.Add(a, uint64(k)+8))
	um = afh + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = um
	if 32767 <= uint64(afh) {
		goto bl
	}
	G9 = *(*int64)(unsafe.Add(a, uint64(k)))
	azc = 9
	if guarded && uint64(G9+um) >= m.MaxMem || !guarded && uint64(G9+um)|(m.MemSize.Load()-uint64(G9+um+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G9+um))) = uint8(azc)
	afi = *(*int64)(unsafe.Add(a, uint64(k)+8))
	un = afi + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = un
	if 32766 < uint64(afi) {
		goto bl
	}
	Ha = *(*int64)(unsafe.Add(a, uint64(k)))
	azd = 55
	if guarded && uint64(Ha+un) >= m.MaxMem || !guarded && uint64(Ha+un)|(m.MemSize.Load()-uint64(Ha+un+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ha+un))) = uint8(azd)
	afj = *(*int64)(unsafe.Add(a, uint64(k)+8))
	uo = afj + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = uo
	if uint64(afj) < 32767 {
		goto sx
	}
bl:
	aze = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(aze)
	h9 = k + 7868
bm:
	azl = 0
	if guarded && uint64(h9) >= m.MaxMem || !guarded && uint64(h9)|(m.MemSize.Load()-uint64(h9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(h9))) = uint8(azl)
sy:
	afo = 1032768
	goto g1
sq:
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[61]))) = 1
	goto sr
dm:
	ay5 = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(ay5)
	fx = aff
	goto ss
st:
	G7 = *(*int64)(unsafe.Add(a, uint64(k)))
	ay7 = 167
	if guarded && uint64(G7+fx) >= m.MaxMem || !guarded && uint64(G7+fx)|(m.MemSize.Load()-uint64(G7+fx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G7+fx))) = uint8(ay7)
	aEF = *(*int64)(unsafe.Add(a, uint64(k)+8))
	afg = aEF + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = afg
	h8 = afg
	goto dn
su:
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[61]))) = 9
	goto sv
sx:
	Hb = *(*int64)(unsafe.Add(a, uint64(k)))
	azf = 3
	if guarded && uint64(Hb+uo) >= m.MaxMem || !guarded && uint64(Hb+uo)|(m.MemSize.Load()-uint64(Hb+uo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hb+uo))) = uint8(azf)
	afk = *(*int64)(unsafe.Add(a, uint64(k)+8))
	up = afk + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = up
	Hc = k + 7868
	if 32767 <= uint64(afk) {
		h9 = Hc
		goto bm
	}
	Hd = *(*int64)(unsafe.Add(a, uint64(k)))
	azg = 128
	if guarded && uint64(Hd+up) >= m.MaxMem || !guarded && uint64(Hd+up)|(m.MemSize.Load()-uint64(Hd+up+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hd+up))) = uint8(azg)
	afl = *(*int64)(unsafe.Add(a, uint64(k)+8))
	uq = afl + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = uq
	if uint64(afl) <= 32766 {
		goto sz
	}
sA:
	azi = 0
	*(*uint8)(unsafe.Add(a, uint64(Hc))) = uint8(azi)
	h9 = Hc
	goto bm
sw:
	aza = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(aza)
	goto bl
sB:
	Hf = *(*int64)(unsafe.Add(a, uint64(k)))
	azj = 182
	if guarded && uint64(Hf+ur) >= m.MaxMem || !guarded && uint64(Hf+ur)|(m.MemSize.Load()-uint64(Hf+ur+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hf+ur))) = uint8(azj)
	afn = *(*int64)(unsafe.Add(a, uint64(k)+8))
	us = afn + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = us
	if 32767 <= uint64(afn) {
		h9 = Hc
		goto bm
	}
	Hg = *(*int64)(unsafe.Add(a, uint64(k)))
	azk = 4
	if guarded && uint64(Hg+us) >= m.MaxMem || !guarded && uint64(Hg+us)|(m.MemSize.Load()-uint64(Hg+us+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hg+us))) = uint8(azk)
	aEG = *(*int64)(unsafe.Add(a, uint64(k)+8))
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = aEG + 1
	goto sy
sz:
	He = *(*int64)(unsafe.Add(a, uint64(k)))
	azh = 224
	if guarded && uint64(He+uq) >= m.MaxMem || !guarded && uint64(He+uq)|(m.MemSize.Load()-uint64(He+uq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(He+uq))) = uint8(azh)
	afm = *(*int64)(unsafe.Add(a, uint64(k)+8))
	ur = afm + 1
	*(*int64)(unsafe.Add(a, uint64(k)+8)) = ur
	if uint64(afm) < 32767 {
		goto sB
	}
	goto sA
g2:
	*(*int32)(unsafe.Add(a, uint64(A)+uint64(_consts[56]))) = 3
	goto g3
N:
	azt = 0
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+int64(_consts[45]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A)+uint64(_consts[40]))) = uint8(azt)
	ox = ut
	goto g4
g5:
	*(*int32)(unsafe.Add(a, uint64(A)+uint64(_consts[56]))) = 5
	goto g6
g7:
	Hp = *(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[34])))
	azz = 11
	if guarded && uint64(Hp+uw) >= m.MaxMem || !guarded && uint64(Hp+uw)|(m.MemSize.Load()-uint64(Hp+uw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hp+uw))) = uint8(azz)
	aEJ = *(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[33])))
	afx = aEJ + 1
	*(*int64)(unsafe.Add(a, uint64(A)+uint64(_consts[33]))) = afx
	if !guarded && uint64(A)|(m.MemSize.Load()-uint64(A+int64(_consts[45]))) >= 1<<48 {
		panic(oob{})
	}
	azA = int32(*(*uint8)(unsafe.Add(a, uint64(A)+uint64(_consts[40]))))
	if azA == 0 {
		goto bR
	}
	Hq = *(*int64)(unsafe.Add(a, uint64(k)))
	pg = base.I32_wrap_i64(afx-T) - 5
	wy = 128
	azB = pg | wy
	if guarded && uint64(Hq+T) >= m.MaxMem || !guarded && uint64(Hq+T)|(m.MemSize.Load()-uint64(Hq+T+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hq+T))) = uint8(azB)
	Hr = *(*int64)(unsafe.Add(a, uint64(k)))
	azC = int32(uint32(pg)>>7) | wy
	if guarded && uint64(Hr+T+1) >= m.MaxMem || !guarded && uint64(Hr+T+1)|(m.MemSize.Load()-uint64(Hr+T+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hr+T+1))) = uint8(azC)
	Hs = *(*int64)(unsafe.Add(a, uint64(k)))
	azD = int32(uint32(pg)>>14) | wy
	if guarded && uint64(Hs+T+2) >= m.MaxMem || !guarded && uint64(Hs+T+2)|(m.MemSize.Load()-uint64(Hs+T+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hs+T+2))) = uint8(azD)
	Ht = *(*int64)(unsafe.Add(a, uint64(k)))
	azE = int32(uint32(pg)>>21) | wy
	if guarded && uint64(Ht+T+3) >= m.MaxMem || !guarded && uint64(Ht+T+3)|(m.MemSize.Load()-uint64(Ht+T+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ht+T+3))) = uint8(azE)
	Hu = *(*int64)(unsafe.Add(a, uint64(k)))
	azF = int32(uint32(pg) >> 28)
	if guarded && uint64(Hu+T+4) >= m.MaxMem || !guarded && uint64(Hu+T+4)|(m.MemSize.Load()-uint64(Hu+T+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Hu+T+4))) = uint8(azF)
	goto bR
g8:
	SR = 4
	SS = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[61])))
	if uint32(SS) <= uint32(SR) {
		goto sC
	}
	wz = SS
sD:
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[54]))) >= 1<<48 {
		panic(oob{})
	}
	azH = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[55]))))
	if azH != 0 {
		goto sE
	}
	aEM = *(*int64)(unsafe.Add(a, uint64(k)+32))
	iK = wz - 3
	ae = aEM
sF:
	HF = *(*int64)(unsafe.Add(a, uint64(k)))
	wC = 128
	azL = iK | wC
	if guarded && uint64(ae+HF) >= m.MaxMem || !guarded && uint64(ae+HF)|(m.MemSize.Load()-uint64(ae+HF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ae+HF))) = uint8(azL)
	HG = *(*int64)(unsafe.Add(a, uint64(k)))
	azM = int32(uint32(iK)>>7) | wC
	if guarded && uint64(HG+ae+1) >= m.MaxMem || !guarded && uint64(HG+ae+1)|(m.MemSize.Load()-uint64(HG+ae+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HG+ae+1))) = uint8(azM)
	HH = *(*int64)(unsafe.Add(a, uint64(k)))
	azN = int32(uint32(iK)>>14) | wC
	if guarded && uint64(HH+ae+2) >= m.MaxMem || !guarded && uint64(HH+ae+2)|(m.MemSize.Load()-uint64(HH+ae+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HH+ae+2))) = uint8(azN)
	HI = *(*int64)(unsafe.Add(a, uint64(k)))
	azO = int32(uint32(iK)>>21) | wC
	if guarded && uint64(HI+ae+3) >= m.MaxMem || !guarded && uint64(HI+ae+3)|(m.MemSize.Load()-uint64(HI+ae+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HI+ae+3))) = uint8(azO)
	HJ = *(*int64)(unsafe.Add(a, uint64(k)))
	azP = int32(uint32(iK) >> 28)
	if guarded && uint64(HJ+ae+4) >= m.MaxMem || !guarded && uint64(HJ+ae+4)|(m.MemSize.Load()-uint64(HJ+ae+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HJ+ae+4))) = uint8(azP)
	goto g9
sC:
	wz = SR
	goto sD
sE:
	ak = *(*int64)(unsafe.Add(a, uint64(k)+32))
	Hv = *(*int64)(unsafe.Add(a, uint64(k)))
	ST = 79
	ph = wz + 1
	if uint32(ST) <= uint32(ph) {
		goto sG
	}
	SU = ph
sH:
	wA = 128
	azI = SU + 124 | wA
	if guarded && uint64(ak+Hv) >= m.MaxMem || !guarded && uint64(ak+Hv)|(m.MemSize.Load()-uint64(ak+Hv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak+Hv))) = uint8(azI)
	Hw = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(ak+Hw+1) >= m.MaxMem || !guarded && uint64(ak+Hw+1)|(m.MemSize.Load()-uint64(ak+Hw+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak+Hw+1))) = uint8(wA)
	Hx = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(ak+Hx+2) >= m.MaxMem || !guarded && uint64(ak+Hx+2)|(m.MemSize.Load()-uint64(ak+Hx+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak+Hx+2))) = uint8(wA)
	Hy = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(ak+Hy+3) >= m.MaxMem || !guarded && uint64(ak+Hy+3)|(m.MemSize.Load()-uint64(ak+Hy+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak+Hy+3))) = uint8(wA)
	Hz = *(*int64)(unsafe.Add(a, uint64(k)))
	azJ = 0
	if guarded && uint64(ak+Hz+4) >= m.MaxMem || !guarded && uint64(ak+Hz+4)|(m.MemSize.Load()-uint64(ak+Hz+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak+Hz+4))) = uint8(azJ)
	aEK = *(*int64)(unsafe.Add(a, uint64(k)+32))
	al = aEK + 6
	HA = *(*int64)(unsafe.Add(a, uint64(k)))
	SV = 79
	if uint32(ph) <= uint32(SV) {
		goto sI
	}
	I6 = ph
sJ:
	if 119 <= uint32(I6) {
		goto sK
	}
	SW = I6
sL:
	wB = 128
	azK = SW + 49 | wB
	if guarded && uint64(al+HA) >= m.MaxMem || !guarded && uint64(al+HA)|(m.MemSize.Load()-uint64(al+HA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al+HA))) = uint8(azK)
	HB = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(HB+al+1) >= m.MaxMem || !guarded && uint64(HB+al+1)|(m.MemSize.Load()-uint64(HB+al+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HB+al+1))) = uint8(wB)
	HC = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(HC+al+2) >= m.MaxMem || !guarded && uint64(HC+al+2)|(m.MemSize.Load()-uint64(HC+al+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HC+al+2))) = uint8(wB)
	HD = *(*int64)(unsafe.Add(a, uint64(k)))
	if guarded && uint64(HD+al+3) >= m.MaxMem || !guarded && uint64(HD+al+3)|(m.MemSize.Load()-uint64(HD+al+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HD+al+3))) = uint8(wB)
	HE = *(*int64)(unsafe.Add(a, uint64(k)))
	SX = 0
	if guarded && uint64(HE+al+4) >= m.MaxMem || !guarded && uint64(HE+al+4)|(m.MemSize.Load()-uint64(HE+al+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(HE+al+4))) = uint8(SX)
	SY = wz - 118
	if uint32(SY) <= uint32(ph) {
		goto sM
	}
	SZ = SX
sN:
	aEL = *(*int64)(unsafe.Add(a, uint64(k)+32))
	iK = SZ
	ae = aEL + 12
	goto sF
sG:
	SU = ST
	goto sH
sI:
	I6 = SV
	goto sJ
sK:
	SW = 119
	goto sL
sM:
	SZ = SY
	goto sN
fJ:
	if !(uint64(oy) < uint64(oA)) {
		vm = af + base.I64_extend_i32_u(iL)<<3
		if guarded && uint64(vm) >= m.MaxMem || !guarded && uint64(vm)|(m.MemSize.Load()-uint64(vm+int64(_consts[153]))) >= 1<<48 {
			panic(oob{})
		}
		aEW = *(*int64)(unsafe.Add(a, uint64(vm)+uint64(_consts[154])))
		*(*int64)(unsafe.Add(a, uint64(vm)+uint64(_consts[154]))) = aEW | int64(-9223372036854775807-1)
		fF = cx
		goto r
	}
	*(*int64)(unsafe.Add(a, uint64(cw)+8)) = oA - 1
	bz = af
	cQ = cw
	dB = ux
	do = iL
	oF = iM
	dC = oy
	dD = uy
	j = cx
	dE = uz
	F = uA
	dF = c7
	wL = oz
	dG = uB
	dH = uC
	iN = c8
	b2 = uD
	dI = uE
	dJ = uF
	dK = uG
	dL = uH
	dM = uI
	dN = uJ
	b3 = uK
	dO = uL
	dP = uM
	dQ = uN
	dR = uO
	dS = uP
	dT = uQ
	dU = uR
	dV = uS
	dW = uT
	dX = uU
	dY = uV
	dZ = uW
	d0 = uX
	d1 = uY
	d2 = uZ
	d3 = u0
	d4 = u1
	d5 = u2
	d6 = u3
	d7 = u4
	d8 = u5
	d9 = u6
	ea = u7
	eb = u8
	ec = u9
	ed = va
	ee = vb
	ef = vc
	eg = vd
	eh = ve
	ei = vf
	ej = c9
	ek = da
	el = db
	em = dc
	en = dd
	eo = de
	ep = df
	eq = vg
	er = vh
	es = vi
	et = vj
	eu = vk
	ev = vl
	ew = dg
	ex = dh
	ey = di
	ez = dj
	eA = dk
	eB = dl
	eC = dm
	cz = 1
	oG = pj
	goto ar
fK:
	if !(2 <= uint64(oz)) {
		if guarded && uint64(c8) >= m.MaxMem || !guarded && uint64(c8)|(m.MemSize.Load()-uint64(c8+52)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(c8)+48)) = 0
		if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+int64(_consts[32]))) >= 1<<48 {
			panic(oob{})
		}
		aEY = *(*int64)(unsafe.Add(a, uint64(af)+uint64(_consts[155])))
		*(*int64)(unsafe.Add(a, uint64(af)+uint64(_consts[155]))) = aEY + 1
		fF = cx
		goto r
	}
	if guarded && uint64(af) >= m.MaxMem || !guarded && uint64(af)|(m.MemSize.Load()-uint64(af+int64(_consts[27]))) >= 1<<48 {
		panic(oob{})
	}
	aEX = *(*int64)(unsafe.Add(a, uint64(af)+uint64(_consts[32])))
	*(*int64)(unsafe.Add(a, uint64(af)+uint64(_consts[32]))) = aEX + 1
	bz = af
	cQ = cw
	dB = ux
	do = iL
	oF = iM
	dC = oy
	dD = uy
	j = cx
	dE = uz
	F = uA
	dF = c7
	wL = int64(uint64(oz*3) >> 2)
	dG = uB
	dH = uC
	iN = c8
	b2 = uD
	dI = uE
	dJ = uF
	dK = uG
	dL = uH
	dM = uI
	dN = uJ
	b3 = uK
	dO = uL
	dP = uM
	dQ = uN
	dR = uO
	dS = uP
	dT = uQ
	dU = uR
	dV = uS
	dW = uT
	dX = uU
	dY = uV
	dZ = uW
	d0 = uX
	d1 = uY
	d2 = uZ
	d3 = u0
	d4 = u1
	d5 = u2
	d6 = u3
	d7 = u4
	d8 = u5
	d9 = u6
	ea = u7
	eb = u8
	ec = u9
	ed = va
	ee = vb
	ef = vc
	eg = vd
	eh = ve
	ei = vf
	ej = c9
	ek = da
	el = db
	em = dc
	en = dd
	eo = de
	ep = df
	eq = vg
	er = vh
	es = vi
	et = vj
	eu = vk
	ev = vl
	ew = dg
	ex = dh
	ey = di
	ez = dj
	eA = dk
	eB = dl
	eC = dm
	cz = 1
	oG = pj
	goto ar
fL:
	afy = int64(uint64(oA*3) >> 2)
	goto fM
ez:
	if guarded && uint64(bh) >= m.MaxMem || !guarded && uint64(bh)|(m.MemSize.Load()-uint64(bh+8)) >= 1<<48 {
		panic(oob{})
	}
	aE1 = *(*int64)(unsafe.Add(a, uint64(bh)))
	if guarded && uint64(J) >= m.MaxMem || !guarded && uint64(J)|(m.MemSize.Load()-uint64(J+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(J))) = aE1
	if !guarded && uint64(bh+56)|(m.MemSize.Load()-uint64(bh+56+8)) >= 1<<48 {
		panic(oob{})
	}
	aE2 = *(*int64)(unsafe.Add(a, uint64(bh+56)))
	if guarded && uint64(vp) >= m.MaxMem || !guarded && uint64(vp)|(m.MemSize.Load()-uint64(vp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vp))) = aE2
	aE3 = *(*int64)(unsafe.Add(a, uint64(bh+48)))
	if guarded && uint64(vq) >= m.MaxMem || !guarded && uint64(vq)|(m.MemSize.Load()-uint64(vq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vq))) = aE3
	aE4 = *(*int64)(unsafe.Add(a, uint64(bh+40)))
	if guarded && uint64(vr) >= m.MaxMem || !guarded && uint64(vr)|(m.MemSize.Load()-uint64(vr+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vr))) = aE4
	aE5 = *(*int64)(unsafe.Add(a, uint64(bh+32)))
	if guarded && uint64(vs) >= m.MaxMem || !guarded && uint64(vs)|(m.MemSize.Load()-uint64(vs+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vs))) = aE5
	aE6 = *(*int64)(unsafe.Add(a, uint64(bh+24)))
	if guarded && uint64(vt) >= m.MaxMem || !guarded && uint64(vt)|(m.MemSize.Load()-uint64(vt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vt))) = aE6
	aE7 = *(*int64)(unsafe.Add(a, uint64(bh+16)))
	if guarded && uint64(vu) >= m.MaxMem || !guarded && uint64(vu)|(m.MemSize.Load()-uint64(vu+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vu))) = aE7
	aE8 = *(*int64)(unsafe.Add(a, uint64(bh+8)))
	if guarded && uint64(vv) >= m.MaxMem || !guarded && uint64(vv)|(m.MemSize.Load()-uint64(vv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(vv))) = aE8
	base.MemoryCopy64(m, vo, N3, int64(128))
	goto eA
eB:
	if guarded {
		if uint64(J) >= m.MaxMem {
			panic(oob{})
		}
	}
	agi = agh
	vw = J
sO:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(vw)|(m.MemSize.Load()-uint64(vw+4)) >= 1<<48 {
		panic(oob{})
	}
	aE9 = int64(*(*uint32)(unsafe.Add(a, uint64(vw))))
	fy = HQ + aE9*56
	if guarded && uint64(fy+36) >= m.MaxMem || !guarded && uint64(fy+36)|(m.MemSize.Load()-uint64(fy+36+2)) >= 1<<48 {
		panic(oob{})
	}
	azX = int32(*(*uint16)(unsafe.Add(a, uint64(fy+36))))
	if !guarded && uint64(fy+38)|(m.MemSize.Load()-uint64(fy+38+2)) >= 1<<48 {
		panic(oob{})
	}
	azY = int32(*(*uint16)(unsafe.Add(a, uint64(fy+38))))
	m.StepsLeft = d - 1
	Fn17793(m, u, fy, azX+int32(uint32(azY+3)>>2))
	a = m.M
	d = m.StepsLeft
	agj = agi - 1
	if agj != 0 {
		agi = agj
		vw = vw + 4
		goto sO
	}
	goto eC
eF:
	*(*int64)(unsafe.Add(a, uint64(a1)+8)) = HU
	Tn = u
	To = a1
	Tp = N1
	Oe = I7
	Of = wE
	Tq = afz
	Tr = afA
	bo = cy
	Ts = afB
	Tt = bh
	bp = J
	Tu = afC
	Tv = afD
	Tw = afE
	Tx = bm
	Ty = N2
	Tz = afF
	TA = aY
	TB = vo
	TC = afG
	TD = HP
	TE = HQ
	TF = afH
	TG = afI
	TH = afJ
	TI = afK
	TJ = afL
	TK = afM
	TL = afN
	TM = afO
	TN = afP
	TO = afQ
	TP = afR
	TQ = afS
	TR = afT
	TS = afU
	TT = afV
	TU = afW
	TV = afX
	TW = afY
	TX = afZ
	TY = af0
	TZ = af1
	T0 = af2
	T1 = af3
	T2 = af4
	T3 = af5
	T4 = af6
	T5 = af7
	T6 = af8
	T7 = af9
	T8 = aga
	T9 = agb
	Ua = agc
	Ub = agd
	Uc = HR
	Ud = age
	Ue = agf
	Uf = N3
	Ug = agg
	Og = pk
	Oh = S0
	goto ds
eD:
	if guarded {
		if uint64(HR)+uint64(_consts[11]) >= m.MaxMem {
			panic(oob{})
		}
	}
	agl = HT
	dn = HR
	ia = HT
sP:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(dn-4)|(m.MemSize.Load()-uint64(dn-4+4)) >= 1<<48 {
		panic(oob{})
	}
	pl = *(*int32)(unsafe.Add(a, uint64(dn-4)))
	if guarded && uint64(aY+base.I64_extend_i32_u(pl)*56) >= m.MaxMem || !guarded && uint64(aY+base.I64_extend_i32_u(pl)*56)|(m.MemSize.Load()-uint64(aY+base.I64_extend_i32_u(pl)*56+4)) >= 1<<48 {
		panic(oob{})
	}
	az0 = *(*int32)(unsafe.Add(a, uint64(aY+base.I64_extend_i32_u(pl)*56)))
	if az0 != -1 {
		goto sQ
	}
	ib = ia
sR:
	if guarded && uint64(dn) >= m.MaxMem || !guarded && uint64(dn)|(m.MemSize.Load()-uint64(dn+4)) >= 1<<48 {
		panic(oob{})
	}
	pm = *(*int32)(unsafe.Add(a, uint64(dn)))
	if guarded && uint64(aY+base.I64_extend_i32_u(pm)*56) >= m.MaxMem || !guarded && uint64(aY+base.I64_extend_i32_u(pm)*56)|(m.MemSize.Load()-uint64(aY+base.I64_extend_i32_u(pm)*56+4)) >= 1<<48 {
		panic(oob{})
	}
	az1 = *(*int32)(unsafe.Add(a, uint64(aY+base.I64_extend_i32_u(pm)*56)))
	if az1 != -1 {
		goto sS
	}
	N5 = ib
sT:
	N6 = agl + 2
	if HS&-2 != N6 {
		agl = N6
		dn = dn + 8
		ia = N5
		goto sP
	}
	vx = N6
	fz = N5
	goto eE
sQ:
	if guarded && uint64(J+ia<<2) >= m.MaxMem || !guarded && uint64(J+ia<<2)|(m.MemSize.Load()-uint64(J+ia<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J+ia<<2))) = pl
	ib = ia + 1
	goto sR
sS:
	if guarded && uint64(J+ib<<2) >= m.MaxMem || !guarded && uint64(J+ib<<2)|(m.MemSize.Load()-uint64(J+ib<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(J+ib<<2))) = pm
	N5 = ib + 1
	goto sT
eJ:
	if guarded {
		if uint64(N8)+uint64(_consts[12]) >= m.MaxMem {
			panic(oob{})
		}
	}
	wG = S2
	vB = oB
	N9 = 0
sU:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ic = 24
	a9 = u + 9289824 + vB<<5
	if guarded && uint64(a9+ic) >= m.MaxMem || !guarded && uint64(a9+ic)|(m.MemSize.Load()-uint64(a9+ic+8)) >= 1<<48 {
		panic(oob{})
	}
	aFc = *(*int64)(unsafe.Add(a, uint64(a9+ic)))
	if !guarded && uint64(am+ic)|(m.MemSize.Load()-uint64(am+ic+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am+ic))) = aFc
	fB = 16
	if guarded && uint64(a9+fB) >= m.MaxMem || !guarded && uint64(a9+fB)|(m.MemSize.Load()-uint64(a9+fB+8)) >= 1<<48 {
		panic(oob{})
	}
	aFd = *(*int64)(unsafe.Add(a, uint64(a9+fB)))
	if guarded && uint64(am+fB) >= m.MaxMem || !guarded && uint64(am+fB)|(m.MemSize.Load()-uint64(am+fB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am+fB))) = aFd
	fC = 8
	if guarded && uint64(a9+fC) >= m.MaxMem || !guarded && uint64(a9+fC)|(m.MemSize.Load()-uint64(a9+fC+8)) >= 1<<48 {
		panic(oob{})
	}
	aFe = *(*int64)(unsafe.Add(a, uint64(a9+fC)))
	if guarded && uint64(am+fC) >= m.MaxMem || !guarded && uint64(am+fC)|(m.MemSize.Load()-uint64(am+fC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am+fC))) = aFe
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+8)) >= 1<<48 {
		panic(oob{})
	}
	aFf = *(*int64)(unsafe.Add(a, uint64(a9)))
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(am))) = aFf
	if guarded {
		if uint64(N8)+uint64(_consts[156]) >= m.MaxMem {
			panic(oob{})
		}
	}
	wH = 0
	vC = 0
sV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if !guarded && uint64(vC+am)|(m.MemSize.Load()-uint64(vC+am+2)) >= 1<<48 {
		panic(oob{})
	}
	S3 = int32(*(*uint16)(unsafe.Add(a, uint64(vC+am))))
	if S3 == 0 {
		pp = wH
		goto bn
	}
	vD = u + 674112 + base.I64_extend_i32_u(S3-1)&65535*56
	if guarded && uint64(vD) >= m.MaxMem || !guarded && uint64(vD)|(m.MemSize.Load()-uint64(vD+4)) >= 1<<48 {
		panic(oob{})
	}
	wI = *(*int32)(unsafe.Add(a, uint64(vD)))
	if wI&1073741824 == 0 {
		pp = wH
		goto bn
	}
	if vB+1 != base.I64_extend_i32_u((wI&65535+1)&(wI>>31)) {
		pp = wH
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint64(vD))) = wI & -1073741825
	pp = 1
bn:
	agp = vC + 2
	if agp != 32 {
		wH = pp
		vC = agp
		goto sV
	}
	if pp&base.B2i32(uint64(N9) < 2048) == 0 {
		goto sW
	}
	S4 = (wG + 1) & 1023
	oC = base.I64_extend_i32_u(wG)
	if guarded && uint64(fA+oC<<2) >= m.MaxMem || !guarded && uint64(fA+oC<<2)|(m.MemSize.Load()-uint64(fA+oC<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	aAa = *(*int32)(unsafe.Add(a, uint64(fA+oC<<2)))
	if aAa != 0 {
		wG = S4
		vB = oC
		N9 = N9 + 1
		goto sU
	}
	S5 = S4
	agq = oC
	goto eK
sW:
	*(*int32)(unsafe.Add(a, uint64(u)+uint64(_consts[25]))) = wG
	m.StepsLeft = d - 1
	Fn16645(m, u, vB)
	a = m.M
	d = m.StepsLeft
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+int64(_consts[21]))) >= 1<<48 {
		panic(oob{})
	}
	aFg = *(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[26])))
	*(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[26]))) = aFg + 1
	an = vB
	goto eL
by:
	if guarded && uint64(u+an<<1) >= m.MaxMem || !guarded && uint64(u+an<<1)|(m.MemSize.Load()-uint64(u+an<<1+int64(_consts[157]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(u+an<<1)+uint64(_consts[158]))) = uint16(N4)
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+int64(_consts[18]))) >= 1<<48 {
		panic(oob{})
	}
	S8 = *(*int32)(unsafe.Add(a, uint64(u)+uint64(_consts[24])))
	S9 = base.I32_wrap_i64(N4)
	if uint32(S9) < uint32(S8) {
		goto sX
	}
	Ta = S9
sY:
	*(*int32)(unsafe.Add(a, uint64(u)+uint64(_consts[24]))) = Ta
	if guarded && uint64(an<<3) >= m.MaxMem || !guarded && uint64(an<<3)|(m.MemSize.Load()-uint64(an<<3+int64(_consts[159]))) >= 1<<48 {
		panic(oob{})
	}
	aAb = *(*int32)(unsafe.Add(a, uint64(an<<3)+uint64(_consts[160])))
	m.StepsLeft = d - 1
	wJ = m.Unkernel.Kw_host_jit_compile(m, HP, N4, aAb, int32(1))
	a = m.M
	d = m.StepsLeft
	if wJ < 0 {
		goto sZ
	}
	if wJ == 0 {
		goto do
	}
	aAc = *(*int32)(unsafe.Add(a, uint64(u)+uint64(_consts[38])))
	if aAc&5 != 1 {
		goto do
	}
	Tb = 2
	if uint32(Tb) <= uint32(wJ) {
		goto s0
	}
	Tc = wJ
s1:
	Td = Tc - 1
	Te = int32(131072) << (uint(Td) % 32)
	if int32(uint32(Te)>>(uint(Td)%32)) != 131072 {
		goto s2
	}
	I8 = Te
s3:
	if 1073741823 <= uint32(I8) {
		goto s4
	}
	Tf = I8
s5:
	*(*int32)(unsafe.Add(a, uint64(u)+uint64(_consts[161]))) = Tf
do:
	if !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+164)) >= 1<<48 {
		panic(oob{})
	}
	aAd = *(*int32)(unsafe.Add(a, uint64(a1)+160))
	if guarded && uint64(u+an<<2) >= m.MaxMem || !guarded && uint64(u+an<<2)|(m.MemSize.Load()-uint64(u+an<<2+int64(_consts[20]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u+an<<2)+uint64(_consts[21]))) = aAd + 1
	ags = *(*int64)(unsafe.Add(a, uint64(a1)+8))
	if ags != 1 {
		I9 = pk
		goto dp
	}
	Oa = int64(*(*uint32)(unsafe.Add(a, uint64(bm)+32)))
	Ob = *(*int64)(unsafe.Add(a, uint64(u)+144))
	if uint64(Ob) <= uint64(Oa) {
		goto s6
	}
	agt = Oa
s7:
	agu = 4
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+38)) >= 1<<48 {
		panic(oob{})
	}
	aAe = int32(*(*uint16)(unsafe.Add(a, uint64(bm)+36)))
	id = N2 + agt<<(uint(agu)%64) + base.I64_extend_i32_u(aAe-1)&65535<<(uint(agu)%64)
	if guarded && uint64(id) >= m.MaxMem || !guarded && uint64(id)|(m.MemSize.Load()-uint64(id+1)) >= 1<<48 {
		panic(oob{})
	}
	Tg = int32(*(*uint8)(unsafe.Add(a, uint64(id))))
	if base.B2i32(5 <= uint32(Tg-81))&base.B2i32(Tg != 88) != 0 {
		I9 = pk
		goto dp
	}
	if !guarded && uint64(id)|(m.MemSize.Load()-uint64(id+16)) >= 1<<48 {
		panic(oob{})
	}
	aFi = *(*int64)(unsafe.Add(a, uint64(id)+8))
	aFj = *(*int64)(unsafe.Add(a, uint64(bm)))
	I9 = base.B2i32(aFi == aFj) | pk
dp:
	agv = 0
	agw = int64(-9223372036854775807 - 1)
	if I9&1 != 0 {
		goto s8
	}
	agx = agv
s9:
	Th = 16
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+int64(_consts[17]))) >= 1<<48 {
		panic(oob{})
	}
	Ti = *(*int32)(unsafe.Add(a, uint64(u)+uint64(_consts[18])))
	if uint32(Th) <= uint32(Ti) {
		goto ta
	}
	Tj = Ti
tb:
	if uint64(base.I64_extend_i32_u(Tj)) <= uint64(ags) {
		goto tc
	}
	agy = agx
td:
	if guarded && uint64(u+an<<3) >= m.MaxMem || !guarded && uint64(u+an<<3)|(m.MemSize.Load()-uint64(u+an<<3+int64(_consts[153]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u+an<<3)+uint64(_consts[154]))) = agy | N1
	if guarded {
		if uint64(u+an<<5+9289824) >= m.MaxMem {
			panic(oob{})
		}
	}
	HZ = agv
	fD = u + an<<5 + 9289824
	cO = J
	Ja = 0
te:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aFk = *(*int64)(unsafe.Add(a, uint64(a1)+8))
	if uint64(HZ) < uint64(aFk) {
		goto tf
	}
	Tk = 0
tg:
	if !guarded && uint64(fD)|(m.MemSize.Load()-uint64(fD+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fD))) = uint16(Tk)
	aFl = *(*int64)(unsafe.Add(a, uint64(a1)+8))
	if uint64(aFl) <= uint64(HZ) {
		goto dq
	}
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+4)) >= 1<<48 {
		panic(oob{})
	}
	aFm = int64(*(*uint32)(unsafe.Add(a, uint64(cO))))
	fE = HQ + aFm*56
	if guarded && uint64(fE) >= m.MaxMem || !guarded && uint64(fE)|(m.MemSize.Load()-uint64(fE+36)) >= 1<<48 {
		panic(oob{})
	}
	aAg = *(*int32)(unsafe.Add(a, uint64(fE)+32))
	if !guarded && uint64(fD+32768)|(m.MemSize.Load()-uint64(fD+32768+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(fD+32768))) = uint16(aAg)
	if !guarded && uint64(fE)|(m.MemSize.Load()-uint64(fE+52)) >= 1<<48 {
		panic(oob{})
	}
	aAh = *(*int32)(unsafe.Add(a, uint64(fE)+48))
	if aAh < 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint64(fE)+48)) = Ja | (base.I32_wrap_i64(an) | -1073741824)
dq:
	agz = HZ + 1
	if agz != 16 {
		HZ = agz
		fD = fD + 2
		cO = cO + 4
		Ja = Ja + 65536
		goto te
	}
	aFn = *(*int64)(unsafe.Add(a, uint64(a1)+8))
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+int64(_consts[162]))) >= 1<<48 {
		panic(oob{})
	}
	aFo = *(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[22])))
	*(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[22]))) = aFn + aFo
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+int64(_consts[163]))) >= 1<<48 {
		panic(oob{})
	}
	aFp = *(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[162])))
	*(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[162]))) = aFp + 1
	fF = cy
	goto r
th:
	if S7 < 0 {
		fF = cy
		goto r
	}
	goto by
eN:
	if guarded && uint64(oD) >= m.MaxMem || !guarded && uint64(oD)|(m.MemSize.Load()-uint64(oD+4)) >= 1<<48 {
		panic(oob{})
	}
	HY = int64(*(*uint32)(unsafe.Add(a, uint64(oD))))
	if guarded && uint64(u+674112+HY*56) >= m.MaxMem || !guarded && uint64(u+674112+HY*56)|(m.MemSize.Load()-uint64(u+674112+HY*56+4)) >= 1<<48 {
		panic(oob{})
	}
	S7 = *(*int32)(unsafe.Add(a, uint64(u+674112+HY*56)))
	if HX == 0 {
		goto th
	}
	Tl = base.B2i32(0 <= S7)
	goto eO
sX:
	Ta = S8
	goto sY
dr:
	if !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+int64(_consts[32]))) >= 1<<48 {
		panic(oob{})
	}
	aFq = *(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[155])))
	*(*int64)(unsafe.Add(a, uint64(u)+uint64(_consts[155]))) = aFq + 1
	fF = cy
	goto r
ti:
	if !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+52)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bm)+48)) = 0
	goto dr
sZ:
	if wE&255 == 0 {
		goto ti
	}
	goto dr
s0:
	Tc = Tb
	goto s1
s2:
	I8 = -1
	goto s3
s4:
	Tf = 1073741823
	goto s5
s6:
	aFh = *(*int64)(unsafe.Add(a, uint64(u)+168))
	agt = aFh&(Oa-Ob) + Ob
	goto s7
s8:
	agx = agw
	goto s9
ta:
	Tj = Th
	goto tb
tc:
	agy = agw
	goto td
tf:
	if guarded && uint64(cO) >= m.MaxMem || !guarded && uint64(cO)|(m.MemSize.Load()-uint64(cO+2)) >= 1<<48 {
		panic(oob{})
	}
	aAf = int32(*(*uint16)(unsafe.Add(a, uint64(cO))))
	Tk = aAf + 1
	goto tg
eP:
	if guarded && uint64(oE) >= m.MaxMem || !guarded && uint64(oE)|(m.MemSize.Load()-uint64(oE+52)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(oE)+48)) = 0
	goto eQ
}
