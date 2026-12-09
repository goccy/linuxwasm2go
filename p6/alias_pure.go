//go:build !arm64 && (!amd64 || !amd64.v2)

package p6

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p0.Fn150
func Fn150(m *base.Module)
//go:linkname Fn162 github.com/goccy/linuxwasm2go/p0.Fn162
func Fn162(m *base.Module, l0 int64)
//go:linkname Fn180 github.com/goccy/linuxwasm2go/p0.Fn180
func Fn180(m *base.Module, l0 int64)
//go:linkname Fn200 github.com/goccy/linuxwasm2go/p0.Fn200
func Fn200(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn205 github.com/goccy/linuxwasm2go/p0.Fn205
func Fn205(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn206 github.com/goccy/linuxwasm2go/p0.Fn206
func Fn206(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p0.Fn219
func Fn219(m *base.Module, l0 int64)
//go:linkname Fn224 github.com/goccy/linuxwasm2go/p0.Fn224
func Fn224(m *base.Module, l0 int64)
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p1.Fn237
func Fn237(m *base.Module, l0 int64) int32
//go:linkname Fn243 github.com/goccy/linuxwasm2go/p3.Fn243
func Fn243(m *base.Module, l0 int64) int32
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p0.Fn261
func Fn261(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p0.Fn264
func Fn264(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn276 github.com/goccy/linuxwasm2go/p5.Fn276
func Fn276(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn283 github.com/goccy/linuxwasm2go/p0.Fn283
func Fn283(m *base.Module, l0 int64)
//go:linkname Fn285 github.com/goccy/linuxwasm2go/p0.Fn285
func Fn285(m *base.Module, l0 int64)
//go:linkname Fn294 github.com/goccy/linuxwasm2go/p0.Fn294
func Fn294(m *base.Module, l0 int64) int64
//go:linkname Fn300 github.com/goccy/linuxwasm2go/p0.Fn300
func Fn300(m *base.Module)
//go:linkname Fn301 github.com/goccy/linuxwasm2go/p0.Fn301
func Fn301(m *base.Module, l0 int32)
//go:linkname Fn302 github.com/goccy/linuxwasm2go/p0.Fn302
func Fn302(m *base.Module, l0 int32)
//go:linkname Fn308 github.com/goccy/linuxwasm2go/p5.Fn308
func Fn308(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn326 github.com/goccy/linuxwasm2go/p5.Fn326
func Fn326(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn332 github.com/goccy/linuxwasm2go/p3.Fn332
func Fn332(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p0.Fn353
func Fn353(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p0.Fn354
func Fn354(m *base.Module, l0 int32) int32
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p0.Fn355
func Fn355(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p5.Fn362
func Fn362(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p0.Fn367
func Fn367(m *base.Module, l0 int64)
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p0.Fn380
func Fn380(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn389 github.com/goccy/linuxwasm2go/p0.Fn389
func Fn389(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn390 github.com/goccy/linuxwasm2go/p0.Fn390
func Fn390(m *base.Module, l0 int64) int32
//go:linkname Fn391 github.com/goccy/linuxwasm2go/p0.Fn391
func Fn391(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn395 github.com/goccy/linuxwasm2go/p0.Fn395
func Fn395(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p0.Fn398
func Fn398(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn400 github.com/goccy/linuxwasm2go/p0.Fn400
func Fn400(m *base.Module, l0 int64)
//go:linkname Fn412 github.com/goccy/linuxwasm2go/p0.Fn412
func Fn412(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn470 github.com/goccy/linuxwasm2go/p0.Fn470
func Fn470(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn485 github.com/goccy/linuxwasm2go/p0.Fn485
func Fn485(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p0.Fn498
func Fn498(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn499 github.com/goccy/linuxwasm2go/p0.Fn499
func Fn499(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p4.Fn504
func Fn504(m *base.Module, l0 int64)
//go:linkname Fn509 github.com/goccy/linuxwasm2go/p3.Fn509
func Fn509(m *base.Module, l0 int64)
//go:linkname Fn514 github.com/goccy/linuxwasm2go/p0.Fn514
func Fn514(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn517 github.com/goccy/linuxwasm2go/p0.Fn517
func Fn517(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn518 github.com/goccy/linuxwasm2go/p0.Fn518
func Fn518(m *base.Module, l0 int64)
//go:linkname Fn519 github.com/goccy/linuxwasm2go/p0.Fn519
func Fn519(m *base.Module, l0 int64)
//go:linkname Fn525 github.com/goccy/linuxwasm2go/p5.Fn525
func Fn525(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p2.Fn528
func Fn528(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn533 github.com/goccy/linuxwasm2go/p4.Fn533
func Fn533(m *base.Module, l0 int64)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p3.Fn535
func Fn535(m *base.Module, l0 int64)
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p5.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn552 github.com/goccy/linuxwasm2go/p5.Fn552
func Fn552(m *base.Module, l0 int64) int32
//go:linkname Fn558 github.com/goccy/linuxwasm2go/p4.Fn558
func Fn558(m *base.Module, l0 int64)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p0.Fn589
func Fn589(m *base.Module, l0 int64)
//go:linkname Fn604 github.com/goccy/linuxwasm2go/p0.Fn604
func Fn604(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn606 github.com/goccy/linuxwasm2go/p0.Fn606
func Fn606(m *base.Module, l0 int32) int64
//go:linkname Fn619 github.com/goccy/linuxwasm2go/p0.Fn619
func Fn619(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn620 github.com/goccy/linuxwasm2go/p0.Fn620
func Fn620(m *base.Module)
//go:linkname Fn622 github.com/goccy/linuxwasm2go/p3.Fn622
func Fn622(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) int64
//go:linkname Fn667 github.com/goccy/linuxwasm2go/p0.Fn667
func Fn667(m *base.Module, l0 int64) int64
//go:linkname Fn684 github.com/goccy/linuxwasm2go/p0.Fn684
func Fn684(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p4.Fn696
func Fn696(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p0.Fn703
func Fn703(m *base.Module, l0 int64)
//go:linkname Fn711 github.com/goccy/linuxwasm2go/p5.Fn711
func Fn711(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn714 github.com/goccy/linuxwasm2go/p0.Fn714
func Fn714(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p0.Fn721
func Fn721(m *base.Module, l0 int64)
//go:linkname Fn722 github.com/goccy/linuxwasm2go/p0.Fn722
func Fn722(m *base.Module, l0 int64)
//go:linkname Fn724 github.com/goccy/linuxwasm2go/p0.Fn724
func Fn724(m *base.Module, l0 int64) int64
//go:linkname Fn726 github.com/goccy/linuxwasm2go/p0.Fn726
func Fn726(m *base.Module) int64
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p4.Fn728
func Fn728(m *base.Module, l0 int64) int32
//go:linkname Fn736 github.com/goccy/linuxwasm2go/p5.Fn736
func Fn736(m *base.Module)
//go:linkname Fn751 github.com/goccy/linuxwasm2go/p5.Fn751
func Fn751(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn754 github.com/goccy/linuxwasm2go/p5.Fn754
func Fn754(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p4.Fn757
func Fn757(m *base.Module, l0 int64) int32
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p5.Fn760
func Fn760(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn761 github.com/goccy/linuxwasm2go/p0.Fn761
func Fn761(m *base.Module, l0 int64)
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p0.Fn763
func Fn763(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn766 github.com/goccy/linuxwasm2go/p0.Fn766
func Fn766(m *base.Module, l0 int64)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p0.Fn781
func Fn781(m *base.Module, l0 int64)
//go:linkname Fn782 github.com/goccy/linuxwasm2go/p0.Fn782
func Fn782(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn783 github.com/goccy/linuxwasm2go/p0.Fn783
func Fn783(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn784 github.com/goccy/linuxwasm2go/p0.Fn784
func Fn784(m *base.Module, l0 int64)
//go:linkname Fn785 github.com/goccy/linuxwasm2go/p0.Fn785
func Fn785(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn786 github.com/goccy/linuxwasm2go/p0.Fn786
func Fn786(m *base.Module, l0 int64)
//go:linkname Fn789 github.com/goccy/linuxwasm2go/p0.Fn789
func Fn789(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p0.Fn790
func Fn790(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p0.Fn791
func Fn791(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn794 github.com/goccy/linuxwasm2go/p0.Fn794
func Fn794(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn796 github.com/goccy/linuxwasm2go/p0.Fn796
func Fn796(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p0.Fn799
func Fn799(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn800 github.com/goccy/linuxwasm2go/p0.Fn800
func Fn800(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn801 github.com/goccy/linuxwasm2go/p0.Fn801
func Fn801(m *base.Module, l0 int64)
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
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p0.Fn820
func Fn820(m *base.Module, l0 int64) int64
//go:linkname Fn823 github.com/goccy/linuxwasm2go/p0.Fn823
func Fn823(m *base.Module, l0 int32)
//go:linkname Fn831 github.com/goccy/linuxwasm2go/p0.Fn831
func Fn831(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn832 github.com/goccy/linuxwasm2go/p0.Fn832
func Fn832(m *base.Module)
//go:linkname Fn834 github.com/goccy/linuxwasm2go/p3.Fn834
func Fn834(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn836 github.com/goccy/linuxwasm2go/p0.Fn836
func Fn836(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn839 github.com/goccy/linuxwasm2go/p4.Fn839
func Fn839(m *base.Module, l0 int32)
//go:linkname Fn841 github.com/goccy/linuxwasm2go/p4.Fn841
func Fn841(m *base.Module, l0 int32)
//go:linkname Fn849 github.com/goccy/linuxwasm2go/p5.Fn849
func Fn849(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn866 github.com/goccy/linuxwasm2go/p0.Fn866
func Fn866(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn876 github.com/goccy/linuxwasm2go/p4.Fn876
func Fn876(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn885 github.com/goccy/linuxwasm2go/p0.Fn885
func Fn885(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn903 github.com/goccy/linuxwasm2go/p4.Fn903
func Fn903(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn907 github.com/goccy/linuxwasm2go/p4.Fn907
func Fn907(m *base.Module, l0 int64) int32
//go:linkname Fn912 github.com/goccy/linuxwasm2go/p5.Fn912
func Fn912(m *base.Module, l0 int64) int64
//go:linkname Fn921 github.com/goccy/linuxwasm2go/p4.Fn921
func Fn921(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn927 github.com/goccy/linuxwasm2go/p4.Fn927
func Fn927(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn928 github.com/goccy/linuxwasm2go/p0.Fn928
func Fn928(m *base.Module, l0 int64)
//go:linkname Fn929 github.com/goccy/linuxwasm2go/p0.Fn929
func Fn929(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn938 github.com/goccy/linuxwasm2go/p0.Fn938
func Fn938(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn964 github.com/goccy/linuxwasm2go/p5.Fn964
func Fn964(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn965 github.com/goccy/linuxwasm2go/p5.Fn965
func Fn965(m *base.Module, l0 int64) int64
//go:linkname Fn978 github.com/goccy/linuxwasm2go/p2.Fn978
func Fn978(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1006 github.com/goccy/linuxwasm2go/p0.Fn1006
func Fn1006(m *base.Module, l0 int64)
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p0.Fn1008
func Fn1008(m *base.Module, l0 int64)
//go:linkname Fn1009 github.com/goccy/linuxwasm2go/p0.Fn1009
func Fn1009(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1011 github.com/goccy/linuxwasm2go/p5.Fn1011
func Fn1011(m *base.Module, l0 int64)
//go:linkname Fn1025 github.com/goccy/linuxwasm2go/p5.Fn1025
func Fn1025(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1027 github.com/goccy/linuxwasm2go/p4.Fn1027
func Fn1027(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p5.Fn1044
func Fn1044(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p0.Fn1073
func Fn1073(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1074 github.com/goccy/linuxwasm2go/p0.Fn1074
func Fn1074(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn1075 github.com/goccy/linuxwasm2go/p4.Fn1075
func Fn1075(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p5.Fn1076
func Fn1076(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p5.Fn1081
func Fn1081(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1084 github.com/goccy/linuxwasm2go/p4.Fn1084
func Fn1084(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p4.Fn1085
func Fn1085(m *base.Module, l0 int64)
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
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p5.Fn1111
func Fn1111(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p0.Fn1114
func Fn1114(m *base.Module, l0 int64) int32
//go:linkname Fn1117 github.com/goccy/linuxwasm2go/p2.Fn1117
func Fn1117(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1119 github.com/goccy/linuxwasm2go/p0.Fn1119
func Fn1119(m *base.Module)
//go:linkname Fn1121 github.com/goccy/linuxwasm2go/p0.Fn1121
func Fn1121(m *base.Module)
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p0.Fn1123
func Fn1123(m *base.Module, l0 int64)
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p0.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1126 github.com/goccy/linuxwasm2go/p0.Fn1126
func Fn1126(m *base.Module, l0 int64) int32
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p0.Fn1128
func Fn1128(m *base.Module, l0 int64)
//go:linkname Fn1129 github.com/goccy/linuxwasm2go/p0.Fn1129
func Fn1129(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p0.Fn1130
func Fn1130(m *base.Module, l0 int64) int32
//go:linkname Fn1132 github.com/goccy/linuxwasm2go/p0.Fn1132
func Fn1132(m *base.Module, l0 int64)
//go:linkname Fn1133 github.com/goccy/linuxwasm2go/p0.Fn1133
func Fn1133(m *base.Module, l0 int64)
//go:linkname Fn1134 github.com/goccy/linuxwasm2go/p0.Fn1134
func Fn1134(m *base.Module, l0 int64)
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p0.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p0.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p0.Fn1139
func Fn1139(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p5.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p0.Fn1143
func Fn1143(m *base.Module, l0 int64)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p0.Fn1158
func Fn1158(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1161 github.com/goccy/linuxwasm2go/p0.Fn1161
func Fn1161(m *base.Module, l0 int32)
//go:linkname Fn1173 github.com/goccy/linuxwasm2go/p2.Fn1173
func Fn1173(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1176 github.com/goccy/linuxwasm2go/p0.Fn1176
func Fn1176(m *base.Module, l0 int64)
//go:linkname Fn1177 github.com/goccy/linuxwasm2go/p0.Fn1177
func Fn1177(m *base.Module)
//go:linkname Fn1178 github.com/goccy/linuxwasm2go/p0.Fn1178
func Fn1178(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1179 github.com/goccy/linuxwasm2go/p0.Fn1179
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1180 github.com/goccy/linuxwasm2go/p0.Fn1180
func Fn1180(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1194 github.com/goccy/linuxwasm2go/p2.Fn1194
func Fn1194(m *base.Module, l0 int64)
//go:linkname Fn1196 github.com/goccy/linuxwasm2go/p4.Fn1196
func Fn1196(m *base.Module, l0 int64)
//go:linkname Fn1200 github.com/goccy/linuxwasm2go/p0.Fn1200
func Fn1200(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p0.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p5.Fn1215
func Fn1215(m *base.Module, l0 int64) int32
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p0.Fn1221
func Fn1221(m *base.Module)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p0.Fn1222
func Fn1222(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1223 github.com/goccy/linuxwasm2go/p5.Fn1223
func Fn1223(m *base.Module, l0 int64)
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p0.Fn1231
func Fn1231(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p5.Fn1234
func Fn1234(m *base.Module, l0 int64) int64
//go:linkname Fn1235 github.com/goccy/linuxwasm2go/p0.Fn1235
func Fn1235(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1250 github.com/goccy/linuxwasm2go/p5.Fn1250
func Fn1250(m *base.Module, l0 int64)
//go:linkname Fn1251 github.com/goccy/linuxwasm2go/p3.Fn1251
func Fn1251(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1252 github.com/goccy/linuxwasm2go/p2.Fn1252
func Fn1252(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p5.Fn1259
func Fn1259(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1282 github.com/goccy/linuxwasm2go/p5.Fn1282
func Fn1282(m *base.Module, l0 int64)
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p0.Fn1289
func Fn1289(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1291 github.com/goccy/linuxwasm2go/p5.Fn1291
func Fn1291(m *base.Module, l0 int64)
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p5.Fn1292
func Fn1292(m *base.Module)
//go:linkname Fn1294 github.com/goccy/linuxwasm2go/p0.Fn1294
func Fn1294(m *base.Module)
//go:linkname Fn1299 github.com/goccy/linuxwasm2go/p4.Fn1299
func Fn1299(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p5.Fn1303
func Fn1303(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn1315 github.com/goccy/linuxwasm2go/p4.Fn1315
func Fn1315(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1316 github.com/goccy/linuxwasm2go/p5.Fn1316
func Fn1316(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p5.Fn1318
func Fn1318(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1348 github.com/goccy/linuxwasm2go/p0.Fn1348
func Fn1348(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p0.Fn1350
func Fn1350(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p0.Fn1353
func Fn1353(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1354 github.com/goccy/linuxwasm2go/p0.Fn1354
func Fn1354(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1355 github.com/goccy/linuxwasm2go/p0.Fn1355
func Fn1355(m *base.Module, l0 int64)
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p0.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p5.Fn1357
func Fn1357(m *base.Module, l0 int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p5.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1359 github.com/goccy/linuxwasm2go/p0.Fn1359
func Fn1359(m *base.Module, l0 int64) int32
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p4.Fn1365
func Fn1365(m *base.Module, l0 int32)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p5.Fn1368
func Fn1368(m *base.Module, l0 int64) int64
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p4.Fn1371
func Fn1371(m *base.Module)
//go:linkname Fn1374 github.com/goccy/linuxwasm2go/p0.Fn1374
func Fn1374(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn1375 github.com/goccy/linuxwasm2go/p0.Fn1375
func Fn1375(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p0.Fn1376
func Fn1376(m *base.Module, l0 int64)
//go:linkname Fn1377 github.com/goccy/linuxwasm2go/p0.Fn1377
func Fn1377(m *base.Module, l0 int32) int64
//go:linkname Fn1378 github.com/goccy/linuxwasm2go/p0.Fn1378
func Fn1378(m *base.Module)
//go:linkname Fn1379 github.com/goccy/linuxwasm2go/p0.Fn1379
func Fn1379(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1380 github.com/goccy/linuxwasm2go/p0.Fn1380
func Fn1380(m *base.Module, l0 int64) int32
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p0.Fn1382
func Fn1382(m *base.Module, l0 int64)
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p0.Fn1388
func Fn1388(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p0.Fn1389
func Fn1389(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1392 github.com/goccy/linuxwasm2go/p5.Fn1392
func Fn1392(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn1416 github.com/goccy/linuxwasm2go/p5.Fn1416
func Fn1416(m *base.Module, l0 int64)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p5.Fn1419
func Fn1419(m *base.Module)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p0.Fn1420
func Fn1420(m *base.Module, l0 int64)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p3.Fn1421
func Fn1421(m *base.Module, l0 int32)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p5.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1433 github.com/goccy/linuxwasm2go/p5.Fn1433
func Fn1433(m *base.Module) int64
//go:linkname Fn1435 github.com/goccy/linuxwasm2go/p2.Fn1435
func Fn1435(m *base.Module, l0 int64) int32
//go:linkname Fn1446 github.com/goccy/linuxwasm2go/p4.Fn1446
func Fn1446(m *base.Module, l0 int32)
//go:linkname Fn1447 github.com/goccy/linuxwasm2go/p3.Fn1447
func Fn1447(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1481 github.com/goccy/linuxwasm2go/p0.Fn1481
func Fn1481(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1482 github.com/goccy/linuxwasm2go/p0.Fn1482
func Fn1482(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1483 github.com/goccy/linuxwasm2go/p0.Fn1483
func Fn1483(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p0.Fn1509
func Fn1509(m *base.Module, l0 int64)
//go:linkname Fn1511 github.com/goccy/linuxwasm2go/p3.Fn1511
func Fn1511(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1520 github.com/goccy/linuxwasm2go/p0.Fn1520
func Fn1520(m *base.Module, l0 int64)
//go:linkname Fn1555 github.com/goccy/linuxwasm2go/p5.Fn1555
func Fn1555(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn1561 github.com/goccy/linuxwasm2go/p5.Fn1561
func Fn1561(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn1564 github.com/goccy/linuxwasm2go/p4.Fn1564
func Fn1564(m *base.Module, l0 int32, l1 int32, l2 int64) int32
//go:linkname Fn1590 github.com/goccy/linuxwasm2go/p0.Fn1590
func Fn1590(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1591 github.com/goccy/linuxwasm2go/p0.Fn1591
func Fn1591(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1593 github.com/goccy/linuxwasm2go/p5.Fn1593
func Fn1593(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1609 github.com/goccy/linuxwasm2go/p0.Fn1609
func Fn1609(m *base.Module, l0 int64)
//go:linkname Fn1617 github.com/goccy/linuxwasm2go/p4.Fn1617
func Fn1617(m *base.Module, l0 int64) int32
//go:linkname Fn1633 github.com/goccy/linuxwasm2go/p0.Fn1633
func Fn1633(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn1642 github.com/goccy/linuxwasm2go/p0.Fn1642
func Fn1642(m *base.Module, l0 int64) int32
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p0.Fn1646
func Fn1646(m *base.Module, l0 int64)
//go:linkname Fn1667 github.com/goccy/linuxwasm2go/p0.Fn1667
func Fn1667(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn1668 github.com/goccy/linuxwasm2go/p0.Fn1668
func Fn1668(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn1674 github.com/goccy/linuxwasm2go/p0.Fn1674
func Fn1674(m *base.Module, l0 int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p4.Fn1678
func Fn1678(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1699 github.com/goccy/linuxwasm2go/p4.Fn1699
func Fn1699(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1709 github.com/goccy/linuxwasm2go/p4.Fn1709
func Fn1709(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1710 github.com/goccy/linuxwasm2go/p5.Fn1710
func Fn1710(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn1717 github.com/goccy/linuxwasm2go/p4.Fn1717
func Fn1717(m *base.Module, l0 int64)
//go:linkname Fn1721 github.com/goccy/linuxwasm2go/p3.Fn1721
func Fn1721(m *base.Module, l0 int64) int32
//go:linkname Fn1756 github.com/goccy/linuxwasm2go/p5.Fn1756
func Fn1756(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1759 github.com/goccy/linuxwasm2go/p5.Fn1759
func Fn1759(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1780 github.com/goccy/linuxwasm2go/p5.Fn1780
func Fn1780(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn1790 github.com/goccy/linuxwasm2go/p3.Fn1790
func Fn1790(m *base.Module, l0 int64)
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p0.Fn1794
func Fn1794(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1851 github.com/goccy/linuxwasm2go/p0.Fn1851
func Fn1851(m *base.Module, l0 int64)
//go:linkname Fn1852 github.com/goccy/linuxwasm2go/p5.Fn1852
func Fn1852(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1853 github.com/goccy/linuxwasm2go/p5.Fn1853
func Fn1853(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1854 github.com/goccy/linuxwasm2go/p5.Fn1854
func Fn1854(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1855 github.com/goccy/linuxwasm2go/p5.Fn1855
func Fn1855(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1856 github.com/goccy/linuxwasm2go/p5.Fn1856
func Fn1856(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1857 github.com/goccy/linuxwasm2go/p5.Fn1857
func Fn1857(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1868 github.com/goccy/linuxwasm2go/p2.Fn1868
func Fn1868(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn1883 github.com/goccy/linuxwasm2go/p0.Fn1883
func Fn1883(m *base.Module, l0 int64)
//go:linkname Fn1896 github.com/goccy/linuxwasm2go/p2.Fn1896
func Fn1896(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn1918 github.com/goccy/linuxwasm2go/p0.Fn1918
func Fn1918(m *base.Module, l0 int64)
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p0.Fn1923
func Fn1923(m *base.Module, l0 int64)
//go:linkname Fn1928 github.com/goccy/linuxwasm2go/p1.Fn1928
func Fn1928(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1962 github.com/goccy/linuxwasm2go/p0.Fn1962
func Fn1962(m *base.Module, l0 int64)
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p0.Fn1968
func Fn1968(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1974 github.com/goccy/linuxwasm2go/p5.Fn1974
func Fn1974(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p0.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1976 github.com/goccy/linuxwasm2go/p5.Fn1976
func Fn1976(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1977 github.com/goccy/linuxwasm2go/p0.Fn1977
func Fn1977(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1979 github.com/goccy/linuxwasm2go/p0.Fn1979
func Fn1979(m *base.Module, l0 int64)
//go:linkname Fn1980 github.com/goccy/linuxwasm2go/p0.Fn1980
func Fn1980(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1985 github.com/goccy/linuxwasm2go/p0.Fn1985
func Fn1985(m *base.Module, l0 int64)
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p0.Fn1986
func Fn1986(m *base.Module, l0 int64)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p0.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p0.Fn1988
func Fn1988(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1992 github.com/goccy/linuxwasm2go/p3.Fn1992
func Fn1992(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn1999 github.com/goccy/linuxwasm2go/p5.Fn1999
func Fn1999(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2001 github.com/goccy/linuxwasm2go/p4.Fn2001
func Fn2001(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2002 github.com/goccy/linuxwasm2go/p3.Fn2002
func Fn2002(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p4.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2012 github.com/goccy/linuxwasm2go/p5.Fn2012
func Fn2012(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2014 github.com/goccy/linuxwasm2go/p0.Fn2014
func Fn2014(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2023 github.com/goccy/linuxwasm2go/p5.Fn2023
func Fn2023(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2024 github.com/goccy/linuxwasm2go/p5.Fn2024
func Fn2024(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2025 github.com/goccy/linuxwasm2go/p0.Fn2025
func Fn2025(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2036 github.com/goccy/linuxwasm2go/p0.Fn2036
func Fn2036(m *base.Module, l0 int64) int32
//go:linkname Fn2042 github.com/goccy/linuxwasm2go/p5.Fn2042
func Fn2042(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2050 github.com/goccy/linuxwasm2go/p0.Fn2050
func Fn2050(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2052 github.com/goccy/linuxwasm2go/p0.Fn2052
func Fn2052(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2057 github.com/goccy/linuxwasm2go/p4.Fn2057
func Fn2057(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2058 github.com/goccy/linuxwasm2go/p0.Fn2058
func Fn2058(m *base.Module, l0 int64) int32
//go:linkname Fn2059 github.com/goccy/linuxwasm2go/p0.Fn2059
func Fn2059(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p4.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2066 github.com/goccy/linuxwasm2go/p5.Fn2066
func Fn2066(m *base.Module, l0 int64)
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p0.Fn2068
func Fn2068(m *base.Module, l0 int64)
//go:linkname Fn2081 github.com/goccy/linuxwasm2go/p4.Fn2081
func Fn2081(m *base.Module, l0 int64)
//go:linkname Fn2087 github.com/goccy/linuxwasm2go/p0.Fn2087
func Fn2087(m *base.Module, l0 int64)
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p0.Fn2088
func Fn2088(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2091 github.com/goccy/linuxwasm2go/p0.Fn2091
func Fn2091(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p0.Fn2092
func Fn2092(m *base.Module, l0 int64)
//go:linkname Fn2097 github.com/goccy/linuxwasm2go/p0.Fn2097
func Fn2097(m *base.Module)
//go:linkname Fn2101 github.com/goccy/linuxwasm2go/p0.Fn2101
func Fn2101(m *base.Module)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p0.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p0.Fn2106
func Fn2106(m *base.Module, l0 int64)
//go:linkname Fn2109 github.com/goccy/linuxwasm2go/p0.Fn2109
func Fn2109(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2113 github.com/goccy/linuxwasm2go/p4.Fn2113
func Fn2113(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p5.Fn2117
func Fn2117(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p0.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2121 github.com/goccy/linuxwasm2go/p0.Fn2121
func Fn2121(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2127 github.com/goccy/linuxwasm2go/p0.Fn2127
func Fn2127(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2135 github.com/goccy/linuxwasm2go/p2.Fn2135
func Fn2135(m *base.Module, l0 int64) int32
//go:linkname Fn2137 github.com/goccy/linuxwasm2go/p4.Fn2137
func Fn2137(m *base.Module, l0 int64)
//go:linkname Fn2141 github.com/goccy/linuxwasm2go/p0.Fn2141
func Fn2141(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2155 github.com/goccy/linuxwasm2go/p2.Fn2155
func Fn2155(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2157 github.com/goccy/linuxwasm2go/p0.Fn2157
func Fn2157(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2161 github.com/goccy/linuxwasm2go/p4.Fn2161
func Fn2161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn2217 github.com/goccy/linuxwasm2go/p0.Fn2217
func Fn2217(m *base.Module, l0 int64)
//go:linkname Fn2218 github.com/goccy/linuxwasm2go/p0.Fn2218
func Fn2218(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2219 github.com/goccy/linuxwasm2go/p0.Fn2219
func Fn2219(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2221 github.com/goccy/linuxwasm2go/p0.Fn2221
func Fn2221(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2235 github.com/goccy/linuxwasm2go/p0.Fn2235
func Fn2235(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2239 github.com/goccy/linuxwasm2go/p5.Fn2239
func Fn2239(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2261 github.com/goccy/linuxwasm2go/p3.Fn2261
func Fn2261(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2264 github.com/goccy/linuxwasm2go/p4.Fn2264
func Fn2264(m *base.Module, l0 int64) int32
//go:linkname Fn2267 github.com/goccy/linuxwasm2go/p5.Fn2267
func Fn2267(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2293 github.com/goccy/linuxwasm2go/p3.Fn2293
func Fn2293(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int64
//go:linkname Fn2298 github.com/goccy/linuxwasm2go/p0.Fn2298
func Fn2298(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2304 github.com/goccy/linuxwasm2go/p0.Fn2304
func Fn2304(m *base.Module, l0 int64)
//go:linkname Fn2315 github.com/goccy/linuxwasm2go/p3.Fn2315
func Fn2315(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2316 github.com/goccy/linuxwasm2go/p3.Fn2316
func Fn2316(m *base.Module, l0 int64)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p0.Fn2318
func Fn2318(m *base.Module, l0 int64) int32
//go:linkname Fn2325 github.com/goccy/linuxwasm2go/p0.Fn2325
func Fn2325(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2335 github.com/goccy/linuxwasm2go/p0.Fn2335
func Fn2335(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2339 github.com/goccy/linuxwasm2go/p3.Fn2339
func Fn2339(m *base.Module, l0 int64) int32
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p0.Fn2348
func Fn2348(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2363 github.com/goccy/linuxwasm2go/p5.Fn2363
func Fn2363(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2375 github.com/goccy/linuxwasm2go/p0.Fn2375
func Fn2375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2380 github.com/goccy/linuxwasm2go/p0.Fn2380
func Fn2380(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2381 github.com/goccy/linuxwasm2go/p5.Fn2381
func Fn2381(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2383 github.com/goccy/linuxwasm2go/p4.Fn2383
func Fn2383(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2386 github.com/goccy/linuxwasm2go/p0.Fn2386
func Fn2386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2399 github.com/goccy/linuxwasm2go/p0.Fn2399
func Fn2399(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p0.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2403 github.com/goccy/linuxwasm2go/p0.Fn2403
func Fn2403(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2405 github.com/goccy/linuxwasm2go/p0.Fn2405
func Fn2405(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2410 github.com/goccy/linuxwasm2go/p4.Fn2410
func Fn2410(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2412 github.com/goccy/linuxwasm2go/p5.Fn2412
func Fn2412(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2413 github.com/goccy/linuxwasm2go/p5.Fn2413
func Fn2413(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2416 github.com/goccy/linuxwasm2go/p4.Fn2416
func Fn2416(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2418 github.com/goccy/linuxwasm2go/p0.Fn2418
func Fn2418(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2420 github.com/goccy/linuxwasm2go/p0.Fn2420
func Fn2420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2428 github.com/goccy/linuxwasm2go/p4.Fn2428
func Fn2428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p0.Fn2436
func Fn2436(m *base.Module)
//go:linkname Fn2441 github.com/goccy/linuxwasm2go/p5.Fn2441
func Fn2441(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2448 github.com/goccy/linuxwasm2go/p5.Fn2448
func Fn2448(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn2454 github.com/goccy/linuxwasm2go/p1.Fn2454
func Fn2454(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p4.Fn2456
func Fn2456(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2457 github.com/goccy/linuxwasm2go/p5.Fn2457
func Fn2457(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2465 github.com/goccy/linuxwasm2go/p0.Fn2465
func Fn2465(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2468 github.com/goccy/linuxwasm2go/p0.Fn2468
func Fn2468(m *base.Module, l0 int64)
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p0.Fn2481
func Fn2481(m *base.Module, l0 int64)
//go:linkname Fn2483 github.com/goccy/linuxwasm2go/p0.Fn2483
func Fn2483(m *base.Module, l0 int64)
//go:linkname Fn2493 github.com/goccy/linuxwasm2go/p3.Fn2493
func Fn2493(m *base.Module, l0 int64) int32
//go:linkname Fn2494 github.com/goccy/linuxwasm2go/p4.Fn2494
func Fn2494(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2498 github.com/goccy/linuxwasm2go/p5.Fn2498
func Fn2498(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2521 github.com/goccy/linuxwasm2go/p0.Fn2521
func Fn2521(m *base.Module, l0 int64) int32
//go:linkname Fn2536 github.com/goccy/linuxwasm2go/p0.Fn2536
func Fn2536(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2544 github.com/goccy/linuxwasm2go/p0.Fn2544
func Fn2544(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p0.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p5.Fn2558
func Fn2558(m *base.Module, l0 int64) int64
//go:linkname Fn2559 github.com/goccy/linuxwasm2go/p0.Fn2559
func Fn2559(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2562 github.com/goccy/linuxwasm2go/p0.Fn2562
func Fn2562(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2568 github.com/goccy/linuxwasm2go/p3.Fn2568
func Fn2568(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int64
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p5.Fn2570
func Fn2570(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2579 github.com/goccy/linuxwasm2go/p0.Fn2579
func Fn2579(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p3.Fn2584
func Fn2584(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32)
//go:linkname Fn2587 github.com/goccy/linuxwasm2go/p0.Fn2587
func Fn2587(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2595 github.com/goccy/linuxwasm2go/p5.Fn2595
func Fn2595(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p0.Fn2596
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p0.Fn2601
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2602 github.com/goccy/linuxwasm2go/p0.Fn2602
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p0.Fn2605
func Fn2605(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2606 github.com/goccy/linuxwasm2go/p0.Fn2606
func Fn2606(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2617 github.com/goccy/linuxwasm2go/p5.Fn2617
func Fn2617(m *base.Module)
//go:linkname Fn2627 github.com/goccy/linuxwasm2go/p5.Fn2627
func Fn2627(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p0.Fn2628
func Fn2628(m *base.Module, l0 int64)
//go:linkname Fn2631 github.com/goccy/linuxwasm2go/p2.Fn2631
func Fn2631(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2636 github.com/goccy/linuxwasm2go/p2.Fn2636
func Fn2636(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2638 github.com/goccy/linuxwasm2go/p2.Fn2638
func Fn2638(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn2639 github.com/goccy/linuxwasm2go/p5.Fn2639
func Fn2639(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn2640 github.com/goccy/linuxwasm2go/p5.Fn2640
func Fn2640(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn2643 github.com/goccy/linuxwasm2go/p5.Fn2643
func Fn2643(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2656 github.com/goccy/linuxwasm2go/p5.Fn2656
func Fn2656(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2659 github.com/goccy/linuxwasm2go/p0.Fn2659
func Fn2659(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p0.Fn2660
func Fn2660(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2661 github.com/goccy/linuxwasm2go/p0.Fn2661
func Fn2661(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2666 github.com/goccy/linuxwasm2go/p0.Fn2666
func Fn2666(m *base.Module, l0 int64)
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
//go:linkname Fn2683 github.com/goccy/linuxwasm2go/p0.Fn2683
func Fn2683(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn2684 github.com/goccy/linuxwasm2go/p5.Fn2684
func Fn2684(m *base.Module, l0 int64) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p0.Fn2686
func Fn2686(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2687 github.com/goccy/linuxwasm2go/p0.Fn2687
func Fn2687(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2688 github.com/goccy/linuxwasm2go/p0.Fn2688
func Fn2688(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p0.Fn2689
func Fn2689(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2690 github.com/goccy/linuxwasm2go/p0.Fn2690
func Fn2690(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2699 github.com/goccy/linuxwasm2go/p2.Fn2699
func Fn2699(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn2741 github.com/goccy/linuxwasm2go/p5.Fn2741
func Fn2741(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2781 github.com/goccy/linuxwasm2go/p0.Fn2781
func Fn2781(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2783 github.com/goccy/linuxwasm2go/p4.Fn2783
func Fn2783(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2792 github.com/goccy/linuxwasm2go/p0.Fn2792
func Fn2792(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2794 github.com/goccy/linuxwasm2go/p0.Fn2794
func Fn2794(m *base.Module, l0 int64)
//go:linkname Fn2816 github.com/goccy/linuxwasm2go/p4.Fn2816
func Fn2816(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2821 github.com/goccy/linuxwasm2go/p0.Fn2821
func Fn2821(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p4.Fn2825
func Fn2825(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2829 github.com/goccy/linuxwasm2go/p4.Fn2829
func Fn2829(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn2835 github.com/goccy/linuxwasm2go/p5.Fn2835
func Fn2835(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p5.Fn2840
func Fn2840(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn2844 github.com/goccy/linuxwasm2go/p0.Fn2844
func Fn2844(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2847 github.com/goccy/linuxwasm2go/p0.Fn2847
func Fn2847(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2851 github.com/goccy/linuxwasm2go/p5.Fn2851
func Fn2851(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p4.Fn2853
func Fn2853(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p0.Fn2857
func Fn2857(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2864 github.com/goccy/linuxwasm2go/p5.Fn2864
func Fn2864(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p0.Fn2872
func Fn2872(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p4.Fn2876
func Fn2876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2877 github.com/goccy/linuxwasm2go/p0.Fn2877
func Fn2877(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2878 github.com/goccy/linuxwasm2go/p0.Fn2878
func Fn2878(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2880 github.com/goccy/linuxwasm2go/p3.Fn2880
func Fn2880(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2892 github.com/goccy/linuxwasm2go/p4.Fn2892
func Fn2892(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2895 github.com/goccy/linuxwasm2go/p4.Fn2895
func Fn2895(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2897 github.com/goccy/linuxwasm2go/p4.Fn2897
func Fn2897(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn2899 github.com/goccy/linuxwasm2go/p3.Fn2899
func Fn2899(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2906 github.com/goccy/linuxwasm2go/p0.Fn2906
func Fn2906(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn2908 github.com/goccy/linuxwasm2go/p5.Fn2908
func Fn2908(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn2909 github.com/goccy/linuxwasm2go/p0.Fn2909
func Fn2909(m *base.Module, l0 int64)
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p0.Fn2910
func Fn2910(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn2911 github.com/goccy/linuxwasm2go/p5.Fn2911
func Fn2911(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2914 github.com/goccy/linuxwasm2go/p2.Fn2914
func Fn2914(m *base.Module, l0 int64)
//go:linkname Fn2916 github.com/goccy/linuxwasm2go/p0.Fn2916
func Fn2916(m *base.Module, l0 int64)
//go:linkname Fn2922 github.com/goccy/linuxwasm2go/p0.Fn2922
func Fn2922(m *base.Module, l0 int64)
//go:linkname Fn2926 github.com/goccy/linuxwasm2go/p0.Fn2926
func Fn2926(m *base.Module, l0 int64)
//go:linkname Fn2927 github.com/goccy/linuxwasm2go/p0.Fn2927
func Fn2927(m *base.Module, l0 int64)
//go:linkname Fn2929 github.com/goccy/linuxwasm2go/p3.Fn2929
func Fn2929(m *base.Module, l0 int64)
//go:linkname Fn2931 github.com/goccy/linuxwasm2go/p3.Fn2931
func Fn2931(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2936 github.com/goccy/linuxwasm2go/p5.Fn2936
func Fn2936(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2937 github.com/goccy/linuxwasm2go/p4.Fn2937
func Fn2937(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2938 github.com/goccy/linuxwasm2go/p4.Fn2938
func Fn2938(m *base.Module, l0 int64) int32
//go:linkname Fn2944 github.com/goccy/linuxwasm2go/p3.Fn2944
func Fn2944(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2946 github.com/goccy/linuxwasm2go/p3.Fn2946
func Fn2946(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p3.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2963 github.com/goccy/linuxwasm2go/p5.Fn2963
func Fn2963(m *base.Module, l0 int64) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p4.Fn2972
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2987 github.com/goccy/linuxwasm2go/p4.Fn2987
func Fn2987(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p4.Fn2989
func Fn2989(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3010 github.com/goccy/linuxwasm2go/p4.Fn3010
func Fn3010(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3015 github.com/goccy/linuxwasm2go/p5.Fn3015
func Fn3015(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p0.Fn3021
func Fn3021(m *base.Module, l0 int64)
//go:linkname Fn3022 github.com/goccy/linuxwasm2go/p0.Fn3022
func Fn3022(m *base.Module, l0 int64)
//go:linkname Fn3028 github.com/goccy/linuxwasm2go/p0.Fn3028
func Fn3028(m *base.Module, l0 int64)
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p4.Fn3029
func Fn3029(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3034 github.com/goccy/linuxwasm2go/p4.Fn3034
func Fn3034(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3036 github.com/goccy/linuxwasm2go/p3.Fn3036
func Fn3036(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3057 github.com/goccy/linuxwasm2go/p5.Fn3057
func Fn3057(m *base.Module, l0 int64) int64
//go:linkname Fn3058 github.com/goccy/linuxwasm2go/p0.Fn3058
func Fn3058(m *base.Module, l0 int64) int64
//go:linkname Fn3059 github.com/goccy/linuxwasm2go/p0.Fn3059
func Fn3059(m *base.Module, l0 int64)
//go:linkname Fn3060 github.com/goccy/linuxwasm2go/p0.Fn3060
func Fn3060(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3061 github.com/goccy/linuxwasm2go/p0.Fn3061
func Fn3061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3063 github.com/goccy/linuxwasm2go/p0.Fn3063
func Fn3063(m *base.Module, l0 int64)
//go:linkname Fn3070 github.com/goccy/linuxwasm2go/p5.Fn3070
func Fn3070(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3071 github.com/goccy/linuxwasm2go/p0.Fn3071
func Fn3071(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3072 github.com/goccy/linuxwasm2go/p0.Fn3072
func Fn3072(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3074 github.com/goccy/linuxwasm2go/p0.Fn3074
func Fn3074(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3080 github.com/goccy/linuxwasm2go/p0.Fn3080
func Fn3080(m *base.Module, l0 int64) int32
//go:linkname Fn3081 github.com/goccy/linuxwasm2go/p0.Fn3081
func Fn3081(m *base.Module, l0 int64)
//go:linkname Fn3082 github.com/goccy/linuxwasm2go/p0.Fn3082
func Fn3082(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3085 github.com/goccy/linuxwasm2go/p0.Fn3085
func Fn3085(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn3086 github.com/goccy/linuxwasm2go/p5.Fn3086
func Fn3086(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p5.Fn3087
func Fn3087(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3088 github.com/goccy/linuxwasm2go/p0.Fn3088
func Fn3088(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3090 github.com/goccy/linuxwasm2go/p5.Fn3090
func Fn3090(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3091 github.com/goccy/linuxwasm2go/p0.Fn3091
func Fn3091(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3092 github.com/goccy/linuxwasm2go/p5.Fn3092
func Fn3092(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3111 github.com/goccy/linuxwasm2go/p0.Fn3111
func Fn3111(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3114 github.com/goccy/linuxwasm2go/p0.Fn3114
func Fn3114(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3115 github.com/goccy/linuxwasm2go/p0.Fn3115
func Fn3115(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3121 github.com/goccy/linuxwasm2go/p5.Fn3121
func Fn3121(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3126 github.com/goccy/linuxwasm2go/p5.Fn3126
func Fn3126(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3128 github.com/goccy/linuxwasm2go/p0.Fn3128
func Fn3128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3129 github.com/goccy/linuxwasm2go/p0.Fn3129
func Fn3129(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3155 github.com/goccy/linuxwasm2go/p0.Fn3155
func Fn3155(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3156 github.com/goccy/linuxwasm2go/p0.Fn3156
func Fn3156(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn3157 github.com/goccy/linuxwasm2go/p0.Fn3157
func Fn3157(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn3158 github.com/goccy/linuxwasm2go/p0.Fn3158
func Fn3158(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p3.Fn3174
func Fn3174(m *base.Module, l0 int64, l1 int32, l2 int64) int32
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
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p0.Fn3188
func Fn3188(m *base.Module, l0 int64)
//go:linkname Fn3193 github.com/goccy/linuxwasm2go/p0.Fn3193
func Fn3193(m *base.Module, l0 int64)
//go:linkname Fn3194 github.com/goccy/linuxwasm2go/p0.Fn3194
func Fn3194(m *base.Module, l0 int64)
//go:linkname Fn3202 github.com/goccy/linuxwasm2go/p5.Fn3202
func Fn3202(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p0.Fn3204
func Fn3204(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p0.Fn3214
func Fn3214(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3216 github.com/goccy/linuxwasm2go/p0.Fn3216
func Fn3216(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p0.Fn3219
func Fn3219(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3220 github.com/goccy/linuxwasm2go/p0.Fn3220
func Fn3220(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3223 github.com/goccy/linuxwasm2go/p4.Fn3223
func Fn3223(m *base.Module, l0 int64) int64
//go:linkname Fn3224 github.com/goccy/linuxwasm2go/p5.Fn3224
func Fn3224(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3225 github.com/goccy/linuxwasm2go/p0.Fn3225
func Fn3225(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3226 github.com/goccy/linuxwasm2go/p3.Fn3226
func Fn3226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3235 github.com/goccy/linuxwasm2go/p2.Fn3235
func Fn3235(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3243 github.com/goccy/linuxwasm2go/p4.Fn3243
func Fn3243(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p0.Fn3246
func Fn3246(m *base.Module, l0 int64) int64
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p0.Fn3261
func Fn3261(m *base.Module, l0 int64)
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p0.Fn3266
func Fn3266(m *base.Module, l0 int64)
//go:linkname Fn3270 github.com/goccy/linuxwasm2go/p5.Fn3270
func Fn3270(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3272 github.com/goccy/linuxwasm2go/p5.Fn3272
func Fn3272(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p4.Fn3274
func Fn3274(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p5.Fn3275
func Fn3275(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p0.Fn3277
func Fn3277(m *base.Module, l0 int64)
//go:linkname Fn3281 github.com/goccy/linuxwasm2go/p0.Fn3281
func Fn3281(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3282 github.com/goccy/linuxwasm2go/p0.Fn3282
func Fn3282(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3284 github.com/goccy/linuxwasm2go/p0.Fn3284
func Fn3284(m *base.Module, l0 int64)
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p5.Fn3287
func Fn3287(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3290 github.com/goccy/linuxwasm2go/p0.Fn3290
func Fn3290(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3297 github.com/goccy/linuxwasm2go/p0.Fn3297
func Fn3297(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3305 github.com/goccy/linuxwasm2go/p0.Fn3305
func Fn3305(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3308 github.com/goccy/linuxwasm2go/p0.Fn3308
func Fn3308(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3309 github.com/goccy/linuxwasm2go/p0.Fn3309
func Fn3309(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p0.Fn3311
func Fn3311(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3329 github.com/goccy/linuxwasm2go/p0.Fn3329
func Fn3329(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p4.Fn3334
func Fn3334(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3335 github.com/goccy/linuxwasm2go/p4.Fn3335
func Fn3335(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3342 github.com/goccy/linuxwasm2go/p0.Fn3342
func Fn3342(m *base.Module, l0 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p0.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3355 github.com/goccy/linuxwasm2go/p4.Fn3355
func Fn3355(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3374 github.com/goccy/linuxwasm2go/p0.Fn3374
func Fn3374(m *base.Module, l0 int64) int32
//go:linkname Fn3377 github.com/goccy/linuxwasm2go/p0.Fn3377
func Fn3377(m *base.Module, l0 int64)
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p0.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p0.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3386 github.com/goccy/linuxwasm2go/p0.Fn3386
func Fn3386(m *base.Module, l0 int64) int64
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p0.Fn3389
func Fn3389(m *base.Module, l0 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p0.Fn3399
func Fn3399(m *base.Module, l0 int64)
//go:linkname Fn3400 github.com/goccy/linuxwasm2go/p0.Fn3400
func Fn3400(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3402 github.com/goccy/linuxwasm2go/p0.Fn3402
func Fn3402(m *base.Module)
//go:linkname Fn3405 github.com/goccy/linuxwasm2go/p3.Fn3405
func Fn3405(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3413 github.com/goccy/linuxwasm2go/p4.Fn3413
func Fn3413(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p2.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3436 github.com/goccy/linuxwasm2go/p3.Fn3436
func Fn3436(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3467 github.com/goccy/linuxwasm2go/p5.Fn3467
func Fn3467(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3473 github.com/goccy/linuxwasm2go/p5.Fn3473
func Fn3473(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p5.Fn3483
func Fn3483(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3496 github.com/goccy/linuxwasm2go/p3.Fn3496
func Fn3496(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3497 github.com/goccy/linuxwasm2go/p5.Fn3497
func Fn3497(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3501 github.com/goccy/linuxwasm2go/p5.Fn3501
func Fn3501(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3503 github.com/goccy/linuxwasm2go/p4.Fn3503
func Fn3503(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p4.Fn3507
func Fn3507(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3521 github.com/goccy/linuxwasm2go/p4.Fn3521
func Fn3521(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p5.Fn3531
func Fn3531(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3532 github.com/goccy/linuxwasm2go/p2.Fn3532
func Fn3532(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3535 github.com/goccy/linuxwasm2go/p4.Fn3535
func Fn3535(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3536 github.com/goccy/linuxwasm2go/p0.Fn3536
func Fn3536(m *base.Module, l0 int64)
//go:linkname Fn3549 github.com/goccy/linuxwasm2go/p3.Fn3549
func Fn3549(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3555 github.com/goccy/linuxwasm2go/p4.Fn3555
func Fn3555(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3569 github.com/goccy/linuxwasm2go/p5.Fn3569
func Fn3569(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3587 github.com/goccy/linuxwasm2go/p5.Fn3587
func Fn3587(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3602 github.com/goccy/linuxwasm2go/p0.Fn3602
func Fn3602(m *base.Module, l0 int64) int32
//go:linkname Fn3603 github.com/goccy/linuxwasm2go/p0.Fn3603
func Fn3603(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3609 github.com/goccy/linuxwasm2go/p0.Fn3609
func Fn3609(m *base.Module, l0 int32)
//go:linkname Fn3611 github.com/goccy/linuxwasm2go/p0.Fn3611
func Fn3611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p4.Fn3614
func Fn3614(m *base.Module, l0 int64)
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p0.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3620 github.com/goccy/linuxwasm2go/p0.Fn3620
func Fn3620(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3621 github.com/goccy/linuxwasm2go/p3.Fn3621
func Fn3621(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3628 github.com/goccy/linuxwasm2go/p4.Fn3628
func Fn3628(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3633 github.com/goccy/linuxwasm2go/p4.Fn3633
func Fn3633(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3634 github.com/goccy/linuxwasm2go/p5.Fn3634
func Fn3634(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3639 github.com/goccy/linuxwasm2go/p4.Fn3639
func Fn3639(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p5.Fn3653
func Fn3653(m *base.Module, l0 int64) int32
//go:linkname Fn3666 github.com/goccy/linuxwasm2go/p4.Fn3666
func Fn3666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3669 github.com/goccy/linuxwasm2go/p5.Fn3669
func Fn3669(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3684 github.com/goccy/linuxwasm2go/p0.Fn3684
func Fn3684(m *base.Module, l0 int64)
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p4.Fn3705
func Fn3705(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3706 github.com/goccy/linuxwasm2go/p5.Fn3706
func Fn3706(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3708 github.com/goccy/linuxwasm2go/p5.Fn3708
func Fn3708(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3711 github.com/goccy/linuxwasm2go/p4.Fn3711
func Fn3711(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3712 github.com/goccy/linuxwasm2go/p4.Fn3712
func Fn3712(m *base.Module, l0 int64)
//go:linkname Fn3717 github.com/goccy/linuxwasm2go/p5.Fn3717
func Fn3717(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3748 github.com/goccy/linuxwasm2go/p4.Fn3748
func Fn3748(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3749 github.com/goccy/linuxwasm2go/p5.Fn3749
func Fn3749(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3750 github.com/goccy/linuxwasm2go/p5.Fn3750
func Fn3750(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p0.Fn3751
func Fn3751(m *base.Module, l0 int64)
//go:linkname Fn3782 github.com/goccy/linuxwasm2go/p4.Fn3782
func Fn3782(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3814 github.com/goccy/linuxwasm2go/p4.Fn3814
func Fn3814(m *base.Module, l0 int64) int32
//go:linkname Fn3815 github.com/goccy/linuxwasm2go/p4.Fn3815
func Fn3815(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3817 github.com/goccy/linuxwasm2go/p3.Fn3817
func Fn3817(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p4.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p5.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3833 github.com/goccy/linuxwasm2go/p5.Fn3833
func Fn3833(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3836 github.com/goccy/linuxwasm2go/p5.Fn3836
func Fn3836(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3839 github.com/goccy/linuxwasm2go/p5.Fn3839
func Fn3839(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3844 github.com/goccy/linuxwasm2go/p4.Fn3844
func Fn3844(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3847 github.com/goccy/linuxwasm2go/p3.Fn3847
func Fn3847(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3851 github.com/goccy/linuxwasm2go/p0.Fn3851
func Fn3851(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3856 github.com/goccy/linuxwasm2go/p3.Fn3856
func Fn3856(m *base.Module, l0 int64)
//go:linkname Fn3864 github.com/goccy/linuxwasm2go/p5.Fn3864
func Fn3864(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3873 github.com/goccy/linuxwasm2go/p5.Fn3873
func Fn3873(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p0.Fn3881
func Fn3881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn3882 github.com/goccy/linuxwasm2go/p0.Fn3882
func Fn3882(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn3891 github.com/goccy/linuxwasm2go/p5.Fn3891
func Fn3891(m *base.Module, l0 int64)
//go:linkname Fn3892 github.com/goccy/linuxwasm2go/p0.Fn3892
func Fn3892(m *base.Module, l0 int64)
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p0.Fn3897
func Fn3897(m *base.Module, l0 int64)
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p0.Fn3898
func Fn3898(m *base.Module, l0 int64)
//go:linkname Fn3905 github.com/goccy/linuxwasm2go/p0.Fn3905
func Fn3905(m *base.Module, l0 int64)
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p4.Fn3926
func Fn3926(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p4.Fn3948
func Fn3948(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3957 github.com/goccy/linuxwasm2go/p4.Fn3957
func Fn3957(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3960 github.com/goccy/linuxwasm2go/p5.Fn3960
func Fn3960(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3964 github.com/goccy/linuxwasm2go/p2.Fn3964
func Fn3964(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p0.Fn4009
func Fn4009(m *base.Module, l0 int64)
//go:linkname Fn4010 github.com/goccy/linuxwasm2go/p0.Fn4010
func Fn4010(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4018 github.com/goccy/linuxwasm2go/p4.Fn4018
func Fn4018(m *base.Module, l0 int64)
//go:linkname Fn4028 github.com/goccy/linuxwasm2go/p5.Fn4028
func Fn4028(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4046 github.com/goccy/linuxwasm2go/p5.Fn4046
func Fn4046(m *base.Module, l0 int64)
//go:linkname Fn4048 github.com/goccy/linuxwasm2go/p0.Fn4048
func Fn4048(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4054 github.com/goccy/linuxwasm2go/p0.Fn4054
func Fn4054(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4061 github.com/goccy/linuxwasm2go/p3.Fn4061
func Fn4061(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4101 github.com/goccy/linuxwasm2go/p4.Fn4101
func Fn4101(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn4103 github.com/goccy/linuxwasm2go/p3.Fn4103
func Fn4103(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn4107 github.com/goccy/linuxwasm2go/p5.Fn4107
func Fn4107(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4110 github.com/goccy/linuxwasm2go/p5.Fn4110
func Fn4110(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4123 github.com/goccy/linuxwasm2go/p0.Fn4123
func Fn4123(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4127 github.com/goccy/linuxwasm2go/p0.Fn4127
func Fn4127(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4128 github.com/goccy/linuxwasm2go/p0.Fn4128
func Fn4128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p4.Fn4132
func Fn4132(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4134 github.com/goccy/linuxwasm2go/p5.Fn4134
func Fn4134(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4137 github.com/goccy/linuxwasm2go/p5.Fn4137
func Fn4137(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4138 github.com/goccy/linuxwasm2go/p3.Fn4138
func Fn4138(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4148 github.com/goccy/linuxwasm2go/p0.Fn4148
func Fn4148(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p4.Fn4163
func Fn4163(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p3.Fn4168
func Fn4168(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p4.Fn4173
func Fn4173(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p4.Fn4179
func Fn4179(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p2.Fn4183
func Fn4183(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4185 github.com/goccy/linuxwasm2go/p4.Fn4185
func Fn4185(m *base.Module, l0 int64) int64
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p3.Fn4190
func Fn4190(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4198 github.com/goccy/linuxwasm2go/p4.Fn4198
func Fn4198(m *base.Module, l0 int64)
//go:linkname Fn4202 github.com/goccy/linuxwasm2go/p4.Fn4202
func Fn4202(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4204 github.com/goccy/linuxwasm2go/p5.Fn4204
func Fn4204(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4205 github.com/goccy/linuxwasm2go/p5.Fn4205
func Fn4205(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4206 github.com/goccy/linuxwasm2go/p4.Fn4206
func Fn4206(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn4227 github.com/goccy/linuxwasm2go/p4.Fn4227
func Fn4227(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4241 github.com/goccy/linuxwasm2go/p0.Fn4241
func Fn4241(m *base.Module, l0 int64)
//go:linkname Fn4249 github.com/goccy/linuxwasm2go/p5.Fn4249
func Fn4249(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4287 github.com/goccy/linuxwasm2go/p5.Fn4287
func Fn4287(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4288 github.com/goccy/linuxwasm2go/p5.Fn4288
func Fn4288(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4314 github.com/goccy/linuxwasm2go/p5.Fn4314
func Fn4314(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4319 github.com/goccy/linuxwasm2go/p4.Fn4319
func Fn4319(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn4359 github.com/goccy/linuxwasm2go/p5.Fn4359
func Fn4359(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4361 github.com/goccy/linuxwasm2go/p5.Fn4361
func Fn4361(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p4.Fn4364
func Fn4364(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p4.Fn4366
func Fn4366(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p5.Fn4375
func Fn4375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p4.Fn4376
func Fn4376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4389 github.com/goccy/linuxwasm2go/p2.Fn4389
func Fn4389(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn4399 github.com/goccy/linuxwasm2go/p5.Fn4399
func Fn4399(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4451 github.com/goccy/linuxwasm2go/p3.Fn4451
func Fn4451(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p4.Fn4457
func Fn4457(m *base.Module, l0 int64)
//go:linkname Fn4460 github.com/goccy/linuxwasm2go/p4.Fn4460
func Fn4460(m *base.Module, l0 int64)
//go:linkname Fn4468 github.com/goccy/linuxwasm2go/p5.Fn4468
func Fn4468(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4473 github.com/goccy/linuxwasm2go/p5.Fn4473
func Fn4473(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4501 github.com/goccy/linuxwasm2go/p4.Fn4501
func Fn4501(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4517 github.com/goccy/linuxwasm2go/p5.Fn4517
func Fn4517(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4522 github.com/goccy/linuxwasm2go/p5.Fn4522
func Fn4522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4529 github.com/goccy/linuxwasm2go/p3.Fn4529
func Fn4529(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p0.Fn4531
func Fn4531(m *base.Module, l0 int64)
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p0.Fn4534
func Fn4534(m *base.Module, l0 int64)
//go:linkname Fn4538 github.com/goccy/linuxwasm2go/p5.Fn4538
func Fn4538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int64
//go:linkname Fn4539 github.com/goccy/linuxwasm2go/p5.Fn4539
func Fn4539(m *base.Module, l0 int64) int32
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p5.Fn4544
func Fn4544(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4547 github.com/goccy/linuxwasm2go/p4.Fn4547
func Fn4547(m *base.Module, l0 int64)
//go:linkname Fn4557 github.com/goccy/linuxwasm2go/p4.Fn4557
func Fn4557(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn4560 github.com/goccy/linuxwasm2go/p4.Fn4560
func Fn4560(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4566 github.com/goccy/linuxwasm2go/p0.Fn4566
func Fn4566(m *base.Module, l0 int64)
//go:linkname Fn4611 github.com/goccy/linuxwasm2go/p5.Fn4611
func Fn4611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4618 github.com/goccy/linuxwasm2go/p3.Fn4618
func Fn4618(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4622 github.com/goccy/linuxwasm2go/p5.Fn4622
func Fn4622(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn4642 github.com/goccy/linuxwasm2go/p3.Fn4642
func Fn4642(m *base.Module, l0 int64) int32
//go:linkname Fn4663 github.com/goccy/linuxwasm2go/p5.Fn4663
func Fn4663(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4668 github.com/goccy/linuxwasm2go/p5.Fn4668
func Fn4668(m *base.Module, l0 int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p1.Fn4677
func Fn4677(m *base.Module, l0 int64) int32
//go:linkname Fn4688 github.com/goccy/linuxwasm2go/p1.Fn4688
func Fn4688(m *base.Module, l0 int64) int32
//go:linkname Fn4704 github.com/goccy/linuxwasm2go/p2.Fn4704
func Fn4704(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4705 github.com/goccy/linuxwasm2go/p3.Fn4705
func Fn4705(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p5.Fn4709
func Fn4709(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4723 github.com/goccy/linuxwasm2go/p4.Fn4723
func Fn4723(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p5.Fn4730
func Fn4730(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4738 github.com/goccy/linuxwasm2go/p4.Fn4738
func Fn4738(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4743 github.com/goccy/linuxwasm2go/p4.Fn4743
func Fn4743(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4745 github.com/goccy/linuxwasm2go/p5.Fn4745
func Fn4745(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn4747 github.com/goccy/linuxwasm2go/p3.Fn4747
func Fn4747(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p0.Fn4748
func Fn4748(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4783 github.com/goccy/linuxwasm2go/p4.Fn4783
func Fn4783(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn4817 github.com/goccy/linuxwasm2go/p0.Fn4817
func Fn4817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int64
//go:linkname Fn4829 github.com/goccy/linuxwasm2go/p5.Fn4829
func Fn4829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4835 github.com/goccy/linuxwasm2go/p5.Fn4835
func Fn4835(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4836 github.com/goccy/linuxwasm2go/p4.Fn4836
func Fn4836(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p0.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4848 github.com/goccy/linuxwasm2go/p2.Fn4848
func Fn4848(m *base.Module, l0 int64) int32
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p0.Fn4854
func Fn4854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4858 github.com/goccy/linuxwasm2go/p0.Fn4858
func Fn4858(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4871 github.com/goccy/linuxwasm2go/p3.Fn4871
func Fn4871(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p3.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4888 github.com/goccy/linuxwasm2go/p5.Fn4888
func Fn4888(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4891 github.com/goccy/linuxwasm2go/p2.Fn4891
func Fn4891(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn4897 github.com/goccy/linuxwasm2go/p4.Fn4897
func Fn4897(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p3.Fn4922
func Fn4922(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p4.Fn4931
func Fn4931(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn4947 github.com/goccy/linuxwasm2go/p3.Fn4947
func Fn4947(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn4949 github.com/goccy/linuxwasm2go/p3.Fn4949
func Fn4949(m *base.Module, l0 int64)
//go:linkname Fn4951 github.com/goccy/linuxwasm2go/p1.Fn4951
func Fn4951(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4996 github.com/goccy/linuxwasm2go/p4.Fn4996
func Fn4996(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4999 github.com/goccy/linuxwasm2go/p4.Fn4999
func Fn4999(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5000 github.com/goccy/linuxwasm2go/p2.Fn5000
func Fn5000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5022 github.com/goccy/linuxwasm2go/p4.Fn5022
func Fn5022(m *base.Module, l0 int64) int32
//go:linkname Fn5026 github.com/goccy/linuxwasm2go/p3.Fn5026
func Fn5026(m *base.Module, l0 int64)
//go:linkname Fn5032 github.com/goccy/linuxwasm2go/p2.Fn5032
func Fn5032(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5063 github.com/goccy/linuxwasm2go/p4.Fn5063
func Fn5063(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p5.Fn5066
func Fn5066(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5069 github.com/goccy/linuxwasm2go/p5.Fn5069
func Fn5069(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5077 github.com/goccy/linuxwasm2go/p2.Fn5077
func Fn5077(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5089 github.com/goccy/linuxwasm2go/p4.Fn5089
func Fn5089(m *base.Module, l0 int64)
//go:linkname Fn5133 github.com/goccy/linuxwasm2go/p4.Fn5133
func Fn5133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5138 github.com/goccy/linuxwasm2go/p4.Fn5138
func Fn5138(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5142 github.com/goccy/linuxwasm2go/p5.Fn5142
func Fn5142(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5148 github.com/goccy/linuxwasm2go/p0.Fn5148
func Fn5148(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5170 github.com/goccy/linuxwasm2go/p5.Fn5170
func Fn5170(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5171 github.com/goccy/linuxwasm2go/p5.Fn5171
func Fn5171(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5176 github.com/goccy/linuxwasm2go/p1.Fn5176
func Fn5176(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5185 github.com/goccy/linuxwasm2go/p3.Fn5185
func Fn5185(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5186 github.com/goccy/linuxwasm2go/p4.Fn5186
func Fn5186(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5197 github.com/goccy/linuxwasm2go/p5.Fn5197
func Fn5197(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5198 github.com/goccy/linuxwasm2go/p2.Fn5198
func Fn5198(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5200 github.com/goccy/linuxwasm2go/p4.Fn5200
func Fn5200(m *base.Module, l0 int64) int32
//go:linkname Fn5201 github.com/goccy/linuxwasm2go/p4.Fn5201
func Fn5201(m *base.Module, l0 int64)
//go:linkname Fn5206 github.com/goccy/linuxwasm2go/p3.Fn5206
func Fn5206(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p4.Fn5207
func Fn5207(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p5.Fn5208
func Fn5208(m *base.Module, l0 int64)
//go:linkname Fn5211 github.com/goccy/linuxwasm2go/p4.Fn5211
func Fn5211(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5216 github.com/goccy/linuxwasm2go/p5.Fn5216
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5218 github.com/goccy/linuxwasm2go/p1.Fn5218
func Fn5218(m *base.Module, l0 int64)
//go:linkname Fn5226 github.com/goccy/linuxwasm2go/p4.Fn5226
func Fn5226(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5233 github.com/goccy/linuxwasm2go/p5.Fn5233
func Fn5233(m *base.Module, l0 int64) int32
//go:linkname Fn5241 github.com/goccy/linuxwasm2go/p4.Fn5241
func Fn5241(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5244 github.com/goccy/linuxwasm2go/p4.Fn5244
func Fn5244(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5259 github.com/goccy/linuxwasm2go/p3.Fn5259
func Fn5259(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5264 github.com/goccy/linuxwasm2go/p4.Fn5264
func Fn5264(m *base.Module, l0 int64)
//go:linkname Fn5274 github.com/goccy/linuxwasm2go/p4.Fn5274
func Fn5274(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5280 github.com/goccy/linuxwasm2go/p4.Fn5280
func Fn5280(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5296 github.com/goccy/linuxwasm2go/p2.Fn5296
func Fn5296(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5357 github.com/goccy/linuxwasm2go/p4.Fn5357
func Fn5357(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5358 github.com/goccy/linuxwasm2go/p4.Fn5358
func Fn5358(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5364 github.com/goccy/linuxwasm2go/p3.Fn5364
func Fn5364(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5372 github.com/goccy/linuxwasm2go/p5.Fn5372
func Fn5372(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5404 github.com/goccy/linuxwasm2go/p4.Fn5404
func Fn5404(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p4.Fn5412
func Fn5412(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5415 github.com/goccy/linuxwasm2go/p3.Fn5415
func Fn5415(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p2.Fn5416
func Fn5416(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5463 github.com/goccy/linuxwasm2go/p2.Fn5463
func Fn5463(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn5482 github.com/goccy/linuxwasm2go/p3.Fn5482
func Fn5482(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p4.Fn5491
func Fn5491(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5551 github.com/goccy/linuxwasm2go/p5.Fn5551
func Fn5551(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5555 github.com/goccy/linuxwasm2go/p4.Fn5555
func Fn5555(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5574 github.com/goccy/linuxwasm2go/p4.Fn5574
func Fn5574(m *base.Module, l0 int64) int32
//go:linkname Fn5578 github.com/goccy/linuxwasm2go/p4.Fn5578
func Fn5578(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5598 github.com/goccy/linuxwasm2go/p4.Fn5598
func Fn5598(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5605 github.com/goccy/linuxwasm2go/p4.Fn5605
func Fn5605(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5606 github.com/goccy/linuxwasm2go/p2.Fn5606
func Fn5606(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5648 github.com/goccy/linuxwasm2go/p5.Fn5648
func Fn5648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5649 github.com/goccy/linuxwasm2go/p5.Fn5649
func Fn5649(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn5656 github.com/goccy/linuxwasm2go/p5.Fn5656
func Fn5656(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5696 github.com/goccy/linuxwasm2go/p3.Fn5696
func Fn5696(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5702 github.com/goccy/linuxwasm2go/p5.Fn5702
func Fn5702(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5726 github.com/goccy/linuxwasm2go/p3.Fn5726
func Fn5726(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5727 github.com/goccy/linuxwasm2go/p4.Fn5727
func Fn5727(m *base.Module, l0 int64)
//go:linkname Fn5734 github.com/goccy/linuxwasm2go/p4.Fn5734
func Fn5734(m *base.Module, l0 int64) int32
//go:linkname Fn5740 github.com/goccy/linuxwasm2go/p2.Fn5740
func Fn5740(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p1.Fn5742
func Fn5742(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5756 github.com/goccy/linuxwasm2go/p5.Fn5756
func Fn5756(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5766 github.com/goccy/linuxwasm2go/p4.Fn5766
func Fn5766(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5771 github.com/goccy/linuxwasm2go/p3.Fn5771
func Fn5771(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p4.Fn5788
func Fn5788(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn5794 github.com/goccy/linuxwasm2go/p4.Fn5794
func Fn5794(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn5796 github.com/goccy/linuxwasm2go/p3.Fn5796
func Fn5796(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn5807 github.com/goccy/linuxwasm2go/p4.Fn5807
func Fn5807(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5810 github.com/goccy/linuxwasm2go/p5.Fn5810
func Fn5810(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p5.Fn5811
func Fn5811(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5819 github.com/goccy/linuxwasm2go/p4.Fn5819
func Fn5819(m *base.Module, l0 int64)
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p5.Fn5821
func Fn5821(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5834 github.com/goccy/linuxwasm2go/p5.Fn5834
func Fn5834(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5842 github.com/goccy/linuxwasm2go/p5.Fn5842
func Fn5842(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5853 github.com/goccy/linuxwasm2go/p5.Fn5853
func Fn5853(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5856 github.com/goccy/linuxwasm2go/p4.Fn5856
func Fn5856(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64)
//go:linkname Fn5912 github.com/goccy/linuxwasm2go/p5.Fn5912
func Fn5912(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5922 github.com/goccy/linuxwasm2go/p2.Fn5922
func Fn5922(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn5929 github.com/goccy/linuxwasm2go/p3.Fn5929
func Fn5929(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5931 github.com/goccy/linuxwasm2go/p3.Fn5931
func Fn5931(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5948 github.com/goccy/linuxwasm2go/p5.Fn5948
func Fn5948(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5960 github.com/goccy/linuxwasm2go/p5.Fn5960
func Fn5960(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn5965 github.com/goccy/linuxwasm2go/p3.Fn5965
func Fn5965(m *base.Module, l0 int64) int32
//go:linkname Fn5990 github.com/goccy/linuxwasm2go/p5.Fn5990
func Fn5990(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6014 github.com/goccy/linuxwasm2go/p5.Fn6014
func Fn6014(m *base.Module, l0 int64)
//go:linkname Fn6018 github.com/goccy/linuxwasm2go/p5.Fn6018
func Fn6018(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6029 github.com/goccy/linuxwasm2go/p4.Fn6029
func Fn6029(m *base.Module, l0 int64)
//go:linkname Fn6037 github.com/goccy/linuxwasm2go/p5.Fn6037
func Fn6037(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6072 github.com/goccy/linuxwasm2go/p5.Fn6072
func Fn6072(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6083 github.com/goccy/linuxwasm2go/p4.Fn6083
func Fn6083(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn6087 github.com/goccy/linuxwasm2go/p4.Fn6087
func Fn6087(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6088 github.com/goccy/linuxwasm2go/p5.Fn6088
func Fn6088(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn6090 github.com/goccy/linuxwasm2go/p4.Fn6090
func Fn6090(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6101 github.com/goccy/linuxwasm2go/p3.Fn6101
func Fn6101(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn6127 github.com/goccy/linuxwasm2go/p1.Fn6127
func Fn6127(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6142 github.com/goccy/linuxwasm2go/p4.Fn6142
func Fn6142(m *base.Module, l0 int64)
//go:linkname Fn6176 github.com/goccy/linuxwasm2go/p4.Fn6176
func Fn6176(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6182 github.com/goccy/linuxwasm2go/p4.Fn6182
func Fn6182(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn6196 github.com/goccy/linuxwasm2go/p5.Fn6196
func Fn6196(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6198 github.com/goccy/linuxwasm2go/p4.Fn6198
func Fn6198(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6218 github.com/goccy/linuxwasm2go/p4.Fn6218
func Fn6218(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6241 github.com/goccy/linuxwasm2go/p3.Fn6241
func Fn6241(m *base.Module, l0 int64) int64
//go:linkname Fn6243 github.com/goccy/linuxwasm2go/p4.Fn6243
func Fn6243(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn6272 github.com/goccy/linuxwasm2go/p2.Fn6272
func Fn6272(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6293 github.com/goccy/linuxwasm2go/p4.Fn6293
func Fn6293(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6304 github.com/goccy/linuxwasm2go/p3.Fn6304
func Fn6304(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6330 github.com/goccy/linuxwasm2go/p2.Fn6330
func Fn6330(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6348 github.com/goccy/linuxwasm2go/p5.Fn6348
func Fn6348(m *base.Module, l0 int64)
//go:linkname Fn6351 github.com/goccy/linuxwasm2go/p3.Fn6351
func Fn6351(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6358 github.com/goccy/linuxwasm2go/p0.Fn6358
func Fn6358(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6359 github.com/goccy/linuxwasm2go/p0.Fn6359
func Fn6359(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6362 github.com/goccy/linuxwasm2go/p0.Fn6362
func Fn6362(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6367 github.com/goccy/linuxwasm2go/p4.Fn6367
func Fn6367(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6400 github.com/goccy/linuxwasm2go/p0.Fn6400
func Fn6400(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6401 github.com/goccy/linuxwasm2go/p0.Fn6401
func Fn6401(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn6403 github.com/goccy/linuxwasm2go/p2.Fn6403
func Fn6403(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn6407 github.com/goccy/linuxwasm2go/p0.Fn6407
func Fn6407(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6409 github.com/goccy/linuxwasm2go/p0.Fn6409
func Fn6409(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6443 github.com/goccy/linuxwasm2go/p3.Fn6443
func Fn6443(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6469 github.com/goccy/linuxwasm2go/p0.Fn6469
func Fn6469(m *base.Module, l0 int64)
//go:linkname Fn6475 github.com/goccy/linuxwasm2go/p4.Fn6475
func Fn6475(m *base.Module, l0 int64) int32
//go:linkname Fn6485 github.com/goccy/linuxwasm2go/p3.Fn6485
func Fn6485(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6497 github.com/goccy/linuxwasm2go/p3.Fn6497
func Fn6497(m *base.Module) int64
//go:linkname Fn6511 github.com/goccy/linuxwasm2go/p3.Fn6511
func Fn6511(m *base.Module, l0 int64) int32
//go:linkname Fn6512 github.com/goccy/linuxwasm2go/p5.Fn6512
func Fn6512(m *base.Module, l0 int64)
//go:linkname Fn6542 github.com/goccy/linuxwasm2go/p5.Fn6542
func Fn6542(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6560 github.com/goccy/linuxwasm2go/p4.Fn6560
func Fn6560(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn6561 github.com/goccy/linuxwasm2go/p5.Fn6561
func Fn6561(m *base.Module, l0 int64)
//go:linkname Fn6595 github.com/goccy/linuxwasm2go/p3.Fn6595
func Fn6595(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6597 github.com/goccy/linuxwasm2go/p5.Fn6597
func Fn6597(m *base.Module, l0 int64)
//go:linkname Fn6598 github.com/goccy/linuxwasm2go/p0.Fn6598
func Fn6598(m *base.Module, l0 int64)
//go:linkname Fn6599 github.com/goccy/linuxwasm2go/p0.Fn6599
func Fn6599(m *base.Module, l0 int64)
//go:linkname Fn6604 github.com/goccy/linuxwasm2go/p5.Fn6604
func Fn6604(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6605 github.com/goccy/linuxwasm2go/p5.Fn6605
func Fn6605(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6613 github.com/goccy/linuxwasm2go/p0.Fn6613
func Fn6613(m *base.Module, l0 int64)
//go:linkname Fn6616 github.com/goccy/linuxwasm2go/p5.Fn6616
func Fn6616(m *base.Module, l0 int64)
//go:linkname Fn6619 github.com/goccy/linuxwasm2go/p5.Fn6619
func Fn6619(m *base.Module, l0 int64)
//go:linkname Fn6620 github.com/goccy/linuxwasm2go/p4.Fn6620
func Fn6620(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn6634 github.com/goccy/linuxwasm2go/p4.Fn6634
func Fn6634(m *base.Module, l0 int64) int32
//go:linkname Fn6658 github.com/goccy/linuxwasm2go/p4.Fn6658
func Fn6658(m *base.Module, l0 int64)
//go:linkname Fn6659 github.com/goccy/linuxwasm2go/p5.Fn6659
func Fn6659(m *base.Module, l0 int64)
//go:linkname Fn6660 github.com/goccy/linuxwasm2go/p0.Fn6660
func Fn6660(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p0.Fn6663
func Fn6663(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn6665 github.com/goccy/linuxwasm2go/p0.Fn6665
func Fn6665(m *base.Module, l0 int64)
//go:linkname Fn6745 github.com/goccy/linuxwasm2go/p2.Fn6745
func Fn6745(m *base.Module, l0 int64) int32
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p2.Fn6760
func Fn6760(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6764 github.com/goccy/linuxwasm2go/p5.Fn6764
func Fn6764(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6772 github.com/goccy/linuxwasm2go/p4.Fn6772
func Fn6772(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6775 github.com/goccy/linuxwasm2go/p0.Fn6775
func Fn6775(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6781 github.com/goccy/linuxwasm2go/p0.Fn6781
func Fn6781(m *base.Module, l0 int64)
//go:linkname Fn6783 github.com/goccy/linuxwasm2go/p0.Fn6783
func Fn6783(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6784 github.com/goccy/linuxwasm2go/p0.Fn6784
func Fn6784(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6790 github.com/goccy/linuxwasm2go/p0.Fn6790
func Fn6790(m *base.Module, l0 int64) int32
//go:linkname Fn6804 github.com/goccy/linuxwasm2go/p5.Fn6804
func Fn6804(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6805 github.com/goccy/linuxwasm2go/p3.Fn6805
func Fn6805(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6833 github.com/goccy/linuxwasm2go/p0.Fn6833
func Fn6833(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6837 github.com/goccy/linuxwasm2go/p5.Fn6837
func Fn6837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn6853 github.com/goccy/linuxwasm2go/p0.Fn6853
func Fn6853(m *base.Module, l0 int64)
//go:linkname Fn6854 github.com/goccy/linuxwasm2go/p0.Fn6854
func Fn6854(m *base.Module, l0 int64)
//go:linkname Fn6855 github.com/goccy/linuxwasm2go/p0.Fn6855
func Fn6855(m *base.Module, l0 int64) int32
//go:linkname Fn6906 github.com/goccy/linuxwasm2go/p1.Fn6906
func Fn6906(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6980 github.com/goccy/linuxwasm2go/p4.Fn6980
func Fn6980(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p3.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn7022 github.com/goccy/linuxwasm2go/p3.Fn7022
func Fn7022(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7024 github.com/goccy/linuxwasm2go/p3.Fn7024
func Fn7024(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7027 github.com/goccy/linuxwasm2go/p3.Fn7027
func Fn7027(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7033 github.com/goccy/linuxwasm2go/p5.Fn7033
func Fn7033(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7035 github.com/goccy/linuxwasm2go/p0.Fn7035
func Fn7035(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7042 github.com/goccy/linuxwasm2go/p5.Fn7042
func Fn7042(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7052 github.com/goccy/linuxwasm2go/p5.Fn7052
func Fn7052(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7059 github.com/goccy/linuxwasm2go/p0.Fn7059
func Fn7059(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7061 github.com/goccy/linuxwasm2go/p0.Fn7061
func Fn7061(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7067 github.com/goccy/linuxwasm2go/p0.Fn7067
func Fn7067(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7071 github.com/goccy/linuxwasm2go/p5.Fn7071
func Fn7071(m *base.Module, l0 int64)
//go:linkname Fn7072 github.com/goccy/linuxwasm2go/p4.Fn7072
func Fn7072(m *base.Module, l0 int64) int64
//go:linkname Fn7075 github.com/goccy/linuxwasm2go/p3.Fn7075
func Fn7075(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7080 github.com/goccy/linuxwasm2go/p5.Fn7080
func Fn7080(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7081 github.com/goccy/linuxwasm2go/p0.Fn7081
func Fn7081(m *base.Module, l0 int64)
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
//go:linkname Fn7101 github.com/goccy/linuxwasm2go/p4.Fn7101
func Fn7101(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7102 github.com/goccy/linuxwasm2go/p4.Fn7102
func Fn7102(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7104 github.com/goccy/linuxwasm2go/p4.Fn7104
func Fn7104(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int32
//go:linkname Fn7116 github.com/goccy/linuxwasm2go/p0.Fn7116
func Fn7116(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7127 github.com/goccy/linuxwasm2go/p5.Fn7127
func Fn7127(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7133 github.com/goccy/linuxwasm2go/p5.Fn7133
func Fn7133(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7138 github.com/goccy/linuxwasm2go/p2.Fn7138
func Fn7138(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7140 github.com/goccy/linuxwasm2go/p3.Fn7140
func Fn7140(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7147 github.com/goccy/linuxwasm2go/p4.Fn7147
func Fn7147(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7150 github.com/goccy/linuxwasm2go/p4.Fn7150
func Fn7150(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7202 github.com/goccy/linuxwasm2go/p2.Fn7202
func Fn7202(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7212 github.com/goccy/linuxwasm2go/p0.Fn7212
func Fn7212(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7213 github.com/goccy/linuxwasm2go/p0.Fn7213
func Fn7213(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7218 github.com/goccy/linuxwasm2go/p5.Fn7218
func Fn7218(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7219 github.com/goccy/linuxwasm2go/p5.Fn7219
func Fn7219(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7228 github.com/goccy/linuxwasm2go/p4.Fn7228
func Fn7228(m *base.Module, l0 int64)
//go:linkname Fn7238 github.com/goccy/linuxwasm2go/p5.Fn7238
func Fn7238(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7239 github.com/goccy/linuxwasm2go/p3.Fn7239
func Fn7239(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7281 github.com/goccy/linuxwasm2go/p5.Fn7281
func Fn7281(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn7305 github.com/goccy/linuxwasm2go/p4.Fn7305
func Fn7305(m *base.Module, l0 int64) int32
//go:linkname Fn7315 github.com/goccy/linuxwasm2go/p4.Fn7315
func Fn7315(m *base.Module, l0 int64)
//go:linkname Fn7338 github.com/goccy/linuxwasm2go/p0.Fn7338
func Fn7338(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7342 github.com/goccy/linuxwasm2go/p0.Fn7342
func Fn7342(m *base.Module, l0 int64)
//go:linkname Fn7346 github.com/goccy/linuxwasm2go/p4.Fn7346
func Fn7346(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7348 github.com/goccy/linuxwasm2go/p5.Fn7348
func Fn7348(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7379 github.com/goccy/linuxwasm2go/p3.Fn7379
func Fn7379(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7387 github.com/goccy/linuxwasm2go/p4.Fn7387
func Fn7387(m *base.Module, l0 int64) int64
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p3.Fn7392
func Fn7392(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn7420 github.com/goccy/linuxwasm2go/p4.Fn7420
func Fn7420(m *base.Module, l0 int64) int64
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p0.Fn7427
func Fn7427(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p5.Fn7432
func Fn7432(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7450 github.com/goccy/linuxwasm2go/p4.Fn7450
func Fn7450(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p4.Fn7451
func Fn7451(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p0.Fn7455
func Fn7455(m *base.Module, l0 int64)
//go:linkname Fn7457 github.com/goccy/linuxwasm2go/p0.Fn7457
func Fn7457(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p0.Fn7458
func Fn7458(m *base.Module, l0 int64)
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p0.Fn7459
func Fn7459(m *base.Module, l0 int64)
//go:linkname Fn7493 github.com/goccy/linuxwasm2go/p5.Fn7493
func Fn7493(m *base.Module, l0 int32, l1 int32)
//go:linkname Fn7549 github.com/goccy/linuxwasm2go/p5.Fn7549
func Fn7549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7557 github.com/goccy/linuxwasm2go/p5.Fn7557
func Fn7557(m *base.Module, l0 int64)
//go:linkname Fn7561 github.com/goccy/linuxwasm2go/p4.Fn7561
func Fn7561(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7607 github.com/goccy/linuxwasm2go/p3.Fn7607
func Fn7607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7608 github.com/goccy/linuxwasm2go/p4.Fn7608
func Fn7608(m *base.Module, l0 int64)
//go:linkname Fn7610 github.com/goccy/linuxwasm2go/p5.Fn7610
func Fn7610(m *base.Module, l0 int64) int64
//go:linkname Fn7642 github.com/goccy/linuxwasm2go/p5.Fn7642
func Fn7642(m *base.Module)
//go:linkname Fn7644 github.com/goccy/linuxwasm2go/p0.Fn7644
func Fn7644(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7645 github.com/goccy/linuxwasm2go/p0.Fn7645
func Fn7645(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7647 github.com/goccy/linuxwasm2go/p5.Fn7647
func Fn7647(m *base.Module) int32
//go:linkname Fn7648 github.com/goccy/linuxwasm2go/p0.Fn7648
func Fn7648(m *base.Module) int32
//go:linkname Fn7650 github.com/goccy/linuxwasm2go/p0.Fn7650
func Fn7650(m *base.Module, l0 int32) int32
//go:linkname Fn7653 github.com/goccy/linuxwasm2go/p5.Fn7653
func Fn7653(m *base.Module, l0 int64)
//go:linkname Fn7655 github.com/goccy/linuxwasm2go/p4.Fn7655
func Fn7655(m *base.Module, l0 int64)
//go:linkname Fn7673 github.com/goccy/linuxwasm2go/p5.Fn7673
func Fn7673(m *base.Module, l0 int64) int32
//go:linkname Fn7683 github.com/goccy/linuxwasm2go/p5.Fn7683
func Fn7683(m *base.Module, l0 int64) int64
//go:linkname Fn7684 github.com/goccy/linuxwasm2go/p3.Fn7684
func Fn7684(m *base.Module, l0 int64)
//go:linkname Fn7687 github.com/goccy/linuxwasm2go/p5.Fn7687
func Fn7687(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7688 github.com/goccy/linuxwasm2go/p4.Fn7688
func Fn7688(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7694 github.com/goccy/linuxwasm2go/p5.Fn7694
func Fn7694(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7695 github.com/goccy/linuxwasm2go/p2.Fn7695
func Fn7695(m *base.Module, l0 int64) int32
//go:linkname Fn7696 github.com/goccy/linuxwasm2go/p2.Fn7696
func Fn7696(m *base.Module, l0 int64) int32
//go:linkname Fn7713 github.com/goccy/linuxwasm2go/p4.Fn7713
func Fn7713(m *base.Module, l0 int64)
//go:linkname Fn7732 github.com/goccy/linuxwasm2go/p4.Fn7732
func Fn7732(m *base.Module, l0 int64)
//go:linkname Fn7762 github.com/goccy/linuxwasm2go/p5.Fn7762
func Fn7762(m *base.Module, l0 int32) int64
//go:linkname Fn7768 github.com/goccy/linuxwasm2go/p5.Fn7768
func Fn7768(m *base.Module, l0 int64)
//go:linkname Fn7785 github.com/goccy/linuxwasm2go/p1.Fn7785
func Fn7785(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7791 github.com/goccy/linuxwasm2go/p4.Fn7791
func Fn7791(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7808 github.com/goccy/linuxwasm2go/p4.Fn7808
func Fn7808(m *base.Module, l0 int64)
//go:linkname Fn7820 github.com/goccy/linuxwasm2go/p4.Fn7820
func Fn7820(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7824 github.com/goccy/linuxwasm2go/p2.Fn7824
func Fn7824(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7839 github.com/goccy/linuxwasm2go/p5.Fn7839
func Fn7839(m *base.Module, l0 int64)
//go:linkname Fn7841 github.com/goccy/linuxwasm2go/p5.Fn7841
func Fn7841(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7848 github.com/goccy/linuxwasm2go/p4.Fn7848
func Fn7848(m *base.Module, l0 int64) int64
//go:linkname Fn7849 github.com/goccy/linuxwasm2go/p5.Fn7849
func Fn7849(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn7859 github.com/goccy/linuxwasm2go/p5.Fn7859
func Fn7859(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7882 github.com/goccy/linuxwasm2go/p5.Fn7882
func Fn7882(m *base.Module, l0 int64)
//go:linkname Fn7887 github.com/goccy/linuxwasm2go/p5.Fn7887
func Fn7887(m *base.Module, l0 int64)
//go:linkname Fn7890 github.com/goccy/linuxwasm2go/p4.Fn7890
func Fn7890(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7891 github.com/goccy/linuxwasm2go/p3.Fn7891
func Fn7891(m *base.Module, l0 int64)
//go:linkname Fn7895 github.com/goccy/linuxwasm2go/p4.Fn7895
func Fn7895(m *base.Module, l0 int64)
//go:linkname Fn7911 github.com/goccy/linuxwasm2go/p3.Fn7911
func Fn7911(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7916 github.com/goccy/linuxwasm2go/p4.Fn7916
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn7918 github.com/goccy/linuxwasm2go/p4.Fn7918
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn7942 github.com/goccy/linuxwasm2go/p5.Fn7942
func Fn7942(m *base.Module, l0 int64)
//go:linkname Fn7951 github.com/goccy/linuxwasm2go/p3.Fn7951
func Fn7951(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7955 github.com/goccy/linuxwasm2go/p5.Fn7955
func Fn7955(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32
//go:linkname Fn7975 github.com/goccy/linuxwasm2go/p5.Fn7975
func Fn7975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p4.Fn8004
func Fn8004(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8047 github.com/goccy/linuxwasm2go/p5.Fn8047
func Fn8047(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8051 github.com/goccy/linuxwasm2go/p5.Fn8051
func Fn8051(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8056 github.com/goccy/linuxwasm2go/p5.Fn8056
func Fn8056(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8058 github.com/goccy/linuxwasm2go/p5.Fn8058
func Fn8058(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8076 github.com/goccy/linuxwasm2go/p4.Fn8076
func Fn8076(m *base.Module, l0 int64)
//go:linkname Fn8091 github.com/goccy/linuxwasm2go/p2.Fn8091
func Fn8091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn8097 github.com/goccy/linuxwasm2go/p1.Fn8097
func Fn8097(m *base.Module, l0 int64)
//go:linkname Fn8134 github.com/goccy/linuxwasm2go/p4.Fn8134
func Fn8134(m *base.Module, l0 int64) int32
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p3.Fn8211
func Fn8211(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8281 github.com/goccy/linuxwasm2go/p5.Fn8281
func Fn8281(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p1.Fn8290
func Fn8290(m *base.Module, l0 int64) int32
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p2.Fn8293
func Fn8293(m *base.Module, l0 int64)
//go:linkname Fn8331 github.com/goccy/linuxwasm2go/p5.Fn8331
func Fn8331(m *base.Module)
//go:linkname Fn8333 github.com/goccy/linuxwasm2go/p5.Fn8333
func Fn8333(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn8370 github.com/goccy/linuxwasm2go/p5.Fn8370
func Fn8370(m *base.Module, l0 int64)
//go:linkname Fn8372 github.com/goccy/linuxwasm2go/p4.Fn8372
func Fn8372(m *base.Module, l0 int64) int32
//go:linkname Fn8379 github.com/goccy/linuxwasm2go/p5.Fn8379
func Fn8379(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8398 github.com/goccy/linuxwasm2go/p1.Fn8398
func Fn8398(m *base.Module, l0 int64) int32
//go:linkname Fn8399 github.com/goccy/linuxwasm2go/p1.Fn8399
func Fn8399(m *base.Module, l0 int64)
//go:linkname Fn8402 github.com/goccy/linuxwasm2go/p1.Fn8402
func Fn8402(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8406 github.com/goccy/linuxwasm2go/p3.Fn8406
func Fn8406(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8410 github.com/goccy/linuxwasm2go/p5.Fn8410
func Fn8410(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8411 github.com/goccy/linuxwasm2go/p2.Fn8411
func Fn8411(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8412 github.com/goccy/linuxwasm2go/p2.Fn8412
func Fn8412(m *base.Module, l0 int64)
//go:linkname Fn8423 github.com/goccy/linuxwasm2go/p3.Fn8423
func Fn8423(m *base.Module, l0 int64) int32
//go:linkname Fn8426 github.com/goccy/linuxwasm2go/p5.Fn8426
func Fn8426(m *base.Module, l0 int64) int32
//go:linkname Fn8435 github.com/goccy/linuxwasm2go/p5.Fn8435
func Fn8435(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8436 github.com/goccy/linuxwasm2go/p5.Fn8436
func Fn8436(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8466 github.com/goccy/linuxwasm2go/p4.Fn8466
func Fn8466(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8473 github.com/goccy/linuxwasm2go/p5.Fn8473
func Fn8473(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8475 github.com/goccy/linuxwasm2go/p4.Fn8475
func Fn8475(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8555 github.com/goccy/linuxwasm2go/p3.Fn8555
func Fn8555(m *base.Module)
//go:linkname Fn8567 github.com/goccy/linuxwasm2go/p4.Fn8567
func Fn8567(m *base.Module, l0 int32) int32
//go:linkname Fn8574 github.com/goccy/linuxwasm2go/p5.Fn8574
func Fn8574(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8575 github.com/goccy/linuxwasm2go/p3.Fn8575
func Fn8575(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8608 github.com/goccy/linuxwasm2go/p5.Fn8608
func Fn8608(m *base.Module, l0 int64)
//go:linkname Fn8622 github.com/goccy/linuxwasm2go/p5.Fn8622
func Fn8622(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8626 github.com/goccy/linuxwasm2go/p5.Fn8626
func Fn8626(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8628 github.com/goccy/linuxwasm2go/p5.Fn8628
func Fn8628(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8643 github.com/goccy/linuxwasm2go/p5.Fn8643
func Fn8643(m *base.Module, l0 int64)
//go:linkname Fn8648 github.com/goccy/linuxwasm2go/p4.Fn8648
func Fn8648(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn8649 github.com/goccy/linuxwasm2go/p5.Fn8649
func Fn8649(m *base.Module, l0 int64) int32
//go:linkname Fn8651 github.com/goccy/linuxwasm2go/p4.Fn8651
func Fn8651(m *base.Module, l0 int64)
//go:linkname Fn8671 github.com/goccy/linuxwasm2go/p5.Fn8671
func Fn8671(m *base.Module, l0 int64) int64
//go:linkname Fn8688 github.com/goccy/linuxwasm2go/p4.Fn8688
func Fn8688(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8754 github.com/goccy/linuxwasm2go/p2.Fn8754
func Fn8754(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn8756 github.com/goccy/linuxwasm2go/p1.Fn8756
func Fn8756(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn8759 github.com/goccy/linuxwasm2go/p3.Fn8759
func Fn8759(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8807 github.com/goccy/linuxwasm2go/p5.Fn8807
func Fn8807(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn8819 github.com/goccy/linuxwasm2go/p4.Fn8819
func Fn8819(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn8854 github.com/goccy/linuxwasm2go/p5.Fn8854
func Fn8854(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn8862 github.com/goccy/linuxwasm2go/p5.Fn8862
func Fn8862(m *base.Module, l0 int64)
//go:linkname Fn8863 github.com/goccy/linuxwasm2go/p3.Fn8863
func Fn8863(m *base.Module, l0 int64)
//go:linkname Fn8879 github.com/goccy/linuxwasm2go/p3.Fn8879
func Fn8879(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8889 github.com/goccy/linuxwasm2go/p5.Fn8889
func Fn8889(m *base.Module, l0 int64)
//go:linkname Fn8892 github.com/goccy/linuxwasm2go/p4.Fn8892
func Fn8892(m *base.Module, l0 int64)
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p5.Fn8896
func Fn8896(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8903 github.com/goccy/linuxwasm2go/p5.Fn8903
func Fn8903(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn8907 github.com/goccy/linuxwasm2go/p3.Fn8907
func Fn8907(m *base.Module, l0 int64) int32
//go:linkname Fn8911 github.com/goccy/linuxwasm2go/p5.Fn8911
func Fn8911(m *base.Module, l0 int64)
//go:linkname Fn8914 github.com/goccy/linuxwasm2go/p1.Fn8914
func Fn8914(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p5.Fn8919
func Fn8919(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn8925 github.com/goccy/linuxwasm2go/p5.Fn8925
func Fn8925(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p5.Fn8926
func Fn8926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn8941 github.com/goccy/linuxwasm2go/p2.Fn8941
func Fn8941(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8948 github.com/goccy/linuxwasm2go/p5.Fn8948
func Fn8948(m *base.Module, l0 int64) int32
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p5.Fn9055
func Fn9055(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9069 github.com/goccy/linuxwasm2go/p4.Fn9069
func Fn9069(m *base.Module, l0 int64) int32
//go:linkname Fn9077 github.com/goccy/linuxwasm2go/p2.Fn9077
func Fn9077(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn9114 github.com/goccy/linuxwasm2go/p5.Fn9114
func Fn9114(m *base.Module, l0 int64)
//go:linkname Fn9119 github.com/goccy/linuxwasm2go/p3.Fn9119
func Fn9119(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9153 github.com/goccy/linuxwasm2go/p5.Fn9153
func Fn9153(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9180 github.com/goccy/linuxwasm2go/p5.Fn9180
func Fn9180(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn9198 github.com/goccy/linuxwasm2go/p5.Fn9198
func Fn9198(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9210 github.com/goccy/linuxwasm2go/p3.Fn9210
func Fn9210(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9244 github.com/goccy/linuxwasm2go/p3.Fn9244
func Fn9244(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9250 github.com/goccy/linuxwasm2go/p5.Fn9250
func Fn9250(m *base.Module, l0 int64) int32
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p5.Fn9253
func Fn9253(m *base.Module, l0 int64)
//go:linkname Fn9267 github.com/goccy/linuxwasm2go/p4.Fn9267
func Fn9267(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9268 github.com/goccy/linuxwasm2go/p5.Fn9268
func Fn9268(m *base.Module, l0 int64)
//go:linkname Fn9286 github.com/goccy/linuxwasm2go/p4.Fn9286
func Fn9286(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9330 github.com/goccy/linuxwasm2go/p4.Fn9330
func Fn9330(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn9370 github.com/goccy/linuxwasm2go/p4.Fn9370
func Fn9370(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9373 github.com/goccy/linuxwasm2go/p3.Fn9373
func Fn9373(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9500 github.com/goccy/linuxwasm2go/p4.Fn9500
func Fn9500(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9536 github.com/goccy/linuxwasm2go/p5.Fn9536
func Fn9536(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9547 github.com/goccy/linuxwasm2go/p4.Fn9547
func Fn9547(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9549 github.com/goccy/linuxwasm2go/p2.Fn9549
func Fn9549(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn9553 github.com/goccy/linuxwasm2go/p5.Fn9553
func Fn9553(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9555 github.com/goccy/linuxwasm2go/p4.Fn9555
func Fn9555(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9562 github.com/goccy/linuxwasm2go/p1.Fn9562
func Fn9562(m *base.Module, l0 int32) int64
//go:linkname Fn9564 github.com/goccy/linuxwasm2go/p3.Fn9564
func Fn9564(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p4.Fn9565
func Fn9565(m *base.Module, l0 int64)
//go:linkname Fn9569 github.com/goccy/linuxwasm2go/p5.Fn9569
func Fn9569(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p2.Fn9570
func Fn9570(m *base.Module, l0 int64) int32
//go:linkname Fn9571 github.com/goccy/linuxwasm2go/p4.Fn9571
func Fn9571(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9574 github.com/goccy/linuxwasm2go/p5.Fn9574
func Fn9574(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9663 github.com/goccy/linuxwasm2go/p5.Fn9663
func Fn9663(m *base.Module, l0 int32)
//go:linkname Fn9678 github.com/goccy/linuxwasm2go/p5.Fn9678
func Fn9678(m *base.Module, l0 int64)
//go:linkname Fn9694 github.com/goccy/linuxwasm2go/p5.Fn9694
func Fn9694(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9722 github.com/goccy/linuxwasm2go/p5.Fn9722
func Fn9722(m *base.Module, l0 int64)
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p3.Fn9738
func Fn9738(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9742 github.com/goccy/linuxwasm2go/p4.Fn9742
func Fn9742(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn9745 github.com/goccy/linuxwasm2go/p4.Fn9745
func Fn9745(m *base.Module, l0 int64)
//go:linkname Fn9748 github.com/goccy/linuxwasm2go/p2.Fn9748
func Fn9748(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9763 github.com/goccy/linuxwasm2go/p4.Fn9763
func Fn9763(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9768 github.com/goccy/linuxwasm2go/p4.Fn9768
func Fn9768(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9804 github.com/goccy/linuxwasm2go/p4.Fn9804
func Fn9804(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9807 github.com/goccy/linuxwasm2go/p3.Fn9807
func Fn9807(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9810 github.com/goccy/linuxwasm2go/p5.Fn9810
func Fn9810(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9826 github.com/goccy/linuxwasm2go/p4.Fn9826
func Fn9826(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn9828 github.com/goccy/linuxwasm2go/p3.Fn9828
func Fn9828(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn9879 github.com/goccy/linuxwasm2go/p2.Fn9879
func Fn9879(m *base.Module, l0 int64) int32
//go:linkname Fn9884 github.com/goccy/linuxwasm2go/p4.Fn9884
func Fn9884(m *base.Module, l0 int64) int32
//go:linkname Fn9910 github.com/goccy/linuxwasm2go/p0.Fn9910
func Fn9910(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn9919 github.com/goccy/linuxwasm2go/p0.Fn9919
func Fn9919(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn9926 github.com/goccy/linuxwasm2go/p5.Fn9926
func Fn9926(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9937 github.com/goccy/linuxwasm2go/p4.Fn9937
func Fn9937(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn9941 github.com/goccy/linuxwasm2go/p5.Fn9941
func Fn9941(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn9943 github.com/goccy/linuxwasm2go/p4.Fn9943
func Fn9943(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn9972 github.com/goccy/linuxwasm2go/p5.Fn9972
func Fn9972(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9974 github.com/goccy/linuxwasm2go/p4.Fn9974
func Fn9974(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9975 github.com/goccy/linuxwasm2go/p4.Fn9975
func Fn9975(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p0.Fn9978
func Fn9978(m *base.Module, l0 int64)
//go:linkname Fn9982 github.com/goccy/linuxwasm2go/p5.Fn9982
func Fn9982(m *base.Module, l0 int64)
//go:linkname Fn9984 github.com/goccy/linuxwasm2go/p1.Fn9984
func Fn9984(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn9987 github.com/goccy/linuxwasm2go/p2.Fn9987
func Fn9987(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9990 github.com/goccy/linuxwasm2go/p5.Fn9990
func Fn9990(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn9991 github.com/goccy/linuxwasm2go/p0.Fn9991
func Fn9991(m *base.Module, l0 int64)
//go:linkname Fn9992 github.com/goccy/linuxwasm2go/p0.Fn9992
func Fn9992(m *base.Module, l0 int64)
//go:linkname Fn9993 github.com/goccy/linuxwasm2go/p0.Fn9993
func Fn9993(m *base.Module, l0 int64)
//go:linkname Fn9995 github.com/goccy/linuxwasm2go/p5.Fn9995
func Fn9995(m *base.Module, l0 int64)
//go:linkname Fn9998 github.com/goccy/linuxwasm2go/p4.Fn9998
func Fn9998(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10006 github.com/goccy/linuxwasm2go/p4.Fn10006
func Fn10006(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10025 github.com/goccy/linuxwasm2go/p4.Fn10025
func Fn10025(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10039 github.com/goccy/linuxwasm2go/p3.Fn10039
func Fn10039(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10055 github.com/goccy/linuxwasm2go/p5.Fn10055
func Fn10055(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10056 github.com/goccy/linuxwasm2go/p0.Fn10056
func Fn10056(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10061 github.com/goccy/linuxwasm2go/p0.Fn10061
func Fn10061(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10062 github.com/goccy/linuxwasm2go/p0.Fn10062
func Fn10062(m *base.Module, l0 int64)
//go:linkname Fn10063 github.com/goccy/linuxwasm2go/p0.Fn10063
func Fn10063(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10064 github.com/goccy/linuxwasm2go/p0.Fn10064
func Fn10064(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10067 github.com/goccy/linuxwasm2go/p0.Fn10067
func Fn10067(m *base.Module, l0 int64)
//go:linkname Fn10069 github.com/goccy/linuxwasm2go/p0.Fn10069
func Fn10069(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10071 github.com/goccy/linuxwasm2go/p0.Fn10071
func Fn10071(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10076 github.com/goccy/linuxwasm2go/p5.Fn10076
func Fn10076(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10078 github.com/goccy/linuxwasm2go/p0.Fn10078
func Fn10078(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10081 github.com/goccy/linuxwasm2go/p4.Fn10081
func Fn10081(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10083 github.com/goccy/linuxwasm2go/p0.Fn10083
func Fn10083(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10084 github.com/goccy/linuxwasm2go/p0.Fn10084
func Fn10084(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10085 github.com/goccy/linuxwasm2go/p0.Fn10085
func Fn10085(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10086 github.com/goccy/linuxwasm2go/p0.Fn10086
func Fn10086(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10091 github.com/goccy/linuxwasm2go/p0.Fn10091
func Fn10091(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10094 github.com/goccy/linuxwasm2go/p0.Fn10094
func Fn10094(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10097 github.com/goccy/linuxwasm2go/p0.Fn10097
func Fn10097(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10098 github.com/goccy/linuxwasm2go/p4.Fn10098
func Fn10098(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn10105 github.com/goccy/linuxwasm2go/p4.Fn10105
func Fn10105(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10128 github.com/goccy/linuxwasm2go/p0.Fn10128
func Fn10128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10136 github.com/goccy/linuxwasm2go/p0.Fn10136
func Fn10136(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10137 github.com/goccy/linuxwasm2go/p4.Fn10137
func Fn10137(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10140 github.com/goccy/linuxwasm2go/p2.Fn10140
func Fn10140(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10141 github.com/goccy/linuxwasm2go/p0.Fn10141
func Fn10141(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10142 github.com/goccy/linuxwasm2go/p5.Fn10142
func Fn10142(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10144 github.com/goccy/linuxwasm2go/p5.Fn10144
func Fn10144(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn10145 github.com/goccy/linuxwasm2go/p5.Fn10145
func Fn10145(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn10148 github.com/goccy/linuxwasm2go/p4.Fn10148
func Fn10148(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10152 github.com/goccy/linuxwasm2go/p4.Fn10152
func Fn10152(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10155 github.com/goccy/linuxwasm2go/p5.Fn10155
func Fn10155(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10160 github.com/goccy/linuxwasm2go/p5.Fn10160
func Fn10160(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10178 github.com/goccy/linuxwasm2go/p5.Fn10178
func Fn10178(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10179 github.com/goccy/linuxwasm2go/p5.Fn10179
func Fn10179(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p0.Fn10181
func Fn10181(m *base.Module, l0 int64)
//go:linkname Fn10186 github.com/goccy/linuxwasm2go/p5.Fn10186
func Fn10186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10200 github.com/goccy/linuxwasm2go/p0.Fn10200
func Fn10200(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10201 github.com/goccy/linuxwasm2go/p5.Fn10201
func Fn10201(m *base.Module, l0 int64) int32
//go:linkname Fn10219 github.com/goccy/linuxwasm2go/p5.Fn10219
func Fn10219(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10236 github.com/goccy/linuxwasm2go/p5.Fn10236
func Fn10236(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10240 github.com/goccy/linuxwasm2go/p5.Fn10240
func Fn10240(m *base.Module, l0 int64)
//go:linkname Fn10246 github.com/goccy/linuxwasm2go/p2.Fn10246
func Fn10246(m *base.Module, l0 int64) int32
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p5.Fn10248
func Fn10248(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10256 github.com/goccy/linuxwasm2go/p5.Fn10256
func Fn10256(m *base.Module, l0 int64) int32
//go:linkname Fn10276 github.com/goccy/linuxwasm2go/p0.Fn10276
func Fn10276(m *base.Module, l0 int64) int32
//go:linkname Fn10281 github.com/goccy/linuxwasm2go/p2.Fn10281
func Fn10281(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p4.Fn10282
func Fn10282(m *base.Module, l0 int64)
//go:linkname Fn10289 github.com/goccy/linuxwasm2go/p4.Fn10289
func Fn10289(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn10291 github.com/goccy/linuxwasm2go/p5.Fn10291
func Fn10291(m *base.Module, l0 int32)
//go:linkname Fn10295 github.com/goccy/linuxwasm2go/p4.Fn10295
func Fn10295(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10299 github.com/goccy/linuxwasm2go/p3.Fn10299
func Fn10299(m *base.Module, l0 int64)
//go:linkname Fn10300 github.com/goccy/linuxwasm2go/p4.Fn10300
func Fn10300(m *base.Module, l0 int64)
//go:linkname Fn10310 github.com/goccy/linuxwasm2go/p5.Fn10310
func Fn10310(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10311 github.com/goccy/linuxwasm2go/p4.Fn10311
func Fn10311(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10312 github.com/goccy/linuxwasm2go/p5.Fn10312
func Fn10312(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10314 github.com/goccy/linuxwasm2go/p3.Fn10314
func Fn10314(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10316 github.com/goccy/linuxwasm2go/p4.Fn10316
func Fn10316(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p5.Fn10318
func Fn10318(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10321 github.com/goccy/linuxwasm2go/p5.Fn10321
func Fn10321(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10326 github.com/goccy/linuxwasm2go/p5.Fn10326
func Fn10326(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10327 github.com/goccy/linuxwasm2go/p5.Fn10327
func Fn10327(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10331 github.com/goccy/linuxwasm2go/p2.Fn10331
func Fn10331(m *base.Module, l0 int64) int32
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p2.Fn10335
func Fn10335(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p3.Fn10337
func Fn10337(m *base.Module)
//go:linkname Fn10338 github.com/goccy/linuxwasm2go/p4.Fn10338
func Fn10338(m *base.Module, l0 int64)
//go:linkname Fn10339 github.com/goccy/linuxwasm2go/p3.Fn10339
func Fn10339(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10342 github.com/goccy/linuxwasm2go/p3.Fn10342
func Fn10342(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn10349 github.com/goccy/linuxwasm2go/p4.Fn10349
func Fn10349(m *base.Module, l0 int64)
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p4.Fn10357
func Fn10357(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10372 github.com/goccy/linuxwasm2go/p5.Fn10372
func Fn10372(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn10373 github.com/goccy/linuxwasm2go/p5.Fn10373
func Fn10373(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10386 github.com/goccy/linuxwasm2go/p3.Fn10386
func Fn10386(m *base.Module, l0 int64)
//go:linkname Fn10392 github.com/goccy/linuxwasm2go/p5.Fn10392
func Fn10392(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10394 github.com/goccy/linuxwasm2go/p0.Fn10394
func Fn10394(m *base.Module, l0 int64)
//go:linkname Fn10396 github.com/goccy/linuxwasm2go/p5.Fn10396
func Fn10396(m *base.Module, l0 int64)
//go:linkname Fn10407 github.com/goccy/linuxwasm2go/p4.Fn10407
func Fn10407(m *base.Module, l0 int64)
//go:linkname Fn10409 github.com/goccy/linuxwasm2go/p4.Fn10409
func Fn10409(m *base.Module, l0 int64)
//go:linkname Fn10410 github.com/goccy/linuxwasm2go/p3.Fn10410
func Fn10410(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10412 github.com/goccy/linuxwasm2go/p5.Fn10412
func Fn10412(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10414 github.com/goccy/linuxwasm2go/p2.Fn10414
func Fn10414(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10421 github.com/goccy/linuxwasm2go/p3.Fn10421
func Fn10421(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p2.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p3.Fn10442
func Fn10442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10447 github.com/goccy/linuxwasm2go/p4.Fn10447
func Fn10447(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10466 github.com/goccy/linuxwasm2go/p4.Fn10466
func Fn10466(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10469 github.com/goccy/linuxwasm2go/p5.Fn10469
func Fn10469(m *base.Module, l0 int64)
//go:linkname Fn10481 github.com/goccy/linuxwasm2go/p4.Fn10481
func Fn10481(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10482 github.com/goccy/linuxwasm2go/p1.Fn10482
func Fn10482(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p3.Fn10509
func Fn10509(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10528 github.com/goccy/linuxwasm2go/p0.Fn10528
func Fn10528(m *base.Module) int32
//go:linkname Fn10532 github.com/goccy/linuxwasm2go/p5.Fn10532
func Fn10532(m *base.Module, l0 int64)
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p4.Fn10534
func Fn10534(m *base.Module, l0 int32)
//go:linkname Fn10535 github.com/goccy/linuxwasm2go/p4.Fn10535
func Fn10535(m *base.Module, l0 int64)
//go:linkname Fn10538 github.com/goccy/linuxwasm2go/p0.Fn10538
func Fn10538(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10549 github.com/goccy/linuxwasm2go/p2.Fn10549
func Fn10549(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10592 github.com/goccy/linuxwasm2go/p4.Fn10592
func Fn10592(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10595 github.com/goccy/linuxwasm2go/p5.Fn10595
func Fn10595(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10626 github.com/goccy/linuxwasm2go/p5.Fn10626
func Fn10626(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10627 github.com/goccy/linuxwasm2go/p5.Fn10627
func Fn10627(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10628 github.com/goccy/linuxwasm2go/p3.Fn10628
func Fn10628(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10643 github.com/goccy/linuxwasm2go/p3.Fn10643
func Fn10643(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn10681 github.com/goccy/linuxwasm2go/p2.Fn10681
func Fn10681(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10759 github.com/goccy/linuxwasm2go/p0.Fn10759
func Fn10759(m *base.Module, l0 int64)
//go:linkname Fn10760 github.com/goccy/linuxwasm2go/p4.Fn10760
func Fn10760(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn10771 github.com/goccy/linuxwasm2go/p5.Fn10771
func Fn10771(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10774 github.com/goccy/linuxwasm2go/p5.Fn10774
func Fn10774(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10788 github.com/goccy/linuxwasm2go/p5.Fn10788
func Fn10788(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10792 github.com/goccy/linuxwasm2go/p5.Fn10792
func Fn10792(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10800 github.com/goccy/linuxwasm2go/p5.Fn10800
func Fn10800(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10830 github.com/goccy/linuxwasm2go/p5.Fn10830
func Fn10830(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10941 github.com/goccy/linuxwasm2go/p4.Fn10941
func Fn10941(m *base.Module, l0 int64) int64
//go:linkname Fn10942 github.com/goccy/linuxwasm2go/p0.Fn10942
func Fn10942(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10943 github.com/goccy/linuxwasm2go/p0.Fn10943
func Fn10943(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10945 github.com/goccy/linuxwasm2go/p5.Fn10945
func Fn10945(m *base.Module, l0 int64)
//go:linkname Fn10946 github.com/goccy/linuxwasm2go/p3.Fn10946
func Fn10946(m *base.Module, l0 int64) int32
//go:linkname Fn10952 github.com/goccy/linuxwasm2go/p5.Fn10952
func Fn10952(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p3.Fn10976
func Fn10976(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int32
//go:linkname Fn10989 github.com/goccy/linuxwasm2go/p5.Fn10989
func Fn10989(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11022 github.com/goccy/linuxwasm2go/p5.Fn11022
func Fn11022(m *base.Module, l0 int64)
//go:linkname Fn11025 github.com/goccy/linuxwasm2go/p3.Fn11025
func Fn11025(m *base.Module, l0 int64)
//go:linkname Fn11026 github.com/goccy/linuxwasm2go/p3.Fn11026
func Fn11026(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11050 github.com/goccy/linuxwasm2go/p0.Fn11050
func Fn11050(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11052 github.com/goccy/linuxwasm2go/p0.Fn11052
func Fn11052(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11055 github.com/goccy/linuxwasm2go/p0.Fn11055
func Fn11055(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11057 github.com/goccy/linuxwasm2go/p3.Fn11057
func Fn11057(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn11059 github.com/goccy/linuxwasm2go/p5.Fn11059
func Fn11059(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11060 github.com/goccy/linuxwasm2go/p4.Fn11060
func Fn11060(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11063 github.com/goccy/linuxwasm2go/p4.Fn11063
func Fn11063(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11065 github.com/goccy/linuxwasm2go/p0.Fn11065
func Fn11065(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11066 github.com/goccy/linuxwasm2go/p4.Fn11066
func Fn11066(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11070 github.com/goccy/linuxwasm2go/p4.Fn11070
func Fn11070(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn11098 github.com/goccy/linuxwasm2go/p2.Fn11098
func Fn11098(m *base.Module, l0 int64) int32
//go:linkname Fn11101 github.com/goccy/linuxwasm2go/p4.Fn11101
func Fn11101(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11102 github.com/goccy/linuxwasm2go/p0.Fn11102
func Fn11102(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11129 github.com/goccy/linuxwasm2go/p5.Fn11129
func Fn11129(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11135 github.com/goccy/linuxwasm2go/p5.Fn11135
func Fn11135(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11144 github.com/goccy/linuxwasm2go/p4.Fn11144
func Fn11144(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11146 github.com/goccy/linuxwasm2go/p5.Fn11146
func Fn11146(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11151 github.com/goccy/linuxwasm2go/p5.Fn11151
func Fn11151(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11154 github.com/goccy/linuxwasm2go/p3.Fn11154
func Fn11154(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11155 github.com/goccy/linuxwasm2go/p0.Fn11155
func Fn11155(m *base.Module, l0 int64)
//go:linkname Fn11166 github.com/goccy/linuxwasm2go/p5.Fn11166
func Fn11166(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn11186 github.com/goccy/linuxwasm2go/p5.Fn11186
func Fn11186(m *base.Module, l0 int64) int32
//go:linkname Fn11189 github.com/goccy/linuxwasm2go/p4.Fn11189
func Fn11189(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11195 github.com/goccy/linuxwasm2go/p1.Fn11195
func Fn11195(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p5.Fn11202
func Fn11202(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11205 github.com/goccy/linuxwasm2go/p4.Fn11205
func Fn11205(m *base.Module, l0 int32) int32
//go:linkname Fn11219 github.com/goccy/linuxwasm2go/p5.Fn11219
func Fn11219(m *base.Module, l0 int64)
//go:linkname Fn11222 github.com/goccy/linuxwasm2go/p4.Fn11222
func Fn11222(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11238 github.com/goccy/linuxwasm2go/p5.Fn11238
func Fn11238(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11239 github.com/goccy/linuxwasm2go/p5.Fn11239
func Fn11239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11279 github.com/goccy/linuxwasm2go/p4.Fn11279
func Fn11279(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11290 github.com/goccy/linuxwasm2go/p2.Fn11290
func Fn11290(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11293 github.com/goccy/linuxwasm2go/p4.Fn11293
func Fn11293(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11298 github.com/goccy/linuxwasm2go/p4.Fn11298
func Fn11298(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11313 github.com/goccy/linuxwasm2go/p3.Fn11313
func Fn11313(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11325 github.com/goccy/linuxwasm2go/p5.Fn11325
func Fn11325(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11330 github.com/goccy/linuxwasm2go/p4.Fn11330
func Fn11330(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11332 github.com/goccy/linuxwasm2go/p5.Fn11332
func Fn11332(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11335 github.com/goccy/linuxwasm2go/p4.Fn11335
func Fn11335(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11336 github.com/goccy/linuxwasm2go/p5.Fn11336
func Fn11336(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11342 github.com/goccy/linuxwasm2go/p5.Fn11342
func Fn11342(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11343 github.com/goccy/linuxwasm2go/p5.Fn11343
func Fn11343(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11347 github.com/goccy/linuxwasm2go/p5.Fn11347
func Fn11347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11354 github.com/goccy/linuxwasm2go/p4.Fn11354
func Fn11354(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int32) int32
//go:linkname Fn11369 github.com/goccy/linuxwasm2go/p4.Fn11369
func Fn11369(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11376 github.com/goccy/linuxwasm2go/p2.Fn11376
func Fn11376(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn11386 github.com/goccy/linuxwasm2go/p5.Fn11386
func Fn11386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11399 github.com/goccy/linuxwasm2go/p4.Fn11399
func Fn11399(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn11409 github.com/goccy/linuxwasm2go/p3.Fn11409
func Fn11409(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64) int32
//go:linkname Fn11422 github.com/goccy/linuxwasm2go/p4.Fn11422
func Fn11422(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p4.Fn11453
func Fn11453(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64) int32
//go:linkname Fn11464 github.com/goccy/linuxwasm2go/p3.Fn11464
func Fn11464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p4.Fn11469
func Fn11469(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11490 github.com/goccy/linuxwasm2go/p4.Fn11490
func Fn11490(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p4.Fn11673
func Fn11673(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn11675 github.com/goccy/linuxwasm2go/p4.Fn11675
func Fn11675(m *base.Module, l0 int64) int64
//go:linkname Fn11714 github.com/goccy/linuxwasm2go/p3.Fn11714
func Fn11714(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11779 github.com/goccy/linuxwasm2go/p3.Fn11779
func Fn11779(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11785 github.com/goccy/linuxwasm2go/p3.Fn11785
func Fn11785(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11793 github.com/goccy/linuxwasm2go/p2.Fn11793
func Fn11793(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn11831 github.com/goccy/linuxwasm2go/p5.Fn11831
func Fn11831(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11835 github.com/goccy/linuxwasm2go/p3.Fn11835
func Fn11835(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11837 github.com/goccy/linuxwasm2go/p2.Fn11837
func Fn11837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11839 github.com/goccy/linuxwasm2go/p4.Fn11839
func Fn11839(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p1.Fn11840
func Fn11840(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11853 github.com/goccy/linuxwasm2go/p3.Fn11853
func Fn11853(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11858 github.com/goccy/linuxwasm2go/p5.Fn11858
func Fn11858(m *base.Module, l0 int64)
//go:linkname Fn11865 github.com/goccy/linuxwasm2go/p5.Fn11865
func Fn11865(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11871 github.com/goccy/linuxwasm2go/p2.Fn11871
func Fn11871(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11874 github.com/goccy/linuxwasm2go/p5.Fn11874
func Fn11874(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11875 github.com/goccy/linuxwasm2go/p2.Fn11875
func Fn11875(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32
//go:linkname Fn11876 github.com/goccy/linuxwasm2go/p2.Fn11876
func Fn11876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn11883 github.com/goccy/linuxwasm2go/p5.Fn11883
func Fn11883(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11887 github.com/goccy/linuxwasm2go/p4.Fn11887
func Fn11887(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11888 github.com/goccy/linuxwasm2go/p1.Fn11888
func Fn11888(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11890 github.com/goccy/linuxwasm2go/p5.Fn11890
func Fn11890(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn11891 github.com/goccy/linuxwasm2go/p2.Fn11891
func Fn11891(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn11902 github.com/goccy/linuxwasm2go/p4.Fn11902
func Fn11902(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int64
//go:linkname Fn11903 github.com/goccy/linuxwasm2go/p5.Fn11903
func Fn11903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64
//go:linkname Fn11904 github.com/goccy/linuxwasm2go/p5.Fn11904
func Fn11904(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn11907 github.com/goccy/linuxwasm2go/p5.Fn11907
func Fn11907(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p3.Fn11912
func Fn11912(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11932 github.com/goccy/linuxwasm2go/p5.Fn11932
func Fn11932(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11935 github.com/goccy/linuxwasm2go/p5.Fn11935
func Fn11935(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11951 github.com/goccy/linuxwasm2go/p4.Fn11951
func Fn11951(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11956 github.com/goccy/linuxwasm2go/p5.Fn11956
func Fn11956(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11957 github.com/goccy/linuxwasm2go/p1.Fn11957
func Fn11957(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p4.Fn11974
func Fn11974(m *base.Module, l0 int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p1.Fn11976
func Fn11976(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11978 github.com/goccy/linuxwasm2go/p2.Fn11978
func Fn11978(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11979 github.com/goccy/linuxwasm2go/p1.Fn11979
func Fn11979(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p5.Fn11985
func Fn11985(m *base.Module, l0 int64)
//go:linkname Fn11993 github.com/goccy/linuxwasm2go/p5.Fn11993
func Fn11993(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12000 github.com/goccy/linuxwasm2go/p3.Fn12000
func Fn12000(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p4.Fn12001
func Fn12001(m *base.Module, l0 int64)
//go:linkname Fn12015 github.com/goccy/linuxwasm2go/p5.Fn12015
func Fn12015(m *base.Module, l0 int64)
//go:linkname Fn12038 github.com/goccy/linuxwasm2go/p4.Fn12038
func Fn12038(m *base.Module, l0 int64) int32
//go:linkname Fn12050 github.com/goccy/linuxwasm2go/p5.Fn12050
func Fn12050(m *base.Module, l0 int64)
//go:linkname Fn12052 github.com/goccy/linuxwasm2go/p5.Fn12052
func Fn12052(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12053 github.com/goccy/linuxwasm2go/p3.Fn12053
func Fn12053(m *base.Module, l0 int64)
//go:linkname Fn12054 github.com/goccy/linuxwasm2go/p5.Fn12054
func Fn12054(m *base.Module, l0 int64) int32
//go:linkname Fn12055 github.com/goccy/linuxwasm2go/p1.Fn12055
func Fn12055(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12060 github.com/goccy/linuxwasm2go/p3.Fn12060
func Fn12060(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn12071 github.com/goccy/linuxwasm2go/p2.Fn12071
func Fn12071(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p2.Fn12074
func Fn12074(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p4.Fn12079
func Fn12079(m *base.Module, l0 int64)
//go:linkname Fn12092 github.com/goccy/linuxwasm2go/p3.Fn12092
func Fn12092(m *base.Module, l0 int64)
//go:linkname Fn12105 github.com/goccy/linuxwasm2go/p4.Fn12105
func Fn12105(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32)
//go:linkname Fn12174 github.com/goccy/linuxwasm2go/p4.Fn12174
func Fn12174(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12203 github.com/goccy/linuxwasm2go/p4.Fn12203
func Fn12203(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn12207 github.com/goccy/linuxwasm2go/p3.Fn12207
func Fn12207(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12212 github.com/goccy/linuxwasm2go/p5.Fn12212
func Fn12212(m *base.Module, l0 int64) int32
//go:linkname Fn12222 github.com/goccy/linuxwasm2go/p4.Fn12222
func Fn12222(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12257 github.com/goccy/linuxwasm2go/p2.Fn12257
func Fn12257(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12260 github.com/goccy/linuxwasm2go/p5.Fn12260
func Fn12260(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn12276 github.com/goccy/linuxwasm2go/p2.Fn12276
func Fn12276(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12279 github.com/goccy/linuxwasm2go/p4.Fn12279
func Fn12279(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12281 github.com/goccy/linuxwasm2go/p3.Fn12281
func Fn12281(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12292 github.com/goccy/linuxwasm2go/p4.Fn12292
func Fn12292(m *base.Module, l0 int64) int64
//go:linkname Fn12302 github.com/goccy/linuxwasm2go/p4.Fn12302
func Fn12302(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn12306 github.com/goccy/linuxwasm2go/p5.Fn12306
func Fn12306(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn12309 github.com/goccy/linuxwasm2go/p5.Fn12309
func Fn12309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32
//go:linkname Fn12316 github.com/goccy/linuxwasm2go/p4.Fn12316
func Fn12316(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12329 github.com/goccy/linuxwasm2go/p4.Fn12329
func Fn12329(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12337 github.com/goccy/linuxwasm2go/p4.Fn12337
func Fn12337(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12340 github.com/goccy/linuxwasm2go/p4.Fn12340
func Fn12340(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12351 github.com/goccy/linuxwasm2go/p3.Fn12351
func Fn12351(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12352 github.com/goccy/linuxwasm2go/p4.Fn12352
func Fn12352(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12355 github.com/goccy/linuxwasm2go/p5.Fn12355
func Fn12355(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12372 github.com/goccy/linuxwasm2go/p4.Fn12372
func Fn12372(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12374 github.com/goccy/linuxwasm2go/p4.Fn12374
func Fn12374(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12375 github.com/goccy/linuxwasm2go/p4.Fn12375
func Fn12375(m *base.Module, l0 int64)
//go:linkname Fn12379 github.com/goccy/linuxwasm2go/p4.Fn12379
func Fn12379(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p4.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12387 github.com/goccy/linuxwasm2go/p3.Fn12387
func Fn12387(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn12390 github.com/goccy/linuxwasm2go/p5.Fn12390
func Fn12390(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12394 github.com/goccy/linuxwasm2go/p4.Fn12394
func Fn12394(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12415 github.com/goccy/linuxwasm2go/p5.Fn12415
func Fn12415(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p4.Fn12421
func Fn12421(m *base.Module, l0 int64) int32
//go:linkname Fn12423 github.com/goccy/linuxwasm2go/p3.Fn12423
func Fn12423(m *base.Module, l0 int64)
//go:linkname Fn12424 github.com/goccy/linuxwasm2go/p2.Fn12424
func Fn12424(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12434 github.com/goccy/linuxwasm2go/p3.Fn12434
func Fn12434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn12447 github.com/goccy/linuxwasm2go/p5.Fn12447
func Fn12447(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12451 github.com/goccy/linuxwasm2go/p1.Fn12451
func Fn12451(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12458 github.com/goccy/linuxwasm2go/p3.Fn12458
func Fn12458(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12459 github.com/goccy/linuxwasm2go/p3.Fn12459
func Fn12459(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12463 github.com/goccy/linuxwasm2go/p3.Fn12463
func Fn12463(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12516 github.com/goccy/linuxwasm2go/p3.Fn12516
func Fn12516(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12518 github.com/goccy/linuxwasm2go/p2.Fn12518
func Fn12518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12519 github.com/goccy/linuxwasm2go/p2.Fn12519
func Fn12519(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p4.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12522 github.com/goccy/linuxwasm2go/p4.Fn12522
func Fn12522(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn12568 github.com/goccy/linuxwasm2go/p4.Fn12568
func Fn12568(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12579 github.com/goccy/linuxwasm2go/p5.Fn12579
func Fn12579(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn12582 github.com/goccy/linuxwasm2go/p4.Fn12582
func Fn12582(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12603 github.com/goccy/linuxwasm2go/p3.Fn12603
func Fn12603(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12605 github.com/goccy/linuxwasm2go/p2.Fn12605
func Fn12605(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12609 github.com/goccy/linuxwasm2go/p4.Fn12609
func Fn12609(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn12614 github.com/goccy/linuxwasm2go/p4.Fn12614
func Fn12614(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12638 github.com/goccy/linuxwasm2go/p2.Fn12638
func Fn12638(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12650 github.com/goccy/linuxwasm2go/p5.Fn12650
func Fn12650(m *base.Module, l0 int64)
//go:linkname Fn12662 github.com/goccy/linuxwasm2go/p3.Fn12662
func Fn12662(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn12670 github.com/goccy/linuxwasm2go/p4.Fn12670
func Fn12670(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12671 github.com/goccy/linuxwasm2go/p3.Fn12671
func Fn12671(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12672 github.com/goccy/linuxwasm2go/p3.Fn12672
func Fn12672(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12696 github.com/goccy/linuxwasm2go/p4.Fn12696
func Fn12696(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn12751 github.com/goccy/linuxwasm2go/p5.Fn12751
func Fn12751(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12753 github.com/goccy/linuxwasm2go/p5.Fn12753
func Fn12753(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12754 github.com/goccy/linuxwasm2go/p4.Fn12754
func Fn12754(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12756 github.com/goccy/linuxwasm2go/p4.Fn12756
func Fn12756(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn12759 github.com/goccy/linuxwasm2go/p5.Fn12759
func Fn12759(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12761 github.com/goccy/linuxwasm2go/p4.Fn12761
func Fn12761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12778 github.com/goccy/linuxwasm2go/p3.Fn12778
func Fn12778(m *base.Module, l0 int64)
//go:linkname Fn12783 github.com/goccy/linuxwasm2go/p2.Fn12783
func Fn12783(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12792 github.com/goccy/linuxwasm2go/p5.Fn12792
func Fn12792(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12796 github.com/goccy/linuxwasm2go/p4.Fn12796
func Fn12796(m *base.Module, l0 int64)
//go:linkname Fn12800 github.com/goccy/linuxwasm2go/p4.Fn12800
func Fn12800(m *base.Module, l0 int64)
//go:linkname Fn12802 github.com/goccy/linuxwasm2go/p5.Fn12802
func Fn12802(m *base.Module, l0 int64)
//go:linkname Fn12808 github.com/goccy/linuxwasm2go/p4.Fn12808
func Fn12808(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12813 github.com/goccy/linuxwasm2go/p4.Fn12813
func Fn12813(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12814 github.com/goccy/linuxwasm2go/p5.Fn12814
func Fn12814(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12828 github.com/goccy/linuxwasm2go/p4.Fn12828
func Fn12828(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn12829 github.com/goccy/linuxwasm2go/p3.Fn12829
func Fn12829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12833 github.com/goccy/linuxwasm2go/p3.Fn12833
func Fn12833(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12834 github.com/goccy/linuxwasm2go/p3.Fn12834
func Fn12834(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn12837 github.com/goccy/linuxwasm2go/p3.Fn12837
func Fn12837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12897 github.com/goccy/linuxwasm2go/p5.Fn12897
func Fn12897(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn12942 github.com/goccy/linuxwasm2go/p3.Fn12942
func Fn12942(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12967 github.com/goccy/linuxwasm2go/p4.Fn12967
func Fn12967(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn13012 github.com/goccy/linuxwasm2go/p5.Fn13012
func Fn13012(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13034 github.com/goccy/linuxwasm2go/p5.Fn13034
func Fn13034(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13035 github.com/goccy/linuxwasm2go/p2.Fn13035
func Fn13035(m *base.Module, l0 int64)
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p3.Fn13038
func Fn13038(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13046 github.com/goccy/linuxwasm2go/p2.Fn13046
func Fn13046(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13174 github.com/goccy/linuxwasm2go/p5.Fn13174
func Fn13174(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13232 github.com/goccy/linuxwasm2go/p2.Fn13232
func Fn13232(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32)
//go:linkname Fn13259 github.com/goccy/linuxwasm2go/p4.Fn13259
func Fn13259(m *base.Module, l0 int64) int32
//go:linkname Fn13286 github.com/goccy/linuxwasm2go/p5.Fn13286
func Fn13286(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13342 github.com/goccy/linuxwasm2go/p3.Fn13342
func Fn13342(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn13362 github.com/goccy/linuxwasm2go/p4.Fn13362
func Fn13362(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn13481 github.com/goccy/linuxwasm2go/p5.Fn13481
func Fn13481(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13510 github.com/goccy/linuxwasm2go/p4.Fn13510
func Fn13510(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p4.Fn13512
func Fn13512(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13514 github.com/goccy/linuxwasm2go/p5.Fn13514
func Fn13514(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13518 github.com/goccy/linuxwasm2go/p4.Fn13518
func Fn13518(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p2.Fn13525
func Fn13525(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13527 github.com/goccy/linuxwasm2go/p3.Fn13527
func Fn13527(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13529 github.com/goccy/linuxwasm2go/p4.Fn13529
func Fn13529(m *base.Module, l0 int64)
//go:linkname Fn13545 github.com/goccy/linuxwasm2go/p1.Fn13545
func Fn13545(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13547 github.com/goccy/linuxwasm2go/p4.Fn13547
func Fn13547(m *base.Module, l0 int64)
//go:linkname Fn13565 github.com/goccy/linuxwasm2go/p3.Fn13565
func Fn13565(m *base.Module, l0 int64)
//go:linkname Fn13567 github.com/goccy/linuxwasm2go/p5.Fn13567
func Fn13567(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13573 github.com/goccy/linuxwasm2go/p4.Fn13573
func Fn13573(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13602 github.com/goccy/linuxwasm2go/p4.Fn13602
func Fn13602(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13609 github.com/goccy/linuxwasm2go/p4.Fn13609
func Fn13609(m *base.Module, l0 int64)
//go:linkname Fn13613 github.com/goccy/linuxwasm2go/p5.Fn13613
func Fn13613(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13615 github.com/goccy/linuxwasm2go/p4.Fn13615
func Fn13615(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13625 github.com/goccy/linuxwasm2go/p2.Fn13625
func Fn13625(m *base.Module, l0 int64)
//go:linkname Fn13643 github.com/goccy/linuxwasm2go/p5.Fn13643
func Fn13643(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn13669 github.com/goccy/linuxwasm2go/p4.Fn13669
func Fn13669(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn13673 github.com/goccy/linuxwasm2go/p4.Fn13673
func Fn13673(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn13678 github.com/goccy/linuxwasm2go/p5.Fn13678
func Fn13678(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn13691 github.com/goccy/linuxwasm2go/p2.Fn13691
func Fn13691(m *base.Module, l0 int64) int32
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p4.Fn13697
func Fn13697(m *base.Module, l0 int64) int32
//go:linkname Fn13698 github.com/goccy/linuxwasm2go/p5.Fn13698
func Fn13698(m *base.Module, l0 int64) int32
//go:linkname Fn13702 github.com/goccy/linuxwasm2go/p5.Fn13702
func Fn13702(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13703 github.com/goccy/linuxwasm2go/p5.Fn13703
func Fn13703(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13704 github.com/goccy/linuxwasm2go/p3.Fn13704
func Fn13704(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13710 github.com/goccy/linuxwasm2go/p5.Fn13710
func Fn13710(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13711 github.com/goccy/linuxwasm2go/p5.Fn13711
func Fn13711(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13714 github.com/goccy/linuxwasm2go/p4.Fn13714
func Fn13714(m *base.Module, l0 int64) int32
//go:linkname Fn13723 github.com/goccy/linuxwasm2go/p5.Fn13723
func Fn13723(m *base.Module, l0 int64) int32
//go:linkname Fn13733 github.com/goccy/linuxwasm2go/p5.Fn13733
func Fn13733(m *base.Module, l0 int64) int32
//go:linkname Fn13735 github.com/goccy/linuxwasm2go/p5.Fn13735
func Fn13735(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13738 github.com/goccy/linuxwasm2go/p5.Fn13738
func Fn13738(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn13743 github.com/goccy/linuxwasm2go/p1.Fn13743
func Fn13743(m *base.Module, l0 int64) int32
//go:linkname Fn13745 github.com/goccy/linuxwasm2go/p2.Fn13745
func Fn13745(m *base.Module, l0 int64) int32
//go:linkname Fn13746 github.com/goccy/linuxwasm2go/p4.Fn13746
func Fn13746(m *base.Module, l0 int64) int32
//go:linkname Fn13747 github.com/goccy/linuxwasm2go/p3.Fn13747
func Fn13747(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13752 github.com/goccy/linuxwasm2go/p5.Fn13752
func Fn13752(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn13754 github.com/goccy/linuxwasm2go/p3.Fn13754
func Fn13754(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13760 github.com/goccy/linuxwasm2go/p4.Fn13760
func Fn13760(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13778 github.com/goccy/linuxwasm2go/p5.Fn13778
func Fn13778(m *base.Module, l0 int64)
//go:linkname Fn13786 github.com/goccy/linuxwasm2go/p5.Fn13786
func Fn13786(m *base.Module, l0 int64)
//go:linkname Fn13791 github.com/goccy/linuxwasm2go/p5.Fn13791
func Fn13791(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13803 github.com/goccy/linuxwasm2go/p5.Fn13803
func Fn13803(m *base.Module, l0 int64)
//go:linkname Fn13840 github.com/goccy/linuxwasm2go/p4.Fn13840
func Fn13840(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn13841 github.com/goccy/linuxwasm2go/p5.Fn13841
func Fn13841(m *base.Module, l0 int64)
//go:linkname Fn13850 github.com/goccy/linuxwasm2go/p5.Fn13850
func Fn13850(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13862 github.com/goccy/linuxwasm2go/p2.Fn13862
func Fn13862(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn13866 github.com/goccy/linuxwasm2go/p5.Fn13866
func Fn13866(m *base.Module, l0 int64)
//go:linkname Fn13875 github.com/goccy/linuxwasm2go/p5.Fn13875
func Fn13875(m *base.Module, l0 int64)
//go:linkname Fn13891 github.com/goccy/linuxwasm2go/p5.Fn13891
func Fn13891(m *base.Module, l0 int64)
//go:linkname Fn13912 github.com/goccy/linuxwasm2go/p5.Fn13912
func Fn13912(m *base.Module, l0 int64)
//go:linkname Fn13914 github.com/goccy/linuxwasm2go/p4.Fn13914
func Fn13914(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13941 github.com/goccy/linuxwasm2go/p3.Fn13941
func Fn13941(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13986 github.com/goccy/linuxwasm2go/p0.Fn13986
func Fn13986(m *base.Module, l0 int64)
//go:linkname Fn13987 github.com/goccy/linuxwasm2go/p0.Fn13987
func Fn13987(m *base.Module, l0 int64)
//go:linkname Fn13989 github.com/goccy/linuxwasm2go/p3.Fn13989
func Fn13989(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn13992 github.com/goccy/linuxwasm2go/p0.Fn13992
func Fn13992(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13996 github.com/goccy/linuxwasm2go/p0.Fn13996
func Fn13996(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13997 github.com/goccy/linuxwasm2go/p5.Fn13997
func Fn13997(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn13998 github.com/goccy/linuxwasm2go/p0.Fn13998
func Fn13998(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14000 github.com/goccy/linuxwasm2go/p0.Fn14000
func Fn14000(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14016 github.com/goccy/linuxwasm2go/p3.Fn14016
func Fn14016(m *base.Module, l0 int64) int32
//go:linkname Fn14018 github.com/goccy/linuxwasm2go/p5.Fn14018
func Fn14018(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14019 github.com/goccy/linuxwasm2go/p5.Fn14019
func Fn14019(m *base.Module, l0 int64)
//go:linkname Fn14021 github.com/goccy/linuxwasm2go/p5.Fn14021
func Fn14021(m *base.Module, l0 int64)
//go:linkname Fn14032 github.com/goccy/linuxwasm2go/p3.Fn14032
func Fn14032(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14033 github.com/goccy/linuxwasm2go/p3.Fn14033
func Fn14033(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p5.Fn14048
func Fn14048(m *base.Module, l0 int64) int64
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p4.Fn14049
func Fn14049(m *base.Module, l0 int64) int64
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p0.Fn14069
func Fn14069(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14070 github.com/goccy/linuxwasm2go/p5.Fn14070
func Fn14070(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14071 github.com/goccy/linuxwasm2go/p0.Fn14071
func Fn14071(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14074 github.com/goccy/linuxwasm2go/p0.Fn14074
func Fn14074(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14076 github.com/goccy/linuxwasm2go/p4.Fn14076
func Fn14076(m *base.Module, l0 int64)
//go:linkname Fn14079 github.com/goccy/linuxwasm2go/p0.Fn14079
func Fn14079(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14081 github.com/goccy/linuxwasm2go/p0.Fn14081
func Fn14081(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p5.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14092 github.com/goccy/linuxwasm2go/p5.Fn14092
func Fn14092(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p0.Fn14095
func Fn14095(m *base.Module, l0 int64)
//go:linkname Fn14098 github.com/goccy/linuxwasm2go/p0.Fn14098
func Fn14098(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14100 github.com/goccy/linuxwasm2go/p5.Fn14100
func Fn14100(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p3.Fn14101
func Fn14101(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14103 github.com/goccy/linuxwasm2go/p4.Fn14103
func Fn14103(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14111 github.com/goccy/linuxwasm2go/p4.Fn14111
func Fn14111(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p4.Fn14112
func Fn14112(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14115 github.com/goccy/linuxwasm2go/p4.Fn14115
func Fn14115(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p5.Fn14117
func Fn14117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p0.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14145 github.com/goccy/linuxwasm2go/p5.Fn14145
func Fn14145(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14153 github.com/goccy/linuxwasm2go/p0.Fn14153
func Fn14153(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14154 github.com/goccy/linuxwasm2go/p3.Fn14154
func Fn14154(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn14159 github.com/goccy/linuxwasm2go/p0.Fn14159
func Fn14159(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14160 github.com/goccy/linuxwasm2go/p0.Fn14160
func Fn14160(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14161 github.com/goccy/linuxwasm2go/p0.Fn14161
func Fn14161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14162 github.com/goccy/linuxwasm2go/p0.Fn14162
func Fn14162(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14163 github.com/goccy/linuxwasm2go/p3.Fn14163
func Fn14163(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14167 github.com/goccy/linuxwasm2go/p4.Fn14167
func Fn14167(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn14174 github.com/goccy/linuxwasm2go/p5.Fn14174
func Fn14174(m *base.Module, l0 int64) int64
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p0.Fn14176
func Fn14176(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14177 github.com/goccy/linuxwasm2go/p5.Fn14177
func Fn14177(m *base.Module, l0 int64)
//go:linkname Fn14183 github.com/goccy/linuxwasm2go/p5.Fn14183
func Fn14183(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14184 github.com/goccy/linuxwasm2go/p4.Fn14184
func Fn14184(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14186 github.com/goccy/linuxwasm2go/p5.Fn14186
func Fn14186(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p0.Fn14187
func Fn14187(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14189 github.com/goccy/linuxwasm2go/p0.Fn14189
func Fn14189(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14191 github.com/goccy/linuxwasm2go/p4.Fn14191
func Fn14191(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn14193 github.com/goccy/linuxwasm2go/p0.Fn14193
func Fn14193(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14197 github.com/goccy/linuxwasm2go/p5.Fn14197
func Fn14197(m *base.Module, l0 int64)
//go:linkname Fn15225 github.com/goccy/linuxwasm2go/p3.Fn15225
func Fn15225(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn15226 github.com/goccy/linuxwasm2go/p0.Fn15226
func Fn15226(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15247 github.com/goccy/linuxwasm2go/p2.Fn15247
func Fn15247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15271 github.com/goccy/linuxwasm2go/p4.Fn15271
func Fn15271(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn15281 github.com/goccy/linuxwasm2go/p3.Fn15281
func Fn15281(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15306 github.com/goccy/linuxwasm2go/p5.Fn15306
func Fn15306(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15307 github.com/goccy/linuxwasm2go/p4.Fn15307
func Fn15307(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15308 github.com/goccy/linuxwasm2go/p4.Fn15308
func Fn15308(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15313 github.com/goccy/linuxwasm2go/p5.Fn15313
func Fn15313(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn15314 github.com/goccy/linuxwasm2go/p4.Fn15314
func Fn15314(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn15317 github.com/goccy/linuxwasm2go/p3.Fn15317
func Fn15317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15365 github.com/goccy/linuxwasm2go/p4.Fn15365
func Fn15365(m *base.Module, l0 int64, l1 int64, l2 int64)
