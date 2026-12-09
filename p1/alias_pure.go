//go:build !arm64 && (!amd64 || !amd64.v2)

package p1

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn98 github.com/goccy/linuxwasm2go/p5.Fn98
func Fn98(m *base.Module, l0 int64)
//go:linkname Fn100 github.com/goccy/linuxwasm2go/p6.Fn100
func Fn100(m *base.Module, l0 int64) int32
//go:linkname Fn112 github.com/goccy/linuxwasm2go/p4.Fn112
func Fn112(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn149 github.com/goccy/linuxwasm2go/p0.Fn149
func Fn149(m *base.Module, l0 int64)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p0.Fn150
func Fn150(m *base.Module)
//go:linkname Fn197 github.com/goccy/linuxwasm2go/p6.Fn197
func Fn197(m *base.Module) int64
//go:linkname Fn202 github.com/goccy/linuxwasm2go/p6.Fn202
func Fn202(m *base.Module, l0 int64) int64
//go:linkname Fn205 github.com/goccy/linuxwasm2go/p0.Fn205
func Fn205(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn206 github.com/goccy/linuxwasm2go/p0.Fn206
func Fn206(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p0.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p6.Fn213
func Fn213(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn215 github.com/goccy/linuxwasm2go/p6.Fn215
func Fn215(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p0.Fn219
func Fn219(m *base.Module, l0 int64)
//go:linkname Fn223 github.com/goccy/linuxwasm2go/p4.Fn223
func Fn223(m *base.Module, l0 int64) int64
//go:linkname Fn224 github.com/goccy/linuxwasm2go/p0.Fn224
func Fn224(m *base.Module, l0 int64)
//go:linkname Fn228 github.com/goccy/linuxwasm2go/p6.Fn228
func Fn228(m *base.Module, l0 int64) int64
//go:linkname Fn230 github.com/goccy/linuxwasm2go/p0.Fn230
func Fn230(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn231 github.com/goccy/linuxwasm2go/p0.Fn231
func Fn231(m *base.Module, l0 int64)
//go:linkname Fn235 github.com/goccy/linuxwasm2go/p6.Fn235
func Fn235(m *base.Module, l0 int64) int64
//go:linkname Fn250 github.com/goccy/linuxwasm2go/p6.Fn250
func Fn250(m *base.Module, l0 int64)
//go:linkname Fn252 github.com/goccy/linuxwasm2go/p6.Fn252
func Fn252(m *base.Module, l0 int64) int64
//go:linkname Fn259 github.com/goccy/linuxwasm2go/p6.Fn259
func Fn259(m *base.Module) int32
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p0.Fn261
func Fn261(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p0.Fn264
func Fn264(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn276 github.com/goccy/linuxwasm2go/p5.Fn276
func Fn276(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn277 github.com/goccy/linuxwasm2go/p6.Fn277
func Fn277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn282 github.com/goccy/linuxwasm2go/p0.Fn282
func Fn282(m *base.Module, l0 int64)
//go:linkname Fn283 github.com/goccy/linuxwasm2go/p0.Fn283
func Fn283(m *base.Module, l0 int64)
//go:linkname Fn284 github.com/goccy/linuxwasm2go/p6.Fn284
func Fn284(m *base.Module) int32
//go:linkname Fn290 github.com/goccy/linuxwasm2go/p6.Fn290
func Fn290(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn300 github.com/goccy/linuxwasm2go/p0.Fn300
func Fn300(m *base.Module)
//go:linkname Fn301 github.com/goccy/linuxwasm2go/p0.Fn301
func Fn301(m *base.Module, l0 int32)
//go:linkname Fn302 github.com/goccy/linuxwasm2go/p0.Fn302
func Fn302(m *base.Module, l0 int32)
//go:linkname Fn313 github.com/goccy/linuxwasm2go/p6.Fn313
func Fn313(m *base.Module, l0 int64)
//go:linkname Fn352 github.com/goccy/linuxwasm2go/p6.Fn352
func Fn352(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p0.Fn353
func Fn353(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p0.Fn354
func Fn354(m *base.Module, l0 int32) int32
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p6.Fn356
func Fn356(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn357 github.com/goccy/linuxwasm2go/p0.Fn357
func Fn357(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn358 github.com/goccy/linuxwasm2go/p6.Fn358
func Fn358(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn360 github.com/goccy/linuxwasm2go/p0.Fn360
func Fn360(m *base.Module, l0 int64)
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p0.Fn380
func Fn380(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn391 github.com/goccy/linuxwasm2go/p0.Fn391
func Fn391(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn395 github.com/goccy/linuxwasm2go/p0.Fn395
func Fn395(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p0.Fn398
func Fn398(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn400 github.com/goccy/linuxwasm2go/p0.Fn400
func Fn400(m *base.Module, l0 int64)
//go:linkname Fn404 github.com/goccy/linuxwasm2go/p0.Fn404
func Fn404(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn406 github.com/goccy/linuxwasm2go/p0.Fn406
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn489 github.com/goccy/linuxwasm2go/p0.Fn489
func Fn489(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn490 github.com/goccy/linuxwasm2go/p0.Fn490
func Fn490(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn491 github.com/goccy/linuxwasm2go/p0.Fn491
func Fn491(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn492 github.com/goccy/linuxwasm2go/p0.Fn492
func Fn492(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p0.Fn496
func Fn496(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p0.Fn497
func Fn497(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn499 github.com/goccy/linuxwasm2go/p0.Fn499
func Fn499(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn509 github.com/goccy/linuxwasm2go/p3.Fn509
func Fn509(m *base.Module, l0 int64)
//go:linkname Fn513 github.com/goccy/linuxwasm2go/p6.Fn513
func Fn513(m *base.Module, l0 int64) int32
//go:linkname Fn514 github.com/goccy/linuxwasm2go/p0.Fn514
func Fn514(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn516 github.com/goccy/linuxwasm2go/p6.Fn516
func Fn516(m *base.Module, l0 int64)
//go:linkname Fn517 github.com/goccy/linuxwasm2go/p0.Fn517
func Fn517(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn518 github.com/goccy/linuxwasm2go/p0.Fn518
func Fn518(m *base.Module, l0 int64)
//go:linkname Fn519 github.com/goccy/linuxwasm2go/p0.Fn519
func Fn519(m *base.Module, l0 int64)
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p6.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p6.Fn521
func Fn521(m *base.Module, l0 int64)
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p2.Fn528
func Fn528(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn533 github.com/goccy/linuxwasm2go/p4.Fn533
func Fn533(m *base.Module, l0 int64)
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p5.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn541 github.com/goccy/linuxwasm2go/p0.Fn541
func Fn541(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn553 github.com/goccy/linuxwasm2go/p4.Fn553
func Fn553(m *base.Module, l0 int64) int64
//go:linkname Fn558 github.com/goccy/linuxwasm2go/p4.Fn558
func Fn558(m *base.Module, l0 int64)
//go:linkname Fn561 github.com/goccy/linuxwasm2go/p6.Fn561
func Fn561(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p0.Fn589
func Fn589(m *base.Module, l0 int64)
//go:linkname Fn590 github.com/goccy/linuxwasm2go/p0.Fn590
func Fn590(m *base.Module, l0 int64)
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p6.Fn607
func Fn607(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn608 github.com/goccy/linuxwasm2go/p6.Fn608
func Fn608(m *base.Module, l0 int64) int32
//go:linkname Fn609 github.com/goccy/linuxwasm2go/p6.Fn609
func Fn609(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn619 github.com/goccy/linuxwasm2go/p0.Fn619
func Fn619(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn620 github.com/goccy/linuxwasm2go/p0.Fn620
func Fn620(m *base.Module)
//go:linkname Fn622 github.com/goccy/linuxwasm2go/p3.Fn622
func Fn622(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) int64
//go:linkname Fn668 github.com/goccy/linuxwasm2go/p6.Fn668
func Fn668(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn669 github.com/goccy/linuxwasm2go/p6.Fn669
func Fn669(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn670 github.com/goccy/linuxwasm2go/p6.Fn670
func Fn670(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn672 github.com/goccy/linuxwasm2go/p6.Fn672
func Fn672(m *base.Module, l0 int64) int32
//go:linkname Fn674 github.com/goccy/linuxwasm2go/p6.Fn674
func Fn674(m *base.Module, l0 int64)
//go:linkname Fn688 github.com/goccy/linuxwasm2go/p0.Fn688
func Fn688(m *base.Module, l0 int64)
//go:linkname Fn695 github.com/goccy/linuxwasm2go/p6.Fn695
func Fn695(m *base.Module, l0 int64)
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p4.Fn696
func Fn696(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p6.Fn697
func Fn697(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn700 github.com/goccy/linuxwasm2go/p6.Fn700
func Fn700(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn702 github.com/goccy/linuxwasm2go/p6.Fn702
func Fn702(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p0.Fn703
func Fn703(m *base.Module, l0 int64)
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p6.Fn704
func Fn704(m *base.Module, l0 int64)
//go:linkname Fn705 github.com/goccy/linuxwasm2go/p6.Fn705
func Fn705(m *base.Module, l0 int64)
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p6.Fn709
func Fn709(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn714 github.com/goccy/linuxwasm2go/p0.Fn714
func Fn714(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p0.Fn721
func Fn721(m *base.Module, l0 int64)
//go:linkname Fn722 github.com/goccy/linuxwasm2go/p0.Fn722
func Fn722(m *base.Module, l0 int64)
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p4.Fn728
func Fn728(m *base.Module, l0 int64) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p6.Fn753
func Fn753(m *base.Module)
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p5.Fn754
func Fn754(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p5.Fn760
func Fn760(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn761 github.com/goccy/linuxwasm2go/p0.Fn761
func Fn761(m *base.Module, l0 int64)
//go:linkname Fn762 github.com/goccy/linuxwasm2go/p6.Fn762
func Fn762(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p0.Fn763
func Fn763(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn766 github.com/goccy/linuxwasm2go/p0.Fn766
func Fn766(m *base.Module, l0 int64)
//go:linkname Fn775 github.com/goccy/linuxwasm2go/p6.Fn775
func Fn775(m *base.Module, l0 int32) int32
//go:linkname Fn785 github.com/goccy/linuxwasm2go/p0.Fn785
func Fn785(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn786 github.com/goccy/linuxwasm2go/p0.Fn786
func Fn786(m *base.Module, l0 int64)
//go:linkname Fn788 github.com/goccy/linuxwasm2go/p6.Fn788
func Fn788(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn789 github.com/goccy/linuxwasm2go/p0.Fn789
func Fn789(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn794 github.com/goccy/linuxwasm2go/p0.Fn794
func Fn794(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn796 github.com/goccy/linuxwasm2go/p0.Fn796
func Fn796(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p0.Fn799
func Fn799(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p0.Fn805
func Fn805(m *base.Module)
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p0.Fn808
func Fn808(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p0.Fn814
func Fn814(m *base.Module, l0 int64) int64
//go:linkname Fn816 github.com/goccy/linuxwasm2go/p0.Fn816
func Fn816(m *base.Module, l0 int32)
//go:linkname Fn819 github.com/goccy/linuxwasm2go/p0.Fn819
func Fn819(m *base.Module) int32
//go:linkname Fn972 github.com/goccy/linuxwasm2go/p6.Fn972
func Fn972(m *base.Module, l0 int64)
//go:linkname Fn978 github.com/goccy/linuxwasm2go/p2.Fn978
func Fn978(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1002 github.com/goccy/linuxwasm2go/p6.Fn1002
func Fn1002(m *base.Module) int64
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p0.Fn1008
func Fn1008(m *base.Module, l0 int64)
//go:linkname Fn1009 github.com/goccy/linuxwasm2go/p0.Fn1009
func Fn1009(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1010 github.com/goccy/linuxwasm2go/p6.Fn1010
func Fn1010(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1011 github.com/goccy/linuxwasm2go/p5.Fn1011
func Fn1011(m *base.Module, l0 int64)
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p6.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1018 github.com/goccy/linuxwasm2go/p6.Fn1018
func Fn1018(m *base.Module, l0 int64)
//go:linkname Fn1023 github.com/goccy/linuxwasm2go/p6.Fn1023
func Fn1023(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p6.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1025 github.com/goccy/linuxwasm2go/p5.Fn1025
func Fn1025(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1026 github.com/goccy/linuxwasm2go/p6.Fn1026
func Fn1026(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p4.Fn1027
func Fn1027(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1028 github.com/goccy/linuxwasm2go/p6.Fn1028
func Fn1028(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p6.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p6.Fn1030
func Fn1030(m *base.Module, l0 int64) int64
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p6.Fn1031
func Fn1031(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p6.Fn1033
func Fn1033(m *base.Module, l0 int64)
//go:linkname Fn1040 github.com/goccy/linuxwasm2go/p6.Fn1040
func Fn1040(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1041 github.com/goccy/linuxwasm2go/p6.Fn1041
func Fn1041(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1042 github.com/goccy/linuxwasm2go/p6.Fn1042
func Fn1042(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1043 github.com/goccy/linuxwasm2go/p6.Fn1043
func Fn1043(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p5.Fn1044
func Fn1044(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p6.Fn1064
func Fn1064(m *base.Module, l0 int64)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p2.Fn1067
func Fn1067(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1102 github.com/goccy/linuxwasm2go/p6.Fn1102
func Fn1102(m *base.Module, l0 int64) int32
//go:linkname Fn1103 github.com/goccy/linuxwasm2go/p6.Fn1103
func Fn1103(m *base.Module, l0 int64)
//go:linkname Fn1104 github.com/goccy/linuxwasm2go/p0.Fn1104
func Fn1104(m *base.Module, l0 int64)
//go:linkname Fn1105 github.com/goccy/linuxwasm2go/p0.Fn1105
func Fn1105(m *base.Module, l0 int64)
//go:linkname Fn1106 github.com/goccy/linuxwasm2go/p0.Fn1106
func Fn1106(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1107 github.com/goccy/linuxwasm2go/p0.Fn1107
func Fn1107(m *base.Module, l0 int64)
//go:linkname Fn1108 github.com/goccy/linuxwasm2go/p0.Fn1108
func Fn1108(m *base.Module, l0 int64)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p6.Fn1109
func Fn1109(m *base.Module, l0 int64)
//go:linkname Fn1110 github.com/goccy/linuxwasm2go/p6.Fn1110
func Fn1110(m *base.Module, l0 int64) int32
//go:linkname Fn1113 github.com/goccy/linuxwasm2go/p6.Fn1113
func Fn1113(m *base.Module, l0 int64) int32
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p6.Fn1116
func Fn1116(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1118 github.com/goccy/linuxwasm2go/p6.Fn1118
func Fn1118(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1122 github.com/goccy/linuxwasm2go/p6.Fn1122
func Fn1122(m *base.Module, l0 int64)
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p0.Fn1123
func Fn1123(m *base.Module, l0 int64)
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p0.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p0.Fn1128
func Fn1128(m *base.Module, l0 int64)
//go:linkname Fn1129 github.com/goccy/linuxwasm2go/p0.Fn1129
func Fn1129(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1132 github.com/goccy/linuxwasm2go/p0.Fn1132
func Fn1132(m *base.Module, l0 int64)
//go:linkname Fn1133 github.com/goccy/linuxwasm2go/p0.Fn1133
func Fn1133(m *base.Module, l0 int64)
//go:linkname Fn1134 github.com/goccy/linuxwasm2go/p0.Fn1134
func Fn1134(m *base.Module, l0 int64)
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p0.Fn1139
func Fn1139(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p0.Fn1143
func Fn1143(m *base.Module, l0 int64)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p0.Fn1158
func Fn1158(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1180 github.com/goccy/linuxwasm2go/p0.Fn1180
func Fn1180(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1200 github.com/goccy/linuxwasm2go/p0.Fn1200
func Fn1200(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1201 github.com/goccy/linuxwasm2go/p0.Fn1201
func Fn1201(m *base.Module, l0 int64) int32
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p6.Fn1239
func Fn1239(m *base.Module, l0 int64) int32
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p6.Fn1242
func Fn1242(m *base.Module, l0 int32) int64
//go:linkname Fn1250 github.com/goccy/linuxwasm2go/p5.Fn1250
func Fn1250(m *base.Module, l0 int64)
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p0.Fn1289
func Fn1289(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p6.Fn1290
func Fn1290(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p5.Fn1292
func Fn1292(m *base.Module)
//go:linkname Fn1293 github.com/goccy/linuxwasm2go/p6.Fn1293
func Fn1293(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1295 github.com/goccy/linuxwasm2go/p6.Fn1295
func Fn1295(m *base.Module)
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p6.Fn1300
func Fn1300(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn1302 github.com/goccy/linuxwasm2go/p0.Fn1302
func Fn1302(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1305 github.com/goccy/linuxwasm2go/p6.Fn1305
func Fn1305(m *base.Module, l0 int32)
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p5.Fn1318
func Fn1318(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1322 github.com/goccy/linuxwasm2go/p6.Fn1322
func Fn1322(m *base.Module, l0 int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p0.Fn1323
func Fn1323(m *base.Module, l0 int64)
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p6.Fn1332
func Fn1332(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p6.Fn1333
func Fn1333(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p6.Fn1334
func Fn1334(m *base.Module, l0 int32) int64
//go:linkname Fn1335 github.com/goccy/linuxwasm2go/p6.Fn1335
func Fn1335(m *base.Module, l0 int32) int64
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p6.Fn1338
func Fn1338(m *base.Module, l0 int64) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p6.Fn1347
func Fn1347(m *base.Module, l0 int64) int64
//go:linkname Fn1348 github.com/goccy/linuxwasm2go/p0.Fn1348
func Fn1348(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p6.Fn1349
func Fn1349(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p0.Fn1350
func Fn1350(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p0.Fn1353
func Fn1353(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1355 github.com/goccy/linuxwasm2go/p0.Fn1355
func Fn1355(m *base.Module, l0 int64)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p5.Fn1357
func Fn1357(m *base.Module, l0 int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p5.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1359 github.com/goccy/linuxwasm2go/p0.Fn1359
func Fn1359(m *base.Module, l0 int64) int32
//go:linkname Fn1360 github.com/goccy/linuxwasm2go/p6.Fn1360
func Fn1360(m *base.Module, l0 int64) int32
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p5.Fn1368
func Fn1368(m *base.Module, l0 int64) int64
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p0.Fn1373
func Fn1373(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p0.Fn1374
func Fn1374(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p0.Fn1375
func Fn1375(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p0.Fn1376
func Fn1376(m *base.Module, l0 int64)
//go:linkname Fn1378 github.com/goccy/linuxwasm2go/p0.Fn1378
func Fn1378(m *base.Module)
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p0.Fn1384
func Fn1384(m *base.Module, l0 int64) int64
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p6.Fn1385
func Fn1385(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn1387 github.com/goccy/linuxwasm2go/p4.Fn1387
func Fn1387(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1398 github.com/goccy/linuxwasm2go/p0.Fn1398
func Fn1398(m *base.Module, l0 int64) int64
//go:linkname Fn1407 github.com/goccy/linuxwasm2go/p0.Fn1407
func Fn1407(m *base.Module, l0 int32)
//go:linkname Fn1411 github.com/goccy/linuxwasm2go/p0.Fn1411
func Fn1411(m *base.Module, l0 int64)
//go:linkname Fn1412 github.com/goccy/linuxwasm2go/p0.Fn1412
func Fn1412(m *base.Module) int64
//go:linkname Fn1413 github.com/goccy/linuxwasm2go/p0.Fn1413
func Fn1413(m *base.Module, l0 int32) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p6.Fn1415
func Fn1415(m *base.Module) int64
//go:linkname Fn1416 github.com/goccy/linuxwasm2go/p5.Fn1416
func Fn1416(m *base.Module, l0 int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p5.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1431 github.com/goccy/linuxwasm2go/p6.Fn1431
func Fn1431(m *base.Module, l0 int64)
//go:linkname Fn1433 github.com/goccy/linuxwasm2go/p5.Fn1433
func Fn1433(m *base.Module) int64
//go:linkname Fn1434 github.com/goccy/linuxwasm2go/p6.Fn1434
func Fn1434(m *base.Module) int64
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p0.Fn1509
func Fn1509(m *base.Module, l0 int64)
//go:linkname Fn1522 github.com/goccy/linuxwasm2go/p0.Fn1522
func Fn1522(m *base.Module, l0 int64)
//go:linkname Fn1558 github.com/goccy/linuxwasm2go/p4.Fn1558
func Fn1558(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1590 github.com/goccy/linuxwasm2go/p0.Fn1590
func Fn1590(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p0.Fn1591
func Fn1591(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1601 github.com/goccy/linuxwasm2go/p6.Fn1601
func Fn1601(m *base.Module) int64
//go:linkname Fn1609 github.com/goccy/linuxwasm2go/p0.Fn1609
func Fn1609(m *base.Module, l0 int64)
//go:linkname Fn1613 github.com/goccy/linuxwasm2go/p6.Fn1613
func Fn1613(m *base.Module) int32
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p0.Fn1621
func Fn1621(m *base.Module, l0 int64)
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p0.Fn1646
func Fn1646(m *base.Module, l0 int64)
//go:linkname Fn1647 github.com/goccy/linuxwasm2go/p3.Fn1647
func Fn1647(m *base.Module, l0 int32, l1 int32) int32
//go:linkname Fn1671 github.com/goccy/linuxwasm2go/p6.Fn1671
func Fn1671(m *base.Module)
//go:linkname Fn1674 github.com/goccy/linuxwasm2go/p0.Fn1674
func Fn1674(m *base.Module, l0 int64)
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p2.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1708 github.com/goccy/linuxwasm2go/p0.Fn1708
func Fn1708(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn1729 github.com/goccy/linuxwasm2go/p4.Fn1729
func Fn1729(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1730 github.com/goccy/linuxwasm2go/p5.Fn1730
func Fn1730(m *base.Module, l0 int64)
//go:linkname Fn1796 github.com/goccy/linuxwasm2go/p0.Fn1796
func Fn1796(m *base.Module, l0 int64)
//go:linkname Fn1828 github.com/goccy/linuxwasm2go/p0.Fn1828
func Fn1828(m *base.Module, l0 int64)
//go:linkname Fn1844 github.com/goccy/linuxwasm2go/p0.Fn1844
func Fn1844(m *base.Module, l0 int64)
//go:linkname Fn1848 github.com/goccy/linuxwasm2go/p3.Fn1848
func Fn1848(m *base.Module, l0 int64) int32
//go:linkname Fn1851 github.com/goccy/linuxwasm2go/p0.Fn1851
func Fn1851(m *base.Module, l0 int64)
//go:linkname Fn1852 github.com/goccy/linuxwasm2go/p5.Fn1852
func Fn1852(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1853 github.com/goccy/linuxwasm2go/p5.Fn1853
func Fn1853(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1854 github.com/goccy/linuxwasm2go/p5.Fn1854
func Fn1854(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1856 github.com/goccy/linuxwasm2go/p5.Fn1856
func Fn1856(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1857 github.com/goccy/linuxwasm2go/p5.Fn1857
func Fn1857(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p6.Fn1873
func Fn1873(m *base.Module, l0 int64) int32
//go:linkname Fn1883 github.com/goccy/linuxwasm2go/p0.Fn1883
func Fn1883(m *base.Module, l0 int64)
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p6.Fn1917
func Fn1917(m *base.Module, l0 int64)
//go:linkname Fn1919 github.com/goccy/linuxwasm2go/p5.Fn1919
func Fn1919(m *base.Module, l0 int32) int64
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p6.Fn1920
func Fn1920(m *base.Module, l0 int64)
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p0.Fn1923
func Fn1923(m *base.Module, l0 int64)
//go:linkname Fn1966 github.com/goccy/linuxwasm2go/p6.Fn1966
func Fn1966(m *base.Module, l0 int64) int32
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p0.Fn1968
func Fn1968(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1974 github.com/goccy/linuxwasm2go/p5.Fn1974
func Fn1974(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1979 github.com/goccy/linuxwasm2go/p0.Fn1979
func Fn1979(m *base.Module, l0 int64)
//go:linkname Fn1980 github.com/goccy/linuxwasm2go/p0.Fn1980
func Fn1980(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p6.Fn1981
func Fn1981(m *base.Module, l0 int64)
//go:linkname Fn1983 github.com/goccy/linuxwasm2go/p6.Fn1983
func Fn1983(m *base.Module, l0 int64)
//go:linkname Fn1985 github.com/goccy/linuxwasm2go/p0.Fn1985
func Fn1985(m *base.Module, l0 int64)
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p0.Fn1988
func Fn1988(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p4.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2014 github.com/goccy/linuxwasm2go/p0.Fn2014
func Fn2014(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2019 github.com/goccy/linuxwasm2go/p6.Fn2019
func Fn2019(m *base.Module, l0 int64)
//go:linkname Fn2025 github.com/goccy/linuxwasm2go/p0.Fn2025
func Fn2025(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2043 github.com/goccy/linuxwasm2go/p6.Fn2043
func Fn2043(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2059 github.com/goccy/linuxwasm2go/p0.Fn2059
func Fn2059(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2064 github.com/goccy/linuxwasm2go/p6.Fn2064
func Fn2064(m *base.Module, l0 int64) int32
//go:linkname Fn2065 github.com/goccy/linuxwasm2go/p6.Fn2065
func Fn2065(m *base.Module, l0 int64)
//go:linkname Fn2066 github.com/goccy/linuxwasm2go/p5.Fn2066
func Fn2066(m *base.Module, l0 int64)
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p0.Fn2068
func Fn2068(m *base.Module, l0 int64)
//go:linkname Fn2078 github.com/goccy/linuxwasm2go/p6.Fn2078
func Fn2078(m *base.Module, l0 int64)
//go:linkname Fn2083 github.com/goccy/linuxwasm2go/p3.Fn2083
func Fn2083(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2087 github.com/goccy/linuxwasm2go/p0.Fn2087
func Fn2087(m *base.Module, l0 int64)
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p0.Fn2088
func Fn2088(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2091 github.com/goccy/linuxwasm2go/p0.Fn2091
func Fn2091(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2095 github.com/goccy/linuxwasm2go/p0.Fn2095
func Fn2095(m *base.Module)
//go:linkname Fn2097 github.com/goccy/linuxwasm2go/p0.Fn2097
func Fn2097(m *base.Module)
//go:linkname Fn2101 github.com/goccy/linuxwasm2go/p0.Fn2101
func Fn2101(m *base.Module)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p0.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2109 github.com/goccy/linuxwasm2go/p0.Fn2109
func Fn2109(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2111 github.com/goccy/linuxwasm2go/p6.Fn2111
func Fn2111(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2115 github.com/goccy/linuxwasm2go/p6.Fn2115
func Fn2115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p5.Fn2117
func Fn2117(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2122 github.com/goccy/linuxwasm2go/p6.Fn2122
func Fn2122(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2142 github.com/goccy/linuxwasm2go/p6.Fn2142
func Fn2142(m *base.Module, l0 int32) int64
//go:linkname Fn2143 github.com/goccy/linuxwasm2go/p6.Fn2143
func Fn2143(m *base.Module, l0 int64)
//go:linkname Fn2144 github.com/goccy/linuxwasm2go/p0.Fn2144
func Fn2144(m *base.Module, l0 int64)
//go:linkname Fn2161 github.com/goccy/linuxwasm2go/p4.Fn2161
func Fn2161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn2217 github.com/goccy/linuxwasm2go/p0.Fn2217
func Fn2217(m *base.Module, l0 int64)
//go:linkname Fn2219 github.com/goccy/linuxwasm2go/p0.Fn2219
func Fn2219(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p0.Fn2221
func Fn2221(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2230 github.com/goccy/linuxwasm2go/p6.Fn2230
func Fn2230(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p6.Fn2233
func Fn2233(m *base.Module, l0 int64) int64
//go:linkname Fn2235 github.com/goccy/linuxwasm2go/p0.Fn2235
func Fn2235(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p4.Fn2237
func Fn2237(m *base.Module, l0 int64) int32
//go:linkname Fn2238 github.com/goccy/linuxwasm2go/p5.Fn2238
func Fn2238(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2239 github.com/goccy/linuxwasm2go/p5.Fn2239
func Fn2239(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2246 github.com/goccy/linuxwasm2go/p6.Fn2246
func Fn2246(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2264 github.com/goccy/linuxwasm2go/p4.Fn2264
func Fn2264(m *base.Module, l0 int64) int32
//go:linkname Fn2270 github.com/goccy/linuxwasm2go/p6.Fn2270
func Fn2270(m *base.Module, l0 int64) int64
//go:linkname Fn2298 github.com/goccy/linuxwasm2go/p0.Fn2298
func Fn2298(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2304 github.com/goccy/linuxwasm2go/p0.Fn2304
func Fn2304(m *base.Module, l0 int64)
//go:linkname Fn2315 github.com/goccy/linuxwasm2go/p3.Fn2315
func Fn2315(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2316 github.com/goccy/linuxwasm2go/p3.Fn2316
func Fn2316(m *base.Module, l0 int64)
//go:linkname Fn2317 github.com/goccy/linuxwasm2go/p6.Fn2317
func Fn2317(m *base.Module) int32
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p5.Fn2320
func Fn2320(m *base.Module, l0 int64) int64
//go:linkname Fn2324 github.com/goccy/linuxwasm2go/p6.Fn2324
func Fn2324(m *base.Module, l0 int64)
//go:linkname Fn2325 github.com/goccy/linuxwasm2go/p0.Fn2325
func Fn2325(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2349 github.com/goccy/linuxwasm2go/p6.Fn2349
func Fn2349(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2351 github.com/goccy/linuxwasm2go/p4.Fn2351
func Fn2351(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2356 github.com/goccy/linuxwasm2go/p4.Fn2356
func Fn2356(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2358 github.com/goccy/linuxwasm2go/p6.Fn2358
func Fn2358(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2380 github.com/goccy/linuxwasm2go/p0.Fn2380
func Fn2380(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2397 github.com/goccy/linuxwasm2go/p0.Fn2397
func Fn2397(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2398 github.com/goccy/linuxwasm2go/p0.Fn2398
func Fn2398(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2399 github.com/goccy/linuxwasm2go/p0.Fn2399
func Fn2399(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p0.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2403 github.com/goccy/linuxwasm2go/p0.Fn2403
func Fn2403(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2405 github.com/goccy/linuxwasm2go/p0.Fn2405
func Fn2405(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2407 github.com/goccy/linuxwasm2go/p6.Fn2407
func Fn2407(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2409 github.com/goccy/linuxwasm2go/p6.Fn2409
func Fn2409(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2410 github.com/goccy/linuxwasm2go/p4.Fn2410
func Fn2410(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2420 github.com/goccy/linuxwasm2go/p0.Fn2420
func Fn2420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p6.Fn2421
func Fn2421(m *base.Module, l0 int64)
//go:linkname Fn2428 github.com/goccy/linuxwasm2go/p4.Fn2428
func Fn2428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p0.Fn2436
func Fn2436(m *base.Module)
//go:linkname Fn2437 github.com/goccy/linuxwasm2go/p0.Fn2437
func Fn2437(m *base.Module)
//go:linkname Fn2450 github.com/goccy/linuxwasm2go/p6.Fn2450
func Fn2450(m *base.Module, l0 int64)
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p6.Fn2455
func Fn2455(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn2458 github.com/goccy/linuxwasm2go/p6.Fn2458
func Fn2458(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2468 github.com/goccy/linuxwasm2go/p0.Fn2468
func Fn2468(m *base.Module, l0 int64)
//go:linkname Fn2469 github.com/goccy/linuxwasm2go/p0.Fn2469
func Fn2469(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p0.Fn2481
func Fn2481(m *base.Module, l0 int64)
//go:linkname Fn2482 github.com/goccy/linuxwasm2go/p6.Fn2482
func Fn2482(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2483 github.com/goccy/linuxwasm2go/p0.Fn2483
func Fn2483(m *base.Module, l0 int64)
//go:linkname Fn2484 github.com/goccy/linuxwasm2go/p0.Fn2484
func Fn2484(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn2485 github.com/goccy/linuxwasm2go/p4.Fn2485
func Fn2485(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p3.Fn2487
func Fn2487(m *base.Module, l0 int64) int64
//go:linkname Fn2494 github.com/goccy/linuxwasm2go/p4.Fn2494
func Fn2494(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2498 github.com/goccy/linuxwasm2go/p5.Fn2498
func Fn2498(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p0.Fn2508
func Fn2508(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2509 github.com/goccy/linuxwasm2go/p0.Fn2509
func Fn2509(m *base.Module, l0 int64) int32
//go:linkname Fn2511 github.com/goccy/linuxwasm2go/p0.Fn2511
func Fn2511(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2521 github.com/goccy/linuxwasm2go/p0.Fn2521
func Fn2521(m *base.Module, l0 int64) int32
//go:linkname Fn2527 github.com/goccy/linuxwasm2go/p0.Fn2527
func Fn2527(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2538 github.com/goccy/linuxwasm2go/p0.Fn2538
func Fn2538(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2540 github.com/goccy/linuxwasm2go/p5.Fn2540
func Fn2540(m *base.Module, l0 int64) int32
//go:linkname Fn2541 github.com/goccy/linuxwasm2go/p5.Fn2541
func Fn2541(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2542 github.com/goccy/linuxwasm2go/p4.Fn2542
func Fn2542(m *base.Module, l0 int64) int32
//go:linkname Fn2545 github.com/goccy/linuxwasm2go/p0.Fn2545
func Fn2545(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2546 github.com/goccy/linuxwasm2go/p0.Fn2546
func Fn2546(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2549 github.com/goccy/linuxwasm2go/p3.Fn2549
func Fn2549(m *base.Module, l0 int64) int64
//go:linkname Fn2550 github.com/goccy/linuxwasm2go/p5.Fn2550
func Fn2550(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32) int64
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p5.Fn2554
func Fn2554(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p6.Fn2556
func Fn2556(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2559 github.com/goccy/linuxwasm2go/p0.Fn2559
func Fn2559(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2560 github.com/goccy/linuxwasm2go/p0.Fn2560
func Fn2560(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p5.Fn2570
func Fn2570(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2587 github.com/goccy/linuxwasm2go/p0.Fn2587
func Fn2587(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p0.Fn2596
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2598 github.com/goccy/linuxwasm2go/p6.Fn2598
func Fn2598(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p0.Fn2601
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2606 github.com/goccy/linuxwasm2go/p0.Fn2606
func Fn2606(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p6.Fn2614
func Fn2614(m *base.Module, l0 int64)
//go:linkname Fn2636 github.com/goccy/linuxwasm2go/p2.Fn2636
func Fn2636(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2659 github.com/goccy/linuxwasm2go/p0.Fn2659
func Fn2659(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p0.Fn2660
func Fn2660(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2661 github.com/goccy/linuxwasm2go/p0.Fn2661
func Fn2661(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2663 github.com/goccy/linuxwasm2go/p0.Fn2663
func Fn2663(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2664 github.com/goccy/linuxwasm2go/p0.Fn2664
func Fn2664(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2665 github.com/goccy/linuxwasm2go/p0.Fn2665
func Fn2665(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2666 github.com/goccy/linuxwasm2go/p0.Fn2666
func Fn2666(m *base.Module, l0 int64)
//go:linkname Fn2668 github.com/goccy/linuxwasm2go/p0.Fn2668
func Fn2668(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2669 github.com/goccy/linuxwasm2go/p0.Fn2669
func Fn2669(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2670 github.com/goccy/linuxwasm2go/p0.Fn2670
func Fn2670(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn2671 github.com/goccy/linuxwasm2go/p0.Fn2671
func Fn2671(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn2674 github.com/goccy/linuxwasm2go/p4.Fn2674
func Fn2674(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2675 github.com/goccy/linuxwasm2go/p0.Fn2675
func Fn2675(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2676 github.com/goccy/linuxwasm2go/p0.Fn2676
func Fn2676(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2677 github.com/goccy/linuxwasm2go/p0.Fn2677
func Fn2677(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2678 github.com/goccy/linuxwasm2go/p5.Fn2678
func Fn2678(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p0.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2684 github.com/goccy/linuxwasm2go/p5.Fn2684
func Fn2684(m *base.Module, l0 int64) int64
//go:linkname Fn2687 github.com/goccy/linuxwasm2go/p0.Fn2687
func Fn2687(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2688 github.com/goccy/linuxwasm2go/p0.Fn2688
func Fn2688(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p0.Fn2689
func Fn2689(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2777 github.com/goccy/linuxwasm2go/p0.Fn2777
func Fn2777(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2792 github.com/goccy/linuxwasm2go/p0.Fn2792
func Fn2792(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2808 github.com/goccy/linuxwasm2go/p5.Fn2808
func Fn2808(m *base.Module, l0 int64) int32
//go:linkname Fn2810 github.com/goccy/linuxwasm2go/p6.Fn2810
func Fn2810(m *base.Module, l0 int64) int32
//go:linkname Fn2812 github.com/goccy/linuxwasm2go/p4.Fn2812
func Fn2812(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2819 github.com/goccy/linuxwasm2go/p3.Fn2819
func Fn2819(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p4.Fn2825
func Fn2825(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2846 github.com/goccy/linuxwasm2go/p6.Fn2846
func Fn2846(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2847 github.com/goccy/linuxwasm2go/p0.Fn2847
func Fn2847(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2848 github.com/goccy/linuxwasm2go/p6.Fn2848
func Fn2848(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2851 github.com/goccy/linuxwasm2go/p5.Fn2851
func Fn2851(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p0.Fn2857
func Fn2857(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2869 github.com/goccy/linuxwasm2go/p6.Fn2869
func Fn2869(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p0.Fn2872
func Fn2872(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2877 github.com/goccy/linuxwasm2go/p0.Fn2877
func Fn2877(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2878 github.com/goccy/linuxwasm2go/p0.Fn2878
func Fn2878(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2906 github.com/goccy/linuxwasm2go/p0.Fn2906
func Fn2906(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn2907 github.com/goccy/linuxwasm2go/p5.Fn2907
func Fn2907(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn2909 github.com/goccy/linuxwasm2go/p0.Fn2909
func Fn2909(m *base.Module, l0 int64)
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p0.Fn2910
func Fn2910(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn2916 github.com/goccy/linuxwasm2go/p0.Fn2916
func Fn2916(m *base.Module, l0 int64)
//go:linkname Fn2927 github.com/goccy/linuxwasm2go/p0.Fn2927
func Fn2927(m *base.Module, l0 int64)
//go:linkname Fn2944 github.com/goccy/linuxwasm2go/p3.Fn2944
func Fn2944(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2946 github.com/goccy/linuxwasm2go/p3.Fn2946
func Fn2946(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2958 github.com/goccy/linuxwasm2go/p6.Fn2958
func Fn2958(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2981 github.com/goccy/linuxwasm2go/p6.Fn2981
func Fn2981(m *base.Module, l0 int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p4.Fn2989
func Fn2989(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3010 github.com/goccy/linuxwasm2go/p4.Fn3010
func Fn3010(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3058 github.com/goccy/linuxwasm2go/p0.Fn3058
func Fn3058(m *base.Module, l0 int64) int64
//go:linkname Fn3059 github.com/goccy/linuxwasm2go/p0.Fn3059
func Fn3059(m *base.Module, l0 int64)
//go:linkname Fn3061 github.com/goccy/linuxwasm2go/p0.Fn3061
func Fn3061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3062 github.com/goccy/linuxwasm2go/p6.Fn3062
func Fn3062(m *base.Module, l0 int64)
//go:linkname Fn3063 github.com/goccy/linuxwasm2go/p0.Fn3063
func Fn3063(m *base.Module, l0 int64)
//go:linkname Fn3069 github.com/goccy/linuxwasm2go/p6.Fn3069
func Fn3069(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3070 github.com/goccy/linuxwasm2go/p5.Fn3070
func Fn3070(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3082 github.com/goccy/linuxwasm2go/p0.Fn3082
func Fn3082(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3083 github.com/goccy/linuxwasm2go/p0.Fn3083
func Fn3083(m *base.Module, l0 int64)
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p5.Fn3087
func Fn3087(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3092 github.com/goccy/linuxwasm2go/p5.Fn3092
func Fn3092(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3093 github.com/goccy/linuxwasm2go/p6.Fn3093
func Fn3093(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p6.Fn3096
func Fn3096(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p6.Fn3097
func Fn3097(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p5.Fn3098
func Fn3098(m *base.Module, l0 int64) int32
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p6.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3111 github.com/goccy/linuxwasm2go/p0.Fn3111
func Fn3111(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3114 github.com/goccy/linuxwasm2go/p0.Fn3114
func Fn3114(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3121 github.com/goccy/linuxwasm2go/p5.Fn3121
func Fn3121(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3126 github.com/goccy/linuxwasm2go/p5.Fn3126
func Fn3126(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3128 github.com/goccy/linuxwasm2go/p0.Fn3128
func Fn3128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3129 github.com/goccy/linuxwasm2go/p0.Fn3129
func Fn3129(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3134 github.com/goccy/linuxwasm2go/p5.Fn3134
func Fn3134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3137 github.com/goccy/linuxwasm2go/p3.Fn3137
func Fn3137(m *base.Module, l0 int64) int32
//go:linkname Fn3143 github.com/goccy/linuxwasm2go/p6.Fn3143
func Fn3143(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3155 github.com/goccy/linuxwasm2go/p0.Fn3155
func Fn3155(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p0.Fn3178
func Fn3178(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3181 github.com/goccy/linuxwasm2go/p0.Fn3181
func Fn3181(m *base.Module, l0 int64)
//go:linkname Fn3182 github.com/goccy/linuxwasm2go/p0.Fn3182
func Fn3182(m *base.Module, l0 int64) int32
//go:linkname Fn3183 github.com/goccy/linuxwasm2go/p0.Fn3183
func Fn3183(m *base.Module, l0 int64)
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p0.Fn3185
func Fn3185(m *base.Module, l0 int64) int64
//go:linkname Fn3192 github.com/goccy/linuxwasm2go/p6.Fn3192
func Fn3192(m *base.Module, l0 int64) int64
//go:linkname Fn3194 github.com/goccy/linuxwasm2go/p0.Fn3194
func Fn3194(m *base.Module, l0 int64)
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p6.Fn3203
func Fn3203(m *base.Module, l0 int64)
//go:linkname Fn3211 github.com/goccy/linuxwasm2go/p0.Fn3211
func Fn3211(m *base.Module, l0 int64)
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p0.Fn3214
func Fn3214(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3220 github.com/goccy/linuxwasm2go/p0.Fn3220
func Fn3220(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3230 github.com/goccy/linuxwasm2go/p6.Fn3230
func Fn3230(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p0.Fn3231
func Fn3231(m *base.Module, l0 int64)
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p0.Fn3246
func Fn3246(m *base.Module, l0 int64) int64
//go:linkname Fn3249 github.com/goccy/linuxwasm2go/p6.Fn3249
func Fn3249(m *base.Module, l0 int64)
//go:linkname Fn3250 github.com/goccy/linuxwasm2go/p6.Fn3250
func Fn3250(m *base.Module, l0 int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p6.Fn3251
func Fn3251(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3252 github.com/goccy/linuxwasm2go/p6.Fn3252
func Fn3252(m *base.Module, l0 int64)
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p6.Fn3255
func Fn3255(m *base.Module, l0 int64)
//go:linkname Fn3257 github.com/goccy/linuxwasm2go/p6.Fn3257
func Fn3257(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3258 github.com/goccy/linuxwasm2go/p6.Fn3258
func Fn3258(m *base.Module, l0 int64)
//go:linkname Fn3263 github.com/goccy/linuxwasm2go/p6.Fn3263
func Fn3263(m *base.Module) int32
//go:linkname Fn3264 github.com/goccy/linuxwasm2go/p6.Fn3264
func Fn3264(m *base.Module, l0 int64) int64
//go:linkname Fn3265 github.com/goccy/linuxwasm2go/p6.Fn3265
func Fn3265(m *base.Module, l0 int64)
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p0.Fn3266
func Fn3266(m *base.Module, l0 int64)
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p5.Fn3270
func Fn3270(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3272 github.com/goccy/linuxwasm2go/p5.Fn3272
func Fn3272(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p6.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p0.Fn3277
func Fn3277(m *base.Module, l0 int64)
//go:linkname Fn3280 github.com/goccy/linuxwasm2go/p6.Fn3280
func Fn3280(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3282 github.com/goccy/linuxwasm2go/p0.Fn3282
func Fn3282(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p5.Fn3287
func Fn3287(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3290 github.com/goccy/linuxwasm2go/p0.Fn3290
func Fn3290(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3297 github.com/goccy/linuxwasm2go/p0.Fn3297
func Fn3297(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p6.Fn3301
func Fn3301(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3314 github.com/goccy/linuxwasm2go/p6.Fn3314
func Fn3314(m *base.Module, l0 int64)
//go:linkname Fn3329 github.com/goccy/linuxwasm2go/p0.Fn3329
func Fn3329(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3330 github.com/goccy/linuxwasm2go/p0.Fn3330
func Fn3330(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p0.Fn3332
func Fn3332(m *base.Module, l0 int64)
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p4.Fn3334
func Fn3334(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3336 github.com/goccy/linuxwasm2go/p6.Fn3336
func Fn3336(m *base.Module, l0 int32) int32
//go:linkname Fn3337 github.com/goccy/linuxwasm2go/p6.Fn3337
func Fn3337(m *base.Module, l0 int32)
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p6.Fn3338
func Fn3338(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3339 github.com/goccy/linuxwasm2go/p6.Fn3339
func Fn3339(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3343 github.com/goccy/linuxwasm2go/p6.Fn3343
func Fn3343(m *base.Module, l0 int32) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p0.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p0.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3387 github.com/goccy/linuxwasm2go/p6.Fn3387
func Fn3387(m *base.Module, l0 int64) int64
//go:linkname Fn3388 github.com/goccy/linuxwasm2go/p6.Fn3388
func Fn3388(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p0.Fn3389
func Fn3389(m *base.Module, l0 int64)
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p6.Fn3390
func Fn3390(m *base.Module, l0 int64) int64
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p0.Fn3392
func Fn3392(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3400 github.com/goccy/linuxwasm2go/p0.Fn3400
func Fn3400(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3402 github.com/goccy/linuxwasm2go/p0.Fn3402
func Fn3402(m *base.Module)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p3.Fn3405
func Fn3405(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p0.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3410 github.com/goccy/linuxwasm2go/p4.Fn3410
func Fn3410(m *base.Module, l0 int64) int64
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p2.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p0.Fn3428
func Fn3428(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p0.Fn3429
func Fn3429(m *base.Module, l0 int64)
//go:linkname Fn3436 github.com/goccy/linuxwasm2go/p3.Fn3436
func Fn3436(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p6.Fn3494
func Fn3494(m *base.Module, l0 int64)
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p6.Fn3495
func Fn3495(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3496 github.com/goccy/linuxwasm2go/p3.Fn3496
func Fn3496(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3497 github.com/goccy/linuxwasm2go/p5.Fn3497
func Fn3497(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3498 github.com/goccy/linuxwasm2go/p6.Fn3498
func Fn3498(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3500 github.com/goccy/linuxwasm2go/p5.Fn3500
func Fn3500(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p5.Fn3531
func Fn3531(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3560 github.com/goccy/linuxwasm2go/p6.Fn3560
func Fn3560(m *base.Module, l0 int64) int32
//go:linkname Fn3584 github.com/goccy/linuxwasm2go/p6.Fn3584
func Fn3584(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3603 github.com/goccy/linuxwasm2go/p0.Fn3603
func Fn3603(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3669 github.com/goccy/linuxwasm2go/p5.Fn3669
func Fn3669(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3681 github.com/goccy/linuxwasm2go/p6.Fn3681
func Fn3681(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3688 github.com/goccy/linuxwasm2go/p6.Fn3688
func Fn3688(m *base.Module, l0 int64) int32
//go:linkname Fn3692 github.com/goccy/linuxwasm2go/p6.Fn3692
func Fn3692(m *base.Module, l0 int64)
//go:linkname Fn3707 github.com/goccy/linuxwasm2go/p6.Fn3707
func Fn3707(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3710 github.com/goccy/linuxwasm2go/p6.Fn3710
func Fn3710(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3712 github.com/goccy/linuxwasm2go/p4.Fn3712
func Fn3712(m *base.Module, l0 int64)
//go:linkname Fn3714 github.com/goccy/linuxwasm2go/p6.Fn3714
func Fn3714(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p6.Fn3733
func Fn3733(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p6.Fn3734
func Fn3734(m *base.Module, l0 int64)
//go:linkname Fn3741 github.com/goccy/linuxwasm2go/p6.Fn3741
func Fn3741(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3743 github.com/goccy/linuxwasm2go/p6.Fn3743
func Fn3743(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p6.Fn3744
func Fn3744(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3748 github.com/goccy/linuxwasm2go/p4.Fn3748
func Fn3748(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3749 github.com/goccy/linuxwasm2go/p5.Fn3749
func Fn3749(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p0.Fn3751
func Fn3751(m *base.Module, l0 int64)
//go:linkname Fn3756 github.com/goccy/linuxwasm2go/p6.Fn3756
func Fn3756(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3779 github.com/goccy/linuxwasm2go/p4.Fn3779
func Fn3779(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3782 github.com/goccy/linuxwasm2go/p4.Fn3782
func Fn3782(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3804 github.com/goccy/linuxwasm2go/p6.Fn3804
func Fn3804(m *base.Module, l0 int64)
//go:linkname Fn3805 github.com/goccy/linuxwasm2go/p6.Fn3805
func Fn3805(m *base.Module, l0 int64)
//go:linkname Fn3807 github.com/goccy/linuxwasm2go/p6.Fn3807
func Fn3807(m *base.Module, l0 int64)
//go:linkname Fn3815 github.com/goccy/linuxwasm2go/p4.Fn3815
func Fn3815(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3817 github.com/goccy/linuxwasm2go/p3.Fn3817
func Fn3817(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3818 github.com/goccy/linuxwasm2go/p6.Fn3818
func Fn3818(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3820 github.com/goccy/linuxwasm2go/p6.Fn3820
func Fn3820(m *base.Module, l0 int64)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p4.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p6.Fn3825
func Fn3825(m *base.Module, l0 int64)
//go:linkname Fn3827 github.com/goccy/linuxwasm2go/p6.Fn3827
func Fn3827(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p5.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3832 github.com/goccy/linuxwasm2go/p6.Fn3832
func Fn3832(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3833 github.com/goccy/linuxwasm2go/p5.Fn3833
func Fn3833(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3849 github.com/goccy/linuxwasm2go/p6.Fn3849
func Fn3849(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3851 github.com/goccy/linuxwasm2go/p0.Fn3851
func Fn3851(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3893 github.com/goccy/linuxwasm2go/p6.Fn3893
func Fn3893(m *base.Module, l0 int64)
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p0.Fn3897
func Fn3897(m *base.Module, l0 int64)
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p0.Fn3898
func Fn3898(m *base.Module, l0 int64)
//go:linkname Fn3901 github.com/goccy/linuxwasm2go/p0.Fn3901
func Fn3901(m *base.Module, l0 int64)
//go:linkname Fn3902 github.com/goccy/linuxwasm2go/p6.Fn3902
func Fn3902(m *base.Module, l0 int64)
//go:linkname Fn3906 github.com/goccy/linuxwasm2go/p3.Fn3906
func Fn3906(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3907 github.com/goccy/linuxwasm2go/p0.Fn3907
func Fn3907(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p0.Fn4009
func Fn4009(m *base.Module, l0 int64)
//go:linkname Fn4044 github.com/goccy/linuxwasm2go/p0.Fn4044
func Fn4044(m *base.Module, l0 int64)
//go:linkname Fn4046 github.com/goccy/linuxwasm2go/p5.Fn4046
func Fn4046(m *base.Module, l0 int64)
//go:linkname Fn4047 github.com/goccy/linuxwasm2go/p4.Fn4047
func Fn4047(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4048 github.com/goccy/linuxwasm2go/p0.Fn4048
func Fn4048(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4054 github.com/goccy/linuxwasm2go/p0.Fn4054
func Fn4054(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4057 github.com/goccy/linuxwasm2go/p4.Fn4057
func Fn4057(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4059 github.com/goccy/linuxwasm2go/p4.Fn4059
func Fn4059(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn4063 github.com/goccy/linuxwasm2go/p0.Fn4063
func Fn4063(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4097 github.com/goccy/linuxwasm2go/p3.Fn4097
func Fn4097(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn4147 github.com/goccy/linuxwasm2go/p6.Fn4147
func Fn4147(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4148 github.com/goccy/linuxwasm2go/p0.Fn4148
func Fn4148(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4149 github.com/goccy/linuxwasm2go/p6.Fn4149
func Fn4149(m *base.Module, l0 int64) int32
//go:linkname Fn4165 github.com/goccy/linuxwasm2go/p6.Fn4165
func Fn4165(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4358 github.com/goccy/linuxwasm2go/p6.Fn4358
func Fn4358(m *base.Module, l0 int64) int32
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p4.Fn4364
func Fn4364(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p4.Fn4366
func Fn4366(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p6.Fn4369
func Fn4369(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4374 github.com/goccy/linuxwasm2go/p6.Fn4374
func Fn4374(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4451 github.com/goccy/linuxwasm2go/p3.Fn4451
func Fn4451(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4462 github.com/goccy/linuxwasm2go/p6.Fn4462
func Fn4462(m *base.Module, l0 int64)
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p6.Fn4463
func Fn4463(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p6.Fn4464
func Fn4464(m *base.Module, l0 int64)
//go:linkname Fn4522 github.com/goccy/linuxwasm2go/p5.Fn4522
func Fn4522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p0.Fn4531
func Fn4531(m *base.Module, l0 int64)
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p0.Fn4534
func Fn4534(m *base.Module, l0 int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p6.Fn4537
func Fn4537(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4539 github.com/goccy/linuxwasm2go/p5.Fn4539
func Fn4539(m *base.Module, l0 int64) int32
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p6.Fn4543
func Fn4543(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p6.Fn4548
func Fn4548(m *base.Module, l0 int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p6.Fn4559
func Fn4559(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4566 github.com/goccy/linuxwasm2go/p0.Fn4566
func Fn4566(m *base.Module, l0 int64)
//go:linkname Fn4576 github.com/goccy/linuxwasm2go/p6.Fn4576
func Fn4576(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p6.Fn4587
func Fn4587(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p6.Fn4588
func Fn4588(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4592 github.com/goccy/linuxwasm2go/p6.Fn4592
func Fn4592(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4608 github.com/goccy/linuxwasm2go/p6.Fn4608
func Fn4608(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4611 github.com/goccy/linuxwasm2go/p5.Fn4611
func Fn4611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4612 github.com/goccy/linuxwasm2go/p6.Fn4612
func Fn4612(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4618 github.com/goccy/linuxwasm2go/p3.Fn4618
func Fn4618(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4619 github.com/goccy/linuxwasm2go/p6.Fn4619
func Fn4619(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4621 github.com/goccy/linuxwasm2go/p6.Fn4621
func Fn4621(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4645 github.com/goccy/linuxwasm2go/p3.Fn4645
func Fn4645(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p6.Fn4669
func Fn4669(m *base.Module, l0 int64)
//go:linkname Fn4674 github.com/goccy/linuxwasm2go/p5.Fn4674
func Fn4674(m *base.Module, l0 int64) int64
//go:linkname Fn4685 github.com/goccy/linuxwasm2go/p5.Fn4685
func Fn4685(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p6.Fn4692
func Fn4692(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4693 github.com/goccy/linuxwasm2go/p6.Fn4693
func Fn4693(m *base.Module, l0 int64)
//go:linkname Fn4694 github.com/goccy/linuxwasm2go/p5.Fn4694
func Fn4694(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4699 github.com/goccy/linuxwasm2go/p6.Fn4699
func Fn4699(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p6.Fn4701
func Fn4701(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p6.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4703 github.com/goccy/linuxwasm2go/p6.Fn4703
func Fn4703(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4704 github.com/goccy/linuxwasm2go/p2.Fn4704
func Fn4704(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4706 github.com/goccy/linuxwasm2go/p6.Fn4706
func Fn4706(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4716 github.com/goccy/linuxwasm2go/p3.Fn4716
func Fn4716(m *base.Module, l0 int64) int32
//go:linkname Fn4720 github.com/goccy/linuxwasm2go/p6.Fn4720
func Fn4720(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4721 github.com/goccy/linuxwasm2go/p6.Fn4721
func Fn4721(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4723 github.com/goccy/linuxwasm2go/p4.Fn4723
func Fn4723(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn4729 github.com/goccy/linuxwasm2go/p6.Fn4729
func Fn4729(m *base.Module, l0 int64) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p5.Fn4730
func Fn4730(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p6.Fn4731
func Fn4731(m *base.Module, l0 int64) int32
//go:linkname Fn4732 github.com/goccy/linuxwasm2go/p6.Fn4732
func Fn4732(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4734 github.com/goccy/linuxwasm2go/p5.Fn4734
func Fn4734(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p6.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4738 github.com/goccy/linuxwasm2go/p4.Fn4738
func Fn4738(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4741 github.com/goccy/linuxwasm2go/p0.Fn4741
func Fn4741(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4743 github.com/goccy/linuxwasm2go/p4.Fn4743
func Fn4743(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4745 github.com/goccy/linuxwasm2go/p5.Fn4745
func Fn4745(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn4747 github.com/goccy/linuxwasm2go/p3.Fn4747
func Fn4747(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p0.Fn4748
func Fn4748(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4749 github.com/goccy/linuxwasm2go/p5.Fn4749
func Fn4749(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn4754 github.com/goccy/linuxwasm2go/p6.Fn4754
func Fn4754(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4755 github.com/goccy/linuxwasm2go/p2.Fn4755
func Fn4755(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn4756 github.com/goccy/linuxwasm2go/p0.Fn4756
func Fn4756(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn4766 github.com/goccy/linuxwasm2go/p3.Fn4766
func Fn4766(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn4767 github.com/goccy/linuxwasm2go/p3.Fn4767
func Fn4767(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4770 github.com/goccy/linuxwasm2go/p2.Fn4770
func Fn4770(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn4778 github.com/goccy/linuxwasm2go/p2.Fn4778
func Fn4778(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32)
//go:linkname Fn4779 github.com/goccy/linuxwasm2go/p2.Fn4779
func Fn4779(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4784 github.com/goccy/linuxwasm2go/p5.Fn4784
func Fn4784(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p2.Fn4812
func Fn4812(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn4816 github.com/goccy/linuxwasm2go/p4.Fn4816
func Fn4816(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4817 github.com/goccy/linuxwasm2go/p0.Fn4817
func Fn4817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int64
//go:linkname Fn4820 github.com/goccy/linuxwasm2go/p4.Fn4820
func Fn4820(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4822 github.com/goccy/linuxwasm2go/p5.Fn4822
func Fn4822(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4823 github.com/goccy/linuxwasm2go/p6.Fn4823
func Fn4823(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4826 github.com/goccy/linuxwasm2go/p4.Fn4826
func Fn4826(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn4827 github.com/goccy/linuxwasm2go/p5.Fn4827
func Fn4827(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4833 github.com/goccy/linuxwasm2go/p6.Fn4833
func Fn4833(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4842 github.com/goccy/linuxwasm2go/p3.Fn4842
func Fn4842(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p0.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4848 github.com/goccy/linuxwasm2go/p2.Fn4848
func Fn4848(m *base.Module, l0 int64) int32
//go:linkname Fn4850 github.com/goccy/linuxwasm2go/p3.Fn4850
func Fn4850(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p0.Fn4854
func Fn4854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4856 github.com/goccy/linuxwasm2go/p5.Fn4856
func Fn4856(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4858 github.com/goccy/linuxwasm2go/p0.Fn4858
func Fn4858(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4876 github.com/goccy/linuxwasm2go/p3.Fn4876
func Fn4876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4883 github.com/goccy/linuxwasm2go/p6.Fn4883
func Fn4883(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4885 github.com/goccy/linuxwasm2go/p6.Fn4885
func Fn4885(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p3.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4891 github.com/goccy/linuxwasm2go/p2.Fn4891
func Fn4891(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p3.Fn4922
func Fn4922(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4925 github.com/goccy/linuxwasm2go/p6.Fn4925
func Fn4925(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4927 github.com/goccy/linuxwasm2go/p4.Fn4927
func Fn4927(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p4.Fn4931
func Fn4931(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn4936 github.com/goccy/linuxwasm2go/p3.Fn4936
func Fn4936(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn4942 github.com/goccy/linuxwasm2go/p4.Fn4942
func Fn4942(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4944 github.com/goccy/linuxwasm2go/p4.Fn4944
func Fn4944(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4945 github.com/goccy/linuxwasm2go/p3.Fn4945
func Fn4945(m *base.Module, l0 int64)
//go:linkname Fn4946 github.com/goccy/linuxwasm2go/p2.Fn4946
func Fn4946(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn4947 github.com/goccy/linuxwasm2go/p3.Fn4947
func Fn4947(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn4949 github.com/goccy/linuxwasm2go/p3.Fn4949
func Fn4949(m *base.Module, l0 int64)
//go:linkname Fn4950 github.com/goccy/linuxwasm2go/p4.Fn4950
func Fn4950(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4954 github.com/goccy/linuxwasm2go/p5.Fn4954
func Fn4954(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4955 github.com/goccy/linuxwasm2go/p2.Fn4955
func Fn4955(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4957 github.com/goccy/linuxwasm2go/p2.Fn4957
func Fn4957(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn4964 github.com/goccy/linuxwasm2go/p4.Fn4964
func Fn4964(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn4965 github.com/goccy/linuxwasm2go/p2.Fn4965
func Fn4965(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4968 github.com/goccy/linuxwasm2go/p2.Fn4968
func Fn4968(m *base.Module, l0 int64) int32
//go:linkname Fn4975 github.com/goccy/linuxwasm2go/p4.Fn4975
func Fn4975(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4981 github.com/goccy/linuxwasm2go/p6.Fn4981
func Fn4981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4982 github.com/goccy/linuxwasm2go/p4.Fn4982
func Fn4982(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn4983 github.com/goccy/linuxwasm2go/p3.Fn4983
func Fn4983(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4984 github.com/goccy/linuxwasm2go/p3.Fn4984
func Fn4984(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p2.Fn4988
func Fn4988(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4992 github.com/goccy/linuxwasm2go/p4.Fn4992
func Fn4992(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn4994 github.com/goccy/linuxwasm2go/p5.Fn4994
func Fn4994(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4995 github.com/goccy/linuxwasm2go/p3.Fn4995
func Fn4995(m *base.Module, l0 int64) int32
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p4.Fn4996
func Fn4996(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p4.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4999 github.com/goccy/linuxwasm2go/p4.Fn4999
func Fn4999(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5000 github.com/goccy/linuxwasm2go/p2.Fn5000
func Fn5000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5003 github.com/goccy/linuxwasm2go/p5.Fn5003
func Fn5003(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5015 github.com/goccy/linuxwasm2go/p4.Fn5015
func Fn5015(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p6.Fn5035
func Fn5035(m *base.Module, l0 int64)
//go:linkname Fn5040 github.com/goccy/linuxwasm2go/p5.Fn5040
func Fn5040(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5042 github.com/goccy/linuxwasm2go/p3.Fn5042
func Fn5042(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn5043 github.com/goccy/linuxwasm2go/p3.Fn5043
func Fn5043(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5045 github.com/goccy/linuxwasm2go/p6.Fn5045
func Fn5045(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5046 github.com/goccy/linuxwasm2go/p6.Fn5046
func Fn5046(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5048 github.com/goccy/linuxwasm2go/p6.Fn5048
func Fn5048(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5053 github.com/goccy/linuxwasm2go/p6.Fn5053
func Fn5053(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn5054 github.com/goccy/linuxwasm2go/p6.Fn5054
func Fn5054(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5062 github.com/goccy/linuxwasm2go/p6.Fn5062
func Fn5062(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5063 github.com/goccy/linuxwasm2go/p4.Fn5063
func Fn5063(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5064 github.com/goccy/linuxwasm2go/p5.Fn5064
func Fn5064(m *base.Module, l0 int64) int32
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p6.Fn5065
func Fn5065(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p5.Fn5066
func Fn5066(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5069 github.com/goccy/linuxwasm2go/p5.Fn5069
func Fn5069(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5070 github.com/goccy/linuxwasm2go/p6.Fn5070
func Fn5070(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5071 github.com/goccy/linuxwasm2go/p6.Fn5071
func Fn5071(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5078 github.com/goccy/linuxwasm2go/p4.Fn5078
func Fn5078(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5079 github.com/goccy/linuxwasm2go/p5.Fn5079
func Fn5079(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5083 github.com/goccy/linuxwasm2go/p4.Fn5083
func Fn5083(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5085 github.com/goccy/linuxwasm2go/p3.Fn5085
func Fn5085(m *base.Module, l0 int64) int32
//go:linkname Fn5087 github.com/goccy/linuxwasm2go/p6.Fn5087
func Fn5087(m *base.Module, l0 int64) int32
//go:linkname Fn5089 github.com/goccy/linuxwasm2go/p4.Fn5089
func Fn5089(m *base.Module, l0 int64)
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p2.Fn5094
func Fn5094(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5098 github.com/goccy/linuxwasm2go/p4.Fn5098
func Fn5098(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5101 github.com/goccy/linuxwasm2go/p4.Fn5101
func Fn5101(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p4.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5170 github.com/goccy/linuxwasm2go/p5.Fn5170
func Fn5170(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5171 github.com/goccy/linuxwasm2go/p5.Fn5171
func Fn5171(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5174 github.com/goccy/linuxwasm2go/p5.Fn5174
func Fn5174(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5175 github.com/goccy/linuxwasm2go/p4.Fn5175
func Fn5175(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5177 github.com/goccy/linuxwasm2go/p5.Fn5177
func Fn5177(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn5185 github.com/goccy/linuxwasm2go/p3.Fn5185
func Fn5185(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5186 github.com/goccy/linuxwasm2go/p4.Fn5186
func Fn5186(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5188 github.com/goccy/linuxwasm2go/p6.Fn5188
func Fn5188(m *base.Module, l0 int64) int32
//go:linkname Fn5196 github.com/goccy/linuxwasm2go/p6.Fn5196
func Fn5196(m *base.Module, l0 int64)
//go:linkname Fn5197 github.com/goccy/linuxwasm2go/p5.Fn5197
func Fn5197(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5198 github.com/goccy/linuxwasm2go/p2.Fn5198
func Fn5198(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5200 github.com/goccy/linuxwasm2go/p4.Fn5200
func Fn5200(m *base.Module, l0 int64) int32
//go:linkname Fn5201 github.com/goccy/linuxwasm2go/p4.Fn5201
func Fn5201(m *base.Module, l0 int64)
//go:linkname Fn5202 github.com/goccy/linuxwasm2go/p6.Fn5202
func Fn5202(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5204 github.com/goccy/linuxwasm2go/p5.Fn5204
func Fn5204(m *base.Module, l0 int64)
//go:linkname Fn5205 github.com/goccy/linuxwasm2go/p6.Fn5205
func Fn5205(m *base.Module, l0 int64)
//go:linkname Fn5206 github.com/goccy/linuxwasm2go/p3.Fn5206
func Fn5206(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p4.Fn5207
func Fn5207(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p5.Fn5208
func Fn5208(m *base.Module, l0 int64)
//go:linkname Fn5213 github.com/goccy/linuxwasm2go/p5.Fn5213
func Fn5213(m *base.Module, l0 int64) int32
//go:linkname Fn5216 github.com/goccy/linuxwasm2go/p5.Fn5216
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5220 github.com/goccy/linuxwasm2go/p4.Fn5220
func Fn5220(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5221 github.com/goccy/linuxwasm2go/p2.Fn5221
func Fn5221(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5226 github.com/goccy/linuxwasm2go/p4.Fn5226
func Fn5226(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5231 github.com/goccy/linuxwasm2go/p6.Fn5231
func Fn5231(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5232 github.com/goccy/linuxwasm2go/p6.Fn5232
func Fn5232(m *base.Module, l0 int64) int32
//go:linkname Fn5233 github.com/goccy/linuxwasm2go/p5.Fn5233
func Fn5233(m *base.Module, l0 int64) int32
//go:linkname Fn5234 github.com/goccy/linuxwasm2go/p6.Fn5234
func Fn5234(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5238 github.com/goccy/linuxwasm2go/p6.Fn5238
func Fn5238(m *base.Module, l0 int64) int32
//go:linkname Fn5240 github.com/goccy/linuxwasm2go/p5.Fn5240
func Fn5240(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5241 github.com/goccy/linuxwasm2go/p4.Fn5241
func Fn5241(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5243 github.com/goccy/linuxwasm2go/p5.Fn5243
func Fn5243(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5244 github.com/goccy/linuxwasm2go/p4.Fn5244
func Fn5244(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5249 github.com/goccy/linuxwasm2go/p2.Fn5249
func Fn5249(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn5252 github.com/goccy/linuxwasm2go/p3.Fn5252
func Fn5252(m *base.Module, l0 int64) int32
//go:linkname Fn5254 github.com/goccy/linuxwasm2go/p4.Fn5254
func Fn5254(m *base.Module, l0 int64) int32
//go:linkname Fn5257 github.com/goccy/linuxwasm2go/p3.Fn5257
func Fn5257(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5258 github.com/goccy/linuxwasm2go/p5.Fn5258
func Fn5258(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5259 github.com/goccy/linuxwasm2go/p3.Fn5259
func Fn5259(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5264 github.com/goccy/linuxwasm2go/p4.Fn5264
func Fn5264(m *base.Module, l0 int64)
//go:linkname Fn5527 github.com/goccy/linuxwasm2go/p5.Fn5527
func Fn5527(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5530 github.com/goccy/linuxwasm2go/p4.Fn5530
func Fn5530(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5551 github.com/goccy/linuxwasm2go/p5.Fn5551
func Fn5551(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p5.Fn5552
func Fn5552(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn5570 github.com/goccy/linuxwasm2go/p6.Fn5570
func Fn5570(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5648 github.com/goccy/linuxwasm2go/p5.Fn5648
func Fn5648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5727 github.com/goccy/linuxwasm2go/p4.Fn5727
func Fn5727(m *base.Module, l0 int64)
//go:linkname Fn5731 github.com/goccy/linuxwasm2go/p4.Fn5731
func Fn5731(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn5733 github.com/goccy/linuxwasm2go/p2.Fn5733
func Fn5733(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p4.Fn5734
func Fn5734(m *base.Module, l0 int64) int32
//go:linkname Fn5736 github.com/goccy/linuxwasm2go/p4.Fn5736
func Fn5736(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5756 github.com/goccy/linuxwasm2go/p5.Fn5756
func Fn5756(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5757 github.com/goccy/linuxwasm2go/p6.Fn5757
func Fn5757(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5864 github.com/goccy/linuxwasm2go/p6.Fn5864
func Fn5864(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5949 github.com/goccy/linuxwasm2go/p4.Fn5949
func Fn5949(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn5956 github.com/goccy/linuxwasm2go/p6.Fn5956
func Fn5956(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5959 github.com/goccy/linuxwasm2go/p6.Fn5959
func Fn5959(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5960 github.com/goccy/linuxwasm2go/p5.Fn5960
func Fn5960(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn5965 github.com/goccy/linuxwasm2go/p3.Fn5965
func Fn5965(m *base.Module, l0 int64) int32
//go:linkname Fn5976 github.com/goccy/linuxwasm2go/p6.Fn5976
func Fn5976(m *base.Module, l0 int64) int32
//go:linkname Fn5985 github.com/goccy/linuxwasm2go/p6.Fn5985
func Fn5985(m *base.Module, l0 int64) int64
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p6.Fn5997
func Fn5997(m *base.Module, l0 int64) int64
//go:linkname Fn5998 github.com/goccy/linuxwasm2go/p6.Fn5998
func Fn5998(m *base.Module, l0 int64) int64
//go:linkname Fn5999 github.com/goccy/linuxwasm2go/p6.Fn5999
func Fn5999(m *base.Module, l0 int64) int64
//go:linkname Fn6014 github.com/goccy/linuxwasm2go/p5.Fn6014
func Fn6014(m *base.Module, l0 int64)
//go:linkname Fn6017 github.com/goccy/linuxwasm2go/p6.Fn6017
func Fn6017(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6046 github.com/goccy/linuxwasm2go/p6.Fn6046
func Fn6046(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6081 github.com/goccy/linuxwasm2go/p4.Fn6081
func Fn6081(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6083 github.com/goccy/linuxwasm2go/p4.Fn6083
func Fn6083(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p5.Fn6115
func Fn6115(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6117 github.com/goccy/linuxwasm2go/p4.Fn6117
func Fn6117(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6125 github.com/goccy/linuxwasm2go/p6.Fn6125
func Fn6125(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6128 github.com/goccy/linuxwasm2go/p4.Fn6128
func Fn6128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6129 github.com/goccy/linuxwasm2go/p3.Fn6129
func Fn6129(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6142 github.com/goccy/linuxwasm2go/p4.Fn6142
func Fn6142(m *base.Module, l0 int64)
//go:linkname Fn6406 github.com/goccy/linuxwasm2go/p0.Fn6406
func Fn6406(m *base.Module, l0 int64)
//go:linkname Fn6454 github.com/goccy/linuxwasm2go/p6.Fn6454
func Fn6454(m *base.Module, l0 int64)
//go:linkname Fn6469 github.com/goccy/linuxwasm2go/p0.Fn6469
func Fn6469(m *base.Module, l0 int64)
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p4.Fn6475
func Fn6475(m *base.Module, l0 int64) int32
//go:linkname Fn6481 github.com/goccy/linuxwasm2go/p6.Fn6481
func Fn6481(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6485 github.com/goccy/linuxwasm2go/p3.Fn6485
func Fn6485(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6487 github.com/goccy/linuxwasm2go/p6.Fn6487
func Fn6487(m *base.Module, l0 int64) int32
//go:linkname Fn6488 github.com/goccy/linuxwasm2go/p6.Fn6488
func Fn6488(m *base.Module) int32
//go:linkname Fn6497 github.com/goccy/linuxwasm2go/p3.Fn6497
func Fn6497(m *base.Module) int64
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p2.Fn6519
func Fn6519(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn6539 github.com/goccy/linuxwasm2go/p5.Fn6539
func Fn6539(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6541 github.com/goccy/linuxwasm2go/p6.Fn6541
func Fn6541(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6542 github.com/goccy/linuxwasm2go/p5.Fn6542
func Fn6542(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6544 github.com/goccy/linuxwasm2go/p5.Fn6544
func Fn6544(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6547 github.com/goccy/linuxwasm2go/p6.Fn6547
func Fn6547(m *base.Module, l0 int64) int32
//go:linkname Fn6548 github.com/goccy/linuxwasm2go/p6.Fn6548
func Fn6548(m *base.Module, l0 int64) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p6.Fn6551
func Fn6551(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6560 github.com/goccy/linuxwasm2go/p4.Fn6560
func Fn6560(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn6561 github.com/goccy/linuxwasm2go/p5.Fn6561
func Fn6561(m *base.Module, l0 int64)
//go:linkname Fn6562 github.com/goccy/linuxwasm2go/p6.Fn6562
func Fn6562(m *base.Module, l0 int64)
//go:linkname Fn6591 github.com/goccy/linuxwasm2go/p6.Fn6591
func Fn6591(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6595 github.com/goccy/linuxwasm2go/p3.Fn6595
func Fn6595(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6599 github.com/goccy/linuxwasm2go/p0.Fn6599
func Fn6599(m *base.Module, l0 int64)
//go:linkname Fn6611 github.com/goccy/linuxwasm2go/p6.Fn6611
func Fn6611(m *base.Module, l0 int64) int32
//go:linkname Fn6613 github.com/goccy/linuxwasm2go/p0.Fn6613
func Fn6613(m *base.Module, l0 int64)
//go:linkname Fn6619 github.com/goccy/linuxwasm2go/p5.Fn6619
func Fn6619(m *base.Module, l0 int64)
//go:linkname Fn6620 github.com/goccy/linuxwasm2go/p4.Fn6620
func Fn6620(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn6647 github.com/goccy/linuxwasm2go/p6.Fn6647
func Fn6647(m *base.Module, l0 int32) int32
//go:linkname Fn6652 github.com/goccy/linuxwasm2go/p4.Fn6652
func Fn6652(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6653 github.com/goccy/linuxwasm2go/p6.Fn6653
func Fn6653(m *base.Module, l0 int64)
//go:linkname Fn6658 github.com/goccy/linuxwasm2go/p4.Fn6658
func Fn6658(m *base.Module, l0 int64)
//go:linkname Fn6659 github.com/goccy/linuxwasm2go/p5.Fn6659
func Fn6659(m *base.Module, l0 int64)
//go:linkname Fn6660 github.com/goccy/linuxwasm2go/p0.Fn6660
func Fn6660(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p0.Fn6663
func Fn6663(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn6664 github.com/goccy/linuxwasm2go/p6.Fn6664
func Fn6664(m *base.Module, l0 int64)
//go:linkname Fn6665 github.com/goccy/linuxwasm2go/p0.Fn6665
func Fn6665(m *base.Module, l0 int64)
//go:linkname Fn6740 github.com/goccy/linuxwasm2go/p3.Fn6740
func Fn6740(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn6745 github.com/goccy/linuxwasm2go/p2.Fn6745
func Fn6745(m *base.Module, l0 int64) int32
//go:linkname Fn6764 github.com/goccy/linuxwasm2go/p5.Fn6764
func Fn6764(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6772 github.com/goccy/linuxwasm2go/p4.Fn6772
func Fn6772(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6774 github.com/goccy/linuxwasm2go/p6.Fn6774
func Fn6774(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6776 github.com/goccy/linuxwasm2go/p6.Fn6776
func Fn6776(m *base.Module, l0 int64)
//go:linkname Fn6783 github.com/goccy/linuxwasm2go/p0.Fn6783
func Fn6783(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6784 github.com/goccy/linuxwasm2go/p0.Fn6784
func Fn6784(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6788 github.com/goccy/linuxwasm2go/p0.Fn6788
func Fn6788(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6790 github.com/goccy/linuxwasm2go/p0.Fn6790
func Fn6790(m *base.Module, l0 int64) int32
//go:linkname Fn6799 github.com/goccy/linuxwasm2go/p0.Fn6799
func Fn6799(m *base.Module, l0 int64)
//go:linkname Fn6800 github.com/goccy/linuxwasm2go/p0.Fn6800
func Fn6800(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6803 github.com/goccy/linuxwasm2go/p4.Fn6803
func Fn6803(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6804 github.com/goccy/linuxwasm2go/p5.Fn6804
func Fn6804(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6805 github.com/goccy/linuxwasm2go/p3.Fn6805
func Fn6805(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6807 github.com/goccy/linuxwasm2go/p6.Fn6807
func Fn6807(m *base.Module, l0 int64)
//go:linkname Fn6810 github.com/goccy/linuxwasm2go/p4.Fn6810
func Fn6810(m *base.Module, l0 int64)
//go:linkname Fn6812 github.com/goccy/linuxwasm2go/p4.Fn6812
func Fn6812(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn6825 github.com/goccy/linuxwasm2go/p3.Fn6825
func Fn6825(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn6832 github.com/goccy/linuxwasm2go/p5.Fn6832
func Fn6832(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6839 github.com/goccy/linuxwasm2go/p6.Fn6839
func Fn6839(m *base.Module, l0 int64)
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p6.Fn6843
func Fn6843(m *base.Module, l0 int64)
//go:linkname Fn6854 github.com/goccy/linuxwasm2go/p0.Fn6854
func Fn6854(m *base.Module, l0 int64)
//go:linkname Fn6905 github.com/goccy/linuxwasm2go/p4.Fn6905
func Fn6905(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn6907 github.com/goccy/linuxwasm2go/p6.Fn6907
func Fn6907(m *base.Module, l0 int64) int32
//go:linkname Fn6917 github.com/goccy/linuxwasm2go/p4.Fn6917
func Fn6917(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6919 github.com/goccy/linuxwasm2go/p6.Fn6919
func Fn6919(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6934 github.com/goccy/linuxwasm2go/p3.Fn6934
func Fn6934(m *base.Module, l0 int64) int32
//go:linkname Fn6989 github.com/goccy/linuxwasm2go/p6.Fn6989
func Fn6989(m *base.Module, l0 int64) int32
//go:linkname Fn6993 github.com/goccy/linuxwasm2go/p2.Fn6993
func Fn6993(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn6995 github.com/goccy/linuxwasm2go/p3.Fn6995
func Fn6995(m *base.Module, l0 int64)
//go:linkname Fn6996 github.com/goccy/linuxwasm2go/p6.Fn6996
func Fn6996(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn6997 github.com/goccy/linuxwasm2go/p6.Fn6997
func Fn6997(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7017 github.com/goccy/linuxwasm2go/p4.Fn7017
func Fn7017(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7024 github.com/goccy/linuxwasm2go/p3.Fn7024
func Fn7024(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7026 github.com/goccy/linuxwasm2go/p6.Fn7026
func Fn7026(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7027 github.com/goccy/linuxwasm2go/p3.Fn7027
func Fn7027(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7029 github.com/goccy/linuxwasm2go/p6.Fn7029
func Fn7029(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7030 github.com/goccy/linuxwasm2go/p6.Fn7030
func Fn7030(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7031 github.com/goccy/linuxwasm2go/p6.Fn7031
func Fn7031(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7032 github.com/goccy/linuxwasm2go/p6.Fn7032
func Fn7032(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7033 github.com/goccy/linuxwasm2go/p5.Fn7033
func Fn7033(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7035 github.com/goccy/linuxwasm2go/p0.Fn7035
func Fn7035(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7047 github.com/goccy/linuxwasm2go/p6.Fn7047
func Fn7047(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7048 github.com/goccy/linuxwasm2go/p6.Fn7048
func Fn7048(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7050 github.com/goccy/linuxwasm2go/p6.Fn7050
func Fn7050(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7061 github.com/goccy/linuxwasm2go/p0.Fn7061
func Fn7061(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7062 github.com/goccy/linuxwasm2go/p6.Fn7062
func Fn7062(m *base.Module, l0 int64) int32
//go:linkname Fn7063 github.com/goccy/linuxwasm2go/p6.Fn7063
func Fn7063(m *base.Module, l0 int64)
//go:linkname Fn7064 github.com/goccy/linuxwasm2go/p3.Fn7064
func Fn7064(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7065 github.com/goccy/linuxwasm2go/p5.Fn7065
func Fn7065(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7068 github.com/goccy/linuxwasm2go/p6.Fn7068
func Fn7068(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7075 github.com/goccy/linuxwasm2go/p3.Fn7075
func Fn7075(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7080 github.com/goccy/linuxwasm2go/p5.Fn7080
func Fn7080(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7082 github.com/goccy/linuxwasm2go/p6.Fn7082
func Fn7082(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7083 github.com/goccy/linuxwasm2go/p0.Fn7083
func Fn7083(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7087 github.com/goccy/linuxwasm2go/p0.Fn7087
func Fn7087(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7089 github.com/goccy/linuxwasm2go/p0.Fn7089
func Fn7089(m *base.Module, l0 int64) int32
//go:linkname Fn7090 github.com/goccy/linuxwasm2go/p0.Fn7090
func Fn7090(m *base.Module, l0 int64) int32
//go:linkname Fn7091 github.com/goccy/linuxwasm2go/p0.Fn7091
func Fn7091(m *base.Module, l0 int64) int32
//go:linkname Fn7092 github.com/goccy/linuxwasm2go/p0.Fn7092
func Fn7092(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7093 github.com/goccy/linuxwasm2go/p0.Fn7093
func Fn7093(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7094 github.com/goccy/linuxwasm2go/p0.Fn7094
func Fn7094(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7096 github.com/goccy/linuxwasm2go/p0.Fn7096
func Fn7096(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7098 github.com/goccy/linuxwasm2go/p6.Fn7098
func Fn7098(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7099 github.com/goccy/linuxwasm2go/p6.Fn7099
func Fn7099(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7115 github.com/goccy/linuxwasm2go/p6.Fn7115
func Fn7115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7116 github.com/goccy/linuxwasm2go/p0.Fn7116
func Fn7116(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7122 github.com/goccy/linuxwasm2go/p6.Fn7122
func Fn7122(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7129 github.com/goccy/linuxwasm2go/p6.Fn7129
func Fn7129(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7130 github.com/goccy/linuxwasm2go/p6.Fn7130
func Fn7130(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7132 github.com/goccy/linuxwasm2go/p6.Fn7132
func Fn7132(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7137 github.com/goccy/linuxwasm2go/p6.Fn7137
func Fn7137(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7140 github.com/goccy/linuxwasm2go/p3.Fn7140
func Fn7140(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7141 github.com/goccy/linuxwasm2go/p6.Fn7141
func Fn7141(m *base.Module, l0 int32) int32
//go:linkname Fn7143 github.com/goccy/linuxwasm2go/p6.Fn7143
func Fn7143(m *base.Module, l0 int64) int64
//go:linkname Fn7160 github.com/goccy/linuxwasm2go/p2.Fn7160
func Fn7160(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7161 github.com/goccy/linuxwasm2go/p2.Fn7161
func Fn7161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7171 github.com/goccy/linuxwasm2go/p6.Fn7171
func Fn7171(m *base.Module, l0 int64)
//go:linkname Fn7172 github.com/goccy/linuxwasm2go/p4.Fn7172
func Fn7172(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn7174 github.com/goccy/linuxwasm2go/p3.Fn7174
func Fn7174(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7175 github.com/goccy/linuxwasm2go/p4.Fn7175
func Fn7175(m *base.Module, l0 int64)
//go:linkname Fn7180 github.com/goccy/linuxwasm2go/p4.Fn7180
func Fn7180(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn7183 github.com/goccy/linuxwasm2go/p4.Fn7183
func Fn7183(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn7184 github.com/goccy/linuxwasm2go/p4.Fn7184
func Fn7184(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) int64
//go:linkname Fn7188 github.com/goccy/linuxwasm2go/p4.Fn7188
func Fn7188(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7193 github.com/goccy/linuxwasm2go/p3.Fn7193
func Fn7193(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7202 github.com/goccy/linuxwasm2go/p2.Fn7202
func Fn7202(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7204 github.com/goccy/linuxwasm2go/p6.Fn7204
func Fn7204(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn7206 github.com/goccy/linuxwasm2go/p6.Fn7206
func Fn7206(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7208 github.com/goccy/linuxwasm2go/p6.Fn7208
func Fn7208(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7209 github.com/goccy/linuxwasm2go/p6.Fn7209
func Fn7209(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7212 github.com/goccy/linuxwasm2go/p0.Fn7212
func Fn7212(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7214 github.com/goccy/linuxwasm2go/p6.Fn7214
func Fn7214(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7217 github.com/goccy/linuxwasm2go/p6.Fn7217
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn7225 github.com/goccy/linuxwasm2go/p6.Fn7225
func Fn7225(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7228 github.com/goccy/linuxwasm2go/p4.Fn7228
func Fn7228(m *base.Module, l0 int64)
//go:linkname Fn7229 github.com/goccy/linuxwasm2go/p6.Fn7229
func Fn7229(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7230 github.com/goccy/linuxwasm2go/p5.Fn7230
func Fn7230(m *base.Module, l0 int64)
//go:linkname Fn7289 github.com/goccy/linuxwasm2go/p6.Fn7289
func Fn7289(m *base.Module, l0 int64)
//go:linkname Fn7304 github.com/goccy/linuxwasm2go/p3.Fn7304
func Fn7304(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn7305 github.com/goccy/linuxwasm2go/p4.Fn7305
func Fn7305(m *base.Module, l0 int64) int32
//go:linkname Fn7306 github.com/goccy/linuxwasm2go/p6.Fn7306
func Fn7306(m *base.Module, l0 int64)
//go:linkname Fn7316 github.com/goccy/linuxwasm2go/p6.Fn7316
func Fn7316(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7333 github.com/goccy/linuxwasm2go/p6.Fn7333
func Fn7333(m *base.Module, l0 int64) int64
//go:linkname Fn7334 github.com/goccy/linuxwasm2go/p6.Fn7334
func Fn7334(m *base.Module, l0 int64) int64
//go:linkname Fn7338 github.com/goccy/linuxwasm2go/p0.Fn7338
func Fn7338(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7342 github.com/goccy/linuxwasm2go/p0.Fn7342
func Fn7342(m *base.Module, l0 int64)
//go:linkname Fn7344 github.com/goccy/linuxwasm2go/p6.Fn7344
func Fn7344(m *base.Module, l0 int64)
//go:linkname Fn7358 github.com/goccy/linuxwasm2go/p5.Fn7358
func Fn7358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7387 github.com/goccy/linuxwasm2go/p4.Fn7387
func Fn7387(m *base.Module, l0 int64) int64
//go:linkname Fn7396 github.com/goccy/linuxwasm2go/p6.Fn7396
func Fn7396(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7397 github.com/goccy/linuxwasm2go/p5.Fn7397
func Fn7397(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7400 github.com/goccy/linuxwasm2go/p4.Fn7400
func Fn7400(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7401 github.com/goccy/linuxwasm2go/p5.Fn7401
func Fn7401(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7402 github.com/goccy/linuxwasm2go/p6.Fn7402
func Fn7402(m *base.Module, l0 int64)
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p5.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7420 github.com/goccy/linuxwasm2go/p4.Fn7420
func Fn7420(m *base.Module, l0 int64) int64
//go:linkname Fn7426 github.com/goccy/linuxwasm2go/p5.Fn7426
func Fn7426(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p5.Fn7432
func Fn7432(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p0.Fn7455
func Fn7455(m *base.Module, l0 int64)
//go:linkname Fn7457 github.com/goccy/linuxwasm2go/p0.Fn7457
func Fn7457(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p0.Fn7458
func Fn7458(m *base.Module, l0 int64)
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p5.Fn7464
func Fn7464(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7469 github.com/goccy/linuxwasm2go/p0.Fn7469
func Fn7469(m *base.Module, l0 int32)
//go:linkname Fn7644 github.com/goccy/linuxwasm2go/p0.Fn7644
func Fn7644(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7645 github.com/goccy/linuxwasm2go/p0.Fn7645
func Fn7645(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7646 github.com/goccy/linuxwasm2go/p5.Fn7646
func Fn7646(m *base.Module) int32
//go:linkname Fn7647 github.com/goccy/linuxwasm2go/p5.Fn7647
func Fn7647(m *base.Module) int32
//go:linkname Fn7648 github.com/goccy/linuxwasm2go/p0.Fn7648
func Fn7648(m *base.Module) int32
//go:linkname Fn7650 github.com/goccy/linuxwasm2go/p0.Fn7650
func Fn7650(m *base.Module, l0 int32) int32
//go:linkname Fn7686 github.com/goccy/linuxwasm2go/p6.Fn7686
func Fn7686(m *base.Module, l0 int64)
//go:linkname Fn7687 github.com/goccy/linuxwasm2go/p5.Fn7687
func Fn7687(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7688 github.com/goccy/linuxwasm2go/p4.Fn7688
func Fn7688(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7689 github.com/goccy/linuxwasm2go/p5.Fn7689
func Fn7689(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7691 github.com/goccy/linuxwasm2go/p4.Fn7691
func Fn7691(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7692 github.com/goccy/linuxwasm2go/p4.Fn7692
func Fn7692(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7694 github.com/goccy/linuxwasm2go/p5.Fn7694
func Fn7694(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7699 github.com/goccy/linuxwasm2go/p4.Fn7699
func Fn7699(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7703 github.com/goccy/linuxwasm2go/p4.Fn7703
func Fn7703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7704 github.com/goccy/linuxwasm2go/p3.Fn7704
func Fn7704(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7705 github.com/goccy/linuxwasm2go/p4.Fn7705
func Fn7705(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7713 github.com/goccy/linuxwasm2go/p4.Fn7713
func Fn7713(m *base.Module, l0 int64)
//go:linkname Fn7715 github.com/goccy/linuxwasm2go/p6.Fn7715
func Fn7715(m *base.Module, l0 int64) int64
//go:linkname Fn7717 github.com/goccy/linuxwasm2go/p6.Fn7717
func Fn7717(m *base.Module, l0 int64)
//go:linkname Fn7721 github.com/goccy/linuxwasm2go/p5.Fn7721
func Fn7721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7722 github.com/goccy/linuxwasm2go/p5.Fn7722
func Fn7722(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn7729 github.com/goccy/linuxwasm2go/p2.Fn7729
func Fn7729(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p6.Fn7735
func Fn7735(m *base.Module, l0 int64)
//go:linkname Fn7737 github.com/goccy/linuxwasm2go/p4.Fn7737
func Fn7737(m *base.Module, l0 int64) int32
//go:linkname Fn7739 github.com/goccy/linuxwasm2go/p5.Fn7739
func Fn7739(m *base.Module, l0 int64) int64
//go:linkname Fn7740 github.com/goccy/linuxwasm2go/p6.Fn7740
func Fn7740(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7741 github.com/goccy/linuxwasm2go/p6.Fn7741
func Fn7741(m *base.Module, l0 int64)
//go:linkname Fn7748 github.com/goccy/linuxwasm2go/p6.Fn7748
func Fn7748(m *base.Module, l0 int64)
//go:linkname Fn7749 github.com/goccy/linuxwasm2go/p4.Fn7749
func Fn7749(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7758 github.com/goccy/linuxwasm2go/p3.Fn7758
func Fn7758(m *base.Module, l0 int64) int64
//go:linkname Fn7764 github.com/goccy/linuxwasm2go/p6.Fn7764
func Fn7764(m *base.Module, l0 int64)
//go:linkname Fn7770 github.com/goccy/linuxwasm2go/p4.Fn7770
func Fn7770(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7781 github.com/goccy/linuxwasm2go/p6.Fn7781
func Fn7781(m *base.Module, l0 int64)
//go:linkname Fn7791 github.com/goccy/linuxwasm2go/p4.Fn7791
func Fn7791(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7792 github.com/goccy/linuxwasm2go/p4.Fn7792
func Fn7792(m *base.Module, l0 int64) int64
//go:linkname Fn7796 github.com/goccy/linuxwasm2go/p4.Fn7796
func Fn7796(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p6.Fn7806
func Fn7806(m *base.Module, l0 int64)
//go:linkname Fn7820 github.com/goccy/linuxwasm2go/p4.Fn7820
func Fn7820(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7882 github.com/goccy/linuxwasm2go/p5.Fn7882
func Fn7882(m *base.Module, l0 int64)
//go:linkname Fn7884 github.com/goccy/linuxwasm2go/p6.Fn7884
func Fn7884(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7887 github.com/goccy/linuxwasm2go/p5.Fn7887
func Fn7887(m *base.Module, l0 int64)
//go:linkname Fn7895 github.com/goccy/linuxwasm2go/p4.Fn7895
func Fn7895(m *base.Module, l0 int64)
//go:linkname Fn7898 github.com/goccy/linuxwasm2go/p6.Fn7898
func Fn7898(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7900 github.com/goccy/linuxwasm2go/p6.Fn7900
func Fn7900(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p5.Fn7901
func Fn7901(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn7902 github.com/goccy/linuxwasm2go/p6.Fn7902
func Fn7902(m *base.Module, l0 int64)
//go:linkname Fn7903 github.com/goccy/linuxwasm2go/p6.Fn7903
func Fn7903(m *base.Module, l0 int64)
//go:linkname Fn7904 github.com/goccy/linuxwasm2go/p6.Fn7904
func Fn7904(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7905 github.com/goccy/linuxwasm2go/p6.Fn7905
func Fn7905(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7912 github.com/goccy/linuxwasm2go/p6.Fn7912
func Fn7912(m *base.Module, l0 int64) int32
//go:linkname Fn7915 github.com/goccy/linuxwasm2go/p6.Fn7915
func Fn7915(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7916 github.com/goccy/linuxwasm2go/p4.Fn7916
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn7918 github.com/goccy/linuxwasm2go/p4.Fn7918
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn7921 github.com/goccy/linuxwasm2go/p6.Fn7921
func Fn7921(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7924 github.com/goccy/linuxwasm2go/p6.Fn7924
func Fn7924(m *base.Module, l0 int64) int64
//go:linkname Fn7925 github.com/goccy/linuxwasm2go/p4.Fn7925
func Fn7925(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7927 github.com/goccy/linuxwasm2go/p3.Fn7927
func Fn7927(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7933 github.com/goccy/linuxwasm2go/p6.Fn7933
func Fn7933(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7943 github.com/goccy/linuxwasm2go/p6.Fn7943
func Fn7943(m *base.Module, l0 int64)
//go:linkname Fn7975 github.com/goccy/linuxwasm2go/p5.Fn7975
func Fn7975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7977 github.com/goccy/linuxwasm2go/p6.Fn7977
func Fn7977(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn7979 github.com/goccy/linuxwasm2go/p5.Fn7979
func Fn7979(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn7981 github.com/goccy/linuxwasm2go/p5.Fn7981
func Fn7981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p6.Fn7988
func Fn7988(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7998 github.com/goccy/linuxwasm2go/p4.Fn7998
func Fn7998(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8051 github.com/goccy/linuxwasm2go/p5.Fn8051
func Fn8051(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8053 github.com/goccy/linuxwasm2go/p6.Fn8053
func Fn8053(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn8055 github.com/goccy/linuxwasm2go/p5.Fn8055
func Fn8055(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8058 github.com/goccy/linuxwasm2go/p5.Fn8058
func Fn8058(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8089 github.com/goccy/linuxwasm2go/p4.Fn8089
func Fn8089(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8093 github.com/goccy/linuxwasm2go/p4.Fn8093
func Fn8093(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8142 github.com/goccy/linuxwasm2go/p3.Fn8142
func Fn8142(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn8176 github.com/goccy/linuxwasm2go/p5.Fn8176
func Fn8176(m *base.Module, l0 int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p3.Fn8211
func Fn8211(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8247 github.com/goccy/linuxwasm2go/p3.Fn8247
func Fn8247(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn8282 github.com/goccy/linuxwasm2go/p5.Fn8282
func Fn8282(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8284 github.com/goccy/linuxwasm2go/p5.Fn8284
func Fn8284(m *base.Module, l0 int64)
//go:linkname Fn8286 github.com/goccy/linuxwasm2go/p6.Fn8286
func Fn8286(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p6.Fn8288
func Fn8288(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p6.Fn8291
func Fn8291(m *base.Module, l0 int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p6.Fn8292
func Fn8292(m *base.Module, l0 int64) int32
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p2.Fn8293
func Fn8293(m *base.Module, l0 int64)
//go:linkname Fn8295 github.com/goccy/linuxwasm2go/p6.Fn8295
func Fn8295(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8297 github.com/goccy/linuxwasm2go/p6.Fn8297
func Fn8297(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p6.Fn8299
func Fn8299(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p6.Fn8308
func Fn8308(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8310 github.com/goccy/linuxwasm2go/p6.Fn8310
func Fn8310(m *base.Module, l0 int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p6.Fn8312
func Fn8312(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p5.Fn8315
func Fn8315(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8319 github.com/goccy/linuxwasm2go/p6.Fn8319
func Fn8319(m *base.Module, l0 int64)
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p6.Fn8321
func Fn8321(m *base.Module, l0 int64)
//go:linkname Fn8322 github.com/goccy/linuxwasm2go/p5.Fn8322
func Fn8322(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn8332 github.com/goccy/linuxwasm2go/p6.Fn8332
func Fn8332(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8336 github.com/goccy/linuxwasm2go/p6.Fn8336
func Fn8336(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8338 github.com/goccy/linuxwasm2go/p6.Fn8338
func Fn8338(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8340 github.com/goccy/linuxwasm2go/p4.Fn8340
func Fn8340(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8367 github.com/goccy/linuxwasm2go/p6.Fn8367
func Fn8367(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8369 github.com/goccy/linuxwasm2go/p2.Fn8369
func Fn8369(m *base.Module, l0 int64)
//go:linkname Fn8372 github.com/goccy/linuxwasm2go/p4.Fn8372
func Fn8372(m *base.Module, l0 int64) int32
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p6.Fn8375
func Fn8375(m *base.Module, l0 int64)
//go:linkname Fn8377 github.com/goccy/linuxwasm2go/p6.Fn8377
func Fn8377(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8379 github.com/goccy/linuxwasm2go/p5.Fn8379
func Fn8379(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8412 github.com/goccy/linuxwasm2go/p2.Fn8412
func Fn8412(m *base.Module, l0 int64)
//go:linkname Fn8423 github.com/goccy/linuxwasm2go/p3.Fn8423
func Fn8423(m *base.Module, l0 int64) int32
//go:linkname Fn8425 github.com/goccy/linuxwasm2go/p6.Fn8425
func Fn8425(m *base.Module, l0 int64) int64
//go:linkname Fn8445 github.com/goccy/linuxwasm2go/p2.Fn8445
func Fn8445(m *base.Module, l0 int64) int64
//go:linkname Fn8466 github.com/goccy/linuxwasm2go/p4.Fn8466
func Fn8466(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8467 github.com/goccy/linuxwasm2go/p6.Fn8467
func Fn8467(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8471 github.com/goccy/linuxwasm2go/p6.Fn8471
func Fn8471(m *base.Module, l0 int64)
//go:linkname Fn8504 github.com/goccy/linuxwasm2go/p6.Fn8504
func Fn8504(m *base.Module, l0 int64) int64
//go:linkname Fn8507 github.com/goccy/linuxwasm2go/p6.Fn8507
func Fn8507(m *base.Module, l0 int64) int64
//go:linkname Fn8508 github.com/goccy/linuxwasm2go/p6.Fn8508
func Fn8508(m *base.Module, l0 int64) int64
//go:linkname Fn8511 github.com/goccy/linuxwasm2go/p6.Fn8511
func Fn8511(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8759 github.com/goccy/linuxwasm2go/p3.Fn8759
func Fn8759(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p3.Fn8760
func Fn8760(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn8770 github.com/goccy/linuxwasm2go/p4.Fn8770
func Fn8770(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p3.Fn8771
func Fn8771(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn8837 github.com/goccy/linuxwasm2go/p6.Fn8837
func Fn8837(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8844 github.com/goccy/linuxwasm2go/p4.Fn8844
func Fn8844(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn8854 github.com/goccy/linuxwasm2go/p5.Fn8854
func Fn8854(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn8862 github.com/goccy/linuxwasm2go/p5.Fn8862
func Fn8862(m *base.Module, l0 int64)
//go:linkname Fn8863 github.com/goccy/linuxwasm2go/p3.Fn8863
func Fn8863(m *base.Module, l0 int64)
//go:linkname Fn8865 github.com/goccy/linuxwasm2go/p2.Fn8865
func Fn8865(m *base.Module, l0 int64) int32
//go:linkname Fn8867 github.com/goccy/linuxwasm2go/p2.Fn8867
func Fn8867(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn8868 github.com/goccy/linuxwasm2go/p4.Fn8868
func Fn8868(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8885 github.com/goccy/linuxwasm2go/p3.Fn8885
func Fn8885(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn8892 github.com/goccy/linuxwasm2go/p4.Fn8892
func Fn8892(m *base.Module, l0 int64)
//go:linkname Fn8895 github.com/goccy/linuxwasm2go/p6.Fn8895
func Fn8895(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p6.Fn8897
func Fn8897(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8898 github.com/goccy/linuxwasm2go/p4.Fn8898
func Fn8898(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p6.Fn8899
func Fn8899(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8900 github.com/goccy/linuxwasm2go/p6.Fn8900
func Fn8900(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8901 github.com/goccy/linuxwasm2go/p5.Fn8901
func Fn8901(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8912 github.com/goccy/linuxwasm2go/p6.Fn8912
func Fn8912(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn8913 github.com/goccy/linuxwasm2go/p6.Fn8913
func Fn8913(m *base.Module, l0 int64)
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p6.Fn8916
func Fn8916(m *base.Module, l0 int64)
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p5.Fn8919
func Fn8919(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn8924 github.com/goccy/linuxwasm2go/p6.Fn8924
func Fn8924(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn8925 github.com/goccy/linuxwasm2go/p5.Fn8925
func Fn8925(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8928 github.com/goccy/linuxwasm2go/p6.Fn8928
func Fn8928(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8935 github.com/goccy/linuxwasm2go/p4.Fn8935
func Fn8935(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8938 github.com/goccy/linuxwasm2go/p3.Fn8938
func Fn8938(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn8941 github.com/goccy/linuxwasm2go/p2.Fn8941
func Fn8941(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8946 github.com/goccy/linuxwasm2go/p6.Fn8946
func Fn8946(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8948 github.com/goccy/linuxwasm2go/p5.Fn8948
func Fn8948(m *base.Module, l0 int64) int32
//go:linkname Fn8949 github.com/goccy/linuxwasm2go/p6.Fn8949
func Fn8949(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8950 github.com/goccy/linuxwasm2go/p6.Fn8950
func Fn8950(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8972 github.com/goccy/linuxwasm2go/p4.Fn8972
func Fn8972(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn8973 github.com/goccy/linuxwasm2go/p6.Fn8973
func Fn8973(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn9052 github.com/goccy/linuxwasm2go/p3.Fn9052
func Fn9052(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p5.Fn9055
func Fn9055(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p4.Fn9058
func Fn9058(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn9064 github.com/goccy/linuxwasm2go/p4.Fn9064
func Fn9064(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn9370 github.com/goccy/linuxwasm2go/p4.Fn9370
func Fn9370(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9541 github.com/goccy/linuxwasm2go/p6.Fn9541
func Fn9541(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9554 github.com/goccy/linuxwasm2go/p6.Fn9554
func Fn9554(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9735 github.com/goccy/linuxwasm2go/p3.Fn9735
func Fn9735(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p3.Fn9738
func Fn9738(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9740 github.com/goccy/linuxwasm2go/p6.Fn9740
func Fn9740(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9746 github.com/goccy/linuxwasm2go/p4.Fn9746
func Fn9746(m *base.Module, l0 int64) int32
//go:linkname Fn9747 github.com/goccy/linuxwasm2go/p6.Fn9747
func Fn9747(m *base.Module, l0 int64) int32
//go:linkname Fn9758 github.com/goccy/linuxwasm2go/p5.Fn9758
func Fn9758(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn9759 github.com/goccy/linuxwasm2go/p2.Fn9759
func Fn9759(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9760 github.com/goccy/linuxwasm2go/p5.Fn9760
func Fn9760(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn9761 github.com/goccy/linuxwasm2go/p4.Fn9761
func Fn9761(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9762 github.com/goccy/linuxwasm2go/p6.Fn9762
func Fn9762(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9763 github.com/goccy/linuxwasm2go/p4.Fn9763
func Fn9763(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9764 github.com/goccy/linuxwasm2go/p5.Fn9764
func Fn9764(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9765 github.com/goccy/linuxwasm2go/p3.Fn9765
func Fn9765(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9767 github.com/goccy/linuxwasm2go/p6.Fn9767
func Fn9767(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9773 github.com/goccy/linuxwasm2go/p5.Fn9773
func Fn9773(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9807 github.com/goccy/linuxwasm2go/p3.Fn9807
func Fn9807(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9822 github.com/goccy/linuxwasm2go/p6.Fn9822
func Fn9822(m *base.Module, l0 int64)
//go:linkname Fn9826 github.com/goccy/linuxwasm2go/p4.Fn9826
func Fn9826(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn9827 github.com/goccy/linuxwasm2go/p5.Fn9827
func Fn9827(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9828 github.com/goccy/linuxwasm2go/p3.Fn9828
func Fn9828(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn9844 github.com/goccy/linuxwasm2go/p6.Fn9844
func Fn9844(m *base.Module, l0 int64)
//go:linkname Fn9846 github.com/goccy/linuxwasm2go/p6.Fn9846
func Fn9846(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9879 github.com/goccy/linuxwasm2go/p2.Fn9879
func Fn9879(m *base.Module, l0 int64) int32
//go:linkname Fn9882 github.com/goccy/linuxwasm2go/p5.Fn9882
func Fn9882(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9884 github.com/goccy/linuxwasm2go/p4.Fn9884
func Fn9884(m *base.Module, l0 int64) int32
//go:linkname Fn9885 github.com/goccy/linuxwasm2go/p6.Fn9885
func Fn9885(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9918 github.com/goccy/linuxwasm2go/p6.Fn9918
func Fn9918(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn9972 github.com/goccy/linuxwasm2go/p5.Fn9972
func Fn9972(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9973 github.com/goccy/linuxwasm2go/p6.Fn9973
func Fn9973(m *base.Module, l0 int64)
//go:linkname Fn9975 github.com/goccy/linuxwasm2go/p4.Fn9975
func Fn9975(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p6.Fn9976
func Fn9976(m *base.Module, l0 int64)
//go:linkname Fn9977 github.com/goccy/linuxwasm2go/p6.Fn9977
func Fn9977(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p0.Fn9978
func Fn9978(m *base.Module, l0 int64)
//go:linkname Fn9981 github.com/goccy/linuxwasm2go/p6.Fn9981
func Fn9981(m *base.Module, l0 int64)
//go:linkname Fn9983 github.com/goccy/linuxwasm2go/p6.Fn9983
func Fn9983(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9993 github.com/goccy/linuxwasm2go/p0.Fn9993
func Fn9993(m *base.Module, l0 int64)
//go:linkname Fn9998 github.com/goccy/linuxwasm2go/p4.Fn9998
func Fn9998(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10005 github.com/goccy/linuxwasm2go/p4.Fn10005
func Fn10005(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10006 github.com/goccy/linuxwasm2go/p4.Fn10006
func Fn10006(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10009 github.com/goccy/linuxwasm2go/p6.Fn10009
func Fn10009(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10010 github.com/goccy/linuxwasm2go/p6.Fn10010
func Fn10010(m *base.Module, l0 int64)
//go:linkname Fn10011 github.com/goccy/linuxwasm2go/p6.Fn10011
func Fn10011(m *base.Module, l0 int64)
//go:linkname Fn10013 github.com/goccy/linuxwasm2go/p6.Fn10013
func Fn10013(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10022 github.com/goccy/linuxwasm2go/p6.Fn10022
func Fn10022(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10029 github.com/goccy/linuxwasm2go/p6.Fn10029
func Fn10029(m *base.Module, l0 int64)
//go:linkname Fn10054 github.com/goccy/linuxwasm2go/p6.Fn10054
func Fn10054(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10056 github.com/goccy/linuxwasm2go/p0.Fn10056
func Fn10056(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10058 github.com/goccy/linuxwasm2go/p6.Fn10058
func Fn10058(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10060 github.com/goccy/linuxwasm2go/p0.Fn10060
func Fn10060(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10061 github.com/goccy/linuxwasm2go/p0.Fn10061
func Fn10061(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10062 github.com/goccy/linuxwasm2go/p0.Fn10062
func Fn10062(m *base.Module, l0 int64)
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p0.Fn10063
func Fn10063(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10064 github.com/goccy/linuxwasm2go/p0.Fn10064
func Fn10064(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10065 github.com/goccy/linuxwasm2go/p6.Fn10065
func Fn10065(m *base.Module, l0 int64) int32
//go:linkname Fn10067 github.com/goccy/linuxwasm2go/p0.Fn10067
func Fn10067(m *base.Module, l0 int64)
//go:linkname Fn10069 github.com/goccy/linuxwasm2go/p0.Fn10069
func Fn10069(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10075 github.com/goccy/linuxwasm2go/p5.Fn10075
func Fn10075(m *base.Module, l0 int64)
//go:linkname Fn10077 github.com/goccy/linuxwasm2go/p6.Fn10077
func Fn10077(m *base.Module, l0 int64)
//go:linkname Fn10078 github.com/goccy/linuxwasm2go/p0.Fn10078
func Fn10078(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10079 github.com/goccy/linuxwasm2go/p3.Fn10079
func Fn10079(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn10081 github.com/goccy/linuxwasm2go/p4.Fn10081
func Fn10081(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10082 github.com/goccy/linuxwasm2go/p0.Fn10082
func Fn10082(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10083 github.com/goccy/linuxwasm2go/p0.Fn10083
func Fn10083(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10084 github.com/goccy/linuxwasm2go/p0.Fn10084
func Fn10084(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10085 github.com/goccy/linuxwasm2go/p0.Fn10085
func Fn10085(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10086 github.com/goccy/linuxwasm2go/p0.Fn10086
func Fn10086(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10087 github.com/goccy/linuxwasm2go/p4.Fn10087
func Fn10087(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10090 github.com/goccy/linuxwasm2go/p6.Fn10090
func Fn10090(m *base.Module, l0 int64) int32
//go:linkname Fn10094 github.com/goccy/linuxwasm2go/p0.Fn10094
func Fn10094(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10097 github.com/goccy/linuxwasm2go/p0.Fn10097
func Fn10097(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10104 github.com/goccy/linuxwasm2go/p4.Fn10104
func Fn10104(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10107 github.com/goccy/linuxwasm2go/p6.Fn10107
func Fn10107(m *base.Module, l0 int64) int32
//go:linkname Fn10115 github.com/goccy/linuxwasm2go/p3.Fn10115
func Fn10115(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10116 github.com/goccy/linuxwasm2go/p3.Fn10116
func Fn10116(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10128 github.com/goccy/linuxwasm2go/p0.Fn10128
func Fn10128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10132 github.com/goccy/linuxwasm2go/p5.Fn10132
func Fn10132(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10133 github.com/goccy/linuxwasm2go/p3.Fn10133
func Fn10133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10138 github.com/goccy/linuxwasm2go/p4.Fn10138
func Fn10138(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10139 github.com/goccy/linuxwasm2go/p4.Fn10139
func Fn10139(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10140 github.com/goccy/linuxwasm2go/p2.Fn10140
func Fn10140(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10148 github.com/goccy/linuxwasm2go/p4.Fn10148
func Fn10148(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10151 github.com/goccy/linuxwasm2go/p5.Fn10151
func Fn10151(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10152 github.com/goccy/linuxwasm2go/p4.Fn10152
func Fn10152(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10153 github.com/goccy/linuxwasm2go/p6.Fn10153
func Fn10153(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10160 github.com/goccy/linuxwasm2go/p5.Fn10160
func Fn10160(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10161 github.com/goccy/linuxwasm2go/p6.Fn10161
func Fn10161(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10162 github.com/goccy/linuxwasm2go/p6.Fn10162
func Fn10162(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10172 github.com/goccy/linuxwasm2go/p6.Fn10172
func Fn10172(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10178 github.com/goccy/linuxwasm2go/p5.Fn10178
func Fn10178(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10179 github.com/goccy/linuxwasm2go/p5.Fn10179
func Fn10179(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p0.Fn10181
func Fn10181(m *base.Module, l0 int64)
//go:linkname Fn10200 github.com/goccy/linuxwasm2go/p0.Fn10200
func Fn10200(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10201 github.com/goccy/linuxwasm2go/p5.Fn10201
func Fn10201(m *base.Module, l0 int64) int32
//go:linkname Fn10218 github.com/goccy/linuxwasm2go/p6.Fn10218
func Fn10218(m *base.Module, l0 int64) int32
//go:linkname Fn10220 github.com/goccy/linuxwasm2go/p6.Fn10220
func Fn10220(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10233 github.com/goccy/linuxwasm2go/p3.Fn10233
func Fn10233(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10234 github.com/goccy/linuxwasm2go/p6.Fn10234
func Fn10234(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10236 github.com/goccy/linuxwasm2go/p5.Fn10236
func Fn10236(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10240 github.com/goccy/linuxwasm2go/p5.Fn10240
func Fn10240(m *base.Module, l0 int64)
//go:linkname Fn10246 github.com/goccy/linuxwasm2go/p2.Fn10246
func Fn10246(m *base.Module, l0 int64) int32
//go:linkname Fn10270 github.com/goccy/linuxwasm2go/p6.Fn10270
func Fn10270(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10279 github.com/goccy/linuxwasm2go/p2.Fn10279
func Fn10279(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p4.Fn10282
func Fn10282(m *base.Module, l0 int64)
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p6.Fn10285
func Fn10285(m *base.Module, l0 int64)
//go:linkname Fn10286 github.com/goccy/linuxwasm2go/p6.Fn10286
func Fn10286(m *base.Module, l0 int64)
//go:linkname Fn10311 github.com/goccy/linuxwasm2go/p4.Fn10311
func Fn10311(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10314 github.com/goccy/linuxwasm2go/p3.Fn10314
func Fn10314(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10316 github.com/goccy/linuxwasm2go/p4.Fn10316
func Fn10316(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p5.Fn10318
func Fn10318(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10321 github.com/goccy/linuxwasm2go/p5.Fn10321
func Fn10321(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10323 github.com/goccy/linuxwasm2go/p6.Fn10323
func Fn10323(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10324 github.com/goccy/linuxwasm2go/p6.Fn10324
func Fn10324(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10325 github.com/goccy/linuxwasm2go/p6.Fn10325
func Fn10325(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10326 github.com/goccy/linuxwasm2go/p5.Fn10326
func Fn10326(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10327 github.com/goccy/linuxwasm2go/p5.Fn10327
func Fn10327(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10330 github.com/goccy/linuxwasm2go/p5.Fn10330
func Fn10330(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10331 github.com/goccy/linuxwasm2go/p2.Fn10331
func Fn10331(m *base.Module, l0 int64) int32
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p3.Fn10337
func Fn10337(m *base.Module)
//go:linkname Fn10338 github.com/goccy/linuxwasm2go/p4.Fn10338
func Fn10338(m *base.Module, l0 int64)
//go:linkname Fn10339 github.com/goccy/linuxwasm2go/p3.Fn10339
func Fn10339(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10342 github.com/goccy/linuxwasm2go/p3.Fn10342
func Fn10342(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn10347 github.com/goccy/linuxwasm2go/p2.Fn10347
func Fn10347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn10376 github.com/goccy/linuxwasm2go/p6.Fn10376
func Fn10376(m *base.Module, l0 int64)
//go:linkname Fn10386 github.com/goccy/linuxwasm2go/p3.Fn10386
func Fn10386(m *base.Module, l0 int64)
//go:linkname Fn10393 github.com/goccy/linuxwasm2go/p6.Fn10393
func Fn10393(m *base.Module, l0 int64)
//go:linkname Fn10394 github.com/goccy/linuxwasm2go/p0.Fn10394
func Fn10394(m *base.Module, l0 int64)
//go:linkname Fn10397 github.com/goccy/linuxwasm2go/p6.Fn10397
func Fn10397(m *base.Module, l0 int64)
//go:linkname Fn10472 github.com/goccy/linuxwasm2go/p6.Fn10472
func Fn10472(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10473 github.com/goccy/linuxwasm2go/p6.Fn10473
func Fn10473(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10479 github.com/goccy/linuxwasm2go/p4.Fn10479
func Fn10479(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10483 github.com/goccy/linuxwasm2go/p6.Fn10483
func Fn10483(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10524 github.com/goccy/linuxwasm2go/p5.Fn10524
func Fn10524(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10528 github.com/goccy/linuxwasm2go/p0.Fn10528
func Fn10528(m *base.Module) int32
//go:linkname Fn10535 github.com/goccy/linuxwasm2go/p4.Fn10535
func Fn10535(m *base.Module, l0 int64)
//go:linkname Fn10538 github.com/goccy/linuxwasm2go/p0.Fn10538
func Fn10538(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10549 github.com/goccy/linuxwasm2go/p2.Fn10549
func Fn10549(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10552 github.com/goccy/linuxwasm2go/p0.Fn10552
func Fn10552(m *base.Module, l0 int64)
//go:linkname Fn10554 github.com/goccy/linuxwasm2go/p6.Fn10554
func Fn10554(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10603 github.com/goccy/linuxwasm2go/p6.Fn10603
func Fn10603(m *base.Module, l0 int64) int32
//go:linkname Fn10719 github.com/goccy/linuxwasm2go/p5.Fn10719
func Fn10719(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn10753 github.com/goccy/linuxwasm2go/p2.Fn10753
func Fn10753(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn10755 github.com/goccy/linuxwasm2go/p4.Fn10755
func Fn10755(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn10788 github.com/goccy/linuxwasm2go/p5.Fn10788
func Fn10788(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10793 github.com/goccy/linuxwasm2go/p3.Fn10793
func Fn10793(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10796 github.com/goccy/linuxwasm2go/p5.Fn10796
func Fn10796(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10934 github.com/goccy/linuxwasm2go/p6.Fn10934
func Fn10934(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10942 github.com/goccy/linuxwasm2go/p0.Fn10942
func Fn10942(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10989 github.com/goccy/linuxwasm2go/p5.Fn10989
func Fn10989(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11008 github.com/goccy/linuxwasm2go/p6.Fn11008
func Fn11008(m *base.Module, l0 int64)
//go:linkname Fn11009 github.com/goccy/linuxwasm2go/p6.Fn11009
func Fn11009(m *base.Module, l0 int64)
//go:linkname Fn11055 github.com/goccy/linuxwasm2go/p0.Fn11055
func Fn11055(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11059 github.com/goccy/linuxwasm2go/p5.Fn11059
func Fn11059(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11065 github.com/goccy/linuxwasm2go/p0.Fn11065
func Fn11065(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11072 github.com/goccy/linuxwasm2go/p6.Fn11072
func Fn11072(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11138 github.com/goccy/linuxwasm2go/p5.Fn11138
func Fn11138(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11141 github.com/goccy/linuxwasm2go/p6.Fn11141
func Fn11141(m *base.Module, l0 int64) int32
//go:linkname Fn11143 github.com/goccy/linuxwasm2go/p3.Fn11143
func Fn11143(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11146 github.com/goccy/linuxwasm2go/p5.Fn11146
func Fn11146(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11151 github.com/goccy/linuxwasm2go/p5.Fn11151
func Fn11151(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11155 github.com/goccy/linuxwasm2go/p0.Fn11155
func Fn11155(m *base.Module, l0 int64)
//go:linkname Fn11166 github.com/goccy/linuxwasm2go/p5.Fn11166
func Fn11166(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn11170 github.com/goccy/linuxwasm2go/p6.Fn11170
func Fn11170(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11172 github.com/goccy/linuxwasm2go/p6.Fn11172
func Fn11172(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11180 github.com/goccy/linuxwasm2go/p4.Fn11180
func Fn11180(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn11183 github.com/goccy/linuxwasm2go/p6.Fn11183
func Fn11183(m *base.Module, l0 int64)
//go:linkname Fn11184 github.com/goccy/linuxwasm2go/p6.Fn11184
func Fn11184(m *base.Module, l0 int64)
//go:linkname Fn11186 github.com/goccy/linuxwasm2go/p5.Fn11186
func Fn11186(m *base.Module, l0 int64) int32
//go:linkname Fn11187 github.com/goccy/linuxwasm2go/p6.Fn11187
func Fn11187(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11189 github.com/goccy/linuxwasm2go/p4.Fn11189
func Fn11189(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11194 github.com/goccy/linuxwasm2go/p4.Fn11194
func Fn11194(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn11222 github.com/goccy/linuxwasm2go/p4.Fn11222
func Fn11222(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11225 github.com/goccy/linuxwasm2go/p6.Fn11225
func Fn11225(m *base.Module, l0 int64)
//go:linkname Fn11233 github.com/goccy/linuxwasm2go/p6.Fn11233
func Fn11233(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn11249 github.com/goccy/linuxwasm2go/p6.Fn11249
func Fn11249(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11253 github.com/goccy/linuxwasm2go/p6.Fn11253
func Fn11253(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11325 github.com/goccy/linuxwasm2go/p5.Fn11325
func Fn11325(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11332 github.com/goccy/linuxwasm2go/p5.Fn11332
func Fn11332(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11342 github.com/goccy/linuxwasm2go/p5.Fn11342
func Fn11342(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11343 github.com/goccy/linuxwasm2go/p5.Fn11343
func Fn11343(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11347 github.com/goccy/linuxwasm2go/p5.Fn11347
func Fn11347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11348 github.com/goccy/linuxwasm2go/p6.Fn11348
func Fn11348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11354 github.com/goccy/linuxwasm2go/p4.Fn11354
func Fn11354(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int32) int32
//go:linkname Fn11356 github.com/goccy/linuxwasm2go/p4.Fn11356
func Fn11356(m *base.Module, l0 int64)
//go:linkname Fn11369 github.com/goccy/linuxwasm2go/p4.Fn11369
func Fn11369(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11376 github.com/goccy/linuxwasm2go/p2.Fn11376
func Fn11376(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn11382 github.com/goccy/linuxwasm2go/p5.Fn11382
func Fn11382(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11386 github.com/goccy/linuxwasm2go/p5.Fn11386
func Fn11386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p5.Fn11389
func Fn11389(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11399 github.com/goccy/linuxwasm2go/p4.Fn11399
func Fn11399(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn11403 github.com/goccy/linuxwasm2go/p3.Fn11403
func Fn11403(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64) int32
//go:linkname Fn11406 github.com/goccy/linuxwasm2go/p4.Fn11406
func Fn11406(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11407 github.com/goccy/linuxwasm2go/p5.Fn11407
func Fn11407(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11409 github.com/goccy/linuxwasm2go/p3.Fn11409
func Fn11409(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64) int32
//go:linkname Fn11418 github.com/goccy/linuxwasm2go/p3.Fn11418
func Fn11418(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64, l11 int32) int32
//go:linkname Fn11429 github.com/goccy/linuxwasm2go/p4.Fn11429
func Fn11429(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11432 github.com/goccy/linuxwasm2go/p5.Fn11432
func Fn11432(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p4.Fn11453
func Fn11453(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p3.Fn11603
func Fn11603(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11779 github.com/goccy/linuxwasm2go/p3.Fn11779
func Fn11779(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11855 github.com/goccy/linuxwasm2go/p3.Fn11855
func Fn11855(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11883 github.com/goccy/linuxwasm2go/p5.Fn11883
func Fn11883(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p6.Fn11901
func Fn11901(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn11902 github.com/goccy/linuxwasm2go/p4.Fn11902
func Fn11902(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int64
//go:linkname Fn11904 github.com/goccy/linuxwasm2go/p5.Fn11904
func Fn11904(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn11905 github.com/goccy/linuxwasm2go/p6.Fn11905
func Fn11905(m *base.Module, l0 int64)
//go:linkname Fn11908 github.com/goccy/linuxwasm2go/p4.Fn11908
func Fn11908(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11920 github.com/goccy/linuxwasm2go/p5.Fn11920
func Fn11920(m *base.Module, l0 int64)
//go:linkname Fn11933 github.com/goccy/linuxwasm2go/p6.Fn11933
func Fn11933(m *base.Module, l0 int64)
//go:linkname Fn11936 github.com/goccy/linuxwasm2go/p6.Fn11936
func Fn11936(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p5.Fn11938
func Fn11938(m *base.Module, l0 int64)
//go:linkname Fn11939 github.com/goccy/linuxwasm2go/p5.Fn11939
func Fn11939(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11943 github.com/goccy/linuxwasm2go/p6.Fn11943
func Fn11943(m *base.Module, l0 int64)
//go:linkname Fn11956 github.com/goccy/linuxwasm2go/p5.Fn11956
func Fn11956(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11970 github.com/goccy/linuxwasm2go/p2.Fn11970
func Fn11970(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p4.Fn11974
func Fn11974(m *base.Module, l0 int64)
//go:linkname Fn11978 github.com/goccy/linuxwasm2go/p2.Fn11978
func Fn11978(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p5.Fn11985
func Fn11985(m *base.Module, l0 int64)
//go:linkname Fn12000 github.com/goccy/linuxwasm2go/p3.Fn12000
func Fn12000(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p4.Fn12001
func Fn12001(m *base.Module, l0 int64)
//go:linkname Fn12003 github.com/goccy/linuxwasm2go/p3.Fn12003
func Fn12003(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64)
//go:linkname Fn12006 github.com/goccy/linuxwasm2go/p5.Fn12006
func Fn12006(m *base.Module, l0 int64)
//go:linkname Fn12008 github.com/goccy/linuxwasm2go/p3.Fn12008
func Fn12008(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12009 github.com/goccy/linuxwasm2go/p5.Fn12009
func Fn12009(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12014 github.com/goccy/linuxwasm2go/p6.Fn12014
func Fn12014(m *base.Module, l0 int64)
//go:linkname Fn12018 github.com/goccy/linuxwasm2go/p5.Fn12018
func Fn12018(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12020 github.com/goccy/linuxwasm2go/p4.Fn12020
func Fn12020(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12021 github.com/goccy/linuxwasm2go/p2.Fn12021
func Fn12021(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12022 github.com/goccy/linuxwasm2go/p4.Fn12022
func Fn12022(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12026 github.com/goccy/linuxwasm2go/p2.Fn12026
func Fn12026(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn12028 github.com/goccy/linuxwasm2go/p2.Fn12028
func Fn12028(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64)
//go:linkname Fn12029 github.com/goccy/linuxwasm2go/p3.Fn12029
func Fn12029(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn12030 github.com/goccy/linuxwasm2go/p4.Fn12030
func Fn12030(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12031 github.com/goccy/linuxwasm2go/p5.Fn12031
func Fn12031(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12032 github.com/goccy/linuxwasm2go/p5.Fn12032
func Fn12032(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12034 github.com/goccy/linuxwasm2go/p3.Fn12034
func Fn12034(m *base.Module, l0 int64)
//go:linkname Fn12035 github.com/goccy/linuxwasm2go/p5.Fn12035
func Fn12035(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12038 github.com/goccy/linuxwasm2go/p4.Fn12038
func Fn12038(m *base.Module, l0 int64) int32
//go:linkname Fn12047 github.com/goccy/linuxwasm2go/p6.Fn12047
func Fn12047(m *base.Module, l0 int64)
//go:linkname Fn12048 github.com/goccy/linuxwasm2go/p5.Fn12048
func Fn12048(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12052 github.com/goccy/linuxwasm2go/p5.Fn12052
func Fn12052(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12053 github.com/goccy/linuxwasm2go/p3.Fn12053
func Fn12053(m *base.Module, l0 int64)
//go:linkname Fn12054 github.com/goccy/linuxwasm2go/p5.Fn12054
func Fn12054(m *base.Module, l0 int64) int32
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p6.Fn12056
func Fn12056(m *base.Module, l0 int64)
//go:linkname Fn12062 github.com/goccy/linuxwasm2go/p5.Fn12062
func Fn12062(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12068 github.com/goccy/linuxwasm2go/p6.Fn12068
func Fn12068(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12070 github.com/goccy/linuxwasm2go/p5.Fn12070
func Fn12070(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn12072 github.com/goccy/linuxwasm2go/p4.Fn12072
func Fn12072(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p2.Fn12074
func Fn12074(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12076 github.com/goccy/linuxwasm2go/p6.Fn12076
func Fn12076(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12077 github.com/goccy/linuxwasm2go/p4.Fn12077
func Fn12077(m *base.Module, l0 int64) int32
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p4.Fn12079
func Fn12079(m *base.Module, l0 int64)
//go:linkname Fn12082 github.com/goccy/linuxwasm2go/p2.Fn12082
func Fn12082(m *base.Module, l0 int64) int32
//go:linkname Fn12105 github.com/goccy/linuxwasm2go/p4.Fn12105
func Fn12105(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32)
//go:linkname Fn12106 github.com/goccy/linuxwasm2go/p3.Fn12106
func Fn12106(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12114 github.com/goccy/linuxwasm2go/p2.Fn12114
func Fn12114(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p3.Fn12132
func Fn12132(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12133 github.com/goccy/linuxwasm2go/p2.Fn12133
func Fn12133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn12134 github.com/goccy/linuxwasm2go/p6.Fn12134
func Fn12134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p4.Fn12146
func Fn12146(m *base.Module, l0 int64)
//go:linkname Fn12147 github.com/goccy/linuxwasm2go/p3.Fn12147
func Fn12147(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12155 github.com/goccy/linuxwasm2go/p5.Fn12155
func Fn12155(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12160 github.com/goccy/linuxwasm2go/p4.Fn12160
func Fn12160(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12294 github.com/goccy/linuxwasm2go/p6.Fn12294
func Fn12294(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12304 github.com/goccy/linuxwasm2go/p5.Fn12304
func Fn12304(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12340 github.com/goccy/linuxwasm2go/p4.Fn12340
func Fn12340(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12379 github.com/goccy/linuxwasm2go/p4.Fn12379
func Fn12379(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12390 github.com/goccy/linuxwasm2go/p5.Fn12390
func Fn12390(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12391 github.com/goccy/linuxwasm2go/p6.Fn12391
func Fn12391(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12394 github.com/goccy/linuxwasm2go/p4.Fn12394
func Fn12394(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12395 github.com/goccy/linuxwasm2go/p3.Fn12395
func Fn12395(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn12398 github.com/goccy/linuxwasm2go/p4.Fn12398
func Fn12398(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12416 github.com/goccy/linuxwasm2go/p6.Fn12416
func Fn12416(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12440 github.com/goccy/linuxwasm2go/p5.Fn12440
func Fn12440(m *base.Module, l0 int64)
//go:linkname Fn12441 github.com/goccy/linuxwasm2go/p3.Fn12441
func Fn12441(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int32)
//go:linkname Fn12444 github.com/goccy/linuxwasm2go/p3.Fn12444
func Fn12444(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn12453 github.com/goccy/linuxwasm2go/p3.Fn12453
func Fn12453(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn12454 github.com/goccy/linuxwasm2go/p4.Fn12454
func Fn12454(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12458 github.com/goccy/linuxwasm2go/p3.Fn12458
func Fn12458(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12475 github.com/goccy/linuxwasm2go/p6.Fn12475
func Fn12475(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn12480 github.com/goccy/linuxwasm2go/p4.Fn12480
func Fn12480(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12516 github.com/goccy/linuxwasm2go/p3.Fn12516
func Fn12516(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12518 github.com/goccy/linuxwasm2go/p2.Fn12518
func Fn12518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12519 github.com/goccy/linuxwasm2go/p2.Fn12519
func Fn12519(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12520 github.com/goccy/linuxwasm2go/p4.Fn12520
func Fn12520(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p4.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12522 github.com/goccy/linuxwasm2go/p4.Fn12522
func Fn12522(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn12663 github.com/goccy/linuxwasm2go/p6.Fn12663
func Fn12663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12705 github.com/goccy/linuxwasm2go/p3.Fn12705
func Fn12705(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12706 github.com/goccy/linuxwasm2go/p5.Fn12706
func Fn12706(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12708 github.com/goccy/linuxwasm2go/p4.Fn12708
func Fn12708(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12957 github.com/goccy/linuxwasm2go/p6.Fn12957
func Fn12957(m *base.Module, l0 int64)
//go:linkname Fn12964 github.com/goccy/linuxwasm2go/p6.Fn12964
func Fn12964(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn12966 github.com/goccy/linuxwasm2go/p6.Fn12966
func Fn12966(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12992 github.com/goccy/linuxwasm2go/p6.Fn12992
func Fn12992(m *base.Module, l0 int64)
//go:linkname Fn12993 github.com/goccy/linuxwasm2go/p6.Fn12993
func Fn12993(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13017 github.com/goccy/linuxwasm2go/p6.Fn13017
func Fn13017(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13021 github.com/goccy/linuxwasm2go/p5.Fn13021
func Fn13021(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13065 github.com/goccy/linuxwasm2go/p4.Fn13065
func Fn13065(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13259 github.com/goccy/linuxwasm2go/p4.Fn13259
func Fn13259(m *base.Module, l0 int64) int32
//go:linkname Fn13261 github.com/goccy/linuxwasm2go/p5.Fn13261
func Fn13261(m *base.Module, l0 int64) int32
//go:linkname Fn13286 github.com/goccy/linuxwasm2go/p5.Fn13286
func Fn13286(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13483 github.com/goccy/linuxwasm2go/p5.Fn13483
func Fn13483(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13491 github.com/goccy/linuxwasm2go/p4.Fn13491
func Fn13491(m *base.Module, l0 int64) int64
//go:linkname Fn13514 github.com/goccy/linuxwasm2go/p5.Fn13514
func Fn13514(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13517 github.com/goccy/linuxwasm2go/p5.Fn13517
func Fn13517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13518 github.com/goccy/linuxwasm2go/p4.Fn13518
func Fn13518(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p2.Fn13525
func Fn13525(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13527 github.com/goccy/linuxwasm2go/p3.Fn13527
func Fn13527(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13532 github.com/goccy/linuxwasm2go/p4.Fn13532
func Fn13532(m *base.Module, l0 int64) int32
//go:linkname Fn13547 github.com/goccy/linuxwasm2go/p4.Fn13547
func Fn13547(m *base.Module, l0 int64)
//go:linkname Fn13549 github.com/goccy/linuxwasm2go/p5.Fn13549
func Fn13549(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13550 github.com/goccy/linuxwasm2go/p6.Fn13550
func Fn13550(m *base.Module, l0 int64)
//go:linkname Fn13552 github.com/goccy/linuxwasm2go/p5.Fn13552
func Fn13552(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn13553 github.com/goccy/linuxwasm2go/p5.Fn13553
func Fn13553(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13554 github.com/goccy/linuxwasm2go/p3.Fn13554
func Fn13554(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13559 github.com/goccy/linuxwasm2go/p4.Fn13559
func Fn13559(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13602 github.com/goccy/linuxwasm2go/p4.Fn13602
func Fn13602(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13604 github.com/goccy/linuxwasm2go/p2.Fn13604
func Fn13604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13606 github.com/goccy/linuxwasm2go/p3.Fn13606
func Fn13606(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13607 github.com/goccy/linuxwasm2go/p4.Fn13607
func Fn13607(m *base.Module, l0 int64)
//go:linkname Fn13608 github.com/goccy/linuxwasm2go/p5.Fn13608
func Fn13608(m *base.Module, l0 int64) int32
//go:linkname Fn13609 github.com/goccy/linuxwasm2go/p4.Fn13609
func Fn13609(m *base.Module, l0 int64)
//go:linkname Fn13611 github.com/goccy/linuxwasm2go/p4.Fn13611
func Fn13611(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13615 github.com/goccy/linuxwasm2go/p4.Fn13615
func Fn13615(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13625 github.com/goccy/linuxwasm2go/p2.Fn13625
func Fn13625(m *base.Module, l0 int64)
//go:linkname Fn13626 github.com/goccy/linuxwasm2go/p4.Fn13626
func Fn13626(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13632 github.com/goccy/linuxwasm2go/p4.Fn13632
func Fn13632(m *base.Module, l0 int64) int32
//go:linkname Fn13637 github.com/goccy/linuxwasm2go/p6.Fn13637
func Fn13637(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13638 github.com/goccy/linuxwasm2go/p6.Fn13638
func Fn13638(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13643 github.com/goccy/linuxwasm2go/p5.Fn13643
func Fn13643(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn13644 github.com/goccy/linuxwasm2go/p6.Fn13644
func Fn13644(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn13649 github.com/goccy/linuxwasm2go/p6.Fn13649
func Fn13649(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn13665 github.com/goccy/linuxwasm2go/p4.Fn13665
func Fn13665(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn13673 github.com/goccy/linuxwasm2go/p4.Fn13673
func Fn13673(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn13687 github.com/goccy/linuxwasm2go/p6.Fn13687
func Fn13687(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13695 github.com/goccy/linuxwasm2go/p6.Fn13695
func Fn13695(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13734 github.com/goccy/linuxwasm2go/p6.Fn13734
func Fn13734(m *base.Module, l0 int64)
//go:linkname Fn13740 github.com/goccy/linuxwasm2go/p3.Fn13740
func Fn13740(m *base.Module, l0 int64) int32
//go:linkname Fn13744 github.com/goccy/linuxwasm2go/p4.Fn13744
func Fn13744(m *base.Module, l0 int64) int32
//go:linkname Fn13745 github.com/goccy/linuxwasm2go/p2.Fn13745
func Fn13745(m *base.Module, l0 int64) int32
//go:linkname Fn13760 github.com/goccy/linuxwasm2go/p4.Fn13760
func Fn13760(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13891 github.com/goccy/linuxwasm2go/p5.Fn13891
func Fn13891(m *base.Module, l0 int64)
//go:linkname Fn13892 github.com/goccy/linuxwasm2go/p4.Fn13892
func Fn13892(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13893 github.com/goccy/linuxwasm2go/p4.Fn13893
func Fn13893(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn13898 github.com/goccy/linuxwasm2go/p6.Fn13898
func Fn13898(m *base.Module, l0 int64) int64
//go:linkname Fn13899 github.com/goccy/linuxwasm2go/p6.Fn13899
func Fn13899(m *base.Module, l0 int64)
//go:linkname Fn13932 github.com/goccy/linuxwasm2go/p6.Fn13932
func Fn13932(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13937 github.com/goccy/linuxwasm2go/p6.Fn13937
func Fn13937(m *base.Module, l0 int64)
//go:linkname Fn13941 github.com/goccy/linuxwasm2go/p3.Fn13941
func Fn13941(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13955 github.com/goccy/linuxwasm2go/p4.Fn13955
func Fn13955(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int64
//go:linkname Fn13986 github.com/goccy/linuxwasm2go/p0.Fn13986
func Fn13986(m *base.Module, l0 int64)
//go:linkname Fn13987 github.com/goccy/linuxwasm2go/p0.Fn13987
func Fn13987(m *base.Module, l0 int64)
//go:linkname Fn13989 github.com/goccy/linuxwasm2go/p3.Fn13989
func Fn13989(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn13990 github.com/goccy/linuxwasm2go/p6.Fn13990
func Fn13990(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn13992 github.com/goccy/linuxwasm2go/p0.Fn13992
func Fn13992(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13993 github.com/goccy/linuxwasm2go/p6.Fn13993
func Fn13993(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13994 github.com/goccy/linuxwasm2go/p6.Fn13994
func Fn13994(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13998 github.com/goccy/linuxwasm2go/p0.Fn13998
func Fn13998(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14000 github.com/goccy/linuxwasm2go/p0.Fn14000
func Fn14000(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14003 github.com/goccy/linuxwasm2go/p6.Fn14003
func Fn14003(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14007 github.com/goccy/linuxwasm2go/p6.Fn14007
func Fn14007(m *base.Module, l0 int64)
//go:linkname Fn14008 github.com/goccy/linuxwasm2go/p6.Fn14008
func Fn14008(m *base.Module, l0 int64) int64
//go:linkname Fn14011 github.com/goccy/linuxwasm2go/p6.Fn14011
func Fn14011(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14013 github.com/goccy/linuxwasm2go/p6.Fn14013
func Fn14013(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14014 github.com/goccy/linuxwasm2go/p6.Fn14014
func Fn14014(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14015 github.com/goccy/linuxwasm2go/p6.Fn14015
func Fn14015(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14016 github.com/goccy/linuxwasm2go/p3.Fn14016
func Fn14016(m *base.Module, l0 int64) int32
//go:linkname Fn14019 github.com/goccy/linuxwasm2go/p5.Fn14019
func Fn14019(m *base.Module, l0 int64)
//go:linkname Fn14020 github.com/goccy/linuxwasm2go/p6.Fn14020
func Fn14020(m *base.Module, l0 int64) int64
//go:linkname Fn14021 github.com/goccy/linuxwasm2go/p5.Fn14021
func Fn14021(m *base.Module, l0 int64)
//go:linkname Fn14022 github.com/goccy/linuxwasm2go/p6.Fn14022
func Fn14022(m *base.Module, l0 int64)
//go:linkname Fn14027 github.com/goccy/linuxwasm2go/p6.Fn14027
func Fn14027(m *base.Module, l0 int64)
//go:linkname Fn14033 github.com/goccy/linuxwasm2go/p3.Fn14033
func Fn14033(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14036 github.com/goccy/linuxwasm2go/p6.Fn14036
func Fn14036(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14046 github.com/goccy/linuxwasm2go/p0.Fn14046
func Fn14046(m *base.Module, l0 int64)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p5.Fn14048
func Fn14048(m *base.Module, l0 int64) int64
//go:linkname Fn14050 github.com/goccy/linuxwasm2go/p0.Fn14050
func Fn14050(m *base.Module, l0 int64) int32
//go:linkname Fn14052 github.com/goccy/linuxwasm2go/p3.Fn14052
func Fn14052(m *base.Module, l0 int64) int32
//go:linkname Fn14064 github.com/goccy/linuxwasm2go/p0.Fn14064
func Fn14064(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14065 github.com/goccy/linuxwasm2go/p0.Fn14065
func Fn14065(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14066 github.com/goccy/linuxwasm2go/p0.Fn14066
func Fn14066(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14067 github.com/goccy/linuxwasm2go/p0.Fn14067
func Fn14067(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14068 github.com/goccy/linuxwasm2go/p0.Fn14068
func Fn14068(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p0.Fn14069
func Fn14069(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14070 github.com/goccy/linuxwasm2go/p5.Fn14070
func Fn14070(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14071 github.com/goccy/linuxwasm2go/p0.Fn14071
func Fn14071(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14074 github.com/goccy/linuxwasm2go/p0.Fn14074
func Fn14074(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14079 github.com/goccy/linuxwasm2go/p0.Fn14079
func Fn14079(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14081 github.com/goccy/linuxwasm2go/p0.Fn14081
func Fn14081(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p5.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14092 github.com/goccy/linuxwasm2go/p5.Fn14092
func Fn14092(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14098 github.com/goccy/linuxwasm2go/p0.Fn14098
func Fn14098(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14100 github.com/goccy/linuxwasm2go/p5.Fn14100
func Fn14100(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p3.Fn14101
func Fn14101(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14102 github.com/goccy/linuxwasm2go/p6.Fn14102
func Fn14102(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14103 github.com/goccy/linuxwasm2go/p4.Fn14103
func Fn14103(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p6.Fn14104
func Fn14104(m *base.Module, l0 int64) int64
//go:linkname Fn14111 github.com/goccy/linuxwasm2go/p4.Fn14111
func Fn14111(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p4.Fn14112
func Fn14112(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p0.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14123 github.com/goccy/linuxwasm2go/p6.Fn14123
func Fn14123(m *base.Module, l0 int64) int64
//go:linkname Fn14124 github.com/goccy/linuxwasm2go/p6.Fn14124
func Fn14124(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14125 github.com/goccy/linuxwasm2go/p6.Fn14125
func Fn14125(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14126 github.com/goccy/linuxwasm2go/p6.Fn14126
func Fn14126(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14130 github.com/goccy/linuxwasm2go/p6.Fn14130
func Fn14130(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14133 github.com/goccy/linuxwasm2go/p6.Fn14133
func Fn14133(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p0.Fn14140
func Fn14140(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14153 github.com/goccy/linuxwasm2go/p0.Fn14153
func Fn14153(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14160 github.com/goccy/linuxwasm2go/p0.Fn14160
func Fn14160(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14161 github.com/goccy/linuxwasm2go/p0.Fn14161
func Fn14161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14174 github.com/goccy/linuxwasm2go/p5.Fn14174
func Fn14174(m *base.Module, l0 int64) int64
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p0.Fn14176
func Fn14176(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14177 github.com/goccy/linuxwasm2go/p5.Fn14177
func Fn14177(m *base.Module, l0 int64)
//go:linkname Fn14179 github.com/goccy/linuxwasm2go/p6.Fn14179
func Fn14179(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14183 github.com/goccy/linuxwasm2go/p5.Fn14183
func Fn14183(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14184 github.com/goccy/linuxwasm2go/p4.Fn14184
func Fn14184(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14186 github.com/goccy/linuxwasm2go/p5.Fn14186
func Fn14186(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p0.Fn14187
func Fn14187(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14188 github.com/goccy/linuxwasm2go/p5.Fn14188
func Fn14188(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14189 github.com/goccy/linuxwasm2go/p0.Fn14189
func Fn14189(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14191 github.com/goccy/linuxwasm2go/p4.Fn14191
func Fn14191(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn14195 github.com/goccy/linuxwasm2go/p6.Fn14195
func Fn14195(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14196 github.com/goccy/linuxwasm2go/p6.Fn14196
func Fn14196(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn15242 github.com/goccy/linuxwasm2go/p2.Fn15242
func Fn15242(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn15244 github.com/goccy/linuxwasm2go/p2.Fn15244
func Fn15244(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn15246 github.com/goccy/linuxwasm2go/p3.Fn15246
func Fn15246(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn15247 github.com/goccy/linuxwasm2go/p2.Fn15247
func Fn15247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15250 github.com/goccy/linuxwasm2go/p4.Fn15250
func Fn15250(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn15254 github.com/goccy/linuxwasm2go/p2.Fn15254
func Fn15254(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15255 github.com/goccy/linuxwasm2go/p2.Fn15255
func Fn15255(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15264 github.com/goccy/linuxwasm2go/p4.Fn15264
func Fn15264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15265 github.com/goccy/linuxwasm2go/p4.Fn15265
func Fn15265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15266 github.com/goccy/linuxwasm2go/p4.Fn15266
func Fn15266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15267 github.com/goccy/linuxwasm2go/p4.Fn15267
func Fn15267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15270 github.com/goccy/linuxwasm2go/p4.Fn15270
func Fn15270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn15274 github.com/goccy/linuxwasm2go/p4.Fn15274
func Fn15274(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15275 github.com/goccy/linuxwasm2go/p4.Fn15275
func Fn15275(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15276 github.com/goccy/linuxwasm2go/p3.Fn15276
func Fn15276(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15277 github.com/goccy/linuxwasm2go/p3.Fn15277
func Fn15277(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15280 github.com/goccy/linuxwasm2go/p4.Fn15280
func Fn15280(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15281 github.com/goccy/linuxwasm2go/p3.Fn15281
func Fn15281(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15283 github.com/goccy/linuxwasm2go/p4.Fn15283
func Fn15283(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15293 github.com/goccy/linuxwasm2go/p5.Fn15293
func Fn15293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn15295 github.com/goccy/linuxwasm2go/p4.Fn15295
func Fn15295(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15299 github.com/goccy/linuxwasm2go/p5.Fn15299
func Fn15299(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15300 github.com/goccy/linuxwasm2go/p5.Fn15300
func Fn15300(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn15302 github.com/goccy/linuxwasm2go/p4.Fn15302
func Fn15302(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn15317 github.com/goccy/linuxwasm2go/p3.Fn15317
func Fn15317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15318 github.com/goccy/linuxwasm2go/p4.Fn15318
func Fn15318(m *base.Module)
//go:linkname Fn15319 github.com/goccy/linuxwasm2go/p4.Fn15319
func Fn15319(m *base.Module, l0 int64)
//go:linkname Fn15344 github.com/goccy/linuxwasm2go/p2.Fn15344
func Fn15344(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15354 github.com/goccy/linuxwasm2go/p0.Fn15354
func Fn15354(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn15355 github.com/goccy/linuxwasm2go/p4.Fn15355
func Fn15355(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15358 github.com/goccy/linuxwasm2go/p4.Fn15358
func Fn15358(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32)
//go:linkname Fn15359 github.com/goccy/linuxwasm2go/p3.Fn15359
func Fn15359(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p4.Fn15361
func Fn15361(m *base.Module, l0 int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p2.Fn15362
func Fn15362(m *base.Module, l0 int64)
//go:linkname Fn15365 github.com/goccy/linuxwasm2go/p4.Fn15365
func Fn15365(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15371 github.com/goccy/linuxwasm2go/p4.Fn15371
func Fn15371(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15375 github.com/goccy/linuxwasm2go/p3.Fn15375
func Fn15375(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15384 github.com/goccy/linuxwasm2go/p2.Fn15384
func Fn15384(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn15389 github.com/goccy/linuxwasm2go/p4.Fn15389
func Fn15389(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15398 github.com/goccy/linuxwasm2go/p4.Fn15398
func Fn15398(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15400 github.com/goccy/linuxwasm2go/p5.Fn15400
func Fn15400(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15413 github.com/goccy/linuxwasm2go/p2.Fn15413
func Fn15413(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15414 github.com/goccy/linuxwasm2go/p4.Fn15414
func Fn15414(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15417 github.com/goccy/linuxwasm2go/p2.Fn15417
func Fn15417(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn15419 github.com/goccy/linuxwasm2go/p3.Fn15419
func Fn15419(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15420 github.com/goccy/linuxwasm2go/p2.Fn15420
func Fn15420(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn15421 github.com/goccy/linuxwasm2go/p3.Fn15421
func Fn15421(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15422 github.com/goccy/linuxwasm2go/p3.Fn15422
func Fn15422(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn15424 github.com/goccy/linuxwasm2go/p3.Fn15424
func Fn15424(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15430 github.com/goccy/linuxwasm2go/p4.Fn15430
func Fn15430(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15462 github.com/goccy/linuxwasm2go/p4.Fn15462
func Fn15462(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn15463 github.com/goccy/linuxwasm2go/p4.Fn15463
func Fn15463(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64)
//go:linkname Fn15468 github.com/goccy/linuxwasm2go/p4.Fn15468
func Fn15468(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15469 github.com/goccy/linuxwasm2go/p3.Fn15469
func Fn15469(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15471 github.com/goccy/linuxwasm2go/p2.Fn15471
func Fn15471(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15472 github.com/goccy/linuxwasm2go/p2.Fn15472
func Fn15472(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15474 github.com/goccy/linuxwasm2go/p4.Fn15474
func Fn15474(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32)
