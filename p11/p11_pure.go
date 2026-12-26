//go:build !(linux || darwin) || !arm64 && !amd64

package p11

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "github.com/goccy/linuxwasm2go/p10"
	"unsafe"
)

func Fn2042(m *base.Module, l0 int64, l1 int32, l2 int64) {
	a := m.M
	var k, e, l, n, c, o, p, q, f, R, r, b, g, s, t, u int64
	var v, h, w, x, y, z, i, j, A, B int64
	var C, D, E, F, G, H, I, J, d, S, K, L, N, O, P, Q int32
	var T int32
	k = 86400
	e = base.I64_div_s(l0, k)
	l = l0 - e*k
	n = base.I64_extend_i32_s(l1)
	c = l + n
	if c < 0 {
		o = -86400
		if uint64(c) <= uint64(o) {
			p = o
		} else {
			p = c
		}
		q = base.I64_extend_i32_u(base.B2i32(uint64(c) < 18446744073709465216))
		f = 86400
		R = base.I64_div_u_s(p-(c+q), f)
		r = R + q
		b = l + r*f + n + f
		g = e + (r ^ -1)
	} else {
		b = c
		g = e
	}
	if 86400 <= uint64(b) {
		s = 172799
		if s <= b {
			t = s
		} else {
			t = b
		}
		u = 86400
		v = base.I64_div_u_s(b-t+86399, u)
		h = g + v + 1
		w = b + v*-86400 - u
	} else {
		h = g
		w = b
	}
	C = base.I32_wrap_i64(w)
	D = base.I32_div_u_s(C, int32(3600))
	if guarded && uint64(l2+8) >= m.MaxMem || !guarded && uint64(l2+8)|(m.MemSize.Load()-uint64(l2+8+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2+8))) = D
	x = base.I64_rem_s(h+4, int64(7))
	E = base.I32_wrap_i64(x)
	if x < 0 {
		F = E + 7
	} else {
		F = E
	}
	if !guarded && uint64(l2+32)|(m.MemSize.Load()-uint64(l2+32+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2+32))) = F
	G = C - D*3600
	H = 65535
	I = 60
	J = base.I32_div_u_s(G&H, I)
	if guarded && uint64(l2+4) >= m.MaxMem || !guarded && uint64(l2+4)|(m.MemSize.Load()-uint64(l2+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2+4))) = J
	if guarded && uint64(l2) >= m.MaxMem || !guarded && uint64(l2)|(m.MemSize.Load()-uint64(l2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2))) = (G - J*I) & H
	y = h<<2 - 9223372036854291941
	z = 146097
	i = base.I64_div_u_s(y, z)
	j = (y-i*z)&262140*2939745 + 8819235
	A = int64(uint64(j) >> 32)
	d = base.I32_wrap_i64(j)
	S = base.B2i32(3598247879 < uint32(d))
	*(*int64)(unsafe.Add(a, uint64(l2+24))) = i*100 + A + base.I64_extend_i32_u(S) - 6313183731941900
	K = base.I32_div_u_s(d, int32(11758980))
	L = K*2141 + 132377
	N = int32(uint32(L) >> 16)
	if 3598247879 < uint32(d) {
		O = N - 12
	} else {
		O = N
	}
	*(*int32)(unsafe.Add(a, uint64(l2+16))) = O
	if A == 0 {
		B = i & 3
	} else {
		B = j & 12884901888
	}
	if B == 0 {
		P = 60
	} else {
		P = 59
	}
	if 3598247879 < uint32(d) {
		Q = -306
	} else {
		Q = P
	}
	if !guarded && uint64(l2+36)|(m.MemSize.Load()-uint64(l2+36+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(l2+36))) = Q + K
	T = base.I32_div_u_s(L&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint64(l2+12))) = T + 1
	return
}
func Fn17773(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) {
	f := m.StepsLeft
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	a := m.M
	var Lt, aeJ, aeK, aeL, Lu, Lv, Lw, Lx, Ly, Lz, LA, b9, bf, mJ, bg, ca int32
	var cb, cc, f2, aeM, sB, bq, LB, LC, LD, LE, er, Fu, aeN, aeO, aeP, Fv int32
	var Fw, LF, LG, aeQ, LH, LI, Fx, f3, aeR, sC, mK, Fy, LJ, LK, aeS, LL int32
	var LM, Fz, f4, aeT, es, LN, FA, mL, aeU, mM, LO, aeV, LP, mN, f5, LQ int32
	var aeW, LR, aeX, LS, LT, aeY, sD, LU, mO, aeZ, LV, ae0, mP, f6, LW, ae1 int32
	var LX, ae2, LY, LZ, ae3, sE, sF, sG, L0, ae4, mQ, f7, L5, ae5, L7, ae6 int32
	var L9, Ma, ae7, sH, Mb, ae8, ae9, afa, sI, afb, br, Mc, Md, FB, sJ, Me int32
	var mR, Mf, Mg, afc, Mh, Mi, afd, ab, a2, Mj, Mk, afe, aff, afg, afh, FC int32
	var Ml, FD, Mm, FE, FF, et, a3, FG, Mn, afi, Mo, afj, Mp, afk, cd, afl int32
	var FH, afm, afn, Mq, Mr, Ms, afo, sK, f8, aG, FI, afp, afq, f9, afr, afs int32
	var aft, afu, afv, afw, afx, afy, afz, afA, afB, afC, afD, afE, afF, afG, afH, FJ int32
	var afI, afJ, afK, afL, afM, afN, afO, afP, afQ, Mt, afR, afS, ga, Mu, afT, afU int32
	var afV, afW, afX, afY, afZ, af0, af1, af2, af3, af4, af5, af6, af7, af8, af9, aga int32
	var agb, agc, agd, age, agf, agg, agh, sL, agi, agj, agk, agl, agm, agn, ago, agp int32
	var agq, agr, ags, agt, agu, agv, agw, agx, agy, agz, agA, Mv, agB, Mw, Mx, My int32
	var agC, Mz, agD, agE, agF, agG, agH, agI, agJ, agK, agL, agM, agN, agO, agP, agQ int32
	var agR, agS, agT, agU, agV, agW, agX, agY, MA, agZ, ag0, MB, MC, ag1, ag2, ag3 int32
	var ag4, ag5, ag6, MD, ag7, ag8, ME, ag9, aha, ahb, ahc, ahd, ahe, ahf, ahg, ahh int32
	var ahi, ahj, ahk, ahl, ahm, ahn, aho, ahp, ahq, ahr, ahs, aht, ahu, MF, ahv, ahw int32
	var ahx, ahy, ahz, ahA, ahB, ahC, ahD, ahE, ahF, sM, ahG, MG, ahH, ahI, ahJ, ahK int32
	var ahL, ahM, ahN, ahO, ahP, mS, sN, ahQ, ahR, ahS, ahT, ahU, ahV, ahW, ahX, ahY int32
	var ahZ, ah0, ah1, ah2, ah3, ah4, ah5, ah6, ah7, ah8, ah9, aia, aib, aic, aid, aie int32
	var aif, aig, aih, aii, aij, aik, ail, aim, ain, aio, aip, aiq, MH, air, ais, ait int32
	var aiu, aiv, aiw, aix, aiy, aiz, aiA, aiB, aiC, aiD, aiE, aiF, aiG, aiH, aiI, aiJ int32
	var aiK, aiL, aiM, aiN, aiO, aiP, aiQ, aiR, aiS, aiT, aiU, aiV, aiW, aiX, aiY, aiZ int32
	var sO, MI, ai0, ai1, MJ, MK, ai2, ai3, ai4, ai5, ai6, ML, ai7, ai8, ai9, aja int32
	var ajb, ajc, ajd, aje, ajf, MM, ajg, MN, ajh, aji, ajj, ajk, ajl, ajm, ajn, ajo int32
	var ajp, ajq, ajr, ajs, ajt, aju, ajv, ajw, ajx, ajy, ajz, ajA, ajB, ajC, ajD, ajE int32
	var ajF, ajG, ajH, ajI, ajJ, ajK, ajL, ajM, ajN, ajO, ajP, ajQ, ajR, ajS, ajT, ajU int32
	var ajV, ajW, ajX, ajY, ajZ, aj0, aj1, aj2, aj3, aj4, aj5, aj6, aj7, aj8, aj9, MO int32
	var MP, aka, akb, MQ, MR, akc, MS, MT, akd, ake, MU, MV, akf, MW, MX, MY int32
	var akg, akh, MZ, M0, aki, FK, FL, FM, FN, FO, FP, FQ, FR, akj, akk, akl int32
	var akm, akn, ako, akp, akq, akr, aks, akt, aku, akv, akw, akx, aky, akz, akA, akB int32
	var akC, akD, FS, akE, akF, sP, akG, akH, akI, akJ, akK, akL, M1, akM, M2, M3 int32
	var FT, akN, akO, akP, M4, akQ, akR, akS, akT, akU, mT, sQ, akV, akW, akX, akY int32
	var akZ, M5, M6, M7, ak0, sR, ak1, ak2, ak3, M8, M9, Na, Nb, Nc, Nd, Ne int32
	var bs, Nf, Ng, sS, sT, Nh, Ni, Nj, Nk, Nl, Nm, Nn, ak4, No, ak5, Np int32
	var ak6, Nq, ak7, Nr, ak8, Ns, ak9, Nt, ala, Nu, Nv, Nw, Nx, Ny, Nz, NA int32
	var NB, NC, ND, NE, NF, gb, NG, NH, alb, NI, NJ, alc, NK, NL, ald, ale int32
	var alf, NM, alg, alh, ali, alj, alk, all, NN, alm, aln, alo, alp, alq, alr, als int32
	var alt, alu, alv, alw, alx, aly, alz, alA, alB, alC, alD, alE, alF, alG, alH, alI int32
	var alJ, alK, alL, alM, alN, alO, alP, alQ, alR, alS, alT, alU, alV, alW, alX, alY int32
	var alZ, al0, al1, al2, al3, al4, al5, al6, FU, al7, al8, NO, al9, ama, amb, amc int32
	var amd, ame, amf, amg, amh, ami, amj, amk, aml, amm, amn, amo, amp, amq, amr, ams int32
	var amt, amu, amv, amw, amx, amy, amz, amA, amB, amC, amD, amE, amF, amG, amH, amI int32
	var amJ, amK, amL, amM, amN, amO, FV, amP, amQ, NP, amR, amS, amT, amU, amV, amW int32
	var amX, amY, amZ, am0, am1, am2, am3, am4, am5, sU, am6, am7, FW, am8, am9, NQ int32
	var ana, anb, anc, and, ane, anf, ang, anh, ani, anj, ank, anl, anm, ann, ano, anp int32
	var anq, mU, anr, ans, sV, ant, anu, FX, anv, anw, NR, anx, anz, anA, anB, anC int32
	var anD, anE, anF, anG, anH, anI, anJ, anK, anL, anM, anN, anO, anP, anQ, anR, anS int32
	var anT, anU, anV, anW, anX, anY, anZ, an0, an1, an2, an3, an4, an5, an6, an7, an8 int32
	var an9, aoa, aob, aoc, aod, aoe, aof, aog, aoh, aoi, aoj, aok, aol, aom, aon, aoo int32
	var aop, aoq, aor, aos, aot, aou, aov, aow, aox, aoy, aoz, aoA, aoB, aoC, aoD, aoE int32
	var aoF, aoG, aoH, aoI, aoJ, aoK, aoL, aoM, aoN, aoO, aoP, aoQ, aoR, aoS, aoT, aoU int32
	var aoV, aoW, NS, NT, sW, aoX, NU, mV, NV, sX, aoY, aoZ, NW, FY, NX, sY int32
	var ao0, NY, NZ, N0, gc, sZ, ao1, ao2, ao3, ao4, ao5, ao6, mW, s0, ao7, ao8 int32
	var ao9, apa, apb, apc, mX, s1, apd, ape, apf, apg, aph, api, apj, apk, mY, gd int32
	var s2, s3, FZ, mZ, m0, m1, N1, apl, F0, F1, s4, F2, F3, F4, F5, N2 int32
	var F6, m2, m3, ce, F7, m4, F8, ge, gf, gg, F9, gh, cf, apm, apn, m5 int32
	var apo, app, apq, apr, aps, apt, apu, apv, apw, apx, apy, apz, apA, apB, apC, apD int32
	var apE, apF, eu, Ga, apG, apH, apI, apJ, apK, s5, apL, apM, Gb, N3, N4, N5 int32
	var N6, N7, N8, N9, apN, Oa, apO, Ob, apP, Oc, apQ, Od, apR, ev, apS, Oe int32
	var apT, Of, Gc, Og, Gd, Oh, apU, Oi, apV, apW, m6, gi, apX, Oj, apY, apZ int32
	var ap0, Ok, ap1, ap2, ap3, ap4, ap5, ap6, ap7, Ol, Om, ap8, ap9, bt, aqa, cg int32
	var aqb, ew, aqc, gj, aqd, m7, aqe, s6, aqf, Ge, aqg, On, aqh, aqi, aqj, Gf int32
	var aqk, aql, aqm, aqn, aqo, Gg, Oo, ex, aqp, aqq, aqr, aqs, aqt, aqu, aqv, aqw int32
	var aqx, aqy, aqz, aqA, aqB, aqC, aqD, aqE, aqF, aqG, aqH, Op, aqI, Oq, Or, aqJ int32
	var Os, aqK, aqL, aqM, bu, aqN, aqO, ch, aqP, ey, aqQ, gk, aqR, m8, aqS, s7 int32
	var aqT, Gh, aqU, Ot, aqV, aqW, aqX, Ou, aqY, aqZ, Ov, Ow, aq0, aq1, aq2, aq3 int32
	var aq4, Ox, aq5, aq6, Oy, aq7, aq8, aq9, ara, m9, arb, arc, s8, ard, are, Gi int32
	var arf, Oz, arg, arh, ari, arj, ark, arl, arm, OA, arn, aro, arp, OB, na, arq int32
	var arr, ars, art, OC, aru, Gj, arv, arw, arx, ary, arz, arA, arB, arC, arD, arE int32
	var arF, arG, arH, arI, arJ, arK, arL, arM, Gk, arN, arO, arP, arQ, arR, OD, arS int32
	var arT, OE, arU, arV, arW, arX, arY, arZ, ar0, ar1, ar2, Gl, ar3, OF, ar4, ar5 int32
	var ar6, ar7, ar8, ar9, asa, asb, asc, asd, ase, asf, asg, ash, asi, asj, ask, asl int32
	var asm, asn, aso, asp, asq, asr, ass, ast, asu, asv, asw, asx, asy, asz, asA, asB int32
	var asC, asD, asE, asF, asG, asH, asI, asJ, asK, asL, asM, asN, asO, asP, asQ, asR int32
	var asS, asT, asU, asV, s9, OG, asW, asX, OH, OI, asY, asZ, as0, as1, as2, as3 int32
	var as4, as5, as6, as7, as8, as9, ata, OJ, OK, OL, a4, atb, bv, OM, ON, atc int32
	var OO, atd, ta, OP, OQ, OR, Gm, tb, Gn, Go, ate, atf, atg, ath, ati, atj int32
	var atk, OS, atl, atm, atn, Gp, OT, OU, ato, atp, OV, atq, atr, ats, OW, att int32
	var atu, Gq, OX, OY, OZ, O0, atv, O1, O2, atw, O3, O4, Gr, O5, atx, O6 int32
	var Gs, nb, O7, Gt, O8, aty, Gu, O9, atz, Gv, atA, atB, atC, atD, atE, atF int32
	var atG, tc, Pa, atH, atI, Pb, Pc, Pd, atJ, atK, atL, td, atM, Gw, Gx, V int32
	var atN, atO, atP, atQ, atR, atS, atT, atU, atV, atW, atX, atY, atZ, at0, at1, at2 int32
	var Pe, Pf, bh, Pg, Ph, at3, Pi, gl, at4, ci, at5, at6, Pj, Pk, at7, Pl int32
	var at8, Pm, Pn, Po, at9, aua, Pp, Pq, aub, Pr, auc, Ps, Pt, Pu, aud, aue int32
	var auf, Gy, Pv, aug, te, Pw, auh, tf, tg, aui, Px, auj, th, auk, Gz, GA int32
	var Py, aul, ti, Pz, aum, tj, tk, PA, aun, tl, PB, GB, GC, PC, auo, tm int32
	var PD, aup, tn, to, PE, auq, tp, GD, GE, PF, aur, tq, PG, aus, tr, ts int32
	var PH, aut, tt, PI, PJ, PK, GF, GG, GH, PL, auu, auv, PM, auw, aux, PN int32
	var auy, auz, PO, auA, auB, bw, auC, auD, auE, auF, auG, auH, auI, auJ, auK, auL int32
	var auM, auN, auO, auP, auQ, auR, auS, auT, auU, auV, auW, auX, PP, auY, auZ, au0 int32
	var au1, au2, au3, au4, au5, au6, au7, au8, au9, ava, avb, avc, avd, ave, avf, avg int32
	var avh, avi, avj, avk, avl, avm, avn, avo, avp, avq, avr, avs, avt, avu, avv, avw int32
	var avx, avy, avz, ez, avA, avB, avC, avD, avE, avF, avG, avH, avI, avJ, avK, avL int32
	var avM, avN, avO, avP, avQ, avR, avS, avT, avU, avV, avW, avX, avY, avZ, av0, av1 int32
	var av2, av3, av4, av5, av6, av7, av8, av9, awa, awb, awc, awd, awe, awf, awg, awh int32
	var awi, awj, awk, awl, awm, awn, awo, awp, awq, awr, aws, awt, awu, awv, aww, awx int32
	var awy, awz, awA, awB, awC, awD, awE, awF, nc, tu, awG, awH, awI, awJ, awK, awL int32
	var PQ, PR, tv, awM, PS, nd, PT, tw, awN, awO, PU, GI, PV, tx, awP, PW int32
	var PX, PY, gm, ty, awQ, awR, awS, awT, awU, awV, ne, tz, awW, awX, awY, awZ int32
	var aw0, aw1, gn, gp, nf, ng, nh, ni, GJ, tA, PZ, gq, P0, P1, P2, aw2 int32
	var GK, P3, aw3, nj, aw4, nk, aw5, nl, aw6, nm, tB, aw7, aw8, aw9, axa, axb int32
	var axc, P4, P5, axd, tC, tD, P6, tE, nn, P7, axe, P8, P9, Qa, Qb, Qc int32
	var Qd, axf, tF, axg, Qe, Qf, Qg, Qh, GL, Qi, axh, axi, tG, Qj, Qk, Ql int32
	var GM, axj, Qm, axk, axl, Qn, GN int32
	var axm, tH, Qo, axn, no, axo, Qp, Qq, Qr, Qs, Qt, Qu, an, ao, Qv, Qw int64
	var Qx, Qy, Qz, QA, QB, QC, QD, QE, QF, QG, QH, QI, QJ, QK, QL, QM int64
	var QN, QO, QP, QQ, QR, QS, QT, QU, QV, QW, QX, QY, QZ, Q0, Q1, Q2 int64
	var Q3, Q4, Q5, Q6, Q7, Q8, np, Q9, nq, axp, nr, Ra, ns, axq, nt, Rb int64
	var nu, axr, nv, Rc, nw, axs, nx, Rd, ny, axt, nz, Re, nA, axu, nB, nC int64
	var axv, axw, k, bx, cj, ck, cl, cm, i, cn, t, tI, co, a5, cp, a6 int64
	var cq, cr, cs, ct, cu, cv, cw, cx, cy, cz, cA, cB, cC, cD, cE, cF int64
	var cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV int64
	var cW, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, db int64
	var gr, ap, nD, axx, bi, dc, axy, ac, GO, axz, GP, GQ, GR, nE, tJ, gs int64
	var axA, Rf, GS, aH, ad, nF, tK, gt, GT, Rg, GU, Rh, Ri, Rj, axB, Rk int64
	var GV, Rl, Rm, axC, Rn, GW, Ro, GX, Rp, Rq, Rr, Rs, Rt, Ru, Rv, GY int64
	var nG, tL, tM, axD, Rw, nH, nI, nJ, tN, axE, Rx, nK, axF, Ry, Rz, RA int64
	var GZ, aI, dd, gu, nL, de, tO, tP, RB, gv, tQ, RC, eA, aJ, df, gw int64
	var nM, dg, tR, tS, tT, G1, tU, aK, dh, gx, nN, di, tV, tW, RD, RE int64
	var RF, dj, G2, dk, tX, aq, tY, G3, by, dl, tZ, RG, axG, ah, gy, G4 int64
	var axH, RH, axI, bz, G5, t0, dm, nO, t1, gz, axJ, RI, eB, dn, RJ, RK int64
	var RL, RM, nP, Q, t2, axK, q, W, z, eC, axL, bA, G6, G7, eD, axM int64
	var ai, G8, axN, G9, RN, Ha, t3, gA, eE, axO, Hb, RO, Hc, RP, RQ, RR int64
	var axP, RS, Hd, RT, RU, axQ, RV, He, RW, Hf, RX, RY, RZ, R0, R1, R2 int64
	var R3, R4, nQ, R5, t4, axR, R6, nR, R7, t5, axS, R8, R9, Sa, Sb, t6 int64
	var aL, Sc, eF, Sd, t7, Hg, Se, nS, Sf, do, aM, y, gB, gC, Sg, nT int64
	var Sh, Hh, t8, t9, Si, gD, h, c, b, ua, Sj, gE, ub, Sk, gF, Hi int64
	var uc, Sl, gG, Sm, ud, Sn, gH, So, ue, Sp, gI, uf, Sq, gJ, Sr, ug int64
	var Ss, gK, St, uh, Su, gL, Sv, ui, Sw, gM, Sx, uj, Sy, gN, Sz, uk int64
	var SA, gO, SB, ul, SC, gP, SD, um, SE, gQ, SF, un, SG, gR, SH, uo int64
	var SI, gS, SJ, up, SK, gT, SL, uq, axT, SM, dp, ur, axU, SN, eG, us int64
	var axV, SO, eH, ut, axW, SP, dq, uu, axX, SQ, eI, uv, axY, SR, dr, uw int64
	var axZ, SS, eJ, ux, ax0, ST, bB, uy, SU, gU, uz, ax1, SV, ds, uA, SW int64
	var gV, uB, SX, gW, uC, SY, gX, Hj, uD, SZ, gY, uE, S0, gZ, S1, uF int64
	var S2, g0, uG, S3, g1, Hk, uH, S4, g2, S5, uI, S6, g3, S7, uJ, S8 int64
	var g4, S9, uK, Ta, g5, Tb, uL, Tc, g6, Td, uM, Te, g7, Tf, uN, Tg int64
	var g8, Th, uO, ax2, Ti, ae, uP, Tj, g9, uQ, Tk, ha, Tl, uR, Tm, hb int64
	var uS, Tn, hc, Hl, uT, To, hd, uU, ax3, uV, ax4, Hm, a7, uW, Tp, nU int64
	var uX, Tq, nV, uY, Tr, nW, uZ, Ts, nX, u0, Tt, nY, u1, Tu, nZ, u2 int64
	var Tv, n0, u3, Tw, n1, u4, Tx, n2, u5, Ty, n3, u6, Tz, n4, ax5, u7 int64
	var ax6, TA, eK, u8, TB, he, u9, ax7, TC, Hn, eL, va, TD, dt, vb, TE int64
	var hf, vc, TF, hg, vd, TG, hh, ve, TH, hi, vf, vg, ax8, TI, vh, du int64
	var A, n5, TJ, n6, vi, ax9, TK, hj, vj, aya, TL, ayb, Ho, TM, eM, vk int64
	var ayc, TN, eN, vl, ayd, TO, Hp, TP, dv, vm, aye, TQ, bC, vn, ayf, TR int64
	var Hq, vo, vp, vq, vr, vs, ayg, bD, vt, TS, hk, vu, TT, hl, vv, TU int64
	var hm, vw, TV, hn, vx, TW, ho, vy, TX, hp, vz, TY, hq, vA, ayh, TZ int64
	var eO, vB, T0, hr, vC, T1, hs, vD, T2, ht, vE, T3, hu, vF, T4, hv int64
	var vG, T5, hw, vH, T6, hx, vI, T7, dw, vJ, T8, hy, vK, n7, hz, vL int64
	var Hr, vM, T9, hA, vN, Ua, hB, vO, Ub, hC, vP, vQ, ayi, Uc, B, bE int64
	var vR, ayj, Ud, eP, vS, Ue, ar, vT, Uf, hD, vU, Ug, hE, vV, Uh, hF int64
	var vW, Ui, hG, vX, Uj, hH, vY, ayk, Uk, Hs, Ul, Um, hI, hJ, hK, C int64
	var vZ, Un, n8, v0, Uo, n9, v1, Up, oa, v2, Uq, ob, v3, ayl, hL, v4 int64
	var Ur, hM, v5, Us, hN, v6, Ut, hO, v7, Uu, hP, v8, v9, Uv, hQ, wa int64
	var Uw, hR, Ht, wb, Ux, hS, wc, Uy, hT, Hu, wd, Uz, hU, we, UA, hV int64
	var wf, aym, UB, Hv, UC, wg, eQ, Hw, wh, ayn, UD, Hx, UE, hW, wi, UF int64
	var oc, wj, ayo, UG, eR, wk, wl, UH, hX, wm, UI, hY, wn, UJ, hZ, Hy int64
	var wo, UK, h0, wp, UL, h1, UM, wq, UN, h2, wr, UO, h3, od, ws, UP int64
	var UQ, h4, UR, wt, ayp, US, UT, UU, oe, dx, wu, ayq, UV, eS, wv, UW int64
	var h5, ww, ayr, UX, Hz, HA, eT, wx, UY, h6, UZ, wy, U0, h7, wz, U1 int64
	var h8, wA, ays, U2, HB, dy, wB, U3, h9, wC, U4, ia, HC, wD, U5, ib int64
	var wE, ayt, U6, of, U7, eU, wF, U8, ic, wG, ayu, U9, Va, HD, Vb, eV int64
	var wH, Vc, id, wI, ayv, Vd, Ve, dz, wJ, ayw, Vf, eW, wK, Vg, ie, wL int64
	var Vh, ig, wM, Vi, ih, wN, wO, Vj, ii, wP, Vk, ij, wQ, ayx, Vl, wR int64
	var dA, wS, ayy, Vm, eX, wT, Vn, ik, HE, wU, Vo, il, wV, Vp, im, HF int64
	var wW, Vq, in, wX, Vr, io, HG, wY, Vs, ip, wZ, Vt, iq, HH, w0, Vu int64
	var ir, w1, Vv, is, w2, Vw, it, w3, ayz, Vx, Vy, Vz, VA, og, HI, eY int64
	var w4, ayA, VB, HJ, VC, eZ, w5, ayB, VD, VE, HK, oh, oi, HL, e0, w6 int64
	var ayC, VF, HM, VG, e1, w7, ayD, VH, VI, w8, VJ, VK, VL, w9, HN, e2 int64
	var xa, ayE, VM, HO, VN, e3, xb, ayF, VO, VP, l, HP, HQ, HR, HS, VQ int64
	var HT, n, HU, HV, HW, HX, HY, HZ, H0, H1, H2, H3, H4, H5, H6, H7 int64
	var H8, H9, Ia, Ib, Ic, Id, Ie, If, Ig, Ih, Ii, Ij, Ik, Il, Im, In int64
	var Io, Ip, Iq, Ir, Is, It, Iu, Iv, Iw, Ix, Iy, Iz, IA, IB, IC, ID int64
	var IE, IF, IG, IH, II, IJ, IK, IL, IM, IN, IO, IP, IQ, IR, IS, VR int64
	var ayG, dB, dC, e4, S, xc, VS, iu, xd, VT, iv, xe, ayH, VU, IT, iw int64
	var xf, VV, oj, xg, ayI, ix, xh, VW, iy, xi, ayJ, VX, VY, e5, xj, VZ int64
	var iz, V0, ayK, xk, V1, iA, ayL, V2, xl, ayM, V3, V4, V5, V6, V7, xm int64
	var dD, xn, ayN, V8, bF, IU, xo, V9, iB, xp, ayO, Wa, Wb, as, xq, ayP int64
	var Wc, dE, Wd, We, xr, ayQ, Wf, e6, xs, ayR, Wg, xt, ayS, Wh, dF, xu int64
	var ayT, Wi, e7, xv, Wj, iC, xw, ayU, Wk, ok, xx, Wl, iD, xy, ayV, Wm int64
	var xz, xA, xB, xC, xD, at, ol, xE, om, e8, iE, ayW, e9, ayX, Wn, ayY int64
	var IV, IW, iF, dG, ayZ, on, IX, ay0, IY, oo, xF, ay1, fa, IZ, ay2, Wo int64
	var I0, I1, xG, op, iG, ay3, Wp, Wq, Wr, I2, Ws, Wt, Wu, I3, x, xH int64
	var Wv, oq, xI, Ww, or, xJ, Wx, os, xK, Wy, ot, xL, ay4, iH, xM, Wz int64
	var dH, a8, WA, iI, xN, WB, ou, xO, WC, ov, xP, WD, ow, xQ, WE, ox int64
	var xR, ay5, I4, bj, oy, xS, ay6, oz, xT, WF, oA, xU, WG, oB, xV, WH int64
	var oC, xW, WI, oD, xX, ay7, WJ, ay8, iJ, xY, ay9, WK, aza, iK, xZ, WL int64
	var oE, x0, WM, oF, x1, WN, oG, x2, WO, oH, x3, azb, WP, azc, iL, x4 int64
	var azd, iM, x5, WQ, iN, x6, WR, iO, I5, x7, WS, iP, x8, WT, iQ, I6 int64
	var x9, WU, iR, ya, WV, iS, yb, WW, iT, yc, yd, WX, iU, ye, aze, WY int64
	var WZ, fb, yf, W0, iV, W1, yg, W2, iW, yh, W3, iX, W4, yi, W5, iY int64
	var yj, W6, iZ, W7, yk, W8, i0, yl, W9, i1, ym, Xa, i2, yn, azf, Xb int64
	var oI, Xc, fc, yo, Xd, i3, Xe, yp, Xf, i4, yq, Xg, i5, I7, yr, Xh int64
	var i6, ys, Xi, i7, yt, azg, Xj, I8, fd, yu, Xk, i8, yv, azh, Xl, Xm int64
	var fe, yw, Xn, i9, yx, azi, Xo, Xp, dI, yy, azj, Xq, ff, yz, Xr, ja int64
	var yA, Xs, jb, yB, Xt, jc, yC, yD, Xu, jd, yE, Xv, je, yF, azk, Xw int64
	var yG, fg, yH, Xx, jf, yI, azl, Xy, Xz, fh, yJ, XA, jg, yK, XB, jh int64
	var XC, yL, XD, ji, yM, XE, jj, XF, yN, XG, jk, yO, XH, jl, oJ, yP int64
	var XI, jm, XJ, yQ, XK, jn, yR, azm, XL, XM, fi, yS, XN, jo, XO, yT int64
	var XP, jp, yU, XQ, jq, XR, yV, XS, jr, yW, XT, js, XU, yX, XV, jt int64
	var yY, XW, ju, yZ, XX, jv, y0, XY, jw, y1, azn, XZ, X0, oK, X1, fj int64
	var y2, X2, jx, y3, X3, jy, y4, azo, X4, I9, jz, y5, X5, oL, y6, X6 int64
	var oM, y7, X7, oN, y8, X8, oO, y9, X9, oP, za, Ya, oQ, zb, Yb, oR int64
	var zc, Yc, oS, zd, Yd, oT, ze, Ye, oU, zf, azp, Yf, azq, fk, zg, azr int64
	var Yg, jA, zh, Yh, oV, zi, azs, azt, oW, zj, Yi, oX, zk, azu, oY, zl int64
	var azv, azw, jB, zm, Yj, jC, zn, azx, Yk, Yl, dJ, zo, azy, Ym, dK, zp int64
	var Yn, jD, zq, azz, Yo, Yp, fl, zr, Yq, oZ, jE, jF, zs, Yr, o0, jG int64
	var zt, Ys, o1, jH, zu, Yt, o2, jI, zv, Yu, o3, zw, Yv, o4, zx, azA int64
	var Yw, jJ, o5, jK, zy, Yx, o6, zz, Yy, o7, zA, Yz, o8, zB, azB, jL int64
	var zC, YA, jM, zD, azC, YB, YC, dL, zE, azD, YD, fm, zF, YE, o9, zG int64
	var YF, pa, zH, YG, pb, zI, YH, pc, fn, zJ, YI, pd, zK, YJ, pe, zL int64
	var YK, pf, zM, azE, fo, jN, zN, YL, jO, zO, YM, jP, Ja, zP, YN, jQ int64
	var zQ, YO, jR, zR, azF, YP, Jb, jS, zS, YQ, pg, zT, YR, ph, zU, YS int64
	var pi, zV, azG, H, zW, zX, zY, zZ, z0, azH, I, z1, z2, z3, z4, z5 int64
	var azI, azJ, E, z6, z7, z8, z9, Aa, Ab, azK, Ac, Ad, Ae, Af, YT, Ag int64
	var azL, Ah, Ai, Aj, Ak, azM, azN, azO, azP, jT, pj, pk, pl, Jc, pm, Jd int64
	var Je, pn, aN, Jf, po, pp, pq, pr, jU, Jg, ps, pt, pu, pv, pw, px int64
	var py, Jh, pz, pA, pB, pC, pD, pE, pF, pG, pH, pI, pJ, pK, pL, pM int64
	var pN, pO, pP, pQ, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2 int64
	var p3, p4, p5, p6, p7, p8, Al, Am, An, Ao, Ap, Aq, Ar, Ji, Jj, Jk int64
	var Jl, YU, Jm, Jn, Jo, fp, YV, Jp, Jq, As, Jr, Js, Jt, Ju, Jv, Jw int64
	var Jx, Jy, Jz, JA, JB, JC, JD, JE, JF, JG, JH, JI, JJ, JK, JL, JM int64
	var JN, JO, JP, JQ, JR, JS, JT, JU, JV, JW, JX, JY, JZ, J0, J1, J2 int64
	var J3, J4, J5, J6, J7, J8, J9, Ka, Kb, Kc, Kd, Ke, Kf, Kg, Kh, Ki int64
	var azQ, g, p9, qa, qb, e, au, d, j, qc, R, aO, o, qd, aP, av int64
	var bG, X, qe, qf, aj, jV, At, qg, aw, ax, ay, az, aA, aB, aC, aQ int64
	var aR, aS, aT, aD, aU, aV, aW, aE, aX, aY, aZ, qh, qi, qj, qk, ql int64
	var qm, qn, fq, qo, jW, qp, bH, bI, bJ, bK, bL, Au, Av, Aw, Ax, Ay int64
	var Az, AA, qq, azR, a0, a9, AB, azS, YW, Kj, YX, azT, jX, AC, YY, jY int64
	var AD, YZ, jZ, AE, Y0, j0, Kk, AF, Y1, j1, AG, Y2, j2, Y3, AH, Y4 int64
	var j3, AI, Y5, j4, AJ, AK, Y6, j5, AL, Y7, j6, AM, Y8, j7, AN, Y9 int64
	var j8, AO, Za, j9, AP, Zb, ka, AQ, Zc, kb, AR, Zd, kc, AS, Ze, kd int64
	var AT, Zf, ke, bM, AU, Zg, kf, AV, Zh, kg, AW, Zi, kh, AX, azU, Zj int64
	var Kl, ba, AY, azV, Zk, fr, AZ, azW, Zl, fs, A0, azX, Zm, dM, A1, azY int64
	var Zn, ft, A2, azZ, Zo, dN, A3, az0, Zp, fu, A4, az1, Zq, bN, A5, Zr int64
	var ki, A6, az2, Zs, dO, A7, Zt, kj, A8, Zu, kk, A9, Zv, kl, Ba, Bb int64
	var Zw, km, Bc, Zx, kn, Zy, Bd, Zz, ko, Be, ZA, kp, ZB, Bf, ZC, kq int64
	var Bg, ZD, kr, Bh, ZE, ks, Bi, ZF, kt, Bj, ZG, ku, Bk, ZH, kv, Bl int64
	var ZI, kw, Bm, az3, ZJ, D, Bn, ZK, kx, Bo, ZL, ky, Bp, ZM, kz, Bq int64
	var ZN, kA, Br, Bs, ZO, kB, Bt, az4, Bu, az5, Km, bb, Bv, ZP, kC, Bw int64
	var ZQ, kD, Bx, ZR, kE, Kn, By, ZS, kF, Bz, ZT, kG, ZU, BA, ZV, kH int64
	var BB, ZW, kI, ZX, BC, ZY, kJ, BD, ZZ, kK, BE, Z0, kL, kM, BF, Z1 int64
	var kN, BG, Z2, kO, BH, Z3, kP, BI, az6, Z4, Ko, Z5, Z6, fv, BJ, Z7 int64
	var kQ, BK, Z8, kR, BL, Z9, kS, Kp, BM, az7, aaa, aab, bO, BN, aac, kT int64
	var BO, aad, kU, BP, aae, kV, aaf, BQ, aag, kW, BR, aah, kX, BS, aai, kY int64
	var BT, aaj, kZ, BU, aak, k0, BV, az8, aal, fw, BW, aam, k1, BX, aan, k2 int64
	var BY, aao, k3, BZ, aap, k4, B0, aaq, k5, B1, aar, k6, B2, aas, k7, B3 int64
	var aat, Z, B4, aau, k8, B5, aav, k9, B6, aaw, la, B7, aax, lb, B8, aay int64
	var lc, B9, aaz, bP, Ca, aaA, qr, Cb, aaB, qs, Cc, aaC, qt, Cd, aaD, qu int64
	var Ce, az9, Cf, qv, ld, qw, aaE, aaF, Cg, Ch, v, w, le, Ci, aaG, dP int64
	var qx, aaH, lf, Cj, aaI, qy, Ck, aaJ, qz, Cl, aaK, qA, Cm, aaL, qB, Cn int64
	var aAa, Kq, bk, qC, Co, aAb, qD, Cp, aaM, qE, Cq, aaN, qF, Cr, aaO, qG int64
	var Cs, aaP, qH, Ct, aAc, aaQ, aAd, lg, Cu, aAe, aaR, aAf, lh, Cv, aaS, qI int64
	var Cw, aaT, qJ, Cx, aaU, qK, Cy, aaV, qL, Cz, aAg, aaW, aAh, li, CA, aAi int64
	var qM, CB, aaX, qN, CC, aaY, qO, CD, aaZ, qP, CE, aa0, qQ, CF, aAj, lj int64
	var CG, aa1, lk, CH, aa2, ll, CI, aa3, lm, CJ, aa4, ln, CK, CL, aa5, lo int64
	var CM, aa6, lp, Kr, CN, aa7, lq, CO, aa8, lr, Ks, CP, aa9, ls, CQ, aba int64
	var lt, CR, aAk, abb, Kt, abc, CS, fx, Ku, CT, aAl, abd, Kv, abe, lu, CU int64
	var abf, qR, CV, aAm, qS, CW, abg, qT, CX, abh, qU, CY, abi, qV, CZ, aAn int64
	var abj, aAo, qW, C0, abk, qX, C1, aAp, C2, ak, qY, abl, abm, abn, aAq, J int64
	var C3, abo, lv, bl, aAr, al, dQ, Kw, Kx, aAs, Ky, dR, fy, qZ, C4, lw int64
	var aAt, abp, Kz, abq, K, q0, KA, q1, lx, C5, abr, KB, abs, abt, abu, abv int64
	var KC, abw, abx, aby, abz, KD, abA, abB, abC, abD, abE, abF, abG, KE, KF, q2 int64
	var KG, C6, aAu, abH, q3, KH, C7, aAv, abI, abJ, C8, KI, abK, abL, abM, q4 int64
	var KJ, C9, aAw, abN, abO, aAx, aAy, aAz, aAA, KK, q5, Da, a1, Db, fz, abP int64
	var Dc, KL, abQ, q6, abR, abS, dS, KM, KN, ly, abT, bm, KO, KP, q7, Dd int64
	var abU, q8, De, aAB, aAC, KQ, Df, bQ, aAD, aAE, aAF, abV, KR, abW, abX, lz int64
	var Dg, aAG, abY, q9, fA, KS, Dh, aAH, abZ, KT, ab0, fB, Di, aAI, KU, KV int64
	var dT, Dj, aAJ, ab1, ab2, lA, ab3, fC, aAK, dU, KW, KX, aAL, KY, s, r int64
	var aAM, Dk, KZ, dV, aAN, lB, aAO, ab4, aAP, K0, fD, aAQ, ra, K1, Dl, rb int64
	var Dm, ab5, T, ab6, K2, aAR, ab7, ab8, K3, ab9, aca, dW, aAS, aAT, aAU, acb int64
	var acc, Dn, K4, Do, rc, aF, acd, rd, K5, re, aAV, ace, acf, K6, acg, ach int64
	var rf, dX, aAW, aAX, aci, acj, ack, acl, af, bn, fE, dY, Dp, dZ, Dq, K7 int64
	var d0, lC, lD, d1, aAY, fF, aAZ, fG, d2, Dr, d3, Ds, K8, d4, lE, lF int64
	var d5, aA0, fH, aA1, fI, d6, Dt, d7, Du, K9, d8, lG, lH, d9, aA2, fJ int64
	var aA3, fK, ea, Dv, eb, Dw, La, ec, lI, Dx, ed, aA4, fL, aA5, lJ, Dy int64
	var acm, lK, Dz, aA6, acn, aco, ee, DA, aA7, acp, fM, DB, acq, lL, DC, acr int64
	var lM, DD, acs, lN, DE, DF, act, lO, DG, acu, lP, DH, aA8, acv, DI, fN int64
	var DJ, acw, lQ, DK, aA9, acx, acy, ef, DL, aBa, acz, fO, DM, acA, lR, DN int64
	var acB, lS, DO, DP, acC, lT, DQ, acD, lU, DR, acE, lV, Lb, DS, acF, lW int64
	var DT, acG, lX, DU, acH, lY, DV, acI, lZ, DW, aBb, acJ, rg, acK, fP, DX int64
	var acL, l6, DY, acM, l7, DZ, acN, l8, D0, aBc, acO, D1, fQ, D2, acP, l9 int64
	var D3, acQ, ma, D4, aBd, acR, Lc, fR, D5, acS, mb, acT, D6, acU, mc, D7 int64
	var acV, md, D8, acW, me, D9, Ea, acX, mf, Eb, acY, mg, Ec, acZ, mh, Ed int64
	var aBe, ac0, Ee, mi, Ef, ac1, rh, Eg, aBf, ri, ac2, ac3, fS, eg, Eh, aBg int64
	var ac4, aBh, ac5, aBi, Ld, Le, ac6, mj, ac7, ac8, aBj, bR, Ei, aBk, aBl, mk int64
	var Ej, ac9, ml, Ek, aBm, ada, adb, eh, El, aBn, adc, ei, Em, add, mm, En int64
	var aBo, ade, adf, fT, Eo, adg, rj, mn, mo, Ep, adh, rk, mp, Eq, adi, rl int64
	var mq, Er, adj, rm, mr, Es, adk, rn, Et, adl, ro, Eu, aBp, adm, ms, rp int64
	var mt, Ev, adn, rq, Ew, ado, rr, Ex, adp, rs, Ey, aBq, mu, Ez, adq, mv int64
	var EA, aBr, adr, ads, ej, EB, aBs, adt, fU, EC, adu, rt, ED, adv, ru, EE int64
	var adw, rv, EF, adx, rw, EG, EH, ady, rx, EI, adz, ry, EJ, adA, rz, EK int64
	var aBt, fV, aBu, adB, mw, EL, adC, mx, EM, adD, my, EN, adE, mz, EO, adF int64
	var mA, EP, aBv, adG, rA, mB, EQ, adH, rB, ER, adI, rC, ES, adJ, rD, ET int64
	var aBw, adK, EU, EV, EW, EX, EY, L, EZ, E0, E1, E2, E3, aBx, N, E4 int64
	var E5, E6, E7, E8, aBy, aBz, F, E9, Fa, Fb, Fc, Fd, Fe, aBA, Ff, Fg int64
	var Fh, Fi, G, bc, rE, mC, rF, rG, bd, bS, rH, mD, rI, bT, rJ, rK int64
	var rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV, rW, rX, rY, rZ, r0 int64
	var r1, r2, r3, r4, r5, r6, r7, r8, r9, bU, bV, bW, bX, bY, bZ, b0 int64
	var sa, sb, sc, sd, se, sf, sg, sh, si, b1, b2, b3, b4, b5, b6, b7 int64
	var aBB, aBC, aBD, aBE, aBF, aBG, aBH, aBI, mE, sj, aBJ, aBK, aBL, adL, aBM, p int64
	var Y, Lf, adM, sk, adN, adO, be, u, ag, adP, adQ, am, adR, Lg, adS, U int64
	var sl, adT, Fj, Fk, adU, adV, adW, adX, adY, adZ, ad0, ad1, ad2, ad3, ad4, ad5 int64
	var ad6, ad7, ad8, ad9, aea, aeb, aec, sm, sn, so, sp, sq, sr, ss, aed, Fl int64
	var aee, Lh, aef, aeg, aeh, aei, aej, Li, aBN, aBO, aBP, aBQ, aBR, aBS, aBT, aBU int64
	var aBV, aek, st, ael, aBW, fW, aem, Lj, Lk, aen, aeo, Fm, aep, Fn, aeq, b8 int64
	var fX, fY, Ll, Lm, su, ek, Fo, Ln, aer, sv, sw, aBX, bo, Fp, Fq, aes int64
	var aet, sx, aBY, Lo, O, el, mF, sy, Lp, fZ, aa, aBZ, em, aB0, en, aB1 int64
	var aB2, sz, sA, aeu, aB3, mG, aev, P, aew, Fr, mH, Fs, aex, Lq, Lr, aB4 int64
	var aey, aez, f0, aeA, aeB, aeC, aeD, aeE, aeF, aeG, aeH, Ft, eo, bp, aB5, aB6 int64
	var aB7, ep, aeI, aB8, aB9, aCa, aCb, f1, Ls, mI, aCc, eq int64
	_, _, _, _, _, _, _ = aeO, aeP, afe, afh, at5, auf, aui
	Lt = 0
	axm = m.G0
	tH = axm - 752
	m.G0 = tH
	Qo = l0 + 674064
	if guarded && uint64(l1) >= m.MaxMem || !guarded && uint64(l1)|(m.MemSize.Load()-uint64(l1+164)) >= 1<<48 {
		panic(oob{})
	}
	axn = int64(*(*uint32)(unsafe.Add(a, uint64(l1)+160)))
	no = Qo + axn*56
	if guarded && uint64(no) >= m.MaxMem || !guarded && uint64(no)|(m.MemSize.Load()-uint64(no+38)) >= 1<<48 {
		panic(oob{})
	}
	axo = int64(*(*uint16)(unsafe.Add(a, uint64(no)+36)))
	if !guarded && m.MemSize.Load() < uint64(_consts[0]) {
		panic(oob{})
	}
	aeJ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	aeK = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	aeL = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	Qp = l0
	Qq = l1
	Qr = l2
	Lu = l3
	Lv = l4
	Qs = l5
	Qt = l0 + 9419512
	Qu = l0 + 9419504
	an = tH
	ao = l1 + 160
	Qv = tH + 232
	Qw = axo
	Qx = l0 + 9423490
	Qy = no
	Qz = l0 + 9423480
	QA = l0 + 2517264
	QB = l0 + 9423506
	QC = l0 + 674096
	QD = l1 + 32
	QE = l0 + 9419896
	QF = l0 + 9386592
	QG = Qo
	QH = l0 + 9419848
	QI = l0 + 9419832
	QJ = l0 + 9419816
	QK = l0 + 9419800
	QL = l0 + 9420256
	QM = l0 + 9420232
	QN = l0 + 9420208
	QO = l0 + 9420184
	QP = l0 + 9420160
	QQ = l0 + 9420136
	QR = l0 + 9420112
	QS = l0 + 9420088
	QT = l0 + 9420064
	QU = l0 + 9420040
	QV = l0 + 9420016
	QW = l0 + 9419992
	QX = l0 + 9419968
	QY = l0 + 9419944
	QZ = l0 + 9419920
	Q0 = l0 + 9423493
	Q1 = l1 + 164
	Q2 = l0 + 9419536
	Q3 = tH + 104
	Q4 = l0 + 9419812
	Q5 = l0 + 9419828
	Q6 = l0 + 9419844
	Q7 = l0 + 9419860
	Q8 = l0 + 9419911
	Lw = Lt
	Lx = Lt
	Ly = aeJ
	Lz = aeK
	LA = aeL
dm:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	np = an - -64
	Q9 = 56
	nq = ao + Q9
	if guarded && uint64(nq) >= m.MaxMem || !guarded && uint64(nq)|(m.MemSize.Load()-uint64(nq+8)) >= 1<<48 {
		panic(oob{})
	}
	axp = *(*int64)(unsafe.Add(a, uint64(nq)))
	if guarded && uint64(np) >= m.MaxMem || !guarded && uint64(np)|(m.MemSize.Load()-uint64(np+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(np))) = axp
	nr = an + Q9
	Ra = 48
	ns = ao + Ra
	if guarded && uint64(ns) >= m.MaxMem || !guarded && uint64(ns)|(m.MemSize.Load()-uint64(ns+8)) >= 1<<48 {
		panic(oob{})
	}
	axq = *(*int64)(unsafe.Add(a, uint64(ns)))
	if guarded && uint64(nr) >= m.MaxMem || !guarded && uint64(nr)|(m.MemSize.Load()-uint64(nr+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nr))) = axq
	nt = an + Ra
	Rb = 40
	nu = ao + Rb
	if guarded && uint64(nu) >= m.MaxMem || !guarded && uint64(nu)|(m.MemSize.Load()-uint64(nu+8)) >= 1<<48 {
		panic(oob{})
	}
	axr = *(*int64)(unsafe.Add(a, uint64(nu)))
	if guarded && uint64(nt) >= m.MaxMem || !guarded && uint64(nt)|(m.MemSize.Load()-uint64(nt+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nt))) = axr
	nv = an + Rb
	Rc = 32
	nw = ao + Rc
	if guarded && uint64(nw) >= m.MaxMem || !guarded && uint64(nw)|(m.MemSize.Load()-uint64(nw+8)) >= 1<<48 {
		panic(oob{})
	}
	axs = *(*int64)(unsafe.Add(a, uint64(nw)))
	if guarded && uint64(nv) >= m.MaxMem || !guarded && uint64(nv)|(m.MemSize.Load()-uint64(nv+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nv))) = axs
	nx = an + Rc
	Rd = 24
	ny = ao + Rd
	if guarded && uint64(ny) >= m.MaxMem || !guarded && uint64(ny)|(m.MemSize.Load()-uint64(ny+8)) >= 1<<48 {
		panic(oob{})
	}
	axt = *(*int64)(unsafe.Add(a, uint64(ny)))
	if guarded && uint64(nx) >= m.MaxMem || !guarded && uint64(nx)|(m.MemSize.Load()-uint64(nx+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nx))) = axt
	nz = an + Rd
	Re = 16
	nA = ao + Re
	if guarded && uint64(nA) >= m.MaxMem || !guarded && uint64(nA)|(m.MemSize.Load()-uint64(nA+8)) >= 1<<48 {
		panic(oob{})
	}
	axu = *(*int64)(unsafe.Add(a, uint64(nA)))
	if guarded && uint64(nz) >= m.MaxMem || !guarded && uint64(nz)|(m.MemSize.Load()-uint64(nz+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nz))) = axu
	nB = an + Re
	nC = ao + 8
	if guarded && uint64(nC) >= m.MaxMem || !guarded && uint64(nC)|(m.MemSize.Load()-uint64(nC+8)) >= 1<<48 {
		panic(oob{})
	}
	axv = *(*int64)(unsafe.Add(a, uint64(nC)))
	if guarded && uint64(nB) >= m.MaxMem || !guarded && uint64(nB)|(m.MemSize.Load()-uint64(nB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(nB))) = axv
	if guarded && uint64(ao) >= m.MaxMem || !guarded && uint64(ao)|(m.MemSize.Load()-uint64(ao+8)) >= 1<<48 {
		panic(oob{})
	}
	axw = *(*int64)(unsafe.Add(a, uint64(ao)))
	if guarded && uint64(an) >= m.MaxMem || !guarded && uint64(an)|(m.MemSize.Load()-uint64(an+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(an)+8)) = axw
	k = Qp
	bx = Qq
	cj = Qr
	b9 = Lu
	bf = Lv
	ck = Qs
	cl = Qt
	cm = Qu
	i = an
	cn = ao
	t = Qv
	tI = Qw
	co = Qx
	a5 = Qy
	cp = Qz
	a6 = QA
	cq = QB
	cr = QC
	cs = QD
	ct = QE
	cu = QF
	cv = QG
	cw = QH
	cx = QI
	cy = QJ
	cz = QK
	cA = QL
	cB = QM
	cC = QN
	cD = QO
	cE = QP
	cF = QQ
	cG = QR
	cH = QS
	cI = QT
	cJ = QU
	cK = QV
	cL = QW
	cM = QX
	cN = QY
	cO = QZ
	cP = nq
	cQ = ns
	cR = nu
	cS = nw
	cT = ny
	cU = nA
	cV = nC
	cW = Q0
	cX = Q1
	cY = Q2
	cZ = Q3
	c0 = Q4
	c1 = Q5
	c2 = Q6
	c3 = Q7
	c4 = Q8
	c5 = np
	c6 = nr
	c7 = nt
	c8 = nv
	c9 = nx
	da = nz
	db = nB
	mJ = Lw
	bg = Lx
	ca = Ly
	cb = Lz
	cc = LA
ac:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	base.MemoryCopy64(m, i+72, bx, int64(264))
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+152)) >= 1<<48 {
		panic(oob{})
	}
	gr = *(*int64)(unsafe.Add(a, uint64(k)+144))
	if guarded && uint64(i) >= m.MaxMem || !guarded && uint64(i)|(m.MemSize.Load()-uint64(i+88)) >= 1<<48 {
		panic(oob{})
	}
	ap = *(*int64)(unsafe.Add(a, uint64(i)+80))
	f2 = base.B2i32(1 < uint64(ap))
	if 1 < uint64(ap) {
		goto dn
	}
	ah = a5
	gy = 0
	sI = mJ
do:
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+36)) >= 1<<48 {
		panic(oob{})
	}
	G4 = int64(*(*uint32)(unsafe.Add(a, uint64(ah)+32)))
	if uint64(gr) <= uint64(G4) {
		goto dp
	}
	RH = G4
dq:
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+38)) >= 1<<48 {
		panic(oob{})
	}
	axI = int64(*(*uint16)(unsafe.Add(a, uint64(ah)+36)))
	bz = axI & 65535
	if 1 < uint64(ap) {
		goto dr
	}
	G5 = tI
ds:
	if uint64(bz) < uint64(G5) {
		goto dt
	}
	t0 = G5
du:
	if t0 == 0 {
		f1 = k
		GN = bf
		Ls = i
		mI = a5
		goto ad
	}
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	afb = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	dm = a6 + RH<<4
	if guarded {
		if uint64(dm) >= m.MaxMem {
			panic(oob{})
		}
	}
	nO = dm
	t1 = 0
dv:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(nO)|(m.MemSize.Load()-uint64(nO+1)) >= 1<<48 {
		panic(oob{})
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint64(nO))))
	gz = base.I64_extend_i32_u(br)
	if guarded && uint64(gz) >= m.MaxMem || !guarded && uint64(gz)|(m.MemSize.Load()-uint64(gz+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	axJ = int64(*(*uint8)(unsafe.Add(a, uint64(gz)+uint64(_consts[7]))))
	switch base.I32_wrap_i64(axJ&7) - 1 {
	case 0:
		goto dw
	case 1:
		goto dx
	case 2:
		goto dy
	case 3:
		goto k
	case 4:
		goto dz
	default:
	}
	if uint32(br) < 18 {
		goto k
	}
	if 54 < uint32(br) {
		goto e
	}
	if int64(1)<<(uint(gz)%64)&22588366881030144 == 0 {
		goto e
	}
k:
	RI = t1 + 1
	if t0 != RI {
		nO = nO + 16
		t1 = RI
		goto dv
	}
	eB = t0
dA:
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[8]))) >= 1<<48 {
		panic(oob{})
	}
	FB = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[9])))
	if f2 == 0 {
		goto dB
	}
	Mf = 16
	if uint32(Mf) <= uint32(FB) {
		goto dC
	}
	Mg = FB
dD:
	nP = base.I64_extend_i32_u(Mg)
	afc = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[10]))))
	if afc&1 == 0 {
		Ji = k
		Jj = bx
		Jk = cj
		F0 = b9
		F1 = bf
		Jl = ck
		YU = nP
		Jm = cl
		Jn = dm
		Jo = cm
		fp = i
		YV = bz
		Jp = cn
		Jq = t
		As = eB
		Jr = co
		Js = a5
		Jt = ah
		Ju = cp
		Jv = a6
		Jw = cq
		Jx = cr
		Jy = cs
		Jz = ct
		JA = cu
		JB = gy
		JC = cv
		JD = cw
		JE = cx
		JF = cy
		JG = cz
		JH = cA
		JI = cB
		JJ = cC
		JK = cD
		JL = cE
		JM = cF
		JN = cG
		JO = cH
		JP = cI
		JQ = cJ
		JR = cK
		JS = cL
		JT = cM
		JU = cN
		JV = cO
		JW = cP
		JX = cQ
		JY = cR
		JZ = cS
		J0 = cT
		J1 = cU
		J2 = cV
		J3 = cW
		J4 = cX
		J5 = cY
		J6 = cZ
		J7 = c0
		J8 = c1
		J9 = c2
		Ka = c3
		Kb = c4
		Kc = c5
		Kd = c6
		Ke = c7
		Kf = c8
		Kg = c9
		Kh = da
		Ki = db
		s4 = bg
		F2 = f2
		F3 = ca
		F4 = cb
		F5 = cc
		goto a5
	}
	Q = i + 528
	t2 = 0
	axK = m.G0
	q = axK - 192
	m.G0 = q
	W = i + 72
	z = *(*int64)(unsafe.Add(a, uint64(W)+8))
	Mh = base.B2i32(z == t2)
	if z == t2 {
		f8 = 0
		goto a6
	}
	eC = i + 232
	axL = *(*int64)(unsafe.Add(a, uint64(W)))
	bA = axL + 674064
	Mi = -1
	afd = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	G6 = *(*int64)(unsafe.Add(a, uint64(k)+144))
	if guarded {
		if uint64(i)+232 >= m.MaxMem {
			panic(oob{})
		}
	}
	G7 = t2
dE:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	eD = G7 << 2
	if !guarded && uint64(eC+eD)|(m.MemSize.Load()-uint64(eC+eD+4)) >= 1<<48 {
		panic(oob{})
	}
	axM = int64(*(*uint32)(unsafe.Add(a, uint64(eC+eD))))
	ai = bA + axM*56
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+36)) >= 1<<48 {
		panic(oob{})
	}
	G8 = int64(*(*uint32)(unsafe.Add(a, uint64(ai)+32)))
	if uint64(G6) <= uint64(G8) {
		goto dF
	}
	G9 = G8
dG:
	if !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+38)) >= 1<<48 {
		panic(oob{})
	}
	RN = int64(*(*uint16)(unsafe.Add(a, uint64(ai)+36)))
	if RN == 0 {
		goto dH
	}
	if guarded {
		if uint64(k)+uint64(G9)*16+uint64(_consts[11]) >= m.MaxMem {
			panic(oob{})
		}
	}
	Ha = 0
	ab = 0
dI:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	t3 = k + 2517264 + G9<<4 + Ha<<4
	if !guarded && uint64(t3)|(m.MemSize.Load()-uint64(t3+16)) >= 1<<48 {
		panic(oob{})
	}
	gA = *(*int64)(unsafe.Add(a, uint64(t3)+8))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint64(t3))))
	eE = base.I64_extend_i32_u(a2)
	if guarded && uint64(eE) >= m.MaxMem || !guarded && uint64(eE)|(m.MemSize.Load()-uint64(eE+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	axO = int64(*(*uint8)(unsafe.Add(a, uint64(eE)+uint64(_consts[7]))))
	switch base.I32_wrap_i64(axO&7) - 1 {
	case 0:
		goto dJ
	case 1:
		goto dK
	case 2:
		goto dL
	case 3:
		goto l
	case 4:
		goto dM
	default:
	}
	if uint32(a2) < 18 {
		goto l
	}
	if 54 < uint32(a2) {
		a3 = ab
		goto c
	}
	if int64(1)<<(uint(eE)%64)&22588366881030144 == 0 {
		a3 = ab
		goto c
	}
l:
	if uint32(a2) <= 40 {
		goto dN
	}
dO:
	switch a2 - 28 {
	case 0:
		goto dP
	case 1, 2, 10:
		goto dQ
	case 3:
		goto dR
	default:
	case 6, 13:
		goto dS
	}
	afg = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+65)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+64)) = uint8(afg)
	et = ab
x:
	R9 = Ha + 1
	if R9 != RN {
		Ha = R9
		ab = et
		goto dI
	}
	a3 = et
c:
	if guarded && uint64(q+eD) >= m.MaxMem || !guarded && uint64(q+eD)|(m.MemSize.Load()-uint64(q+eD+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(q+eD))) = a3
	Sa = G7 + 1
	if Sa != z {
		G7 = Sa
		goto dE
	}
	Sb = 1
	t6 = 0
dT:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	FG = int32(1) << (uint(base.I32_wrap_i64(t6)) % 32)
	aL = q + t6<<2
	Sc = 0
	if base.B2i32(z == Sb) == 0 {
		goto dU
	}
	Se = Sc
dV:
	if z&Sb == 0 {
		goto a7
	}
	nS = q + Se<<2
	if guarded && uint64(nS) >= m.MaxMem || !guarded && uint64(nS)|(m.MemSize.Load()-uint64(nS+4)) >= 1<<48 {
		panic(oob{})
	}
	Mp = *(*int32)(unsafe.Add(a, uint64(nS)))
	if Mp&FG == 0 {
		goto a7
	}
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+4)) >= 1<<48 {
		panic(oob{})
	}
	afk = *(*int32)(unsafe.Add(a, uint64(aL)))
	*(*int32)(unsafe.Add(a, uint64(nS))) = afk | Mp
a7:
	Sf = t6 + 1
	if Sf != z {
		t6 = Sf
		goto dT
	}
	do = i + 320
	aM = i + 304
	y = 0
	cd = 0
dW:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if y != 0 {
		goto dX
	}
dY:
	afn = 0
	if guarded && uint64(y+do) >= m.MaxMem || !guarded && uint64(y+do)|(m.MemSize.Load()-uint64(y+do+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y+do))) = uint8(afn)
	if guarded && uint64(aM+y) >= m.MaxMem || !guarded && uint64(aM+y)|(m.MemSize.Load()-uint64(aM+y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aM+y))) = uint8(cd)
	Mq = 1
	if guarded && uint64(q+72+base.I64_extend_i32_u(cd)&255) >= m.MaxMem || !guarded && uint64(q+72+base.I64_extend_i32_u(cd)&255)|(m.MemSize.Load()-uint64(q+72+base.I64_extend_i32_u(cd)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q+72+base.I64_extend_i32_u(cd)&255))) = uint8(Mq)
	sK = cd + Mq
dZ:
	Sh = y + 1
	if Sh != z {
		y = Sh
		cd = sK
		goto dW
	}
	if sK&255 != 1 {
		f8 = sK
		goto a6
	}
	Hh = 0
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q))) = Hh
	if !guarded && uint64(i+544)|(m.MemSize.Load()-uint64(i+544+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+544))) = Hh
	*(*int64)(unsafe.Add(a, uint64(i+536))) = Hh
	jT = k
	pj = bx
	pk = cj
	mY = b9
	gd = bf
	pl = ck
	Jc = nP
	pm = cl
	Jd = q
	Je = dm
	pn = cm
	aN = i
	Jf = bz
	po = cn
	pp = t
	pq = eB
	pr = co
	jU = a5
	Jg = ah
	ps = cp
	pt = a6
	pu = cq
	pv = cr
	pw = cs
	px = ct
	py = cu
	Jh = gy
	pz = cv
	pA = cw
	pB = cx
	pC = cy
	pD = cz
	pE = cA
	pF = cB
	pG = cC
	pH = cD
	pI = cE
	pJ = cF
	pK = cG
	pL = cH
	pM = cI
	pN = cJ
	pO = cK
	pP = cL
	pQ = cM
	pR = cN
	pS = cO
	pT = cP
	pU = cQ
	pV = cR
	pW = cS
	pX = cT
	pY = cU
	pZ = cV
	p0 = cW
	p1 = cX
	p2 = cY
	p3 = cZ
	p4 = c0
	p5 = c1
	p6 = c2
	p7 = c3
	p8 = c4
	Al = c5
	Am = c6
	An = c7
	Ao = c8
	Ap = c9
	Aq = da
	Ar = db
	s2 = sI
	s3 = bg
	FZ = f2
	mZ = ca
	m0 = cb
	m1 = cc
a8:
	m.G0 = Jd + 192
	if guarded && uint64(aN) >= m.MaxMem || !guarded && uint64(aN)|(m.MemSize.Load()-uint64(aN+546)) >= 1<<48 {
		panic(oob{})
	}
	N1 = int32(*(*uint16)(unsafe.Add(a, uint64(aN)+544)))
	if N1 != 0 {
		goto d0
	}
	apl = int32(*(*uint8)(unsafe.Add(a, uint64(aN)+536)))
	if apl == 0 {
		Ji = jT
		Jj = pj
		Jk = pk
		F0 = mY
		F1 = gd
		Jl = pl
		YU = Jc
		Jm = pm
		Jn = Je
		Jo = pn
		fp = aN
		YV = Jf
		Jp = po
		Jq = pp
		As = pq
		Jr = pr
		Js = jU
		Jt = Jg
		Ju = ps
		Jv = pt
		Jw = pu
		Jx = pv
		Jy = pw
		Jz = px
		JA = py
		JB = Jh
		JC = pz
		JD = pA
		JE = pB
		JF = pC
		JG = pD
		JH = pE
		JI = pF
		JJ = pG
		JK = pH
		JL = pI
		JM = pJ
		JN = pK
		JO = pL
		JP = pM
		JQ = pN
		JR = pO
		JS = pP
		JT = pQ
		JU = pR
		JV = pS
		JW = pT
		JX = pU
		JY = pV
		JZ = pW
		J0 = pX
		J1 = pY
		J2 = pZ
		J3 = p0
		J4 = p1
		J5 = p2
		J6 = p3
		J7 = p4
		J8 = p5
		J9 = p6
		Ka = p7
		Kb = p8
		Kc = Al
		Kd = Am
		Ke = An
		Kf = Ao
		Kg = Ap
		Kh = Aq
		Ki = Ar
		s4 = s3
		F2 = FZ
		F3 = mZ
		F4 = m0
		F5 = m1
		goto a5
	}
	p = jT
	Y = pj
	Lf = pk
	GJ = mY
	tA = gd
	adM = pl
	sk = aN + 528
	adN = pm
	adO = pn
	be = aN
	u = po
	ag = pp
	adP = pq
	adQ = pr
	am = jU
	adR = ps
	Lg = pt
	adS = pu
	U = pv
	sl = pw
	adT = px
	Fj = py
	Fk = pz
	adU = pA
	adV = pB
	adW = pC
	adX = pD
	adY = pE
	adZ = pF
	ad0 = pG
	ad1 = pH
	ad2 = pI
	ad3 = pJ
	ad4 = pK
	ad5 = pL
	ad6 = pM
	ad7 = pN
	ad8 = pO
	ad9 = pP
	aea = pQ
	aeb = pR
	aec = pS
	sm = pT
	sn = pU
	so = pV
	sp = pW
	sq = pX
	sr = pY
	ss = pZ
	aed = p0
	Fl = p1
	aee = p2
	Lh = p3
	aef = p4
	aeg = p5
	aeh = p6
	aei = p7
	aej = p8
	PZ = s2
	gq = s3
	P0 = mZ
	P1 = m0
	P2 = m1
d1:
	if guarded && uint64(sk) >= m.MaxMem || !guarded && uint64(sk)|(m.MemSize.Load()-uint64(sk+8)) >= 1<<48 {
		panic(oob{})
	}
	Li = *(*int64)(unsafe.Add(a, uint64(sk)))
	if guarded && uint64(be) >= m.MaxMem || !guarded && uint64(be)|(m.MemSize.Load()-uint64(be+88)) >= 1<<48 {
		panic(oob{})
	}
	aBN = *(*int64)(unsafe.Add(a, uint64(be)+80))
	if 1 < uint64(aBN) {
		goto d2
	}
d3:
	if guarded && uint64(Y) >= m.MaxMem || !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+16)) >= 1<<48 {
		panic(oob{})
	}
	aek = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if aek != 0 {
		goto d4
	}
d5:
	if guarded && uint64(am) >= m.MaxMem || !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+36)) >= 1<<48 {
		panic(oob{})
	}
	aw3 = *(*int32)(unsafe.Add(a, uint64(am)+32))
	if aw3 == -1 {
		eq = be
		goto m
	}
	Fm = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if Fm == 0 {
		goto a9
	}
	aep = 1
	Fn = 0
	if Fm != aep {
		goto d6
	}
	su = Fn
	ek = Fn
d7:
	if Fm&aep == 0 {
		Fo = ek
		goto ba
	}
	if guarded && uint64(u+su<<2) >= m.MaxMem || !guarded && uint64(u+su<<2)|(m.MemSize.Load()-uint64(u+su<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	nl = *(*int32)(unsafe.Add(a, uint64(u+su<<2)))
	if guarded && uint64(U+base.I64_extend_i32_u(nl)*56) >= m.MaxMem || !guarded && uint64(U+base.I64_extend_i32_u(nl)*56)|(m.MemSize.Load()-uint64(U+base.I64_extend_i32_u(nl)*56+4)) >= 1<<48 {
		panic(oob{})
	}
	aw6 = *(*int32)(unsafe.Add(a, uint64(U+base.I64_extend_i32_u(nl)*56)))
	if aw6 == -1 {
		Fo = ek
		goto ba
	}
	if guarded && uint64(u+ek<<2) >= m.MaxMem || !guarded && uint64(u+ek<<2)|(m.MemSize.Load()-uint64(u+ek<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u+ek<<2))) = nl
	Fo = ek + 1
ba:
	Ln = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if Fo != Ln {
		goto d8
	}
	if uint64(Ln) < 2 {
		goto a9
	}
	if guarded {
		if uint64(sl) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(u) >= m.MaxMem {
			panic(oob{})
		}
	}
	aer = Ln
	sv = u
	sw = sl
d9:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(sw)|(m.MemSize.Load()-uint64(sw+8)) >= 1<<48 {
		panic(oob{})
	}
	aBX = *(*int64)(unsafe.Add(a, uint64(sw)))
	bo = Fj + aBX
	if !guarded && uint64(sv)|(m.MemSize.Load()-uint64(sv+4)) >= 1<<48 {
		panic(oob{})
	}
	Fp = int64(*(*uint32)(unsafe.Add(a, uint64(sv))))
	if guarded && uint64(U+Fp*56) >= m.MaxMem || !guarded && uint64(U+Fp*56)|(m.MemSize.Load()-uint64(U+Fp*56+4)) >= 1<<48 {
		panic(oob{})
	}
	nm = *(*int32)(unsafe.Add(a, uint64(U+Fp*56)))
	tB = 128
	aw7 = nm | tB
	if guarded && uint64(bo) >= m.MaxMem || !guarded && uint64(bo)|(m.MemSize.Load()-uint64(bo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bo))) = uint8(aw7)
	Fq = 4
	aw8 = nm >> 28 & 127
	if !guarded && uint64(bo+Fq)|(m.MemSize.Load()-uint64(bo+Fq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bo+Fq))) = uint8(aw8)
	aw9 = int32(uint32(nm)>>21) | tB
	*(*uint8)(unsafe.Add(a, uint64(bo+3))) = uint8(aw9)
	axa = int32(uint32(nm)>>14) | tB
	*(*uint8)(unsafe.Add(a, uint64(bo+2))) = uint8(axa)
	aes = 1
	axb = int32(uint32(nm)>>7) | tB
	*(*uint8)(unsafe.Add(a, uint64(bo+aes))) = uint8(axb)
	aet = aer - aes
	if aet != 0 {
		aer = aet
		sv = sv + Fq
		sw = sw + 8
		goto d9
	}
a9:
	if tA&255 == 0 {
		goto ea
	}
	sx = base.I64_extend_i32_u(GJ)
	if guarded && uint64(p+sx<<2) >= m.MaxMem || !guarded && uint64(p+sx<<2)|(m.MemSize.Load()-uint64(p+sx<<2+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	axc = *(*int32)(unsafe.Add(a, uint64(p+sx<<2)+uint64(_consts[13])))
	if axc == 0 {
		goto eb
	}
	m.StepsLeft = f - 1
	Fn16645(m, p, sx)
	a = m.M
	f = m.StepsLeft
eb:
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[14]))) >= 1<<48 {
		panic(oob{})
	}
	aBY = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[15])))
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[15]))) = aBY + 1
ea:
	Lo = m.G0
	O = Lo - 32
	m.G0 = O
	if guarded && uint64(p) >= m.MaxMem || !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[16]))) >= 1<<48 {
		panic(oob{})
	}
	P4 = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[17])))
	P5 = (P4 + 1) & 1023
	el = p + 9285728
	mF = base.I64_extend_i32_u(P4)
	if guarded && uint64(el+mF<<2) >= m.MaxMem || !guarded && uint64(el+mF<<2)|(m.MemSize.Load()-uint64(el+mF<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	axd = *(*int32)(unsafe.Add(a, uint64(el+mF<<2)))
	if axd != 0 {
		goto ec
	}
	P8 = P5
	aev = mF
ed:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[17]))) = P8
	P = aev
ee:
	m.G0 = O + 32
	aew = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if aew == 0 {
		eq = be
		goto m
	}
	Fr = aew - 1
	mH = u
	P9 = 0
ef:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if P9&1 == 0 {
		goto eg
	}
	if Fr == 0 {
		goto bb
	}
	Qn = 1
eh:
	Fr = Fr - 1
	mH = mH + 4
	P9 = Qn
	goto ef
m:
	m.G0 = eq + 752
	m.StepsLeft = f
	return
ad:
	if GN&255 == 0 {
		goto ei
	}
ej:
	if guarded && uint64(f1) >= m.MaxMem || !guarded && uint64(f1)|(m.MemSize.Load()-uint64(f1+int64(_consts[18]))) >= 1<<48 {
		panic(oob{})
	}
	aCc = *(*int64)(unsafe.Add(a, uint64(f1)+uint64(_consts[19])))
	*(*int64)(unsafe.Add(a, uint64(f1)+uint64(_consts[19]))) = aCc + 1
	eq = Ls
	goto m
dn:
	nD = 0
	if !guarded && uint64(i+744)|(m.MemSize.Load()-uint64(i+744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(i+744))) = nD
	*(*int64)(unsafe.Add(a, uint64(i+624))) = nD
	*(*int64)(unsafe.Add(a, uint64(i)+736)) = nD
	*(*int64)(unsafe.Add(a, uint64(i)+616)) = nD
	axx = *(*int64)(unsafe.Add(a, uint64(i)+72))
	bi = axx + 674064
	if !guarded && m.MemSize.Load() < uint64(_consts[4]) {
		panic(oob{})
	}
	aeM = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if guarded {
		if uint64(t) >= m.MaxMem {
			panic(oob{})
		}
	}
	dc = nD
	sB = mJ
ek:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(t+dc<<2)|(m.MemSize.Load()-uint64(t+dc<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	axy = int64(*(*uint32)(unsafe.Add(a, uint64(t+dc<<2))))
	ac = bi + axy*56
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+36)) >= 1<<48 {
		panic(oob{})
	}
	GO = int64(*(*uint32)(unsafe.Add(a, uint64(ac)+32)))
	if uint64(gr) <= uint64(GO) {
		goto el
	}
	GP = GO
em:
	if !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+38)) >= 1<<48 {
		panic(oob{})
	}
	GQ = int64(*(*uint16)(unsafe.Add(a, uint64(ac)+36)))
	if GQ == 0 {
		mM = sB
		goto ae
	}
	GR = a6 + GP<<4
	if guarded {
		if uint64(GR) >= m.MaxMem {
			panic(oob{})
		}
	}
	nE = GR
	tJ = 0
en:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(nE)|(m.MemSize.Load()-uint64(nE+1)) >= 1<<48 {
		panic(oob{})
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint64(nE))))
	gs = base.I64_extend_i32_u(bq)
	if guarded && uint64(gs) >= m.MaxMem || !guarded && uint64(gs)|(m.MemSize.Load()-uint64(gs+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	axA = int64(*(*uint8)(unsafe.Add(a, uint64(gs)+uint64(_consts[7]))))
	switch base.I32_wrap_i64(axA&7) - 1 {
	case 0:
		goto eo
	case 1:
		goto ep
	case 2:
		goto eq
	case 3:
		goto n
	case 4:
		goto er
	default:
	}
	if uint32(bq) < 18 {
		goto n
	}
	if 54 < uint32(bq) {
		goto f
	}
	if int64(1)<<(uint(gs)%64)&22588366881030144 == 0 {
		goto f
	}
n:
	Rf = tJ + 1
	if GQ != Rf {
		nE = nE + 16
		tJ = Rf
		goto en
	}
	GS = GQ
es:
	LD = 1
	aH = i + 336 + dc<<3
	ad = i + 616 + dc
	if guarded {
		if uint64(a6)+uint64(GP)*16 >= m.MaxMem {
			panic(oob{})
		}
	}
	nF = 0
	LE = LD
	er = LD << (uint(base.I32_wrap_i64(dc)) % 32)
	Fu = sB
bc:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	tK = GR + nF<<4
	if !guarded && uint64(tK)|(m.MemSize.Load()-uint64(tK+16)) >= 1<<48 {
		panic(oob{})
	}
	gt = *(*int64)(unsafe.Add(a, uint64(tK)+8))
	aeN = int32(*(*uint8)(unsafe.Add(a, uint64(tK))))
	switch aeN - 28 {
	case 0:
		goto et
	case 1, 2, 10:
		goto eu
	case 3:
		goto ev
	default:
		es = er
	case 6, 13:
		goto ew
	}
s:
	Ry = nF + 1
	if Ry != GS {
		nF = Ry
		er = es
		goto bc
	}
	if LE&1 != 0 {
		mM = Fu
		goto ae
	}
	FA = Fu
ex:
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+1)) >= 1<<48 {
		panic(oob{})
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint64(ad))))
	aeU = mL + 1
	*(*uint8)(unsafe.Add(a, uint64(ad))) = uint8(aeU)
	if guarded && uint64(aH+base.I64_extend_i32_u(mL)&255) >= m.MaxMem || !guarded && uint64(aH+base.I64_extend_i32_u(mL)&255)|(m.MemSize.Load()-uint64(aH+base.I64_extend_i32_u(mL)&255+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aH+base.I64_extend_i32_u(mL)&255))) = uint8(FA)
	mM = FA
ae:
	RA = dc + 1
	if RA != ap {
		dc = RA
		sB = mM
		goto ek
	}
	GZ = 0
	LO = 0
	aeV = int32(*(*uint8)(unsafe.Add(a, uint64(i)+736)))
	if aeV == LO {
		goto ey
	}
	RB = GZ
	LU = LO
ez:
	gv = ap - 1
	if guarded {
		if uint64(i)+737 >= m.MaxMem {
			panic(oob{})
		}
	}
	tQ = RB
	RC = GZ
	mO = LU
eA:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	eA = RC + 1
	if !guarded && uint64(eA+(i+736))|(m.MemSize.Load()-uint64(eA+(i+736)+1)) >= 1<<48 {
		panic(oob{})
	}
	aeZ = int32(*(*uint8)(unsafe.Add(a, uint64(eA+(i+736)))))
	if aeZ != 0 {
		tT = tQ
		sF = mO
		goto bd
	}
	LV = int32(1) << (uint(base.I32_wrap_i64(eA)) % 32)
	if LV&mO != 0 {
		tT = tQ
		sF = mO
		goto bd
	}
	ae0 = 0
	*(*uint8)(unsafe.Add(a, uint64(i)+664)) = uint8(ae0)
	*(*uint8)(unsafe.Add(a, uint64(i)+632)) = uint8(eA)
	aJ = 1
	df = tQ
	mP = int32(int64(LV) | int64(mO))
eB:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	gw = aJ - 1
	nM = gw + (i + 664)
	if guarded && uint64(nM) >= m.MaxMem || !guarded && uint64(nM)|(m.MemSize.Load()-uint64(nM+1)) >= 1<<48 {
		panic(oob{})
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint64(nM))))
	if guarded && uint64(i+632+gw) >= m.MaxMem || !guarded && uint64(i+632+gw)|(m.MemSize.Load()-uint64(i+632+gw+1)) >= 1<<48 {
		panic(oob{})
	}
	LW = int32(*(*uint8)(unsafe.Add(a, uint64(i+632+gw))))
	dg = base.I64_extend_i32_u(LW) & 255
	if guarded && uint64(dg+(i+616)) >= m.MaxMem || !guarded && uint64(dg+(i+616))|(m.MemSize.Load()-uint64(dg+(i+616)+1)) >= 1<<48 {
		panic(oob{})
	}
	ae1 = int32(*(*uint8)(unsafe.Add(a, uint64(dg+(i+616)))))
	if uint32(f6) < uint32(ae1) {
		goto eC
	}
	if guarded && uint64(i+528+df) >= m.MaxMem || !guarded && uint64(i+528+df)|(m.MemSize.Load()-uint64(i+528+df+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+528+df))) = uint8(LW)
	tR = gw
	tS = df + 1
	sE = mP
be:
	if tR != 0 {
		aJ = tR
		df = tS
		mP = sE
		goto eB
	}
	tT = tS
	sF = sE
bd:
	if eA != gv {
		tQ = tT
		RC = eA
		mO = sF
		goto eA
	}
	G1 = tT
	tU = 0
	sG = sF
eD:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	L0 = int32(1) << (uint(base.I32_wrap_i64(tU)) % 32)
	if L0&sG == 0 {
		goto eE
	}
	RD = G1
	Mb = sG
eF:
	RE = tU + 1
	if RE != ap {
		G1 = RD
		tU = RE
		sG = Mb
		goto eD
	}
	if gv == 0 {
		goto eG
	}
	RF = 0
	if guarded {
		if uint64(i+464) >= m.MaxMem {
			panic(oob{})
		}
	}
	dj = i + 464
	G2 = RF
eH:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	dk = G2 + (i + 528 + ap)
	if guarded && uint64(dk-1) >= m.MaxMem || !guarded && uint64(dk-1)|(m.MemSize.Load()-uint64(dk-1+1)) >= 1<<48 {
		panic(oob{})
	}
	tX = int64(*(*uint8)(unsafe.Add(a, uint64(dk-1))))
	aq = 2
	if guarded && uint64(t+tX<<(uint(aq)%64)) >= m.MaxMem || !guarded && uint64(t+tX<<(uint(aq)%64))|(m.MemSize.Load()-uint64(t+tX<<(uint(aq)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	ae8 = *(*int32)(unsafe.Add(a, uint64(t+tX<<(uint(aq)%64))))
	if !guarded && uint64(dj)|(m.MemSize.Load()-uint64(dj+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dj))) = ae8
	if guarded && uint64(dk-aq) >= m.MaxMem || !guarded && uint64(dk-aq)|(m.MemSize.Load()-uint64(dk-aq+1)) >= 1<<48 {
		panic(oob{})
	}
	tY = int64(*(*uint8)(unsafe.Add(a, uint64(dk-aq))))
	if guarded && uint64(t+tY<<(uint(aq)%64)) >= m.MaxMem || !guarded && uint64(t+tY<<(uint(aq)%64))|(m.MemSize.Load()-uint64(t+tY<<(uint(aq)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	ae9 = *(*int32)(unsafe.Add(a, uint64(t+tY<<(uint(aq)%64))))
	if !guarded && uint64(dj+4)|(m.MemSize.Load()-uint64(dj+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dj+4))) = ae9
	G3 = G2 - aq
	if RF-ap&-2 != G3 {
		dj = dj + 8
		G2 = G3
		goto eH
	}
	by = 0 - G3
eI:
	if ap&1 != 0 {
		goto eJ
	}
eK:
	RG = ap << 2
	if RG != 0 {
		goto eL
	}
eM:
	axG = int64(*(*uint32)(unsafe.Add(a, uint64(i+232))))
	ah = bi + axG*56
	gy = i + 72
	sI = mM
	goto do
el:
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+176)) >= 1<<48 {
		panic(oob{})
	}
	axz = *(*int64)(unsafe.Add(a, uint64(k)+168))
	GP = axz&(GO-gr) + gr
	goto em
f:
	if tJ == 0 {
		mM = sB
		goto ae
	}
	GS = tJ
	goto es
er:
	if bq == 49 {
		goto n
	}
	if base.B2i32(bq == 35)&aeM == 0 {
		goto f
	}
	goto n
eq:
	LC = bq - 27
	if 47 < uint32(LC) {
		goto f
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(LC))%64)&175929913507841 != 0 {
		goto n
	}
	goto f
ep:
	if uint32(bq-28) < 7 {
		goto n
	}
	if 41 < uint32(bq) {
		goto f
	}
	if int64(1)<<(uint(gs)%64)&3573412790272 == 0 {
		goto f
	}
	goto n
eo:
	LB = bq - 18
	if 55 < uint32(LB) {
		goto f
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(LB))%64)&36028983566926335 == 0 {
		goto f
	}
	goto n
eN:
	LN = base.I32_wrap_i64(nJ)
	Rz = nF + 1
	if Rz != GS {
		nF = Rz
		LE = 0
		er = Fz
		Fu = LN
		goto bc
	}
	FA = LN
	goto ex
bf:
	if guarded {
		if uint64(t) >= m.MaxMem {
			panic(oob{})
		}
	}
	nG = t
	tL = 0
	Fw = 0
eO:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(nG)|(m.MemSize.Load()-uint64(nG+4)) >= 1<<48 {
		panic(oob{})
	}
	tM = int64(*(*uint32)(unsafe.Add(a, uint64(nG))))
	if guarded && uint64(bi+tM*56) >= m.MaxMem || !guarded && uint64(bi+tM*56)|(m.MemSize.Load()-uint64(bi+tM*56+8)) >= 1<<48 {
		panic(oob{})
	}
	axD = *(*int64)(unsafe.Add(a, uint64(bi+tM*56)))
	if Rv != axD {
		goto eP
	}
	LF = int32(1) << (uint(Fw) % 32)
	if LF&er != 0 {
		sC = er
		goto af
	}
	nH = i + 736 + tL
	LG = 255
	if guarded && uint64(nH) >= m.MaxMem || !guarded && uint64(nH)|(m.MemSize.Load()-uint64(nH+1)) >= 1<<48 {
		panic(oob{})
	}
	aeQ = int32(*(*uint8)(unsafe.Add(a, uint64(nH))))
	LH = aeQ + 1
	if uint32(LG) <= uint32(LH) {
		goto eQ
	}
	LI = LH
eR:
	*(*uint8)(unsafe.Add(a, uint64(nH))) = uint8(LI)
	Fx = int32(int64(LF) | int64(er))
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+1)) >= 1<<48 {
		panic(oob{})
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint64(ad))))
	if 6 < uint32(f3) {
		sC = Fx
		goto af
	}
	aeR = f3 + 1
	*(*uint8)(unsafe.Add(a, uint64(ad))) = uint8(aeR)
	if guarded && uint64(aH+base.I64_extend_i32_u(f3)) >= m.MaxMem || !guarded && uint64(aH+base.I64_extend_i32_u(f3))|(m.MemSize.Load()-uint64(aH+base.I64_extend_i32_u(f3)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aH+base.I64_extend_i32_u(f3)))) = uint8(tL)
	if Fv == 0 {
		mK = Fx
		goto bg
	}
	es = Fx
	goto s
bh:
	Rv = Ru
	GY = 0
	Fv = 1
	goto bf
bi:
	Rv = Rs
	GY = Rt
	Fv = 0
	goto bf
et:
	GW = *(*int64)(unsafe.Add(a, uint64(ac)))
	aeP = base.B2i32(GW < -9223372032559808512)
	if GW < -9223372032559808512 {
		goto eS
	}
	Ro = gt
eT:
	GX = *(*int64)(unsafe.Add(a, uint64(ac)+24))
	Rp = GX & 4294967295
	if GX < -9223372032559808512 {
		goto eU
	}
	Rq = GX
eV:
	if GW < -9223372032559808512 {
		goto eW
	}
	Rr = Rq
eX:
	Rs = Ro
	Rt = Rr
	goto bi
ew:
	GV = *(*int64)(unsafe.Add(a, uint64(ac)+24))
	Rl = GV & 4294967295
	if GV < -9223372032559808512 {
		goto eY
	}
	Rm = GV
eZ:
	axC = *(*int64)(unsafe.Add(a, uint64(ac)))
	if axC < -9223372032559808512 {
		goto e0
	}
	Rn = Rm
e1:
	Ru = Rn
	goto bh
eu:
	axB = *(*int64)(unsafe.Add(a, uint64(ac)))
	if axB < -9223372032559808512 {
		goto e2
	}
	Rk = gt
e3:
	Ru = Rk
	goto bh
ev:
	GT = *(*int64)(unsafe.Add(a, uint64(ac)))
	aeO = base.B2i32(GT < -9223372032559808512)
	if GT < -9223372032559808512 {
		goto e4
	}
	Rg = gt
e5:
	GU = *(*int64)(unsafe.Add(a, uint64(ac)+24))
	Rh = GU & 4294967295
	if GU < -9223372032559808512 {
		goto e6
	}
	Ri = GU
e7:
	if GT < -9223372032559808512 {
		goto e8
	}
	Rj = Ri
e9:
	Rs = Rg
	Rt = Rj
	goto bi
e4:
	Rg = gt&4294967295 | int64(-9223372036854775807-1)
	goto e5
e6:
	Ri = Rh
	goto e7
e8:
	Rj = Rh | int64(-9223372036854775807-1)
	goto e9
e2:
	Rk = gt&4294967295 | int64(-9223372036854775807-1)
	goto e3
eY:
	Rm = Rl
	goto eZ
e0:
	Rn = Rl | int64(-9223372036854775807-1)
	goto e1
eS:
	Ro = gt&4294967295 | int64(-9223372036854775807-1)
	goto eT
eU:
	Rq = Rp
	goto eV
eW:
	Rr = Rp | int64(-9223372036854775807-1)
	goto eX
bg:
	if guarded {
		if uint64(t) >= m.MaxMem {
			panic(oob{})
		}
	}
	nI = t
	nJ = 0
	Fy = 0
fa:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(nI)|(m.MemSize.Load()-uint64(nI+4)) >= 1<<48 {
		panic(oob{})
	}
	tN = int64(*(*uint32)(unsafe.Add(a, uint64(nI))))
	if guarded && uint64(bi+tN*56) >= m.MaxMem || !guarded && uint64(bi+tN*56)|(m.MemSize.Load()-uint64(bi+tN*56+8)) >= 1<<48 {
		panic(oob{})
	}
	axE = *(*int64)(unsafe.Add(a, uint64(bi+tN*56)))
	if GY != axE {
		goto fb
	}
	LJ = int32(1) << (uint(Fy) % 32)
	if LJ&mK != 0 {
		es = mK
		goto s
	}
	nK = i + 736 + nJ
	LK = 255
	if guarded && uint64(nK) >= m.MaxMem || !guarded && uint64(nK)|(m.MemSize.Load()-uint64(nK+1)) >= 1<<48 {
		panic(oob{})
	}
	aeS = int32(*(*uint8)(unsafe.Add(a, uint64(nK))))
	LL = aeS + 1
	if uint32(LK) <= uint32(LL) {
		goto fc
	}
	LM = LL
fd:
	*(*uint8)(unsafe.Add(a, uint64(nK))) = uint8(LM)
	Fz = int32(int64(LJ) | int64(mK))
	axF = *(*int64)(unsafe.Add(a, uint64(ac)+24))
	if GY == axF {
		goto eN
	}
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+1)) >= 1<<48 {
		panic(oob{})
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint64(ad))))
	if 6 < uint32(f4) {
		es = Fz
		goto s
	}
	aeT = f4 + 1
	*(*uint8)(unsafe.Add(a, uint64(ad))) = uint8(aeT)
	if guarded && uint64(aH+base.I64_extend_i32_u(f4)) >= m.MaxMem || !guarded && uint64(aH+base.I64_extend_i32_u(f4))|(m.MemSize.Load()-uint64(aH+base.I64_extend_i32_u(f4)+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aH+base.I64_extend_i32_u(f4)))) = uint8(nJ)
	es = Fz
	goto s
af:
	if Fv != 0 {
		es = sC
		goto s
	}
	mK = sC
	goto bg
eP:
	Rw = tL + 1
	if Rw != ap {
		nG = nG + 4
		tL = Rw
		Fw = Fw + 1
		goto eO
	}
	sC = er
	goto af
eQ:
	LI = LG
	goto eR
fb:
	Rx = nJ + 1
	if ap != Rx {
		nI = nI + 4
		nJ = Rx
		Fy = Fy + 1
		goto fa
	}
	es = mK
	goto s
fc:
	LM = LK
	goto fd
ey:
	LP = 0
	*(*uint8)(unsafe.Add(a, uint64(i)+664)) = uint8(LP)
	*(*uint8)(unsafe.Add(a, uint64(i)+632)) = uint8(LP)
	aI = 1
	dd = GZ
	mN = 1
fe:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	gu = aI - 1
	nL = gu + (i + 664)
	if guarded && uint64(nL) >= m.MaxMem || !guarded && uint64(nL)|(m.MemSize.Load()-uint64(nL+1)) >= 1<<48 {
		panic(oob{})
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint64(nL))))
	if guarded && uint64(i+632+gu) >= m.MaxMem || !guarded && uint64(i+632+gu)|(m.MemSize.Load()-uint64(i+632+gu+1)) >= 1<<48 {
		panic(oob{})
	}
	LQ = int32(*(*uint8)(unsafe.Add(a, uint64(i+632+gu))))
	de = base.I64_extend_i32_u(LQ) & 255
	if guarded && uint64(de+(i+616)) >= m.MaxMem || !guarded && uint64(de+(i+616))|(m.MemSize.Load()-uint64(de+(i+616)+1)) >= 1<<48 {
		panic(oob{})
	}
	aeW = int32(*(*uint8)(unsafe.Add(a, uint64(de+(i+616)))))
	if uint32(f5) < uint32(aeW) {
		goto ff
	}
	if guarded && uint64(i+528+dd) >= m.MaxMem || !guarded && uint64(i+528+dd)|(m.MemSize.Load()-uint64(i+528+dd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+528+dd))) = uint8(LQ)
	tO = gu
	tP = dd + 1
	sD = mN
bj:
	if tO != 0 {
		aI = tO
		dd = tP
		mN = sD
		goto fe
	}
	RB = tP
	LU = sD
	goto ez
ff:
	LR = 1
	aeX = f5 + LR
	*(*uint8)(unsafe.Add(a, uint64(nL))) = uint8(aeX)
	if guarded && uint64(base.I64_extend_i32_u(f5)+(i+336+de<<3)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(f5)+(i+336+de<<3))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(f5)+(i+336+de<<3)+1)) >= 1<<48 {
		panic(oob{})
	}
	LS = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(f5)+(i+336+de<<3)))))
	LT = LR << (uint(LS) % 32)
	if LT&mN != 0 {
		tO = aI
		tP = dd
		sD = mN
		goto bj
	}
	aeY = 0
	if guarded && uint64(i+664+aI) >= m.MaxMem || !guarded && uint64(i+664+aI)|(m.MemSize.Load()-uint64(i+664+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+664+aI))) = uint8(aeY)
	if guarded && uint64(i+632+aI) >= m.MaxMem || !guarded && uint64(i+632+aI)|(m.MemSize.Load()-uint64(i+632+aI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+632+aI))) = uint8(LS)
	tO = aI + 1
	tP = dd
	sD = int32(int64(LT) | int64(mN))
	goto bj
eC:
	LX = 1
	ae2 = f6 + LX
	*(*uint8)(unsafe.Add(a, uint64(nM))) = uint8(ae2)
	if guarded && uint64(base.I64_extend_i32_u(f6)+(i+336+dg<<3)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(f6)+(i+336+dg<<3))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(f6)+(i+336+dg<<3)+1)) >= 1<<48 {
		panic(oob{})
	}
	LY = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(f6)+(i+336+dg<<3)))))
	LZ = LX << (uint(LY) % 32)
	if LZ&mP != 0 {
		tR = aJ
		tS = df
		sE = mP
		goto be
	}
	ae3 = 0
	if guarded && uint64(i+664+aJ) >= m.MaxMem || !guarded && uint64(i+664+aJ)|(m.MemSize.Load()-uint64(i+664+aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+664+aJ))) = uint8(ae3)
	if guarded && uint64(i+632+aJ) >= m.MaxMem || !guarded && uint64(i+632+aJ)|(m.MemSize.Load()-uint64(i+632+aJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+632+aJ))) = uint8(LY)
	tR = aJ + 1
	tS = df
	sE = int32(int64(LZ) | int64(mP))
	goto be
eE:
	ae4 = 0
	*(*uint8)(unsafe.Add(a, uint64(i)+664)) = uint8(ae4)
	*(*uint8)(unsafe.Add(a, uint64(i)+632)) = uint8(tU)
	aK = 1
	dh = G1
	mQ = int32(int64(L0) | int64(sG))
fg:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	gx = aK - 1
	nN = gx + (i + 664)
	if guarded && uint64(nN) >= m.MaxMem || !guarded && uint64(nN)|(m.MemSize.Load()-uint64(nN+1)) >= 1<<48 {
		panic(oob{})
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint64(nN))))
	if guarded && uint64(i+632+gx) >= m.MaxMem || !guarded && uint64(i+632+gx)|(m.MemSize.Load()-uint64(i+632+gx+1)) >= 1<<48 {
		panic(oob{})
	}
	L5 = int32(*(*uint8)(unsafe.Add(a, uint64(i+632+gx))))
	di = base.I64_extend_i32_u(L5) & 255
	if guarded && uint64(di+(i+616)) >= m.MaxMem || !guarded && uint64(di+(i+616))|(m.MemSize.Load()-uint64(di+(i+616)+1)) >= 1<<48 {
		panic(oob{})
	}
	ae5 = int32(*(*uint8)(unsafe.Add(a, uint64(di+(i+616)))))
	if uint32(f7) < uint32(ae5) {
		goto fh
	}
	if guarded && uint64(i+528+dh) >= m.MaxMem || !guarded && uint64(i+528+dh)|(m.MemSize.Load()-uint64(i+528+dh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+528+dh))) = uint8(L5)
	tV = gx
	tW = dh + 1
	sH = mQ
bk:
	if tV != 0 {
		aK = tV
		dh = tW
		mQ = sH
		goto fg
	}
	RD = tW
	Mb = sH
	goto eF
fh:
	L7 = 1
	ae6 = f7 + L7
	*(*uint8)(unsafe.Add(a, uint64(nN))) = uint8(ae6)
	if guarded && uint64(base.I64_extend_i32_u(f7)+(i+336+di<<3)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(f7)+(i+336+di<<3))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(f7)+(i+336+di<<3)+1)) >= 1<<48 {
		panic(oob{})
	}
	L9 = int32(*(*uint8)(unsafe.Add(a, uint64(base.I64_extend_i32_u(f7)+(i+336+di<<3)))))
	Ma = L7 << (uint(L9) % 32)
	if Ma&mQ != 0 {
		tV = aK
		tW = dh
		sH = mQ
		goto bk
	}
	ae7 = 0
	if guarded && uint64(i+664+aK) >= m.MaxMem || !guarded && uint64(i+664+aK)|(m.MemSize.Load()-uint64(i+664+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+664+aK))) = uint8(ae7)
	if guarded && uint64(i+632+aK) >= m.MaxMem || !guarded && uint64(i+632+aK)|(m.MemSize.Load()-uint64(i+632+aK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(i+632+aK))) = uint8(L9)
	tV = aK + 1
	tW = dh
	sH = int32(int64(Ma) | int64(mQ))
	goto bk
eG:
	by = 0
	goto eI
eJ:
	dl = 2
	if guarded && uint64(i+528+(gv-by)) >= m.MaxMem || !guarded && uint64(i+528+(gv-by))|(m.MemSize.Load()-uint64(i+528+(gv-by)+1)) >= 1<<48 {
		panic(oob{})
	}
	tZ = int64(*(*uint8)(unsafe.Add(a, uint64(i+528+(gv-by)))))
	if guarded && uint64(t+tZ<<(uint(dl)%64)) >= m.MaxMem || !guarded && uint64(t+tZ<<(uint(dl)%64))|(m.MemSize.Load()-uint64(t+tZ<<(uint(dl)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	afa = *(*int32)(unsafe.Add(a, uint64(t+tZ<<(uint(dl)%64))))
	if guarded && uint64(i+464+by<<(uint(dl)%64)) >= m.MaxMem || !guarded && uint64(i+464+by<<(uint(dl)%64))|(m.MemSize.Load()-uint64(i+464+by<<(uint(dl)%64)+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(i+464+by<<(uint(dl)%64)))) = afa
	goto eK
eL:
	base.MemoryCopy64(m, t, i+464, RG)
	goto eM
dp:
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+176)) >= 1<<48 {
		panic(oob{})
	}
	axH = *(*int64)(unsafe.Add(a, uint64(k)+168))
	RH = axH&(G4-gr) + gr
	goto dq
dr:
	G5 = bz
	goto ds
dt:
	t0 = bz
	goto du
e:
	if t1 == 0 {
		f1 = k
		GN = bf
		Ls = i
		mI = a5
		goto ad
	}
	eB = t1
	goto dA
dz:
	if br == 49 {
		goto k
	}
	if base.B2i32(br == 35)&afb == 0 {
		goto e
	}
	goto k
dy:
	Md = br - 27
	if 47 < uint32(Md) {
		goto e
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(Md))%64)&175929913507841 != 0 {
		goto k
	}
	goto e
dx:
	if uint32(br-28) < 7 {
		goto k
	}
	if 41 < uint32(br) {
		goto e
	}
	if int64(1)<<(uint(gz)%64)&3573412790272 == 0 {
		goto e
	}
	goto k
dw:
	Mc = br - 18
	if 55 < uint32(Mc) {
		goto e
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(Mc))%64)&36028983566926335 == 0 {
		goto e
	}
	goto k
ag:
	if guarded && uint64(bd) >= m.MaxMem || !guarded && uint64(bd)|(m.MemSize.Load()-uint64(bd+16)) >= 1<<48 {
		panic(oob{})
	}
	aBB = *(*int64)(unsafe.Add(a, uint64(bd)+8))
	if guarded && uint64(bS) >= m.MaxMem || !guarded && uint64(bS)|(m.MemSize.Load()-uint64(bS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bS))) = aBB
	if guarded && uint64(b1) >= m.MaxMem || !guarded && uint64(b1)|(m.MemSize.Load()-uint64(b1+8)) >= 1<<48 {
		panic(oob{})
	}
	aBC = *(*int64)(unsafe.Add(a, uint64(b1)))
	if guarded && uint64(bU) >= m.MaxMem || !guarded && uint64(bU)|(m.MemSize.Load()-uint64(bU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bU))) = aBC
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+8)) >= 1<<48 {
		panic(oob{})
	}
	aBD = *(*int64)(unsafe.Add(a, uint64(b2)))
	if guarded && uint64(bV) >= m.MaxMem || !guarded && uint64(bV)|(m.MemSize.Load()-uint64(bV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bV))) = aBD
	if guarded && uint64(b3) >= m.MaxMem || !guarded && uint64(b3)|(m.MemSize.Load()-uint64(b3+8)) >= 1<<48 {
		panic(oob{})
	}
	aBE = *(*int64)(unsafe.Add(a, uint64(b3)))
	if guarded && uint64(bW) >= m.MaxMem || !guarded && uint64(bW)|(m.MemSize.Load()-uint64(bW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bW))) = aBE
	if guarded && uint64(b4) >= m.MaxMem || !guarded && uint64(b4)|(m.MemSize.Load()-uint64(b4+8)) >= 1<<48 {
		panic(oob{})
	}
	aBF = *(*int64)(unsafe.Add(a, uint64(b4)))
	if guarded && uint64(bX) >= m.MaxMem || !guarded && uint64(bX)|(m.MemSize.Load()-uint64(bX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bX))) = aBF
	if guarded && uint64(b5) >= m.MaxMem || !guarded && uint64(b5)|(m.MemSize.Load()-uint64(b5+8)) >= 1<<48 {
		panic(oob{})
	}
	aBG = *(*int64)(unsafe.Add(a, uint64(b5)))
	if guarded && uint64(bY) >= m.MaxMem || !guarded && uint64(bY)|(m.MemSize.Load()-uint64(bY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bY))) = aBG
	if guarded && uint64(b6) >= m.MaxMem || !guarded && uint64(b6)|(m.MemSize.Load()-uint64(b6+8)) >= 1<<48 {
		panic(oob{})
	}
	aBH = *(*int64)(unsafe.Add(a, uint64(b6)))
	if guarded && uint64(bZ) >= m.MaxMem || !guarded && uint64(bZ)|(m.MemSize.Load()-uint64(bZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(bZ))) = aBH
	if guarded && uint64(b7) >= m.MaxMem || !guarded && uint64(b7)|(m.MemSize.Load()-uint64(b7+8)) >= 1<<48 {
		panic(oob{})
	}
	aBI = *(*int64)(unsafe.Add(a, uint64(b7)))
	if guarded && uint64(b0) >= m.MaxMem || !guarded && uint64(b0)|(m.MemSize.Load()-uint64(b0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b0))) = aBI
	if guarded && uint64(bc) >= m.MaxMem || !guarded && uint64(bc)|(m.MemSize.Load()-uint64(bc+16)) >= 1<<48 {
		panic(oob{})
	}
	mE = *(*int64)(unsafe.Add(a, uint64(bc)+8))
	if gp&255 != 0 {
		goto fi
	}
	if uint64(mE) <= 1 {
		goto fj
	}
	if 4 < uint64(mE) {
		goto fk
	}
	adL = mE - 1
fl:
	*(*int64)(unsafe.Add(a, uint64(bc)+8)) = adL
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+int64(_consts[19]))) >= 1<<48 {
		panic(oob{})
	}
	aBM = *(*int64)(unsafe.Add(a, uint64(G)+uint64(_consts[20])))
	*(*int64)(unsafe.Add(a, uint64(G)+uint64(_consts[20]))) = aBM + 1
	k = G
	bx = bc
	cj = rE
	b9 = gn
	bf = gp
	ck = mC
	cl = rF
	cm = rG
	i = bd
	cn = bS
	t = rH
	tI = mD
	co = rI
	a5 = bT
	cp = rJ
	a6 = rK
	cq = rL
	cr = rM
	cs = rN
	ct = rO
	cu = rP
	cv = rQ
	cw = rR
	cx = rS
	cy = rT
	cz = rU
	cA = rV
	cB = rW
	cC = rX
	cD = rY
	cE = rZ
	cF = r0
	cG = r1
	cH = r2
	cI = r3
	cJ = r4
	cK = r5
	cL = r6
	cM = r7
	cN = r8
	cO = r9
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
	cT = bY
	cU = bZ
	cV = b0
	cW = sa
	cX = sb
	cY = sc
	cZ = sd
	c0 = se
	c1 = sf
	c2 = sg
	c3 = sh
	c4 = si
	c5 = b1
	c6 = b2
	c7 = b3
	c8 = b4
	c9 = b5
	da = b6
	db = b7
	mJ = nf
	bg = 1
	ca = ng
	cb = nh
	cc = ni
	goto ac
ah:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+int64(_consts[21]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22]))) = jV
	qq = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = qq
	if !guarded && uint64(e+8)|(m.MemSize.Load()-uint64(e+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e+8))) = qq
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+int64(_consts[23]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[24]))) = At
	gh = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+721)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+720)) = uint8(gh)
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+735)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+734)) = uint8(gh)
	cf = 1
	*(*uint8)(unsafe.Add(a, uint64(j)+336)) = uint8(cf)
	apm = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[25]))))
	apn = apm & cf
	*(*uint8)(unsafe.Add(a, uint64(j)+712)) = uint8(apn)
	m5 = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[26])))
	apo = int32(uint32(m5)>>(uint(cf)%32)) & cf
	*(*uint8)(unsafe.Add(a, uint64(j)+464)) = uint8(apo)
	app = int32(uint32(m5)>>3) & cf
	*(*uint8)(unsafe.Add(a, uint64(j)+664)) = uint8(app)
	apq = int32(uint32(m5)>>4) & cf
	*(*uint8)(unsafe.Add(a, uint64(j)+632)) = uint8(apq)
	apr = int32(uint32(m5)>>5) & cf
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+737)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+736)) = uint8(apr)
	aps = int32(uint32(m5)>>10) & cf
	*(*uint8)(unsafe.Add(a, uint64(j)+700)) = uint8(aps)
	apt = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[27])))
	base.MemoryCopy64(m, jW, int64(1046392), int64(4616))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+int64(_consts[28]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[29]))) = apt
	*(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[30]))) = qq
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+int64(_consts[31]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[32]))) = uint8(gh)
	apu = int32(*(*uint8)(unsafe.Add(a, uint64(j)+336)))
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(apu)
	apv = int32(*(*uint8)(unsafe.Add(a, uint64(j)+464)))
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[33]))) = uint8(apv)
	apw = int32(*(*uint8)(unsafe.Add(a, uint64(j)+664)))
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[34]))) = uint8(apw)
	apx = int32(*(*uint8)(unsafe.Add(a, uint64(j)+632)))
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[35]))) = uint8(apx)
	apy = int32(*(*uint8)(unsafe.Add(a, uint64(j)+736)))
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[36]))) = uint8(apy)
	apz = int32(*(*uint8)(unsafe.Add(a, uint64(j)+700)))
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[37]))) = uint8(apz)
	apA = int32(*(*uint8)(unsafe.Add(a, uint64(j)+720)))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+int64(_consts[38]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[31]))) = uint8(apA)
	apB = int32(*(*uint8)(unsafe.Add(a, uint64(j)+734)))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+int64(_consts[39]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[38]))) = uint8(apB)
	apC = int32(*(*uint8)(unsafe.Add(a, uint64(j)+712)))
	if !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+int64(_consts[40]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[39]))) = uint8(apC)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[41]))) = uint8(ce)
	azR = m.G0
	a0 = azR - 16
	m.G0 = a0
	if guarded && uint64(d) >= m.MaxMem || !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+int64(_consts[42]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(d)+uint64(_consts[43]))) = qq
	if !guarded && uint64(d+4645)|(m.MemSize.Load()-uint64(d+4645+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(d+4645))) = uint8(gh)
	*(*uint16)(unsafe.Add(a, uint64(d)+uint64(_consts[44]))) = uint16(gh)
	if aO == qq {
		goto a
	}
	if guarded && uint64(au) >= m.MaxMem || !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+6)) >= 1<<48 {
		panic(oob{})
	}
	apD = int32(*(*uint8)(unsafe.Add(a, uint64(au)+5)))
	apE = int32(*(*uint8)(unsafe.Add(a, uint64(au))))
	m.StepsLeft = f - 1
	Fn17775(m, a0+4, au)
	a = m.M
	f = m.StepsLeft
	if guarded && uint64(a0) >= m.MaxMem || !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+14)) >= 1<<48 {
		panic(oob{})
	}
	apF = int32(*(*uint8)(unsafe.Add(a, uint64(a0)+13)))
	if apF&1 != 0 {
		goto a
	}
	a9 = au + 16
	eu = apD
	Ga = apE
	AB = 1
fm:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(a0)|(m.MemSize.Load()-uint64(a0+15)) >= 1<<48 {
		panic(oob{})
	}
	apG = int32(*(*uint8)(unsafe.Add(a, uint64(a0)+14)))
	if apG&1 != 0 {
		goto fn
	}
	switch base.I32_wrap_i64(base.I64_extend_i32_u(Ga) & 255) {
	case 0, 1, 2, 3, 4, 18:
		goto ai
	default:
	case 13:
		goto fo
	case 17:
		goto fp
	}
a:
	s5 = 0
	*(*uint16)(unsafe.Add(a, uint64(d)+uint64(_consts[42]))) = uint16(s5)
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+int64(_consts[45]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(d)+uint64(_consts[46]))) = uint16(s5)
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[47]))) = uint8(s5)
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[48]))) = uint8(s5)
	azS = *(*int64)(unsafe.Add(a, uint64(d)+24))
	if azS == 0 {
		goto bl
	}
	apL = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[49]))))
	if apL == 0 {
		goto bl
	}
	apM = 15
	*(*uint8)(unsafe.Add(a, uint64(d+4643))) = uint8(apM)
bl:
	m.G0 = a0 + 16
	Gb = 0
	YW = aO
	Kj = au
	N3 = gh
	N4 = Gb
	N5 = gf
	N6 = Gb
	N7 = gg
	N8 = Gb
	N9 = ge
fq:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	m.StepsLeft = f - 1
	Fn17775(m, j+336, Kj)
	a = m.M
	f = m.StepsLeft
	apN = int32(*(*uint16)(unsafe.Add(a, uint64(j)+342)))
	Oa = apN | N8
	apO = int32(*(*uint16)(unsafe.Add(a, uint64(j)+340)))
	Ob = apO | N6
	apP = int32(*(*uint16)(unsafe.Add(a, uint64(j)+338)))
	Oc = apP | N4
	apQ = int32(*(*uint16)(unsafe.Add(a, uint64(j)+336)))
	Od = apQ | N3
	apR = int32(*(*uint8)(unsafe.Add(a, uint64(j)+346)))
	ev = N9 | apR
	apS = int32(*(*uint8)(unsafe.Add(a, uint64(j)+345)))
	Oe = N5 | apS
	apT = int32(*(*uint8)(unsafe.Add(a, uint64(j)+344)))
	Of = N7 | apT
	YX = YW - 1
	if YX != 0 {
		YW = YX
		Kj = Kj + 16
		N3 = Od
		N4 = Oc
		N5 = Oe
		N6 = Ob
		N7 = Of
		N8 = Oa
		N9 = ev
		goto fq
	}
	Gc = 1
	Og = Oe & Gc
	*(*uint8)(unsafe.Add(a, uint64(j)+664)) = uint8(Og)
	Gd = ev & Gc
	*(*uint8)(unsafe.Add(a, uint64(j)+632)) = uint8(Gd)
	Oh = Of & Gc
	*(*uint8)(unsafe.Add(a, uint64(j)+464)) = uint8(Oh)
	*(*uint16)(unsafe.Add(a, uint64(j)+562)) = uint16(Oa)
	*(*uint16)(unsafe.Add(a, uint64(j)+560)) = uint16(Ob)
	*(*uint16)(unsafe.Add(a, uint64(j)+558)) = uint16(Oc)
	*(*uint16)(unsafe.Add(a, uint64(j)+556)) = uint16(Od)
	*(*uint8)(unsafe.Add(a, uint64(j)+566)) = uint8(Gd)
	*(*uint8)(unsafe.Add(a, uint64(j)+565)) = uint8(Og)
	*(*uint8)(unsafe.Add(a, uint64(j)+564)) = uint8(Oh)
	if m4 == 0 {
		goto fr
	}
	m.StepsLeft = f - 1
	Fn17776(m, g, j+72, j+556)
	a = m.M
	f = m.StepsLeft
	apU = int32(*(*uint8)(unsafe.Add(a, uint64(j)+566)))
	if apU&1 != 0 {
		goto bm
	}
	m6 = 0
K:
	gi = m6 & 1
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[50]))) = uint8(gi)
	jX = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21])))
	if 32768 <= uint64(jX) {
		goto fs
	}
	AC = *(*int64)(unsafe.Add(a, uint64(d)))
	apY = 0
	if guarded && uint64(AC+jX) >= m.MaxMem || !guarded && uint64(AC+jX)|(m.MemSize.Load()-uint64(AC+jX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AC+jX))) = uint8(apY)
	YY = *(*int64)(unsafe.Add(a, uint64(e)))
	jY = YY + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = jY
	if 32766 < uint64(YY) {
		Kk = jY
		goto bn
	}
	AD = *(*int64)(unsafe.Add(a, uint64(d)))
	apZ = 97
	if guarded && uint64(AD+jY) >= m.MaxMem || !guarded && uint64(AD+jY)|(m.MemSize.Load()-uint64(AD+jY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AD+jY))) = uint8(apZ)
	YZ = *(*int64)(unsafe.Add(a, uint64(e)))
	jZ = YZ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = jZ
	if 32766 < uint64(YZ) {
		Kk = jZ
		goto bn
	}
	AE = *(*int64)(unsafe.Add(a, uint64(d)))
	ap0 = 115
	if guarded && uint64(AE+jZ) >= m.MaxMem || !guarded && uint64(AE+jZ)|(m.MemSize.Load()-uint64(AE+jZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AE+jZ))) = uint8(ap0)
	Y0 = *(*int64)(unsafe.Add(a, uint64(e)))
	j0 = Y0 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j0
	if uint64(Y0) < 32767 {
		goto ft
	}
	Kk = j0
bn:
	Ok = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Ok)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Ok)
	AJ = Kk
aj:
	ap6 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ap6)
	ap7 = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[50]))))
	if ap7 != 0 {
		goto fu
	}
	Ol = 3
fv:
	Om = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Om)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Om)
	ba = AJ
	ex = Ol
y:
	if uint64(ba) <= 32767 {
		goto fw
	}
	aqq = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqq)
	fr = ba
fx:
	if 32768 <= uint64(fr) {
		goto fy
	}
	AZ = *(*int64)(unsafe.Add(a, uint64(d)))
	aqs = 126
	if guarded && uint64(AZ+fr) >= m.MaxMem || !guarded && uint64(AZ+fr)|(m.MemSize.Load()-uint64(AZ+fr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AZ+fr))) = uint8(aqs)
	azW = *(*int64)(unsafe.Add(a, uint64(e)))
	Zl = azW + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zl
	fs = Zl
fz:
	if 32768 <= uint64(fs) {
		goto fA
	}
	A0 = *(*int64)(unsafe.Add(a, uint64(d)))
	aqu = 126
	if guarded && uint64(A0+fs) >= m.MaxMem || !guarded && uint64(A0+fs)|(m.MemSize.Load()-uint64(A0+fs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A0+fs))) = uint8(aqu)
	azX = *(*int64)(unsafe.Add(a, uint64(e)))
	Zm = azX + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zm
	dM = Zm
fB:
	if ex == 3 {
		bN = dM
		goto ak
	}
	if 32768 <= uint64(dM) {
		goto fC
	}
	A1 = *(*int64)(unsafe.Add(a, uint64(d)))
	aqw = 126
	if guarded && uint64(A1+dM) >= m.MaxMem || !guarded && uint64(A1+dM)|(m.MemSize.Load()-uint64(A1+dM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A1+dM))) = uint8(aqw)
	azY = *(*int64)(unsafe.Add(a, uint64(e)))
	Zn = azY + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zn
	ft = Zn
fD:
	if 32768 <= uint64(ft) {
		goto fE
	}
	A2 = *(*int64)(unsafe.Add(a, uint64(d)))
	aqy = 126
	if guarded && uint64(A2+ft) >= m.MaxMem || !guarded && uint64(A2+ft)|(m.MemSize.Load()-uint64(A2+ft+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A2+ft))) = uint8(aqy)
	azZ = *(*int64)(unsafe.Add(a, uint64(e)))
	Zo = azZ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zo
	dN = Zo
fF:
	if ex == 5 {
		bN = dN
		goto ak
	}
	if 32768 <= uint64(dN) {
		goto fG
	}
	A3 = *(*int64)(unsafe.Add(a, uint64(d)))
	aqA = 126
	if guarded && uint64(A3+dN) >= m.MaxMem || !guarded && uint64(A3+dN)|(m.MemSize.Load()-uint64(A3+dN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A3+dN))) = uint8(aqA)
	az0 = *(*int64)(unsafe.Add(a, uint64(e)))
	Zp = az0 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zp
	fu = Zp
fH:
	if 32768 <= uint64(fu) {
		goto fI
	}
	A4 = *(*int64)(unsafe.Add(a, uint64(d)))
	aqC = 126
	if guarded && uint64(A4+fu) >= m.MaxMem || !guarded && uint64(A4+fu)|(m.MemSize.Load()-uint64(A4+fu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A4+fu))) = uint8(aqC)
	az1 = *(*int64)(unsafe.Add(a, uint64(e)))
	Zq = az1 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zq
	bN = Zq
ak:
	if 32768 <= uint64(bN) {
		goto fJ
	}
	A5 = *(*int64)(unsafe.Add(a, uint64(d)))
	aqE = 1
	if guarded && uint64(A5+bN) >= m.MaxMem || !guarded && uint64(A5+bN)|(m.MemSize.Load()-uint64(A5+bN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A5+bN))) = uint8(aqE)
	Zr = *(*int64)(unsafe.Add(a, uint64(e)))
	ki = Zr + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ki
	if 32767 <= uint64(Zr) {
		goto fK
	}
	A6 = *(*int64)(unsafe.Add(a, uint64(d)))
	aqG = 126
	if guarded && uint64(A6+ki) >= m.MaxMem || !guarded && uint64(A6+ki)|(m.MemSize.Load()-uint64(A6+ki+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A6+ki))) = uint8(aqG)
	az2 = *(*int64)(unsafe.Add(a, uint64(e)))
	Zs = az2 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zs
	dO = Zs
bo:
	if 32767 < uint64(dO) {
		Ba = dO
		goto al
	}
	aqH = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[34]))))
	Op = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[35]))))
	A7 = *(*int64)(unsafe.Add(a, uint64(d)))
	aqI = 2
	if guarded && uint64(A7+dO) >= m.MaxMem || !guarded && uint64(A7+dO)|(m.MemSize.Load()-uint64(A7+dO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A7+dO))) = uint8(aqI)
	Zt = *(*int64)(unsafe.Add(a, uint64(e)))
	kj = Zt + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kj
	if 32766 < uint64(Zt) {
		Ba = kj
		goto al
	}
	A8 = *(*int64)(unsafe.Add(a, uint64(d)))
	if Op != 0 {
		goto fL
	}
	Oq = 0
fM:
	if aqH != 0 {
		goto fN
	}
	Or = 15
fO:
	aqJ = Oq + Or
	if guarded && uint64(A8+kj) >= m.MaxMem || !guarded && uint64(A8+kj)|(m.MemSize.Load()-uint64(A8+kj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A8+kj))) = uint8(aqJ)
	Zu = *(*int64)(unsafe.Add(a, uint64(e)))
	kk = Zu + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kk
	if 32766 < uint64(Zu) {
		Ba = kk
		goto al
	}
	A9 = *(*int64)(unsafe.Add(a, uint64(d)))
	if Op != 0 {
		goto fP
	}
	Os = 1
fQ:
	if guarded && uint64(A9+kk) >= m.MaxMem || !guarded && uint64(A9+kk)|(m.MemSize.Load()-uint64(A9+kk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(A9+kk))) = uint8(Os)
	Zv = *(*int64)(unsafe.Add(a, uint64(e)))
	kl = Zv + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kl
	if uint64(Zv) < 32767 {
		goto fR
	}
	Ba = kl
al:
	aqK = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqK)
	D = Ba
d:
	Ou = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[33]))))
	aqY = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[34]))))
	if aqY != 0 {
		goto fS
	}
	if 32768 <= uint64(D) {
		goto fT
	}
	Bs = *(*int64)(unsafe.Add(a, uint64(d)))
	if Ou&1 != 0 {
		goto fU
	}
	Ox = 4
fV:
	if guarded && uint64(Bs+D) >= m.MaxMem || !guarded && uint64(Bs+D)|(m.MemSize.Load()-uint64(Bs+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bs+D))) = uint8(Ox)
	ZO = *(*int64)(unsafe.Add(a, uint64(e)))
	kB = ZO + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kB
	if 32767 <= uint64(ZO) {
		goto fW
	}
	Bt = *(*int64)(unsafe.Add(a, uint64(d)))
	aq6 = 0
	if guarded && uint64(Bt+kB) >= m.MaxMem || !guarded && uint64(Bt+kB)|(m.MemSize.Load()-uint64(Bt+kB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bt+kB))) = uint8(aq6)
	az4 = *(*int64)(unsafe.Add(a, uint64(e)))
	Km = az4 + 1
fX:
	*(*int64)(unsafe.Add(a, uint64(e))) = Km
	bb = Km
L:
	aq7 = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[35]))))
	if aq7 == 0 {
		fv = bb
		goto bp
	}
	if 32767 < uint64(bb) {
		Ko = bb
		goto bq
	}
	Bv = *(*int64)(unsafe.Add(a, uint64(d)))
	aq8 = 3
	if guarded && uint64(Bv+bb) >= m.MaxMem || !guarded && uint64(Bv+bb)|(m.MemSize.Load()-uint64(Bv+bb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bv+bb))) = uint8(aq8)
	ZP = *(*int64)(unsafe.Add(a, uint64(e)))
	kC = ZP + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kC
	if 32766 < uint64(ZP) {
		Kn = kC
		goto br
	}
	Bw = *(*int64)(unsafe.Add(a, uint64(d)))
	aq9 = 101
	if guarded && uint64(Bw+kC) >= m.MaxMem || !guarded && uint64(Bw+kC)|(m.MemSize.Load()-uint64(Bw+kC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bw+kC))) = uint8(aq9)
	ZQ = *(*int64)(unsafe.Add(a, uint64(e)))
	kD = ZQ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kD
	if 32766 < uint64(ZQ) {
		Kn = kD
		goto br
	}
	Bx = *(*int64)(unsafe.Add(a, uint64(d)))
	ara = 110
	if guarded && uint64(Bx+kD) >= m.MaxMem || !guarded && uint64(Bx+kD)|(m.MemSize.Load()-uint64(Bx+kD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bx+kD))) = uint8(ara)
	ZR = *(*int64)(unsafe.Add(a, uint64(e)))
	kE = ZR + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kE
	if uint64(ZR) < 32767 {
		goto fY
	}
	Kn = kE
br:
	m9 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m9)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m9)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m9)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m9)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m9)
	kM = Kn
z:
	arj = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(arj)
	Ko = kM
bq:
	aro = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aro)
	Z5 = Ko
fZ:
	arp = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(arp)
	Z6 = Z5
f0:
	if gi != 0 {
		goto f1
	}
	OB = 1
f2:
	aab = Z6
	OC = OB
f3:
	aru = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aru)
	bO = aab
	Gj = OC
bs:
	if gi != 0 {
		goto f4
	}
	fw = bO
f5:
	if 32767 < uint64(fw) {
		qw = fw
		goto M
	}
	BW = *(*int64)(unsafe.Add(a, uint64(d)))
	arF = 7
	if guarded && uint64(BW+fw) >= m.MaxMem || !guarded && uint64(BW+fw)|(m.MemSize.Load()-uint64(BW+fw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BW+fw))) = uint8(arF)
	aam = *(*int64)(unsafe.Add(a, uint64(e)))
	k1 = aam + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k1
	if 32766 < uint64(aam) {
		Cf = k1
		goto N
	}
	BX = *(*int64)(unsafe.Add(a, uint64(d)))
	arG = 5
	if guarded && uint64(BX+k1) >= m.MaxMem || !guarded && uint64(BX+k1)|(m.MemSize.Load()-uint64(BX+k1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BX+k1))) = uint8(arG)
	aan = *(*int64)(unsafe.Add(a, uint64(e)))
	k2 = aan + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k2
	if 32766 < uint64(aan) {
		qv = k2
		goto A
	}
	BY = *(*int64)(unsafe.Add(a, uint64(d)))
	arH = 1
	if guarded && uint64(BY+k2) >= m.MaxMem || !guarded && uint64(BY+k2)|(m.MemSize.Load()-uint64(BY+k2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BY+k2))) = uint8(arH)
	aao = *(*int64)(unsafe.Add(a, uint64(e)))
	k3 = aao + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k3
	if 32766 < uint64(aao) {
		qv = k3
		goto A
	}
	BZ = *(*int64)(unsafe.Add(a, uint64(d)))
	arI = 1
	if guarded && uint64(BZ+k3) >= m.MaxMem || !guarded && uint64(BZ+k3)|(m.MemSize.Load()-uint64(BZ+k3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BZ+k3))) = uint8(arI)
	aap = *(*int64)(unsafe.Add(a, uint64(e)))
	k4 = aap + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k4
	if 32766 < uint64(aap) {
		ld = k4
		goto t
	}
	B0 = *(*int64)(unsafe.Add(a, uint64(d)))
	arJ = 102
	if guarded && uint64(B0+k4) >= m.MaxMem || !guarded && uint64(B0+k4)|(m.MemSize.Load()-uint64(B0+k4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B0+k4))) = uint8(arJ)
	aaq = *(*int64)(unsafe.Add(a, uint64(e)))
	k5 = aaq + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k5
	if 32766 < uint64(aaq) {
		ld = k5
		goto t
	}
	B1 = *(*int64)(unsafe.Add(a, uint64(d)))
	arK = 0
	if guarded && uint64(B1+k5) >= m.MaxMem || !guarded && uint64(B1+k5)|(m.MemSize.Load()-uint64(B1+k5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B1+k5))) = uint8(arK)
	aar = *(*int64)(unsafe.Add(a, uint64(e)))
	k6 = aar + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k6
	if 32766 < uint64(aar) {
		qw = k6
		goto M
	}
	B2 = *(*int64)(unsafe.Add(a, uint64(d)))
	arL = 0
	if guarded && uint64(B2+k6) >= m.MaxMem || !guarded && uint64(B2+k6)|(m.MemSize.Load()-uint64(B2+k6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B2+k6))) = uint8(arL)
	aas = *(*int64)(unsafe.Add(a, uint64(e)))
	k7 = aas + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k7
	if 32767 <= uint64(aas) {
		qw = k7
		goto M
	}
	B3 = *(*int64)(unsafe.Add(a, uint64(d)))
	arM = 10
	if guarded && uint64(B3+k7) >= m.MaxMem || !guarded && uint64(B3+k7)|(m.MemSize.Load()-uint64(B3+k7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B3+k7))) = uint8(arM)
	aat = *(*int64)(unsafe.Add(a, uint64(e)))
	Z = aat + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Z
	if 32766 < uint64(aat) {
		goto f6
	}
	B4 = *(*int64)(unsafe.Add(a, uint64(d)))
	arN = 128
	if guarded && uint64(B4+Z) >= m.MaxMem || !guarded && uint64(B4+Z)|(m.MemSize.Load()-uint64(B4+Z+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B4+Z))) = uint8(arN)
	aau = *(*int64)(unsafe.Add(a, uint64(e)))
	k8 = aau + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k8
	if 32766 < uint64(aau) {
		aaE = k8
		aaF = Z
		goto bt
	}
	B5 = *(*int64)(unsafe.Add(a, uint64(d)))
	arO = 128
	if guarded && uint64(B5+k8) >= m.MaxMem || !guarded && uint64(B5+k8)|(m.MemSize.Load()-uint64(B5+k8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B5+k8))) = uint8(arO)
	aav = *(*int64)(unsafe.Add(a, uint64(e)))
	k9 = aav + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k9
	if 32766 < uint64(aav) {
		Cg = k9
		Ch = Z
		goto O
	}
	B6 = *(*int64)(unsafe.Add(a, uint64(d)))
	arP = 128
	if guarded && uint64(B6+k9) >= m.MaxMem || !guarded && uint64(B6+k9)|(m.MemSize.Load()-uint64(B6+k9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B6+k9))) = uint8(arP)
	aaw = *(*int64)(unsafe.Add(a, uint64(e)))
	la = aaw + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = la
	if 32766 < uint64(aaw) {
		Cg = la
		Ch = Z
		goto O
	}
	B7 = *(*int64)(unsafe.Add(a, uint64(d)))
	arQ = 128
	if guarded && uint64(B7+la) >= m.MaxMem || !guarded && uint64(B7+la)|(m.MemSize.Load()-uint64(B7+la+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B7+la))) = uint8(arQ)
	aax = *(*int64)(unsafe.Add(a, uint64(e)))
	lb = aax + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lb
	if 32766 < uint64(aax) {
		Cg = lb
		Ch = Z
		goto O
	}
	B8 = *(*int64)(unsafe.Add(a, uint64(d)))
	arR = 0
	if guarded && uint64(B8+lb) >= m.MaxMem || !guarded && uint64(B8+lb)|(m.MemSize.Load()-uint64(B8+lb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B8+lb))) = uint8(arR)
	aay = *(*int64)(unsafe.Add(a, uint64(e)))
	lc = aay + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lc
	if 32767 <= uint64(aay) {
		goto f7
	}
	B9 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(B9+lc) >= m.MaxMem || !guarded && uint64(B9+lc)|(m.MemSize.Load()-uint64(B9+lc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(B9+lc))) = uint8(Gj)
	aaz = *(*int64)(unsafe.Add(a, uint64(e)))
	bP = aaz + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = bP
	if 32767 <= uint64(aaz) {
		goto f8
	}
	Ca = *(*int64)(unsafe.Add(a, uint64(d)))
	arT = 128
	if guarded && uint64(Ca+bP) >= m.MaxMem || !guarded && uint64(Ca+bP)|(m.MemSize.Load()-uint64(Ca+bP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ca+bP))) = uint8(arT)
	aaA = *(*int64)(unsafe.Add(a, uint64(e)))
	qr = aaA + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qr
	if 32767 <= uint64(aaA) {
		goto f9
	}
	Cb = *(*int64)(unsafe.Add(a, uint64(d)))
	arU = 128
	if guarded && uint64(Cb+qr) >= m.MaxMem || !guarded && uint64(Cb+qr)|(m.MemSize.Load()-uint64(Cb+qr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cb+qr))) = uint8(arU)
	aaB = *(*int64)(unsafe.Add(a, uint64(e)))
	qs = aaB + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qs
	if 32766 < uint64(aaB) {
		goto bu
	}
	Cc = *(*int64)(unsafe.Add(a, uint64(d)))
	arV = 128
	if guarded && uint64(Cc+qs) >= m.MaxMem || !guarded && uint64(Cc+qs)|(m.MemSize.Load()-uint64(Cc+qs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cc+qs))) = uint8(arV)
	aaC = *(*int64)(unsafe.Add(a, uint64(e)))
	qt = aaC + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qt
	if 32766 < uint64(aaC) {
		goto bu
	}
	Cd = *(*int64)(unsafe.Add(a, uint64(d)))
	arW = 128
	if guarded && uint64(Cd+qt) >= m.MaxMem || !guarded && uint64(Cd+qt)|(m.MemSize.Load()-uint64(Cd+qt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cd+qt))) = uint8(arW)
	aaD = *(*int64)(unsafe.Add(a, uint64(e)))
	qu = aaD + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qu
	if uint64(aaD) < 32767 {
		goto ga
	}
bu:
	arX = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(arX)
	v = bP
	w = Z
u:
	le = *(*int64)(unsafe.Add(a, uint64(d)+8))
	if 32768 <= uint64(le) {
		goto gb
	}
	Ci = *(*int64)(unsafe.Add(a, uint64(d)))
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+int64(_consts[51]))) >= 1<<48 {
		panic(oob{})
	}
	ar3 = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[52]))))
	if ar3 != 0 {
		goto gc
	}
	OF = 1
gd:
	if guarded && uint64(Ci+le) >= m.MaxMem || !guarded && uint64(Ci+le)|(m.MemSize.Load()-uint64(Ci+le+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ci+le))) = uint8(OF)
	aaG = *(*int64)(unsafe.Add(a, uint64(d)+8))
	dP = aaG + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = dP
	qx = d + 4660
	if uint64(aaG) < 32767 {
		goto ge
	}
	aaH = dP
	lf = qx
gf:
	ar4 = 0
	if guarded && uint64(lf) >= m.MaxMem || !guarded && uint64(lf)|(m.MemSize.Load()-uint64(lf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(lf))) = uint8(ar4)
	Kq = aaH
	bk = lf
bv:
	*(*int64)(unsafe.Add(a, uint64(d)+32)) = Kq
	qC = *(*int64)(unsafe.Add(a, uint64(d)+8))
	if uint64(qC) <= 32767 {
		goto gg
	}
	asd = 0
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bk))) = uint8(asd)
gh:
	if !guarded && uint64(d)|(m.MemSize.Load()-uint64(d+int64(_consts[51]))) >= 1<<48 {
		panic(oob{})
	}
	ase = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[52]))))
	if ase != 0 {
		goto gi
	}
bw:
	asv = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if asv == 0 {
		goto gj
	}
gk:
	qM = *(*int64)(unsafe.Add(a, uint64(e)))
	if uint64(qM) <= 32767 {
		goto gl
	}
gm:
	asx = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(asx)
am:
	asC = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(asC)
gn:
	asD = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30]))) = asD + 1
	asE = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[49]))))
	if asE != 0 {
		goto gp
	}
bx:
	qS = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21])))
	if 32767 < uint64(qS) {
		goto P
	}
	CW = *(*int64)(unsafe.Add(a, uint64(d)))
	as0 = 66
	if guarded && uint64(CW+qS) >= m.MaxMem || !guarded && uint64(CW+qS)|(m.MemSize.Load()-uint64(CW+qS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CW+qS))) = uint8(as0)
	abg = *(*int64)(unsafe.Add(a, uint64(e)))
	qT = abg + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qT
	if 32766 < uint64(abg) {
		goto P
	}
	CX = *(*int64)(unsafe.Add(a, uint64(d)))
	as1 = 0
	if guarded && uint64(CX+qT) >= m.MaxMem || !guarded && uint64(CX+qT)|(m.MemSize.Load()-uint64(CX+qT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CX+qT))) = uint8(as1)
	abh = *(*int64)(unsafe.Add(a, uint64(e)))
	qU = abh + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qU
	if 32766 < uint64(abh) {
		goto P
	}
	CY = *(*int64)(unsafe.Add(a, uint64(d)))
	as2 = 15
	if guarded && uint64(CY+qU) >= m.MaxMem || !guarded && uint64(CY+qU)|(m.MemSize.Load()-uint64(CY+qU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CY+qU))) = uint8(as2)
	abi = *(*int64)(unsafe.Add(a, uint64(e)))
	qV = abi + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qV
	if 32766 < uint64(abi) {
		goto P
	}
	CZ = *(*int64)(unsafe.Add(a, uint64(d)))
	as3 = 11
	if guarded && uint64(CZ+qV) >= m.MaxMem || !guarded && uint64(CZ+qV)|(m.MemSize.Load()-uint64(CZ+qV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CZ+qV))) = uint8(as3)
	aAn = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = aAn + 1
gq:
	as5 = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30]))) = as5 - 1
	abj = j + 564
	as6 = *(*int32)(unsafe.Add(a, uint64(abj)))
	*(*int32)(unsafe.Add(a, uint64(j+576))) = as6
	*(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[54]))) = j + 556
	aAo = *(*int64)(unsafe.Add(a, uint64(j)+556))
	*(*int64)(unsafe.Add(a, uint64(j)+568)) = aAo
	m.StepsLeft = f - 1
	Fn17779(m, d, j+568)
	a = m.M
	f = m.StepsLeft
	qW = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21])))
	if 32767 < uint64(qW) {
		goto by
	}
	C0 = *(*int64)(unsafe.Add(a, uint64(d)))
	as7 = 2
	if guarded && uint64(C0+qW) >= m.MaxMem || !guarded && uint64(C0+qW)|(m.MemSize.Load()-uint64(C0+qW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C0+qW))) = uint8(as7)
	abk = *(*int64)(unsafe.Add(a, uint64(e)))
	qX = abk + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qX
	if 32766 < uint64(abk) {
		goto by
	}
	C1 = *(*int64)(unsafe.Add(a, uint64(d)))
	as8 = 64
	if guarded && uint64(C1+qX) >= m.MaxMem || !guarded && uint64(C1+qX)|(m.MemSize.Load()-uint64(C1+qX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(C1+qX))) = uint8(as8)
	aAp = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = aAp + 1
gr:
	ata = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30]))) = ata + 1
	if m4 != 0 {
		goto gs
	}
	if ce != 0 {
		goto gt
	}
gu:
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+8)) >= 1<<48 {
		panic(oob{})
	}
	aAC = *(*int64)(unsafe.Add(a, uint64(aP)))
	if guarded {
		if uint64(au)+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	KQ = 0
	Df = aAC
	bQ = au
gv:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(bQ+8)|(m.MemSize.Load()-uint64(bQ+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aAD = *(*int64)(unsafe.Add(a, uint64(bQ+8)))
	*(*int64)(unsafe.Add(a, uint64(j+592))) = aAD
	if guarded && uint64(bQ) >= m.MaxMem || !guarded && uint64(bQ)|(m.MemSize.Load()-uint64(bQ+8)) >= 1<<48 {
		panic(oob{})
	}
	aAE = *(*int64)(unsafe.Add(a, uint64(bQ)))
	*(*int64)(unsafe.Add(a, uint64(j)+584)) = aAE
	m.StepsLeft = f - 1
	Fn17781(m, d, j+584, KQ, Df, aP, ce)
	a = m.M
	f = m.StepsLeft
	aAF = int64(*(*uint8)(unsafe.Add(a, uint64(j)+588)))
	abV = Df + aAF
	if Df < -9223372032559808512 {
		goto gw
	}
	KR = abV
gx:
	abW = KQ + 1
	if aO != abW {
		KQ = abW
		Df = KR
		bQ = bQ + 16
		goto gv
	}
	if F8 != 0 {
		goto gy
	}
	m.StepsLeft = f - 1
	Fn17782(m, d, KR, aO)
	a = m.M
	f = m.StepsLeft
	lz = *(*int64)(unsafe.Add(a, uint64(e)))
	if uint64(lz) <= 32767 {
		goto gz
	}
	atF = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(atF)
	q9 = lz
gA:
	atG = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30])))
	tc = atG - 1
	if 128 <= uint32(tc) {
		goto gB
	}
	fB = q9
	Pc = tc
gC:
	if 32767 < uint64(fB) {
		KV = fB
		goto bz
	}
	Di = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(Di+fB) >= m.MaxMem || !guarded && uint64(Di+fB)|(m.MemSize.Load()-uint64(Di+fB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Di+fB))) = uint8(Pc)
	aAI = *(*int64)(unsafe.Add(a, uint64(e)))
	KU = aAI + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = KU
	if ce == 0 {
		bR = KU
		ez = ev
		goto Q
	}
	dT = KU
bA:
	if uint64(dT) <= 32767 {
		goto gD
	}
	atK = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(atK)
	ab2 = dT
gE:
	atL = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30]))) = atL - 1
	bR = ab2
	ez = ev
Q:
	if uint64(bR) <= 32767 {
		goto gF
	}
	avB = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(avB)
gG:
	avC = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30]))) = avC - 1
	avD = *(*int32)(unsafe.Add(a, uint64(abj)))
	*(*int32)(unsafe.Add(a, uint64(j+608))) = avD
	aBl = *(*int64)(unsafe.Add(a, uint64(j)+556))
	*(*int64)(unsafe.Add(a, uint64(j)+600)) = aBl
	m.StepsLeft = f - 1
	Fn17787(m, d, j+600)
	a = m.M
	f = m.StepsLeft
	mk = *(*int64)(unsafe.Add(a, uint64(d)+8))
	if 32767 < uint64(mk) {
		adb = mk
		goto bB
	}
	Ej = *(*int64)(unsafe.Add(a, uint64(d)))
	avE = 32
	if guarded && uint64(Ej+mk) >= m.MaxMem || !guarded && uint64(Ej+mk)|(m.MemSize.Load()-uint64(Ej+mk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ej+mk))) = uint8(avE)
	ac9 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ml = ac9 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ml
	if 32766 < uint64(ac9) {
		adb = ml
		goto bB
	}
	Ek = *(*int64)(unsafe.Add(a, uint64(d)))
	avF = 0
	if guarded && uint64(Ek+ml) >= m.MaxMem || !guarded && uint64(Ek+ml)|(m.MemSize.Load()-uint64(Ek+ml+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ek+ml))) = uint8(avF)
	aBm = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ada = aBm + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ada
	eh = ada
gH:
	avH = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[55]))))
	if avH == 0 {
		ei = eh
		goto bC
	}
	if uint64(eh) <= 32767 {
		goto gI
	}
	avJ = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(avJ)
	ei = eh
bC:
	avK = *(*int32)(unsafe.Add(a, uint64(d)+uint64(_consts[57])))
	if uint32(avK) < 4 {
		goto gJ
	}
gK:
	if 32767 < uint64(ei) {
		adf = ei
		goto bD
	}
	Em = *(*int64)(unsafe.Add(a, uint64(d)))
	avL = 32
	if guarded && uint64(Em+ei) >= m.MaxMem || !guarded && uint64(Em+ei)|(m.MemSize.Load()-uint64(Em+ei+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Em+ei))) = uint8(avL)
	add = *(*int64)(unsafe.Add(a, uint64(d)+8))
	mm = add + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = mm
	if 32766 < uint64(add) {
		adf = mm
		goto bD
	}
	En = *(*int64)(unsafe.Add(a, uint64(d)))
	avM = 4
	if guarded && uint64(En+mm) >= m.MaxMem || !guarded && uint64(En+mm)|(m.MemSize.Load()-uint64(En+mm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(En+mm))) = uint8(avM)
	aBo = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ade = aBo + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ade
	fT = ade
gL:
	avO = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[58]))))
	if avO == 0 {
		mt = fT
		goto bE
	}
	if 32768 <= uint64(fT) {
		goto gM
	}
	Eo = *(*int64)(unsafe.Add(a, uint64(d)))
	avP = 66
	if guarded && uint64(Eo+fT) >= m.MaxMem || !guarded && uint64(Eo+fT)|(m.MemSize.Load()-uint64(Eo+fT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eo+fT))) = uint8(avP)
	adg = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rj = adg + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rj
	mn = d + 4660
	if uint64(adg) < 32767 {
		goto gN
	}
	mo = mn
gO:
	avQ = 0
	if guarded && uint64(mo) >= m.MaxMem || !guarded && uint64(mo)|(m.MemSize.Load()-uint64(mo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(mo))) = uint8(avQ)
	mp = mo
gP:
	avS = 0
	if guarded && uint64(mp) >= m.MaxMem || !guarded && uint64(mp)|(m.MemSize.Load()-uint64(mp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(mp))) = uint8(avS)
	mq = mp
gQ:
	avU = 0
	if guarded && uint64(mq) >= m.MaxMem || !guarded && uint64(mq)|(m.MemSize.Load()-uint64(mq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(mq))) = uint8(avU)
	mr = mq
gR:
	avW = 0
	if guarded && uint64(mr) >= m.MaxMem || !guarded && uint64(mr)|(m.MemSize.Load()-uint64(mr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(mr))) = uint8(avW)
	ms = mr
gS:
	av0 = 0
	if guarded && uint64(ms) >= m.MaxMem || !guarded && uint64(ms)|(m.MemSize.Load()-uint64(ms+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ms))) = uint8(av0)
	rp = ms
gT:
	av1 = 0
	if guarded && uint64(rp) >= m.MaxMem || !guarded && uint64(rp)|(m.MemSize.Load()-uint64(rp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(rp))) = uint8(av1)
R:
	av6 = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(av6)
gU:
	if m4 != 0 {
		goto gV
	}
	awr = 1
	*(*uint8)(unsafe.Add(a, uint64(j)+624)) = uint8(awr)
	if guarded && uint64(aP) >= m.MaxMem || !guarded && uint64(aP)|(m.MemSize.Load()-uint64(aP+40)) >= 1<<48 {
		panic(oob{})
	}
	aBu = int64(*(*uint16)(unsafe.Add(a, uint64(aP)+38)))
	*(*int64)(unsafe.Add(a, uint64(j)+616)) = aBu
	adB = j + 616
gW:
	m.StepsLeft = f - 1
	Fn17790(m, d, adB, F9)
	a = m.M
	f = m.StepsLeft
	aws = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if uint32(aws) < 3 {
		goto gX
	}
gY:
	mw = *(*int64)(unsafe.Add(a, uint64(e)))
	if 32767 < uint64(mw) {
		rA = mw
		goto B
	}
	EL = *(*int64)(unsafe.Add(a, uint64(d)))
	awt = 32
	if guarded && uint64(EL+mw) >= m.MaxMem || !guarded && uint64(EL+mw)|(m.MemSize.Load()-uint64(EL+mw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EL+mw))) = uint8(awt)
	adC = *(*int64)(unsafe.Add(a, uint64(e)))
	mx = adC + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = mx
	if 32767 <= uint64(adC) {
		rA = mx
		goto B
	}
	EM = *(*int64)(unsafe.Add(a, uint64(d)))
	awu = 3
	if guarded && uint64(EM+mx) >= m.MaxMem || !guarded && uint64(EM+mx)|(m.MemSize.Load()-uint64(EM+mx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EM+mx))) = uint8(awu)
	adD = *(*int64)(unsafe.Add(a, uint64(e)))
	my = adD + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = my
	if 32766 < uint64(adD) {
		rA = my
		goto B
	}
	EN = *(*int64)(unsafe.Add(a, uint64(d)))
	awv = 66
	if guarded && uint64(EN+my) >= m.MaxMem || !guarded && uint64(EN+my)|(m.MemSize.Load()-uint64(EN+my+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EN+my))) = uint8(awv)
	adE = *(*int64)(unsafe.Add(a, uint64(e)))
	mz = adE + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = mz
	if 32766 < uint64(adE) {
		rA = mz
		goto B
	}
	EO = *(*int64)(unsafe.Add(a, uint64(d)))
	aww = 8
	if guarded && uint64(EO+mz) >= m.MaxMem || !guarded && uint64(EO+mz)|(m.MemSize.Load()-uint64(EO+mz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EO+mz))) = uint8(aww)
	adF = *(*int64)(unsafe.Add(a, uint64(e)))
	mA = adF + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = mA
	if 32766 < uint64(adF) {
		rA = mA
		goto B
	}
	EP = *(*int64)(unsafe.Add(a, uint64(d)))
	awx = 134
	if guarded && uint64(EP+mA) >= m.MaxMem || !guarded && uint64(EP+mA)|(m.MemSize.Load()-uint64(EP+mA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EP+mA))) = uint8(awx)
	aBv = *(*int64)(unsafe.Add(a, uint64(e)))
	adG = aBv + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = adG
	mB = adG
gZ:
	awz = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if uint32(awz) < 5 {
		goto g0
	}
g1:
	if 32767 < uint64(mB) {
		goto an
	}
	EQ = *(*int64)(unsafe.Add(a, uint64(d)))
	awA = 32
	if guarded && uint64(EQ+mB) >= m.MaxMem || !guarded && uint64(EQ+mB)|(m.MemSize.Load()-uint64(EQ+mB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EQ+mB))) = uint8(awA)
	adH = *(*int64)(unsafe.Add(a, uint64(e)))
	rB = adH + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = rB
	if 32767 <= uint64(adH) {
		goto an
	}
	ER = *(*int64)(unsafe.Add(a, uint64(d)))
	awB = 5
	if guarded && uint64(ER+rB) >= m.MaxMem || !guarded && uint64(ER+rB)|(m.MemSize.Load()-uint64(ER+rB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ER+rB))) = uint8(awB)
	adI = *(*int64)(unsafe.Add(a, uint64(e)))
	rC = adI + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = rC
	if 32766 < uint64(adI) {
		goto an
	}
	ES = *(*int64)(unsafe.Add(a, uint64(d)))
	awC = 132
	if guarded && uint64(ES+rC) >= m.MaxMem || !guarded && uint64(ES+rC)|(m.MemSize.Load()-uint64(ES+rC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ES+rC))) = uint8(awC)
	adJ = *(*int64)(unsafe.Add(a, uint64(e)))
	rD = adJ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = rD
	if uint64(adJ) < 32767 {
		goto g2
	}
an:
	awD = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(awD)
bF:
	awL = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))))
	if awL != 0 {
		goto g3
	}
g4:
	m.StepsLeft = f - 1
	Fn17792(m, d)
	a = m.M
	f = m.StepsLeft
	awV = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))))
	if awV == 0 {
		G = g
		bc = p9
		rE = qa
		gn = m2
		gp = m3
		mC = qb
		rF = e
		rG = d
		bd = j
		bS = qc
		rH = R
		mD = aO
		rI = o
		bT = qd
		rJ = av
		rK = bG
		rL = X
		rM = qe
		rN = qf
		rO = aj
		rP = jV
		rQ = qg
		rR = aw
		rS = ax
		rT = ay
		rU = az
		rV = aA
		rW = aB
		rX = aC
		rY = aQ
		rZ = aR
		r0 = aS
		r1 = aT
		r2 = aD
		r3 = aU
		r4 = aV
		r5 = aW
		r6 = aE
		r7 = aX
		r8 = aY
		r9 = aZ
		bU = qh
		bV = qi
		bW = qj
		bX = qk
		bY = ql
		bZ = qm
		b0 = qn
		sa = fq
		sb = qo
		sc = jW
		sd = qp
		se = bH
		sf = bI
		sg = bJ
		sh = bK
		si = bL
		b1 = Au
		b2 = Av
		b3 = Aw
		b4 = Ax
		b5 = Ay
		b6 = Az
		b7 = AA
		nf = ez
		ng = ge
		nh = gf
		ni = gg
		goto ag
	}
	Fe = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22])))
	aBA = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21])))
	ne = base.I32_wrap_i64(aBA-w) - 5
	tz = 128
	awW = ne | tz
	if guarded && uint64(Fe+w) >= m.MaxMem || !guarded && uint64(Fe+w)|(m.MemSize.Load()-uint64(Fe+w+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fe+w))) = uint8(awW)
	Ff = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22])))
	awX = int32(uint32(ne)>>7) | tz
	if guarded && uint64(Ff+w+1) >= m.MaxMem || !guarded && uint64(Ff+w+1)|(m.MemSize.Load()-uint64(Ff+w+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ff+w+1))) = uint8(awX)
	Fg = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22])))
	awY = int32(uint32(ne)>>14) | tz
	if guarded && uint64(Fg+w+2) >= m.MaxMem || !guarded && uint64(Fg+w+2)|(m.MemSize.Load()-uint64(Fg+w+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fg+w+2))) = uint8(awY)
	Fh = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22])))
	awZ = int32(uint32(ne)>>21) | tz
	if guarded && uint64(Fh+w+3) >= m.MaxMem || !guarded && uint64(Fh+w+3)|(m.MemSize.Load()-uint64(Fh+w+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fh+w+3))) = uint8(awZ)
	Fi = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22])))
	aw0 = int32(uint32(ne) >> 28)
	if guarded && uint64(Fi+w+4) >= m.MaxMem || !guarded && uint64(Fi+w+4)|(m.MemSize.Load()-uint64(Fi+w+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fi+w+4))) = uint8(aw0)
	aw1 = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))))
	if aw1 == 0 {
		G = g
		bc = p9
		rE = qa
		gn = m2
		gp = m3
		mC = qb
		rF = e
		rG = d
		bd = j
		bS = qc
		rH = R
		mD = aO
		rI = o
		bT = qd
		rJ = av
		rK = bG
		rL = X
		rM = qe
		rN = qf
		rO = aj
		rP = jV
		rQ = qg
		rR = aw
		rS = ax
		rT = ay
		rU = az
		rV = aA
		rW = aB
		rX = aC
		rY = aQ
		rZ = aR
		r0 = aS
		r1 = aT
		r2 = aD
		r3 = aU
		r4 = aV
		r5 = aW
		r6 = aE
		r7 = aX
		r8 = aY
		r9 = aZ
		bU = qh
		bV = qi
		bW = qj
		bX = qk
		bY = ql
		bZ = qm
		b0 = qn
		sa = fq
		sb = qo
		sc = jW
		sd = qp
		se = bH
		sf = bI
		sg = bJ
		sh = bK
		si = bL
		b1 = Au
		b2 = Av
		b3 = Aw
		b4 = Ax
		b5 = Ay
		b6 = Az
		b7 = AA
		nf = ez
		ng = ge
		nh = gf
		ni = gg
		goto ag
	}
	p = g
	Y = p9
	Lf = qa
	GJ = m2
	tA = m3
	adM = qb
	sk = e
	adN = e
	adO = d
	be = j
	u = qc
	ag = R
	adP = aO
	adQ = o
	am = qd
	adR = av
	Lg = bG
	adS = X
	U = qe
	sl = qf
	adT = aj
	Fj = jV
	Fk = qg
	adU = aw
	adV = ax
	adW = ay
	adX = az
	adY = aA
	adZ = aB
	ad0 = aC
	ad1 = aQ
	ad2 = aR
	ad3 = aS
	ad4 = aT
	ad5 = aD
	ad6 = aU
	ad7 = aV
	ad8 = aW
	ad9 = aE
	aea = aX
	aeb = aY
	aec = aZ
	sm = qh
	sn = qi
	so = qj
	sp = qk
	sq = ql
	sr = qm
	ss = qn
	aed = fq
	Fl = qo
	aee = jW
	Lh = qp
	aef = bH
	aeg = bI
	aeh = bJ
	aei = bK
	aej = bL
	PZ = ez
	gq = F7
	P0 = ge
	P1 = gf
	P2 = gg
	goto d1
dB:
	sJ = 0
	Me = base.B2i32(bz == eB)
	if Me == sJ {
		mR = sJ
		goto ao
	}
	dn = dm + bz<<4
	if guarded && uint64(dn-16) >= m.MaxMem || !guarded && uint64(dn-16)|(m.MemSize.Load()-uint64(dn-16+1)) >= 1<<48 {
		panic(oob{})
	}
	RJ = int64(*(*uint8)(unsafe.Add(a, uint64(dn-16))))
	if 38 < uint64(RJ) {
		mR = sJ
		goto ao
	}
	if int64(1)<<(uint(RJ)%64)&278367567872 == 0 {
		mR = sJ
		goto ao
	}
	if guarded && uint64(dn-8) >= m.MaxMem || !guarded && uint64(dn-8)|(m.MemSize.Load()-uint64(dn-8+8)) >= 1<<48 {
		panic(oob{})
	}
	RK = *(*int64)(unsafe.Add(a, uint64(dn-8)))
	RL = *(*int64)(unsafe.Add(a, uint64(ah)))
	if RL < -9223372032559808512 {
		goto g5
	}
	RM = RK
g6:
	mR = base.B2i32(RM == RL)
ao:
	g = k
	p9 = bx
	qa = cj
	m2 = b9
	m3 = bf
	qb = ck
	e = cl
	au = dm
	d = cm
	j = i
	qc = cn
	R = t
	aO = eB
	o = co
	qd = a5
	aP = ah
	av = cp
	bG = a6
	X = cq
	qe = cr
	qf = cs
	aj = ct
	jV = cu
	At = gy
	qg = cv
	aw = cw
	ax = cx
	ay = cy
	az = cz
	aA = cA
	aB = cB
	aC = cC
	aQ = cD
	aR = cE
	aS = cF
	aT = cG
	aD = cH
	aU = cI
	aV = cJ
	aW = cK
	aE = cL
	aX = cM
	aY = cN
	aZ = cO
	qh = cP
	qi = cQ
	qj = cR
	qk = cS
	ql = cT
	qm = cU
	qn = cV
	fq = cW
	qo = cX
	jW = cY
	qp = cZ
	bH = c0
	bI = c1
	bJ = c2
	bK = c3
	bL = c4
	Au = c5
	Av = c6
	Aw = c7
	Ax = c8
	Ay = c9
	Az = da
	AA = db
	ce = mR
	F7 = bg
	m4 = f2
	F8 = Me
	ge = ca
	gf = cb
	gg = cc
	F9 = (mR | bg ^ -1) & base.B2i32(1 < uint32(FB))
	goto ah
g5:
	RM = RK&4294967295 | int64(-9223372036854775807-1)
	goto g6
dC:
	Mg = Mf
	goto dD
g7:
	if guarded && uint64(fp) >= m.MaxMem || !guarded && uint64(fp)|(m.MemSize.Load()-uint64(fp+88)) >= 1<<48 {
		panic(oob{})
	}
	azQ = *(*int64)(unsafe.Add(a, uint64(fp)+80))
	g = Ji
	p9 = Jj
	qa = Jk
	m2 = F0
	m3 = F1
	qb = Jl
	e = Jm
	au = Jn
	d = Jo
	j = fp
	qc = Jp
	R = Jq
	aO = As
	o = Jr
	qd = Js
	aP = Jt
	av = Ju
	bG = Jv
	X = Jw
	qe = Jx
	qf = Jy
	aj = Jz
	jV = JA
	At = JB
	qg = JC
	aw = JD
	ax = JE
	ay = JF
	az = JG
	aA = JH
	aB = JI
	aC = JJ
	aQ = JK
	aR = JL
	aS = JM
	aT = JN
	aD = JO
	aU = JP
	aV = JQ
	aW = JR
	aE = JS
	aX = JT
	aY = JU
	aZ = JV
	qh = JW
	qi = JX
	qj = JY
	qk = JZ
	ql = J0
	qm = J1
	qn = J2
	fq = J3
	qo = J4
	jW = J5
	qp = J6
	bH = J7
	bI = J8
	bJ = J9
	bK = Ka
	bL = Kb
	Au = Kc
	Av = Kd
	Aw = Ke
	Ax = Kf
	Ay = Kg
	Az = Kh
	AA = Ki
	ce = F6
	F7 = s4
	m4 = F2
	F8 = N2
	ge = F3
	gf = F4
	gg = F5
	F9 = base.B2i32(uint64(azQ) < uint64(YU))
	goto ah
d0:
	if N1 != 8 {
		f1 = jT
		GN = gd
		Ls = aN
		mI = jU
		goto ad
	}
	G = jT
	bc = pj
	rE = pk
	gn = mY
	gp = gd
	mC = pl
	rF = pm
	rG = pn
	bd = aN
	bS = po
	rH = pp
	mD = pq
	rI = pr
	bT = jU
	rJ = ps
	rK = pt
	rL = pu
	rM = pv
	rN = pw
	rO = px
	rP = py
	rQ = pz
	rR = pA
	rS = pB
	rT = pC
	rU = pD
	rV = pE
	rW = pF
	rX = pG
	rY = pH
	rZ = pI
	r0 = pJ
	r1 = pK
	r2 = pL
	r3 = pM
	r4 = pN
	r5 = pO
	r6 = pP
	r7 = pQ
	r8 = pR
	r9 = pS
	bU = pT
	bV = pU
	bW = pV
	bX = pW
	bY = pX
	bZ = pY
	b0 = pZ
	sa = p0
	sb = p1
	sc = p2
	sd = p3
	se = p4
	sf = p5
	sg = p6
	sh = p7
	si = p8
	b1 = Al
	b2 = Am
	b3 = An
	b4 = Ao
	b5 = Ap
	b6 = Aq
	b7 = Ar
	nf = s2
	ng = mZ
	nh = m0
	ni = m1
	goto ag
a5:
	N2 = base.B2i32(YV == As)
	F6 = 0
	if s4&1 == F6 {
		goto g7
	}
	g = Ji
	p9 = Jj
	qa = Jk
	m2 = F0
	m3 = F1
	qb = Jl
	e = Jm
	au = Jn
	d = Jo
	j = fp
	qc = Jp
	R = Jq
	aO = As
	o = Jr
	qd = Js
	aP = Jt
	av = Ju
	bG = Jv
	X = Jw
	qe = Jx
	qf = Jy
	aj = Jz
	jV = JA
	At = JB
	qg = JC
	aw = JD
	ax = JE
	ay = JF
	az = JG
	aA = JH
	aB = JI
	aC = JJ
	aQ = JK
	aR = JL
	aS = JM
	aT = JN
	aD = JO
	aU = JP
	aV = JQ
	aW = JR
	aE = JS
	aX = JT
	aY = JU
	aZ = JV
	qh = JW
	qi = JX
	qj = JY
	qk = JZ
	ql = J0
	qm = J1
	qn = J2
	fq = J3
	qo = J4
	jW = J5
	qp = J6
	bH = J7
	bI = J8
	bJ = J9
	bK = Ka
	bL = Kb
	Au = Kc
	Av = Kd
	Aw = Ke
	Ax = Kf
	Ay = Kg
	Az = Kh
	AA = Ki
	ce = F6
	F7 = s4
	m4 = F2
	F8 = N2
	ge = F3
	gf = F4
	gg = F5
	F9 = 0
	goto ah
a6:
	t8 = 0
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[54]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21]))) = t8
	*(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[22]))) = k + 9386592
	if !guarded && uint64(k+9419520)|(m.MemSize.Load()-uint64(k+9419520+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k+9419520))) = t8
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[23]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[24]))) = W
	aG = 1
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+181)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+180)) = uint8(aG)
	FI = 0
	*(*uint8)(unsafe.Add(a, uint64(q)+166)) = uint8(FI)
	afp = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[25]))))
	afq = afp & aG
	*(*uint8)(unsafe.Add(a, uint64(q)+164)) = uint8(afq)
	f9 = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[26])))
	afr = int32(uint32(f9)>>(uint(aG)%32)) & aG
	*(*uint8)(unsafe.Add(a, uint64(q)+178)) = uint8(afr)
	afs = int32(uint32(f9)>>3) & aG
	*(*uint8)(unsafe.Add(a, uint64(q)+176)) = uint8(afs)
	aft = int32(uint32(f9)>>4) & aG
	*(*uint8)(unsafe.Add(a, uint64(q)+174)) = uint8(aft)
	afu = int32(uint32(f9)>>5) & aG
	*(*uint8)(unsafe.Add(a, uint64(q)+168)) = uint8(afu)
	afv = int32(uint32(f9)>>10) & aG
	*(*uint8)(unsafe.Add(a, uint64(q)+167)) = uint8(afv)
	afw = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[27])))
	base.MemoryCopy64(m, k+9419536, int64(1046392), int64(4616))
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[28]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[29]))) = afw
	*(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[30]))) = t8
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[31]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[32]))) = uint8(FI)
	afx = int32(*(*uint8)(unsafe.Add(a, uint64(q)+180)))
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[28]))) = uint8(afx)
	afy = int32(*(*uint8)(unsafe.Add(a, uint64(q)+178)))
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[33]))) = uint8(afy)
	afz = int32(*(*uint8)(unsafe.Add(a, uint64(q)+176)))
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[34]))) = uint8(afz)
	afA = int32(*(*uint8)(unsafe.Add(a, uint64(q)+174)))
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[35]))) = uint8(afA)
	afB = int32(*(*uint8)(unsafe.Add(a, uint64(q)+168)))
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[36]))) = uint8(afB)
	afC = int32(*(*uint8)(unsafe.Add(a, uint64(q)+167)))
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[37]))) = uint8(afC)
	afD = int32(*(*uint8)(unsafe.Add(a, uint64(q)+166)))
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[41]))) = uint8(afD)
	afE = int32(*(*uint8)(unsafe.Add(a, uint64(q)+164)))
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+int64(_consts[40]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[39]))) = uint8(afE)
	*(*int32)(unsafe.Add(a, uint64(q+96))) = FI
	afF = int32(uint32(f9)>>7) & aG
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[38]))) = uint8(afF)
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[31]))) = uint8(aG)
	*(*int64)(unsafe.Add(a, uint64(q)+88)) = t8
	m.StepsLeft = f - 1
	Fn17776(m, k, W, q+88)
	a = m.M
	f = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[59]))) = f8&255 + aG
	*(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21]))) = 3
	afG = 115
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[60]))) = uint8(afG)
	afH = 24832
	*(*uint16)(unsafe.Add(a, uint64(k)+uint64(_consts[61]))) = uint16(afH)
	FJ = int32(*(*uint8)(unsafe.Add(a, uint64(q)+98)))
	afI = FJ & aG
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[50]))) = uint8(afI)
	t9 = *(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[22])))
	afJ = 109
	if guarded && uint64(t9) >= m.MaxMem || !guarded && uint64(t9)|(m.MemSize.Load()-uint64(t9+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t9)+3)) = uint8(afJ)
	Si = *(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21])))
	gD = Si + 1
	*(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21]))) = gD
	h = k + 9424164
	c = k + 9419512
	b = k + 9419504
	if 32767 <= uint64(Si) {
		goto g8
	}
	ua = *(*int64)(unsafe.Add(a, uint64(b)))
	afL = 1
	if guarded && uint64(ua+gD) >= m.MaxMem || !guarded && uint64(ua+gD)|(m.MemSize.Load()-uint64(ua+gD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ua+gD))) = uint8(afL)
	Sj = *(*int64)(unsafe.Add(a, uint64(c)))
	gE = Sj + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gE
	if 32766 < uint64(Sj) {
		Hi = gE
		goto bG
	}
	ub = *(*int64)(unsafe.Add(a, uint64(b)))
	afM = 0
	if guarded && uint64(ub+gE) >= m.MaxMem || !guarded && uint64(ub+gE)|(m.MemSize.Load()-uint64(ub+gE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ub+gE))) = uint8(afM)
	Sk = *(*int64)(unsafe.Add(a, uint64(c)))
	gF = Sk + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gF
	if uint64(Sk) < 32767 {
		goto g9
	}
	Hi = gF
bG:
	afN = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(afN)
	Sm = Hi
ha:
	afP = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[28]))) = uint8(afP)
	afQ = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[50]))))
	if afQ != 0 {
		goto hb
	}
	Mt = 3
hc:
	So = Sm
	Mu = Mt
hd:
	afT = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(afT)
	dp = So
	sL = Mu
bH:
	if uint64(dp) <= 32767 {
		goto he
	}
	agj = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agj)
	eG = dp
hf:
	if 32768 <= uint64(eG) {
		goto hg
	}
	us = *(*int64)(unsafe.Add(a, uint64(b)))
	agl = 126
	if guarded && uint64(us+eG) >= m.MaxMem || !guarded && uint64(us+eG)|(m.MemSize.Load()-uint64(us+eG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(us+eG))) = uint8(agl)
	axV = *(*int64)(unsafe.Add(a, uint64(c)))
	SO = axV + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = SO
	eH = SO
hh:
	if 32768 <= uint64(eH) {
		goto hi
	}
	ut = *(*int64)(unsafe.Add(a, uint64(b)))
	agn = 126
	if guarded && uint64(ut+eH) >= m.MaxMem || !guarded && uint64(ut+eH)|(m.MemSize.Load()-uint64(ut+eH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ut+eH))) = uint8(agn)
	axW = *(*int64)(unsafe.Add(a, uint64(c)))
	SP = axW + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = SP
	dq = SP
hj:
	if sL == 3 {
		bB = dq
		goto ap
	}
	if 32768 <= uint64(dq) {
		goto hk
	}
	uu = *(*int64)(unsafe.Add(a, uint64(b)))
	agp = 126
	if guarded && uint64(uu+dq) >= m.MaxMem || !guarded && uint64(uu+dq)|(m.MemSize.Load()-uint64(uu+dq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uu+dq))) = uint8(agp)
	axX = *(*int64)(unsafe.Add(a, uint64(c)))
	SQ = axX + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = SQ
	eI = SQ
hl:
	if 32768 <= uint64(eI) {
		goto hm
	}
	uv = *(*int64)(unsafe.Add(a, uint64(b)))
	agr = 126
	if guarded && uint64(uv+eI) >= m.MaxMem || !guarded && uint64(uv+eI)|(m.MemSize.Load()-uint64(uv+eI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uv+eI))) = uint8(agr)
	axY = *(*int64)(unsafe.Add(a, uint64(c)))
	SR = axY + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = SR
	dr = SR
hn:
	if sL == 5 {
		bB = dr
		goto ap
	}
	if 32768 <= uint64(dr) {
		goto ho
	}
	uw = *(*int64)(unsafe.Add(a, uint64(b)))
	agt = 126
	if guarded && uint64(uw+dr) >= m.MaxMem || !guarded && uint64(uw+dr)|(m.MemSize.Load()-uint64(uw+dr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uw+dr))) = uint8(agt)
	axZ = *(*int64)(unsafe.Add(a, uint64(c)))
	SS = axZ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = SS
	eJ = SS
hp:
	if 32768 <= uint64(eJ) {
		goto hq
	}
	ux = *(*int64)(unsafe.Add(a, uint64(b)))
	agv = 126
	if guarded && uint64(ux+eJ) >= m.MaxMem || !guarded && uint64(ux+eJ)|(m.MemSize.Load()-uint64(ux+eJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ux+eJ))) = uint8(agv)
	ax0 = *(*int64)(unsafe.Add(a, uint64(c)))
	ST = ax0 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ST
	bB = ST
ap:
	if 32768 <= uint64(bB) {
		goto hr
	}
	uy = *(*int64)(unsafe.Add(a, uint64(b)))
	agx = 1
	if guarded && uint64(uy+bB) >= m.MaxMem || !guarded && uint64(uy+bB)|(m.MemSize.Load()-uint64(uy+bB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uy+bB))) = uint8(agx)
	SU = *(*int64)(unsafe.Add(a, uint64(c)))
	gU = SU + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gU
	if 32767 <= uint64(SU) {
		goto hs
	}
	uz = *(*int64)(unsafe.Add(a, uint64(b)))
	agz = 126
	if guarded && uint64(uz+gU) >= m.MaxMem || !guarded && uint64(uz+gU)|(m.MemSize.Load()-uint64(uz+gU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uz+gU))) = uint8(agz)
	ax1 = *(*int64)(unsafe.Add(a, uint64(c)))
	SV = ax1 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = SV
	ds = SV
bI:
	if 32767 < uint64(ds) {
		Hj = ds
		goto bJ
	}
	agA = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[34]))))
	Mv = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[35]))))
	uA = *(*int64)(unsafe.Add(a, uint64(b)))
	agB = 2
	if guarded && uint64(uA+ds) >= m.MaxMem || !guarded && uint64(uA+ds)|(m.MemSize.Load()-uint64(uA+ds+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uA+ds))) = uint8(agB)
	SW = *(*int64)(unsafe.Add(a, uint64(c)))
	gV = SW + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gV
	if 32767 <= uint64(SW) {
		goto ht
	}
	uB = *(*int64)(unsafe.Add(a, uint64(b)))
	if Mv != 0 {
		goto hu
	}
	Mx = 0
hv:
	if agA != 0 {
		goto hw
	}
	My = 15
hx:
	agC = Mx + My
	if guarded && uint64(uB+gV) >= m.MaxMem || !guarded && uint64(uB+gV)|(m.MemSize.Load()-uint64(uB+gV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uB+gV))) = uint8(agC)
	SX = *(*int64)(unsafe.Add(a, uint64(c)))
	gW = SX + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gW
	if 32766 < uint64(SX) {
		Hj = gW
		goto bJ
	}
	uC = *(*int64)(unsafe.Add(a, uint64(b)))
	if Mv != 0 {
		goto hy
	}
	Mz = 1
hz:
	if guarded && uint64(uC+gW) >= m.MaxMem || !guarded && uint64(uC+gW)|(m.MemSize.Load()-uint64(uC+gW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uC+gW))) = uint8(Mz)
	SY = *(*int64)(unsafe.Add(a, uint64(c)))
	gX = SY + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gX
	if uint64(SY) < 32767 {
		goto hA
	}
	Hj = gX
bJ:
	agD = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agD)
	ae = Hj
aq:
	MA = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[33]))))
	agZ = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[34]))))
	if agZ != 0 {
		goto hB
	}
	if 32768 <= uint64(ae) {
		goto hC
	}
	uT = *(*int64)(unsafe.Add(a, uint64(b)))
	if MA&1 != 0 {
		goto hD
	}
	MD = 4
hE:
	if guarded && uint64(uT+ae) >= m.MaxMem || !guarded && uint64(uT+ae)|(m.MemSize.Load()-uint64(uT+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uT+ae))) = uint8(MD)
	To = *(*int64)(unsafe.Add(a, uint64(c)))
	hd = To + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hd
	if 32767 <= uint64(To) {
		goto hF
	}
	uU = *(*int64)(unsafe.Add(a, uint64(b)))
	ag8 = 0
	if guarded && uint64(uU+hd) >= m.MaxMem || !guarded && uint64(uU+hd)|(m.MemSize.Load()-uint64(uU+hd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uU+hd))) = uint8(ag8)
	ax3 = *(*int64)(unsafe.Add(a, uint64(c)))
	Hm = ax3 + 1
hG:
	*(*int64)(unsafe.Add(a, uint64(c))) = Hm
	a7 = Hm
S:
	ag9 = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[35]))))
	if ag9 == 0 {
		eL = a7
		goto hH
	}
	if 32767 < uint64(a7) {
		Hn = a7
		goto ar
	}
	uW = *(*int64)(unsafe.Add(a, uint64(b)))
	aha = 3
	if guarded && uint64(uW+a7) >= m.MaxMem || !guarded && uint64(uW+a7)|(m.MemSize.Load()-uint64(uW+a7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uW+a7))) = uint8(aha)
	Tp = *(*int64)(unsafe.Add(a, uint64(c)))
	nU = Tp + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = nU
	if 32767 <= uint64(Tp) {
		goto hI
	}
	uX = *(*int64)(unsafe.Add(a, uint64(b)))
	ahc = 101
	if guarded && uint64(uX+nU) >= m.MaxMem || !guarded && uint64(uX+nU)|(m.MemSize.Load()-uint64(uX+nU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uX+nU))) = uint8(ahc)
	Tq = *(*int64)(unsafe.Add(a, uint64(c)))
	nV = Tq + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = nV
	if 32766 < uint64(Tq) {
		goto bK
	}
	uY = *(*int64)(unsafe.Add(a, uint64(b)))
	ahd = 110
	if guarded && uint64(uY+nV) >= m.MaxMem || !guarded && uint64(uY+nV)|(m.MemSize.Load()-uint64(uY+nV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uY+nV))) = uint8(ahd)
	Tr = *(*int64)(unsafe.Add(a, uint64(c)))
	nW = Tr + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = nW
	if uint64(Tr) < 32767 {
		goto hJ
	}
bK:
	ahe = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahe)
bL:
	ahh = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahh)
bM:
	ahk = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahk)
hK:
	ahm = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahm)
hL:
	aho = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aho)
hM:
	ahq = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahq)
hN:
	ahs = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahs)
	ax5 = *(*int64)(unsafe.Add(a, uint64(c)))
	eK = ax5
hO:
	if 32767 < uint64(eK) {
		Hn = eK
		goto ar
	}
	u8 = *(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[22])))
	ahu = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[33]))))
	if ahu != 0 {
		goto hP
	}
	MF = 4
hQ:
	if guarded && uint64(u8+eK) >= m.MaxMem || !guarded && uint64(u8+eK)|(m.MemSize.Load()-uint64(u8+eK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u8+eK))) = uint8(MF)
	TB = *(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21])))
	he = TB + 1
	*(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21]))) = he
	if 32766 < uint64(TB) {
		Hn = he
		goto ar
	}
	u9 = *(*int64)(unsafe.Add(a, uint64(b)))
	ahv = 0
	if guarded && uint64(u9+he) >= m.MaxMem || !guarded && uint64(u9+he)|(m.MemSize.Load()-uint64(u9+he+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u9+he))) = uint8(ahv)
	ax7 = *(*int64)(unsafe.Add(a, uint64(c)))
	TC = ax7 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TC
	eL = TC
hH:
	if 32768 <= uint64(eL) {
		vh = eL
		goto as
	}
	va = *(*int64)(unsafe.Add(a, uint64(b)))
	ahx = 3
	if guarded && uint64(va+eL) >= m.MaxMem || !guarded && uint64(va+eL)|(m.MemSize.Load()-uint64(va+eL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(va+eL))) = uint8(ahx)
	TD = *(*int64)(unsafe.Add(a, uint64(c)))
	dt = TD + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = dt
	if 32767 <= uint64(TD) {
		goto hR
	}
	vb = *(*int64)(unsafe.Add(a, uint64(b)))
	ahy = 128
	if guarded && uint64(vb+dt) >= m.MaxMem || !guarded && uint64(vb+dt)|(m.MemSize.Load()-uint64(vb+dt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vb+dt))) = uint8(ahy)
	TE = *(*int64)(unsafe.Add(a, uint64(c)))
	hf = TE + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hf
	if 32767 <= uint64(TE) {
		goto hS
	}
	vc = *(*int64)(unsafe.Add(a, uint64(b)))
	ahA = 128
	if guarded && uint64(vc+hf) >= m.MaxMem || !guarded && uint64(vc+hf)|(m.MemSize.Load()-uint64(vc+hf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vc+hf))) = uint8(ahA)
	TF = *(*int64)(unsafe.Add(a, uint64(c)))
	hg = TF + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hg
	if 32766 < uint64(TF) {
		vf = hg
		goto at
	}
	vd = *(*int64)(unsafe.Add(a, uint64(b)))
	ahB = 128
	if guarded && uint64(vd+hg) >= m.MaxMem || !guarded && uint64(vd+hg)|(m.MemSize.Load()-uint64(vd+hg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vd+hg))) = uint8(ahB)
	TG = *(*int64)(unsafe.Add(a, uint64(c)))
	hh = TG + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hh
	if 32766 < uint64(TG) {
		vf = hh
		goto at
	}
	ve = *(*int64)(unsafe.Add(a, uint64(b)))
	ahC = 128
	if guarded && uint64(ve+hh) >= m.MaxMem || !guarded && uint64(ve+hh)|(m.MemSize.Load()-uint64(ve+hh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ve+hh))) = uint8(ahC)
	TH = *(*int64)(unsafe.Add(a, uint64(c)))
	hi = TH + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hi
	if uint64(TH) < 32767 {
		goto hT
	}
	vf = hi
at:
	ahD = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahD)
	du = vf
	A = dt
bN:
	n5 = base.I64_extend_i32_u(f8) & 255
	TJ = 1
	n6 = n5 + base.I64_extend_i32_u(FJ)&TJ + TJ
	sM = base.I32_wrap_i64(n6)
	if uint64(n6) < 128 {
		goto hU
	}
	if 32768 <= uint64(du) {
		goto bO
	}
	vi = *(*int64)(unsafe.Add(a, uint64(b)))
	ahG = sM | 128
	if guarded && uint64(vi+du) >= m.MaxMem || !guarded && uint64(vi+du)|(m.MemSize.Load()-uint64(vi+du+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vi+du))) = uint8(ahG)
	ax9 = *(*int64)(unsafe.Add(a, uint64(c)))
	TK = ax9 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TK
	hj = TK
	MG = base.I32_wrap_i64(int64(uint64(n6) >> 7))
hV:
	if 32767 < uint64(hj) {
		goto bO
	}
	vj = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(vj+hj) >= m.MaxMem || !guarded && uint64(vj+hj)|(m.MemSize.Load()-uint64(vj+hj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vj+hj))) = uint8(MG)
	aya = *(*int64)(unsafe.Add(a, uint64(c)))
	TL = aya + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TL
	Ho = TL
hW:
	if f8&255 != 0 {
		goto hX
	}
	dv = Ho
hY:
	if base.I32_wrap_i64(n5)&1 != 0 {
		bC = dv
		goto bP
	}
	if 32768 <= uint64(dv) {
		goto hZ
	}
	vm = *(*int64)(unsafe.Add(a, uint64(b)))
	ahN = 0
	if guarded && uint64(vm+dv) >= m.MaxMem || !guarded && uint64(vm+dv)|(m.MemSize.Load()-uint64(vm+dv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vm+dv))) = uint8(ahN)
	aye = *(*int64)(unsafe.Add(a, uint64(c)))
	TQ = aye + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TQ
	bC = TQ
bP:
	if FJ&1 != 0 {
		goto h0
	}
	Hq = bC
h1:
	ahP = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if ahP == 0 {
		bD = Hq
		goto bQ
	}
	vo = *(*int64)(unsafe.Add(a, uint64(b)))
	mS = base.I32_wrap_i64(Hq-A) - 5
	sN = 128
	ahQ = mS | sN
	if guarded && uint64(vo+A) >= m.MaxMem || !guarded && uint64(vo+A)|(m.MemSize.Load()-uint64(vo+A+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vo+A))) = uint8(ahQ)
	vp = *(*int64)(unsafe.Add(a, uint64(b)))
	ahR = int32(uint32(mS)>>7) | sN
	if guarded && uint64(vp+A+1) >= m.MaxMem || !guarded && uint64(vp+A+1)|(m.MemSize.Load()-uint64(vp+A+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vp+A+1))) = uint8(ahR)
	vq = *(*int64)(unsafe.Add(a, uint64(b)))
	ahS = int32(uint32(mS)>>14) | sN
	if guarded && uint64(vq+A+2) >= m.MaxMem || !guarded && uint64(vq+A+2)|(m.MemSize.Load()-uint64(vq+A+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vq+A+2))) = uint8(ahS)
	vr = *(*int64)(unsafe.Add(a, uint64(b)))
	ahT = int32(uint32(mS)>>21) | sN
	if guarded && uint64(vr+A+3) >= m.MaxMem || !guarded && uint64(vr+A+3)|(m.MemSize.Load()-uint64(vr+A+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vr+A+3))) = uint8(ahT)
	vs = *(*int64)(unsafe.Add(a, uint64(b)))
	ahU = int32(uint32(mS) >> 28)
	if guarded && uint64(vs+A+4) >= m.MaxMem || !guarded && uint64(vs+A+4)|(m.MemSize.Load()-uint64(vs+A+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vs+A+4))) = uint8(ahU)
	ayg = *(*int64)(unsafe.Add(a, uint64(c)))
	bD = ayg
bQ:
	ahW = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[38]))))
	if ahW == 0 {
		goto h2
	}
	eO = bD
h3:
	if 32767 < uint64(eO) {
		vL = eO
		goto T
	}
	vB = *(*int64)(unsafe.Add(a, uint64(b)))
	ah6 = 7
	if guarded && uint64(vB+eO) >= m.MaxMem || !guarded && uint64(vB+eO)|(m.MemSize.Load()-uint64(vB+eO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vB+eO))) = uint8(ah6)
	T0 = *(*int64)(unsafe.Add(a, uint64(c)))
	hr = T0 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hr
	if 32766 < uint64(T0) {
		vK = hr
		goto U
	}
	vC = *(*int64)(unsafe.Add(a, uint64(b)))
	ah7 = 5
	if guarded && uint64(vC+hr) >= m.MaxMem || !guarded && uint64(vC+hr)|(m.MemSize.Load()-uint64(vC+hr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vC+hr))) = uint8(ah7)
	T1 = *(*int64)(unsafe.Add(a, uint64(c)))
	hs = T1 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hs
	if 32766 < uint64(T1) {
		n7 = hs
		goto C
	}
	vD = *(*int64)(unsafe.Add(a, uint64(b)))
	ah8 = 1
	if guarded && uint64(vD+hs) >= m.MaxMem || !guarded && uint64(vD+hs)|(m.MemSize.Load()-uint64(vD+hs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vD+hs))) = uint8(ah8)
	T2 = *(*int64)(unsafe.Add(a, uint64(c)))
	ht = T2 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ht
	if 32766 < uint64(T2) {
		n7 = ht
		goto C
	}
	vE = *(*int64)(unsafe.Add(a, uint64(b)))
	ah9 = 1
	if guarded && uint64(vE+ht) >= m.MaxMem || !guarded && uint64(vE+ht)|(m.MemSize.Load()-uint64(vE+ht+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vE+ht))) = uint8(ah9)
	T3 = *(*int64)(unsafe.Add(a, uint64(c)))
	hu = T3 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hu
	if 32766 < uint64(T3) {
		hz = hu
		goto v
	}
	vF = *(*int64)(unsafe.Add(a, uint64(b)))
	aia = 102
	if guarded && uint64(vF+hu) >= m.MaxMem || !guarded && uint64(vF+hu)|(m.MemSize.Load()-uint64(vF+hu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vF+hu))) = uint8(aia)
	T4 = *(*int64)(unsafe.Add(a, uint64(c)))
	hv = T4 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hv
	if 32766 < uint64(T4) {
		hz = hv
		goto v
	}
	vG = *(*int64)(unsafe.Add(a, uint64(b)))
	aib = 0
	if guarded && uint64(vG+hv) >= m.MaxMem || !guarded && uint64(vG+hv)|(m.MemSize.Load()-uint64(vG+hv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vG+hv))) = uint8(aib)
	T5 = *(*int64)(unsafe.Add(a, uint64(c)))
	hw = T5 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hw
	if 32766 < uint64(T5) {
		vL = hw
		goto T
	}
	vH = *(*int64)(unsafe.Add(a, uint64(b)))
	aic = 0
	if guarded && uint64(vH+hw) >= m.MaxMem || !guarded && uint64(vH+hw)|(m.MemSize.Load()-uint64(vH+hw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vH+hw))) = uint8(aic)
	T6 = *(*int64)(unsafe.Add(a, uint64(c)))
	hx = T6 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hx
	if 32767 <= uint64(T6) {
		vL = hx
		goto T
	}
	vI = *(*int64)(unsafe.Add(a, uint64(b)))
	aid = 10
	if guarded && uint64(vI+hx) >= m.MaxMem || !guarded && uint64(vI+hx)|(m.MemSize.Load()-uint64(vI+hx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vI+hx))) = uint8(aid)
	T7 = *(*int64)(unsafe.Add(a, uint64(c)))
	dw = T7 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = dw
	if 32767 <= uint64(T7) {
		Hr = dw
		goto bR
	}
	vJ = *(*int64)(unsafe.Add(a, uint64(b)))
	aie = 128
	if guarded && uint64(vJ+dw) >= m.MaxMem || !guarded && uint64(vJ+dw)|(m.MemSize.Load()-uint64(vJ+dw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vJ+dw))) = uint8(aie)
	T8 = *(*int64)(unsafe.Add(a, uint64(c)))
	hy = T8 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hy
	if uint64(T8) < 32767 {
		goto h4
	}
	aif = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aif)
	vP = hy
au:
	aio = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aio)
	B = dw
	bE = vP
bS:
	if 128 <= uint64(n6) {
		goto h5
	}
	eP = bE
	MH = sM
h6:
	if 32768 <= uint64(eP) {
		Hs = eP
		goto bT
	}
	vS = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(vS+eP) >= m.MaxMem || !guarded && uint64(vS+eP)|(m.MemSize.Load()-uint64(vS+eP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vS+eP))) = uint8(MH)
	Ue = *(*int64)(unsafe.Add(a, uint64(c)))
	ar = Ue + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ar
	if 32766 < uint64(Ue) {
		goto h7
	}
	vT = *(*int64)(unsafe.Add(a, uint64(b)))
	air = 128
	if guarded && uint64(vT+ar) >= m.MaxMem || !guarded && uint64(vT+ar)|(m.MemSize.Load()-uint64(vT+ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vT+ar))) = uint8(air)
	Uf = *(*int64)(unsafe.Add(a, uint64(c)))
	hD = Uf + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hD
	if 32766 < uint64(Uf) {
		Ul = hD
		Um = ar
		goto bU
	}
	vU = *(*int64)(unsafe.Add(a, uint64(b)))
	ais = 128
	if guarded && uint64(vU+hD) >= m.MaxMem || !guarded && uint64(vU+hD)|(m.MemSize.Load()-uint64(vU+hD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vU+hD))) = uint8(ais)
	Ug = *(*int64)(unsafe.Add(a, uint64(c)))
	hE = Ug + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hE
	if 32766 < uint64(Ug) {
		hI = hE
		hJ = ar
		goto w
	}
	vV = *(*int64)(unsafe.Add(a, uint64(b)))
	ait = 128
	if guarded && uint64(vV+hE) >= m.MaxMem || !guarded && uint64(vV+hE)|(m.MemSize.Load()-uint64(vV+hE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vV+hE))) = uint8(ait)
	Uh = *(*int64)(unsafe.Add(a, uint64(c)))
	hF = Uh + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hF
	if 32766 < uint64(Uh) {
		hI = hF
		hJ = ar
		goto w
	}
	vW = *(*int64)(unsafe.Add(a, uint64(b)))
	aiu = 128
	if guarded && uint64(vW+hF) >= m.MaxMem || !guarded && uint64(vW+hF)|(m.MemSize.Load()-uint64(vW+hF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vW+hF))) = uint8(aiu)
	Ui = *(*int64)(unsafe.Add(a, uint64(c)))
	hG = Ui + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hG
	if 32767 <= uint64(Ui) {
		hI = hG
		hJ = ar
		goto w
	}
	vX = *(*int64)(unsafe.Add(a, uint64(b)))
	aiv = 0
	if guarded && uint64(vX+hG) >= m.MaxMem || !guarded && uint64(vX+hG)|(m.MemSize.Load()-uint64(vX+hG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vX+hG))) = uint8(aiv)
	Uj = *(*int64)(unsafe.Add(a, uint64(c)))
	hH = Uj + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hH
	if 32766 < uint64(Uj) {
		hI = hH
		hJ = ar
		goto w
	}
	vY = *(*int64)(unsafe.Add(a, uint64(b)))
	aiw = 0
	if guarded && uint64(vY+hH) >= m.MaxMem || !guarded && uint64(vY+hH)|(m.MemSize.Load()-uint64(vY+hH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vY+hH))) = uint8(aiw)
	ayk = *(*int64)(unsafe.Add(a, uint64(c)))
	Uk = ayk + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Uk
	hK = Uk
	C = ar
h8:
	aiz = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[53])))
	if aiz == 0 {
		goto h9
	}
ia:
	if uint64(hK) <= 32767 {
		goto ib
	}
ic:
	aiB = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aiB)
av:
	aiG = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aiG)
id:
	aiH = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[30]))) = aiH + 1
	aiI = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[49]))))
	if aiI != 0 {
		goto ie
	}
bV:
	UG = *(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21])))
	if f8&255 != 0 {
		goto ig
	}
	eT = UG
ih:
	if uint64(eT) <= 32767 {
		goto ii
	}
	UZ = eT
ij:
	ajk = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajk)
	HB = UZ
bW:
	ajo = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajo)
	dy = HB
ik:
	ajp = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[30]))) = ajp - 1
	ajq = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[38]))))
	if ajq != 0 {
		of = dy
		goto aw
	}
	if 32768 <= uint64(dy) {
		goto il
	}
	wB = *(*int64)(unsafe.Add(a, uint64(b)))
	ajs = 65
	if guarded && uint64(wB+dy) >= m.MaxMem || !guarded && uint64(wB+dy)|(m.MemSize.Load()-uint64(wB+dy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wB+dy))) = uint8(ajs)
	U3 = *(*int64)(unsafe.Add(a, uint64(c)))
	h9 = U3 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h9
	if 32766 < uint64(U3) {
		HC = h9
		goto bX
	}
	wC = *(*int64)(unsafe.Add(a, uint64(b)))
	ajt = 0
	if guarded && uint64(wC+h9) >= m.MaxMem || !guarded && uint64(wC+h9)|(m.MemSize.Load()-uint64(wC+h9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wC+h9))) = uint8(ajt)
	U4 = *(*int64)(unsafe.Add(a, uint64(c)))
	ia = U4 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ia
	if uint64(U4) < 32767 {
		goto im
	}
	HC = ia
bX:
	aju = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aju)
	of = HC
aw:
	if Mh == 0 {
		goto in
	}
	eV = of
io:
	ajC = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[53])))
	if ajC == 0 {
		goto ip
	}
iq:
	if 32767 < uint64(eV) {
		Ve = eV
		goto bY
	}
	wH = *(*int64)(unsafe.Add(a, uint64(b)))
	ajD = 32
	if guarded && uint64(wH+eV) >= m.MaxMem || !guarded && uint64(wH+eV)|(m.MemSize.Load()-uint64(wH+eV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wH+eV))) = uint8(ajD)
	Vc = *(*int64)(unsafe.Add(a, uint64(c)))
	id = Vc + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = id
	if 32766 < uint64(Vc) {
		Ve = id
		goto bY
	}
	wI = *(*int64)(unsafe.Add(a, uint64(b)))
	ajE = 1
	if guarded && uint64(wI+id) >= m.MaxMem || !guarded && uint64(wI+id)|(m.MemSize.Load()-uint64(wI+id+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wI+id))) = uint8(ajE)
	ayv = *(*int64)(unsafe.Add(a, uint64(c)))
	Vd = ayv + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Vd
	dz = Vd
ir:
	ajG = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[33]))))
	if ajG != 0 {
		goto is
	}
	eW = dz
it:
	if 32767 < uint64(eW) {
		wN = eW
		goto ax
	}
	wK = *(*int64)(unsafe.Add(a, uint64(b)))
	ajI = 41
	if guarded && uint64(wK+eW) >= m.MaxMem || !guarded && uint64(wK+eW)|(m.MemSize.Load()-uint64(wK+eW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wK+eW))) = uint8(ajI)
	Vg = *(*int64)(unsafe.Add(a, uint64(c)))
	ie = Vg + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ie
	if 32766 < uint64(Vg) {
		wN = ie
		goto ax
	}
	wL = *(*int64)(unsafe.Add(a, uint64(b)))
	ajJ = 3
	if guarded && uint64(wL+ie) >= m.MaxMem || !guarded && uint64(wL+ie)|(m.MemSize.Load()-uint64(wL+ie+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wL+ie))) = uint8(ajJ)
	Vh = *(*int64)(unsafe.Add(a, uint64(c)))
	ig = Vh + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ig
	if 32767 <= uint64(Vh) {
		wR = ig
		goto ay
	}
	wM = *(*int64)(unsafe.Add(a, uint64(b)))
	ajK = 128
	if guarded && uint64(wM+ig) >= m.MaxMem || !guarded && uint64(wM+ig)|(m.MemSize.Load()-uint64(wM+ig+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wM+ig))) = uint8(ajK)
	Vi = *(*int64)(unsafe.Add(a, uint64(c)))
	ih = Vi + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ih
	if uint64(Vi) <= 32766 {
		goto iu
	}
	wN = ih
ax:
	ajL = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajL)
	wR = wN
ay:
	ajP = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajP)
	dA = wR
iv:
	ajQ = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[33]))))
	if ajQ != 0 {
		goto iw
	}
	eX = dA
ix:
	if 32767 < uint64(eX) {
		HE = eX
		goto bZ
	}
	wT = *(*int64)(unsafe.Add(a, uint64(b)))
	ajS = 40
	if guarded && uint64(wT+eX) >= m.MaxMem || !guarded && uint64(wT+eX)|(m.MemSize.Load()-uint64(wT+eX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wT+eX))) = uint8(ajS)
	Vn = *(*int64)(unsafe.Add(a, uint64(c)))
	ik = Vn + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ik
	if uint64(Vn) < 32767 {
		goto iy
	}
	HE = ik
bZ:
	ajT = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajT)
	HF = HE
b0:
	ajW = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajW)
	HG = HF
b1:
	ajZ = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajZ)
	HH = HG
b2:
	aj2 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aj2)
	Vy = HH
iz:
	aj7 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aj7)
	Vz = Vy
iA:
	aj8 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aj8)
	VA = Vz
iB:
	aj9 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aj9)
	og = VA
iC:
	MO = base.I32_wrap_i64(z)
	if 128 <= uint64(z) {
		goto iD
	}
	eZ = og
	MR = MO
iE:
	if 32767 < uint64(eZ) {
		VE = eZ
		goto b3
	}
	w5 = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(w5+eZ) >= m.MaxMem || !guarded && uint64(w5+eZ)|(m.MemSize.Load()-uint64(w5+eZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w5+eZ))) = uint8(MR)
	ayB = *(*int64)(unsafe.Add(a, uint64(c)))
	VD = ayB + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = VD
	HK = VD
iF:
	if z == t2 {
		goto iG
	}
	oh = HK
	oi = 0
iH:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	MS = base.I32_wrap_i64(oi)
	if 128 <= uint64(oi) {
		goto iI
	}
	e1 = oh
	MV = MS
iJ:
	if 32767 < uint64(e1) {
		VI = e1
		goto b4
	}
	w7 = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(w7+e1) >= m.MaxMem || !guarded && uint64(w7+e1)|(m.MemSize.Load()-uint64(w7+e1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w7+e1))) = uint8(MV)
	ayD = *(*int64)(unsafe.Add(a, uint64(c)))
	VH = ayD + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = VH
	w8 = VH
iK:
	VJ = oi + 1
	if VJ != z {
		oh = w8
		oi = VJ
		goto iH
	}
	VK = z - 1
	MW = base.I32_wrap_i64(VK)
	if uint64(z) < 129 {
		e3 = w8
		M0 = MW
		goto iL
	}
	VL = VK
	w9 = w8
	MX = MW
iM:
	if 32767 < uint64(w9) {
		VP = w9
		goto b5
	}
	HN = VL
	e2 = w9
	MY = MX
iN:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint64(e2) <= 32767 {
		goto iO
	}
	akh = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akh)
	HO = e2
iP:
	VN = int64(uint64(HN) >> 7)
	MZ = base.I32_wrap_i64(VN)
	if base.B2i32(uint64(HN) < 16384) == 0 {
		HN = VN
		e2 = HO
		MY = MZ
		goto iN
	}
	e3 = HO
	M0 = MZ
iL:
	if 32767 < uint64(e3) {
		VP = e3
		goto b5
	}
	xb = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(xb+e3) >= m.MaxMem || !guarded && uint64(xb+e3)|(m.MemSize.Load()-uint64(xb+e3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xb+e3))) = uint8(M0)
	ayF = *(*int64)(unsafe.Add(a, uint64(c)))
	VO = ayF + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = VO
	l = k
	HP = bx
	HQ = cj
	FK = b9
	FL = bf
	HR = ck
	HS = nP
	VQ = VO
	HT = cl
	n = q
	HU = dm
	HV = cm
	HW = i
	HX = bz
	HY = cn
	HZ = t
	H0 = eB
	H1 = co
	H2 = a5
	H3 = ah
	H4 = cp
	H5 = a6
	H6 = cq
	H7 = cr
	H8 = cs
	H9 = ct
	Ia = cu
	Ib = gy
	Ic = cv
	Id = cw
	Ie = cx
	If = cy
	Ig = cz
	Ih = cA
	Ii = cB
	Ij = cC
	Ik = cD
	Il = cE
	Im = cF
	In = cG
	Io = cH
	Ip = cI
	Iq = cJ
	Ir = cK
	Is = cL
	It = cM
	Iu = cN
	Iv = cO
	Iw = cP
	Ix = cQ
	Iy = cR
	Iz = cS
	IA = cT
	IB = cU
	IC = cV
	ID = cW
	IE = cX
	IF = cY
	IG = cZ
	IH = c0
	II = c1
	IJ = c2
	IK = c3
	IL = c4
	IM = c5
	IN = c6
	IO = c7
	IP = c8
	IQ = c9
	IR = da
	IS = db
	FM = sI
	FN = bg
	FO = f2
	FP = ca
	FQ = cb
	FR = cc
iQ:
	VR = 0
	if z == VR {
		goto iR
	}
	dB = W + 232
	dC = W + 248
	e4 = VQ
	S = VR
iS:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 32768 <= uint64(e4) {
		goto iT
	}
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+int64(_consts[21]))) >= 1<<48 {
		panic(oob{})
	}
	xc = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[22])))
	akl = 11
	if guarded && uint64(xc+e4) >= m.MaxMem || !guarded && uint64(xc+e4)|(m.MemSize.Load()-uint64(xc+e4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xc+e4))) = uint8(akl)
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+int64(_consts[54]))) >= 1<<48 {
		panic(oob{})
	}
	VS = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21])))
	iu = VS + 1
	*(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21]))) = iu
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+int64(_consts[53]))) >= 1<<48 {
		panic(oob{})
	}
	akm = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = akm - 1
	if 32766 < uint64(VS) {
		IT = iu
		goto az
	}
	xd = *(*int64)(unsafe.Add(a, uint64(b)))
	akn = 32
	if guarded && uint64(xd+iu) >= m.MaxMem || !guarded && uint64(xd+iu)|(m.MemSize.Load()-uint64(xd+iu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xd+iu))) = uint8(akn)
	VT = *(*int64)(unsafe.Add(a, uint64(c)))
	iv = VT + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iv
	if 32766 < uint64(VT) {
		IT = iv
		goto az
	}
	xe = *(*int64)(unsafe.Add(a, uint64(b)))
	ako = 0
	if guarded && uint64(xe+iv) >= m.MaxMem || !guarded && uint64(xe+iv)|(m.MemSize.Load()-uint64(xe+iv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xe+iv))) = uint8(ako)
	ayH = *(*int64)(unsafe.Add(a, uint64(c)))
	VU = ayH + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = VU
	iw = VU
iU:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+int64(_consts[29]))) >= 1<<48 {
		panic(oob{})
	}
	akq = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if akq == 0 {
		goto iV
	}
iW:
	if 32767 < uint64(iw) {
		goto b6
	}
	xf = *(*int64)(unsafe.Add(a, uint64(b)))
	akr = 32
	if guarded && uint64(xf+iw) >= m.MaxMem || !guarded && uint64(xf+iw)|(m.MemSize.Load()-uint64(xf+iw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xf+iw))) = uint8(akr)
	VV = *(*int64)(unsafe.Add(a, uint64(c)))
	oj = VV + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oj
	if 32766 < uint64(VV) {
		goto b6
	}
	xg = *(*int64)(unsafe.Add(a, uint64(b)))
	aks = 1
	if guarded && uint64(xg+oj) >= m.MaxMem || !guarded && uint64(xg+oj)|(m.MemSize.Load()-uint64(xg+oj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xg+oj))) = uint8(aks)
	ayI = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = ayI + 1
iX:
	aku = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(aku) < 2 {
		goto iY
	}
iZ:
	ix = *(*int64)(unsafe.Add(a, uint64(c)))
	if 32767 < uint64(ix) {
		VY = ix
		goto b7
	}
	xh = *(*int64)(unsafe.Add(a, uint64(b)))
	akv = 32
	if guarded && uint64(xh+ix) >= m.MaxMem || !guarded && uint64(xh+ix)|(m.MemSize.Load()-uint64(xh+ix+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xh+ix))) = uint8(akv)
	VW = *(*int64)(unsafe.Add(a, uint64(c)))
	iy = VW + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iy
	if 32766 < uint64(VW) {
		VY = iy
		goto b7
	}
	xi = *(*int64)(unsafe.Add(a, uint64(b)))
	akw = 2
	if guarded && uint64(xi+iy) >= m.MaxMem || !guarded && uint64(xi+iy)|(m.MemSize.Load()-uint64(xi+iy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xi+iy))) = uint8(akw)
	ayJ = *(*int64)(unsafe.Add(a, uint64(c)))
	VX = ayJ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = VX
	e5 = VX
i0:
	aky = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(aky) < 3 {
		goto i1
	}
i2:
	if uint64(e5) <= 32767 {
		goto i3
	}
	V0 = e5
i4:
	akA = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akA)
	if guarded && uint64(S+dC) >= m.MaxMem || !guarded && uint64(S+dC)|(m.MemSize.Load()-uint64(S+dC+1)) >= 1<<48 {
		panic(oob{})
	}
	ayK = int64(*(*uint8)(unsafe.Add(a, uint64(S+dC))))
	V4 = ayK << 48
	V5 = V0
i5:
	akD = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akD)
	V6 = V4
	V7 = V5
i6:
	xm = V6 | -72057594037927936
	dD = V7
	FS = 0
b8:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint64(dD) <= 32767 {
		goto i7
	}
	akF = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akF)
	bF = dD
i8:
	sP = base.I32_wrap_i64(xm)
	IU = xm >> 7
	if sP&64 == 0 {
		xm = IU
		dD = bF
		FS = sP
		goto b8
	}
	if IU != -1 {
		xm = IU
		dD = bF
		FS = sP
		goto b8
	}
	if 32768 <= uint64(bF) {
		Wb = bF
		goto b9
	}
	xo = *(*int64)(unsafe.Add(a, uint64(b)))
	akG = sP & 127
	if guarded && uint64(xo+bF) >= m.MaxMem || !guarded && uint64(xo+bF)|(m.MemSize.Load()-uint64(xo+bF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xo+bF))) = uint8(akG)
	V9 = *(*int64)(unsafe.Add(a, uint64(c)))
	iB = V9 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iB
	if 32766 < uint64(V9) {
		Wb = iB
		goto b9
	}
	xp = *(*int64)(unsafe.Add(a, uint64(b)))
	akH = 132
	if guarded && uint64(xp+iB) >= m.MaxMem || !guarded && uint64(xp+iB)|(m.MemSize.Load()-uint64(xp+iB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xp+iB))) = uint8(akH)
	ayO = *(*int64)(unsafe.Add(a, uint64(c)))
	Wa = ayO + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Wa
	as = Wa
i9:
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+int64(_consts[39]))) >= 1<<48 {
		panic(oob{})
	}
	akJ = int32(*(*uint8)(unsafe.Add(a, uint64(l)+uint64(_consts[38]))))
	if akJ != 0 {
		goto ja
	}
	if guarded && uint64(S+dB) >= m.MaxMem || !guarded && uint64(S+dB)|(m.MemSize.Load()-uint64(S+dB+1)) >= 1<<48 {
		panic(oob{})
	}
	M3 = int32(*(*uint8)(unsafe.Add(a, uint64(S+dB))))
	FT = M3 + 1
	if uint64(as) <= 32767 {
		goto jb
	}
	akO = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akO)
	dF = as
jc:
	if 127 <= uint32(M3) {
		goto jd
	}
	e7 = dF
	M4 = FT
je:
	if 32768 <= uint64(e7) {
		ok = e7
		goto D
	}
	xv = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(xv+e7) >= m.MaxMem || !guarded && uint64(xv+e7)|(m.MemSize.Load()-uint64(xv+e7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xv+e7))) = uint8(M4)
	Wj = *(*int64)(unsafe.Add(a, uint64(c)))
	iC = Wj + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iC
	if 32766 < uint64(Wj) {
		ok = iC
		goto D
	}
	xw = *(*int64)(unsafe.Add(a, uint64(b)))
	akQ = 15
	if guarded && uint64(xw+iC) >= m.MaxMem || !guarded && uint64(xw+iC)|(m.MemSize.Load()-uint64(xw+iC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xw+iC))) = uint8(akQ)
	ayU = *(*int64)(unsafe.Add(a, uint64(c)))
	Wk = ayU + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Wk
	xx = Wk
ca:
	Wl = S + 1
	if Wl != z {
		e4 = xx
		S = Wl
		goto iS
	}
	iD = xx
jf:
	if 32768 <= uint64(iD) {
		goto jg
	}
	xy = *(*int64)(unsafe.Add(a, uint64(b)))
	akT = 11
	if guarded && uint64(xy+iD) >= m.MaxMem || !guarded && uint64(xy+iD)|(m.MemSize.Load()-uint64(xy+iD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xy+iD))) = uint8(akT)
	ayV = *(*int64)(unsafe.Add(a, uint64(c)))
	Wm = ayV + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Wm
	akU = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if akU == 0 {
		goto cb
	}
	xz = *(*int64)(unsafe.Add(a, uint64(b)))
	mT = base.I32_wrap_i64(Wm-C) - 5
	sQ = 128
	akV = mT | sQ
	if guarded && uint64(xz+C) >= m.MaxMem || !guarded && uint64(xz+C)|(m.MemSize.Load()-uint64(xz+C+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xz+C))) = uint8(akV)
	xA = *(*int64)(unsafe.Add(a, uint64(b)))
	akW = int32(uint32(mT)>>7) | sQ
	if guarded && uint64(xA+C+1) >= m.MaxMem || !guarded && uint64(xA+C+1)|(m.MemSize.Load()-uint64(xA+C+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xA+C+1))) = uint8(akW)
	xB = *(*int64)(unsafe.Add(a, uint64(b)))
	akX = int32(uint32(mT)>>14) | sQ
	if guarded && uint64(xB+C+2) >= m.MaxMem || !guarded && uint64(xB+C+2)|(m.MemSize.Load()-uint64(xB+C+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xB+C+2))) = uint8(akX)
	xC = *(*int64)(unsafe.Add(a, uint64(b)))
	akY = int32(uint32(mT)>>21) | sQ
	if guarded && uint64(xC+C+3) >= m.MaxMem || !guarded && uint64(xC+C+3)|(m.MemSize.Load()-uint64(xC+C+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xC+C+3))) = uint8(akY)
	xD = *(*int64)(unsafe.Add(a, uint64(b)))
	akZ = int32(uint32(mT) >> 28)
	if guarded && uint64(xD+C+4) >= m.MaxMem || !guarded && uint64(xD+C+4)|(m.MemSize.Load()-uint64(xD+C+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xD+C+4))) = uint8(akZ)
cb:
	if f8&255 != 0 {
		goto jh
	}
ji:
	m.StepsLeft = f - 1
	Fn17792(m, b)
	a = m.M
	f = m.StepsLeft
	apc = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if apc != 0 {
		goto jj
	}
jk:
	azM = *(*int64)(unsafe.Add(a, _consts[62]))
	if guarded && uint64(Q+16) >= m.MaxMem || !guarded && uint64(Q+16)|(m.MemSize.Load()-uint64(Q+16+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q+16))) = azM
	azN = *(*int64)(unsafe.Add(a, _consts[63]))
	if guarded && uint64(Q+8) >= m.MaxMem || !guarded && uint64(Q+8)|(m.MemSize.Load()-uint64(Q+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q+8))) = azN
	azO = *(*int64)(unsafe.Add(a, _consts[64]))
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(Q))) = azO
	jT = l
	pj = HP
	pk = HQ
	mY = FK
	gd = FL
	pl = HR
	Jc = HS
	pm = HT
	Jd = n
	Je = HU
	pn = HV
	aN = HW
	Jf = HX
	po = HY
	pp = HZ
	pq = H0
	pr = H1
	jU = H2
	Jg = H3
	ps = H4
	pt = H5
	pu = H6
	pv = H7
	pw = H8
	px = H9
	py = Ia
	Jh = Ib
	pz = Ic
	pA = Id
	pB = Ie
	pC = If
	pD = Ig
	pE = Ih
	pF = Ii
	pG = Ij
	pH = Ik
	pI = Il
	pJ = Im
	pK = In
	pL = Io
	pM = Ip
	pN = Iq
	pO = Ir
	pP = Is
	pQ = It
	pR = Iu
	pS = Iv
	pT = Iw
	pU = Ix
	pV = Iy
	pW = Iz
	pX = IA
	pY = IB
	pZ = IC
	p0 = ID
	p1 = IE
	p2 = IF
	p3 = IG
	p4 = IH
	p5 = II
	p6 = IJ
	p7 = IK
	p8 = IL
	Al = IM
	Am = IN
	An = IO
	Ao = IP
	Ap = IQ
	Aq = IR
	Ar = IS
	s2 = FM
	s3 = FN
	FZ = FO
	mZ = FP
	m0 = FQ
	m1 = FR
	goto a8
dF:
	axN = *(*int64)(unsafe.Add(a, uint64(k)+168))
	G9 = axN&(G8-G6) + G6
	goto dG
dH:
	a3 = 0
	goto c
dM:
	if a2 == 49 {
		goto l
	}
	if base.B2i32(a2 == 35)&afd == 0 {
		a3 = ab
		goto c
	}
	goto l
dL:
	Mk = a2 - 27
	if 47 < uint32(Mk) {
		a3 = ab
		goto c
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(Mk))%64)&175929913507841 == 0 {
		a3 = ab
		goto c
	}
	goto l
dK:
	if uint32(a2-28) < 7 {
		goto l
	}
	if 41 < uint32(a2) {
		a3 = ab
		goto c
	}
	if int64(1)<<(uint(eE)%64)&3573412790272 == 0 {
		a3 = ab
		goto c
	}
	goto l
dJ:
	Mj = a2 - 18
	if 55 < uint32(Mj) {
		a3 = ab
		goto c
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(Mj))%64)&36028983566926335 == 0 {
		a3 = ab
		goto c
	}
	goto l
cc:
	Ml = 0
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+65)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+64)) = uint8(Ml)
	if guarded {
		if uint64(eC) >= m.MaxMem {
			panic(oob{})
		}
	}
	nQ = eC
	R5 = 0
	FD = Ml
jl:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(nQ)|(m.MemSize.Load()-uint64(nQ+4)) >= 1<<48 {
		panic(oob{})
	}
	t4 = int64(*(*uint32)(unsafe.Add(a, uint64(nQ))))
	if guarded && uint64(bA+t4*56) >= m.MaxMem || !guarded && uint64(bA+t4*56)|(m.MemSize.Load()-uint64(bA+t4*56+8)) >= 1<<48 {
		panic(oob{})
	}
	axR = *(*int64)(unsafe.Add(a, uint64(bA+t4*56)))
	if R4 != axR {
		goto jm
	}
	Mm = int32(int64(int32(1)<<(uint(FD)%32)) | int64(ab))
	if FC == 0 {
		FE = Mm
		goto cd
	}
	et = Mm
	goto x
ce:
	R3 = 0
	R4 = R2
	FC = 1
	goto cc
cf:
	R3 = R1
	R4 = R0
	FC = 0
	goto cc
dP:
	He = *(*int64)(unsafe.Add(a, uint64(ai)))
	afh = base.B2i32(He < -9223372032559808512)
	if He < -9223372032559808512 {
		goto jn
	}
	RW = gA
jo:
	Hf = *(*int64)(unsafe.Add(a, uint64(ai)+24))
	RX = Hf & 4294967295
	if Hf < -9223372032559808512 {
		goto jp
	}
	RY = Hf
jq:
	if He < -9223372032559808512 {
		goto jr
	}
	RZ = RY
js:
	R0 = RW
	R1 = RZ
	goto cf
jt:
	aff = 1
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+65)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+64)) = uint8(aff)
	et = ab | int32(int64(Mi<<(uint(base.I32_wrap_i64(z))%32))^int64(Mi))
	goto x
dN:
	if int64(1)<<(uint(eE)%64)&1112396529664 != 0 {
		goto jt
	}
	goto dO
dS:
	Hd = *(*int64)(unsafe.Add(a, uint64(ai)+24))
	RT = Hd & 4294967295
	if Hd < -9223372032559808512 {
		goto ju
	}
	RU = Hd
jv:
	axQ = *(*int64)(unsafe.Add(a, uint64(ai)))
	if axQ < -9223372032559808512 {
		goto jw
	}
	RV = RU
jx:
	R2 = RV
	goto ce
dQ:
	axP = *(*int64)(unsafe.Add(a, uint64(ai)))
	if axP < -9223372032559808512 {
		goto jy
	}
	RS = gA
jz:
	R2 = RS
	goto ce
dR:
	Hb = *(*int64)(unsafe.Add(a, uint64(ai)))
	afe = base.B2i32(Hb < -9223372032559808512)
	if Hb < -9223372032559808512 {
		goto jA
	}
	RO = gA
jB:
	Hc = *(*int64)(unsafe.Add(a, uint64(ai)+24))
	RP = Hc & 4294967295
	if Hc < -9223372032559808512 {
		goto jC
	}
	RQ = Hc
jD:
	if Hb < -9223372032559808512 {
		goto jE
	}
	RR = RQ
jF:
	R0 = RO
	R1 = RR
	goto cf
jA:
	RO = gA&4294967295 | int64(-9223372036854775807-1)
	goto jB
jC:
	RQ = RP
	goto jD
jE:
	RR = RP | int64(-9223372036854775807-1)
	goto jF
jy:
	RS = gA&4294967295 | int64(-9223372036854775807-1)
	goto jz
ju:
	RU = RT
	goto jv
jw:
	RV = RT | int64(-9223372036854775807-1)
	goto jx
jn:
	RW = gA&4294967295 | int64(-9223372036854775807-1)
	goto jo
jp:
	RY = RX
	goto jq
jr:
	RZ = RX | int64(-9223372036854775807-1)
	goto js
cd:
	if guarded {
		if uint64(eC) >= m.MaxMem {
			panic(oob{})
		}
	}
	nR = eC
	R7 = 0
	FF = 0
jG:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(nR)|(m.MemSize.Load()-uint64(nR+4)) >= 1<<48 {
		panic(oob{})
	}
	t5 = int64(*(*uint32)(unsafe.Add(a, uint64(nR))))
	if guarded && uint64(bA+t5*56) >= m.MaxMem || !guarded && uint64(bA+t5*56)|(m.MemSize.Load()-uint64(bA+t5*56+8)) >= 1<<48 {
		panic(oob{})
	}
	axS = *(*int64)(unsafe.Add(a, uint64(bA+t5*56)))
	if R3 != axS {
		goto jH
	}
	et = int32(int64(int32(1)<<(uint(FF)%32)) | int64(FE))
	goto x
jI:
	if FC != 0 {
		et = ab
		goto x
	}
	FE = ab
	goto cd
jm:
	R6 = R5 + 1
	if R6 != z {
		nQ = nQ + 4
		R5 = R6
		FD = FD + 1
		goto jl
	}
	goto jI
jH:
	R8 = R7 + 1
	if z != R8 {
		nR = nR + 4
		R7 = R8
		FF = FF + 1
		goto jG
	}
	et = FE
	goto x
dU:
	if guarded {
		if uint64(q) >= m.MaxMem {
			panic(oob{})
		}
	}
	eF = q
	Sd = Sc
jJ:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(eF)|(m.MemSize.Load()-uint64(eF+4)) >= 1<<48 {
		panic(oob{})
	}
	Mn = *(*int32)(unsafe.Add(a, uint64(eF)))
	if Mn&FG != 0 {
		goto jK
	}
jL:
	t7 = eF + 4
	if !guarded && uint64(t7)|(m.MemSize.Load()-uint64(t7+4)) >= 1<<48 {
		panic(oob{})
	}
	Mo = *(*int32)(unsafe.Add(a, uint64(t7)))
	if Mo&FG != 0 {
		goto jM
	}
jN:
	Hg = Sd + 2
	if z&-2 != Hg {
		eF = eF + 8
		Sd = Hg
		goto jJ
	}
	Se = Hg
	goto dV
jK:
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+4)) >= 1<<48 {
		panic(oob{})
	}
	afi = *(*int32)(unsafe.Add(a, uint64(aL)))
	*(*int32)(unsafe.Add(a, uint64(eF))) = afi | Mn
	goto jL
jM:
	if guarded && uint64(aL) >= m.MaxMem || !guarded && uint64(aL)|(m.MemSize.Load()-uint64(aL+4)) >= 1<<48 {
		panic(oob{})
	}
	afj = *(*int32)(unsafe.Add(a, uint64(aL)))
	*(*int32)(unsafe.Add(a, uint64(t7))) = afj | Mo
	goto jN
jO:
	if guarded && uint64(gC+aM) >= m.MaxMem || !guarded && uint64(gC+aM)|(m.MemSize.Load()-uint64(gC+aM+1)) >= 1<<48 {
		panic(oob{})
	}
	Mr = int32(*(*uint8)(unsafe.Add(a, uint64(gC+aM))))
	if guarded && uint64(aM+y) >= m.MaxMem || !guarded && uint64(aM+y)|(m.MemSize.Load()-uint64(aM+y+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aM+y))) = uint8(Mr)
	nT = q + 72 + base.I64_extend_i32_u(Mr)&255
	if guarded && uint64(nT) >= m.MaxMem || !guarded && uint64(nT)|(m.MemSize.Load()-uint64(nT+1)) >= 1<<48 {
		panic(oob{})
	}
	Ms = int32(*(*uint8)(unsafe.Add(a, uint64(nT))))
	if guarded && uint64(y+do) >= m.MaxMem || !guarded && uint64(y+do)|(m.MemSize.Load()-uint64(y+do+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y+do))) = uint8(Ms)
	afo = Ms + 1
	*(*uint8)(unsafe.Add(a, uint64(nT))) = uint8(afo)
	sK = cd
	goto dZ
dX:
	if guarded && uint64(q+y<<2) >= m.MaxMem || !guarded && uint64(q+y<<2)|(m.MemSize.Load()-uint64(q+y<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	afl = *(*int32)(unsafe.Add(a, uint64(q+y<<2)))
	gB = q
	gC = 0
	FH = 0
jP:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if int32(uint32(afl)>>(uint(FH)%32))&1 != 0 {
		goto jQ
	}
jR:
	Sg = gC + 1
	if y != Sg {
		gB = gB + 4
		gC = Sg
		FH = FH + 1
		goto jP
	}
	goto dY
jQ:
	if guarded && uint64(gB) >= m.MaxMem || !guarded && uint64(gB)|(m.MemSize.Load()-uint64(gB+4)) >= 1<<48 {
		panic(oob{})
	}
	afm = *(*int32)(unsafe.Add(a, uint64(gB)))
	if afm&(int32(1)<<(uint(base.I32_wrap_i64(y))%32)) != 0 {
		goto jO
	}
	goto jR
jS:
	ue = *(*int64)(unsafe.Add(a, uint64(b)))
	afU = 1
	if guarded && uint64(ue+gH) >= m.MaxMem || !guarded && uint64(ue+gH)|(m.MemSize.Load()-uint64(ue+gH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ue+gH))) = uint8(afU)
	Sp = *(*int64)(unsafe.Add(a, uint64(c)))
	gI = Sp + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gI
	if 32767 <= uint64(Sp) {
		goto jT
	}
	uf = *(*int64)(unsafe.Add(a, uint64(b)))
	afW = ga + 13
	if guarded && uint64(uf+gI) >= m.MaxMem || !guarded && uint64(uf+gI)|(m.MemSize.Load()-uint64(uf+gI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uf+gI))) = uint8(afW)
	Sq = *(*int64)(unsafe.Add(a, uint64(c)))
	gJ = Sq + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gJ
	if uint64(Sq) < 32767 {
		goto jU
	}
	Sr = gJ
jV:
	afX = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(afX)
	St = Sr
jW:
	afZ = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(afZ)
	Sv = St
jX:
	af1 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(af1)
	Sx = Sv
jY:
	af3 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(af3)
	Sz = Sx
jZ:
	af5 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(af5)
	SB = Sz
j0:
	af7 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(af7)
	SD = SB
j1:
	af9 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(af9)
	SF = SD
j2:
	agb = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agb)
	SH = SF
j3:
	agd = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agd)
	SJ = SH
j4:
	agf = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agf)
	SL = SJ
j5:
	agh = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agh)
	dp = SL
	sL = ga
	goto bH
j6:
	ud = *(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[22])))
	afR = 0
	if guarded && uint64(ud+gG) >= m.MaxMem || !guarded && uint64(ud+gG)|(m.MemSize.Load()-uint64(ud+gG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ud+gG))) = uint8(afR)
	Sn = *(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21])))
	gH = Sn + 1
	*(*int64)(unsafe.Add(a, uint64(k)+uint64(_consts[21]))) = gH
	afS = int32(*(*uint8)(unsafe.Add(a, uint64(k)+uint64(_consts[50]))))
	if afS != 0 {
		goto j7
	}
	ga = 3
j8:
	if uint64(Sn) < 32767 {
		goto jS
	}
	So = gH
	Mu = ga
	goto hd
g9:
	uc = *(*int64)(unsafe.Add(a, uint64(b)))
	afO = 0
	if guarded && uint64(uc+gF) >= m.MaxMem || !guarded && uint64(uc+gF)|(m.MemSize.Load()-uint64(uc+gF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uc+gF))) = uint8(afO)
	Sl = *(*int64)(unsafe.Add(a, uint64(c)))
	gG = Sl + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gG
	if uint64(Sl) < 32767 {
		goto j6
	}
	Sm = gG
	goto ha
g8:
	afK = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(afK)
	Hi = gD
	goto bG
hb:
	Mt = 5
	goto hc
j7:
	ga = 5
	goto j8
j9:
	uq = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(uq+gT) >= m.MaxMem || !guarded && uint64(uq+gT)|(m.MemSize.Load()-uint64(uq+gT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uq+gT))) = uint8(ga)
	axT = *(*int64)(unsafe.Add(a, uint64(c)))
	SM = axT + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = SM
	dp = SM
	sL = ga
	goto bH
ka:
	up = *(*int64)(unsafe.Add(a, uint64(b)))
	agg = 96
	if guarded && uint64(up+gS) >= m.MaxMem || !guarded && uint64(up+gS)|(m.MemSize.Load()-uint64(up+gS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(up+gS))) = uint8(agg)
	SK = *(*int64)(unsafe.Add(a, uint64(c)))
	gT = SK + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gT
	if uint64(SK) < 32767 {
		goto j9
	}
	SL = gT
	goto j5
kb:
	uo = *(*int64)(unsafe.Add(a, uint64(b)))
	age = 126
	if guarded && uint64(uo+gR) >= m.MaxMem || !guarded && uint64(uo+gR)|(m.MemSize.Load()-uint64(uo+gR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uo+gR))) = uint8(age)
	SI = *(*int64)(unsafe.Add(a, uint64(c)))
	gS = SI + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gS
	if uint64(SI) < 32767 {
		goto ka
	}
	SJ = gS
	goto j4
kc:
	un = *(*int64)(unsafe.Add(a, uint64(b)))
	agc = 1
	if guarded && uint64(un+gQ) >= m.MaxMem || !guarded && uint64(un+gQ)|(m.MemSize.Load()-uint64(un+gQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(un+gQ))) = uint8(agc)
	SG = *(*int64)(unsafe.Add(a, uint64(c)))
	gR = SG + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gR
	if uint64(SG) < 32767 {
		goto kb
	}
	SH = gR
	goto j3
kd:
	um = *(*int64)(unsafe.Add(a, uint64(b)))
	aga = 126
	if guarded && uint64(um+gP) >= m.MaxMem || !guarded && uint64(um+gP)|(m.MemSize.Load()-uint64(um+gP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(um+gP))) = uint8(aga)
	SE = *(*int64)(unsafe.Add(a, uint64(c)))
	gQ = SE + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gQ
	if uint64(SE) < 32767 {
		goto kc
	}
	SF = gQ
	goto j2
ke:
	ul = *(*int64)(unsafe.Add(a, uint64(b)))
	af8 = 126
	if guarded && uint64(ul+gO) >= m.MaxMem || !guarded && uint64(ul+gO)|(m.MemSize.Load()-uint64(ul+gO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ul+gO))) = uint8(af8)
	SC = *(*int64)(unsafe.Add(a, uint64(c)))
	gP = SC + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gP
	if uint64(SC) < 32767 {
		goto kd
	}
	SD = gP
	goto j1
kf:
	uk = *(*int64)(unsafe.Add(a, uint64(b)))
	af6 = 126
	if guarded && uint64(uk+gN) >= m.MaxMem || !guarded && uint64(uk+gN)|(m.MemSize.Load()-uint64(uk+gN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uk+gN))) = uint8(af6)
	SA = *(*int64)(unsafe.Add(a, uint64(c)))
	gO = SA + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gO
	if uint64(SA) < 32767 {
		goto ke
	}
	SB = gO
	goto j0
kg:
	uj = *(*int64)(unsafe.Add(a, uint64(b)))
	af4 = 126
	if guarded && uint64(uj+gM) >= m.MaxMem || !guarded && uint64(uj+gM)|(m.MemSize.Load()-uint64(uj+gM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uj+gM))) = uint8(af4)
	Sy = *(*int64)(unsafe.Add(a, uint64(c)))
	gN = Sy + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gN
	if uint64(Sy) < 32767 {
		goto kf
	}
	Sz = gN
	goto jZ
kh:
	ui = *(*int64)(unsafe.Add(a, uint64(b)))
	af2 = 4
	if guarded && uint64(ui+gL) >= m.MaxMem || !guarded && uint64(ui+gL)|(m.MemSize.Load()-uint64(ui+gL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ui+gL))) = uint8(af2)
	Sw = *(*int64)(unsafe.Add(a, uint64(c)))
	gM = Sw + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gM
	if uint64(Sw) < 32767 {
		goto kg
	}
	Sx = gM
	goto jY
ki:
	uh = *(*int64)(unsafe.Add(a, uint64(b)))
	af0 = 96
	if guarded && uint64(uh+gK) >= m.MaxMem || !guarded && uint64(uh+gK)|(m.MemSize.Load()-uint64(uh+gK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uh+gK))) = uint8(af0)
	Su = *(*int64)(unsafe.Add(a, uint64(c)))
	gL = Su + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gL
	if uint64(Su) < 32767 {
		goto kh
	}
	Sv = gL
	goto jX
jU:
	ug = *(*int64)(unsafe.Add(a, uint64(b)))
	afY = 2
	if guarded && uint64(ug+gJ) >= m.MaxMem || !guarded && uint64(ug+gJ)|(m.MemSize.Load()-uint64(ug+gJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ug+gJ))) = uint8(afY)
	Ss = *(*int64)(unsafe.Add(a, uint64(c)))
	gK = Ss + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gK
	if uint64(Ss) < 32767 {
		goto ki
	}
	St = gK
	goto jW
jT:
	afV = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(afV)
	Sr = gI
	goto jV
he:
	ur = *(*int64)(unsafe.Add(a, uint64(b)))
	agi = 126
	if guarded && uint64(ur+dp) >= m.MaxMem || !guarded && uint64(ur+dp)|(m.MemSize.Load()-uint64(ur+dp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ur+dp))) = uint8(agi)
	axU = *(*int64)(unsafe.Add(a, uint64(c)))
	SN = axU + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = SN
	eG = SN
	goto hf
hg:
	agk = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agk)
	eH = eG
	goto hh
hi:
	agm = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agm)
	dq = eH
	goto hj
hk:
	ago = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ago)
	eI = dq
	goto hl
hm:
	agq = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agq)
	dr = eI
	goto hn
ho:
	ags = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ags)
	eJ = dr
	goto hp
hq:
	agu = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agu)
	bB = eJ
	goto ap
hr:
	agw = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agw)
	ds = bB
	goto bI
hs:
	agy = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agy)
	ds = gU
	goto bI
hA:
	uD = *(*int64)(unsafe.Add(a, uint64(b)))
	agE = 3
	if guarded && uint64(uD+gX) >= m.MaxMem || !guarded && uint64(uD+gX)|(m.MemSize.Load()-uint64(uD+gX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uD+gX))) = uint8(agE)
	SZ = *(*int64)(unsafe.Add(a, uint64(c)))
	gY = SZ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gY
	if uint64(SZ) <= 32766 {
		goto kj
	}
	S1 = gY
kk:
	agG = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agG)
	Hk = S1
cg:
	agJ = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agJ)
	S5 = Hk
kl:
	agL = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agL)
	S7 = S5
km:
	agN = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agN)
	S9 = S7
kn:
	agP = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agP)
	Tb = S9
ko:
	agR = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agR)
	Td = Tb
kp:
	agT = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agT)
	Tf = Td
kq:
	agV = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agV)
	Th = Tf
kr:
	agX = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(agX)
	ae = Th
	goto aq
ht:
	Mw = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(Mw)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(Mw)
	ae = gV
	goto aq
hu:
	Mx = 14
	goto hv
hw:
	My = 18
	goto hx
hy:
	Mz = 2
	goto hz
ks:
	uO = *(*int64)(unsafe.Add(a, uint64(b)))
	agY = 2
	if guarded && uint64(uO+g8) >= m.MaxMem || !guarded && uint64(uO+g8)|(m.MemSize.Load()-uint64(uO+g8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uO+g8))) = uint8(agY)
	ax2 = *(*int64)(unsafe.Add(a, uint64(c)))
	Ti = ax2 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Ti
	ae = Ti
	goto aq
kt:
	uN = *(*int64)(unsafe.Add(a, uint64(b)))
	agW = 121
	if guarded && uint64(uN+g7) >= m.MaxMem || !guarded && uint64(uN+g7)|(m.MemSize.Load()-uint64(uN+g7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uN+g7))) = uint8(agW)
	Tg = *(*int64)(unsafe.Add(a, uint64(c)))
	g8 = Tg + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g8
	if uint64(Tg) < 32767 {
		goto ks
	}
	Th = g8
	goto kr
ku:
	uM = *(*int64)(unsafe.Add(a, uint64(b)))
	agU = 114
	if guarded && uint64(uM+g6) >= m.MaxMem || !guarded && uint64(uM+g6)|(m.MemSize.Load()-uint64(uM+g6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uM+g6))) = uint8(agU)
	Te = *(*int64)(unsafe.Add(a, uint64(c)))
	g7 = Te + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g7
	if uint64(Te) < 32767 {
		goto kt
	}
	Tf = g7
	goto kq
kv:
	uL = *(*int64)(unsafe.Add(a, uint64(b)))
	agS = 111
	if guarded && uint64(uL+g5) >= m.MaxMem || !guarded && uint64(uL+g5)|(m.MemSize.Load()-uint64(uL+g5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uL+g5))) = uint8(agS)
	Tc = *(*int64)(unsafe.Add(a, uint64(c)))
	g6 = Tc + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g6
	if uint64(Tc) < 32767 {
		goto ku
	}
	Td = g6
	goto kp
kw:
	uK = *(*int64)(unsafe.Add(a, uint64(b)))
	agQ = 109
	if guarded && uint64(uK+g4) >= m.MaxMem || !guarded && uint64(uK+g4)|(m.MemSize.Load()-uint64(uK+g4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uK+g4))) = uint8(agQ)
	Ta = *(*int64)(unsafe.Add(a, uint64(c)))
	g5 = Ta + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g5
	if uint64(Ta) < 32767 {
		goto kv
	}
	Tb = g5
	goto ko
kx:
	uJ = *(*int64)(unsafe.Add(a, uint64(b)))
	agO = 101
	if guarded && uint64(uJ+g3) >= m.MaxMem || !guarded && uint64(uJ+g3)|(m.MemSize.Load()-uint64(uJ+g3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uJ+g3))) = uint8(agO)
	S8 = *(*int64)(unsafe.Add(a, uint64(c)))
	g4 = S8 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g4
	if uint64(S8) < 32767 {
		goto kw
	}
	S9 = g4
	goto kn
ky:
	uI = *(*int64)(unsafe.Add(a, uint64(b)))
	agM = 109
	if guarded && uint64(uI+g2) >= m.MaxMem || !guarded && uint64(uI+g2)|(m.MemSize.Load()-uint64(uI+g2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uI+g2))) = uint8(agM)
	S6 = *(*int64)(unsafe.Add(a, uint64(c)))
	g3 = S6 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g3
	if uint64(S6) < 32767 {
		goto kx
	}
	S7 = g3
	goto km
kz:
	uH = *(*int64)(unsafe.Add(a, uint64(b)))
	agK = 6
	if guarded && uint64(uH+g1) >= m.MaxMem || !guarded && uint64(uH+g1)|(m.MemSize.Load()-uint64(uH+g1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uH+g1))) = uint8(agK)
	S4 = *(*int64)(unsafe.Add(a, uint64(c)))
	g2 = S4 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g2
	if uint64(S4) < 32767 {
		goto ky
	}
	S5 = g2
	goto kl
kA:
	uF = *(*int64)(unsafe.Add(a, uint64(b)))
	agH = 110
	if guarded && uint64(uF+gZ) >= m.MaxMem || !guarded && uint64(uF+gZ)|(m.MemSize.Load()-uint64(uF+gZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uF+gZ))) = uint8(agH)
	S2 = *(*int64)(unsafe.Add(a, uint64(c)))
	g0 = S2 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g0
	if 32766 < uint64(S2) {
		Hk = g0
		goto cg
	}
	uG = *(*int64)(unsafe.Add(a, uint64(b)))
	agI = 118
	if guarded && uint64(uG+g0) >= m.MaxMem || !guarded && uint64(uG+g0)|(m.MemSize.Load()-uint64(uG+g0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uG+g0))) = uint8(agI)
	S3 = *(*int64)(unsafe.Add(a, uint64(c)))
	g1 = S3 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g1
	if uint64(S3) < 32767 {
		goto kz
	}
	Hk = g1
	goto cg
kj:
	uE = *(*int64)(unsafe.Add(a, uint64(b)))
	agF = 101
	if guarded && uint64(uE+gY) >= m.MaxMem || !guarded && uint64(uE+gY)|(m.MemSize.Load()-uint64(uE+gY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uE+gY))) = uint8(agF)
	S0 = *(*int64)(unsafe.Add(a, uint64(c)))
	gZ = S0 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = gZ
	if uint64(S0) < 32767 {
		goto kA
	}
	S1 = gZ
	goto kk
kB:
	uV = *(*int64)(unsafe.Add(a, uint64(b)))
	if MB != 0 {
		goto kC
	}
	ME = 16
kD:
	if guarded && uint64(uV+hc) >= m.MaxMem || !guarded && uint64(uV+hc)|(m.MemSize.Load()-uint64(uV+hc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uV+hc))) = uint8(ME)
	ax4 = *(*int64)(unsafe.Add(a, uint64(c)))
	Hm = ax4 + 1
	goto hG
hB:
	if 32768 <= uint64(ae) {
		goto kE
	}
	uP = *(*int64)(unsafe.Add(a, uint64(b)))
	MB = MA & 1
	if MB != 0 {
		goto kF
	}
	MC = 7
kG:
	if guarded && uint64(uP+ae) >= m.MaxMem || !guarded && uint64(uP+ae)|(m.MemSize.Load()-uint64(uP+ae+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uP+ae))) = uint8(MC)
	Tj = *(*int64)(unsafe.Add(a, uint64(c)))
	g9 = Tj + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = g9
	if uint64(Tj) <= 32766 {
		goto kH
	}
	Tl = g9
kI:
	ag2 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ag2)
	Hl = Tl
ch:
	ag5 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ag5)
	a7 = Hl
	goto S
kE:
	ag0 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ag0)
	a7 = ae
	goto S
kF:
	MC = 3
	goto kG
kJ:
	uR = *(*int64)(unsafe.Add(a, uint64(b)))
	ag3 = 128
	if guarded && uint64(uR+ha) >= m.MaxMem || !guarded && uint64(uR+ha)|(m.MemSize.Load()-uint64(uR+ha+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uR+ha))) = uint8(ag3)
	Tm = *(*int64)(unsafe.Add(a, uint64(c)))
	hb = Tm + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hb
	if 32766 < uint64(Tm) {
		Hl = hb
		goto ch
	}
	uS = *(*int64)(unsafe.Add(a, uint64(b)))
	ag4 = 128
	if guarded && uint64(uS+hb) >= m.MaxMem || !guarded && uint64(uS+hb)|(m.MemSize.Load()-uint64(uS+hb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uS+hb))) = uint8(ag4)
	Tn = *(*int64)(unsafe.Add(a, uint64(c)))
	hc = Tn + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hc
	if uint64(Tn) < 32767 {
		goto kB
	}
	Hl = hc
	goto ch
kH:
	uQ = *(*int64)(unsafe.Add(a, uint64(b)))
	ag1 = 0
	if guarded && uint64(uQ+g9) >= m.MaxMem || !guarded && uint64(uQ+g9)|(m.MemSize.Load()-uint64(uQ+g9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uQ+g9))) = uint8(ag1)
	Tk = *(*int64)(unsafe.Add(a, uint64(c)))
	ha = Tk + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ha
	if uint64(Tk) < 32767 {
		goto kJ
	}
	Tl = ha
	goto kI
hC:
	ag6 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ag6)
	a7 = ae
	goto S
hD:
	MD = 0
	goto hE
hF:
	ag7 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ag7)
	a7 = hd
	goto S
kC:
	ME = 4
	goto kD
as:
	ahF = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahF)
	du = vh
	A = vh
	goto bN
ar:
	ahw = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahw)
	vh = Hn
	goto as
kK:
	u7 = *(*int64)(unsafe.Add(a, uint64(b)))
	aht = 112
	if guarded && uint64(u7+n4) >= m.MaxMem || !guarded && uint64(u7+n4)|(m.MemSize.Load()-uint64(u7+n4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u7+n4))) = uint8(aht)
	ax6 = *(*int64)(unsafe.Add(a, uint64(c)))
	TA = ax6 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TA
	eK = TA
	goto hO
kL:
	u6 = *(*int64)(unsafe.Add(a, uint64(b)))
	ahr = 1
	if guarded && uint64(u6+n3) >= m.MaxMem || !guarded && uint64(u6+n3)|(m.MemSize.Load()-uint64(u6+n3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u6+n3))) = uint8(ahr)
	Tz = *(*int64)(unsafe.Add(a, uint64(c)))
	n4 = Tz + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = n4
	if uint64(Tz) < 32767 {
		goto kK
	}
	goto hN
kM:
	u5 = *(*int64)(unsafe.Add(a, uint64(b)))
	ahp = 101
	if guarded && uint64(u5+n2) >= m.MaxMem || !guarded && uint64(u5+n2)|(m.MemSize.Load()-uint64(u5+n2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u5+n2))) = uint8(ahp)
	Ty = *(*int64)(unsafe.Add(a, uint64(c)))
	n3 = Ty + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = n3
	if uint64(Ty) < 32767 {
		goto kL
	}
	goto hM
kN:
	u4 = *(*int64)(unsafe.Add(a, uint64(b)))
	ahn = 108
	if guarded && uint64(u4+n1) >= m.MaxMem || !guarded && uint64(u4+n1)|(m.MemSize.Load()-uint64(u4+n1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u4+n1))) = uint8(ahn)
	Tx = *(*int64)(unsafe.Add(a, uint64(c)))
	n2 = Tx + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = n2
	if uint64(Tx) < 32767 {
		goto kM
	}
	goto hL
kO:
	u3 = *(*int64)(unsafe.Add(a, uint64(b)))
	ahl = 98
	if guarded && uint64(u3+n0) >= m.MaxMem || !guarded && uint64(u3+n0)|(m.MemSize.Load()-uint64(u3+n0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u3+n0))) = uint8(ahl)
	Tw = *(*int64)(unsafe.Add(a, uint64(c)))
	n1 = Tw + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = n1
	if uint64(Tw) < 32767 {
		goto kN
	}
	goto hK
kP:
	u1 = *(*int64)(unsafe.Add(a, uint64(b)))
	ahi = 116
	if guarded && uint64(u1+nY) >= m.MaxMem || !guarded && uint64(u1+nY)|(m.MemSize.Load()-uint64(u1+nY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u1+nY))) = uint8(ahi)
	Tu = *(*int64)(unsafe.Add(a, uint64(c)))
	nZ = Tu + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = nZ
	if 32766 < uint64(Tu) {
		goto bM
	}
	u2 = *(*int64)(unsafe.Add(a, uint64(b)))
	ahj = 97
	if guarded && uint64(u2+nZ) >= m.MaxMem || !guarded && uint64(u2+nZ)|(m.MemSize.Load()-uint64(u2+nZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u2+nZ))) = uint8(ahj)
	Tv = *(*int64)(unsafe.Add(a, uint64(c)))
	n0 = Tv + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = n0
	if uint64(Tv) < 32767 {
		goto kO
	}
	goto bM
hJ:
	uZ = *(*int64)(unsafe.Add(a, uint64(b)))
	ahf = 118
	if guarded && uint64(uZ+nW) >= m.MaxMem || !guarded && uint64(uZ+nW)|(m.MemSize.Load()-uint64(uZ+nW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(uZ+nW))) = uint8(ahf)
	Ts = *(*int64)(unsafe.Add(a, uint64(c)))
	nX = Ts + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = nX
	if 32766 < uint64(Ts) {
		goto bL
	}
	u0 = *(*int64)(unsafe.Add(a, uint64(b)))
	ahg = 5
	if guarded && uint64(u0+nX) >= m.MaxMem || !guarded && uint64(u0+nX)|(m.MemSize.Load()-uint64(u0+nX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(u0+nX))) = uint8(ahg)
	Tt = *(*int64)(unsafe.Add(a, uint64(c)))
	nY = Tt + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = nY
	if uint64(Tt) < 32767 {
		goto kP
	}
	goto bL
hI:
	ahb = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahb)
	goto bK
hP:
	MF = 0
	goto hQ
hR:
	vh = dt
	goto as
hT:
	vg = *(*int64)(unsafe.Add(a, uint64(b)))
	ahE = 0
	if guarded && uint64(vg+hi) >= m.MaxMem || !guarded && uint64(vg+hi)|(m.MemSize.Load()-uint64(vg+hi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vg+hi))) = uint8(ahE)
	ax8 = *(*int64)(unsafe.Add(a, uint64(c)))
	TI = ax8 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TI
	du = TI
	A = dt
	goto bN
hS:
	ahz = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahz)
	vf = hf
	goto at
bO:
	ahH = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahH)
	ayb = *(*int64)(unsafe.Add(a, uint64(c)))
	Ho = ayb
	goto hW
hU:
	hj = du
	MG = sM
	goto hV
hX:
	TM = (n5 + 1) & 510
	eM = Ho
kQ:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint64(eM) <= 32767 {
		goto kR
	}
	ahJ = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahJ)
	eN = eM
kS:
	if 32768 <= uint64(eN) {
		goto kT
	}
	vl = *(*int64)(unsafe.Add(a, uint64(b)))
	ahL = 0
	if guarded && uint64(vl+eN) >= m.MaxMem || !guarded && uint64(vl+eN)|(m.MemSize.Load()-uint64(vl+eN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vl+eN))) = uint8(ahL)
	ayd = *(*int64)(unsafe.Add(a, uint64(c)))
	TO = ayd + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TO
	Hp = TO
kU:
	TP = TM - 2
	if TP != 0 {
		TM = TP
		eM = Hp
		goto kQ
	}
	dv = Hp
	goto hY
kR:
	vk = *(*int64)(unsafe.Add(a, uint64(b)))
	ahI = 0
	if guarded && uint64(vk+eM) >= m.MaxMem || !guarded && uint64(vk+eM)|(m.MemSize.Load()-uint64(vk+eM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vk+eM))) = uint8(ahI)
	ayc = *(*int64)(unsafe.Add(a, uint64(c)))
	TN = ayc + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TN
	eN = TN
	goto kS
kT:
	ahK = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahK)
	Hp = eN
	goto kU
hZ:
	ahM = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahM)
	bC = dv
	goto bP
kV:
	ahV = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahV)
	bD = bC
	goto bQ
h0:
	if 32767 < uint64(bC) {
		goto kV
	}
	vn = *(*int64)(unsafe.Add(a, uint64(b)))
	ahO = 1
	if guarded && uint64(vn+bC) >= m.MaxMem || !guarded && uint64(vn+bC)|(m.MemSize.Load()-uint64(vn+bC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vn+bC))) = uint8(ahO)
	ayf = *(*int64)(unsafe.Add(a, uint64(c)))
	TR = ayf + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TR
	Hq = TR
	goto h1
kW:
	vQ = *(*int64)(unsafe.Add(a, uint64(b)))
	aip = 0
	if guarded && uint64(vQ+hC) >= m.MaxMem || !guarded && uint64(vQ+hC)|(m.MemSize.Load()-uint64(vQ+hC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vQ+hC))) = uint8(aip)
	ayi = *(*int64)(unsafe.Add(a, uint64(c)))
	Uc = ayi + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Uc
	B = dw
	bE = Uc
	goto bS
h4:
	vM = *(*int64)(unsafe.Add(a, uint64(b)))
	ail = 128
	if guarded && uint64(vM+hy) >= m.MaxMem || !guarded && uint64(vM+hy)|(m.MemSize.Load()-uint64(vM+hy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vM+hy))) = uint8(ail)
	T9 = *(*int64)(unsafe.Add(a, uint64(c)))
	hA = T9 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hA
	if 32766 < uint64(T9) {
		vP = hA
		goto au
	}
	vN = *(*int64)(unsafe.Add(a, uint64(b)))
	aim = 128
	if guarded && uint64(vN+hA) >= m.MaxMem || !guarded && uint64(vN+hA)|(m.MemSize.Load()-uint64(vN+hA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vN+hA))) = uint8(aim)
	Ua = *(*int64)(unsafe.Add(a, uint64(c)))
	hB = Ua + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hB
	if 32766 < uint64(Ua) {
		vP = hB
		goto au
	}
	vO = *(*int64)(unsafe.Add(a, uint64(b)))
	ain = 128
	if guarded && uint64(vO+hB) >= m.MaxMem || !guarded && uint64(vO+hB)|(m.MemSize.Load()-uint64(vO+hB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vO+hB))) = uint8(ain)
	Ub = *(*int64)(unsafe.Add(a, uint64(c)))
	hC = Ub + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hC
	if uint64(Ub) < 32767 {
		goto kW
	}
	vP = hC
	goto au
bR:
	aik = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aik)
	B = Hr
	bE = Hr
	goto bS
T:
	aij = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aij)
	Hr = vL
	goto bR
v:
	aii = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aii)
	vL = hz
	goto T
C:
	aih = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aih)
	hz = n7
	goto v
U:
	aig = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aig)
	n7 = vK
	goto C
h2:
	if 32767 < uint64(bD) {
		hz = bD
		goto v
	}
	vt = *(*int64)(unsafe.Add(a, uint64(b)))
	ahX = 6
	if guarded && uint64(vt+bD) >= m.MaxMem || !guarded && uint64(vt+bD)|(m.MemSize.Load()-uint64(vt+bD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vt+bD))) = uint8(ahX)
	TS = *(*int64)(unsafe.Add(a, uint64(c)))
	hk = TS + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hk
	if 32767 <= uint64(TS) {
		goto kX
	}
	vu = *(*int64)(unsafe.Add(a, uint64(b)))
	ahZ = 6
	if guarded && uint64(vu+hk) >= m.MaxMem || !guarded && uint64(vu+hk)|(m.MemSize.Load()-uint64(vu+hk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vu+hk))) = uint8(ahZ)
	TT = *(*int64)(unsafe.Add(a, uint64(c)))
	hl = TT + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hl
	if 32766 < uint64(TT) {
		vK = hl
		goto U
	}
	vv = *(*int64)(unsafe.Add(a, uint64(b)))
	ah0 = 1
	if guarded && uint64(vv+hl) >= m.MaxMem || !guarded && uint64(vv+hl)|(m.MemSize.Load()-uint64(vv+hl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vv+hl))) = uint8(ah0)
	TU = *(*int64)(unsafe.Add(a, uint64(c)))
	hm = TU + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hm
	if 32766 < uint64(TU) {
		vK = hm
		goto U
	}
	vw = *(*int64)(unsafe.Add(a, uint64(b)))
	ah1 = 127
	if guarded && uint64(vw+hm) >= m.MaxMem || !guarded && uint64(vw+hm)|(m.MemSize.Load()-uint64(vw+hm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vw+hm))) = uint8(ah1)
	TV = *(*int64)(unsafe.Add(a, uint64(c)))
	hn = TV + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hn
	if 32766 < uint64(TV) {
		n7 = hn
		goto C
	}
	vx = *(*int64)(unsafe.Add(a, uint64(b)))
	ah2 = 1
	if guarded && uint64(vx+hn) >= m.MaxMem || !guarded && uint64(vx+hn)|(m.MemSize.Load()-uint64(vx+hn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vx+hn))) = uint8(ah2)
	TW = *(*int64)(unsafe.Add(a, uint64(c)))
	ho = TW + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ho
	if 32766 < uint64(TW) {
		n7 = ho
		goto C
	}
	vy = *(*int64)(unsafe.Add(a, uint64(b)))
	ah3 = 65
	if guarded && uint64(vy+ho) >= m.MaxMem || !guarded && uint64(vy+ho)|(m.MemSize.Load()-uint64(vy+ho+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vy+ho))) = uint8(ah3)
	TX = *(*int64)(unsafe.Add(a, uint64(c)))
	hp = TX + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hp
	if 32766 < uint64(TX) {
		hz = hp
		goto v
	}
	vz = *(*int64)(unsafe.Add(a, uint64(b)))
	ah4 = 0
	if guarded && uint64(vz+hp) >= m.MaxMem || !guarded && uint64(vz+hp)|(m.MemSize.Load()-uint64(vz+hp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vz+hp))) = uint8(ah4)
	TY = *(*int64)(unsafe.Add(a, uint64(c)))
	hq = TY + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hq
	if 32766 < uint64(TY) {
		hz = hq
		goto v
	}
	vA = *(*int64)(unsafe.Add(a, uint64(b)))
	ah5 = 11
	if guarded && uint64(vA+hq) >= m.MaxMem || !guarded && uint64(vA+hq)|(m.MemSize.Load()-uint64(vA+hq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vA+hq))) = uint8(ah5)
	ayh = *(*int64)(unsafe.Add(a, uint64(c)))
	TZ = ayh + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = TZ
	eO = TZ
	goto h3
kX:
	ahY = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ahY)
	vK = hk
	goto U
w:
	aiy = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aiy)
	hK = hI
	C = hJ
	goto h8
bU:
	aix = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aix)
	hI = Ul
	hJ = Um
	goto w
bT:
	Ul = Hs
	Um = Hs
	goto bU
h5:
	if 32768 <= uint64(bE) {
		Hs = bE
		goto bT
	}
	vR = *(*int64)(unsafe.Add(a, uint64(b)))
	aiq = sM | 128
	if guarded && uint64(vR+bE) >= m.MaxMem || !guarded && uint64(vR+bE)|(m.MemSize.Load()-uint64(vR+bE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vR+bE))) = uint8(aiq)
	ayj = *(*int64)(unsafe.Add(a, uint64(c)))
	Ud = ayj + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Ud
	eP = Ud
	MH = base.I32_wrap_i64(int64(uint64(n6) >> 7))
	goto h6
h7:
	hI = ar
	hJ = ar
	goto w
h9:
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[53]))) = 1
	goto ia
kY:
	v0 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiC = 1
	if guarded && uint64(v0+n8) >= m.MaxMem || !guarded && uint64(v0+n8)|(m.MemSize.Load()-uint64(v0+n8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v0+n8))) = uint8(aiC)
	Uo = *(*int64)(unsafe.Add(a, uint64(c)))
	n9 = Uo + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = n9
	if 32766 < uint64(Uo) {
		goto av
	}
	v1 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiD = 80
	if guarded && uint64(v1+n9) >= m.MaxMem || !guarded && uint64(v1+n9)|(m.MemSize.Load()-uint64(v1+n9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v1+n9))) = uint8(aiD)
	Up = *(*int64)(unsafe.Add(a, uint64(c)))
	oa = Up + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oa
	if 32766 < uint64(Up) {
		goto av
	}
	v2 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiE = 4
	if guarded && uint64(v2+oa) >= m.MaxMem || !guarded && uint64(v2+oa)|(m.MemSize.Load()-uint64(v2+oa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v2+oa))) = uint8(aiE)
	Uq = *(*int64)(unsafe.Add(a, uint64(c)))
	ob = Uq + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ob
	if 32766 < uint64(Uq) {
		goto av
	}
	v3 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiF = 64
	if guarded && uint64(v3+ob) >= m.MaxMem || !guarded && uint64(v3+ob)|(m.MemSize.Load()-uint64(v3+ob+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v3+ob))) = uint8(aiF)
	ayl = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = ayl + 1
	goto id
ib:
	vZ = *(*int64)(unsafe.Add(a, uint64(b)))
	aiA = 32
	if guarded && uint64(vZ+hK) >= m.MaxMem || !guarded && uint64(vZ+hK)|(m.MemSize.Load()-uint64(vZ+hK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(vZ+hK))) = uint8(aiA)
	Un = *(*int64)(unsafe.Add(a, uint64(c)))
	n8 = Un + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = n8
	if uint64(Un) < 32767 {
		goto kY
	}
	goto ic
ie:
	hL = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if 32767 < uint64(hL) {
		Hv = hL
		goto ci
	}
	v4 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiJ = 66
	if guarded && uint64(v4+hL) >= m.MaxMem || !guarded && uint64(v4+hL)|(m.MemSize.Load()-uint64(v4+hL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v4+hL))) = uint8(aiJ)
	Ur = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hM = Ur + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hM
	if 32767 <= uint64(Ur) {
		goto kZ
	}
	v5 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiL = 0
	if guarded && uint64(v5+hM) >= m.MaxMem || !guarded && uint64(v5+hM)|(m.MemSize.Load()-uint64(v5+hM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v5+hM))) = uint8(aiL)
	Us = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hN = Us + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hN
	if 32766 < uint64(Us) {
		v8 = hN
		goto aA
	}
	v6 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiM = 66
	if guarded && uint64(v6+hN) >= m.MaxMem || !guarded && uint64(v6+hN)|(m.MemSize.Load()-uint64(v6+hN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v6+hN))) = uint8(aiM)
	Ut = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hO = Ut + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hO
	if 32766 < uint64(Ut) {
		v8 = hO
		goto aA
	}
	v7 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiN = 0
	if guarded && uint64(v7+hO) >= m.MaxMem || !guarded && uint64(v7+hO)|(m.MemSize.Load()-uint64(v7+hO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v7+hO))) = uint8(aiN)
	Uu = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hP = Uu + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hP
	if uint64(Uu) < 32767 {
		goto k0
	}
	v8 = hP
aA:
	aiO = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aiO)
	Ht = v8
cj:
	aiR = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aiR)
	Hu = Ht
ck:
	aiU = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aiU)
	Hv = Hu
ci:
	aiY = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aiY)
	UC = Hv
k1:
	aiZ = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aiZ)
	wg = UC
k2:
	sO = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[65])))
	if 128 <= uint32(sO) {
		goto k3
	}
	hW = wg
	MK = sO
k4:
	if 32768 <= uint64(hW) {
		goto aB
	}
	wi = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(wi+hW) >= m.MaxMem || !guarded && uint64(wi+hW)|(m.MemSize.Load()-uint64(wi+hW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wi+hW))) = uint8(MK)
	UF = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oc = UF + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oc
	if 32766 < uint64(UF) {
		goto aB
	}
	wj = *(*int64)(unsafe.Add(a, uint64(b)))
	ai2 = 26
	if guarded && uint64(wj+oc) >= m.MaxMem || !guarded && uint64(wj+oc)|(m.MemSize.Load()-uint64(wj+oc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wj+oc))) = uint8(ai2)
	ayo = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ayo + 1
	goto bV
k5:
	wd = *(*int64)(unsafe.Add(a, uint64(b)))
	aiV = 66
	if guarded && uint64(wd+hT) >= m.MaxMem || !guarded && uint64(wd+hT)|(m.MemSize.Load()-uint64(wd+hT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wd+hT))) = uint8(aiV)
	Uz = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hU = Uz + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hU
	if 32766 < uint64(Uz) {
		Hv = hU
		goto ci
	}
	we = *(*int64)(unsafe.Add(a, uint64(b)))
	aiW = 0
	if guarded && uint64(we+hU) >= m.MaxMem || !guarded && uint64(we+hU)|(m.MemSize.Load()-uint64(we+hU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(we+hU))) = uint8(aiW)
	UA = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hV = UA + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hV
	if 32766 < uint64(UA) {
		UC = hV
		goto k1
	}
	wf = *(*int64)(unsafe.Add(a, uint64(b)))
	aiX = 16
	if guarded && uint64(wf+hV) >= m.MaxMem || !guarded && uint64(wf+hV)|(m.MemSize.Load()-uint64(wf+hV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wf+hV))) = uint8(aiX)
	aym = *(*int64)(unsafe.Add(a, uint64(b)+8))
	UB = aym + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = UB
	wg = UB
	goto k2
k6:
	wb = *(*int64)(unsafe.Add(a, uint64(b)))
	aiS = 66
	if guarded && uint64(wb+hR) >= m.MaxMem || !guarded && uint64(wb+hR)|(m.MemSize.Load()-uint64(wb+hR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wb+hR))) = uint8(aiS)
	Ux = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hS = Ux + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hS
	if 32766 < uint64(Ux) {
		Hu = hS
		goto ck
	}
	wc = *(*int64)(unsafe.Add(a, uint64(b)))
	aiT = 0
	if guarded && uint64(wc+hS) >= m.MaxMem || !guarded && uint64(wc+hS)|(m.MemSize.Load()-uint64(wc+hS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wc+hS))) = uint8(aiT)
	Uy = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hT = Uy + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hT
	if uint64(Uy) < 32767 {
		goto k5
	}
	Hu = hT
	goto ck
k0:
	v9 = *(*int64)(unsafe.Add(a, uint64(b)))
	aiP = 66
	if guarded && uint64(v9+hP) >= m.MaxMem || !guarded && uint64(v9+hP)|(m.MemSize.Load()-uint64(v9+hP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v9+hP))) = uint8(aiP)
	Uv = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hQ = Uv + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hQ
	if 32766 < uint64(Uv) {
		Ht = hQ
		goto cj
	}
	wa = *(*int64)(unsafe.Add(a, uint64(b)))
	aiQ = 0
	if guarded && uint64(wa+hQ) >= m.MaxMem || !guarded && uint64(wa+hQ)|(m.MemSize.Load()-uint64(wa+hQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wa+hQ))) = uint8(aiQ)
	Uw = *(*int64)(unsafe.Add(a, uint64(b)+8))
	hR = Uw + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = hR
	if uint64(Uw) < 32767 {
		goto k6
	}
	Ht = hR
	goto cj
kZ:
	aiK = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aiK)
	v8 = hM
	goto aA
aB:
	ai3 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(ai3)
	goto bV
k3:
	if 32767 < uint64(wg) {
		goto aB
	}
	eQ = wg
	Hw = base.I64_extend_i32_u(sO)
	MI = sO
k7:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint64(eQ) <= 32767 {
		goto k8
	}
	ai1 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(ai1)
	Hx = eQ
k9:
	UE = int64(uint64(Hw) >> 7)
	MJ = base.I32_wrap_i64(UE)
	if base.B2i32(uint64(Hw) < 16384) == 0 {
		eQ = Hx
		Hw = UE
		MI = MJ
		goto k7
	}
	hW = Hx
	MK = MJ
	goto k4
k8:
	wh = *(*int64)(unsafe.Add(a, uint64(b)))
	ai0 = MI | 128
	if guarded && uint64(wh+eQ) >= m.MaxMem || !guarded && uint64(wh+eQ)|(m.MemSize.Load()-uint64(wh+eQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wh+eQ))) = uint8(ai0)
	ayn = *(*int64)(unsafe.Add(a, uint64(b)+8))
	UD = ayn + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = UD
	Hx = UD
	goto k9
ig:
	eR = UG
	wk = 0
la:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 32768 <= uint64(eR) {
		od = eR
		goto V
	}
	wl = *(*int64)(unsafe.Add(a, uint64(b)))
	ai4 = 66
	if guarded && uint64(wl+eR) >= m.MaxMem || !guarded && uint64(wl+eR)|(m.MemSize.Load()-uint64(wl+eR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wl+eR))) = uint8(ai4)
	UH = *(*int64)(unsafe.Add(a, uint64(c)))
	hX = UH + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hX
	if 32766 < uint64(UH) {
		Hy = hX
		goto cl
	}
	wm = *(*int64)(unsafe.Add(a, uint64(b)))
	ai5 = 0
	if guarded && uint64(wm+hX) >= m.MaxMem || !guarded && uint64(wm+hX)|(m.MemSize.Load()-uint64(wm+hX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wm+hX))) = uint8(ai5)
	UI = *(*int64)(unsafe.Add(a, uint64(c)))
	hY = UI + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hY
	if 32766 < uint64(UI) {
		Hy = hY
		goto cl
	}
	wn = *(*int64)(unsafe.Add(a, uint64(b)))
	ai6 = 66
	if guarded && uint64(wn+hY) >= m.MaxMem || !guarded && uint64(wn+hY)|(m.MemSize.Load()-uint64(wn+hY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wn+hY))) = uint8(ai6)
	UJ = *(*int64)(unsafe.Add(a, uint64(c)))
	hZ = UJ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = hZ
	if uint64(UJ) < 32767 {
		goto lb
	}
	Hy = hZ
cl:
	ML = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ML)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ML)
	od = Hy
V:
	ajc = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajc)
	UT = wk + 1
	UU = od
lc:
	ajf = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajf)
	oe = UT
	dx = UU
ld:
	MM = base.I32_wrap_i64(oe)
	if 127 <= uint64(wk) {
		goto le
	}
	eS = dx
	MN = MM
lf:
	if 32768 <= uint64(eS) {
		Hz = eS
		goto aC
	}
	wv = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(wv+eS) >= m.MaxMem || !guarded && uint64(wv+eS)|(m.MemSize.Load()-uint64(wv+eS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wv+eS))) = uint8(MN)
	UW = *(*int64)(unsafe.Add(a, uint64(c)))
	h5 = UW + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h5
	if 32766 < uint64(UW) {
		Hz = h5
		goto aC
	}
	ww = *(*int64)(unsafe.Add(a, uint64(b)))
	ajh = 26
	if guarded && uint64(ww+h5) >= m.MaxMem || !guarded && uint64(ww+h5)|(m.MemSize.Load()-uint64(ww+h5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ww+h5))) = uint8(ajh)
	ayr = *(*int64)(unsafe.Add(a, uint64(c)))
	UX = ayr + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = UX
	HA = UX
lg:
	if oe != n5 {
		eR = HA
		wk = oe
		goto la
	}
	eT = HA
	goto ih
lh:
	ws = *(*int64)(unsafe.Add(a, uint64(b)))
	ajd = 0
	if guarded && uint64(ws+h3) >= m.MaxMem || !guarded && uint64(ws+h3)|(m.MemSize.Load()-uint64(ws+h3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ws+h3))) = uint8(ajd)
	UP = *(*int64)(unsafe.Add(a, uint64(c)))
	UQ = 1
	h4 = UP + UQ
	*(*int64)(unsafe.Add(a, uint64(c))) = h4
	UR = wk + UQ
	if 32766 < uint64(UP) {
		UT = UR
		UU = h4
		goto lc
	}
	wt = *(*int64)(unsafe.Add(a, uint64(b)))
	aje = 16
	if guarded && uint64(wt+h4) >= m.MaxMem || !guarded && uint64(wt+h4)|(m.MemSize.Load()-uint64(wt+h4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wt+h4))) = uint8(aje)
	ayp = *(*int64)(unsafe.Add(a, uint64(c)))
	US = ayp + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = US
	oe = UR
	dx = US
	goto ld
lb:
	wo = *(*int64)(unsafe.Add(a, uint64(b)))
	ai7 = 0
	if guarded && uint64(wo+hZ) >= m.MaxMem || !guarded && uint64(wo+hZ)|(m.MemSize.Load()-uint64(wo+hZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wo+hZ))) = uint8(ai7)
	UK = *(*int64)(unsafe.Add(a, uint64(c)))
	h0 = UK + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h0
	if uint64(UK) <= 32766 {
		goto li
	}
	UM = h0
lj:
	ai9 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ai9)
	od = UM
	goto V
lk:
	wq = *(*int64)(unsafe.Add(a, uint64(b)))
	aja = 0
	if guarded && uint64(wq+h1) >= m.MaxMem || !guarded && uint64(wq+h1)|(m.MemSize.Load()-uint64(wq+h1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wq+h1))) = uint8(aja)
	UN = *(*int64)(unsafe.Add(a, uint64(c)))
	h2 = UN + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h2
	if 32766 < uint64(UN) {
		od = h2
		goto V
	}
	wr = *(*int64)(unsafe.Add(a, uint64(b)))
	ajb = 66
	if guarded && uint64(wr+h2) >= m.MaxMem || !guarded && uint64(wr+h2)|(m.MemSize.Load()-uint64(wr+h2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wr+h2))) = uint8(ajb)
	UO = *(*int64)(unsafe.Add(a, uint64(c)))
	h3 = UO + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h3
	if uint64(UO) < 32767 {
		goto lh
	}
	od = h3
	goto V
li:
	wp = *(*int64)(unsafe.Add(a, uint64(b)))
	ai8 = 66
	if guarded && uint64(wp+h0) >= m.MaxMem || !guarded && uint64(wp+h0)|(m.MemSize.Load()-uint64(wp+h0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wp+h0))) = uint8(ai8)
	UL = *(*int64)(unsafe.Add(a, uint64(c)))
	h1 = UL + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h1
	if uint64(UL) < 32767 {
		goto lk
	}
	UM = h1
	goto lj
aC:
	aji = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aji)
	HA = Hz
	goto lg
le:
	if 32768 <= uint64(dx) {
		Hz = dx
		goto aC
	}
	wu = *(*int64)(unsafe.Add(a, uint64(b)))
	ajg = MM | 128
	if guarded && uint64(wu+dx) >= m.MaxMem || !guarded && uint64(wu+dx)|(m.MemSize.Load()-uint64(wu+dx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wu+dx))) = uint8(ajg)
	ayq = *(*int64)(unsafe.Add(a, uint64(c)))
	UV = ayq + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = UV
	eS = UV
	MN = base.I32_wrap_i64(int64(uint64(oe) >> 7))
	goto lf
ll:
	wy = *(*int64)(unsafe.Add(a, uint64(b)))
	ajl = 0
	if guarded && uint64(wy+h6) >= m.MaxMem || !guarded && uint64(wy+h6)|(m.MemSize.Load()-uint64(wy+h6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wy+h6))) = uint8(ajl)
	U0 = *(*int64)(unsafe.Add(a, uint64(c)))
	h7 = U0 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h7
	if 32766 < uint64(U0) {
		HB = h7
		goto bW
	}
	wz = *(*int64)(unsafe.Add(a, uint64(b)))
	ajm = 15
	if guarded && uint64(wz+h7) >= m.MaxMem || !guarded && uint64(wz+h7)|(m.MemSize.Load()-uint64(wz+h7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wz+h7))) = uint8(ajm)
	U1 = *(*int64)(unsafe.Add(a, uint64(c)))
	h8 = U1 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h8
	if 32766 < uint64(U1) {
		HB = h8
		goto bW
	}
	wA = *(*int64)(unsafe.Add(a, uint64(b)))
	ajn = 11
	if guarded && uint64(wA+h8) >= m.MaxMem || !guarded && uint64(wA+h8)|(m.MemSize.Load()-uint64(wA+h8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wA+h8))) = uint8(ajn)
	ays = *(*int64)(unsafe.Add(a, uint64(c)))
	U2 = ays + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = U2
	dy = U2
	goto ik
ii:
	wx = *(*int64)(unsafe.Add(a, uint64(b)))
	ajj = 66
	if guarded && uint64(wx+eT) >= m.MaxMem || !guarded && uint64(wx+eT)|(m.MemSize.Load()-uint64(wx+eT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wx+eT))) = uint8(ajj)
	UY = *(*int64)(unsafe.Add(a, uint64(c)))
	h6 = UY + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = h6
	if uint64(UY) < 32767 {
		goto ll
	}
	UZ = h6
	goto ij
im:
	wD = *(*int64)(unsafe.Add(a, uint64(b)))
	ajv = 36
	if guarded && uint64(wD+ia) >= m.MaxMem || !guarded && uint64(wD+ia)|(m.MemSize.Load()-uint64(wD+ia+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wD+ia))) = uint8(ajv)
	U5 = *(*int64)(unsafe.Add(a, uint64(c)))
	ib = U5 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ib
	if 32767 <= uint64(U5) {
		goto lm
	}
	wE = *(*int64)(unsafe.Add(a, uint64(b)))
	ajx = 0
	if guarded && uint64(wE+ib) >= m.MaxMem || !guarded && uint64(wE+ib)|(m.MemSize.Load()-uint64(wE+ib+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wE+ib))) = uint8(ajx)
	ayt = *(*int64)(unsafe.Add(a, uint64(c)))
	U6 = ayt + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = U6
	of = U6
	goto aw
il:
	ajr = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajr)
	HC = dy
	goto bX
lm:
	ajw = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajw)
	of = ib
	goto aw
in:
	U7 = z
	eU = of
ln:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if 32767 < uint64(eU) {
		Va = eU
		goto cm
	}
	wF = *(*int64)(unsafe.Add(a, uint64(b)))
	ajy = 2
	if guarded && uint64(wF+eU) >= m.MaxMem || !guarded && uint64(wF+eU)|(m.MemSize.Load()-uint64(wF+eU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wF+eU))) = uint8(ajy)
	U8 = *(*int64)(unsafe.Add(a, uint64(c)))
	ic = U8 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ic
	if 32766 < uint64(U8) {
		Va = ic
		goto cm
	}
	wG = *(*int64)(unsafe.Add(a, uint64(b)))
	ajz = 64
	if guarded && uint64(wG+ic) >= m.MaxMem || !guarded && uint64(wG+ic)|(m.MemSize.Load()-uint64(wG+ic+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wG+ic))) = uint8(ajz)
	ayu = *(*int64)(unsafe.Add(a, uint64(c)))
	U9 = ayu + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = U9
	HD = U9
lo:
	ajB = *(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[30]))) = ajB + 1
	Vb = U7 - 1
	if Vb != 0 {
		U7 = Vb
		eU = HD
		goto ln
	}
	eV = HD
	goto io
cm:
	ajA = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajA)
	HD = Va
	goto lo
ip:
	*(*int32)(unsafe.Add(a, uint64(k)+uint64(_consts[53]))) = 1
	goto iq
bY:
	ajF = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ajF)
	dz = Ve
	goto ir
iu:
	wO = *(*int64)(unsafe.Add(a, uint64(b)))
	ajM = 224
	if guarded && uint64(wO+ih) >= m.MaxMem || !guarded && uint64(wO+ih)|(m.MemSize.Load()-uint64(wO+ih+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wO+ih))) = uint8(ajM)
	Vj = *(*int64)(unsafe.Add(a, uint64(c)))
	ii = Vj + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ii
	if 32766 < uint64(Vj) {
		wR = ii
		goto ay
	}
	wP = *(*int64)(unsafe.Add(a, uint64(b)))
	ajN = 182
	if guarded && uint64(wP+ii) >= m.MaxMem || !guarded && uint64(wP+ii)|(m.MemSize.Load()-uint64(wP+ii+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wP+ii))) = uint8(ajN)
	Vk = *(*int64)(unsafe.Add(a, uint64(c)))
	ij = Vk + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ij
	if 32767 <= uint64(Vk) {
		wR = ij
		goto ay
	}
	wQ = *(*int64)(unsafe.Add(a, uint64(b)))
	ajO = 4
	if guarded && uint64(wQ+ij) >= m.MaxMem || !guarded && uint64(wQ+ij)|(m.MemSize.Load()-uint64(wQ+ij+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wQ+ij))) = uint8(ajO)
	ayx = *(*int64)(unsafe.Add(a, uint64(c)))
	Vl = ayx + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Vl
	dA = Vl
	goto iv
is:
	if 32767 < uint64(dz) {
		wN = dz
		goto ax
	}
	wJ = *(*int64)(unsafe.Add(a, uint64(b)))
	ajH = 167
	if guarded && uint64(wJ+dz) >= m.MaxMem || !guarded && uint64(wJ+dz)|(m.MemSize.Load()-uint64(wJ+dz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wJ+dz))) = uint8(ajH)
	ayw = *(*int64)(unsafe.Add(a, uint64(c)))
	Vf = ayw + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Vf
	eW = Vf
	goto it
lp:
	w0 = *(*int64)(unsafe.Add(a, uint64(b)))
	aj3 = 255
	if guarded && uint64(w0+iq) >= m.MaxMem || !guarded && uint64(w0+iq)|(m.MemSize.Load()-uint64(w0+iq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w0+iq))) = uint8(aj3)
	Vu = *(*int64)(unsafe.Add(a, uint64(c)))
	ir = Vu + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ir
	if 32766 < uint64(Vu) {
		Vy = ir
		goto iz
	}
	w1 = *(*int64)(unsafe.Add(a, uint64(b)))
	aj4 = 1
	if guarded && uint64(w1+ir) >= m.MaxMem || !guarded && uint64(w1+ir)|(m.MemSize.Load()-uint64(w1+ir+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w1+ir))) = uint8(aj4)
	Vv = *(*int64)(unsafe.Add(a, uint64(c)))
	is = Vv + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = is
	if 32767 <= uint64(Vv) {
		Vz = is
		goto iA
	}
	w2 = *(*int64)(unsafe.Add(a, uint64(b)))
	aj5 = 113
	if guarded && uint64(w2+is) >= m.MaxMem || !guarded && uint64(w2+is)|(m.MemSize.Load()-uint64(w2+is+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w2+is))) = uint8(aj5)
	Vw = *(*int64)(unsafe.Add(a, uint64(c)))
	it = Vw + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = it
	if 32766 < uint64(Vw) {
		VA = it
		goto iB
	}
	w3 = *(*int64)(unsafe.Add(a, uint64(b)))
	aj6 = 14
	if guarded && uint64(w3+it) >= m.MaxMem || !guarded && uint64(w3+it)|(m.MemSize.Load()-uint64(w3+it+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w3+it))) = uint8(aj6)
	ayz = *(*int64)(unsafe.Add(a, uint64(c)))
	Vx = ayz + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Vx
	og = Vx
	goto iC
lq:
	wY = *(*int64)(unsafe.Add(a, uint64(b)))
	aj0 = 118
	if guarded && uint64(wY+io) >= m.MaxMem || !guarded && uint64(wY+io)|(m.MemSize.Load()-uint64(wY+io+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wY+io))) = uint8(aj0)
	Vs = *(*int64)(unsafe.Add(a, uint64(c)))
	ip = Vs + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ip
	if 32766 < uint64(Vs) {
		HH = ip
		goto b2
	}
	wZ = *(*int64)(unsafe.Add(a, uint64(b)))
	aj1 = 65
	if guarded && uint64(wZ+ip) >= m.MaxMem || !guarded && uint64(wZ+ip)|(m.MemSize.Load()-uint64(wZ+ip+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wZ+ip))) = uint8(aj1)
	Vt = *(*int64)(unsafe.Add(a, uint64(c)))
	iq = Vt + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iq
	if uint64(Vt) < 32767 {
		goto lp
	}
	HH = iq
	goto b2
lr:
	wW = *(*int64)(unsafe.Add(a, uint64(b)))
	ajX = 65
	if guarded && uint64(wW+im) >= m.MaxMem || !guarded && uint64(wW+im)|(m.MemSize.Load()-uint64(wW+im+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wW+im))) = uint8(ajX)
	Vq = *(*int64)(unsafe.Add(a, uint64(c)))
	in = Vq + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = in
	if 32766 < uint64(Vq) {
		HG = in
		goto b1
	}
	wX = *(*int64)(unsafe.Add(a, uint64(b)))
	ajY = 16
	if guarded && uint64(wX+in) >= m.MaxMem || !guarded && uint64(wX+in)|(m.MemSize.Load()-uint64(wX+in+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wX+in))) = uint8(ajY)
	Vr = *(*int64)(unsafe.Add(a, uint64(c)))
	io = Vr + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = io
	if uint64(Vr) < 32767 {
		goto lq
	}
	HG = io
	goto b1
iy:
	wU = *(*int64)(unsafe.Add(a, uint64(b)))
	ajU = 2
	if guarded && uint64(wU+ik) >= m.MaxMem || !guarded && uint64(wU+ik)|(m.MemSize.Load()-uint64(wU+ik+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wU+ik))) = uint8(ajU)
	Vo = *(*int64)(unsafe.Add(a, uint64(c)))
	il = Vo + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = il
	if 32766 < uint64(Vo) {
		HF = il
		goto b0
	}
	wV = *(*int64)(unsafe.Add(a, uint64(b)))
	ajV = 48
	if guarded && uint64(wV+il) >= m.MaxMem || !guarded && uint64(wV+il)|(m.MemSize.Load()-uint64(wV+il+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wV+il))) = uint8(ajV)
	Vp = *(*int64)(unsafe.Add(a, uint64(c)))
	im = Vp + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = im
	if uint64(Vp) < 32767 {
		goto lr
	}
	HF = im
	goto b0
iw:
	if 32767 < uint64(dA) {
		HE = dA
		goto bZ
	}
	wS = *(*int64)(unsafe.Add(a, uint64(b)))
	ajR = 167
	if guarded && uint64(wS+dA) >= m.MaxMem || !guarded && uint64(wS+dA)|(m.MemSize.Load()-uint64(wS+dA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(wS+dA))) = uint8(ajR)
	ayy = *(*int64)(unsafe.Add(a, uint64(c)))
	Vm = ayy + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Vm
	eX = Vm
	goto ix
b3:
	akc = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akc)
	HK = VE
	goto iF
iD:
	if 32767 < uint64(og) {
		VE = og
		goto b3
	}
	HI = z
	eY = og
	MP = MO
ls:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint64(eY) <= 32767 {
		goto lt
	}
	akb = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akb)
	HJ = eY
lu:
	VC = int64(uint64(HI) >> 7)
	MQ = base.I32_wrap_i64(VC)
	if base.B2i32(uint64(HI) < 16384) == 0 {
		HI = VC
		eY = HJ
		MP = MQ
		goto ls
	}
	eZ = HJ
	MR = MQ
	goto iE
lt:
	w4 = *(*int64)(unsafe.Add(a, uint64(b)))
	aka = MP | 128
	if guarded && uint64(w4+eY) >= m.MaxMem || !guarded && uint64(w4+eY)|(m.MemSize.Load()-uint64(w4+eY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w4+eY))) = uint8(aka)
	ayA = *(*int64)(unsafe.Add(a, uint64(c)))
	VB = ayA + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = VB
	HJ = VB
	goto lu
b5:
	aki = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aki)
	l = k
	HP = bx
	HQ = cj
	FK = b9
	FL = bf
	HR = ck
	HS = nP
	VQ = VP
	HT = cl
	n = q
	HU = dm
	HV = cm
	HW = i
	HX = bz
	HY = cn
	HZ = t
	H0 = eB
	H1 = co
	H2 = a5
	H3 = ah
	H4 = cp
	H5 = a6
	H6 = cq
	H7 = cr
	H8 = cs
	H9 = ct
	Ia = cu
	Ib = gy
	Ic = cv
	Id = cw
	Ie = cx
	If = cy
	Ig = cz
	Ih = cA
	Ii = cB
	Ij = cC
	Ik = cD
	Il = cE
	Im = cF
	In = cG
	Io = cH
	Ip = cI
	Iq = cJ
	Ir = cK
	Is = cL
	It = cM
	Iu = cN
	Iv = cO
	Iw = cP
	Ix = cQ
	Iy = cR
	Iz = cS
	IA = cT
	IB = cU
	IC = cV
	ID = cW
	IE = cX
	IF = cY
	IG = cZ
	IH = c0
	II = c1
	IJ = c2
	IK = c3
	IL = c4
	IM = c5
	IN = c6
	IO = c7
	IP = c8
	IQ = c9
	IR = da
	IS = db
	FM = sI
	FN = bg
	FO = f2
	FP = ca
	FQ = cb
	FR = cc
	goto iQ
iG:
	VL = -1
	w9 = HK
	MX = 255
	goto iM
b4:
	akf = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akf)
	w8 = VI
	goto iK
iI:
	if 32767 < uint64(oh) {
		VI = oh
		goto b4
	}
	HL = oi
	e0 = oh
	MT = MS
lv:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint64(e0) <= 32767 {
		goto lw
	}
	ake = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ake)
	HM = e0
lx:
	VG = int64(uint64(HL) >> 7)
	MU = base.I32_wrap_i64(VG)
	if base.B2i32(uint64(HL) < 16384) == 0 {
		HL = VG
		e0 = HM
		MT = MU
		goto lv
	}
	e1 = HM
	MV = MU
	goto iJ
lw:
	w6 = *(*int64)(unsafe.Add(a, uint64(b)))
	akd = MT | 128
	if guarded && uint64(w6+e0) >= m.MaxMem || !guarded && uint64(w6+e0)|(m.MemSize.Load()-uint64(w6+e0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(w6+e0))) = uint8(akd)
	ayC = *(*int64)(unsafe.Add(a, uint64(c)))
	VF = ayC + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = VF
	HM = VF
	goto lx
iO:
	xa = *(*int64)(unsafe.Add(a, uint64(b)))
	akg = MY | 128
	if guarded && uint64(xa+e2) >= m.MaxMem || !guarded && uint64(xa+e2)|(m.MemSize.Load()-uint64(xa+e2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xa+e2))) = uint8(akg)
	ayE = *(*int64)(unsafe.Add(a, uint64(c)))
	VM = ayE + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = VM
	HO = VM
	goto iP
iR:
	ayG = *(*int64)(unsafe.Add(a, uint64(c)))
	iD = ayG
	goto jf
az:
	akp = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akp)
	iw = IT
	goto iU
iT:
	akj = 0
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+int64(_consts[33]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+uint64(_consts[28]))) = uint8(akj)
	akk = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = akk - 1
	IT = e4
	goto az
iV:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 1
	goto iW
b6:
	akt = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akt)
	goto iX
iY:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 2
	goto iZ
b7:
	akx = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akx)
	e5 = VY
	goto i0
i1:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 3
	goto i2
ly:
	xk = *(*int64)(unsafe.Add(a, uint64(b)))
	akB = 3
	if guarded && uint64(xk+iz) >= m.MaxMem || !guarded && uint64(xk+iz)|(m.MemSize.Load()-uint64(xk+iz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xk+iz))) = uint8(akB)
	V1 = *(*int64)(unsafe.Add(a, uint64(c)))
	iA = V1 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iA
	if guarded && uint64(S+dC) >= m.MaxMem || !guarded && uint64(S+dC)|(m.MemSize.Load()-uint64(S+dC+1)) >= 1<<48 {
		panic(oob{})
	}
	ayL = int64(*(*uint8)(unsafe.Add(a, uint64(S+dC))))
	V2 = ayL << 48
	if 32766 < uint64(V1) {
		V4 = V2
		V5 = iA
		goto i5
	}
	xl = *(*int64)(unsafe.Add(a, uint64(b)))
	akC = 66
	if guarded && uint64(xl+iA) >= m.MaxMem || !guarded && uint64(xl+iA)|(m.MemSize.Load()-uint64(xl+iA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xl+iA))) = uint8(akC)
	ayM = *(*int64)(unsafe.Add(a, uint64(c)))
	V3 = ayM + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = V3
	V6 = V2
	V7 = V3
	goto i6
i3:
	xj = *(*int64)(unsafe.Add(a, uint64(b)))
	akz = 32
	if guarded && uint64(xj+e5) >= m.MaxMem || !guarded && uint64(xj+e5)|(m.MemSize.Load()-uint64(xj+e5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xj+e5))) = uint8(akz)
	VZ = *(*int64)(unsafe.Add(a, uint64(c)))
	iz = VZ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iz
	if uint64(VZ) < 32767 {
		goto ly
	}
	V0 = iz
	goto i4
i7:
	xn = *(*int64)(unsafe.Add(a, uint64(b)))
	akE = FS | 128
	if guarded && uint64(xn+dD) >= m.MaxMem || !guarded && uint64(xn+dD)|(m.MemSize.Load()-uint64(xn+dD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xn+dD))) = uint8(akE)
	ayN = *(*int64)(unsafe.Add(a, uint64(c)))
	V8 = ayN + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = V8
	bF = V8
	goto i8
b9:
	akI = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akI)
	as = Wb
	goto i9
D:
	akR = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akR)
	xx = ok
	goto ca
ja:
	if uint64(as) <= 32767 {
		goto lz
	}
	akL = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akL)
	dE = as
lA:
	if guarded && uint64(S+dB) >= m.MaxMem || !guarded && uint64(S+dB)|(m.MemSize.Load()-uint64(S+dB+1)) >= 1<<48 {
		panic(oob{})
	}
	Wd = int64(*(*uint8)(unsafe.Add(a, uint64(S+dB))))
	We = Wd + 1
	M1 = base.I32_wrap_i64(We)
	if 127 <= uint64(Wd) {
		goto lB
	}
	e6 = dE
	M2 = M1
lC:
	if 32767 < uint64(e6) {
		ok = e6
		goto D
	}
	xs = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(xs+e6) >= m.MaxMem || !guarded && uint64(xs+e6)|(m.MemSize.Load()-uint64(xs+e6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xs+e6))) = uint8(M2)
	ayR = *(*int64)(unsafe.Add(a, uint64(c)))
	Wg = ayR + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Wg
	xx = Wg
	goto ca
lz:
	xq = *(*int64)(unsafe.Add(a, uint64(b)))
	akK = 18
	if guarded && uint64(xq+as) >= m.MaxMem || !guarded && uint64(xq+as)|(m.MemSize.Load()-uint64(xq+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xq+as))) = uint8(akK)
	ayP = *(*int64)(unsafe.Add(a, uint64(c)))
	Wc = ayP + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Wc
	dE = Wc
	goto lA
lB:
	if 32768 <= uint64(dE) {
		ok = dE
		goto D
	}
	xr = *(*int64)(unsafe.Add(a, uint64(b)))
	akM = M1 | 128
	if guarded && uint64(xr+dE) >= m.MaxMem || !guarded && uint64(xr+dE)|(m.MemSize.Load()-uint64(xr+dE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xr+dE))) = uint8(akM)
	ayQ = *(*int64)(unsafe.Add(a, uint64(c)))
	Wf = ayQ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Wf
	e6 = Wf
	M2 = base.I32_wrap_i64(int64(uint64(We) >> 7))
	goto lC
jb:
	xt = *(*int64)(unsafe.Add(a, uint64(b)))
	akN = 16
	if guarded && uint64(xt+as) >= m.MaxMem || !guarded && uint64(xt+as)|(m.MemSize.Load()-uint64(xt+as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xt+as))) = uint8(akN)
	ayS = *(*int64)(unsafe.Add(a, uint64(c)))
	Wh = ayS + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Wh
	dF = Wh
	goto jc
jd:
	if 32768 <= uint64(dF) {
		ok = dF
		goto D
	}
	xu = *(*int64)(unsafe.Add(a, uint64(b)))
	akP = FT | 128
	if guarded && uint64(xu+dF) >= m.MaxMem || !guarded && uint64(xu+dF)|(m.MemSize.Load()-uint64(xu+dF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xu+dF))) = uint8(akP)
	ayT = *(*int64)(unsafe.Add(a, uint64(c)))
	Wi = ayT + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Wi
	e7 = Wi
	M4 = int32(uint32(FT) >> 7)
	goto je
jg:
	akS = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(akS)
	goto cb
jh:
	M5 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	M6 = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	M7 = int32(*(*uint8)(unsafe.Add(a, _consts[3])))
	at = n + 128
	ol = 0
lD:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if Mh == 0 {
		goto lE
	}
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(at))) = 0
	Wu = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+120)) = Wu
	I3 = Wu
cn:
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+int64(_consts[29]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = 0
	x = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21])))
	if 32768 <= uint64(x) {
		goto lF
	}
	xH = *(*int64)(unsafe.Add(a, uint64(b)))
	alf = 128
	if guarded && uint64(xH+x) >= m.MaxMem || !guarded && uint64(xH+x)|(m.MemSize.Load()-uint64(xH+x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xH+x))) = uint8(alf)
	Wv = *(*int64)(unsafe.Add(a, uint64(c)))
	oq = Wv + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oq
	if 32767 <= uint64(Wv) {
		goto lG
	}
	xI = *(*int64)(unsafe.Add(a, uint64(b)))
	alg = 128
	if guarded && uint64(xI+oq) >= m.MaxMem || !guarded && uint64(xI+oq)|(m.MemSize.Load()-uint64(xI+oq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xI+oq))) = uint8(alg)
	Ww = *(*int64)(unsafe.Add(a, uint64(c)))
	or = Ww + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = or
	if 32766 < uint64(Ww) {
		goto co
	}
	xJ = *(*int64)(unsafe.Add(a, uint64(b)))
	alh = 128
	if guarded && uint64(xJ+or) >= m.MaxMem || !guarded && uint64(xJ+or)|(m.MemSize.Load()-uint64(xJ+or+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xJ+or))) = uint8(alh)
	Wx = *(*int64)(unsafe.Add(a, uint64(c)))
	os = Wx + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = os
	if 32766 < uint64(Wx) {
		goto co
	}
	xK = *(*int64)(unsafe.Add(a, uint64(b)))
	ali = 128
	if guarded && uint64(xK+os) >= m.MaxMem || !guarded && uint64(xK+os)|(m.MemSize.Load()-uint64(xK+os+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xK+os))) = uint8(ali)
	Wy = *(*int64)(unsafe.Add(a, uint64(c)))
	ot = Wy + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ot
	if uint64(Wy) < 32767 {
		goto lH
	}
co:
	alj = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(alj)
aD:
	iH = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if 32768 <= uint64(iH) {
		goto lI
	}
	xM = *(*int64)(unsafe.Add(a, uint64(b)))
	all = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[52]))))
	if all != 0 {
		goto lJ
	}
	NN = 1
lK:
	if guarded && uint64(xM+iH) >= m.MaxMem || !guarded && uint64(xM+iH)|(m.MemSize.Load()-uint64(xM+iH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xM+iH))) = uint8(NN)
	Wz = *(*int64)(unsafe.Add(a, uint64(b)+8))
	dH = Wz + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = dH
	a8 = b + 4660
	if uint64(Wz) < 32767 {
		goto lL
	}
	WA = dH
	iI = a8
lM:
	alm = 0
	if guarded && uint64(iI) >= m.MaxMem || !guarded && uint64(iI)|(m.MemSize.Load()-uint64(iI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(iI))) = uint8(alm)
	I4 = WA
	bj = iI
cp:
	*(*int64)(unsafe.Add(a, uint64(b)+32)) = I4
	oy = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if uint64(oy) <= 32767 {
		goto lN
	}
	alv = 0
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bj))) = uint8(alv)
lO:
	alw = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[52]))))
	if alw != 0 {
		goto lP
	}
cq:
	alN = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if alN == 0 {
		goto lQ
	}
lR:
	iM = *(*int64)(unsafe.Add(a, uint64(c)))
	if 32767 < uint64(iM) {
		I5 = iM
		goto cr
	}
	x5 = *(*int64)(unsafe.Add(a, uint64(b)))
	alO = 32
	if guarded && uint64(x5+iM) >= m.MaxMem || !guarded && uint64(x5+iM)|(m.MemSize.Load()-uint64(x5+iM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x5+iM))) = uint8(alO)
	WQ = *(*int64)(unsafe.Add(a, uint64(c)))
	iN = WQ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iN
	if 32767 <= uint64(WQ) {
		I5 = iN
		goto cr
	}
	x6 = *(*int64)(unsafe.Add(a, uint64(b)))
	alP = 1
	if guarded && uint64(x6+iN) >= m.MaxMem || !guarded && uint64(x6+iN)|(m.MemSize.Load()-uint64(x6+iN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x6+iN))) = uint8(alP)
	WR = *(*int64)(unsafe.Add(a, uint64(c)))
	iO = WR + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iO
	if uint64(WR) < 32767 {
		goto lS
	}
	I5 = iO
cr:
	alQ = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(alQ)
	I6 = I5
cs:
	alT = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = alT + 1
	alU = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(alU)
	yc = I6
aE:
	al0 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(al0)
	WZ = yc
lT:
	al3 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(al3)
	fb = WZ
lU:
	al4 = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = al4 - 1
	al5 = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(al5) < 3 {
		goto lV
	}
lW:
	if uint64(fb) <= 32767 {
		goto lX
	}
	W1 = fb
lY:
	FU = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FU)
	oI = W1
W:
	amg = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amg)
	Xc = oI
lZ:
	amh = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amh)
	fc = Xc
l0:
	ami = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(ami) < 3 {
		goto l1
	}
l2:
	if uint64(fc) <= 32767 {
		goto l3
	}
	Xe = fc
l4:
	amk = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amk)
	I7 = Xe
ct:
	amn = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amn)
	I8 = I7
cu:
	amr = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amr)
	fd = I8
l5:
	ams = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(ams) < 8 {
		goto l6
	}
l7:
	if 32767 < uint64(fd) {
		Xm = fd
		goto cv
	}
	yu = *(*int64)(unsafe.Add(a, uint64(b)))
	amt = 33
	if guarded && uint64(yu+fd) >= m.MaxMem || !guarded && uint64(yu+fd)|(m.MemSize.Load()-uint64(yu+fd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yu+fd))) = uint8(amt)
	Xk = *(*int64)(unsafe.Add(a, uint64(c)))
	i8 = Xk + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i8
	if 32766 < uint64(Xk) {
		Xm = i8
		goto cv
	}
	yv = *(*int64)(unsafe.Add(a, uint64(b)))
	amu = 8
	if guarded && uint64(yv+i8) >= m.MaxMem || !guarded && uint64(yv+i8)|(m.MemSize.Load()-uint64(yv+i8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yv+i8))) = uint8(amu)
	azh = *(*int64)(unsafe.Add(a, uint64(c)))
	Xl = azh + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Xl
	fe = Xl
l8:
	amw = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if amw == 0 {
		goto l9
	}
ma:
	if 32767 < uint64(fe) {
		Xp = fe
		goto cw
	}
	yw = *(*int64)(unsafe.Add(a, uint64(b)))
	amx = 32
	if guarded && uint64(yw+fe) >= m.MaxMem || !guarded && uint64(yw+fe)|(m.MemSize.Load()-uint64(yw+fe+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yw+fe))) = uint8(amx)
	Xn = *(*int64)(unsafe.Add(a, uint64(c)))
	i9 = Xn + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i9
	if 32766 < uint64(Xn) {
		Xp = i9
		goto cw
	}
	yx = *(*int64)(unsafe.Add(a, uint64(b)))
	amy = 1
	if guarded && uint64(yx+i9) >= m.MaxMem || !guarded && uint64(yx+i9)|(m.MemSize.Load()-uint64(yx+i9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yx+i9))) = uint8(amy)
	azi = *(*int64)(unsafe.Add(a, uint64(c)))
	Xo = azi + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Xo
	dI = Xo
mb:
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+int64(_consts[34]))) >= 1<<48 {
		panic(oob{})
	}
	amA = int32(*(*uint8)(unsafe.Add(a, uint64(l)+uint64(_consts[33]))))
	if amA != 0 {
		goto mc
	}
	ff = dI
md:
	if 32767 < uint64(ff) {
		yC = ff
		goto aF
	}
	yz = *(*int64)(unsafe.Add(a, uint64(b)))
	amC = 41
	if guarded && uint64(yz+ff) >= m.MaxMem || !guarded && uint64(yz+ff)|(m.MemSize.Load()-uint64(yz+ff+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yz+ff))) = uint8(amC)
	Xr = *(*int64)(unsafe.Add(a, uint64(c)))
	ja = Xr + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ja
	if 32766 < uint64(Xr) {
		yC = ja
		goto aF
	}
	yA = *(*int64)(unsafe.Add(a, uint64(b)))
	amD = 3
	if guarded && uint64(yA+ja) >= m.MaxMem || !guarded && uint64(yA+ja)|(m.MemSize.Load()-uint64(yA+ja+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yA+ja))) = uint8(amD)
	Xs = *(*int64)(unsafe.Add(a, uint64(c)))
	jb = Xs + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jb
	if 32767 <= uint64(Xs) {
		yG = jb
		goto aG
	}
	yB = *(*int64)(unsafe.Add(a, uint64(b)))
	amE = 128
	if guarded && uint64(yB+jb) >= m.MaxMem || !guarded && uint64(yB+jb)|(m.MemSize.Load()-uint64(yB+jb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yB+jb))) = uint8(amE)
	Xt = *(*int64)(unsafe.Add(a, uint64(c)))
	jc = Xt + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jc
	if uint64(Xt) <= 32766 {
		goto me
	}
	yC = jc
aF:
	amF = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amF)
	yG = yC
aG:
	amJ = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amJ)
	fg = yG
mf:
	amK = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(amK) < 9 {
		goto mg
	}
mh:
	if 32767 < uint64(fg) {
		Xz = fg
		goto cx
	}
	yH = *(*int64)(unsafe.Add(a, uint64(b)))
	amL = 33
	if guarded && uint64(yH+fg) >= m.MaxMem || !guarded && uint64(yH+fg)|(m.MemSize.Load()-uint64(yH+fg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yH+fg))) = uint8(amL)
	Xx = *(*int64)(unsafe.Add(a, uint64(c)))
	jf = Xx + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jf
	if 32766 < uint64(Xx) {
		Xz = jf
		goto cx
	}
	yI = *(*int64)(unsafe.Add(a, uint64(b)))
	amM = 9
	if guarded && uint64(yI+jf) >= m.MaxMem || !guarded && uint64(yI+jf)|(m.MemSize.Load()-uint64(yI+jf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yI+jf))) = uint8(amM)
	azl = *(*int64)(unsafe.Add(a, uint64(c)))
	Xy = azl + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Xy
	fh = Xy
mi:
	amO = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(amO) < 3 {
		goto mj
	}
mk:
	if 32768 <= uint64(fh) {
		goto ml
	}
	yJ = *(*int64)(unsafe.Add(a, uint64(b)))
	amP = 32
	if guarded && uint64(yJ+fh) >= m.MaxMem || !guarded && uint64(yJ+fh)|(m.MemSize.Load()-uint64(yJ+fh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yJ+fh))) = uint8(amP)
	XA = *(*int64)(unsafe.Add(a, uint64(c)))
	jg = XA + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jg
	if uint64(XA) < 32767 {
		goto mm
	}
	XC = jg
mn:
	NP = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NP)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NP)
	oJ = XC
X:
	amW = 0
	*(*uint8)(unsafe.Add(a, uint64(l)+uint64(_consts[28]))) = uint8(amW)
	amX = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = amX + 1
	XJ = oJ
mo:
	am0 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(am0)
	XM = XJ
mp:
	am3 = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(am3)
	fi = XM
mq:
	am4 = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(am4) < 3 {
		goto mr
	}
ms:
	if uint64(fi) <= 32767 {
		goto mt
	}
	XO = fi
mu:
	sU = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sU)
	oK = XO
Y:
	ang = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ang)
	X1 = oK
mv:
	anh = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anh)
	fj = X1
mw:
	ani = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(ani) < 11 {
		goto mx
	}
my:
	if 32768 <= uint64(fj) {
		goto mz
	}
	y2 = *(*int64)(unsafe.Add(a, uint64(b)))
	ank = 33
	if guarded && uint64(y2+fj) >= m.MaxMem || !guarded && uint64(y2+fj)|(m.MemSize.Load()-uint64(y2+fj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y2+fj))) = uint8(ank)
	X2 = *(*int64)(unsafe.Add(a, uint64(c)))
	jx = X2 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jx
	if 32767 <= uint64(X2) {
		I9 = jx
		goto aH
	}
	y3 = *(*int64)(unsafe.Add(a, uint64(b)))
	anl = 11
	if guarded && uint64(y3+jx) >= m.MaxMem || !guarded && uint64(y3+jx)|(m.MemSize.Load()-uint64(y3+jx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y3+jx))) = uint8(anl)
	X3 = *(*int64)(unsafe.Add(a, uint64(c)))
	jy = X3 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jy
	if 32766 < uint64(X3) {
		I9 = jy
		goto aH
	}
	y4 = *(*int64)(unsafe.Add(a, uint64(b)))
	anm = 11
	if guarded && uint64(y4+jy) >= m.MaxMem || !guarded && uint64(y4+jy)|(m.MemSize.Load()-uint64(y4+jy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y4+jy))) = uint8(anm)
	azo = *(*int64)(unsafe.Add(a, uint64(c)))
	X4 = azo + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = X4
	jz = X4
mA:
	ano = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = ano - 1
	anp = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(anp) < 3 {
		goto mB
	}
mC:
	if uint64(jz) <= 32767 {
		goto mD
	}
mE:
	mU = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(mU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(mU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(mU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(mU)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(mU)
E:
	anB = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anB)
mF:
	anE = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anE)
	azq = *(*int64)(unsafe.Add(a, uint64(c)))
	fk = azq
mG:
	if uint64(fk) <= 32767 {
		goto mH
	}
	anG = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anG)
	jA = fk
mI:
	anH = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(anH) < 3 {
		goto mJ
	}
mK:
	if 32767 < uint64(jA) {
		goto cy
	}
	zh = *(*int64)(unsafe.Add(a, uint64(b)))
	anI = 33
	if guarded && uint64(zh+jA) >= m.MaxMem || !guarded && uint64(zh+jA)|(m.MemSize.Load()-uint64(zh+jA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zh+jA))) = uint8(anI)
	Yh = *(*int64)(unsafe.Add(a, uint64(c)))
	oV = Yh + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oV
	if 32766 < uint64(Yh) {
		goto cy
	}
	zi = *(*int64)(unsafe.Add(a, uint64(b)))
	anJ = 3
	if guarded && uint64(zi+oV) >= m.MaxMem || !guarded && uint64(zi+oV)|(m.MemSize.Load()-uint64(zi+oV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zi+oV))) = uint8(anJ)
	azs = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = azs + 1
mL:
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	anL = *(*int32)(unsafe.Add(a, uint64(at)))
	if !guarded && uint64(n+144)|(m.MemSize.Load()-uint64(n+144+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n+144))) = anL
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+128)) >= 1<<48 {
		panic(oob{})
	}
	azt = *(*int64)(unsafe.Add(a, uint64(n)+120))
	*(*int64)(unsafe.Add(a, uint64(n)+136)) = azt
	*(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[54]))) = n + 120
	m.StepsLeft = f - 1
	Fn17779(m, b, n+136)
	a = m.M
	f = m.StepsLeft
	oW = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21])))
	if 32767 < uint64(oW) {
		goto cz
	}
	zj = *(*int64)(unsafe.Add(a, uint64(b)))
	anM = 2
	if guarded && uint64(zj+oW) >= m.MaxMem || !guarded && uint64(zj+oW)|(m.MemSize.Load()-uint64(zj+oW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zj+oW))) = uint8(anM)
	Yi = *(*int64)(unsafe.Add(a, uint64(c)))
	oX = Yi + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oX
	if 32766 < uint64(Yi) {
		goto cz
	}
	zk = *(*int64)(unsafe.Add(a, uint64(b)))
	anN = 64
	if guarded && uint64(zk+oX) >= m.MaxMem || !guarded && uint64(zk+oX)|(m.MemSize.Load()-uint64(zk+oX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zk+oX))) = uint8(anN)
	azu = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = azu + 1
mM:
	anP = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = anP + 1
	m.StepsLeft = f - 1
	Fn17786(m, b, l, W, n+104, I3)
	a = m.M
	f = m.StepsLeft
	oY = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21])))
	if uint64(oY) <= 32767 {
		goto mN
	}
	anR = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anR)
mO:
	anS = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = anS - 1
	anT = *(*int32)(unsafe.Add(a, uint64(at)))
	if !guarded && uint64(n+160)|(m.MemSize.Load()-uint64(n+160+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(n+160))) = anT
	azw = *(*int64)(unsafe.Add(a, uint64(n)+120))
	*(*int64)(unsafe.Add(a, uint64(n)+152)) = azw
	m.StepsLeft = f - 1
	Fn17787(m, b, n+152)
	a = m.M
	f = m.StepsLeft
	jB = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if 32767 < uint64(jB) {
		Yl = jB
		goto cA
	}
	zm = *(*int64)(unsafe.Add(a, uint64(b)))
	anU = 32
	if guarded && uint64(zm+jB) >= m.MaxMem || !guarded && uint64(zm+jB)|(m.MemSize.Load()-uint64(zm+jB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zm+jB))) = uint8(anU)
	Yj = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jC = Yj + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jC
	if 32766 < uint64(Yj) {
		Yl = jC
		goto cA
	}
	zn = *(*int64)(unsafe.Add(a, uint64(b)))
	anV = 0
	if guarded && uint64(zn+jC) >= m.MaxMem || !guarded && uint64(zn+jC)|(m.MemSize.Load()-uint64(zn+jC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zn+jC))) = uint8(anV)
	azx = *(*int64)(unsafe.Add(a, uint64(b)+8))
	Yk = azx + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = Yk
	dJ = Yk
mP:
	anX = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[55]))))
	if anX == 0 {
		dK = dJ
		goto cB
	}
	if uint64(dJ) <= 32767 {
		goto mQ
	}
	anZ = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(anZ)
	dK = dJ
cB:
	an0 = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[57])))
	if uint32(an0) < 4 {
		goto mR
	}
mS:
	if 32767 < uint64(dK) {
		Yp = dK
		goto cC
	}
	zp = *(*int64)(unsafe.Add(a, uint64(b)))
	an1 = 32
	if guarded && uint64(zp+dK) >= m.MaxMem || !guarded && uint64(zp+dK)|(m.MemSize.Load()-uint64(zp+dK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zp+dK))) = uint8(an1)
	Yn = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jD = Yn + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jD
	if 32766 < uint64(Yn) {
		Yp = jD
		goto cC
	}
	zq = *(*int64)(unsafe.Add(a, uint64(b)))
	an2 = 4
	if guarded && uint64(zq+jD) >= m.MaxMem || !guarded && uint64(zq+jD)|(m.MemSize.Load()-uint64(zq+jD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zq+jD))) = uint8(an2)
	azz = *(*int64)(unsafe.Add(a, uint64(b)+8))
	Yo = azz + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = Yo
	fl = Yo
mT:
	an4 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[58]))))
	if an4 == 0 {
		jK = fl
		goto cD
	}
	if 32768 <= uint64(fl) {
		goto mU
	}
	zr = *(*int64)(unsafe.Add(a, uint64(b)))
	an5 = 66
	if guarded && uint64(zr+fl) >= m.MaxMem || !guarded && uint64(zr+fl)|(m.MemSize.Load()-uint64(zr+fl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zr+fl))) = uint8(an5)
	Yq = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oZ = Yq + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oZ
	jE = b + 4660
	if uint64(Yq) < 32767 {
		goto mV
	}
	jF = jE
mW:
	an6 = 0
	if guarded && uint64(jF) >= m.MaxMem || !guarded && uint64(jF)|(m.MemSize.Load()-uint64(jF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(jF))) = uint8(an6)
	jG = jF
mX:
	an8 = 0
	if guarded && uint64(jG) >= m.MaxMem || !guarded && uint64(jG)|(m.MemSize.Load()-uint64(jG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(jG))) = uint8(an8)
	jH = jG
mY:
	aoa = 0
	if guarded && uint64(jH) >= m.MaxMem || !guarded && uint64(jH)|(m.MemSize.Load()-uint64(jH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(jH))) = uint8(aoa)
	jI = jH
mZ:
	aoc = 0
	if guarded && uint64(jI) >= m.MaxMem || !guarded && uint64(jI)|(m.MemSize.Load()-uint64(jI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(jI))) = uint8(aoc)
	jJ = jI
m0:
	aog = 0
	if guarded && uint64(jJ) >= m.MaxMem || !guarded && uint64(jJ)|(m.MemSize.Load()-uint64(jJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(jJ))) = uint8(aog)
	o5 = jJ
m1:
	aoh = 0
	if guarded && uint64(o5) >= m.MaxMem || !guarded && uint64(o5)|(m.MemSize.Load()-uint64(o5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o5))) = uint8(aoh)
Z:
	aom = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aom)
m2:
	aon = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[57])))
	if aon == 0 {
		goto m3
	}
m4:
	jL = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if 32767 < uint64(jL) {
		YC = jL
		goto cE
	}
	zC = *(*int64)(unsafe.Add(a, uint64(b)))
	aoo = 32
	if guarded && uint64(zC+jL) >= m.MaxMem || !guarded && uint64(zC+jL)|(m.MemSize.Load()-uint64(zC+jL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zC+jL))) = uint8(aoo)
	YA = *(*int64)(unsafe.Add(a, uint64(b)+8))
	jM = YA + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = jM
	if 32766 < uint64(YA) {
		YC = jM
		goto cE
	}
	zD = *(*int64)(unsafe.Add(a, uint64(b)))
	aop = 1
	if guarded && uint64(zD+jM) >= m.MaxMem || !guarded && uint64(zD+jM)|(m.MemSize.Load()-uint64(zD+jM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zD+jM))) = uint8(aop)
	azC = *(*int64)(unsafe.Add(a, uint64(b)+8))
	YB = azC + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = YB
	dL = YB
m5:
	aor = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[55]))))
	if aor == 0 {
		fm = dL
		goto cF
	}
	if uint64(dL) <= 32767 {
		goto m6
	}
	aot = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aot)
	fm = dL
cF:
	aou = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[57])))
	if uint32(aou) < 9 {
		goto m7
	}
m8:
	if 32768 <= uint64(fm) {
		goto m9
	}
	zF = *(*int64)(unsafe.Add(a, uint64(b)))
	aow = 32
	if guarded && uint64(zF+fm) >= m.MaxMem || !guarded && uint64(zF+fm)|(m.MemSize.Load()-uint64(zF+fm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zF+fm))) = uint8(aow)
	YE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o9 = YE + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o9
	if 32767 <= uint64(YE) {
		goto aI
	}
	zG = *(*int64)(unsafe.Add(a, uint64(b)))
	aox = 9
	if guarded && uint64(zG+o9) >= m.MaxMem || !guarded && uint64(zG+o9)|(m.MemSize.Load()-uint64(zG+o9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zG+o9))) = uint8(aox)
	YF = *(*int64)(unsafe.Add(a, uint64(b)+8))
	pa = YF + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pa
	if 32766 < uint64(YF) {
		goto aI
	}
	zH = *(*int64)(unsafe.Add(a, uint64(b)))
	aoy = 55
	if guarded && uint64(zH+pa) >= m.MaxMem || !guarded && uint64(zH+pa)|(m.MemSize.Load()-uint64(zH+pa+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zH+pa))) = uint8(aoy)
	YG = *(*int64)(unsafe.Add(a, uint64(b)+8))
	pb = YG + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pb
	if uint64(YG) < 32767 {
		goto na
	}
aI:
	aoz = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aoz)
	fo = b + 4660
aJ:
	aoG = 0
	if guarded && uint64(fo) >= m.MaxMem || !guarded && uint64(fo)|(m.MemSize.Load()-uint64(fo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fo))) = uint8(aoG)
nb:
	m.StepsLeft = f - 1
	Fn17790(m, b, 1032768, bg|base.B2i32(uint64(nP) <= uint64(ap))^1)
	a = m.M
	f = m.StepsLeft
	aoH = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(aoH) < 3 {
		goto nc
	}
nd:
	jN = *(*int64)(unsafe.Add(a, uint64(c)))
	if 32767 < uint64(jN) {
		Ja = jN
		goto cG
	}
	zN = *(*int64)(unsafe.Add(a, uint64(b)))
	aoI = 32
	if guarded && uint64(zN+jN) >= m.MaxMem || !guarded && uint64(zN+jN)|(m.MemSize.Load()-uint64(zN+jN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zN+jN))) = uint8(aoI)
	YL = *(*int64)(unsafe.Add(a, uint64(c)))
	jO = YL + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jO
	if 32767 <= uint64(YL) {
		Ja = jO
		goto cG
	}
	zO = *(*int64)(unsafe.Add(a, uint64(b)))
	aoJ = 3
	if guarded && uint64(zO+jO) >= m.MaxMem || !guarded && uint64(zO+jO)|(m.MemSize.Load()-uint64(zO+jO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zO+jO))) = uint8(aoJ)
	YM = *(*int64)(unsafe.Add(a, uint64(c)))
	jP = YM + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jP
	if uint64(YM) < 32767 {
		goto ne
	}
	Ja = jP
cG:
	aoK = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aoK)
	Jb = Ja
cH:
	aoO = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aoO)
	jS = Jb
nf:
	aoP = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53])))
	if uint32(aoP) < 5 {
		goto ng
	}
nh:
	if uint64(jS) <= 32767 {
		goto ni
	}
nj:
	aoR = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aoR)
cI:
	aoV = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(aoV)
nk:
	aoW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))))
	if aoW != 0 {
		goto nl
	}
nm:
	ao6 = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if ao6 != 0 {
		goto nn
	}
no:
	YT = ol + 1
	if YT != n5 {
		ol = YT
		goto lD
	}
	goto ji
lE:
	xE = 0
	if z != 1 {
		goto np
	}
	iF = xE
	dG = xE
nq:
	if z&1 == 0 {
		on = dG
		goto cJ
	}
	if guarded && uint64(iF+(W+232)) >= m.MaxMem || !guarded && uint64(iF+(W+232))|(m.MemSize.Load()-uint64(iF+(W+232)+1)) >= 1<<48 {
		panic(oob{})
	}
	ayZ = int64(*(*uint8)(unsafe.Add(a, uint64(iF+(W+232)))))
	if ol != ayZ {
		on = dG
		goto cJ
	}
	if guarded && uint64(n+104+dG) >= m.MaxMem || !guarded && uint64(n+104+dG)|(m.MemSize.Load()-uint64(n+104+dG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n+104+dG))) = uint8(iF)
	on = dG + 1
cJ:
	if guarded && uint64(at) >= m.MaxMem || !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(at))) = 0
	IX = 0
	if guarded && uint64(n) >= m.MaxMem || !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+128)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(n)+120)) = IX
	if on == IX {
		I3 = IX
		goto cn
	}
	ay0 = *(*int64)(unsafe.Add(a, uint64(W)))
	ak0 = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+152)) >= 1<<48 {
		panic(oob{})
	}
	IY = *(*int64)(unsafe.Add(a, uint64(l)+144))
	sR = 0
	ak1 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+130)))
	ak2 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+129)))
	ak3 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+128)))
	if guarded {
		if uint64(n)+104 >= m.MaxMem {
			panic(oob{})
		}
	}
	oo = 0
	M8 = sR
	M9 = sR
	Na = ak1
	Nb = ak2
	Nc = ak3
	Nd = sR
	Ne = sR
nr:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(n+104+oo)|(m.MemSize.Load()-uint64(n+104+oo+1)) >= 1<<48 {
		panic(oob{})
	}
	xF = int64(*(*uint8)(unsafe.Add(a, uint64(n+104+oo))))
	if guarded && uint64(W+160+xF<<2) >= m.MaxMem || !guarded && uint64(W+160+xF<<2)|(m.MemSize.Load()-uint64(W+160+xF<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	ay1 = int64(*(*uint32)(unsafe.Add(a, uint64(W+160+xF<<2))))
	fa = ay0 + 674064 + ay1*56
	if guarded && uint64(fa) >= m.MaxMem || !guarded && uint64(fa)|(m.MemSize.Load()-uint64(fa+36)) >= 1<<48 {
		panic(oob{})
	}
	IZ = int64(*(*uint32)(unsafe.Add(a, uint64(fa)+32)))
	if uint64(IY) <= uint64(IZ) {
		goto ns
	}
	Wo = IZ
nt:
	if !guarded && uint64(fa)|(m.MemSize.Load()-uint64(fa+38)) >= 1<<48 {
		panic(oob{})
	}
	I0 = int64(*(*uint16)(unsafe.Add(a, uint64(fa)+36)))
	if I0 != 0 {
		goto nu
	}
nv:
	sS = 0
	Nv = sS
	Nw = M5
	Nx = M7
	Ny = M6
	Nz = sS
	NA = sS
	NB = sS
nw:
	NC = Nv | M9
	*(*uint16)(unsafe.Add(a, uint64(n)+126)) = uint16(NC)
	ND = NA | Nd
	*(*uint16)(unsafe.Add(a, uint64(n)+124)) = uint16(ND)
	NE = Nz | Ne
	*(*uint16)(unsafe.Add(a, uint64(n)+122)) = uint16(NE)
	NF = M8 | NB
	*(*uint16)(unsafe.Add(a, uint64(n)+120)) = uint16(NF)
	gb = 1
	NG = Nw & gb
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+175)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n)+174)) = uint8(NG)
	NH = NG | Na
	alb = NH & gb
	*(*uint8)(unsafe.Add(a, uint64(n)+130)) = uint8(alb)
	NI = Ny & gb
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+177)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n)+176)) = uint8(NI)
	NJ = NI | Nb
	alc = NJ & gb
	*(*uint8)(unsafe.Add(a, uint64(n)+129)) = uint8(alc)
	NK = Nx & gb
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+179)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n)+178)) = uint8(NK)
	NL = NK | Nc
	ald = NL & gb
	*(*uint8)(unsafe.Add(a, uint64(n)+128)) = uint8(ald)
	Wt = oo + 1
	if Wt != on {
		oo = Wt
		M8 = NF
		M9 = NC
		Na = NH
		Nb = NJ
		Nc = NL
		Nd = ND
		Ne = NE
		goto nr
	}
	I3 = on
	goto cn
np:
	if guarded {
		if uint64(i)+304 >= m.MaxMem {
			panic(oob{})
		}
	}
	om = xE
	e8 = xE
nx:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	iE = om + W
	if !guarded && uint64(iE+232)|(m.MemSize.Load()-uint64(iE+232+1)) >= 1<<48 {
		panic(oob{})
	}
	ayW = int64(*(*uint8)(unsafe.Add(a, uint64(iE+232))))
	if ayW == ol {
		goto ny
	}
	e9 = e8
nz:
	if !guarded && uint64(iE+233)|(m.MemSize.Load()-uint64(iE+233+1)) >= 1<<48 {
		panic(oob{})
	}
	ayX = int64(*(*uint8)(unsafe.Add(a, uint64(iE+233))))
	if ayX == ol {
		goto nA
	}
	IV = e9
nB:
	IW = om + 2
	if z&-2 != IW {
		om = IW
		e8 = IV
		goto nx
	}
	iF = IW
	dG = IV
	goto nq
ny:
	if guarded && uint64(n+104+e8) >= m.MaxMem || !guarded && uint64(n+104+e8)|(m.MemSize.Load()-uint64(n+104+e8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n+104+e8))) = uint8(om)
	e9 = e8 + 1
	goto nz
nA:
	Wn = 1
	ayY = om + Wn
	if guarded && uint64(n+104+e9) >= m.MaxMem || !guarded && uint64(n+104+e9)|(m.MemSize.Load()-uint64(n+104+e9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(n+104+e9))) = uint8(ayY)
	IV = e9 + Wn
	goto nB
ns:
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+176)) >= 1<<48 {
		panic(oob{})
	}
	ay2 = *(*int64)(unsafe.Add(a, uint64(l)+168))
	Wo = ay2&(IZ-IY) + IY
	goto nt
cK:
	sT = 0
	Wr = Wq
	I2 = I1
	Nh = sT
	Ni = M5
	Nj = M7
	Nk = M6
	Nl = sT
	Nm = sT
	Nn = sT
nC:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	m.StepsLeft = f - 1
	Fn17775(m, n+180, I2)
	a = m.M
	f = m.StepsLeft
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+188)) >= 1<<48 {
		panic(oob{})
	}
	ak4 = int32(*(*uint16)(unsafe.Add(a, uint64(n)+186)))
	No = ak4 | Nh
	ak5 = int32(*(*uint16)(unsafe.Add(a, uint64(n)+184)))
	Np = ak5 | Nm
	ak6 = int32(*(*uint16)(unsafe.Add(a, uint64(n)+182)))
	Nq = ak6 | Nl
	ak7 = int32(*(*uint16)(unsafe.Add(a, uint64(n)+180)))
	Nr = ak7 | Nn
	if !guarded && uint64(n)|(m.MemSize.Load()-uint64(n+191)) >= 1<<48 {
		panic(oob{})
	}
	ak8 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+190)))
	Ns = Ni | ak8
	ak9 = int32(*(*uint8)(unsafe.Add(a, uint64(n)+189)))
	Nt = Nk | ak9
	ala = int32(*(*uint8)(unsafe.Add(a, uint64(n)+188)))
	Nu = Nj | ala
	Ws = Wr - 1
	if Ws != 0 {
		Wr = Ws
		I2 = I2 + 16
		Nh = No
		Ni = Ns
		Nj = Nu
		Nk = Nt
		Nl = Nq
		Nm = Np
		Nn = Nr
		goto nC
	}
	Nv = No
	Nw = Ns
	Nx = Nu
	Ny = Nt
	Nz = Nq
	NA = Np
	NB = Nr
	goto nw
nu:
	I1 = l + 2517264 + Wo<<4
	if guarded {
		if uint64(I1) >= m.MaxMem {
			panic(oob{})
		}
	}
	xG = 0
	op = I1
nD:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(op)|(m.MemSize.Load()-uint64(op+1)) >= 1<<48 {
		panic(oob{})
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint64(op))))
	iG = base.I64_extend_i32_u(bs)
	if guarded && uint64(iG) >= m.MaxMem || !guarded && uint64(iG)|(m.MemSize.Load()-uint64(iG+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	ay3 = int64(*(*uint8)(unsafe.Add(a, uint64(iG)+uint64(_consts[7]))))
	switch base.I32_wrap_i64(ay3&7) - 1 {
	case 0:
		goto nE
	case 1:
		goto nF
	case 2:
		goto nG
	case 3:
		goto o
	case 4:
		goto nH
	default:
	}
	if uint32(bs) < 18 {
		goto o
	}
	if 54 < uint32(bs) {
		goto g
	}
	if int64(1)<<(uint(iG)%64)&22588366881030144 == 0 {
		goto g
	}
o:
	Wp = xG + 1
	if I0 != Wp {
		xG = Wp
		op = op + 16
		goto nD
	}
	Wq = I0
	goto cK
g:
	if xG != 0 {
		Wq = xG
		goto cK
	}
	goto nv
nH:
	if bs == 49 {
		goto o
	}
	if base.B2i32(bs == 35)&ak0 == 0 {
		goto g
	}
	goto o
nG:
	Ng = bs - 27
	if 47 < uint32(Ng) {
		goto g
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(Ng))%64)&175929913507841 != 0 {
		goto o
	}
	goto g
nF:
	if uint32(bs-28) < 7 {
		goto o
	}
	if 41 < uint32(bs) {
		goto g
	}
	if int64(1)<<(uint(iG)%64)&3573412790272 == 0 {
		goto g
	}
	goto o
nE:
	Nf = bs - 18
	if 55 < uint32(Nf) {
		goto g
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(Nf))%64)&36028983566926335 == 0 {
		goto g
	}
	goto o
lF:
	ale = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ale)
	goto aD
lG:
	NM = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NM)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NM)
	goto aD
lH:
	xL = *(*int64)(unsafe.Add(a, uint64(b)))
	alk = 0
	if guarded && uint64(xL+ot) >= m.MaxMem || !guarded && uint64(xL+ot)|(m.MemSize.Load()-uint64(xL+ot+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xL+ot))) = uint8(alk)
	ay4 = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = ay4 + 1
	goto aD
lL:
	xN = *(*int64)(unsafe.Add(a, uint64(b)))
	aln = 128
	if guarded && uint64(xN+dH) >= m.MaxMem || !guarded && uint64(xN+dH)|(m.MemSize.Load()-uint64(xN+dH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xN+dH))) = uint8(aln)
	WB = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ou = WB + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ou
	if 32767 <= uint64(WB) {
		goto nI
	}
	xO = *(*int64)(unsafe.Add(a, uint64(b)))
	alp = 128
	if guarded && uint64(xO+ou) >= m.MaxMem || !guarded && uint64(xO+ou)|(m.MemSize.Load()-uint64(xO+ou+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xO+ou))) = uint8(alp)
	WC = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ov = WC + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ov
	if 32766 < uint64(WC) {
		goto aK
	}
	xP = *(*int64)(unsafe.Add(a, uint64(b)))
	alq = 128
	if guarded && uint64(xP+ov) >= m.MaxMem || !guarded && uint64(xP+ov)|(m.MemSize.Load()-uint64(xP+ov+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xP+ov))) = uint8(alq)
	WD = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ow = WD + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ow
	if 32766 < uint64(WD) {
		goto aK
	}
	xQ = *(*int64)(unsafe.Add(a, uint64(b)))
	alr = 128
	if guarded && uint64(xQ+ow) >= m.MaxMem || !guarded && uint64(xQ+ow)|(m.MemSize.Load()-uint64(xQ+ow+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xQ+ow))) = uint8(alr)
	WE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	ox = WE + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ox
	if uint64(WE) < 32767 {
		goto nJ
	}
aK:
	als = 0
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a8))) = uint8(als)
	I4 = dH
	bj = a8
	goto cp
lI:
	WA = iH
	iI = b + 4660
	goto lM
lJ:
	NN = 3
	goto lK
nJ:
	xR = *(*int64)(unsafe.Add(a, uint64(b)))
	alt = 0
	if guarded && uint64(xR+ox) >= m.MaxMem || !guarded && uint64(xR+ox)|(m.MemSize.Load()-uint64(xR+ox+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xR+ox))) = uint8(alt)
	ay5 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ay5 + 1
	I4 = dH
	bj = a8
	goto cp
nI:
	alo = 0
	if guarded && uint64(a8) >= m.MaxMem || !guarded && uint64(a8)|(m.MemSize.Load()-uint64(a8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a8))) = uint8(alo)
	goto aK
lN:
	xS = *(*int64)(unsafe.Add(a, uint64(b)))
	alu = 126
	if guarded && uint64(xS+oy) >= m.MaxMem || !guarded && uint64(xS+oy)|(m.MemSize.Load()-uint64(xS+oy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xS+oy))) = uint8(alu)
	ay6 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = ay6 + 1
	goto lO
lP:
	oz = *(*int64)(unsafe.Add(a, uint64(b)+8))
	if 32767 < uint64(oz) {
		goto F
	}
	xT = *(*int64)(unsafe.Add(a, uint64(b)))
	alx = 128
	if guarded && uint64(xT+oz) >= m.MaxMem || !guarded && uint64(xT+oz)|(m.MemSize.Load()-uint64(xT+oz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xT+oz))) = uint8(alx)
	WF = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oA = WF + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oA
	if 32766 < uint64(WF) {
		goto F
	}
	xU = *(*int64)(unsafe.Add(a, uint64(b)))
	aly = 128
	if guarded && uint64(xU+oA) >= m.MaxMem || !guarded && uint64(xU+oA)|(m.MemSize.Load()-uint64(xU+oA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xU+oA))) = uint8(aly)
	WG = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oB = WG + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oB
	if 32766 < uint64(WG) {
		goto F
	}
	xV = *(*int64)(unsafe.Add(a, uint64(b)))
	alz = 128
	if guarded && uint64(xV+oB) >= m.MaxMem || !guarded && uint64(xV+oB)|(m.MemSize.Load()-uint64(xV+oB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xV+oB))) = uint8(alz)
	WH = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oC = WH + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oC
	if 32766 < uint64(WH) {
		goto F
	}
	xW = *(*int64)(unsafe.Add(a, uint64(b)))
	alA = 128
	if guarded && uint64(xW+oC) >= m.MaxMem || !guarded && uint64(xW+oC)|(m.MemSize.Load()-uint64(xW+oC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xW+oC))) = uint8(alA)
	WI = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oD = WI + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oD
	if 32766 < uint64(WI) {
		goto F
	}
	xX = *(*int64)(unsafe.Add(a, uint64(b)))
	alB = 0
	if guarded && uint64(xX+oD) >= m.MaxMem || !guarded && uint64(xX+oD)|(m.MemSize.Load()-uint64(xX+oD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xX+oD))) = uint8(alB)
	ay7 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	WJ = ay7 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = WJ
	iJ = WJ
nK:
	if uint64(iJ) <= 32767 {
		goto nL
	}
	alE = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(alE)
	aza = *(*int64)(unsafe.Add(a, uint64(b)+8))
	iK = aza
nM:
	if 32767 < uint64(iK) {
		goto G
	}
	xZ = *(*int64)(unsafe.Add(a, uint64(b)))
	alF = 128
	if guarded && uint64(xZ+iK) >= m.MaxMem || !guarded && uint64(xZ+iK)|(m.MemSize.Load()-uint64(xZ+iK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xZ+iK))) = uint8(alF)
	WL = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oE = WL + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oE
	if 32766 < uint64(WL) {
		goto G
	}
	x0 = *(*int64)(unsafe.Add(a, uint64(b)))
	alG = 128
	if guarded && uint64(x0+oE) >= m.MaxMem || !guarded && uint64(x0+oE)|(m.MemSize.Load()-uint64(x0+oE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x0+oE))) = uint8(alG)
	WM = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oF = WM + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oF
	if 32766 < uint64(WM) {
		goto G
	}
	x1 = *(*int64)(unsafe.Add(a, uint64(b)))
	alH = 128
	if guarded && uint64(x1+oF) >= m.MaxMem || !guarded && uint64(x1+oF)|(m.MemSize.Load()-uint64(x1+oF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x1+oF))) = uint8(alH)
	WN = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oG = WN + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oG
	if 32766 < uint64(WN) {
		goto G
	}
	x2 = *(*int64)(unsafe.Add(a, uint64(b)))
	alI = 128
	if guarded && uint64(x2+oG) >= m.MaxMem || !guarded && uint64(x2+oG)|(m.MemSize.Load()-uint64(x2+oG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x2+oG))) = uint8(alI)
	WO = *(*int64)(unsafe.Add(a, uint64(b)+8))
	oH = WO + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = oH
	if 32766 < uint64(WO) {
		goto G
	}
	x3 = *(*int64)(unsafe.Add(a, uint64(b)))
	alJ = 0
	if guarded && uint64(x3+oH) >= m.MaxMem || !guarded && uint64(x3+oH)|(m.MemSize.Load()-uint64(x3+oH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x3+oH))) = uint8(alJ)
	azb = *(*int64)(unsafe.Add(a, uint64(b)+8))
	WP = azb + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = WP
	iL = WP
nN:
	if uint64(iL) <= 32767 {
		goto nO
	}
	alM = 0
	if guarded && uint64(bj) >= m.MaxMem || !guarded && uint64(bj)|(m.MemSize.Load()-uint64(bj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bj))) = uint8(alM)
	goto cq
F:
	alC = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(alC)
	ay8 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	iJ = ay8
	goto nK
nL:
	xY = *(*int64)(unsafe.Add(a, uint64(b)))
	alD = 123
	if guarded && uint64(xY+iJ) >= m.MaxMem || !guarded && uint64(xY+iJ)|(m.MemSize.Load()-uint64(xY+iJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(xY+iJ))) = uint8(alD)
	ay9 = *(*int64)(unsafe.Add(a, uint64(b)+8))
	WK = ay9 + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = WK
	iK = WK
	goto nM
G:
	alK = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(alK)
	azc = *(*int64)(unsafe.Add(a, uint64(b)+8))
	iL = azc
	goto nN
nO:
	x4 = *(*int64)(unsafe.Add(a, uint64(b)))
	alL = 127
	if guarded && uint64(x4+iL) >= m.MaxMem || !guarded && uint64(x4+iL)|(m.MemSize.Load()-uint64(x4+iL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x4+iL))) = uint8(alL)
	azd = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = azd + 1
	goto cq
lQ:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 1
	goto lR
nP:
	yd = *(*int64)(unsafe.Add(a, uint64(b)))
	al1 = 15
	if guarded && uint64(yd+iT) >= m.MaxMem || !guarded && uint64(yd+iT)|(m.MemSize.Load()-uint64(yd+iT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yd+iT))) = uint8(al1)
	WX = *(*int64)(unsafe.Add(a, uint64(c)))
	iU = WX + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iU
	if 32766 < uint64(WX) {
		WZ = iU
		goto lT
	}
	ye = *(*int64)(unsafe.Add(a, uint64(b)))
	al2 = 11
	if guarded && uint64(ye+iU) >= m.MaxMem || !guarded && uint64(ye+iU)|(m.MemSize.Load()-uint64(ye+iU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ye+iU))) = uint8(al2)
	aze = *(*int64)(unsafe.Add(a, uint64(c)))
	WY = aze + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = WY
	fb = WY
	goto lU
nQ:
	x9 = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[22])))
	alV = 64
	if guarded && uint64(x9+iQ) >= m.MaxMem || !guarded && uint64(x9+iQ)|(m.MemSize.Load()-uint64(x9+iQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x9+iQ))) = uint8(alV)
	WU = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21])))
	iR = WU + 1
	*(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21]))) = iR
	alW = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = alW + 1
	if 32767 <= uint64(WU) {
		goto nR
	}
	ya = *(*int64)(unsafe.Add(a, uint64(b)))
	alY = 66
	if guarded && uint64(ya+iR) >= m.MaxMem || !guarded && uint64(ya+iR)|(m.MemSize.Load()-uint64(ya+iR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ya+iR))) = uint8(alY)
	WV = *(*int64)(unsafe.Add(a, uint64(c)))
	iS = WV + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iS
	if 32766 < uint64(WV) {
		yc = iS
		goto aE
	}
	yb = *(*int64)(unsafe.Add(a, uint64(b)))
	alZ = 0
	if guarded && uint64(yb+iS) >= m.MaxMem || !guarded && uint64(yb+iS)|(m.MemSize.Load()-uint64(yb+iS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yb+iS))) = uint8(alZ)
	WW = *(*int64)(unsafe.Add(a, uint64(c)))
	iT = WW + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iT
	if uint64(WW) < 32767 {
		goto nP
	}
	yc = iT
	goto aE
lS:
	x7 = *(*int64)(unsafe.Add(a, uint64(b)))
	alR = 80
	if guarded && uint64(x7+iO) >= m.MaxMem || !guarded && uint64(x7+iO)|(m.MemSize.Load()-uint64(x7+iO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x7+iO))) = uint8(alR)
	WS = *(*int64)(unsafe.Add(a, uint64(c)))
	iP = WS + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iP
	if 32766 < uint64(WS) {
		I6 = iP
		goto cs
	}
	x8 = *(*int64)(unsafe.Add(a, uint64(b)))
	alS = 4
	if guarded && uint64(x8+iP) >= m.MaxMem || !guarded && uint64(x8+iP)|(m.MemSize.Load()-uint64(x8+iP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x8+iP))) = uint8(alS)
	WT = *(*int64)(unsafe.Add(a, uint64(c)))
	iQ = WT + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iQ
	if uint64(WT) < 32767 {
		goto nQ
	}
	I6 = iQ
	goto cs
nR:
	alX = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(alX)
	yc = iR
	goto aE
lV:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 3
	goto lW
nS:
	yg = *(*int64)(unsafe.Add(a, uint64(b)))
	al7 = 3
	if guarded && uint64(yg+iV) >= m.MaxMem || !guarded && uint64(yg+iV)|(m.MemSize.Load()-uint64(yg+iV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yg+iV))) = uint8(al7)
	W2 = *(*int64)(unsafe.Add(a, uint64(c)))
	iW = W2 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iW
	if uint64(W2) <= 32766 {
		goto nT
	}
	W4 = iW
nU:
	NO = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NO)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NO)
	oI = W4
	goto W
lX:
	yf = *(*int64)(unsafe.Add(a, uint64(b)))
	al6 = 32
	if guarded && uint64(yf+fb) >= m.MaxMem || !guarded && uint64(yf+fb)|(m.MemSize.Load()-uint64(yf+fb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yf+fb))) = uint8(al6)
	W0 = *(*int64)(unsafe.Add(a, uint64(c)))
	iV = W0 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iV
	if uint64(W0) < 32767 {
		goto nS
	}
	W1 = iV
	goto lY
nV:
	yi = *(*int64)(unsafe.Add(a, uint64(b)))
	al9 = 54
	if guarded && uint64(yi+iX) >= m.MaxMem || !guarded && uint64(yi+iX)|(m.MemSize.Load()-uint64(yi+iX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yi+iX))) = uint8(al9)
	W5 = *(*int64)(unsafe.Add(a, uint64(c)))
	iY = W5 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iY
	if uint64(W5) <= 32766 {
		goto nW
	}
	W7 = iY
nX:
	amb = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amb)
	oI = W7
	goto W
nT:
	yh = *(*int64)(unsafe.Add(a, uint64(b)))
	al8 = 66
	if guarded && uint64(yh+iW) >= m.MaxMem || !guarded && uint64(yh+iW)|(m.MemSize.Load()-uint64(yh+iW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yh+iW))) = uint8(al8)
	W3 = *(*int64)(unsafe.Add(a, uint64(c)))
	iX = W3 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iX
	if uint64(W3) < 32767 {
		goto nV
	}
	W4 = iX
	goto nU
nY:
	yk = *(*int64)(unsafe.Add(a, uint64(b)))
	amc = 66
	if guarded && uint64(yk+iZ) >= m.MaxMem || !guarded && uint64(yk+iZ)|(m.MemSize.Load()-uint64(yk+iZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yk+iZ))) = uint8(amc)
	W8 = *(*int64)(unsafe.Add(a, uint64(c)))
	i0 = W8 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i0
	if 32767 <= uint64(W8) {
		oI = i0
		goto W
	}
	yl = *(*int64)(unsafe.Add(a, uint64(b)))
	amd = 254
	if guarded && uint64(yl+i0) >= m.MaxMem || !guarded && uint64(yl+i0)|(m.MemSize.Load()-uint64(yl+i0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yl+i0))) = uint8(amd)
	W9 = *(*int64)(unsafe.Add(a, uint64(c)))
	i1 = W9 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i1
	if 32766 < uint64(W9) {
		oI = i1
		goto W
	}
	ym = *(*int64)(unsafe.Add(a, uint64(b)))
	ame = 3
	if guarded && uint64(ym+i1) >= m.MaxMem || !guarded && uint64(ym+i1)|(m.MemSize.Load()-uint64(ym+i1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ym+i1))) = uint8(ame)
	Xa = *(*int64)(unsafe.Add(a, uint64(c)))
	i2 = Xa + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i2
	if 32766 < uint64(Xa) {
		Xc = i2
		goto lZ
	}
	yn = *(*int64)(unsafe.Add(a, uint64(b)))
	amf = 131
	if guarded && uint64(yn+i2) >= m.MaxMem || !guarded && uint64(yn+i2)|(m.MemSize.Load()-uint64(yn+i2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yn+i2))) = uint8(amf)
	azf = *(*int64)(unsafe.Add(a, uint64(c)))
	Xb = azf + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Xb
	fc = Xb
	goto l0
nW:
	yj = *(*int64)(unsafe.Add(a, uint64(b)))
	ama = 136
	if guarded && uint64(yj+iY) >= m.MaxMem || !guarded && uint64(yj+iY)|(m.MemSize.Load()-uint64(yj+iY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yj+iY))) = uint8(ama)
	W6 = *(*int64)(unsafe.Add(a, uint64(c)))
	iZ = W6 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = iZ
	if uint64(W6) < 32767 {
		goto nY
	}
	W7 = iZ
	goto nX
l1:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 3
	goto l2
nZ:
	yr = *(*int64)(unsafe.Add(a, uint64(b)))
	amo = 63
	if guarded && uint64(yr+i5) >= m.MaxMem || !guarded && uint64(yr+i5)|(m.MemSize.Load()-uint64(yr+i5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yr+i5))) = uint8(amo)
	Xh = *(*int64)(unsafe.Add(a, uint64(c)))
	i6 = Xh + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i6
	if 32766 < uint64(Xh) {
		I8 = i6
		goto cu
	}
	ys = *(*int64)(unsafe.Add(a, uint64(b)))
	amp = 136
	if guarded && uint64(ys+i6) >= m.MaxMem || !guarded && uint64(ys+i6)|(m.MemSize.Load()-uint64(ys+i6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ys+i6))) = uint8(amp)
	Xi = *(*int64)(unsafe.Add(a, uint64(c)))
	i7 = Xi + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i7
	if 32766 < uint64(Xi) {
		I8 = i7
		goto cu
	}
	yt = *(*int64)(unsafe.Add(a, uint64(b)))
	amq = 132
	if guarded && uint64(yt+i7) >= m.MaxMem || !guarded && uint64(yt+i7)|(m.MemSize.Load()-uint64(yt+i7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yt+i7))) = uint8(amq)
	azg = *(*int64)(unsafe.Add(a, uint64(c)))
	Xj = azg + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Xj
	fd = Xj
	goto l5
n0:
	yp = *(*int64)(unsafe.Add(a, uint64(b)))
	aml = 3
	if guarded && uint64(yp+i3) >= m.MaxMem || !guarded && uint64(yp+i3)|(m.MemSize.Load()-uint64(yp+i3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yp+i3))) = uint8(aml)
	Xf = *(*int64)(unsafe.Add(a, uint64(c)))
	i4 = Xf + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i4
	if 32766 < uint64(Xf) {
		I7 = i4
		goto ct
	}
	yq = *(*int64)(unsafe.Add(a, uint64(b)))
	amm = 66
	if guarded && uint64(yq+i4) >= m.MaxMem || !guarded && uint64(yq+i4)|(m.MemSize.Load()-uint64(yq+i4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yq+i4))) = uint8(amm)
	Xg = *(*int64)(unsafe.Add(a, uint64(c)))
	i5 = Xg + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i5
	if uint64(Xg) < 32767 {
		goto nZ
	}
	I7 = i5
	goto ct
l3:
	yo = *(*int64)(unsafe.Add(a, uint64(b)))
	amj = 32
	if guarded && uint64(yo+fc) >= m.MaxMem || !guarded && uint64(yo+fc)|(m.MemSize.Load()-uint64(yo+fc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yo+fc))) = uint8(amj)
	Xd = *(*int64)(unsafe.Add(a, uint64(c)))
	i3 = Xd + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = i3
	if uint64(Xd) < 32767 {
		goto n0
	}
	Xe = i3
	goto l4
l6:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 8
	goto l7
cv:
	amv = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amv)
	fe = Xm
	goto l8
l9:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 1
	goto ma
cw:
	amz = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amz)
	dI = Xp
	goto mb
me:
	yD = *(*int64)(unsafe.Add(a, uint64(b)))
	amG = 224
	if guarded && uint64(yD+jc) >= m.MaxMem || !guarded && uint64(yD+jc)|(m.MemSize.Load()-uint64(yD+jc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yD+jc))) = uint8(amG)
	Xu = *(*int64)(unsafe.Add(a, uint64(c)))
	jd = Xu + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jd
	if 32766 < uint64(Xu) {
		yG = jd
		goto aG
	}
	yE = *(*int64)(unsafe.Add(a, uint64(b)))
	amH = 182
	if guarded && uint64(yE+jd) >= m.MaxMem || !guarded && uint64(yE+jd)|(m.MemSize.Load()-uint64(yE+jd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yE+jd))) = uint8(amH)
	Xv = *(*int64)(unsafe.Add(a, uint64(c)))
	je = Xv + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = je
	if 32767 <= uint64(Xv) {
		yG = je
		goto aG
	}
	yF = *(*int64)(unsafe.Add(a, uint64(b)))
	amI = 4
	if guarded && uint64(yF+je) >= m.MaxMem || !guarded && uint64(yF+je)|(m.MemSize.Load()-uint64(yF+je+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yF+je))) = uint8(amI)
	azk = *(*int64)(unsafe.Add(a, uint64(c)))
	Xw = azk + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Xw
	fg = Xw
	goto mf
mc:
	if 32767 < uint64(dI) {
		yC = dI
		goto aF
	}
	yy = *(*int64)(unsafe.Add(a, uint64(b)))
	amB = 167
	if guarded && uint64(yy+dI) >= m.MaxMem || !guarded && uint64(yy+dI)|(m.MemSize.Load()-uint64(yy+dI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yy+dI))) = uint8(amB)
	azj = *(*int64)(unsafe.Add(a, uint64(c)))
	Xq = azj + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Xq
	ff = Xq
	goto md
mg:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 9
	goto mh
cx:
	amN = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amN)
	fh = Xz
	goto mi
mj:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 3
	goto mk
n1:
	yQ = *(*int64)(unsafe.Add(a, uint64(b)))
	am1 = 66
	if guarded && uint64(yQ+jm) >= m.MaxMem || !guarded && uint64(yQ+jm)|(m.MemSize.Load()-uint64(yQ+jm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yQ+jm))) = uint8(am1)
	XK = *(*int64)(unsafe.Add(a, uint64(c)))
	jn = XK + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jn
	if 32766 < uint64(XK) {
		XM = jn
		goto mp
	}
	yR = *(*int64)(unsafe.Add(a, uint64(b)))
	am2 = 1
	if guarded && uint64(yR+jn) >= m.MaxMem || !guarded && uint64(yR+jn)|(m.MemSize.Load()-uint64(yR+jn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yR+jn))) = uint8(am2)
	azm = *(*int64)(unsafe.Add(a, uint64(c)))
	XL = azm + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = XL
	fi = XL
	goto mq
n2:
	yP = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[22])))
	amY = 64
	if guarded && uint64(yP+jl) >= m.MaxMem || !guarded && uint64(yP+jl)|(m.MemSize.Load()-uint64(yP+jl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yP+jl))) = uint8(amY)
	XI = *(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21])))
	jm = XI + 1
	*(*int64)(unsafe.Add(a, uint64(l)+uint64(_consts[21]))) = jm
	amZ = *(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[30]))) = amZ + 1
	if uint64(XI) < 32767 {
		goto n1
	}
	XJ = jm
	goto mo
ml:
	FV = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FV)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FV)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FV)
	oJ = fh
	goto X
n3:
	yL = *(*int64)(unsafe.Add(a, uint64(b)))
	amR = 66
	if guarded && uint64(yL+jh) >= m.MaxMem || !guarded && uint64(yL+jh)|(m.MemSize.Load()-uint64(yL+jh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yL+jh))) = uint8(amR)
	XD = *(*int64)(unsafe.Add(a, uint64(c)))
	ji = XD + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ji
	if uint64(XD) <= 32766 {
		goto n4
	}
	XF = ji
n5:
	amT = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(amT)
	oJ = XF
	goto X
mm:
	yK = *(*int64)(unsafe.Add(a, uint64(b)))
	amQ = 3
	if guarded && uint64(yK+jg) >= m.MaxMem || !guarded && uint64(yK+jg)|(m.MemSize.Load()-uint64(yK+jg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yK+jg))) = uint8(amQ)
	XB = *(*int64)(unsafe.Add(a, uint64(c)))
	jh = XB + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jh
	if uint64(XB) < 32767 {
		goto n3
	}
	XC = jh
	goto mn
n6:
	yN = *(*int64)(unsafe.Add(a, uint64(b)))
	amU = 83
	if guarded && uint64(yN+jj) >= m.MaxMem || !guarded && uint64(yN+jj)|(m.MemSize.Load()-uint64(yN+jj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yN+jj))) = uint8(amU)
	XG = *(*int64)(unsafe.Add(a, uint64(c)))
	jk = XG + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jk
	if 32766 < uint64(XG) {
		oJ = jk
		goto X
	}
	yO = *(*int64)(unsafe.Add(a, uint64(b)))
	amV = 4
	if guarded && uint64(yO+jk) >= m.MaxMem || !guarded && uint64(yO+jk)|(m.MemSize.Load()-uint64(yO+jk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yO+jk))) = uint8(amV)
	XH = *(*int64)(unsafe.Add(a, uint64(c)))
	jl = XH + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jl
	if uint64(XH) < 32767 {
		goto n2
	}
	oJ = jl
	goto X
n4:
	yM = *(*int64)(unsafe.Add(a, uint64(b)))
	amS = 0
	if guarded && uint64(yM+ji) >= m.MaxMem || !guarded && uint64(yM+ji)|(m.MemSize.Load()-uint64(yM+ji+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yM+ji))) = uint8(amS)
	XE = *(*int64)(unsafe.Add(a, uint64(c)))
	jj = XE + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jj
	if uint64(XE) < 32767 {
		goto n6
	}
	XF = jj
	goto n5
mr:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 3
	goto ms
n7:
	yT = *(*int64)(unsafe.Add(a, uint64(b)))
	am6 = 3
	if guarded && uint64(yT+jo) >= m.MaxMem || !guarded && uint64(yT+jo)|(m.MemSize.Load()-uint64(yT+jo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yT+jo))) = uint8(am6)
	XP = *(*int64)(unsafe.Add(a, uint64(c)))
	jp = XP + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jp
	if uint64(XP) <= 32766 {
		goto n8
	}
	XR = jp
n9:
	FW = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FW)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FW)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FW)
	oK = XR
	goto Y
mt:
	yS = *(*int64)(unsafe.Add(a, uint64(b)))
	am5 = 32
	if guarded && uint64(yS+fi) >= m.MaxMem || !guarded && uint64(yS+fi)|(m.MemSize.Load()-uint64(yS+fi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yS+fi))) = uint8(am5)
	XN = *(*int64)(unsafe.Add(a, uint64(c)))
	jo = XN + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jo
	if uint64(XN) < 32767 {
		goto n7
	}
	XO = jo
	goto mu
oa:
	yV = *(*int64)(unsafe.Add(a, uint64(b)))
	am8 = 55
	if guarded && uint64(yV+jq) >= m.MaxMem || !guarded && uint64(yV+jq)|(m.MemSize.Load()-uint64(yV+jq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yV+jq))) = uint8(am8)
	XS = *(*int64)(unsafe.Add(a, uint64(c)))
	jr = XS + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jr
	if uint64(XS) <= 32766 {
		goto ob
	}
	XU = jr
oc:
	NQ = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NQ)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NQ)
	oK = XU
	goto Y
n8:
	yU = *(*int64)(unsafe.Add(a, uint64(b)))
	am7 = 66
	if guarded && uint64(yU+jp) >= m.MaxMem || !guarded && uint64(yU+jp)|(m.MemSize.Load()-uint64(yU+jp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yU+jp))) = uint8(am7)
	XQ = *(*int64)(unsafe.Add(a, uint64(c)))
	jq = XQ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jq
	if uint64(XQ) < 32767 {
		goto oa
	}
	XR = jq
	goto n9
od:
	yX = *(*int64)(unsafe.Add(a, uint64(b)))
	ana = 66
	if guarded && uint64(yX+js) >= m.MaxMem || !guarded && uint64(yX+js)|(m.MemSize.Load()-uint64(yX+js+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yX+js))) = uint8(ana)
	XV = *(*int64)(unsafe.Add(a, uint64(c)))
	jt = XV + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jt
	if 32767 <= uint64(XV) {
		X0 = jt
		goto cL
	}
	yY = *(*int64)(unsafe.Add(a, uint64(b)))
	anb = 255
	if guarded && uint64(yY+jt) >= m.MaxMem || !guarded && uint64(yY+jt)|(m.MemSize.Load()-uint64(yY+jt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yY+jt))) = uint8(anb)
	XW = *(*int64)(unsafe.Add(a, uint64(c)))
	ju = XW + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ju
	if 32766 < uint64(XW) {
		X0 = ju
		goto cL
	}
	yZ = *(*int64)(unsafe.Add(a, uint64(b)))
	anc = 1
	if guarded && uint64(yZ+ju) >= m.MaxMem || !guarded && uint64(yZ+ju)|(m.MemSize.Load()-uint64(yZ+ju+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yZ+ju))) = uint8(anc)
	XX = *(*int64)(unsafe.Add(a, uint64(c)))
	jv = XX + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jv
	if 32767 <= uint64(XX) {
		oK = jv
		goto Y
	}
	y0 = *(*int64)(unsafe.Add(a, uint64(b)))
	and = 131
	if guarded && uint64(y0+jv) >= m.MaxMem || !guarded && uint64(y0+jv)|(m.MemSize.Load()-uint64(y0+jv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y0+jv))) = uint8(and)
	XY = *(*int64)(unsafe.Add(a, uint64(c)))
	jw = XY + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jw
	if 32766 < uint64(XY) {
		X1 = jw
		goto mv
	}
	y1 = *(*int64)(unsafe.Add(a, uint64(b)))
	ane = 134
	if guarded && uint64(y1+jw) >= m.MaxMem || !guarded && uint64(y1+jw)|(m.MemSize.Load()-uint64(y1+jw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y1+jw))) = uint8(ane)
	azn = *(*int64)(unsafe.Add(a, uint64(c)))
	XZ = azn + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = XZ
	fj = XZ
	goto mw
ob:
	yW = *(*int64)(unsafe.Add(a, uint64(b)))
	am9 = 136
	if guarded && uint64(yW+jr) >= m.MaxMem || !guarded && uint64(yW+jr)|(m.MemSize.Load()-uint64(yW+jr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(yW+jr))) = uint8(am9)
	XT = *(*int64)(unsafe.Add(a, uint64(c)))
	js = XT + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = js
	if uint64(XT) < 32767 {
		goto od
	}
	XU = js
	goto oc
cL:
	anf = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anf)
	oK = X0
	goto Y
mx:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 11
	goto my
aH:
	ann = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(ann)
	jz = I9
	goto mA
mz:
	anj = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anj)
	I9 = fj
	goto aH
mB:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 3
	goto mC
oe:
	ze = *(*int64)(unsafe.Add(a, uint64(b)))
	anC = 255
	if guarded && uint64(ze+oT) >= m.MaxMem || !guarded && uint64(ze+oT)|(m.MemSize.Load()-uint64(ze+oT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ze+oT))) = uint8(anC)
	Ye = *(*int64)(unsafe.Add(a, uint64(c)))
	oU = Ye + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oU
	if 32767 <= uint64(Ye) {
		goto mF
	}
	zf = *(*int64)(unsafe.Add(a, uint64(b)))
	anD = 63
	if guarded && uint64(zf+oU) >= m.MaxMem || !guarded && uint64(zf+oU)|(m.MemSize.Load()-uint64(zf+oU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zf+oU))) = uint8(anD)
	azp = *(*int64)(unsafe.Add(a, uint64(c)))
	Yf = azp + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Yf
	fk = Yf
	goto mG
of:
	y6 = *(*int64)(unsafe.Add(a, uint64(b)))
	anr = 3
	if guarded && uint64(y6+oL) >= m.MaxMem || !guarded && uint64(y6+oL)|(m.MemSize.Load()-uint64(y6+oL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y6+oL))) = uint8(anr)
	X6 = *(*int64)(unsafe.Add(a, uint64(c)))
	oM = X6 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oM
	if uint64(X6) <= 32766 {
		goto og
	}
oh:
	sV = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sV)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sV)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sV)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(sV)
	goto E
mD:
	y5 = *(*int64)(unsafe.Add(a, uint64(b)))
	anq = 32
	if guarded && uint64(y5+jz) >= m.MaxMem || !guarded && uint64(y5+jz)|(m.MemSize.Load()-uint64(y5+jz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y5+jz))) = uint8(anq)
	X5 = *(*int64)(unsafe.Add(a, uint64(c)))
	oL = X5 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oL
	if uint64(X5) < 32767 {
		goto of
	}
	goto mE
oi:
	y8 = *(*int64)(unsafe.Add(a, uint64(b)))
	ant = 255
	if guarded && uint64(y8+oN) >= m.MaxMem || !guarded && uint64(y8+oN)|(m.MemSize.Load()-uint64(y8+oN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y8+oN))) = uint8(ant)
	X8 = *(*int64)(unsafe.Add(a, uint64(c)))
	oO = X8 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oO
	if uint64(X8) <= 32766 {
		goto oj
	}
ok:
	FX = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FX)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FX)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(FX)
	goto E
og:
	y7 = *(*int64)(unsafe.Add(a, uint64(b)))
	ans = 66
	if guarded && uint64(y7+oM) >= m.MaxMem || !guarded && uint64(y7+oM)|(m.MemSize.Load()-uint64(y7+oM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y7+oM))) = uint8(ans)
	X7 = *(*int64)(unsafe.Add(a, uint64(c)))
	oN = X7 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oN
	if uint64(X7) < 32767 {
		goto oi
	}
	goto oh
ol:
	za = *(*int64)(unsafe.Add(a, uint64(b)))
	anv = 255
	if guarded && uint64(za+oP) >= m.MaxMem || !guarded && uint64(za+oP)|(m.MemSize.Load()-uint64(za+oP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(za+oP))) = uint8(anv)
	Ya = *(*int64)(unsafe.Add(a, uint64(c)))
	oQ = Ya + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oQ
	if uint64(Ya) <= 32766 {
		goto om
	}
on:
	NR = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NR)
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(NR)
	goto E
oj:
	y9 = *(*int64)(unsafe.Add(a, uint64(b)))
	anu = 255
	if guarded && uint64(y9+oO) >= m.MaxMem || !guarded && uint64(y9+oO)|(m.MemSize.Load()-uint64(y9+oO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(y9+oO))) = uint8(anu)
	X9 = *(*int64)(unsafe.Add(a, uint64(c)))
	oP = X9 + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oP
	if uint64(X9) < 32767 {
		goto ol
	}
	goto ok
oo:
	zc = *(*int64)(unsafe.Add(a, uint64(b)))
	anx = 255
	if guarded && uint64(zc+oR) >= m.MaxMem || !guarded && uint64(zc+oR)|(m.MemSize.Load()-uint64(zc+oR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zc+oR))) = uint8(anx)
	Yc = *(*int64)(unsafe.Add(a, uint64(c)))
	oS = Yc + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oS
	if 32767 <= uint64(Yc) {
		goto op
	}
	zd = *(*int64)(unsafe.Add(a, uint64(b)))
	anA = 255
	if guarded && uint64(zd+oS) >= m.MaxMem || !guarded && uint64(zd+oS)|(m.MemSize.Load()-uint64(zd+oS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zd+oS))) = uint8(anA)
	Yd = *(*int64)(unsafe.Add(a, uint64(c)))
	oT = Yd + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oT
	if uint64(Yd) < 32767 {
		goto oe
	}
	goto E
om:
	zb = *(*int64)(unsafe.Add(a, uint64(b)))
	anw = 255
	if guarded && uint64(zb+oQ) >= m.MaxMem || !guarded && uint64(zb+oQ)|(m.MemSize.Load()-uint64(zb+oQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zb+oQ))) = uint8(anw)
	Yb = *(*int64)(unsafe.Add(a, uint64(c)))
	oR = Yb + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = oR
	if uint64(Yb) < 32767 {
		goto oo
	}
	goto on
op:
	anz = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anz)
	goto E
mH:
	zg = *(*int64)(unsafe.Add(a, uint64(b)))
	anF = 131
	if guarded && uint64(zg+fk) >= m.MaxMem || !guarded && uint64(zg+fk)|(m.MemSize.Load()-uint64(zg+fk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zg+fk))) = uint8(anF)
	azr = *(*int64)(unsafe.Add(a, uint64(c)))
	Yg = azr + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = Yg
	jA = Yg
	goto mI
mJ:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 3
	goto mK
cy:
	anK = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anK)
	goto mL
cz:
	anO = 0
	*(*uint8)(unsafe.Add(a, uint64(h))) = uint8(anO)
	goto mM
mN:
	zl = *(*int64)(unsafe.Add(a, uint64(b)))
	anQ = 11
	if guarded && uint64(zl+oY) >= m.MaxMem || !guarded && uint64(zl+oY)|(m.MemSize.Load()-uint64(zl+oY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zl+oY))) = uint8(anQ)
	azv = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = azv + 1
	goto mO
cA:
	anW = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(anW)
	dJ = Yl
	goto mP
mQ:
	zo = *(*int64)(unsafe.Add(a, uint64(b)))
	anY = 167
	if guarded && uint64(zo+dJ) >= m.MaxMem || !guarded && uint64(zo+dJ)|(m.MemSize.Load()-uint64(zo+dJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zo+dJ))) = uint8(anY)
	azy = *(*int64)(unsafe.Add(a, uint64(b)+8))
	Ym = azy + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = Ym
	dK = Ym
	goto cB
mR:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[57]))) = 4
	goto mS
cC:
	an3 = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(an3)
	fl = Yp
	goto mT
cD:
	if 32767 < uint64(jK) {
		goto Z
	}
	zy = *(*int64)(unsafe.Add(a, uint64(b)))
	aoi = 55
	if guarded && uint64(zy+jK) >= m.MaxMem || !guarded && uint64(zy+jK)|(m.MemSize.Load()-uint64(zy+jK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zy+jK))) = uint8(aoi)
	Yx = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o6 = Yx + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o6
	if 32766 < uint64(Yx) {
		goto Z
	}
	zz = *(*int64)(unsafe.Add(a, uint64(b)))
	aoj = 3
	if guarded && uint64(zz+o6) >= m.MaxMem || !guarded && uint64(zz+o6)|(m.MemSize.Load()-uint64(zz+o6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zz+o6))) = uint8(aoj)
	Yy = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o7 = Yy + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o7
	if 32767 <= uint64(Yy) {
		goto Z
	}
	zA = *(*int64)(unsafe.Add(a, uint64(b)))
	aok = 128
	if guarded && uint64(zA+o7) >= m.MaxMem || !guarded && uint64(zA+o7)|(m.MemSize.Load()-uint64(zA+o7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zA+o7))) = uint8(aok)
	Yz = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o8 = Yz + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o8
	if 32767 <= uint64(Yz) {
		goto Z
	}
	zB = *(*int64)(unsafe.Add(a, uint64(b)))
	aol = 1
	if guarded && uint64(zB+o8) >= m.MaxMem || !guarded && uint64(zB+o8)|(m.MemSize.Load()-uint64(zB+o8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zB+o8))) = uint8(aol)
	azB = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = azB + 1
	goto m2
oq:
	zv = *(*int64)(unsafe.Add(a, uint64(b)))
	aod = 255
	if guarded && uint64(zv+o2) >= m.MaxMem || !guarded && uint64(zv+o2)|(m.MemSize.Load()-uint64(zv+o2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zv+o2))) = uint8(aod)
	Yu = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o3 = Yu + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o3
	if 32766 < uint64(Yu) {
		jJ = jE
		goto m0
	}
	zw = *(*int64)(unsafe.Add(a, uint64(b)))
	aoe = 15
	if guarded && uint64(zw+o3) >= m.MaxMem || !guarded && uint64(zw+o3)|(m.MemSize.Load()-uint64(zw+o3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zw+o3))) = uint8(aoe)
	Yv = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o4 = Yv + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o4
	if 32766 < uint64(Yv) {
		o5 = jE
		goto m1
	}
	zx = *(*int64)(unsafe.Add(a, uint64(b)))
	aof = 131
	if guarded && uint64(zx+o4) >= m.MaxMem || !guarded && uint64(zx+o4)|(m.MemSize.Load()-uint64(zx+o4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zx+o4))) = uint8(aof)
	azA = *(*int64)(unsafe.Add(a, uint64(b)+8))
	Yw = azA + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = Yw
	jK = Yw
	goto cD
or:
	zu = *(*int64)(unsafe.Add(a, uint64(b)))
	aob = 255
	if guarded && uint64(zu+o1) >= m.MaxMem || !guarded && uint64(zu+o1)|(m.MemSize.Load()-uint64(zu+o1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zu+o1))) = uint8(aob)
	Yt = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o2 = Yt + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o2
	if uint64(Yt) < 32767 {
		goto oq
	}
	jI = jE
	goto mZ
os:
	zt = *(*int64)(unsafe.Add(a, uint64(b)))
	an9 = 255
	if guarded && uint64(zt+o0) >= m.MaxMem || !guarded && uint64(zt+o0)|(m.MemSize.Load()-uint64(zt+o0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zt+o0))) = uint8(an9)
	Ys = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o1 = Ys + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o1
	if uint64(Ys) < 32767 {
		goto or
	}
	jH = jE
	goto mY
mV:
	zs = *(*int64)(unsafe.Add(a, uint64(b)))
	an7 = 255
	if guarded && uint64(zs+oZ) >= m.MaxMem || !guarded && uint64(zs+oZ)|(m.MemSize.Load()-uint64(zs+oZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zs+oZ))) = uint8(an7)
	Yr = *(*int64)(unsafe.Add(a, uint64(b)+8))
	o0 = Yr + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = o0
	if uint64(Yr) < 32767 {
		goto os
	}
	jG = jE
	goto mX
mU:
	jF = b + 4660
	goto mW
m3:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[57]))) = 1
	goto m4
cE:
	aoq = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aoq)
	dL = YC
	goto m5
m6:
	zE = *(*int64)(unsafe.Add(a, uint64(b)))
	aos = 167
	if guarded && uint64(zE+dL) >= m.MaxMem || !guarded && uint64(zE+dL)|(m.MemSize.Load()-uint64(zE+dL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zE+dL))) = uint8(aos)
	azD = *(*int64)(unsafe.Add(a, uint64(b)+8))
	YD = azD + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = YD
	fm = YD
	goto cF
m7:
	*(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[57]))) = 9
	goto m8
na:
	zI = *(*int64)(unsafe.Add(a, uint64(b)))
	aoA = 3
	if guarded && uint64(zI+pb) >= m.MaxMem || !guarded && uint64(zI+pb)|(m.MemSize.Load()-uint64(zI+pb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zI+pb))) = uint8(aoA)
	YH = *(*int64)(unsafe.Add(a, uint64(b)+8))
	pc = YH + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pc
	fn = b + 4660
	if 32767 <= uint64(YH) {
		fo = fn
		goto aJ
	}
	zJ = *(*int64)(unsafe.Add(a, uint64(b)))
	aoB = 128
	if guarded && uint64(zJ+pc) >= m.MaxMem || !guarded && uint64(zJ+pc)|(m.MemSize.Load()-uint64(zJ+pc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zJ+pc))) = uint8(aoB)
	YI = *(*int64)(unsafe.Add(a, uint64(b)+8))
	pd = YI + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pd
	if uint64(YI) <= 32766 {
		goto ot
	}
ou:
	aoD = 0
	if guarded && uint64(fn) >= m.MaxMem || !guarded && uint64(fn)|(m.MemSize.Load()-uint64(fn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fn))) = uint8(aoD)
	fo = fn
	goto aJ
m9:
	aov = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[56]))) = uint8(aov)
	goto aI
ov:
	zL = *(*int64)(unsafe.Add(a, uint64(b)))
	aoE = 182
	if guarded && uint64(zL+pe) >= m.MaxMem || !guarded && uint64(zL+pe)|(m.MemSize.Load()-uint64(zL+pe+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zL+pe))) = uint8(aoE)
	YK = *(*int64)(unsafe.Add(a, uint64(b)+8))
	pf = YK + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pf
	if 32767 <= uint64(YK) {
		fo = fn
		goto aJ
	}
	zM = *(*int64)(unsafe.Add(a, uint64(b)))
	aoF = 4
	if guarded && uint64(zM+pf) >= m.MaxMem || !guarded && uint64(zM+pf)|(m.MemSize.Load()-uint64(zM+pf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zM+pf))) = uint8(aoF)
	azE = *(*int64)(unsafe.Add(a, uint64(b)+8))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = azE + 1
	goto nb
ot:
	zK = *(*int64)(unsafe.Add(a, uint64(b)))
	aoC = 224
	if guarded && uint64(zK+pd) >= m.MaxMem || !guarded && uint64(zK+pd)|(m.MemSize.Load()-uint64(zK+pd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zK+pd))) = uint8(aoC)
	YJ = *(*int64)(unsafe.Add(a, uint64(b)+8))
	pe = YJ + 1
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = pe
	if uint64(YJ) < 32767 {
		goto ov
	}
	goto ou
nc:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 3
	goto nd
ne:
	zP = *(*int64)(unsafe.Add(a, uint64(b)))
	aoL = 66
	if guarded && uint64(zP+jP) >= m.MaxMem || !guarded && uint64(zP+jP)|(m.MemSize.Load()-uint64(zP+jP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zP+jP))) = uint8(aoL)
	YN = *(*int64)(unsafe.Add(a, uint64(c)))
	jQ = YN + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jQ
	if 32766 < uint64(YN) {
		Jb = jQ
		goto cH
	}
	zQ = *(*int64)(unsafe.Add(a, uint64(b)))
	aoM = 8
	if guarded && uint64(zQ+jQ) >= m.MaxMem || !guarded && uint64(zQ+jQ)|(m.MemSize.Load()-uint64(zQ+jQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zQ+jQ))) = uint8(aoM)
	YO = *(*int64)(unsafe.Add(a, uint64(c)))
	jR = YO + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = jR
	if 32766 < uint64(YO) {
		Jb = jR
		goto cH
	}
	zR = *(*int64)(unsafe.Add(a, uint64(b)))
	aoN = 134
	if guarded && uint64(zR+jR) >= m.MaxMem || !guarded && uint64(zR+jR)|(m.MemSize.Load()-uint64(zR+jR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zR+jR))) = uint8(aoN)
	azF = *(*int64)(unsafe.Add(a, uint64(c)))
	YP = azF + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = YP
	jS = YP
	goto nf
ng:
	*(*int32)(unsafe.Add(a, uint64(l)+uint64(_consts[53]))) = 5
	goto nh
ow:
	zT = *(*int64)(unsafe.Add(a, uint64(b)))
	aoS = 5
	if guarded && uint64(zT+pg) >= m.MaxMem || !guarded && uint64(zT+pg)|(m.MemSize.Load()-uint64(zT+pg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zT+pg))) = uint8(aoS)
	YR = *(*int64)(unsafe.Add(a, uint64(c)))
	ph = YR + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = ph
	if 32766 < uint64(YR) {
		goto cI
	}
	zU = *(*int64)(unsafe.Add(a, uint64(b)))
	aoT = 132
	if guarded && uint64(zU+ph) >= m.MaxMem || !guarded && uint64(zU+ph)|(m.MemSize.Load()-uint64(zU+ph+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zU+ph))) = uint8(aoT)
	YS = *(*int64)(unsafe.Add(a, uint64(c)))
	pi = YS + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = pi
	if 32766 < uint64(YS) {
		goto cI
	}
	zV = *(*int64)(unsafe.Add(a, uint64(b)))
	aoU = 11
	if guarded && uint64(zV+pi) >= m.MaxMem || !guarded && uint64(zV+pi)|(m.MemSize.Load()-uint64(zV+pi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zV+pi))) = uint8(aoU)
	azG = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(c))) = azG + 1
	goto nk
ni:
	zS = *(*int64)(unsafe.Add(a, uint64(b)))
	aoQ = 32
	if guarded && uint64(zS+jS) >= m.MaxMem || !guarded && uint64(zS+jS)|(m.MemSize.Load()-uint64(zS+jS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(zS+jS))) = uint8(aoQ)
	YQ = *(*int64)(unsafe.Add(a, uint64(c)))
	pg = YQ + 1
	*(*int64)(unsafe.Add(a, uint64(c))) = pg
	if uint64(YQ) < 32767 {
		goto ow
	}
	goto nj
nl:
	NS = 4
	NT = *(*int32)(unsafe.Add(a, uint64(b)+uint64(_consts[57])))
	if uint32(NT) <= uint32(NS) {
		goto ox
	}
	sW = NT
oy:
	aoX = int32(*(*uint8)(unsafe.Add(a, uint64(b)+uint64(_consts[52]))))
	if aoX != 0 {
		goto oz
	}
	azJ = *(*int64)(unsafe.Add(a, uint64(b)+32))
	gc = sW - 3
	E = azJ
oA:
	z6 = *(*int64)(unsafe.Add(a, uint64(b)))
	sZ = 128
	ao1 = gc | sZ
	if guarded && uint64(E+z6) >= m.MaxMem || !guarded && uint64(E+z6)|(m.MemSize.Load()-uint64(E+z6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E+z6))) = uint8(ao1)
	z7 = *(*int64)(unsafe.Add(a, uint64(b)))
	ao2 = int32(uint32(gc)>>7) | sZ
	if guarded && uint64(z7+E+1) >= m.MaxMem || !guarded && uint64(z7+E+1)|(m.MemSize.Load()-uint64(z7+E+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z7+E+1))) = uint8(ao2)
	z8 = *(*int64)(unsafe.Add(a, uint64(b)))
	ao3 = int32(uint32(gc)>>14) | sZ
	if guarded && uint64(z8+E+2) >= m.MaxMem || !guarded && uint64(z8+E+2)|(m.MemSize.Load()-uint64(z8+E+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z8+E+2))) = uint8(ao3)
	z9 = *(*int64)(unsafe.Add(a, uint64(b)))
	ao4 = int32(uint32(gc)>>21) | sZ
	if guarded && uint64(z9+E+3) >= m.MaxMem || !guarded && uint64(z9+E+3)|(m.MemSize.Load()-uint64(z9+E+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z9+E+3))) = uint8(ao4)
	Aa = *(*int64)(unsafe.Add(a, uint64(b)))
	ao5 = int32(uint32(gc) >> 28)
	if guarded && uint64(Aa+E+4) >= m.MaxMem || !guarded && uint64(Aa+E+4)|(m.MemSize.Load()-uint64(Aa+E+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Aa+E+4))) = uint8(ao5)
	goto nm
ox:
	sW = NS
	goto oy
oz:
	H = *(*int64)(unsafe.Add(a, uint64(b)+32))
	zW = *(*int64)(unsafe.Add(a, uint64(b)))
	NU = 71
	mV = sW + 1
	if uint32(NU) <= uint32(mV) {
		goto oB
	}
	NV = mV
oC:
	sX = 128
	aoY = NV + 124 | sX
	if guarded && uint64(H+zW) >= m.MaxMem || !guarded && uint64(H+zW)|(m.MemSize.Load()-uint64(H+zW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H+zW))) = uint8(aoY)
	zX = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(H+zX+1) >= m.MaxMem || !guarded && uint64(H+zX+1)|(m.MemSize.Load()-uint64(H+zX+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H+zX+1))) = uint8(sX)
	zY = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(H+zY+2) >= m.MaxMem || !guarded && uint64(H+zY+2)|(m.MemSize.Load()-uint64(H+zY+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H+zY+2))) = uint8(sX)
	zZ = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(H+zZ+3) >= m.MaxMem || !guarded && uint64(H+zZ+3)|(m.MemSize.Load()-uint64(H+zZ+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H+zZ+3))) = uint8(sX)
	z0 = *(*int64)(unsafe.Add(a, uint64(b)))
	aoZ = 0
	if guarded && uint64(H+z0+4) >= m.MaxMem || !guarded && uint64(H+z0+4)|(m.MemSize.Load()-uint64(H+z0+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(H+z0+4))) = uint8(aoZ)
	azH = *(*int64)(unsafe.Add(a, uint64(b)+32))
	I = azH + 6
	z1 = *(*int64)(unsafe.Add(a, uint64(b)))
	NW = 71
	if uint32(mV) <= uint32(NW) {
		goto oD
	}
	FY = mV
oE:
	if 111 <= uint32(FY) {
		goto oF
	}
	NX = FY
oG:
	sY = 128
	ao0 = NX + 57 | sY
	if guarded && uint64(I+z1) >= m.MaxMem || !guarded && uint64(I+z1)|(m.MemSize.Load()-uint64(I+z1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(I+z1))) = uint8(ao0)
	z2 = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(z2+I+1) >= m.MaxMem || !guarded && uint64(z2+I+1)|(m.MemSize.Load()-uint64(z2+I+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z2+I+1))) = uint8(sY)
	z3 = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(z3+I+2) >= m.MaxMem || !guarded && uint64(z3+I+2)|(m.MemSize.Load()-uint64(z3+I+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z3+I+2))) = uint8(sY)
	z4 = *(*int64)(unsafe.Add(a, uint64(b)))
	if guarded && uint64(z4+I+3) >= m.MaxMem || !guarded && uint64(z4+I+3)|(m.MemSize.Load()-uint64(z4+I+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z4+I+3))) = uint8(sY)
	z5 = *(*int64)(unsafe.Add(a, uint64(b)))
	NY = 0
	if guarded && uint64(z5+I+4) >= m.MaxMem || !guarded && uint64(z5+I+4)|(m.MemSize.Load()-uint64(z5+I+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(z5+I+4))) = uint8(NY)
	NZ = sW - 110
	if uint32(NZ) <= uint32(mV) {
		goto oH
	}
	N0 = NY
oI:
	azI = *(*int64)(unsafe.Add(a, uint64(b)+32))
	gc = N0
	E = azI + 12
	goto oA
oB:
	NV = NU
	goto oC
oD:
	FY = NW
	goto oE
oF:
	NX = 111
	goto oG
oH:
	N0 = NZ
	goto oI
nn:
	Ab = *(*int64)(unsafe.Add(a, uint64(b)))
	azK = *(*int64)(unsafe.Add(a, uint64(c)))
	mW = base.I32_wrap_i64(azK-x) - 5
	s0 = 128
	ao7 = mW | s0
	if guarded && uint64(Ab+x) >= m.MaxMem || !guarded && uint64(Ab+x)|(m.MemSize.Load()-uint64(Ab+x+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ab+x))) = uint8(ao7)
	Ac = *(*int64)(unsafe.Add(a, uint64(b)))
	ao8 = int32(uint32(mW)>>7) | s0
	if guarded && uint64(Ac+x+1) >= m.MaxMem || !guarded && uint64(Ac+x+1)|(m.MemSize.Load()-uint64(Ac+x+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ac+x+1))) = uint8(ao8)
	Ad = *(*int64)(unsafe.Add(a, uint64(b)))
	ao9 = int32(uint32(mW)>>14) | s0
	if guarded && uint64(Ad+x+2) >= m.MaxMem || !guarded && uint64(Ad+x+2)|(m.MemSize.Load()-uint64(Ad+x+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ad+x+2))) = uint8(ao9)
	Ae = *(*int64)(unsafe.Add(a, uint64(b)))
	apa = int32(uint32(mW)>>21) | s0
	if guarded && uint64(Ae+x+3) >= m.MaxMem || !guarded && uint64(Ae+x+3)|(m.MemSize.Load()-uint64(Ae+x+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ae+x+3))) = uint8(apa)
	Af = *(*int64)(unsafe.Add(a, uint64(b)))
	apb = int32(uint32(mW) >> 28)
	if guarded && uint64(Af+x+4) >= m.MaxMem || !guarded && uint64(Af+x+4)|(m.MemSize.Load()-uint64(Af+x+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Af+x+4))) = uint8(apb)
	goto no
oJ:
	apj = 0
	if !guarded && uint64(Q)|(m.MemSize.Load()-uint64(Q+18)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(Q)+16)) = uint16(apj)
	apk = 1
	*(*uint8)(unsafe.Add(a, uint64(Q)+8)) = uint8(apk)
	azP = *(*int64)(unsafe.Add(a, uint64(c)))
	*(*int64)(unsafe.Add(a, uint64(Q))) = azP
	jT = l
	pj = HP
	pk = HQ
	mY = FK
	gd = FL
	pl = HR
	Jc = HS
	pm = HT
	Jd = n
	Je = HU
	pn = HV
	aN = HW
	Jf = HX
	po = HY
	pp = HZ
	pq = H0
	pr = H1
	jU = H2
	Jg = H3
	ps = H4
	pt = H5
	pu = H6
	pv = H7
	pw = H8
	px = H9
	py = Ia
	Jh = Ib
	pz = Ic
	pA = Id
	pB = Ie
	pC = If
	pD = Ig
	pE = Ih
	pF = Ii
	pG = Ij
	pH = Ik
	pI = Il
	pJ = Im
	pK = In
	pL = Io
	pM = Ip
	pN = Iq
	pO = Ir
	pP = Is
	pQ = It
	pR = Iu
	pS = Iv
	pT = Iw
	pU = Ix
	pV = Iy
	pW = Iz
	pX = IA
	pY = IB
	pZ = IC
	p0 = ID
	p1 = IE
	p2 = IF
	p3 = IG
	p4 = IH
	p5 = II
	p6 = IJ
	p7 = IK
	p8 = IL
	Al = IM
	Am = IN
	An = IO
	Ao = IP
	Ap = IQ
	Aq = IR
	Ar = IS
	s2 = FM
	s3 = FN
	FZ = FO
	mZ = FP
	m0 = FQ
	m1 = FR
	goto a8
jj:
	Ag = *(*int64)(unsafe.Add(a, uint64(b)))
	azL = *(*int64)(unsafe.Add(a, uint64(c)))
	mX = base.I32_wrap_i64(azL-B) - 5
	s1 = 128
	apd = mX | s1
	if guarded && uint64(Ag+B) >= m.MaxMem || !guarded && uint64(Ag+B)|(m.MemSize.Load()-uint64(Ag+B+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ag+B))) = uint8(apd)
	Ah = *(*int64)(unsafe.Add(a, uint64(b)))
	ape = int32(uint32(mX)>>7) | s1
	if guarded && uint64(Ah+B+1) >= m.MaxMem || !guarded && uint64(Ah+B+1)|(m.MemSize.Load()-uint64(Ah+B+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ah+B+1))) = uint8(ape)
	Ai = *(*int64)(unsafe.Add(a, uint64(b)))
	apf = int32(uint32(mX)>>14) | s1
	if guarded && uint64(Ai+B+2) >= m.MaxMem || !guarded && uint64(Ai+B+2)|(m.MemSize.Load()-uint64(Ai+B+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ai+B+2))) = uint8(apf)
	Aj = *(*int64)(unsafe.Add(a, uint64(b)))
	apg = int32(uint32(mX)>>21) | s1
	if guarded && uint64(Aj+B+3) >= m.MaxMem || !guarded && uint64(Aj+B+3)|(m.MemSize.Load()-uint64(Aj+B+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Aj+B+3))) = uint8(apg)
	Ak = *(*int64)(unsafe.Add(a, uint64(b)))
	aph = int32(uint32(mX) >> 28)
	if guarded && uint64(Ak+B+4) >= m.MaxMem || !guarded && uint64(Ak+B+4)|(m.MemSize.Load()-uint64(Ak+B+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ak+B+4))) = uint8(aph)
	api = int32(*(*uint8)(unsafe.Add(a, uint64(h))))
	if api != 0 {
		goto oJ
	}
	goto jk
fn:
	switch Ga - 5 {
	case 0, 1:
		goto oK
	case 2, 3:
	case 4:
		goto oL
	default:
		goto a
	case 8:
		goto oM
	}
aL:
	apH = 1
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[66]))) = uint8(apH)
	goto a
oK:
	if 253 < uint32((eu-4)&255) {
		goto a
	}
	goto aL
oM:
	if eu != 0 {
		goto aL
	}
	goto a
oL:
	if uint32(eu) < 3 {
		goto aL
	}
	goto a
cM:
	if guarded && uint64(a9+5) >= m.MaxMem || !guarded && uint64(a9+5)|(m.MemSize.Load()-uint64(a9+5+1)) >= 1<<48 {
		panic(oob{})
	}
	apI = int32(*(*uint8)(unsafe.Add(a, uint64(a9+5))))
	if guarded && uint64(a9) >= m.MaxMem || !guarded && uint64(a9)|(m.MemSize.Load()-uint64(a9+1)) >= 1<<48 {
		panic(oob{})
	}
	apJ = int32(*(*uint8)(unsafe.Add(a, uint64(a9))))
	m.StepsLeft = f - 1
	Fn17775(m, a0+4, a9)
	a = m.M
	f = m.StepsLeft
	apK = int32(*(*uint8)(unsafe.Add(a, uint64(a0)+13)))
	if apK&1 == 0 {
		a9 = a9 + 16
		eu = apI
		Ga = apJ
		AB = AB + 1
		goto fm
	}
	goto a
ai:
	if uint64(aO) <= uint64(AB) {
		goto a
	}
	goto cM
fp:
	if uint32(eu-5) < 4 {
		goto ai
	}
	if eu != 0 {
		goto a
	}
	goto ai
fo:
	if eu != 0 {
		goto a
	}
	if uint64(AB) < uint64(aO) {
		goto cM
	}
	goto a
bm:
	azT = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[24])))
	if azT != 0 {
		m6 = 1
		goto K
	}
	Oi = 0
	apV = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[41]))))
	if apV == Oi {
		m6 = Oi
		goto K
	}
	apW = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[67]))))
	m6 = apW ^ 1
	goto K
fr:
	if Gd != 0 {
		goto bm
	}
	m6 = 0
	goto K
aM:
	Oo = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Oo)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Oo)
	ba = Kl
	ex = Gg
	goto y
fs:
	apX = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(apX)
	if gi != 0 {
		goto oN
	}
	Oj = 3
oO:
	Kl = jX
	Gg = Oj
	goto aM
oN:
	Oj = 5
	goto oO
oP:
	AK = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22])))
	ap8 = 0
	if guarded && uint64(AK+j4) >= m.MaxMem || !guarded && uint64(AK+j4)|(m.MemSize.Load()-uint64(AK+j4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AK+j4))) = uint8(ap8)
	Y6 = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21])))
	j5 = Y6 + 1
	*(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21]))) = j5
	ap9 = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[50]))))
	if ap9 != 0 {
		goto oQ
	}
	bt = 3
oR:
	if 32766 < uint64(Y6) {
		Kl = j5
		Gg = bt
		goto aM
	}
	AL = *(*int64)(unsafe.Add(a, uint64(d)))
	aqa = 1
	if guarded && uint64(AL+j5) >= m.MaxMem || !guarded && uint64(AL+j5)|(m.MemSize.Load()-uint64(AL+j5+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AL+j5))) = uint8(aqa)
	Y7 = *(*int64)(unsafe.Add(a, uint64(e)))
	j6 = Y7 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j6
	if 32767 <= uint64(Y7) {
		goto oS
	}
	AM = *(*int64)(unsafe.Add(a, uint64(d)))
	aqb = bt + 13
	if guarded && uint64(AM+j6) >= m.MaxMem || !guarded && uint64(AM+j6)|(m.MemSize.Load()-uint64(AM+j6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AM+j6))) = uint8(aqb)
	Y8 = *(*int64)(unsafe.Add(a, uint64(e)))
	j7 = Y8 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j7
	if 32767 <= uint64(Y8) {
		goto oT
	}
	AN = *(*int64)(unsafe.Add(a, uint64(d)))
	aqc = 2
	if guarded && uint64(AN+j7) >= m.MaxMem || !guarded && uint64(AN+j7)|(m.MemSize.Load()-uint64(AN+j7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AN+j7))) = uint8(aqc)
	Y9 = *(*int64)(unsafe.Add(a, uint64(e)))
	j8 = Y9 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j8
	if 32767 <= uint64(Y9) {
		goto oU
	}
	AO = *(*int64)(unsafe.Add(a, uint64(d)))
	aqd = 96
	if guarded && uint64(AO+j8) >= m.MaxMem || !guarded && uint64(AO+j8)|(m.MemSize.Load()-uint64(AO+j8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AO+j8))) = uint8(aqd)
	Za = *(*int64)(unsafe.Add(a, uint64(e)))
	j9 = Za + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j9
	if 32767 <= uint64(Za) {
		goto oV
	}
	AP = *(*int64)(unsafe.Add(a, uint64(d)))
	aqe = 4
	if guarded && uint64(AP+j9) >= m.MaxMem || !guarded && uint64(AP+j9)|(m.MemSize.Load()-uint64(AP+j9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AP+j9))) = uint8(aqe)
	Zb = *(*int64)(unsafe.Add(a, uint64(e)))
	ka = Zb + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ka
	if 32767 <= uint64(Zb) {
		goto oW
	}
	AQ = *(*int64)(unsafe.Add(a, uint64(d)))
	aqf = 126
	if guarded && uint64(AQ+ka) >= m.MaxMem || !guarded && uint64(AQ+ka)|(m.MemSize.Load()-uint64(AQ+ka+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AQ+ka))) = uint8(aqf)
	Zc = *(*int64)(unsafe.Add(a, uint64(e)))
	kb = Zc + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kb
	if 32767 <= uint64(Zc) {
		goto oX
	}
	AR = *(*int64)(unsafe.Add(a, uint64(d)))
	aqg = 126
	if guarded && uint64(AR+kb) >= m.MaxMem || !guarded && uint64(AR+kb)|(m.MemSize.Load()-uint64(AR+kb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AR+kb))) = uint8(aqg)
	Zd = *(*int64)(unsafe.Add(a, uint64(e)))
	kc = Zd + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kc
	if 32767 <= uint64(Zd) {
		goto oY
	}
	AS = *(*int64)(unsafe.Add(a, uint64(d)))
	aqh = 126
	if guarded && uint64(AS+kc) >= m.MaxMem || !guarded && uint64(AS+kc)|(m.MemSize.Load()-uint64(AS+kc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AS+kc))) = uint8(aqh)
	Ze = *(*int64)(unsafe.Add(a, uint64(e)))
	kd = Ze + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kd
	if 32767 <= uint64(Ze) {
		goto oZ
	}
	AT = *(*int64)(unsafe.Add(a, uint64(d)))
	aqj = 126
	if guarded && uint64(AT+kd) >= m.MaxMem || !guarded && uint64(AT+kd)|(m.MemSize.Load()-uint64(AT+kd+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AT+kd))) = uint8(aqj)
	Zf = *(*int64)(unsafe.Add(a, uint64(e)))
	ke = Zf + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ke
	if uint64(Zf) < 32767 {
		goto o0
	}
	bM = ke
p:
	Gf = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gf)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gf)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gf)
	ba = bM
	ex = bt
	goto y
ft:
	AF = *(*int64)(unsafe.Add(a, uint64(d)))
	ap1 = 109
	if guarded && uint64(AF+j0) >= m.MaxMem || !guarded && uint64(AF+j0)|(m.MemSize.Load()-uint64(AF+j0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AF+j0))) = uint8(ap1)
	Y1 = *(*int64)(unsafe.Add(a, uint64(e)))
	j1 = Y1 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j1
	if uint64(Y1) <= 32766 {
		goto o1
	}
	Y3 = j1
o2:
	ap3 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ap3)
	AJ = Y3
	goto aj
o3:
	AH = *(*int64)(unsafe.Add(a, uint64(d)))
	ap4 = 0
	if guarded && uint64(AH+j2) >= m.MaxMem || !guarded && uint64(AH+j2)|(m.MemSize.Load()-uint64(AH+j2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AH+j2))) = uint8(ap4)
	Y4 = *(*int64)(unsafe.Add(a, uint64(e)))
	j3 = Y4 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j3
	if 32766 < uint64(Y4) {
		AJ = j3
		goto aj
	}
	AI = *(*int64)(unsafe.Add(a, uint64(d)))
	ap5 = 0
	if guarded && uint64(AI+j3) >= m.MaxMem || !guarded && uint64(AI+j3)|(m.MemSize.Load()-uint64(AI+j3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AI+j3))) = uint8(ap5)
	Y5 = *(*int64)(unsafe.Add(a, uint64(e)))
	j4 = Y5 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j4
	if uint64(Y5) < 32767 {
		goto oP
	}
	AJ = j4
	goto aj
o1:
	AG = *(*int64)(unsafe.Add(a, uint64(d)))
	ap2 = 1
	if guarded && uint64(AG+j1) >= m.MaxMem || !guarded && uint64(AG+j1)|(m.MemSize.Load()-uint64(AG+j1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AG+j1))) = uint8(ap2)
	Y2 = *(*int64)(unsafe.Add(a, uint64(e)))
	j2 = Y2 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = j2
	if uint64(Y2) < 32767 {
		goto o3
	}
	Y3 = j2
	goto o2
fu:
	Ol = 5
	goto fv
oQ:
	bt = 5
	goto oR
o0:
	AU = *(*int64)(unsafe.Add(a, uint64(d)))
	aqk = 1
	if guarded && uint64(AU+ke) >= m.MaxMem || !guarded && uint64(AU+ke)|(m.MemSize.Load()-uint64(AU+ke+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AU+ke))) = uint8(aqk)
	Zg = *(*int64)(unsafe.Add(a, uint64(e)))
	kf = Zg + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kf
	if 32766 < uint64(Zg) {
		Kl = kf
		Gg = bt
		goto aM
	}
	AV = *(*int64)(unsafe.Add(a, uint64(d)))
	aql = 126
	if guarded && uint64(AV+kf) >= m.MaxMem || !guarded && uint64(AV+kf)|(m.MemSize.Load()-uint64(AV+kf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AV+kf))) = uint8(aql)
	Zh = *(*int64)(unsafe.Add(a, uint64(e)))
	kg = Zh + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kg
	if 32767 <= uint64(Zh) {
		goto o4
	}
	AW = *(*int64)(unsafe.Add(a, uint64(d)))
	aqn = 96
	if guarded && uint64(AW+kg) >= m.MaxMem || !guarded && uint64(AW+kg)|(m.MemSize.Load()-uint64(AW+kg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AW+kg))) = uint8(aqn)
	Zi = *(*int64)(unsafe.Add(a, uint64(e)))
	kh = Zi + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kh
	if 32767 <= uint64(Zi) {
		goto o5
	}
	AX = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(AX+kh) >= m.MaxMem || !guarded && uint64(AX+kh)|(m.MemSize.Load()-uint64(AX+kh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AX+kh))) = uint8(bt)
	azU = *(*int64)(unsafe.Add(a, uint64(e)))
	Zj = azU + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zj
	ba = Zj
	ex = bt
	goto y
oS:
	cg = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(cg)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(cg)
	bM = j6
	goto p
oT:
	ew = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ew)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ew)
	bM = j7
	goto p
oU:
	gj = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gj)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gj)
	bM = j8
	goto p
oV:
	m7 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m7)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m7)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m7)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m7)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m7)
	bM = j9
	goto p
oW:
	s6 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s6)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s6)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s6)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s6)
	bM = ka
	goto p
oX:
	Ge = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Ge)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Ge)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Ge)
	bM = kb
	goto p
oY:
	On = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(On)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(On)
	bM = kc
	goto p
oZ:
	aqi = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqi)
	bM = kd
	goto p
o4:
	aqm = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqm)
	ba = kg
	ex = bt
	goto y
o5:
	aqo = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqo)
	ba = kh
	ex = bt
	goto y
fw:
	AY = *(*int64)(unsafe.Add(a, uint64(d)))
	aqp = 126
	if guarded && uint64(AY+ba) >= m.MaxMem || !guarded && uint64(AY+ba)|(m.MemSize.Load()-uint64(AY+ba+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(AY+ba))) = uint8(aqp)
	azV = *(*int64)(unsafe.Add(a, uint64(e)))
	Zk = azV + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Zk
	fr = Zk
	goto fx
fy:
	aqr = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqr)
	fs = fr
	goto fz
fA:
	aqt = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqt)
	dM = fs
	goto fB
fC:
	aqv = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqv)
	ft = dM
	goto fD
fE:
	aqx = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqx)
	dN = ft
	goto fF
fG:
	aqz = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqz)
	fu = dN
	goto fH
fI:
	aqB = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqB)
	bN = fu
	goto ak
fJ:
	aqD = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqD)
	dO = bN
	goto bo
fK:
	aqF = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqF)
	dO = ki
	goto bo
fR:
	Bb = *(*int64)(unsafe.Add(a, uint64(d)))
	aqL = 3
	if guarded && uint64(Bb+kl) >= m.MaxMem || !guarded && uint64(Bb+kl)|(m.MemSize.Load()-uint64(Bb+kl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bb+kl))) = uint8(aqL)
	Zw = *(*int64)(unsafe.Add(a, uint64(e)))
	km = Zw + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = km
	if uint64(Zw) <= 32766 {
		goto o6
	}
	Zy = km
o7:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(bu)
	D = Zy
	goto d
fL:
	Oq = 14
	goto fM
fN:
	Or = 18
	goto fO
fP:
	Os = 2
	goto fQ
o8:
	Bd = *(*int64)(unsafe.Add(a, uint64(d)))
	aqN = 110
	if guarded && uint64(Bd+kn) >= m.MaxMem || !guarded && uint64(Bd+kn)|(m.MemSize.Load()-uint64(Bd+kn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bd+kn))) = uint8(aqN)
	Zz = *(*int64)(unsafe.Add(a, uint64(e)))
	ko = Zz + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ko
	if uint64(Zz) <= 32766 {
		goto o9
	}
	ZB = ko
pa:
	ch = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ch)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ch)
	D = ZB
	goto d
o6:
	Bc = *(*int64)(unsafe.Add(a, uint64(d)))
	aqM = 101
	if guarded && uint64(Bc+km) >= m.MaxMem || !guarded && uint64(Bc+km)|(m.MemSize.Load()-uint64(Bc+km+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bc+km))) = uint8(aqM)
	Zx = *(*int64)(unsafe.Add(a, uint64(e)))
	kn = Zx + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kn
	if uint64(Zx) < 32767 {
		goto o8
	}
	Zy = kn
	goto o7
pb:
	Bf = *(*int64)(unsafe.Add(a, uint64(d)))
	aqP = 6
	if guarded && uint64(Bf+kp) >= m.MaxMem || !guarded && uint64(Bf+kp)|(m.MemSize.Load()-uint64(Bf+kp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bf+kp))) = uint8(aqP)
	ZC = *(*int64)(unsafe.Add(a, uint64(e)))
	kq = ZC + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kq
	if 32767 <= uint64(ZC) {
		goto pc
	}
	Bg = *(*int64)(unsafe.Add(a, uint64(d)))
	aqQ = 109
	if guarded && uint64(Bg+kq) >= m.MaxMem || !guarded && uint64(Bg+kq)|(m.MemSize.Load()-uint64(Bg+kq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bg+kq))) = uint8(aqQ)
	ZD = *(*int64)(unsafe.Add(a, uint64(e)))
	kr = ZD + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kr
	if 32767 <= uint64(ZD) {
		goto pd
	}
	Bh = *(*int64)(unsafe.Add(a, uint64(d)))
	aqR = 101
	if guarded && uint64(Bh+kr) >= m.MaxMem || !guarded && uint64(Bh+kr)|(m.MemSize.Load()-uint64(Bh+kr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bh+kr))) = uint8(aqR)
	ZE = *(*int64)(unsafe.Add(a, uint64(e)))
	ks = ZE + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ks
	if 32767 <= uint64(ZE) {
		goto pe
	}
	Bi = *(*int64)(unsafe.Add(a, uint64(d)))
	aqS = 109
	if guarded && uint64(Bi+ks) >= m.MaxMem || !guarded && uint64(Bi+ks)|(m.MemSize.Load()-uint64(Bi+ks+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bi+ks))) = uint8(aqS)
	ZF = *(*int64)(unsafe.Add(a, uint64(e)))
	kt = ZF + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kt
	if 32767 <= uint64(ZF) {
		goto pf
	}
	Bj = *(*int64)(unsafe.Add(a, uint64(d)))
	aqT = 111
	if guarded && uint64(Bj+kt) >= m.MaxMem || !guarded && uint64(Bj+kt)|(m.MemSize.Load()-uint64(Bj+kt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bj+kt))) = uint8(aqT)
	ZG = *(*int64)(unsafe.Add(a, uint64(e)))
	ku = ZG + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ku
	if 32767 <= uint64(ZG) {
		goto pg
	}
	Bk = *(*int64)(unsafe.Add(a, uint64(d)))
	aqU = 114
	if guarded && uint64(Bk+ku) >= m.MaxMem || !guarded && uint64(Bk+ku)|(m.MemSize.Load()-uint64(Bk+ku+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bk+ku))) = uint8(aqU)
	ZH = *(*int64)(unsafe.Add(a, uint64(e)))
	kv = ZH + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kv
	if 32767 <= uint64(ZH) {
		goto ph
	}
	Bl = *(*int64)(unsafe.Add(a, uint64(d)))
	aqV = 121
	if guarded && uint64(Bl+kv) >= m.MaxMem || !guarded && uint64(Bl+kv)|(m.MemSize.Load()-uint64(Bl+kv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bl+kv))) = uint8(aqV)
	ZI = *(*int64)(unsafe.Add(a, uint64(e)))
	kw = ZI + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kw
	if 32767 <= uint64(ZI) {
		goto pi
	}
	Bm = *(*int64)(unsafe.Add(a, uint64(d)))
	aqX = 2
	if guarded && uint64(Bm+kw) >= m.MaxMem || !guarded && uint64(Bm+kw)|(m.MemSize.Load()-uint64(Bm+kw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bm+kw))) = uint8(aqX)
	az3 = *(*int64)(unsafe.Add(a, uint64(e)))
	ZJ = az3 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ZJ
	D = ZJ
	goto d
o9:
	Be = *(*int64)(unsafe.Add(a, uint64(d)))
	aqO = 118
	if guarded && uint64(Be+ko) >= m.MaxMem || !guarded && uint64(Be+ko)|(m.MemSize.Load()-uint64(Be+ko+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Be+ko))) = uint8(aqO)
	ZA = *(*int64)(unsafe.Add(a, uint64(e)))
	kp = ZA + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kp
	if uint64(ZA) < 32767 {
		goto pb
	}
	ZB = kp
	goto pa
pc:
	ey = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ey)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ey)
	D = kq
	goto d
pd:
	gk = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gk)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(gk)
	D = kr
	goto d
pe:
	m8 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m8)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(m8)
	D = ks
	goto d
pf:
	s7 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s7)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s7)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s7)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s7)
	D = kt
	goto d
pg:
	Gh = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gh)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gh)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gh)
	D = ku
	goto d
ph:
	Ot = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Ot)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Ot)
	D = kv
	goto d
pi:
	aqW = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqW)
	D = kw
	goto d
pj:
	Bu = *(*int64)(unsafe.Add(a, uint64(d)))
	if Ov != 0 {
		goto pk
	}
	Oy = 16
pl:
	if guarded && uint64(Bu+kA) >= m.MaxMem || !guarded && uint64(Bu+kA)|(m.MemSize.Load()-uint64(Bu+kA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bu+kA))) = uint8(Oy)
	az5 = *(*int64)(unsafe.Add(a, uint64(e)))
	Km = az5 + 1
	goto fX
fS:
	if 32768 <= uint64(D) {
		goto pm
	}
	Bn = *(*int64)(unsafe.Add(a, uint64(d)))
	Ov = Ou & 1
	if Ov != 0 {
		goto pn
	}
	Ow = 7
po:
	if guarded && uint64(Bn+D) >= m.MaxMem || !guarded && uint64(Bn+D)|(m.MemSize.Load()-uint64(Bn+D+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bn+D))) = uint8(Ow)
	ZK = *(*int64)(unsafe.Add(a, uint64(e)))
	kx = ZK + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kx
	if 32766 < uint64(ZK) {
		Br = kx
		goto aN
	}
	Bo = *(*int64)(unsafe.Add(a, uint64(d)))
	aq0 = 0
	if guarded && uint64(Bo+kx) >= m.MaxMem || !guarded && uint64(Bo+kx)|(m.MemSize.Load()-uint64(Bo+kx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bo+kx))) = uint8(aq0)
	ZL = *(*int64)(unsafe.Add(a, uint64(e)))
	ky = ZL + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ky
	if 32766 < uint64(ZL) {
		Br = ky
		goto aN
	}
	Bp = *(*int64)(unsafe.Add(a, uint64(d)))
	aq1 = 128
	if guarded && uint64(Bp+ky) >= m.MaxMem || !guarded && uint64(Bp+ky)|(m.MemSize.Load()-uint64(Bp+ky+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bp+ky))) = uint8(aq1)
	ZM = *(*int64)(unsafe.Add(a, uint64(e)))
	kz = ZM + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kz
	if 32766 < uint64(ZM) {
		Br = kz
		goto aN
	}
	Bq = *(*int64)(unsafe.Add(a, uint64(d)))
	aq2 = 128
	if guarded && uint64(Bq+kz) >= m.MaxMem || !guarded && uint64(Bq+kz)|(m.MemSize.Load()-uint64(Bq+kz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bq+kz))) = uint8(aq2)
	ZN = *(*int64)(unsafe.Add(a, uint64(e)))
	kA = ZN + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kA
	if uint64(ZN) < 32767 {
		goto pj
	}
	Br = kA
aN:
	aq3 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aq3)
	bb = Br
	goto L
pm:
	aqZ = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aqZ)
	bb = D
	goto L
pn:
	Ow = 3
	goto po
fT:
	aq4 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aq4)
	bb = D
	goto L
fU:
	Ox = 0
	goto fV
fW:
	aq5 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(aq5)
	bb = kB
	goto L
pk:
	Oy = 4
	goto pl
bp:
	if gi != 0 {
		goto pp
	}
	na = 1
pq:
	if 32768 <= uint64(fv) {
		aab = fv
		OC = na
		goto f3
	}
	BJ = *(*int64)(unsafe.Add(a, uint64(d)))
	arq = 3
	if guarded && uint64(BJ+fv) >= m.MaxMem || !guarded && uint64(BJ+fv)|(m.MemSize.Load()-uint64(BJ+fv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BJ+fv))) = uint8(arq)
	Z7 = *(*int64)(unsafe.Add(a, uint64(e)))
	kQ = Z7 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kQ
	if 32766 < uint64(Z7) {
		Kp = kQ
		goto cN
	}
	BK = *(*int64)(unsafe.Add(a, uint64(d)))
	arr = gi | 2
	if guarded && uint64(BK+kQ) >= m.MaxMem || !guarded && uint64(BK+kQ)|(m.MemSize.Load()-uint64(BK+kQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BK+kQ))) = uint8(arr)
	Z8 = *(*int64)(unsafe.Add(a, uint64(e)))
	kR = Z8 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kR
	if 32766 < uint64(Z8) {
		Kp = kR
		goto cN
	}
	BL = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(BL+kR) >= m.MaxMem || !guarded && uint64(BL+kR)|(m.MemSize.Load()-uint64(BL+kR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BL+kR))) = uint8(na)
	Z9 = *(*int64)(unsafe.Add(a, uint64(e)))
	kS = Z9 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kS
	if uint64(Z9) < 32767 {
		goto pr
	}
	Kp = kS
cN:
	ars = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ars)
	bO = Kp
	Gj = na
	goto bs
ps:
	BF = *(*int64)(unsafe.Add(a, uint64(d)))
	ark = 1
	if guarded && uint64(BF+kL) >= m.MaxMem || !guarded && uint64(BF+kL)|(m.MemSize.Load()-uint64(BF+kL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BF+kL))) = uint8(ark)
	Z1 = *(*int64)(unsafe.Add(a, uint64(e)))
	kN = Z1 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kN
	if 32766 < uint64(Z1) {
		Ko = kN
		goto bq
	}
	BG = *(*int64)(unsafe.Add(a, uint64(d)))
	arl = 112
	if guarded && uint64(BG+kN) >= m.MaxMem || !guarded && uint64(BG+kN)|(m.MemSize.Load()-uint64(BG+kN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BG+kN))) = uint8(arl)
	Z2 = *(*int64)(unsafe.Add(a, uint64(e)))
	kO = Z2 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kO
	if 32767 <= uint64(Z2) {
		Z5 = kO
		goto fZ
	}
	BH = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22])))
	arm = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[33]))))
	if arm != 0 {
		goto pt
	}
	OA = 4
pu:
	if guarded && uint64(BH+kO) >= m.MaxMem || !guarded && uint64(BH+kO)|(m.MemSize.Load()-uint64(BH+kO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BH+kO))) = uint8(OA)
	Z3 = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21])))
	kP = Z3 + 1
	*(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21]))) = kP
	if 32767 <= uint64(Z3) {
		Z6 = kP
		goto f0
	}
	BI = *(*int64)(unsafe.Add(a, uint64(d)))
	arn = 0
	if guarded && uint64(BI+kP) >= m.MaxMem || !guarded && uint64(BI+kP)|(m.MemSize.Load()-uint64(BI+kP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BI+kP))) = uint8(arn)
	az6 = *(*int64)(unsafe.Add(a, uint64(e)))
	Z4 = az6 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = Z4
	fv = Z4
	goto bp
fY:
	By = *(*int64)(unsafe.Add(a, uint64(d)))
	arb = 118
	if guarded && uint64(By+kE) >= m.MaxMem || !guarded && uint64(By+kE)|(m.MemSize.Load()-uint64(By+kE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(By+kE))) = uint8(arb)
	ZS = *(*int64)(unsafe.Add(a, uint64(e)))
	kF = ZS + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kF
	if uint64(ZS) <= 32766 {
		goto pv
	}
	ZU = kF
pw:
	s8 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s8)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s8)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s8)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(s8)
	kM = ZU
	goto z
px:
	BA = *(*int64)(unsafe.Add(a, uint64(d)))
	ard = 116
	if guarded && uint64(BA+kG) >= m.MaxMem || !guarded && uint64(BA+kG)|(m.MemSize.Load()-uint64(BA+kG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BA+kG))) = uint8(ard)
	ZV = *(*int64)(unsafe.Add(a, uint64(e)))
	kH = ZV + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kH
	if uint64(ZV) <= 32766 {
		goto py
	}
	ZX = kH
pz:
	Gi = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gi)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gi)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gi)
	kM = ZX
	goto z
pv:
	Bz = *(*int64)(unsafe.Add(a, uint64(d)))
	arc = 5
	if guarded && uint64(Bz+kF) >= m.MaxMem || !guarded && uint64(Bz+kF)|(m.MemSize.Load()-uint64(Bz+kF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Bz+kF))) = uint8(arc)
	ZT = *(*int64)(unsafe.Add(a, uint64(e)))
	kG = ZT + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kG
	if uint64(ZT) < 32767 {
		goto px
	}
	ZU = kG
	goto pw
pA:
	BC = *(*int64)(unsafe.Add(a, uint64(d)))
	arf = 98
	if guarded && uint64(BC+kI) >= m.MaxMem || !guarded && uint64(BC+kI)|(m.MemSize.Load()-uint64(BC+kI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BC+kI))) = uint8(arf)
	ZY = *(*int64)(unsafe.Add(a, uint64(e)))
	kJ = ZY + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kJ
	if 32767 <= uint64(ZY) {
		goto pB
	}
	BD = *(*int64)(unsafe.Add(a, uint64(d)))
	arg = 108
	if guarded && uint64(BD+kJ) >= m.MaxMem || !guarded && uint64(BD+kJ)|(m.MemSize.Load()-uint64(BD+kJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BD+kJ))) = uint8(arg)
	ZZ = *(*int64)(unsafe.Add(a, uint64(e)))
	kK = ZZ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kK
	if 32767 <= uint64(ZZ) {
		goto pC
	}
	BE = *(*int64)(unsafe.Add(a, uint64(d)))
	ari = 101
	if guarded && uint64(BE+kK) >= m.MaxMem || !guarded && uint64(BE+kK)|(m.MemSize.Load()-uint64(BE+kK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BE+kK))) = uint8(ari)
	Z0 = *(*int64)(unsafe.Add(a, uint64(e)))
	kL = Z0 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kL
	if uint64(Z0) < 32767 {
		goto ps
	}
	kM = kL
	goto z
py:
	BB = *(*int64)(unsafe.Add(a, uint64(d)))
	are = 97
	if guarded && uint64(BB+kH) >= m.MaxMem || !guarded && uint64(BB+kH)|(m.MemSize.Load()-uint64(BB+kH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BB+kH))) = uint8(are)
	ZW = *(*int64)(unsafe.Add(a, uint64(e)))
	kI = ZW + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kI
	if uint64(ZW) < 32767 {
		goto pA
	}
	ZX = kI
	goto pz
pB:
	Oz = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Oz)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Oz)
	kM = kJ
	goto z
pC:
	arh = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(arh)
	kM = kK
	goto z
pt:
	OA = 0
	goto pu
f1:
	OB = 2
	goto f2
pp:
	na = 2
	goto pq
pr:
	BM = *(*int64)(unsafe.Add(a, uint64(d)))
	art = 0
	if guarded && uint64(BM+kS) >= m.MaxMem || !guarded && uint64(BM+kS)|(m.MemSize.Load()-uint64(BM+kS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BM+kS))) = uint8(art)
	az7 = *(*int64)(unsafe.Add(a, uint64(e)))
	aaa = az7 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = aaa
	bO = aaa
	Gj = na
	goto bs
O:
	Gl = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gl)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gl)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gl)
	v = Cg
	w = Ch
	goto u
bt:
	ar2 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ar2)
	Cg = aaE
	Ch = aaF
	goto O
M:
	aaE = qw
	aaF = qw
	goto bt
t:
	ar1 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ar1)
	qw = ld
	goto M
A:
	ar0 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ar0)
	ld = qv
	goto t
N:
	arZ = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(arZ)
	qv = Cf
	goto A
f4:
	if 32768 <= uint64(bO) {
		ld = bO
		goto t
	}
	BN = *(*int64)(unsafe.Add(a, uint64(d)))
	arv = 1
	if guarded && uint64(BN+bO) >= m.MaxMem || !guarded && uint64(BN+bO)|(m.MemSize.Load()-uint64(BN+bO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BN+bO))) = uint8(arv)
	aac = *(*int64)(unsafe.Add(a, uint64(e)))
	kT = aac + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kT
	if 32766 < uint64(aac) {
		ld = kT
		goto t
	}
	BO = *(*int64)(unsafe.Add(a, uint64(d)))
	arw = 6
	if guarded && uint64(BO+kT) >= m.MaxMem || !guarded && uint64(BO+kT)|(m.MemSize.Load()-uint64(BO+kT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BO+kT))) = uint8(arw)
	aad = *(*int64)(unsafe.Add(a, uint64(e)))
	kU = aad + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kU
	if uint64(aad) <= 32766 {
		goto pD
	}
	aaf = kU
pE:
	ary = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ary)
	Cf = aaf
	goto N
pF:
	BQ = *(*int64)(unsafe.Add(a, uint64(d)))
	arz = 1
	if guarded && uint64(BQ+kV) >= m.MaxMem || !guarded && uint64(BQ+kV)|(m.MemSize.Load()-uint64(BQ+kV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BQ+kV))) = uint8(arz)
	aag = *(*int64)(unsafe.Add(a, uint64(e)))
	kW = aag + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kW
	if 32766 < uint64(aag) {
		Cf = kW
		goto N
	}
	BR = *(*int64)(unsafe.Add(a, uint64(d)))
	arA = 127
	if guarded && uint64(BR+kW) >= m.MaxMem || !guarded && uint64(BR+kW)|(m.MemSize.Load()-uint64(BR+kW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BR+kW))) = uint8(arA)
	aah = *(*int64)(unsafe.Add(a, uint64(e)))
	kX = aah + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kX
	if 32766 < uint64(aah) {
		Cf = kX
		goto N
	}
	BS = *(*int64)(unsafe.Add(a, uint64(d)))
	arB = 1
	if guarded && uint64(BS+kX) >= m.MaxMem || !guarded && uint64(BS+kX)|(m.MemSize.Load()-uint64(BS+kX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BS+kX))) = uint8(arB)
	aai = *(*int64)(unsafe.Add(a, uint64(e)))
	kY = aai + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kY
	if 32766 < uint64(aai) {
		qv = kY
		goto A
	}
	BT = *(*int64)(unsafe.Add(a, uint64(d)))
	arC = 65
	if guarded && uint64(BT+kY) >= m.MaxMem || !guarded && uint64(BT+kY)|(m.MemSize.Load()-uint64(BT+kY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BT+kY))) = uint8(arC)
	aaj = *(*int64)(unsafe.Add(a, uint64(e)))
	kZ = aaj + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kZ
	if 32766 < uint64(aaj) {
		qv = kZ
		goto A
	}
	BU = *(*int64)(unsafe.Add(a, uint64(d)))
	arD = 0
	if guarded && uint64(BU+kZ) >= m.MaxMem || !guarded && uint64(BU+kZ)|(m.MemSize.Load()-uint64(BU+kZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BU+kZ))) = uint8(arD)
	aak = *(*int64)(unsafe.Add(a, uint64(e)))
	k0 = aak + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = k0
	if 32766 < uint64(aak) {
		ld = k0
		goto t
	}
	BV = *(*int64)(unsafe.Add(a, uint64(d)))
	arE = 11
	if guarded && uint64(BV+k0) >= m.MaxMem || !guarded && uint64(BV+k0)|(m.MemSize.Load()-uint64(BV+k0+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BV+k0))) = uint8(arE)
	az8 = *(*int64)(unsafe.Add(a, uint64(e)))
	aal = az8 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = aal
	fw = aal
	goto f5
pD:
	BP = *(*int64)(unsafe.Add(a, uint64(d)))
	arx = 6
	if guarded && uint64(BP+kU) >= m.MaxMem || !guarded && uint64(BP+kU)|(m.MemSize.Load()-uint64(BP+kU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(BP+kU))) = uint8(arx)
	aae = *(*int64)(unsafe.Add(a, uint64(e)))
	kV = aae + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = kV
	if uint64(aae) < 32767 {
		goto pF
	}
	aaf = kV
	goto pE
f6:
	Gk = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gk)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gk)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Gk)
	v = Z
	w = Z
	goto u
f7:
	OD = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(OD)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(OD)
	v = lc
	w = Z
	goto u
f8:
	arS = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(arS)
	v = bP
	w = Z
	goto u
f9:
	OE = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(OE)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(OE)
	v = bP
	w = Z
	goto u
ga:
	Ce = *(*int64)(unsafe.Add(a, uint64(d)))
	arY = 0
	if guarded && uint64(Ce+qu) >= m.MaxMem || !guarded && uint64(Ce+qu)|(m.MemSize.Load()-uint64(Ce+qu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ce+qu))) = uint8(arY)
	az9 = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = az9 + 1
	v = bP
	w = Z
	goto u
ge:
	Cj = *(*int64)(unsafe.Add(a, uint64(d)))
	ar5 = 128
	if guarded && uint64(Cj+dP) >= m.MaxMem || !guarded && uint64(Cj+dP)|(m.MemSize.Load()-uint64(Cj+dP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cj+dP))) = uint8(ar5)
	aaI = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qy = aaI + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qy
	if 32767 <= uint64(aaI) {
		goto pG
	}
	Ck = *(*int64)(unsafe.Add(a, uint64(d)))
	ar7 = 128
	if guarded && uint64(Ck+qy) >= m.MaxMem || !guarded && uint64(Ck+qy)|(m.MemSize.Load()-uint64(Ck+qy+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ck+qy))) = uint8(ar7)
	aaJ = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qz = aaJ + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qz
	if 32766 < uint64(aaJ) {
		goto aO
	}
	Cl = *(*int64)(unsafe.Add(a, uint64(d)))
	ar8 = 128
	if guarded && uint64(Cl+qz) >= m.MaxMem || !guarded && uint64(Cl+qz)|(m.MemSize.Load()-uint64(Cl+qz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cl+qz))) = uint8(ar8)
	aaK = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qA = aaK + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qA
	if 32766 < uint64(aaK) {
		goto aO
	}
	Cm = *(*int64)(unsafe.Add(a, uint64(d)))
	ar9 = 128
	if guarded && uint64(Cm+qA) >= m.MaxMem || !guarded && uint64(Cm+qA)|(m.MemSize.Load()-uint64(Cm+qA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cm+qA))) = uint8(ar9)
	aaL = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qB = aaL + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qB
	if uint64(aaL) < 32767 {
		goto pH
	}
aO:
	asa = 0
	*(*uint8)(unsafe.Add(a, uint64(qx))) = uint8(asa)
	Kq = dP
	bk = qx
	goto bv
gb:
	aaH = le
	lf = d + 4660
	goto gf
gc:
	OF = 3
	goto gd
pH:
	Cn = *(*int64)(unsafe.Add(a, uint64(d)))
	asb = 0
	if guarded && uint64(Cn+qB) >= m.MaxMem || !guarded && uint64(Cn+qB)|(m.MemSize.Load()-uint64(Cn+qB+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cn+qB))) = uint8(asb)
	aAa = *(*int64)(unsafe.Add(a, uint64(d)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aAa + 1
	Kq = dP
	bk = qx
	goto bv
pG:
	ar6 = 0
	*(*uint8)(unsafe.Add(a, uint64(qx))) = uint8(ar6)
	goto aO
gg:
	Co = *(*int64)(unsafe.Add(a, uint64(d)))
	asc = 126
	if guarded && uint64(Co+qC) >= m.MaxMem || !guarded && uint64(Co+qC)|(m.MemSize.Load()-uint64(Co+qC+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Co+qC))) = uint8(asc)
	aAb = *(*int64)(unsafe.Add(a, uint64(d)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aAb + 1
	goto gh
gi:
	qD = *(*int64)(unsafe.Add(a, uint64(d)+8))
	if 32767 < uint64(qD) {
		goto H
	}
	Cp = *(*int64)(unsafe.Add(a, uint64(d)))
	asf = 128
	if guarded && uint64(Cp+qD) >= m.MaxMem || !guarded && uint64(Cp+qD)|(m.MemSize.Load()-uint64(Cp+qD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cp+qD))) = uint8(asf)
	aaM = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qE = aaM + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qE
	if 32766 < uint64(aaM) {
		goto H
	}
	Cq = *(*int64)(unsafe.Add(a, uint64(d)))
	asg = 128
	if guarded && uint64(Cq+qE) >= m.MaxMem || !guarded && uint64(Cq+qE)|(m.MemSize.Load()-uint64(Cq+qE+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cq+qE))) = uint8(asg)
	aaN = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qF = aaN + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qF
	if 32766 < uint64(aaN) {
		goto H
	}
	Cr = *(*int64)(unsafe.Add(a, uint64(d)))
	ash = 128
	if guarded && uint64(Cr+qF) >= m.MaxMem || !guarded && uint64(Cr+qF)|(m.MemSize.Load()-uint64(Cr+qF+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cr+qF))) = uint8(ash)
	aaO = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qG = aaO + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qG
	if 32766 < uint64(aaO) {
		goto H
	}
	Cs = *(*int64)(unsafe.Add(a, uint64(d)))
	asi = 128
	if guarded && uint64(Cs+qG) >= m.MaxMem || !guarded && uint64(Cs+qG)|(m.MemSize.Load()-uint64(Cs+qG+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cs+qG))) = uint8(asi)
	aaP = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qH = aaP + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qH
	if 32766 < uint64(aaP) {
		goto H
	}
	Ct = *(*int64)(unsafe.Add(a, uint64(d)))
	asj = 0
	if guarded && uint64(Ct+qH) >= m.MaxMem || !guarded && uint64(Ct+qH)|(m.MemSize.Load()-uint64(Ct+qH+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ct+qH))) = uint8(asj)
	aAc = *(*int64)(unsafe.Add(a, uint64(d)+8))
	aaQ = aAc + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aaQ
	lg = aaQ
pI:
	if uint64(lg) <= 32767 {
		goto pJ
	}
	asm = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asm)
	aAf = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lh = aAf
pK:
	if 32767 < uint64(lh) {
		goto I
	}
	Cv = *(*int64)(unsafe.Add(a, uint64(d)))
	asn = 128
	if guarded && uint64(Cv+lh) >= m.MaxMem || !guarded && uint64(Cv+lh)|(m.MemSize.Load()-uint64(Cv+lh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cv+lh))) = uint8(asn)
	aaS = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qI = aaS + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qI
	if 32766 < uint64(aaS) {
		goto I
	}
	Cw = *(*int64)(unsafe.Add(a, uint64(d)))
	aso = 128
	if guarded && uint64(Cw+qI) >= m.MaxMem || !guarded && uint64(Cw+qI)|(m.MemSize.Load()-uint64(Cw+qI+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cw+qI))) = uint8(aso)
	aaT = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qJ = aaT + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qJ
	if 32766 < uint64(aaT) {
		goto I
	}
	Cx = *(*int64)(unsafe.Add(a, uint64(d)))
	asp = 128
	if guarded && uint64(Cx+qJ) >= m.MaxMem || !guarded && uint64(Cx+qJ)|(m.MemSize.Load()-uint64(Cx+qJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cx+qJ))) = uint8(asp)
	aaU = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qK = aaU + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qK
	if 32766 < uint64(aaU) {
		goto I
	}
	Cy = *(*int64)(unsafe.Add(a, uint64(d)))
	asq = 128
	if guarded && uint64(Cy+qK) >= m.MaxMem || !guarded && uint64(Cy+qK)|(m.MemSize.Load()-uint64(Cy+qK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cy+qK))) = uint8(asq)
	aaV = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qL = aaV + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qL
	if 32766 < uint64(aaV) {
		goto I
	}
	Cz = *(*int64)(unsafe.Add(a, uint64(d)))
	asr = 0
	if guarded && uint64(Cz+qL) >= m.MaxMem || !guarded && uint64(Cz+qL)|(m.MemSize.Load()-uint64(Cz+qL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cz+qL))) = uint8(asr)
	aAg = *(*int64)(unsafe.Add(a, uint64(d)+8))
	aaW = aAg + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aaW
	li = aaW
pL:
	if uint64(li) <= 32767 {
		goto pM
	}
	asu = 0
	if guarded && uint64(bk) >= m.MaxMem || !guarded && uint64(bk)|(m.MemSize.Load()-uint64(bk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(bk))) = uint8(asu)
	goto bw
H:
	ask = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(ask)
	aAd = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lg = aAd
	goto pI
pJ:
	Cu = *(*int64)(unsafe.Add(a, uint64(d)))
	asl = 123
	if guarded && uint64(Cu+lg) >= m.MaxMem || !guarded && uint64(Cu+lg)|(m.MemSize.Load()-uint64(Cu+lg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Cu+lg))) = uint8(asl)
	aAe = *(*int64)(unsafe.Add(a, uint64(d)+8))
	aaR = aAe + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aaR
	lh = aaR
	goto pK
I:
	ass = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(ass)
	aAh = *(*int64)(unsafe.Add(a, uint64(d)+8))
	li = aAh
	goto pL
pM:
	CA = *(*int64)(unsafe.Add(a, uint64(d)))
	ast = 127
	if guarded && uint64(CA+li) >= m.MaxMem || !guarded && uint64(CA+li)|(m.MemSize.Load()-uint64(CA+li+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CA+li))) = uint8(ast)
	aAi = *(*int64)(unsafe.Add(a, uint64(d)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aAi + 1
	goto bw
gj:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 1
	goto gk
pN:
	CC = *(*int64)(unsafe.Add(a, uint64(d)))
	asy = 1
	if guarded && uint64(CC+qN) >= m.MaxMem || !guarded && uint64(CC+qN)|(m.MemSize.Load()-uint64(CC+qN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CC+qN))) = uint8(asy)
	aaY = *(*int64)(unsafe.Add(a, uint64(e)))
	qO = aaY + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qO
	if 32766 < uint64(aaY) {
		goto am
	}
	CD = *(*int64)(unsafe.Add(a, uint64(d)))
	asz = 80
	if guarded && uint64(CD+qO) >= m.MaxMem || !guarded && uint64(CD+qO)|(m.MemSize.Load()-uint64(CD+qO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CD+qO))) = uint8(asz)
	aaZ = *(*int64)(unsafe.Add(a, uint64(e)))
	qP = aaZ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qP
	if 32766 < uint64(aaZ) {
		goto am
	}
	CE = *(*int64)(unsafe.Add(a, uint64(d)))
	asA = 4
	if guarded && uint64(CE+qP) >= m.MaxMem || !guarded && uint64(CE+qP)|(m.MemSize.Load()-uint64(CE+qP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CE+qP))) = uint8(asA)
	aa0 = *(*int64)(unsafe.Add(a, uint64(e)))
	qQ = aa0 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qQ
	if 32766 < uint64(aa0) {
		goto am
	}
	CF = *(*int64)(unsafe.Add(a, uint64(d)))
	asB = 64
	if guarded && uint64(CF+qQ) >= m.MaxMem || !guarded && uint64(CF+qQ)|(m.MemSize.Load()-uint64(CF+qQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CF+qQ))) = uint8(asB)
	aAj = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = aAj + 1
	goto gn
gl:
	CB = *(*int64)(unsafe.Add(a, uint64(d)))
	asw = 32
	if guarded && uint64(CB+qM) >= m.MaxMem || !guarded && uint64(CB+qM)|(m.MemSize.Load()-uint64(CB+qM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CB+qM))) = uint8(asw)
	aaX = *(*int64)(unsafe.Add(a, uint64(e)))
	qN = aaX + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = qN
	if uint64(aaX) < 32767 {
		goto pN
	}
	goto gm
gp:
	lj = *(*int64)(unsafe.Add(a, uint64(d)+8))
	if 32767 < uint64(lj) {
		Kt = lj
		goto cO
	}
	CG = *(*int64)(unsafe.Add(a, uint64(d)))
	asF = 66
	if guarded && uint64(CG+lj) >= m.MaxMem || !guarded && uint64(CG+lj)|(m.MemSize.Load()-uint64(CG+lj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CG+lj))) = uint8(asF)
	aa1 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lk = aa1 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = lk
	if 32767 <= uint64(aa1) {
		goto pO
	}
	CH = *(*int64)(unsafe.Add(a, uint64(d)))
	asH = 0
	if guarded && uint64(CH+lk) >= m.MaxMem || !guarded && uint64(CH+lk)|(m.MemSize.Load()-uint64(CH+lk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CH+lk))) = uint8(asH)
	aa2 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ll = aa2 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ll
	if 32766 < uint64(aa2) {
		CK = ll
		goto aP
	}
	CI = *(*int64)(unsafe.Add(a, uint64(d)))
	asI = 66
	if guarded && uint64(CI+ll) >= m.MaxMem || !guarded && uint64(CI+ll)|(m.MemSize.Load()-uint64(CI+ll+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CI+ll))) = uint8(asI)
	aa3 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lm = aa3 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = lm
	if 32766 < uint64(aa3) {
		CK = lm
		goto aP
	}
	CJ = *(*int64)(unsafe.Add(a, uint64(d)))
	asJ = 0
	if guarded && uint64(CJ+lm) >= m.MaxMem || !guarded && uint64(CJ+lm)|(m.MemSize.Load()-uint64(CJ+lm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CJ+lm))) = uint8(asJ)
	aa4 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ln = aa4 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ln
	if uint64(aa4) < 32767 {
		goto pP
	}
	CK = ln
aP:
	asK = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asK)
	Kr = CK
cP:
	asN = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asN)
	Ks = Kr
cQ:
	asQ = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asQ)
	Kt = Ks
cO:
	asU = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asU)
	abc = Kt
pQ:
	asV = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asV)
	CS = abc
pR:
	s9 = *(*int32)(unsafe.Add(a, uint64(d)+uint64(_consts[65])))
	if 128 <= uint32(s9) {
		goto pS
	}
	lu = CS
	OI = s9
pT:
	if 32768 <= uint64(lu) {
		goto aQ
	}
	CU = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(CU+lu) >= m.MaxMem || !guarded && uint64(CU+lu)|(m.MemSize.Load()-uint64(CU+lu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CU+lu))) = uint8(OI)
	abf = *(*int64)(unsafe.Add(a, uint64(d)+8))
	qR = abf + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = qR
	if 32766 < uint64(abf) {
		goto aQ
	}
	CV = *(*int64)(unsafe.Add(a, uint64(d)))
	asY = 26
	if guarded && uint64(CV+qR) >= m.MaxMem || !guarded && uint64(CV+qR)|(m.MemSize.Load()-uint64(CV+qR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CV+qR))) = uint8(asY)
	aAm = *(*int64)(unsafe.Add(a, uint64(d)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aAm + 1
	goto bx
pU:
	CP = *(*int64)(unsafe.Add(a, uint64(d)))
	asR = 66
	if guarded && uint64(CP+lr) >= m.MaxMem || !guarded && uint64(CP+lr)|(m.MemSize.Load()-uint64(CP+lr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CP+lr))) = uint8(asR)
	aa9 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ls = aa9 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ls
	if 32766 < uint64(aa9) {
		Kt = ls
		goto cO
	}
	CQ = *(*int64)(unsafe.Add(a, uint64(d)))
	asS = 0
	if guarded && uint64(CQ+ls) >= m.MaxMem || !guarded && uint64(CQ+ls)|(m.MemSize.Load()-uint64(CQ+ls+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CQ+ls))) = uint8(asS)
	aba = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lt = aba + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = lt
	if 32766 < uint64(aba) {
		abc = lt
		goto pQ
	}
	CR = *(*int64)(unsafe.Add(a, uint64(d)))
	asT = 16
	if guarded && uint64(CR+lt) >= m.MaxMem || !guarded && uint64(CR+lt)|(m.MemSize.Load()-uint64(CR+lt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CR+lt))) = uint8(asT)
	aAk = *(*int64)(unsafe.Add(a, uint64(d)+8))
	abb = aAk + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = abb
	CS = abb
	goto pR
pV:
	CN = *(*int64)(unsafe.Add(a, uint64(d)))
	asO = 66
	if guarded && uint64(CN+lp) >= m.MaxMem || !guarded && uint64(CN+lp)|(m.MemSize.Load()-uint64(CN+lp+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CN+lp))) = uint8(asO)
	aa7 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lq = aa7 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = lq
	if 32766 < uint64(aa7) {
		Ks = lq
		goto cQ
	}
	CO = *(*int64)(unsafe.Add(a, uint64(d)))
	asP = 0
	if guarded && uint64(CO+lq) >= m.MaxMem || !guarded && uint64(CO+lq)|(m.MemSize.Load()-uint64(CO+lq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CO+lq))) = uint8(asP)
	aa8 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lr = aa8 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = lr
	if uint64(aa8) < 32767 {
		goto pU
	}
	Ks = lr
	goto cQ
pP:
	CL = *(*int64)(unsafe.Add(a, uint64(d)))
	asL = 66
	if guarded && uint64(CL+ln) >= m.MaxMem || !guarded && uint64(CL+ln)|(m.MemSize.Load()-uint64(CL+ln+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CL+ln))) = uint8(asL)
	aa5 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lo = aa5 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = lo
	if 32766 < uint64(aa5) {
		Kr = lo
		goto cP
	}
	CM = *(*int64)(unsafe.Add(a, uint64(d)))
	asM = 0
	if guarded && uint64(CM+lo) >= m.MaxMem || !guarded && uint64(CM+lo)|(m.MemSize.Load()-uint64(CM+lo+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CM+lo))) = uint8(asM)
	aa6 = *(*int64)(unsafe.Add(a, uint64(d)+8))
	lp = aa6 + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = lp
	if uint64(aa6) < 32767 {
		goto pV
	}
	Kr = lp
	goto cP
pO:
	asG = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asG)
	CK = lk
	goto aP
aQ:
	asZ = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asZ)
	goto bx
pS:
	if 32767 < uint64(CS) {
		goto aQ
	}
	fx = CS
	Ku = base.I64_extend_i32_u(s9)
	OG = s9
pW:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint64(fx) <= 32767 {
		goto pX
	}
	asX = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(asX)
	Kv = fx
pY:
	abe = int64(uint64(Ku) >> 7)
	OH = base.I32_wrap_i64(abe)
	if base.B2i32(uint64(Ku) < 16384) == 0 {
		fx = Kv
		Ku = abe
		OG = OH
		goto pW
	}
	lu = Kv
	OI = OH
	goto pT
pX:
	CT = *(*int64)(unsafe.Add(a, uint64(d)))
	asW = OG | 128
	if guarded && uint64(CT+fx) >= m.MaxMem || !guarded && uint64(CT+fx)|(m.MemSize.Load()-uint64(CT+fx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(CT+fx))) = uint8(asW)
	aAl = *(*int64)(unsafe.Add(a, uint64(d)+8))
	abd = aAl + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = abd
	Kv = abd
	goto pY
P:
	as4 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(as4)
	goto gq
by:
	as9 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(as9)
	goto gr
h:
	auC = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if auC == 0 {
		goto pZ
	}
p0:
	lJ = *(*int64)(unsafe.Add(a, uint64(e)))
	if 32767 < uint64(lJ) {
		aco = lJ
		goto cR
	}
	Dy = *(*int64)(unsafe.Add(a, uint64(d)))
	auD = 32
	if guarded && uint64(Dy+lJ) >= m.MaxMem || !guarded && uint64(Dy+lJ)|(m.MemSize.Load()-uint64(Dy+lJ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dy+lJ))) = uint8(auD)
	acm = *(*int64)(unsafe.Add(a, uint64(e)))
	lK = acm + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lK
	if 32766 < uint64(acm) {
		aco = lK
		goto cR
	}
	Dz = *(*int64)(unsafe.Add(a, uint64(d)))
	auE = 1
	if guarded && uint64(Dz+lK) >= m.MaxMem || !guarded && uint64(Dz+lK)|(m.MemSize.Load()-uint64(Dz+lK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dz+lK))) = uint8(auE)
	aA6 = *(*int64)(unsafe.Add(a, uint64(e)))
	acn = aA6 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = acn
	ee = acn
p1:
	auG = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[33]))))
	if auG != 0 {
		goto p2
	}
	fM = ee
p3:
	if 32767 < uint64(fM) {
		DE = fM
		goto aR
	}
	DB = *(*int64)(unsafe.Add(a, uint64(d)))
	auI = 41
	if guarded && uint64(DB+fM) >= m.MaxMem || !guarded && uint64(DB+fM)|(m.MemSize.Load()-uint64(DB+fM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DB+fM))) = uint8(auI)
	acq = *(*int64)(unsafe.Add(a, uint64(e)))
	lL = acq + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lL
	if 32766 < uint64(acq) {
		DE = lL
		goto aR
	}
	DC = *(*int64)(unsafe.Add(a, uint64(d)))
	auJ = 3
	if guarded && uint64(DC+lL) >= m.MaxMem || !guarded && uint64(DC+lL)|(m.MemSize.Load()-uint64(DC+lL+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DC+lL))) = uint8(auJ)
	acr = *(*int64)(unsafe.Add(a, uint64(e)))
	lM = acr + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lM
	if 32767 <= uint64(acr) {
		DI = lM
		goto aS
	}
	DD = *(*int64)(unsafe.Add(a, uint64(d)))
	auK = 128
	if guarded && uint64(DD+lM) >= m.MaxMem || !guarded && uint64(DD+lM)|(m.MemSize.Load()-uint64(DD+lM+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DD+lM))) = uint8(auK)
	acs = *(*int64)(unsafe.Add(a, uint64(e)))
	lN = acs + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lN
	if uint64(acs) <= 32766 {
		goto p4
	}
	DE = lN
aR:
	auL = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(auL)
	DI = DE
aS:
	auP = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(auP)
	fN = DI
p5:
	auQ = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if uint32(auQ) < 9 {
		goto p6
	}
p7:
	if 32767 < uint64(fN) {
		acy = fN
		goto cS
	}
	DJ = *(*int64)(unsafe.Add(a, uint64(d)))
	auR = 34
	if guarded && uint64(DJ+fN) >= m.MaxMem || !guarded && uint64(DJ+fN)|(m.MemSize.Load()-uint64(DJ+fN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DJ+fN))) = uint8(auR)
	acw = *(*int64)(unsafe.Add(a, uint64(e)))
	lQ = acw + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lQ
	if 32766 < uint64(acw) {
		acy = lQ
		goto cS
	}
	DK = *(*int64)(unsafe.Add(a, uint64(d)))
	auS = 9
	if guarded && uint64(DK+lQ) >= m.MaxMem || !guarded && uint64(DK+lQ)|(m.MemSize.Load()-uint64(DK+lQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DK+lQ))) = uint8(auS)
	aA9 = *(*int64)(unsafe.Add(a, uint64(e)))
	acx = aA9 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = acx
	ef = acx
p8:
	auU = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[33]))))
	if auU != 0 {
		goto p9
	}
	fO = ef
qa:
	if 32767 < uint64(fO) {
		DO = fO
		goto aT
	}
	DM = *(*int64)(unsafe.Add(a, uint64(d)))
	auW = 53
	if guarded && uint64(DM+fO) >= m.MaxMem || !guarded && uint64(DM+fO)|(m.MemSize.Load()-uint64(DM+fO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DM+fO))) = uint8(auW)
	acA = *(*int64)(unsafe.Add(a, uint64(e)))
	lR = acA + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lR
	if 32766 < uint64(acA) {
		DO = lR
		goto aT
	}
	DN = *(*int64)(unsafe.Add(a, uint64(d)))
	auX = 2
	if guarded && uint64(DN+lR) >= m.MaxMem || !guarded && uint64(DN+lR)|(m.MemSize.Load()-uint64(DN+lR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DN+lR))) = uint8(auX)
	acB = *(*int64)(unsafe.Add(a, uint64(e)))
	lS = acB + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lS
	if uint64(acB) < 32767 {
		goto qb
	}
	DO = lS
aT:
	PP = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(PP)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(PP)
	rg = DO
aa:
	au7 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(au7)
	acK = rg
qc:
	au8 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(au8)
	fP = acK
qd:
	au9 = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if uint32(au9) < 8 {
		goto qe
	}
qf:
	if 32767 < uint64(fP) {
		D1 = fP
		goto ab
	}
	DX = *(*int64)(unsafe.Add(a, uint64(d)))
	ava = 34
	if guarded && uint64(DX+fP) >= m.MaxMem || !guarded && uint64(DX+fP)|(m.MemSize.Load()-uint64(DX+fP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DX+fP))) = uint8(ava)
	acL = *(*int64)(unsafe.Add(a, uint64(e)))
	l6 = acL + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = l6
	if 32767 <= uint64(acL) {
		D1 = l6
		goto ab
	}
	DY = *(*int64)(unsafe.Add(a, uint64(d)))
	avb = 8
	if guarded && uint64(DY+l6) >= m.MaxMem || !guarded && uint64(DY+l6)|(m.MemSize.Load()-uint64(DY+l6+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DY+l6))) = uint8(avb)
	acM = *(*int64)(unsafe.Add(a, uint64(e)))
	l7 = acM + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = l7
	if 32766 < uint64(acM) {
		D1 = l7
		goto ab
	}
	DZ = *(*int64)(unsafe.Add(a, uint64(d)))
	avc = 66
	if guarded && uint64(DZ+l7) >= m.MaxMem || !guarded && uint64(DZ+l7)|(m.MemSize.Load()-uint64(DZ+l7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DZ+l7))) = uint8(avc)
	acN = *(*int64)(unsafe.Add(a, uint64(e)))
	l8 = acN + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = l8
	if 32766 < uint64(acN) {
		D1 = l8
		goto ab
	}
	D0 = *(*int64)(unsafe.Add(a, uint64(d)))
	avd = 1
	if guarded && uint64(D0+l8) >= m.MaxMem || !guarded && uint64(D0+l8)|(m.MemSize.Load()-uint64(D0+l8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D0+l8))) = uint8(avd)
	aBc = *(*int64)(unsafe.Add(a, uint64(e)))
	acO = aBc + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = acO
	fQ = acO
qg:
	avf = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if uint32(avf) < 8 {
		goto qh
	}
qi:
	if 32767 < uint64(fQ) {
		Lc = fQ
		goto aU
	}
	D2 = *(*int64)(unsafe.Add(a, uint64(d)))
	avg = 32
	if guarded && uint64(D2+fQ) >= m.MaxMem || !guarded && uint64(D2+fQ)|(m.MemSize.Load()-uint64(D2+fQ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D2+fQ))) = uint8(avg)
	acP = *(*int64)(unsafe.Add(a, uint64(e)))
	l9 = acP + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = l9
	if 32767 <= uint64(acP) {
		Lc = l9
		goto aU
	}
	D3 = *(*int64)(unsafe.Add(a, uint64(d)))
	avh = 8
	if guarded && uint64(D3+l9) >= m.MaxMem || !guarded && uint64(D3+l9)|(m.MemSize.Load()-uint64(D3+l9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D3+l9))) = uint8(avh)
	acQ = *(*int64)(unsafe.Add(a, uint64(e)))
	ma = acQ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ma
	if 32766 < uint64(acQ) {
		Lc = ma
		goto aU
	}
	D4 = *(*int64)(unsafe.Add(a, uint64(d)))
	avi = 134
	if guarded && uint64(D4+ma) >= m.MaxMem || !guarded && uint64(D4+ma)|(m.MemSize.Load()-uint64(D4+ma+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D4+ma))) = uint8(avi)
	aBd = *(*int64)(unsafe.Add(a, uint64(e)))
	acR = aBd + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = acR
	fR = acR
qj:
	avk = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if uint32(avk) < 11 {
		goto qk
	}
ql:
	if uint64(fR) <= 32767 {
		goto qm
	}
	acT = fR
qn:
	avm = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(avm)
	D9 = acT
aV:
	avq = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(avq)
	Ee = D9
aW:
	avv = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(avv)
	mi = Ee
qo:
	avw = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53])))
	if uint32(avw) < 8 {
		goto qp
	}
qq:
	if 32767 < uint64(mi) {
		goto cT
	}
	Ef = *(*int64)(unsafe.Add(a, uint64(d)))
	avx = 33
	if guarded && uint64(Ef+mi) >= m.MaxMem || !guarded && uint64(Ef+mi)|(m.MemSize.Load()-uint64(Ef+mi+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ef+mi))) = uint8(avx)
	ac1 = *(*int64)(unsafe.Add(a, uint64(e)))
	rh = ac1 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = rh
	if 32766 < uint64(ac1) {
		goto cT
	}
	Eg = *(*int64)(unsafe.Add(a, uint64(d)))
	avy = 8
	if guarded && uint64(Eg+rh) >= m.MaxMem || !guarded && uint64(Eg+rh)|(m.MemSize.Load()-uint64(Eg+rh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eg+rh))) = uint8(avy)
	aBf = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = aBf + 1
qr:
	ri = *(*int64)(unsafe.Add(a, uint64(j)+80))
	if ri == 0 {
		goto cU
	}
	ac2 = ri & 3
	ac3 = 0
	if 4 <= uint64(ri) {
		goto qs
	}
	Le = ac3
qt:
	if ac2 == 0 {
		goto cU
	}
	if guarded {
		if uint64(Le)+uint64(j)+336 >= m.MaxMem {
			panic(oob{})
		}
	}
	ac6 = ac2
	mj = Le
qu:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(j+336+mj)|(m.MemSize.Load()-uint64(j+336+mj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j+336+mj))) = uint8(mj)
	ac7 = 1
	ac8 = ac6 - ac7
	if ac8 != 0 {
		ac6 = ac8
		mj = mj + ac7
		goto qu
	}
cU:
	m.StepsLeft = f - 1
	Fn17786(m, d, g, At, j+336, ri)
	a = m.M
	f = m.StepsLeft
	aBj = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21])))
	bR = aBj
	ez = bw
	goto Q
cV:
	if ak&q5 == 0 {
		Gw = td
		goto cW
	}
	if int32(uint32(nb)>>(uint(base.I32_wrap_i64(lA)&15)%32))&1 == 0 {
		Gw = td
		goto cW
	}
	if guarded && uint64(j+632+lA<<1) >= m.MaxMem || !guarded && uint64(j+632+lA<<1)|(m.MemSize.Load()-uint64(j+632+lA<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	atM = int32(*(*uint16)(unsafe.Add(a, uint64(j+632+lA<<1))))
	Gw = atM | td
cW:
	ab3 = 0
	*(*int64)(unsafe.Add(a, uint64(j)+720)) = ab3
	fC = ab3
qv:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if int32(uint32(nb)>>(uint(base.I32_wrap_i64(fC)&15)%32))&1 == 0 {
		goto b
	}
	if guarded && uint64(R+fC<<2) >= m.MaxMem || !guarded && uint64(R+fC<<2)|(m.MemSize.Load()-uint64(R+fC<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	aAK = int64(*(*uint32)(unsafe.Add(a, uint64(R+fC<<2))))
	dU = J + aAK*56
	if guarded && uint64(dU) >= m.MaxMem || !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+36)) >= 1<<48 {
		panic(oob{})
	}
	KW = int64(*(*uint32)(unsafe.Add(a, uint64(dU)+32)))
	KX = *(*int64)(unsafe.Add(a, uint64(g)+144))
	if uint64(KX) <= uint64(KW) {
		goto qw
	}
	KY = KW
qx:
	if !guarded && uint64(dU)|(m.MemSize.Load()-uint64(dU+38)) >= 1<<48 {
		panic(oob{})
	}
	Gx = int32(*(*uint16)(unsafe.Add(a, uint64(dU)+36)))
	s = 0
	if guarded && uint64(aj) >= m.MaxMem || !guarded && uint64(aj)|(m.MemSize.Load()-uint64(aj+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj))) = s
	V = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[68]))) = uint8(V)
	r = 8
	if !guarded && uint64(aj+r)|(m.MemSize.Load()-uint64(aj+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aj+r))) = s
	if guarded && uint64(bL) >= m.MaxMem || !guarded && uint64(bL)|(m.MemSize.Load()-uint64(bL+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(bL))) = V
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[69]))) = uint8(V)
	atN = 1
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[70]))) = uint16(atN)
	if guarded && uint64(aZ) >= m.MaxMem || !guarded && uint64(aZ)|(m.MemSize.Load()-uint64(aZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ))) = s
	if !guarded && uint64(aZ+r)|(m.MemSize.Load()-uint64(aZ+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aZ+r))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[71]))) = uint8(V)
	atO = 2
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[72]))) = uint16(atO)
	if guarded && uint64(aY) >= m.MaxMem || !guarded && uint64(aY)|(m.MemSize.Load()-uint64(aY+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY))) = s
	if !guarded && uint64(aY+r)|(m.MemSize.Load()-uint64(aY+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aY+r))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[73]))) = uint8(V)
	atP = 3
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[74]))) = uint16(atP)
	if guarded && uint64(aX) >= m.MaxMem || !guarded && uint64(aX)|(m.MemSize.Load()-uint64(aX+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX))) = s
	if !guarded && uint64(aX+r)|(m.MemSize.Load()-uint64(aX+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aX+r))) = s
	atQ = 4
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[75]))) = uint16(atQ)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[76]))) = uint8(V)
	if guarded && uint64(aE+r) >= m.MaxMem || !guarded && uint64(aE+r)|(m.MemSize.Load()-uint64(aE+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE+r))) = s
	if guarded && uint64(aE) >= m.MaxMem || !guarded && uint64(aE)|(m.MemSize.Load()-uint64(aE+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aE))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[77]))) = uint8(V)
	atR = 5
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[78]))) = uint16(atR)
	if guarded && uint64(aW) >= m.MaxMem || !guarded && uint64(aW)|(m.MemSize.Load()-uint64(aW+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aW))) = s
	if !guarded && uint64(aW+r)|(m.MemSize.Load()-uint64(aW+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aW+r))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[79]))) = uint8(V)
	atS = 6
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[80]))) = uint16(atS)
	if guarded && uint64(aV) >= m.MaxMem || !guarded && uint64(aV)|(m.MemSize.Load()-uint64(aV+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV))) = s
	if !guarded && uint64(aV+r)|(m.MemSize.Load()-uint64(aV+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aV+r))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[81]))) = uint8(V)
	atT = 7
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[82]))) = uint16(atT)
	if guarded && uint64(aU) >= m.MaxMem || !guarded && uint64(aU)|(m.MemSize.Load()-uint64(aU+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU))) = s
	if !guarded && uint64(aU+r)|(m.MemSize.Load()-uint64(aU+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aU+r))) = s
	atU = 8
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[83]))) = uint16(atU)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[84]))) = uint8(V)
	if guarded && uint64(aD+r) >= m.MaxMem || !guarded && uint64(aD+r)|(m.MemSize.Load()-uint64(aD+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD+r))) = s
	if guarded && uint64(aD) >= m.MaxMem || !guarded && uint64(aD)|(m.MemSize.Load()-uint64(aD+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aD))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[85]))) = uint8(V)
	atV = 9
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[86]))) = uint16(atV)
	if guarded && uint64(aT) >= m.MaxMem || !guarded && uint64(aT)|(m.MemSize.Load()-uint64(aT+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aT))) = s
	if !guarded && uint64(aT+r)|(m.MemSize.Load()-uint64(aT+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aT+r))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[87]))) = uint8(V)
	atW = 10
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[88]))) = uint16(atW)
	if guarded && uint64(aS) >= m.MaxMem || !guarded && uint64(aS)|(m.MemSize.Load()-uint64(aS+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS))) = s
	if !guarded && uint64(aS+r)|(m.MemSize.Load()-uint64(aS+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aS+r))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[89]))) = uint8(V)
	atX = 11
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[90]))) = uint16(atX)
	if guarded && uint64(aR) >= m.MaxMem || !guarded && uint64(aR)|(m.MemSize.Load()-uint64(aR+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR))) = s
	if !guarded && uint64(aR+r)|(m.MemSize.Load()-uint64(aR+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aR+r))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[91]))) = uint8(V)
	atY = 12
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[92]))) = uint16(atY)
	if guarded && uint64(aQ) >= m.MaxMem || !guarded && uint64(aQ)|(m.MemSize.Load()-uint64(aQ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ))) = s
	if !guarded && uint64(aQ+r)|(m.MemSize.Load()-uint64(aQ+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aQ+r))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[93]))) = uint8(V)
	atZ = 13
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[94]))) = uint16(atZ)
	if guarded && uint64(aC+r) >= m.MaxMem || !guarded && uint64(aC+r)|(m.MemSize.Load()-uint64(aC+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC+r))) = s
	if guarded && uint64(aC) >= m.MaxMem || !guarded && uint64(aC)|(m.MemSize.Load()-uint64(aC+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aC))) = s
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[95]))) = uint8(V)
	at0 = 14
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[96]))) = uint16(at0)
	if guarded && uint64(aB+r) >= m.MaxMem || !guarded && uint64(aB+r)|(m.MemSize.Load()-uint64(aB+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB+r))) = s
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aB))) = s
	at1 = 15
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[97]))) = uint16(at1)
	if guarded && uint64(aA+r) >= m.MaxMem || !guarded && uint64(aA+r)|(m.MemSize.Load()-uint64(aA+r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA+r))) = s
	if guarded && uint64(aA) >= m.MaxMem || !guarded && uint64(aA)|(m.MemSize.Load()-uint64(aA+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aA))) = s
	at2 = 16
	*(*uint16)(unsafe.Add(a, uint64(j)+734)) = uint16(at2)
	if Gx == V {
		goto b
	}
	Pe = 64
	if uint32(Pe) <= uint32(Gx) {
		goto qy
	}
	Pf = Gx
qz:
	aAM = *(*int64)(unsafe.Add(a, uint64(dU)))
	if guarded {
		if uint64(bG)+uint64(KY)*16+8 >= m.MaxMem {
			panic(oob{})
		}
	}
	Dk = aAM
	KZ = 0
qA:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	dV = bG + KY<<4 + KZ<<4
	if !guarded && uint64(dV+8)|(m.MemSize.Load()-uint64(dV+8+8)) >= 1<<48 {
		panic(oob{})
	}
	aAN = *(*int64)(unsafe.Add(a, uint64(dV+8)))
	if !guarded && uint64(j+744)|(m.MemSize.Load()-uint64(j+744+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j+744))) = aAN
	if guarded && uint64(dV) >= m.MaxMem || !guarded && uint64(dV)|(m.MemSize.Load()-uint64(dV+8)) >= 1<<48 {
		panic(oob{})
	}
	lB = *(*int64)(unsafe.Add(a, uint64(dV)))
	*(*int64)(unsafe.Add(a, uint64(j)+736)) = lB
	bh = base.I32_wrap_i64(lB) & 255
	if guarded && uint64(lB&255) >= m.MaxMem || !guarded && uint64(lB&255)|(m.MemSize.Load()-uint64(lB&255+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	aAO = int64(*(*uint8)(unsafe.Add(a, uint64(lB&255)+uint64(_consts[7]))))
	switch base.I32_wrap_i64(aAO&7) - 1 {
	case 0:
		goto qB
	case 1:
		goto qC
	case 2:
		goto qD
	case 3:
		goto q
	case 4:
		goto qE
	default:
	}
	if uint32(bh) < 18 {
		goto q
	}
	if 54 < uint32(bh) {
		goto b
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(bh))%64)&22588366881030144 == 0 {
		goto b
	}
q:
	m.StepsLeft = f - 1
	Fn17783(m, j+336, dV, Dk, a4)
	a = m.M
	f = m.StepsLeft
	at3 = int32(*(*uint8)(unsafe.Add(a, uint64(j)+360)))
	if at3 == 0 {
		goto i
	}
	Pi = int32(*(*uint8)(unsafe.Add(a, uint64(j)+353)))
	gl = int32(*(*uint8)(unsafe.Add(a, uint64(j)+354)))
	ab4 = int64(*(*uint8)(unsafe.Add(a, uint64(j)+352)))
	if ab4 == 16 {
		goto qF
	}
	K0 = *(*int64)(unsafe.Add(a, uint64(j)+336))
	fD = aj + ab4*24
	if guarded && uint64(fD) >= m.MaxMem || !guarded && uint64(fD)|(m.MemSize.Load()-uint64(fD+19)) >= 1<<48 {
		panic(oob{})
	}
	at4 = int32(*(*uint8)(unsafe.Add(a, uint64(fD)+18)))
	if at4 == 0 {
		goto qG
	}
	aAU = *(*int64)(unsafe.Add(a, uint64(fD)+8))
	acb = aAU + K0
	if abo < bl {
		goto qH
	}
	acc = acb
qI:
	Dn = acc
qJ:
	if 4096 < uint64(Dn&4095+base.I64_extend_i32_u(Pi)&255) {
		goto i
	}
	K4 = Dn | 4095
	Do = Dn & -4096
	rc = *(*int64)(unsafe.Add(a, uint64(j)+720))
	if rc != 0 {
		goto qK
	}
qL:
	dX = av + rc<<4
	Pu = 1
	aud = gl & Pu
	if guarded && uint64(dX) >= m.MaxMem || !guarded && uint64(dX)|(m.MemSize.Load()-uint64(dX+14)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dX)+13)) = uint8(aud)
	aAW = K4 - Do
	*(*uint16)(unsafe.Add(a, uint64(dX)+8)) = uint16(aAW)
	*(*int64)(unsafe.Add(a, uint64(dX))) = Do
	aue = 16
	*(*uint8)(unsafe.Add(a, uint64(dX)+12)) = uint8(aue)
	*(*uint16)(unsafe.Add(a, uint64(dX)+10)) = uint16(Pu)
	*(*int64)(unsafe.Add(a, uint64(j)+720)) = rc + 1
i:
	m.StepsLeft = f - 1
	Fn17785(m, aj, j+736, a4, j+734)
	a = m.M
	f = m.StepsLeft
	aAX = int64(*(*uint8)(unsafe.Add(a, uint64(j)+740)))
	aci = Dk + aAX
	if Dk < -9223372032559808512 {
		goto qM
	}
	acj = aci
qN:
	ack = KZ + 1
	if ack != base.I64_extend_i32_u(Pf) {
		Dk = acj
		KZ = ack
		goto qA
	}
b:
	acl = fC + 1
	if acl != ak {
		fC = acl
		goto qv
	}
	af = *(*int64)(unsafe.Add(a, uint64(j)+720))
	if af != 0 {
		goto qO
	}
qP:
	auk = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[98]))) = uint8(auk)
	bw = a4
	goto h
gs:
	OJ = 0
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[99]))) = OJ
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[98]))) = uint8(OJ)
	C2 = 0
	*(*int64)(unsafe.Add(a, uint64(j+640))) = C2
	*(*int64)(unsafe.Add(a, uint64(j+648))) = C2
	*(*int64)(unsafe.Add(a, uint64(j+656))) = C2
	*(*int64)(unsafe.Add(a, uint64(j)+632)) = C2
	ak = *(*int64)(unsafe.Add(a, uint64(j)+80))
	if uint64(ak-17) < 18446744073709551601 {
		bw = ev
		goto h
	}
	qY = 0
	abl = j + 672
	*(*int64)(unsafe.Add(a, uint64(abl))) = qY
	abm = j + 680
	*(*int64)(unsafe.Add(a, uint64(abm))) = qY
	abn = j + 688
	*(*int64)(unsafe.Add(a, uint64(abn))) = qY
	*(*int64)(unsafe.Add(a, uint64(j)+664)) = qY
	aAq = *(*int64)(unsafe.Add(a, uint64(j)+72))
	J = aAq + 674064
	C3 = int64(*(*uint32)(unsafe.Add(a, uint64(j+232))))
	if guarded && uint64(J+C3*56) >= m.MaxMem || !guarded && uint64(J+C3*56)|(m.MemSize.Load()-uint64(J+C3*56+8)) >= 1<<48 {
		panic(oob{})
	}
	abo = *(*int64)(unsafe.Add(a, uint64(J+C3*56)))
	OK = -1
	OL = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if guarded {
		if uint64(R) >= m.MaxMem {
			panic(oob{})
		}
	}
	lv = qY
qQ:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	bl = -9223372032559808512
	a4 = base.B2i32(abo < bl)
	if !guarded && uint64(R+lv<<2)|(m.MemSize.Load()-uint64(R+lv<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	aAr = int64(*(*uint32)(unsafe.Add(a, uint64(R+lv<<2))))
	al = J + aAr*56
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+8)) >= 1<<48 {
		panic(oob{})
	}
	dQ = *(*int64)(unsafe.Add(a, uint64(al)))
	atb = base.B2i32(dQ < bl)
	if a4^atb != 0 {
		bw = a4
		goto h
	}
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+36)) >= 1<<48 {
		panic(oob{})
	}
	Kw = int64(*(*uint32)(unsafe.Add(a, uint64(al)+32)))
	Kx = *(*int64)(unsafe.Add(a, uint64(g)+144))
	if uint64(Kx) <= uint64(Kw) {
		goto qR
	}
	Ky = Kw
qS:
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+38)) >= 1<<48 {
		panic(oob{})
	}
	dR = int64(*(*uint16)(unsafe.Add(a, uint64(al)+36)))
	if dR == 0 {
		goto J
	}
	fy = bG + Ky<<4
	if guarded {
		if uint64(fy) >= m.MaxMem {
			panic(oob{})
		}
	}
	qZ = fy
	C4 = 0
qT:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(qZ)|(m.MemSize.Load()-uint64(qZ+1)) >= 1<<48 {
		panic(oob{})
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint64(qZ))))
	lw = base.I64_extend_i32_u(bv)
	if guarded && uint64(lw) >= m.MaxMem || !guarded && uint64(lw)|(m.MemSize.Load()-uint64(lw+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	aAt = int64(*(*uint8)(unsafe.Add(a, uint64(lw)+uint64(_consts[7]))))
	switch base.I32_wrap_i64(aAt&7) - 1 {
	case 0:
		goto qU
	case 1:
		goto qV
	case 2:
		goto qW
	case 3:
		goto r
	case 4:
		goto qX
	default:
	}
	if uint32(bv) < 18 {
		goto r
	}
	if 54 < uint32(bv) {
		goto j
	}
	if int64(1)<<(uint(lw)%64)&22588366881030144 == 0 {
		goto j
	}
r:
	abp = C4 + 1
	if dR != abp {
		qZ = qZ + 16
		C4 = abp
		goto qT
	}
	Kz = dR
qY:
	abq = lv << 1
	K = abq + (j + 664)
	q0 = j + 632 + abq
	if guarded && uint64(q0) >= m.MaxMem || !guarded && uint64(q0)|(m.MemSize.Load()-uint64(q0+2)) >= 1<<48 {
		panic(oob{})
	}
	atc = int32(*(*uint16)(unsafe.Add(a, uint64(q0))))
	if guarded {
		if uint64(bG)+uint64(Ky)*16 >= m.MaxMem {
			panic(oob{})
		}
	}
	KA = 0
	OO = atc
qZ:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	q1 = fy + KA<<4
	if !guarded && uint64(q1)|(m.MemSize.Load()-uint64(q1+16)) >= 1<<48 {
		panic(oob{})
	}
	lx = *(*int64)(unsafe.Add(a, uint64(q1)+8))
	atd = int32(*(*uint8)(unsafe.Add(a, uint64(q1))))
	m.StepsLeft = f - 1
	Fn17775(m, j+700, q1)
	a = m.M
	f = m.StepsLeft
	ta = 1
	C5 = 0
	switch atd - 28 {
	case 0:
		goto q0
	case 1, 2, 10:
		goto q1
	case 3:
		goto q2
	case 4, 5, 12:
		KE = C5
		KF = C5
		tb = ta
		Gn = ta
		Go = ta
		goto cX
	case 6, 13:
		goto q3
	default:
	}
	abE = C5
	OQ = 0
	OR = 1
q4:
	KE = abE
	KF = C5
	tb = OQ
	Gn = OR
	Go = ta
cX:
	ate = int32(*(*uint16)(unsafe.Add(a, uint64(j)+702)))
	*(*uint8)(unsafe.Add(a, uint64(j)+712)) = uint8(tb)
	if tb != 0 {
		goto q5
	}
q6:
	if Gn != 0 {
		goto cY
	}
	if guarded {
		if uint64(R) >= m.MaxMem {
			panic(oob{})
		}
	}
	q2 = R
	KG = 0
q7:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(q2)|(m.MemSize.Load()-uint64(q2+4)) >= 1<<48 {
		panic(oob{})
	}
	C6 = int64(*(*uint32)(unsafe.Add(a, uint64(q2))))
	if guarded && uint64(J+C6*56) >= m.MaxMem || !guarded && uint64(J+C6*56)|(m.MemSize.Load()-uint64(J+C6*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aAu = *(*int64)(unsafe.Add(a, uint64(J+C6*56)))
	if KE != aAu {
		goto q8
	}
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+2)) >= 1<<48 {
		panic(oob{})
	}
	ath = int32(*(*uint16)(unsafe.Add(a, uint64(K))))
	ati = int32(int64(ath) | int64(int32(1)<<(uint(base.I32_wrap_i64(KG))%32)))
	*(*uint16)(unsafe.Add(a, uint64(K))) = uint16(ati)
cY:
	if Go != 0 {
		goto cZ
	}
	if guarded {
		if uint64(R) >= m.MaxMem {
			panic(oob{})
		}
	}
	q3 = R
	KH = 0
q9:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(q3)|(m.MemSize.Load()-uint64(q3+4)) >= 1<<48 {
		panic(oob{})
	}
	C7 = int64(*(*uint32)(unsafe.Add(a, uint64(q3))))
	if guarded && uint64(J+C7*56) >= m.MaxMem || !guarded && uint64(J+C7*56)|(m.MemSize.Load()-uint64(J+C7*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aAv = *(*int64)(unsafe.Add(a, uint64(J+C7*56)))
	if KF != aAv {
		goto ra
	}
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+2)) >= 1<<48 {
		panic(oob{})
	}
	atj = int32(*(*uint16)(unsafe.Add(a, uint64(K))))
	atk = int32(int64(atj) | int64(int32(1)<<(uint(base.I32_wrap_i64(KH))%32)))
	*(*uint16)(unsafe.Add(a, uint64(K))) = uint16(atk)
cZ:
	OS = ate | OO
	abJ = KA + 1
	if abJ != Kz {
		KA = abJ
		OO = OS
		goto qZ
	}
	*(*uint16)(unsafe.Add(a, uint64(q0))) = uint16(OS)
	if dR != Kz {
		goto J
	}
	if guarded && uint64(fy+dR<<4-16) >= m.MaxMem || !guarded && uint64(fy+dR<<4-16)|(m.MemSize.Load()-uint64(fy+dR<<4-16+1)) >= 1<<48 {
		panic(oob{})
	}
	C8 = int64(*(*uint8)(unsafe.Add(a, uint64(fy+dR<<4-16))))
	if guarded && uint64(C8) >= m.MaxMem || !guarded && uint64(C8)|(m.MemSize.Load()-uint64(C8+int64(_consts[6]))) >= 1<<48 {
		panic(oob{})
	}
	atl = int32(*(*uint8)(unsafe.Add(a, uint64(C8)+uint64(_consts[7]))))
	if atl&7 == 2 {
		goto J
	}
	KI = *(*int64)(unsafe.Add(a, uint64(al)+24))
	abK = KI & 4294967295
	if KI < -9223372032559808512 {
		goto rb
	}
	abL = KI
rc:
	if dQ < bl {
		goto rd
	}
	abM = abL
re:
	if guarded {
		if uint64(R) >= m.MaxMem {
			panic(oob{})
		}
	}
	q4 = R
	KJ = 0
rf:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(q4)|(m.MemSize.Load()-uint64(q4+4)) >= 1<<48 {
		panic(oob{})
	}
	C9 = int64(*(*uint32)(unsafe.Add(a, uint64(q4))))
	if guarded && uint64(J+C9*56) >= m.MaxMem || !guarded && uint64(J+C9*56)|(m.MemSize.Load()-uint64(J+C9*56+8)) >= 1<<48 {
		panic(oob{})
	}
	aAw = *(*int64)(unsafe.Add(a, uint64(J+C9*56)))
	if abM != aAw {
		goto rg
	}
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+2)) >= 1<<48 {
		panic(oob{})
	}
	atm = int32(*(*uint16)(unsafe.Add(a, uint64(K))))
	atn = int32(int64(atm) | int64(int32(1)<<(uint(base.I32_wrap_i64(KJ))%32)))
	*(*uint16)(unsafe.Add(a, uint64(K))) = uint16(atn)
J:
	abO = lv + 1
	if abO != ak {
		lv = abO
		goto qQ
	}
	aAx = *(*int64)(unsafe.Add(a, uint64(abn)))
	*(*int64)(unsafe.Add(a, uint64(j+488))) = aAx
	aAy = *(*int64)(unsafe.Add(a, uint64(abm)))
	*(*int64)(unsafe.Add(a, uint64(j+480))) = aAy
	aAz = *(*int64)(unsafe.Add(a, uint64(abl)))
	*(*int64)(unsafe.Add(a, uint64(j+472))) = aAz
	aAA = *(*int64)(unsafe.Add(a, uint64(j)+664))
	*(*int64)(unsafe.Add(a, uint64(j)+464)) = aAA
	KK = ak & 30
	q5 = 1
	Da = 0
rh:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	Gp = int32(1) << (uint(base.I32_wrap_i64(Da)&15) % 32)
	a1 = j + 464 + Da<<1
	Db = 0
	OT = base.B2i32(ak-q5 == Db)
	if OT == 0 {
		goto ri
	}
	abQ = Db
rj:
	ats = base.B2i32(ak&q5 == 0)
	if ak&q5 == 0 {
		goto c0
	}
	q6 = j + 464 + abQ<<1
	if guarded && uint64(q6) >= m.MaxMem || !guarded && uint64(q6)|(m.MemSize.Load()-uint64(q6+2)) >= 1<<48 {
		panic(oob{})
	}
	OW = int32(*(*uint16)(unsafe.Add(a, uint64(q6))))
	if OW&Gp == 0 {
		goto c0
	}
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+2)) >= 1<<48 {
		panic(oob{})
	}
	att = int32(*(*uint16)(unsafe.Add(a, uint64(a1))))
	atu = att | OW
	*(*uint16)(unsafe.Add(a, uint64(q6))) = uint16(atu)
c0:
	abR = Da + 1
	if abR != ak {
		Da = abR
		goto rh
	}
	Gq = 0
	abS = 0
	if OT == Gq {
		goto rk
	}
	ly = abS
	Gr = Gq
rl:
	if ats == 0 {
		goto rm
	}
	Gs = Gr
rn:
	nb = Gs & 65535
	if nb == 0 {
		bw = a4
		goto h
	}
	O7 = 0
	abT = 0
	if ak-q5 == Db {
		lA = abT
		td = O7
		goto cV
	}
	bm = j + 632
	KO = abT
	Gt = O7
ro:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	O8 = base.I32_wrap_i64(KO)
	if int32(uint32(nb)>>(uint(O8&14)%32))&1 != 0 {
		goto rp
	}
	Gu = Gt
rq:
	O9 = 1
	if int32(uint32(nb)>>(uint((O8+O9)&15)%32))&O9 != 0 {
		goto rr
	}
	Gv = Gu
rs:
	KP = KO + 2
	if KP != KK {
		bm = bm + 4
		KO = KP
		Gt = Gv
		goto ro
	}
	lA = KP
	td = Gv
	goto cV
qR:
	aAs = *(*int64)(unsafe.Add(a, uint64(g)+168))
	Ky = aAs&(Kw-Kx) + Kx
	goto qS
j:
	if C4 == 0 {
		goto J
	}
	Kz = C4
	goto qY
qX:
	if bv == 49 {
		goto r
	}
	if base.B2i32(bv == 35)&OL == 0 {
		goto j
	}
	goto r
qW:
	ON = bv - 27
	if 47 < uint32(ON) {
		goto j
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(ON))%64)&175929913507841 != 0 {
		goto r
	}
	goto j
qV:
	if uint32(bv-28) < 7 {
		goto r
	}
	if 41 < uint32(bv) {
		goto j
	}
	if int64(1)<<(uint(lw)%64)&3573412790272 == 0 {
		goto j
	}
	goto r
qU:
	OM = bv - 18
	if 55 < uint32(OM) {
		goto j
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(OM))%64)&36028983566926335 == 0 {
		goto j
	}
	goto r
c1:
	Gm = 0
	KE = abF
	KF = abG
	tb = Gm
	Gn = Gm
	Go = Gm
	goto cX
c2:
	OP = 0
	abE = abD
	OQ = OP
	OR = OP
	goto q4
q3:
	KD = *(*int64)(unsafe.Add(a, uint64(al)+24))
	abA = KD & 4294967295
	if KD < -9223372032559808512 {
		goto rt
	}
	abB = KD
ru:
	if dQ < bl {
		goto rv
	}
	abC = abB
rw:
	abD = abC
	goto c2
q1:
	if dQ < bl {
		goto rx
	}
	abz = lx
ry:
	abD = abz
	goto c2
q2:
	if dQ < bl {
		goto rz
	}
	abv = lx
rA:
	KC = *(*int64)(unsafe.Add(a, uint64(al)+24))
	abw = KC & 4294967295
	if KC < -9223372032559808512 {
		goto rB
	}
	abx = KC
rC:
	if dQ < bl {
		goto rD
	}
	aby = abx
rE:
	abF = abv
	abG = aby
	goto c1
q0:
	if dQ < bl {
		goto rF
	}
	abr = lx
rG:
	KB = *(*int64)(unsafe.Add(a, uint64(al)+24))
	abs = KB & 4294967295
	if KB < -9223372032559808512 {
		goto rH
	}
	abt = KB
rI:
	if dQ < bl {
		goto rJ
	}
	abu = abt
rK:
	abF = abr
	abG = abu
	goto c1
rF:
	abr = lx&4294967295 | int64(-9223372036854775807-1)
	goto rG
rH:
	abt = abs
	goto rI
rJ:
	abu = abs | int64(-9223372036854775807-1)
	goto rK
rz:
	abv = lx&4294967295 | int64(-9223372036854775807-1)
	goto rA
rB:
	abx = abw
	goto rC
rD:
	aby = abw | int64(-9223372036854775807-1)
	goto rE
rx:
	abz = lx&4294967295 | int64(-9223372036854775807-1)
	goto ry
rt:
	abB = abA
	goto ru
rv:
	abC = abA | int64(-9223372036854775807-1)
	goto rw
q5:
	if guarded && uint64(K) >= m.MaxMem || !guarded && uint64(K)|(m.MemSize.Load()-uint64(K+2)) >= 1<<48 {
		panic(oob{})
	}
	atf = int32(*(*uint16)(unsafe.Add(a, uint64(K))))
	atg = atf | int32(int64(OK<<(uint(base.I32_wrap_i64(ak))%32))^int64(OK))
	*(*uint16)(unsafe.Add(a, uint64(K))) = uint16(atg)
	goto q6
q8:
	abH = KG + 1
	if ak != abH {
		q2 = q2 + 4
		KG = abH
		goto q7
	}
	goto cY
ra:
	abI = KH + 1
	if ak != abI {
		q3 = q3 + 4
		KH = abI
		goto q9
	}
	goto cZ
rb:
	abL = abK
	goto rc
rd:
	abM = abK | int64(-9223372036854775807-1)
	goto re
rg:
	abN = KJ + 1
	if abN != ak {
		q4 = q4 + 4
		KJ = abN
		goto rf
	}
	goto J
ri:
	if guarded {
		if uint64(j+464) >= m.MaxMem {
			panic(oob{})
		}
	}
	fz = j + 464
	abP = Db
rL:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(fz)|(m.MemSize.Load()-uint64(fz+2)) >= 1<<48 {
		panic(oob{})
	}
	OU = int32(*(*uint16)(unsafe.Add(a, uint64(fz))))
	if OU&Gp != 0 {
		goto rM
	}
rN:
	Dc = fz + 2
	if !guarded && uint64(Dc)|(m.MemSize.Load()-uint64(Dc+2)) >= 1<<48 {
		panic(oob{})
	}
	OV = int32(*(*uint16)(unsafe.Add(a, uint64(Dc))))
	if OV&Gp != 0 {
		goto rO
	}
rP:
	KL = abP + 2
	if KK != KL {
		fz = fz + 4
		abP = KL
		goto rL
	}
	abQ = KL
	goto rj
rM:
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+2)) >= 1<<48 {
		panic(oob{})
	}
	ato = int32(*(*uint16)(unsafe.Add(a, uint64(a1))))
	atp = ato | OU
	*(*uint16)(unsafe.Add(a, uint64(fz))) = uint16(atp)
	goto rN
rO:
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+2)) >= 1<<48 {
		panic(oob{})
	}
	atq = int32(*(*uint16)(unsafe.Add(a, uint64(a1))))
	atr = atq | OV
	*(*uint16)(unsafe.Add(a, uint64(Dc))) = uint16(atr)
	goto rP
rk:
	if guarded {
		if uint64(j+464)+2 >= m.MaxMem {
			panic(oob{})
		}
		if uint64(j+464) >= m.MaxMem {
			panic(oob{})
		}
	}
	dS = j + 464
	KM = abS
	OX = Gq
rQ:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	OY = 1
	OZ = base.I32_wrap_i64(KM)
	O0 = OY << (uint(OZ+OY) % 32)
	if !guarded && uint64(dS+2)|(m.MemSize.Load()-uint64(dS+2+2)) >= 1<<48 {
		panic(oob{})
	}
	atv = int32(*(*uint16)(unsafe.Add(a, uint64(dS+2))))
	if atv&O0 != 0 {
		goto rR
	}
	O1 = 0
rS:
	O2 = int32(1) << (uint(OZ) % 32)
	if !guarded && uint64(dS)|(m.MemSize.Load()-uint64(dS+2)) >= 1<<48 {
		panic(oob{})
	}
	atw = int32(*(*uint16)(unsafe.Add(a, uint64(dS))))
	if atw&O2 != 0 {
		goto rT
	}
	O3 = 0
rU:
	O4 = O1 | (O3 | OX)
	KN = KM + 2
	if KK != KN {
		dS = dS + 4
		KM = KN
		OX = O4
		goto rQ
	}
	ly = KN
	Gr = O4
	goto rl
rR:
	O1 = O0
	goto rS
rT:
	O3 = O2
	goto rU
rm:
	O5 = int32(1) << (uint(base.I32_wrap_i64(ly)&15) % 32)
	if guarded && uint64(j+464+ly<<1) >= m.MaxMem || !guarded && uint64(j+464+ly<<1)|(m.MemSize.Load()-uint64(j+464+ly<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	atx = int32(*(*uint16)(unsafe.Add(a, uint64(j+464+ly<<1))))
	if O5&atx != 0 {
		goto rV
	}
	O6 = 0
rW:
	Gs = O6 | Gr
	goto rn
rV:
	O6 = O5
	goto rW
rp:
	if guarded && uint64(bm) >= m.MaxMem || !guarded && uint64(bm)|(m.MemSize.Load()-uint64(bm+2)) >= 1<<48 {
		panic(oob{})
	}
	aty = int32(*(*uint16)(unsafe.Add(a, uint64(bm))))
	Gu = aty | Gt
	goto rq
rr:
	if guarded && uint64(bm+2) >= m.MaxMem || !guarded && uint64(bm+2)|(m.MemSize.Load()-uint64(bm+2+2)) >= 1<<48 {
		panic(oob{})
	}
	atz = int32(*(*uint16)(unsafe.Add(a, uint64(bm+2))))
	Gv = atz | Gu
	goto rs
gt:
	m.StepsLeft = f - 1
	Fn17780(m, d, aP, au, aO)
	a = m.M
	f = m.StepsLeft
	q7 = *(*int64)(unsafe.Add(a, uint64(e)))
	if 32767 < uint64(q7) {
		goto c3
	}
	Dd = *(*int64)(unsafe.Add(a, uint64(d)))
	atA = 3
	if guarded && uint64(Dd+q7) >= m.MaxMem || !guarded && uint64(Dd+q7)|(m.MemSize.Load()-uint64(Dd+q7+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dd+q7))) = uint8(atA)
	abU = *(*int64)(unsafe.Add(a, uint64(e)))
	q8 = abU + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = q8
	if 32766 < uint64(abU) {
		goto c3
	}
	De = *(*int64)(unsafe.Add(a, uint64(d)))
	atB = 64
	if guarded && uint64(De+q8) >= m.MaxMem || !guarded && uint64(De+q8)|(m.MemSize.Load()-uint64(De+q8+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(De+q8))) = uint8(atB)
	aAB = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = aAB + 1
rX:
	atD = *(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30])))
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[30]))) = atD + 1
	goto gu
c3:
	atC = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(atC)
	goto rX
gw:
	KR = abV & -9223372032559808513
	goto gx
gy:
	abX = *(*int64)(unsafe.Add(a, uint64(e)))
	if ce == 0 {
		bR = abX
		ez = ev
		goto Q
	}
	dT = abX
	goto bA
gz:
	Dg = *(*int64)(unsafe.Add(a, uint64(d)))
	atE = 12
	if guarded && uint64(Dg+lz) >= m.MaxMem || !guarded && uint64(Dg+lz)|(m.MemSize.Load()-uint64(Dg+lz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dg+lz))) = uint8(atE)
	aAG = *(*int64)(unsafe.Add(a, uint64(e)))
	abY = aAG + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = abY
	q9 = abY
	goto gA
bz:
	Pd = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(Pd)
	if ce == Pd {
		bR = KV
		ez = ev
		goto Q
	}
	dT = KV
	goto bA
gB:
	if 32767 < uint64(q9) {
		KV = q9
		goto bz
	}
	fA = q9
	KS = base.I64_extend_i32_u(tc)
	Pa = tc
rY:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if uint64(fA) <= 32767 {
		goto rZ
	}
	atI = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(atI)
	KT = fA
r0:
	ab0 = int64(uint64(KS) >> 7)
	Pb = base.I32_wrap_i64(ab0)
	if base.B2i32(uint64(KS) < 16384) == 0 {
		fA = KT
		KS = ab0
		Pa = Pb
		goto rY
	}
	fB = KT
	Pc = Pb
	goto gC
rZ:
	Dh = *(*int64)(unsafe.Add(a, uint64(d)))
	atH = Pa | 128
	if guarded && uint64(Dh+fA) >= m.MaxMem || !guarded && uint64(Dh+fA)|(m.MemSize.Load()-uint64(Dh+fA+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dh+fA))) = uint8(atH)
	aAH = *(*int64)(unsafe.Add(a, uint64(e)))
	abZ = aAH + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = abZ
	KT = abZ
	goto r0
gD:
	Dj = *(*int64)(unsafe.Add(a, uint64(d)))
	atJ = 11
	if guarded && uint64(Dj+dT) >= m.MaxMem || !guarded && uint64(Dj+dT)|(m.MemSize.Load()-uint64(Dj+dT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Dj+dT))) = uint8(atJ)
	aAJ = *(*int64)(unsafe.Add(a, uint64(e)))
	ab1 = aAJ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ab1
	ab2 = ab1
	goto gE
qw:
	aAL = *(*int64)(unsafe.Add(a, uint64(g)+168))
	KY = aAL&(KW-KX) + KX
	goto qx
qy:
	Pf = Pe
	goto qz
qE:
	if bh == 49 {
		goto q
	}
	if base.B2i32(bh == 35)&OL == 0 {
		goto b
	}
	goto q
qD:
	Ph = bh - 27
	if 47 < uint32(Ph) {
		goto b
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(Ph))%64)&175929913507841 == 0 {
		goto b
	}
	goto q
qC:
	if uint32(bh-28) < 7 {
		goto q
	}
	if 41 < uint32(bh) {
		goto b
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(bh))%64)&3573412790272 == 0 {
		goto b
	}
	goto q
qB:
	Pg = bh - 18
	if 55 < uint32(Pg) {
		goto b
	}
	if int64(1)<<(uint(base.I64_extend_i32_u(Pg))%64)&36028983566926335 == 0 {
		goto b
	}
	goto q
qF:
	aAP = *(*int64)(unsafe.Add(a, uint64(j)+344))
	Dn = aAP
	goto qJ
qG:
	ci = int32(*(*uint16)(unsafe.Add(a, uint64(fD)+16)))
	if 15 < uint32(ci) {
		goto i
	}
	if 536870913 <= uint64(K0+268435456) {
		goto i
	}
	aAQ = *(*int64)(unsafe.Add(a, uint64(fD)))
	ra = aAQ + K0
	if 536870912 < uint64(ra+268435456) {
		goto i
	}
	if int32(uint32(Gw&65535)>>(uint(ci)%32))&1 != 0 {
		goto i
	}
	K1 = j + 720
	at5 = base.B2i32(ci&255 == 16)
	if ci&255 == 16 {
		goto r1
	}
	Dl = ra + base.I64_extend_i32_u(Pi)&255 - 1
r2:
	if ci&255 == 16 {
		goto r3
	}
	rb = ra
r4:
	Dm = *(*int64)(unsafe.Add(a, uint64(K1)))
	if Dm != 0 {
		goto r5
	}
r6:
	dW = av + Dm<<4
	Po = 1
	at9 = gl & Po
	if guarded && uint64(dW) >= m.MaxMem || !guarded && uint64(dW)|(m.MemSize.Load()-uint64(dW+14)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dW)+13)) = uint8(at9)
	aAS = Dl - rb
	*(*uint16)(unsafe.Add(a, uint64(dW)+8)) = uint16(aAS)
	*(*int64)(unsafe.Add(a, uint64(dW))) = rb
	*(*uint8)(unsafe.Add(a, uint64(dW)+12)) = uint8(ci)
	*(*uint16)(unsafe.Add(a, uint64(dW)+10)) = uint16(Po)
	aAT = *(*int64)(unsafe.Add(a, uint64(K1)))
	*(*int64)(unsafe.Add(a, uint64(K1))) = aAT + 1
c4:
	goto i
r1:
	Dl = ra | 4095
	goto r2
r3:
	rb = ra & -4096
	goto r4
r5:
	if ci&255 == 16 {
		goto r7
	}
	ab5 = 128
r8:
	if guarded {
		if uint64(av)+12 >= m.MaxMem {
			panic(oob{})
		}
	}
	T = av
	ab6 = Dm
r9:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(T+12)|(m.MemSize.Load()-uint64(T+12+1)) >= 1<<48 {
		panic(oob{})
	}
	at6 = int32(*(*uint8)(unsafe.Add(a, uint64(T+12))))
	if at6 != ci&255 {
		goto c5
	}
	if !guarded && uint64(T+13)|(m.MemSize.Load()-uint64(T+13+1)) >= 1<<48 {
		panic(oob{})
	}
	Pj = int32(*(*uint8)(unsafe.Add(a, uint64(T+13))))
	if gl&1 != Pj {
		goto c5
	}
	if guarded && uint64(T) >= m.MaxMem || !guarded && uint64(T)|(m.MemSize.Load()-uint64(T+8)) >= 1<<48 {
		panic(oob{})
	}
	K2 = *(*int64)(unsafe.Add(a, uint64(T)))
	aAR = int64(*(*uint16)(unsafe.Add(a, uint64(T+8))))
	ab7 = K2 + aAR
	if Dl < ab7 {
		goto sa
	}
	ab8 = Dl
sb:
	if K2 < rb {
		goto sc
	}
	K3 = rb
sd:
	ab9 = ab8 - K3
	if ab9 <= ab5 {
		goto se
	}
c5:
	aca = ab6 - 1
	if aca != 0 {
		T = T + 16
		ab6 = aca
		goto r9
	}
	if Dm == 16 {
		goto c4
	}
	goto r6
r7:
	ab5 = 4095
	goto r8
se:
	*(*uint16)(unsafe.Add(a, uint64(T)+8)) = uint16(ab9)
	*(*int64)(unsafe.Add(a, uint64(T))) = K3
	Pk = 1
	at7 = (gl | Pj) & Pk
	*(*uint8)(unsafe.Add(a, uint64(T)+13)) = uint8(at7)
	Pl = 65535
	at8 = int32(*(*uint16)(unsafe.Add(a, uint64(T)+10)))
	Pm = at8 + Pk
	if uint32(Pl) <= uint32(Pm) {
		goto sf
	}
	Pn = Pm
sg:
	*(*uint16)(unsafe.Add(a, uint64(T)+10)) = uint16(Pn)
	goto c4
sa:
	ab8 = ab7
	goto sb
sc:
	K3 = K2
	goto sd
sf:
	Pn = Pl
	goto sg
qH:
	acc = acb & 4294967295
	goto qI
qK:
	if guarded {
		if uint64(fq)+uint64(_consts[100]) >= m.MaxMem {
			panic(oob{})
		}
	}
	aF = fq
	acd = rc
sh:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(aF-1)|(m.MemSize.Load()-uint64(aF-1+1)) >= 1<<48 {
		panic(oob{})
	}
	aua = int32(*(*uint8)(unsafe.Add(a, uint64(aF-1))))
	if aua != 16 {
		goto c6
	}
	if guarded && uint64(aF) >= m.MaxMem || !guarded && uint64(aF)|(m.MemSize.Load()-uint64(aF+1)) >= 1<<48 {
		panic(oob{})
	}
	Pp = int32(*(*uint8)(unsafe.Add(a, uint64(aF))))
	if Pp != gl&1 {
		goto c6
	}
	rd = aF - 13
	if guarded && uint64(rd) >= m.MaxMem || !guarded && uint64(rd)|(m.MemSize.Load()-uint64(rd+8)) >= 1<<48 {
		panic(oob{})
	}
	K5 = *(*int64)(unsafe.Add(a, uint64(rd)))
	re = aF - 5
	if guarded && uint64(re) >= m.MaxMem || !guarded && uint64(re)|(m.MemSize.Load()-uint64(re+2)) >= 1<<48 {
		panic(oob{})
	}
	aAV = int64(*(*uint16)(unsafe.Add(a, uint64(re))))
	ace = K5 + aAV
	if K4 < ace {
		goto si
	}
	acf = K4
sj:
	if K5 < Do {
		goto sk
	}
	K6 = Do
sl:
	acg = acf - K6
	if acg <= 4095 {
		goto sm
	}
c6:
	ach = acd - 1
	if ach != 0 {
		aF = aF + 16
		acd = ach
		goto sh
	}
	if rc == 16 {
		goto i
	}
	goto qL
sm:
	*(*uint16)(unsafe.Add(a, uint64(re))) = uint16(acg)
	*(*int64)(unsafe.Add(a, uint64(rd))) = K6
	Pq = 1
	aub = (gl | Pp) & Pq
	*(*uint8)(unsafe.Add(a, uint64(aF))) = uint8(aub)
	rf = aF - 3
	Pr = 65535
	if guarded && uint64(rf) >= m.MaxMem || !guarded && uint64(rf)|(m.MemSize.Load()-uint64(rf+2)) >= 1<<48 {
		panic(oob{})
	}
	auc = int32(*(*uint16)(unsafe.Add(a, uint64(rf))))
	Ps = auc + Pq
	if uint32(Pr) <= uint32(Ps) {
		goto sn
	}
	Pt = Ps
so:
	*(*uint16)(unsafe.Add(a, uint64(rf))) = uint16(Pt)
	goto i
si:
	acf = ace
	goto sj
sk:
	K6 = K5
	goto sl
sn:
	Pt = Pr
	goto so
qM:
	acj = aci & -9223372032559808513
	goto qN
sp:
	d1 = av + lD<<4
	if guarded && uint64(d1) >= m.MaxMem || !guarded && uint64(d1)|(m.MemSize.Load()-uint64(d1+8)) >= 1<<48 {
		panic(oob{})
	}
	aAY = *(*int64)(unsafe.Add(a, uint64(d1)))
	fF = 8
	if !guarded && uint64(d1+fF)|(m.MemSize.Load()-uint64(d1+fF+8)) >= 1<<48 {
		panic(oob{})
	}
	aAZ = *(*int64)(unsafe.Add(a, uint64(d1+fF)))
	if guarded && uint64(az+fF) >= m.MaxMem || !guarded && uint64(az+fF)|(m.MemSize.Load()-uint64(az+fF+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az+fF))) = aAZ
	if guarded && uint64(az) >= m.MaxMem || !guarded && uint64(az)|(m.MemSize.Load()-uint64(az+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(az))) = aAY
	Gz = 0
	*(*uint16)(unsafe.Add(a, uint64(d1)+10)) = uint16(Gz)
	if af == bn {
		goto sq
	}
	if guarded {
		if uint64(X)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(X) >= m.MaxMem {
			panic(oob{})
		}
	}
	fG = lD
	d2 = X
	Dr = 0
	GA = Gz
sr:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(d2-16)|(m.MemSize.Load()-uint64(d2-16+2)) >= 1<<48 {
		panic(oob{})
	}
	Py = int32(*(*uint16)(unsafe.Add(a, uint64(d2-16))))
	if Py == 0 {
		d3 = fG
		ti = GA
		goto c7
	}
	if GA&255 != 0 {
		goto ss
	}
st:
	d3 = Dr
	ti = 1
c7:
	if !guarded && uint64(d2)|(m.MemSize.Load()-uint64(d2+2)) >= 1<<48 {
		panic(oob{})
	}
	Pz = int32(*(*uint16)(unsafe.Add(a, uint64(d2))))
	if Pz == 0 {
		Ds = d3
		tj = ti
		goto c8
	}
	if ti&255 != 0 {
		goto su
	}
sv:
	Ds = Dr + 1
	tj = 1
c8:
	K8 = Dr + 2
	if af&-2 != K8 {
		fG = Ds
		d2 = d2 + 32
		Dr = K8
		GA = tj
		goto sr
	}
	d4 = Ds
	lE = K8
	tk = tj
sw:
	if af&bn == 0 {
		lF = d4
		tl = tk
		goto aX
	}
	if guarded && uint64(o+lE<<4) >= m.MaxMem || !guarded && uint64(o+lE<<4)|(m.MemSize.Load()-uint64(o+lE<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	PA = int32(*(*uint16)(unsafe.Add(a, uint64(o+lE<<4))))
	if PA == 0 {
		lF = d4
		tl = tk
		goto aX
	}
	if tk&255 != 0 {
		goto sx
	}
sy:
	lF = lE
	tl = 1
aX:
	PB = tl & 255
	if PB == 0 {
		goto sz
	}
	d5 = av + lF<<4
	if guarded && uint64(d5) >= m.MaxMem || !guarded && uint64(d5)|(m.MemSize.Load()-uint64(d5+8)) >= 1<<48 {
		panic(oob{})
	}
	aA0 = *(*int64)(unsafe.Add(a, uint64(d5)))
	fH = 8
	if !guarded && uint64(d5+fH)|(m.MemSize.Load()-uint64(d5+fH+8)) >= 1<<48 {
		panic(oob{})
	}
	aA1 = *(*int64)(unsafe.Add(a, uint64(d5+fH)))
	if guarded && uint64(ay+fH) >= m.MaxMem || !guarded && uint64(ay+fH)|(m.MemSize.Load()-uint64(ay+fH+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay+fH))) = aA1
	if guarded && uint64(ay) >= m.MaxMem || !guarded && uint64(ay)|(m.MemSize.Load()-uint64(ay+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ay))) = aA0
	GB = 0
	*(*uint16)(unsafe.Add(a, uint64(d5)+10)) = uint16(GB)
	if af == bn {
		goto sA
	}
	if guarded {
		if uint64(X)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(X) >= m.MaxMem {
			panic(oob{})
		}
	}
	fI = lF
	d6 = X
	Dt = 0
	GC = GB
sB:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(d6-16)|(m.MemSize.Load()-uint64(d6-16+2)) >= 1<<48 {
		panic(oob{})
	}
	PC = int32(*(*uint16)(unsafe.Add(a, uint64(d6-16))))
	if PC == 0 {
		d7 = fI
		tm = GC
		goto c9
	}
	if GC&255 != 0 {
		goto sC
	}
sD:
	d7 = Dt
	tm = 1
c9:
	if !guarded && uint64(d6)|(m.MemSize.Load()-uint64(d6+2)) >= 1<<48 {
		panic(oob{})
	}
	PD = int32(*(*uint16)(unsafe.Add(a, uint64(d6))))
	if PD == 0 {
		Du = d7
		tn = tm
		goto da
	}
	if tm&255 != 0 {
		goto sE
	}
sF:
	Du = Dt + 1
	tn = 1
da:
	K9 = Dt + 2
	if af&-2 != K9 {
		fI = Du
		d6 = d6 + 32
		Dt = K9
		GC = tn
		goto sB
	}
	d8 = Du
	lG = K9
	to = tn
sG:
	if af&bn == 0 {
		lH = d8
		tp = to
		goto aY
	}
	if guarded && uint64(o+lG<<4) >= m.MaxMem || !guarded && uint64(o+lG<<4)|(m.MemSize.Load()-uint64(o+lG<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	PE = int32(*(*uint16)(unsafe.Add(a, uint64(o+lG<<4))))
	if PE == 0 {
		lH = d8
		tp = to
		goto aY
	}
	if to&255 != 0 {
		goto sH
	}
sI:
	lH = lG
	tp = 1
aY:
	if tp&255 == 0 {
		goto sJ
	}
	d9 = av + lH<<4
	if guarded && uint64(d9) >= m.MaxMem || !guarded && uint64(d9)|(m.MemSize.Load()-uint64(d9+8)) >= 1<<48 {
		panic(oob{})
	}
	aA2 = *(*int64)(unsafe.Add(a, uint64(d9)))
	fJ = 8
	if !guarded && uint64(d9+fJ)|(m.MemSize.Load()-uint64(d9+fJ+8)) >= 1<<48 {
		panic(oob{})
	}
	aA3 = *(*int64)(unsafe.Add(a, uint64(d9+fJ)))
	if guarded && uint64(ax+fJ) >= m.MaxMem || !guarded && uint64(ax+fJ)|(m.MemSize.Load()-uint64(ax+fJ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax+fJ))) = aA3
	if guarded && uint64(ax) >= m.MaxMem || !guarded && uint64(ax)|(m.MemSize.Load()-uint64(ax+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ax))) = aA2
	GD = 0
	*(*uint16)(unsafe.Add(a, uint64(d9)+10)) = uint16(GD)
	if af == bn {
		goto sK
	}
	if guarded {
		if uint64(X)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(X) >= m.MaxMem {
			panic(oob{})
		}
	}
	fK = lH
	ea = X
	Dv = 0
	GE = GD
sL:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(ea-16)|(m.MemSize.Load()-uint64(ea-16+2)) >= 1<<48 {
		panic(oob{})
	}
	PF = int32(*(*uint16)(unsafe.Add(a, uint64(ea-16))))
	if PF == 0 {
		eb = fK
		tq = GE
		goto db
	}
	if GE&255 != 0 {
		goto sM
	}
sN:
	eb = Dv
	tq = 1
db:
	if !guarded && uint64(ea)|(m.MemSize.Load()-uint64(ea+2)) >= 1<<48 {
		panic(oob{})
	}
	PG = int32(*(*uint16)(unsafe.Add(a, uint64(ea))))
	if PG == 0 {
		Dw = eb
		tr = tq
		goto dc
	}
	if tq&255 != 0 {
		goto sO
	}
sP:
	Dw = Dv + 1
	tr = 1
dc:
	La = Dv + 2
	if af&-2 != La {
		fK = Dw
		ea = ea + 32
		Dv = La
		GE = tr
		goto sL
	}
	ec = Dw
	lI = La
	ts = tr
sQ:
	if af&bn == 0 {
		Dx = ec
		tt = ts
		goto aZ
	}
	if guarded && uint64(o+lI<<4) >= m.MaxMem || !guarded && uint64(o+lI<<4)|(m.MemSize.Load()-uint64(o+lI<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	PH = int32(*(*uint16)(unsafe.Add(a, uint64(o+lI<<4))))
	if PH == 0 {
		Dx = ec
		tt = ts
		goto aZ
	}
	if ts&255 != 0 {
		goto sR
	}
sS:
	Dx = lI
	tt = 1
aZ:
	if tt&255 == 0 {
		goto sT
	}
	ed = av + Dx<<4
	if guarded && uint64(ed) >= m.MaxMem || !guarded && uint64(ed)|(m.MemSize.Load()-uint64(ed+8)) >= 1<<48 {
		panic(oob{})
	}
	aA4 = *(*int64)(unsafe.Add(a, uint64(ed)))
	fL = 8
	if !guarded && uint64(ed+fL)|(m.MemSize.Load()-uint64(ed+fL+8)) >= 1<<48 {
		panic(oob{})
	}
	aA5 = *(*int64)(unsafe.Add(a, uint64(ed+fL)))
	if guarded && uint64(aw+fL) >= m.MaxMem || !guarded && uint64(aw+fL)|(m.MemSize.Load()-uint64(aw+fL+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw+fL))) = aA5
	if guarded && uint64(aw) >= m.MaxMem || !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aw))) = aA4
	PI = 0
	*(*uint16)(unsafe.Add(a, uint64(ed)+10)) = uint16(PI)
	PJ = 4
	PK = PI
sU:
	GF = PJ
	GG = PK
	GH = 0
dd:
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[99]))) = uint16(Gs)
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[98]))) = uint8(GF)
	if guarded && uint64(bH) >= m.MaxMem || !guarded && uint64(bH)|(m.MemSize.Load()-uint64(bH+1)) >= 1<<48 {
		panic(oob{})
	}
	PL = int32(*(*uint8)(unsafe.Add(a, uint64(bH))))
	if uint32(PL) < 16 {
		goto sV
	}
sW:
	if PB == 0 {
		bw = a4
		goto h
	}
	if guarded && uint64(bI) >= m.MaxMem || !guarded && uint64(bI)|(m.MemSize.Load()-uint64(bI+1)) >= 1<<48 {
		panic(oob{})
	}
	PM = int32(*(*uint8)(unsafe.Add(a, uint64(bI))))
	if uint32(PM) <= 15 {
		goto sX
	}
sY:
	if GG != 0 {
		bw = a4
		goto h
	}
	if guarded && uint64(bJ) >= m.MaxMem || !guarded && uint64(bJ)|(m.MemSize.Load()-uint64(bJ+1)) >= 1<<48 {
		panic(oob{})
	}
	PN = int32(*(*uint8)(unsafe.Add(a, uint64(bJ))))
	if uint32(PN) <= 15 {
		goto sZ
	}
s0:
	if GH != 0 {
		bw = a4
		goto h
	}
	if guarded && uint64(bK) >= m.MaxMem || !guarded && uint64(bK)|(m.MemSize.Load()-uint64(bK+1)) >= 1<<48 {
		panic(oob{})
	}
	PO = int32(*(*uint8)(unsafe.Add(a, uint64(bK))))
	if 15 < uint32(PO) {
		bw = a4
		goto h
	}
	auA = int32(*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[102]))))
	auB = int32(int64(auA) | int64(int32(1)<<(uint(PO)%32)))
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[102]))) = uint16(auB)
	bw = a4
	goto h
qO:
	bn = 1
	auf = base.B2i32(af == bn)
	if af == bn {
		goto s1
	}
	if guarded {
		if uint64(X)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(X) >= m.MaxMem {
			panic(oob{})
		}
	}
	fE = J
	dY = X
	Dp = 0
	Gy = 0
s2:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(dY-16)|(m.MemSize.Load()-uint64(dY-16+2)) >= 1<<48 {
		panic(oob{})
	}
	Pv = int32(*(*uint16)(unsafe.Add(a, uint64(dY-16))))
	if Pv == 0 {
		dZ = fE
		te = Gy
		goto de
	}
	if Gy&255 != 0 {
		goto s3
	}
s4:
	dZ = Dp
	te = 1
de:
	if !guarded && uint64(dY)|(m.MemSize.Load()-uint64(dY+2)) >= 1<<48 {
		panic(oob{})
	}
	Pw = int32(*(*uint16)(unsafe.Add(a, uint64(dY))))
	if Pw == 0 {
		Dq = dZ
		tf = te
		goto df
	}
	if te&255 != 0 {
		goto s5
	}
s6:
	Dq = Dp + 1
	tf = 1
df:
	K7 = Dp + 2
	if af&-2 != K7 {
		fE = Dq
		dY = dY + 32
		Dp = K7
		Gy = tf
		goto s2
	}
	d0 = Dq
	lC = K7
	tg = tf
s7:
	aui = base.B2i32(af&bn == 0)
	if af&bn == 0 {
		lD = d0
		th = tg
		goto a0
	}
	if guarded && uint64(o+lC<<4) >= m.MaxMem || !guarded && uint64(o+lC<<4)|(m.MemSize.Load()-uint64(o+lC<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	Px = int32(*(*uint16)(unsafe.Add(a, uint64(o+lC<<4))))
	if Px == 0 {
		lD = d0
		th = tg
		goto a0
	}
	if tg&255 != 0 {
		goto s8
	}
s9:
	lD = lC
	th = 1
a0:
	if th&255 != 0 {
		goto sp
	}
	goto qP
s1:
	d0 = J
	lC = 0
	tg = 0
	goto s7
s3:
	if guarded && uint64(o+fE<<4) >= m.MaxMem || !guarded && uint64(o+fE<<4)|(m.MemSize.Load()-uint64(o+fE<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	aug = int32(*(*uint16)(unsafe.Add(a, uint64(o+fE<<4))))
	if uint32(Pv) <= uint32(aug) {
		dZ = fE
		te = 1
		goto de
	}
	goto s4
s5:
	if guarded && uint64(o+dZ<<4) >= m.MaxMem || !guarded && uint64(o+dZ<<4)|(m.MemSize.Load()-uint64(o+dZ<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	auh = int32(*(*uint16)(unsafe.Add(a, uint64(o+dZ<<4))))
	if uint32(Pw) <= uint32(auh) {
		Dq = dZ
		tf = 1
		goto df
	}
	goto s6
s8:
	if guarded && uint64(o+d0<<4) >= m.MaxMem || !guarded && uint64(o+d0<<4)|(m.MemSize.Load()-uint64(o+d0<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	auj = int32(*(*uint16)(unsafe.Add(a, uint64(o+d0<<4))))
	if uint32(Px) <= uint32(auj) {
		lD = d0
		th = 1
		goto a0
	}
	goto s9
sq:
	d4 = lD
	lE = 0
	tk = Gz
	goto sw
ss:
	if guarded && uint64(o+fG<<4) >= m.MaxMem || !guarded && uint64(o+fG<<4)|(m.MemSize.Load()-uint64(o+fG<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	aul = int32(*(*uint16)(unsafe.Add(a, uint64(o+fG<<4))))
	if uint32(Py) <= uint32(aul) {
		d3 = fG
		ti = 1
		goto c7
	}
	goto st
su:
	if guarded && uint64(o+d3<<4) >= m.MaxMem || !guarded && uint64(o+d3<<4)|(m.MemSize.Load()-uint64(o+d3<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	aum = int32(*(*uint16)(unsafe.Add(a, uint64(o+d3<<4))))
	if uint32(Pz) <= uint32(aum) {
		Ds = d3
		tj = 1
		goto c8
	}
	goto sv
sx:
	if guarded && uint64(o+d4<<4) >= m.MaxMem || !guarded && uint64(o+d4<<4)|(m.MemSize.Load()-uint64(o+d4<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	aun = int32(*(*uint16)(unsafe.Add(a, uint64(o+d4<<4))))
	if uint32(PA) <= uint32(aun) {
		lF = d4
		tl = 1
		goto aX
	}
	goto sy
sz:
	PJ = 1
	PK = 0
	goto sU
sA:
	d8 = lF
	lG = 0
	to = GB
	goto sG
sC:
	if guarded && uint64(o+fI<<4) >= m.MaxMem || !guarded && uint64(o+fI<<4)|(m.MemSize.Load()-uint64(o+fI<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	auo = int32(*(*uint16)(unsafe.Add(a, uint64(o+fI<<4))))
	if uint32(PC) <= uint32(auo) {
		d7 = fI
		tm = 1
		goto c9
	}
	goto sD
sE:
	if guarded && uint64(o+d7<<4) >= m.MaxMem || !guarded && uint64(o+d7<<4)|(m.MemSize.Load()-uint64(o+d7<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	aup = int32(*(*uint16)(unsafe.Add(a, uint64(o+d7<<4))))
	if uint32(PD) <= uint32(aup) {
		Du = d7
		tn = 1
		goto da
	}
	goto sF
sH:
	if guarded && uint64(o+d8<<4) >= m.MaxMem || !guarded && uint64(o+d8<<4)|(m.MemSize.Load()-uint64(o+d8<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	auq = int32(*(*uint16)(unsafe.Add(a, uint64(o+d8<<4))))
	if uint32(PE) <= uint32(auq) {
		lH = d8
		tp = 1
		goto aY
	}
	goto sI
sJ:
	GF = 2
	GG = 1
	GH = 0
	goto dd
sK:
	ec = lH
	lI = 0
	ts = GD
	goto sQ
sM:
	if guarded && uint64(o+fK<<4) >= m.MaxMem || !guarded && uint64(o+fK<<4)|(m.MemSize.Load()-uint64(o+fK<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	aur = int32(*(*uint16)(unsafe.Add(a, uint64(o+fK<<4))))
	if uint32(PF) <= uint32(aur) {
		eb = fK
		tq = 1
		goto db
	}
	goto sN
sO:
	if guarded && uint64(o+eb<<4) >= m.MaxMem || !guarded && uint64(o+eb<<4)|(m.MemSize.Load()-uint64(o+eb<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	aus = int32(*(*uint16)(unsafe.Add(a, uint64(o+eb<<4))))
	if uint32(PG) <= uint32(aus) {
		Dw = eb
		tr = 1
		goto dc
	}
	goto sP
sR:
	if guarded && uint64(o+ec<<4) >= m.MaxMem || !guarded && uint64(o+ec<<4)|(m.MemSize.Load()-uint64(o+ec<<4+2)) >= 1<<48 {
		panic(oob{})
	}
	aut = int32(*(*uint16)(unsafe.Add(a, uint64(o+ec<<4))))
	if uint32(PH) <= uint32(aut) {
		Dx = ec
		tt = 1
		goto aZ
	}
	goto sS
sT:
	GF = 3
	GG = 0
	GH = 1
	goto dd
sV:
	auu = int32(*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[102]))))
	auv = int32(int64(auu) | int64(int32(1)<<(uint(PL)%32)))
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[102]))) = uint16(auv)
	goto sW
sX:
	auw = int32(*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[102]))))
	aux = int32(int64(auw) | int64(int32(1)<<(uint(PM)%32)))
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[102]))) = uint16(aux)
	goto sY
sZ:
	auy = int32(*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[102]))))
	auz = int32(int64(auy) | int64(int32(1)<<(uint(PN)%32)))
	*(*uint16)(unsafe.Add(a, uint64(g)+uint64(_consts[102]))) = uint16(auz)
	goto s0
pZ:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 1
	goto p0
cR:
	auF = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(auF)
	ee = aco
	goto p1
p4:
	DF = *(*int64)(unsafe.Add(a, uint64(d)))
	auM = 224
	if guarded && uint64(DF+lN) >= m.MaxMem || !guarded && uint64(DF+lN)|(m.MemSize.Load()-uint64(DF+lN+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DF+lN))) = uint8(auM)
	act = *(*int64)(unsafe.Add(a, uint64(e)))
	lO = act + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lO
	if 32766 < uint64(act) {
		DI = lO
		goto aS
	}
	DG = *(*int64)(unsafe.Add(a, uint64(d)))
	auN = 182
	if guarded && uint64(DG+lO) >= m.MaxMem || !guarded && uint64(DG+lO)|(m.MemSize.Load()-uint64(DG+lO+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DG+lO))) = uint8(auN)
	acu = *(*int64)(unsafe.Add(a, uint64(e)))
	lP = acu + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lP
	if 32767 <= uint64(acu) {
		DI = lP
		goto aS
	}
	DH = *(*int64)(unsafe.Add(a, uint64(d)))
	auO = 4
	if guarded && uint64(DH+lP) >= m.MaxMem || !guarded && uint64(DH+lP)|(m.MemSize.Load()-uint64(DH+lP+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DH+lP))) = uint8(auO)
	aA8 = *(*int64)(unsafe.Add(a, uint64(e)))
	acv = aA8 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = acv
	fN = acv
	goto p5
p2:
	if 32767 < uint64(ee) {
		DE = ee
		goto aR
	}
	DA = *(*int64)(unsafe.Add(a, uint64(d)))
	auH = 167
	if guarded && uint64(DA+ee) >= m.MaxMem || !guarded && uint64(DA+ee)|(m.MemSize.Load()-uint64(DA+ee+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DA+ee))) = uint8(auH)
	aA7 = *(*int64)(unsafe.Add(a, uint64(e)))
	acp = aA7 + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = acp
	fM = acp
	goto p3
p6:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 9
	goto p7
cS:
	auT = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(auT)
	ef = acy
	goto p8
qb:
	DP = *(*int64)(unsafe.Add(a, uint64(d)))
	auY = 48
	if guarded && uint64(DP+lS) >= m.MaxMem || !guarded && uint64(DP+lS)|(m.MemSize.Load()-uint64(DP+lS+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DP+lS))) = uint8(auY)
	acC = *(*int64)(unsafe.Add(a, uint64(e)))
	lT = acC + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lT
	if 32766 < uint64(acC) {
		Lb = lT
		goto dg
	}
	DQ = *(*int64)(unsafe.Add(a, uint64(d)))
	auZ = 66
	if guarded && uint64(DQ+lT) >= m.MaxMem || !guarded && uint64(DQ+lT)|(m.MemSize.Load()-uint64(DQ+lT+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DQ+lT))) = uint8(auZ)
	acD = *(*int64)(unsafe.Add(a, uint64(e)))
	lU = acD + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lU
	if 32766 < uint64(acD) {
		Lb = lU
		goto dg
	}
	DR = *(*int64)(unsafe.Add(a, uint64(d)))
	au0 = 16
	if guarded && uint64(DR+lU) >= m.MaxMem || !guarded && uint64(DR+lU)|(m.MemSize.Load()-uint64(DR+lU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DR+lU))) = uint8(au0)
	acE = *(*int64)(unsafe.Add(a, uint64(e)))
	lV = acE + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lV
	if uint64(acE) < 32767 {
		goto ta
	}
	Lb = lV
dg:
	au1 = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(au1)
	rg = Lb
	goto aa
p9:
	if 32767 < uint64(ef) {
		DO = ef
		goto aT
	}
	DL = *(*int64)(unsafe.Add(a, uint64(d)))
	auV = 167
	if guarded && uint64(DL+ef) >= m.MaxMem || !guarded && uint64(DL+ef)|(m.MemSize.Load()-uint64(DL+ef+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DL+ef))) = uint8(auV)
	aBa = *(*int64)(unsafe.Add(a, uint64(e)))
	acz = aBa + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = acz
	fO = acz
	goto qa
ta:
	DS = *(*int64)(unsafe.Add(a, uint64(d)))
	au2 = 136
	if guarded && uint64(DS+lV) >= m.MaxMem || !guarded && uint64(DS+lV)|(m.MemSize.Load()-uint64(DS+lV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DS+lV))) = uint8(au2)
	acF = *(*int64)(unsafe.Add(a, uint64(e)))
	lW = acF + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lW
	if 32766 < uint64(acF) {
		rg = lW
		goto aa
	}
	DT = *(*int64)(unsafe.Add(a, uint64(d)))
	au3 = 66
	if guarded && uint64(DT+lW) >= m.MaxMem || !guarded && uint64(DT+lW)|(m.MemSize.Load()-uint64(DT+lW+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DT+lW))) = uint8(au3)
	acG = *(*int64)(unsafe.Add(a, uint64(e)))
	lX = acG + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lX
	if 32767 <= uint64(acG) {
		rg = lX
		goto aa
	}
	DU = *(*int64)(unsafe.Add(a, uint64(d)))
	au4 = 255
	if guarded && uint64(DU+lX) >= m.MaxMem || !guarded && uint64(DU+lX)|(m.MemSize.Load()-uint64(DU+lX+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DU+lX))) = uint8(au4)
	acH = *(*int64)(unsafe.Add(a, uint64(e)))
	lY = acH + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lY
	if 32766 < uint64(acH) {
		rg = lY
		goto aa
	}
	DV = *(*int64)(unsafe.Add(a, uint64(d)))
	au5 = 1
	if guarded && uint64(DV+lY) >= m.MaxMem || !guarded && uint64(DV+lY)|(m.MemSize.Load()-uint64(DV+lY+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DV+lY))) = uint8(au5)
	acI = *(*int64)(unsafe.Add(a, uint64(e)))
	lZ = acI + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = lZ
	if 32766 < uint64(acI) {
		acK = lZ
		goto qc
	}
	DW = *(*int64)(unsafe.Add(a, uint64(d)))
	au6 = 131
	if guarded && uint64(DW+lZ) >= m.MaxMem || !guarded && uint64(DW+lZ)|(m.MemSize.Load()-uint64(DW+lZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(DW+lZ))) = uint8(au6)
	aBb = *(*int64)(unsafe.Add(a, uint64(e)))
	acJ = aBb + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = acJ
	fP = acJ
	goto qd
qe:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 8
	goto qf
ab:
	ave = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(ave)
	fQ = D1
	goto qg
qh:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 8
	goto qi
aU:
	avj = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(avj)
	fR = Lc
	goto qj
qk:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 11
	goto ql
tb:
	Ea = *(*int64)(unsafe.Add(a, uint64(d)))
	avr = 134
	if guarded && uint64(Ea+me) >= m.MaxMem || !guarded && uint64(Ea+me)|(m.MemSize.Load()-uint64(Ea+me+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ea+me))) = uint8(avr)
	acX = *(*int64)(unsafe.Add(a, uint64(e)))
	mf = acX + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = mf
	if 32766 < uint64(acX) {
		Ee = mf
		goto aW
	}
	Eb = *(*int64)(unsafe.Add(a, uint64(d)))
	avs = 66
	if guarded && uint64(Eb+mf) >= m.MaxMem || !guarded && uint64(Eb+mf)|(m.MemSize.Load()-uint64(Eb+mf+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eb+mf))) = uint8(avs)
	acY = *(*int64)(unsafe.Add(a, uint64(e)))
	mg = acY + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = mg
	if 32766 < uint64(acY) {
		Ee = mg
		goto aW
	}
	Ec = *(*int64)(unsafe.Add(a, uint64(d)))
	avt = 1
	if guarded && uint64(Ec+mg) >= m.MaxMem || !guarded && uint64(Ec+mg)|(m.MemSize.Load()-uint64(Ec+mg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ec+mg))) = uint8(avt)
	acZ = *(*int64)(unsafe.Add(a, uint64(e)))
	mh = acZ + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = mh
	if 32766 < uint64(acZ) {
		Ee = mh
		goto aW
	}
	Ed = *(*int64)(unsafe.Add(a, uint64(d)))
	avu = 132
	if guarded && uint64(Ed+mh) >= m.MaxMem || !guarded && uint64(Ed+mh)|(m.MemSize.Load()-uint64(Ed+mh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ed+mh))) = uint8(avu)
	aBe = *(*int64)(unsafe.Add(a, uint64(e)))
	ac0 = aBe + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = ac0
	mi = ac0
	goto qo
tc:
	D6 = *(*int64)(unsafe.Add(a, uint64(d)))
	avn = 11
	if guarded && uint64(D6+mb) >= m.MaxMem || !guarded && uint64(D6+mb)|(m.MemSize.Load()-uint64(D6+mb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D6+mb))) = uint8(avn)
	acU = *(*int64)(unsafe.Add(a, uint64(e)))
	mc = acU + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = mc
	if 32766 < uint64(acU) {
		D9 = mc
		goto aV
	}
	D7 = *(*int64)(unsafe.Add(a, uint64(d)))
	avo = 66
	if guarded && uint64(D7+mc) >= m.MaxMem || !guarded && uint64(D7+mc)|(m.MemSize.Load()-uint64(D7+mc+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D7+mc))) = uint8(avo)
	acV = *(*int64)(unsafe.Add(a, uint64(e)))
	md = acV + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = md
	if 32766 < uint64(acV) {
		D9 = md
		goto aV
	}
	D8 = *(*int64)(unsafe.Add(a, uint64(d)))
	avp = 1
	if guarded && uint64(D8+md) >= m.MaxMem || !guarded && uint64(D8+md)|(m.MemSize.Load()-uint64(D8+md+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D8+md))) = uint8(avp)
	acW = *(*int64)(unsafe.Add(a, uint64(e)))
	me = acW + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = me
	if uint64(acW) < 32767 {
		goto tb
	}
	D9 = me
	goto aV
qm:
	D5 = *(*int64)(unsafe.Add(a, uint64(d)))
	avl = 33
	if guarded && uint64(D5+fR) >= m.MaxMem || !guarded && uint64(D5+fR)|(m.MemSize.Load()-uint64(D5+fR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(D5+fR))) = uint8(avl)
	acS = *(*int64)(unsafe.Add(a, uint64(e)))
	mb = acS + 1
	*(*int64)(unsafe.Add(a, uint64(e))) = mb
	if uint64(acS) < 32767 {
		goto tc
	}
	acT = mb
	goto qn
qp:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 8
	goto qq
cT:
	avz = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(avz)
	goto qr
qs:
	if guarded {
		if uint64(j)+336 >= m.MaxMem {
			panic(oob{})
		}
	}
	fS = ac3
td:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	eg = j + 336 + fS
	if !guarded && uint64(eg)|(m.MemSize.Load()-uint64(eg+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eg))) = uint8(fS)
	Eh = 3
	aBg = fS + Eh
	if !guarded && uint64(eg+Eh)|(m.MemSize.Load()-uint64(eg+Eh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(eg+Eh))) = uint8(aBg)
	ac4 = 2
	aBh = fS + ac4
	*(*uint8)(unsafe.Add(a, uint64(eg+ac4))) = uint8(aBh)
	ac5 = 1
	aBi = fS + ac5
	*(*uint8)(unsafe.Add(a, uint64(eg+ac5))) = uint8(aBi)
	Ld = fS + 4
	if Ld != ri&-4 {
		fS = Ld
		goto td
	}
	Le = Ld
	goto qt
gF:
	Ei = *(*int64)(unsafe.Add(a, uint64(d)))
	avA = 11
	if guarded && uint64(Ei+bR) >= m.MaxMem || !guarded && uint64(Ei+bR)|(m.MemSize.Load()-uint64(Ei+bR+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ei+bR))) = uint8(avA)
	aBk = *(*int64)(unsafe.Add(a, uint64(e)))
	*(*int64)(unsafe.Add(a, uint64(e))) = aBk + 1
	goto gG
bB:
	avG = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(avG)
	eh = adb
	goto gH
gI:
	El = *(*int64)(unsafe.Add(a, uint64(d)))
	avI = 167
	if guarded && uint64(El+eh) >= m.MaxMem || !guarded && uint64(El+eh)|(m.MemSize.Load()-uint64(El+eh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(El+eh))) = uint8(avI)
	aBn = *(*int64)(unsafe.Add(a, uint64(d)+8))
	adc = aBn + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = adc
	ei = adc
	goto bC
gJ:
	*(*int32)(unsafe.Add(a, uint64(d)+uint64(_consts[57]))) = 4
	goto gK
bD:
	avN = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(avN)
	fT = adf
	goto gL
bE:
	if 32767 < uint64(mt) {
		goto R
	}
	Ev = *(*int64)(unsafe.Add(a, uint64(d)))
	av2 = 55
	if guarded && uint64(Ev+mt) >= m.MaxMem || !guarded && uint64(Ev+mt)|(m.MemSize.Load()-uint64(Ev+mt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ev+mt))) = uint8(av2)
	adn = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rq = adn + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rq
	if 32766 < uint64(adn) {
		goto R
	}
	Ew = *(*int64)(unsafe.Add(a, uint64(d)))
	av3 = 3
	if guarded && uint64(Ew+rq) >= m.MaxMem || !guarded && uint64(Ew+rq)|(m.MemSize.Load()-uint64(Ew+rq+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ew+rq))) = uint8(av3)
	ado = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rr = ado + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rr
	if 32767 <= uint64(ado) {
		goto R
	}
	Ex = *(*int64)(unsafe.Add(a, uint64(d)))
	av4 = 128
	if guarded && uint64(Ex+rr) >= m.MaxMem || !guarded && uint64(Ex+rr)|(m.MemSize.Load()-uint64(Ex+rr+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ex+rr))) = uint8(av4)
	adp = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rs = adp + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rs
	if 32767 <= uint64(adp) {
		goto R
	}
	Ey = *(*int64)(unsafe.Add(a, uint64(d)))
	av5 = 1
	if guarded && uint64(Ey+rs) >= m.MaxMem || !guarded && uint64(Ey+rs)|(m.MemSize.Load()-uint64(Ey+rs+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ey+rs))) = uint8(av5)
	aBq = *(*int64)(unsafe.Add(a, uint64(d)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aBq + 1
	goto gU
te:
	Es = *(*int64)(unsafe.Add(a, uint64(d)))
	avX = 255
	if guarded && uint64(Es+rm) >= m.MaxMem || !guarded && uint64(Es+rm)|(m.MemSize.Load()-uint64(Es+rm+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Es+rm))) = uint8(avX)
	adk = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rn = adk + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rn
	if 32766 < uint64(adk) {
		ms = mn
		goto gS
	}
	Et = *(*int64)(unsafe.Add(a, uint64(d)))
	avY = 15
	if guarded && uint64(Et+rn) >= m.MaxMem || !guarded && uint64(Et+rn)|(m.MemSize.Load()-uint64(Et+rn+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Et+rn))) = uint8(avY)
	adl = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ro = adl + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ro
	if 32766 < uint64(adl) {
		rp = mn
		goto gT
	}
	Eu = *(*int64)(unsafe.Add(a, uint64(d)))
	avZ = 131
	if guarded && uint64(Eu+ro) >= m.MaxMem || !guarded && uint64(Eu+ro)|(m.MemSize.Load()-uint64(Eu+ro+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eu+ro))) = uint8(avZ)
	aBp = *(*int64)(unsafe.Add(a, uint64(d)+8))
	adm = aBp + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = adm
	mt = adm
	goto bE
tf:
	Er = *(*int64)(unsafe.Add(a, uint64(d)))
	avV = 255
	if guarded && uint64(Er+rl) >= m.MaxMem || !guarded && uint64(Er+rl)|(m.MemSize.Load()-uint64(Er+rl+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Er+rl))) = uint8(avV)
	adj = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rm = adj + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rm
	if uint64(adj) < 32767 {
		goto te
	}
	mr = mn
	goto gR
tg:
	Eq = *(*int64)(unsafe.Add(a, uint64(d)))
	avT = 255
	if guarded && uint64(Eq+rk) >= m.MaxMem || !guarded && uint64(Eq+rk)|(m.MemSize.Load()-uint64(Eq+rk+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Eq+rk))) = uint8(avT)
	adi = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rl = adi + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rl
	if uint64(adi) < 32767 {
		goto tf
	}
	mq = mn
	goto gQ
gN:
	Ep = *(*int64)(unsafe.Add(a, uint64(d)))
	avR = 255
	if guarded && uint64(Ep+rj) >= m.MaxMem || !guarded && uint64(Ep+rj)|(m.MemSize.Load()-uint64(Ep+rj+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ep+rj))) = uint8(avR)
	adh = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rk = adh + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rk
	if uint64(adh) < 32767 {
		goto tg
	}
	mp = mn
	goto gP
gM:
	mo = d + 4660
	goto gO
gV:
	av7 = *(*int32)(unsafe.Add(a, uint64(d)+uint64(_consts[57])))
	if av7 == 0 {
		goto th
	}
ti:
	mu = *(*int64)(unsafe.Add(a, uint64(d)+8))
	if 32767 < uint64(mu) {
		ads = mu
		goto dh
	}
	Ez = *(*int64)(unsafe.Add(a, uint64(d)))
	av8 = 32
	if guarded && uint64(Ez+mu) >= m.MaxMem || !guarded && uint64(Ez+mu)|(m.MemSize.Load()-uint64(Ez+mu+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Ez+mu))) = uint8(av8)
	adq = *(*int64)(unsafe.Add(a, uint64(d)+8))
	mv = adq + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = mv
	if 32766 < uint64(adq) {
		ads = mv
		goto dh
	}
	EA = *(*int64)(unsafe.Add(a, uint64(d)))
	av9 = 1
	if guarded && uint64(EA+mv) >= m.MaxMem || !guarded && uint64(EA+mv)|(m.MemSize.Load()-uint64(EA+mv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EA+mv))) = uint8(av9)
	aBr = *(*int64)(unsafe.Add(a, uint64(d)+8))
	adr = aBr + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = adr
	ej = adr
tj:
	awb = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[55]))))
	if awb == 0 {
		fU = ej
		goto di
	}
	if uint64(ej) <= 32767 {
		goto tk
	}
	awd = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(awd)
	fU = ej
di:
	awe = *(*int32)(unsafe.Add(a, uint64(d)+uint64(_consts[57])))
	if uint32(awe) < 9 {
		goto tl
	}
tm:
	if 32768 <= uint64(fU) {
		goto tn
	}
	EC = *(*int64)(unsafe.Add(a, uint64(d)))
	awg = 32
	if guarded && uint64(EC+fU) >= m.MaxMem || !guarded && uint64(EC+fU)|(m.MemSize.Load()-uint64(EC+fU+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EC+fU))) = uint8(awg)
	adu = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rt = adu + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rt
	if 32767 <= uint64(adu) {
		goto a1
	}
	ED = *(*int64)(unsafe.Add(a, uint64(d)))
	awh = 9
	if guarded && uint64(ED+rt) >= m.MaxMem || !guarded && uint64(ED+rt)|(m.MemSize.Load()-uint64(ED+rt+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ED+rt))) = uint8(awh)
	adv = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ru = adv + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ru
	if 32766 < uint64(adv) {
		goto a1
	}
	EE = *(*int64)(unsafe.Add(a, uint64(d)))
	awi = 55
	if guarded && uint64(EE+ru) >= m.MaxMem || !guarded && uint64(EE+ru)|(m.MemSize.Load()-uint64(EE+ru+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EE+ru))) = uint8(awi)
	adw = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rv = adw + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rv
	if uint64(adw) < 32767 {
		goto to
	}
a1:
	awj = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(awj)
	fV = d + 4660
a2:
	awq = 0
	if guarded && uint64(fV) >= m.MaxMem || !guarded && uint64(fV)|(m.MemSize.Load()-uint64(fV+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(fV))) = uint8(awq)
tp:
	adB = 1032768
	goto gW
th:
	*(*int32)(unsafe.Add(a, uint64(d)+uint64(_consts[57]))) = 1
	goto ti
dh:
	awa = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(awa)
	ej = ads
	goto tj
tk:
	EB = *(*int64)(unsafe.Add(a, uint64(d)))
	awc = 167
	if guarded && uint64(EB+ej) >= m.MaxMem || !guarded && uint64(EB+ej)|(m.MemSize.Load()-uint64(EB+ej+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EB+ej))) = uint8(awc)
	aBs = *(*int64)(unsafe.Add(a, uint64(d)+8))
	adt = aBs + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = adt
	fU = adt
	goto di
tl:
	*(*int32)(unsafe.Add(a, uint64(d)+uint64(_consts[57]))) = 9
	goto tm
to:
	EF = *(*int64)(unsafe.Add(a, uint64(d)))
	awk = 3
	if guarded && uint64(EF+rv) >= m.MaxMem || !guarded && uint64(EF+rv)|(m.MemSize.Load()-uint64(EF+rv+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EF+rv))) = uint8(awk)
	adx = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rw = adx + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rw
	EG = d + 4660
	if 32767 <= uint64(adx) {
		fV = EG
		goto a2
	}
	EH = *(*int64)(unsafe.Add(a, uint64(d)))
	awl = 128
	if guarded && uint64(EH+rw) >= m.MaxMem || !guarded && uint64(EH+rw)|(m.MemSize.Load()-uint64(EH+rw+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EH+rw))) = uint8(awl)
	ady = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rx = ady + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rx
	if uint64(ady) <= 32766 {
		goto tq
	}
tr:
	awn = 0
	*(*uint8)(unsafe.Add(a, uint64(EG))) = uint8(awn)
	fV = EG
	goto a2
tn:
	awf = 0
	*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[56]))) = uint8(awf)
	goto a1
ts:
	EJ = *(*int64)(unsafe.Add(a, uint64(d)))
	awo = 182
	if guarded && uint64(EJ+ry) >= m.MaxMem || !guarded && uint64(EJ+ry)|(m.MemSize.Load()-uint64(EJ+ry+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EJ+ry))) = uint8(awo)
	adA = *(*int64)(unsafe.Add(a, uint64(d)+8))
	rz = adA + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = rz
	if 32767 <= uint64(adA) {
		fV = EG
		goto a2
	}
	EK = *(*int64)(unsafe.Add(a, uint64(d)))
	awp = 4
	if guarded && uint64(EK+rz) >= m.MaxMem || !guarded && uint64(EK+rz)|(m.MemSize.Load()-uint64(EK+rz+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EK+rz))) = uint8(awp)
	aBt = *(*int64)(unsafe.Add(a, uint64(d)+8))
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = aBt + 1
	goto tp
tq:
	EI = *(*int64)(unsafe.Add(a, uint64(d)))
	awm = 224
	if guarded && uint64(EI+rx) >= m.MaxMem || !guarded && uint64(EI+rx)|(m.MemSize.Load()-uint64(EI+rx+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EI+rx))) = uint8(awm)
	adz = *(*int64)(unsafe.Add(a, uint64(d)+8))
	ry = adz + 1
	*(*int64)(unsafe.Add(a, uint64(d)+8)) = ry
	if uint64(adz) < 32767 {
		goto ts
	}
	goto tr
gX:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 3
	goto gY
B:
	awy = 0
	*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))) = uint8(awy)
	mB = rA
	goto gZ
g0:
	*(*int32)(unsafe.Add(a, uint64(g)+uint64(_consts[53]))) = 5
	goto g1
g2:
	ET = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[22])))
	awE = 11
	if guarded && uint64(ET+rD) >= m.MaxMem || !guarded && uint64(ET+rD)|(m.MemSize.Load()-uint64(ET+rD+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ET+rD))) = uint8(awE)
	aBw = *(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21])))
	adK = aBw + 1
	*(*int64)(unsafe.Add(a, uint64(g)+uint64(_consts[21]))) = adK
	awF = int32(*(*uint8)(unsafe.Add(a, uint64(g)+uint64(_consts[28]))))
	if awF == 0 {
		goto bF
	}
	EU = *(*int64)(unsafe.Add(a, uint64(d)))
	nc = base.I32_wrap_i64(adK-v) - 5
	tu = 128
	awG = nc | tu
	if guarded && uint64(EU+v) >= m.MaxMem || !guarded && uint64(EU+v)|(m.MemSize.Load()-uint64(EU+v+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EU+v))) = uint8(awG)
	EV = *(*int64)(unsafe.Add(a, uint64(d)))
	awH = int32(uint32(nc)>>7) | tu
	if guarded && uint64(EV+v+1) >= m.MaxMem || !guarded && uint64(EV+v+1)|(m.MemSize.Load()-uint64(EV+v+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EV+v+1))) = uint8(awH)
	EW = *(*int64)(unsafe.Add(a, uint64(d)))
	awI = int32(uint32(nc)>>14) | tu
	if guarded && uint64(EW+v+2) >= m.MaxMem || !guarded && uint64(EW+v+2)|(m.MemSize.Load()-uint64(EW+v+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EW+v+2))) = uint8(awI)
	EX = *(*int64)(unsafe.Add(a, uint64(d)))
	awJ = int32(uint32(nc)>>21) | tu
	if guarded && uint64(EX+v+3) >= m.MaxMem || !guarded && uint64(EX+v+3)|(m.MemSize.Load()-uint64(EX+v+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EX+v+3))) = uint8(awJ)
	EY = *(*int64)(unsafe.Add(a, uint64(d)))
	awK = int32(uint32(nc) >> 28)
	if guarded && uint64(EY+v+4) >= m.MaxMem || !guarded && uint64(EY+v+4)|(m.MemSize.Load()-uint64(EY+v+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(EY+v+4))) = uint8(awK)
	goto bF
g3:
	PQ = 4
	PR = *(*int32)(unsafe.Add(a, uint64(d)+uint64(_consts[57])))
	if uint32(PR) <= uint32(PQ) {
		goto tt
	}
	tv = PR
tu:
	awM = int32(*(*uint8)(unsafe.Add(a, uint64(d)+uint64(_consts[52]))))
	if awM != 0 {
		goto tv
	}
	aBz = *(*int64)(unsafe.Add(a, uint64(d)+32))
	gm = tv - 3
	F = aBz
tw:
	E9 = *(*int64)(unsafe.Add(a, uint64(d)))
	ty = 128
	awQ = gm | ty
	if guarded && uint64(F+E9) >= m.MaxMem || !guarded && uint64(F+E9)|(m.MemSize.Load()-uint64(F+E9+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F+E9))) = uint8(awQ)
	Fa = *(*int64)(unsafe.Add(a, uint64(d)))
	awR = int32(uint32(gm)>>7) | ty
	if guarded && uint64(Fa+F+1) >= m.MaxMem || !guarded && uint64(Fa+F+1)|(m.MemSize.Load()-uint64(Fa+F+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fa+F+1))) = uint8(awR)
	Fb = *(*int64)(unsafe.Add(a, uint64(d)))
	awS = int32(uint32(gm)>>14) | ty
	if guarded && uint64(Fb+F+2) >= m.MaxMem || !guarded && uint64(Fb+F+2)|(m.MemSize.Load()-uint64(Fb+F+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fb+F+2))) = uint8(awS)
	Fc = *(*int64)(unsafe.Add(a, uint64(d)))
	awT = int32(uint32(gm)>>21) | ty
	if guarded && uint64(Fc+F+3) >= m.MaxMem || !guarded && uint64(Fc+F+3)|(m.MemSize.Load()-uint64(Fc+F+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fc+F+3))) = uint8(awT)
	Fd = *(*int64)(unsafe.Add(a, uint64(d)))
	awU = int32(uint32(gm) >> 28)
	if guarded && uint64(Fd+F+4) >= m.MaxMem || !guarded && uint64(Fd+F+4)|(m.MemSize.Load()-uint64(Fd+F+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(Fd+F+4))) = uint8(awU)
	goto g4
tt:
	tv = PQ
	goto tu
tv:
	L = *(*int64)(unsafe.Add(a, uint64(d)+32))
	EZ = *(*int64)(unsafe.Add(a, uint64(d)))
	PS = 71
	nd = tv + 1
	if uint32(PS) <= uint32(nd) {
		goto tx
	}
	PT = nd
ty:
	tw = 128
	awN = PT + 124 | tw
	if guarded && uint64(L+EZ) >= m.MaxMem || !guarded && uint64(L+EZ)|(m.MemSize.Load()-uint64(L+EZ+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(L+EZ))) = uint8(awN)
	E0 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(L+E0+1) >= m.MaxMem || !guarded && uint64(L+E0+1)|(m.MemSize.Load()-uint64(L+E0+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(L+E0+1))) = uint8(tw)
	E1 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(L+E1+2) >= m.MaxMem || !guarded && uint64(L+E1+2)|(m.MemSize.Load()-uint64(L+E1+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(L+E1+2))) = uint8(tw)
	E2 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(L+E2+3) >= m.MaxMem || !guarded && uint64(L+E2+3)|(m.MemSize.Load()-uint64(L+E2+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(L+E2+3))) = uint8(tw)
	E3 = *(*int64)(unsafe.Add(a, uint64(d)))
	awO = 0
	if guarded && uint64(L+E3+4) >= m.MaxMem || !guarded && uint64(L+E3+4)|(m.MemSize.Load()-uint64(L+E3+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(L+E3+4))) = uint8(awO)
	aBx = *(*int64)(unsafe.Add(a, uint64(d)+32))
	N = aBx + 6
	E4 = *(*int64)(unsafe.Add(a, uint64(d)))
	PU = 71
	if uint32(nd) <= uint32(PU) {
		goto tz
	}
	GI = nd
tA:
	if 111 <= uint32(GI) {
		goto tB
	}
	PV = GI
tC:
	tx = 128
	awP = PV + 57 | tx
	if guarded && uint64(N+E4) >= m.MaxMem || !guarded && uint64(N+E4)|(m.MemSize.Load()-uint64(N+E4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(N+E4))) = uint8(awP)
	E5 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(E5+N+1) >= m.MaxMem || !guarded && uint64(E5+N+1)|(m.MemSize.Load()-uint64(E5+N+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E5+N+1))) = uint8(tx)
	E6 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(E6+N+2) >= m.MaxMem || !guarded && uint64(E6+N+2)|(m.MemSize.Load()-uint64(E6+N+2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E6+N+2))) = uint8(tx)
	E7 = *(*int64)(unsafe.Add(a, uint64(d)))
	if guarded && uint64(E7+N+3) >= m.MaxMem || !guarded && uint64(E7+N+3)|(m.MemSize.Load()-uint64(E7+N+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E7+N+3))) = uint8(tx)
	E8 = *(*int64)(unsafe.Add(a, uint64(d)))
	PW = 0
	if guarded && uint64(E8+N+4) >= m.MaxMem || !guarded && uint64(E8+N+4)|(m.MemSize.Load()-uint64(E8+N+4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(E8+N+4))) = uint8(PW)
	PX = tv - 110
	if uint32(PX) <= uint32(nd) {
		goto tD
	}
	PY = PW
tE:
	aBy = *(*int64)(unsafe.Add(a, uint64(d)+32))
	gm = PY
	F = aBy + 12
	goto tw
tx:
	PT = PS
	goto ty
tz:
	GI = PU
	goto tA
tB:
	PV = 111
	goto tC
tD:
	PY = PX
	goto tE
fi:
	if !(uint64(mC) < uint64(mE)) {
		sj = G + base.I64_extend_i32_u(gn)<<3
		if guarded && uint64(sj) >= m.MaxMem || !guarded && uint64(sj)|(m.MemSize.Load()-uint64(sj+int64(_consts[103]))) >= 1<<48 {
			panic(oob{})
		}
		aBJ = *(*int64)(unsafe.Add(a, uint64(sj)+uint64(_consts[104])))
		*(*int64)(unsafe.Add(a, uint64(sj)+uint64(_consts[104]))) = aBJ | int64(-9223372036854775807-1)
		eq = bd
		goto m
	}
	*(*int64)(unsafe.Add(a, uint64(bc)+8)) = mE - 1
	k = G
	bx = bc
	cj = rE
	b9 = gn
	bf = gp
	ck = mC
	cl = rF
	cm = rG
	i = bd
	cn = bS
	t = rH
	tI = mD
	co = rI
	a5 = bT
	cp = rJ
	a6 = rK
	cq = rL
	cr = rM
	cs = rN
	ct = rO
	cu = rP
	cv = rQ
	cw = rR
	cx = rS
	cy = rT
	cz = rU
	cA = rV
	cB = rW
	cC = rX
	cD = rY
	cE = rZ
	cF = r0
	cG = r1
	cH = r2
	cI = r3
	cJ = r4
	cK = r5
	cL = r6
	cM = r7
	cN = r8
	cO = r9
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
	cT = bY
	cU = bZ
	cV = b0
	cW = sa
	cX = sb
	cY = sc
	cZ = sd
	c0 = se
	c1 = sf
	c2 = sg
	c3 = sh
	c4 = si
	c5 = b1
	c6 = b2
	c7 = b3
	c8 = b4
	c9 = b5
	da = b6
	db = b7
	mJ = nf
	bg = 1
	ca = ng
	cb = nh
	cc = ni
	goto ac
fj:
	if !(2 <= uint64(mD)) {
		if guarded && uint64(bT) >= m.MaxMem || !guarded && uint64(bT)|(m.MemSize.Load()-uint64(bT+52)) >= 1<<48 {
			panic(oob{})
		}
		*(*int32)(unsafe.Add(a, uint64(bT)+48)) = 0
		if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+int64(_consts[20]))) >= 1<<48 {
			panic(oob{})
		}
		aBL = *(*int64)(unsafe.Add(a, uint64(G)+uint64(_consts[105])))
		*(*int64)(unsafe.Add(a, uint64(G)+uint64(_consts[105]))) = aBL + 1
		eq = bd
		goto m
	}
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+int64(_consts[19]))) >= 1<<48 {
		panic(oob{})
	}
	aBK = *(*int64)(unsafe.Add(a, uint64(G)+uint64(_consts[20])))
	*(*int64)(unsafe.Add(a, uint64(G)+uint64(_consts[20]))) = aBK + 1
	k = G
	bx = bc
	cj = rE
	b9 = gn
	bf = gp
	ck = mC
	cl = rF
	cm = rG
	i = bd
	cn = bS
	t = rH
	tI = int64(uint64(mD*3) >> 2)
	co = rI
	a5 = bT
	cp = rJ
	a6 = rK
	cq = rL
	cr = rM
	cs = rN
	ct = rO
	cu = rP
	cv = rQ
	cw = rR
	cx = rS
	cy = rT
	cz = rU
	cA = rV
	cB = rW
	cC = rX
	cD = rY
	cE = rZ
	cF = r0
	cG = r1
	cH = r2
	cI = r3
	cJ = r4
	cK = r5
	cL = r6
	cM = r7
	cN = r8
	cO = r9
	cP = bU
	cQ = bV
	cR = bW
	cS = bX
	cT = bY
	cU = bZ
	cV = b0
	cW = sa
	cX = sb
	cY = sc
	cZ = sd
	c0 = se
	c1 = sf
	c2 = sg
	c3 = sh
	c4 = si
	c5 = b1
	c6 = b2
	c7 = b3
	c8 = b4
	c9 = b5
	da = b6
	db = b7
	mJ = nf
	bg = 1
	ca = ng
	cb = nh
	cc = ni
	goto ac
fk:
	adL = int64(uint64(mE*3) >> 2)
	goto fl
d2:
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	aBO = *(*int64)(unsafe.Add(a, uint64(ag)))
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u))) = aBO
	if !guarded && uint64(ag+56)|(m.MemSize.Load()-uint64(ag+56+8)) >= 1<<48 {
		panic(oob{})
	}
	aBP = *(*int64)(unsafe.Add(a, uint64(ag+56)))
	if guarded && uint64(sm) >= m.MaxMem || !guarded && uint64(sm)|(m.MemSize.Load()-uint64(sm+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(sm))) = aBP
	aBQ = *(*int64)(unsafe.Add(a, uint64(ag+48)))
	if guarded && uint64(sn) >= m.MaxMem || !guarded && uint64(sn)|(m.MemSize.Load()-uint64(sn+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(sn))) = aBQ
	aBR = *(*int64)(unsafe.Add(a, uint64(ag+40)))
	if guarded && uint64(so) >= m.MaxMem || !guarded && uint64(so)|(m.MemSize.Load()-uint64(so+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(so))) = aBR
	aBS = *(*int64)(unsafe.Add(a, uint64(ag+32)))
	if guarded && uint64(sp) >= m.MaxMem || !guarded && uint64(sp)|(m.MemSize.Load()-uint64(sp+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(sp))) = aBS
	aBT = *(*int64)(unsafe.Add(a, uint64(ag+24)))
	if guarded && uint64(sq) >= m.MaxMem || !guarded && uint64(sq)|(m.MemSize.Load()-uint64(sq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(sq))) = aBT
	aBU = *(*int64)(unsafe.Add(a, uint64(ag+16)))
	if guarded && uint64(sr) >= m.MaxMem || !guarded && uint64(sr)|(m.MemSize.Load()-uint64(sr+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(sr))) = aBU
	aBV = *(*int64)(unsafe.Add(a, uint64(ag+8)))
	if guarded && uint64(ss) >= m.MaxMem || !guarded && uint64(ss)|(m.MemSize.Load()-uint64(ss+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ss))) = aBV
	base.MemoryCopy64(m, sl, Lh, int64(128))
	goto d3
d4:
	if guarded {
		if uint64(u) >= m.MaxMem {
			panic(oob{})
		}
	}
	st = u
	ael = aek
tF:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(st)|(m.MemSize.Load()-uint64(st+4)) >= 1<<48 {
		panic(oob{})
	}
	aBW = int64(*(*uint32)(unsafe.Add(a, uint64(st))))
	fW = Fk + aBW*56
	if guarded && uint64(fW) >= m.MaxMem || !guarded && uint64(fW)|(m.MemSize.Load()-uint64(fW+38)) >= 1<<48 {
		panic(oob{})
	}
	aw2 = int32(*(*uint16)(unsafe.Add(a, uint64(fW)+36)))
	aem = *(*int64)(unsafe.Add(a, uint64(fW)+24))
	Lj = *(*int64)(unsafe.Add(a, uint64(fW)))
	if Lj < -9223372032559808512 {
		goto tG
	}
	Lk = Lj
tH:
	GK = base.I32_wrap_i64(aem-Lk) & 8191
	if GK != 0 {
		goto tI
	}
	P3 = 1
tJ:
	aen = 1
	m.StepsLeft = f - 1
	Fn17793(m, p, fW, aw2+P3+base.B2i32(GK != 0)&base.B2i32(4095 < uint64(aem-aen^Lk)))
	a = m.M
	f = m.StepsLeft
	aeo = ael - aen
	if aeo != 0 {
		st = st + 4
		ael = aeo
		goto tF
	}
	goto d5
tG:
	Lk = Lj & 4294967295
	goto tH
tI:
	P3 = int32(uint32(GK+15) >> 4)
	goto tJ
d8:
	*(*int64)(unsafe.Add(a, uint64(Y)+8)) = Fo
	Qp = p
	Qq = Y
	Qr = Lf
	Lu = GJ
	Lv = tA
	Qs = adM
	Qt = adN
	Qu = adO
	an = be
	ao = u
	Qv = ag
	Qw = adP
	Qx = adQ
	Qy = am
	Qz = adR
	QA = Lg
	QB = adS
	QC = U
	QD = sl
	QE = adT
	QF = Fj
	QG = Fk
	QH = adU
	QI = adV
	QJ = adW
	QK = adX
	QL = adY
	QM = adZ
	QN = ad0
	QO = ad1
	QP = ad2
	QQ = ad3
	QR = ad4
	QS = ad5
	QT = ad6
	QU = ad7
	QV = ad8
	QW = ad9
	QX = aea
	QY = aeb
	QZ = aec
	Q0 = aed
	Q1 = Fl
	Q2 = aee
	Q3 = Lh
	Q4 = aef
	Q5 = aeg
	Q6 = aeh
	Q7 = aei
	Q8 = aej
	Lw = PZ
	Lx = gq
	Ly = P0
	Lz = P1
	LA = P2
	goto dm
d6:
	if guarded {
		if uint64(Fl)+uint64(_consts[106]) >= m.MaxMem {
			panic(oob{})
		}
	}
	aeq = Fn
	b8 = Fl
	fX = Fn
tK:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(b8-4)|(m.MemSize.Load()-uint64(b8-4+4)) >= 1<<48 {
		panic(oob{})
	}
	nj = *(*int32)(unsafe.Add(a, uint64(b8-4)))
	if guarded && uint64(U+base.I64_extend_i32_u(nj)*56) >= m.MaxMem || !guarded && uint64(U+base.I64_extend_i32_u(nj)*56)|(m.MemSize.Load()-uint64(U+base.I64_extend_i32_u(nj)*56+4)) >= 1<<48 {
		panic(oob{})
	}
	aw4 = *(*int32)(unsafe.Add(a, uint64(U+base.I64_extend_i32_u(nj)*56)))
	if aw4 != -1 {
		goto tL
	}
	fY = fX
tM:
	if guarded && uint64(b8) >= m.MaxMem || !guarded && uint64(b8)|(m.MemSize.Load()-uint64(b8+4)) >= 1<<48 {
		panic(oob{})
	}
	nk = *(*int32)(unsafe.Add(a, uint64(b8)))
	if guarded && uint64(U+base.I64_extend_i32_u(nk)*56) >= m.MaxMem || !guarded && uint64(U+base.I64_extend_i32_u(nk)*56)|(m.MemSize.Load()-uint64(U+base.I64_extend_i32_u(nk)*56+4)) >= 1<<48 {
		panic(oob{})
	}
	aw5 = *(*int32)(unsafe.Add(a, uint64(U+base.I64_extend_i32_u(nk)*56)))
	if aw5 != -1 {
		goto tN
	}
	Ll = fY
tO:
	Lm = aeq + 2
	if Fm&-2 != Lm {
		aeq = Lm
		b8 = b8 + 8
		fX = Ll
		goto tK
	}
	su = Lm
	ek = Ll
	goto d7
tL:
	if guarded && uint64(u+fX<<2) >= m.MaxMem || !guarded && uint64(u+fX<<2)|(m.MemSize.Load()-uint64(u+fX<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u+fX<<2))) = nj
	fY = fX + 1
	goto tM
tN:
	if guarded && uint64(u+fY<<2) >= m.MaxMem || !guarded && uint64(u+fY<<2)|(m.MemSize.Load()-uint64(u+fY<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(u+fY<<2))) = nk
	Ll = fY + 1
	goto tO
ec:
	if guarded {
		if uint64(Lo)+uint64(_consts[107]) >= m.MaxMem {
			panic(oob{})
		}
	}
	tC = P5
	sy = mF
	Lp = 0
tP:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	fZ = 24
	aa = p + 9289824 + sy<<5
	if guarded && uint64(aa+fZ) >= m.MaxMem || !guarded && uint64(aa+fZ)|(m.MemSize.Load()-uint64(aa+fZ+8)) >= 1<<48 {
		panic(oob{})
	}
	aBZ = *(*int64)(unsafe.Add(a, uint64(aa+fZ)))
	if !guarded && uint64(O+fZ)|(m.MemSize.Load()-uint64(O+fZ+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O+fZ))) = aBZ
	em = 16
	if guarded && uint64(aa+em) >= m.MaxMem || !guarded && uint64(aa+em)|(m.MemSize.Load()-uint64(aa+em+8)) >= 1<<48 {
		panic(oob{})
	}
	aB0 = *(*int64)(unsafe.Add(a, uint64(aa+em)))
	if guarded && uint64(O+em) >= m.MaxMem || !guarded && uint64(O+em)|(m.MemSize.Load()-uint64(O+em+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O+em))) = aB0
	en = 8
	if guarded && uint64(aa+en) >= m.MaxMem || !guarded && uint64(aa+en)|(m.MemSize.Load()-uint64(aa+en+8)) >= 1<<48 {
		panic(oob{})
	}
	aB1 = *(*int64)(unsafe.Add(a, uint64(aa+en)))
	if guarded && uint64(O+en) >= m.MaxMem || !guarded && uint64(O+en)|(m.MemSize.Load()-uint64(O+en+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O+en))) = aB1
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+8)) >= 1<<48 {
		panic(oob{})
	}
	aB2 = *(*int64)(unsafe.Add(a, uint64(aa)))
	if guarded && uint64(O) >= m.MaxMem || !guarded && uint64(O)|(m.MemSize.Load()-uint64(O+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(O))) = aB2
	if guarded {
		if uint64(Lo)+uint64(_consts[108]) >= m.MaxMem {
			panic(oob{})
		}
	}
	tD = 0
	sz = 0
tQ:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	if !guarded && uint64(sz+O)|(m.MemSize.Load()-uint64(sz+O+2)) >= 1<<48 {
		panic(oob{})
	}
	P6 = int32(*(*uint16)(unsafe.Add(a, uint64(sz+O))))
	if P6 == 0 {
		nn = tD
		goto a3
	}
	sA = p + 674112 + base.I64_extend_i32_u(P6-1)&65535*56
	if guarded && uint64(sA) >= m.MaxMem || !guarded && uint64(sA)|(m.MemSize.Load()-uint64(sA+4)) >= 1<<48 {
		panic(oob{})
	}
	tE = *(*int32)(unsafe.Add(a, uint64(sA)))
	if tE&1073741824 == 0 {
		nn = tD
		goto a3
	}
	if sy+1 != base.I64_extend_i32_u((tE&65535+1)&(tE>>31)) {
		nn = tD
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint64(sA))) = tE & -1073741825
	nn = 1
a3:
	aeu = sz + 2
	if aeu != 32 {
		tD = nn
		sz = aeu
		goto tQ
	}
	if nn&base.B2i32(uint64(Lp) < 2048) == 0 {
		goto tR
	}
	P7 = (tC + 1) & 1023
	mG = base.I64_extend_i32_u(tC)
	if guarded && uint64(el+mG<<2) >= m.MaxMem || !guarded && uint64(el+mG<<2)|(m.MemSize.Load()-uint64(el+mG<<2+4)) >= 1<<48 {
		panic(oob{})
	}
	axe = *(*int32)(unsafe.Add(a, uint64(el+mG<<2)))
	if axe != 0 {
		tC = P7
		sy = mG
		Lp = Lp + 1
		goto tP
	}
	P8 = P7
	aev = mG
	goto ed
tR:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[17]))) = tC
	m.StepsLeft = f - 1
	Fn16645(m, p, sy)
	a = m.M
	f = m.StepsLeft
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[13]))) >= 1<<48 {
		panic(oob{})
	}
	aB3 = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[18])))
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[18]))) = aB3 + 1
	P = sy
	goto ee
bb:
	if guarded && uint64(p+P<<1) >= m.MaxMem || !guarded && uint64(p+P<<1)|(m.MemSize.Load()-uint64(p+P<<1+int64(_consts[109]))) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(p+P<<1)+uint64(_consts[110]))) = uint16(Li)
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[9]))) >= 1<<48 {
		panic(oob{})
	}
	Qb = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[16])))
	Qc = base.I32_wrap_i64(Li)
	if uint32(Qc) < uint32(Qb) {
		goto tS
	}
	Qd = Qc
tT:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[16]))) = Qd
	if guarded && uint64(P<<3) >= m.MaxMem || !guarded && uint64(P<<3)|(m.MemSize.Load()-uint64(P<<3+int64(_consts[111]))) >= 1<<48 {
		panic(oob{})
	}
	axf = *(*int32)(unsafe.Add(a, uint64(P<<3)+uint64(_consts[112])))
	m.StepsLeft = f - 1
	tF = m.Unkernel.Kw_host_jit_compile(m, Fj, Li, axf, int32(1))
	a = m.M
	f = m.StepsLeft
	if tF < 0 {
		goto tU
	}
	if tF == 0 {
		goto dj
	}
	axg = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[26])))
	if axg&5 != 1 {
		goto dj
	}
	Qe = 2
	if uint32(Qe) <= uint32(tF) {
		goto tV
	}
	Qf = tF
tW:
	Qg = Qf - 1
	Qh = int32(131072) << (uint(Qg) % 32)
	if int32(uint32(Qh)>>(uint(Qg)%32)) != 131072 {
		goto tX
	}
	GL = Qh
tY:
	if 1073741823 <= uint32(GL) {
		goto tZ
	}
	Qi = GL
t0:
	*(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[113]))) = Qi
dj:
	if !guarded && uint64(Y)|(m.MemSize.Load()-uint64(Y+164)) >= 1<<48 {
		panic(oob{})
	}
	axh = *(*int32)(unsafe.Add(a, uint64(Y)+160))
	if guarded && uint64(p+P<<2) >= m.MaxMem || !guarded && uint64(p+P<<2)|(m.MemSize.Load()-uint64(p+P<<2+int64(_consts[12]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(p+P<<2)+uint64(_consts[13]))) = axh + 1
	aex = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if aex != 1 {
		tG = gq
		goto a4
	}
	Lq = int64(*(*uint32)(unsafe.Add(a, uint64(am)+32)))
	Lr = *(*int64)(unsafe.Add(a, uint64(p)+144))
	if uint64(Lr) <= uint64(Lq) {
		goto t1
	}
	aey = Lq
t2:
	aez = 4
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+38)) >= 1<<48 {
		panic(oob{})
	}
	axi = int32(*(*uint16)(unsafe.Add(a, uint64(am)+36)))
	f0 = Lg + aey<<(uint(aez)%64) + base.I64_extend_i32_u(axi-1)&65535<<(uint(aez)%64)
	if guarded && uint64(f0) >= m.MaxMem || !guarded && uint64(f0)|(m.MemSize.Load()-uint64(f0+1)) >= 1<<48 {
		panic(oob{})
	}
	aeA = int64(*(*uint8)(unsafe.Add(a, uint64(f0))))
	if 38 < uint64(aeA) {
		tG = gq
		goto a4
	}
	if int64(1)<<(uint(aeA)%64)&278367567872 == 0 {
		tG = gq
		goto a4
	}
	if !guarded && uint64(f0)|(m.MemSize.Load()-uint64(f0+16)) >= 1<<48 {
		panic(oob{})
	}
	aeB = *(*int64)(unsafe.Add(a, uint64(f0)+8))
	aeC = *(*int64)(unsafe.Add(a, uint64(am)))
	if aeC < -9223372032559808512 {
		goto t3
	}
	aeD = aeB
t4:
	tG = base.B2i32(aeD == aeC) | gq
a4:
	aeE = 0
	aeF = int64(-9223372036854775807 - 1)
	if tG&1 != 0 {
		goto t5
	}
	aeG = aeE
t6:
	Qj = 16
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[8]))) >= 1<<48 {
		panic(oob{})
	}
	Qk = *(*int32)(unsafe.Add(a, uint64(p)+uint64(_consts[9])))
	if uint32(Qj) <= uint32(Qk) {
		goto t7
	}
	Ql = Qk
t8:
	if uint64(base.I64_extend_i32_u(Ql)) <= uint64(aex) {
		goto t9
	}
	aeH = aeG
ua:
	if guarded && uint64(p+P<<3) >= m.MaxMem || !guarded && uint64(p+P<<3)|(m.MemSize.Load()-uint64(p+P<<3+int64(_consts[103]))) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(p+P<<3)+uint64(_consts[104]))) = Lf | aeH | 4611686018427387904
	if guarded {
		if uint64(p+P<<5+9289824) >= m.MaxMem {
			panic(oob{})
		}
	}
	Ft = aeE
	eo = p + P<<5 + 9289824
	bp = u
	GM = 0
ub:
	f--
	if f < 0 {
		f = base.StepsOut(m, f)
	}
	aB5 = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if uint64(Ft) < uint64(aB5) {
		goto uc
	}
	Qm = 0
ud:
	if !guarded && uint64(eo)|(m.MemSize.Load()-uint64(eo+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eo))) = uint16(Qm)
	aB6 = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if uint64(aB6) <= uint64(Ft) {
		goto dk
	}
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+4)) >= 1<<48 {
		panic(oob{})
	}
	aB7 = int64(*(*uint32)(unsafe.Add(a, uint64(bp))))
	ep = Fk + aB7*56
	if guarded && uint64(ep) >= m.MaxMem || !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+36)) >= 1<<48 {
		panic(oob{})
	}
	axk = *(*int32)(unsafe.Add(a, uint64(ep)+32))
	if !guarded && uint64(eo+32768)|(m.MemSize.Load()-uint64(eo+32768+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(eo+32768))) = uint16(axk)
	if !guarded && uint64(ep)|(m.MemSize.Load()-uint64(ep+52)) >= 1<<48 {
		panic(oob{})
	}
	axl = *(*int32)(unsafe.Add(a, uint64(ep)+48))
	if axl < 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint64(ep)+48)) = GM | (base.I32_wrap_i64(P) | -1073741824)
dk:
	aeI = Ft + 1
	if aeI != 16 {
		Ft = aeI
		eo = eo + 2
		bp = bp + 4
		GM = GM + 65536
		goto ub
	}
	aB8 = *(*int64)(unsafe.Add(a, uint64(Y)+8))
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[114]))) >= 1<<48 {
		panic(oob{})
	}
	aB9 = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[14])))
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[14]))) = aB8 + aB9
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[115]))) >= 1<<48 {
		panic(oob{})
	}
	aCa = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[114])))
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[114]))) = aCa + 1
	eq = be
	goto m
ue:
	if Qa < 0 {
		eq = be
		goto m
	}
	goto bb
eg:
	if guarded && uint64(mH) >= m.MaxMem || !guarded && uint64(mH)|(m.MemSize.Load()-uint64(mH+4)) >= 1<<48 {
		panic(oob{})
	}
	Fs = int64(*(*uint32)(unsafe.Add(a, uint64(mH))))
	if guarded && uint64(p+674112+Fs*56) >= m.MaxMem || !guarded && uint64(p+674112+Fs*56)|(m.MemSize.Load()-uint64(p+674112+Fs*56+4)) >= 1<<48 {
		panic(oob{})
	}
	Qa = *(*int32)(unsafe.Add(a, uint64(p+674112+Fs*56)))
	if Fr == 0 {
		goto ue
	}
	Qn = base.B2i32(0 <= Qa)
	goto eh
tS:
	Qd = Qb
	goto tT
dl:
	if !guarded && uint64(p)|(m.MemSize.Load()-uint64(p+int64(_consts[20]))) >= 1<<48 {
		panic(oob{})
	}
	aCb = *(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[105])))
	*(*int64)(unsafe.Add(a, uint64(p)+uint64(_consts[105]))) = aCb + 1
	eq = be
	goto m
uf:
	if !guarded && uint64(am)|(m.MemSize.Load()-uint64(am+52)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(am)+48)) = 0
	goto dl
tU:
	if tA&255 == 0 {
		goto uf
	}
	goto dl
tV:
	Qf = Qe
	goto tW
tX:
	GL = -1
	goto tY
tZ:
	Qi = 1073741823
	goto t0
t1:
	aB4 = *(*int64)(unsafe.Add(a, uint64(p)+168))
	aey = aB4&(Lq-Lr) + Lr
	goto t2
t3:
	aeD = aeB&4294967295 | int64(-9223372036854775807-1)
	goto t4
t5:
	aeG = aeF
	goto t6
t7:
	Ql = Qj
	goto t8
t9:
	aeH = aeF
	goto ua
uc:
	if guarded && uint64(bp) >= m.MaxMem || !guarded && uint64(bp)|(m.MemSize.Load()-uint64(bp+2)) >= 1<<48 {
		panic(oob{})
	}
	axj = int32(*(*uint16)(unsafe.Add(a, uint64(bp))))
	Qm = axj + 1
	goto ud
ei:
	if guarded && uint64(mI) >= m.MaxMem || !guarded && uint64(mI)|(m.MemSize.Load()-uint64(mI+52)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(mI)+48)) = 0
	goto ej
}
func Fn17999(m *base.Module, l0 int64, l1 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var dv, xj, b, bn, h5, fp, ap, xk, v, bo, bp, h6, ln, fq, xl, xm int64
	var xn, xo, xp, xq, xr, xs, xt, xu, xv, xw, xx, aq, xy, x, bq, br int64
	var fr, ag, xz, xA, xB, xC, xD, xE, xF, xG, xH, xI, xJ, xK, xL, xM int64
	var xN, xO, xP, xQ, h7, h8, lo, fs, ft, xR, xS, xT, xU, xV, r, xW int64
	var aa, bs, bt, h9, lp, bu, ia, lq, lr, ls, xX, xY, xZ, x0, x1, x2 int64
	var x3, x4, x5, x6, lt, ib, lu, fu, fv, x7, x8, x9, ya, yb, s, yc int64
	var ah, bv, bw, ic, lv, bx, lw, lx, yd, ye, yf, yg, yh, aJ, yi, yj int64
	var yk, yl, fw, j, ym, q, by, bz, dZ, dw, bA, bB, bC, bD, bE, ly int64
	var lz, d0, lA, lB, d1, bF, d2, fx, ai, yn, yo, yp, yq, yr, ys, yt int64
	var yu, t, yv, aB, bG, bH, bI, bJ, dx, d3, d4, d5, d6, yw, yx, yy int64
	var yz, yA, lC, o, yB, aK, bK, bL, bM, lD, bN, fy, d7, lE, lF, fz int64
	var fA, fB, fC, fD, dy, fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, E int64
	var bO, d8, fO, fP, d9, ea, eb, k, yC, ak, bP, ec, lG, bQ, bR, bS int64
	var ed, bT, bU, ee, bV, ef, eg, lH, lI, lJ, id, lK, fQ, fR, lL, bW int64
	var lM, e, yD, al, bX, bY, eh, ei, bZ, b0, b1, b2, ej, b3, b4, ie int64
	var lN, F, yE, a1, b5, ek, b6, dz, b7, lO, lP, lQ, yF, yG, yH, yI int64
	var yJ, yK, yL, b8, b9, lR, lS, yM, yN, yO, yP, yQ, yR, yS, ca, yT int64
	var yU, yV, yW, yX, yY, yZ, lT, lU, ig, B, lV, dA, lW, el, lX, dB int64
	var cb, lY, lZ, em, en, dC, l2, eo, ar, dD, dc, a2, l3, l4, ih, ii int64
	var cc, a3, as, a4, ep, l5, y0, y1, ij, aC, ik, cd, l6, il, im, l7 int64
	var l8, l9, in, fS, C, eq, ma, fT, mb, mc, md, fU, fV, fW, dE, me int64
	var er, fX, es, et, mf, mg, io, eu, at, dF, dd, a5, mh, mi, mj, ip int64
	var a6, ce, iq, au, a7, ev, mk, y2, y3, aD, ir, cf, ml, is, mm, it int64
	var mn, mo, mp, mq, fY, iu, u, a8, ew, mr, ms, mt, iv, mu, ex, av int64
	var dG, fZ, de, a9, mv, mw, iw, mx, df, cg, my, mz, mA, ix, iy, ba int64
	var ch, mB, aw, bb, ey, mC, mD, iz, dg, ci, mE, mF, iA, iB, cj, f0 int64
	var mG, mH, mI, ez, eA, eB, mJ, mK, y4, y5, aE, iC, ck, mL, iD, mM int64
	var iE, mN, mO, eC, y6, w, mP, f1, cl, mQ, mR, f2, iF, cm, mS, iG int64
	var mT, mU, eD, y7, eE, eF, y8, mV, iH, dH, dI, iI, eG, y9, cn, za int64
	var zb, mW, zc, zd, iJ, aF, iK, co, mX, iL, iM, mY, mZ, m0, m1, ze int64
	var zf, zg, zh, zi, zj, zk, cp, cq, m2, zl, g, m3, ab, iN, m4, iO int64
	var m5, iP, m6, iQ, m7, iR, m8, iS, m9, na, iT, nb, nc, nd, ne, nf int64
	var ng, nh, ni, nj, iU, nk, iV, nl, nm, nn, no, ac, dh, zm, zn, zo int64
	var zp, zq, zr, zs, zt, np, cr, cs, zu, zv, zw, zx, zy, zz, zA, f3 int64
	var f4, f5, f6, ct, cu, eH, cv, cw, cx, eI, eJ, cy, eK, f7, cz, cA int64
	var cB, eL, eM, eN, cC, cD, cE, f8, f9, cF, eO, cG, cH, dJ, nq, iW int64
	var iX, ga, cI, cJ, nr, G, ns, nt, dK, eP, nu, zB, zC, eQ, eR, P int64
	var zD, zE, zF, zG, zH, zI, zJ, cK, cL, nv, zK, zL, zM, zN, zO, zP int64
	var zQ, cM, nw, zR, zS, zT, zU, zV, zW, zX, cN, nx, ny, zY, zZ, z0 int64
	var z1, z2, z3, z4, cO, gb, gc, gd, bc, ge, nz, nA, nB, z5, z6, z7 int64
	var z8, z9, iY, Aa, Ab, Ac, Ad, dL, eS, gf, Ae, Af, Ag, Ah, c, Ai int64
	var l, cP, cQ, cR, eT, dM, eU, dN, nC, iZ, dO, cS, cT, cU, cV, cW int64
	var eV, cX, cY, nD, nE, eW, nF, nG, eX, cZ, nH, nI, eY, c0, eZ, gg int64
	var ad, Aj, Ak, Al, Am, An, Ao, Ap, Aq, e0, nJ, Ar, As, At, Au, f int64
	var Av, dP, Aw, nK, Ax, nL, Ay, nM, Az, nN, AA, nO, AB, nP, AC int64
	var i, AD, nQ, nR, nS, i0, nT, e1, AE, i1, nU, nV, nW, nX, nY, nZ int32
	var i2, AF, AG, AH, AI, AJ, AK, AL, AM, AN, AO, AP, AQ, AR, AS, AT int32
	var AU, gh, n0, i3, i4, n1, n2, n3, n4, n5, i5, AV, AW, AX, AY, AZ int32
	var A0, A1, A2, A3, A4, A5, A6, A7, A8, A9, Ba, Bb, Bc, Bd, Be, Bf int32
	var Bg, Bh, Bi, Bj, Bk, Bl, Bm, n6, gi, n7, i6, i7, n8, Bn, n9, gj int32
	var gk, gl, gm, gn, gp, gq, i8, Bo, Bp, Bq, Br, Bs, Bt, Bu, Bv, Bw int32
	var Bx, By, Bz, gr, bd, i9, ja, oa, gs, gt, gu, ob, oc, od, oe, of int32
	var og, oh, oi, oj, BA, ok, BB, be, ol, di, om, on, oo, op, oq, or int32
	var os, ot, ou, BC, ov, BD, jb, BE, BF, BG, BH, BI, BJ, BK, BL, BM int32
	var BN, BO, BP, BQ, BR, BS, BT, BU, BV, BW, BX, BY, BZ, B0, B1, B2 int32
	var B3, ow, ox, gv, oy, jc, jd, oz, je, gw, gx, gy, gz, gA, gB, gC int32
	var gD, gE, oA, B4, B5, B6, B7, B8, B9, Ca, Cb, Cc, Cd, Ce, Cf, dj int32
	var gF, jf, jg, oB, gG, gH, gI, oC, oD, oE, oF, oG, oH, oI, oJ, oK int32
	var Cg, oL, Ch, bf, oM, dk, oN, oO, oP, oQ, oR, oS, oT, oU, jh, oV int32
	var Ci, ji, Cj, Ck, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs, Ct, Cu, Cv, Cw int32
	var aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, Cx, Cy, oW, y, oX int32
	var gJ, jj, jk, jl, c1, oY, dl, oZ, o0, o1, o2, o3, o4, o5, o6, o7 int32
	var bg, Cz, CA, o8, o9, jm, dQ, CB, pa, jn, pb, pc, pd, CC, CD, CE int32
	var pe, CF, pf, CG, CH, CI, CJ, e2, pg, ph, pi, pj, gK, gL, gM, gN int32
	var CK, CL, pk, jo, jp, jq, jr, pl, pm, CM, CN, pn, CO, e3, po, pp int32
	var CP, pq, pr, ps, pt, pu, pv, pw, CQ, CR, CS, px, py, CT, pz, CU int32
	var N, pA, aG, CV, CW, CX, CY, CZ, C0, C1, C2, C3, C4, C5, C6, C7 int32
	var C8, C9, pB, Da, Db, js, Dc, pC, Dd, De, pD, jt, gO, pE, pF, pG int32
	var pH, gP, gQ, ju, Df, pI, bh, pJ, pK, pL, pM, pN, pO, pP, pQ, pR int32
	var Dg, Dh, dm, pS, pT, jv, jw, Di, Dj, pU, gR, gS, pV, Dk, Dl, pW int32
	var pX, pY, pZ, p0, bi, e4, p1, p2, p3, p4, p5, p6, p7, p8, Dm, p9 int32
	var jx, c2, qa, gT, gU, jy, jz, jA, jB, qb, qc, qd, qe, qf, qg, qh int32
	var dR, c3, e5, h, gV, gW, gX, gY, Dn, O, gZ, Do, qi, qj, qk, ql int32
	var qm, qn, qo, qp, qq, qr, qs, ax, qt, qu, dn, A, qv, qw, qx, qy int32
	var qz, qA, qB, qC, qD, g0, g1, qE, qF, qG, Dp, qH, qI, qJ, qK, Dq int32
	var Dr, qL, jC, Ds, D, qM, am, jD, Dt, Du, qN, dS, qO, qP, qQ, qR int32
	var qS, qT, qU, qV, qW, qX, do, Dv, qY, dT, Dw, qZ, Dx, q0, Dy, q1 int32
	var Dz, q2, DA, DB, DC, DD, DE, DF, q3, q4, jE, q5, g2, jF, R, DG int32
	var DH, c4, DI, q6, q7, DJ, q8, q9, ra, DK, rb, rc, DL, rd, DM, re int32
	var rf, DN, jG, rg, DO, DP, DQ, DR, DS, DT, DU, DV, DW, rh, ri, DX int32
	var DY, DZ, D0, D1, D2, D3, H, n, dU, g3, jH, rj, rk, rl, dV, rm int32
	var D4, rn, D5, D6, ro, rp, rq, rr, rs, D7, D8, D9, Ea, rt, ru, rv int32
	var rw, rx, ry, e6, rz, e7, Eb, jI, rA, jJ, rB, rC, rD, rE, jK, rF int32
	var an, rG, c5, rH, rI, rJ, rK, rL, rM, rN, rO, rP, jL, aW, dp, rQ int32
	var jM, rR, jN, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg int32
	var hh, hi, hj, hk, hl, hm, hn, rS, Ec, K, c6, jO, rT, jP, rU, ho int32
	var rV, rW, rX, ay, rY, rZ, r0, r1, r2, r3, r4, hp, Ed, r5, r6, r7 int32
	var Ee, Ef, Eg, hq, Eh, r8, Ei, Ej, r9, hr, hs, ht, hu, hv, sa, bj int32
	var sb, dq, sc, sd, se, sf, sg, sh, si, Ek, El, jQ, jR, sj, sk, sl int32
	var Em, En, S, Eo, sm, sn, so, sp, Ep, Eq, Er, sq, aH, Es, Et, Eu int32
	var Ev, Ew, Ex, Ey, Ez, EA, EB, EC, sr, ED, ss, jS, EE, jT, EF, st int32
	var EG, EH, EI, az, su, hw, sv, jU, e8, sw, EJ, EK, EL, sx, I, T int32
	var EM, sy, aX, EN, sz, EO, sA, sB, sC, sD, sE, sF, sG, sH, sI, sJ int32
	var sK, sL, sM, EP, sN, bk, sO, sP, z, sQ, L, jV, U, ae, sR, jW int32
	var sS, sT, jX, sU, hx, sV, jY, sW, jZ, sX, j0, sY, j1, sZ, j2, s0 int32
	var j3, s1, j4, s2, j5, s3, j6, s4, j7, s5, j8, s6, EQ, ER, j9, ES int32
	var ET, s7, s8, EU, EV, EW, EX, EY, EZ, E0, E1, E2, E3, s9, ta, E4 int32
	var E5, E6, E7, E8, E9, Fa, Fb, Fc, Fd, ka, tb, Fe, Ff, Fg, Fh, Fi int32
	var Fj, Fk, Fl, Fm, Fn, Fo, Fp, Fq, Fr, kb, tc, hy, hz, hA, hB, hC int32
	var hD, hE, hF, hG, hH, hI, hJ, hK, hL, hM, e9, td, te, tf, tg, th int32
	var ti, tj, tk, tl, tm, tn, to, tp, tq, tr, ts, tt, tu, tv, tw, tx int32
	var ty, tz, tA, tB, tC, tD, tE, tF, tG, tH, tI, tJ, tK, tL, tM, tN int32
	var tO, tP, tQ, tR, tS, tT, tU, tV, tW, tX, Fs, hN, tY, Ft, kc, kd int32
	var bl, ke, tZ, kf, t0, t1, kg, t2, kh, t3, t4, ki, t5, kj, t6, t7 int32
	var kk, t8, kl, t9, ua, km, ub, kn, uc, ud, ko, ue, kp, uf, ug, uh int32
	var ui, kq, uj, uk, kr, ul, ks, um, un, kt, uo, ku, up, uq, Fu, Fv int32
	var Fw, ur, us, Fx, Fy, ut, kv, fa, kw, uu, kx, hO, uv, uw, ux, uy int32
	var uz, uA, uB, uC, uD, uE, Fz, uF, FA, uG, c7, c8, ky, dr, ds, dt int32
	var uH, uI, uJ, FB, FC, FD, uK, du, uL, FE, FF, dW, uM, FG, FH, FI int32
	var kz, FJ, uN, FK, FL, FM, kA, FN, FO, FP, FQ, uO, kB, FR, uP, FS int32
	var FT, uQ, uR, uS, kC, hP, FU, FV, FW, FX, uT, FY, uU, hQ, hR, uV int32
	var FZ, uW, uX, kD, uY, hS, uZ, kE, u0, u1, u2, kF, kG, F0, u3, F1 int32
	var kH, kI, F2, fb, fc, u4, u5, F3, kJ, kK, kL, F4, u6, u7, fd, bm int32
	var F5, fe, F6, u8, u9, va, vb, hT, vc, vd, ve, vf, vg, vh, vi, vj int32
	var vk, hU, vl, vm, vn, vo, vp, vq, vr, vs, vt, vu, vv, vw, vx, vy int32
	var vz, vA, vB, vC, vD, vE, vF, vG, vH, vI, vJ, vK, vL, vM, vN, vO int32
	var vP, vQ, vR, vS, vT, vU, F7, F8, F9, Ga, vV, Gb, Gc, Gd, V, vW int32
	var af, Ge, Gf, kM, Gg, Gh, Gi, Gj, Gk, Gl, Gm, Gn, Go, Gp, Gq, Gr int32
	var Gs, vX, vY, vZ, aI, c9, ff, v0, W, X, Y, Z, v1, v2, v3, v4 int32
	var v5, Gt, v6, aA, kN, kO, kP, kQ, kR, kS, kT, kU, kV, kW, kX, v7 int32
	var da, v8, v9, wa, wb, wc, wd, we, wf, wg, wh, wi, wj, wk, wl, wm int32
	var wn, wo, wp, wq, Gu, Gv, Gw, Gx, Gy, Gz, GA, GB, GC, GD, GE, kY int32
	var kZ, k0, k1, k2, k3, k4, k5, k6, k7, k8, GF, GG, GH, wr, GI, hV int32
	var hW, hX, hY, hZ, h0, h1, h2, h3, GJ, ws, GK, GL, k9, wt, p, la int32
	var lb, h4, fg, fh, fi, ao, lc, wu, Q, wv, ww, fj, wx, wy, wz, wA int32
	var wB, wC, wD, wE, wF, wG, wH, wI, wJ, wK, wL, wM, wN, wO, wP, wQ int32
	var J, wR, aj, GM, wS, wT, GN, wU, wV, wW, ld, le, lf, GO, GP, GQ int32
	var wX, wY, lg, dX, GR, wZ, lh, w0, w1, w2, GS, GT, GU, GV, GW, w3 int32
	var w4, GX, GY, GZ, w5, G1, w6, G2, G3, G4, w7, G5, G6, G7, G8, G9 int32
	var Ha, w8, dY, w9, li, lj, lk, fk, fl, fm, fn, Hb, Hc, ll, aY, aZ int32
	var a0, xa, Hd, He, fo, db, xb, xc, xd, xe, xf, xg, xh, lm, Hf, xi int32
	var Hg, Hh int32
	_, _, _, _, _, _, _, _, _, _, _ = CB, CH, Dj, Eb, Eo, EM, EN, EO, F5, GR, G6
	dv = 0
	i = 0
	xj = m.G0
	b = xj - 1136
	m.G0 = b
	if !guarded && m.MemSize.Load() < uint64(_consts[116]) {
		panic(oob{})
	}
	AD = int32(*(*uint8)(unsafe.Add(a, _consts[117])))
	if AD == i {
		goto a6
	}
	h5 = 1051832
	nQ = int32(1) << (uint(int32(uint32(l1)>>25)&15) % 32)
	if nQ&12079 != 0 {
		f = h5
		goto a
	}
	if nQ&20560 != 0 {
		goto a7
	}
	if l1&1342177280 == 268435456 {
		f = h5
		goto a
	}
	if l1&-268435456 == -1073741824 {
		goto E
	}
	if l1 < 0 {
		f = h5
		goto a
	}
	if l1&1866337280 == 1311246336 {
		goto E
	}
	if l1&2132839424 == 1577058304 {
		goto E
	}
	i0 = l1 & 268435456
	if i0 != 0 {
		goto a8
	}
	if l1&253819904 == 236985344 {
		goto n
	}
	if l1&267912192 == 251659264 {
		goto n
	}
	if l1&266372096 == 234882048 {
		goto n
	}
	if l1&253789184 == 234881024 {
		goto n
	}
	if l1&253756416 != 236979200 {
		goto a9
	}
	aq = b + 760
	xy = m.G0
	x = xy - 80
	m.G0 = x
	gh = int32(uint32(l1)>>22) & 3
	if guarded && uint64(x) >= m.MaxMem || !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x)+7)) = uint8(gh)
	n0 = 1
	i3 = int32(uint32(l1)>>30) & n0
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x)+8)) = uint8(i3)
	i4 = l1 & 536870912
	switch int32(uint32(l1)>>11)&31 - n0 {
	case 0:
		goto ba
	default:
	case 4:
		goto bb
	case 21:
		goto bc
	}
	bq = 0
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq))) = bq
	if !guarded && uint64(b+816)|(m.MemSize.Load()-uint64(b+816+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+816))) = bq
	*(*int64)(unsafe.Add(a, uint64(b+808))) = bq
	*(*int64)(unsafe.Add(a, uint64(b+800))) = bq
	*(*int64)(unsafe.Add(a, uint64(b+792))) = bq
	*(*int64)(unsafe.Add(a, uint64(b+784))) = bq
	*(*int64)(unsafe.Add(a, uint64(b+776))) = bq
	*(*int64)(unsafe.Add(a, uint64(b+768))) = bq
aa:
	m.G0 = x + 80
	if guarded && uint64(b+787) >= m.MaxMem || !guarded && uint64(b+787)|(m.MemSize.Load()-uint64(b+787+8)) >= 1<<48 {
		panic(oob{})
	}
	xH = *(*int64)(unsafe.Add(a, uint64(b+787)))
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = xH
	if !guarded && uint64(b+795)|(m.MemSize.Load()-uint64(b+795+8)) >= 1<<48 {
		panic(oob{})
	}
	xI = *(*int64)(unsafe.Add(a, uint64(b+795)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = xI
	if !guarded && uint64(b+803)|(m.MemSize.Load()-uint64(b+803+8)) >= 1<<48 {
		panic(oob{})
	}
	xJ = *(*int64)(unsafe.Add(a, uint64(b+803)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = xJ
	if !guarded && uint64(b+811)|(m.MemSize.Load()-uint64(b+811+4)) >= 1<<48 {
		panic(oob{})
	}
	AZ = *(*int32)(unsafe.Add(a, uint64(b+811)))
	*(*int32)(unsafe.Add(a, uint64(b+440))) = AZ
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+787)) >= 1<<48 {
		panic(oob{})
	}
	xK = *(*int64)(unsafe.Add(a, uint64(b)+779))
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = xK
	A0 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+778)))
	A1 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+777)))
	A2 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+776)))
	A3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+775)))
	A4 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+774)))
	A5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+773)))
	A6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+772)))
	A7 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+770)))
	A8 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+768)))
	xL = *(*int64)(unsafe.Add(a, uint64(b)+760))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+817)) >= 1<<48 {
		panic(oob{})
	}
	A9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+816)))
	Ba = int32(*(*uint8)(unsafe.Add(a, uint64(b)+815)))
	aJ = xL
	aL = A9
	aM = A0
	aN = A1
	aO = A6
	aP = A3
	aQ = A8
	aR = A5
	aS = A4
	aT = A7
	aU = A2
	aV = Ba
g:
	if aL&255 == 0 {
		goto ab
	}
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	yi = *(*int64)(unsafe.Add(a, uint64(b+416)))
	if guarded && uint64(b+115) >= m.MaxMem || !guarded && uint64(b+115)|(m.MemSize.Load()-uint64(b+115+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+115))) = yi
	if !guarded && uint64(b+424)|(m.MemSize.Load()-uint64(b+424+8)) >= 1<<48 {
		panic(oob{})
	}
	yj = *(*int64)(unsafe.Add(a, uint64(b+424)))
	*(*int64)(unsafe.Add(a, uint64(b+123))) = yj
	if !guarded && uint64(b+432)|(m.MemSize.Load()-uint64(b+432+8)) >= 1<<48 {
		panic(oob{})
	}
	yk = *(*int64)(unsafe.Add(a, uint64(b+432)))
	*(*int64)(unsafe.Add(a, uint64(b+131))) = yk
	if !guarded && uint64(b+440)|(m.MemSize.Load()-uint64(b+440+4)) >= 1<<48 {
		panic(oob{})
	}
	Cx = *(*int32)(unsafe.Add(a, uint64(b+440)))
	*(*int32)(unsafe.Add(a, uint64(b+139))) = Cx
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+107)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+106)) = uint8(aM)
	*(*uint8)(unsafe.Add(a, uint64(b)+105)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint64(b)+104)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint64(b)+103)) = uint8(aP)
	*(*uint8)(unsafe.Add(a, uint64(b)+102)) = uint8(aS)
	*(*uint8)(unsafe.Add(a, uint64(b)+101)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint64(b)+100)) = uint8(aO)
	*(*uint16)(unsafe.Add(a, uint64(b)+98)) = uint16(aT)
	*(*uint16)(unsafe.Add(a, uint64(b)+96)) = uint16(aQ)
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = aJ
	yl = *(*int64)(unsafe.Add(a, uint64(b)+408))
	*(*int64)(unsafe.Add(a, uint64(b)+107)) = yl
	Cy = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(Cy)
	*(*uint8)(unsafe.Add(a, uint64(b)+143)) = uint8(aV)
	f = b + 88
a:
	if guarded && uint64(f) >= m.MaxMem || !guarded && uint64(f)|(m.MemSize.Load()-uint64(f+8)) >= 1<<48 {
		panic(oob{})
	}
	Av = *(*int64)(unsafe.Add(a, uint64(f)))
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = Av
	dP = 56
	if !guarded && uint64(f+dP)|(m.MemSize.Load()-uint64(f+dP+8)) >= 1<<48 {
		panic(oob{})
	}
	Aw = *(*int64)(unsafe.Add(a, uint64(f+dP)))
	if !guarded && uint64(l0+dP)|(m.MemSize.Load()-uint64(l0+dP+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+dP))) = Aw
	nK = 48
	Ax = *(*int64)(unsafe.Add(a, uint64(f+nK)))
	*(*int64)(unsafe.Add(a, uint64(l0+nK))) = Ax
	nL = 40
	Ay = *(*int64)(unsafe.Add(a, uint64(f+nL)))
	*(*int64)(unsafe.Add(a, uint64(l0+nL))) = Ay
	nM = 32
	Az = *(*int64)(unsafe.Add(a, uint64(f+nM)))
	*(*int64)(unsafe.Add(a, uint64(l0+nM))) = Az
	nN = 24
	AA = *(*int64)(unsafe.Add(a, uint64(f+nN)))
	*(*int64)(unsafe.Add(a, uint64(l0+nN))) = AA
	nO = 16
	AB = *(*int64)(unsafe.Add(a, uint64(f+nO)))
	*(*int64)(unsafe.Add(a, uint64(l0+nO))) = AB
	nP = 8
	AC = *(*int64)(unsafe.Add(a, uint64(f+nP)))
	*(*int64)(unsafe.Add(a, uint64(l0+nP))) = AC
bd:
	m.G0 = b + 1136
	m.StepsLeft = d
	return
a6:
	bn = 0
	if guarded && uint64(l0) >= m.MaxMem || !guarded && uint64(l0)|(m.MemSize.Load()-uint64(l0+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0))) = bn
	if !guarded && uint64(l0+56)|(m.MemSize.Load()-uint64(l0+56+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(l0+56))) = bn
	*(*int64)(unsafe.Add(a, uint64(l0+48))) = bn
	*(*int64)(unsafe.Add(a, uint64(l0+40))) = bn
	*(*int64)(unsafe.Add(a, uint64(l0+32))) = bn
	*(*int64)(unsafe.Add(a, uint64(l0+24))) = bn
	*(*int64)(unsafe.Add(a, uint64(l0+16))) = bn
	*(*int64)(unsafe.Add(a, uint64(l0+8))) = bn
	goto bd
ac:
	if guarded && uint64(b+960) >= m.MaxMem || !guarded && uint64(b+960)|(m.MemSize.Load()-uint64(b+960+8)) >= 1<<48 {
		panic(oob{})
	}
	Ar = *(*int64)(unsafe.Add(a, uint64(b+960)))
	if guarded && uint64(b+245) >= m.MaxMem || !guarded && uint64(b+245)|(m.MemSize.Load()-uint64(b+245+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+245))) = Ar
	if !guarded && uint64(b+968)|(m.MemSize.Load()-uint64(b+968+8)) >= 1<<48 {
		panic(oob{})
	}
	As = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+253))) = As
	if !guarded && uint64(b+976)|(m.MemSize.Load()-uint64(b+976+8)) >= 1<<48 {
		panic(oob{})
	}
	At = *(*int64)(unsafe.Add(a, uint64(b+976)))
	*(*int64)(unsafe.Add(a, uint64(b+261))) = At
	if !guarded && uint64(b+984)|(m.MemSize.Load()-uint64(b+984+2)) >= 1<<48 {
		panic(oob{})
	}
	Hf = int32(*(*uint16)(unsafe.Add(a, uint64(b+984))))
	*(*uint16)(unsafe.Add(a, uint64(b+269))) = uint16(Hf)
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+237)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+236)) = uint8(xd)
	*(*uint8)(unsafe.Add(a, uint64(b)+235)) = uint8(lm)
	*(*uint8)(unsafe.Add(a, uint64(b)+234)) = uint8(xe)
	*(*uint8)(unsafe.Add(a, uint64(b)+233)) = uint8(xh)
	*(*uint8)(unsafe.Add(a, uint64(b)+232)) = uint8(xb)
	*(*uint8)(unsafe.Add(a, uint64(b)+231)) = uint8(xf)
	*(*uint16)(unsafe.Add(a, uint64(b)+229)) = uint16(xg)
	*(*uint8)(unsafe.Add(a, uint64(b)+228)) = uint8(xc)
	xi = 0
	*(*int32)(unsafe.Add(a, uint64(b)+224)) = xi
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = nJ
	Au = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+237)) = Au
	Hg = *(*int32)(unsafe.Add(a, uint64(b)+891))
	*(*int32)(unsafe.Add(a, uint64(b+276))) = Hg
	*(*uint8)(unsafe.Add(a, uint64(b)+272)) = uint8(lm)
	*(*uint8)(unsafe.Add(a, uint64(b)+271)) = uint8(xi)
	Hh = *(*int32)(unsafe.Add(a, uint64(b)+888))
	*(*int32)(unsafe.Add(a, uint64(b)+273)) = Hh
	f = b + 216
	goto a
o:
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+960)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+952)) = 0
	db = 0
	*(*int32)(unsafe.Add(a, uint64(b)+888)) = db
	*(*int32)(unsafe.Add(a, uint64(b)+891)) = db
	nJ = e0
	xb = db
	xc = fo
	xd = i
	xe = db
	xf = db
	xg = db
	xh = db
	lm = db
	goto ac
be:
	c = b + 88
	k9 = 0
	Ai = m.G0
	l = Ai - 160
	m.G0 = l
	wt = int32(uint32(l1) >> 22)
	p = wt & 3
	if guarded && uint64(l) >= m.MaxMem || !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+7)) = uint8(p)
	la = int32(uint32(l1)>>30) & 1
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+8)) = uint8(la)
	*(*uint8)(unsafe.Add(a, uint64(l))) = uint8(la)
	lb = l1 & 1073741824
	h4 = 31
	fg = l1 & h4
	fh = int32(uint32(l1)>>16) & h4
	fi = int32(uint32(l1)>>5) & h4
	ao = int32(uint32(l1)>>11) & h4
	if 24 <= uint32(ao) {
		goto bf
	}
	J = l1 & 536870912
	if p != 3 {
		goto ad
	}
	if la != 0 {
		goto ad
	}
	cR = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = cR
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = cR
	*(*int64)(unsafe.Add(a, uint64(b+136))) = cR
	*(*int64)(unsafe.Add(a, uint64(b+128))) = cR
	*(*int64)(unsafe.Add(a, uint64(b+120))) = cR
	*(*int64)(unsafe.Add(a, uint64(b+112))) = cR
	*(*int64)(unsafe.Add(a, uint64(b+104))) = cR
	*(*int64)(unsafe.Add(a, uint64(b+96))) = cR
c:
	m.G0 = l + 160
	f = b + 88
	goto a
t:
	if !guarded && uint64(b+1056)|(m.MemSize.Load()-uint64(b+1056+8)) >= 1<<48 {
		panic(oob{})
	}
	Ae = *(*int64)(unsafe.Add(a, uint64(b+1056)))
	*(*int64)(unsafe.Add(a, uint64(b+115))) = Ae
	if !guarded && uint64(b+1064)|(m.MemSize.Load()-uint64(b+1064+8)) >= 1<<48 {
		panic(oob{})
	}
	Af = *(*int64)(unsafe.Add(a, uint64(b+1064)))
	*(*int64)(unsafe.Add(a, uint64(b+123))) = Af
	if !guarded && uint64(b+1072)|(m.MemSize.Load()-uint64(b+1072+8)) >= 1<<48 {
		panic(oob{})
	}
	Ag = *(*int64)(unsafe.Add(a, uint64(b+1072)))
	*(*int64)(unsafe.Add(a, uint64(b+131))) = Ag
	if !guarded && uint64(b+1080)|(m.MemSize.Load()-uint64(b+1080+4)) >= 1<<48 {
		panic(oob{})
	}
	GJ = *(*int32)(unsafe.Add(a, uint64(b+1080)))
	*(*int32)(unsafe.Add(a, uint64(b+139))) = GJ
	*(*uint8)(unsafe.Add(a, uint64(b)+106)) = uint8(hX)
	*(*uint8)(unsafe.Add(a, uint64(b)+105)) = uint8(hW)
	*(*uint8)(unsafe.Add(a, uint64(b)+104)) = uint8(h0)
	*(*uint8)(unsafe.Add(a, uint64(b)+103)) = uint8(h1)
	*(*uint8)(unsafe.Add(a, uint64(b)+102)) = uint8(hV)
	*(*uint8)(unsafe.Add(a, uint64(b)+101)) = uint8(h2)
	*(*uint8)(unsafe.Add(a, uint64(b)+100)) = uint8(h3)
	ws = 0
	*(*uint16)(unsafe.Add(a, uint64(b)+98)) = uint16(ws)
	*(*uint16)(unsafe.Add(a, uint64(b)+96)) = uint16(hZ)
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = gf
	Ah = *(*int64)(unsafe.Add(a, uint64(b)+1048))
	*(*int64)(unsafe.Add(a, uint64(b)+107)) = Ah
	GK = *(*int32)(unsafe.Add(a, uint64(b)+1043))
	*(*int32)(unsafe.Add(a, uint64(b+148))) = GK
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(hY)
	*(*uint8)(unsafe.Add(a, uint64(b)+143)) = uint8(ws)
	GL = *(*int32)(unsafe.Add(a, uint64(b)+1040))
	*(*int32)(unsafe.Add(a, uint64(b)+145)) = GL
	f = b + 88
	goto a
F:
	wr = 0
	if !guarded && uint64(b+1080)|(m.MemSize.Load()-uint64(b+1080+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1080))) = wr
	eS = 0
	*(*int64)(unsafe.Add(a, uint64(b+1072))) = eS
	*(*int64)(unsafe.Add(a, uint64(b+1064))) = eS
	*(*int64)(unsafe.Add(a, uint64(b+1056))) = eS
	*(*int64)(unsafe.Add(a, uint64(b)+1048)) = eS
	if guarded && uint64(dL+base.I64_extend_i32_u(c2)<<1) >= m.MaxMem || !guarded && uint64(dL+base.I64_extend_i32_u(c2)<<1)|(m.MemSize.Load()-uint64(dL+base.I64_extend_i32_u(c2)<<1+2)) >= 1<<48 {
		panic(oob{})
	}
	GI = int32(*(*uint16)(unsafe.Add(a, uint64(dL+base.I64_extend_i32_u(c2)<<1))))
	gf = eS
	hV = jA
	hW = c2
	hX = wr
	hY = 1
	hZ = GI
	h0 = jx
	h1 = jz
	h2 = jy
	h3 = 15
	goto t
G:
	if !guarded && uint64(b+1104)|(m.MemSize.Load()-uint64(b+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	Aa = *(*int64)(unsafe.Add(a, uint64(b+1104)))
	*(*int64)(unsafe.Add(a, uint64(b+115))) = Aa
	if !guarded && uint64(b+1112)|(m.MemSize.Load()-uint64(b+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	Ab = *(*int64)(unsafe.Add(a, uint64(b+1112)))
	*(*int64)(unsafe.Add(a, uint64(b+123))) = Ab
	if !guarded && uint64(b+1120)|(m.MemSize.Load()-uint64(b+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	Ac = *(*int64)(unsafe.Add(a, uint64(b+1120)))
	*(*int64)(unsafe.Add(a, uint64(b+131))) = Ac
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	GF = *(*int32)(unsafe.Add(a, uint64(b+1128)))
	*(*int32)(unsafe.Add(a, uint64(b+139))) = GF
	*(*uint8)(unsafe.Add(a, uint64(b)+106)) = uint8(k2)
	*(*uint8)(unsafe.Add(a, uint64(b)+105)) = uint8(k1)
	*(*uint8)(unsafe.Add(a, uint64(b)+104)) = uint8(kZ)
	*(*uint8)(unsafe.Add(a, uint64(b)+103)) = uint8(k4)
	*(*uint8)(unsafe.Add(a, uint64(b)+102)) = uint8(k7)
	*(*uint8)(unsafe.Add(a, uint64(b)+101)) = uint8(k6)
	*(*uint8)(unsafe.Add(a, uint64(b)+100)) = uint8(k3)
	*(*uint16)(unsafe.Add(a, uint64(b)+98)) = uint16(k8)
	*(*uint16)(unsafe.Add(a, uint64(b)+96)) = uint16(k5)
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = iY
	Ad = *(*int64)(unsafe.Add(a, uint64(b)+1096))
	*(*int64)(unsafe.Add(a, uint64(b)+107)) = Ad
	GG = *(*int32)(unsafe.Add(a, uint64(b)+1091))
	*(*int32)(unsafe.Add(a, uint64(b+148))) = GG
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(k0)
	*(*uint8)(unsafe.Add(a, uint64(b)+143)) = uint8(kY)
	GH = *(*int32)(unsafe.Add(a, uint64(b)+1088))
	*(*int32)(unsafe.Add(a, uint64(b)+145)) = GH
	f = b + 88
	goto a
d:
	z5 = *(*int64)(unsafe.Add(a, uint64(b+979)))
	if !guarded && uint64(b+1104)|(m.MemSize.Load()-uint64(b+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = z5
	z6 = *(*int64)(unsafe.Add(a, uint64(b+987)))
	if !guarded && uint64(b+1112)|(m.MemSize.Load()-uint64(b+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = z6
	z7 = *(*int64)(unsafe.Add(a, uint64(b+995)))
	if !guarded && uint64(b+1120)|(m.MemSize.Load()-uint64(b+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = z7
	Gu = *(*int32)(unsafe.Add(a, uint64(b+1003)))
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = Gu
	z8 = *(*int64)(unsafe.Add(a, uint64(b)+971))
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = z8
	Gv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+970)))
	Gw = int32(*(*uint8)(unsafe.Add(a, uint64(b)+969)))
	Gx = int32(*(*uint8)(unsafe.Add(a, uint64(b)+968)))
	Gy = int32(*(*uint8)(unsafe.Add(a, uint64(b)+967)))
	Gz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+966)))
	GA = int32(*(*uint8)(unsafe.Add(a, uint64(b)+965)))
	GB = int32(*(*uint8)(unsafe.Add(a, uint64(b)+964)))
	GC = int32(*(*uint16)(unsafe.Add(a, uint64(b)+962)))
	GD = int32(*(*uint16)(unsafe.Add(a, uint64(b)+960)))
	z9 = *(*int64)(unsafe.Add(a, uint64(b)+952))
	GE = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1007)))
	kY = GE
	iY = z9
	kZ = Gx
	k0 = 1
	k1 = Gw
	k2 = Gv
	k3 = GB
	k4 = Gy
	k5 = GD
	k6 = GA
	k7 = Gz
	k8 = GC
	goto G
ae:
	if O != 0 {
		goto bg
	}
	wq = 98
bh:
	*(*uint16)(unsafe.Add(a, uint64(b)+960)) = uint16(wq)
	goto d
af:
	wp = 0
	kY = wo
	iY = nB
	kZ = wg
	k0 = wh
	k1 = wi
	k2 = wj
	k3 = wk
	k4 = wl
	k5 = wp
	k6 = wm
	k7 = wn
	k8 = wp
	goto G
ag:
	wf = 0
	nB = nA
	wg = v8
	wh = we
	wi = v9
	wj = wf
	wk = wa
	wl = wb
	wm = wc
	wn = wd
	wo = wf
	goto af
ah:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1104)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = 0
	da = 0
	*(*int32)(unsafe.Add(a, uint64(b)+1088)) = da
	*(*int32)(unsafe.Add(a, uint64(b)+1091)) = da
	nA = nz
	v8 = da
	v9 = da
	wa = v7
	wb = da
	wc = da
	wd = da
	we = da
	goto ag
H:
	kY = 0
	iY = base.I64_extend_i32_u(kN)
	kZ = kO
	k0 = kP
	k1 = kQ
	k2 = kR
	k3 = kS
	k4 = kT
	k5 = kU
	k6 = kV
	k7 = kW
	k8 = kX
	goto G
ai:
	aA = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1092)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+1088)) = aA
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1095)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b)+1091)) = aA
	kN = aA
	kO = aA
	kP = aA
	kQ = v6
	kR = aA
	kS = aA
	kT = aA
	kU = aA
	kV = aA
	kW = aA
	kX = aA
	goto H
aj:
	Gt = int32(*(*uint8)(unsafe.Add(a, uint64(b)+824)))
	kN = l1
	kO = e5
	kP = v5
	kQ = Gt
	kR = v1
	kS = v2
	kT = gW
	kU = v3
	kV = gY
	kW = gX
	kX = v4
	goto H
b:
	ge = 0
	if !guarded && uint64(b+1104)|(m.MemSize.Load()-uint64(b+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = ge
	if !guarded && uint64(b+1112)|(m.MemSize.Load()-uint64(b+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = ge
	if !guarded && uint64(b+1120)|(m.MemSize.Load()-uint64(b+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = ge
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = 0
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = ge
	v1 = W
	v2 = X
	v3 = Y
	v4 = Z
	v5 = 1
	goto aj
ak:
	W = A
	X = 6
	Y = v0
	Z = A
	goto b
p:
	W = A
	X = 57
	Y = ff
	Z = A
	goto b
bi:
	W = 2
	X = g1
	Y = A
	Z = g0
	goto b
h:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1104)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = 0
	*(*int32)(unsafe.Add(a, uint64(b)+1088)) = aI
	*(*int32)(unsafe.Add(a, uint64(b)+1091)) = aI
	c9 = 0
	nB = bc
	wg = c9
	wh = aI
	wi = c9
	wj = c9
	wk = c9
	wl = c9
	wm = c9
	wn = c9
	wo = c9
	goto af
bj:
	vZ = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = vZ
	gd = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = gd
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = gd
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = gd
	bc = gd
	aI = vZ
	goto h
bk:
	vY = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = vY
	gc = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = gc
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = gc
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = gc
	bc = gc
	aI = vY
	goto h
bl:
	vX = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = vX
	gb = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = gb
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = gb
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = gb
	bc = gb
	aI = vX
	goto h
bm:
	cO = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cO
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cO
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cO
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cO
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cO
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cO
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cO
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cO
	f = b + 152
	goto a
bn:
	if z != 3 {
		goto al
	}
	if 1073741823 < uint32(l1) {
		goto al
	}
	cN = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cN
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cN
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cN
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cN
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cN
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cN
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cN
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cN
	f = b + 152
	goto a
bo:
	if 1073741823 < uint32(l1) {
		goto bp
	}
	vV = 0
bq:
	if vV == 0 {
		goto br
	}
	nw = b + 960
	if guarded && uint64(base.I64_extend_i32_u(z)<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(z)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(z)<<1+int64(_consts[118]))) >= 1<<48 {
		panic(oob{})
	}
	Gb = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(z)<<1)+uint64(_consts[119]))))
	*(*uint16)(unsafe.Add(a, uint64(nw))) = uint16(Gb)
	*(*uint8)(unsafe.Add(a, uint64(b)+971)) = uint8(L)
	zR = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = zR
	zS = *(*int64)(unsafe.Add(a, uint64(b+976)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = zS
	zT = *(*int64)(unsafe.Add(a, uint64(b+984)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = zT
	zU = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = zU
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	zV = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = zV
	Gc = 22
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(Gc)
	zW = *(*int64)(unsafe.Add(a, uint64(nw)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zW
	zX = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = zX
	Gd = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(Gd)
	f = b + 152
	goto a
bs:
	switch z - 2 {
	case 0:
		goto bt
	case 1:
		goto am
	default:
	}
bu:
	nv = b + 960
	if guarded && uint64(base.I64_extend_i32_u(z)<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(z)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(z)<<1+int64(_consts[120]))) >= 1<<48 {
		panic(oob{})
	}
	F8 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(z)<<1)+uint64(_consts[121]))))
	*(*uint16)(unsafe.Add(a, uint64(nv))) = uint16(F8)
	*(*uint8)(unsafe.Add(a, uint64(b)+971)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(az)
	zK = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = zK
	zL = *(*int64)(unsafe.Add(a, uint64(b+976)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = zL
	zM = *(*int64)(unsafe.Add(a, uint64(b+984)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = zM
	zN = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = zN
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	zO = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = zO
	F9 = 21
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(F9)
	zP = *(*int64)(unsafe.Add(a, uint64(nv)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zP
	zQ = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = zQ
	Ga = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(Ga)
	f = b + 152
	goto a
bv:
	cK = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cK
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cK
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cK
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cK
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cK
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cK
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cK
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cK
	f = b + 152
	goto a
bw:
	if l1&12582912 == 0 {
		goto bx
	}
by:
	cJ = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cJ
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cJ
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cJ
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cJ
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cJ
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cJ
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cJ
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cJ
	f = b + 152
	goto a
bz:
	cI = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cI
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cI
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cI
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cI
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cI
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cI
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cI
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cI
	f = b + 152
	goto a
q:
	u4 = 31
	u5 = int32(uint32(l1)>>16) & u4
	if nR == 0 {
		goto bA
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+760)))
	if u5 != 31 {
		goto bB
	}
	kK = 1
	kL = kJ
	iX = int64(1) << (uint(base.I64_extend_i32_u(kJ)&3) % 64)
an:
	F4 = 0
	if !guarded && uint64(b+984)|(m.MemSize.Load()-uint64(b+984+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+984))) = uint16(F4)
	ga = 0
	*(*int64)(unsafe.Add(a, uint64(b+976))) = ga
	*(*int64)(unsafe.Add(a, uint64(b+968))) = ga
	*(*int64)(unsafe.Add(a, uint64(b+960))) = ga
	*(*int64)(unsafe.Add(a, uint64(b)+952)) = ga
	nJ = iX
	xb = kv
	xc = fb
	xd = fc
	xe = kK
	xf = u5
	xg = l1<<3&7936 | l1&u4
	xh = kL
	lm = 1
	goto ac
ao:
	uW = l1 & 4194304
	uX = 1
	switch int32(uint32(l1)>>12) & 15 {
	case 0:
		goto bC
	default:
	case 2:
		goto bD
	case 4:
		goto bE
	case 6:
		goto bF
	case 7:
		hS = uX
		goto u
	case 8:
		kD = 2
		goto I
	case 10:
		goto bG
	}
	cG = 0
	if guarded && uint64(b+272) >= m.MaxMem || !guarded && uint64(b+272)|(m.MemSize.Load()-uint64(b+272+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+272))) = cG
	if guarded && uint64(b+264) >= m.MaxMem || !guarded && uint64(b+264)|(m.MemSize.Load()-uint64(b+264+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+264))) = cG
	if guarded && uint64(b+256) >= m.MaxMem || !guarded && uint64(b+256)|(m.MemSize.Load()-uint64(b+256+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+256))) = cG
	if guarded && uint64(b+248) >= m.MaxMem || !guarded && uint64(b+248)|(m.MemSize.Load()-uint64(b+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+248))) = cG
	if guarded && uint64(b+240) >= m.MaxMem || !guarded && uint64(b+240)|(m.MemSize.Load()-uint64(b+240+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+240))) = cG
	if guarded && uint64(b+232) >= m.MaxMem || !guarded && uint64(b+232)|(m.MemSize.Load()-uint64(b+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+232))) = cG
	if guarded && uint64(b+224) >= m.MaxMem || !guarded && uint64(b+224)|(m.MemSize.Load()-uint64(b+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+224))) = cG
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = cG
	f = b + 216
	goto a
v:
	eO = 0
	*(*int64)(unsafe.Add(a, uint64(b+306))) = eO
	*(*int64)(unsafe.Add(a, uint64(b+314))) = eO
	*(*int64)(unsafe.Add(a, uint64(b+322))) = eO
	uV = 0
	*(*int32)(unsafe.Add(a, uint64(b+329))) = uV
	*(*int64)(unsafe.Add(a, uint64(b)+298)) = eO
	*(*uint8)(unsafe.Add(a, uint64(b)+297)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+296)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(b)+295)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint64(b)+294)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint64(b)+293)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint64(b)+292)) = uint8(hR)
	*(*int32)(unsafe.Add(a, uint64(b)+288)) = uV
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = eO
	FZ = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(FZ)
	*(*uint16)(unsafe.Add(a, uint64(b)+333)) = uint16(hQ)
	f = b + 280
	goto a
bH:
	cF = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cF
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cF
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cF
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cF
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cF
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cF
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cF
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cF
	f = b + 280
	goto a
bI:
	switch sO {
	case 0:
		goto bn
	default:
		goto bv
	case 3:
		goto bo
	case 5:
		goto bs
	}
bJ:
	uU = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = uU
	f9 = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = f9
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = f9
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = f9
	nz = f9
	v7 = uU
	goto ah
bK:
	if l1&1040187392 != 738197504 {
		goto bL
	}
	uQ = int32(uint32(l1) >> 30)
	if uQ == 3 {
		goto bM
	}
	f8 = 0
	if guarded && uint64(b+371) >= m.MaxMem || !guarded && uint64(b+371)|(m.MemSize.Load()-uint64(b+371+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+371))) = f8
	if !guarded && uint64(b+379)|(m.MemSize.Load()-uint64(b+379+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+379))) = f8
	if !guarded && uint64(b+387)|(m.MemSize.Load()-uint64(b+387+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+387))) = f8
	uR = 0
	if !guarded && uint64(b+395)|(m.MemSize.Load()-uint64(b+395+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+395))) = uR
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+371)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+363)) = f8
	*(*int32)(unsafe.Add(a, uint64(b)+352)) = uR
	uS = base.B2i32(1073741823 < uint32(l1))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+953)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+952)) = uint8(uS)
	kC = uQ | 2
	*(*uint8)(unsafe.Add(a, uint64(b)+888)) = uint8(kC)
	*(*uint8)(unsafe.Add(a, uint64(b)+361)) = uint8(kC)
	*(*uint8)(unsafe.Add(a, uint64(b)+360)) = uint8(uS)
	hP = 31
	FU = l1 & hP
	*(*uint8)(unsafe.Add(a, uint64(b)+357)) = uint8(FU)
	FV = int32(uint32(l1)>>23) & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+362)) = uint8(FV)
	FW = int32(uint32(l1)>>10) & hP
	*(*uint8)(unsafe.Add(a, uint64(b)+359)) = uint8(FW)
	FX = int32(uint32(l1)>>5) & hP
	*(*uint8)(unsafe.Add(a, uint64(b)+358)) = uint8(FX)
	if l1&4194304 != 0 {
		goto bN
	}
	uT = hP
bO:
	*(*uint8)(unsafe.Add(a, uint64(b)+356)) = uint8(uT)
	*(*int64)(unsafe.Add(a, uint64(b)+344)) = base.I64_extend_i32_u(l1) << 42 >> 57 << (uint(base.I64_extend_i32_u(kC)) % 64)
	FY = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+400)) = uint8(FY)
	f = b + 344
	goto a
E:
	c7 = int32(uint32(l1)>>30) & 1
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+953)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+952)) = uint8(c7)
	c8 = int32(uint32(l1)>>22) & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+888)) = uint8(c8)
	ky = 31
	dr = l1 & ky
	ds = int32(uint32(l1)>>16) & ky
	dt = int32(uint32(l1)>>5) & ky
	uH = l1 & -12710912
	if uH == 1311246336 {
		goto bP
	}
	if l1&-14644224 != 1577058304 {
		goto bQ
	}
	if l1&12582912 != 0 {
		goto bR
	}
	uK = int32(uint32(l1)>>12) & 7
	switch uK - 1 {
	case 0:
		goto bS
	case 1:
		goto bT
	case 2:
		goto bU
	case 3:
		goto bV
	case 4:
		goto bW
	case 5:
		goto bX
	case 6:
		goto bY
	default:
		du = 38
	}
l:
	eI = 0
	*(*int64)(unsafe.Add(a, uint64(b+306))) = eI
	*(*int64)(unsafe.Add(a, uint64(b+314))) = eI
	*(*int64)(unsafe.Add(a, uint64(b+322))) = eI
	uL = 0
	*(*int32)(unsafe.Add(a, uint64(b+329))) = uL
	*(*int64)(unsafe.Add(a, uint64(b)+298)) = eI
	*(*uint8)(unsafe.Add(a, uint64(b)+297)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+296)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(b)+295)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint64(b)+294)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint64(b)+293)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint64(b)+292)) = uint8(du)
	*(*int32)(unsafe.Add(a, uint64(b)+288)) = uL
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = eI
	FE = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(FE)
	if uint32(uK) < 4 {
		goto bZ
	}
	eJ = 1052416
b0:
	if guarded && uint64(eJ) >= m.MaxMem || !guarded && uint64(eJ)|(m.MemSize.Load()-uint64(eJ+2)) >= 1<<48 {
		panic(oob{})
	}
	FF = int32(*(*uint16)(unsafe.Add(a, uint64(eJ))))
	*(*uint16)(unsafe.Add(a, uint64(b)+333)) = uint16(FF)
	f = b + 280
	goto a
b1:
	uG = l1 & 8388608
	if uG == 0 {
		goto b2
	}
	if l1&2097152 == 0 {
		goto ao
	}
b3:
	ct = 0
	if guarded && uint64(b+272) >= m.MaxMem || !guarded && uint64(b+272)|(m.MemSize.Load()-uint64(b+272+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+272))) = ct
	if guarded && uint64(b+264) >= m.MaxMem || !guarded && uint64(b+264)|(m.MemSize.Load()-uint64(b+264+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+264))) = ct
	if guarded && uint64(b+256) >= m.MaxMem || !guarded && uint64(b+256)|(m.MemSize.Load()-uint64(b+256+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+256))) = ct
	if guarded && uint64(b+248) >= m.MaxMem || !guarded && uint64(b+248)|(m.MemSize.Load()-uint64(b+248+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+248))) = ct
	if guarded && uint64(b+240) >= m.MaxMem || !guarded && uint64(b+240)|(m.MemSize.Load()-uint64(b+240+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+240))) = ct
	if guarded && uint64(b+232) >= m.MaxMem || !guarded && uint64(b+232)|(m.MemSize.Load()-uint64(b+232+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+232))) = ct
	if guarded && uint64(b+224) >= m.MaxMem || !guarded && uint64(b+224)|(m.MemSize.Load()-uint64(b+224+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+224))) = ct
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+224)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = ct
	f = b + 216
	goto a
ap:
	if l1&2105344 != 0 {
		goto b4
	}
	kv = base.B2i32(1073741823 < uint32(l1))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+825)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+824)) = uint8(kv)
	if l1&4194304 != 0 {
		goto b5
	}
	fa = 28
b6:
	kw = int32(uint32(l1) >> 10)
	uu = 3
	kx = kw & uu
	hO = l1 & 4096
	switch int32(uint32(l1)>>14)&uu - 1 {
	case 0:
		goto b7
	case 1:
		goto b8
	case 2:
		goto b9
	default:
	}
	uv = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(uv)
	if hO != 0 {
		goto ca
	}
	uw = uv
cb:
	if 1073741823 < uint32(l1) {
		goto cc
	}
	ux = 0
cd:
	fb = fa
	fc = uw | ux | kx
	goto q
a7:
	if l1&-1107296256 != 201326592 {
		goto bK
	}
	if l1&16777216 == 0 {
		goto b1
	}
	nR = l1 & 8388608
	if nR != 0 {
		goto ap
	}
	if l1&2031616 == 0 {
		goto ap
	}
	nS = 0
	if guarded && uint64(b+984) >= m.MaxMem || !guarded && uint64(b+984)|(m.MemSize.Load()-uint64(b+984+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+984))) = uint16(nS)
	fp = 0
	if guarded && uint64(b+976) >= m.MaxMem || !guarded && uint64(b+976)|(m.MemSize.Load()-uint64(b+976+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+976))) = fp
	if guarded && uint64(b+968) >= m.MaxMem || !guarded && uint64(b+968)|(m.MemSize.Load()-uint64(b+968+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+968))) = fp
	if guarded && uint64(b+960) >= m.MaxMem || !guarded && uint64(b+960)|(m.MemSize.Load()-uint64(b+960+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+960))) = fp
	e0 = fp
	fo = nS
	goto o
n:
	dz = 0
	if guarded && uint64(b+978) >= m.MaxMem || !guarded && uint64(b+978)|(m.MemSize.Load()-uint64(b+978+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+978))) = dz
	if !guarded && uint64(b+986)|(m.MemSize.Load()-uint64(b+986+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+986))) = dz
	if !guarded && uint64(b+994)|(m.MemSize.Load()-uint64(b+994+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+994))) = dz
	if !guarded && uint64(b+999)|(m.MemSize.Load()-uint64(b+999+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+999))) = dz
	az = base.B2i32(1073741823 < uint32(l1))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+825)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+824)) = uint8(az)
	su = int32(uint32(l1) >> 22)
	hw = su & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(hw)
	*(*int64)(unsafe.Add(a, uint64(b)+970)) = dz
	sv = int32(uint32(l1) >> 16)
	jU = 31
	e8 = sv & jU
	*(*uint8)(unsafe.Add(a, uint64(b)+967)) = uint8(e8)
	sw = int32(uint32(l1) >> 5)
	EJ = sw & jU
	*(*uint8)(unsafe.Add(a, uint64(b)+966)) = uint8(EJ)
	EK = l1 & jU
	*(*uint8)(unsafe.Add(a, uint64(b)+965)) = uint8(EK)
	EL = 13
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(EL)
	*(*int32)(unsafe.Add(a, uint64(b)+960)) = 0
	*(*int64)(unsafe.Add(a, uint64(b)+952)) = dz
	*(*uint8)(unsafe.Add(a, uint64(b)+968)) = uint8(az)
	*(*uint8)(unsafe.Add(a, uint64(b)+969)) = uint8(hw)
	if i0 != 0 {
		goto ce
	}
	if l1&266372096 != 234882048 {
		goto cf
	}
	if l1&983040 == 0 {
		goto bm
	}
	sO = int32(uint32(l1)>>11) & 15
	sP = 1
	z = base.I32_ctz(e8)
	sQ = sP << (uint(z) % 32)
	L = int32(uint32(e8) >> (uint(z+sP) % 32))
	if l1&536870912 == 0 {
		goto bI
	}
	if az == 0 {
		goto cg
	}
	lR = b + 976
	jV = 4
	U = int32(int64(int32(uint32(sO)>>(uint(z)%32))<<(uint(z)%32)) + int64(int32(16)))
	ae = int32(int64(sQ) + int64(int32(15)))
	if int32(uint32(jV)>>(uint(z)%32)) != L {
		goto ch
	}
	sR = U + ae&jV
ci:
	*(*uint8)(unsafe.Add(a, uint64(lR))) = uint8(sR)
	lS = b + 984
	jW = 12
	if int32(uint32(jW)>>(uint(z)%32)) != L {
		goto cj
	}
	sS = U + ae&jW
ck:
	*(*uint8)(unsafe.Add(a, uint64(lS))) = uint8(sS)
	yM = *(*int64)(unsafe.Add(a, uint64(b+960)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = yM
	yN = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = yN
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	yO = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = yO
	if L != 0 {
		goto cl
	}
	sT = U
cm:
	*(*uint8)(unsafe.Add(a, uint64(b)+972)) = uint8(sT)
	jX = 3
	if int32(uint32(jX)>>(uint(z)%32)) != L {
		goto cn
	}
	sU = U + ae&jX
co:
	*(*uint8)(unsafe.Add(a, uint64(b)+975)) = uint8(sU)
	hx = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(hx)
	if int32(uint32(hx)>>(uint(z)%32)) != L {
		goto cp
	}
	sV = U + ae&hx
cq:
	*(*uint8)(unsafe.Add(a, uint64(b)+974)) = uint8(sV)
	jY = 1
	if int32(uint32(jY)>>(uint(z)%32)) != L {
		goto cr
	}
	sW = U + ae&jY
cs:
	*(*uint8)(unsafe.Add(a, uint64(b)+973)) = uint8(sW)
	yP = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = yP
	jZ = 11
	if int32(uint32(jZ)>>(uint(z)%32)) != L {
		goto ct
	}
	sX = U + ae&jZ
cu:
	*(*uint8)(unsafe.Add(a, uint64(b)+983)) = uint8(sX)
	j0 = 10
	if int32(uint32(j0)>>(uint(z)%32)) != L {
		goto cv
	}
	sY = U + ae&j0
cw:
	*(*uint8)(unsafe.Add(a, uint64(b)+982)) = uint8(sY)
	j1 = 9
	if int32(uint32(j1)>>(uint(z)%32)) != L {
		goto cx
	}
	sZ = U + ae&j1
cy:
	*(*uint8)(unsafe.Add(a, uint64(b)+981)) = uint8(sZ)
	j2 = 8
	if int32(uint32(j2)>>(uint(z)%32)) != L {
		goto cz
	}
	s0 = U + ae&j2
cA:
	*(*uint8)(unsafe.Add(a, uint64(b)+980)) = uint8(s0)
	j3 = 7
	if int32(uint32(j3)>>(uint(z)%32)) != L {
		goto cB
	}
	s1 = U + ae&j3
cC:
	*(*uint8)(unsafe.Add(a, uint64(b)+979)) = uint8(s1)
	j4 = 6
	if int32(uint32(j4)>>(uint(z)%32)) != L {
		goto cD
	}
	s2 = U + ae&j4
cE:
	*(*uint8)(unsafe.Add(a, uint64(b)+978)) = uint8(s2)
	j5 = 5
	if int32(uint32(j5)>>(uint(z)%32)) != L {
		goto cF
	}
	s3 = U + ae&j5
cG:
	*(*uint8)(unsafe.Add(a, uint64(b)+977)) = uint8(s3)
	yQ = *(*int64)(unsafe.Add(a, uint64(lR)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = yQ
	j6 = 15
	if int32(uint32(j6)>>(uint(z)%32)) != L {
		goto cH
	}
	s4 = U + ae&j6
cI:
	*(*uint8)(unsafe.Add(a, uint64(b)+987)) = uint8(s4)
	j7 = 14
	if int32(uint32(j7)>>(uint(z)%32)) != L {
		goto cJ
	}
	s5 = U + ae&j7
cK:
	*(*uint8)(unsafe.Add(a, uint64(b)+986)) = uint8(s5)
	j8 = 13
	if int32(uint32(j8)>>(uint(z)%32)) != L {
		goto cL
	}
	s6 = U + ae&j8
cM:
	*(*uint8)(unsafe.Add(a, uint64(b)+985)) = uint8(s6)
	yR = *(*int64)(unsafe.Add(a, uint64(lS)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = yR
	yS = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = yS
	EQ = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(EQ)
	f = b + 152
	goto a
ab:
	if i0 != 0 {
		goto cN
	}
	if l1&253756416 == 236979200 {
		goto be
	}
	p9 = l1 & 255724544
	if p9 != 236980224 {
		goto cO
	}
	dy = 0
	if guarded && uint64(b+978) >= m.MaxMem || !guarded && uint64(b+978)|(m.MemSize.Load()-uint64(b+978+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+978))) = dy
	if !guarded && uint64(b+986)|(m.MemSize.Load()-uint64(b+986+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+986))) = dy
	if !guarded && uint64(b+994)|(m.MemSize.Load()-uint64(b+994+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+994))) = dy
	if !guarded && uint64(b+999)|(m.MemSize.Load()-uint64(b+999+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+999))) = dy
	e5 = base.B2i32(1073741823 < uint32(l1))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+761)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(e5)
	h = int32(uint32(l1)>>22) & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+696)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint64(b)+970)) = dy
	gV = 31
	gW = int32(uint32(l1)>>16) & gV
	*(*uint8)(unsafe.Add(a, uint64(b)+967)) = uint8(gW)
	gX = int32(uint32(l1)>>5) & gV
	*(*uint8)(unsafe.Add(a, uint64(b)+966)) = uint8(gX)
	gY = l1 & gV
	*(*uint8)(unsafe.Add(a, uint64(b)+965)) = uint8(gY)
	Dn = 6
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(Dn)
	*(*int32)(unsafe.Add(a, uint64(b)+960)) = 0
	*(*int64)(unsafe.Add(a, uint64(b)+952)) = dy
	*(*uint8)(unsafe.Add(a, uint64(b)+968)) = uint8(e5)
	*(*uint8)(unsafe.Add(a, uint64(b)+969)) = uint8(h)
	O = l1 & 536870912
	gZ = int32(uint32(l1)>>12) & gV
	switch gZ {
	case 0:
		goto cP
	case 1:
		goto cQ
	case 2, 6:
		goto cR
	default:
	case 4:
		goto cS
	case 5:
		goto cT
	case 8, 9, 10, 11:
		goto cU
	case 18:
		goto cV
	case 19:
		goto cW
	case 22, 23:
		goto cX
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+888)) = uint8(e5)
	ax = l1 & 4194304
	if ax == 0 {
		goto aq
	}
	if 1073741823 < uint32(l1) {
		goto aq
	}
	qt = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = qt
	fJ = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fJ
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fJ
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fJ
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = fJ
	v6 = qt
	goto ai
ar:
	if guarded && uint64(b+440) >= m.MaxMem || !guarded && uint64(b+440)|(m.MemSize.Load()-uint64(b+440+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+440))) = 0
	fw = 0
	if guarded && uint64(b+432) >= m.MaxMem || !guarded && uint64(b+432)|(m.MemSize.Load()-uint64(b+432+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+432))) = fw
	if guarded && uint64(b+424) >= m.MaxMem || !guarded && uint64(b+424)|(m.MemSize.Load()-uint64(b+424+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+424))) = fw
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = fw
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+416)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = fw
	goto ab
a9:
	if l1&255724544 == 236980224 {
		goto cY
	}
	if l1&253758464 == 236978176 {
		goto cZ
	}
	if l1&260047872 == 251659264 {
		goto c0
	}
	if l1&251659264 != 251658240 {
		goto ar
	}
	s = b + 952
	yc = m.G0
	ah = yc - 32
	m.G0 = ah
	dj = int32(uint32(l1)>>22) & 3
	if guarded && uint64(ah) >= m.MaxMem || !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ah)+23)) = uint8(dj)
	gF = 1
	jf = int32(uint32(l1)>>30) & gF
	if !guarded && uint64(ah)|(m.MemSize.Load()-uint64(ah+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ah)+24)) = uint8(jf)
	*(*uint8)(unsafe.Add(a, uint64(ah)+16)) = uint8(jf)
	if l1&536870912 != 0 {
		goto c1
	}
	jg = 81
	oB = int32(uint32(l1)>>12) & 15
	switch oB - 3 {
	case 0:
		goto c2
	default:
	case 4:
		goto c3
	case 8:
		gG = gF
		gH = 0
		gI = jg
		goto w
	case 9, 10:
		goto c4
	}
	bw = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = bw
	if !guarded && uint64(b+1008)|(m.MemSize.Load()-uint64(b+1008+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1008))) = bw
	*(*int64)(unsafe.Add(a, uint64(b+1000))) = bw
	*(*int64)(unsafe.Add(a, uint64(b+992))) = bw
	*(*int64)(unsafe.Add(a, uint64(b+984))) = bw
	*(*int64)(unsafe.Add(a, uint64(b+976))) = bw
	*(*int64)(unsafe.Add(a, uint64(b+968))) = bw
	*(*int64)(unsafe.Add(a, uint64(b+960))) = bw
J:
	m.G0 = ah + 32
	if guarded && uint64(b+979) >= m.MaxMem || !guarded && uint64(b+979)|(m.MemSize.Load()-uint64(b+979+8)) >= 1<<48 {
		panic(oob{})
	}
	yd = *(*int64)(unsafe.Add(a, uint64(b+979)))
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = yd
	if !guarded && uint64(b+987)|(m.MemSize.Load()-uint64(b+987+8)) >= 1<<48 {
		panic(oob{})
	}
	ye = *(*int64)(unsafe.Add(a, uint64(b+987)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = ye
	if !guarded && uint64(b+995)|(m.MemSize.Load()-uint64(b+995+8)) >= 1<<48 {
		panic(oob{})
	}
	yf = *(*int64)(unsafe.Add(a, uint64(b+995)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = yf
	if !guarded && uint64(b+1003)|(m.MemSize.Load()-uint64(b+1003+4)) >= 1<<48 {
		panic(oob{})
	}
	Cl = *(*int32)(unsafe.Add(a, uint64(b+1003)))
	*(*int32)(unsafe.Add(a, uint64(b+440))) = Cl
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+979)) >= 1<<48 {
		panic(oob{})
	}
	yg = *(*int64)(unsafe.Add(a, uint64(b)+971))
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = yg
	Cm = int32(*(*uint8)(unsafe.Add(a, uint64(b)+970)))
	Cn = int32(*(*uint8)(unsafe.Add(a, uint64(b)+969)))
	Co = int32(*(*uint8)(unsafe.Add(a, uint64(b)+968)))
	Cp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+967)))
	Cq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+966)))
	Cr = int32(*(*uint8)(unsafe.Add(a, uint64(b)+965)))
	Cs = int32(*(*uint8)(unsafe.Add(a, uint64(b)+964)))
	Ct = int32(*(*uint16)(unsafe.Add(a, uint64(b)+962)))
	Cu = int32(*(*uint16)(unsafe.Add(a, uint64(b)+960)))
	yh = *(*int64)(unsafe.Add(a, uint64(b)+952))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1009)) >= 1<<48 {
		panic(oob{})
	}
	Cv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1008)))
	Cw = int32(*(*uint8)(unsafe.Add(a, uint64(b)+1007)))
	aJ = yh
	aL = Cv
	aM = Cm
	aN = Cn
	aO = Cs
	aP = Cp
	aQ = Cu
	aR = Cr
	aS = Cq
	aT = Ct
	aU = Co
	aV = Cw
	goto g
c5:
	if l1&1597901824 == 1579157504 {
		goto c6
	}
	if l1&1595935744 == 1579155456 {
		goto c7
	}
	if l1&1602225152 == 1593836544 {
		goto c8
	}
	if l1&1593836544 != 1593835520 {
		goto ar
	}
	r = b + 696
	gr = 1
	xW = m.G0
	aa = xW - 32
	m.G0 = aa
	bd = int32(uint32(l1)>>22) & 3
	if guarded && uint64(aa) >= m.MaxMem || !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+24)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa)+23)) = uint8(bd)
	i9 = int32(uint32(l1)>>30) & gr
	if !guarded && uint64(aa)|(m.MemSize.Load()-uint64(aa+25)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aa)+24)) = uint8(i9)
	*(*uint8)(unsafe.Add(a, uint64(aa)+16)) = uint8(i9)
	if l1&536870912 != 0 {
		goto c9
	}
	ja = 81
	oa = int32(uint32(l1)>>12) & 15
	switch oa - 3 {
	case 0:
		goto da
	default:
	case 4:
		goto db
	case 8:
		gs = gr
		gt = 0
		gu = ja
		goto x
	case 9, 10:
		goto dc
	}
	bt = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r))) = bt
	if !guarded && uint64(b+752)|(m.MemSize.Load()-uint64(b+752+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+752))) = bt
	*(*int64)(unsafe.Add(a, uint64(b+744))) = bt
	*(*int64)(unsafe.Add(a, uint64(b+736))) = bt
	*(*int64)(unsafe.Add(a, uint64(b+728))) = bt
	*(*int64)(unsafe.Add(a, uint64(b+720))) = bt
	*(*int64)(unsafe.Add(a, uint64(b+712))) = bt
	*(*int64)(unsafe.Add(a, uint64(b+704))) = bt
K:
	m.G0 = aa + 32
	if guarded && uint64(b+723) >= m.MaxMem || !guarded && uint64(b+723)|(m.MemSize.Load()-uint64(b+723+8)) >= 1<<48 {
		panic(oob{})
	}
	xX = *(*int64)(unsafe.Add(a, uint64(b+723)))
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = xX
	if !guarded && uint64(b+731)|(m.MemSize.Load()-uint64(b+731+8)) >= 1<<48 {
		panic(oob{})
	}
	xY = *(*int64)(unsafe.Add(a, uint64(b+731)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = xY
	if !guarded && uint64(b+739)|(m.MemSize.Load()-uint64(b+739+8)) >= 1<<48 {
		panic(oob{})
	}
	xZ = *(*int64)(unsafe.Add(a, uint64(b+739)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = xZ
	if !guarded && uint64(b+747)|(m.MemSize.Load()-uint64(b+747+4)) >= 1<<48 {
		panic(oob{})
	}
	BG = *(*int32)(unsafe.Add(a, uint64(b+747)))
	*(*int32)(unsafe.Add(a, uint64(b+440))) = BG
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+723)) >= 1<<48 {
		panic(oob{})
	}
	x0 = *(*int64)(unsafe.Add(a, uint64(b)+715))
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = x0
	BH = int32(*(*uint8)(unsafe.Add(a, uint64(b)+714)))
	BI = int32(*(*uint8)(unsafe.Add(a, uint64(b)+713)))
	BJ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+712)))
	BK = int32(*(*uint8)(unsafe.Add(a, uint64(b)+711)))
	BL = int32(*(*uint8)(unsafe.Add(a, uint64(b)+710)))
	BM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+709)))
	BN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+708)))
	BO = int32(*(*uint16)(unsafe.Add(a, uint64(b)+706)))
	BP = int32(*(*uint16)(unsafe.Add(a, uint64(b)+704)))
	x1 = *(*int64)(unsafe.Add(a, uint64(b)+696))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+753)) >= 1<<48 {
		panic(oob{})
	}
	BQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+752)))
	BR = int32(*(*uint8)(unsafe.Add(a, uint64(b)+751)))
	aJ = x1
	aL = BQ
	aM = BH
	aN = BI
	aO = BN
	aP = BK
	aQ = BP
	aR = BM
	aS = BL
	aT = BO
	aU = BJ
	aV = BR
	goto g
a8:
	if l1&1608549376 == 1577059328 {
		goto n
	}
	if l1&1595933696 != 1579156480 {
		goto c5
	}
	ap = b + 504
	nT = 1
	xk = m.G0
	v = xk - 80
	m.G0 = v
	e1 = int32(uint32(l1)>>22) & 3
	if guarded && uint64(v) >= m.MaxMem || !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v)+7)) = uint8(e1)
	AE = int32(uint32(l1)>>30) & nT
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v)+8)) = uint8(AE)
	i1 = l1 & 536870912
	switch int32(uint32(l1)>>11)&31 - nT {
	case 0:
		goto dd
	default:
	case 4:
		goto de
	case 21:
		goto df
	}
	bo = 0
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap))) = bo
	if !guarded && uint64(b+560)|(m.MemSize.Load()-uint64(b+560+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+560))) = bo
	*(*int64)(unsafe.Add(a, uint64(b+552))) = bo
	*(*int64)(unsafe.Add(a, uint64(b+544))) = bo
	*(*int64)(unsafe.Add(a, uint64(b+536))) = bo
	*(*int64)(unsafe.Add(a, uint64(b+528))) = bo
	*(*int64)(unsafe.Add(a, uint64(b+520))) = bo
	*(*int64)(unsafe.Add(a, uint64(b+512))) = bo
as:
	m.G0 = v + 80
	if guarded && uint64(b+531) >= m.MaxMem || !guarded && uint64(b+531)|(m.MemSize.Load()-uint64(b+531+8)) >= 1<<48 {
		panic(oob{})
	}
	xt = *(*int64)(unsafe.Add(a, uint64(b+531)))
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = xt
	if !guarded && uint64(b+539)|(m.MemSize.Load()-uint64(b+539+8)) >= 1<<48 {
		panic(oob{})
	}
	xu = *(*int64)(unsafe.Add(a, uint64(b+539)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = xu
	if !guarded && uint64(b+547)|(m.MemSize.Load()-uint64(b+547+8)) >= 1<<48 {
		panic(oob{})
	}
	xv = *(*int64)(unsafe.Add(a, uint64(b+547)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = xv
	if !guarded && uint64(b+555)|(m.MemSize.Load()-uint64(b+555+4)) >= 1<<48 {
		panic(oob{})
	}
	AJ = *(*int32)(unsafe.Add(a, uint64(b+555)))
	*(*int32)(unsafe.Add(a, uint64(b+440))) = AJ
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+531)) >= 1<<48 {
		panic(oob{})
	}
	xw = *(*int64)(unsafe.Add(a, uint64(b)+523))
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = xw
	AK = int32(*(*uint8)(unsafe.Add(a, uint64(b)+522)))
	AL = int32(*(*uint8)(unsafe.Add(a, uint64(b)+521)))
	AM = int32(*(*uint8)(unsafe.Add(a, uint64(b)+520)))
	AN = int32(*(*uint8)(unsafe.Add(a, uint64(b)+519)))
	AO = int32(*(*uint8)(unsafe.Add(a, uint64(b)+518)))
	AP = int32(*(*uint8)(unsafe.Add(a, uint64(b)+517)))
	AQ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+516)))
	AR = int32(*(*uint16)(unsafe.Add(a, uint64(b)+514)))
	AS = int32(*(*uint16)(unsafe.Add(a, uint64(b)+512)))
	xx = *(*int64)(unsafe.Add(a, uint64(b)+504))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+561)) >= 1<<48 {
		panic(oob{})
	}
	AT = int32(*(*uint8)(unsafe.Add(a, uint64(b)+560)))
	AU = int32(*(*uint8)(unsafe.Add(a, uint64(b)+559)))
	aJ = xx
	aL = AT
	aM = AK
	aN = AL
	aO = AQ
	aP = AN
	aQ = AS
	aR = AP
	aS = AO
	aT = AR
	aU = AM
	aV = AU
	goto g
at:
	nY = 0
	*(*uint8)(unsafe.Add(a, uint64(v))) = uint8(nY)
	h6 = -1
	if e1 == 3 {
		goto dg
	}
	ln = h6<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(e1)%32)))%64) ^ h6
dh:
	fq = 0
	if !guarded && uint64(v+43)|(m.MemSize.Load()-uint64(v+43+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+43))) = fq
	if !guarded && uint64(v+51)|(m.MemSize.Load()-uint64(v+51+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+51))) = fq
	if !guarded && uint64(v+59)|(m.MemSize.Load()-uint64(v+59+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(v+59))) = fq
	nZ = 0
	if !guarded && uint64(v+67)|(m.MemSize.Load()-uint64(v+67+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(v+67))) = nZ
	*(*int64)(unsafe.Add(a, uint64(v)+35)) = fq
	*(*uint8)(unsafe.Add(a, uint64(v)+34)) = uint8(nW)
	*(*uint8)(unsafe.Add(a, uint64(v)+33)) = uint8(e1)
	*(*uint8)(unsafe.Add(a, uint64(v)+32)) = uint8(nY)
	i2 = 31
	AF = int32(uint32(l1)>>16) & i2
	*(*uint8)(unsafe.Add(a, uint64(v)+31)) = uint8(AF)
	AG = int32(uint32(l1)>>5) & i2
	*(*uint8)(unsafe.Add(a, uint64(v)+30)) = uint8(AG)
	AH = l1 & i2
	*(*uint8)(unsafe.Add(a, uint64(v)+29)) = uint8(AH)
	*(*uint8)(unsafe.Add(a, uint64(v)+28)) = uint8(nX)
	*(*int32)(unsafe.Add(a, uint64(v)+24)) = nZ
	*(*int64)(unsafe.Add(a, uint64(v)+16)) = ln
	AI = 1
	if !guarded && uint64(v)|(m.MemSize.Load()-uint64(v+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(v)+72)) = uint8(AI)
	xl = *(*int64)(unsafe.Add(a, uint64(v+16)))
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap))) = xl
	if !guarded && uint64(v+72)|(m.MemSize.Load()-uint64(v+72+8)) >= 1<<48 {
		panic(oob{})
	}
	xm = *(*int64)(unsafe.Add(a, uint64(v+72)))
	if !guarded && uint64(b+560)|(m.MemSize.Load()-uint64(b+560+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+560))) = xm
	xn = *(*int64)(unsafe.Add(a, uint64(v+64)))
	*(*int64)(unsafe.Add(a, uint64(b+552))) = xn
	xo = *(*int64)(unsafe.Add(a, uint64(v+56)))
	*(*int64)(unsafe.Add(a, uint64(b+544))) = xo
	xp = *(*int64)(unsafe.Add(a, uint64(v+48)))
	*(*int64)(unsafe.Add(a, uint64(b+536))) = xp
	xq = *(*int64)(unsafe.Add(a, uint64(v+40)))
	*(*int64)(unsafe.Add(a, uint64(b+528))) = xq
	xr = *(*int64)(unsafe.Add(a, uint64(v+32)))
	*(*int64)(unsafe.Add(a, uint64(b+520))) = xr
	xs = *(*int64)(unsafe.Add(a, uint64(v+24)))
	*(*int64)(unsafe.Add(a, uint64(b+512))) = xs
	goto as
au:
	nW = nV
	nX = 76
	goto at
df:
	nU = 30
	if (e1<<(uint(nU)%32)+1073741824)>>(uint(nU)%32) < 0 {
		goto di
	}
	bp = 0
	if guarded && uint64(ap) >= m.MaxMem || !guarded && uint64(ap)|(m.MemSize.Load()-uint64(ap+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(ap))) = bp
	if !guarded && uint64(b+560)|(m.MemSize.Load()-uint64(b+560+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+560))) = bp
	*(*int64)(unsafe.Add(a, uint64(b+552))) = bp
	*(*int64)(unsafe.Add(a, uint64(b+544))) = bp
	*(*int64)(unsafe.Add(a, uint64(b+536))) = bp
	*(*int64)(unsafe.Add(a, uint64(b+528))) = bp
	*(*int64)(unsafe.Add(a, uint64(b+520))) = bp
	*(*int64)(unsafe.Add(a, uint64(b+512))) = bp
	goto as
de:
	nV = int32(uint32(i1)>>29) | 2
	goto au
dd:
	nV = int32(uint32(i1) >> 29)
	goto au
di:
	nW = int32(uint32(i1) >> 29)
	nX = 77
	goto at
dg:
	ln = h6
	goto dh
av:
	if gh != 3 {
		goto dj
	}
	if i3 == 0 {
		ag = 1051832
		goto dk
	}
dj:
	fr = 0
	if !guarded && uint64(x+43)|(m.MemSize.Load()-uint64(x+43+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+43))) = fr
	if !guarded && uint64(x+51)|(m.MemSize.Load()-uint64(x+51+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+51))) = fr
	if !guarded && uint64(x+59)|(m.MemSize.Load()-uint64(x+59+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(x+59))) = fr
	n5 = 0
	if !guarded && uint64(x+67)|(m.MemSize.Load()-uint64(x+67+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(x+67))) = n5
	*(*int64)(unsafe.Add(a, uint64(x)+35)) = fr
	*(*uint8)(unsafe.Add(a, uint64(x)+34)) = uint8(n3)
	*(*uint8)(unsafe.Add(a, uint64(x)+33)) = uint8(gh)
	*(*uint8)(unsafe.Add(a, uint64(x)+32)) = uint8(i3)
	i5 = 31
	AV = int32(uint32(l1)>>16) & i5
	*(*uint8)(unsafe.Add(a, uint64(x)+31)) = uint8(AV)
	AW = int32(uint32(l1)>>5) & i5
	*(*uint8)(unsafe.Add(a, uint64(x)+30)) = uint8(AW)
	AX = l1 & i5
	*(*uint8)(unsafe.Add(a, uint64(x)+29)) = uint8(AX)
	*(*uint8)(unsafe.Add(a, uint64(x)+28)) = uint8(n4)
	*(*int32)(unsafe.Add(a, uint64(x)+24)) = n5
	*(*int64)(unsafe.Add(a, uint64(x)+16)) = -1
	AY = 1
	if !guarded && uint64(x)|(m.MemSize.Load()-uint64(x+73)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(x)+72)) = uint8(AY)
	ag = x + 16
dk:
	if guarded && uint64(ag) >= m.MaxMem || !guarded && uint64(ag)|(m.MemSize.Load()-uint64(ag+8)) >= 1<<48 {
		panic(oob{})
	}
	xz = *(*int64)(unsafe.Add(a, uint64(ag)))
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq))) = xz
	if !guarded && uint64(ag+56)|(m.MemSize.Load()-uint64(ag+56+8)) >= 1<<48 {
		panic(oob{})
	}
	xA = *(*int64)(unsafe.Add(a, uint64(ag+56)))
	if !guarded && uint64(b+816)|(m.MemSize.Load()-uint64(b+816+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+816))) = xA
	xB = *(*int64)(unsafe.Add(a, uint64(ag+48)))
	*(*int64)(unsafe.Add(a, uint64(b+808))) = xB
	xC = *(*int64)(unsafe.Add(a, uint64(ag+40)))
	*(*int64)(unsafe.Add(a, uint64(b+800))) = xC
	xD = *(*int64)(unsafe.Add(a, uint64(ag+32)))
	*(*int64)(unsafe.Add(a, uint64(b+792))) = xD
	xE = *(*int64)(unsafe.Add(a, uint64(ag+24)))
	*(*int64)(unsafe.Add(a, uint64(b+784))) = xE
	xF = *(*int64)(unsafe.Add(a, uint64(ag+16)))
	*(*int64)(unsafe.Add(a, uint64(b+776))) = xF
	xG = *(*int64)(unsafe.Add(a, uint64(ag+8)))
	*(*int64)(unsafe.Add(a, uint64(b+768))) = xG
	goto aa
aw:
	n3 = n2
	n4 = 76
	goto av
bc:
	n1 = 30
	if (gh<<(uint(n1)%32)+1073741824)>>(uint(n1)%32) < 0 {
		goto dl
	}
	br = 0
	if guarded && uint64(aq) >= m.MaxMem || !guarded && uint64(aq)|(m.MemSize.Load()-uint64(aq+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(aq))) = br
	if !guarded && uint64(b+816)|(m.MemSize.Load()-uint64(b+816+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+816))) = br
	*(*int64)(unsafe.Add(a, uint64(b+808))) = br
	*(*int64)(unsafe.Add(a, uint64(b+800))) = br
	*(*int64)(unsafe.Add(a, uint64(b+792))) = br
	*(*int64)(unsafe.Add(a, uint64(b+784))) = br
	*(*int64)(unsafe.Add(a, uint64(b+776))) = br
	*(*int64)(unsafe.Add(a, uint64(b+768))) = br
	goto aa
bb:
	n2 = int32(uint32(i4)>>29) | 2
	goto aw
ba:
	n2 = int32(uint32(i4) >> 29)
	goto aw
dl:
	n3 = int32(uint32(i4) >> 29)
	n4 = 77
	goto av
c6:
	m.StepsLeft = d - 1
	Fn18141(m, b+568, l1, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b+595) >= m.MaxMem || !guarded && uint64(b+595)|(m.MemSize.Load()-uint64(b+595+8)) >= 1<<48 {
		panic(oob{})
	}
	xM = *(*int64)(unsafe.Add(a, uint64(b+595)))
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = xM
	if !guarded && uint64(b+603)|(m.MemSize.Load()-uint64(b+603+8)) >= 1<<48 {
		panic(oob{})
	}
	xN = *(*int64)(unsafe.Add(a, uint64(b+603)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = xN
	if !guarded && uint64(b+611)|(m.MemSize.Load()-uint64(b+611+8)) >= 1<<48 {
		panic(oob{})
	}
	xO = *(*int64)(unsafe.Add(a, uint64(b+611)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = xO
	if !guarded && uint64(b+619)|(m.MemSize.Load()-uint64(b+619+4)) >= 1<<48 {
		panic(oob{})
	}
	Bb = *(*int32)(unsafe.Add(a, uint64(b+619)))
	*(*int32)(unsafe.Add(a, uint64(b+440))) = Bb
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+595)) >= 1<<48 {
		panic(oob{})
	}
	xP = *(*int64)(unsafe.Add(a, uint64(b)+587))
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = xP
	Bc = int32(*(*uint8)(unsafe.Add(a, uint64(b)+586)))
	Bd = int32(*(*uint8)(unsafe.Add(a, uint64(b)+585)))
	Be = int32(*(*uint8)(unsafe.Add(a, uint64(b)+584)))
	Bf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+583)))
	Bg = int32(*(*uint8)(unsafe.Add(a, uint64(b)+582)))
	Bh = int32(*(*uint8)(unsafe.Add(a, uint64(b)+581)))
	Bi = int32(*(*uint8)(unsafe.Add(a, uint64(b)+580)))
	Bj = int32(*(*uint16)(unsafe.Add(a, uint64(b)+578)))
	Bk = int32(*(*uint16)(unsafe.Add(a, uint64(b)+576)))
	xQ = *(*int64)(unsafe.Add(a, uint64(b)+568))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+625)) >= 1<<48 {
		panic(oob{})
	}
	Bl = int32(*(*uint8)(unsafe.Add(a, uint64(b)+624)))
	Bm = int32(*(*uint8)(unsafe.Add(a, uint64(b)+623)))
	aJ = xQ
	aL = Bl
	aM = Bc
	aN = Bd
	aO = Bi
	aP = Bf
	aQ = Bk
	aR = Bh
	aS = Bg
	aT = Bj
	aU = Be
	aV = Bm
	goto g
c7:
	n6 = int32(uint32(l1) >> 22)
	gi = n6 & 3
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1033)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1032)) = uint8(gi)
	h7 = 0
	if l1&536870912 != 0 {
		fs = h7
		gj = i
		gk = i
		gl = i
		gm = i
		gn = i
		gp = i
		gq = i
		goto L
	}
	n7 = 30
	if 0 <= (n6<<(uint(n7)%32)+1073741824)>>(uint(n7)%32) {
		fs = h7
		gj = i
		gk = i
		gl = i
		gm = i
		gn = i
		gp = i
		gq = i
		goto L
	}
	switch int32(uint32(l1)>>12)&15 - 9 {
	case 0:
		goto dm
	default:
		fs = h7
		gj = i
		gk = i
		gl = i
		gm = i
		gn = i
		gp = i
		gq = i
	case 2:
		goto dn
	case 4:
		i6 = 0
		goto M
	}
L:
	i8 = 0
	*(*int32)(unsafe.Add(a, uint64(b+440))) = i8
	ft = 0
	*(*int64)(unsafe.Add(a, uint64(b+432))) = ft
	*(*int64)(unsafe.Add(a, uint64(b+424))) = ft
	*(*int64)(unsafe.Add(a, uint64(b+416))) = ft
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = ft
	aJ = fs
	aL = gj
	aM = gk
	aN = gl
	aO = gm
	aP = gn
	aQ = i
	aR = gp
	aS = gq
	aT = i8
	aU = i
	aV = i8
	goto g
M:
	i7 = 31
	n8 = 16
	Bn = 0
	*(*uint8)(unsafe.Add(a, uint64(b)+1024)) = uint8(Bn)
	n9 = 1
	h8 = -1
	if uint32(n9) < uint32(gi) {
		goto do
	}
	lo = h8<<(uint(base.I64_extend_i32_u(n8<<(uint(gi)%32)))%64) ^ h8
dp:
	fs = lo
	gj = n9
	gk = i6
	gl = gi
	gm = 81
	gn = int32(uint32(l1)>>(uint(n8)%32)) & i7
	gp = l1 & i7
	gq = int32(uint32(l1)>>5) & i7
	goto L
dn:
	i6 = 2
	goto M
dm:
	i6 = 1
	goto M
do:
	lo = h8
	goto dp
c8:
	m.StepsLeft = d - 1
	Fn18142(m, b+632, l1, 1)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b+659) >= m.MaxMem || !guarded && uint64(b+659)|(m.MemSize.Load()-uint64(b+659+8)) >= 1<<48 {
		panic(oob{})
	}
	xR = *(*int64)(unsafe.Add(a, uint64(b+659)))
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = xR
	if !guarded && uint64(b+667)|(m.MemSize.Load()-uint64(b+667+8)) >= 1<<48 {
		panic(oob{})
	}
	xS = *(*int64)(unsafe.Add(a, uint64(b+667)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = xS
	if !guarded && uint64(b+675)|(m.MemSize.Load()-uint64(b+675+8)) >= 1<<48 {
		panic(oob{})
	}
	xT = *(*int64)(unsafe.Add(a, uint64(b+675)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = xT
	if !guarded && uint64(b+683)|(m.MemSize.Load()-uint64(b+683+4)) >= 1<<48 {
		panic(oob{})
	}
	Bo = *(*int32)(unsafe.Add(a, uint64(b+683)))
	*(*int32)(unsafe.Add(a, uint64(b+440))) = Bo
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+659)) >= 1<<48 {
		panic(oob{})
	}
	xU = *(*int64)(unsafe.Add(a, uint64(b)+651))
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = xU
	Bp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+650)))
	Bq = int32(*(*uint8)(unsafe.Add(a, uint64(b)+649)))
	Br = int32(*(*uint8)(unsafe.Add(a, uint64(b)+648)))
	Bs = int32(*(*uint8)(unsafe.Add(a, uint64(b)+647)))
	Bt = int32(*(*uint8)(unsafe.Add(a, uint64(b)+646)))
	Bu = int32(*(*uint8)(unsafe.Add(a, uint64(b)+645)))
	Bv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+644)))
	Bw = int32(*(*uint16)(unsafe.Add(a, uint64(b)+642)))
	Bx = int32(*(*uint16)(unsafe.Add(a, uint64(b)+640)))
	xV = *(*int64)(unsafe.Add(a, uint64(b)+632))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+689)) >= 1<<48 {
		panic(oob{})
	}
	By = int32(*(*uint8)(unsafe.Add(a, uint64(b)+688)))
	Bz = int32(*(*uint8)(unsafe.Add(a, uint64(b)+687)))
	aJ = xV
	aL = By
	aM = Bp
	aN = Bq
	aO = Bv
	aP = Bs
	aQ = Bx
	aR = Bu
	aS = Bt
	aT = Bw
	aU = Br
	aV = Bz
	goto g
c9:
	bs = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r))) = bs
	if !guarded && uint64(b+752)|(m.MemSize.Load()-uint64(b+752+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+752))) = bs
	*(*int64)(unsafe.Add(a, uint64(b+744))) = bs
	*(*int64)(unsafe.Add(a, uint64(b+736))) = bs
	*(*int64)(unsafe.Add(a, uint64(b+728))) = bs
	*(*int64)(unsafe.Add(a, uint64(b+720))) = bs
	*(*int64)(unsafe.Add(a, uint64(b+712))) = bs
	*(*int64)(unsafe.Add(a, uint64(b+704))) = bs
	goto K
ax:
	ls = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r)+19)) = ls
	*(*uint8)(unsafe.Add(a, uint64(r)+18)) = uint8(gt)
	*(*uint8)(unsafe.Add(a, uint64(r)+17)) = uint8(bd)
	BD = int32(*(*uint8)(unsafe.Add(a, uint64(aa)+16)))
	*(*uint8)(unsafe.Add(a, uint64(r)+16)) = uint8(BD)
	*(*uint8)(unsafe.Add(a, uint64(r)+15)) = uint8(oh)
	*(*uint8)(unsafe.Add(a, uint64(r)+14)) = uint8(BB)
	*(*uint8)(unsafe.Add(a, uint64(r)+13)) = uint8(BA)
	*(*uint8)(unsafe.Add(a, uint64(r)+12)) = uint8(gu)
	jb = 0
	*(*uint16)(unsafe.Add(a, uint64(r)+10)) = uint16(jb)
	*(*uint16)(unsafe.Add(a, uint64(r)+8)) = uint16(ov)
	*(*int64)(unsafe.Add(a, uint64(r))) = lr
	BE = 1
	if !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(r)+56)) = uint8(BE)
	*(*uint16)(unsafe.Add(a, uint64(r)+53)) = uint16(jb)
	*(*uint8)(unsafe.Add(a, uint64(r)+52)) = uint8(om)
	*(*uint8)(unsafe.Add(a, uint64(r)+51)) = uint8(on)
	*(*uint8)(unsafe.Add(a, uint64(r)+50)) = uint8(oo)
	*(*uint8)(unsafe.Add(a, uint64(r)+49)) = uint8(op)
	*(*uint8)(unsafe.Add(a, uint64(r)+48)) = uint8(oq)
	*(*uint8)(unsafe.Add(a, uint64(r)+47)) = uint8(or)
	*(*uint8)(unsafe.Add(a, uint64(r)+46)) = uint8(ot)
	*(*uint8)(unsafe.Add(a, uint64(r)+45)) = uint8(be)
	*(*uint8)(unsafe.Add(a, uint64(r)+44)) = uint8(om)
	*(*uint8)(unsafe.Add(a, uint64(r)+43)) = uint8(on)
	*(*uint8)(unsafe.Add(a, uint64(r)+42)) = uint8(oo)
	*(*uint8)(unsafe.Add(a, uint64(r)+41)) = uint8(op)
	*(*uint8)(unsafe.Add(a, uint64(r)+40)) = uint8(oq)
	*(*uint8)(unsafe.Add(a, uint64(r)+39)) = uint8(or)
	*(*uint8)(unsafe.Add(a, uint64(r)+38)) = uint8(ot)
	*(*uint8)(unsafe.Add(a, uint64(r)+37)) = uint8(be)
	BF = int32(*(*uint8)(unsafe.Add(a, uint64(aa)+12)))
	*(*uint8)(unsafe.Add(a, uint64(r)+36)) = uint8(BF)
	*(*int64)(unsafe.Add(a, uint64(b+723))) = ls
	*(*uint8)(unsafe.Add(a, uint64(b+731))) = uint8(jb)
	goto K
dq:
	BC = 0
	*(*uint8)(unsafe.Add(a, uint64(aa)+16)) = uint8(BC)
	ia = -1
	if bd == 3 {
		goto dr
	}
	lq = ia<<(uint(base.I64_extend_i32_u(int32(8)<<(uint(bd)%32)))%64) ^ ia
ds:
	lr = lq
	ov = 0
	goto ax
dt:
	bu = 0
	if guarded && uint64(r) >= m.MaxMem || !guarded && uint64(r)|(m.MemSize.Load()-uint64(r+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(r))) = bu
	if !guarded && uint64(b+752)|(m.MemSize.Load()-uint64(b+752+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+752))) = bu
	*(*int64)(unsafe.Add(a, uint64(b+744))) = bu
	*(*int64)(unsafe.Add(a, uint64(b+736))) = bu
	*(*int64)(unsafe.Add(a, uint64(b+728))) = bu
	*(*int64)(unsafe.Add(a, uint64(b+720))) = bu
	*(*int64)(unsafe.Add(a, uint64(b+712))) = bu
	*(*int64)(unsafe.Add(a, uint64(b+704))) = bu
	goto K
ay:
	oj = 31
	BA = l1 & oj
	ok = 5
	BB = int32(uint32(l1)>>(uint(ok)%32)) & oj
	be = oi << (uint(bd) % 32)
	ol = -1
	di = int32(int64(ol<<(uint(bd)%32)) ^ int64(ol))
	om = int32(int64(be) + int64(di))
	on = int32(int64(di&6) + int64(be))
	oo = int32(int64(di&ok) + int64(be))
	op = int32(int64(di&4) + int64(be))
	oq = int32(int64(di&3) + int64(be))
	or = int32(int64(di&2) + int64(be))
	os = 1
	*(*uint8)(unsafe.Add(a, uint64(aa)+12)) = uint8(os)
	ot = int32(int64(di&os) + int64(be))
	if gs == 0 {
		goto dq
	}
	ou = 0
	*(*uint8)(unsafe.Add(a, uint64(aa)+16)) = uint8(ou)
	h9 = -1
	if 1 < uint32(bd) {
		goto du
	}
	lp = h9<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(bd)%32)))%64) ^ h9
dv:
	lr = lp
	ov = ou & i9
	goto ax
dw:
	if od != 0 {
		goto dx
	}
	og = 0
dy:
	oh = ob & 31
	oi = int32(uint32(oc)>>21) | og
	goto ay
dz:
	oe = 20
	if od != 0 {
		goto dA
	}
	of = 0
dB:
	oh = ob & 15
	oi = int32(uint32(l1)>>(uint(oe)%32))&1 | (int32(uint32(oc)>>(uint(oe)%32)) | of)
	goto ay
x:
	ob = int32(uint32(l1) >> 16)
	oc = l1 & 2097152
	od = l1 & 2048
	switch bd - 1 {
	case 0:
		goto dz
	case 1:
		goto dw
	default:
		goto dt
	}
dc:
	gs = 0
	gt = base.B2i32(oa == 13)
	gu = 77
	goto x
db:
	gs = gr
	gt = 2
	gu = ja
	goto x
da:
	gs = gr
	gt = 1
	gu = ja
	goto x
dA:
	of = 4
	goto dB
dx:
	og = 2
	goto dy
du:
	lp = h9
	goto dv
dr:
	lq = ia
	goto ds
cY:
	m.StepsLeft = d - 1
	Fn18141(m, b+824, l1, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b+851) >= m.MaxMem || !guarded && uint64(b+851)|(m.MemSize.Load()-uint64(b+851+8)) >= 1<<48 {
		panic(oob{})
	}
	x2 = *(*int64)(unsafe.Add(a, uint64(b+851)))
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = x2
	if !guarded && uint64(b+859)|(m.MemSize.Load()-uint64(b+859+8)) >= 1<<48 {
		panic(oob{})
	}
	x3 = *(*int64)(unsafe.Add(a, uint64(b+859)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = x3
	if !guarded && uint64(b+867)|(m.MemSize.Load()-uint64(b+867+8)) >= 1<<48 {
		panic(oob{})
	}
	x4 = *(*int64)(unsafe.Add(a, uint64(b+867)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = x4
	if !guarded && uint64(b+875)|(m.MemSize.Load()-uint64(b+875+4)) >= 1<<48 {
		panic(oob{})
	}
	BS = *(*int32)(unsafe.Add(a, uint64(b+875)))
	*(*int32)(unsafe.Add(a, uint64(b+440))) = BS
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+851)) >= 1<<48 {
		panic(oob{})
	}
	x5 = *(*int64)(unsafe.Add(a, uint64(b)+843))
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = x5
	BT = int32(*(*uint8)(unsafe.Add(a, uint64(b)+842)))
	BU = int32(*(*uint8)(unsafe.Add(a, uint64(b)+841)))
	BV = int32(*(*uint8)(unsafe.Add(a, uint64(b)+840)))
	BW = int32(*(*uint8)(unsafe.Add(a, uint64(b)+839)))
	BX = int32(*(*uint8)(unsafe.Add(a, uint64(b)+838)))
	BY = int32(*(*uint8)(unsafe.Add(a, uint64(b)+837)))
	BZ = int32(*(*uint8)(unsafe.Add(a, uint64(b)+836)))
	B0 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+834)))
	B1 = int32(*(*uint16)(unsafe.Add(a, uint64(b)+832)))
	x6 = *(*int64)(unsafe.Add(a, uint64(b)+824))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+881)) >= 1<<48 {
		panic(oob{})
	}
	B2 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+880)))
	B3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+879)))
	aJ = x6
	aL = B2
	aM = BT
	aN = BU
	aO = BZ
	aP = BW
	aQ = B1
	aR = BY
	aS = BX
	aT = B0
	aU = BV
	aV = B3
	goto g
cZ:
	ow = base.B2i32(1073741823 < uint32(l1))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1033)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+1032)) = uint8(ow)
	ox = int32(uint32(l1) >> 22)
	gv = ox & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+1024)) = uint8(gv)
	if l1&536870912 != 0 {
		goto dC
	}
	lt = 0
	oy = 30
	if 0 <= (ox<<(uint(oy)%32)+1073741824)>>(uint(oy)%32) {
		fu = lt
		gw = i
		gx = i
		gy = i
		gz = i
		gA = i
		gB = i
		gC = i
		gD = i
		gE = i
		goto N
	}
	switch int32(uint32(l1)>>12)&15 - 9 {
	case 0:
		goto dD
	default:
		fu = lt
		gw = i
		gx = i
		gy = i
		gz = i
		gA = i
		gB = i
		gC = i
		gD = i
		gE = i
	case 2:
		goto dE
	case 4:
		jc = i
		goto O
	}
N:
	oA = 0
	*(*int32)(unsafe.Add(a, uint64(b+440))) = oA
	fv = 0
	*(*int64)(unsafe.Add(a, uint64(b+432))) = fv
	*(*int64)(unsafe.Add(a, uint64(b+424))) = fv
	*(*int64)(unsafe.Add(a, uint64(b+416))) = fv
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = fv
	aJ = fu
	aL = gw
	aM = gx
	aN = gy
	aO = gz
	aP = gA
	aQ = gB
	aR = gC
	aS = gD
	aT = i
	aU = gE
	aV = oA
	goto g
dC:
	fu = 0
	gw = i
	gx = i
	gy = i
	gz = i
	gA = i
	gB = i
	gC = i
	gD = i
	gE = i
	goto N
O:
	jd = 31
	oz = 16
	je = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+1016)) = uint8(je)
	ib = -1
	if uint32(je) < uint32(gv) {
		goto dF
	}
	lu = ib<<(uint(base.I64_extend_i32_u(oz<<(uint(gv)%32)))%64) ^ ib
dG:
	fu = lu
	gw = 1
	gx = jc
	gy = gv
	gz = 81
	gA = int32(uint32(l1)>>(uint(oz)%32)) & jd
	gB = ow
	gC = l1 & jd
	gD = int32(uint32(l1)>>5) & jd
	gE = je
	goto N
dE:
	jc = 2
	goto O
dD:
	jc = 1
	goto O
dF:
	lu = ib
	goto dG
c0:
	m.StepsLeft = d - 1
	Fn18142(m, b+888, l1, 0)
	a = m.M
	d = m.StepsLeft
	if guarded && uint64(b+915) >= m.MaxMem || !guarded && uint64(b+915)|(m.MemSize.Load()-uint64(b+915+8)) >= 1<<48 {
		panic(oob{})
	}
	x7 = *(*int64)(unsafe.Add(a, uint64(b+915)))
	if guarded && uint64(b+416) >= m.MaxMem || !guarded && uint64(b+416)|(m.MemSize.Load()-uint64(b+416+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+416))) = x7
	if !guarded && uint64(b+923)|(m.MemSize.Load()-uint64(b+923+8)) >= 1<<48 {
		panic(oob{})
	}
	x8 = *(*int64)(unsafe.Add(a, uint64(b+923)))
	*(*int64)(unsafe.Add(a, uint64(b+424))) = x8
	if !guarded && uint64(b+931)|(m.MemSize.Load()-uint64(b+931+8)) >= 1<<48 {
		panic(oob{})
	}
	x9 = *(*int64)(unsafe.Add(a, uint64(b+931)))
	*(*int64)(unsafe.Add(a, uint64(b+432))) = x9
	if !guarded && uint64(b+939)|(m.MemSize.Load()-uint64(b+939+4)) >= 1<<48 {
		panic(oob{})
	}
	B4 = *(*int32)(unsafe.Add(a, uint64(b+939)))
	*(*int32)(unsafe.Add(a, uint64(b+440))) = B4
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+915)) >= 1<<48 {
		panic(oob{})
	}
	ya = *(*int64)(unsafe.Add(a, uint64(b)+907))
	*(*int64)(unsafe.Add(a, uint64(b)+408)) = ya
	B5 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+906)))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+905)))
	B7 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+904)))
	B8 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+903)))
	B9 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+902)))
	Ca = int32(*(*uint8)(unsafe.Add(a, uint64(b)+901)))
	Cb = int32(*(*uint8)(unsafe.Add(a, uint64(b)+900)))
	Cc = int32(*(*uint16)(unsafe.Add(a, uint64(b)+898)))
	Cd = int32(*(*uint16)(unsafe.Add(a, uint64(b)+896)))
	yb = *(*int64)(unsafe.Add(a, uint64(b)+888))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+945)) >= 1<<48 {
		panic(oob{})
	}
	Ce = int32(*(*uint8)(unsafe.Add(a, uint64(b)+944)))
	Cf = int32(*(*uint8)(unsafe.Add(a, uint64(b)+943)))
	aJ = yb
	aL = Ce
	aM = B5
	aN = B6
	aO = Cb
	aP = B8
	aQ = Cd
	aR = Ca
	aS = B9
	aT = Cc
	aU = B7
	aV = Cf
	goto g
c1:
	bv = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = bv
	if !guarded && uint64(b+1008)|(m.MemSize.Load()-uint64(b+1008+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1008))) = bv
	*(*int64)(unsafe.Add(a, uint64(b+1000))) = bv
	*(*int64)(unsafe.Add(a, uint64(b+992))) = bv
	*(*int64)(unsafe.Add(a, uint64(b+984))) = bv
	*(*int64)(unsafe.Add(a, uint64(b+976))) = bv
	*(*int64)(unsafe.Add(a, uint64(b+968))) = bv
	*(*int64)(unsafe.Add(a, uint64(b+960))) = bv
	goto J
az:
	lx = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s)+19)) = lx
	*(*uint8)(unsafe.Add(a, uint64(s)+18)) = uint8(gH)
	*(*uint8)(unsafe.Add(a, uint64(s)+17)) = uint8(dj)
	Ci = int32(*(*uint8)(unsafe.Add(a, uint64(ah)+16)))
	*(*uint8)(unsafe.Add(a, uint64(s)+16)) = uint8(Ci)
	*(*uint8)(unsafe.Add(a, uint64(s)+15)) = uint8(oI)
	*(*uint8)(unsafe.Add(a, uint64(s)+14)) = uint8(Ch)
	*(*uint8)(unsafe.Add(a, uint64(s)+13)) = uint8(Cg)
	*(*uint8)(unsafe.Add(a, uint64(s)+12)) = uint8(gI)
	ji = 0
	*(*uint16)(unsafe.Add(a, uint64(s)+10)) = uint16(ji)
	*(*uint16)(unsafe.Add(a, uint64(s)+8)) = uint16(oV)
	*(*int64)(unsafe.Add(a, uint64(s))) = lw
	Cj = 1
	if !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(s)+56)) = uint8(Cj)
	*(*uint16)(unsafe.Add(a, uint64(s)+53)) = uint16(ji)
	*(*uint8)(unsafe.Add(a, uint64(s)+52)) = uint8(oN)
	*(*uint8)(unsafe.Add(a, uint64(s)+51)) = uint8(oO)
	*(*uint8)(unsafe.Add(a, uint64(s)+50)) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint64(s)+49)) = uint8(oQ)
	*(*uint8)(unsafe.Add(a, uint64(s)+48)) = uint8(oR)
	*(*uint8)(unsafe.Add(a, uint64(s)+47)) = uint8(oS)
	*(*uint8)(unsafe.Add(a, uint64(s)+46)) = uint8(oU)
	*(*uint8)(unsafe.Add(a, uint64(s)+45)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint64(s)+44)) = uint8(oN)
	*(*uint8)(unsafe.Add(a, uint64(s)+43)) = uint8(oO)
	*(*uint8)(unsafe.Add(a, uint64(s)+42)) = uint8(oP)
	*(*uint8)(unsafe.Add(a, uint64(s)+41)) = uint8(oQ)
	*(*uint8)(unsafe.Add(a, uint64(s)+40)) = uint8(oR)
	*(*uint8)(unsafe.Add(a, uint64(s)+39)) = uint8(oS)
	*(*uint8)(unsafe.Add(a, uint64(s)+38)) = uint8(oU)
	*(*uint8)(unsafe.Add(a, uint64(s)+37)) = uint8(bf)
	Ck = int32(*(*uint8)(unsafe.Add(a, uint64(ah)+12)))
	*(*uint8)(unsafe.Add(a, uint64(s)+36)) = uint8(Ck)
	*(*int64)(unsafe.Add(a, uint64(b+979))) = lx
	*(*uint8)(unsafe.Add(a, uint64(b+987))) = uint8(ji)
	goto J
dH:
	lw = -1
	oV = 0
	goto az
dI:
	bx = 0
	if guarded && uint64(s) >= m.MaxMem || !guarded && uint64(s)|(m.MemSize.Load()-uint64(s+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(s))) = bx
	if !guarded && uint64(b+1008)|(m.MemSize.Load()-uint64(b+1008+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1008))) = bx
	*(*int64)(unsafe.Add(a, uint64(b+1000))) = bx
	*(*int64)(unsafe.Add(a, uint64(b+992))) = bx
	*(*int64)(unsafe.Add(a, uint64(b+984))) = bx
	*(*int64)(unsafe.Add(a, uint64(b+976))) = bx
	*(*int64)(unsafe.Add(a, uint64(b+968))) = bx
	*(*int64)(unsafe.Add(a, uint64(b+960))) = bx
	goto J
aA:
	oK = 31
	Cg = l1 & oK
	oL = 5
	Ch = int32(uint32(l1)>>(uint(oL)%32)) & oK
	bf = oJ << (uint(dj) % 32)
	oM = -1
	dk = int32(int64(oM<<(uint(dj)%32)) ^ int64(oM))
	oN = int32(int64(bf) + int64(dk))
	oO = int32(int64(dk&6) + int64(bf))
	oP = int32(int64(dk&oL) + int64(bf))
	oQ = int32(int64(dk&4) + int64(bf))
	oR = int32(int64(dk&3) + int64(bf))
	oS = int32(int64(dk&2) + int64(bf))
	oT = 1
	*(*uint8)(unsafe.Add(a, uint64(ah)+12)) = uint8(oT)
	oU = int32(int64(dk&oT) + int64(bf))
	if gG == 0 {
		goto dH
	}
	jh = 1
	*(*uint8)(unsafe.Add(a, uint64(ah)+16)) = uint8(jh)
	ic = -1
	if uint32(jh) < uint32(dj) {
		goto dJ
	}
	lv = ic<<(uint(base.I64_extend_i32_u(int32(16)<<(uint(dj)%32)))%64) ^ ic
dK:
	lw = lv
	oV = jh & jf
	goto az
dL:
	if oE != 0 {
		goto dM
	}
	oH = 0
dN:
	oI = oC & 31
	oJ = int32(uint32(oD)>>21) | oH
	goto aA
dO:
	oF = 20
	if oE != 0 {
		goto dP
	}
	oG = 0
dQ:
	oI = oC & 15
	oJ = int32(uint32(l1)>>(uint(oF)%32))&1 | (int32(uint32(oD)>>(uint(oF)%32)) | oG)
	goto aA
w:
	oC = int32(uint32(l1) >> 16)
	oD = l1 & 2097152
	oE = l1 & 2048
	switch dj - 1 {
	case 0:
		goto dO
	case 1:
		goto dL
	default:
		goto dI
	}
c4:
	gG = 0
	gH = base.B2i32(oB == 13)
	gI = 77
	goto w
c3:
	gG = gF
	gH = 2
	gI = jg
	goto w
c2:
	gG = gF
	gH = 1
	gI = jg
	goto w
dP:
	oG = 4
	goto dQ
dM:
	oH = 2
	goto dN
dJ:
	lv = ic
	goto dK
cN:
	if l1&1595933696 == 1579156480 {
		goto dR
	}
	pn = l1 & 1597901824
	if pn != 1579157504 {
		goto dS
	}
	pD = 3
	jt = int32(uint32(l1)>>22) & pD
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+889)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+888)) = uint8(jt)
	if jt != pD {
		goto dT
	}
	gO = l1 & 536870912
	pE = 0
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+953)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+952)) = uint8(pE)
	switch int32(uint32(l1)>>12)&31 - 8 {
	case 0:
		goto dU
	case 1:
		goto dV
	case 2:
		goto dW
	case 3:
		goto dX
	default:
	}
	d5 = 0
	*(*int64)(unsafe.Add(a, uint64(b+493))) = d5
	*(*int64)(unsafe.Add(a, uint64(b+488))) = d5
	*(*int64)(unsafe.Add(a, uint64(b+480))) = d5
	*(*int64)(unsafe.Add(a, uint64(b+472))) = d5
	*(*int64)(unsafe.Add(a, uint64(b)+464)) = d5
	pI = pE
dY:
	bh = 0
	*(*int32)(unsafe.Add(a, uint64(b)+456)) = bh
	*(*int32)(unsafe.Add(a, uint64(b)+459)) = bh
	pJ = bh
	pK = pI
	pL = bh
	pM = bh
	pN = bh
	pO = bh
	pP = bh
	pQ = bh
dZ:
	yw = *(*int64)(unsafe.Add(a, uint64(b+472)))
	*(*int64)(unsafe.Add(a, uint64(b+114))) = yw
	yx = *(*int64)(unsafe.Add(a, uint64(b+480)))
	*(*int64)(unsafe.Add(a, uint64(b+122))) = yx
	yy = *(*int64)(unsafe.Add(a, uint64(b+488)))
	*(*int64)(unsafe.Add(a, uint64(b+130))) = yy
	yz = *(*int64)(unsafe.Add(a, uint64(b+493)))
	*(*int64)(unsafe.Add(a, uint64(b+135))) = yz
	*(*uint8)(unsafe.Add(a, uint64(b)+105)) = uint8(pJ)
	*(*uint8)(unsafe.Add(a, uint64(b)+104)) = uint8(pL)
	*(*uint8)(unsafe.Add(a, uint64(b)+103)) = uint8(pO)
	*(*uint8)(unsafe.Add(a, uint64(b)+102)) = uint8(pQ)
	*(*uint8)(unsafe.Add(a, uint64(b)+101)) = uint8(pP)
	*(*uint8)(unsafe.Add(a, uint64(b)+100)) = uint8(pN)
	pR = 0
	*(*uint16)(unsafe.Add(a, uint64(b)+98)) = uint16(pR)
	*(*uint16)(unsafe.Add(a, uint64(b)+96)) = uint16(pK)
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = 0
	yA = *(*int64)(unsafe.Add(a, uint64(b)+464))
	*(*int64)(unsafe.Add(a, uint64(b)+106)) = yA
	Dg = *(*int32)(unsafe.Add(a, uint64(b)+459))
	*(*int32)(unsafe.Add(a, uint64(b+148))) = Dg
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(pM)
	*(*uint8)(unsafe.Add(a, uint64(b)+143)) = uint8(pR)
	Dh = *(*int32)(unsafe.Add(a, uint64(b)+456))
	*(*int32)(unsafe.Add(a, uint64(b)+145)) = Dh
	f = b + 88
	goto a
dR:
	j = b + 88
	oW = 1
	ym = m.G0
	q = ym - 160
	m.G0 = q
	y = int32(uint32(l1)>>22) & 3
	if guarded && uint64(q) >= m.MaxMem || !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+7)) = uint8(y)
	oX = int32(uint32(l1)>>30) & oW
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+8)) = uint8(oX)
	*(*uint8)(unsafe.Add(a, uint64(q))) = uint8(oX)
	gJ = 31
	jj = l1 & gJ
	jk = int32(uint32(l1)>>16) & gJ
	jl = int32(uint32(l1)>>5) & gJ
	c1 = int32(uint32(l1)>>11) & gJ
	if 24 <= uint32(c1) {
		goto d0
	}
	bg = l1 & 536870912
	if y != 3 {
		goto d1
	}
	Cz = 0
	*(*uint8)(unsafe.Add(a, uint64(q))) = uint8(Cz)
	switch c1 - 2 {
	case 0:
		goto d2
	default:
	case 4, 5:
		goto d3
	case 6:
		goto d4
	case 8:
		goto d5
	case 10, 11:
		goto d6
	case 14:
		goto d7
	case 15:
		goto d8
	case 16:
		goto d9
	case 17:
		goto ea
	case 18, 19, 21:
		goto eb
	}
	bB = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bB
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bB
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bB
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bB
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bB
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bB
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bB
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bB
i:
	m.G0 = q + 160
	f = b + 88
	goto a
aB:
	if guarded && uint64(ai) >= m.MaxMem || !guarded && uint64(ai)|(m.MemSize.Load()-uint64(ai+8)) >= 1<<48 {
		panic(oob{})
	}
	yn = *(*int64)(unsafe.Add(a, uint64(ai)))
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = yn
	if !guarded && uint64(ai+56)|(m.MemSize.Load()-uint64(ai+56+8)) >= 1<<48 {
		panic(oob{})
	}
	yo = *(*int64)(unsafe.Add(a, uint64(ai+56)))
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = yo
	yp = *(*int64)(unsafe.Add(a, uint64(ai+48)))
	*(*int64)(unsafe.Add(a, uint64(b+136))) = yp
	yq = *(*int64)(unsafe.Add(a, uint64(ai+40)))
	*(*int64)(unsafe.Add(a, uint64(b+128))) = yq
	yr = *(*int64)(unsafe.Add(a, uint64(ai+32)))
	*(*int64)(unsafe.Add(a, uint64(b+120))) = yr
	ys = *(*int64)(unsafe.Add(a, uint64(ai+24)))
	*(*int64)(unsafe.Add(a, uint64(b+112))) = ys
	yt = *(*int64)(unsafe.Add(a, uint64(ai+16)))
	*(*int64)(unsafe.Add(a, uint64(b+104))) = yt
	yu = *(*int64)(unsafe.Add(a, uint64(ai+8)))
	*(*int64)(unsafe.Add(a, uint64(b+96))) = yu
	goto i
P:
	fx = 0
	*(*int64)(unsafe.Add(a, uint64(q+44))) = fx
	*(*int64)(unsafe.Add(a, uint64(q+52))) = fx
	*(*int64)(unsafe.Add(a, uint64(q+60))) = fx
	pl = 0
	*(*int32)(unsafe.Add(a, uint64(q+67))) = pl
	*(*int64)(unsafe.Add(a, uint64(q)+36)) = fx
	pm = 1
	*(*uint8)(unsafe.Add(a, uint64(q)+35)) = uint8(pm)
	*(*uint8)(unsafe.Add(a, uint64(q)+34)) = uint8(jq)
	CM = int32(*(*uint8)(unsafe.Add(a, uint64(q)+151)))
	*(*uint8)(unsafe.Add(a, uint64(q)+33)) = uint8(CM)
	CN = int32(*(*uint8)(unsafe.Add(a, uint64(q)+152)))
	*(*uint8)(unsafe.Add(a, uint64(q)+32)) = uint8(CN)
	*(*uint8)(unsafe.Add(a, uint64(q)+31)) = uint8(jk)
	*(*uint8)(unsafe.Add(a, uint64(q)+30)) = uint8(jl)
	*(*uint8)(unsafe.Add(a, uint64(q)+29)) = uint8(jj)
	*(*uint8)(unsafe.Add(a, uint64(q)+28)) = uint8(jr)
	*(*uint16)(unsafe.Add(a, uint64(q)+26)) = uint16(pl)
	*(*uint16)(unsafe.Add(a, uint64(q)+24)) = uint16(jp)
	*(*int64)(unsafe.Add(a, uint64(q)+16)) = base.I64_extend_i32_u(l1)
	*(*uint8)(unsafe.Add(a, uint64(q)+72)) = uint8(pm)
	ai = q + 16
	goto aB
Q:
	jp = jo
	jq = oY
	jr = 56
	goto P
ec:
	if dl != 0 {
		goto ed
	}
	pk = 65
ee:
	jo = pk
	goto Q
d0:
	oY = 0
	if !guarded && uint64(q)|(m.MemSize.Load()-uint64(q+153)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(q)+152)) = uint8(oY)
	dl = l1 & 4194304
	if dl != 0 {
		goto ef
	}
	oZ = 2
eg:
	*(*uint8)(unsafe.Add(a, uint64(q)+151)) = uint8(oZ)
	o0 = l1 & 8388608
	o1 = int32(uint32(l1)>>23)&64 | int32(uint32(o0)>>18) | c1
	switch o1 - 92 {
	case 0:
		goto eh
	case 1, 33:
		goto ei
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 31:
		goto ej
	case 30:
		goto ek
	case 32:
		goto el
	default:
	}
	if o1 == 28 {
		goto ec
	}
ej:
	by = 0
	*(*int64)(unsafe.Add(a, uint64(q+72))) = by
	if guarded && uint64(q - -64) >= m.MaxMem || !guarded && uint64(q - -64)|(m.MemSize.Load()-uint64(q - -64 + 8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(q - -64))) = by
	*(*int64)(unsafe.Add(a, uint64(q+56))) = by
	*(*int64)(unsafe.Add(a, uint64(q+48))) = by
	*(*int64)(unsafe.Add(a, uint64(q+40))) = by
	*(*int64)(unsafe.Add(a, uint64(q+32))) = by
	*(*int64)(unsafe.Add(a, uint64(q+24))) = by
	*(*int64)(unsafe.Add(a, uint64(q)+16)) = by
	ai = q + 16
	goto aB
ef:
	oZ = 3
	goto eg
ei:
	if dl != 0 {
		goto em
	}
	o5 = 68
en:
	if dl != 0 {
		goto eo
	}
	o6 = 70
ep:
	if o0 != 0 {
		goto eq
	}
	o7 = o6
er:
	jp = o7
	jq = 1
	jr = 56
	goto P
ek:
	if dl != 0 {
		goto es
	}
	o4 = 229
et:
	jp = o4
	jq = 4
	jr = 51
	goto P
el:
	if dl != 0 {
		goto eu
	}
	o3 = 68
ev:
	jo = o3
	goto Q
eh:
	if dl != 0 {
		goto ew
	}
	o2 = 70
ex:
	jo = o2
	goto Q
ew:
	o2 = 76
	goto ex
eu:
	o3 = 74
	goto ev
es:
	o4 = 241
	goto et
em:
	o5 = 74
	goto en
eo:
	o6 = 76
	goto ep
eq:
	o7 = o5
	goto er
d1:
	bz = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bz
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bz
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bz
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bz
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bz
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bz
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bz
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bz
	goto i
y:
	d2 = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+19)) = d2
	*(*uint8)(unsafe.Add(a, uint64(j)+18)) = uint8(gN)
	*(*uint8)(unsafe.Add(a, uint64(j)+17)) = uint8(y)
	CK = int32(*(*uint8)(unsafe.Add(a, uint64(q))))
	*(*uint8)(unsafe.Add(a, uint64(j)+16)) = uint8(CK)
	*(*uint8)(unsafe.Add(a, uint64(j)+15)) = uint8(jk)
	*(*uint8)(unsafe.Add(a, uint64(j)+14)) = uint8(jl)
	*(*uint8)(unsafe.Add(a, uint64(j)+13)) = uint8(jj)
	*(*uint8)(unsafe.Add(a, uint64(j)+12)) = uint8(gM)
	*(*uint16)(unsafe.Add(a, uint64(j)+10)) = uint16(gL)
	*(*uint16)(unsafe.Add(a, uint64(j)+8)) = uint16(gK)
	*(*int64)(unsafe.Add(a, uint64(j))) = d2
	CL = 1
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+56)) = uint8(CL)
	*(*int64)(unsafe.Add(a, uint64(b+115))) = d2
	*(*int64)(unsafe.Add(a, uint64(b+123))) = d2
	*(*int64)(unsafe.Add(a, uint64(b+131))) = d2
	*(*int32)(unsafe.Add(a, uint64(b+139))) = 0
	goto i
aC:
	gK = ph
	gL = pj
	gM = pi
	gN = 0
	goto y
r:
	pg = 0
	ph = e2
	pi = pg
	pj = pg
	goto aC
eb:
	bF = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bF
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bF
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bF
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bF
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bF
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bF
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bF
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bF
	goto i
ey:
	if bg != 0 {
		goto ez
	}
	lA = 1052086
eA:
	if bg != 0 {
		goto eB
	}
	lB = 1052102
eC:
	if c1 == 12 {
		goto eD
	}
	d1 = lB
eE:
	if guarded && uint64(base.I64_extend_i32_u(y)<<1+d1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(y)<<1+d1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(y)<<1+d1+2)) >= 1<<48 {
		panic(oob{})
	}
	CJ = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(y)<<1+d1))))
	e2 = CJ
	goto r
aD:
	CH = base.B2i32(c1 == 7)
	if c1 == 7 {
		goto eF
	}
	ly = 1052510
eG:
	if c1 == 7 {
		goto eH
	}
	lz = 1052470
eI:
	if bg != 0 {
		goto eJ
	}
	d0 = lz
eK:
	if guarded && uint64(base.I64_extend_i32_u(y)<<1+d0) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(y)<<1+d0)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(y)<<1+d0+2)) >= 1<<48 {
		panic(oob{})
	}
	CI = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(y)<<1+d0))))
	e2 = CI
	goto r
d2:
	bE = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bE
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bE
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bE
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bE
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bE
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bE
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bE
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bE
	goto i
d9:
	bD = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bD
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bD
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bD
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bD
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bD
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bD
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bD
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bD
	goto i
aE:
	pf = 30
	if (pd|base.B2i32(0 <= (y<<(uint(pf)%32)+1073741824)>>(uint(pf)%32)))&1 != 0 {
		goto eL
	}
	if guarded && uint64(base.I64_extend_i32_u(y)<<1+1052214) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(y)<<1+1052214)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(y)<<1+1052214+2)) >= 1<<48 {
		panic(oob{})
	}
	CG = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(y)<<1+1052214))))
	e2 = CG
	goto r
eM:
	if guarded && uint64(base.I64_extend_i32_u(y)<<1+1052230) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(y)<<1+1052230)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(y)<<1+1052230+2)) >= 1<<48 {
		panic(oob{})
	}
	CF = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(y)<<1+1052230))))
	e2 = CF
	goto r
d6:
	if 0&base.B2i32(y != 3) != 0 {
		goto ey
	}
	bA = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bA
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bA
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bA
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bA
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bA
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bA
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bA
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bA
	goto i
d3:
	if bg == 0 {
		goto aD
	}
	if y != 3 {
		goto aD
	}
	pe = 0
	gK = pe
	gL = pe
	gM = 4
	gN = base.B2i32(c1 == 7)
	goto y
ea:
	pd = oW | base.B2i32(bg != 0)
	if pd&1 != 0 {
		goto aE
	}
	if y != 0 {
		goto aE
	}
	dw = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j)+18)) = dw
	*(*uint8)(unsafe.Add(a, uint64(j)+17)) = uint8(y)
	CC = int32(*(*uint8)(unsafe.Add(a, uint64(q))))
	*(*uint8)(unsafe.Add(a, uint64(j)+16)) = uint8(CC)
	*(*uint8)(unsafe.Add(a, uint64(j)+15)) = uint8(jk)
	*(*uint8)(unsafe.Add(a, uint64(j)+14)) = uint8(jl)
	*(*uint8)(unsafe.Add(a, uint64(j)+13)) = uint8(jj)
	CD = 72
	*(*uint8)(unsafe.Add(a, uint64(j)+12)) = uint8(CD)
	*(*int32)(unsafe.Add(a, uint64(j)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(j))) = dw
	CE = 1
	if !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(j)+56)) = uint8(CE)
	*(*int64)(unsafe.Add(a, uint64(b+114))) = dw
	*(*int64)(unsafe.Add(a, uint64(b+122))) = dw
	*(*int64)(unsafe.Add(a, uint64(b+130))) = dw
	*(*int64)(unsafe.Add(a, uint64(b+135))) = dw
	goto i
d8:
	if bg != 0 {
		goto eM
	}
	pc = 0
	ph = pc
	pi = 3
	pj = pc
	goto aC
d5:
	dQ = 30
	CB = base.B2i32(0 <= y<<(uint(dQ)%32)>>(uint(dQ)%32))
	if 0 <= y<<(uint(dQ)%32)>>(uint(dQ)%32) {
		goto eN
	}
	pa = 75
eO:
	jn = 0
	if 0 <= y<<(uint(dQ)%32)>>(uint(dQ)%32) {
		goto eP
	}
	pb = jn
eQ:
	gK = 0
	gL = jn
	gM = pa
	gN = base.B2i32(bg == jn) | pb
	goto y
d4:
	o8 = 30
	if 0 <= y<<(uint(o8)%32)>>(uint(o8)%32) {
		goto eR
	}
	o9 = 1
eS:
	jm = 0
	gK = jm
	gL = jm
	gM = o9
	gN = base.B2i32(bg == jm)
	goto y
d7:
	if bg != 0 {
		goto eT
	}
	dZ = 1052042
eU:
	if guarded && uint64(base.I64_extend_i32_u(y)<<1+dZ) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(y)<<1+dZ)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(y)<<1+dZ+2)) >= 1<<48 {
		panic(oob{})
	}
	CA = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(y)<<1+dZ))))
	e2 = CA
	goto r
eT:
	dZ = 1052118
	goto eU
eR:
	o9 = 74
	goto eS
eN:
	pa = 74
	goto eO
eP:
	pb = 2
	goto eQ
eL:
	bC = 0
	if guarded && uint64(j) >= m.MaxMem || !guarded && uint64(j)|(m.MemSize.Load()-uint64(j+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(j))) = bC
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bC
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bC
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bC
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bC
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bC
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bC
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bC
	goto i
eF:
	ly = 1052502
	goto eG
eH:
	lz = 1052462
	goto eI
eJ:
	d0 = ly
	goto eK
ez:
	lA = 1052094
	goto eA
eB:
	lB = 1052110
	goto eC
eD:
	d1 = lA
	goto eE
ed:
	pk = 71
	goto ee
eV:
	if l1&1602225152 == 1593836544 {
		goto eW
	}
	if l1&1593836544 == 1593835520 {
		goto eX
	}
	bN = 0
	if guarded && uint64(b+144) >= m.MaxMem || !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bN
	if guarded && uint64(b+136) >= m.MaxMem || !guarded && uint64(b+136)|(m.MemSize.Load()-uint64(b+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bN
	if guarded && uint64(b+128) >= m.MaxMem || !guarded && uint64(b+128)|(m.MemSize.Load()-uint64(b+128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bN
	if guarded && uint64(b+120) >= m.MaxMem || !guarded && uint64(b+120)|(m.MemSize.Load()-uint64(b+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bN
	if guarded && uint64(b+112) >= m.MaxMem || !guarded && uint64(b+112)|(m.MemSize.Load()-uint64(b+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bN
	if guarded && uint64(b+104) >= m.MaxMem || !guarded && uint64(b+104)|(m.MemSize.Load()-uint64(b+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bN
	if guarded && uint64(b+96) >= m.MaxMem || !guarded && uint64(b+96)|(m.MemSize.Load()-uint64(b+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bN
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = bN
	f = b + 88
	goto a
dS:
	if pn != 1580206080 {
		goto eV
	}
	if l1&126976 != 110592 {
		goto eY
	}
	if l1&549453824 != 12582912 {
		goto eZ
	}
	dx = 0
	if guarded && uint64(b+114) >= m.MaxMem || !guarded && uint64(b+114)|(m.MemSize.Load()-uint64(b+114+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+114))) = dx
	if !guarded && uint64(b+122)|(m.MemSize.Load()-uint64(b+122+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+122))) = dx
	if !guarded && uint64(b+130)|(m.MemSize.Load()-uint64(b+130+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+130))) = dx
	if !guarded && uint64(b+135)|(m.MemSize.Load()-uint64(b+135+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+135))) = dx
	pB = 3
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+448)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+447)) = uint8(pB)
	Da = 17
	*(*uint8)(unsafe.Add(a, uint64(b)+100)) = uint8(Da)
	*(*int32)(unsafe.Add(a, uint64(b)+96)) = 0
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = dx
	*(*int64)(unsafe.Add(a, uint64(b)+106)) = dx
	*(*uint8)(unsafe.Add(a, uint64(b)+105)) = uint8(pB)
	Db = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+144)) = uint8(Db)
	js = 31
	Dc = l1 & js
	*(*uint8)(unsafe.Add(a, uint64(b)+101)) = uint8(Dc)
	pC = base.B2i32(1073741823 < uint32(l1))
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+449)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+448)) = uint8(pC)
	*(*uint8)(unsafe.Add(a, uint64(b)+104)) = uint8(pC)
	Dd = int32(uint32(l1)>>16) & js
	*(*uint8)(unsafe.Add(a, uint64(b)+103)) = uint8(Dd)
	De = int32(uint32(l1)>>5) & js
	*(*uint8)(unsafe.Add(a, uint64(b)+102)) = uint8(De)
	f = b + 88
	goto a
eY:
	t = b + 88
	yv = m.G0
	aB = yv - 16
	m.G0 = aB
	if l1&536870912 == 0 {
		goto e0
	}
	CO = 0
	if guarded && uint64(aB) >= m.MaxMem || !guarded && uint64(aB)|(m.MemSize.Load()-uint64(aB+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aB)+8)) = uint8(CO)
	e3 = l1 & 4194304
	if e3 != 0 {
		goto e1
	}
	po = 2
e2:
	*(*uint8)(unsafe.Add(a, uint64(aB)+7)) = uint8(po)
	pp = l1 & 8388608
	CP = 1
	*(*uint8)(unsafe.Add(a, uint64(aB)+4)) = uint8(CP)
	pq = 12
	switch int32(uint32(l1)>>(uint(pq)%32))&31 - pq {
	case 0, 3:
		goto e3
	case 1:
		goto e4
	default:
	}
	bH = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = bH
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bH
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bH
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bH
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bH
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bH
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bH
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bH
R:
	m.G0 = aB + 16
	f = b + 88
	goto a
e0:
	bG = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = bG
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bG
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bG
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bG
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bG
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bG
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bG
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bG
	goto R
e1:
	po = 3
	goto e2
aF:
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t)+20)) = 0
	CQ = 256
	*(*uint16)(unsafe.Add(a, uint64(t)+18)) = uint16(CQ)
	CR = int32(*(*uint8)(unsafe.Add(a, uint64(aB)+7)))
	*(*uint8)(unsafe.Add(a, uint64(t)+17)) = uint8(CR)
	CS = int32(*(*uint8)(unsafe.Add(a, uint64(aB)+8)))
	*(*uint8)(unsafe.Add(a, uint64(t)+16)) = uint8(CS)
	px = 31
	py = int32(uint32(l1)>>5) & px
	*(*uint8)(unsafe.Add(a, uint64(t)+15)) = uint8(py)
	*(*uint8)(unsafe.Add(a, uint64(t)+14)) = uint8(py)
	CT = l1 & px
	*(*uint8)(unsafe.Add(a, uint64(t)+13)) = uint8(CT)
	*(*uint8)(unsafe.Add(a, uint64(t)+12)) = uint8(pv)
	pz = 0
	*(*uint16)(unsafe.Add(a, uint64(t)+10)) = uint16(pz)
	*(*uint16)(unsafe.Add(a, uint64(t)+8)) = uint16(pw)
	*(*int64)(unsafe.Add(a, uint64(t))) = base.I64_extend_i32_u(l1)
	CU = 1
	if !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(t)+56)) = uint8(CU)
	*(*uint16)(unsafe.Add(a, uint64(t)+53)) = uint16(pz)
	if e3 != 0 {
		goto e5
	}
	N = 4
e6:
	pA = 15
	aG = N + pA
	CV = aG&pA + N
	*(*uint8)(unsafe.Add(a, uint64(t)+52)) = uint8(CV)
	CW = aG&14 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+51)) = uint8(CW)
	CX = aG&13 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+50)) = uint8(CX)
	CY = aG&12 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+49)) = uint8(CY)
	CZ = aG&11 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+48)) = uint8(CZ)
	C0 = aG&10 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+47)) = uint8(C0)
	C1 = aG&9 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+46)) = uint8(C1)
	*(*uint8)(unsafe.Add(a, uint64(t)+45)) = uint8(N)
	C2 = aG&7 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+44)) = uint8(C2)
	C3 = aG&6 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+43)) = uint8(C3)
	C4 = aG&5 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+42)) = uint8(C4)
	C5 = aG&4 + N
	*(*uint8)(unsafe.Add(a, uint64(t)+41)) = uint8(C5)
	C6 = N | 3
	*(*uint8)(unsafe.Add(a, uint64(t)+40)) = uint8(C6)
	C7 = N | 2
	*(*uint8)(unsafe.Add(a, uint64(t)+39)) = uint8(C7)
	C8 = N | 1
	*(*uint8)(unsafe.Add(a, uint64(t)+38)) = uint8(C8)
	*(*uint8)(unsafe.Add(a, uint64(t)+37)) = uint8(N)
	C9 = int32(*(*uint8)(unsafe.Add(a, uint64(aB)+4)))
	*(*uint8)(unsafe.Add(a, uint64(t)+36)) = uint8(C9)
	*(*int64)(unsafe.Add(a, uint64(b+116))) = 0
	goto R
e4:
	if pp != 0 {
		goto e7
	}
	if e3 != 0 {
		goto e8
	}
	pu = 228
e9:
	pv = 51
	pw = pu
	goto aF
e3:
	if e3 != 0 {
		goto fa
	}
	pr = 232
fb:
	if e3 != 0 {
		goto fc
	}
	ps = 233
fd:
	if pp != 0 {
		goto fe
	}
	pt = ps
ff:
	pv = 53
	pw = pt
	goto aF
fa:
	pr = 244
	goto fb
fc:
	ps = 245
	goto fd
fe:
	pt = pr
	goto ff
e7:
	bI = 0
	if guarded && uint64(t) >= m.MaxMem || !guarded && uint64(t)|(m.MemSize.Load()-uint64(t+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(t))) = bI
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bI
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bI
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bI
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bI
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bI
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bI
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bI
	goto R
e8:
	pu = 240
	goto e9
e5:
	N = 8
	goto e6
eZ:
	bJ = 0
	if guarded && uint64(b+144) >= m.MaxMem || !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bJ
	if guarded && uint64(b+136) >= m.MaxMem || !guarded && uint64(b+136)|(m.MemSize.Load()-uint64(b+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bJ
	if guarded && uint64(b+128) >= m.MaxMem || !guarded && uint64(b+128)|(m.MemSize.Load()-uint64(b+128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bJ
	if guarded && uint64(b+120) >= m.MaxMem || !guarded && uint64(b+120)|(m.MemSize.Load()-uint64(b+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bJ
	if guarded && uint64(b+112) >= m.MaxMem || !guarded && uint64(b+112)|(m.MemSize.Load()-uint64(b+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bJ
	if guarded && uint64(b+104) >= m.MaxMem || !guarded && uint64(b+104)|(m.MemSize.Load()-uint64(b+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bJ
	if guarded && uint64(b+96) >= m.MaxMem || !guarded && uint64(b+96)|(m.MemSize.Load()-uint64(b+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bJ
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = bJ
	f = b + 88
	goto a
aG:
	pI = 0
	goto dY
dT:
	d3 = 0
	*(*int64)(unsafe.Add(a, uint64(b+493))) = d3
	*(*int64)(unsafe.Add(a, uint64(b+488))) = d3
	*(*int64)(unsafe.Add(a, uint64(b+480))) = d3
	*(*int64)(unsafe.Add(a, uint64(b+472))) = d3
	*(*int64)(unsafe.Add(a, uint64(b)+464)) = d3
	goto aG
fg:
	d6 = 0
	*(*int64)(unsafe.Add(a, uint64(b+493))) = d6
	*(*int64)(unsafe.Add(a, uint64(b+488))) = d6
	*(*int64)(unsafe.Add(a, uint64(b+480))) = d6
	*(*int64)(unsafe.Add(a, uint64(b+472))) = d6
	*(*int64)(unsafe.Add(a, uint64(b)+464)) = d6
	goto aG
z:
	ju = 31
	d4 = 0
	*(*int64)(unsafe.Add(a, uint64(b+472))) = d4
	*(*int64)(unsafe.Add(a, uint64(b+480))) = d4
	*(*int64)(unsafe.Add(a, uint64(b+488))) = d4
	*(*int64)(unsafe.Add(a, uint64(b+493))) = d4
	*(*int64)(unsafe.Add(a, uint64(b)+464)) = d4
	Df = int32(*(*uint8)(unsafe.Add(a, uint64(b)+952)))
	pJ = jt
	pK = gP
	pL = Df
	pM = 1
	pN = gQ
	pO = int32(uint32(l1)>>16) & ju
	pP = l1 & ju
	pQ = int32(uint32(l1)>>5) & ju
	goto dZ
dX:
	if gO != 0 {
		goto fh
	}
	pH = 192
fi:
	gP = pH
	gQ = 6
	goto z
dW:
	if gO != 0 {
		goto fg
	}
	gP = 216
	gQ = 7
	goto z
dV:
	if gO != 0 {
		goto fj
	}
	pG = 214
fk:
	gP = pG
	gQ = 7
	goto z
dU:
	if gO != 0 {
		goto fl
	}
	pF = 217
fm:
	gP = pF
	gQ = 7
	goto z
fl:
	pF = 219
	goto fm
fj:
	pG = 218
	goto fk
fh:
	pH = 193
	goto fi
eW:
	lC = b + 88
	m.StepsLeft = d - 1
	Fn18145(m, lC, l1, 1)
	a = m.M
	d = m.StepsLeft
	f = lC
	goto a
eX:
	o = b + 88
	yB = m.G0
	aK = yB - 16
	m.G0 = aK
	if l1&545259520 != 8388608 {
		goto fn
	}
	dm = int32(uint32(l1)>>12) & 15
	if int32(1)<<(uint(dm)%32)&546 != 0 {
		goto fo
	}
	pS = 0
fp:
	if pS == 0 {
		goto fq
	}
	pT = 6291456
	if l1&pT == pT {
		goto fr
	}
	lD = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+28)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o)+20)) = lD
	jv = 1
	*(*uint8)(unsafe.Add(a, uint64(o)+19)) = uint8(jv)
	jw = 0
	*(*uint8)(unsafe.Add(a, uint64(o)+16)) = uint8(jw)
	*(*uint16)(unsafe.Add(a, uint64(o)+10)) = uint16(jw)
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+37)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+36)) = uint8(jv)
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+55)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(o)+53)) = uint16(jw)
	if !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(o)+56)) = uint8(jv)
	Di = l1 & 31
	*(*uint8)(unsafe.Add(a, uint64(o)+13)) = uint8(Di)
	*(*int64)(unsafe.Add(a, uint64(o))) = base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint64(b+116))) = lD
	Dj = base.B2i32(dm == 9)
	if dm == 9 {
		goto fs
	}
	pU = base.B2i32(dm == 5)
ft:
	*(*uint8)(unsafe.Add(a, uint64(o)+18)) = uint8(pU)
	gR = l1 & 4194304
	if gR != 0 {
		goto fu
	}
	gS = 2
fv:
	*(*uint8)(unsafe.Add(a, uint64(o)+17)) = uint8(gS)
	pV = 31
	Dk = int32(uint32(l1)>>16) & pV
	*(*uint8)(unsafe.Add(a, uint64(o)+15)) = uint8(Dk)
	Dl = int32(uint32(l1)>>5) & pV
	*(*uint8)(unsafe.Add(a, uint64(o)+14)) = uint8(Dl)
	if dm == 9 {
		goto fw
	}
	pW = 54
fx:
	*(*uint8)(unsafe.Add(a, uint64(o)+12)) = uint8(pW)
	if gR != 0 {
		goto fy
	}
	pX = 230
fz:
	if dm == 9 {
		goto fA
	}
	pY = 0
fB:
	*(*uint16)(unsafe.Add(a, uint64(o)+8)) = uint16(pY)
	pZ = l1 & 2048
	if gR != 0 {
		goto fC
	}
	p0 = int32(uint32(l1)>>21)&1 | int32(uint32(pZ)>>10)
fD:
	bi = p0 << (uint(gS) % 32)
	*(*uint8)(unsafe.Add(a, uint64(o)+45)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint64(o)+37)) = uint8(bi)
	if gR != 0 {
		goto fE
	}
	e4 = 3
fF:
	p1 = int32(int64(e4) + int64(bi))
	*(*uint8)(unsafe.Add(a, uint64(o)+52)) = uint8(p1)
	p2 = int32(int64(e4&6) + int64(bi))
	*(*uint8)(unsafe.Add(a, uint64(o)+51)) = uint8(p2)
	p3 = int32(int64(e4&5) + int64(bi))
	*(*uint8)(unsafe.Add(a, uint64(o)+50)) = uint8(p3)
	p4 = int32(int64(e4&4) + int64(bi))
	*(*uint8)(unsafe.Add(a, uint64(o)+49)) = uint8(p4)
	p5 = int32(int64(bi) | int64(int32(3)))
	*(*uint8)(unsafe.Add(a, uint64(o)+48)) = uint8(p5)
	p6 = int32(int64(bi) | int64(int32(2)))
	*(*uint8)(unsafe.Add(a, uint64(o)+47)) = uint8(p6)
	p7 = 1
	p8 = int32(int64(bi) | int64(p7))
	*(*uint8)(unsafe.Add(a, uint64(o)+46)) = uint8(p8)
	*(*uint8)(unsafe.Add(a, uint64(o)+44)) = uint8(p1)
	*(*uint8)(unsafe.Add(a, uint64(o)+43)) = uint8(p2)
	*(*uint8)(unsafe.Add(a, uint64(o)+42)) = uint8(p3)
	*(*uint8)(unsafe.Add(a, uint64(o)+41)) = uint8(p4)
	*(*uint8)(unsafe.Add(a, uint64(o)+40)) = uint8(p5)
	*(*uint8)(unsafe.Add(a, uint64(o)+39)) = uint8(p6)
	*(*uint8)(unsafe.Add(a, uint64(o)+38)) = uint8(p8)
	if guarded && uint64(aK) >= m.MaxMem || !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+5)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aK)+4)) = uint8(p7)
	Dm = 0
	if !guarded && uint64(aK)|(m.MemSize.Load()-uint64(aK+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(aK)+8)) = uint8(Dm)
	*(*uint8)(unsafe.Add(a, uint64(aK)+7)) = uint8(gS)
S:
	m.G0 = aK + 16
	f = b + 88
	goto a
fn:
	bK = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o))) = bK
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bK
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bK
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bK
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bK
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bK
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bK
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bK
	goto S
fo:
	pS = base.B2i32(uint32(dm) <= 9)
	goto fp
fq:
	bL = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o))) = bL
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bL
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bL
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bL
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bL
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bL
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bL
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bL
	goto S
fr:
	bM = 0
	if guarded && uint64(o) >= m.MaxMem || !guarded && uint64(o)|(m.MemSize.Load()-uint64(o+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(o))) = bM
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bM
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bM
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bM
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bM
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bM
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bM
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bM
	goto S
fs:
	pU = 2
	goto ft
fu:
	gS = 3
	goto fv
fw:
	pW = 51
	goto fx
fy:
	pX = 242
	goto fz
fA:
	pY = pX
	goto fB
fC:
	p0 = int32(uint32(pZ) >> 11)
	goto fD
fE:
	e4 = 7
	goto fF
fG:
	if l1&253758464 == 236978176 {
		goto fH
	}
	if l1&260047872 == 251659264 {
		goto fI
	}
	if l1&251659264 == 251658240 {
		goto fJ
	}
	if l1&253789184 == 234914816 {
		goto fK
	}
	b6 = 0
	if guarded && uint64(b+144) >= m.MaxMem || !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = b6
	if guarded && uint64(b+136) >= m.MaxMem || !guarded && uint64(b+136)|(m.MemSize.Load()-uint64(b+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+136))) = b6
	if guarded && uint64(b+128) >= m.MaxMem || !guarded && uint64(b+128)|(m.MemSize.Load()-uint64(b+128+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+128))) = b6
	if guarded && uint64(b+120) >= m.MaxMem || !guarded && uint64(b+120)|(m.MemSize.Load()-uint64(b+120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+120))) = b6
	if guarded && uint64(b+112) >= m.MaxMem || !guarded && uint64(b+112)|(m.MemSize.Load()-uint64(b+112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+112))) = b6
	if guarded && uint64(b+104) >= m.MaxMem || !guarded && uint64(b+104)|(m.MemSize.Load()-uint64(b+104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+104))) = b6
	if guarded && uint64(b+96) >= m.MaxMem || !guarded && uint64(b+96)|(m.MemSize.Load()-uint64(b+96+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+96))) = b6
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+96)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+88)) = b6
	f = b + 88
	goto a
cO:
	if p9 != 238028800 {
		goto fG
	}
	jx = base.B2i32(1073741823 < uint32(l1))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+825)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+824)) = uint8(jx)
	c2 = int32(uint32(l1)>>22) & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(c2)
	switch c2 - 2 {
	case 0:
		goto fL
	case 1:
		goto aH
	default:
	}
fM:
	gT = l1 & 536870912
	gU = 31
	jy = l1 & gU
	jz = int32(uint32(l1)>>16) & gU
	jA = int32(uint32(l1)>>5) & gU
	switch int32(uint32(l1)>>12)&gU - 3 {
	case 0:
		goto fN
	default:
	case 7:
		goto fO
	case 9, 12:
		goto fP
	case 23:
		goto fQ
	case 24:
		goto fR
	}
	qg = 0
	if !guarded && uint64(b+1080)|(m.MemSize.Load()-uint64(b+1080+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1080))) = qg
	fB = 0
	*(*int64)(unsafe.Add(a, uint64(b+1072))) = fB
	*(*int64)(unsafe.Add(a, uint64(b+1064))) = fB
	*(*int64)(unsafe.Add(a, uint64(b+1056))) = fB
	fD = fB
	dR = qg
T:
	if !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+1056)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+1048)) = 0
	*(*int32)(unsafe.Add(a, uint64(b)+1040)) = dR
	*(*int32)(unsafe.Add(a, uint64(b)+1043)) = dR
	c3 = 0
	gf = fD
	hV = dR
	hW = c3
	hX = c3
	hY = c3
	hZ = c3
	h0 = c3
	h1 = c3
	h2 = c3
	h3 = c3
	goto t
aH:
	qa = 0
	if !guarded && uint64(b+1080)|(m.MemSize.Load()-uint64(b+1080+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1080))) = qa
	fy = 0
	*(*int64)(unsafe.Add(a, uint64(b+1072))) = fy
	*(*int64)(unsafe.Add(a, uint64(b+1064))) = fy
	*(*int64)(unsafe.Add(a, uint64(b+1056))) = fy
	fD = fy
	dR = qa
	goto T
fL:
	if 1073741823 < uint32(l1) {
		goto fM
	}
	goto aH
fR:
	if gT == 0 {
		dL = 1052042
		goto F
	}
	qh = 0
	if !guarded && uint64(b+1080)|(m.MemSize.Load()-uint64(b+1080+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1080))) = qh
	fC = 0
	*(*int64)(unsafe.Add(a, uint64(b+1072))) = fC
	*(*int64)(unsafe.Add(a, uint64(b+1064))) = fC
	*(*int64)(unsafe.Add(a, uint64(b+1056))) = fC
	fD = fC
	dR = qh
	goto T
fP:
	if l1&1614807040 != 1610612736 {
		goto fS
	}
	fA = 0
	if !guarded && uint64(b+1056)|(m.MemSize.Load()-uint64(b+1056+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1056))) = fA
	if !guarded && uint64(b+1064)|(m.MemSize.Load()-uint64(b+1064+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1064))) = fA
	if !guarded && uint64(b+1072)|(m.MemSize.Load()-uint64(b+1072+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1072))) = fA
	qc = 0
	if !guarded && uint64(b+1080)|(m.MemSize.Load()-uint64(b+1080+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1080))) = qc
	qd = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+952)) = uint8(qd)
	qe = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+888)) = uint8(qe)
	*(*int64)(unsafe.Add(a, uint64(b)+1048)) = fA
	if l1&8388608 != 0 {
		goto fT
	}
	qf = 233
fU:
	gf = base.I64_extend_i32_u(l1)
	hV = jA
	hW = qe
	hX = qc
	hY = 1
	hZ = qf
	h0 = qd
	h1 = jz
	h2 = jy
	h3 = 91
	goto t
fQ:
	if gT != 0 {
		goto fV
	}
	lF = 1052102
fW:
	dL = lF
	goto F
fO:
	if gT != 0 {
		goto fX
	}
	lE = 1052086
fY:
	dL = lE
	goto F
fN:
	jB = 0
	if !guarded && uint64(b+1080)|(m.MemSize.Load()-uint64(b+1080+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1080))) = jB
	d7 = 0
	*(*int64)(unsafe.Add(a, uint64(b+1072))) = d7
	*(*int64)(unsafe.Add(a, uint64(b+1064))) = d7
	*(*int64)(unsafe.Add(a, uint64(b+1056))) = d7
	*(*int64)(unsafe.Add(a, uint64(b)+1048)) = d7
	gf = d7
	hV = jA
	hW = c2
	hX = base.B2i32(gT == jB)
	hY = 1
	hZ = jB
	h0 = jx
	h1 = jz
	h2 = jy
	h3 = 60
	goto t
fX:
	lE = 1052094
	goto fY
fV:
	lF = 1052110
	goto fW
fS:
	qb = 0
	if !guarded && uint64(b+1080)|(m.MemSize.Load()-uint64(b+1080+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1080))) = qb
	fz = 0
	*(*int64)(unsafe.Add(a, uint64(b+1072))) = fz
	*(*int64)(unsafe.Add(a, uint64(b+1064))) = fz
	*(*int64)(unsafe.Add(a, uint64(b+1056))) = fz
	fD = fz
	dR = qb
	goto T
fT:
	qf = 232
	goto fU
aI:
	DY = 7
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(DY)
	switch gZ - 8 {
	case 0:
		goto fZ
	case 1:
		goto f0
	case 2:
		goto f1
	default:
	}
	D1 = 6
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(D1)
	if O != 0 {
		goto f2
	}
	eb = 1052280
f3:
	if guarded && uint64(base.I64_extend_i32_u(h)<<1+eb) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(h)<<1+eb)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(h)<<1+eb+2)) >= 1<<48 {
		panic(oob{})
	}
	D2 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(h)<<1+eb))))
	*(*uint16)(unsafe.Add(a, uint64(b)+960)) = uint16(D2)
	goto d
cR:
	if h == 3 {
		goto bk
	}
	DW = 61
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(DW)
	rh = 0
	if gZ == 6 {
		goto f4
	}
	ri = rh
f5:
	DX = base.B2i32(O == rh) | ri
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(DX)
	goto d
aJ:
	if uint32(jE&3) <= uint32(h) {
		goto f6
	}
	g2 = -1
	jF = 3
	R = int32(int64(g2<<(uint((jE-h)&jF)%32)) ^ int64(g2))
	DG = R << (uint(h) % 32)
	*(*uint8)(unsafe.Add(a, uint64(b)+972)) = uint8(DG)
	DH = (R ^ int32(base.Ui32(int32(8))>>(uint(h)%32))) << (uint(h) % 32)
	*(*uint8)(unsafe.Add(a, uint64(b)+980)) = uint8(DH)
	c4 = int32(int64(g2<<(uint(h)%32)) ^ int64(g2))
	DI = int32(int64(c4) + int64((R^int32(base.Ui32(int32(15))>>(uint(h)%32)))<<(uint(h)%32)))
	*(*uint8)(unsafe.Add(a, uint64(b)+987)) = uint8(DI)
	q6 = 6
	q7 = c4 & q6
	DJ = int32(int64(q7) + int64((R^int32(base.Ui32(int32(14))>>(uint(h)%32)))<<(uint(h)%32)))
	*(*uint8)(unsafe.Add(a, uint64(b)+986)) = uint8(DJ)
	q8 = 13
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(q8)
	q9 = 5
	ra = c4 & q9
	DK = int32(int64(ra) + int64((R^int32(uint32(q8)>>(uint(h)%32)))<<(uint(h)%32)))
	*(*uint8)(unsafe.Add(a, uint64(b)+985)) = uint8(DK)
	rb = 4
	rc = c4 & rb
	DL = int32(int64(rc) + int64((R^int32(base.Ui32(int32(12))>>(uint(h)%32)))<<(uint(h)%32)))
	*(*uint8)(unsafe.Add(a, uint64(b)+984)) = uint8(DL)
	rd = c4 & jF
	DM = int32(int64(rd) + int64((R^int32(base.Ui32(int32(11))>>(uint(h)%32)))<<(uint(h)%32)))
	*(*uint8)(unsafe.Add(a, uint64(b)+983)) = uint8(DM)
	re = 2
	rf = c4 & re
	DN = int32(int64(rf) + int64((R^int32(base.Ui32(int32(10))>>(uint(h)%32)))<<(uint(h)%32)))
	*(*uint8)(unsafe.Add(a, uint64(b)+982)) = uint8(DN)
	jG = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(jG)
	rg = c4 & jG
	DO = int32(int64(rg) + int64((R^int32(base.Ui32(int32(9))>>(uint(h)%32)))<<(uint(h)%32)))
	*(*uint8)(unsafe.Add(a, uint64(b)+981)) = uint8(DO)
	DP = int32(int64((R^int32(base.Ui32(int32(7))>>(uint(h)%32)))<<(uint(h)%32)) + int64(c4))
	*(*uint8)(unsafe.Add(a, uint64(b)+979)) = uint8(DP)
	DQ = int32(int64((R^int32(uint32(q6)>>(uint(h)%32)))<<(uint(h)%32)) + int64(q7))
	*(*uint8)(unsafe.Add(a, uint64(b)+978)) = uint8(DQ)
	DR = int32(int64((R^int32(uint32(q9)>>(uint(h)%32)))<<(uint(h)%32)) + int64(ra))
	*(*uint8)(unsafe.Add(a, uint64(b)+977)) = uint8(DR)
	DS = int32(int64((R^int32(uint32(rb)>>(uint(h)%32)))<<(uint(h)%32)) + int64(rc))
	*(*uint8)(unsafe.Add(a, uint64(b)+976)) = uint8(DS)
	DT = int32(int64((R^int32(uint32(jF)>>(uint(h)%32)))<<(uint(h)%32)) + int64(rd))
	*(*uint8)(unsafe.Add(a, uint64(b)+975)) = uint8(DT)
	DU = int32(int64((R^int32(uint32(re)>>(uint(h)%32)))<<(uint(h)%32)) + int64(rf))
	*(*uint8)(unsafe.Add(a, uint64(b)+974)) = uint8(DU)
	DV = int32(int64((R^int32(uint32(jG)>>(uint(h)%32)))<<(uint(h)%32)) + int64(rg))
	*(*uint8)(unsafe.Add(a, uint64(b)+973)) = uint8(DV)
	goto d
cP:
	if O != 0 {
		goto f7
	}
	q4 = -1
f8:
	jE = q4
	goto aJ
cQ:
	if O == 0 {
		jE = 1
		goto aJ
	}
	q3 = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = q3
	fO = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fO
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fO
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fO
	bc = fO
	aI = q3
	goto h
f9:
	DC = 11
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(DC)
	DD = int32(8) << (uint(h) % 32)
	*(*uint8)(unsafe.Add(a, uint64(b)+971)) = uint8(DD)
	bO = 3
	if guarded && uint64(base.I64_extend_i32_u(h+1)&bO<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(h+1)&bO<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(h+1)&bO<<1+int64(_consts[122]))) >= 1<<48 {
		panic(oob{})
	}
	DE = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(h+1)&bO<<1)+uint64(_consts[123]))))
	*(*uint16)(unsafe.Add(a, uint64(b)+962)) = uint16(DE)
	if 1073741823 < uint32(l1) {
		goto ga
	}
	d8 = 4
gb:
	if guarded && uint64(base.I64_extend_i32_u(h)<<(uint(bO)%64)|d8+1052062) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(h)<<(uint(bO)%64)|d8+1052062)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(h)<<(uint(bO)%64)|d8+1052062+2)) >= 1<<48 {
		panic(oob{})
	}
	DF = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(h)<<(uint(bO)%64)|d8+1052062))))
	*(*uint16)(unsafe.Add(a, uint64(b)+960)) = uint16(DF)
	goto d
gc:
	Dr = 12
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(Dr)
	E = b + 952
	qL = 0
	*(*uint8)(unsafe.Add(a, uint64(E)+20)) = uint8(qL)
	jC = 1
	Ds = int32(*(*uint8)(unsafe.Add(a, uint64(E)+17)))
	D = Ds & 3
	qM = -1
	am = int32(int64(qM<<(uint(D)%32)) ^ int64(qM))
	jD = int32(int64(int32(uint32(jC)>>(uint(D)%32))<<(uint(jC)%32)<<(uint(D)%32)) | int64(am&jC))
	Dt = int32(*(*uint8)(unsafe.Add(a, uint64(E)+16)))
	if Dt == qL {
		goto gd
	}
	*(*int64)(unsafe.Add(a, uint64(E)+21)) = 1154898448055730689
	do = 16
	Dv = jD + do
	*(*uint8)(unsafe.Add(a, uint64(E)+29)) = uint8(Dv)
	qY = 2
	dT = 1
	Dw = int32(int64(am&qY)+int64(int32(uint32(qY)>>(uint(D)%32))<<(uint(dT)%32)<<(uint(D)%32))) + do
	*(*uint8)(unsafe.Add(a, uint64(E)+30)) = uint8(Dw)
	qZ = 3
	Dx = int32(int64(am&qZ)+int64(int32(uint32(qZ)>>(uint(D)%32))<<(uint(dT)%32)<<(uint(D)%32))) + do
	*(*uint8)(unsafe.Add(a, uint64(E)+31)) = uint8(Dx)
	q0 = 4
	Dy = int32(int64(am&q0)+int64(int32(uint32(q0)>>(uint(D)%32))<<(uint(dT)%32)<<(uint(D)%32))) + do
	*(*uint8)(unsafe.Add(a, uint64(E)+32)) = uint8(Dy)
	q1 = 5
	Dz = int32(int64(am&q1)+int64(int32(uint32(q1)>>(uint(D)%32))<<(uint(dT)%32)<<(uint(D)%32))) + do
	*(*uint8)(unsafe.Add(a, uint64(E)+33)) = uint8(Dz)
	q2 = 6
	DA = int32(int64(am&q2)+int64(int32(uint32(q2)>>(uint(D)%32))<<(uint(dT)%32)<<(uint(D)%32))) + do
	*(*uint8)(unsafe.Add(a, uint64(E)+34)) = uint8(DA)
	DB = int32(int64(int32(base.Ui32(int32(7))>>(uint(D)%32))<<(uint(dT)%32)<<(uint(D)%32))+int64(am)) + do
	*(*uint8)(unsafe.Add(a, uint64(E)+35)) = uint8(DB)
ge:
	goto d
cS:
	if h == 3 {
		goto bj
	}
	Dq = 65
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(Dq)
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(base.B2i32(O == 0))
	goto d
aK:
	if h == 0 {
		goto ae
	}
	qK = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = qK
	fN = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fN
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fN
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fN
	bc = fN
	aI = qK
	goto h
cX:
	if l1&545259520 != 0 {
		goto gf
	}
	qn = l1 & 4194304
	if l1&126976 == 94208 {
		goto gg
	}
	if qn == 0 {
		goto bJ
	}
	qp = 90
	qq = 3
gh:
	fI = 0
	if !guarded && uint64(b+1104)|(m.MemSize.Load()-uint64(b+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fI
	if !guarded && uint64(b+1112)|(m.MemSize.Load()-uint64(b+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fI
	if !guarded && uint64(b+1120)|(m.MemSize.Load()-uint64(b+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fI
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = 0
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = fI
	qr = base.B2i32(1073741823 < uint32(l1))
	*(*uint8)(unsafe.Add(a, uint64(b)+888)) = uint8(qr)
	qs = qq & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+824)) = uint8(qs)
	nA = base.I64_extend_i32_u(l1)
	v8 = qr
	v9 = qs
	wa = qp
	wb = gW
	wc = gY
	wd = gX
	we = 1
	goto ag
cU:
	if h != 3 {
		goto aI
	}
	if 1073741823 < uint32(l1) {
		goto aI
	}
	ql = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = ql
	fG = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fG
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fG
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fG
	bc = fG
	aI = ql
	goto h
cW:
	if h != 3 {
		goto gi
	}
	qj = 0
gj:
	if qj != 0 {
		goto f9
	}
	qk = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = qk
	fF = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fF
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fF
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fF
	bc = fF
	aI = qk
	goto h
cV:
	if base.B2i32(O == 0)&base.B2i32(h != 3) != 0 {
		goto gc
	}
	qi = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = qi
	fE = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fE
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fE
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fE
	bc = fE
	aI = qi
	goto h
cT:
	if O == 0 {
		goto aK
	}
	if h != 1 {
		goto aK
	}
	Do = 66
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(Do)
	goto ae
gi:
	qj = O
	goto gj
gf:
	qm = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = qm
	fH = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fH
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fH
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fH
	nz = fH
	v7 = qm
	goto ah
gg:
	if qn != 0 {
		goto gk
	}
	qo = -2
gl:
	qp = 89
	qq = qo
	goto gh
gk:
	qo = -1
	goto gl
aq:
	if ax != 0 {
		goto gm
	}
	qu = 2
gn:
	*(*uint8)(unsafe.Add(a, uint64(b)+824)) = uint8(qu)
	dn = 86
	A = 0
	qv = int32(uint32(l1)>>18)&32 | int32(uint32(O)>>23) | gZ
	switch qv - 24 {
	case 0:
		W = A
		X = dn
		Y = A
		Z = A
		goto b
	case 1:
		goto gp
	case 2, 3, 4, 34, 66, 67, 68, 98:
		goto gq
	case 5, 69:
		goto gr
	default:
	case 20:
		goto gs
	case 21:
		goto gt
	case 22:
		goto gu
	case 23:
		goto gv
	case 32:
		goto gw
	case 33:
		goto gx
	case 35, 99:
		goto gy
	case 64:
		goto gz
	case 65:
		goto gA
	case 84:
		goto gB
	case 85:
		goto gC
	case 87:
		goto gD
	case 97:
		goto gE
	case 103:
		goto gF
	}
	qF = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = qF
	fK = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fK
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fK
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fK
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = fK
	v6 = qF
	goto ai
gm:
	qu = 3
	goto gn
gG:
	if qE == 58 {
		goto bi
	}
	W = 4
	X = g1
	Y = A
	Z = g0
	goto b
gH:
	W = 1
	X = g1
	Y = A
	Z = g0
	goto b
gE:
	W = 6
	X = dn
	Y = A
	Z = A
	goto b
gA:
	W = 5
	X = dn
	Y = A
	Z = A
	goto b
gz:
	W = 4
	X = dn
	Y = A
	Z = A
	goto b
gx:
	W = 3
	X = dn
	Y = A
	Z = A
	goto b
gw:
	W = 2
	X = dn
	Y = A
	Z = A
	goto b
gp:
	W = 1
	X = dn
	Y = A
	Z = A
	goto b
gy:
	qI = int32(uint32(O) >> 29)
	if ax != 0 {
		goto gI
	}
	if O != 0 {
		goto gJ
	}
	qJ = 248
gK:
	W = qI
	X = 59
	Y = qJ
	Z = 0
	goto b
gr:
	qG = int32(uint32(O) >> 29)
	if ax != 0 {
		goto gL
	}
	if O != 0 {
		goto gM
	}
	qH = 250
gN:
	W = qG
	X = 58
	Y = qH
	Z = A
	goto b
gq:
	g0 = int32(uint32(O) >> 29)
	g1 = 87
	qE = qv & 63
	switch qE - 26 {
	case 0:
		W = A
		X = g1
		Y = A
		Z = g0
		goto b
	case 1:
		goto gH
	default:
		goto gG
	}
gC:
	if ax != 0 {
		goto gO
	}
	qD = 69
gP:
	ff = qD
	goto p
gB:
	if ax != 0 {
		goto gQ
	}
	qC = 70
gR:
	ff = qC
	goto p
gu:
	if ax != 0 {
		goto gS
	}
	qB = 67
gT:
	ff = qB
	goto p
gt:
	if ax != 0 {
		goto gU
	}
	qA = 65
gV:
	ff = qA
	goto p
gs:
	if ax != 0 {
		goto gW
	}
	qz = 68
gX:
	ff = qz
	goto p
gF:
	if ax != 0 {
		goto gY
	}
	qy = 227
gZ:
	W = A
	X = 55
	Y = qy
	Z = A
	goto b
gD:
	if ax != 0 {
		goto g0
	}
	qx = 225
g1:
	v0 = qx
	goto ak
gv:
	if ax != 0 {
		goto g2
	}
	qw = 224
g3:
	v0 = qw
	goto ak
g2:
	qw = 236
	goto g3
g0:
	qx = 237
	goto g1
gY:
	qy = 239
	goto gZ
gW:
	qz = 74
	goto gX
gU:
	qA = 71
	goto gV
gS:
	qB = 73
	goto gT
gQ:
	qC = 76
	goto gR
gO:
	qD = 75
	goto gP
gL:
	fL = 0
	if !guarded && uint64(b+1104)|(m.MemSize.Load()-uint64(b+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fL
	if !guarded && uint64(b+1112)|(m.MemSize.Load()-uint64(b+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fL
	if !guarded && uint64(b+1120)|(m.MemSize.Load()-uint64(b+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fL
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = 0
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = fL
	Dp = int32(*(*uint8)(unsafe.Add(a, uint64(b)+824)))
	kN = l1
	kO = e5
	kP = 1
	kQ = Dp
	kR = qG
	kS = 88
	kT = gW
	kU = A
	kV = gY
	kW = gX
	kX = A
	goto H
gM:
	qH = 251
	goto gN
gI:
	fM = 0
	if !guarded && uint64(b+1104)|(m.MemSize.Load()-uint64(b+1104+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fM
	if !guarded && uint64(b+1112)|(m.MemSize.Load()-uint64(b+1112+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fM
	if !guarded && uint64(b+1120)|(m.MemSize.Load()-uint64(b+1120+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fM
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = 0
	*(*int64)(unsafe.Add(a, uint64(b)+1096)) = fM
	v1 = 3
	v2 = 87
	v3 = A
	v4 = qI
	v5 = 1
	goto aj
gJ:
	qJ = 249
	goto gK
gd:
	*(*uint8)(unsafe.Add(a, uint64(E)+29)) = uint8(jD)
	*(*uint8)(unsafe.Add(a, uint64(E)+21)) = uint8(jD)
	Du = 0
	*(*uint8)(unsafe.Add(a, uint64(E)+28)) = uint8(Du)
	qN = 2
	dS = 1
	qO = int32(int64(am&qN) + int64(int32(uint32(qN)>>(uint(D)%32))<<(uint(dS)%32)<<(uint(D)%32)))
	*(*uint8)(unsafe.Add(a, uint64(E)+30)) = uint8(qO)
	*(*uint8)(unsafe.Add(a, uint64(E)+22)) = uint8(qO)
	qP = 3
	qQ = int32(int64(am&qP) + int64(int32(uint32(qP)>>(uint(D)%32))<<(uint(dS)%32)<<(uint(D)%32)))
	*(*uint8)(unsafe.Add(a, uint64(E)+31)) = uint8(qQ)
	*(*uint8)(unsafe.Add(a, uint64(E)+23)) = uint8(qQ)
	qR = 4
	qS = int32(int64(am&qR) + int64(int32(uint32(qR)>>(uint(D)%32))<<(uint(dS)%32)<<(uint(D)%32)))
	*(*uint8)(unsafe.Add(a, uint64(E)+32)) = uint8(qS)
	*(*uint8)(unsafe.Add(a, uint64(E)+24)) = uint8(qS)
	qT = 5
	qU = int32(int64(am&qT) + int64(int32(uint32(qT)>>(uint(D)%32))<<(uint(dS)%32)<<(uint(D)%32)))
	*(*uint8)(unsafe.Add(a, uint64(E)+33)) = uint8(qU)
	*(*uint8)(unsafe.Add(a, uint64(E)+25)) = uint8(qU)
	qV = 6
	qW = int32(int64(am&qV) + int64(int32(uint32(qV)>>(uint(D)%32))<<(uint(dS)%32)<<(uint(D)%32)))
	*(*uint8)(unsafe.Add(a, uint64(E)+34)) = uint8(qW)
	*(*uint8)(unsafe.Add(a, uint64(E)+26)) = uint8(qW)
	qX = int32(int64(int32(base.Ui32(int32(7))>>(uint(D)%32))<<(uint(dS)%32)<<(uint(D)%32)) + int64(am))
	*(*uint8)(unsafe.Add(a, uint64(E)+35)) = uint8(qX)
	*(*uint8)(unsafe.Add(a, uint64(E)+27)) = uint8(qX)
	goto ge
ga:
	d8 = 6
	goto gb
f7:
	q4 = -2
	goto f8
f6:
	q5 = 0
	if !guarded && uint64(b+1128)|(m.MemSize.Load()-uint64(b+1128+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+1128))) = q5
	fP = 0
	*(*int64)(unsafe.Add(a, uint64(b+1120))) = fP
	*(*int64)(unsafe.Add(a, uint64(b+1112))) = fP
	*(*int64)(unsafe.Add(a, uint64(b+1104))) = fP
	bc = fP
	aI = q5
	goto h
f4:
	ri = 2
	goto f5
f1:
	if O != 0 {
		goto bl
	}
	if guarded && uint64(base.I64_extend_i32_u(h)<<1+1052486) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(h)<<1+1052486)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(h)<<1+1052486+2)) >= 1<<48 {
		panic(oob{})
	}
	D3 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(h)<<1+1052486))))
	*(*uint16)(unsafe.Add(a, uint64(b)+960)) = uint16(D3)
	goto d
f0:
	if O != 0 {
		goto g4
	}
	ea = 1052230
g5:
	if guarded && uint64(base.I64_extend_i32_u(h)<<1+ea) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(h)<<1+ea)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(h)<<1+ea+2)) >= 1<<48 {
		panic(oob{})
	}
	D0 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(h)<<1+ea))))
	*(*uint16)(unsafe.Add(a, uint64(b)+960)) = uint16(D0)
	goto d
fZ:
	if O != 0 {
		goto g6
	}
	d9 = 1052470
g7:
	if guarded && uint64(base.I64_extend_i32_u(h)<<1+d9) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(h)<<1+d9)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(h)<<1+d9+2)) >= 1<<48 {
		panic(oob{})
	}
	DZ = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(h)<<1+d9))))
	*(*uint16)(unsafe.Add(a, uint64(b)+960)) = uint16(DZ)
	goto d
g6:
	d9 = 1052462
	goto g7
g4:
	ea = 1052478
	goto g5
f2:
	eb = 1052272
	goto f3
fH:
	k = b + 88
	H = 0
	yC = m.G0
	ak = yC - 16
	m.G0 = ak
	n = int32(uint32(l1)>>22) & 3
	if guarded && uint64(ak) >= m.MaxMem || !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak)+7)) = uint8(n)
	dU = int32(uint32(l1)>>30) & 1
	if !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak)+8)) = uint8(dU)
	g3 = l1 & 536870912
	jH = 31
	rj = l1 & jH
	rk = int32(uint32(l1)>>16) & jH
	rl = int32(uint32(l1)>>5) & jH
	dV = int32(uint32(l1)>>12) & 15
	if dV == 14 {
		goto g8
	}
	if n != 3 {
		goto g9
	}
	bW = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k))) = bW
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bW
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bW
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bW
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bW
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bW
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bW
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bW
A:
	m.G0 = ak + 16
	f = b + 88
	goto a
g8:
	rm = 0
	if base.B2i32(g3 == rm)&base.B2i32(n == 3) != rm {
		ec = 0
		if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+27)) >= 1<<48 {
			panic(oob{})
		}
		*(*int64)(unsafe.Add(a, uint64(k)+19)) = ec
		*(*uint8)(unsafe.Add(a, uint64(k)+18)) = uint8(dU)
		*(*uint8)(unsafe.Add(a, uint64(k)+17)) = uint8(n)
		*(*uint8)(unsafe.Add(a, uint64(k)+16)) = uint8(dU)
		*(*uint8)(unsafe.Add(a, uint64(k)+15)) = uint8(rk)
		*(*uint8)(unsafe.Add(a, uint64(k)+14)) = uint8(rl)
		*(*uint8)(unsafe.Add(a, uint64(k)+13)) = uint8(rj)
		D4 = 36
		*(*uint8)(unsafe.Add(a, uint64(k)+12)) = uint8(D4)
		rn = 0
		*(*int32)(unsafe.Add(a, uint64(k)+8)) = rn
		*(*int64)(unsafe.Add(a, uint64(k))) = ec
		D5 = 1
		if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+57)) >= 1<<48 {
			panic(oob{})
		}
		*(*uint8)(unsafe.Add(a, uint64(k)+56)) = uint8(D5)
		*(*int64)(unsafe.Add(a, uint64(b+115))) = ec
		*(*int64)(unsafe.Add(a, uint64(b+123))) = ec
		*(*int64)(unsafe.Add(a, uint64(b+131))) = ec
		*(*uint16)(unsafe.Add(a, uint64(b+139))) = uint16(rn)
		D6 = int32(*(*uint16)(unsafe.Add(a, _consts[124])))
		*(*uint16)(unsafe.Add(a, uint64(k)+53)) = uint16(D6)
		goto A
	}
	bP = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k))) = bP
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bP
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bP
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bP
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bP
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bP
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bP
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bP
	goto A
g9:
	if g3 != 0 {
		goto ha
	}
	lG = 0
hb:
	bQ = base.I64_extend_i32_u(dU) | lG
	switch dV {
	case 0, 1, 2, 3:
		goto hc
	case 4:
		goto hd
	case 5, 7:
		goto he
	case 6:
		ef = 1052118
		goto aL
	case 8, 10, 12:
		goto hf
	default:
	}
	bV = 0
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(k))) = bV
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bV
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bV
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bV
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bV
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bV
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bV
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bV
	goto A
ha:
	lG = 2
	goto hb
B:
	if guarded && uint64(k) >= m.MaxMem || !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+36)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+35)) = uint8(hm)
	*(*uint8)(unsafe.Add(a, uint64(k)+34)) = uint8(g7)
	*(*uint8)(unsafe.Add(a, uint64(k)+33)) = uint8(hf)
	*(*uint8)(unsafe.Add(a, uint64(k)+32)) = uint8(g6)
	*(*uint8)(unsafe.Add(a, uint64(k)+31)) = uint8(g8)
	*(*uint8)(unsafe.Add(a, uint64(k)+30)) = uint8(g9)
	*(*uint8)(unsafe.Add(a, uint64(k)+29)) = uint8(hb)
	*(*uint8)(unsafe.Add(a, uint64(k)+28)) = uint8(g5)
	*(*uint8)(unsafe.Add(a, uint64(k)+27)) = uint8(ha)
	*(*uint8)(unsafe.Add(a, uint64(k)+26)) = uint8(hg)
	*(*uint8)(unsafe.Add(a, uint64(k)+25)) = uint8(hh)
	*(*uint8)(unsafe.Add(a, uint64(k)+24)) = uint8(hi)
	*(*uint8)(unsafe.Add(a, uint64(k)+23)) = uint8(hj)
	*(*uint8)(unsafe.Add(a, uint64(k)+22)) = uint8(hk)
	*(*uint8)(unsafe.Add(a, uint64(k)+21)) = uint8(hl)
	*(*uint8)(unsafe.Add(a, uint64(k)+20)) = uint8(hn)
	rS = 0
	*(*uint8)(unsafe.Add(a, uint64(k)+19)) = uint8(rS)
	*(*uint8)(unsafe.Add(a, uint64(k)+18)) = uint8(hc)
	*(*uint8)(unsafe.Add(a, uint64(k)+17)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint64(k)+16)) = uint8(dU)
	*(*uint8)(unsafe.Add(a, uint64(k)+15)) = uint8(rk)
	*(*uint8)(unsafe.Add(a, uint64(k)+14)) = uint8(rl)
	*(*uint8)(unsafe.Add(a, uint64(k)+13)) = uint8(rj)
	*(*uint8)(unsafe.Add(a, uint64(k)+12)) = uint8(g4)
	*(*uint16)(unsafe.Add(a, uint64(k)+10)) = uint16(he)
	*(*uint16)(unsafe.Add(a, uint64(k)+8)) = uint16(hd)
	*(*int64)(unsafe.Add(a, uint64(k))) = fR
	if !guarded && uint64(b+139)|(m.MemSize.Load()-uint64(b+139+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(b+139))) = rS
	lL = 0
	*(*int64)(unsafe.Add(a, uint64(b+132))) = lL
	*(*int64)(unsafe.Add(a, uint64(k)+36)) = lL
	Ec = 1
	if !guarded && uint64(k)|(m.MemSize.Load()-uint64(k+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(k)+56)) = uint8(Ec)
	goto A
aL:
	eg = 1
	e6 = 1
	lH = eg << (uint(base.I64_extend_i32_u((int32(8)<<(uint(n)%32)-e6)&63)) % 64)
	rz = 25
	e7 = int32(16) << (uint(n) % 32) << (uint(rz) % 32) >> (uint(rz) % 32)
	Eb = base.B2i32(e7 < 0)
	if e7 < 0 {
		fQ = lH
		goto aM
	}
	jI = e7 & 127
	if !guarded && uint64(ak)|(m.MemSize.Load()-uint64(ak+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ak)+15)) = uint8(jI)
	lI = -1
	lJ = lH & (lI<<(uint(base.I64_extend_i32_s(e7))%64) ^ lI)
	if e7 < 0 {
		fQ = lJ
		goto aM
	}
	rA = jI
	id = lJ
	jJ = jI
hg:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	rB = jJ << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(ak)+15)) = uint8(rB)
	lK = id<<(uint(base.I64_extend_i32_u(rA))%64) | id
	rC = jJ << 26 >> 25
	if 0 <= rC {
		rA = rB
		id = lK
		jJ = rC
		goto hg
	}
	fQ = lK
aM:
	rD = int32(uint32(g3) >> 29)
	if guarded && uint64(ef+base.I64_extend_i32_u(n+e6)&3<<(uint(eg)%64)) >= m.MaxMem || !guarded && uint64(ef+base.I64_extend_i32_u(n+e6)&3<<(uint(eg)%64))|(m.MemSize.Load()-uint64(ef+base.I64_extend_i32_u(n+e6)&3<<(uint(eg)%64)+2)) >= 1<<48 {
		panic(oob{})
	}
	rE = int32(*(*uint16)(unsafe.Add(a, uint64(ef+base.I64_extend_i32_u(n+e6)&3<<(uint(eg)%64)))))
	jK = int32(1) << (uint(n) % 32)
	rF = -1
	an = int32(int64(rF<<(uint(n)%32)) ^ int64(rF))
	if dU == 0 {
		goto hh
	}
	jL = 6
	aW = 1
	dp = 16
	rQ = 5
	jM = 4
	rR = 3
	jN = 2
	g4 = 71
	fR = fQ
	g5 = int32(int64(jK) | int64(dp))
	g6 = int32(int64(an&jM)+int64((int32(base.Ui32(int32(8))>>(uint(n)%32))|aW)<<(uint(n)%32))) + dp
	g7 = int32(int64(an&jL)+int64((int32(base.Ui32(int32(12))>>(uint(n)%32))|aW)<<(uint(n)%32))) + dp
	g8 = int32(int64(an&rR)+int64((int32(uint32(jL)>>(uint(n)%32))|aW)<<(uint(n)%32))) + dp
	g9 = int32(int64(an&jN)+int64((int32(uint32(jM)>>(uint(n)%32))|aW)<<(uint(n)%32))) + dp
	ha = 7
	hb = int32(int64(an&aW)+int64((int32(uint32(jN)>>(uint(n)%32))|aW)<<(uint(n)%32))) + dp
	hc = rD
	hd = rE
	he = H
	hf = int32(int64(an&rQ)+int64((int32(base.Ui32(int32(10))>>(uint(n)%32))|aW)<<(uint(n)%32))) + dp
	hg = jL
	hh = rQ
	hi = jM
	hj = rR
	hk = jN
	hl = aW
	hm = int32(int64((int32(base.Ui32(int32(14))>>(uint(n)%32))|aW+aW)<<(uint(n)%32)) + int64(int32(15)))
	hn = 0
	goto B
hd:
	ef = 1052042
	goto aL
aN:
	ry = 0
	g4 = rx
	fR = dv
	g5 = ry
	g6 = H
	g7 = H
	g8 = H
	g9 = H
	ha = H
	hb = H
	hc = ru
	hd = rv
	he = rw
	hf = H
	hg = H
	hh = i
	hi = i
	hj = i
	hk = i
	hl = i
	hm = i
	hn = ry
	goto B
hc:
	bT = 3
	bU = 1
	if guarded && uint64(base.I64_extend_i32_u(n)<<(uint(bT)%64)|bQ<<(uint(bU)%64)+1052062) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(n)<<(uint(bT)%64)|bQ<<(uint(bU)%64)+1052062)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(n)<<(uint(bT)%64)|bQ<<(uint(bU)%64)+1052062+2)) >= 1<<48 {
		panic(oob{})
	}
	D9 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(n)<<(uint(bT)%64)|bQ<<(uint(bU)%64)+1052062))))
	if l1&8192 != 0 {
		goto hi
	}
	ee = 1052042
hj:
	if guarded && uint64(base.I64_extend_i32_u(n+1)&bT<<(uint(bU)%64)+ee) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(n+1)&bT<<(uint(bU)%64)+ee)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(n+1)&bT<<(uint(bU)%64)+ee+2)) >= 1<<48 {
		panic(oob{})
	}
	Ea = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(n+1)&bT<<(uint(bU)%64)+ee))))
	if l1&4096 != 0 {
		goto hk
	}
	rt = 3
hl:
	ru = rt
	rv = D9
	rw = Ea
	rx = 19
	goto aN
hf:
	if dV == 8 {
		goto hm
	}
	rr = 2
hn:
	if dV != 12 {
		goto ho
	}
	rs = 0
hp:
	bR = 3
	bS = 1
	if guarded && uint64(base.I64_extend_i32_u(n)<<(uint(bR)%64)|bQ<<(uint(bS)%64)+1051902) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(n)<<(uint(bR)%64)|bQ<<(uint(bS)%64)+1051902)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(n)<<(uint(bR)%64)|bQ<<(uint(bS)%64)+1051902+2)) >= 1<<48 {
		panic(oob{})
	}
	D7 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(n)<<(uint(bR)%64)|bQ<<(uint(bS)%64)+1051902))))
	if dV == 10 {
		goto hq
	}
	ed = 1052042
hr:
	if guarded && uint64(base.I64_extend_i32_u(n+1)&bR<<(uint(bS)%64)+ed) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(n+1)&bR<<(uint(bS)%64)+ed)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(n+1)&bR<<(uint(bS)%64)+ed+2)) >= 1<<48 {
		panic(oob{})
	}
	D8 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(n+1)&bR<<(uint(bS)%64)+ed))))
	ru = rs
	rv = D7
	rw = D8
	rx = 19
	goto aN
he:
	ro = 0
	if dV == 5 {
		goto hs
	}
	rp = ro
ht:
	rq = 0
	g4 = 63
	fR = dv
	g5 = rq
	g6 = H
	g7 = H
	g8 = H
	g9 = H
	ha = H
	hb = H
	hc = base.B2i32(g3 == ro) | rp
	hd = H
	he = H
	hf = H
	hg = H
	hh = i
	hi = i
	hj = i
	hk = i
	hl = i
	hm = i
	hn = rq
	goto B
hs:
	rp = 2
	goto ht
hm:
	rr = 1
	goto hn
ho:
	rs = rr
	goto hp
hq:
	ed = 1052118
	goto hr
hi:
	ee = 1052118
	goto hj
hk:
	rt = 4
	goto hl
hh:
	rG = 6
	c5 = 1
	rH = int32(int64(an&rG) + int64((int32(base.Ui32(int32(12))>>(uint(n)%32))|c5)<<(uint(n)%32)))
	rI = int32(int64(an&5) + int64((int32(base.Ui32(int32(10))>>(uint(n)%32))|c5)<<(uint(n)%32)))
	rJ = 4
	rK = int32(int64(an&rJ) + int64((int32(base.Ui32(int32(8))>>(uint(n)%32))|c5)<<(uint(n)%32)))
	rL = int32(int64(an&3) + int64((int32(uint32(rG)>>(uint(n)%32))|c5)<<(uint(n)%32)))
	rM = 2
	rN = int32(int64(an&rM) + int64((int32(uint32(rJ)>>(uint(n)%32))|c5)<<(uint(n)%32)))
	rO = int32(int64(an&c5) + int64((int32(uint32(rM)>>(uint(n)%32))|c5)<<(uint(n)%32)))
	rP = int32(int64((int32(base.Ui32(int32(14))>>(uint(n)%32))|c5)<<(uint(n)%32)) + int64(an))
	g4 = 71
	fR = fQ
	g5 = jK
	g6 = rK
	g7 = rH
	g8 = rL
	g9 = rN
	ha = rP
	hb = rO
	hc = rD
	hd = rE
	he = H
	hf = rI
	hg = rH
	hh = rI
	hi = rK
	hj = rL
	hk = rN
	hl = rO
	hm = rP
	hn = jK
	goto B
fI:
	lM = b + 88
	m.StepsLeft = d - 1
	Fn18145(m, lM, l1, 0)
	a = m.M
	d = m.StepsLeft
	f = lM
	goto a
fJ:
	e = b + 88
	yD = m.G0
	al = yD - 16
	m.G0 = al
	K = int32(uint32(l1)>>22) & 3
	if guarded && uint64(al) >= m.MaxMem || !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al)+7)) = uint8(K)
	c6 = int32(uint32(l1)>>30) & 1
	if !guarded && uint64(al)|(m.MemSize.Load()-uint64(al+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(al)+8)) = uint8(c6)
	jO = 31
	rT = l1 & jO
	jP = l1 & 2097152
	rU = int32(uint32(jP) >> 21)
	ho = l1 & 2048
	rV = int32(uint32(l1) >> 16)
	rW = rV & jO
	rX = int32(uint32(l1)>>5) & jO
	ay = int32(uint32(l1)>>12) & 15
	if 9 < uint32(ay) {
		goto aO
	}
	if int32(1)<<(uint(ay)%32)&546 == 0 {
		goto aO
	}
	if l1&545259520 == 8388608 {
		goto hu
	}
	bX = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = bX
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bX
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bX
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bX
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bX
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bX
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bX
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bX
j:
	m.G0 = al + 16
	f = b + 88
	goto a
aP:
	lN = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+19)) = lN
	*(*uint8)(unsafe.Add(a, uint64(e)+17)) = uint8(jR)
	*(*uint8)(unsafe.Add(a, uint64(e)+16)) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint64(e)+15)) = uint8(rW)
	*(*uint8)(unsafe.Add(a, uint64(e)+14)) = uint8(rX)
	*(*uint8)(unsafe.Add(a, uint64(e)+13)) = uint8(rT)
	sl = 0
	*(*uint16)(unsafe.Add(a, uint64(e)+10)) = uint16(sl)
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+55)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(e)+53)) = uint16(sl)
	Em = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+56)) = uint8(Em)
	*(*int64)(unsafe.Add(a, uint64(e))) = base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint64(b+115))) = lN
	En = 256
	*(*uint16)(unsafe.Add(a, uint64(b+123))) = uint16(En)
	S = jQ * sj
	*(*uint8)(unsafe.Add(a, uint64(e)+37)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint64(e)+45)) = uint8(S)
	Eo = base.B2i32(ay == 9)
	if ay == 9 {
		goto hv
	}
	sm = base.B2i32(ay == 5)
hw:
	*(*uint8)(unsafe.Add(a, uint64(e)+18)) = uint8(sm)
	if ay == 9 {
		goto hx
	}
	sn = 54
hy:
	*(*uint8)(unsafe.Add(a, uint64(e)+12)) = uint8(sn)
	if ay == 9 {
		goto hz
	}
	so = 0
hA:
	*(*uint16)(unsafe.Add(a, uint64(e)+8)) = uint16(so)
	sp = 1
	Ep = S | sp
	*(*uint8)(unsafe.Add(a, uint64(e)+38)) = uint8(Ep)
	Eq = S | 2
	*(*uint8)(unsafe.Add(a, uint64(e)+39)) = uint8(Eq)
	Er = S | 3
	*(*uint8)(unsafe.Add(a, uint64(e)+40)) = uint8(Er)
	sq = 15
	aH = jQ + sq
	Es = aH&4 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+41)) = uint8(Es)
	Et = aH&5 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+42)) = uint8(Et)
	Eu = aH&6 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+43)) = uint8(Eu)
	Ev = aH&7 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+44)) = uint8(Ev)
	Ew = aH&9 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+46)) = uint8(Ew)
	Ex = aH&10 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+47)) = uint8(Ex)
	Ey = aH&11 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+48)) = uint8(Ey)
	Ez = aH&12 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+49)) = uint8(Ez)
	EA = aH&13 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+50)) = uint8(EA)
	EB = aH&14 + S
	*(*uint8)(unsafe.Add(a, uint64(e)+51)) = uint8(EB)
	EC = aH&sq + S
	*(*uint8)(unsafe.Add(a, uint64(e)+52)) = uint8(EC)
	*(*uint8)(unsafe.Add(a, uint64(al)+4)) = uint8(sp)
	*(*uint8)(unsafe.Add(a, uint64(al)+6)) = uint8(jR)
	goto j
C:
	ie = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e)+19)) = ie
	*(*uint8)(unsafe.Add(a, uint64(e)+18)) = uint8(hu)
	*(*uint8)(unsafe.Add(a, uint64(e)+17)) = uint8(K)
	*(*uint8)(unsafe.Add(a, uint64(e)+16)) = uint8(c6)
	*(*uint8)(unsafe.Add(a, uint64(e)+15)) = uint8(r3)
	*(*uint8)(unsafe.Add(a, uint64(e)+14)) = uint8(rX)
	*(*uint8)(unsafe.Add(a, uint64(e)+13)) = uint8(rT)
	*(*uint8)(unsafe.Add(a, uint64(e)+12)) = uint8(hv)
	*(*uint16)(unsafe.Add(a, uint64(e)+10)) = uint16(hs)
	*(*uint16)(unsafe.Add(a, uint64(e)+8)) = uint16(hr)
	*(*int64)(unsafe.Add(a, uint64(e))) = ie
	sa = 1
	if !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(e)+56)) = uint8(sa)
	*(*uint16)(unsafe.Add(a, uint64(e)+53)) = uint16(ht)
	bj = r4 << (uint(K) % 32)
	sb = -1
	dq = int32(int64(sb<<(uint(K)%32)) ^ int64(sb))
	sc = int32(int64(bj) + int64(dq))
	*(*uint8)(unsafe.Add(a, uint64(e)+52)) = uint8(sc)
	sd = int32(int64(dq&6) + int64(bj))
	*(*uint8)(unsafe.Add(a, uint64(e)+51)) = uint8(sd)
	se = int32(int64(dq&5) + int64(bj))
	*(*uint8)(unsafe.Add(a, uint64(e)+50)) = uint8(se)
	sf = int32(int64(dq&4) + int64(bj))
	*(*uint8)(unsafe.Add(a, uint64(e)+49)) = uint8(sf)
	sg = int32(int64(dq&3) + int64(bj))
	*(*uint8)(unsafe.Add(a, uint64(e)+48)) = uint8(sg)
	sh = int32(int64(dq&2) + int64(bj))
	*(*uint8)(unsafe.Add(a, uint64(e)+47)) = uint8(sh)
	si = int32(int64(dq&sa) + int64(bj))
	*(*uint8)(unsafe.Add(a, uint64(e)+46)) = uint8(si)
	*(*uint8)(unsafe.Add(a, uint64(e)+45)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint64(e)+44)) = uint8(sc)
	*(*uint8)(unsafe.Add(a, uint64(e)+43)) = uint8(sd)
	*(*uint8)(unsafe.Add(a, uint64(e)+42)) = uint8(se)
	*(*uint8)(unsafe.Add(a, uint64(e)+41)) = uint8(sf)
	*(*uint8)(unsafe.Add(a, uint64(e)+40)) = uint8(sg)
	*(*uint8)(unsafe.Add(a, uint64(e)+39)) = uint8(sh)
	*(*uint8)(unsafe.Add(a, uint64(e)+38)) = uint8(si)
	*(*uint8)(unsafe.Add(a, uint64(e)+37)) = uint8(bj)
	Ek = int32(*(*uint8)(unsafe.Add(a, uint64(al)+4)))
	*(*uint8)(unsafe.Add(a, uint64(e)+36)) = uint8(Ek)
	*(*int64)(unsafe.Add(a, uint64(b+115))) = ie
	El = 0
	*(*uint8)(unsafe.Add(a, uint64(b+123))) = uint8(El)
	goto j
hB:
	b4 = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = b4
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = b4
	*(*int64)(unsafe.Add(a, uint64(b+136))) = b4
	*(*int64)(unsafe.Add(a, uint64(b+128))) = b4
	*(*int64)(unsafe.Add(a, uint64(b+120))) = b4
	*(*int64)(unsafe.Add(a, uint64(b+112))) = b4
	*(*int64)(unsafe.Add(a, uint64(b+104))) = b4
	*(*int64)(unsafe.Add(a, uint64(b+96))) = b4
	goto j
aQ:
	b3 = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = b3
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = b3
	*(*int64)(unsafe.Add(a, uint64(b+136))) = b3
	*(*int64)(unsafe.Add(a, uint64(b+128))) = b3
	*(*int64)(unsafe.Add(a, uint64(b+120))) = b3
	*(*int64)(unsafe.Add(a, uint64(b+112))) = b3
	*(*int64)(unsafe.Add(a, uint64(b+104))) = b3
	*(*int64)(unsafe.Add(a, uint64(b+96))) = b3
	goto j
hC:
	if hp == 0 {
		goto hB
	}
	b2 = base.I64_extend_i32_u(K) << 1
	if ay != 0 {
		goto hD
	}
	ej = 1052042
hE:
	if guarded && uint64(b2+ej) >= m.MaxMem || !guarded && uint64(b2+ej)|(m.MemSize.Load()-uint64(b2+ej+2)) >= 1<<48 {
		panic(oob{})
	}
	Ei = int32(*(*uint16)(unsafe.Add(a, uint64(b2+ej))))
	if guarded && uint64(b2) >= m.MaxMem || !guarded && uint64(b2)|(m.MemSize.Load()-uint64(b2+int64(_consts[125]))) >= 1<<48 {
		panic(oob{})
	}
	Ej = int32(*(*uint16)(unsafe.Add(a, uint64(b2)+uint64(_consts[126]))))
	r9 = 0
	hr = Ej
	hs = Ei
	ht = r9
	hu = r9
	hv = 2
	goto C
hF:
	if K != 2 {
		goto hG
	}
	Eh = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	r8 = 0
	hr = r8
	hs = r8
	ht = Eh
	hu = int32(uint32(hp) >> 29)
	hv = 18
	goto C
hH:
	if hp != 0 {
		goto hI
	}
	if guarded && uint64(base.I64_extend_i32_u(K)<<1) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(K)<<1)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(K)<<1+int64(_consts[125]))) >= 1<<48 {
		panic(oob{})
	}
	Eg = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(K)<<1)+uint64(_consts[126]))))
	hq = 0
	hr = Eg
	hs = hq
	ht = hq
	hu = hq
	hv = hq
	goto C
hJ:
	bZ = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = bZ
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bZ
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bZ
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bZ
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bZ
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bZ
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bZ
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bZ
	goto j
hK:
	r5 = 2
	if ay == r5 {
		goto hL
	}
	r6 = r5
hM:
	if ay != 10 {
		goto hN
	}
	r7 = 0
hO:
	if ay == 6 {
		goto hP
	}
	eh = 1052042
hQ:
	if guarded && uint64(base.I64_extend_i32_u(K+1)&3<<1+eh) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(K+1)&3<<1+eh)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(K+1)&3<<1+eh+2)) >= 1<<48 {
		panic(oob{})
	}
	Ee = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(K+1)&3<<1+eh))))
	if hp != 0 {
		goto hR
	}
	ei = 0
hS:
	if guarded && uint64((base.I64_extend_i32_u(c6)|ei)<<1|base.I64_extend_i32_u(K)<<3+1051902) >= m.MaxMem || !guarded && uint64((base.I64_extend_i32_u(c6)|ei)<<1|base.I64_extend_i32_u(K)<<3+1051902)|(m.MemSize.Load()-uint64((base.I64_extend_i32_u(c6)|ei)<<1|base.I64_extend_i32_u(K)<<3+1051902+2)) >= 1<<48 {
		panic(oob{})
	}
	Ef = int32(*(*uint16)(unsafe.Add(a, uint64((base.I64_extend_i32_u(c6)|ei)<<1|base.I64_extend_i32_u(K)<<3+1051902))))
	hr = Ef
	hs = Ee
	ht = 0
	hu = r7
	hv = 19
	goto C
hT:
	bY = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = bY
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = bY
	*(*int64)(unsafe.Add(a, uint64(b+136))) = bY
	*(*int64)(unsafe.Add(a, uint64(b+128))) = bY
	*(*int64)(unsafe.Add(a, uint64(b+120))) = bY
	*(*int64)(unsafe.Add(a, uint64(b+112))) = bY
	*(*int64)(unsafe.Add(a, uint64(b+104))) = bY
	*(*int64)(unsafe.Add(a, uint64(b+96))) = bY
	goto j
aR:
	hp = l1 & 536870912
	Ed = 1
	*(*uint8)(unsafe.Add(a, uint64(al)+4)) = uint8(Ed)
	switch ay {
	case 0, 4:
		goto hC
	default:
		goto hJ
	case 2, 6, 10:
		goto hK
	case 8:
		goto hH
	case 14:
		goto hF
	}
hU:
	if ho != 0 {
		goto hV
	}
	r2 = 0
hW:
	r3 = rW
	r4 = r2 | rU
	goto aR
hX:
	if ho != 0 {
		goto hY
	}
	r0 = 0
hZ:
	if jP != 0 {
		goto h0
	}
	r1 = 0
h1:
	r3 = rV & 15
	r4 = int32(uint32(l1)>>20)&1 | (r0 | r1)
	goto aR
hu:
	if l1&4194304 != 0 {
		goto h2
	}
	rY = 2
	if ho != 0 {
		goto h3
	}
	rZ = 0
h4:
	jQ = 4
	jR = rY
	sj = rZ | rU
	sk = 230
	goto aP
aO:
	switch K - 1 {
	case 0:
		goto hX
	case 1:
		goto hU
	default:
		goto hT
	}
h2:
	if jP != 0 {
		goto aQ
	}
	if c6 == 0 {
		goto aQ
	}
	jQ = 8
	jR = 3
	sj = int32(uint32(ho) >> 11)
	sk = 242
	goto aP
h3:
	rZ = rY
	goto h4
hY:
	r0 = 4
	goto hZ
h0:
	r1 = 2
	goto h1
hV:
	r2 = 2
	goto hW
hL:
	r6 = 1
	goto hM
hN:
	r7 = r6
	goto hO
hP:
	eh = 1052118
	goto hQ
hR:
	ei = 2
	goto hS
hI:
	b0 = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = b0
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = b0
	*(*int64)(unsafe.Add(a, uint64(b+136))) = b0
	*(*int64)(unsafe.Add(a, uint64(b+128))) = b0
	*(*int64)(unsafe.Add(a, uint64(b+120))) = b0
	*(*int64)(unsafe.Add(a, uint64(b+112))) = b0
	*(*int64)(unsafe.Add(a, uint64(b+104))) = b0
	*(*int64)(unsafe.Add(a, uint64(b+96))) = b0
	goto j
hG:
	b1 = 0
	if guarded && uint64(e) >= m.MaxMem || !guarded && uint64(e)|(m.MemSize.Load()-uint64(e+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(e))) = b1
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = b1
	*(*int64)(unsafe.Add(a, uint64(b+136))) = b1
	*(*int64)(unsafe.Add(a, uint64(b+128))) = b1
	*(*int64)(unsafe.Add(a, uint64(b+120))) = b1
	*(*int64)(unsafe.Add(a, uint64(b+112))) = b1
	*(*int64)(unsafe.Add(a, uint64(b+104))) = b1
	*(*int64)(unsafe.Add(a, uint64(b+96))) = b1
	goto j
hD:
	ej = 1052118
	goto hE
hv:
	sm = 2
	goto hw
hx:
	sn = 51
	goto hy
hz:
	so = sk
	goto hA
fK:
	F = b + 88
	yE = m.G0
	a1 = yE - 16
	m.G0 = a1
	if l1&12613632 != 8392704 {
		goto h5
	}
	ek = 0
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F)+19)) = ek
	sr = 2
	*(*uint8)(unsafe.Add(a, uint64(F)+17)) = uint8(sr)
	ED = 18
	*(*uint8)(unsafe.Add(a, uint64(F)+12)) = uint8(ED)
	ss = 0
	*(*int32)(unsafe.Add(a, uint64(F)+8)) = ss
	*(*int64)(unsafe.Add(a, uint64(F))) = ek
	jS = 31
	EE = l1 & jS
	*(*uint8)(unsafe.Add(a, uint64(F)+13)) = uint8(EE)
	if !guarded && uint64(b+115)|(m.MemSize.Load()-uint64(b+115+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+115))) = ek
	if !guarded && uint64(b+123)|(m.MemSize.Load()-uint64(b+123+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+123))) = ek
	if !guarded && uint64(b+131)|(m.MemSize.Load()-uint64(b+131+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+131))) = ek
	if !guarded && uint64(b+139)|(m.MemSize.Load()-uint64(b+139+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+139))) = uint16(ss)
	jT = 1
	EF = int32(uint32(l1)>>29) & jT
	*(*uint8)(unsafe.Add(a, uint64(F)+18)) = uint8(EF)
	st = int32(uint32(l1)>>30) & jT
	*(*uint8)(unsafe.Add(a, uint64(F)+16)) = uint8(st)
	EG = int32(uint32(l1)>>16) & jS
	*(*uint8)(unsafe.Add(a, uint64(F)+15)) = uint8(EG)
	EH = int32(uint32(l1)>>5) & jS
	*(*uint8)(unsafe.Add(a, uint64(F)+14)) = uint8(EH)
	if guarded && uint64(a1) >= m.MaxMem || !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a1)+7)) = uint8(sr)
	if !guarded && uint64(a1)|(m.MemSize.Load()-uint64(a1+9)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(a1)+8)) = uint8(st)
	if !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(F)+56)) = uint8(jT)
	EI = int32(*(*uint16)(unsafe.Add(a, _consts[127])))
	*(*uint16)(unsafe.Add(a, uint64(F)+53)) = uint16(EI)
h6:
	m.G0 = a1 + 16
	f = b + 88
	goto a
h5:
	b5 = 0
	if guarded && uint64(F) >= m.MaxMem || !guarded && uint64(F)|(m.MemSize.Load()-uint64(F+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(F))) = b5
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = b5
	*(*int64)(unsafe.Add(a, uint64(b+136))) = b5
	*(*int64)(unsafe.Add(a, uint64(b+128))) = b5
	*(*int64)(unsafe.Add(a, uint64(b+120))) = b5
	*(*int64)(unsafe.Add(a, uint64(b+112))) = b5
	*(*int64)(unsafe.Add(a, uint64(b+104))) = b5
	*(*int64)(unsafe.Add(a, uint64(b+96))) = b5
	goto h6
ce:
	if l1&536870912 != 0 {
		goto aS
	}
	if l1&30720 != 0 {
		goto aS
	}
	if l1&983040 != 0 {
		goto h7
	}
aS:
	b7 = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = b7
	*(*int64)(unsafe.Add(a, uint64(b+200))) = b7
	*(*int64)(unsafe.Add(a, uint64(b+192))) = b7
	*(*int64)(unsafe.Add(a, uint64(b+184))) = b7
	*(*int64)(unsafe.Add(a, uint64(b+176))) = b7
	*(*int64)(unsafe.Add(a, uint64(b+168))) = b7
	*(*int64)(unsafe.Add(a, uint64(b+160))) = b7
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = b7
	f = b + 152
	goto a
h7:
	lO = b + 968
	sx = 1
	*(*uint8)(unsafe.Add(a, uint64(lO))) = uint8(sx)
	I = base.I32_ctz(e8)
	T = int32(uint32(e8)>>(uint(I+sx)%32)) << (uint(I) % 32)
	*(*uint8)(unsafe.Add(a, uint64(b)+972)) = uint8(T)
	lP = b + 976
	EM = base.B2i32(2 < uint32(I))
	if 2 < uint32(I) {
		goto h8
	}
	sy = 16
h9:
	*(*uint8)(unsafe.Add(a, uint64(lP))) = uint8(sy)
	aX = 3
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(aX)
	lQ = b + 984
	EN = base.B2i32(uint32(aX) < uint32(I))
	if uint32(aX) < uint32(I) {
		goto ia
	}
	sz = 16
ib:
	*(*uint8)(unsafe.Add(a, uint64(lQ))) = uint8(sz)
	yF = *(*int64)(unsafe.Add(a, uint64(b+960)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = yF
	yG = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = yG
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	yH = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = yH
	EO = base.B2i32(1 < uint32(I))
	if 1 < uint32(I) {
		goto ic
	}
	sA = 16
id:
	*(*uint8)(unsafe.Add(a, uint64(b)+975)) = uint8(sA)
	if 1 < uint32(I) {
		goto ie
	}
	sB = 16
ig:
	*(*uint8)(unsafe.Add(a, uint64(b)+974)) = uint8(sB)
	if I != 0 {
		goto ih
	}
	sC = 16
ii:
	*(*uint8)(unsafe.Add(a, uint64(b)+973)) = uint8(sC)
	yI = *(*int64)(unsafe.Add(a, uint64(lO)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = yI
	if uint32(aX) < uint32(I) {
		goto ij
	}
	sD = 16
ik:
	*(*uint8)(unsafe.Add(a, uint64(b)+983)) = uint8(sD)
	if uint32(aX) < uint32(I) {
		goto il
	}
	sE = 16
im:
	*(*uint8)(unsafe.Add(a, uint64(b)+982)) = uint8(sE)
	if uint32(aX) < uint32(I) {
		goto in
	}
	sF = 16
io:
	*(*uint8)(unsafe.Add(a, uint64(b)+981)) = uint8(sF)
	if uint32(aX) < uint32(I) {
		goto ip
	}
	sG = 16
iq:
	*(*uint8)(unsafe.Add(a, uint64(b)+980)) = uint8(sG)
	if 2 < uint32(I) {
		goto ir
	}
	sH = 16
is:
	*(*uint8)(unsafe.Add(a, uint64(b)+979)) = uint8(sH)
	if 2 < uint32(I) {
		goto it
	}
	sI = 16
iu:
	*(*uint8)(unsafe.Add(a, uint64(b)+978)) = uint8(sI)
	if 2 < uint32(I) {
		goto iv
	}
	sJ = 16
iw:
	*(*uint8)(unsafe.Add(a, uint64(b)+977)) = uint8(sJ)
	yJ = *(*int64)(unsafe.Add(a, uint64(lP)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = yJ
	if uint32(aX) < uint32(I) {
		goto ix
	}
	sK = 16
iy:
	*(*uint8)(unsafe.Add(a, uint64(b)+987)) = uint8(sK)
	if uint32(aX) < uint32(I) {
		goto iz
	}
	sL = 16
iA:
	*(*uint8)(unsafe.Add(a, uint64(b)+986)) = uint8(sL)
	if uint32(aX) < uint32(I) {
		goto iB
	}
	sM = 16
iC:
	*(*uint8)(unsafe.Add(a, uint64(b)+985)) = uint8(sM)
	yK = *(*int64)(unsafe.Add(a, uint64(lQ)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = yK
	yL = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = yL
	EP = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(EP)
	f = b + 152
	goto a
h8:
	sy = int32(int64(T) + int64(int32(4)))
	goto h9
ia:
	sz = int32(int64(T) + int64(int32(12)))
	goto ib
ic:
	sA = int32(int64(T) + int64(int32(3)))
	goto id
ie:
	sB = int32(int64(T) + int64(int32(2)))
	goto ig
ih:
	sC = int32(int64(T) + int64(int32(1)))
	goto ii
ij:
	sD = int32(int64(T) + int64(int32(11)))
	goto ik
il:
	sE = int32(int64(T) + int64(int32(10)))
	goto im
in:
	sF = int32(int64(T) + int64(int32(9)))
	goto io
ip:
	sG = int32(int64(T) + int64(int32(8)))
	goto iq
ir:
	sH = int32(int64(T) + int64(int32(7)))
	goto is
it:
	sI = int32(int64(T) + int64(int32(6)))
	goto iu
iv:
	sJ = int32(int64(T) + int64(int32(5)))
	goto iw
ix:
	sK = int32(int64(T) + int64(int32(15)))
	goto iy
iz:
	sL = int32(int64(T) + int64(int32(14)))
	goto iA
iB:
	sM = int32(int64(T) + int64(int32(13)))
	goto iC
iD:
	if l1&790660096 == 771751936 {
		goto bw
	}
	if l1&267912192 == 251659264 {
		goto iE
	}
	if l1&253819904 != 236985344 {
		goto iF
	}
	ur = int32(uint32(l1)>>27)&4 | su&3
	if uint32(ur) < 5 {
		goto bz
	}
	us = 5
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(us)
	zu = *(*int64)(unsafe.Add(a, uint64(b+960)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zu
	zv = *(*int64)(unsafe.Add(a, uint64(b+976)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = zv
	zw = *(*int64)(unsafe.Add(a, uint64(b+984)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = zw
	zx = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = zx
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	zy = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = zy
	Fx = ur - us
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(Fx)
	zz = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = zz
	zA = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = zA
	Fy = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(Fy)
	f = b + 152
	goto a
aT:
	switch hw - 1 {
	case 0:
		goto iG
	case 1:
		goto iH
	case 2:
		goto iI
	default:
	}
	lT = 16
	lU = b + lT
	ig = m.G0
	B = ig - 48
	m.G0 = B
	lV = 0
	if guarded && uint64(B+40) >= m.MaxMem || !guarded && uint64(B+40)|(m.MemSize.Load()-uint64(B+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B+40))) = lV
	if guarded && uint64(B) >= m.MaxMem || !guarded && uint64(B)|(m.MemSize.Load()-uint64(B+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(B)+24)) = 2314601843866147353
	*(*int64)(unsafe.Add(a, uint64(B)+16)) = 1735880461161533969
	*(*int64)(unsafe.Add(a, uint64(B)+8)) = 1157159078456920585
	*(*int64)(unsafe.Add(a, uint64(B))) = 578437695752307201
	*(*int64)(unsafe.Add(a, uint64(B)+32)) = lV
	s7 = az & 1
	if s7 != 0 {
		goto iJ
	}
	dA = 8
iK:
	lW = int64(uint64(dA) >> 1)
	s8 = 2
	el = base.I64_extend_i32_u(int32(uint32(bk&4) >> (uint(s8) % 32)))
	switch bk&3 - s8 {
	case 0:
		goto iL
	case 1:
		goto iM
	default:
	}
	if guarded {
		if uint64(B+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	lX = dA
	dB = el
	cb = B + 32
iN:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	lY = dB + B
	lZ = dB + (B + 16 - dA)
	if uint64(dB) < uint64(dA) {
		goto iO
	}
	em = lZ
iP:
	if guarded && uint64(em) >= m.MaxMem || !guarded && uint64(em)|(m.MemSize.Load()-uint64(em+1)) >= 1<<48 {
		panic(oob{})
	}
	EU = int32(*(*uint8)(unsafe.Add(a, uint64(em))))
	if !guarded && uint64(cb)|(m.MemSize.Load()-uint64(cb+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cb))) = uint8(EU)
	if uint64(dB+2) < uint64(dA) {
		goto iQ
	}
	en = lZ
iR:
	dC = 2
	if guarded && uint64(en+dC) >= m.MaxMem || !guarded && uint64(en+dC)|(m.MemSize.Load()-uint64(en+dC+1)) >= 1<<48 {
		panic(oob{})
	}
	EV = int32(*(*uint8)(unsafe.Add(a, uint64(en+dC))))
	if !guarded && uint64(cb+1)|(m.MemSize.Load()-uint64(cb+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(cb+1))) = uint8(EV)
	l2 = lX - dC
	if l2 != 0 {
		lX = l2
		dB = dB + 4
		cb = cb + dC
		goto iN
	}
aU:
	y0 = *(*int64)(unsafe.Add(a, uint64(B)+40))
	*(*int64)(unsafe.Add(a, uint64(lU)+8)) = y0
	y1 = *(*int64)(unsafe.Add(a, uint64(B)+32))
	*(*int64)(unsafe.Add(a, uint64(lU))) = y1
	ij = 48
	m.G0 = B + ij
	aC = *(*int64)(unsafe.Add(a, uint64(b)+24))
	ik = 8
	cd = *(*int64)(unsafe.Add(a, uint64(b)+16))
	l6 = 56
	il = 16
	im = 24
	l7 = 40
	l8 = 32
	hy = base.I32_wrap_i64(aC<<(uint(il)%64) | int64(uint64(cd)>>(uint(ij)%64)))
	hz = base.I32_wrap_i64(aC<<(uint(ik)%64) | int64(uint64(cd)>>(uint(l6)%64)))
	hA = base.I32_wrap_i64(int64(uint64(aC) >> (uint(im) % 64)))
	hB = base.I32_wrap_i64(int64(uint64(aC) >> (uint(il) % 64)))
	hC = base.I32_wrap_i64(int64(uint64(aC) >> (uint(l8) % 64)))
	hD = base.I32_wrap_i64(aC<<(uint(im)%64) | int64(uint64(cd)>>(uint(l7)%64)))
	hE = base.I32_wrap_i64(int64(uint64(cd) >> (uint(l8) % 64)))
	hF = base.I32_wrap_i64(int64(uint64(aC) >> (uint(l7) % 64)))
	hG = base.I32_wrap_i64(int64(uint64(aC) >> (uint(ij) % 64)))
	hH = base.I32_wrap_i64(int64(uint64(cd) >> (uint(il) % 64)))
	hI = base.I32_wrap_i64(int64(uint64(cd) >> (uint(im) % 64)))
	hJ = base.I32_wrap_i64(int64(uint64(aC) >> (uint(ik) % 64)))
	hK = base.I32_wrap_i64(aC)
	hL = base.I32_wrap_i64(int64(uint64(cd) >> (uint(ik) % 64)))
	hM = base.I32_wrap_i64(cd)
	e9 = base.I32_wrap_i64(int64(uint64(aC) >> (uint(l6) % 64)))
U:
	m0 = b + 976
	td = hE & 255
	te = td - 1
	if uint32(te) <= uint32(td) {
		goto iS
	}
	tf = 0
iT:
	*(*uint8)(unsafe.Add(a, uint64(m0))) = uint8(tf)
	m1 = b + 984
	tg = hC & 255
	th = tg - 1
	if uint32(th) <= uint32(tg) {
		goto iU
	}
	ti = 0
iV:
	*(*uint8)(unsafe.Add(a, uint64(m1))) = uint8(ti)
	ze = *(*int64)(unsafe.Add(a, uint64(b+960)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = ze
	zf = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = zf
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	zg = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = zg
	tj = hI & 255
	tk = tj - 1
	if uint32(tk) <= uint32(tj) {
		goto iW
	}
	tl = 0
iX:
	*(*uint8)(unsafe.Add(a, uint64(b)+975)) = uint8(tl)
	tm = hH & 255
	tn = tm - 1
	if uint32(tn) <= uint32(tm) {
		goto iY
	}
	to = 0
iZ:
	*(*uint8)(unsafe.Add(a, uint64(b)+974)) = uint8(to)
	tp = hL & 255
	tq = tp - 1
	if uint32(tq) <= uint32(tp) {
		goto i0
	}
	tr = 0
i1:
	*(*uint8)(unsafe.Add(a, uint64(b)+973)) = uint8(tr)
	ts = hM & 255
	tt = ts - 1
	if uint32(tt) <= uint32(ts) {
		goto i2
	}
	tu = 0
i3:
	*(*uint8)(unsafe.Add(a, uint64(b)+972)) = uint8(tu)
	zh = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = zh
	tv = hA & 255
	tw = tv - 1
	if uint32(tw) <= uint32(tv) {
		goto i4
	}
	tx = 0
i5:
	*(*uint8)(unsafe.Add(a, uint64(b)+983)) = uint8(tx)
	ty = hB & 255
	tz = ty - 1
	if uint32(tz) <= uint32(ty) {
		goto i6
	}
	tA = 0
i7:
	*(*uint8)(unsafe.Add(a, uint64(b)+982)) = uint8(tA)
	tB = hJ & 255
	tC = tB - 1
	if uint32(tC) <= uint32(tB) {
		goto i8
	}
	tD = 0
i9:
	*(*uint8)(unsafe.Add(a, uint64(b)+981)) = uint8(tD)
	tE = hK & 255
	tF = tE - 1
	if uint32(tF) <= uint32(tE) {
		goto ja
	}
	tG = 0
jb:
	*(*uint8)(unsafe.Add(a, uint64(b)+980)) = uint8(tG)
	tH = hz & 255
	tI = tH - 1
	if uint32(tI) <= uint32(tH) {
		goto jc
	}
	tJ = 0
jd:
	*(*uint8)(unsafe.Add(a, uint64(b)+979)) = uint8(tJ)
	tK = hy & 255
	tL = tK - 1
	if uint32(tL) <= uint32(tK) {
		goto je
	}
	tM = 0
jf:
	*(*uint8)(unsafe.Add(a, uint64(b)+978)) = uint8(tM)
	tN = hD & 255
	tO = tN - 1
	if uint32(tO) <= uint32(tN) {
		goto jg
	}
	tP = 0
jh:
	*(*uint8)(unsafe.Add(a, uint64(b)+977)) = uint8(tP)
	zi = *(*int64)(unsafe.Add(a, uint64(m0)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = zi
	tQ = e9 - 1
	if uint32(tQ) <= uint32(e9) {
		goto ji
	}
	tR = 0
jj:
	*(*uint8)(unsafe.Add(a, uint64(b)+987)) = uint8(tR)
	tS = hG & 255
	tT = tS - 1
	if uint32(tT) <= uint32(tS) {
		goto jk
	}
	tU = 0
jl:
	*(*uint8)(unsafe.Add(a, uint64(b)+986)) = uint8(tU)
	tV = hF & 255
	tW = tV - 1
	if uint32(tW) <= uint32(tV) {
		goto jm
	}
	tX = 0
jn:
	*(*uint8)(unsafe.Add(a, uint64(b)+985)) = uint8(tX)
	zj = *(*int64)(unsafe.Add(a, uint64(m1)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = zj
	zk = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = zk
	Fs = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(Fs)
	f = b + 152
	goto a
jo:
	if l1&12582912 != 0 {
		goto jp
	}
	ER = 14
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(ER)
	yT = *(*int64)(unsafe.Add(a, uint64(b+960)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = yT
	yU = *(*int64)(unsafe.Add(a, uint64(b+976)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = yU
	yV = *(*int64)(unsafe.Add(a, uint64(b+984)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = yV
	yW = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = yW
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	yX = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = yX
	j9 = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(j9)
	ES = int32(uint32(l1)>>12) & j9
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(ES)
	ET = int32(uint32(l1)>>13)&3 + j9
	*(*uint8)(unsafe.Add(a, uint64(b)+971)) = uint8(ET)
	yY = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = yY
	yZ = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = yZ
	f = b + 152
	goto a
cf:
	sN = l1 & 790662144
	if sN == 234881024 {
		goto jo
	}
	if sN != 234883072 {
		goto iD
	}
	bk = int32(uint32(l1) >> 12)
	if bk&3 != 0 {
		goto jq
	}
jr:
	b8 = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = b8
	*(*int64)(unsafe.Add(a, uint64(b+200))) = b8
	*(*int64)(unsafe.Add(a, uint64(b+192))) = b8
	*(*int64)(unsafe.Add(a, uint64(b+184))) = b8
	*(*int64)(unsafe.Add(a, uint64(b+176))) = b8
	*(*int64)(unsafe.Add(a, uint64(b+168))) = b8
	*(*int64)(unsafe.Add(a, uint64(b+160))) = b8
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = b8
	f = b + 152
	goto a
jq:
	if hw != 3 {
		goto aT
	}
	if 1073741823 < uint32(l1) {
		goto aT
	}
	goto jr
cg:
	b9 = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = b9
	*(*int64)(unsafe.Add(a, uint64(b+200))) = b9
	*(*int64)(unsafe.Add(a, uint64(b+192))) = b9
	*(*int64)(unsafe.Add(a, uint64(b+184))) = b9
	*(*int64)(unsafe.Add(a, uint64(b+176))) = b9
	*(*int64)(unsafe.Add(a, uint64(b+168))) = b9
	*(*int64)(unsafe.Add(a, uint64(b+160))) = b9
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = b9
	f = b + 152
	goto a
ch:
	sR = jV
	goto ci
cj:
	sS = jW
	goto ck
cl:
	sT = 0
	goto cm
cn:
	sU = jX
	goto co
cp:
	sV = hx
	goto cq
cr:
	sW = jY
	goto cs
ct:
	sX = jZ
	goto cu
cv:
	sY = j0
	goto cw
cx:
	sZ = j1
	goto cy
cz:
	s0 = j2
	goto cA
cB:
	s1 = j3
	goto cC
cD:
	s2 = j4
	goto cE
cF:
	s3 = j5
	goto cG
cH:
	s4 = j6
	goto cI
cJ:
	s5 = j7
	goto cK
cL:
	s6 = j8
	goto cM
jp:
	ca = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = ca
	*(*int64)(unsafe.Add(a, uint64(b+200))) = ca
	*(*int64)(unsafe.Add(a, uint64(b+192))) = ca
	*(*int64)(unsafe.Add(a, uint64(b+184))) = ca
	*(*int64)(unsafe.Add(a, uint64(b+176))) = ca
	*(*int64)(unsafe.Add(a, uint64(b+168))) = ca
	*(*int64)(unsafe.Add(a, uint64(b+160))) = ca
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = ca
	f = b + 152
	goto a
iI:
	eC = b - -64
	y6 = m.G0
	w = y6 - 48
	m.G0 = w
	if guarded && uint64(w) >= m.MaxMem || !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w)+24)) = 2314601843866147353
	*(*int64)(unsafe.Add(a, uint64(w)+16)) = 1735880461161533969
	*(*int64)(unsafe.Add(a, uint64(w)+8)) = 1157159078456920585
	*(*int64)(unsafe.Add(a, uint64(w))) = 578437695752307201
	mP = 0
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+40)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w)+32)) = mP
	if !guarded && uint64(w)|(m.MemSize.Load()-uint64(w+48)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w)+40)) = mP
	kb = az & 1
	tc = 2
	f1 = base.I64_extend_i32_u(int32(uint32(bk&4) >> (uint(tc) % 32)))
	switch bk&3 - tc {
	case 0, 1:
		goto js
	default:
	}
	if kb != 0 {
		goto jt
	}
	cl = 1
ju:
	if kb != 0 {
		goto jv
	}
	dH = dv
jw:
	if cl&1 == 0 {
		goto aV
	}
	dI = 3
	iI = dH<<1 | f1
	if uint64(iI) < uint64(cl) {
		goto jx
	}
	eG = w + 16 + (iI-cl)<<(uint(dI)%64)
jy:
	if guarded && uint64(eG) >= m.MaxMem || !guarded && uint64(eG)|(m.MemSize.Load()-uint64(eG+8)) >= 1<<48 {
		panic(oob{})
	}
	y9 = *(*int64)(unsafe.Add(a, uint64(eG)))
	if guarded && uint64(w+32+dH<<(uint(dI)%64)) >= m.MaxMem || !guarded && uint64(w+32+dH<<(uint(dI)%64))|(m.MemSize.Load()-uint64(w+32+dH<<(uint(dI)%64)+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(w+32+dH<<(uint(dI)%64)))) = y9
aV:
	zc = *(*int64)(unsafe.Add(a, uint64(w)+40))
	if guarded && uint64(eC) >= m.MaxMem || !guarded && uint64(eC)|(m.MemSize.Load()-uint64(eC+16)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(eC)+8)) = zc
	zd = *(*int64)(unsafe.Add(a, uint64(w)+32))
	*(*int64)(unsafe.Add(a, uint64(eC))) = zd
	iJ = 48
	m.G0 = w + iJ
	aF = *(*int64)(unsafe.Add(a, uint64(b)+72))
	iK = 8
	co = *(*int64)(unsafe.Add(a, uint64(b)+64))
	mX = 56
	iL = 16
	iM = 24
	mY = 40
	mZ = 32
	hy = base.I32_wrap_i64(aF<<(uint(iL)%64) | int64(uint64(co)>>(uint(iJ)%64)))
	hz = base.I32_wrap_i64(aF<<(uint(iK)%64) | int64(uint64(co)>>(uint(mX)%64)))
	hA = base.I32_wrap_i64(int64(uint64(aF) >> (uint(iM) % 64)))
	hB = base.I32_wrap_i64(int64(uint64(aF) >> (uint(iL) % 64)))
	hC = base.I32_wrap_i64(int64(uint64(aF) >> (uint(mZ) % 64)))
	hD = base.I32_wrap_i64(aF<<(uint(iM)%64) | int64(uint64(co)>>(uint(mY)%64)))
	hE = base.I32_wrap_i64(int64(uint64(co) >> (uint(mZ) % 64)))
	hF = base.I32_wrap_i64(int64(uint64(aF) >> (uint(mY) % 64)))
	hG = base.I32_wrap_i64(int64(uint64(aF) >> (uint(iJ) % 64)))
	hH = base.I32_wrap_i64(int64(uint64(co) >> (uint(iL) % 64)))
	hI = base.I32_wrap_i64(int64(uint64(co) >> (uint(iM) % 64)))
	hJ = base.I32_wrap_i64(int64(uint64(aF) >> (uint(iK) % 64)))
	hK = base.I32_wrap_i64(aF)
	hL = base.I32_wrap_i64(int64(uint64(co) >> (uint(iK) % 64)))
	hM = base.I32_wrap_i64(co)
	e9 = base.I32_wrap_i64(int64(uint64(aF) >> (uint(mX) % 64)))
	goto U
iH:
	mp = 48
	mq = b + mp
	fY = 0
	iu = m.G0
	u = iu - mp
	m.G0 = u
	if guarded && uint64(u+40) >= m.MaxMem || !guarded && uint64(u+40)|(m.MemSize.Load()-uint64(u+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u+40))) = fY
	if guarded && uint64(u) >= m.MaxMem || !guarded && uint64(u)|(m.MemSize.Load()-uint64(u+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(u)+24)) = 2314601843866147353
	*(*int64)(unsafe.Add(a, uint64(u)+16)) = 1735880461161533969
	*(*int64)(unsafe.Add(a, uint64(u)+8)) = 1157159078456920585
	*(*int64)(unsafe.Add(a, uint64(u))) = 578437695752307201
	*(*int64)(unsafe.Add(a, uint64(u)+32)) = fY
	ka = az & 1
	if ka != 0 {
		goto jz
	}
	a8 = 2
jA:
	tb = 2
	ew = base.I64_extend_i32_u(int32(uint32(bk&4) >> (uint(tb) % 32)))
	switch bk&3 - tb {
	case 0:
		goto jB
	case 1:
		goto jC
	default:
	}
	mE = 2
	mF = ew << (uint(mE) % 64)
	if guarded {
		if uint64(u+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	iA = u
	iB = u + 16 - a8<<(uint(mE)%64)
	cj = u + 32
	f0 = ew
	mG = a8
jD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mH = iA + mF
	mI = iB + mF
	if uint64(f0) < uint64(a8) {
		goto jE
	}
	ez = mI
jF:
	if guarded && uint64(ez) >= m.MaxMem || !guarded && uint64(ez)|(m.MemSize.Load()-uint64(ez+4)) >= 1<<48 {
		panic(oob{})
	}
	Fq = *(*int32)(unsafe.Add(a, uint64(ez)))
	if !guarded && uint64(cj)|(m.MemSize.Load()-uint64(cj+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cj))) = Fq
	if uint64(f0+2) < uint64(a8) {
		goto jG
	}
	eA = mI
jH:
	eB = 8
	if guarded && uint64(eA+eB) >= m.MaxMem || !guarded && uint64(eA+eB)|(m.MemSize.Load()-uint64(eA+eB+4)) >= 1<<48 {
		panic(oob{})
	}
	Fr = *(*int32)(unsafe.Add(a, uint64(eA+eB)))
	if !guarded && uint64(cj+4)|(m.MemSize.Load()-uint64(cj+4+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(cj+4))) = Fr
	mJ = 16
	mK = mG - 2
	if mK != 0 {
		iA = iA + mJ
		iB = iB + mJ
		cj = cj + eB
		f0 = f0 + 4
		mG = mK
		goto jD
	}
D:
	y4 = *(*int64)(unsafe.Add(a, uint64(u)+40))
	*(*int64)(unsafe.Add(a, uint64(mq)+8)) = y4
	y5 = *(*int64)(unsafe.Add(a, uint64(u)+32))
	*(*int64)(unsafe.Add(a, uint64(mq))) = y5
	m.G0 = u + 48
	aE = *(*int64)(unsafe.Add(a, uint64(b)+56))
	iC = 8
	ck = *(*int64)(unsafe.Add(a, uint64(b)+48))
	mL = 56
	iD = 16
	mM = 48
	iE = 24
	mN = 40
	mO = 32
	hy = base.I32_wrap_i64(aE<<(uint(iD)%64) | int64(uint64(ck)>>(uint(mM)%64)))
	hz = base.I32_wrap_i64(aE<<(uint(iC)%64) | int64(uint64(ck)>>(uint(mL)%64)))
	hA = base.I32_wrap_i64(int64(uint64(aE) >> (uint(iE) % 64)))
	hB = base.I32_wrap_i64(int64(uint64(aE) >> (uint(iD) % 64)))
	hC = base.I32_wrap_i64(int64(uint64(aE) >> (uint(mO) % 64)))
	hD = base.I32_wrap_i64(aE<<(uint(iE)%64) | int64(uint64(ck)>>(uint(mN)%64)))
	hE = base.I32_wrap_i64(int64(uint64(ck) >> (uint(mO) % 64)))
	hF = base.I32_wrap_i64(int64(uint64(aE) >> (uint(mN) % 64)))
	hG = base.I32_wrap_i64(int64(uint64(aE) >> (uint(mM) % 64)))
	hH = base.I32_wrap_i64(int64(uint64(ck) >> (uint(iD) % 64)))
	hI = base.I32_wrap_i64(int64(uint64(ck) >> (uint(iE) % 64)))
	hJ = base.I32_wrap_i64(int64(uint64(aE) >> (uint(iC) % 64)))
	hK = base.I32_wrap_i64(aE)
	hL = base.I32_wrap_i64(int64(uint64(ck) >> (uint(iC) % 64)))
	hM = base.I32_wrap_i64(ck)
	e9 = base.I32_wrap_i64(int64(uint64(aE) >> (uint(mL) % 64)))
	goto U
iG:
	l9 = b + 32
	in = 0
	fS = m.G0
	C = fS - 48
	m.G0 = C
	if guarded && uint64(C+40) >= m.MaxMem || !guarded && uint64(C+40)|(m.MemSize.Load()-uint64(C+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C+40))) = in
	if guarded && uint64(C) >= m.MaxMem || !guarded && uint64(C)|(m.MemSize.Load()-uint64(C+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(C)+24)) = 2314601843866147353
	*(*int64)(unsafe.Add(a, uint64(C)+16)) = 1735880461161533969
	*(*int64)(unsafe.Add(a, uint64(C)+8)) = 1157159078456920585
	*(*int64)(unsafe.Add(a, uint64(C))) = 578437695752307201
	*(*int64)(unsafe.Add(a, uint64(C)+32)) = in
	s9 = az & 1
	if s9 != 0 {
		goto jI
	}
	eq = 4
jJ:
	ma = int64(uint64(eq) >> 1)
	ta = 2
	fT = base.I64_extend_i32_u(int32(uint32(bk&4) >> (uint(ta) % 32)))
	switch bk&3 - ta {
	case 0:
		goto jK
	case 1:
		goto jL
	default:
	}
	mb = 1
	mc = fT << (uint(mb) % 64)
	md = eq << (uint(mb) % 64)
	if guarded {
		if uint64(fS)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
	}
	fU = 0
	fV = mc | C
	fW = C + 16 + (mc - md)
jM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dE = C + 32 + fU
	me = fU + fT
	if uint64(me) < uint64(eq) {
		goto jN
	}
	er = fW
jO:
	if guarded && uint64(er) >= m.MaxMem || !guarded && uint64(er)|(m.MemSize.Load()-uint64(er+2)) >= 1<<48 {
		panic(oob{})
	}
	E4 = int32(*(*uint16)(unsafe.Add(a, uint64(er))))
	if !guarded && uint64(dE)|(m.MemSize.Load()-uint64(dE+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(dE))) = uint16(E4)
	fX = 2
	if uint64(me+fX) < uint64(eq) {
		goto jP
	}
	es = fW
jQ:
	et = 4
	if guarded && uint64(es+et) >= m.MaxMem || !guarded && uint64(es+et)|(m.MemSize.Load()-uint64(es+et+2)) >= 1<<48 {
		panic(oob{})
	}
	E5 = int32(*(*uint16)(unsafe.Add(a, uint64(es+et))))
	if !guarded && uint64(dE+fX)|(m.MemSize.Load()-uint64(dE+fX+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(dE+fX))) = uint16(E5)
	mf = 8
	mg = fU + et
	if md != mg {
		fU = mg
		fV = fV + mf
		fW = fW + mf
		goto jM
	}
aW:
	y2 = *(*int64)(unsafe.Add(a, uint64(C)+40))
	*(*int64)(unsafe.Add(a, uint64(l9)+8)) = y2
	y3 = *(*int64)(unsafe.Add(a, uint64(C)+32))
	*(*int64)(unsafe.Add(a, uint64(l9))) = y3
	m.G0 = C + 48
	aD = *(*int64)(unsafe.Add(a, uint64(b)+40))
	ir = 8
	cf = *(*int64)(unsafe.Add(a, uint64(b)+32))
	ml = 56
	is = 16
	mm = 48
	it = 24
	mn = 40
	mo = 32
	hy = base.I32_wrap_i64(aD<<(uint(is)%64) | int64(uint64(cf)>>(uint(mm)%64)))
	hz = base.I32_wrap_i64(aD<<(uint(ir)%64) | int64(uint64(cf)>>(uint(ml)%64)))
	hA = base.I32_wrap_i64(int64(uint64(aD) >> (uint(it) % 64)))
	hB = base.I32_wrap_i64(int64(uint64(aD) >> (uint(is) % 64)))
	hC = base.I32_wrap_i64(int64(uint64(aD) >> (uint(mo) % 64)))
	hD = base.I32_wrap_i64(aD<<(uint(it)%64) | int64(uint64(cf)>>(uint(mn)%64)))
	hE = base.I32_wrap_i64(int64(uint64(cf) >> (uint(mo) % 64)))
	hF = base.I32_wrap_i64(int64(uint64(aD) >> (uint(mn) % 64)))
	hG = base.I32_wrap_i64(int64(uint64(aD) >> (uint(mm) % 64)))
	hH = base.I32_wrap_i64(int64(uint64(cf) >> (uint(is) % 64)))
	hI = base.I32_wrap_i64(int64(uint64(cf) >> (uint(it) % 64)))
	hJ = base.I32_wrap_i64(int64(uint64(aD) >> (uint(ir) % 64)))
	hK = base.I32_wrap_i64(aD)
	hL = base.I32_wrap_i64(int64(uint64(cf) >> (uint(ir) % 64)))
	hM = base.I32_wrap_i64(cf)
	e9 = base.I32_wrap_i64(int64(uint64(aD) >> (uint(ml) % 64)))
	goto U
iJ:
	dA = lT
	goto iK
iM:
	if s7 != 0 {
		goto jR
	}
	l4 = 2
jS:
	ih = el << (uint(l4) % 64)
	if guarded {
		if uint64(B|ih) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ig)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
	}
	ii = dv
	cc = B | ih
	a3 = B + 16 | ih
jT:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	as = B + 32 + ii
	if !guarded && uint64(cc)|(m.MemSize.Load()-uint64(cc+1)) >= 1<<48 {
		panic(oob{})
	}
	E0 = int32(*(*uint8)(unsafe.Add(a, uint64(cc))))
	if !guarded && uint64(as)|(m.MemSize.Load()-uint64(as+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(as))) = uint8(E0)
	a4 = 1
	if guarded && uint64(a3) >= m.MaxMem || !guarded && uint64(a3)|(m.MemSize.Load()-uint64(a3+1)) >= 1<<48 {
		panic(oob{})
	}
	E1 = int32(*(*uint8)(unsafe.Add(a, uint64(a3))))
	if !guarded && uint64(as+a4)|(m.MemSize.Load()-uint64(as+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(as+a4))) = uint8(E1)
	ep = 2
	if !guarded && uint64(cc+a4)|(m.MemSize.Load()-uint64(cc+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	E2 = int32(*(*uint8)(unsafe.Add(a, uint64(cc+a4))))
	if !guarded && uint64(as+ep)|(m.MemSize.Load()-uint64(as+ep+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(as+ep))) = uint8(E2)
	if !guarded && uint64(a3+a4)|(m.MemSize.Load()-uint64(a3+a4+1)) >= 1<<48 {
		panic(oob{})
	}
	E3 = int32(*(*uint8)(unsafe.Add(a, uint64(a3+a4))))
	if !guarded && uint64(as+3)|(m.MemSize.Load()-uint64(as+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(as+3))) = uint8(E3)
	l5 = ii + 4
	if lW<<1 != l5 {
		ii = l5
		cc = cc + ep
		a3 = a3 + ep
		goto jT
	}
	goto aU
iL:
	if guarded {
		if uint64(el|B) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(ig)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
	}
	eo = 0
jU:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ar = B + 32 + eo
	dD = eo + (el | B)
	if !guarded && uint64(dD)|(m.MemSize.Load()-uint64(dD+1)) >= 1<<48 {
		panic(oob{})
	}
	EW = int32(*(*uint8)(unsafe.Add(a, uint64(dD))))
	if !guarded && uint64(ar)|(m.MemSize.Load()-uint64(ar+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ar))) = uint8(EW)
	dc = eo + (B + 16 | el)
	if guarded && uint64(dc) >= m.MaxMem || !guarded && uint64(dc)|(m.MemSize.Load()-uint64(dc+1)) >= 1<<48 {
		panic(oob{})
	}
	EX = int32(*(*uint8)(unsafe.Add(a, uint64(dc))))
	if !guarded && uint64(ar+1)|(m.MemSize.Load()-uint64(ar+1+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ar+1))) = uint8(EX)
	a2 = 2
	if !guarded && uint64(dD+a2)|(m.MemSize.Load()-uint64(dD+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	EY = int32(*(*uint8)(unsafe.Add(a, uint64(dD+a2))))
	if !guarded && uint64(ar+a2)|(m.MemSize.Load()-uint64(ar+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ar+a2))) = uint8(EY)
	if !guarded && uint64(dc+a2)|(m.MemSize.Load()-uint64(dc+a2+1)) >= 1<<48 {
		panic(oob{})
	}
	EZ = int32(*(*uint8)(unsafe.Add(a, uint64(dc+a2))))
	if !guarded && uint64(ar+3)|(m.MemSize.Load()-uint64(ar+3+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(ar+3))) = uint8(EZ)
	l3 = eo + 4
	if lW<<1 != l3 {
		eo = l3
		goto jU
	}
	goto aU
iO:
	em = lY
	goto iP
iQ:
	en = lY
	goto iR
jR:
	l4 = 3
	goto jS
jI:
	eq = 8
	goto jJ
jL:
	mi = 2
	if s9 != 0 {
		goto jV
	}
	mj = 1
jW:
	ip = fT << (uint(mj) % 64) << 1
	if guarded {
		if uint64(C+ip) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fS)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
	}
	a6 = C + 16 + ip
	ce = C + ip
	iq = in
jX:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	au = C + 32 + iq
	if !guarded && uint64(ce)|(m.MemSize.Load()-uint64(ce+2)) >= 1<<48 {
		panic(oob{})
	}
	Fa = int32(*(*uint16)(unsafe.Add(a, uint64(ce))))
	if !guarded && uint64(au)|(m.MemSize.Load()-uint64(au+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(au))) = uint16(Fa)
	a7 = 2
	if guarded && uint64(a6) >= m.MaxMem || !guarded && uint64(a6)|(m.MemSize.Load()-uint64(a6+2)) >= 1<<48 {
		panic(oob{})
	}
	Fb = int32(*(*uint16)(unsafe.Add(a, uint64(a6))))
	if !guarded && uint64(au+a7)|(m.MemSize.Load()-uint64(au+a7+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(au+a7))) = uint16(Fb)
	ev = 4
	if !guarded && uint64(ce+a7)|(m.MemSize.Load()-uint64(ce+a7+2)) >= 1<<48 {
		panic(oob{})
	}
	Fc = int32(*(*uint16)(unsafe.Add(a, uint64(ce+a7))))
	if !guarded && uint64(au+ev)|(m.MemSize.Load()-uint64(au+ev+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(au+ev))) = uint16(Fc)
	if !guarded && uint64(a6+a7)|(m.MemSize.Load()-uint64(a6+a7+2)) >= 1<<48 {
		panic(oob{})
	}
	Fd = int32(*(*uint16)(unsafe.Add(a, uint64(a6+a7))))
	if !guarded && uint64(au+6)|(m.MemSize.Load()-uint64(au+6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(au+6))) = uint16(Fd)
	mk = iq + 8
	if ma<<(uint(mi)%64) != mk {
		a6 = a6 + ev
		ce = ce + ev
		iq = mk
		goto jX
	}
	goto aW
jK:
	io = fT << 1
	if guarded {
		if uint64(io|C) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(fS)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
	}
	eu = 0
jY:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	at = C + 32 + eu
	dF = eu + (io | C)
	if !guarded && uint64(dF)|(m.MemSize.Load()-uint64(dF+2)) >= 1<<48 {
		panic(oob{})
	}
	E6 = int32(*(*uint16)(unsafe.Add(a, uint64(dF))))
	if !guarded && uint64(at)|(m.MemSize.Load()-uint64(at+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(at))) = uint16(E6)
	dd = eu + (io | (C + 16))
	if guarded && uint64(dd) >= m.MaxMem || !guarded && uint64(dd)|(m.MemSize.Load()-uint64(dd+2)) >= 1<<48 {
		panic(oob{})
	}
	E7 = int32(*(*uint16)(unsafe.Add(a, uint64(dd))))
	if !guarded && uint64(at+2)|(m.MemSize.Load()-uint64(at+2+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(at+2))) = uint16(E7)
	a5 = 4
	if !guarded && uint64(dF+a5)|(m.MemSize.Load()-uint64(dF+a5+2)) >= 1<<48 {
		panic(oob{})
	}
	E8 = int32(*(*uint16)(unsafe.Add(a, uint64(dF+a5))))
	if !guarded && uint64(at+a5)|(m.MemSize.Load()-uint64(at+a5+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(at+a5))) = uint16(E8)
	if !guarded && uint64(dd+a5)|(m.MemSize.Load()-uint64(dd+a5+2)) >= 1<<48 {
		panic(oob{})
	}
	E9 = int32(*(*uint16)(unsafe.Add(a, uint64(dd+a5))))
	if !guarded && uint64(at+6)|(m.MemSize.Load()-uint64(at+6+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(at+6))) = uint16(E9)
	mh = eu + 8
	if ma<<2 != mh {
		eu = mh
		goto jY
	}
	goto aW
jN:
	er = fV
	goto jO
jP:
	es = fV
	goto jQ
jV:
	mj = mi
	goto jW
jz:
	a8 = 4
	goto jA
jC:
	my = ew << (uint(base.I64_extend_i32_u(az)&1) % 64)
	if ka != 0 {
		goto jZ
	}
	iz = fY
j0:
	if a8&2 == 0 {
		goto D
	}
	dg = u + 32 + iz<<3
	ci = (iz + my) << 2
	if guarded && uint64(u+ci) >= m.MaxMem || !guarded && uint64(u+ci)|(m.MemSize.Load()-uint64(u+ci+4)) >= 1<<48 {
		panic(oob{})
	}
	Fo = *(*int32)(unsafe.Add(a, uint64(u+ci)))
	if guarded && uint64(dg) >= m.MaxMem || !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dg))) = Fo
	if guarded && uint64(u+16+ci) >= m.MaxMem || !guarded && uint64(u+16+ci)|(m.MemSize.Load()-uint64(u+16+ci+4)) >= 1<<48 {
		panic(oob{})
	}
	Fp = *(*int32)(unsafe.Add(a, uint64(u+16+ci)))
	if !guarded && uint64(dg)|(m.MemSize.Load()-uint64(dg+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(dg)+4)) = Fp
	goto D
jB:
	mr = 0
	if ka != 0 {
		goto j1
	}
	iw = mr
j2:
	if a8&2 == 0 {
		goto D
	}
	mx = 2
	df = u + 32 + iw<<(uint(mx)%64)
	cg = (iw | ew) << (uint(mx) % 64)
	if guarded && uint64(u+cg) >= m.MaxMem || !guarded && uint64(u+cg)|(m.MemSize.Load()-uint64(u+cg+4)) >= 1<<48 {
		panic(oob{})
	}
	Fi = *(*int32)(unsafe.Add(a, uint64(u+cg)))
	if guarded && uint64(df) >= m.MaxMem || !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(df))) = Fi
	if guarded && uint64(u+16+cg) >= m.MaxMem || !guarded && uint64(u+16+cg)|(m.MemSize.Load()-uint64(u+16+cg+4)) >= 1<<48 {
		panic(oob{})
	}
	Fj = *(*int32)(unsafe.Add(a, uint64(u+16+cg)))
	if !guarded && uint64(df)|(m.MemSize.Load()-uint64(df+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(df)+4)) = Fj
	goto D
j1:
	ms = 2
	mt = 16
	iv = ew << (uint(ms) % 64)
	if guarded {
		if uint64(iv|u) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(iu)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
	}
	mu = mr
	ex = 0
j3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	av = u + 32 + ex
	dG = ex + (iv | u)
	if !guarded && uint64(dG)|(m.MemSize.Load()-uint64(dG+4)) >= 1<<48 {
		panic(oob{})
	}
	Fe = *(*int32)(unsafe.Add(a, uint64(dG)))
	if !guarded && uint64(av)|(m.MemSize.Load()-uint64(av+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(av))) = Fe
	fZ = 4
	de = ex + (iv | (u + mt))
	if guarded && uint64(de) >= m.MaxMem || !guarded && uint64(de)|(m.MemSize.Load()-uint64(de+4)) >= 1<<48 {
		panic(oob{})
	}
	Ff = *(*int32)(unsafe.Add(a, uint64(de)))
	if !guarded && uint64(av+fZ)|(m.MemSize.Load()-uint64(av+fZ+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(av+fZ))) = Ff
	a9 = 8
	if !guarded && uint64(dG+a9)|(m.MemSize.Load()-uint64(dG+a9+4)) >= 1<<48 {
		panic(oob{})
	}
	Fg = *(*int32)(unsafe.Add(a, uint64(dG+a9)))
	if !guarded && uint64(av+a9)|(m.MemSize.Load()-uint64(av+a9+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(av+a9))) = Fg
	if !guarded && uint64(de+a9)|(m.MemSize.Load()-uint64(de+a9+4)) >= 1<<48 {
		panic(oob{})
	}
	Fh = *(*int32)(unsafe.Add(a, uint64(de+a9)))
	if !guarded && uint64(av+12)|(m.MemSize.Load()-uint64(av+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(av+12))) = Fh
	mv = mu + fZ
	mw = ex + 16
	if a8<<(uint(ms)%64)&mt != mw {
		mu = mv
		ex = mw
		goto j3
	}
	iw = mv
	goto j2
jZ:
	mz = 2
	mA = 16
	ix = my << (uint(mz) % 64)
	if guarded {
		if uint64(u|ix) >= m.MaxMem {
			panic(oob{})
		}
		if uint64(iu)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
	}
	iy = 0
	ba = u + mA | ix
	ch = u | ix
	mB = fY
j4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aw = u + 32 + iy
	if !guarded && uint64(ch)|(m.MemSize.Load()-uint64(ch+4)) >= 1<<48 {
		panic(oob{})
	}
	Fk = *(*int32)(unsafe.Add(a, uint64(ch)))
	if !guarded && uint64(aw)|(m.MemSize.Load()-uint64(aw+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aw))) = Fk
	bb = 4
	if guarded && uint64(ba) >= m.MaxMem || !guarded && uint64(ba)|(m.MemSize.Load()-uint64(ba+4)) >= 1<<48 {
		panic(oob{})
	}
	Fl = *(*int32)(unsafe.Add(a, uint64(ba)))
	if !guarded && uint64(aw+bb)|(m.MemSize.Load()-uint64(aw+bb+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aw+bb))) = Fl
	ey = 8
	if !guarded && uint64(ch+bb)|(m.MemSize.Load()-uint64(ch+bb+4)) >= 1<<48 {
		panic(oob{})
	}
	Fm = *(*int32)(unsafe.Add(a, uint64(ch+bb)))
	if !guarded && uint64(aw+ey)|(m.MemSize.Load()-uint64(aw+ey+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aw+ey))) = Fm
	if !guarded && uint64(ba+bb)|(m.MemSize.Load()-uint64(ba+bb+4)) >= 1<<48 {
		panic(oob{})
	}
	Fn = *(*int32)(unsafe.Add(a, uint64(ba+bb)))
	if !guarded && uint64(aw+12)|(m.MemSize.Load()-uint64(aw+12+4)) >= 1<<48 {
		panic(oob{})
	}
	*(*int32)(unsafe.Add(a, uint64(aw+12))) = Fn
	mC = mB + 2
	mD = iy + 16
	if a8<<(uint(mz)%64)&mA != mD {
		iy = mD
		ba = ba + ey
		ch = ch + ey
		mB = mC
		goto j4
	}
	iz = mC
	goto j0
jE:
	ez = mH
	goto jF
jG:
	eA = mH
	goto jH
js:
	if kb != 0 {
		goto j5
	}
	mW = 0
j6:
	*(*int64)(unsafe.Add(a, uint64(w)+32)) = mW
	goto aV
jt:
	cl = 2
	goto ju
jv:
	mQ = 3
	mR = f1 << (uint(mQ) % 64)
	if guarded {
		if uint64(w+32) >= m.MaxMem {
			panic(oob{})
		}
	}
	f2 = f1
	iF = w
	cm = w + 32
	mS = dv
	iG = w + 16 - cl<<(uint(mQ)%64)
j7:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	mT = iF + mR
	mU = iG + mR
	if uint64(f2) < uint64(cl) {
		goto j8
	}
	eD = mU
j9:
	if guarded && uint64(eD) >= m.MaxMem || !guarded && uint64(eD)|(m.MemSize.Load()-uint64(eD+8)) >= 1<<48 {
		panic(oob{})
	}
	y7 = *(*int64)(unsafe.Add(a, uint64(eD)))
	if !guarded && uint64(cm)|(m.MemSize.Load()-uint64(cm+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cm))) = y7
	if uint64(f2+2) < uint64(cl) {
		goto ka
	}
	eE = mU
kb:
	eF = 16
	if guarded && uint64(eE+eF) >= m.MaxMem || !guarded && uint64(eE+eF)|(m.MemSize.Load()-uint64(eE+eF+8)) >= 1<<48 {
		panic(oob{})
	}
	y8 = *(*int64)(unsafe.Add(a, uint64(eE+eF)))
	if !guarded && uint64(cm+8)|(m.MemSize.Load()-uint64(cm+8+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(cm+8))) = y8
	mV = 32
	iH = mS + 2
	if cl&2 != iH {
		f2 = f2 + 4
		iF = iF + mV
		cm = cm + eF
		mS = iH
		iG = iG + mV
		goto j7
	}
	dH = iH
	goto jw
j8:
	eD = mT
	goto j9
ka:
	eE = mT
	goto kb
jx:
	eG = w + iI<<(uint(dI)%64)
	goto jy
j5:
	cn = f1 << 3
	if guarded && uint64(cn|(w+16)) >= m.MaxMem || !guarded && uint64(cn|(w+16))|(m.MemSize.Load()-uint64(cn|(w+16)+8)) >= 1<<48 {
		panic(oob{})
	}
	za = *(*int64)(unsafe.Add(a, uint64(cn|(w+16))))
	*(*int64)(unsafe.Add(a, uint64(w)+40)) = za
	if guarded && uint64(w|cn) >= m.MaxMem || !guarded && uint64(w|cn)|(m.MemSize.Load()-uint64(w|cn+8)) >= 1<<48 {
		panic(oob{})
	}
	zb = *(*int64)(unsafe.Add(a, uint64(w|cn)))
	mW = zb
	goto j6
iS:
	tf = te
	goto iT
iU:
	ti = th
	goto iV
iW:
	tl = tk
	goto iX
iY:
	to = tn
	goto iZ
i0:
	tr = tq
	goto i1
i2:
	tu = tt
	goto i3
i4:
	tx = tw
	goto i5
i6:
	tA = tz
	goto i7
i8:
	tD = tC
	goto i9
ja:
	tG = tF
	goto jb
jc:
	tJ = tI
	goto jd
je:
	tM = tL
	goto jf
jg:
	tP = tO
	goto jh
ji:
	tR = tQ
	goto jj
jk:
	tU = tT
	goto jl
jm:
	tX = tW
	goto jn
iE:
	if l1&2048 != 0 {
		goto kc
	}
	hN = int32(uint32(l1) >> 12)
	tY = 49152
	if hN&1&base.B2i32(l1&tY != tY) == 0 {
		goto kd
	}
	Ft = 20
	*(*uint8)(unsafe.Add(a, uint64(b)+964)) = uint8(Ft)
	kc = 1
	kd = int32(uint32(l1)>>29) & kc
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(kd)
	m2 = b + 888
	bl = sw&31 | sv<<5
	zl = m.G0
	g = zl - 192
	m.G0 = g
	m3 = base.I64_extend_i32_u(bl)
	ab = m3 & 255
	switch int32(uint32(hN&14)>>(uint(kc)%32)) - kc {
	case 0:
		goto ke
	case 1:
		goto kf
	case 2:
		goto kg
	case 3:
		goto kh
	case 4:
		goto ki
	case 5:
		goto kj
	case 6:
		goto kk
	default:
	}
	ke = 32
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(ke)
	tZ = ke
	kf = ke
	iN = ab
kl:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	t0 = kf << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(t0)
	m4 = iN<<(uint(base.I64_extend_i32_u(tZ))%64) | iN
	t1 = kf << 26 >> 25
	if 0 <= t1 {
		tZ = t0
		kf = t1
		iN = m4
		goto kl
	}
	*(*int64)(unsafe.Add(a, uint64(g)+8)) = m4
	ac = g + 8
e:
	dh = ac + 8
	Fu = 1
	if guarded && uint64(dh) >= m.MaxMem || !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(dh))) = uint8(Fu)
	if guarded && uint64(ac) >= m.MaxMem || !guarded && uint64(ac)|(m.MemSize.Load()-uint64(ac+8)) >= 1<<48 {
		panic(oob{})
	}
	zm = *(*int64)(unsafe.Add(a, uint64(ac)))
	*(*int64)(unsafe.Add(a, uint64(m2))) = zm
	if !guarded && uint64(dh)|(m.MemSize.Load()-uint64(dh+8)) >= 1<<48 {
		panic(oob{})
	}
	zn = *(*int64)(unsafe.Add(a, uint64(dh)))
	*(*int64)(unsafe.Add(a, uint64(b+896))) = zn
km:
	m.G0 = g + 192
	Fv = int32(*(*uint8)(unsafe.Add(a, uint64(b)+896)))
	if Fv != 0 {
		goto kn
	}
	cr = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cr
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cr
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cr
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cr
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cr
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cr
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cr
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cr
	f = b + 152
	goto a
kc:
	cp = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cp
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cp
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cp
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cp
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cp
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cp
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cp
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cp
	f = b + 152
	goto a
kd:
	cq = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cq
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cq
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cq
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cq
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cq
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cq
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cq
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cq
	f = b + 152
	goto a
kk:
	if hN&1 == 0 {
		goto ko
	}
	if kd&1 == 0 {
		goto kp
	}
	if az&1 == 0 {
		goto kq
	}
	nn = 56
	no = 4611686018427387904
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+176)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+168)) = ab<<48&17732923532771328 | ((0-int64(uint64(ab)>>6)&1)&4593671619917905920 | (ab<<(uint(nn)%64)&no | m3<<(uint(nn)%64)&int64(-9223372036854775807-1))) ^ no
	ac = g + 168
	goto e
kj:
	uh = 32
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(uh)
	if hN&1 != 0 {
		goto kr
	}
	na = ab<<8 | 255
ks:
	ui = 32
	kq = uh
	iT = na
kt:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	uj = kq << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(uj)
	nb = iT<<(uint(base.I64_extend_i32_u(ui))%64) | iT
	uk = kq << 26 >> 25
	if 0 <= uk {
		ui = uj
		kq = uk
		iT = nb
		goto kt
	}
	*(*int64)(unsafe.Add(a, uint64(g)+104)) = nb
	ac = g + 104
	goto e
ki:
	ko = 16
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(ko)
	ue = ko
	kp = ko
	iS = ab << 8
ku:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	uf = kp << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(uf)
	m9 = iS<<(uint(base.I64_extend_i32_u(ue))%64) | iS
	ug = kp << 26 >> 25
	if 0 <= ug {
		ue = uf
		kp = ug
		iS = m9
		goto ku
	}
	*(*int64)(unsafe.Add(a, uint64(g)+88)) = m9
	ac = g + 88
	goto e
kh:
	km = 16
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(km)
	ub = km
	kn = km
	iR = ab
kv:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	uc = kn << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(uc)
	m8 = iR<<(uint(base.I64_extend_i32_u(ub))%64) | iR
	ud = kn << 26 >> 25
	if 0 <= ud {
		ub = uc
		kn = ud
		iR = m8
		goto kv
	}
	*(*int64)(unsafe.Add(a, uint64(g)+72)) = m8
	ac = g + 72
	goto e
kg:
	kk = 32
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(kk)
	t8 = kk
	kl = kk
	iQ = ab << 24
kw:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	t9 = kl << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(t9)
	m7 = iQ<<(uint(base.I64_extend_i32_u(t8))%64) | iQ
	ua = kl << 26 >> 25
	if 0 <= ua {
		t8 = t9
		kl = ua
		iQ = m7
		goto kw
	}
	*(*int64)(unsafe.Add(a, uint64(g)+56)) = m7
	ac = g + 56
	goto e
kf:
	ki = 32
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(ki)
	t5 = ki
	kj = ki
	iP = ab << 16
kx:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	t6 = kj << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(t6)
	m6 = iP<<(uint(base.I64_extend_i32_u(t5))%64) | iP
	t7 = kj << 26 >> 25
	if 0 <= t7 {
		t5 = t6
		kj = t7
		iP = m6
		goto kx
	}
	*(*int64)(unsafe.Add(a, uint64(g)+40)) = m6
	ac = g + 40
	goto e
ke:
	kg = 32
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(kg)
	t2 = kg
	kh = kg
	iO = ab << 8
ky:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	t3 = kh << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(t3)
	m5 = iO<<(uint(base.I64_extend_i32_u(t2))%64) | iO
	t4 = kh << 26 >> 25
	if 0 <= t4 {
		t2 = t3
		kh = t4
		iO = m5
		goto ky
	}
	*(*int64)(unsafe.Add(a, uint64(g)+24)) = m5
	ac = g + 24
	goto e
kr:
	na = ab<<16 | 65535
	goto ks
ko:
	if kd&1 != 0 {
		goto kz
	}
	kr = 8
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(kr)
	ul = kr
	ks = kr
	iU = ab
kA:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	um = ks << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(um)
	nk = iU<<(uint(base.I64_extend_i32_u(ul))%64) | iU
	un = ks << 26 >> 25
	if 0 <= un {
		ul = um
		ks = un
		iU = nk
		goto kA
	}
	*(*int64)(unsafe.Add(a, uint64(g)+120)) = nk
	ac = g + 120
	goto e
kz:
	if bl&2 != 0 {
		goto kB
	}
	nc = 0
kC:
	if bl&1 != 0 {
		goto kD
	}
	nd = 0
kE:
	if bl&4 != 0 {
		goto kF
	}
	ne = 0
kG:
	if bl&8 != 0 {
		goto kH
	}
	nf = 0
kI:
	if bl&16 != 0 {
		goto kJ
	}
	ng = 0
kK:
	if bl&32 != 0 {
		goto kL
	}
	nh = 0
kM:
	if bl&64 != 0 {
		goto kN
	}
	ni = 0
kO:
	if base.I32_extend8_s(bl) < 0 {
		goto kP
	}
	nj = 0
kQ:
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+144)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(g)+136)) = nc | nd | ne | nf | ng | nh | ni | nj
	ac = g + 136
	goto e
kB:
	nc = 65280
	goto kC
kD:
	nd = 255
	goto kE
kF:
	ne = 16711680
	goto kG
kH:
	nf = 4278190080
	goto kI
kJ:
	ng = 1095216660480
	goto kK
kL:
	nh = 280375465082880
	goto kM
kN:
	ni = 71776119061217280
	goto kO
kP:
	nj = -72057594037927936
	goto kQ
kp:
	kt = 32
	if guarded && uint64(g) >= m.MaxMem || !guarded && uint64(g)|(m.MemSize.Load()-uint64(g+192)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(kt)
	uo = kt
	ku = kt
	iV = ab<<57>>63&1040187392 | (ab<<19&33030144 | ab<<24&3221225472) ^ 1073741824
kR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	up = ku << 1 & 126
	*(*uint8)(unsafe.Add(a, uint64(g)+191)) = uint8(up)
	nl = iV<<(uint(base.I64_extend_i32_u(uo))%64) | iV
	uq = ku << 26 >> 25
	if 0 <= uq {
		uo = up
		ku = uq
		iV = nl
		goto kR
	}
	*(*int64)(unsafe.Add(a, uint64(g)+152)) = nl
	ac = g + 152
	goto e
kq:
	nm = 0
	*(*int64)(unsafe.Add(a, uint64(m2))) = nm
	*(*int64)(unsafe.Add(a, uint64(b+896))) = nm
	goto km
kn:
	zo = *(*int64)(unsafe.Add(a, uint64(b+960)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zo
	zp = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = zp
	zq = *(*int64)(unsafe.Add(a, uint64(b+976)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = zq
	zr = *(*int64)(unsafe.Add(a, uint64(b+984)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = zr
	zs = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = zs
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	zt = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = zt
	np = *(*int64)(unsafe.Add(a, uint64(b)+888))
	*(*int64)(unsafe.Add(a, uint64(b)+952)) = np
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = np
	Fw = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(Fw)
	f = b + 152
	goto a
iF:
	cs = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cs
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cs
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cs
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cs
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cs
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cs
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cs
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cs
	f = b + 152
	goto a
b4:
	ut = 0
	if guarded && uint64(b+984) >= m.MaxMem || !guarded && uint64(b+984)|(m.MemSize.Load()-uint64(b+984+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+984))) = uint16(ut)
	f3 = 0
	if guarded && uint64(b+976) >= m.MaxMem || !guarded && uint64(b+976)|(m.MemSize.Load()-uint64(b+976+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+976))) = f3
	if guarded && uint64(b+968) >= m.MaxMem || !guarded && uint64(b+968)|(m.MemSize.Load()-uint64(b+968+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+968))) = f3
	if guarded && uint64(b+960) >= m.MaxMem || !guarded && uint64(b+960)|(m.MemSize.Load()-uint64(b+960+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+960))) = f3
	e0 = f3
	fo = ut
	goto o
b5:
	fa = 27
	goto b6
b9:
	if l1&4198400 != 4194304 {
		goto kS
	}
	FA = kw & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(FA)
	fb = 29
	fc = i
	goto q
kT:
	Fz = 3
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(Fz)
	fb = fa
	fc = kv
	goto q
aX:
	uE = 0
	if !guarded && uint64(b+984)|(m.MemSize.Load()-uint64(b+984+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+984))) = uint16(uE)
	f5 = 0
	*(*int64)(unsafe.Add(a, uint64(b+976))) = f5
	*(*int64)(unsafe.Add(a, uint64(b+968))) = f5
	*(*int64)(unsafe.Add(a, uint64(b+960))) = f5
	e0 = f5
	fo = uE
	goto o
kU:
	if hO == 0 {
		goto kT
	}
	goto aX
kV:
	uC = 2
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(uC)
	if 1073741823 < uint32(l1) {
		goto kW
	}
	uD = 0
kX:
	fb = fa
	fc = int32(uint32(hO)>>12) | uD
	goto q
b7:
	if kw&1 != 0 {
		goto kY
	}
	uz = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+760)) = uint8(uz)
	if hO != 0 {
		goto kZ
	}
	uA = 0
k0:
	if 1073741823 < uint32(l1) {
		goto k1
	}
	uB = 0
k2:
	fb = fa
	fc = int32(uint32(kx)>>(uint(uz)%32)) | uA | uB
	goto q
b8:
	switch kx {
	case 0:
		goto kV
	case 1:
		goto kU
	default:
		goto aX
	}
ca:
	uw = 4
	goto cb
cc:
	ux = 8
	goto cd
kY:
	uy = 0
	if !guarded && uint64(b+984)|(m.MemSize.Load()-uint64(b+984+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+984))) = uint16(uy)
	f4 = 0
	*(*int64)(unsafe.Add(a, uint64(b+976))) = f4
	*(*int64)(unsafe.Add(a, uint64(b+968))) = f4
	*(*int64)(unsafe.Add(a, uint64(b+960))) = f4
	e0 = f4
	fo = uy
	goto o
kZ:
	uA = 2
	goto k0
k1:
	uB = 4
	goto k2
kW:
	uD = uC
	goto kX
kS:
	uF = 0
	if !guarded && uint64(b+984)|(m.MemSize.Load()-uint64(b+984+2)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint16)(unsafe.Add(a, uint64(b+984))) = uint16(uF)
	f6 = 0
	*(*int64)(unsafe.Add(a, uint64(b+976))) = f6
	*(*int64)(unsafe.Add(a, uint64(b+968))) = f6
	*(*int64)(unsafe.Add(a, uint64(b+960))) = f6
	e0 = f6
	fo = uF
	goto o
b2:
	if l1&4128768 != 0 {
		goto b3
	}
	goto ao
bP:
	if l1&12582912 != 0 {
		goto k3
	}
	uI = int32(uint32(l1)>>12)&31 - 4
	if uint32(uI) <= 3 {
		goto k4
	}
	cv = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cv
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cv
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cv
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cv
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cv
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cv
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cv
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cv
	f = b + 280
	goto a
k3:
	cu = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cu
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cu
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cu
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cu
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cu
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cu
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cu
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cu
	f = b + 280
	goto a
k4:
	eH = 0
	*(*int64)(unsafe.Add(a, uint64(b+306))) = eH
	*(*int64)(unsafe.Add(a, uint64(b+314))) = eH
	*(*int64)(unsafe.Add(a, uint64(b+322))) = eH
	uJ = 0
	*(*int32)(unsafe.Add(a, uint64(b+329))) = uJ
	*(*int64)(unsafe.Add(a, uint64(b)+298)) = eH
	*(*uint8)(unsafe.Add(a, uint64(b)+297)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+296)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(b)+295)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint64(b)+294)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint64(b)+293)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint64(b)+288)) = uJ
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = eH
	FB = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(FB)
	FC = uI | 32
	*(*uint8)(unsafe.Add(a, uint64(b)+292)) = uint8(FC)
	FD = int32(*(*uint16)(unsafe.Add(a, _consts[128])))
	*(*uint16)(unsafe.Add(a, uint64(b)+333)) = uint16(FD)
	f = b + 280
	goto a
k5:
	if l1&-2052096 != -832536576 {
		goto k6
	}
	if l1&16384 != 0 {
		goto k7
	}
	kz = int32(*(*uint16)(unsafe.Add(a, _consts[129])))
	switch int32(uint32(l1)>>10)&3 - 1 {
	case 0:
		goto k8
	case 1:
		goto k9
	case 2:
		goto la
	default:
		hQ = kz
		hR = 47
		goto v
	}
lb:
	dW = int32(uint32(l1)>>12) & 31
	if uint32(dW) <= 2 {
		goto lc
	}
	cz = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cz
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cz
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cz
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cz
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cz
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cz
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cz
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cz
	f = b + 280
	goto a
bQ:
	if uH != 1579681792 {
		goto k5
	}
	if l1&12582912 == 0 {
		goto lb
	}
	cw = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cw
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cw
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cw
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cw
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cw
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cw
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cw
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cw
	f = b + 280
	goto a
bR:
	cx = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cx
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cx
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cx
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cx
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cx
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cx
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cx
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cx
	f = b + 280
	goto a
bY:
	cy = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cy
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cy
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cy
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cy
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cy
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cy
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cy
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cy
	f = b + 280
	goto a
bX:
	du = 46
	goto l
bW:
	du = 44
	goto l
bV:
	du = 43
	goto l
bU:
	du = 41
	goto l
bT:
	du = 40
	goto l
bS:
	du = 39
	goto l
bZ:
	eJ = 1052414
	goto b0
lc:
	eK = 0
	*(*int64)(unsafe.Add(a, uint64(b+306))) = eK
	*(*int64)(unsafe.Add(a, uint64(b+314))) = eK
	*(*int64)(unsafe.Add(a, uint64(b+322))) = eK
	uM = 0
	*(*int32)(unsafe.Add(a, uint64(b+329))) = uM
	*(*int64)(unsafe.Add(a, uint64(b)+298)) = eK
	*(*uint8)(unsafe.Add(a, uint64(b)+297)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+296)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(b)+295)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint64(b)+294)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint64(b)+293)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint64(b)+288)) = uM
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = eK
	FG = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(FG)
	FH = int32(base.Ui32(int32(2959909)) >> (uint(dW<<3) % 32))
	*(*uint8)(unsafe.Add(a, uint64(b)+292)) = uint8(FH)
	if guarded && uint64(base.I64_extend_i32_u(dW)<<3) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(dW)<<3)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(dW)<<3+int64(_consts[130]))) >= 1<<48 {
		panic(oob{})
	}
	f7 = *(*int64)(unsafe.Add(a, uint64(base.I64_extend_i32_u(dW)<<3)+uint64(_consts[131])))
	if guarded && uint64(f7) >= m.MaxMem || !guarded && uint64(f7)|(m.MemSize.Load()-uint64(f7+2)) >= 1<<48 {
		panic(oob{})
	}
	FI = int32(*(*uint16)(unsafe.Add(a, uint64(f7))))
	*(*uint16)(unsafe.Add(a, uint64(b)+333)) = uint16(FI)
	f = b + 280
	goto a
ld:
	if l1&-8355840 != -838860800 {
		goto le
	}
	uO = int32(uint32(l1)>>21) & 3
	if 1 < uint32(uO) {
		goto bH
	}
	eN = 0
	*(*int64)(unsafe.Add(a, uint64(b+308))) = eN
	*(*int64)(unsafe.Add(a, uint64(b+316))) = eN
	*(*int64)(unsafe.Add(a, uint64(b+324))) = eN
	kB = 0
	*(*uint8)(unsafe.Add(a, uint64(b+332))) = uint8(kB)
	*(*int64)(unsafe.Add(a, uint64(b)+300)) = eN
	*(*uint8)(unsafe.Add(a, uint64(b)+298)) = uint8(kB)
	*(*uint8)(unsafe.Add(a, uint64(b)+297)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+296)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(b)+295)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint64(b)+294)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint64(b)+293)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint64(b)+288)) = kB
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = eN
	FR = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(FR)
	if uO != 0 {
		goto lf
	}
	uP = 82
lg:
	*(*uint8)(unsafe.Add(a, uint64(b)+292)) = uint8(uP)
	FS = int32(*(*uint16)(unsafe.Add(a, _consts[132])))
	*(*uint16)(unsafe.Add(a, uint64(b)+333)) = uint16(FS)
	FT = int32(uint32(l1)>>10) & 31
	*(*uint8)(unsafe.Add(a, uint64(b)+299)) = uint8(FT)
	f = b + 280
	goto a
lh:
	eL = 0
	*(*int64)(unsafe.Add(a, uint64(b+306))) = eL
	*(*int64)(unsafe.Add(a, uint64(b+314))) = eL
	*(*int64)(unsafe.Add(a, uint64(b+322))) = eL
	uN = 0
	*(*int32)(unsafe.Add(a, uint64(b+329))) = uN
	*(*int64)(unsafe.Add(a, uint64(b)+298)) = eL
	*(*uint8)(unsafe.Add(a, uint64(b)+297)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+296)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(b)+295)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint64(b)+294)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint64(b)+293)) = uint8(dr)
	FK = 49
	*(*uint8)(unsafe.Add(a, uint64(b)+292)) = uint8(FK)
	*(*int32)(unsafe.Add(a, uint64(b)+288)) = uN
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = eL
	FL = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(FL)
	FM = int32(*(*uint16)(unsafe.Add(a, _consts[129])))
	*(*uint16)(unsafe.Add(a, uint64(b)+333)) = uint16(FM)
	f = b + 280
	goto a
k6:
	if l1&-4096 != -826245120 {
		goto ld
	}
	if l1&3072 == 0 {
		goto lh
	}
	cA = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cA
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cA
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cA
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cA
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cA
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cA
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cA
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cA
	f = b + 280
	goto a
k7:
	cB = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cB
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cB
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cB
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cB
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cB
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cB
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cB
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cB
	f = b + 280
	goto a
la:
	FJ = int32(*(*uint16)(unsafe.Add(a, _consts[132])))
	hQ = FJ
	hR = 84
	goto v
k9:
	hQ = kz
	hR = 50
	goto v
k8:
	hQ = kz
	hR = 48
	goto v
li:
	cC = 0
	*(*int64)(unsafe.Add(a, uint64(b+336))) = cC
	*(*int64)(unsafe.Add(a, uint64(b+328))) = cC
	*(*int64)(unsafe.Add(a, uint64(b+320))) = cC
	*(*int64)(unsafe.Add(a, uint64(b+312))) = cC
	*(*int64)(unsafe.Add(a, uint64(b+304))) = cC
	*(*int64)(unsafe.Add(a, uint64(b+296))) = cC
	*(*int64)(unsafe.Add(a, uint64(b+288))) = cC
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = cC
	f = b + 280
	goto a
le:
	if l1&-2097152 != -830472192 {
		goto li
	}
	eM = 0
	*(*int64)(unsafe.Add(a, uint64(b+308))) = eM
	*(*int64)(unsafe.Add(a, uint64(b+316))) = eM
	*(*int64)(unsafe.Add(a, uint64(b+324))) = eM
	kA = 0
	*(*uint8)(unsafe.Add(a, uint64(b+332))) = uint8(kA)
	*(*int64)(unsafe.Add(a, uint64(b)+300)) = eM
	*(*uint8)(unsafe.Add(a, uint64(b)+298)) = uint8(kA)
	*(*uint8)(unsafe.Add(a, uint64(b)+297)) = uint8(c8)
	*(*uint8)(unsafe.Add(a, uint64(b)+296)) = uint8(c7)
	*(*uint8)(unsafe.Add(a, uint64(b)+295)) = uint8(ds)
	*(*uint8)(unsafe.Add(a, uint64(b)+294)) = uint8(dt)
	*(*uint8)(unsafe.Add(a, uint64(b)+293)) = uint8(dr)
	FN = 85
	*(*uint8)(unsafe.Add(a, uint64(b)+292)) = uint8(FN)
	*(*int32)(unsafe.Add(a, uint64(b)+288)) = kA
	*(*int64)(unsafe.Add(a, uint64(b)+280)) = eM
	FO = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+336)) = uint8(FO)
	FP = int32(*(*uint16)(unsafe.Add(a, _consts[132])))
	*(*uint16)(unsafe.Add(a, uint64(b)+333)) = uint16(FP)
	FQ = int32(uint32(l1)>>10) & 63
	*(*uint8)(unsafe.Add(a, uint64(b)+299)) = uint8(FQ)
	f = b + 280
	goto a
lf:
	uP = 83
	goto lg
bL:
	cD = 0
	if guarded && uint64(b+400) >= m.MaxMem || !guarded && uint64(b+400)|(m.MemSize.Load()-uint64(b+400+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+400))) = cD
	if guarded && uint64(b+392) >= m.MaxMem || !guarded && uint64(b+392)|(m.MemSize.Load()-uint64(b+392+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+392))) = cD
	if guarded && uint64(b+384) >= m.MaxMem || !guarded && uint64(b+384)|(m.MemSize.Load()-uint64(b+384+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+384))) = cD
	if guarded && uint64(b+376) >= m.MaxMem || !guarded && uint64(b+376)|(m.MemSize.Load()-uint64(b+376+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+376))) = cD
	if guarded && uint64(b+368) >= m.MaxMem || !guarded && uint64(b+368)|(m.MemSize.Load()-uint64(b+368+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+368))) = cD
	if guarded && uint64(b+360) >= m.MaxMem || !guarded && uint64(b+360)|(m.MemSize.Load()-uint64(b+360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+360))) = cD
	if guarded && uint64(b+352) >= m.MaxMem || !guarded && uint64(b+352)|(m.MemSize.Load()-uint64(b+352+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+352))) = cD
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+352)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+344)) = cD
	f = b + 344
	goto a
bM:
	cE = 0
	if guarded && uint64(b+400) >= m.MaxMem || !guarded && uint64(b+400)|(m.MemSize.Load()-uint64(b+400+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+400))) = cE
	if guarded && uint64(b+392) >= m.MaxMem || !guarded && uint64(b+392)|(m.MemSize.Load()-uint64(b+392+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+392))) = cE
	if guarded && uint64(b+384) >= m.MaxMem || !guarded && uint64(b+384)|(m.MemSize.Load()-uint64(b+384+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+384))) = cE
	if guarded && uint64(b+376) >= m.MaxMem || !guarded && uint64(b+376)|(m.MemSize.Load()-uint64(b+376+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+376))) = cE
	if guarded && uint64(b+368) >= m.MaxMem || !guarded && uint64(b+368)|(m.MemSize.Load()-uint64(b+368+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+368))) = cE
	if guarded && uint64(b+360) >= m.MaxMem || !guarded && uint64(b+360)|(m.MemSize.Load()-uint64(b+360+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+360))) = cE
	if guarded && uint64(b+352) >= m.MaxMem || !guarded && uint64(b+352)|(m.MemSize.Load()-uint64(b+352+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+352))) = cE
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+352)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b)+344)) = cE
	f = b + 344
	goto a
bN:
	uT = 30
	goto bO
aY:
	u2 = base.B2i32(1073741823 < uint32(l1))
	if guarded && uint64(b) >= m.MaxMem || !guarded && uint64(b)|(m.MemSize.Load()-uint64(b+697)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(b)+696)) = uint8(u2)
	kF = int32(uint32(l1)>>10) & 3
	*(*uint8)(unsafe.Add(a, uint64(b)+632)) = uint8(kF)
	if u0 != 0 {
		goto V
	}
	if kF != 3 {
		goto V
	}
	if 1073741823 < uint32(l1) {
		goto V
	}
	cH = 0
	*(*int64)(unsafe.Add(a, uint64(b+272))) = cH
	*(*int64)(unsafe.Add(a, uint64(b+264))) = cH
	*(*int64)(unsafe.Add(a, uint64(b+256))) = cH
	*(*int64)(unsafe.Add(a, uint64(b+248))) = cH
	*(*int64)(unsafe.Add(a, uint64(b+240))) = cH
	*(*int64)(unsafe.Add(a, uint64(b+232))) = cH
	*(*int64)(unsafe.Add(a, uint64(b+224))) = cH
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = cH
	f = b + 216
	goto a
u:
	if uW != 0 {
		goto lj
	}
	uZ = 24
lk:
	kE = hS
	u0 = uX
	u1 = uZ
	goto aY
I:
	if uW != 0 {
		goto ll
	}
	uY = 26
lm:
	kE = kD
	u0 = 0
	u1 = uY
	goto aY
bC:
	kD = 4
	goto I
bE:
	kD = 3
	goto I
bD:
	hS = 4
	goto u
bF:
	hS = 3
	goto u
bG:
	hS = 2
	goto u
ll:
	uY = 25
	goto lm
lj:
	uZ = 23
	goto lk
V:
	kG = 31
	F0 = l1 & kG
	u3 = int32(uint32(l1)>>16) & kG
	F1 = int32(uint32(l1)>>5) & kG
	dJ = 0
	*(*int64)(unsafe.Add(a, uint64(b+244))) = dJ
	*(*int64)(unsafe.Add(a, uint64(b+252))) = dJ
	*(*int64)(unsafe.Add(a, uint64(b+260))) = dJ
	kH = 0
	*(*int32)(unsafe.Add(a, uint64(b+267))) = kH
	*(*int64)(unsafe.Add(a, uint64(b)+236)) = dJ
	*(*uint8)(unsafe.Add(a, uint64(b)+235)) = uint8(kE)
	if uG == kH {
		iW = dJ
		kI = kH
		goto aZ
	}
	if u3 != 31 {
		iW = dJ
		kI = 2
		goto aZ
	}
	if 1073741823 < uint32(l1) {
		goto ln
	}
	nq = 3
lo:
	iW = base.I64_extend_i32_u(kE) << (uint(nq) % 64)
	kI = 1
aZ:
	*(*uint8)(unsafe.Add(a, uint64(b)+234)) = uint8(kI)
	*(*uint8)(unsafe.Add(a, uint64(b)+233)) = uint8(kF)
	*(*uint8)(unsafe.Add(a, uint64(b)+232)) = uint8(u2)
	*(*uint8)(unsafe.Add(a, uint64(b)+231)) = uint8(u3)
	*(*uint8)(unsafe.Add(a, uint64(b)+230)) = uint8(F1)
	*(*uint8)(unsafe.Add(a, uint64(b)+229)) = uint8(F0)
	*(*uint8)(unsafe.Add(a, uint64(b)+228)) = uint8(u1)
	*(*int32)(unsafe.Add(a, uint64(b)+224)) = 0
	*(*int64)(unsafe.Add(a, uint64(b)+216)) = iW
	F2 = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+272)) = uint8(F2)
	f = b + 216
	goto a
ln:
	nq = 4
	goto lo
bA:
	F3 = int32(*(*uint8)(unsafe.Add(a, uint64(b)+760)))
	kK = 0
	kL = F3
	iX = 0
	goto an
bB:
	kK = 2
	kL = kJ
	iX = 0
	goto an
lp:
	nr = m.G0
	G = nr - 48
	m.G0 = G
	ns = 0
	if guarded && uint64(G+40) >= m.MaxMem || !guarded && uint64(G+40)|(m.MemSize.Load()-uint64(G+40+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G+40))) = ns
	if guarded && uint64(G) >= m.MaxMem || !guarded && uint64(G)|(m.MemSize.Load()-uint64(G+32)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(G)+24)) = 2314601843866147353
	*(*int64)(unsafe.Add(a, uint64(G)+16)) = 1735880461161533969
	*(*int64)(unsafe.Add(a, uint64(G)+8)) = 1157159078456920585
	*(*int64)(unsafe.Add(a, uint64(G))) = 578437695752307201
	*(*int64)(unsafe.Add(a, uint64(G)+32)) = ns
	u7 = az & 1
	if u7 != 0 {
		goto lq
	}
	nt = 8
lr:
	if u7 != 0 {
		goto ls
	}
	fd = 8
lt:
	if guarded {
		if uint64(nr)+uint64(_consts[101]) >= m.MaxMem {
			panic(oob{})
		}
	}
	bm = u6
	dK = dv
lu:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	F5 = base.B2i32(uint32(bm) < uint32(fd))
	if uint32(bm) < uint32(fd) {
		goto lv
	}
	eP = G + 16
lw:
	if uint32(bm) < uint32(fd) {
		goto lx
	}
	fe = fd
ly:
	if guarded && uint64(eP+base.I64_extend_i32_u(bm-fe)) >= m.MaxMem || !guarded && uint64(eP+base.I64_extend_i32_u(bm-fe))|(m.MemSize.Load()-uint64(eP+base.I64_extend_i32_u(bm-fe)+1)) >= 1<<48 {
		panic(oob{})
	}
	F6 = int32(*(*uint8)(unsafe.Add(a, uint64(eP+base.I64_extend_i32_u(bm-fe)))))
	if !guarded && uint64(G+32+dK)|(m.MemSize.Load()-uint64(G+32+dK+1)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(G+32+dK))) = uint8(F6)
	if 14 < uint64(dK) {
		goto lz
	}
	nu = dK + 1
	if uint64(nu) < uint64(nt) {
		bm = bm + 1
		dK = nu
		goto lu
	}
lz:
	zB = *(*int64)(unsafe.Add(a, uint64(G)+40))
	*(*int64)(unsafe.Add(a, uint64(b)+8)) = zB
	zC = *(*int64)(unsafe.Add(a, uint64(G)+32))
	*(*int64)(unsafe.Add(a, uint64(b))) = zC
	m.G0 = G + 48
	eQ = *(*int64)(unsafe.Add(a, uint64(b)))
	eR = *(*int64)(unsafe.Add(a, uint64(b)+8))
	P = b + 952
	u8 = 0
	*(*uint8)(unsafe.Add(a, uint64(P)+18)) = uint8(u8)
	u9 = base.I32_wrap_i64(int64(uint64(eR) >> 56))
	va = u9 - 1
	if uint32(va) <= uint32(u9) {
		goto lA
	}
	vb = u8
lB:
	*(*uint8)(unsafe.Add(a, uint64(P)+35)) = uint8(vb)
	hT = base.I32_wrap_i64(eR)
	vc = int32(uint32(hT) >> 24)
	vd = vc - 1
	if uint32(vd) <= uint32(vc) {
		goto lC
	}
	ve = 0
lD:
	*(*uint8)(unsafe.Add(a, uint64(P)+31)) = uint8(ve)
	vf = hT & 255
	vg = vf - 1
	if uint32(vg) <= uint32(vf) {
		goto lE
	}
	vh = 0
lF:
	*(*uint8)(unsafe.Add(a, uint64(P)+28)) = uint8(vh)
	vi = base.I32_wrap_i64(int64(uint64(eQ) >> 56))
	vj = vi - 1
	if uint32(vj) <= uint32(vi) {
		goto lG
	}
	vk = 0
lH:
	*(*uint8)(unsafe.Add(a, uint64(P)+27)) = uint8(vk)
	hU = base.I32_wrap_i64(eQ)
	vl = int32(uint32(hU) >> 24)
	vm = vl - 1
	if uint32(vm) <= uint32(vl) {
		goto lI
	}
	vn = 0
lJ:
	*(*uint8)(unsafe.Add(a, uint64(P)+23)) = uint8(vn)
	vo = hU & 255
	vp = vo - 1
	if uint32(vp) <= uint32(vo) {
		goto lK
	}
	vq = 0
lL:
	*(*uint8)(unsafe.Add(a, uint64(P)+20)) = uint8(vq)
	vr = base.I32_wrap_i64(int64(uint64(eR)>>48)) & 255
	vs = vr - 1
	if uint32(vs) <= uint32(vr) {
		goto lM
	}
	vt = 0
lN:
	*(*uint8)(unsafe.Add(a, uint64(P)+34)) = uint8(vt)
	vu = base.I32_wrap_i64(int64(uint64(eR)>>40)) & 255
	vv = vu - 1
	if uint32(vv) <= uint32(vu) {
		goto lO
	}
	vw = 0
lP:
	*(*uint8)(unsafe.Add(a, uint64(P)+33)) = uint8(vw)
	vx = base.I32_wrap_i64(int64(uint64(eR)>>32)) & 255
	vy = vx - 1
	if uint32(vy) <= uint32(vx) {
		goto lQ
	}
	vz = 0
lR:
	*(*uint8)(unsafe.Add(a, uint64(P)+32)) = uint8(vz)
	vA = int32(uint32(hT)>>16) & 255
	vB = vA - 1
	if uint32(vB) <= uint32(vA) {
		goto lS
	}
	vC = 0
lT:
	*(*uint8)(unsafe.Add(a, uint64(P)+30)) = uint8(vC)
	vD = int32(uint32(hT)>>8) & 255
	vE = vD - 1
	if uint32(vE) <= uint32(vD) {
		goto lU
	}
	vF = 0
lV:
	*(*uint8)(unsafe.Add(a, uint64(P)+29)) = uint8(vF)
	vG = base.I32_wrap_i64(int64(uint64(eQ)>>48)) & 255
	vH = vG - 1
	if uint32(vH) <= uint32(vG) {
		goto lW
	}
	vI = 0
lX:
	*(*uint8)(unsafe.Add(a, uint64(P)+26)) = uint8(vI)
	vJ = base.I32_wrap_i64(int64(uint64(eQ)>>40)) & 255
	vK = vJ - 1
	if uint32(vK) <= uint32(vJ) {
		goto lY
	}
	vL = 0
lZ:
	*(*uint8)(unsafe.Add(a, uint64(P)+25)) = uint8(vL)
	vM = base.I32_wrap_i64(int64(uint64(eQ)>>32)) & 255
	vN = vM - 1
	if uint32(vN) <= uint32(vM) {
		goto l0
	}
	vO = 0
l1:
	*(*uint8)(unsafe.Add(a, uint64(P)+24)) = uint8(vO)
	vP = int32(uint32(hU)>>16) & 255
	vQ = vP - 1
	if uint32(vQ) <= uint32(vP) {
		goto l2
	}
	vR = 0
l3:
	*(*uint8)(unsafe.Add(a, uint64(P)+22)) = uint8(vR)
	vS = int32(uint32(hU)>>8) & 255
	vT = vS - 1
	if uint32(vT) <= uint32(vS) {
		goto l4
	}
	vU = 0
l5:
	*(*uint8)(unsafe.Add(a, uint64(P)+21)) = uint8(vU)
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	zD = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = zD
	zE = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = zE
	zF = *(*int64)(unsafe.Add(a, uint64(b+984)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = zF
	zG = *(*int64)(unsafe.Add(a, uint64(b+976)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = zG
	zH = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = zH
	zI = *(*int64)(unsafe.Add(a, uint64(b+960)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zI
	F7 = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(F7)
	zJ = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = zJ
	f = b + 152
	goto a
bx:
	u6 = int32(uint32(l1)>>11) & 15
	if az|base.B2i32(uint32(u6) < 8) != 0 {
		goto lp
	}
	goto by
lq:
	nt = 16
	goto lr
ls:
	fd = 16
	goto lt
lv:
	eP = G
	goto lw
lx:
	fe = 0
	goto ly
lA:
	vb = va
	goto lB
lC:
	ve = vd
	goto lD
lE:
	vh = vg
	goto lF
lG:
	vk = vj
	goto lH
lI:
	vn = vm
	goto lJ
lK:
	vq = vp
	goto lL
lM:
	vt = vs
	goto lN
lO:
	vw = vv
	goto lP
lQ:
	vz = vy
	goto lR
lS:
	vC = vB
	goto lT
lU:
	vF = vE
	goto lV
lW:
	vI = vH
	goto lX
lY:
	vL = vK
	goto lZ
l0:
	vO = vN
	goto l1
l2:
	vR = vQ
	goto l3
l4:
	vU = vT
	goto l5
am:
	cL = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cL
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cL
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cL
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cL
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cL
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cL
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cL
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cL
	f = b + 152
	goto a
bt:
	if 1073741823 < uint32(l1) {
		goto bu
	}
	goto am
bp:
	vV = base.B2i32(z != 3)
	goto bq
br:
	cM = 0
	*(*int64)(unsafe.Add(a, uint64(b+208))) = cM
	*(*int64)(unsafe.Add(a, uint64(b+200))) = cM
	*(*int64)(unsafe.Add(a, uint64(b+192))) = cM
	*(*int64)(unsafe.Add(a, uint64(b+184))) = cM
	*(*int64)(unsafe.Add(a, uint64(b+176))) = cM
	*(*int64)(unsafe.Add(a, uint64(b+168))) = cM
	*(*int64)(unsafe.Add(a, uint64(b+160))) = cM
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = cM
	f = b + 152
	goto a
al:
	V = L << (uint(z) % 32)
	*(*uint8)(unsafe.Add(a, uint64(b)+972)) = uint8(V)
	nx = b + 976
	vW = 15
	af = int32(int64(sQ) + int64(vW))
	Ge = int32(int64(af&4) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(nx))) = uint8(Ge)
	ny = b + 984
	Gf = int32(int64(af&12) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(ny))) = uint8(Gf)
	zY = *(*int64)(unsafe.Add(a, uint64(b+960)))
	*(*int64)(unsafe.Add(a, uint64(b+160))) = zY
	zZ = *(*int64)(unsafe.Add(a, uint64(b+992)))
	*(*int64)(unsafe.Add(a, uint64(b+192))) = zZ
	if !guarded && uint64(b+1000)|(m.MemSize.Load()-uint64(b+1000+8)) >= 1<<48 {
		panic(oob{})
	}
	z0 = *(*int64)(unsafe.Add(a, uint64(b+1000)))
	*(*int64)(unsafe.Add(a, uint64(b+200))) = z0
	kM = 1
	*(*uint8)(unsafe.Add(a, uint64(b)+970)) = uint8(kM)
	Gg = int32(int64(af&3) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+975)) = uint8(Gg)
	Gh = int32(int64(af&2) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+974)) = uint8(Gh)
	Gi = int32(int64(af&kM) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+973)) = uint8(Gi)
	z1 = *(*int64)(unsafe.Add(a, uint64(b+968)))
	*(*int64)(unsafe.Add(a, uint64(b+168))) = z1
	Gj = int32(int64(af&11) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+983)) = uint8(Gj)
	Gk = int32(int64(af&10) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+982)) = uint8(Gk)
	Gl = int32(int64(af&9) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+981)) = uint8(Gl)
	Gm = int32(int64(af&8) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+980)) = uint8(Gm)
	Gn = int32(int64(af&7) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+979)) = uint8(Gn)
	Go = int32(int64(af&6) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+978)) = uint8(Go)
	Gp = int32(int64(af&5) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+977)) = uint8(Gp)
	z2 = *(*int64)(unsafe.Add(a, uint64(nx)))
	*(*int64)(unsafe.Add(a, uint64(b+176))) = z2
	Gq = int32(int64(af&vW) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+987)) = uint8(Gq)
	Gr = int32(int64(af&14) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+986)) = uint8(Gr)
	Gs = int32(int64(af&13) + int64(V))
	*(*uint8)(unsafe.Add(a, uint64(b)+985)) = uint8(Gs)
	z3 = *(*int64)(unsafe.Add(a, uint64(ny)))
	*(*int64)(unsafe.Add(a, uint64(b+184))) = z3
	z4 = *(*int64)(unsafe.Add(a, uint64(b)+952))
	*(*int64)(unsafe.Add(a, uint64(b)+152)) = z4
	*(*uint8)(unsafe.Add(a, uint64(b)+208)) = uint8(kM)
	f = b + 152
	goto a
bg:
	wq = 0
	goto bh
W:
	if guarded && uint64(ad) >= m.MaxMem || !guarded && uint64(ad)|(m.MemSize.Load()-uint64(ad+8)) >= 1<<48 {
		panic(oob{})
	}
	Aj = *(*int64)(unsafe.Add(a, uint64(ad)))
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = Aj
	if !guarded && uint64(ad+56)|(m.MemSize.Load()-uint64(ad+56+8)) >= 1<<48 {
		panic(oob{})
	}
	Ak = *(*int64)(unsafe.Add(a, uint64(ad+56)))
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = Ak
	Al = *(*int64)(unsafe.Add(a, uint64(ad+48)))
	*(*int64)(unsafe.Add(a, uint64(b+136))) = Al
	Am = *(*int64)(unsafe.Add(a, uint64(ad+40)))
	*(*int64)(unsafe.Add(a, uint64(b+128))) = Am
	An = *(*int64)(unsafe.Add(a, uint64(ad+32)))
	*(*int64)(unsafe.Add(a, uint64(b+120))) = An
	Ao = *(*int64)(unsafe.Add(a, uint64(ad+24)))
	*(*int64)(unsafe.Add(a, uint64(b+112))) = Ao
	Ap = *(*int64)(unsafe.Add(a, uint64(ad+16)))
	*(*int64)(unsafe.Add(a, uint64(b+104))) = Ap
	Aq = *(*int64)(unsafe.Add(a, uint64(ad+8)))
	*(*int64)(unsafe.Add(a, uint64(b+96))) = Aq
	goto c
f:
	gg = 0
	*(*int64)(unsafe.Add(a, uint64(l+107))) = gg
	*(*int64)(unsafe.Add(a, uint64(l+115))) = gg
	*(*int64)(unsafe.Add(a, uint64(l+123))) = gg
	xa = 0
	*(*int32)(unsafe.Add(a, uint64(l+131))) = xa
	*(*int64)(unsafe.Add(a, uint64(l)+99)) = gg
	*(*uint8)(unsafe.Add(a, uint64(l)+98)) = uint8(aZ)
	Hd = int32(*(*uint8)(unsafe.Add(a, uint64(l)+151)))
	*(*uint8)(unsafe.Add(a, uint64(l)+97)) = uint8(Hd)
	*(*uint8)(unsafe.Add(a, uint64(l)+96)) = uint8(wu)
	*(*uint8)(unsafe.Add(a, uint64(l)+95)) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint64(l)+94)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint64(l)+93)) = uint8(fg)
	*(*uint8)(unsafe.Add(a, uint64(l)+92)) = uint8(a0)
	*(*uint16)(unsafe.Add(a, uint64(l)+90)) = uint16(xa)
	*(*uint16)(unsafe.Add(a, uint64(l)+88)) = uint16(aY)
	*(*int64)(unsafe.Add(a, uint64(l)+80)) = base.I64_extend_i32_u(l1)
	He = 1
	*(*uint8)(unsafe.Add(a, uint64(l)+136)) = uint8(He)
	ad = l + 80
	goto W
X:
	aY = ll
	aZ = 0
	a0 = 56
	goto f
bf:
	lc = 0
	wu = base.B2i32(lb != lc)
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+153)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+152)) = uint8(wu)
	Q = l1 & 4194304
	if Q == lc {
		goto l6
	}
	if lb == lc {
		cP = 0
		*(*int64)(unsafe.Add(a, uint64(l+136))) = cP
		*(*int64)(unsafe.Add(a, uint64(l+128))) = cP
		*(*int64)(unsafe.Add(a, uint64(l+120))) = cP
		*(*int64)(unsafe.Add(a, uint64(l+112))) = cP
		*(*int64)(unsafe.Add(a, uint64(l+104))) = cP
		*(*int64)(unsafe.Add(a, uint64(l+96))) = cP
		*(*int64)(unsafe.Add(a, uint64(l+88))) = cP
		*(*int64)(unsafe.Add(a, uint64(l)+80)) = cP
		ad = l + 80
		goto W
	}
l6:
	wv = 2
	if Q != 0 {
		goto l7
	}
	ww = wv
l8:
	*(*uint8)(unsafe.Add(a, uint64(l)+151)) = uint8(ww)
	fj = l1 & 8388608
	switch int32(uint32(l1)>>23)&64 | int32(uint32(fj)>>18) | ao - 24 {
	case 0, 6, 32, 38:
		goto l9
	case 1, 33:
		goto ma
	case 2:
		goto mb
	default:
	case 4:
		goto mc
	case 34:
		goto md
	case 64, 70, 96, 102:
		goto me
	case 66:
		goto mf
	case 67:
		goto mg
	case 68:
		goto mh
	case 69, 101:
		goto mi
	case 71:
		goto mj
	case 98:
		goto mk
	case 100:
		goto ml
	}
	cQ = 0
	*(*int64)(unsafe.Add(a, uint64(l+136))) = cQ
	*(*int64)(unsafe.Add(a, uint64(l+128))) = cQ
	*(*int64)(unsafe.Add(a, uint64(l+120))) = cQ
	*(*int64)(unsafe.Add(a, uint64(l+112))) = cQ
	*(*int64)(unsafe.Add(a, uint64(l+104))) = cQ
	*(*int64)(unsafe.Add(a, uint64(l+96))) = cQ
	*(*int64)(unsafe.Add(a, uint64(l+88))) = cQ
	*(*int64)(unsafe.Add(a, uint64(l)+80)) = cQ
	ad = l + 80
	goto W
l7:
	ww = 3
	goto l8
a0:
	aY = wQ
	aZ = wP
	a0 = 53
	goto f
me:
	if Q != 0 {
		goto mm
	}
	wM = 232
mn:
	if Q != 0 {
		goto mo
	}
	wN = 233
mp:
	if fj != 0 {
		goto mq
	}
	wO = wN
mr:
	wP = 1
	wQ = wO
	goto a0
mi:
	if Q != 0 {
		goto ms
	}
	wJ = 68
mt:
	if Q != 0 {
		goto mu
	}
	wK = 70
mv:
	if fj != 0 {
		goto mw
	}
	wL = wK
mx:
	aY = wL
	aZ = 1
	a0 = 56
	goto f
ma:
	aY = 0
	aZ = int32(uint32(fj) >> 23)
	a0 = 54
	goto f
l9:
	if Q != 0 {
		goto my
	}
	wG = 232
mz:
	if Q != 0 {
		goto mA
	}
	wH = 233
mB:
	if fj != 0 {
		goto mC
	}
	wI = wH
mD:
	wP = 0
	wQ = wI
	goto a0
mk:
	if Q != 0 {
		goto mE
	}
	wF = 229
mF:
	aY = wF
	aZ = 4
	a0 = 51
	goto f
ml:
	if Q != 0 {
		goto mG
	}
	wE = 68
mH:
	ll = wE
	goto X
mh:
	if Q != 0 {
		goto mI
	}
	wD = 70
mJ:
	ll = wD
	goto X
mc:
	if Q != 0 {
		goto mK
	}
	wC = 65
mL:
	ll = wC
	goto X
mj:
	if Q != 0 {
		goto mM
	}
	wB = 231
mN:
	aY = wB
	aZ = 3
	a0 = 51
	goto f
mg:
	if Q != 0 {
		goto mO
	}
	wA = 230
mP:
	aY = wA
	aZ = wv
	a0 = 51
	goto f
md:
	if Q != 0 {
		goto mQ
	}
	wz = 229
mR:
	aY = wz
	aZ = 1
	a0 = 51
	goto f
mf:
	if Q != 0 {
		goto mS
	}
	wy = 228
mT:
	aY = wy
	aZ = 0
	a0 = 52
	goto f
mb:
	if Q != 0 {
		goto mU
	}
	wx = 228
mV:
	aY = wx
	aZ = 0
	a0 = 51
	goto f
mU:
	wx = 240
	goto mV
mS:
	wy = 240
	goto mT
mQ:
	wz = 241
	goto mR
mO:
	wA = 242
	goto mP
mM:
	wB = 243
	goto mN
mK:
	wC = 71
	goto mL
mI:
	wD = 76
	goto mJ
mG:
	wE = 74
	goto mH
mE:
	wF = 241
	goto mF
my:
	wG = 244
	goto mz
mA:
	wH = 245
	goto mB
mC:
	wI = wG
	goto mD
ms:
	wJ = 74
	goto mt
mu:
	wK = 76
	goto mv
mw:
	wL = wJ
	goto mx
mm:
	wM = 244
	goto mn
mo:
	wN = 245
	goto mp
mq:
	wO = wM
	goto mr
k:
	switch ao - 2 {
	case 0:
		goto mW
	default:
	case 4, 5:
		goto mX
	case 6:
		goto mY
	case 8:
		goto mZ
	case 10, 11:
		goto m0
	case 14:
		goto m1
	case 15:
		goto m2
	case 16:
		goto m3
	case 17:
		goto m4
	case 18, 19, 21:
		goto m5
	}
	cT = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = cT
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = cT
	*(*int64)(unsafe.Add(a, uint64(b+136))) = cT
	*(*int64)(unsafe.Add(a, uint64(b+128))) = cT
	*(*int64)(unsafe.Add(a, uint64(b+120))) = cT
	*(*int64)(unsafe.Add(a, uint64(b+112))) = cT
	*(*int64)(unsafe.Add(a, uint64(b+104))) = cT
	*(*int64)(unsafe.Add(a, uint64(b+96))) = cT
	goto c
ad:
	wR = base.B2i32(lb != 0)
	if !guarded && uint64(l)|(m.MemSize.Load()-uint64(l+153)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(l)+152)) = uint8(wR)
	aj = wt & 3
	*(*uint8)(unsafe.Add(a, uint64(l)+151)) = uint8(aj)
	switch ao {
	case 0, 4:
		goto m6
	default:
		goto k
	case 2:
		goto m7
	case 14, 15:
		goto m8
	case 19:
		goto m9
	}
Y:
	dM = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+19)) = dM
	*(*uint8)(unsafe.Add(a, uint64(c)+18)) = uint8(ld)
	*(*uint8)(unsafe.Add(a, uint64(c)+17)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint64(c)+12)) = uint8(lf)
	GO = 0
	*(*uint16)(unsafe.Add(a, uint64(c)+10)) = uint16(GO)
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(le)
	*(*int64)(unsafe.Add(a, uint64(c))) = dM
	if !guarded && uint64(b+115)|(m.MemSize.Load()-uint64(b+115+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+115))) = dM
	if !guarded && uint64(b+123)|(m.MemSize.Load()-uint64(b+123+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+123))) = dM
	if !guarded && uint64(b+131)|(m.MemSize.Load()-uint64(b+131+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+131))) = dM
	if !guarded && uint64(b+136)|(m.MemSize.Load()-uint64(b+136+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+136))) = dM
	GP = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+56)) = uint8(GP)
	*(*int32)(unsafe.Add(a, uint64(c)+13)) = l1&2031647 | l1<<3&7936 | wR<<24
	goto c
a1:
	ld = wW
	le = wV
	lf = 64
	goto Y
m6:
	if aj == 3 {
		goto k
	}
	if J != 0 {
		goto na
	}
	eT = 1052222
nb:
	if guarded && uint64(base.I64_extend_i32_u(aj)<<1+eT) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aj)<<1+eT)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aj)<<1+eT+2)) >= 1<<48 {
		panic(oob{})
	}
	GN = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aj)<<1+eT))))
	if ao != 0 {
		goto nc
	}
	wU = 0
nd:
	wV = GN
	wW = wU
	goto a1
m8:
	if aj == 3 {
		goto k
	}
	wS = 0
	if ao == 15 {
		goto ne
	}
	wT = wS
nf:
	ld = base.B2i32(J == wS) | wT
	le = k9
	lf = 62
	goto Y
m9:
	if J == 0 {
		goto k
	}
	if aj != 0 {
		goto k
	}
	ld = 0
	le = k9
	lf = 67
	goto Y
m7:
	if J != 0 {
		goto k
	}
	if aj == 3 {
		goto k
	}
	if guarded && uint64(base.I64_extend_i32_u(aj)<<1+1052222) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(aj)<<1+1052222)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(aj)<<1+1052222+2)) >= 1<<48 {
		panic(oob{})
	}
	GM = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(aj)<<1+1052222))))
	wV = GM
	wW = 1
	goto a1
ne:
	wT = 2
	goto nf
na:
	eT = 1052050
	goto nb
nc:
	wU = 2
	goto nd
s:
	eZ = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+19)) = eZ
	*(*uint8)(unsafe.Add(a, uint64(c)+18)) = uint8(fn)
	*(*uint8)(unsafe.Add(a, uint64(c)+17)) = uint8(p)
	Hb = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	*(*uint8)(unsafe.Add(a, uint64(c)+16)) = uint8(Hb)
	*(*uint8)(unsafe.Add(a, uint64(c)+15)) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint64(c)+14)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint64(c)+13)) = uint8(fg)
	*(*uint8)(unsafe.Add(a, uint64(c)+12)) = uint8(fm)
	*(*uint16)(unsafe.Add(a, uint64(c)+10)) = uint16(fl)
	*(*uint16)(unsafe.Add(a, uint64(c)+8)) = uint16(fk)
	*(*int64)(unsafe.Add(a, uint64(c))) = eZ
	Hc = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+56)) = uint8(Hc)
	*(*int64)(unsafe.Add(a, uint64(b+115))) = eZ
	*(*int64)(unsafe.Add(a, uint64(b+123))) = eZ
	*(*int64)(unsafe.Add(a, uint64(b+131))) = eZ
	*(*int32)(unsafe.Add(a, uint64(b+139))) = 0
	goto c
Z:
	fk = li
	fl = lk
	fm = lj
	fn = 0
	goto s
m:
	w9 = 0
	li = dY
	lj = w9
	lk = w9
	goto Z
m5:
	if ao == 23 {
		goto ng
	}
	if p != 3 {
		goto nh
	}
	c0 = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = c0
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = c0
	*(*int64)(unsafe.Add(a, uint64(b+136))) = c0
	*(*int64)(unsafe.Add(a, uint64(b+128))) = c0
	*(*int64)(unsafe.Add(a, uint64(b+120))) = c0
	*(*int64)(unsafe.Add(a, uint64(b+112))) = c0
	*(*int64)(unsafe.Add(a, uint64(b+104))) = c0
	*(*int64)(unsafe.Add(a, uint64(b+96))) = c0
	goto c
ni:
	if J != 0 {
		goto nj
	}
	nF = 1052086
nk:
	if J != 0 {
		goto nl
	}
	nG = 1052102
nm:
	if ao == 12 {
		goto nn
	}
	eX = nG
no:
	if guarded && uint64(base.I64_extend_i32_u(p)<<1+eX) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(p)<<1+eX)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p)<<1+eX+2)) >= 1<<48 {
		panic(oob{})
	}
	G8 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p)<<1+eX))))
	dY = G8
	goto m
a2:
	G6 = base.B2i32(ao == 7)
	if ao == 7 {
		goto np
	}
	nD = 1052510
nq:
	if ao == 7 {
		goto nr
	}
	nE = 1052470
ns:
	if J != 0 {
		goto nt
	}
	eW = nE
nu:
	if guarded && uint64(base.I64_extend_i32_u(p)<<1+eW) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(p)<<1+eW)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p)<<1+eW+2)) >= 1<<48 {
		panic(oob{})
	}
	G7 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p)<<1+eW))))
	dY = G7
	goto m
a3:
	if J == 0 {
		goto nv
	}
	w7 = 30
	if 0 <= p<<(uint(w7)%32)>>(uint(w7)%32) {
		goto nw
	}
nv:
	cX = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = cX
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = cX
	*(*int64)(unsafe.Add(a, uint64(b+136))) = cX
	*(*int64)(unsafe.Add(a, uint64(b+128))) = cX
	*(*int64)(unsafe.Add(a, uint64(b+120))) = cX
	*(*int64)(unsafe.Add(a, uint64(b+112))) = cX
	*(*int64)(unsafe.Add(a, uint64(b+104))) = cX
	*(*int64)(unsafe.Add(a, uint64(b+96))) = cX
	goto c
nx:
	switch p {
	case 0, 3:
		goto ny
	default:
	}
	cW = base.I64_extend_i32_u(p) << 1
	if J != 0 {
		goto nz
	}
	eV = 1052042
nA:
	if guarded && uint64(cW+eV) >= m.MaxMem || !guarded && uint64(cW+eV)|(m.MemSize.Load()-uint64(cW+eV+2)) >= 1<<48 {
		panic(oob{})
	}
	G3 = int32(*(*uint16)(unsafe.Add(a, uint64(cW+eV))))
	if guarded && uint64(cW) >= m.MaxMem || !guarded && uint64(cW)|(m.MemSize.Load()-uint64(cW+int64(_consts[125]))) >= 1<<48 {
		panic(oob{})
	}
	G4 = int32(*(*uint16)(unsafe.Add(a, uint64(cW)+uint64(_consts[126]))))
	fk = G4
	fl = G3
	fm = 2
	fn = 0
	goto s
a4:
	w6 = 30
	if (w2|base.B2i32(0 <= (p<<(uint(w6)%32)+1073741824)>>(uint(w6)%32)))&1 != 0 {
		goto nB
	}
	if guarded && uint64(base.I64_extend_i32_u(p)<<1+1052214) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(p)<<1+1052214)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p)<<1+1052214+2)) >= 1<<48 {
		panic(oob{})
	}
	G2 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p)<<1+1052214))))
	dY = G2
	goto m
nC:
	if guarded && uint64(base.I64_extend_i32_u(p)<<1+1052230) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(p)<<1+1052230)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p)<<1+1052230+2)) >= 1<<48 {
		panic(oob{})
	}
	G1 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p)<<1+1052230))))
	dY = G1
	goto m
m0:
	if 1&base.B2i32(p != 3) != 0 {
		goto ni
	}
	cS = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = cS
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = cS
	*(*int64)(unsafe.Add(a, uint64(b+136))) = cS
	*(*int64)(unsafe.Add(a, uint64(b+128))) = cS
	*(*int64)(unsafe.Add(a, uint64(b+120))) = cS
	*(*int64)(unsafe.Add(a, uint64(b+112))) = cS
	*(*int64)(unsafe.Add(a, uint64(b+104))) = cS
	*(*int64)(unsafe.Add(a, uint64(b+96))) = cS
	goto c
mX:
	if J == 0 {
		goto a2
	}
	if p != 3 {
		goto a2
	}
	w5 = 0
	fk = w5
	fl = w5
	fm = 4
	fn = base.B2i32(ao == 7)
	goto s
mW:
	if J == 0 {
		goto a3
	}
	if p != 2 {
		goto a3
	}
	dO = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+18)) = dO
	*(*uint8)(unsafe.Add(a, uint64(c)+17)) = uint8(p)
	GX = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	*(*uint8)(unsafe.Add(a, uint64(c)+16)) = uint8(GX)
	*(*uint8)(unsafe.Add(a, uint64(c)+15)) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint64(c)+14)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint64(c)+13)) = uint8(fg)
	GY = 73
	*(*uint8)(unsafe.Add(a, uint64(c)+12)) = uint8(GY)
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(c))) = dO
	GZ = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+56)) = uint8(GZ)
	*(*int64)(unsafe.Add(a, uint64(b+114))) = dO
	*(*int64)(unsafe.Add(a, uint64(b+122))) = dO
	*(*int64)(unsafe.Add(a, uint64(b+130))) = dO
	*(*int64)(unsafe.Add(a, uint64(b+135))) = dO
	goto c
m3:
	if p != 0 {
		goto nx
	}
	nC = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+27)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+19)) = nC
	*(*uint8)(unsafe.Add(a, uint64(c)+17)) = uint8(p)
	GV = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	*(*uint8)(unsafe.Add(a, uint64(c)+16)) = uint8(GV)
	*(*uint8)(unsafe.Add(a, uint64(c)+15)) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint64(c)+14)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint64(c)+13)) = uint8(fg)
	GW = 72
	*(*uint8)(unsafe.Add(a, uint64(c)+12)) = uint8(GW)
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(c))) = nC
	w3 = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+56)) = uint8(w3)
	if J != 0 {
		goto nD
	}
	w4 = w3
nE:
	*(*uint8)(unsafe.Add(a, uint64(c)+18)) = uint8(w4)
	iZ = 0
	*(*int64)(unsafe.Add(a, uint64(b+115))) = iZ
	*(*int64)(unsafe.Add(a, uint64(b+123))) = iZ
	*(*int64)(unsafe.Add(a, uint64(b+131))) = iZ
	*(*int32)(unsafe.Add(a, uint64(b+139))) = 0
	goto c
m4:
	w2 = k9 | base.B2i32(J != 0)
	if w2&1 != 0 {
		goto a4
	}
	if p != 0 {
		goto a4
	}
	dN = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+26)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c)+18)) = dN
	*(*uint8)(unsafe.Add(a, uint64(c)+17)) = uint8(p)
	GS = int32(*(*uint8)(unsafe.Add(a, uint64(l))))
	*(*uint8)(unsafe.Add(a, uint64(c)+16)) = uint8(GS)
	*(*uint8)(unsafe.Add(a, uint64(c)+15)) = uint8(fh)
	*(*uint8)(unsafe.Add(a, uint64(c)+14)) = uint8(fi)
	*(*uint8)(unsafe.Add(a, uint64(c)+13)) = uint8(fg)
	GT = 72
	*(*uint8)(unsafe.Add(a, uint64(c)+12)) = uint8(GT)
	*(*int32)(unsafe.Add(a, uint64(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint64(c))) = dN
	GU = 1
	if !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+57)) >= 1<<48 {
		panic(oob{})
	}
	*(*uint8)(unsafe.Add(a, uint64(c)+56)) = uint8(GU)
	*(*int64)(unsafe.Add(a, uint64(b+114))) = dN
	*(*int64)(unsafe.Add(a, uint64(b+122))) = dN
	*(*int64)(unsafe.Add(a, uint64(b+130))) = dN
	*(*int64)(unsafe.Add(a, uint64(b+135))) = dN
	goto c
m2:
	if J != 0 {
		goto nC
	}
	w1 = 0
	li = w1
	lj = 3
	lk = w1
	goto Z
mZ:
	dX = 30
	GR = base.B2i32(0 <= p<<(uint(dX)%32)>>(uint(dX)%32))
	if 0 <= p<<(uint(dX)%32)>>(uint(dX)%32) {
		goto nF
	}
	wZ = 75
nG:
	lh = 0
	if 0 <= p<<(uint(dX)%32)>>(uint(dX)%32) {
		goto nH
	}
	w0 = lh
nI:
	fk = 0
	fl = lh
	fm = wZ
	fn = base.B2i32(J == lh) | w0
	goto s
mY:
	wX = 30
	if 0 <= p<<(uint(wX)%32)>>(uint(wX)%32) {
		goto nJ
	}
	wY = 1
nK:
	lg = 0
	fk = lg
	fl = lg
	fm = wY
	fn = base.B2i32(J == lg)
	goto s
m1:
	if J != 0 {
		goto nL
	}
	eU = 1052042
nM:
	if guarded && uint64(base.I64_extend_i32_u(p)<<1+eU) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(p)<<1+eU)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p)<<1+eU+2)) >= 1<<48 {
		panic(oob{})
	}
	GQ = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p)<<1+eU))))
	dY = GQ
	goto m
nL:
	eU = 1052118
	goto nM
nJ:
	wY = 74
	goto nK
nF:
	wZ = 74
	goto nG
nH:
	w0 = 2
	goto nI
nD:
	w4 = 2
	goto nE
nB:
	cU = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = cU
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = cU
	*(*int64)(unsafe.Add(a, uint64(b+136))) = cU
	*(*int64)(unsafe.Add(a, uint64(b+128))) = cU
	*(*int64)(unsafe.Add(a, uint64(b+120))) = cU
	*(*int64)(unsafe.Add(a, uint64(b+112))) = cU
	*(*int64)(unsafe.Add(a, uint64(b+104))) = cU
	*(*int64)(unsafe.Add(a, uint64(b+96))) = cU
	goto c
ny:
	cV = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = cV
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = cV
	*(*int64)(unsafe.Add(a, uint64(b+136))) = cV
	*(*int64)(unsafe.Add(a, uint64(b+128))) = cV
	*(*int64)(unsafe.Add(a, uint64(b+120))) = cV
	*(*int64)(unsafe.Add(a, uint64(b+112))) = cV
	*(*int64)(unsafe.Add(a, uint64(b+104))) = cV
	*(*int64)(unsafe.Add(a, uint64(b+96))) = cV
	goto c
nz:
	eV = 1052118
	goto nA
nw:
	cY = 1
	if guarded && uint64(base.I64_extend_i32_u(p)&cY<<(uint(cY)%64)) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(p)&cY<<(uint(cY)%64))|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p)&cY<<(uint(cY)%64)+int64(_consts[133]))) >= 1<<48 {
		panic(oob{})
	}
	G5 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p)&cY<<(uint(cY)%64))+uint64(_consts[134]))))
	dY = G5
	goto m
np:
	nD = 1052502
	goto nq
nr:
	nE = 1052462
	goto ns
nt:
	eW = nD
	goto nu
nj:
	nF = 1052094
	goto nk
nl:
	nG = 1052110
	goto nm
nn:
	eX = nF
	goto no
a5:
	li = w8
	lj = 16
	lk = 0
	goto Z
ng:
	if J == 0 {
		if guarded && uint64(base.I64_extend_i32_u(p)<<1+1052042) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(p)<<1+1052042)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p)<<1+1052042+2)) >= 1<<48 {
			panic(oob{})
		}
		G9 = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p)<<1+1052042))))
		w8 = G9
		goto a5
	}
	cZ = 0
	if guarded && uint64(c) >= m.MaxMem || !guarded && uint64(c)|(m.MemSize.Load()-uint64(c+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(c))) = cZ
	if !guarded && uint64(b+144)|(m.MemSize.Load()-uint64(b+144+8)) >= 1<<48 {
		panic(oob{})
	}
	*(*int64)(unsafe.Add(a, uint64(b+144))) = cZ
	*(*int64)(unsafe.Add(a, uint64(b+136))) = cZ
	*(*int64)(unsafe.Add(a, uint64(b+128))) = cZ
	*(*int64)(unsafe.Add(a, uint64(b+120))) = cZ
	*(*int64)(unsafe.Add(a, uint64(b+112))) = cZ
	*(*int64)(unsafe.Add(a, uint64(b+104))) = cZ
	*(*int64)(unsafe.Add(a, uint64(b+96))) = cZ
	goto c
nh:
	if J != 0 {
		goto nN
	}
	nH = 1052086
nO:
	if J != 0 {
		goto nP
	}
	nI = 1052102
nQ:
	if ao == 20 {
		goto nR
	}
	eY = nI
nS:
	if guarded && uint64(base.I64_extend_i32_u(p)<<1+eY) >= m.MaxMem || !guarded && uint64(base.I64_extend_i32_u(p)<<1+eY)|(m.MemSize.Load()-uint64(base.I64_extend_i32_u(p)<<1+eY+2)) >= 1<<48 {
		panic(oob{})
	}
	Ha = int32(*(*uint16)(unsafe.Add(a, uint64(base.I64_extend_i32_u(p)<<1+eY))))
	w8 = Ha
	goto a5
nN:
	nH = 1052094
	goto nO
nP:
	nI = 1052110
	goto nQ
nR:
	eY = nH
	goto nS
}
