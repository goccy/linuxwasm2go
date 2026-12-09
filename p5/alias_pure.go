//go:build !arm64 && (!amd64 || !amd64.v2)

package p5

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn120 github.com/goccy/linuxwasm2go/p4.Fn120
func Fn120(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p0.Fn150
func Fn150(m *base.Module)
//go:linkname Fn199 github.com/goccy/linuxwasm2go/p6.Fn199
func Fn199(m *base.Module, l0 int32)
//go:linkname Fn201 github.com/goccy/linuxwasm2go/p6.Fn201
func Fn201(m *base.Module, l0 int32) int32
//go:linkname Fn202 github.com/goccy/linuxwasm2go/p6.Fn202
func Fn202(m *base.Module, l0 int64) int64
//go:linkname Fn205 github.com/goccy/linuxwasm2go/p0.Fn205
func Fn205(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn206 github.com/goccy/linuxwasm2go/p0.Fn206
func Fn206(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn216 github.com/goccy/linuxwasm2go/p0.Fn216
func Fn216(m *base.Module, l0 int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p0.Fn219
func Fn219(m *base.Module, l0 int64)
//go:linkname Fn224 github.com/goccy/linuxwasm2go/p0.Fn224
func Fn224(m *base.Module, l0 int64)
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p1.Fn237
func Fn237(m *base.Module, l0 int64) int32
//go:linkname Fn250 github.com/goccy/linuxwasm2go/p6.Fn250
func Fn250(m *base.Module, l0 int64)
//go:linkname Fn252 github.com/goccy/linuxwasm2go/p6.Fn252
func Fn252(m *base.Module, l0 int64) int64
//go:linkname Fn259 github.com/goccy/linuxwasm2go/p6.Fn259
func Fn259(m *base.Module) int32
//go:linkname Fn260 github.com/goccy/linuxwasm2go/p6.Fn260
func Fn260(m *base.Module) int32
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p0.Fn261
func Fn261(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p0.Fn264
func Fn264(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn277 github.com/goccy/linuxwasm2go/p6.Fn277
func Fn277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn283 github.com/goccy/linuxwasm2go/p0.Fn283
func Fn283(m *base.Module, l0 int64)
//go:linkname Fn291 github.com/goccy/linuxwasm2go/p0.Fn291
func Fn291(m *base.Module, l0 int64) int64
//go:linkname Fn300 github.com/goccy/linuxwasm2go/p0.Fn300
func Fn300(m *base.Module)
//go:linkname Fn301 github.com/goccy/linuxwasm2go/p0.Fn301
func Fn301(m *base.Module, l0 int32)
//go:linkname Fn302 github.com/goccy/linuxwasm2go/p0.Fn302
func Fn302(m *base.Module, l0 int32)
//go:linkname Fn313 github.com/goccy/linuxwasm2go/p6.Fn313
func Fn313(m *base.Module, l0 int64)
//go:linkname Fn332 github.com/goccy/linuxwasm2go/p3.Fn332
func Fn332(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn352 github.com/goccy/linuxwasm2go/p6.Fn352
func Fn352(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p0.Fn353
func Fn353(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p0.Fn354
func Fn354(m *base.Module, l0 int32) int32
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p0.Fn355
func Fn355(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn357 github.com/goccy/linuxwasm2go/p0.Fn357
func Fn357(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn361 github.com/goccy/linuxwasm2go/p6.Fn361
func Fn361(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p0.Fn367
func Fn367(m *base.Module, l0 int64)
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p0.Fn380
func Fn380(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p0.Fn381
func Fn381(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn391 github.com/goccy/linuxwasm2go/p0.Fn391
func Fn391(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn395 github.com/goccy/linuxwasm2go/p0.Fn395
func Fn395(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p0.Fn398
func Fn398(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn400 github.com/goccy/linuxwasm2go/p0.Fn400
func Fn400(m *base.Module, l0 int64)
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p0.Fn402
func Fn402(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn411 github.com/goccy/linuxwasm2go/p0.Fn411
func Fn411(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn412 github.com/goccy/linuxwasm2go/p0.Fn412
func Fn412(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn415 github.com/goccy/linuxwasm2go/p0.Fn415
func Fn415(m *base.Module, l0 int64)
//go:linkname Fn420 github.com/goccy/linuxwasm2go/p6.Fn420
func Fn420(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn493 github.com/goccy/linuxwasm2go/p0.Fn493
func Fn493(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p6.Fn524
func Fn524(m *base.Module, l0 int64)
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p2.Fn528
func Fn528(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn533 github.com/goccy/linuxwasm2go/p4.Fn533
func Fn533(m *base.Module, l0 int64)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p3.Fn535
func Fn535(m *base.Module, l0 int64)
//go:linkname Fn541 github.com/goccy/linuxwasm2go/p0.Fn541
func Fn541(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn547 github.com/goccy/linuxwasm2go/p6.Fn547
func Fn547(m *base.Module, l0 int64)
//go:linkname Fn560 github.com/goccy/linuxwasm2go/p3.Fn560
func Fn560(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn561 github.com/goccy/linuxwasm2go/p6.Fn561
func Fn561(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p0.Fn589
func Fn589(m *base.Module, l0 int64)
//go:linkname Fn590 github.com/goccy/linuxwasm2go/p0.Fn590
func Fn590(m *base.Module, l0 int64)
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p6.Fn595
func Fn595(m *base.Module, l0 int64) int64
//go:linkname Fn600 github.com/goccy/linuxwasm2go/p6.Fn600
func Fn600(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn602 github.com/goccy/linuxwasm2go/p6.Fn602
func Fn602(m *base.Module, l0 int32) int64
//go:linkname Fn604 github.com/goccy/linuxwasm2go/p0.Fn604
func Fn604(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn608 github.com/goccy/linuxwasm2go/p6.Fn608
func Fn608(m *base.Module, l0 int64) int32
//go:linkname Fn609 github.com/goccy/linuxwasm2go/p6.Fn609
func Fn609(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn619 github.com/goccy/linuxwasm2go/p0.Fn619
func Fn619(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn620 github.com/goccy/linuxwasm2go/p0.Fn620
func Fn620(m *base.Module)
//go:linkname Fn668 github.com/goccy/linuxwasm2go/p6.Fn668
func Fn668(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn669 github.com/goccy/linuxwasm2go/p6.Fn669
func Fn669(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn671 github.com/goccy/linuxwasm2go/p6.Fn671
func Fn671(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn673 github.com/goccy/linuxwasm2go/p6.Fn673
func Fn673(m *base.Module, l0 int64)
//go:linkname Fn674 github.com/goccy/linuxwasm2go/p6.Fn674
func Fn674(m *base.Module, l0 int64)
//go:linkname Fn684 github.com/goccy/linuxwasm2go/p0.Fn684
func Fn684(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p6.Fn697
func Fn697(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p0.Fn703
func Fn703(m *base.Module, l0 int64)
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p6.Fn709
func Fn709(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn710 github.com/goccy/linuxwasm2go/p6.Fn710
func Fn710(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn714 github.com/goccy/linuxwasm2go/p0.Fn714
func Fn714(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn715 github.com/goccy/linuxwasm2go/p6.Fn715
func Fn715(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p6.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p0.Fn721
func Fn721(m *base.Module, l0 int64)
//go:linkname Fn722 github.com/goccy/linuxwasm2go/p0.Fn722
func Fn722(m *base.Module, l0 int64)
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p4.Fn728
func Fn728(m *base.Module, l0 int64) int32
//go:linkname Fn753 github.com/goccy/linuxwasm2go/p6.Fn753
func Fn753(m *base.Module)
//go:linkname Fn761 github.com/goccy/linuxwasm2go/p0.Fn761
func Fn761(m *base.Module, l0 int64)
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p0.Fn763
func Fn763(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn775 github.com/goccy/linuxwasm2go/p6.Fn775
func Fn775(m *base.Module, l0 int32) int32
//go:linkname Fn784 github.com/goccy/linuxwasm2go/p0.Fn784
func Fn784(m *base.Module, l0 int64)
//go:linkname Fn785 github.com/goccy/linuxwasm2go/p0.Fn785
func Fn785(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn786 github.com/goccy/linuxwasm2go/p0.Fn786
func Fn786(m *base.Module, l0 int64)
//go:linkname Fn787 github.com/goccy/linuxwasm2go/p6.Fn787
func Fn787(m *base.Module, l0 int64)
//go:linkname Fn788 github.com/goccy/linuxwasm2go/p6.Fn788
func Fn788(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn789 github.com/goccy/linuxwasm2go/p0.Fn789
func Fn789(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p0.Fn790
func Fn790(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p0.Fn791
func Fn791(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn793 github.com/goccy/linuxwasm2go/p6.Fn793
func Fn793(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn804 github.com/goccy/linuxwasm2go/p0.Fn804
func Fn804(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p0.Fn805
func Fn805(m *base.Module)
//go:linkname Fn806 github.com/goccy/linuxwasm2go/p6.Fn806
func Fn806(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn813 github.com/goccy/linuxwasm2go/p0.Fn813
func Fn813(m *base.Module, l0 int64)
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p0.Fn814
func Fn814(m *base.Module, l0 int64) int64
//go:linkname Fn816 github.com/goccy/linuxwasm2go/p0.Fn816
func Fn816(m *base.Module, l0 int32)
//go:linkname Fn819 github.com/goccy/linuxwasm2go/p0.Fn819
func Fn819(m *base.Module) int32
//go:linkname Fn823 github.com/goccy/linuxwasm2go/p0.Fn823
func Fn823(m *base.Module, l0 int32)
//go:linkname Fn846 github.com/goccy/linuxwasm2go/p3.Fn846
func Fn846(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p4.Fn855
func Fn855(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn885 github.com/goccy/linuxwasm2go/p0.Fn885
func Fn885(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn895 github.com/goccy/linuxwasm2go/p4.Fn895
func Fn895(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn907 github.com/goccy/linuxwasm2go/p4.Fn907
func Fn907(m *base.Module, l0 int64) int32
//go:linkname Fn919 github.com/goccy/linuxwasm2go/p6.Fn919
func Fn919(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn945 github.com/goccy/linuxwasm2go/p0.Fn945
func Fn945(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn978 github.com/goccy/linuxwasm2go/p2.Fn978
func Fn978(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1002 github.com/goccy/linuxwasm2go/p6.Fn1002
func Fn1002(m *base.Module) int64
//go:linkname Fn1005 github.com/goccy/linuxwasm2go/p4.Fn1005
func Fn1005(m *base.Module)
//go:linkname Fn1006 github.com/goccy/linuxwasm2go/p0.Fn1006
func Fn1006(m *base.Module, l0 int64)
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p0.Fn1008
func Fn1008(m *base.Module, l0 int64)
//go:linkname Fn1009 github.com/goccy/linuxwasm2go/p0.Fn1009
func Fn1009(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1010 github.com/goccy/linuxwasm2go/p6.Fn1010
func Fn1010(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1018 github.com/goccy/linuxwasm2go/p6.Fn1018
func Fn1018(m *base.Module, l0 int64)
//go:linkname Fn1023 github.com/goccy/linuxwasm2go/p6.Fn1023
func Fn1023(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p6.Fn1024
func Fn1024(m *base.Module, l0 int64)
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
//go:linkname Fn1036 github.com/goccy/linuxwasm2go/p6.Fn1036
func Fn1036(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1037 github.com/goccy/linuxwasm2go/p6.Fn1037
func Fn1037(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1038 github.com/goccy/linuxwasm2go/p6.Fn1038
func Fn1038(m *base.Module, l0 int64)
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p6.Fn1039
func Fn1039(m *base.Module, l0 int64)
//go:linkname Fn1040 github.com/goccy/linuxwasm2go/p6.Fn1040
func Fn1040(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1041 github.com/goccy/linuxwasm2go/p6.Fn1041
func Fn1041(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1043 github.com/goccy/linuxwasm2go/p6.Fn1043
func Fn1043(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p6.Fn1064
func Fn1064(m *base.Module, l0 int64)
//go:linkname Fn1074 github.com/goccy/linuxwasm2go/p0.Fn1074
func Fn1074(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn1075 github.com/goccy/linuxwasm2go/p4.Fn1075
func Fn1075(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1084 github.com/goccy/linuxwasm2go/p4.Fn1084
func Fn1084(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn1085 github.com/goccy/linuxwasm2go/p4.Fn1085
func Fn1085(m *base.Module, l0 int64)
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
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p0.Fn1114
func Fn1114(m *base.Module, l0 int64) int32
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p6.Fn1116
func Fn1116(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1117 github.com/goccy/linuxwasm2go/p2.Fn1117
func Fn1117(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1118 github.com/goccy/linuxwasm2go/p6.Fn1118
func Fn1118(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1119 github.com/goccy/linuxwasm2go/p0.Fn1119
func Fn1119(m *base.Module)
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p6.Fn1120
func Fn1120(m *base.Module) int32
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
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p0.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p0.Fn1139
func Fn1139(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1142 github.com/goccy/linuxwasm2go/p6.Fn1142
func Fn1142(m *base.Module, l0 int64)
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p0.Fn1143
func Fn1143(m *base.Module, l0 int64)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p0.Fn1158
func Fn1158(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1160 github.com/goccy/linuxwasm2go/p6.Fn1160
func Fn1160(m *base.Module) int32
//go:linkname Fn1161 github.com/goccy/linuxwasm2go/p0.Fn1161
func Fn1161(m *base.Module, l0 int32)
//go:linkname Fn1164 github.com/goccy/linuxwasm2go/p0.Fn1164
func Fn1164(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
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
//go:linkname Fn1196 github.com/goccy/linuxwasm2go/p4.Fn1196
func Fn1196(m *base.Module, l0 int64)
//go:linkname Fn1200 github.com/goccy/linuxwasm2go/p0.Fn1200
func Fn1200(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p6.Fn1202
func Fn1202(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p6.Fn1206
func Fn1206(m *base.Module)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p6.Fn1207
func Fn1207(m *base.Module)
//go:linkname Fn1208 github.com/goccy/linuxwasm2go/p6.Fn1208
func Fn1208(m *base.Module) int32
//go:linkname Fn1209 github.com/goccy/linuxwasm2go/p6.Fn1209
func Fn1209(m *base.Module, l0 int64) int64
//go:linkname Fn1217 github.com/goccy/linuxwasm2go/p0.Fn1217
func Fn1217(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1218 github.com/goccy/linuxwasm2go/p6.Fn1218
func Fn1218(m *base.Module) int64
//go:linkname Fn1219 github.com/goccy/linuxwasm2go/p6.Fn1219
func Fn1219(m *base.Module) int32
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p0.Fn1221
func Fn1221(m *base.Module)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p0.Fn1222
func Fn1222(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1231 github.com/goccy/linuxwasm2go/p0.Fn1231
func Fn1231(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1232 github.com/goccy/linuxwasm2go/p0.Fn1232
func Fn1232(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1235 github.com/goccy/linuxwasm2go/p0.Fn1235
func Fn1235(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1237 github.com/goccy/linuxwasm2go/p0.Fn1237
func Fn1237(m *base.Module, l0 int64) int64
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p6.Fn1242
func Fn1242(m *base.Module, l0 int32) int64
//go:linkname Fn1248 github.com/goccy/linuxwasm2go/p2.Fn1248
func Fn1248(m *base.Module, l0 int64) int32
//go:linkname Fn1251 github.com/goccy/linuxwasm2go/p3.Fn1251
func Fn1251(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1252 github.com/goccy/linuxwasm2go/p2.Fn1252
func Fn1252(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1281 github.com/goccy/linuxwasm2go/p6.Fn1281
func Fn1281(m *base.Module, l0 int64)
//go:linkname Fn1283 github.com/goccy/linuxwasm2go/p6.Fn1283
func Fn1283(m *base.Module, l0 int64)
//go:linkname Fn1284 github.com/goccy/linuxwasm2go/p6.Fn1284
func Fn1284(m *base.Module, l0 int64)
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p0.Fn1289
func Fn1289(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p6.Fn1290
func Fn1290(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1293 github.com/goccy/linuxwasm2go/p6.Fn1293
func Fn1293(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1295 github.com/goccy/linuxwasm2go/p6.Fn1295
func Fn1295(m *base.Module)
//go:linkname Fn1299 github.com/goccy/linuxwasm2go/p4.Fn1299
func Fn1299(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn1308 github.com/goccy/linuxwasm2go/p6.Fn1308
func Fn1308(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1315 github.com/goccy/linuxwasm2go/p4.Fn1315
func Fn1315(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1317 github.com/goccy/linuxwasm2go/p6.Fn1317
func Fn1317(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p6.Fn1332
func Fn1332(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p6.Fn1333
func Fn1333(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p6.Fn1334
func Fn1334(m *base.Module, l0 int32) int64
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p6.Fn1338
func Fn1338(m *base.Module, l0 int64) int64
//go:linkname Fn1339 github.com/goccy/linuxwasm2go/p6.Fn1339
func Fn1339(m *base.Module, l0 int64) int64
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p6.Fn1342
func Fn1342(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1348 github.com/goccy/linuxwasm2go/p0.Fn1348
func Fn1348(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p0.Fn1350
func Fn1350(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1352 github.com/goccy/linuxwasm2go/p0.Fn1352
func Fn1352(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn1353 github.com/goccy/linuxwasm2go/p0.Fn1353
func Fn1353(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1355 github.com/goccy/linuxwasm2go/p0.Fn1355
func Fn1355(m *base.Module, l0 int64)
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p0.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1359 github.com/goccy/linuxwasm2go/p0.Fn1359
func Fn1359(m *base.Module, l0 int64) int32
//go:linkname Fn1360 github.com/goccy/linuxwasm2go/p6.Fn1360
func Fn1360(m *base.Module, l0 int64) int32
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p1.Fn1363
func Fn1363(m *base.Module, l0 int32)
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p6.Fn1369
func Fn1369(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p4.Fn1371
func Fn1371(m *base.Module)
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p0.Fn1373
func Fn1373(m *base.Module, l0 int64, l1 int64, l2 int64) int64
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
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p0.Fn1384
func Fn1384(m *base.Module, l0 int64) int64
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p6.Fn1385
func Fn1385(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn1387 github.com/goccy/linuxwasm2go/p4.Fn1387
func Fn1387(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p0.Fn1388
func Fn1388(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p0.Fn1389
func Fn1389(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1398 github.com/goccy/linuxwasm2go/p0.Fn1398
func Fn1398(m *base.Module, l0 int64) int64
//go:linkname Fn1402 github.com/goccy/linuxwasm2go/p0.Fn1402
func Fn1402(m *base.Module, l0 int64)
//go:linkname Fn1407 github.com/goccy/linuxwasm2go/p0.Fn1407
func Fn1407(m *base.Module, l0 int32)
//go:linkname Fn1409 github.com/goccy/linuxwasm2go/p6.Fn1409
func Fn1409(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1411 github.com/goccy/linuxwasm2go/p0.Fn1411
func Fn1411(m *base.Module, l0 int64)
//go:linkname Fn1412 github.com/goccy/linuxwasm2go/p0.Fn1412
func Fn1412(m *base.Module) int64
//go:linkname Fn1413 github.com/goccy/linuxwasm2go/p0.Fn1413
func Fn1413(m *base.Module, l0 int32) int64
//go:linkname Fn1417 github.com/goccy/linuxwasm2go/p6.Fn1417
func Fn1417(m *base.Module) int64
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p0.Fn1420
func Fn1420(m *base.Module, l0 int64)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p3.Fn1421
func Fn1421(m *base.Module, l0 int32)
//go:linkname Fn1428 github.com/goccy/linuxwasm2go/p0.Fn1428
func Fn1428(m *base.Module, l0 int32) int32
//go:linkname Fn1431 github.com/goccy/linuxwasm2go/p6.Fn1431
func Fn1431(m *base.Module, l0 int64)
//go:linkname Fn1434 github.com/goccy/linuxwasm2go/p6.Fn1434
func Fn1434(m *base.Module) int64
//go:linkname Fn1446 github.com/goccy/linuxwasm2go/p4.Fn1446
func Fn1446(m *base.Module, l0 int32)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p6.Fn1489
func Fn1489(m *base.Module, l0 int64) int64
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p6.Fn1492
func Fn1492(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p6.Fn1493
func Fn1493(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p0.Fn1646
func Fn1646(m *base.Module, l0 int64)
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p0.Fn1653
func Fn1653(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32) int64
//go:linkname Fn1665 github.com/goccy/linuxwasm2go/p0.Fn1665
func Fn1665(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int32
//go:linkname Fn1671 github.com/goccy/linuxwasm2go/p6.Fn1671
func Fn1671(m *base.Module)
//go:linkname Fn1672 github.com/goccy/linuxwasm2go/p6.Fn1672
func Fn1672(m *base.Module) int32
//go:linkname Fn1674 github.com/goccy/linuxwasm2go/p0.Fn1674
func Fn1674(m *base.Module, l0 int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p4.Fn1678
func Fn1678(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1679 github.com/goccy/linuxwasm2go/p4.Fn1679
func Fn1679(m *base.Module, l0 int64) int32
//go:linkname Fn1680 github.com/goccy/linuxwasm2go/p3.Fn1680
func Fn1680(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1699 github.com/goccy/linuxwasm2go/p4.Fn1699
func Fn1699(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1701 github.com/goccy/linuxwasm2go/p3.Fn1701
func Fn1701(m *base.Module, l0 int64) int32
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p2.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1709 github.com/goccy/linuxwasm2go/p4.Fn1709
func Fn1709(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1717 github.com/goccy/linuxwasm2go/p4.Fn1717
func Fn1717(m *base.Module, l0 int64)
//go:linkname Fn1729 github.com/goccy/linuxwasm2go/p4.Fn1729
func Fn1729(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1790 github.com/goccy/linuxwasm2go/p3.Fn1790
func Fn1790(m *base.Module, l0 int64)
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p0.Fn1794
func Fn1794(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1851 github.com/goccy/linuxwasm2go/p0.Fn1851
func Fn1851(m *base.Module, l0 int64)
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p6.Fn1873
func Fn1873(m *base.Module, l0 int64) int32
//go:linkname Fn1883 github.com/goccy/linuxwasm2go/p0.Fn1883
func Fn1883(m *base.Module, l0 int64)
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p6.Fn1917
func Fn1917(m *base.Module, l0 int64)
//go:linkname Fn1918 github.com/goccy/linuxwasm2go/p0.Fn1918
func Fn1918(m *base.Module, l0 int64)
//go:linkname Fn1920 github.com/goccy/linuxwasm2go/p6.Fn1920
func Fn1920(m *base.Module, l0 int64)
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p0.Fn1923
func Fn1923(m *base.Module, l0 int64)
//go:linkname Fn1962 github.com/goccy/linuxwasm2go/p0.Fn1962
func Fn1962(m *base.Module, l0 int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p6.Fn1964
func Fn1964(m *base.Module, l0 int64) int32
//go:linkname Fn1966 github.com/goccy/linuxwasm2go/p6.Fn1966
func Fn1966(m *base.Module, l0 int64) int32
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p0.Fn1968
func Fn1968(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p0.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1977 github.com/goccy/linuxwasm2go/p0.Fn1977
func Fn1977(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1979 github.com/goccy/linuxwasm2go/p0.Fn1979
func Fn1979(m *base.Module, l0 int64)
//go:linkname Fn1980 github.com/goccy/linuxwasm2go/p0.Fn1980
func Fn1980(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p6.Fn1981
func Fn1981(m *base.Module, l0 int64)
//go:linkname Fn1982 github.com/goccy/linuxwasm2go/p6.Fn1982
func Fn1982(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn2001 github.com/goccy/linuxwasm2go/p4.Fn2001
func Fn2001(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2002 github.com/goccy/linuxwasm2go/p3.Fn2002
func Fn2002(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p4.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2011 github.com/goccy/linuxwasm2go/p6.Fn2011
func Fn2011(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2014 github.com/goccy/linuxwasm2go/p0.Fn2014
func Fn2014(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2019 github.com/goccy/linuxwasm2go/p6.Fn2019
func Fn2019(m *base.Module, l0 int64)
//go:linkname Fn2025 github.com/goccy/linuxwasm2go/p0.Fn2025
func Fn2025(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2031 github.com/goccy/linuxwasm2go/p6.Fn2031
func Fn2031(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2045 github.com/goccy/linuxwasm2go/p3.Fn2045
func Fn2045(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2052 github.com/goccy/linuxwasm2go/p0.Fn2052
func Fn2052(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2057 github.com/goccy/linuxwasm2go/p4.Fn2057
func Fn2057(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2059 github.com/goccy/linuxwasm2go/p0.Fn2059
func Fn2059(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p4.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2064 github.com/goccy/linuxwasm2go/p6.Fn2064
func Fn2064(m *base.Module, l0 int64) int32
//go:linkname Fn2065 github.com/goccy/linuxwasm2go/p6.Fn2065
func Fn2065(m *base.Module, l0 int64)
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p0.Fn2068
func Fn2068(m *base.Module, l0 int64)
//go:linkname Fn2081 github.com/goccy/linuxwasm2go/p4.Fn2081
func Fn2081(m *base.Module, l0 int64)
//go:linkname Fn2086 github.com/goccy/linuxwasm2go/p4.Fn2086
func Fn2086(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2087 github.com/goccy/linuxwasm2go/p0.Fn2087
func Fn2087(m *base.Module, l0 int64)
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p0.Fn2088
func Fn2088(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2089 github.com/goccy/linuxwasm2go/p0.Fn2089
func Fn2089(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2091 github.com/goccy/linuxwasm2go/p0.Fn2091
func Fn2091(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p0.Fn2092
func Fn2092(m *base.Module, l0 int64)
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
//go:linkname Fn2113 github.com/goccy/linuxwasm2go/p4.Fn2113
func Fn2113(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2115 github.com/goccy/linuxwasm2go/p6.Fn2115
func Fn2115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2116 github.com/goccy/linuxwasm2go/p0.Fn2116
func Fn2116(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2118 github.com/goccy/linuxwasm2go/p6.Fn2118
func Fn2118(m *base.Module, l0 int64)
//go:linkname Fn2137 github.com/goccy/linuxwasm2go/p4.Fn2137
func Fn2137(m *base.Module, l0 int64)
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p6.Fn2148
func Fn2148(m *base.Module, l0 int64) int32
//go:linkname Fn2150 github.com/goccy/linuxwasm2go/p4.Fn2150
func Fn2150(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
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
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p6.Fn2233
func Fn2233(m *base.Module, l0 int64) int64
//go:linkname Fn2235 github.com/goccy/linuxwasm2go/p0.Fn2235
func Fn2235(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p4.Fn2237
func Fn2237(m *base.Module, l0 int64) int32
//go:linkname Fn2246 github.com/goccy/linuxwasm2go/p6.Fn2246
func Fn2246(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2270 github.com/goccy/linuxwasm2go/p6.Fn2270
func Fn2270(m *base.Module, l0 int64) int64
//go:linkname Fn2298 github.com/goccy/linuxwasm2go/p0.Fn2298
func Fn2298(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2304 github.com/goccy/linuxwasm2go/p0.Fn2304
func Fn2304(m *base.Module, l0 int64)
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p6.Fn2314
func Fn2314(m *base.Module, l0 int64) int32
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
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p0.Fn2348
func Fn2348(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2349 github.com/goccy/linuxwasm2go/p6.Fn2349
func Fn2349(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p6.Fn2357
func Fn2357(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2358 github.com/goccy/linuxwasm2go/p6.Fn2358
func Fn2358(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2376 github.com/goccy/linuxwasm2go/p6.Fn2376
func Fn2376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2380 github.com/goccy/linuxwasm2go/p0.Fn2380
func Fn2380(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2382 github.com/goccy/linuxwasm2go/p6.Fn2382
func Fn2382(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2383 github.com/goccy/linuxwasm2go/p4.Fn2383
func Fn2383(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2399 github.com/goccy/linuxwasm2go/p0.Fn2399
func Fn2399(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2403 github.com/goccy/linuxwasm2go/p0.Fn2403
func Fn2403(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2410 github.com/goccy/linuxwasm2go/p4.Fn2410
func Fn2410(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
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
//go:linkname Fn2437 github.com/goccy/linuxwasm2go/p0.Fn2437
func Fn2437(m *base.Module)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p0.Fn2438
func Fn2438(m *base.Module, l0 int64)
//go:linkname Fn2450 github.com/goccy/linuxwasm2go/p6.Fn2450
func Fn2450(m *base.Module, l0 int64)
//go:linkname Fn2458 github.com/goccy/linuxwasm2go/p6.Fn2458
func Fn2458(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2468 github.com/goccy/linuxwasm2go/p0.Fn2468
func Fn2468(m *base.Module, l0 int64)
//go:linkname Fn2474 github.com/goccy/linuxwasm2go/p6.Fn2474
func Fn2474(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p0.Fn2481
func Fn2481(m *base.Module, l0 int64)
//go:linkname Fn2482 github.com/goccy/linuxwasm2go/p6.Fn2482
func Fn2482(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2483 github.com/goccy/linuxwasm2go/p0.Fn2483
func Fn2483(m *base.Module, l0 int64)
//go:linkname Fn2484 github.com/goccy/linuxwasm2go/p0.Fn2484
func Fn2484(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn2494 github.com/goccy/linuxwasm2go/p4.Fn2494
func Fn2494(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2495 github.com/goccy/linuxwasm2go/p3.Fn2495
func Fn2495(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2508 github.com/goccy/linuxwasm2go/p0.Fn2508
func Fn2508(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2509 github.com/goccy/linuxwasm2go/p0.Fn2509
func Fn2509(m *base.Module, l0 int64) int32
//go:linkname Fn2518 github.com/goccy/linuxwasm2go/p0.Fn2518
func Fn2518(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2519 github.com/goccy/linuxwasm2go/p0.Fn2519
func Fn2519(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn2528 github.com/goccy/linuxwasm2go/p0.Fn2528
func Fn2528(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn2542 github.com/goccy/linuxwasm2go/p4.Fn2542
func Fn2542(m *base.Module, l0 int64) int32
//go:linkname Fn2544 github.com/goccy/linuxwasm2go/p0.Fn2544
func Fn2544(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p0.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2549 github.com/goccy/linuxwasm2go/p3.Fn2549
func Fn2549(m *base.Module, l0 int64) int64
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p6.Fn2556
func Fn2556(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2562 github.com/goccy/linuxwasm2go/p0.Fn2562
func Fn2562(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2579 github.com/goccy/linuxwasm2go/p0.Fn2579
func Fn2579(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2584 github.com/goccy/linuxwasm2go/p3.Fn2584
func Fn2584(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32)
//go:linkname Fn2587 github.com/goccy/linuxwasm2go/p0.Fn2587
func Fn2587(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p0.Fn2596
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p0.Fn2601
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2606 github.com/goccy/linuxwasm2go/p0.Fn2606
func Fn2606(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2614 github.com/goccy/linuxwasm2go/p6.Fn2614
func Fn2614(m *base.Module, l0 int64)
//go:linkname Fn2659 github.com/goccy/linuxwasm2go/p0.Fn2659
func Fn2659(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p0.Fn2660
func Fn2660(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2661 github.com/goccy/linuxwasm2go/p0.Fn2661
func Fn2661(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2662 github.com/goccy/linuxwasm2go/p0.Fn2662
func Fn2662(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p0.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2683 github.com/goccy/linuxwasm2go/p0.Fn2683
func Fn2683(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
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
//go:linkname Fn2703 github.com/goccy/linuxwasm2go/p4.Fn2703
func Fn2703(m *base.Module, l0 int64) int32
//go:linkname Fn2710 github.com/goccy/linuxwasm2go/p0.Fn2710
func Fn2710(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2713 github.com/goccy/linuxwasm2go/p0.Fn2713
func Fn2713(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2714 github.com/goccy/linuxwasm2go/p0.Fn2714
func Fn2714(m *base.Module, l0 int64)
//go:linkname Fn2717 github.com/goccy/linuxwasm2go/p0.Fn2717
func Fn2717(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2720 github.com/goccy/linuxwasm2go/p0.Fn2720
func Fn2720(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2723 github.com/goccy/linuxwasm2go/p0.Fn2723
func Fn2723(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2763 github.com/goccy/linuxwasm2go/p1.Fn2763
func Fn2763(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2812 github.com/goccy/linuxwasm2go/p4.Fn2812
func Fn2812(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2846 github.com/goccy/linuxwasm2go/p6.Fn2846
func Fn2846(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2847 github.com/goccy/linuxwasm2go/p0.Fn2847
func Fn2847(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2848 github.com/goccy/linuxwasm2go/p6.Fn2848
func Fn2848(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2849 github.com/goccy/linuxwasm2go/p6.Fn2849
func Fn2849(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2869 github.com/goccy/linuxwasm2go/p6.Fn2869
func Fn2869(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2877 github.com/goccy/linuxwasm2go/p0.Fn2877
func Fn2877(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2899 github.com/goccy/linuxwasm2go/p3.Fn2899
func Fn2899(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2906 github.com/goccy/linuxwasm2go/p0.Fn2906
func Fn2906(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn2909 github.com/goccy/linuxwasm2go/p0.Fn2909
func Fn2909(m *base.Module, l0 int64)
//go:linkname Fn2910 github.com/goccy/linuxwasm2go/p0.Fn2910
func Fn2910(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn2914 github.com/goccy/linuxwasm2go/p2.Fn2914
func Fn2914(m *base.Module, l0 int64)
//go:linkname Fn2916 github.com/goccy/linuxwasm2go/p0.Fn2916
func Fn2916(m *base.Module, l0 int64)
//go:linkname Fn2927 github.com/goccy/linuxwasm2go/p0.Fn2927
func Fn2927(m *base.Module, l0 int64)
//go:linkname Fn2928 github.com/goccy/linuxwasm2go/p6.Fn2928
func Fn2928(m *base.Module, l0 int64) int32
//go:linkname Fn2937 github.com/goccy/linuxwasm2go/p4.Fn2937
func Fn2937(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2944 github.com/goccy/linuxwasm2go/p3.Fn2944
func Fn2944(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2946 github.com/goccy/linuxwasm2go/p3.Fn2946
func Fn2946(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2950 github.com/goccy/linuxwasm2go/p6.Fn2950
func Fn2950(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p3.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p4.Fn2972
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2979 github.com/goccy/linuxwasm2go/p6.Fn2979
func Fn2979(m *base.Module, l0 int32, l1 int32, l2 int32)
//go:linkname Fn2980 github.com/goccy/linuxwasm2go/p6.Fn2980
func Fn2980(m *base.Module, l0 int64)
//go:linkname Fn2981 github.com/goccy/linuxwasm2go/p6.Fn2981
func Fn2981(m *base.Module, l0 int64)
//go:linkname Fn2987 github.com/goccy/linuxwasm2go/p4.Fn2987
func Fn2987(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p4.Fn2989
func Fn2989(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn2994 github.com/goccy/linuxwasm2go/p4.Fn2994
func Fn2994(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2996 github.com/goccy/linuxwasm2go/p6.Fn2996
func Fn2996(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3001 github.com/goccy/linuxwasm2go/p6.Fn3001
func Fn3001(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3011 github.com/goccy/linuxwasm2go/p4.Fn3011
func Fn3011(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3012 github.com/goccy/linuxwasm2go/p3.Fn3012
func Fn3012(m *base.Module, l0 int64) int32
//go:linkname Fn3013 github.com/goccy/linuxwasm2go/p4.Fn3013
func Fn3013(m *base.Module, l0 int64)
//go:linkname Fn3019 github.com/goccy/linuxwasm2go/p4.Fn3019
func Fn3019(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p4.Fn3029
func Fn3029(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3055 github.com/goccy/linuxwasm2go/p6.Fn3055
func Fn3055(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3058 github.com/goccy/linuxwasm2go/p0.Fn3058
func Fn3058(m *base.Module, l0 int64) int64
//go:linkname Fn3059 github.com/goccy/linuxwasm2go/p0.Fn3059
func Fn3059(m *base.Module, l0 int64)
//go:linkname Fn3060 github.com/goccy/linuxwasm2go/p0.Fn3060
func Fn3060(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3061 github.com/goccy/linuxwasm2go/p0.Fn3061
func Fn3061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3062 github.com/goccy/linuxwasm2go/p6.Fn3062
func Fn3062(m *base.Module, l0 int64)
//go:linkname Fn3063 github.com/goccy/linuxwasm2go/p0.Fn3063
func Fn3063(m *base.Module, l0 int64)
//go:linkname Fn3068 github.com/goccy/linuxwasm2go/p0.Fn3068
func Fn3068(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn3069 github.com/goccy/linuxwasm2go/p6.Fn3069
func Fn3069(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn3083 github.com/goccy/linuxwasm2go/p0.Fn3083
func Fn3083(m *base.Module, l0 int64)
//go:linkname Fn3085 github.com/goccy/linuxwasm2go/p0.Fn3085
func Fn3085(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn3088 github.com/goccy/linuxwasm2go/p0.Fn3088
func Fn3088(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3091 github.com/goccy/linuxwasm2go/p0.Fn3091
func Fn3091(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3093 github.com/goccy/linuxwasm2go/p6.Fn3093
func Fn3093(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3095 github.com/goccy/linuxwasm2go/p6.Fn3095
func Fn3095(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3100 github.com/goccy/linuxwasm2go/p0.Fn3100
func Fn3100(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3103 github.com/goccy/linuxwasm2go/p6.Fn3103
func Fn3103(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3114 github.com/goccy/linuxwasm2go/p0.Fn3114
func Fn3114(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3115 github.com/goccy/linuxwasm2go/p0.Fn3115
func Fn3115(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3118 github.com/goccy/linuxwasm2go/p6.Fn3118
func Fn3118(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn3129 github.com/goccy/linuxwasm2go/p0.Fn3129
func Fn3129(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3131 github.com/goccy/linuxwasm2go/p6.Fn3131
func Fn3131(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3135 github.com/goccy/linuxwasm2go/p4.Fn3135
func Fn3135(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn3155 github.com/goccy/linuxwasm2go/p0.Fn3155
func Fn3155(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3158 github.com/goccy/linuxwasm2go/p0.Fn3158
func Fn3158(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p3.Fn3174
func Fn3174(m *base.Module, l0 int64, l1 int32, l2 int64) int32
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
//go:linkname Fn3194 github.com/goccy/linuxwasm2go/p0.Fn3194
func Fn3194(m *base.Module, l0 int64)
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p0.Fn3204
func Fn3204(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p0.Fn3214
func Fn3214(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3216 github.com/goccy/linuxwasm2go/p0.Fn3216
func Fn3216(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3217 github.com/goccy/linuxwasm2go/p6.Fn3217
func Fn3217(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p0.Fn3219
func Fn3219(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3220 github.com/goccy/linuxwasm2go/p0.Fn3220
func Fn3220(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p6.Fn3221
func Fn3221(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3223 github.com/goccy/linuxwasm2go/p4.Fn3223
func Fn3223(m *base.Module, l0 int64) int64
//go:linkname Fn3226 github.com/goccy/linuxwasm2go/p3.Fn3226
func Fn3226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3232 github.com/goccy/linuxwasm2go/p0.Fn3232
func Fn3232(m *base.Module, l0 int64)
//go:linkname Fn3233 github.com/goccy/linuxwasm2go/p6.Fn3233
func Fn3233(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3235 github.com/goccy/linuxwasm2go/p2.Fn3235
func Fn3235(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3243 github.com/goccy/linuxwasm2go/p4.Fn3243
func Fn3243(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p0.Fn3246
func Fn3246(m *base.Module, l0 int64) int64
//go:linkname Fn3249 github.com/goccy/linuxwasm2go/p6.Fn3249
func Fn3249(m *base.Module, l0 int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p6.Fn3251
func Fn3251(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3252 github.com/goccy/linuxwasm2go/p6.Fn3252
func Fn3252(m *base.Module, l0 int64)
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p6.Fn3255
func Fn3255(m *base.Module, l0 int64)
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p6.Fn3256
func Fn3256(m *base.Module, l0 int64)
//go:linkname Fn3258 github.com/goccy/linuxwasm2go/p6.Fn3258
func Fn3258(m *base.Module, l0 int64)
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p0.Fn3261
func Fn3261(m *base.Module, l0 int64)
//go:linkname Fn3263 github.com/goccy/linuxwasm2go/p6.Fn3263
func Fn3263(m *base.Module) int32
//go:linkname Fn3264 github.com/goccy/linuxwasm2go/p6.Fn3264
func Fn3264(m *base.Module, l0 int64) int64
//go:linkname Fn3265 github.com/goccy/linuxwasm2go/p6.Fn3265
func Fn3265(m *base.Module, l0 int64)
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p0.Fn3266
func Fn3266(m *base.Module, l0 int64)
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p6.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p4.Fn3274
func Fn3274(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p0.Fn3277
func Fn3277(m *base.Module, l0 int64)
//go:linkname Fn3278 github.com/goccy/linuxwasm2go/p6.Fn3278
func Fn3278(m *base.Module, l0 int64) int64
//go:linkname Fn3280 github.com/goccy/linuxwasm2go/p6.Fn3280
func Fn3280(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3281 github.com/goccy/linuxwasm2go/p0.Fn3281
func Fn3281(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3282 github.com/goccy/linuxwasm2go/p0.Fn3282
func Fn3282(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3284 github.com/goccy/linuxwasm2go/p0.Fn3284
func Fn3284(m *base.Module, l0 int64)
//go:linkname Fn3285 github.com/goccy/linuxwasm2go/p0.Fn3285
func Fn3285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3290 github.com/goccy/linuxwasm2go/p0.Fn3290
func Fn3290(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3295 github.com/goccy/linuxwasm2go/p6.Fn3295
func Fn3295(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3296 github.com/goccy/linuxwasm2go/p6.Fn3296
func Fn3296(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3297 github.com/goccy/linuxwasm2go/p0.Fn3297
func Fn3297(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p6.Fn3301
func Fn3301(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3302 github.com/goccy/linuxwasm2go/p6.Fn3302
func Fn3302(m *base.Module, l0 int64)
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p6.Fn3303
func Fn3303(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3305 github.com/goccy/linuxwasm2go/p0.Fn3305
func Fn3305(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3308 github.com/goccy/linuxwasm2go/p0.Fn3308
func Fn3308(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3309 github.com/goccy/linuxwasm2go/p0.Fn3309
func Fn3309(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3316 github.com/goccy/linuxwasm2go/p6.Fn3316
func Fn3316(m *base.Module, l0 int64)
//go:linkname Fn3329 github.com/goccy/linuxwasm2go/p0.Fn3329
func Fn3329(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p4.Fn3334
func Fn3334(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3336 github.com/goccy/linuxwasm2go/p6.Fn3336
func Fn3336(m *base.Module, l0 int32) int32
//go:linkname Fn3337 github.com/goccy/linuxwasm2go/p6.Fn3337
func Fn3337(m *base.Module, l0 int32)
//go:linkname Fn3339 github.com/goccy/linuxwasm2go/p6.Fn3339
func Fn3339(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3343 github.com/goccy/linuxwasm2go/p6.Fn3343
func Fn3343(m *base.Module, l0 int32) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p0.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3348 github.com/goccy/linuxwasm2go/p6.Fn3348
func Fn3348(m *base.Module, l0 int32) int64
//go:linkname Fn3374 github.com/goccy/linuxwasm2go/p0.Fn3374
func Fn3374(m *base.Module, l0 int64) int32
//go:linkname Fn3377 github.com/goccy/linuxwasm2go/p0.Fn3377
func Fn3377(m *base.Module, l0 int64)
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p0.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3386 github.com/goccy/linuxwasm2go/p0.Fn3386
func Fn3386(m *base.Module, l0 int64) int64
//go:linkname Fn3388 github.com/goccy/linuxwasm2go/p6.Fn3388
func Fn3388(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p0.Fn3389
func Fn3389(m *base.Module, l0 int64)
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p6.Fn3390
func Fn3390(m *base.Module, l0 int64) int64
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p0.Fn3392
func Fn3392(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p0.Fn3399
func Fn3399(m *base.Module, l0 int64)
//go:linkname Fn3400 github.com/goccy/linuxwasm2go/p0.Fn3400
func Fn3400(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3402 github.com/goccy/linuxwasm2go/p0.Fn3402
func Fn3402(m *base.Module)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p0.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3413 github.com/goccy/linuxwasm2go/p4.Fn3413
func Fn3413(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p2.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3434 github.com/goccy/linuxwasm2go/p4.Fn3434
func Fn3434(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3440 github.com/goccy/linuxwasm2go/p4.Fn3440
func Fn3440(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3441 github.com/goccy/linuxwasm2go/p2.Fn3441
func Fn3441(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3466 github.com/goccy/linuxwasm2go/p3.Fn3466
func Fn3466(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3471 github.com/goccy/linuxwasm2go/p6.Fn3471
func Fn3471(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3472 github.com/goccy/linuxwasm2go/p4.Fn3472
func Fn3472(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3478 github.com/goccy/linuxwasm2go/p6.Fn3478
func Fn3478(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3480 github.com/goccy/linuxwasm2go/p6.Fn3480
func Fn3480(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3482 github.com/goccy/linuxwasm2go/p6.Fn3482
func Fn3482(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p6.Fn3494
func Fn3494(m *base.Module, l0 int64)
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p6.Fn3495
func Fn3495(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3496 github.com/goccy/linuxwasm2go/p3.Fn3496
func Fn3496(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3498 github.com/goccy/linuxwasm2go/p6.Fn3498
func Fn3498(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p6.Fn3499
func Fn3499(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p4.Fn3507
func Fn3507(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3532 github.com/goccy/linuxwasm2go/p2.Fn3532
func Fn3532(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3535 github.com/goccy/linuxwasm2go/p4.Fn3535
func Fn3535(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3536 github.com/goccy/linuxwasm2go/p0.Fn3536
func Fn3536(m *base.Module, l0 int64)
//go:linkname Fn3555 github.com/goccy/linuxwasm2go/p4.Fn3555
func Fn3555(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3570 github.com/goccy/linuxwasm2go/p6.Fn3570
func Fn3570(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3583 github.com/goccy/linuxwasm2go/p6.Fn3583
func Fn3583(m *base.Module, l0 int64)
//go:linkname Fn3584 github.com/goccy/linuxwasm2go/p6.Fn3584
func Fn3584(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3603 github.com/goccy/linuxwasm2go/p0.Fn3603
func Fn3603(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p4.Fn3614
func Fn3614(m *base.Module, l0 int64)
//go:linkname Fn3615 github.com/goccy/linuxwasm2go/p0.Fn3615
func Fn3615(m *base.Module, l0 int64) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p0.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p0.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3620 github.com/goccy/linuxwasm2go/p0.Fn3620
func Fn3620(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3621 github.com/goccy/linuxwasm2go/p3.Fn3621
func Fn3621(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3633 github.com/goccy/linuxwasm2go/p4.Fn3633
func Fn3633(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3637 github.com/goccy/linuxwasm2go/p3.Fn3637
func Fn3637(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3661 github.com/goccy/linuxwasm2go/p6.Fn3661
func Fn3661(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3666 github.com/goccy/linuxwasm2go/p4.Fn3666
func Fn3666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3668 github.com/goccy/linuxwasm2go/p4.Fn3668
func Fn3668(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3681 github.com/goccy/linuxwasm2go/p6.Fn3681
func Fn3681(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3689 github.com/goccy/linuxwasm2go/p6.Fn3689
func Fn3689(m *base.Module, l0 int64) int32
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p4.Fn3705
func Fn3705(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3711 github.com/goccy/linuxwasm2go/p4.Fn3711
func Fn3711(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3712 github.com/goccy/linuxwasm2go/p4.Fn3712
func Fn3712(m *base.Module, l0 int64)
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p6.Fn3738
func Fn3738(m *base.Module, l0 int64)
//go:linkname Fn3741 github.com/goccy/linuxwasm2go/p6.Fn3741
func Fn3741(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p6.Fn3742
func Fn3742(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3743 github.com/goccy/linuxwasm2go/p6.Fn3743
func Fn3743(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p6.Fn3744
func Fn3744(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3748 github.com/goccy/linuxwasm2go/p4.Fn3748
func Fn3748(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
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
//go:linkname Fn3814 github.com/goccy/linuxwasm2go/p4.Fn3814
func Fn3814(m *base.Module, l0 int64) int32
//go:linkname Fn3815 github.com/goccy/linuxwasm2go/p4.Fn3815
func Fn3815(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3817 github.com/goccy/linuxwasm2go/p3.Fn3817
func Fn3817(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3818 github.com/goccy/linuxwasm2go/p6.Fn3818
func Fn3818(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3819 github.com/goccy/linuxwasm2go/p6.Fn3819
func Fn3819(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3820 github.com/goccy/linuxwasm2go/p6.Fn3820
func Fn3820(m *base.Module, l0 int64)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p4.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p6.Fn3825
func Fn3825(m *base.Module, l0 int64)
//go:linkname Fn3826 github.com/goccy/linuxwasm2go/p6.Fn3826
func Fn3826(m *base.Module, l0 int64)
//go:linkname Fn3827 github.com/goccy/linuxwasm2go/p6.Fn3827
func Fn3827(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3849 github.com/goccy/linuxwasm2go/p6.Fn3849
func Fn3849(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3850 github.com/goccy/linuxwasm2go/p6.Fn3850
func Fn3850(m *base.Module, l0 int64) int32
//go:linkname Fn3851 github.com/goccy/linuxwasm2go/p0.Fn3851
func Fn3851(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3852 github.com/goccy/linuxwasm2go/p6.Fn3852
func Fn3852(m *base.Module, l0 int64) int32
//go:linkname Fn3856 github.com/goccy/linuxwasm2go/p3.Fn3856
func Fn3856(m *base.Module, l0 int64)
//go:linkname Fn3879 github.com/goccy/linuxwasm2go/p0.Fn3879
func Fn3879(m *base.Module, l0 int64)
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p0.Fn3881
func Fn3881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn3882 github.com/goccy/linuxwasm2go/p0.Fn3882
func Fn3882(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p6.Fn3887
func Fn3887(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p0.Fn3897
func Fn3897(m *base.Module, l0 int64)
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p0.Fn3898
func Fn3898(m *base.Module, l0 int64)
//go:linkname Fn3901 github.com/goccy/linuxwasm2go/p0.Fn3901
func Fn3901(m *base.Module, l0 int64)
//go:linkname Fn3902 github.com/goccy/linuxwasm2go/p6.Fn3902
func Fn3902(m *base.Module, l0 int64)
//go:linkname Fn3907 github.com/goccy/linuxwasm2go/p0.Fn3907
func Fn3907(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn3908 github.com/goccy/linuxwasm2go/p4.Fn3908
func Fn3908(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3957 github.com/goccy/linuxwasm2go/p4.Fn3957
func Fn3957(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3964 github.com/goccy/linuxwasm2go/p2.Fn3964
func Fn3964(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn3978 github.com/goccy/linuxwasm2go/p6.Fn3978
func Fn3978(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p6.Fn3999
func Fn3999(m *base.Module, l0 int64)
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p0.Fn4009
func Fn4009(m *base.Module, l0 int64)
//go:linkname Fn4018 github.com/goccy/linuxwasm2go/p4.Fn4018
func Fn4018(m *base.Module, l0 int64)
//go:linkname Fn4038 github.com/goccy/linuxwasm2go/p4.Fn4038
func Fn4038(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4043 github.com/goccy/linuxwasm2go/p0.Fn4043
func Fn4043(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4044 github.com/goccy/linuxwasm2go/p0.Fn4044
func Fn4044(m *base.Module, l0 int64)
//go:linkname Fn4048 github.com/goccy/linuxwasm2go/p0.Fn4048
func Fn4048(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4054 github.com/goccy/linuxwasm2go/p0.Fn4054
func Fn4054(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4061 github.com/goccy/linuxwasm2go/p3.Fn4061
func Fn4061(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4063 github.com/goccy/linuxwasm2go/p0.Fn4063
func Fn4063(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4064 github.com/goccy/linuxwasm2go/p4.Fn4064
func Fn4064(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4100 github.com/goccy/linuxwasm2go/p6.Fn4100
func Fn4100(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4101 github.com/goccy/linuxwasm2go/p4.Fn4101
func Fn4101(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn4124 github.com/goccy/linuxwasm2go/p6.Fn4124
func Fn4124(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn4128 github.com/goccy/linuxwasm2go/p0.Fn4128
func Fn4128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p4.Fn4132
func Fn4132(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p4.Fn4163
func Fn4163(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4185 github.com/goccy/linuxwasm2go/p4.Fn4185
func Fn4185(m *base.Module, l0 int64) int64
//go:linkname Fn4227 github.com/goccy/linuxwasm2go/p4.Fn4227
func Fn4227(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4279 github.com/goccy/linuxwasm2go/p6.Fn4279
func Fn4279(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4284 github.com/goccy/linuxwasm2go/p6.Fn4284
func Fn4284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4362 github.com/goccy/linuxwasm2go/p6.Fn4362
func Fn4362(m *base.Module, l0 int64)
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p4.Fn4364
func Fn4364(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p4.Fn4366
func Fn4366(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p6.Fn4370
func Fn4370(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p6.Fn4373
func Fn4373(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p4.Fn4376
func Fn4376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4451 github.com/goccy/linuxwasm2go/p3.Fn4451
func Fn4451(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p4.Fn4457
func Fn4457(m *base.Module, l0 int64)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p6.Fn4458
func Fn4458(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4462 github.com/goccy/linuxwasm2go/p6.Fn4462
func Fn4462(m *base.Module, l0 int64)
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p6.Fn4463
func Fn4463(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p6.Fn4464
func Fn4464(m *base.Module, l0 int64)
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p6.Fn4528
func Fn4528(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4529 github.com/goccy/linuxwasm2go/p3.Fn4529
func Fn4529(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p0.Fn4531
func Fn4531(m *base.Module, l0 int64)
//go:linkname Fn4533 github.com/goccy/linuxwasm2go/p6.Fn4533
func Fn4533(m *base.Module, l0 int64)
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p0.Fn4534
func Fn4534(m *base.Module, l0 int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p6.Fn4537
func Fn4537(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4542 github.com/goccy/linuxwasm2go/p6.Fn4542
func Fn4542(m *base.Module, l0 int64)
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p6.Fn4543
func Fn4543(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p6.Fn4548
func Fn4548(m *base.Module, l0 int64)
//go:linkname Fn4549 github.com/goccy/linuxwasm2go/p6.Fn4549
func Fn4549(m *base.Module, l0 int64) int64
//go:linkname Fn4558 github.com/goccy/linuxwasm2go/p6.Fn4558
func Fn4558(m *base.Module, l0 int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p6.Fn4559
func Fn4559(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4560 github.com/goccy/linuxwasm2go/p4.Fn4560
func Fn4560(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4566 github.com/goccy/linuxwasm2go/p0.Fn4566
func Fn4566(m *base.Module, l0 int64)
//go:linkname Fn4576 github.com/goccy/linuxwasm2go/p6.Fn4576
func Fn4576(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p6.Fn4588
func Fn4588(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4592 github.com/goccy/linuxwasm2go/p6.Fn4592
func Fn4592(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4608 github.com/goccy/linuxwasm2go/p6.Fn4608
func Fn4608(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4609 github.com/goccy/linuxwasm2go/p6.Fn4609
func Fn4609(m *base.Module, l0 int64)
//go:linkname Fn4612 github.com/goccy/linuxwasm2go/p6.Fn4612
func Fn4612(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4618 github.com/goccy/linuxwasm2go/p3.Fn4618
func Fn4618(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4619 github.com/goccy/linuxwasm2go/p6.Fn4619
func Fn4619(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4620 github.com/goccy/linuxwasm2go/p6.Fn4620
func Fn4620(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4621 github.com/goccy/linuxwasm2go/p6.Fn4621
func Fn4621(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4640 github.com/goccy/linuxwasm2go/p3.Fn4640
func Fn4640(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4659 github.com/goccy/linuxwasm2go/p6.Fn4659
func Fn4659(m *base.Module, l0 int64)
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p6.Fn4669
func Fn4669(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p6.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4703 github.com/goccy/linuxwasm2go/p6.Fn4703
func Fn4703(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4704 github.com/goccy/linuxwasm2go/p2.Fn4704
func Fn4704(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4723 github.com/goccy/linuxwasm2go/p4.Fn4723
func Fn4723(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn4729 github.com/goccy/linuxwasm2go/p6.Fn4729
func Fn4729(m *base.Module, l0 int64) int32
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p6.Fn4731
func Fn4731(m *base.Module, l0 int64) int32
//go:linkname Fn4732 github.com/goccy/linuxwasm2go/p6.Fn4732
func Fn4732(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p6.Fn4733
func Fn4733(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p6.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4738 github.com/goccy/linuxwasm2go/p4.Fn4738
func Fn4738(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4739 github.com/goccy/linuxwasm2go/p6.Fn4739
func Fn4739(m *base.Module, l0 int64)
//go:linkname Fn4740 github.com/goccy/linuxwasm2go/p6.Fn4740
func Fn4740(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4743 github.com/goccy/linuxwasm2go/p4.Fn4743
func Fn4743(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4747 github.com/goccy/linuxwasm2go/p3.Fn4747
func Fn4747(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4748 github.com/goccy/linuxwasm2go/p0.Fn4748
func Fn4748(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4753 github.com/goccy/linuxwasm2go/p4.Fn4753
func Fn4753(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4754 github.com/goccy/linuxwasm2go/p6.Fn4754
func Fn4754(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4779 github.com/goccy/linuxwasm2go/p2.Fn4779
func Fn4779(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4783 github.com/goccy/linuxwasm2go/p4.Fn4783
func Fn4783(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn4810 github.com/goccy/linuxwasm2go/p4.Fn4810
func Fn4810(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4817 github.com/goccy/linuxwasm2go/p0.Fn4817
func Fn4817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int64
//go:linkname Fn4823 github.com/goccy/linuxwasm2go/p6.Fn4823
func Fn4823(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4828 github.com/goccy/linuxwasm2go/p6.Fn4828
func Fn4828(m *base.Module, l0 int64) int32
//go:linkname Fn4831 github.com/goccy/linuxwasm2go/p4.Fn4831
func Fn4831(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4836 github.com/goccy/linuxwasm2go/p4.Fn4836
func Fn4836(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4842 github.com/goccy/linuxwasm2go/p3.Fn4842
func Fn4842(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p0.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4850 github.com/goccy/linuxwasm2go/p3.Fn4850
func Fn4850(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p0.Fn4854
func Fn4854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4858 github.com/goccy/linuxwasm2go/p0.Fn4858
func Fn4858(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4859 github.com/goccy/linuxwasm2go/p6.Fn4859
func Fn4859(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4866 github.com/goccy/linuxwasm2go/p2.Fn4866
func Fn4866(m *base.Module, l0 int64) int32
//go:linkname Fn4876 github.com/goccy/linuxwasm2go/p3.Fn4876
func Fn4876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4885 github.com/goccy/linuxwasm2go/p6.Fn4885
func Fn4885(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p3.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4891 github.com/goccy/linuxwasm2go/p2.Fn4891
func Fn4891(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn4899 github.com/goccy/linuxwasm2go/p6.Fn4899
func Fn4899(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4946 github.com/goccy/linuxwasm2go/p2.Fn4946
func Fn4946(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn4949 github.com/goccy/linuxwasm2go/p3.Fn4949
func Fn4949(m *base.Module, l0 int64)
//go:linkname Fn4955 github.com/goccy/linuxwasm2go/p2.Fn4955
func Fn4955(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4957 github.com/goccy/linuxwasm2go/p2.Fn4957
func Fn4957(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p2.Fn4988
func Fn4988(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p4.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64)
//go:linkname Fn4992 github.com/goccy/linuxwasm2go/p4.Fn4992
func Fn4992(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5000 github.com/goccy/linuxwasm2go/p2.Fn5000
func Fn5000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5022 github.com/goccy/linuxwasm2go/p4.Fn5022
func Fn5022(m *base.Module, l0 int64) int32
//go:linkname Fn5026 github.com/goccy/linuxwasm2go/p3.Fn5026
func Fn5026(m *base.Module, l0 int64)
//go:linkname Fn5032 github.com/goccy/linuxwasm2go/p2.Fn5032
func Fn5032(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5045 github.com/goccy/linuxwasm2go/p6.Fn5045
func Fn5045(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5046 github.com/goccy/linuxwasm2go/p6.Fn5046
func Fn5046(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5047 github.com/goccy/linuxwasm2go/p6.Fn5047
func Fn5047(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn5048 github.com/goccy/linuxwasm2go/p6.Fn5048
func Fn5048(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5062 github.com/goccy/linuxwasm2go/p6.Fn5062
func Fn5062(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5063 github.com/goccy/linuxwasm2go/p4.Fn5063
func Fn5063(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p6.Fn5065
func Fn5065(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5068 github.com/goccy/linuxwasm2go/p6.Fn5068
func Fn5068(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn5071 github.com/goccy/linuxwasm2go/p6.Fn5071
func Fn5071(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5072 github.com/goccy/linuxwasm2go/p4.Fn5072
func Fn5072(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int64)
//go:linkname Fn5089 github.com/goccy/linuxwasm2go/p4.Fn5089
func Fn5089(m *base.Module, l0 int64)
//go:linkname Fn5133 github.com/goccy/linuxwasm2go/p4.Fn5133
func Fn5133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5135 github.com/goccy/linuxwasm2go/p0.Fn5135
func Fn5135(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5141 github.com/goccy/linuxwasm2go/p6.Fn5141
func Fn5141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5143 github.com/goccy/linuxwasm2go/p0.Fn5143
func Fn5143(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5148 github.com/goccy/linuxwasm2go/p0.Fn5148
func Fn5148(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5185 github.com/goccy/linuxwasm2go/p3.Fn5185
func Fn5185(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5186 github.com/goccy/linuxwasm2go/p4.Fn5186
func Fn5186(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5196 github.com/goccy/linuxwasm2go/p6.Fn5196
func Fn5196(m *base.Module, l0 int64)
//go:linkname Fn5198 github.com/goccy/linuxwasm2go/p2.Fn5198
func Fn5198(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5200 github.com/goccy/linuxwasm2go/p4.Fn5200
func Fn5200(m *base.Module, l0 int64) int32
//go:linkname Fn5201 github.com/goccy/linuxwasm2go/p4.Fn5201
func Fn5201(m *base.Module, l0 int64)
//go:linkname Fn5202 github.com/goccy/linuxwasm2go/p6.Fn5202
func Fn5202(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5203 github.com/goccy/linuxwasm2go/p6.Fn5203
func Fn5203(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5206 github.com/goccy/linuxwasm2go/p3.Fn5206
func Fn5206(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p4.Fn5207
func Fn5207(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p3.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p6.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5218 github.com/goccy/linuxwasm2go/p1.Fn5218
func Fn5218(m *base.Module, l0 int64)
//go:linkname Fn5226 github.com/goccy/linuxwasm2go/p4.Fn5226
func Fn5226(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5231 github.com/goccy/linuxwasm2go/p6.Fn5231
func Fn5231(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5232 github.com/goccy/linuxwasm2go/p6.Fn5232
func Fn5232(m *base.Module, l0 int64) int32
//go:linkname Fn5235 github.com/goccy/linuxwasm2go/p6.Fn5235
func Fn5235(m *base.Module, l0 int64) int32
//go:linkname Fn5241 github.com/goccy/linuxwasm2go/p4.Fn5241
func Fn5241(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5244 github.com/goccy/linuxwasm2go/p4.Fn5244
func Fn5244(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5259 github.com/goccy/linuxwasm2go/p3.Fn5259
func Fn5259(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5264 github.com/goccy/linuxwasm2go/p4.Fn5264
func Fn5264(m *base.Module, l0 int64)
//go:linkname Fn5272 github.com/goccy/linuxwasm2go/p3.Fn5272
func Fn5272(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5274 github.com/goccy/linuxwasm2go/p4.Fn5274
func Fn5274(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5280 github.com/goccy/linuxwasm2go/p4.Fn5280
func Fn5280(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p3.Fn5354
func Fn5354(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5357 github.com/goccy/linuxwasm2go/p4.Fn5357
func Fn5357(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5358 github.com/goccy/linuxwasm2go/p4.Fn5358
func Fn5358(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5364 github.com/goccy/linuxwasm2go/p3.Fn5364
func Fn5364(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5373 github.com/goccy/linuxwasm2go/p4.Fn5373
func Fn5373(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5375 github.com/goccy/linuxwasm2go/p2.Fn5375
func Fn5375(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5379 github.com/goccy/linuxwasm2go/p3.Fn5379
func Fn5379(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p3.Fn5380
func Fn5380(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p2.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn5404 github.com/goccy/linuxwasm2go/p4.Fn5404
func Fn5404(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p4.Fn5412
func Fn5412(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5440 github.com/goccy/linuxwasm2go/p6.Fn5440
func Fn5440(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5441 github.com/goccy/linuxwasm2go/p4.Fn5441
func Fn5441(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5444 github.com/goccy/linuxwasm2go/p6.Fn5444
func Fn5444(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5463 github.com/goccy/linuxwasm2go/p2.Fn5463
func Fn5463(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn5482 github.com/goccy/linuxwasm2go/p3.Fn5482
func Fn5482(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5491 github.com/goccy/linuxwasm2go/p4.Fn5491
func Fn5491(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5497 github.com/goccy/linuxwasm2go/p1.Fn5497
func Fn5497(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5511 github.com/goccy/linuxwasm2go/p3.Fn5511
func Fn5511(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5528 github.com/goccy/linuxwasm2go/p4.Fn5528
func Fn5528(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5554 github.com/goccy/linuxwasm2go/p6.Fn5554
func Fn5554(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5555 github.com/goccy/linuxwasm2go/p4.Fn5555
func Fn5555(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5571 github.com/goccy/linuxwasm2go/p6.Fn5571
func Fn5571(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5572 github.com/goccy/linuxwasm2go/p6.Fn5572
func Fn5572(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn5606 github.com/goccy/linuxwasm2go/p2.Fn5606
func Fn5606(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5650 github.com/goccy/linuxwasm2go/p4.Fn5650
func Fn5650(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5651 github.com/goccy/linuxwasm2go/p6.Fn5651
func Fn5651(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5696 github.com/goccy/linuxwasm2go/p3.Fn5696
func Fn5696(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5699 github.com/goccy/linuxwasm2go/p6.Fn5699
func Fn5699(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5701 github.com/goccy/linuxwasm2go/p3.Fn5701
func Fn5701(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5726 github.com/goccy/linuxwasm2go/p3.Fn5726
func Fn5726(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5729 github.com/goccy/linuxwasm2go/p6.Fn5729
func Fn5729(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5757 github.com/goccy/linuxwasm2go/p6.Fn5757
func Fn5757(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5759 github.com/goccy/linuxwasm2go/p6.Fn5759
func Fn5759(m *base.Module, l0 int64)
//go:linkname Fn5766 github.com/goccy/linuxwasm2go/p4.Fn5766
func Fn5766(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5769 github.com/goccy/linuxwasm2go/p6.Fn5769
func Fn5769(m *base.Module, l0 int64)
//go:linkname Fn5771 github.com/goccy/linuxwasm2go/p3.Fn5771
func Fn5771(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5778 github.com/goccy/linuxwasm2go/p2.Fn5778
func Fn5778(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5788 github.com/goccy/linuxwasm2go/p4.Fn5788
func Fn5788(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn5807 github.com/goccy/linuxwasm2go/p4.Fn5807
func Fn5807(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5808 github.com/goccy/linuxwasm2go/p4.Fn5808
func Fn5808(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5817 github.com/goccy/linuxwasm2go/p2.Fn5817
func Fn5817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5819 github.com/goccy/linuxwasm2go/p4.Fn5819
func Fn5819(m *base.Module, l0 int64)
//go:linkname Fn5825 github.com/goccy/linuxwasm2go/p3.Fn5825
func Fn5825(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn5856 github.com/goccy/linuxwasm2go/p4.Fn5856
func Fn5856(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64)
//go:linkname Fn5929 github.com/goccy/linuxwasm2go/p3.Fn5929
func Fn5929(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5931 github.com/goccy/linuxwasm2go/p3.Fn5931
func Fn5931(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5937 github.com/goccy/linuxwasm2go/p6.Fn5937
func Fn5937(m *base.Module, l0 int64)
//go:linkname Fn5938 github.com/goccy/linuxwasm2go/p6.Fn5938
func Fn5938(m *base.Module, l0 int64)
//go:linkname Fn5965 github.com/goccy/linuxwasm2go/p3.Fn5965
func Fn5965(m *base.Module, l0 int64) int32
//go:linkname Fn5969 github.com/goccy/linuxwasm2go/p3.Fn5969
func Fn5969(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn5975 github.com/goccy/linuxwasm2go/p6.Fn5975
func Fn5975(m *base.Module, l0 int64) int64
//go:linkname Fn5983 github.com/goccy/linuxwasm2go/p6.Fn5983
func Fn5983(m *base.Module, l0 int64) int32
//go:linkname Fn5985 github.com/goccy/linuxwasm2go/p6.Fn5985
func Fn5985(m *base.Module, l0 int64) int64
//go:linkname Fn6000 github.com/goccy/linuxwasm2go/p6.Fn6000
func Fn6000(m *base.Module, l0 int64) int64
//go:linkname Fn6001 github.com/goccy/linuxwasm2go/p6.Fn6001
func Fn6001(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6046 github.com/goccy/linuxwasm2go/p6.Fn6046
func Fn6046(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6054 github.com/goccy/linuxwasm2go/p3.Fn6054
func Fn6054(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6101 github.com/goccy/linuxwasm2go/p3.Fn6101
func Fn6101(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn6104 github.com/goccy/linuxwasm2go/p6.Fn6104
func Fn6104(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6113 github.com/goccy/linuxwasm2go/p4.Fn6113
func Fn6113(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6127 github.com/goccy/linuxwasm2go/p1.Fn6127
func Fn6127(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6139 github.com/goccy/linuxwasm2go/p3.Fn6139
func Fn6139(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6182 github.com/goccy/linuxwasm2go/p4.Fn6182
func Fn6182(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn6194 github.com/goccy/linuxwasm2go/p4.Fn6194
func Fn6194(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6241 github.com/goccy/linuxwasm2go/p3.Fn6241
func Fn6241(m *base.Module, l0 int64) int64
//go:linkname Fn6279 github.com/goccy/linuxwasm2go/p6.Fn6279
func Fn6279(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6299 github.com/goccy/linuxwasm2go/p4.Fn6299
func Fn6299(m *base.Module, l0 int64) int32
//go:linkname Fn6301 github.com/goccy/linuxwasm2go/p4.Fn6301
func Fn6301(m *base.Module, l0 int64) int32
//go:linkname Fn6302 github.com/goccy/linuxwasm2go/p4.Fn6302
func Fn6302(m *base.Module, l0 int64) int32
//go:linkname Fn6313 github.com/goccy/linuxwasm2go/p2.Fn6313
func Fn6313(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6319 github.com/goccy/linuxwasm2go/p6.Fn6319
func Fn6319(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6323 github.com/goccy/linuxwasm2go/p2.Fn6323
func Fn6323(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6324 github.com/goccy/linuxwasm2go/p2.Fn6324
func Fn6324(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6349 github.com/goccy/linuxwasm2go/p4.Fn6349
func Fn6349(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6351 github.com/goccy/linuxwasm2go/p3.Fn6351
func Fn6351(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6357 github.com/goccy/linuxwasm2go/p4.Fn6357
func Fn6357(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6358 github.com/goccy/linuxwasm2go/p0.Fn6358
func Fn6358(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6359 github.com/goccy/linuxwasm2go/p0.Fn6359
func Fn6359(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6362 github.com/goccy/linuxwasm2go/p0.Fn6362
func Fn6362(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6454 github.com/goccy/linuxwasm2go/p6.Fn6454
func Fn6454(m *base.Module, l0 int64)
//go:linkname Fn6468 github.com/goccy/linuxwasm2go/p6.Fn6468
func Fn6468(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6481 github.com/goccy/linuxwasm2go/p6.Fn6481
func Fn6481(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6484 github.com/goccy/linuxwasm2go/p6.Fn6484
func Fn6484(m *base.Module, l0 int64) int32
//go:linkname Fn6485 github.com/goccy/linuxwasm2go/p3.Fn6485
func Fn6485(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6488 github.com/goccy/linuxwasm2go/p6.Fn6488
func Fn6488(m *base.Module) int32
//go:linkname Fn6496 github.com/goccy/linuxwasm2go/p6.Fn6496
func Fn6496(m *base.Module, l0 int64)
//go:linkname Fn6500 github.com/goccy/linuxwasm2go/p6.Fn6500
func Fn6500(m *base.Module, l0 int64)
//go:linkname Fn6501 github.com/goccy/linuxwasm2go/p3.Fn6501
func Fn6501(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6521 github.com/goccy/linuxwasm2go/p1.Fn6521
func Fn6521(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6535 github.com/goccy/linuxwasm2go/p6.Fn6535
func Fn6535(m *base.Module, l0 int64) int64
//go:linkname Fn6546 github.com/goccy/linuxwasm2go/p6.Fn6546
func Fn6546(m *base.Module, l0 int64) int32
//go:linkname Fn6547 github.com/goccy/linuxwasm2go/p6.Fn6547
func Fn6547(m *base.Module, l0 int64) int32
//go:linkname Fn6548 github.com/goccy/linuxwasm2go/p6.Fn6548
func Fn6548(m *base.Module, l0 int64) int32
//go:linkname Fn6555 github.com/goccy/linuxwasm2go/p6.Fn6555
func Fn6555(m *base.Module, l0 int32) int64
//go:linkname Fn6556 github.com/goccy/linuxwasm2go/p3.Fn6556
func Fn6556(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6577 github.com/goccy/linuxwasm2go/p2.Fn6577
func Fn6577(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6591 github.com/goccy/linuxwasm2go/p6.Fn6591
func Fn6591(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6595 github.com/goccy/linuxwasm2go/p3.Fn6595
func Fn6595(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6596 github.com/goccy/linuxwasm2go/p0.Fn6596
func Fn6596(m *base.Module, l0 int32) int64
//go:linkname Fn6598 github.com/goccy/linuxwasm2go/p0.Fn6598
func Fn6598(m *base.Module, l0 int64)
//go:linkname Fn6599 github.com/goccy/linuxwasm2go/p0.Fn6599
func Fn6599(m *base.Module, l0 int64)
//go:linkname Fn6609 github.com/goccy/linuxwasm2go/p4.Fn6609
func Fn6609(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn6611 github.com/goccy/linuxwasm2go/p6.Fn6611
func Fn6611(m *base.Module, l0 int64) int32
//go:linkname Fn6620 github.com/goccy/linuxwasm2go/p4.Fn6620
func Fn6620(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn6635 github.com/goccy/linuxwasm2go/p2.Fn6635
func Fn6635(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6647 github.com/goccy/linuxwasm2go/p6.Fn6647
func Fn6647(m *base.Module, l0 int32) int32
//go:linkname Fn6653 github.com/goccy/linuxwasm2go/p6.Fn6653
func Fn6653(m *base.Module, l0 int64)
//go:linkname Fn6658 github.com/goccy/linuxwasm2go/p4.Fn6658
func Fn6658(m *base.Module, l0 int64)
//go:linkname Fn6660 github.com/goccy/linuxwasm2go/p0.Fn6660
func Fn6660(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p0.Fn6663
func Fn6663(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn6740 github.com/goccy/linuxwasm2go/p3.Fn6740
func Fn6740(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn6745 github.com/goccy/linuxwasm2go/p2.Fn6745
func Fn6745(m *base.Module, l0 int64) int32
//go:linkname Fn6763 github.com/goccy/linuxwasm2go/p3.Fn6763
func Fn6763(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6765 github.com/goccy/linuxwasm2go/p3.Fn6765
func Fn6765(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6766 github.com/goccy/linuxwasm2go/p4.Fn6766
func Fn6766(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6772 github.com/goccy/linuxwasm2go/p4.Fn6772
func Fn6772(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6774 github.com/goccy/linuxwasm2go/p6.Fn6774
func Fn6774(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6775 github.com/goccy/linuxwasm2go/p0.Fn6775
func Fn6775(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn6792 github.com/goccy/linuxwasm2go/p0.Fn6792
func Fn6792(m *base.Module, l0 int64)
//go:linkname Fn6795 github.com/goccy/linuxwasm2go/p6.Fn6795
func Fn6795(m *base.Module, l0 int64)
//go:linkname Fn6807 github.com/goccy/linuxwasm2go/p6.Fn6807
func Fn6807(m *base.Module, l0 int64)
//go:linkname Fn6810 github.com/goccy/linuxwasm2go/p4.Fn6810
func Fn6810(m *base.Module, l0 int64)
//go:linkname Fn6839 github.com/goccy/linuxwasm2go/p6.Fn6839
func Fn6839(m *base.Module, l0 int64)
//go:linkname Fn6843 github.com/goccy/linuxwasm2go/p6.Fn6843
func Fn6843(m *base.Module, l0 int64)
//go:linkname Fn6906 github.com/goccy/linuxwasm2go/p1.Fn6906
func Fn6906(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6923 github.com/goccy/linuxwasm2go/p6.Fn6923
func Fn6923(m *base.Module, l0 int64)
//go:linkname Fn6924 github.com/goccy/linuxwasm2go/p6.Fn6924
func Fn6924(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6952 github.com/goccy/linuxwasm2go/p4.Fn6952
func Fn6952(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6989 github.com/goccy/linuxwasm2go/p6.Fn6989
func Fn6989(m *base.Module, l0 int64) int32
//go:linkname Fn6996 github.com/goccy/linuxwasm2go/p6.Fn6996
func Fn6996(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn6997 github.com/goccy/linuxwasm2go/p6.Fn6997
func Fn6997(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7001 github.com/goccy/linuxwasm2go/p6.Fn7001
func Fn7001(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7010 github.com/goccy/linuxwasm2go/p6.Fn7010
func Fn7010(m *base.Module, l0 int64)
//go:linkname Fn7011 github.com/goccy/linuxwasm2go/p4.Fn7011
func Fn7011(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7022 github.com/goccy/linuxwasm2go/p3.Fn7022
func Fn7022(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7024 github.com/goccy/linuxwasm2go/p3.Fn7024
func Fn7024(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7026 github.com/goccy/linuxwasm2go/p6.Fn7026
func Fn7026(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7028 github.com/goccy/linuxwasm2go/p2.Fn7028
func Fn7028(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7035 github.com/goccy/linuxwasm2go/p0.Fn7035
func Fn7035(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7047 github.com/goccy/linuxwasm2go/p6.Fn7047
func Fn7047(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7048 github.com/goccy/linuxwasm2go/p6.Fn7048
func Fn7048(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7049 github.com/goccy/linuxwasm2go/p6.Fn7049
func Fn7049(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7050 github.com/goccy/linuxwasm2go/p6.Fn7050
func Fn7050(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7053 github.com/goccy/linuxwasm2go/p6.Fn7053
func Fn7053(m *base.Module, l0 int64) int64
//go:linkname Fn7061 github.com/goccy/linuxwasm2go/p0.Fn7061
func Fn7061(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7063 github.com/goccy/linuxwasm2go/p6.Fn7063
func Fn7063(m *base.Module, l0 int64)
//go:linkname Fn7064 github.com/goccy/linuxwasm2go/p3.Fn7064
func Fn7064(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7067 github.com/goccy/linuxwasm2go/p0.Fn7067
func Fn7067(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7068 github.com/goccy/linuxwasm2go/p6.Fn7068
func Fn7068(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7072 github.com/goccy/linuxwasm2go/p4.Fn7072
func Fn7072(m *base.Module, l0 int64) int64
//go:linkname Fn7075 github.com/goccy/linuxwasm2go/p3.Fn7075
func Fn7075(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn7104 github.com/goccy/linuxwasm2go/p4.Fn7104
func Fn7104(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int32
//go:linkname Fn7105 github.com/goccy/linuxwasm2go/p6.Fn7105
func Fn7105(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn7108 github.com/goccy/linuxwasm2go/p6.Fn7108
func Fn7108(m *base.Module, l0 int64) int64
//go:linkname Fn7116 github.com/goccy/linuxwasm2go/p0.Fn7116
func Fn7116(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7117 github.com/goccy/linuxwasm2go/p6.Fn7117
func Fn7117(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7118 github.com/goccy/linuxwasm2go/p6.Fn7118
func Fn7118(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7119 github.com/goccy/linuxwasm2go/p6.Fn7119
func Fn7119(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7120 github.com/goccy/linuxwasm2go/p6.Fn7120
func Fn7120(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7122 github.com/goccy/linuxwasm2go/p6.Fn7122
func Fn7122(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7132 github.com/goccy/linuxwasm2go/p6.Fn7132
func Fn7132(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7137 github.com/goccy/linuxwasm2go/p6.Fn7137
func Fn7137(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7138 github.com/goccy/linuxwasm2go/p2.Fn7138
func Fn7138(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7140 github.com/goccy/linuxwasm2go/p3.Fn7140
func Fn7140(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7143 github.com/goccy/linuxwasm2go/p6.Fn7143
func Fn7143(m *base.Module, l0 int64) int64
//go:linkname Fn7150 github.com/goccy/linuxwasm2go/p4.Fn7150
func Fn7150(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7175 github.com/goccy/linuxwasm2go/p4.Fn7175
func Fn7175(m *base.Module, l0 int64)
//go:linkname Fn7188 github.com/goccy/linuxwasm2go/p4.Fn7188
func Fn7188(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7202 github.com/goccy/linuxwasm2go/p2.Fn7202
func Fn7202(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7204 github.com/goccy/linuxwasm2go/p6.Fn7204
func Fn7204(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn7209 github.com/goccy/linuxwasm2go/p6.Fn7209
func Fn7209(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7212 github.com/goccy/linuxwasm2go/p0.Fn7212
func Fn7212(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7213 github.com/goccy/linuxwasm2go/p0.Fn7213
func Fn7213(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7214 github.com/goccy/linuxwasm2go/p6.Fn7214
func Fn7214(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7216 github.com/goccy/linuxwasm2go/p6.Fn7216
func Fn7216(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7217 github.com/goccy/linuxwasm2go/p6.Fn7217
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn7220 github.com/goccy/linuxwasm2go/p6.Fn7220
func Fn7220(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn7225 github.com/goccy/linuxwasm2go/p6.Fn7225
func Fn7225(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7229 github.com/goccy/linuxwasm2go/p6.Fn7229
func Fn7229(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7239 github.com/goccy/linuxwasm2go/p3.Fn7239
func Fn7239(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7289 github.com/goccy/linuxwasm2go/p6.Fn7289
func Fn7289(m *base.Module, l0 int64)
//go:linkname Fn7303 github.com/goccy/linuxwasm2go/p1.Fn7303
func Fn7303(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7305 github.com/goccy/linuxwasm2go/p4.Fn7305
func Fn7305(m *base.Module, l0 int64) int32
//go:linkname Fn7306 github.com/goccy/linuxwasm2go/p6.Fn7306
func Fn7306(m *base.Module, l0 int64)
//go:linkname Fn7309 github.com/goccy/linuxwasm2go/p3.Fn7309
func Fn7309(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7311 github.com/goccy/linuxwasm2go/p4.Fn7311
func Fn7311(m *base.Module, l0 int64) int32
//go:linkname Fn7312 github.com/goccy/linuxwasm2go/p4.Fn7312
func Fn7312(m *base.Module, l0 int64) int64
//go:linkname Fn7342 github.com/goccy/linuxwasm2go/p0.Fn7342
func Fn7342(m *base.Module, l0 int64)
//go:linkname Fn7344 github.com/goccy/linuxwasm2go/p6.Fn7344
func Fn7344(m *base.Module, l0 int64)
//go:linkname Fn7362 github.com/goccy/linuxwasm2go/p6.Fn7362
func Fn7362(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7363 github.com/goccy/linuxwasm2go/p4.Fn7363
func Fn7363(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7365 github.com/goccy/linuxwasm2go/p3.Fn7365
func Fn7365(m *base.Module, l0 int64) int32
//go:linkname Fn7387 github.com/goccy/linuxwasm2go/p4.Fn7387
func Fn7387(m *base.Module, l0 int64) int64
//go:linkname Fn7396 github.com/goccy/linuxwasm2go/p6.Fn7396
func Fn7396(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7404 github.com/goccy/linuxwasm2go/p6.Fn7404
func Fn7404(m *base.Module, l0 int64) int32
//go:linkname Fn7405 github.com/goccy/linuxwasm2go/p6.Fn7405
func Fn7405(m *base.Module, l0 int64) int32
//go:linkname Fn7406 github.com/goccy/linuxwasm2go/p6.Fn7406
func Fn7406(m *base.Module, l0 int64)
//go:linkname Fn7470 github.com/goccy/linuxwasm2go/p6.Fn7470
func Fn7470(m *base.Module, l0 int64) int64
//go:linkname Fn7607 github.com/goccy/linuxwasm2go/p3.Fn7607
func Fn7607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7644 github.com/goccy/linuxwasm2go/p0.Fn7644
func Fn7644(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7645 github.com/goccy/linuxwasm2go/p0.Fn7645
func Fn7645(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7648 github.com/goccy/linuxwasm2go/p0.Fn7648
func Fn7648(m *base.Module) int32
//go:linkname Fn7650 github.com/goccy/linuxwasm2go/p0.Fn7650
func Fn7650(m *base.Module, l0 int32) int32
//go:linkname Fn7655 github.com/goccy/linuxwasm2go/p4.Fn7655
func Fn7655(m *base.Module, l0 int64)
//go:linkname Fn7657 github.com/goccy/linuxwasm2go/p6.Fn7657
func Fn7657(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7658 github.com/goccy/linuxwasm2go/p4.Fn7658
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32)
//go:linkname Fn7685 github.com/goccy/linuxwasm2go/p6.Fn7685
func Fn7685(m *base.Module, l0 int64)
//go:linkname Fn7686 github.com/goccy/linuxwasm2go/p6.Fn7686
func Fn7686(m *base.Module, l0 int64)
//go:linkname Fn7688 github.com/goccy/linuxwasm2go/p4.Fn7688
func Fn7688(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7691 github.com/goccy/linuxwasm2go/p4.Fn7691
func Fn7691(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7696 github.com/goccy/linuxwasm2go/p2.Fn7696
func Fn7696(m *base.Module, l0 int64) int32
//go:linkname Fn7697 github.com/goccy/linuxwasm2go/p6.Fn7697
func Fn7697(m *base.Module, l0 int64) int32
//go:linkname Fn7713 github.com/goccy/linuxwasm2go/p4.Fn7713
func Fn7713(m *base.Module, l0 int64)
//go:linkname Fn7715 github.com/goccy/linuxwasm2go/p6.Fn7715
func Fn7715(m *base.Module, l0 int64) int64
//go:linkname Fn7717 github.com/goccy/linuxwasm2go/p6.Fn7717
func Fn7717(m *base.Module, l0 int64)
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p6.Fn7735
func Fn7735(m *base.Module, l0 int64)
//go:linkname Fn7740 github.com/goccy/linuxwasm2go/p6.Fn7740
func Fn7740(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7741 github.com/goccy/linuxwasm2go/p6.Fn7741
func Fn7741(m *base.Module, l0 int64)
//go:linkname Fn7748 github.com/goccy/linuxwasm2go/p6.Fn7748
func Fn7748(m *base.Module, l0 int64)
//go:linkname Fn7765 github.com/goccy/linuxwasm2go/p6.Fn7765
func Fn7765(m *base.Module, l0 int64)
//go:linkname Fn7796 github.com/goccy/linuxwasm2go/p4.Fn7796
func Fn7796(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7806 github.com/goccy/linuxwasm2go/p6.Fn7806
func Fn7806(m *base.Module, l0 int64)
//go:linkname Fn7812 github.com/goccy/linuxwasm2go/p3.Fn7812
func Fn7812(m *base.Module, l0 int64)
//go:linkname Fn7820 github.com/goccy/linuxwasm2go/p4.Fn7820
func Fn7820(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7824 github.com/goccy/linuxwasm2go/p2.Fn7824
func Fn7824(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7843 github.com/goccy/linuxwasm2go/p6.Fn7843
func Fn7843(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7846 github.com/goccy/linuxwasm2go/p6.Fn7846
func Fn7846(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7848 github.com/goccy/linuxwasm2go/p4.Fn7848
func Fn7848(m *base.Module, l0 int64) int64
//go:linkname Fn7854 github.com/goccy/linuxwasm2go/p6.Fn7854
func Fn7854(m *base.Module, l0 int64)
//go:linkname Fn7855 github.com/goccy/linuxwasm2go/p6.Fn7855
func Fn7855(m *base.Module, l0 int64)
//go:linkname Fn7874 github.com/goccy/linuxwasm2go/p6.Fn7874
func Fn7874(m *base.Module, l0 int64) int64
//go:linkname Fn7890 github.com/goccy/linuxwasm2go/p4.Fn7890
func Fn7890(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7891 github.com/goccy/linuxwasm2go/p3.Fn7891
func Fn7891(m *base.Module, l0 int64)
//go:linkname Fn7897 github.com/goccy/linuxwasm2go/p6.Fn7897
func Fn7897(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7902 github.com/goccy/linuxwasm2go/p6.Fn7902
func Fn7902(m *base.Module, l0 int64)
//go:linkname Fn7903 github.com/goccy/linuxwasm2go/p6.Fn7903
func Fn7903(m *base.Module, l0 int64)
//go:linkname Fn7908 github.com/goccy/linuxwasm2go/p3.Fn7908
func Fn7908(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn7916 github.com/goccy/linuxwasm2go/p4.Fn7916
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn7930 github.com/goccy/linuxwasm2go/p4.Fn7930
func Fn7930(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7933 github.com/goccy/linuxwasm2go/p6.Fn7933
func Fn7933(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7943 github.com/goccy/linuxwasm2go/p6.Fn7943
func Fn7943(m *base.Module, l0 int64)
//go:linkname Fn7964 github.com/goccy/linuxwasm2go/p6.Fn7964
func Fn7964(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7976 github.com/goccy/linuxwasm2go/p6.Fn7976
func Fn7976(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7977 github.com/goccy/linuxwasm2go/p6.Fn7977
func Fn7977(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn7990 github.com/goccy/linuxwasm2go/p6.Fn7990
func Fn7990(m *base.Module, l0 int64)
//go:linkname Fn8003 github.com/goccy/linuxwasm2go/p6.Fn8003
func Fn8003(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8004 github.com/goccy/linuxwasm2go/p4.Fn8004
func Fn8004(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8006 github.com/goccy/linuxwasm2go/p6.Fn8006
func Fn8006(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8009 github.com/goccy/linuxwasm2go/p6.Fn8009
func Fn8009(m *base.Module, l0 int64)
//go:linkname Fn8018 github.com/goccy/linuxwasm2go/p3.Fn8018
func Fn8018(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8045 github.com/goccy/linuxwasm2go/p4.Fn8045
func Fn8045(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn8069 github.com/goccy/linuxwasm2go/p6.Fn8069
func Fn8069(m *base.Module, l0 int64)
//go:linkname Fn8076 github.com/goccy/linuxwasm2go/p4.Fn8076
func Fn8076(m *base.Module, l0 int64)
//go:linkname Fn8134 github.com/goccy/linuxwasm2go/p4.Fn8134
func Fn8134(m *base.Module, l0 int64) int32
//go:linkname Fn8182 github.com/goccy/linuxwasm2go/p6.Fn8182
func Fn8182(m *base.Module) int64
//go:linkname Fn8183 github.com/goccy/linuxwasm2go/p6.Fn8183
func Fn8183(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8186 github.com/goccy/linuxwasm2go/p6.Fn8186
func Fn8186(m *base.Module, l0 int64)
//go:linkname Fn8191 github.com/goccy/linuxwasm2go/p6.Fn8191
func Fn8191(m *base.Module, l0 int64) int32
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p3.Fn8211
func Fn8211(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8238 github.com/goccy/linuxwasm2go/p6.Fn8238
func Fn8238(m *base.Module, l0 int64)
//go:linkname Fn8242 github.com/goccy/linuxwasm2go/p2.Fn8242
func Fn8242(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8257 github.com/goccy/linuxwasm2go/p6.Fn8257
func Fn8257(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p6.Fn8288
func Fn8288(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p1.Fn8290
func Fn8290(m *base.Module, l0 int64) int32
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p6.Fn8291
func Fn8291(m *base.Module, l0 int64) int64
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
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p6.Fn8321
func Fn8321(m *base.Module, l0 int64)
//go:linkname Fn8324 github.com/goccy/linuxwasm2go/p6.Fn8324
func Fn8324(m *base.Module, l0 int64) int32
//go:linkname Fn8328 github.com/goccy/linuxwasm2go/p6.Fn8328
func Fn8328(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8332 github.com/goccy/linuxwasm2go/p6.Fn8332
func Fn8332(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p6.Fn8366
func Fn8366(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8368 github.com/goccy/linuxwasm2go/p1.Fn8368
func Fn8368(m *base.Module, l0 int64)
//go:linkname Fn8372 github.com/goccy/linuxwasm2go/p4.Fn8372
func Fn8372(m *base.Module, l0 int64) int32
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p6.Fn8375
func Fn8375(m *base.Module, l0 int64)
//go:linkname Fn8402 github.com/goccy/linuxwasm2go/p1.Fn8402
func Fn8402(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8406 github.com/goccy/linuxwasm2go/p3.Fn8406
func Fn8406(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8411 github.com/goccy/linuxwasm2go/p2.Fn8411
func Fn8411(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8420 github.com/goccy/linuxwasm2go/p6.Fn8420
func Fn8420(m *base.Module)
//go:linkname Fn8423 github.com/goccy/linuxwasm2go/p3.Fn8423
func Fn8423(m *base.Module, l0 int64) int32
//go:linkname Fn8445 github.com/goccy/linuxwasm2go/p2.Fn8445
func Fn8445(m *base.Module, l0 int64) int64
//go:linkname Fn8466 github.com/goccy/linuxwasm2go/p4.Fn8466
func Fn8466(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8467 github.com/goccy/linuxwasm2go/p6.Fn8467
func Fn8467(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p6.Fn8468
func Fn8468(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8475 github.com/goccy/linuxwasm2go/p4.Fn8475
func Fn8475(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8509 github.com/goccy/linuxwasm2go/p6.Fn8509
func Fn8509(m *base.Module, l0 int64) int64
//go:linkname Fn8511 github.com/goccy/linuxwasm2go/p6.Fn8511
func Fn8511(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8567 github.com/goccy/linuxwasm2go/p4.Fn8567
func Fn8567(m *base.Module, l0 int32) int32
//go:linkname Fn8614 github.com/goccy/linuxwasm2go/p4.Fn8614
func Fn8614(m *base.Module, l0 int64) int64
//go:linkname Fn8617 github.com/goccy/linuxwasm2go/p6.Fn8617
func Fn8617(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn8619 github.com/goccy/linuxwasm2go/p6.Fn8619
func Fn8619(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8620 github.com/goccy/linuxwasm2go/p6.Fn8620
func Fn8620(m *base.Module, l0 int64) int32
//go:linkname Fn8621 github.com/goccy/linuxwasm2go/p6.Fn8621
func Fn8621(m *base.Module, l0 int64)
//go:linkname Fn8624 github.com/goccy/linuxwasm2go/p6.Fn8624
func Fn8624(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8625 github.com/goccy/linuxwasm2go/p6.Fn8625
func Fn8625(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn8642 github.com/goccy/linuxwasm2go/p6.Fn8642
func Fn8642(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8644 github.com/goccy/linuxwasm2go/p6.Fn8644
func Fn8644(m *base.Module) int64
//go:linkname Fn8646 github.com/goccy/linuxwasm2go/p6.Fn8646
func Fn8646(m *base.Module, l0 int32) int64
//go:linkname Fn8648 github.com/goccy/linuxwasm2go/p4.Fn8648
func Fn8648(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn8651 github.com/goccy/linuxwasm2go/p4.Fn8651
func Fn8651(m *base.Module, l0 int64)
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p6.Fn8669
func Fn8669(m *base.Module, l0 int64) int64
//go:linkname Fn8670 github.com/goccy/linuxwasm2go/p6.Fn8670
func Fn8670(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8673 github.com/goccy/linuxwasm2go/p6.Fn8673
func Fn8673(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8688 github.com/goccy/linuxwasm2go/p4.Fn8688
func Fn8688(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8701 github.com/goccy/linuxwasm2go/p3.Fn8701
func Fn8701(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8754 github.com/goccy/linuxwasm2go/p2.Fn8754
func Fn8754(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn8760 github.com/goccy/linuxwasm2go/p3.Fn8760
func Fn8760(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn8819 github.com/goccy/linuxwasm2go/p4.Fn8819
func Fn8819(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn8845 github.com/goccy/linuxwasm2go/p6.Fn8845
func Fn8845(m *base.Module, l0 int64)
//go:linkname Fn8848 github.com/goccy/linuxwasm2go/p6.Fn8848
func Fn8848(m *base.Module, l0 int64)
//go:linkname Fn8863 github.com/goccy/linuxwasm2go/p3.Fn8863
func Fn8863(m *base.Module, l0 int64)
//go:linkname Fn8865 github.com/goccy/linuxwasm2go/p2.Fn8865
func Fn8865(m *base.Module, l0 int64) int32
//go:linkname Fn8892 github.com/goccy/linuxwasm2go/p4.Fn8892
func Fn8892(m *base.Module, l0 int64)
//go:linkname Fn8895 github.com/goccy/linuxwasm2go/p6.Fn8895
func Fn8895(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p6.Fn8897
func Fn8897(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8912 github.com/goccy/linuxwasm2go/p6.Fn8912
func Fn8912(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn8913 github.com/goccy/linuxwasm2go/p6.Fn8913
func Fn8913(m *base.Module, l0 int64)
//go:linkname Fn8914 github.com/goccy/linuxwasm2go/p1.Fn8914
func Fn8914(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p6.Fn8916
func Fn8916(m *base.Module, l0 int64)
//go:linkname Fn8922 github.com/goccy/linuxwasm2go/p6.Fn8922
func Fn8922(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) int32
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p6.Fn8927
func Fn8927(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn8935 github.com/goccy/linuxwasm2go/p4.Fn8935
func Fn8935(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8938 github.com/goccy/linuxwasm2go/p3.Fn8938
func Fn8938(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9165 github.com/goccy/linuxwasm2go/p6.Fn9165
func Fn9165(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p4.Fn9178
func Fn9178(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9192 github.com/goccy/linuxwasm2go/p2.Fn9192
func Fn9192(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9214 github.com/goccy/linuxwasm2go/p4.Fn9214
func Fn9214(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9267 github.com/goccy/linuxwasm2go/p4.Fn9267
func Fn9267(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9317 github.com/goccy/linuxwasm2go/p6.Fn9317
func Fn9317(m *base.Module, l0 int64)
//go:linkname Fn9327 github.com/goccy/linuxwasm2go/p6.Fn9327
func Fn9327(m *base.Module, l0 int64)
//go:linkname Fn9370 github.com/goccy/linuxwasm2go/p4.Fn9370
func Fn9370(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9500 github.com/goccy/linuxwasm2go/p4.Fn9500
func Fn9500(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9537 github.com/goccy/linuxwasm2go/p6.Fn9537
func Fn9537(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9540 github.com/goccy/linuxwasm2go/p4.Fn9540
func Fn9540(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9541 github.com/goccy/linuxwasm2go/p6.Fn9541
func Fn9541(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9546 github.com/goccy/linuxwasm2go/p3.Fn9546
func Fn9546(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn9547 github.com/goccy/linuxwasm2go/p4.Fn9547
func Fn9547(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9549 github.com/goccy/linuxwasm2go/p2.Fn9549
func Fn9549(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn9554 github.com/goccy/linuxwasm2go/p6.Fn9554
func Fn9554(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9555 github.com/goccy/linuxwasm2go/p4.Fn9555
func Fn9555(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9564 github.com/goccy/linuxwasm2go/p3.Fn9564
func Fn9564(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p4.Fn9565
func Fn9565(m *base.Module, l0 int64)
//go:linkname Fn9571 github.com/goccy/linuxwasm2go/p4.Fn9571
func Fn9571(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9573 github.com/goccy/linuxwasm2go/p3.Fn9573
func Fn9573(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9583 github.com/goccy/linuxwasm2go/p6.Fn9583
func Fn9583(m *base.Module, l0 int64)
//go:linkname Fn9608 github.com/goccy/linuxwasm2go/p2.Fn9608
func Fn9608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn9664 github.com/goccy/linuxwasm2go/p6.Fn9664
func Fn9664(m *base.Module)
//go:linkname Fn9668 github.com/goccy/linuxwasm2go/p4.Fn9668
func Fn9668(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn9669 github.com/goccy/linuxwasm2go/p6.Fn9669
func Fn9669(m *base.Module, l0 int32)
//go:linkname Fn9693 github.com/goccy/linuxwasm2go/p6.Fn9693
func Fn9693(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9714 github.com/goccy/linuxwasm2go/p6.Fn9714
func Fn9714(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9718 github.com/goccy/linuxwasm2go/p6.Fn9718
func Fn9718(m *base.Module, l0 int64)
//go:linkname Fn9735 github.com/goccy/linuxwasm2go/p3.Fn9735
func Fn9735(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9736 github.com/goccy/linuxwasm2go/p6.Fn9736
func Fn9736(m *base.Module, l0 int64) int32
//go:linkname Fn9738 github.com/goccy/linuxwasm2go/p3.Fn9738
func Fn9738(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9740 github.com/goccy/linuxwasm2go/p6.Fn9740
func Fn9740(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9745 github.com/goccy/linuxwasm2go/p4.Fn9745
func Fn9745(m *base.Module, l0 int64)
//go:linkname Fn9747 github.com/goccy/linuxwasm2go/p6.Fn9747
func Fn9747(m *base.Module, l0 int64) int32
//go:linkname Fn9748 github.com/goccy/linuxwasm2go/p2.Fn9748
func Fn9748(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9759 github.com/goccy/linuxwasm2go/p2.Fn9759
func Fn9759(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9761 github.com/goccy/linuxwasm2go/p4.Fn9761
func Fn9761(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9762 github.com/goccy/linuxwasm2go/p6.Fn9762
func Fn9762(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9763 github.com/goccy/linuxwasm2go/p4.Fn9763
func Fn9763(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9767 github.com/goccy/linuxwasm2go/p6.Fn9767
func Fn9767(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9768 github.com/goccy/linuxwasm2go/p4.Fn9768
func Fn9768(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9807 github.com/goccy/linuxwasm2go/p3.Fn9807
func Fn9807(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9828 github.com/goccy/linuxwasm2go/p3.Fn9828
func Fn9828(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn9844 github.com/goccy/linuxwasm2go/p6.Fn9844
func Fn9844(m *base.Module, l0 int64)
//go:linkname Fn9846 github.com/goccy/linuxwasm2go/p6.Fn9846
func Fn9846(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9879 github.com/goccy/linuxwasm2go/p2.Fn9879
func Fn9879(m *base.Module, l0 int64) int32
//go:linkname Fn9909 github.com/goccy/linuxwasm2go/p6.Fn9909
func Fn9909(m *base.Module, l0 int64) int64
//go:linkname Fn9910 github.com/goccy/linuxwasm2go/p0.Fn9910
func Fn9910(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn9911 github.com/goccy/linuxwasm2go/p6.Fn9911
func Fn9911(m *base.Module, l0 int64)
//go:linkname Fn9915 github.com/goccy/linuxwasm2go/p3.Fn9915
func Fn9915(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9919 github.com/goccy/linuxwasm2go/p0.Fn9919
func Fn9919(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn9937 github.com/goccy/linuxwasm2go/p4.Fn9937
func Fn9937(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn9973 github.com/goccy/linuxwasm2go/p6.Fn9973
func Fn9973(m *base.Module, l0 int64)
//go:linkname Fn9974 github.com/goccy/linuxwasm2go/p4.Fn9974
func Fn9974(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9975 github.com/goccy/linuxwasm2go/p4.Fn9975
func Fn9975(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn9977 github.com/goccy/linuxwasm2go/p6.Fn9977
func Fn9977(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p0.Fn9978
func Fn9978(m *base.Module, l0 int64)
//go:linkname Fn9979 github.com/goccy/linuxwasm2go/p6.Fn9979
func Fn9979(m *base.Module, l0 int64) int64
//go:linkname Fn9980 github.com/goccy/linuxwasm2go/p6.Fn9980
func Fn9980(m *base.Module, l0 int64)
//go:linkname Fn9981 github.com/goccy/linuxwasm2go/p6.Fn9981
func Fn9981(m *base.Module, l0 int64)
//go:linkname Fn9984 github.com/goccy/linuxwasm2go/p1.Fn9984
func Fn9984(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn9987 github.com/goccy/linuxwasm2go/p2.Fn9987
func Fn9987(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9989 github.com/goccy/linuxwasm2go/p6.Fn9989
func Fn9989(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9991 github.com/goccy/linuxwasm2go/p0.Fn9991
func Fn9991(m *base.Module, l0 int64)
//go:linkname Fn9992 github.com/goccy/linuxwasm2go/p0.Fn9992
func Fn9992(m *base.Module, l0 int64)
//go:linkname Fn9993 github.com/goccy/linuxwasm2go/p0.Fn9993
func Fn9993(m *base.Module, l0 int64)
//go:linkname Fn9998 github.com/goccy/linuxwasm2go/p4.Fn9998
func Fn9998(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10005 github.com/goccy/linuxwasm2go/p4.Fn10005
func Fn10005(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10019 github.com/goccy/linuxwasm2go/p6.Fn10019
func Fn10019(m *base.Module, l0 int64)
//go:linkname Fn10022 github.com/goccy/linuxwasm2go/p6.Fn10022
func Fn10022(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10023 github.com/goccy/linuxwasm2go/p6.Fn10023
func Fn10023(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10025 github.com/goccy/linuxwasm2go/p4.Fn10025
func Fn10025(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10028 github.com/goccy/linuxwasm2go/p6.Fn10028
func Fn10028(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10029 github.com/goccy/linuxwasm2go/p6.Fn10029
func Fn10029(m *base.Module, l0 int64)
//go:linkname Fn10039 github.com/goccy/linuxwasm2go/p3.Fn10039
func Fn10039(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn10065 github.com/goccy/linuxwasm2go/p6.Fn10065
func Fn10065(m *base.Module, l0 int64) int32
//go:linkname Fn10067 github.com/goccy/linuxwasm2go/p0.Fn10067
func Fn10067(m *base.Module, l0 int64)
//go:linkname Fn10069 github.com/goccy/linuxwasm2go/p0.Fn10069
func Fn10069(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10078 github.com/goccy/linuxwasm2go/p0.Fn10078
func Fn10078(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn10088 github.com/goccy/linuxwasm2go/p3.Fn10088
func Fn10088(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn10091 github.com/goccy/linuxwasm2go/p0.Fn10091
func Fn10091(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10094 github.com/goccy/linuxwasm2go/p0.Fn10094
func Fn10094(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10097 github.com/goccy/linuxwasm2go/p0.Fn10097
func Fn10097(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10101 github.com/goccy/linuxwasm2go/p4.Fn10101
func Fn10101(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32, l7 int64) int32
//go:linkname Fn10107 github.com/goccy/linuxwasm2go/p6.Fn10107
func Fn10107(m *base.Module, l0 int64) int32
//go:linkname Fn10113 github.com/goccy/linuxwasm2go/p6.Fn10113
func Fn10113(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10126 github.com/goccy/linuxwasm2go/p0.Fn10126
func Fn10126(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10127 github.com/goccy/linuxwasm2go/p6.Fn10127
func Fn10127(m *base.Module, l0 int64) int64
//go:linkname Fn10128 github.com/goccy/linuxwasm2go/p0.Fn10128
func Fn10128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10131 github.com/goccy/linuxwasm2go/p6.Fn10131
func Fn10131(m *base.Module, l0 int64)
//go:linkname Fn10133 github.com/goccy/linuxwasm2go/p3.Fn10133
func Fn10133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10136 github.com/goccy/linuxwasm2go/p0.Fn10136
func Fn10136(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10141 github.com/goccy/linuxwasm2go/p0.Fn10141
func Fn10141(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10148 github.com/goccy/linuxwasm2go/p4.Fn10148
func Fn10148(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10149 github.com/goccy/linuxwasm2go/p6.Fn10149
func Fn10149(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10158 github.com/goccy/linuxwasm2go/p6.Fn10158
func Fn10158(m *base.Module, l0 int64)
//go:linkname Fn10161 github.com/goccy/linuxwasm2go/p6.Fn10161
func Fn10161(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10162 github.com/goccy/linuxwasm2go/p6.Fn10162
func Fn10162(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p0.Fn10181
func Fn10181(m *base.Module, l0 int64)
//go:linkname Fn10200 github.com/goccy/linuxwasm2go/p0.Fn10200
func Fn10200(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10217 github.com/goccy/linuxwasm2go/p6.Fn10217
func Fn10217(m *base.Module)
//go:linkname Fn10218 github.com/goccy/linuxwasm2go/p6.Fn10218
func Fn10218(m *base.Module, l0 int64) int32
//go:linkname Fn10222 github.com/goccy/linuxwasm2go/p6.Fn10222
func Fn10222(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10227 github.com/goccy/linuxwasm2go/p6.Fn10227
func Fn10227(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10234 github.com/goccy/linuxwasm2go/p6.Fn10234
func Fn10234(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10237 github.com/goccy/linuxwasm2go/p6.Fn10237
func Fn10237(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10242 github.com/goccy/linuxwasm2go/p4.Fn10242
func Fn10242(m *base.Module, l0 int64)
//go:linkname Fn10243 github.com/goccy/linuxwasm2go/p6.Fn10243
func Fn10243(m *base.Module, l0 int64)
//go:linkname Fn10244 github.com/goccy/linuxwasm2go/p6.Fn10244
func Fn10244(m *base.Module, l0 int64)
//go:linkname Fn10245 github.com/goccy/linuxwasm2go/p6.Fn10245
func Fn10245(m *base.Module, l0 int64) int64
//go:linkname Fn10246 github.com/goccy/linuxwasm2go/p2.Fn10246
func Fn10246(m *base.Module, l0 int64) int32
//go:linkname Fn10249 github.com/goccy/linuxwasm2go/p6.Fn10249
func Fn10249(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10253 github.com/goccy/linuxwasm2go/p6.Fn10253
func Fn10253(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10267 github.com/goccy/linuxwasm2go/p0.Fn10267
func Fn10267(m *base.Module, l0 int64)
//go:linkname Fn10270 github.com/goccy/linuxwasm2go/p6.Fn10270
func Fn10270(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10271 github.com/goccy/linuxwasm2go/p0.Fn10271
func Fn10271(m *base.Module, l0 int64) int64
//go:linkname Fn10275 github.com/goccy/linuxwasm2go/p0.Fn10275
func Fn10275(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10276 github.com/goccy/linuxwasm2go/p0.Fn10276
func Fn10276(m *base.Module, l0 int64) int32
//go:linkname Fn10281 github.com/goccy/linuxwasm2go/p2.Fn10281
func Fn10281(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10282 github.com/goccy/linuxwasm2go/p4.Fn10282
func Fn10282(m *base.Module, l0 int64)
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p6.Fn10285
func Fn10285(m *base.Module, l0 int64)
//go:linkname Fn10286 github.com/goccy/linuxwasm2go/p6.Fn10286
func Fn10286(m *base.Module, l0 int64)
//go:linkname Fn10289 github.com/goccy/linuxwasm2go/p4.Fn10289
func Fn10289(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn10295 github.com/goccy/linuxwasm2go/p4.Fn10295
func Fn10295(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10300 github.com/goccy/linuxwasm2go/p4.Fn10300
func Fn10300(m *base.Module, l0 int64)
//go:linkname Fn10311 github.com/goccy/linuxwasm2go/p4.Fn10311
func Fn10311(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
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
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p4.Fn10357
func Fn10357(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10376 github.com/goccy/linuxwasm2go/p6.Fn10376
func Fn10376(m *base.Module, l0 int64)
//go:linkname Fn10378 github.com/goccy/linuxwasm2go/p6.Fn10378
func Fn10378(m *base.Module, l0 int64)
//go:linkname Fn10386 github.com/goccy/linuxwasm2go/p3.Fn10386
func Fn10386(m *base.Module, l0 int64)
//go:linkname Fn10393 github.com/goccy/linuxwasm2go/p6.Fn10393
func Fn10393(m *base.Module, l0 int64)
//go:linkname Fn10394 github.com/goccy/linuxwasm2go/p0.Fn10394
func Fn10394(m *base.Module, l0 int64)
//go:linkname Fn10397 github.com/goccy/linuxwasm2go/p6.Fn10397
func Fn10397(m *base.Module, l0 int64)
//go:linkname Fn10403 github.com/goccy/linuxwasm2go/p6.Fn10403
func Fn10403(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10405 github.com/goccy/linuxwasm2go/p6.Fn10405
func Fn10405(m *base.Module, l0 int64)
//go:linkname Fn10406 github.com/goccy/linuxwasm2go/p6.Fn10406
func Fn10406(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn10407 github.com/goccy/linuxwasm2go/p4.Fn10407
func Fn10407(m *base.Module, l0 int64)
//go:linkname Fn10413 github.com/goccy/linuxwasm2go/p6.Fn10413
func Fn10413(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn10414 github.com/goccy/linuxwasm2go/p2.Fn10414
func Fn10414(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p6.Fn10420
func Fn10420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10421 github.com/goccy/linuxwasm2go/p3.Fn10421
func Fn10421(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p2.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10466 github.com/goccy/linuxwasm2go/p4.Fn10466
func Fn10466(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10472 github.com/goccy/linuxwasm2go/p6.Fn10472
func Fn10472(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10473 github.com/goccy/linuxwasm2go/p6.Fn10473
func Fn10473(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10480 github.com/goccy/linuxwasm2go/p6.Fn10480
func Fn10480(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn10483 github.com/goccy/linuxwasm2go/p6.Fn10483
func Fn10483(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p2.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int32
//go:linkname Fn10513 github.com/goccy/linuxwasm2go/p6.Fn10513
func Fn10513(m *base.Module, l0 int64) int32
//go:linkname Fn10528 github.com/goccy/linuxwasm2go/p0.Fn10528
func Fn10528(m *base.Module) int32
//go:linkname Fn10535 github.com/goccy/linuxwasm2go/p4.Fn10535
func Fn10535(m *base.Module, l0 int64)
//go:linkname Fn10538 github.com/goccy/linuxwasm2go/p0.Fn10538
func Fn10538(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10549 github.com/goccy/linuxwasm2go/p2.Fn10549
func Fn10549(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10755 github.com/goccy/linuxwasm2go/p4.Fn10755
func Fn10755(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn10756 github.com/goccy/linuxwasm2go/p4.Fn10756
func Fn10756(m *base.Module, l0 int64) int64
//go:linkname Fn10759 github.com/goccy/linuxwasm2go/p0.Fn10759
func Fn10759(m *base.Module, l0 int64)
//go:linkname Fn10760 github.com/goccy/linuxwasm2go/p4.Fn10760
func Fn10760(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn10763 github.com/goccy/linuxwasm2go/p6.Fn10763
func Fn10763(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10767 github.com/goccy/linuxwasm2go/p6.Fn10767
func Fn10767(m *base.Module, l0 int64)
//go:linkname Fn10768 github.com/goccy/linuxwasm2go/p6.Fn10768
func Fn10768(m *base.Module, l0 int64)
//go:linkname Fn10769 github.com/goccy/linuxwasm2go/p6.Fn10769
func Fn10769(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10770 github.com/goccy/linuxwasm2go/p6.Fn10770
func Fn10770(m *base.Module, l0 int64) int32
//go:linkname Fn10773 github.com/goccy/linuxwasm2go/p6.Fn10773
func Fn10773(m *base.Module, l0 int64) int32
//go:linkname Fn10793 github.com/goccy/linuxwasm2go/p3.Fn10793
func Fn10793(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10804 github.com/goccy/linuxwasm2go/p6.Fn10804
func Fn10804(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10808 github.com/goccy/linuxwasm2go/p3.Fn10808
func Fn10808(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10811 github.com/goccy/linuxwasm2go/p3.Fn10811
func Fn10811(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10827 github.com/goccy/linuxwasm2go/p0.Fn10827
func Fn10827(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10941 github.com/goccy/linuxwasm2go/p4.Fn10941
func Fn10941(m *base.Module, l0 int64) int64
//go:linkname Fn10942 github.com/goccy/linuxwasm2go/p0.Fn10942
func Fn10942(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10943 github.com/goccy/linuxwasm2go/p0.Fn10943
func Fn10943(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10946 github.com/goccy/linuxwasm2go/p3.Fn10946
func Fn10946(m *base.Module, l0 int64) int32
//go:linkname Fn10950 github.com/goccy/linuxwasm2go/p4.Fn10950
func Fn10950(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11007 github.com/goccy/linuxwasm2go/p0.Fn11007
func Fn11007(m *base.Module, l0 int64)
//go:linkname Fn11008 github.com/goccy/linuxwasm2go/p6.Fn11008
func Fn11008(m *base.Module, l0 int64)
//go:linkname Fn11009 github.com/goccy/linuxwasm2go/p6.Fn11009
func Fn11009(m *base.Module, l0 int64)
//go:linkname Fn11021 github.com/goccy/linuxwasm2go/p6.Fn11021
func Fn11021(m *base.Module, l0 int64)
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
//go:linkname Fn11063 github.com/goccy/linuxwasm2go/p4.Fn11063
func Fn11063(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11065 github.com/goccy/linuxwasm2go/p0.Fn11065
func Fn11065(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11066 github.com/goccy/linuxwasm2go/p4.Fn11066
func Fn11066(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11072 github.com/goccy/linuxwasm2go/p6.Fn11072
func Fn11072(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11101 github.com/goccy/linuxwasm2go/p4.Fn11101
func Fn11101(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11102 github.com/goccy/linuxwasm2go/p0.Fn11102
func Fn11102(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11125 github.com/goccy/linuxwasm2go/p3.Fn11125
func Fn11125(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11144 github.com/goccy/linuxwasm2go/p4.Fn11144
func Fn11144(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11150 github.com/goccy/linuxwasm2go/p6.Fn11150
func Fn11150(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11152 github.com/goccy/linuxwasm2go/p6.Fn11152
func Fn11152(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11153 github.com/goccy/linuxwasm2go/p6.Fn11153
func Fn11153(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11154 github.com/goccy/linuxwasm2go/p3.Fn11154
func Fn11154(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11155 github.com/goccy/linuxwasm2go/p0.Fn11155
func Fn11155(m *base.Module, l0 int64)
//go:linkname Fn11170 github.com/goccy/linuxwasm2go/p6.Fn11170
func Fn11170(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11172 github.com/goccy/linuxwasm2go/p6.Fn11172
func Fn11172(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11181 github.com/goccy/linuxwasm2go/p6.Fn11181
func Fn11181(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11183 github.com/goccy/linuxwasm2go/p6.Fn11183
func Fn11183(m *base.Module, l0 int64)
//go:linkname Fn11184 github.com/goccy/linuxwasm2go/p6.Fn11184
func Fn11184(m *base.Module, l0 int64)
//go:linkname Fn11187 github.com/goccy/linuxwasm2go/p6.Fn11187
func Fn11187(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11189 github.com/goccy/linuxwasm2go/p4.Fn11189
func Fn11189(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11191 github.com/goccy/linuxwasm2go/p2.Fn11191
func Fn11191(m *base.Module, l0 int64) int32
//go:linkname Fn11222 github.com/goccy/linuxwasm2go/p4.Fn11222
func Fn11222(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11225 github.com/goccy/linuxwasm2go/p6.Fn11225
func Fn11225(m *base.Module, l0 int64)
//go:linkname Fn11226 github.com/goccy/linuxwasm2go/p6.Fn11226
func Fn11226(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11249 github.com/goccy/linuxwasm2go/p6.Fn11249
func Fn11249(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11254 github.com/goccy/linuxwasm2go/p4.Fn11254
func Fn11254(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11257 github.com/goccy/linuxwasm2go/p4.Fn11257
func Fn11257(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11260 github.com/goccy/linuxwasm2go/p3.Fn11260
func Fn11260(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn11277 github.com/goccy/linuxwasm2go/p3.Fn11277
func Fn11277(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11290 github.com/goccy/linuxwasm2go/p2.Fn11290
func Fn11290(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11293 github.com/goccy/linuxwasm2go/p4.Fn11293
func Fn11293(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11298 github.com/goccy/linuxwasm2go/p4.Fn11298
func Fn11298(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11313 github.com/goccy/linuxwasm2go/p3.Fn11313
func Fn11313(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11322 github.com/goccy/linuxwasm2go/p6.Fn11322
func Fn11322(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11324 github.com/goccy/linuxwasm2go/p6.Fn11324
func Fn11324(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11330 github.com/goccy/linuxwasm2go/p4.Fn11330
func Fn11330(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11369 github.com/goccy/linuxwasm2go/p4.Fn11369
func Fn11369(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11399 github.com/goccy/linuxwasm2go/p4.Fn11399
func Fn11399(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn11409 github.com/goccy/linuxwasm2go/p3.Fn11409
func Fn11409(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64) int32
//go:linkname Fn11413 github.com/goccy/linuxwasm2go/p4.Fn11413
func Fn11413(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11418 github.com/goccy/linuxwasm2go/p3.Fn11418
func Fn11418(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64, l11 int32) int32
//go:linkname Fn11429 github.com/goccy/linuxwasm2go/p4.Fn11429
func Fn11429(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11453 github.com/goccy/linuxwasm2go/p4.Fn11453
func Fn11453(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64) int32
//go:linkname Fn11464 github.com/goccy/linuxwasm2go/p3.Fn11464
func Fn11464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11466 github.com/goccy/linuxwasm2go/p6.Fn11466
func Fn11466(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11467 github.com/goccy/linuxwasm2go/p3.Fn11467
func Fn11467(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11600 github.com/goccy/linuxwasm2go/p3.Fn11600
func Fn11600(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p3.Fn11603
func Fn11603(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11692 github.com/goccy/linuxwasm2go/p4.Fn11692
func Fn11692(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn11693 github.com/goccy/linuxwasm2go/p3.Fn11693
func Fn11693(m *base.Module, l0 int64)
//go:linkname Fn11728 github.com/goccy/linuxwasm2go/p6.Fn11728
func Fn11728(m *base.Module, l0 int64) int32
//go:linkname Fn11775 github.com/goccy/linuxwasm2go/p6.Fn11775
func Fn11775(m *base.Module, l0 int64)
//go:linkname Fn11779 github.com/goccy/linuxwasm2go/p3.Fn11779
func Fn11779(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11781 github.com/goccy/linuxwasm2go/p3.Fn11781
func Fn11781(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64)
//go:linkname Fn11783 github.com/goccy/linuxwasm2go/p6.Fn11783
func Fn11783(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11785 github.com/goccy/linuxwasm2go/p3.Fn11785
func Fn11785(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11827 github.com/goccy/linuxwasm2go/p3.Fn11827
func Fn11827(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11855 github.com/goccy/linuxwasm2go/p3.Fn11855
func Fn11855(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11862 github.com/goccy/linuxwasm2go/p6.Fn11862
func Fn11862(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11866 github.com/goccy/linuxwasm2go/p3.Fn11866
func Fn11866(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11871 github.com/goccy/linuxwasm2go/p2.Fn11871
func Fn11871(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11875 github.com/goccy/linuxwasm2go/p2.Fn11875
func Fn11875(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32
//go:linkname Fn11877 github.com/goccy/linuxwasm2go/p6.Fn11877
func Fn11877(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11881 github.com/goccy/linuxwasm2go/p4.Fn11881
func Fn11881(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn11887 github.com/goccy/linuxwasm2go/p4.Fn11887
func Fn11887(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11888 github.com/goccy/linuxwasm2go/p1.Fn11888
func Fn11888(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11891 github.com/goccy/linuxwasm2go/p2.Fn11891
func Fn11891(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn11899 github.com/goccy/linuxwasm2go/p4.Fn11899
func Fn11899(m *base.Module, l0 int64)
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p6.Fn11901
func Fn11901(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn11902 github.com/goccy/linuxwasm2go/p4.Fn11902
func Fn11902(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int64
//go:linkname Fn11905 github.com/goccy/linuxwasm2go/p6.Fn11905
func Fn11905(m *base.Module, l0 int64)
//go:linkname Fn11916 github.com/goccy/linuxwasm2go/p6.Fn11916
func Fn11916(m *base.Module, l0 int64)
//go:linkname Fn11933 github.com/goccy/linuxwasm2go/p6.Fn11933
func Fn11933(m *base.Module, l0 int64)
//go:linkname Fn11941 github.com/goccy/linuxwasm2go/p3.Fn11941
func Fn11941(m *base.Module, l0 int64)
//go:linkname Fn11970 github.com/goccy/linuxwasm2go/p2.Fn11970
func Fn11970(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p4.Fn11974
func Fn11974(m *base.Module, l0 int64)
//go:linkname Fn11997 github.com/goccy/linuxwasm2go/p4.Fn11997
func Fn11997(m *base.Module, l0 int64)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p4.Fn12001
func Fn12001(m *base.Module, l0 int64)
//go:linkname Fn12014 github.com/goccy/linuxwasm2go/p6.Fn12014
func Fn12014(m *base.Module, l0 int64)
//go:linkname Fn12034 github.com/goccy/linuxwasm2go/p3.Fn12034
func Fn12034(m *base.Module, l0 int64)
//go:linkname Fn12047 github.com/goccy/linuxwasm2go/p6.Fn12047
func Fn12047(m *base.Module, l0 int64)
//go:linkname Fn12053 github.com/goccy/linuxwasm2go/p3.Fn12053
func Fn12053(m *base.Module, l0 int64)
//go:linkname Fn12055 github.com/goccy/linuxwasm2go/p1.Fn12055
func Fn12055(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p6.Fn12056
func Fn12056(m *base.Module, l0 int64)
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p2.Fn12074
func Fn12074(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12092 github.com/goccy/linuxwasm2go/p3.Fn12092
func Fn12092(m *base.Module, l0 int64)
//go:linkname Fn12122 github.com/goccy/linuxwasm2go/p4.Fn12122
func Fn12122(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p3.Fn12132
func Fn12132(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12134 github.com/goccy/linuxwasm2go/p6.Fn12134
func Fn12134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12147 github.com/goccy/linuxwasm2go/p3.Fn12147
func Fn12147(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12152 github.com/goccy/linuxwasm2go/p4.Fn12152
func Fn12152(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12174 github.com/goccy/linuxwasm2go/p4.Fn12174
func Fn12174(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12179 github.com/goccy/linuxwasm2go/p4.Fn12179
func Fn12179(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12181 github.com/goccy/linuxwasm2go/p4.Fn12181
func Fn12181(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12257 github.com/goccy/linuxwasm2go/p2.Fn12257
func Fn12257(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12276 github.com/goccy/linuxwasm2go/p2.Fn12276
func Fn12276(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12289 github.com/goccy/linuxwasm2go/p6.Fn12289
func Fn12289(m *base.Module, l0 int64)
//go:linkname Fn12294 github.com/goccy/linuxwasm2go/p6.Fn12294
func Fn12294(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12297 github.com/goccy/linuxwasm2go/p4.Fn12297
func Fn12297(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32)
//go:linkname Fn12308 github.com/goccy/linuxwasm2go/p6.Fn12308
func Fn12308(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12316 github.com/goccy/linuxwasm2go/p4.Fn12316
func Fn12316(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12334 github.com/goccy/linuxwasm2go/p4.Fn12334
func Fn12334(m *base.Module, l0 int64)
//go:linkname Fn12372 github.com/goccy/linuxwasm2go/p4.Fn12372
func Fn12372(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12379 github.com/goccy/linuxwasm2go/p4.Fn12379
func Fn12379(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12381 github.com/goccy/linuxwasm2go/p4.Fn12381
func Fn12381(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12387 github.com/goccy/linuxwasm2go/p3.Fn12387
func Fn12387(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn12394 github.com/goccy/linuxwasm2go/p4.Fn12394
func Fn12394(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12441 github.com/goccy/linuxwasm2go/p3.Fn12441
func Fn12441(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int32)
//go:linkname Fn12448 github.com/goccy/linuxwasm2go/p3.Fn12448
func Fn12448(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12458 github.com/goccy/linuxwasm2go/p3.Fn12458
func Fn12458(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12463 github.com/goccy/linuxwasm2go/p3.Fn12463
func Fn12463(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12465 github.com/goccy/linuxwasm2go/p6.Fn12465
func Fn12465(m *base.Module, l0 int64)
//go:linkname Fn12480 github.com/goccy/linuxwasm2go/p4.Fn12480
func Fn12480(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12488 github.com/goccy/linuxwasm2go/p4.Fn12488
func Fn12488(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12516 github.com/goccy/linuxwasm2go/p3.Fn12516
func Fn12516(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12518 github.com/goccy/linuxwasm2go/p2.Fn12518
func Fn12518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12519 github.com/goccy/linuxwasm2go/p2.Fn12519
func Fn12519(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12556 github.com/goccy/linuxwasm2go/p4.Fn12556
func Fn12556(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12568 github.com/goccy/linuxwasm2go/p4.Fn12568
func Fn12568(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p4.Fn12590
func Fn12590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn12651 github.com/goccy/linuxwasm2go/p6.Fn12651
func Fn12651(m *base.Module, l0 int64)
//go:linkname Fn12658 github.com/goccy/linuxwasm2go/p3.Fn12658
func Fn12658(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn12699 github.com/goccy/linuxwasm2go/p6.Fn12699
func Fn12699(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12754 github.com/goccy/linuxwasm2go/p4.Fn12754
func Fn12754(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12755 github.com/goccy/linuxwasm2go/p6.Fn12755
func Fn12755(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12756 github.com/goccy/linuxwasm2go/p4.Fn12756
func Fn12756(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn12757 github.com/goccy/linuxwasm2go/p6.Fn12757
func Fn12757(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12758 github.com/goccy/linuxwasm2go/p6.Fn12758
func Fn12758(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12761 github.com/goccy/linuxwasm2go/p4.Fn12761
func Fn12761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12795 github.com/goccy/linuxwasm2go/p6.Fn12795
func Fn12795(m *base.Module, l0 int64)
//go:linkname Fn12796 github.com/goccy/linuxwasm2go/p4.Fn12796
func Fn12796(m *base.Module, l0 int64)
//go:linkname Fn12797 github.com/goccy/linuxwasm2go/p6.Fn12797
func Fn12797(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12798 github.com/goccy/linuxwasm2go/p6.Fn12798
func Fn12798(m *base.Module, l0 int64)
//go:linkname Fn12800 github.com/goccy/linuxwasm2go/p4.Fn12800
func Fn12800(m *base.Module, l0 int64)
//go:linkname Fn12803 github.com/goccy/linuxwasm2go/p6.Fn12803
func Fn12803(m *base.Module, l0 int64)
//go:linkname Fn12827 github.com/goccy/linuxwasm2go/p6.Fn12827
func Fn12827(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn12828 github.com/goccy/linuxwasm2go/p4.Fn12828
func Fn12828(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn12830 github.com/goccy/linuxwasm2go/p6.Fn12830
func Fn12830(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn12833 github.com/goccy/linuxwasm2go/p3.Fn12833
func Fn12833(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12834 github.com/goccy/linuxwasm2go/p3.Fn12834
func Fn12834(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn12847 github.com/goccy/linuxwasm2go/p3.Fn12847
func Fn12847(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12938 github.com/goccy/linuxwasm2go/p6.Fn12938
func Fn12938(m *base.Module, l0 int64)
//go:linkname Fn12942 github.com/goccy/linuxwasm2go/p3.Fn12942
func Fn12942(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12960 github.com/goccy/linuxwasm2go/p4.Fn12960
func Fn12960(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p6.Fn12963
func Fn12963(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12964 github.com/goccy/linuxwasm2go/p6.Fn12964
func Fn12964(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn12974 github.com/goccy/linuxwasm2go/p6.Fn12974
func Fn12974(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12977 github.com/goccy/linuxwasm2go/p6.Fn12977
func Fn12977(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12984 github.com/goccy/linuxwasm2go/p6.Fn12984
func Fn12984(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12992 github.com/goccy/linuxwasm2go/p6.Fn12992
func Fn12992(m *base.Module, l0 int64)
//go:linkname Fn12993 github.com/goccy/linuxwasm2go/p6.Fn12993
func Fn12993(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12998 github.com/goccy/linuxwasm2go/p6.Fn12998
func Fn12998(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13007 github.com/goccy/linuxwasm2go/p4.Fn13007
func Fn13007(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13017 github.com/goccy/linuxwasm2go/p6.Fn13017
func Fn13017(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13022 github.com/goccy/linuxwasm2go/p4.Fn13022
func Fn13022(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64)
//go:linkname Fn13025 github.com/goccy/linuxwasm2go/p6.Fn13025
func Fn13025(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13029 github.com/goccy/linuxwasm2go/p4.Fn13029
func Fn13029(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13035 github.com/goccy/linuxwasm2go/p2.Fn13035
func Fn13035(m *base.Module, l0 int64)
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p3.Fn13038
func Fn13038(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13046 github.com/goccy/linuxwasm2go/p2.Fn13046
func Fn13046(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13065 github.com/goccy/linuxwasm2go/p4.Fn13065
func Fn13065(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13080 github.com/goccy/linuxwasm2go/p6.Fn13080
func Fn13080(m *base.Module, l0 int64)
//go:linkname Fn13084 github.com/goccy/linuxwasm2go/p4.Fn13084
func Fn13084(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn13234 github.com/goccy/linuxwasm2go/p3.Fn13234
func Fn13234(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int64)
//go:linkname Fn13258 github.com/goccy/linuxwasm2go/p6.Fn13258
func Fn13258(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13259 github.com/goccy/linuxwasm2go/p4.Fn13259
func Fn13259(m *base.Module, l0 int64) int32
//go:linkname Fn13265 github.com/goccy/linuxwasm2go/p6.Fn13265
func Fn13265(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p6.Fn13277
func Fn13277(m *base.Module, l0 int64) int32
//go:linkname Fn13289 github.com/goccy/linuxwasm2go/p2.Fn13289
func Fn13289(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32, l9 int64, l10 int32, l11 int64)
//go:linkname Fn13478 github.com/goccy/linuxwasm2go/p6.Fn13478
func Fn13478(m *base.Module, l0 int64) int32
//go:linkname Fn13479 github.com/goccy/linuxwasm2go/p6.Fn13479
func Fn13479(m *base.Module, l0 int64) int32
//go:linkname Fn13484 github.com/goccy/linuxwasm2go/p4.Fn13484
func Fn13484(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p4.Fn13512
func Fn13512(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13516 github.com/goccy/linuxwasm2go/p4.Fn13516
func Fn13516(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13518 github.com/goccy/linuxwasm2go/p4.Fn13518
func Fn13518(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p2.Fn13525
func Fn13525(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13527 github.com/goccy/linuxwasm2go/p3.Fn13527
func Fn13527(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13529 github.com/goccy/linuxwasm2go/p4.Fn13529
func Fn13529(m *base.Module, l0 int64)
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p3.Fn13542
func Fn13542(m *base.Module, l0 int64)
//go:linkname Fn13565 github.com/goccy/linuxwasm2go/p3.Fn13565
func Fn13565(m *base.Module, l0 int64)
//go:linkname Fn13601 github.com/goccy/linuxwasm2go/p6.Fn13601
func Fn13601(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13602 github.com/goccy/linuxwasm2go/p4.Fn13602
func Fn13602(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13604 github.com/goccy/linuxwasm2go/p2.Fn13604
func Fn13604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13609 github.com/goccy/linuxwasm2go/p4.Fn13609
func Fn13609(m *base.Module, l0 int64)
//go:linkname Fn13611 github.com/goccy/linuxwasm2go/p4.Fn13611
func Fn13611(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13615 github.com/goccy/linuxwasm2go/p4.Fn13615
func Fn13615(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13637 github.com/goccy/linuxwasm2go/p6.Fn13637
func Fn13637(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13638 github.com/goccy/linuxwasm2go/p6.Fn13638
func Fn13638(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13642 github.com/goccy/linuxwasm2go/p6.Fn13642
func Fn13642(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn13644 github.com/goccy/linuxwasm2go/p6.Fn13644
func Fn13644(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn13645 github.com/goccy/linuxwasm2go/p6.Fn13645
func Fn13645(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13646 github.com/goccy/linuxwasm2go/p6.Fn13646
func Fn13646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn13648 github.com/goccy/linuxwasm2go/p6.Fn13648
func Fn13648(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn13649 github.com/goccy/linuxwasm2go/p6.Fn13649
func Fn13649(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn13652 github.com/goccy/linuxwasm2go/p6.Fn13652
func Fn13652(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn13669 github.com/goccy/linuxwasm2go/p4.Fn13669
func Fn13669(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn13670 github.com/goccy/linuxwasm2go/p6.Fn13670
func Fn13670(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn13672 github.com/goccy/linuxwasm2go/p6.Fn13672
func Fn13672(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn13673 github.com/goccy/linuxwasm2go/p4.Fn13673
func Fn13673(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn13679 github.com/goccy/linuxwasm2go/p6.Fn13679
func Fn13679(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13687 github.com/goccy/linuxwasm2go/p6.Fn13687
func Fn13687(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13691 github.com/goccy/linuxwasm2go/p2.Fn13691
func Fn13691(m *base.Module, l0 int64) int32
//go:linkname Fn13693 github.com/goccy/linuxwasm2go/p6.Fn13693
func Fn13693(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13694 github.com/goccy/linuxwasm2go/p6.Fn13694
func Fn13694(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13695 github.com/goccy/linuxwasm2go/p6.Fn13695
func Fn13695(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p4.Fn13697
func Fn13697(m *base.Module, l0 int64) int32
//go:linkname Fn13704 github.com/goccy/linuxwasm2go/p3.Fn13704
func Fn13704(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13705 github.com/goccy/linuxwasm2go/p6.Fn13705
func Fn13705(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13714 github.com/goccy/linuxwasm2go/p4.Fn13714
func Fn13714(m *base.Module, l0 int64) int32
//go:linkname Fn13734 github.com/goccy/linuxwasm2go/p6.Fn13734
func Fn13734(m *base.Module, l0 int64)
//go:linkname Fn13740 github.com/goccy/linuxwasm2go/p3.Fn13740
func Fn13740(m *base.Module, l0 int64) int32
//go:linkname Fn13743 github.com/goccy/linuxwasm2go/p1.Fn13743
func Fn13743(m *base.Module, l0 int64) int32
//go:linkname Fn13745 github.com/goccy/linuxwasm2go/p2.Fn13745
func Fn13745(m *base.Module, l0 int64) int32
//go:linkname Fn13760 github.com/goccy/linuxwasm2go/p4.Fn13760
func Fn13760(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13779 github.com/goccy/linuxwasm2go/p6.Fn13779
func Fn13779(m *base.Module, l0 int64)
//go:linkname Fn13796 github.com/goccy/linuxwasm2go/p3.Fn13796
func Fn13796(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13809 github.com/goccy/linuxwasm2go/p6.Fn13809
func Fn13809(m *base.Module, l0 int64)
//go:linkname Fn13812 github.com/goccy/linuxwasm2go/p2.Fn13812
func Fn13812(m *base.Module, l0 int64) int32
//go:linkname Fn13826 github.com/goccy/linuxwasm2go/p4.Fn13826
func Fn13826(m *base.Module, l0 int64)
//go:linkname Fn13827 github.com/goccy/linuxwasm2go/p6.Fn13827
func Fn13827(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13838 github.com/goccy/linuxwasm2go/p6.Fn13838
func Fn13838(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13839 github.com/goccy/linuxwasm2go/p6.Fn13839
func Fn13839(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13840 github.com/goccy/linuxwasm2go/p4.Fn13840
func Fn13840(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn13845 github.com/goccy/linuxwasm2go/p4.Fn13845
func Fn13845(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn13849 github.com/goccy/linuxwasm2go/p4.Fn13849
func Fn13849(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int64) int64
//go:linkname Fn13851 github.com/goccy/linuxwasm2go/p6.Fn13851
func Fn13851(m *base.Module, l0 int64) int64
//go:linkname Fn13852 github.com/goccy/linuxwasm2go/p6.Fn13852
func Fn13852(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13859 github.com/goccy/linuxwasm2go/p6.Fn13859
func Fn13859(m *base.Module, l0 int64)
//go:linkname Fn13862 github.com/goccy/linuxwasm2go/p2.Fn13862
func Fn13862(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn13892 github.com/goccy/linuxwasm2go/p4.Fn13892
func Fn13892(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13893 github.com/goccy/linuxwasm2go/p4.Fn13893
func Fn13893(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn13898 github.com/goccy/linuxwasm2go/p6.Fn13898
func Fn13898(m *base.Module, l0 int64) int64
//go:linkname Fn13914 github.com/goccy/linuxwasm2go/p4.Fn13914
func Fn13914(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13937 github.com/goccy/linuxwasm2go/p6.Fn13937
func Fn13937(m *base.Module, l0 int64)
//go:linkname Fn13941 github.com/goccy/linuxwasm2go/p3.Fn13941
func Fn13941(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13977 github.com/goccy/linuxwasm2go/p4.Fn13977
func Fn13977(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn13986 github.com/goccy/linuxwasm2go/p0.Fn13986
func Fn13986(m *base.Module, l0 int64)
//go:linkname Fn13987 github.com/goccy/linuxwasm2go/p0.Fn13987
func Fn13987(m *base.Module, l0 int64)
//go:linkname Fn13988 github.com/goccy/linuxwasm2go/p6.Fn13988
func Fn13988(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13989 github.com/goccy/linuxwasm2go/p3.Fn13989
func Fn13989(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn13990 github.com/goccy/linuxwasm2go/p6.Fn13990
func Fn13990(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn13991 github.com/goccy/linuxwasm2go/p6.Fn13991
func Fn13991(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn13992 github.com/goccy/linuxwasm2go/p0.Fn13992
func Fn13992(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13993 github.com/goccy/linuxwasm2go/p6.Fn13993
func Fn13993(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13994 github.com/goccy/linuxwasm2go/p6.Fn13994
func Fn13994(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13996 github.com/goccy/linuxwasm2go/p0.Fn13996
func Fn13996(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13998 github.com/goccy/linuxwasm2go/p0.Fn13998
func Fn13998(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14000 github.com/goccy/linuxwasm2go/p0.Fn14000
func Fn14000(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14006 github.com/goccy/linuxwasm2go/p6.Fn14006
func Fn14006(m *base.Module, l0 int64)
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
//go:linkname Fn14020 github.com/goccy/linuxwasm2go/p6.Fn14020
func Fn14020(m *base.Module, l0 int64) int64
//go:linkname Fn14022 github.com/goccy/linuxwasm2go/p6.Fn14022
func Fn14022(m *base.Module, l0 int64)
//go:linkname Fn14026 github.com/goccy/linuxwasm2go/p6.Fn14026
func Fn14026(m *base.Module, l0 int64) int32
//go:linkname Fn14027 github.com/goccy/linuxwasm2go/p6.Fn14027
func Fn14027(m *base.Module, l0 int64)
//go:linkname Fn14033 github.com/goccy/linuxwasm2go/p3.Fn14033
func Fn14033(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14036 github.com/goccy/linuxwasm2go/p6.Fn14036
func Fn14036(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14042 github.com/goccy/linuxwasm2go/p3.Fn14042
func Fn14042(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p4.Fn14049
func Fn14049(m *base.Module, l0 int64) int64
//go:linkname Fn14050 github.com/goccy/linuxwasm2go/p0.Fn14050
func Fn14050(m *base.Module, l0 int64) int32
//go:linkname Fn14065 github.com/goccy/linuxwasm2go/p0.Fn14065
func Fn14065(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14066 github.com/goccy/linuxwasm2go/p0.Fn14066
func Fn14066(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14067 github.com/goccy/linuxwasm2go/p0.Fn14067
func Fn14067(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14069 github.com/goccy/linuxwasm2go/p0.Fn14069
func Fn14069(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14071 github.com/goccy/linuxwasm2go/p0.Fn14071
func Fn14071(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14073 github.com/goccy/linuxwasm2go/p6.Fn14073
func Fn14073(m *base.Module, l0 int64)
//go:linkname Fn14074 github.com/goccy/linuxwasm2go/p0.Fn14074
func Fn14074(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14076 github.com/goccy/linuxwasm2go/p4.Fn14076
func Fn14076(m *base.Module, l0 int64)
//go:linkname Fn14081 github.com/goccy/linuxwasm2go/p0.Fn14081
func Fn14081(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14088 github.com/goccy/linuxwasm2go/p0.Fn14088
func Fn14088(m *base.Module, l0 int64)
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p0.Fn14091
func Fn14091(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p6.Fn14093
func Fn14093(m *base.Module, l0 int64) int32
//go:linkname Fn14094 github.com/goccy/linuxwasm2go/p6.Fn14094
func Fn14094(m *base.Module, l0 int32)
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p0.Fn14095
func Fn14095(m *base.Module, l0 int64)
//go:linkname Fn14098 github.com/goccy/linuxwasm2go/p0.Fn14098
func Fn14098(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p3.Fn14101
func Fn14101(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14102 github.com/goccy/linuxwasm2go/p6.Fn14102
func Fn14102(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14103 github.com/goccy/linuxwasm2go/p4.Fn14103
func Fn14103(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p6.Fn14104
func Fn14104(m *base.Module, l0 int64) int64
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p6.Fn14105
func Fn14105(m *base.Module, l0 int64) int64
//go:linkname Fn14107 github.com/goccy/linuxwasm2go/p6.Fn14107
func Fn14107(m *base.Module, l0 int64) int64
//go:linkname Fn14108 github.com/goccy/linuxwasm2go/p6.Fn14108
func Fn14108(m *base.Module, l0 int64) int64
//go:linkname Fn14111 github.com/goccy/linuxwasm2go/p4.Fn14111
func Fn14111(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p4.Fn14112
func Fn14112(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14115 github.com/goccy/linuxwasm2go/p4.Fn14115
func Fn14115(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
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
//go:linkname Fn14136 github.com/goccy/linuxwasm2go/p4.Fn14136
func Fn14136(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p6.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14143 github.com/goccy/linuxwasm2go/p6.Fn14143
func Fn14143(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn14146 github.com/goccy/linuxwasm2go/p6.Fn14146
func Fn14146(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14147 github.com/goccy/linuxwasm2go/p6.Fn14147
func Fn14147(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14148 github.com/goccy/linuxwasm2go/p6.Fn14148
func Fn14148(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14153 github.com/goccy/linuxwasm2go/p0.Fn14153
func Fn14153(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14159 github.com/goccy/linuxwasm2go/p0.Fn14159
func Fn14159(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14160 github.com/goccy/linuxwasm2go/p0.Fn14160
func Fn14160(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14163 github.com/goccy/linuxwasm2go/p3.Fn14163
func Fn14163(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p0.Fn14176
func Fn14176(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14179 github.com/goccy/linuxwasm2go/p6.Fn14179
func Fn14179(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14184 github.com/goccy/linuxwasm2go/p4.Fn14184
func Fn14184(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p0.Fn14187
func Fn14187(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14189 github.com/goccy/linuxwasm2go/p0.Fn14189
func Fn14189(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14191 github.com/goccy/linuxwasm2go/p4.Fn14191
func Fn14191(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn14192 github.com/goccy/linuxwasm2go/p6.Fn14192
func Fn14192(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn14195 github.com/goccy/linuxwasm2go/p6.Fn14195
func Fn14195(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14196 github.com/goccy/linuxwasm2go/p6.Fn14196
func Fn14196(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14199 github.com/goccy/linuxwasm2go/p6.Fn14199
func Fn14199(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn15225 github.com/goccy/linuxwasm2go/p3.Fn15225
func Fn15225(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn15226 github.com/goccy/linuxwasm2go/p0.Fn15226
func Fn15226(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15239 github.com/goccy/linuxwasm2go/p1.Fn15239
func Fn15239(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15241 github.com/goccy/linuxwasm2go/p1.Fn15241
func Fn15241(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15304 github.com/goccy/linuxwasm2go/p3.Fn15304
func Fn15304(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn15307 github.com/goccy/linuxwasm2go/p4.Fn15307
func Fn15307(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15308 github.com/goccy/linuxwasm2go/p4.Fn15308
func Fn15308(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15314 github.com/goccy/linuxwasm2go/p4.Fn15314
func Fn15314(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn15317 github.com/goccy/linuxwasm2go/p3.Fn15317
func Fn15317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15318 github.com/goccy/linuxwasm2go/p4.Fn15318
func Fn15318(m *base.Module)
//go:linkname Fn15342 github.com/goccy/linuxwasm2go/p1.Fn15342
func Fn15342(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15344 github.com/goccy/linuxwasm2go/p2.Fn15344
func Fn15344(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15345 github.com/goccy/linuxwasm2go/p1.Fn15345
func Fn15345(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15365 github.com/goccy/linuxwasm2go/p4.Fn15365
func Fn15365(m *base.Module, l0 int64, l1 int64, l2 int64)
