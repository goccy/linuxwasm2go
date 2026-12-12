//go:build !arm64 && (!amd64 || !amd64.v2)

package p4

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn124 github.com/goccy/linuxwasm2go/p6.Fn124
func Fn124(m *base.Module)
//go:linkname Fn135 github.com/goccy/linuxwasm2go/p6.Fn135
func Fn135(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p0.Fn150
func Fn150(m *base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p0.Fn163
func Fn163(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn175 github.com/goccy/linuxwasm2go/p6.Fn175
func Fn175(m *base.Module, l0 int64)
//go:linkname Fn180 github.com/goccy/linuxwasm2go/p0.Fn180
func Fn180(m *base.Module, l0 int64)
//go:linkname Fn194 github.com/goccy/linuxwasm2go/p2.Fn194
func Fn194(m *base.Module, l0 int64)
//go:linkname Fn199 github.com/goccy/linuxwasm2go/p6.Fn199
func Fn199(m *base.Module, l0 int32)
//go:linkname Fn202 github.com/goccy/linuxwasm2go/p6.Fn202
func Fn202(m *base.Module, l0 int64) int64
//go:linkname Fn205 github.com/goccy/linuxwasm2go/p0.Fn205
func Fn205(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn206 github.com/goccy/linuxwasm2go/p0.Fn206
func Fn206(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p6.Fn213
func Fn213(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn216 github.com/goccy/linuxwasm2go/p0.Fn216
func Fn216(m *base.Module, l0 int64)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p0.Fn219
func Fn219(m *base.Module, l0 int64)
//go:linkname Fn235 github.com/goccy/linuxwasm2go/p6.Fn235
func Fn235(m *base.Module, l0 int64) int64
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p1.Fn237
func Fn237(m *base.Module, l0 int64) int32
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
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p0.Fn265
func Fn265(m *base.Module, l0 int32, l1 int32)
//go:linkname Fn276 github.com/goccy/linuxwasm2go/p5.Fn276
func Fn276(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn277 github.com/goccy/linuxwasm2go/p6.Fn277
func Fn277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn283 github.com/goccy/linuxwasm2go/p0.Fn283
func Fn283(m *base.Module, l0 int64)
//go:linkname Fn285 github.com/goccy/linuxwasm2go/p0.Fn285
func Fn285(m *base.Module, l0 int64)
//go:linkname Fn300 github.com/goccy/linuxwasm2go/p0.Fn300
func Fn300(m *base.Module)
//go:linkname Fn301 github.com/goccy/linuxwasm2go/p0.Fn301
func Fn301(m *base.Module, l0 int32)
//go:linkname Fn302 github.com/goccy/linuxwasm2go/p0.Fn302
func Fn302(m *base.Module, l0 int32)
//go:linkname Fn313 github.com/goccy/linuxwasm2go/p6.Fn313
func Fn313(m *base.Module, l0 int64)
//go:linkname Fn326 github.com/goccy/linuxwasm2go/p5.Fn326
func Fn326(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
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
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p5.Fn362
func Fn362(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p0.Fn367
func Fn367(m *base.Module, l0 int64)
//go:linkname Fn368 github.com/goccy/linuxwasm2go/p5.Fn368
func Fn368(m *base.Module, l0 int32) int64
//go:linkname Fn377 github.com/goccy/linuxwasm2go/p0.Fn377
func Fn377(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p0.Fn380
func Fn380(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn386 github.com/goccy/linuxwasm2go/p0.Fn386
func Fn386(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn387 github.com/goccy/linuxwasm2go/p6.Fn387
func Fn387(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn389 github.com/goccy/linuxwasm2go/p0.Fn389
func Fn389(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn391 github.com/goccy/linuxwasm2go/p0.Fn391
func Fn391(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn395 github.com/goccy/linuxwasm2go/p0.Fn395
func Fn395(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn406 github.com/goccy/linuxwasm2go/p0.Fn406
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn412 github.com/goccy/linuxwasm2go/p0.Fn412
func Fn412(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn482 github.com/goccy/linuxwasm2go/p6.Fn482
func Fn482(m *base.Module)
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
//go:linkname Fn506 github.com/goccy/linuxwasm2go/p3.Fn506
func Fn506(m *base.Module, l0 int64)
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
//go:linkname Fn525 github.com/goccy/linuxwasm2go/p5.Fn525
func Fn525(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p2.Fn528
func Fn528(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p3.Fn535
func Fn535(m *base.Module, l0 int64)
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p5.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn543 github.com/goccy/linuxwasm2go/p0.Fn543
func Fn543(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn560 github.com/goccy/linuxwasm2go/p3.Fn560
func Fn560(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p0.Fn589
func Fn589(m *base.Module, l0 int64)
//go:linkname Fn594 github.com/goccy/linuxwasm2go/p6.Fn594
func Fn594(m *base.Module, l0 int32) int64
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p6.Fn595
func Fn595(m *base.Module, l0 int64) int64
//go:linkname Fn600 github.com/goccy/linuxwasm2go/p6.Fn600
func Fn600(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn604 github.com/goccy/linuxwasm2go/p0.Fn604
func Fn604(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn608 github.com/goccy/linuxwasm2go/p6.Fn608
func Fn608(m *base.Module, l0 int64) int32
//go:linkname Fn609 github.com/goccy/linuxwasm2go/p6.Fn609
func Fn609(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn610 github.com/goccy/linuxwasm2go/p5.Fn610
func Fn610(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn619 github.com/goccy/linuxwasm2go/p0.Fn619
func Fn619(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn620 github.com/goccy/linuxwasm2go/p0.Fn620
func Fn620(m *base.Module)
//go:linkname Fn667 github.com/goccy/linuxwasm2go/p0.Fn667
func Fn667(m *base.Module, l0 int64) int64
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
//go:linkname Fn700 github.com/goccy/linuxwasm2go/p6.Fn700
func Fn700(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn702 github.com/goccy/linuxwasm2go/p6.Fn702
func Fn702(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p6.Fn704
func Fn704(m *base.Module, l0 int64)
//go:linkname Fn705 github.com/goccy/linuxwasm2go/p6.Fn705
func Fn705(m *base.Module, l0 int64)
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p6.Fn709
func Fn709(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn711 github.com/goccy/linuxwasm2go/p5.Fn711
func Fn711(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn736 github.com/goccy/linuxwasm2go/p5.Fn736
func Fn736(m *base.Module)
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
//go:linkname Fn775 github.com/goccy/linuxwasm2go/p6.Fn775
func Fn775(m *base.Module, l0 int32) int32
//go:linkname Fn780 github.com/goccy/linuxwasm2go/p6.Fn780
func Fn780(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p0.Fn781
func Fn781(m *base.Module, l0 int64)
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
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p0.Fn805
func Fn805(m *base.Module)
//go:linkname Fn806 github.com/goccy/linuxwasm2go/p6.Fn806
func Fn806(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn808 github.com/goccy/linuxwasm2go/p0.Fn808
func Fn808(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn813 github.com/goccy/linuxwasm2go/p0.Fn813
func Fn813(m *base.Module, l0 int64)
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p0.Fn814
func Fn814(m *base.Module, l0 int64) int64
//go:linkname Fn816 github.com/goccy/linuxwasm2go/p0.Fn816
func Fn816(m *base.Module, l0 int32)
//go:linkname Fn819 github.com/goccy/linuxwasm2go/p0.Fn819
func Fn819(m *base.Module) int32
//go:linkname Fn834 github.com/goccy/linuxwasm2go/p3.Fn834
func Fn834(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn835 github.com/goccy/linuxwasm2go/p0.Fn835
func Fn835(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn846 github.com/goccy/linuxwasm2go/p3.Fn846
func Fn846(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn849 github.com/goccy/linuxwasm2go/p5.Fn849
func Fn849(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn854 github.com/goccy/linuxwasm2go/p3.Fn854
func Fn854(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn873 github.com/goccy/linuxwasm2go/p0.Fn873
func Fn873(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn885 github.com/goccy/linuxwasm2go/p0.Fn885
func Fn885(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn928 github.com/goccy/linuxwasm2go/p0.Fn928
func Fn928(m *base.Module, l0 int64)
//go:linkname Fn975 github.com/goccy/linuxwasm2go/p5.Fn975
func Fn975(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn976 github.com/goccy/linuxwasm2go/p6.Fn976
func Fn976(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn978 github.com/goccy/linuxwasm2go/p2.Fn978
func Fn978(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1002 github.com/goccy/linuxwasm2go/p6.Fn1002
func Fn1002(m *base.Module) int64
//go:linkname Fn1006 github.com/goccy/linuxwasm2go/p0.Fn1006
func Fn1006(m *base.Module, l0 int64)
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p0.Fn1008
func Fn1008(m *base.Module, l0 int64)
//go:linkname Fn1009 github.com/goccy/linuxwasm2go/p0.Fn1009
func Fn1009(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1010 github.com/goccy/linuxwasm2go/p6.Fn1010
func Fn1010(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1011 github.com/goccy/linuxwasm2go/p5.Fn1011
func Fn1011(m *base.Module, l0 int64)
//go:linkname Fn1018 github.com/goccy/linuxwasm2go/p6.Fn1018
func Fn1018(m *base.Module, l0 int64)
//go:linkname Fn1023 github.com/goccy/linuxwasm2go/p6.Fn1023
func Fn1023(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p6.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1025 github.com/goccy/linuxwasm2go/p5.Fn1025
func Fn1025(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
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
//go:linkname Fn1038 github.com/goccy/linuxwasm2go/p6.Fn1038
func Fn1038(m *base.Module, l0 int64)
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
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p6.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p6.Fn1064
func Fn1064(m *base.Module, l0 int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p0.Fn1073
func Fn1073(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1074 github.com/goccy/linuxwasm2go/p0.Fn1074
func Fn1074(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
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
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p6.Fn1112
func Fn1112(m *base.Module, l0 int64) int32
//go:linkname Fn1113 github.com/goccy/linuxwasm2go/p6.Fn1113
func Fn1113(m *base.Module, l0 int64) int32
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
//go:linkname Fn1127 github.com/goccy/linuxwasm2go/p6.Fn1127
func Fn1127(m *base.Module, l0 int64) int32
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
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p0.Fn1139
func Fn1139(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p0.Fn1143
func Fn1143(m *base.Module, l0 int64)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p0.Fn1158
func Fn1158(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1176 github.com/goccy/linuxwasm2go/p0.Fn1176
func Fn1176(m *base.Module, l0 int64)
//go:linkname Fn1177 github.com/goccy/linuxwasm2go/p0.Fn1177
func Fn1177(m *base.Module)
//go:linkname Fn1178 github.com/goccy/linuxwasm2go/p0.Fn1178
func Fn1178(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1180 github.com/goccy/linuxwasm2go/p0.Fn1180
func Fn1180(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1200 github.com/goccy/linuxwasm2go/p0.Fn1200
func Fn1200(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1202 github.com/goccy/linuxwasm2go/p6.Fn1202
func Fn1202(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1206 github.com/goccy/linuxwasm2go/p6.Fn1206
func Fn1206(m *base.Module)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p6.Fn1207
func Fn1207(m *base.Module)
//go:linkname Fn1209 github.com/goccy/linuxwasm2go/p6.Fn1209
func Fn1209(m *base.Module, l0 int64) int64
//go:linkname Fn1219 github.com/goccy/linuxwasm2go/p6.Fn1219
func Fn1219(m *base.Module) int32
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p0.Fn1221
func Fn1221(m *base.Module)
//go:linkname Fn1234 github.com/goccy/linuxwasm2go/p5.Fn1234
func Fn1234(m *base.Module, l0 int64) int64
//go:linkname Fn1235 github.com/goccy/linuxwasm2go/p0.Fn1235
func Fn1235(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p6.Fn1239
func Fn1239(m *base.Module, l0 int64) int32
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p6.Fn1242
func Fn1242(m *base.Module, l0 int32) int64
//go:linkname Fn1250 github.com/goccy/linuxwasm2go/p5.Fn1250
func Fn1250(m *base.Module, l0 int64)
//go:linkname Fn1251 github.com/goccy/linuxwasm2go/p3.Fn1251
func Fn1251(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1252 github.com/goccy/linuxwasm2go/p2.Fn1252
func Fn1252(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p5.Fn1259
func Fn1259(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1281 github.com/goccy/linuxwasm2go/p6.Fn1281
func Fn1281(m *base.Module, l0 int64)
//go:linkname Fn1282 github.com/goccy/linuxwasm2go/p5.Fn1282
func Fn1282(m *base.Module, l0 int64)
//go:linkname Fn1284 github.com/goccy/linuxwasm2go/p6.Fn1284
func Fn1284(m *base.Module, l0 int64)
//go:linkname Fn1285 github.com/goccy/linuxwasm2go/p6.Fn1285
func Fn1285(m *base.Module, l0 int64) int32
//go:linkname Fn1288 github.com/goccy/linuxwasm2go/p6.Fn1288
func Fn1288(m *base.Module, l0 int64)
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p0.Fn1289
func Fn1289(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1291 github.com/goccy/linuxwasm2go/p5.Fn1291
func Fn1291(m *base.Module, l0 int64)
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p5.Fn1292
func Fn1292(m *base.Module)
//go:linkname Fn1293 github.com/goccy/linuxwasm2go/p6.Fn1293
func Fn1293(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1295 github.com/goccy/linuxwasm2go/p6.Fn1295
func Fn1295(m *base.Module)
//go:linkname Fn1302 github.com/goccy/linuxwasm2go/p0.Fn1302
func Fn1302(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1305 github.com/goccy/linuxwasm2go/p6.Fn1305
func Fn1305(m *base.Module, l0 int32)
//go:linkname Fn1316 github.com/goccy/linuxwasm2go/p5.Fn1316
func Fn1316(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1318 github.com/goccy/linuxwasm2go/p5.Fn1318
func Fn1318(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1332 github.com/goccy/linuxwasm2go/p6.Fn1332
func Fn1332(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1333 github.com/goccy/linuxwasm2go/p6.Fn1333
func Fn1333(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1334 github.com/goccy/linuxwasm2go/p6.Fn1334
func Fn1334(m *base.Module, l0 int32) int64
//go:linkname Fn1336 github.com/goccy/linuxwasm2go/p6.Fn1336
func Fn1336(m *base.Module, l0 int64) int64
//go:linkname Fn1338 github.com/goccy/linuxwasm2go/p6.Fn1338
func Fn1338(m *base.Module, l0 int64) int64
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p6.Fn1340
func Fn1340(m *base.Module, l0 int64, l1 int64, l2 int64)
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
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p5.Fn1357
func Fn1357(m *base.Module, l0 int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p5.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1359 github.com/goccy/linuxwasm2go/p0.Fn1359
func Fn1359(m *base.Module, l0 int64) int32
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p1.Fn1363
func Fn1363(m *base.Module, l0 int32)
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p5.Fn1368
func Fn1368(m *base.Module, l0 int64) int64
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
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p0.Fn1382
func Fn1382(m *base.Module, l0 int64)
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p6.Fn1385
func Fn1385(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn1398 github.com/goccy/linuxwasm2go/p0.Fn1398
func Fn1398(m *base.Module, l0 int64) int64
//go:linkname Fn1404 github.com/goccy/linuxwasm2go/p0.Fn1404
func Fn1404(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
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
//go:linkname Fn1414 github.com/goccy/linuxwasm2go/p6.Fn1414
func Fn1414(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1416 github.com/goccy/linuxwasm2go/p5.Fn1416
func Fn1416(m *base.Module, l0 int64)
//go:linkname Fn1417 github.com/goccy/linuxwasm2go/p6.Fn1417
func Fn1417(m *base.Module) int64
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p5.Fn1419
func Fn1419(m *base.Module)
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p3.Fn1421
func Fn1421(m *base.Module, l0 int32)
//go:linkname Fn1423 github.com/goccy/linuxwasm2go/p5.Fn1423
func Fn1423(m *base.Module, l0 int64)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p5.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1428 github.com/goccy/linuxwasm2go/p0.Fn1428
func Fn1428(m *base.Module, l0 int32) int32
//go:linkname Fn1433 github.com/goccy/linuxwasm2go/p5.Fn1433
func Fn1433(m *base.Module) int64
//go:linkname Fn1434 github.com/goccy/linuxwasm2go/p6.Fn1434
func Fn1434(m *base.Module) int64
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p5.Fn1488
func Fn1488(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1554 github.com/goccy/linuxwasm2go/p6.Fn1554
func Fn1554(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1555 github.com/goccy/linuxwasm2go/p5.Fn1555
func Fn1555(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn1566 github.com/goccy/linuxwasm2go/p3.Fn1566
func Fn1566(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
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
//go:linkname Fn1671 github.com/goccy/linuxwasm2go/p6.Fn1671
func Fn1671(m *base.Module)
//go:linkname Fn1674 github.com/goccy/linuxwasm2go/p0.Fn1674
func Fn1674(m *base.Module, l0 int64)
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p3.Fn1684
func Fn1684(m *base.Module, l0 int64) int32
//go:linkname Fn1688 github.com/goccy/linuxwasm2go/p3.Fn1688
func Fn1688(m *base.Module, l0 int64) int32
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p0.Fn1700
func Fn1700(m *base.Module, l0 int64)
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p2.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1790 github.com/goccy/linuxwasm2go/p3.Fn1790
func Fn1790(m *base.Module, l0 int64)
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p0.Fn1794
func Fn1794(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1873 github.com/goccy/linuxwasm2go/p6.Fn1873
func Fn1873(m *base.Module, l0 int64) int32
//go:linkname Fn1883 github.com/goccy/linuxwasm2go/p0.Fn1883
func Fn1883(m *base.Module, l0 int64)
//go:linkname Fn1909 github.com/goccy/linuxwasm2go/p0.Fn1909
func Fn1909(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p6.Fn1917
func Fn1917(m *base.Module, l0 int64)
//go:linkname Fn1918 github.com/goccy/linuxwasm2go/p0.Fn1918
func Fn1918(m *base.Module, l0 int64)
//go:linkname Fn1962 github.com/goccy/linuxwasm2go/p0.Fn1962
func Fn1962(m *base.Module, l0 int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p6.Fn1964
func Fn1964(m *base.Module, l0 int64) int32
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p0.Fn1968
func Fn1968(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1974 github.com/goccy/linuxwasm2go/p5.Fn1974
func Fn1974(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p0.Fn1988
func Fn1988(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1990 github.com/goccy/linuxwasm2go/p0.Fn1990
func Fn1990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p3.Fn1993
func Fn1993(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p6.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1997 github.com/goccy/linuxwasm2go/p6.Fn1997
func Fn1997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2014 github.com/goccy/linuxwasm2go/p0.Fn2014
func Fn2014(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2019 github.com/goccy/linuxwasm2go/p6.Fn2019
func Fn2019(m *base.Module, l0 int64)
//go:linkname Fn2023 github.com/goccy/linuxwasm2go/p5.Fn2023
func Fn2023(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2024 github.com/goccy/linuxwasm2go/p5.Fn2024
func Fn2024(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2025 github.com/goccy/linuxwasm2go/p0.Fn2025
func Fn2025(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2052 github.com/goccy/linuxwasm2go/p0.Fn2052
func Fn2052(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2058 github.com/goccy/linuxwasm2go/p0.Fn2058
func Fn2058(m *base.Module, l0 int64) int32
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
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p0.Fn2098
func Fn2098(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2101 github.com/goccy/linuxwasm2go/p0.Fn2101
func Fn2101(m *base.Module)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p0.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2109 github.com/goccy/linuxwasm2go/p0.Fn2109
func Fn2109(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2115 github.com/goccy/linuxwasm2go/p6.Fn2115
func Fn2115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p5.Fn2117
func Fn2117(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2118 github.com/goccy/linuxwasm2go/p6.Fn2118
func Fn2118(m *base.Module, l0 int64)
//go:linkname Fn2119 github.com/goccy/linuxwasm2go/p6.Fn2119
func Fn2119(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2121 github.com/goccy/linuxwasm2go/p0.Fn2121
func Fn2121(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2127 github.com/goccy/linuxwasm2go/p0.Fn2127
func Fn2127(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p6.Fn2148
func Fn2148(m *base.Module, l0 int64) int32
//go:linkname Fn2151 github.com/goccy/linuxwasm2go/p5.Fn2151
func Fn2151(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2153 github.com/goccy/linuxwasm2go/p3.Fn2153
func Fn2153(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2155 github.com/goccy/linuxwasm2go/p2.Fn2155
func Fn2155(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2157 github.com/goccy/linuxwasm2go/p0.Fn2157
func Fn2157(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2160 github.com/goccy/linuxwasm2go/p5.Fn2160
func Fn2160(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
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
//go:linkname Fn2246 github.com/goccy/linuxwasm2go/p6.Fn2246
func Fn2246(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2254 github.com/goccy/linuxwasm2go/p3.Fn2254
func Fn2254(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2270 github.com/goccy/linuxwasm2go/p6.Fn2270
func Fn2270(m *base.Module, l0 int64) int64
//go:linkname Fn2298 github.com/goccy/linuxwasm2go/p0.Fn2298
func Fn2298(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2304 github.com/goccy/linuxwasm2go/p0.Fn2304
func Fn2304(m *base.Module, l0 int64)
//go:linkname Fn2305 github.com/goccy/linuxwasm2go/p5.Fn2305
func Fn2305(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2315 github.com/goccy/linuxwasm2go/p3.Fn2315
func Fn2315(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2316 github.com/goccy/linuxwasm2go/p3.Fn2316
func Fn2316(m *base.Module, l0 int64)
//go:linkname Fn2318 github.com/goccy/linuxwasm2go/p0.Fn2318
func Fn2318(m *base.Module, l0 int64) int32
//go:linkname Fn2322 github.com/goccy/linuxwasm2go/p0.Fn2322
func Fn2322(m *base.Module, l0 int32) int32
//go:linkname Fn2324 github.com/goccy/linuxwasm2go/p6.Fn2324
func Fn2324(m *base.Module, l0 int64)
//go:linkname Fn2325 github.com/goccy/linuxwasm2go/p0.Fn2325
func Fn2325(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2348 github.com/goccy/linuxwasm2go/p0.Fn2348
func Fn2348(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2363 github.com/goccy/linuxwasm2go/p5.Fn2363
func Fn2363(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2371 github.com/goccy/linuxwasm2go/p0.Fn2371
func Fn2371(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2376 github.com/goccy/linuxwasm2go/p6.Fn2376
func Fn2376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2380 github.com/goccy/linuxwasm2go/p0.Fn2380
func Fn2380(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2382 github.com/goccy/linuxwasm2go/p6.Fn2382
func Fn2382(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2390 github.com/goccy/linuxwasm2go/p3.Fn2390
func Fn2390(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn2399 github.com/goccy/linuxwasm2go/p0.Fn2399
func Fn2399(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p0.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2403 github.com/goccy/linuxwasm2go/p0.Fn2403
func Fn2403(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2405 github.com/goccy/linuxwasm2go/p0.Fn2405
func Fn2405(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2415 github.com/goccy/linuxwasm2go/p6.Fn2415
func Fn2415(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2418 github.com/goccy/linuxwasm2go/p0.Fn2418
func Fn2418(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2420 github.com/goccy/linuxwasm2go/p0.Fn2420
func Fn2420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p0.Fn2436
func Fn2436(m *base.Module)
//go:linkname Fn2437 github.com/goccy/linuxwasm2go/p0.Fn2437
func Fn2437(m *base.Module)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p0.Fn2438
func Fn2438(m *base.Module, l0 int64)
//go:linkname Fn2454 github.com/goccy/linuxwasm2go/p1.Fn2454
func Fn2454(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p6.Fn2455
func Fn2455(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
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
//go:linkname Fn2491 github.com/goccy/linuxwasm2go/p2.Fn2491
func Fn2491(m *base.Module, l0 int64) int64
//go:linkname Fn2493 github.com/goccy/linuxwasm2go/p3.Fn2493
func Fn2493(m *base.Module, l0 int64) int32
//go:linkname Fn2495 github.com/goccy/linuxwasm2go/p3.Fn2495
func Fn2495(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p5.Fn2500
func Fn2500(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2510 github.com/goccy/linuxwasm2go/p0.Fn2510
func Fn2510(m *base.Module, l0 int64)
//go:linkname Fn2511 github.com/goccy/linuxwasm2go/p0.Fn2511
func Fn2511(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2518 github.com/goccy/linuxwasm2go/p0.Fn2518
func Fn2518(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2519 github.com/goccy/linuxwasm2go/p0.Fn2519
func Fn2519(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn2521 github.com/goccy/linuxwasm2go/p0.Fn2521
func Fn2521(m *base.Module, l0 int64) int32
//go:linkname Fn2527 github.com/goccy/linuxwasm2go/p0.Fn2527
func Fn2527(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2528 github.com/goccy/linuxwasm2go/p0.Fn2528
func Fn2528(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn2540 github.com/goccy/linuxwasm2go/p5.Fn2540
func Fn2540(m *base.Module, l0 int64) int32
//go:linkname Fn2541 github.com/goccy/linuxwasm2go/p5.Fn2541
func Fn2541(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2543 github.com/goccy/linuxwasm2go/p3.Fn2543
func Fn2543(m *base.Module, l0 int64) int32
//go:linkname Fn2544 github.com/goccy/linuxwasm2go/p0.Fn2544
func Fn2544(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p0.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2549 github.com/goccy/linuxwasm2go/p3.Fn2549
func Fn2549(m *base.Module, l0 int64) int64
//go:linkname Fn2554 github.com/goccy/linuxwasm2go/p5.Fn2554
func Fn2554(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p6.Fn2556
func Fn2556(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2559 github.com/goccy/linuxwasm2go/p0.Fn2559
func Fn2559(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2573 github.com/goccy/linuxwasm2go/p6.Fn2573
func Fn2573(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2577 github.com/goccy/linuxwasm2go/p0.Fn2577
func Fn2577(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2578 github.com/goccy/linuxwasm2go/p6.Fn2578
func Fn2578(m *base.Module, l0 int64) int64
//go:linkname Fn2587 github.com/goccy/linuxwasm2go/p0.Fn2587
func Fn2587(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2588 github.com/goccy/linuxwasm2go/p0.Fn2588
func Fn2588(m *base.Module, l0 int64)
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p0.Fn2596
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2598 github.com/goccy/linuxwasm2go/p6.Fn2598
func Fn2598(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn2601 github.com/goccy/linuxwasm2go/p0.Fn2601
func Fn2601(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2602 github.com/goccy/linuxwasm2go/p0.Fn2602
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn2606 github.com/goccy/linuxwasm2go/p0.Fn2606
func Fn2606(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2628 github.com/goccy/linuxwasm2go/p0.Fn2628
func Fn2628(m *base.Module, l0 int64)
//go:linkname Fn2642 github.com/goccy/linuxwasm2go/p6.Fn2642
func Fn2642(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2647 github.com/goccy/linuxwasm2go/p6.Fn2647
func Fn2647(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2659 github.com/goccy/linuxwasm2go/p0.Fn2659
func Fn2659(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p0.Fn2660
func Fn2660(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2661 github.com/goccy/linuxwasm2go/p0.Fn2661
func Fn2661(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2662 github.com/goccy/linuxwasm2go/p0.Fn2662
func Fn2662(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn2675 github.com/goccy/linuxwasm2go/p0.Fn2675
func Fn2675(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2676 github.com/goccy/linuxwasm2go/p0.Fn2676
func Fn2676(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2677 github.com/goccy/linuxwasm2go/p0.Fn2677
func Fn2677(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p0.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2682 github.com/goccy/linuxwasm2go/p0.Fn2682
func Fn2682(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2683 github.com/goccy/linuxwasm2go/p0.Fn2683
func Fn2683(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn2684 github.com/goccy/linuxwasm2go/p5.Fn2684
func Fn2684(m *base.Module, l0 int64) int64
//go:linkname Fn2687 github.com/goccy/linuxwasm2go/p0.Fn2687
func Fn2687(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2688 github.com/goccy/linuxwasm2go/p0.Fn2688
func Fn2688(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p0.Fn2689
func Fn2689(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2778 github.com/goccy/linuxwasm2go/p0.Fn2778
func Fn2778(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2781 github.com/goccy/linuxwasm2go/p0.Fn2781
func Fn2781(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2792 github.com/goccy/linuxwasm2go/p0.Fn2792
func Fn2792(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2808 github.com/goccy/linuxwasm2go/p5.Fn2808
func Fn2808(m *base.Module, l0 int64) int32
//go:linkname Fn2819 github.com/goccy/linuxwasm2go/p3.Fn2819
func Fn2819(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2821 github.com/goccy/linuxwasm2go/p0.Fn2821
func Fn2821(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn2835 github.com/goccy/linuxwasm2go/p5.Fn2835
func Fn2835(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2840 github.com/goccy/linuxwasm2go/p5.Fn2840
func Fn2840(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn2844 github.com/goccy/linuxwasm2go/p0.Fn2844
func Fn2844(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn2864 github.com/goccy/linuxwasm2go/p5.Fn2864
func Fn2864(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn2869 github.com/goccy/linuxwasm2go/p6.Fn2869
func Fn2869(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p0.Fn2872
func Fn2872(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2877 github.com/goccy/linuxwasm2go/p0.Fn2877
func Fn2877(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2885 github.com/goccy/linuxwasm2go/p5.Fn2885
func Fn2885(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2903 github.com/goccy/linuxwasm2go/p6.Fn2903
func Fn2903(m *base.Module, l0 int64) int64
//go:linkname Fn2904 github.com/goccy/linuxwasm2go/p6.Fn2904
func Fn2904(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn2925 github.com/goccy/linuxwasm2go/p6.Fn2925
func Fn2925(m *base.Module, l0 int64)
//go:linkname Fn2927 github.com/goccy/linuxwasm2go/p0.Fn2927
func Fn2927(m *base.Module, l0 int64)
//go:linkname Fn2928 github.com/goccy/linuxwasm2go/p6.Fn2928
func Fn2928(m *base.Module, l0 int64) int32
//go:linkname Fn2931 github.com/goccy/linuxwasm2go/p3.Fn2931
func Fn2931(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2981 github.com/goccy/linuxwasm2go/p6.Fn2981
func Fn2981(m *base.Module, l0 int64)
//go:linkname Fn3001 github.com/goccy/linuxwasm2go/p6.Fn3001
func Fn3001(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3003 github.com/goccy/linuxwasm2go/p5.Fn3003
func Fn3003(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3012 github.com/goccy/linuxwasm2go/p3.Fn3012
func Fn3012(m *base.Module, l0 int64) int32
//go:linkname Fn3028 github.com/goccy/linuxwasm2go/p0.Fn3028
func Fn3028(m *base.Module, l0 int64)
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
//go:linkname Fn3069 github.com/goccy/linuxwasm2go/p6.Fn3069
func Fn3069(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn3083 github.com/goccy/linuxwasm2go/p0.Fn3083
func Fn3083(m *base.Module, l0 int64)
//go:linkname Fn3085 github.com/goccy/linuxwasm2go/p0.Fn3085
func Fn3085(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p5.Fn3087
func Fn3087(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3088 github.com/goccy/linuxwasm2go/p0.Fn3088
func Fn3088(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3091 github.com/goccy/linuxwasm2go/p0.Fn3091
func Fn3091(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3092 github.com/goccy/linuxwasm2go/p5.Fn3092
func Fn3092(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3093 github.com/goccy/linuxwasm2go/p6.Fn3093
func Fn3093(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3094 github.com/goccy/linuxwasm2go/p6.Fn3094
func Fn3094(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p6.Fn3096
func Fn3096(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3097 github.com/goccy/linuxwasm2go/p6.Fn3097
func Fn3097(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3103 github.com/goccy/linuxwasm2go/p6.Fn3103
func Fn3103(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p6.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3108 github.com/goccy/linuxwasm2go/p5.Fn3108
func Fn3108(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn3111 github.com/goccy/linuxwasm2go/p0.Fn3111
func Fn3111(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3114 github.com/goccy/linuxwasm2go/p0.Fn3114
func Fn3114(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3115 github.com/goccy/linuxwasm2go/p0.Fn3115
func Fn3115(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3118 github.com/goccy/linuxwasm2go/p6.Fn3118
func Fn3118(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn3120 github.com/goccy/linuxwasm2go/p5.Fn3120
func Fn3120(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn3121 github.com/goccy/linuxwasm2go/p5.Fn3121
func Fn3121(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3123 github.com/goccy/linuxwasm2go/p5.Fn3123
func Fn3123(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3126 github.com/goccy/linuxwasm2go/p5.Fn3126
func Fn3126(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3127 github.com/goccy/linuxwasm2go/p5.Fn3127
func Fn3127(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3128 github.com/goccy/linuxwasm2go/p0.Fn3128
func Fn3128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3131 github.com/goccy/linuxwasm2go/p6.Fn3131
func Fn3131(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3134 github.com/goccy/linuxwasm2go/p5.Fn3134
func Fn3134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3137 github.com/goccy/linuxwasm2go/p3.Fn3137
func Fn3137(m *base.Module, l0 int64) int32
//go:linkname Fn3155 github.com/goccy/linuxwasm2go/p0.Fn3155
func Fn3155(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3158 github.com/goccy/linuxwasm2go/p0.Fn3158
func Fn3158(m *base.Module, l0 int64, l1 int32, l2 int32)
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
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p0.Fn3189
func Fn3189(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3191 github.com/goccy/linuxwasm2go/p6.Fn3191
func Fn3191(m *base.Module, l0 int64) int64
//go:linkname Fn3192 github.com/goccy/linuxwasm2go/p6.Fn3192
func Fn3192(m *base.Module, l0 int64) int64
//go:linkname Fn3193 github.com/goccy/linuxwasm2go/p0.Fn3193
func Fn3193(m *base.Module, l0 int64)
//go:linkname Fn3194 github.com/goccy/linuxwasm2go/p0.Fn3194
func Fn3194(m *base.Module, l0 int64)
//go:linkname Fn3202 github.com/goccy/linuxwasm2go/p5.Fn3202
func Fn3202(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p0.Fn3204
func Fn3204(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3211 github.com/goccy/linuxwasm2go/p0.Fn3211
func Fn3211(m *base.Module, l0 int64)
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p0.Fn3214
func Fn3214(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3216 github.com/goccy/linuxwasm2go/p0.Fn3216
func Fn3216(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p0.Fn3219
func Fn3219(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3220 github.com/goccy/linuxwasm2go/p0.Fn3220
func Fn3220(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p6.Fn3221
func Fn3221(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3224 github.com/goccy/linuxwasm2go/p5.Fn3224
func Fn3224(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3226 github.com/goccy/linuxwasm2go/p3.Fn3226
func Fn3226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3229 github.com/goccy/linuxwasm2go/p6.Fn3229
func Fn3229(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3236 github.com/goccy/linuxwasm2go/p6.Fn3236
func Fn3236(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p6.Fn3241
func Fn3241(m *base.Module) int64
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p0.Fn3246
func Fn3246(m *base.Module, l0 int64) int64
//go:linkname Fn3249 github.com/goccy/linuxwasm2go/p6.Fn3249
func Fn3249(m *base.Module, l0 int64)
//go:linkname Fn3250 github.com/goccy/linuxwasm2go/p6.Fn3250
func Fn3250(m *base.Module, l0 int64)
//go:linkname Fn3251 github.com/goccy/linuxwasm2go/p6.Fn3251
func Fn3251(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p6.Fn3255
func Fn3255(m *base.Module, l0 int64)
//go:linkname Fn3256 github.com/goccy/linuxwasm2go/p6.Fn3256
func Fn3256(m *base.Module, l0 int64)
//go:linkname Fn3257 github.com/goccy/linuxwasm2go/p6.Fn3257
func Fn3257(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p6.Fn3271
func Fn3271(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3272 github.com/goccy/linuxwasm2go/p5.Fn3272
func Fn3272(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p5.Fn3275
func Fn3275(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3277 github.com/goccy/linuxwasm2go/p0.Fn3277
func Fn3277(m *base.Module, l0 int64)
//go:linkname Fn3278 github.com/goccy/linuxwasm2go/p6.Fn3278
func Fn3278(m *base.Module, l0 int64) int64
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
//go:linkname Fn3295 github.com/goccy/linuxwasm2go/p6.Fn3295
func Fn3295(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3297 github.com/goccy/linuxwasm2go/p0.Fn3297
func Fn3297(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p6.Fn3303
func Fn3303(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3309 github.com/goccy/linuxwasm2go/p0.Fn3309
func Fn3309(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p0.Fn3311
func Fn3311(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3316 github.com/goccy/linuxwasm2go/p6.Fn3316
func Fn3316(m *base.Module, l0 int64)
//go:linkname Fn3329 github.com/goccy/linuxwasm2go/p0.Fn3329
func Fn3329(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3330 github.com/goccy/linuxwasm2go/p0.Fn3330
func Fn3330(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p0.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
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
//go:linkname Fn3418 github.com/goccy/linuxwasm2go/p0.Fn3418
func Fn3418(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3422 github.com/goccy/linuxwasm2go/p3.Fn3422
func Fn3422(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p0.Fn3428
func Fn3428(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3432 github.com/goccy/linuxwasm2go/p3.Fn3432
func Fn3432(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3435 github.com/goccy/linuxwasm2go/p6.Fn3435
func Fn3435(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3471 github.com/goccy/linuxwasm2go/p6.Fn3471
func Fn3471(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3473 github.com/goccy/linuxwasm2go/p5.Fn3473
func Fn3473(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3480 github.com/goccy/linuxwasm2go/p6.Fn3480
func Fn3480(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3482 github.com/goccy/linuxwasm2go/p6.Fn3482
func Fn3482(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p5.Fn3483
func Fn3483(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3484 github.com/goccy/linuxwasm2go/p6.Fn3484
func Fn3484(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3485 github.com/goccy/linuxwasm2go/p5.Fn3485
func Fn3485(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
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
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p6.Fn3499
func Fn3499(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3500 github.com/goccy/linuxwasm2go/p5.Fn3500
func Fn3500(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p5.Fn3531
func Fn3531(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3536 github.com/goccy/linuxwasm2go/p0.Fn3536
func Fn3536(m *base.Module, l0 int64)
//go:linkname Fn3549 github.com/goccy/linuxwasm2go/p3.Fn3549
func Fn3549(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3570 github.com/goccy/linuxwasm2go/p6.Fn3570
func Fn3570(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3583 github.com/goccy/linuxwasm2go/p6.Fn3583
func Fn3583(m *base.Module, l0 int64)
//go:linkname Fn3587 github.com/goccy/linuxwasm2go/p5.Fn3587
func Fn3587(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3598 github.com/goccy/linuxwasm2go/p6.Fn3598
func Fn3598(m *base.Module, l0 int64)
//go:linkname Fn3603 github.com/goccy/linuxwasm2go/p0.Fn3603
func Fn3603(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3612 github.com/goccy/linuxwasm2go/p6.Fn3612
func Fn3612(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p0.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3620 github.com/goccy/linuxwasm2go/p0.Fn3620
func Fn3620(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3644 github.com/goccy/linuxwasm2go/p5.Fn3644
func Fn3644(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p5.Fn3653
func Fn3653(m *base.Module, l0 int64) int32
//go:linkname Fn3661 github.com/goccy/linuxwasm2go/p6.Fn3661
func Fn3661(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3662 github.com/goccy/linuxwasm2go/p6.Fn3662
func Fn3662(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3669 github.com/goccy/linuxwasm2go/p5.Fn3669
func Fn3669(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3684 github.com/goccy/linuxwasm2go/p0.Fn3684
func Fn3684(m *base.Module, l0 int64)
//go:linkname Fn3689 github.com/goccy/linuxwasm2go/p6.Fn3689
func Fn3689(m *base.Module, l0 int64) int32
//go:linkname Fn3717 github.com/goccy/linuxwasm2go/p5.Fn3717
func Fn3717(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p6.Fn3733
func Fn3733(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p6.Fn3734
func Fn3734(m *base.Module, l0 int64)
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
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p0.Fn3751
func Fn3751(m *base.Module, l0 int64)
//go:linkname Fn3804 github.com/goccy/linuxwasm2go/p6.Fn3804
func Fn3804(m *base.Module, l0 int64)
//go:linkname Fn3805 github.com/goccy/linuxwasm2go/p6.Fn3805
func Fn3805(m *base.Module, l0 int64)
//go:linkname Fn3807 github.com/goccy/linuxwasm2go/p6.Fn3807
func Fn3807(m *base.Module, l0 int64)
//go:linkname Fn3816 github.com/goccy/linuxwasm2go/p6.Fn3816
func Fn3816(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3817 github.com/goccy/linuxwasm2go/p3.Fn3817
func Fn3817(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3820 github.com/goccy/linuxwasm2go/p6.Fn3820
func Fn3820(m *base.Module, l0 int64)
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p6.Fn3825
func Fn3825(m *base.Module, l0 int64)
//go:linkname Fn3826 github.com/goccy/linuxwasm2go/p6.Fn3826
func Fn3826(m *base.Module, l0 int64)
//go:linkname Fn3827 github.com/goccy/linuxwasm2go/p6.Fn3827
func Fn3827(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p5.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3833 github.com/goccy/linuxwasm2go/p5.Fn3833
func Fn3833(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3836 github.com/goccy/linuxwasm2go/p5.Fn3836
func Fn3836(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3839 github.com/goccy/linuxwasm2go/p5.Fn3839
func Fn3839(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3849 github.com/goccy/linuxwasm2go/p6.Fn3849
func Fn3849(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3851 github.com/goccy/linuxwasm2go/p0.Fn3851
func Fn3851(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3852 github.com/goccy/linuxwasm2go/p6.Fn3852
func Fn3852(m *base.Module, l0 int64) int32
//go:linkname Fn3879 github.com/goccy/linuxwasm2go/p0.Fn3879
func Fn3879(m *base.Module, l0 int64)
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p0.Fn3881
func Fn3881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn3882 github.com/goccy/linuxwasm2go/p0.Fn3882
func Fn3882(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn3887 github.com/goccy/linuxwasm2go/p6.Fn3887
func Fn3887(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3891 github.com/goccy/linuxwasm2go/p5.Fn3891
func Fn3891(m *base.Module, l0 int64)
//go:linkname Fn3893 github.com/goccy/linuxwasm2go/p6.Fn3893
func Fn3893(m *base.Module, l0 int64)
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p0.Fn3897
func Fn3897(m *base.Module, l0 int64)
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p0.Fn3898
func Fn3898(m *base.Module, l0 int64)
//go:linkname Fn3906 github.com/goccy/linuxwasm2go/p3.Fn3906
func Fn3906(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3975 github.com/goccy/linuxwasm2go/p6.Fn3975
func Fn3975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p6.Fn3999
func Fn3999(m *base.Module, l0 int64)
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p0.Fn4009
func Fn4009(m *base.Module, l0 int64)
//go:linkname Fn4043 github.com/goccy/linuxwasm2go/p0.Fn4043
func Fn4043(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4046 github.com/goccy/linuxwasm2go/p5.Fn4046
func Fn4046(m *base.Module, l0 int64)
//go:linkname Fn4048 github.com/goccy/linuxwasm2go/p0.Fn4048
func Fn4048(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4053 github.com/goccy/linuxwasm2go/p0.Fn4053
func Fn4053(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4054 github.com/goccy/linuxwasm2go/p0.Fn4054
func Fn4054(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4061 github.com/goccy/linuxwasm2go/p3.Fn4061
func Fn4061(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4110 github.com/goccy/linuxwasm2go/p5.Fn4110
func Fn4110(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4128 github.com/goccy/linuxwasm2go/p0.Fn4128
func Fn4128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4129 github.com/goccy/linuxwasm2go/p6.Fn4129
func Fn4129(m *base.Module, l0 int64) int64
//go:linkname Fn4134 github.com/goccy/linuxwasm2go/p5.Fn4134
func Fn4134(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4138 github.com/goccy/linuxwasm2go/p3.Fn4138
func Fn4138(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4139 github.com/goccy/linuxwasm2go/p6.Fn4139
func Fn4139(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4168 github.com/goccy/linuxwasm2go/p3.Fn4168
func Fn4168(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4180 github.com/goccy/linuxwasm2go/p2.Fn4180
func Fn4180(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4230 github.com/goccy/linuxwasm2go/p5.Fn4230
func Fn4230(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn4241 github.com/goccy/linuxwasm2go/p0.Fn4241
func Fn4241(m *base.Module, l0 int64)
//go:linkname Fn4246 github.com/goccy/linuxwasm2go/p5.Fn4246
func Fn4246(m *base.Module, l0 int64)
//go:linkname Fn4284 github.com/goccy/linuxwasm2go/p6.Fn4284
func Fn4284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4361 github.com/goccy/linuxwasm2go/p5.Fn4361
func Fn4361(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4362 github.com/goccy/linuxwasm2go/p6.Fn4362
func Fn4362(m *base.Module, l0 int64)
//go:linkname Fn4373 github.com/goccy/linuxwasm2go/p6.Fn4373
func Fn4373(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p5.Fn4375
func Fn4375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4451 github.com/goccy/linuxwasm2go/p3.Fn4451
func Fn4451(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4456 github.com/goccy/linuxwasm2go/p6.Fn4456
func Fn4456(m *base.Module, l0 int64)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p6.Fn4458
func Fn4458(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4467 github.com/goccy/linuxwasm2go/p5.Fn4467
func Fn4467(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4481 github.com/goccy/linuxwasm2go/p6.Fn4481
func Fn4481(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4522 github.com/goccy/linuxwasm2go/p5.Fn4522
func Fn4522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4529 github.com/goccy/linuxwasm2go/p3.Fn4529
func Fn4529(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p0.Fn4531
func Fn4531(m *base.Module, l0 int64)
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p0.Fn4534
func Fn4534(m *base.Module, l0 int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p6.Fn4537
func Fn4537(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4539 github.com/goccy/linuxwasm2go/p5.Fn4539
func Fn4539(m *base.Module, l0 int64) int32
//go:linkname Fn4542 github.com/goccy/linuxwasm2go/p6.Fn4542
func Fn4542(m *base.Module, l0 int64)
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p6.Fn4543
func Fn4543(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p5.Fn4544
func Fn4544(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p6.Fn4548
func Fn4548(m *base.Module, l0 int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p6.Fn4559
func Fn4559(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4562 github.com/goccy/linuxwasm2go/p5.Fn4562
func Fn4562(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4566 github.com/goccy/linuxwasm2go/p0.Fn4566
func Fn4566(m *base.Module, l0 int64)
//go:linkname Fn4586 github.com/goccy/linuxwasm2go/p6.Fn4586
func Fn4586(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4587 github.com/goccy/linuxwasm2go/p6.Fn4587
func Fn4587(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4588 github.com/goccy/linuxwasm2go/p6.Fn4588
func Fn4588(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4590 github.com/goccy/linuxwasm2go/p6.Fn4590
func Fn4590(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4591 github.com/goccy/linuxwasm2go/p6.Fn4591
func Fn4591(m *base.Module, l0 int64)
//go:linkname Fn4592 github.com/goccy/linuxwasm2go/p6.Fn4592
func Fn4592(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4608 github.com/goccy/linuxwasm2go/p6.Fn4608
func Fn4608(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4618 github.com/goccy/linuxwasm2go/p3.Fn4618
func Fn4618(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4619 github.com/goccy/linuxwasm2go/p6.Fn4619
func Fn4619(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4620 github.com/goccy/linuxwasm2go/p6.Fn4620
func Fn4620(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4621 github.com/goccy/linuxwasm2go/p6.Fn4621
func Fn4621(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4659 github.com/goccy/linuxwasm2go/p6.Fn4659
func Fn4659(m *base.Module, l0 int64)
//go:linkname Fn4668 github.com/goccy/linuxwasm2go/p5.Fn4668
func Fn4668(m *base.Module, l0 int64)
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p6.Fn4669
func Fn4669(m *base.Module, l0 int64)
//go:linkname Fn4682 github.com/goccy/linuxwasm2go/p6.Fn4682
func Fn4682(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4696 github.com/goccy/linuxwasm2go/p3.Fn4696
func Fn4696(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4697 github.com/goccy/linuxwasm2go/p5.Fn4697
func Fn4697(m *base.Module, l0 int64)
//go:linkname Fn4704 github.com/goccy/linuxwasm2go/p2.Fn4704
func Fn4704(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4706 github.com/goccy/linuxwasm2go/p6.Fn4706
func Fn4706(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4721 github.com/goccy/linuxwasm2go/p6.Fn4721
func Fn4721(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4729 github.com/goccy/linuxwasm2go/p6.Fn4729
func Fn4729(m *base.Module, l0 int64) int32
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p5.Fn4730
func Fn4730(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p6.Fn4731
func Fn4731(m *base.Module, l0 int64) int32
//go:linkname Fn4732 github.com/goccy/linuxwasm2go/p6.Fn4732
func Fn4732(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p6.Fn4733
func Fn4733(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4734 github.com/goccy/linuxwasm2go/p5.Fn4734
func Fn4734(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p6.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4747 github.com/goccy/linuxwasm2go/p3.Fn4747
func Fn4747(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4754 github.com/goccy/linuxwasm2go/p6.Fn4754
func Fn4754(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4779 github.com/goccy/linuxwasm2go/p2.Fn4779
func Fn4779(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4780 github.com/goccy/linuxwasm2go/p2.Fn4780
func Fn4780(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p2.Fn4812
func Fn4812(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn4815 github.com/goccy/linuxwasm2go/p3.Fn4815
func Fn4815(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4817 github.com/goccy/linuxwasm2go/p0.Fn4817
func Fn4817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int64
//go:linkname Fn4823 github.com/goccy/linuxwasm2go/p6.Fn4823
func Fn4823(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4827 github.com/goccy/linuxwasm2go/p5.Fn4827
func Fn4827(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4828 github.com/goccy/linuxwasm2go/p6.Fn4828
func Fn4828(m *base.Module, l0 int64) int32
//go:linkname Fn4830 github.com/goccy/linuxwasm2go/p5.Fn4830
func Fn4830(m *base.Module, l0 int64) int32
//go:linkname Fn4833 github.com/goccy/linuxwasm2go/p6.Fn4833
func Fn4833(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4835 github.com/goccy/linuxwasm2go/p5.Fn4835
func Fn4835(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p0.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4848 github.com/goccy/linuxwasm2go/p2.Fn4848
func Fn4848(m *base.Module, l0 int64) int32
//go:linkname Fn4850 github.com/goccy/linuxwasm2go/p3.Fn4850
func Fn4850(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p0.Fn4854
func Fn4854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4858 github.com/goccy/linuxwasm2go/p0.Fn4858
func Fn4858(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4862 github.com/goccy/linuxwasm2go/p3.Fn4862
func Fn4862(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn4885 github.com/goccy/linuxwasm2go/p6.Fn4885
func Fn4885(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p3.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4891 github.com/goccy/linuxwasm2go/p2.Fn4891
func Fn4891(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn4899 github.com/goccy/linuxwasm2go/p6.Fn4899
func Fn4899(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4905 github.com/goccy/linuxwasm2go/p3.Fn4905
func Fn4905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn4932 github.com/goccy/linuxwasm2go/p3.Fn4932
func Fn4932(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4936 github.com/goccy/linuxwasm2go/p3.Fn4936
func Fn4936(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn4946 github.com/goccy/linuxwasm2go/p2.Fn4946
func Fn4946(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn4949 github.com/goccy/linuxwasm2go/p3.Fn4949
func Fn4949(m *base.Module, l0 int64)
//go:linkname Fn4957 github.com/goccy/linuxwasm2go/p2.Fn4957
func Fn4957(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn4962 github.com/goccy/linuxwasm2go/p3.Fn4962
func Fn4962(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4984 github.com/goccy/linuxwasm2go/p3.Fn4984
func Fn4984(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn4988 github.com/goccy/linuxwasm2go/p2.Fn4988
func Fn4988(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4991 github.com/goccy/linuxwasm2go/p5.Fn4991
func Fn4991(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn4994 github.com/goccy/linuxwasm2go/p5.Fn4994
func Fn4994(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4995 github.com/goccy/linuxwasm2go/p3.Fn4995
func Fn4995(m *base.Module, l0 int64) int32
//go:linkname Fn5000 github.com/goccy/linuxwasm2go/p2.Fn5000
func Fn5000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5026 github.com/goccy/linuxwasm2go/p3.Fn5026
func Fn5026(m *base.Module, l0 int64)
//go:linkname Fn5029 github.com/goccy/linuxwasm2go/p3.Fn5029
func Fn5029(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5045 github.com/goccy/linuxwasm2go/p6.Fn5045
func Fn5045(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5046 github.com/goccy/linuxwasm2go/p6.Fn5046
func Fn5046(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5048 github.com/goccy/linuxwasm2go/p6.Fn5048
func Fn5048(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5062 github.com/goccy/linuxwasm2go/p6.Fn5062
func Fn5062(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5065 github.com/goccy/linuxwasm2go/p6.Fn5065
func Fn5065(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5066 github.com/goccy/linuxwasm2go/p5.Fn5066
func Fn5066(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5068 github.com/goccy/linuxwasm2go/p6.Fn5068
func Fn5068(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn5069 github.com/goccy/linuxwasm2go/p5.Fn5069
func Fn5069(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5070 github.com/goccy/linuxwasm2go/p6.Fn5070
func Fn5070(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5071 github.com/goccy/linuxwasm2go/p6.Fn5071
func Fn5071(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5079 github.com/goccy/linuxwasm2go/p5.Fn5079
func Fn5079(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5135 github.com/goccy/linuxwasm2go/p0.Fn5135
func Fn5135(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5142 github.com/goccy/linuxwasm2go/p5.Fn5142
func Fn5142(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5143 github.com/goccy/linuxwasm2go/p0.Fn5143
func Fn5143(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5157 github.com/goccy/linuxwasm2go/p3.Fn5157
func Fn5157(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32)
//go:linkname Fn5170 github.com/goccy/linuxwasm2go/p5.Fn5170
func Fn5170(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5171 github.com/goccy/linuxwasm2go/p5.Fn5171
func Fn5171(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5174 github.com/goccy/linuxwasm2go/p5.Fn5174
func Fn5174(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5176 github.com/goccy/linuxwasm2go/p1.Fn5176
func Fn5176(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5185 github.com/goccy/linuxwasm2go/p3.Fn5185
func Fn5185(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5196 github.com/goccy/linuxwasm2go/p6.Fn5196
func Fn5196(m *base.Module, l0 int64)
//go:linkname Fn5197 github.com/goccy/linuxwasm2go/p5.Fn5197
func Fn5197(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5198 github.com/goccy/linuxwasm2go/p2.Fn5198
func Fn5198(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5203 github.com/goccy/linuxwasm2go/p6.Fn5203
func Fn5203(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5206 github.com/goccy/linuxwasm2go/p3.Fn5206
func Fn5206(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p5.Fn5208
func Fn5208(m *base.Module, l0 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p3.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5218 github.com/goccy/linuxwasm2go/p1.Fn5218
func Fn5218(m *base.Module, l0 int64)
//go:linkname Fn5223 github.com/goccy/linuxwasm2go/p3.Fn5223
func Fn5223(m *base.Module, l0 int64) int32
//go:linkname Fn5225 github.com/goccy/linuxwasm2go/p6.Fn5225
func Fn5225(m *base.Module, l0 int64) int32
//go:linkname Fn5232 github.com/goccy/linuxwasm2go/p6.Fn5232
func Fn5232(m *base.Module, l0 int64) int32
//go:linkname Fn5235 github.com/goccy/linuxwasm2go/p6.Fn5235
func Fn5235(m *base.Module, l0 int64) int32
//go:linkname Fn5240 github.com/goccy/linuxwasm2go/p5.Fn5240
func Fn5240(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5257 github.com/goccy/linuxwasm2go/p3.Fn5257
func Fn5257(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5263 github.com/goccy/linuxwasm2go/p6.Fn5263
func Fn5263(m *base.Module, l0 int64) int64
//go:linkname Fn5265 github.com/goccy/linuxwasm2go/p6.Fn5265
func Fn5265(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5272 github.com/goccy/linuxwasm2go/p3.Fn5272
func Fn5272(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5279 github.com/goccy/linuxwasm2go/p6.Fn5279
func Fn5279(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn5289 github.com/goccy/linuxwasm2go/p2.Fn5289
func Fn5289(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5296 github.com/goccy/linuxwasm2go/p2.Fn5296
func Fn5296(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p3.Fn5354
func Fn5354(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5356 github.com/goccy/linuxwasm2go/p5.Fn5356
func Fn5356(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5361 github.com/goccy/linuxwasm2go/p5.Fn5361
func Fn5361(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5362 github.com/goccy/linuxwasm2go/p5.Fn5362
func Fn5362(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5377 github.com/goccy/linuxwasm2go/p6.Fn5377
func Fn5377(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn5379 github.com/goccy/linuxwasm2go/p3.Fn5379
func Fn5379(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p3.Fn5380
func Fn5380(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5411 github.com/goccy/linuxwasm2go/p3.Fn5411
func Fn5411(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5440 github.com/goccy/linuxwasm2go/p6.Fn5440
func Fn5440(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5494 github.com/goccy/linuxwasm2go/p3.Fn5494
func Fn5494(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int32
//go:linkname Fn5520 github.com/goccy/linuxwasm2go/p6.Fn5520
func Fn5520(m *base.Module, l0 int64) int32
//go:linkname Fn5526 github.com/goccy/linuxwasm2go/p6.Fn5526
func Fn5526(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn5527 github.com/goccy/linuxwasm2go/p5.Fn5527
func Fn5527(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5550 github.com/goccy/linuxwasm2go/p6.Fn5550
func Fn5550(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5551 github.com/goccy/linuxwasm2go/p5.Fn5551
func Fn5551(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p5.Fn5552
func Fn5552(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn5554 github.com/goccy/linuxwasm2go/p6.Fn5554
func Fn5554(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5558 github.com/goccy/linuxwasm2go/p3.Fn5558
func Fn5558(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5564 github.com/goccy/linuxwasm2go/p6.Fn5564
func Fn5564(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn5568 github.com/goccy/linuxwasm2go/p6.Fn5568
func Fn5568(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn5570 github.com/goccy/linuxwasm2go/p6.Fn5570
func Fn5570(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5571 github.com/goccy/linuxwasm2go/p6.Fn5571
func Fn5571(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5572 github.com/goccy/linuxwasm2go/p6.Fn5572
func Fn5572(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn5573 github.com/goccy/linuxwasm2go/p6.Fn5573
func Fn5573(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5593 github.com/goccy/linuxwasm2go/p6.Fn5593
func Fn5593(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5606 github.com/goccy/linuxwasm2go/p2.Fn5606
func Fn5606(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5646 github.com/goccy/linuxwasm2go/p5.Fn5646
func Fn5646(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5648 github.com/goccy/linuxwasm2go/p5.Fn5648
func Fn5648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5652 github.com/goccy/linuxwasm2go/p5.Fn5652
func Fn5652(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5654 github.com/goccy/linuxwasm2go/p5.Fn5654
func Fn5654(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5656 github.com/goccy/linuxwasm2go/p5.Fn5656
func Fn5656(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5696 github.com/goccy/linuxwasm2go/p3.Fn5696
func Fn5696(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5699 github.com/goccy/linuxwasm2go/p6.Fn5699
func Fn5699(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5726 github.com/goccy/linuxwasm2go/p3.Fn5726
func Fn5726(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5729 github.com/goccy/linuxwasm2go/p6.Fn5729
func Fn5729(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5733 github.com/goccy/linuxwasm2go/p2.Fn5733
func Fn5733(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn5740 github.com/goccy/linuxwasm2go/p2.Fn5740
func Fn5740(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5742 github.com/goccy/linuxwasm2go/p1.Fn5742
func Fn5742(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5756 github.com/goccy/linuxwasm2go/p5.Fn5756
func Fn5756(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5768 github.com/goccy/linuxwasm2go/p6.Fn5768
func Fn5768(m *base.Module, l0 int64)
//go:linkname Fn5769 github.com/goccy/linuxwasm2go/p6.Fn5769
func Fn5769(m *base.Module, l0 int64)
//go:linkname Fn5772 github.com/goccy/linuxwasm2go/p5.Fn5772
func Fn5772(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5798 github.com/goccy/linuxwasm2go/p5.Fn5798
func Fn5798(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5810 github.com/goccy/linuxwasm2go/p5.Fn5810
func Fn5810(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p5.Fn5811
func Fn5811(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5834 github.com/goccy/linuxwasm2go/p5.Fn5834
func Fn5834(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5842 github.com/goccy/linuxwasm2go/p5.Fn5842
func Fn5842(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5853 github.com/goccy/linuxwasm2go/p5.Fn5853
func Fn5853(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5859 github.com/goccy/linuxwasm2go/p5.Fn5859
func Fn5859(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn5867 github.com/goccy/linuxwasm2go/p6.Fn5867
func Fn5867(m *base.Module, l0 int64)
//go:linkname Fn5929 github.com/goccy/linuxwasm2go/p3.Fn5929
func Fn5929(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5931 github.com/goccy/linuxwasm2go/p3.Fn5931
func Fn5931(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5938 github.com/goccy/linuxwasm2go/p6.Fn5938
func Fn5938(m *base.Module, l0 int64)
//go:linkname Fn5959 github.com/goccy/linuxwasm2go/p6.Fn5959
func Fn5959(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5971 github.com/goccy/linuxwasm2go/p6.Fn5971
func Fn5971(m *base.Module, l0 int64) int32
//go:linkname Fn5973 github.com/goccy/linuxwasm2go/p6.Fn5973
func Fn5973(m *base.Module, l0 int64)
//go:linkname Fn5975 github.com/goccy/linuxwasm2go/p6.Fn5975
func Fn5975(m *base.Module, l0 int64) int64
//go:linkname Fn5982 github.com/goccy/linuxwasm2go/p6.Fn5982
func Fn5982(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5985 github.com/goccy/linuxwasm2go/p6.Fn5985
func Fn5985(m *base.Module, l0 int64) int64
//go:linkname Fn6004 github.com/goccy/linuxwasm2go/p6.Fn6004
func Fn6004(m *base.Module, l0 int64) int32
//go:linkname Fn6006 github.com/goccy/linuxwasm2go/p6.Fn6006
func Fn6006(m *base.Module, l0 int64)
//go:linkname Fn6009 github.com/goccy/linuxwasm2go/p6.Fn6009
func Fn6009(m *base.Module, l0 int64)
//go:linkname Fn6014 github.com/goccy/linuxwasm2go/p5.Fn6014
func Fn6014(m *base.Module, l0 int64)
//go:linkname Fn6017 github.com/goccy/linuxwasm2go/p6.Fn6017
func Fn6017(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6022 github.com/goccy/linuxwasm2go/p6.Fn6022
func Fn6022(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn6045 github.com/goccy/linuxwasm2go/p6.Fn6045
func Fn6045(m *base.Module, l0 int64) int32
//go:linkname Fn6046 github.com/goccy/linuxwasm2go/p6.Fn6046
func Fn6046(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6054 github.com/goccy/linuxwasm2go/p3.Fn6054
func Fn6054(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p5.Fn6115
func Fn6115(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6125 github.com/goccy/linuxwasm2go/p6.Fn6125
func Fn6125(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6127 github.com/goccy/linuxwasm2go/p1.Fn6127
func Fn6127(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p6.Fn6130
func Fn6130(m *base.Module, l0 int64) int32
//go:linkname Fn6166 github.com/goccy/linuxwasm2go/p5.Fn6166
func Fn6166(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6168 github.com/goccy/linuxwasm2go/p5.Fn6168
func Fn6168(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6171 github.com/goccy/linuxwasm2go/p5.Fn6171
func Fn6171(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6172 github.com/goccy/linuxwasm2go/p5.Fn6172
func Fn6172(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn6191 github.com/goccy/linuxwasm2go/p5.Fn6191
func Fn6191(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6238 github.com/goccy/linuxwasm2go/p6.Fn6238
func Fn6238(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6241 github.com/goccy/linuxwasm2go/p3.Fn6241
func Fn6241(m *base.Module, l0 int64) int64
//go:linkname Fn6278 github.com/goccy/linuxwasm2go/p5.Fn6278
func Fn6278(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6281 github.com/goccy/linuxwasm2go/p3.Fn6281
func Fn6281(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6313 github.com/goccy/linuxwasm2go/p2.Fn6313
func Fn6313(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6323 github.com/goccy/linuxwasm2go/p2.Fn6323
func Fn6323(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6324 github.com/goccy/linuxwasm2go/p2.Fn6324
func Fn6324(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6348 github.com/goccy/linuxwasm2go/p5.Fn6348
func Fn6348(m *base.Module, l0 int64)
//go:linkname Fn6358 github.com/goccy/linuxwasm2go/p0.Fn6358
func Fn6358(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6362 github.com/goccy/linuxwasm2go/p0.Fn6362
func Fn6362(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn6498 github.com/goccy/linuxwasm2go/p6.Fn6498
func Fn6498(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6535 github.com/goccy/linuxwasm2go/p6.Fn6535
func Fn6535(m *base.Module, l0 int64) int64
//go:linkname Fn6539 github.com/goccy/linuxwasm2go/p5.Fn6539
func Fn6539(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6541 github.com/goccy/linuxwasm2go/p6.Fn6541
func Fn6541(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6546 github.com/goccy/linuxwasm2go/p6.Fn6546
func Fn6546(m *base.Module, l0 int64) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p6.Fn6551
func Fn6551(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6555 github.com/goccy/linuxwasm2go/p6.Fn6555
func Fn6555(m *base.Module, l0 int32) int64
//go:linkname Fn6556 github.com/goccy/linuxwasm2go/p3.Fn6556
func Fn6556(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6559 github.com/goccy/linuxwasm2go/p6.Fn6559
func Fn6559(m *base.Module, l0 int64) int32
//go:linkname Fn6561 github.com/goccy/linuxwasm2go/p5.Fn6561
func Fn6561(m *base.Module, l0 int64)
//go:linkname Fn6563 github.com/goccy/linuxwasm2go/p6.Fn6563
func Fn6563(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6577 github.com/goccy/linuxwasm2go/p2.Fn6577
func Fn6577(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6591 github.com/goccy/linuxwasm2go/p6.Fn6591
func Fn6591(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6594 github.com/goccy/linuxwasm2go/p6.Fn6594
func Fn6594(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6595 github.com/goccy/linuxwasm2go/p3.Fn6595
func Fn6595(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6598 github.com/goccy/linuxwasm2go/p0.Fn6598
func Fn6598(m *base.Module, l0 int64)
//go:linkname Fn6599 github.com/goccy/linuxwasm2go/p0.Fn6599
func Fn6599(m *base.Module, l0 int64)
//go:linkname Fn6601 github.com/goccy/linuxwasm2go/p5.Fn6601
func Fn6601(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6604 github.com/goccy/linuxwasm2go/p5.Fn6604
func Fn6604(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6605 github.com/goccy/linuxwasm2go/p5.Fn6605
func Fn6605(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6611 github.com/goccy/linuxwasm2go/p6.Fn6611
func Fn6611(m *base.Module, l0 int64) int32
//go:linkname Fn6613 github.com/goccy/linuxwasm2go/p0.Fn6613
func Fn6613(m *base.Module, l0 int64)
//go:linkname Fn6619 github.com/goccy/linuxwasm2go/p5.Fn6619
func Fn6619(m *base.Module, l0 int64)
//go:linkname Fn6633 github.com/goccy/linuxwasm2go/p5.Fn6633
func Fn6633(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6647 github.com/goccy/linuxwasm2go/p6.Fn6647
func Fn6647(m *base.Module, l0 int32) int32
//go:linkname Fn6656 github.com/goccy/linuxwasm2go/p1.Fn6656
func Fn6656(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn6745 github.com/goccy/linuxwasm2go/p2.Fn6745
func Fn6745(m *base.Module, l0 int64) int32
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p2.Fn6760
func Fn6760(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6763 github.com/goccy/linuxwasm2go/p3.Fn6763
func Fn6763(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6765 github.com/goccy/linuxwasm2go/p3.Fn6765
func Fn6765(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6774 github.com/goccy/linuxwasm2go/p6.Fn6774
func Fn6774(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6776 github.com/goccy/linuxwasm2go/p6.Fn6776
func Fn6776(m *base.Module, l0 int64)
//go:linkname Fn6781 github.com/goccy/linuxwasm2go/p0.Fn6781
func Fn6781(m *base.Module, l0 int64)
//go:linkname Fn6783 github.com/goccy/linuxwasm2go/p0.Fn6783
func Fn6783(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6784 github.com/goccy/linuxwasm2go/p0.Fn6784
func Fn6784(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6787 github.com/goccy/linuxwasm2go/p5.Fn6787
func Fn6787(m *base.Module, l0 int64)
//go:linkname Fn6788 github.com/goccy/linuxwasm2go/p0.Fn6788
func Fn6788(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6790 github.com/goccy/linuxwasm2go/p0.Fn6790
func Fn6790(m *base.Module, l0 int64) int32
//go:linkname Fn6792 github.com/goccy/linuxwasm2go/p0.Fn6792
func Fn6792(m *base.Module, l0 int64)
//go:linkname Fn6804 github.com/goccy/linuxwasm2go/p5.Fn6804
func Fn6804(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6813 github.com/goccy/linuxwasm2go/p1.Fn6813
func Fn6813(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6816 github.com/goccy/linuxwasm2go/p3.Fn6816
func Fn6816(m *base.Module, l0 int64) int32
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p6.Fn6830
func Fn6830(m *base.Module, l0 int64)
//go:linkname Fn6834 github.com/goccy/linuxwasm2go/p5.Fn6834
func Fn6834(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn6838 github.com/goccy/linuxwasm2go/p6.Fn6838
func Fn6838(m *base.Module, l0 int64)
//go:linkname Fn6854 github.com/goccy/linuxwasm2go/p0.Fn6854
func Fn6854(m *base.Module, l0 int64)
//go:linkname Fn6868 github.com/goccy/linuxwasm2go/p2.Fn6868
func Fn6868(m *base.Module, l0 int64) int32
//go:linkname Fn6869 github.com/goccy/linuxwasm2go/p3.Fn6869
func Fn6869(m *base.Module, l0 int64)
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p6.Fn6879
func Fn6879(m *base.Module, l0 int64)
//go:linkname Fn6906 github.com/goccy/linuxwasm2go/p1.Fn6906
func Fn6906(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6920 github.com/goccy/linuxwasm2go/p6.Fn6920
func Fn6920(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6989 github.com/goccy/linuxwasm2go/p6.Fn6989
func Fn6989(m *base.Module, l0 int64) int32
//go:linkname Fn6993 github.com/goccy/linuxwasm2go/p2.Fn6993
func Fn6993(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn6996 github.com/goccy/linuxwasm2go/p6.Fn6996
func Fn6996(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn6997 github.com/goccy/linuxwasm2go/p6.Fn6997
func Fn6997(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7001 github.com/goccy/linuxwasm2go/p6.Fn7001
func Fn7001(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7009 github.com/goccy/linuxwasm2go/p6.Fn7009
func Fn7009(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7022 github.com/goccy/linuxwasm2go/p3.Fn7022
func Fn7022(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7024 github.com/goccy/linuxwasm2go/p3.Fn7024
func Fn7024(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7026 github.com/goccy/linuxwasm2go/p6.Fn7026
func Fn7026(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7027 github.com/goccy/linuxwasm2go/p3.Fn7027
func Fn7027(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7028 github.com/goccy/linuxwasm2go/p2.Fn7028
func Fn7028(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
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
//go:linkname Fn7039 github.com/goccy/linuxwasm2go/p2.Fn7039
func Fn7039(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn7042 github.com/goccy/linuxwasm2go/p5.Fn7042
func Fn7042(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7045 github.com/goccy/linuxwasm2go/p2.Fn7045
func Fn7045(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn7047 github.com/goccy/linuxwasm2go/p6.Fn7047
func Fn7047(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7048 github.com/goccy/linuxwasm2go/p6.Fn7048
func Fn7048(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7049 github.com/goccy/linuxwasm2go/p6.Fn7049
func Fn7049(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7050 github.com/goccy/linuxwasm2go/p6.Fn7050
func Fn7050(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7051 github.com/goccy/linuxwasm2go/p6.Fn7051
func Fn7051(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7061 github.com/goccy/linuxwasm2go/p0.Fn7061
func Fn7061(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7063 github.com/goccy/linuxwasm2go/p6.Fn7063
func Fn7063(m *base.Module, l0 int64)
//go:linkname Fn7064 github.com/goccy/linuxwasm2go/p3.Fn7064
func Fn7064(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7065 github.com/goccy/linuxwasm2go/p5.Fn7065
func Fn7065(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7068 github.com/goccy/linuxwasm2go/p6.Fn7068
func Fn7068(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7071 github.com/goccy/linuxwasm2go/p5.Fn7071
func Fn7071(m *base.Module, l0 int64)
//go:linkname Fn7081 github.com/goccy/linuxwasm2go/p0.Fn7081
func Fn7081(m *base.Module, l0 int64)
//go:linkname Fn7082 github.com/goccy/linuxwasm2go/p6.Fn7082
func Fn7082(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7083 github.com/goccy/linuxwasm2go/p0.Fn7083
func Fn7083(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7087 github.com/goccy/linuxwasm2go/p0.Fn7087
func Fn7087(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7089 github.com/goccy/linuxwasm2go/p0.Fn7089
func Fn7089(m *base.Module, l0 int64) int32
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
//go:linkname Fn7097 github.com/goccy/linuxwasm2go/p6.Fn7097
func Fn7097(m *base.Module, l0 int64) int32
//go:linkname Fn7098 github.com/goccy/linuxwasm2go/p6.Fn7098
func Fn7098(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7099 github.com/goccy/linuxwasm2go/p6.Fn7099
func Fn7099(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7109 github.com/goccy/linuxwasm2go/p6.Fn7109
func Fn7109(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7115 github.com/goccy/linuxwasm2go/p6.Fn7115
func Fn7115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7117 github.com/goccy/linuxwasm2go/p6.Fn7117
func Fn7117(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7118 github.com/goccy/linuxwasm2go/p6.Fn7118
func Fn7118(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7119 github.com/goccy/linuxwasm2go/p6.Fn7119
func Fn7119(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7120 github.com/goccy/linuxwasm2go/p6.Fn7120
func Fn7120(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7127 github.com/goccy/linuxwasm2go/p5.Fn7127
func Fn7127(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7132 github.com/goccy/linuxwasm2go/p6.Fn7132
func Fn7132(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7137 github.com/goccy/linuxwasm2go/p6.Fn7137
func Fn7137(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7138 github.com/goccy/linuxwasm2go/p2.Fn7138
func Fn7138(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7140 github.com/goccy/linuxwasm2go/p3.Fn7140
func Fn7140(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7141 github.com/goccy/linuxwasm2go/p6.Fn7141
func Fn7141(m *base.Module, l0 int32) int32
//go:linkname Fn7143 github.com/goccy/linuxwasm2go/p6.Fn7143
func Fn7143(m *base.Module, l0 int64) int64
//go:linkname Fn7154 github.com/goccy/linuxwasm2go/p1.Fn7154
func Fn7154(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7171 github.com/goccy/linuxwasm2go/p6.Fn7171
func Fn7171(m *base.Module, l0 int64)
//go:linkname Fn7177 github.com/goccy/linuxwasm2go/p1.Fn7177
func Fn7177(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7195 github.com/goccy/linuxwasm2go/p2.Fn7195
func Fn7195(m *base.Module, l0 int64) int32
//go:linkname Fn7202 github.com/goccy/linuxwasm2go/p2.Fn7202
func Fn7202(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7204 github.com/goccy/linuxwasm2go/p6.Fn7204
func Fn7204(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn7206 github.com/goccy/linuxwasm2go/p6.Fn7206
func Fn7206(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7211 github.com/goccy/linuxwasm2go/p0.Fn7211
func Fn7211(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn7212 github.com/goccy/linuxwasm2go/p0.Fn7212
func Fn7212(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7215 github.com/goccy/linuxwasm2go/p6.Fn7215
func Fn7215(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7216 github.com/goccy/linuxwasm2go/p6.Fn7216
func Fn7216(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7218 github.com/goccy/linuxwasm2go/p5.Fn7218
func Fn7218(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7219 github.com/goccy/linuxwasm2go/p5.Fn7219
func Fn7219(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7221 github.com/goccy/linuxwasm2go/p0.Fn7221
func Fn7221(m *base.Module, l0 int64) int32
//go:linkname Fn7225 github.com/goccy/linuxwasm2go/p6.Fn7225
func Fn7225(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7230 github.com/goccy/linuxwasm2go/p5.Fn7230
func Fn7230(m *base.Module, l0 int64)
//go:linkname Fn7231 github.com/goccy/linuxwasm2go/p6.Fn7231
func Fn7231(m *base.Module, l0 int64)
//go:linkname Fn7239 github.com/goccy/linuxwasm2go/p3.Fn7239
func Fn7239(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7303 github.com/goccy/linuxwasm2go/p1.Fn7303
func Fn7303(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7306 github.com/goccy/linuxwasm2go/p6.Fn7306
func Fn7306(m *base.Module, l0 int64)
//go:linkname Fn7338 github.com/goccy/linuxwasm2go/p0.Fn7338
func Fn7338(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7342 github.com/goccy/linuxwasm2go/p0.Fn7342
func Fn7342(m *base.Module, l0 int64)
//go:linkname Fn7344 github.com/goccy/linuxwasm2go/p6.Fn7344
func Fn7344(m *base.Module, l0 int64)
//go:linkname Fn7348 github.com/goccy/linuxwasm2go/p5.Fn7348
func Fn7348(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7362 github.com/goccy/linuxwasm2go/p6.Fn7362
func Fn7362(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7388 github.com/goccy/linuxwasm2go/p5.Fn7388
func Fn7388(m *base.Module, l0 int32, l1 int64, l2 int32) int32
//go:linkname Fn7405 github.com/goccy/linuxwasm2go/p6.Fn7405
func Fn7405(m *base.Module, l0 int64) int32
//go:linkname Fn7406 github.com/goccy/linuxwasm2go/p6.Fn7406
func Fn7406(m *base.Module, l0 int64)
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p5.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p5.Fn7432
func Fn7432(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7433 github.com/goccy/linuxwasm2go/p5.Fn7433
func Fn7433(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7449 github.com/goccy/linuxwasm2go/p6.Fn7449
func Fn7449(m *base.Module, l0 int64)
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p0.Fn7455
func Fn7455(m *base.Module, l0 int64)
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p6.Fn7456
func Fn7456(m *base.Module, l0 int64) int32
//go:linkname Fn7457 github.com/goccy/linuxwasm2go/p0.Fn7457
func Fn7457(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p0.Fn7458
func Fn7458(m *base.Module, l0 int64)
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p0.Fn7459
func Fn7459(m *base.Module, l0 int64)
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p5.Fn7462
func Fn7462(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p5.Fn7464
func Fn7464(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p5.Fn7548
func Fn7548(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7610 github.com/goccy/linuxwasm2go/p5.Fn7610
func Fn7610(m *base.Module, l0 int64) int64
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
//go:linkname Fn7683 github.com/goccy/linuxwasm2go/p5.Fn7683
func Fn7683(m *base.Module, l0 int64) int64
//go:linkname Fn7685 github.com/goccy/linuxwasm2go/p6.Fn7685
func Fn7685(m *base.Module, l0 int64)
//go:linkname Fn7686 github.com/goccy/linuxwasm2go/p6.Fn7686
func Fn7686(m *base.Module, l0 int64)
//go:linkname Fn7687 github.com/goccy/linuxwasm2go/p5.Fn7687
func Fn7687(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7694 github.com/goccy/linuxwasm2go/p5.Fn7694
func Fn7694(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7696 github.com/goccy/linuxwasm2go/p2.Fn7696
func Fn7696(m *base.Module, l0 int64) int32
//go:linkname Fn7715 github.com/goccy/linuxwasm2go/p6.Fn7715
func Fn7715(m *base.Module, l0 int64) int64
//go:linkname Fn7717 github.com/goccy/linuxwasm2go/p6.Fn7717
func Fn7717(m *base.Module, l0 int64)
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p6.Fn7735
func Fn7735(m *base.Module, l0 int64)
//go:linkname Fn7739 github.com/goccy/linuxwasm2go/p5.Fn7739
func Fn7739(m *base.Module, l0 int64) int64
//go:linkname Fn7740 github.com/goccy/linuxwasm2go/p6.Fn7740
func Fn7740(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7741 github.com/goccy/linuxwasm2go/p6.Fn7741
func Fn7741(m *base.Module, l0 int64)
//go:linkname Fn7746 github.com/goccy/linuxwasm2go/p6.Fn7746
func Fn7746(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7758 github.com/goccy/linuxwasm2go/p3.Fn7758
func Fn7758(m *base.Module, l0 int64) int64
//go:linkname Fn7764 github.com/goccy/linuxwasm2go/p6.Fn7764
func Fn7764(m *base.Module, l0 int64)
//go:linkname Fn7768 github.com/goccy/linuxwasm2go/p5.Fn7768
func Fn7768(m *base.Module, l0 int64)
//go:linkname Fn7804 github.com/goccy/linuxwasm2go/p1.Fn7804
func Fn7804(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn7834 github.com/goccy/linuxwasm2go/p6.Fn7834
func Fn7834(m *base.Module, l0 int64)
//go:linkname Fn7835 github.com/goccy/linuxwasm2go/p3.Fn7835
func Fn7835(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn7841 github.com/goccy/linuxwasm2go/p5.Fn7841
func Fn7841(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7844 github.com/goccy/linuxwasm2go/p6.Fn7844
func Fn7844(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7846 github.com/goccy/linuxwasm2go/p6.Fn7846
func Fn7846(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7855 github.com/goccy/linuxwasm2go/p6.Fn7855
func Fn7855(m *base.Module, l0 int64)
//go:linkname Fn7862 github.com/goccy/linuxwasm2go/p6.Fn7862
func Fn7862(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7874 github.com/goccy/linuxwasm2go/p6.Fn7874
func Fn7874(m *base.Module, l0 int64) int64
//go:linkname Fn7884 github.com/goccy/linuxwasm2go/p6.Fn7884
func Fn7884(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7887 github.com/goccy/linuxwasm2go/p5.Fn7887
func Fn7887(m *base.Module, l0 int64)
//go:linkname Fn7897 github.com/goccy/linuxwasm2go/p6.Fn7897
func Fn7897(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7900 github.com/goccy/linuxwasm2go/p6.Fn7900
func Fn7900(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7901 github.com/goccy/linuxwasm2go/p5.Fn7901
func Fn7901(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn7902 github.com/goccy/linuxwasm2go/p6.Fn7902
func Fn7902(m *base.Module, l0 int64)
//go:linkname Fn7903 github.com/goccy/linuxwasm2go/p6.Fn7903
func Fn7903(m *base.Module, l0 int64)
//go:linkname Fn7933 github.com/goccy/linuxwasm2go/p6.Fn7933
func Fn7933(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7948 github.com/goccy/linuxwasm2go/p6.Fn7948
func Fn7948(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32
//go:linkname Fn7949 github.com/goccy/linuxwasm2go/p5.Fn7949
func Fn7949(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32
//go:linkname Fn7957 github.com/goccy/linuxwasm2go/p6.Fn7957
func Fn7957(m *base.Module, l0 int64)
//go:linkname Fn7960 github.com/goccy/linuxwasm2go/p5.Fn7960
func Fn7960(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7975 github.com/goccy/linuxwasm2go/p5.Fn7975
func Fn7975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7976 github.com/goccy/linuxwasm2go/p6.Fn7976
func Fn7976(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7977 github.com/goccy/linuxwasm2go/p6.Fn7977
func Fn7977(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8002 github.com/goccy/linuxwasm2go/p5.Fn8002
func Fn8002(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn8003 github.com/goccy/linuxwasm2go/p6.Fn8003
func Fn8003(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8006 github.com/goccy/linuxwasm2go/p6.Fn8006
func Fn8006(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8009 github.com/goccy/linuxwasm2go/p6.Fn8009
func Fn8009(m *base.Module, l0 int64)
//go:linkname Fn8046 github.com/goccy/linuxwasm2go/p5.Fn8046
func Fn8046(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8047 github.com/goccy/linuxwasm2go/p5.Fn8047
func Fn8047(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8053 github.com/goccy/linuxwasm2go/p6.Fn8053
func Fn8053(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn8055 github.com/goccy/linuxwasm2go/p5.Fn8055
func Fn8055(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8056 github.com/goccy/linuxwasm2go/p5.Fn8056
func Fn8056(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8058 github.com/goccy/linuxwasm2go/p5.Fn8058
func Fn8058(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8069 github.com/goccy/linuxwasm2go/p6.Fn8069
func Fn8069(m *base.Module, l0 int64)
//go:linkname Fn8091 github.com/goccy/linuxwasm2go/p2.Fn8091
func Fn8091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn8176 github.com/goccy/linuxwasm2go/p5.Fn8176
func Fn8176(m *base.Module, l0 int64)
//go:linkname Fn8187 github.com/goccy/linuxwasm2go/p5.Fn8187
func Fn8187(m *base.Module, l0 int64) int32
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p6.Fn8210
func Fn8210(m *base.Module, l0 int64)
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p3.Fn8211
func Fn8211(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8212 github.com/goccy/linuxwasm2go/p6.Fn8212
func Fn8212(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8225 github.com/goccy/linuxwasm2go/p6.Fn8225
func Fn8225(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn8237 github.com/goccy/linuxwasm2go/p6.Fn8237
func Fn8237(m *base.Module, l0 int64)
//go:linkname Fn8238 github.com/goccy/linuxwasm2go/p6.Fn8238
func Fn8238(m *base.Module, l0 int64)
//go:linkname Fn8239 github.com/goccy/linuxwasm2go/p6.Fn8239
func Fn8239(m *base.Module, l0 int64) int32
//go:linkname Fn8240 github.com/goccy/linuxwasm2go/p5.Fn8240
func Fn8240(m *base.Module, l0 int64)
//go:linkname Fn8242 github.com/goccy/linuxwasm2go/p2.Fn8242
func Fn8242(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8280 github.com/goccy/linuxwasm2go/p3.Fn8280
func Fn8280(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8281 github.com/goccy/linuxwasm2go/p5.Fn8281
func Fn8281(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p6.Fn8288
func Fn8288(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p5.Fn8289
func Fn8289(m *base.Module, l0 int64)
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p1.Fn8290
func Fn8290(m *base.Module, l0 int64) int32
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p6.Fn8291
func Fn8291(m *base.Module, l0 int64) int64
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p2.Fn8293
func Fn8293(m *base.Module, l0 int64)
//go:linkname Fn8295 github.com/goccy/linuxwasm2go/p6.Fn8295
func Fn8295(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p6.Fn8308
func Fn8308(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8310 github.com/goccy/linuxwasm2go/p6.Fn8310
func Fn8310(m *base.Module, l0 int64) int64
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p6.Fn8321
func Fn8321(m *base.Module, l0 int64)
//go:linkname Fn8322 github.com/goccy/linuxwasm2go/p5.Fn8322
func Fn8322(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn8326 github.com/goccy/linuxwasm2go/p5.Fn8326
func Fn8326(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8331 github.com/goccy/linuxwasm2go/p5.Fn8331
func Fn8331(m *base.Module)
//go:linkname Fn8332 github.com/goccy/linuxwasm2go/p6.Fn8332
func Fn8332(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p6.Fn8366
func Fn8366(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p6.Fn8375
func Fn8375(m *base.Module, l0 int64)
//go:linkname Fn8406 github.com/goccy/linuxwasm2go/p3.Fn8406
func Fn8406(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8412 github.com/goccy/linuxwasm2go/p2.Fn8412
func Fn8412(m *base.Module, l0 int64)
//go:linkname Fn8420 github.com/goccy/linuxwasm2go/p6.Fn8420
func Fn8420(m *base.Module)
//go:linkname Fn8421 github.com/goccy/linuxwasm2go/p6.Fn8421
func Fn8421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8422 github.com/goccy/linuxwasm2go/p6.Fn8422
func Fn8422(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8423 github.com/goccy/linuxwasm2go/p3.Fn8423
func Fn8423(m *base.Module, l0 int64) int32
//go:linkname Fn8424 github.com/goccy/linuxwasm2go/p6.Fn8424
func Fn8424(m *base.Module, l0 int64)
//go:linkname Fn8436 github.com/goccy/linuxwasm2go/p5.Fn8436
func Fn8436(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8445 github.com/goccy/linuxwasm2go/p2.Fn8445
func Fn8445(m *base.Module, l0 int64) int64
//go:linkname Fn8467 github.com/goccy/linuxwasm2go/p6.Fn8467
func Fn8467(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8468 github.com/goccy/linuxwasm2go/p6.Fn8468
func Fn8468(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8473 github.com/goccy/linuxwasm2go/p5.Fn8473
func Fn8473(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8504 github.com/goccy/linuxwasm2go/p6.Fn8504
func Fn8504(m *base.Module, l0 int64) int64
//go:linkname Fn8507 github.com/goccy/linuxwasm2go/p6.Fn8507
func Fn8507(m *base.Module, l0 int64) int64
//go:linkname Fn8508 github.com/goccy/linuxwasm2go/p6.Fn8508
func Fn8508(m *base.Module, l0 int64) int64
//go:linkname Fn8509 github.com/goccy/linuxwasm2go/p6.Fn8509
func Fn8509(m *base.Module, l0 int64) int64
//go:linkname Fn8545 github.com/goccy/linuxwasm2go/p5.Fn8545
func Fn8545(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8607 github.com/goccy/linuxwasm2go/p5.Fn8607
func Fn8607(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8608 github.com/goccy/linuxwasm2go/p5.Fn8608
func Fn8608(m *base.Module, l0 int64)
//go:linkname Fn8613 github.com/goccy/linuxwasm2go/p6.Fn8613
func Fn8613(m *base.Module, l0 int64)
//go:linkname Fn8617 github.com/goccy/linuxwasm2go/p6.Fn8617
func Fn8617(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn8619 github.com/goccy/linuxwasm2go/p6.Fn8619
func Fn8619(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8620 github.com/goccy/linuxwasm2go/p6.Fn8620
func Fn8620(m *base.Module, l0 int64) int32
//go:linkname Fn8621 github.com/goccy/linuxwasm2go/p6.Fn8621
func Fn8621(m *base.Module, l0 int64)
//go:linkname Fn8622 github.com/goccy/linuxwasm2go/p5.Fn8622
func Fn8622(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8624 github.com/goccy/linuxwasm2go/p6.Fn8624
func Fn8624(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8625 github.com/goccy/linuxwasm2go/p6.Fn8625
func Fn8625(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn8642 github.com/goccy/linuxwasm2go/p6.Fn8642
func Fn8642(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8643 github.com/goccy/linuxwasm2go/p5.Fn8643
func Fn8643(m *base.Module, l0 int64)
//go:linkname Fn8644 github.com/goccy/linuxwasm2go/p6.Fn8644
func Fn8644(m *base.Module) int64
//go:linkname Fn8646 github.com/goccy/linuxwasm2go/p6.Fn8646
func Fn8646(m *base.Module, l0 int32) int64
//go:linkname Fn8649 github.com/goccy/linuxwasm2go/p5.Fn8649
func Fn8649(m *base.Module, l0 int64) int32
//go:linkname Fn8658 github.com/goccy/linuxwasm2go/p6.Fn8658
func Fn8658(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p6.Fn8669
func Fn8669(m *base.Module, l0 int64) int64
//go:linkname Fn8670 github.com/goccy/linuxwasm2go/p6.Fn8670
func Fn8670(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8671 github.com/goccy/linuxwasm2go/p5.Fn8671
func Fn8671(m *base.Module, l0 int64) int64
//go:linkname Fn8673 github.com/goccy/linuxwasm2go/p6.Fn8673
func Fn8673(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8686 github.com/goccy/linuxwasm2go/p3.Fn8686
func Fn8686(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8687 github.com/goccy/linuxwasm2go/p6.Fn8687
func Fn8687(m *base.Module, l0 int64)
//go:linkname Fn8689 github.com/goccy/linuxwasm2go/p5.Fn8689
func Fn8689(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p3.Fn8691
func Fn8691(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn8692 github.com/goccy/linuxwasm2go/p5.Fn8692
func Fn8692(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p5.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn8807 github.com/goccy/linuxwasm2go/p5.Fn8807
func Fn8807(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn8818 github.com/goccy/linuxwasm2go/p5.Fn8818
func Fn8818(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn8837 github.com/goccy/linuxwasm2go/p6.Fn8837
func Fn8837(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8856 github.com/goccy/linuxwasm2go/p6.Fn8856
func Fn8856(m *base.Module, l0 int64)
//go:linkname Fn8862 github.com/goccy/linuxwasm2go/p5.Fn8862
func Fn8862(m *base.Module, l0 int64)
//go:linkname Fn8864 github.com/goccy/linuxwasm2go/p1.Fn8864
func Fn8864(m *base.Module, l0 int64) int32
//go:linkname Fn8895 github.com/goccy/linuxwasm2go/p6.Fn8895
func Fn8895(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p5.Fn8896
func Fn8896(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p6.Fn8899
func Fn8899(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8900 github.com/goccy/linuxwasm2go/p6.Fn8900
func Fn8900(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8912 github.com/goccy/linuxwasm2go/p6.Fn8912
func Fn8912(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn8913 github.com/goccy/linuxwasm2go/p6.Fn8913
func Fn8913(m *base.Module, l0 int64)
//go:linkname Fn8914 github.com/goccy/linuxwasm2go/p1.Fn8914
func Fn8914(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8916 github.com/goccy/linuxwasm2go/p6.Fn8916
func Fn8916(m *base.Module, l0 int64)
//go:linkname Fn8919 github.com/goccy/linuxwasm2go/p5.Fn8919
func Fn8919(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn8924 github.com/goccy/linuxwasm2go/p6.Fn8924
func Fn8924(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn8926 github.com/goccy/linuxwasm2go/p5.Fn8926
func Fn8926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn8938 github.com/goccy/linuxwasm2go/p3.Fn8938
func Fn8938(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn8946 github.com/goccy/linuxwasm2go/p6.Fn8946
func Fn8946(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8948 github.com/goccy/linuxwasm2go/p5.Fn8948
func Fn8948(m *base.Module, l0 int64) int32
//go:linkname Fn8973 github.com/goccy/linuxwasm2go/p6.Fn8973
func Fn8973(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p5.Fn9055
func Fn9055(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9114 github.com/goccy/linuxwasm2go/p5.Fn9114
func Fn9114(m *base.Module, l0 int64)
//go:linkname Fn9234 github.com/goccy/linuxwasm2go/p2.Fn9234
func Fn9234(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9244 github.com/goccy/linuxwasm2go/p3.Fn9244
func Fn9244(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9245 github.com/goccy/linuxwasm2go/p5.Fn9245
func Fn9245(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p5.Fn9251
func Fn9251(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p6.Fn9252
func Fn9252(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9253 github.com/goccy/linuxwasm2go/p5.Fn9253
func Fn9253(m *base.Module, l0 int64)
//go:linkname Fn9264 github.com/goccy/linuxwasm2go/p3.Fn9264
func Fn9264(m *base.Module, l0 int64) int32
//go:linkname Fn9268 github.com/goccy/linuxwasm2go/p5.Fn9268
func Fn9268(m *base.Module, l0 int64)
//go:linkname Fn9316 github.com/goccy/linuxwasm2go/p6.Fn9316
func Fn9316(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn9317 github.com/goccy/linuxwasm2go/p6.Fn9317
func Fn9317(m *base.Module, l0 int64)
//go:linkname Fn9532 github.com/goccy/linuxwasm2go/p5.Fn9532
func Fn9532(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9564 github.com/goccy/linuxwasm2go/p3.Fn9564
func Fn9564(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9566 github.com/goccy/linuxwasm2go/p3.Fn9566
func Fn9566(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn9569 github.com/goccy/linuxwasm2go/p5.Fn9569
func Fn9569(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9570 github.com/goccy/linuxwasm2go/p2.Fn9570
func Fn9570(m *base.Module, l0 int64) int32
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p5.Fn9572
func Fn9572(m *base.Module, l0 int64) int32
//go:linkname Fn9573 github.com/goccy/linuxwasm2go/p3.Fn9573
func Fn9573(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9576 github.com/goccy/linuxwasm2go/p3.Fn9576
func Fn9576(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9608 github.com/goccy/linuxwasm2go/p2.Fn9608
func Fn9608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn9694 github.com/goccy/linuxwasm2go/p5.Fn9694
func Fn9694(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9714 github.com/goccy/linuxwasm2go/p6.Fn9714
func Fn9714(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9730 github.com/goccy/linuxwasm2go/p6.Fn9730
func Fn9730(m *base.Module, l0 int64)
//go:linkname Fn9731 github.com/goccy/linuxwasm2go/p6.Fn9731
func Fn9731(m *base.Module, l0 int64)
//go:linkname Fn9735 github.com/goccy/linuxwasm2go/p3.Fn9735
func Fn9735(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9736 github.com/goccy/linuxwasm2go/p6.Fn9736
func Fn9736(m *base.Module, l0 int64) int32
//go:linkname Fn9737 github.com/goccy/linuxwasm2go/p6.Fn9737
func Fn9737(m *base.Module, l0 int64)
//go:linkname Fn9740 github.com/goccy/linuxwasm2go/p6.Fn9740
func Fn9740(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9744 github.com/goccy/linuxwasm2go/p6.Fn9744
func Fn9744(m *base.Module, l0 int64)
//go:linkname Fn9747 github.com/goccy/linuxwasm2go/p6.Fn9747
func Fn9747(m *base.Module, l0 int64) int32
//go:linkname Fn9758 github.com/goccy/linuxwasm2go/p5.Fn9758
func Fn9758(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn9762 github.com/goccy/linuxwasm2go/p6.Fn9762
func Fn9762(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9807 github.com/goccy/linuxwasm2go/p3.Fn9807
func Fn9807(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9823 github.com/goccy/linuxwasm2go/p5.Fn9823
func Fn9823(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9825 github.com/goccy/linuxwasm2go/p5.Fn9825
func Fn9825(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9828 github.com/goccy/linuxwasm2go/p3.Fn9828
func Fn9828(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn9844 github.com/goccy/linuxwasm2go/p6.Fn9844
func Fn9844(m *base.Module, l0 int64)
//go:linkname Fn9846 github.com/goccy/linuxwasm2go/p6.Fn9846
func Fn9846(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9872 github.com/goccy/linuxwasm2go/p6.Fn9872
func Fn9872(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn9879 github.com/goccy/linuxwasm2go/p2.Fn9879
func Fn9879(m *base.Module, l0 int64) int32
//go:linkname Fn9882 github.com/goccy/linuxwasm2go/p5.Fn9882
func Fn9882(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9910 github.com/goccy/linuxwasm2go/p0.Fn9910
func Fn9910(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn9911 github.com/goccy/linuxwasm2go/p6.Fn9911
func Fn9911(m *base.Module, l0 int64)
//go:linkname Fn9912 github.com/goccy/linuxwasm2go/p6.Fn9912
func Fn9912(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn9915 github.com/goccy/linuxwasm2go/p3.Fn9915
func Fn9915(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9918 github.com/goccy/linuxwasm2go/p6.Fn9918
func Fn9918(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn9919 github.com/goccy/linuxwasm2go/p0.Fn9919
func Fn9919(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn9941 github.com/goccy/linuxwasm2go/p5.Fn9941
func Fn9941(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn9971 github.com/goccy/linuxwasm2go/p6.Fn9971
func Fn9971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9972 github.com/goccy/linuxwasm2go/p5.Fn9972
func Fn9972(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9973 github.com/goccy/linuxwasm2go/p6.Fn9973
func Fn9973(m *base.Module, l0 int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p6.Fn9976
func Fn9976(m *base.Module, l0 int64)
//go:linkname Fn9977 github.com/goccy/linuxwasm2go/p6.Fn9977
func Fn9977(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p0.Fn9978
func Fn9978(m *base.Module, l0 int64)
//go:linkname Fn9980 github.com/goccy/linuxwasm2go/p6.Fn9980
func Fn9980(m *base.Module, l0 int64)
//go:linkname Fn9981 github.com/goccy/linuxwasm2go/p6.Fn9981
func Fn9981(m *base.Module, l0 int64)
//go:linkname Fn9984 github.com/goccy/linuxwasm2go/p1.Fn9984
func Fn9984(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn9987 github.com/goccy/linuxwasm2go/p2.Fn9987
func Fn9987(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9990 github.com/goccy/linuxwasm2go/p5.Fn9990
func Fn9990(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn9993 github.com/goccy/linuxwasm2go/p0.Fn9993
func Fn9993(m *base.Module, l0 int64)
//go:linkname Fn10009 github.com/goccy/linuxwasm2go/p6.Fn10009
func Fn10009(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10022 github.com/goccy/linuxwasm2go/p6.Fn10022
func Fn10022(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10023 github.com/goccy/linuxwasm2go/p6.Fn10023
func Fn10023(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10029 github.com/goccy/linuxwasm2go/p6.Fn10029
func Fn10029(m *base.Module, l0 int64)
//go:linkname Fn10036 github.com/goccy/linuxwasm2go/p6.Fn10036
func Fn10036(m *base.Module, l0 int64)
//go:linkname Fn10039 github.com/goccy/linuxwasm2go/p3.Fn10039
func Fn10039(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p6.Fn10052
func Fn10052(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn10067 github.com/goccy/linuxwasm2go/p0.Fn10067
func Fn10067(m *base.Module, l0 int64)
//go:linkname Fn10069 github.com/goccy/linuxwasm2go/p0.Fn10069
func Fn10069(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10072 github.com/goccy/linuxwasm2go/p0.Fn10072
func Fn10072(m *base.Module, l0 int64)
//go:linkname Fn10076 github.com/goccy/linuxwasm2go/p5.Fn10076
func Fn10076(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10077 github.com/goccy/linuxwasm2go/p6.Fn10077
func Fn10077(m *base.Module, l0 int64)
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
//go:linkname Fn10100 github.com/goccy/linuxwasm2go/p5.Fn10100
func Fn10100(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10110 github.com/goccy/linuxwasm2go/p5.Fn10110
func Fn10110(m *base.Module, l0 int64)
//go:linkname Fn10113 github.com/goccy/linuxwasm2go/p6.Fn10113
func Fn10113(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10126 github.com/goccy/linuxwasm2go/p0.Fn10126
func Fn10126(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10127 github.com/goccy/linuxwasm2go/p6.Fn10127
func Fn10127(m *base.Module, l0 int64) int64
//go:linkname Fn10128 github.com/goccy/linuxwasm2go/p0.Fn10128
func Fn10128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10134 github.com/goccy/linuxwasm2go/p6.Fn10134
func Fn10134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10142 github.com/goccy/linuxwasm2go/p5.Fn10142
func Fn10142(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10145 github.com/goccy/linuxwasm2go/p5.Fn10145
func Fn10145(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn10149 github.com/goccy/linuxwasm2go/p6.Fn10149
func Fn10149(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10151 github.com/goccy/linuxwasm2go/p5.Fn10151
func Fn10151(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10153 github.com/goccy/linuxwasm2go/p6.Fn10153
func Fn10153(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10160 github.com/goccy/linuxwasm2go/p5.Fn10160
func Fn10160(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10165 github.com/goccy/linuxwasm2go/p5.Fn10165
func Fn10165(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10173 github.com/goccy/linuxwasm2go/p5.Fn10173
func Fn10173(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10174 github.com/goccy/linuxwasm2go/p6.Fn10174
func Fn10174(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10179 github.com/goccy/linuxwasm2go/p5.Fn10179
func Fn10179(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p0.Fn10181
func Fn10181(m *base.Module, l0 int64)
//go:linkname Fn10183 github.com/goccy/linuxwasm2go/p6.Fn10183
func Fn10183(m *base.Module, l0 int32) int64
//go:linkname Fn10184 github.com/goccy/linuxwasm2go/p6.Fn10184
func Fn10184(m *base.Module, l0 int32) int64
//go:linkname Fn10186 github.com/goccy/linuxwasm2go/p5.Fn10186
func Fn10186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10200 github.com/goccy/linuxwasm2go/p0.Fn10200
func Fn10200(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10216 github.com/goccy/linuxwasm2go/p6.Fn10216
func Fn10216(m *base.Module, l0 int64)
//go:linkname Fn10217 github.com/goccy/linuxwasm2go/p6.Fn10217
func Fn10217(m *base.Module)
//go:linkname Fn10218 github.com/goccy/linuxwasm2go/p6.Fn10218
func Fn10218(m *base.Module, l0 int64) int32
//go:linkname Fn10220 github.com/goccy/linuxwasm2go/p6.Fn10220
func Fn10220(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10222 github.com/goccy/linuxwasm2go/p6.Fn10222
func Fn10222(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10227 github.com/goccy/linuxwasm2go/p6.Fn10227
func Fn10227(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10236 github.com/goccy/linuxwasm2go/p5.Fn10236
func Fn10236(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10237 github.com/goccy/linuxwasm2go/p6.Fn10237
func Fn10237(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10240 github.com/goccy/linuxwasm2go/p5.Fn10240
func Fn10240(m *base.Module, l0 int64)
//go:linkname Fn10243 github.com/goccy/linuxwasm2go/p6.Fn10243
func Fn10243(m *base.Module, l0 int64)
//go:linkname Fn10244 github.com/goccy/linuxwasm2go/p6.Fn10244
func Fn10244(m *base.Module, l0 int64)
//go:linkname Fn10245 github.com/goccy/linuxwasm2go/p6.Fn10245
func Fn10245(m *base.Module, l0 int64) int64
//go:linkname Fn10246 github.com/goccy/linuxwasm2go/p2.Fn10246
func Fn10246(m *base.Module, l0 int64) int32
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p5.Fn10248
func Fn10248(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10249 github.com/goccy/linuxwasm2go/p6.Fn10249
func Fn10249(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10255 github.com/goccy/linuxwasm2go/p0.Fn10255
func Fn10255(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10256 github.com/goccy/linuxwasm2go/p5.Fn10256
func Fn10256(m *base.Module, l0 int64) int32
//go:linkname Fn10260 github.com/goccy/linuxwasm2go/p6.Fn10260
func Fn10260(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10267 github.com/goccy/linuxwasm2go/p0.Fn10267
func Fn10267(m *base.Module, l0 int64)
//go:linkname Fn10270 github.com/goccy/linuxwasm2go/p6.Fn10270
func Fn10270(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10273 github.com/goccy/linuxwasm2go/p0.Fn10273
func Fn10273(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10275 github.com/goccy/linuxwasm2go/p0.Fn10275
func Fn10275(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10276 github.com/goccy/linuxwasm2go/p0.Fn10276
func Fn10276(m *base.Module, l0 int64) int32
//go:linkname Fn10283 github.com/goccy/linuxwasm2go/p5.Fn10283
func Fn10283(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10286 github.com/goccy/linuxwasm2go/p6.Fn10286
func Fn10286(m *base.Module, l0 int64)
//go:linkname Fn10290 github.com/goccy/linuxwasm2go/p5.Fn10290
func Fn10290(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10299 github.com/goccy/linuxwasm2go/p3.Fn10299
func Fn10299(m *base.Module, l0 int64)
//go:linkname Fn10310 github.com/goccy/linuxwasm2go/p5.Fn10310
func Fn10310(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10312 github.com/goccy/linuxwasm2go/p5.Fn10312
func Fn10312(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10331 github.com/goccy/linuxwasm2go/p2.Fn10331
func Fn10331(m *base.Module, l0 int64) int32
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p2.Fn10335
func Fn10335(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10337 github.com/goccy/linuxwasm2go/p3.Fn10337
func Fn10337(m *base.Module)
//go:linkname Fn10342 github.com/goccy/linuxwasm2go/p3.Fn10342
func Fn10342(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn10347 github.com/goccy/linuxwasm2go/p2.Fn10347
func Fn10347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn10372 github.com/goccy/linuxwasm2go/p5.Fn10372
func Fn10372(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn10373 github.com/goccy/linuxwasm2go/p5.Fn10373
func Fn10373(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10376 github.com/goccy/linuxwasm2go/p6.Fn10376
func Fn10376(m *base.Module, l0 int64)
//go:linkname Fn10378 github.com/goccy/linuxwasm2go/p6.Fn10378
func Fn10378(m *base.Module, l0 int64)
//go:linkname Fn10388 github.com/goccy/linuxwasm2go/p6.Fn10388
func Fn10388(m *base.Module, l0 int64)
//go:linkname Fn10389 github.com/goccy/linuxwasm2go/p6.Fn10389
func Fn10389(m *base.Module, l0 int64)
//go:linkname Fn10392 github.com/goccy/linuxwasm2go/p5.Fn10392
func Fn10392(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10394 github.com/goccy/linuxwasm2go/p0.Fn10394
func Fn10394(m *base.Module, l0 int64)
//go:linkname Fn10401 github.com/goccy/linuxwasm2go/p6.Fn10401
func Fn10401(m *base.Module) int64
//go:linkname Fn10402 github.com/goccy/linuxwasm2go/p6.Fn10402
func Fn10402(m *base.Module, l0 int64)
//go:linkname Fn10403 github.com/goccy/linuxwasm2go/p6.Fn10403
func Fn10403(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10406 github.com/goccy/linuxwasm2go/p6.Fn10406
func Fn10406(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p5.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10435 github.com/goccy/linuxwasm2go/p5.Fn10435
func Fn10435(m *base.Module, l0 int64) int64
//go:linkname Fn10442 github.com/goccy/linuxwasm2go/p3.Fn10442
func Fn10442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10444 github.com/goccy/linuxwasm2go/p6.Fn10444
func Fn10444(m *base.Module, l0 int64)
//go:linkname Fn10472 github.com/goccy/linuxwasm2go/p6.Fn10472
func Fn10472(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10473 github.com/goccy/linuxwasm2go/p6.Fn10473
func Fn10473(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10480 github.com/goccy/linuxwasm2go/p6.Fn10480
func Fn10480(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn10483 github.com/goccy/linuxwasm2go/p6.Fn10483
func Fn10483(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10485 github.com/goccy/linuxwasm2go/p6.Fn10485
func Fn10485(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p2.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int32
//go:linkname Fn10497 github.com/goccy/linuxwasm2go/p1.Fn10497
func Fn10497(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn10505 github.com/goccy/linuxwasm2go/p5.Fn10505
func Fn10505(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10586 github.com/goccy/linuxwasm2go/p5.Fn10586
func Fn10586(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10604 github.com/goccy/linuxwasm2go/p5.Fn10604
func Fn10604(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10626 github.com/goccy/linuxwasm2go/p5.Fn10626
func Fn10626(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10627 github.com/goccy/linuxwasm2go/p5.Fn10627
func Fn10627(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10628 github.com/goccy/linuxwasm2go/p3.Fn10628
func Fn10628(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10681 github.com/goccy/linuxwasm2go/p2.Fn10681
func Fn10681(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10719 github.com/goccy/linuxwasm2go/p5.Fn10719
func Fn10719(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn10741 github.com/goccy/linuxwasm2go/p6.Fn10741
func Fn10741(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10754 github.com/goccy/linuxwasm2go/p5.Fn10754
func Fn10754(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10762 github.com/goccy/linuxwasm2go/p6.Fn10762
func Fn10762(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10767 github.com/goccy/linuxwasm2go/p6.Fn10767
func Fn10767(m *base.Module, l0 int64)
//go:linkname Fn10768 github.com/goccy/linuxwasm2go/p6.Fn10768
func Fn10768(m *base.Module, l0 int64)
//go:linkname Fn10769 github.com/goccy/linuxwasm2go/p6.Fn10769
func Fn10769(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10770 github.com/goccy/linuxwasm2go/p6.Fn10770
func Fn10770(m *base.Module, l0 int64) int32
//go:linkname Fn10771 github.com/goccy/linuxwasm2go/p5.Fn10771
func Fn10771(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10773 github.com/goccy/linuxwasm2go/p6.Fn10773
func Fn10773(m *base.Module, l0 int64) int32
//go:linkname Fn10774 github.com/goccy/linuxwasm2go/p5.Fn10774
func Fn10774(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10775 github.com/goccy/linuxwasm2go/p6.Fn10775
func Fn10775(m *base.Module, l0 int64)
//go:linkname Fn10784 github.com/goccy/linuxwasm2go/p6.Fn10784
func Fn10784(m *base.Module, l0 int64)
//go:linkname Fn10788 github.com/goccy/linuxwasm2go/p5.Fn10788
func Fn10788(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10789 github.com/goccy/linuxwasm2go/p5.Fn10789
func Fn10789(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10808 github.com/goccy/linuxwasm2go/p3.Fn10808
func Fn10808(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10827 github.com/goccy/linuxwasm2go/p0.Fn10827
func Fn10827(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10830 github.com/goccy/linuxwasm2go/p5.Fn10830
func Fn10830(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10831 github.com/goccy/linuxwasm2go/p5.Fn10831
func Fn10831(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10936 github.com/goccy/linuxwasm2go/p5.Fn10936
func Fn10936(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn10938 github.com/goccy/linuxwasm2go/p3.Fn10938
func Fn10938(m *base.Module, l0 int64, l1 int32) int64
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
//go:linkname Fn11008 github.com/goccy/linuxwasm2go/p6.Fn11008
func Fn11008(m *base.Module, l0 int64)
//go:linkname Fn11009 github.com/goccy/linuxwasm2go/p6.Fn11009
func Fn11009(m *base.Module, l0 int64)
//go:linkname Fn11022 github.com/goccy/linuxwasm2go/p5.Fn11022
func Fn11022(m *base.Module, l0 int64)
//go:linkname Fn11025 github.com/goccy/linuxwasm2go/p3.Fn11025
func Fn11025(m *base.Module, l0 int64)
//go:linkname Fn11026 github.com/goccy/linuxwasm2go/p3.Fn11026
func Fn11026(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11045 github.com/goccy/linuxwasm2go/p6.Fn11045
func Fn11045(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11052 github.com/goccy/linuxwasm2go/p0.Fn11052
func Fn11052(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11059 github.com/goccy/linuxwasm2go/p5.Fn11059
func Fn11059(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11065 github.com/goccy/linuxwasm2go/p0.Fn11065
func Fn11065(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11067 github.com/goccy/linuxwasm2go/p3.Fn11067
func Fn11067(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11072 github.com/goccy/linuxwasm2go/p6.Fn11072
func Fn11072(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11097 github.com/goccy/linuxwasm2go/p6.Fn11097
func Fn11097(m *base.Module, l0 int64) int64
//go:linkname Fn11099 github.com/goccy/linuxwasm2go/p3.Fn11099
func Fn11099(m *base.Module, l0 int64) int32
//go:linkname Fn11102 github.com/goccy/linuxwasm2go/p0.Fn11102
func Fn11102(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11125 github.com/goccy/linuxwasm2go/p3.Fn11125
func Fn11125(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11146 github.com/goccy/linuxwasm2go/p5.Fn11146
func Fn11146(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11150 github.com/goccy/linuxwasm2go/p6.Fn11150
func Fn11150(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11151 github.com/goccy/linuxwasm2go/p5.Fn11151
func Fn11151(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11154 github.com/goccy/linuxwasm2go/p3.Fn11154
func Fn11154(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11155 github.com/goccy/linuxwasm2go/p0.Fn11155
func Fn11155(m *base.Module, l0 int64)
//go:linkname Fn11170 github.com/goccy/linuxwasm2go/p6.Fn11170
func Fn11170(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11172 github.com/goccy/linuxwasm2go/p6.Fn11172
func Fn11172(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11183 github.com/goccy/linuxwasm2go/p6.Fn11183
func Fn11183(m *base.Module, l0 int64)
//go:linkname Fn11184 github.com/goccy/linuxwasm2go/p6.Fn11184
func Fn11184(m *base.Module, l0 int64)
//go:linkname Fn11186 github.com/goccy/linuxwasm2go/p5.Fn11186
func Fn11186(m *base.Module, l0 int64) int32
//go:linkname Fn11187 github.com/goccy/linuxwasm2go/p6.Fn11187
func Fn11187(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p5.Fn11202
func Fn11202(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11223 github.com/goccy/linuxwasm2go/p5.Fn11223
func Fn11223(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11225 github.com/goccy/linuxwasm2go/p6.Fn11225
func Fn11225(m *base.Module, l0 int64)
//go:linkname Fn11238 github.com/goccy/linuxwasm2go/p5.Fn11238
func Fn11238(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11239 github.com/goccy/linuxwasm2go/p5.Fn11239
func Fn11239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11249 github.com/goccy/linuxwasm2go/p6.Fn11249
func Fn11249(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11260 github.com/goccy/linuxwasm2go/p3.Fn11260
func Fn11260(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn11290 github.com/goccy/linuxwasm2go/p2.Fn11290
func Fn11290(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11315 github.com/goccy/linuxwasm2go/p6.Fn11315
func Fn11315(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11336 github.com/goccy/linuxwasm2go/p5.Fn11336
func Fn11336(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11348 github.com/goccy/linuxwasm2go/p6.Fn11348
func Fn11348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11376 github.com/goccy/linuxwasm2go/p2.Fn11376
func Fn11376(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn11409 github.com/goccy/linuxwasm2go/p3.Fn11409
func Fn11409(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64) int32
//go:linkname Fn11418 github.com/goccy/linuxwasm2go/p3.Fn11418
func Fn11418(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64, l11 int32) int32
//go:linkname Fn11467 github.com/goccy/linuxwasm2go/p3.Fn11467
func Fn11467(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11512 github.com/goccy/linuxwasm2go/p5.Fn11512
func Fn11512(m *base.Module, l0 int64) int32
//go:linkname Fn11682 github.com/goccy/linuxwasm2go/p3.Fn11682
func Fn11682(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11775 github.com/goccy/linuxwasm2go/p6.Fn11775
func Fn11775(m *base.Module, l0 int64)
//go:linkname Fn11779 github.com/goccy/linuxwasm2go/p3.Fn11779
func Fn11779(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p5.Fn11780
func Fn11780(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11782 github.com/goccy/linuxwasm2go/p3.Fn11782
func Fn11782(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11785 github.com/goccy/linuxwasm2go/p3.Fn11785
func Fn11785(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11793 github.com/goccy/linuxwasm2go/p2.Fn11793
func Fn11793(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn11827 github.com/goccy/linuxwasm2go/p3.Fn11827
func Fn11827(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11831 github.com/goccy/linuxwasm2go/p5.Fn11831
func Fn11831(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11837 github.com/goccy/linuxwasm2go/p2.Fn11837
func Fn11837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11853 github.com/goccy/linuxwasm2go/p3.Fn11853
func Fn11853(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11855 github.com/goccy/linuxwasm2go/p3.Fn11855
func Fn11855(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11862 github.com/goccy/linuxwasm2go/p6.Fn11862
func Fn11862(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11865 github.com/goccy/linuxwasm2go/p5.Fn11865
func Fn11865(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11879 github.com/goccy/linuxwasm2go/p3.Fn11879
func Fn11879(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64, l7 int32, l8 int64, l9 int32)
//go:linkname Fn11889 github.com/goccy/linuxwasm2go/p6.Fn11889
func Fn11889(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11890 github.com/goccy/linuxwasm2go/p5.Fn11890
func Fn11890(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn11893 github.com/goccy/linuxwasm2go/p5.Fn11893
func Fn11893(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn11896 github.com/goccy/linuxwasm2go/p6.Fn11896
func Fn11896(m *base.Module, l0 int64)
//go:linkname Fn11898 github.com/goccy/linuxwasm2go/p6.Fn11898
func Fn11898(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11916 github.com/goccy/linuxwasm2go/p6.Fn11916
func Fn11916(m *base.Module, l0 int64)
//go:linkname Fn11933 github.com/goccy/linuxwasm2go/p6.Fn11933
func Fn11933(m *base.Module, l0 int64)
//go:linkname Fn11936 github.com/goccy/linuxwasm2go/p6.Fn11936
func Fn11936(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p5.Fn11938
func Fn11938(m *base.Module, l0 int64)
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p5.Fn11985
func Fn11985(m *base.Module, l0 int64)
//go:linkname Fn12004 github.com/goccy/linuxwasm2go/p6.Fn12004
func Fn12004(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12006 github.com/goccy/linuxwasm2go/p5.Fn12006
func Fn12006(m *base.Module, l0 int64)
//go:linkname Fn12014 github.com/goccy/linuxwasm2go/p6.Fn12014
func Fn12014(m *base.Module, l0 int64)
//go:linkname Fn12047 github.com/goccy/linuxwasm2go/p6.Fn12047
func Fn12047(m *base.Module, l0 int64)
//go:linkname Fn12052 github.com/goccy/linuxwasm2go/p5.Fn12052
func Fn12052(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12053 github.com/goccy/linuxwasm2go/p3.Fn12053
func Fn12053(m *base.Module, l0 int64)
//go:linkname Fn12054 github.com/goccy/linuxwasm2go/p5.Fn12054
func Fn12054(m *base.Module, l0 int64) int32
//go:linkname Fn12055 github.com/goccy/linuxwasm2go/p1.Fn12055
func Fn12055(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12056 github.com/goccy/linuxwasm2go/p6.Fn12056
func Fn12056(m *base.Module, l0 int64)
//go:linkname Fn12060 github.com/goccy/linuxwasm2go/p3.Fn12060
func Fn12060(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p2.Fn12074
func Fn12074(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12132 github.com/goccy/linuxwasm2go/p3.Fn12132
func Fn12132(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12134 github.com/goccy/linuxwasm2go/p6.Fn12134
func Fn12134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12147 github.com/goccy/linuxwasm2go/p3.Fn12147
func Fn12147(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12169 github.com/goccy/linuxwasm2go/p3.Fn12169
func Fn12169(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12204 github.com/goccy/linuxwasm2go/p5.Fn12204
func Fn12204(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) int64
//go:linkname Fn12214 github.com/goccy/linuxwasm2go/p3.Fn12214
func Fn12214(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn12242 github.com/goccy/linuxwasm2go/p3.Fn12242
func Fn12242(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12260 github.com/goccy/linuxwasm2go/p5.Fn12260
func Fn12260(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn12276 github.com/goccy/linuxwasm2go/p2.Fn12276
func Fn12276(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12281 github.com/goccy/linuxwasm2go/p3.Fn12281
func Fn12281(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12289 github.com/goccy/linuxwasm2go/p6.Fn12289
func Fn12289(m *base.Module, l0 int64)
//go:linkname Fn12294 github.com/goccy/linuxwasm2go/p6.Fn12294
func Fn12294(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12304 github.com/goccy/linuxwasm2go/p5.Fn12304
func Fn12304(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12308 github.com/goccy/linuxwasm2go/p6.Fn12308
func Fn12308(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12309 github.com/goccy/linuxwasm2go/p5.Fn12309
func Fn12309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32
//go:linkname Fn12311 github.com/goccy/linuxwasm2go/p5.Fn12311
func Fn12311(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn12371 github.com/goccy/linuxwasm2go/p5.Fn12371
func Fn12371(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12377 github.com/goccy/linuxwasm2go/p3.Fn12377
func Fn12377(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn12387 github.com/goccy/linuxwasm2go/p3.Fn12387
func Fn12387(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn12391 github.com/goccy/linuxwasm2go/p6.Fn12391
func Fn12391(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12396 github.com/goccy/linuxwasm2go/p5.Fn12396
func Fn12396(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn12416 github.com/goccy/linuxwasm2go/p6.Fn12416
func Fn12416(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12423 github.com/goccy/linuxwasm2go/p3.Fn12423
func Fn12423(m *base.Module, l0 int64)
//go:linkname Fn12424 github.com/goccy/linuxwasm2go/p2.Fn12424
func Fn12424(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12456 github.com/goccy/linuxwasm2go/p2.Fn12456
func Fn12456(m *base.Module, l0 int64) int64
//go:linkname Fn12458 github.com/goccy/linuxwasm2go/p3.Fn12458
func Fn12458(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12463 github.com/goccy/linuxwasm2go/p3.Fn12463
func Fn12463(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12516 github.com/goccy/linuxwasm2go/p3.Fn12516
func Fn12516(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12518 github.com/goccy/linuxwasm2go/p2.Fn12518
func Fn12518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12519 github.com/goccy/linuxwasm2go/p2.Fn12519
func Fn12519(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12523 github.com/goccy/linuxwasm2go/p5.Fn12523
func Fn12523(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12575 github.com/goccy/linuxwasm2go/p3.Fn12575
func Fn12575(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32) int32
//go:linkname Fn12658 github.com/goccy/linuxwasm2go/p3.Fn12658
func Fn12658(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn12777 github.com/goccy/linuxwasm2go/p6.Fn12777
func Fn12777(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12778 github.com/goccy/linuxwasm2go/p3.Fn12778
func Fn12778(m *base.Module, l0 int64)
//go:linkname Fn12782 github.com/goccy/linuxwasm2go/p6.Fn12782
func Fn12782(m *base.Module, l0 int64)
//go:linkname Fn12783 github.com/goccy/linuxwasm2go/p2.Fn12783
func Fn12783(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12792 github.com/goccy/linuxwasm2go/p5.Fn12792
func Fn12792(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12795 github.com/goccy/linuxwasm2go/p6.Fn12795
func Fn12795(m *base.Module, l0 int64)
//go:linkname Fn12803 github.com/goccy/linuxwasm2go/p6.Fn12803
func Fn12803(m *base.Module, l0 int64)
//go:linkname Fn12815 github.com/goccy/linuxwasm2go/p6.Fn12815
func Fn12815(m *base.Module, l0 int64) int32
//go:linkname Fn12827 github.com/goccy/linuxwasm2go/p6.Fn12827
func Fn12827(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn12829 github.com/goccy/linuxwasm2go/p3.Fn12829
func Fn12829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12830 github.com/goccy/linuxwasm2go/p6.Fn12830
func Fn12830(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn12964 github.com/goccy/linuxwasm2go/p6.Fn12964
func Fn12964(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn12966 github.com/goccy/linuxwasm2go/p6.Fn12966
func Fn12966(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12974 github.com/goccy/linuxwasm2go/p6.Fn12974
func Fn12974(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12977 github.com/goccy/linuxwasm2go/p6.Fn12977
func Fn12977(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p5.Fn12981
func Fn12981(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64)
//go:linkname Fn12987 github.com/goccy/linuxwasm2go/p6.Fn12987
func Fn12987(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12995 github.com/goccy/linuxwasm2go/p5.Fn12995
func Fn12995(m *base.Module, l0 int64)
//go:linkname Fn13012 github.com/goccy/linuxwasm2go/p5.Fn13012
func Fn13012(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13017 github.com/goccy/linuxwasm2go/p6.Fn13017
func Fn13017(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13021 github.com/goccy/linuxwasm2go/p5.Fn13021
func Fn13021(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13035 github.com/goccy/linuxwasm2go/p2.Fn13035
func Fn13035(m *base.Module, l0 int64)
//go:linkname Fn13038 github.com/goccy/linuxwasm2go/p3.Fn13038
func Fn13038(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13046 github.com/goccy/linuxwasm2go/p2.Fn13046
func Fn13046(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13234 github.com/goccy/linuxwasm2go/p3.Fn13234
func Fn13234(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int64)
//go:linkname Fn13258 github.com/goccy/linuxwasm2go/p6.Fn13258
func Fn13258(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13261 github.com/goccy/linuxwasm2go/p5.Fn13261
func Fn13261(m *base.Module, l0 int64) int32
//go:linkname Fn13276 github.com/goccy/linuxwasm2go/p5.Fn13276
func Fn13276(m *base.Module, l0 int64)
//go:linkname Fn13280 github.com/goccy/linuxwasm2go/p6.Fn13280
func Fn13280(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn13289 github.com/goccy/linuxwasm2go/p2.Fn13289
func Fn13289(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32, l9 int64, l10 int32, l11 int64)
//go:linkname Fn13478 github.com/goccy/linuxwasm2go/p6.Fn13478
func Fn13478(m *base.Module, l0 int64) int32
//go:linkname Fn13479 github.com/goccy/linuxwasm2go/p6.Fn13479
func Fn13479(m *base.Module, l0 int64) int32
//go:linkname Fn13481 github.com/goccy/linuxwasm2go/p5.Fn13481
func Fn13481(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13511 github.com/goccy/linuxwasm2go/p6.Fn13511
func Fn13511(m *base.Module, l0 int64)
//go:linkname Fn13514 github.com/goccy/linuxwasm2go/p5.Fn13514
func Fn13514(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13517 github.com/goccy/linuxwasm2go/p5.Fn13517
func Fn13517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13519 github.com/goccy/linuxwasm2go/p5.Fn13519
func Fn13519(m *base.Module, l0 int64)
//go:linkname Fn13522 github.com/goccy/linuxwasm2go/p5.Fn13522
func Fn13522(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13523 github.com/goccy/linuxwasm2go/p6.Fn13523
func Fn13523(m *base.Module, l0 int64)
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p2.Fn13525
func Fn13525(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13527 github.com/goccy/linuxwasm2go/p3.Fn13527
func Fn13527(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13542 github.com/goccy/linuxwasm2go/p3.Fn13542
func Fn13542(m *base.Module, l0 int64)
//go:linkname Fn13543 github.com/goccy/linuxwasm2go/p6.Fn13543
func Fn13543(m *base.Module, l0 int64)
//go:linkname Fn13549 github.com/goccy/linuxwasm2go/p5.Fn13549
func Fn13549(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13561 github.com/goccy/linuxwasm2go/p5.Fn13561
func Fn13561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13565 github.com/goccy/linuxwasm2go/p3.Fn13565
func Fn13565(m *base.Module, l0 int64)
//go:linkname Fn13567 github.com/goccy/linuxwasm2go/p5.Fn13567
func Fn13567(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13603 github.com/goccy/linuxwasm2go/p6.Fn13603
func Fn13603(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13604 github.com/goccy/linuxwasm2go/p2.Fn13604
func Fn13604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13616 github.com/goccy/linuxwasm2go/p5.Fn13616
func Fn13616(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13637 github.com/goccy/linuxwasm2go/p6.Fn13637
func Fn13637(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13638 github.com/goccy/linuxwasm2go/p6.Fn13638
func Fn13638(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13640 github.com/goccy/linuxwasm2go/p5.Fn13640
func Fn13640(m *base.Module, l0 int64) int32
//go:linkname Fn13641 github.com/goccy/linuxwasm2go/p3.Fn13641
func Fn13641(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13642 github.com/goccy/linuxwasm2go/p6.Fn13642
func Fn13642(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn13643 github.com/goccy/linuxwasm2go/p5.Fn13643
func Fn13643(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn13644 github.com/goccy/linuxwasm2go/p6.Fn13644
func Fn13644(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn13646 github.com/goccy/linuxwasm2go/p6.Fn13646
func Fn13646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn13647 github.com/goccy/linuxwasm2go/p5.Fn13647
func Fn13647(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn13648 github.com/goccy/linuxwasm2go/p6.Fn13648
func Fn13648(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn13657 github.com/goccy/linuxwasm2go/p6.Fn13657
func Fn13657(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13658 github.com/goccy/linuxwasm2go/p6.Fn13658
func Fn13658(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13660 github.com/goccy/linuxwasm2go/p6.Fn13660
func Fn13660(m *base.Module, l0 int64)
//go:linkname Fn13666 github.com/goccy/linuxwasm2go/p5.Fn13666
func Fn13666(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13672 github.com/goccy/linuxwasm2go/p6.Fn13672
func Fn13672(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn13679 github.com/goccy/linuxwasm2go/p6.Fn13679
func Fn13679(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13687 github.com/goccy/linuxwasm2go/p6.Fn13687
func Fn13687(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13693 github.com/goccy/linuxwasm2go/p6.Fn13693
func Fn13693(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13694 github.com/goccy/linuxwasm2go/p6.Fn13694
func Fn13694(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13695 github.com/goccy/linuxwasm2go/p6.Fn13695
func Fn13695(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13700 github.com/goccy/linuxwasm2go/p5.Fn13700
func Fn13700(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13729 github.com/goccy/linuxwasm2go/p5.Fn13729
func Fn13729(m *base.Module, l0 int64)
//go:linkname Fn13734 github.com/goccy/linuxwasm2go/p6.Fn13734
func Fn13734(m *base.Module, l0 int64)
//go:linkname Fn13740 github.com/goccy/linuxwasm2go/p3.Fn13740
func Fn13740(m *base.Module, l0 int64) int32
//go:linkname Fn13743 github.com/goccy/linuxwasm2go/p1.Fn13743
func Fn13743(m *base.Module, l0 int64) int32
//go:linkname Fn13745 github.com/goccy/linuxwasm2go/p2.Fn13745
func Fn13745(m *base.Module, l0 int64) int32
//go:linkname Fn13747 github.com/goccy/linuxwasm2go/p3.Fn13747
func Fn13747(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13774 github.com/goccy/linuxwasm2go/p6.Fn13774
func Fn13774(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13796 github.com/goccy/linuxwasm2go/p3.Fn13796
func Fn13796(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13827 github.com/goccy/linuxwasm2go/p6.Fn13827
func Fn13827(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13838 github.com/goccy/linuxwasm2go/p6.Fn13838
func Fn13838(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13839 github.com/goccy/linuxwasm2go/p6.Fn13839
func Fn13839(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13846 github.com/goccy/linuxwasm2go/p6.Fn13846
func Fn13846(m *base.Module, l0 int64) int32
//go:linkname Fn13851 github.com/goccy/linuxwasm2go/p6.Fn13851
func Fn13851(m *base.Module, l0 int64) int64
//go:linkname Fn13852 github.com/goccy/linuxwasm2go/p6.Fn13852
func Fn13852(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13858 github.com/goccy/linuxwasm2go/p3.Fn13858
func Fn13858(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn13859 github.com/goccy/linuxwasm2go/p6.Fn13859
func Fn13859(m *base.Module, l0 int64)
//go:linkname Fn13860 github.com/goccy/linuxwasm2go/p2.Fn13860
func Fn13860(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn13862 github.com/goccy/linuxwasm2go/p2.Fn13862
func Fn13862(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn13882 github.com/goccy/linuxwasm2go/p6.Fn13882
func Fn13882(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn13901 github.com/goccy/linuxwasm2go/p5.Fn13901
func Fn13901(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn13932 github.com/goccy/linuxwasm2go/p6.Fn13932
func Fn13932(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13941 github.com/goccy/linuxwasm2go/p3.Fn13941
func Fn13941(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn13997 github.com/goccy/linuxwasm2go/p5.Fn13997
func Fn13997(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn13998 github.com/goccy/linuxwasm2go/p0.Fn13998
func Fn13998(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14000 github.com/goccy/linuxwasm2go/p0.Fn14000
func Fn14000(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn14026 github.com/goccy/linuxwasm2go/p6.Fn14026
func Fn14026(m *base.Module, l0 int64) int32
//go:linkname Fn14027 github.com/goccy/linuxwasm2go/p6.Fn14027
func Fn14027(m *base.Module, l0 int64)
//go:linkname Fn14033 github.com/goccy/linuxwasm2go/p3.Fn14033
func Fn14033(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14034 github.com/goccy/linuxwasm2go/p6.Fn14034
func Fn14034(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14036 github.com/goccy/linuxwasm2go/p6.Fn14036
func Fn14036(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14042 github.com/goccy/linuxwasm2go/p3.Fn14042
func Fn14042(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14045 github.com/goccy/linuxwasm2go/p0.Fn14045
func Fn14045(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14046 github.com/goccy/linuxwasm2go/p0.Fn14046
func Fn14046(m *base.Module, l0 int64)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p5.Fn14048
func Fn14048(m *base.Module, l0 int64) int64
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p3.Fn14051
func Fn14051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14064 github.com/goccy/linuxwasm2go/p0.Fn14064
func Fn14064(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn14081 github.com/goccy/linuxwasm2go/p0.Fn14081
func Fn14081(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14088 github.com/goccy/linuxwasm2go/p0.Fn14088
func Fn14088(m *base.Module, l0 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p5.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14092 github.com/goccy/linuxwasm2go/p5.Fn14092
func Fn14092(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14094 github.com/goccy/linuxwasm2go/p6.Fn14094
func Fn14094(m *base.Module, l0 int32)
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p0.Fn14095
func Fn14095(m *base.Module, l0 int64)
//go:linkname Fn14098 github.com/goccy/linuxwasm2go/p0.Fn14098
func Fn14098(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p3.Fn14099
func Fn14099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14100 github.com/goccy/linuxwasm2go/p5.Fn14100
func Fn14100(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14101 github.com/goccy/linuxwasm2go/p3.Fn14101
func Fn14101(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14102 github.com/goccy/linuxwasm2go/p6.Fn14102
func Fn14102(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p6.Fn14104
func Fn14104(m *base.Module, l0 int64) int64
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p6.Fn14105
func Fn14105(m *base.Module, l0 int64) int64
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p5.Fn14117
func Fn14117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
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
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p6.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn14173 github.com/goccy/linuxwasm2go/p3.Fn14173
func Fn14173(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14174 github.com/goccy/linuxwasm2go/p5.Fn14174
func Fn14174(m *base.Module, l0 int64) int64
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p0.Fn14176
func Fn14176(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14177 github.com/goccy/linuxwasm2go/p5.Fn14177
func Fn14177(m *base.Module, l0 int64)
//go:linkname Fn14179 github.com/goccy/linuxwasm2go/p6.Fn14179
func Fn14179(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p6.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14183 github.com/goccy/linuxwasm2go/p5.Fn14183
func Fn14183(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14186 github.com/goccy/linuxwasm2go/p5.Fn14186
func Fn14186(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p0.Fn14187
func Fn14187(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14189 github.com/goccy/linuxwasm2go/p0.Fn14189
func Fn14189(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14195 github.com/goccy/linuxwasm2go/p6.Fn14195
func Fn14195(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14197 github.com/goccy/linuxwasm2go/p5.Fn14197
func Fn14197(m *base.Module, l0 int64)
//go:linkname Fn14199 github.com/goccy/linuxwasm2go/p6.Fn14199
func Fn14199(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn15254 github.com/goccy/linuxwasm2go/p2.Fn15254
func Fn15254(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15255 github.com/goccy/linuxwasm2go/p2.Fn15255
func Fn15255(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15281 github.com/goccy/linuxwasm2go/p3.Fn15281
func Fn15281(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15286 github.com/goccy/linuxwasm2go/p3.Fn15286
func Fn15286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn15289 github.com/goccy/linuxwasm2go/p3.Fn15289
func Fn15289(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15290 github.com/goccy/linuxwasm2go/p5.Fn15290
func Fn15290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15291 github.com/goccy/linuxwasm2go/p3.Fn15291
func Fn15291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15299 github.com/goccy/linuxwasm2go/p5.Fn15299
func Fn15299(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15300 github.com/goccy/linuxwasm2go/p5.Fn15300
func Fn15300(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn15317 github.com/goccy/linuxwasm2go/p6.Fn15317
func Fn15317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15318 github.com/goccy/linuxwasm2go/p6.Fn15318
func Fn15318(m *base.Module)
//go:linkname Fn15342 github.com/goccy/linuxwasm2go/p1.Fn15342
func Fn15342(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15344 github.com/goccy/linuxwasm2go/p2.Fn15344
func Fn15344(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15345 github.com/goccy/linuxwasm2go/p1.Fn15345
func Fn15345(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p2.Fn15362
func Fn15362(m *base.Module, l0 int64)
//go:linkname Fn15370 github.com/goccy/linuxwasm2go/p6.Fn15370
func Fn15370(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15374 github.com/goccy/linuxwasm2go/p2.Fn15374
func Fn15374(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15390 github.com/goccy/linuxwasm2go/p1.Fn15390
func Fn15390(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15424 github.com/goccy/linuxwasm2go/p3.Fn15424
func Fn15424(m *base.Module, l0 int64, l1 int32)
