//go:build !arm64 && (!amd64 || !amd64.v2)

package p3

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p0.Fn150
func Fn150(m *base.Module)
//go:linkname Fn198 github.com/goccy/linuxwasm2go/p6.Fn198
func Fn198(m *base.Module) int64
//go:linkname Fn205 github.com/goccy/linuxwasm2go/p0.Fn205
func Fn205(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn206 github.com/goccy/linuxwasm2go/p0.Fn206
func Fn206(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn213 github.com/goccy/linuxwasm2go/p6.Fn213
func Fn213(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn215 github.com/goccy/linuxwasm2go/p6.Fn215
func Fn215(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn219 github.com/goccy/linuxwasm2go/p0.Fn219
func Fn219(m *base.Module, l0 int64)
//go:linkname Fn224 github.com/goccy/linuxwasm2go/p0.Fn224
func Fn224(m *base.Module, l0 int64)
//go:linkname Fn235 github.com/goccy/linuxwasm2go/p6.Fn235
func Fn235(m *base.Module, l0 int64) int64
//go:linkname Fn259 github.com/goccy/linuxwasm2go/p6.Fn259
func Fn259(m *base.Module) int32
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p0.Fn261
func Fn261(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn264 github.com/goccy/linuxwasm2go/p0.Fn264
func Fn264(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn265 github.com/goccy/linuxwasm2go/p0.Fn265
func Fn265(m *base.Module, l0 int32, l1 int32)
//go:linkname Fn283 github.com/goccy/linuxwasm2go/p0.Fn283
func Fn283(m *base.Module, l0 int64)
//go:linkname Fn284 github.com/goccy/linuxwasm2go/p6.Fn284
func Fn284(m *base.Module) int32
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
//go:linkname Fn352 github.com/goccy/linuxwasm2go/p6.Fn352
func Fn352(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn353 github.com/goccy/linuxwasm2go/p0.Fn353
func Fn353(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn354 github.com/goccy/linuxwasm2go/p0.Fn354
func Fn354(m *base.Module, l0 int32) int32
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p0.Fn355
func Fn355(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn361 github.com/goccy/linuxwasm2go/p6.Fn361
func Fn361(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p5.Fn362
func Fn362(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p0.Fn367
func Fn367(m *base.Module, l0 int64)
//go:linkname Fn377 github.com/goccy/linuxwasm2go/p0.Fn377
func Fn377(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn380 github.com/goccy/linuxwasm2go/p0.Fn380
func Fn380(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn381 github.com/goccy/linuxwasm2go/p0.Fn381
func Fn381(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn384 github.com/goccy/linuxwasm2go/p0.Fn384
func Fn384(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn386 github.com/goccy/linuxwasm2go/p0.Fn386
func Fn386(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn395 github.com/goccy/linuxwasm2go/p0.Fn395
func Fn395(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p0.Fn398
func Fn398(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn400 github.com/goccy/linuxwasm2go/p0.Fn400
func Fn400(m *base.Module, l0 int64)
//go:linkname Fn406 github.com/goccy/linuxwasm2go/p0.Fn406
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn412 github.com/goccy/linuxwasm2go/p0.Fn412
func Fn412(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn500 github.com/goccy/linuxwasm2go/p0.Fn500
func Fn500(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p4.Fn505
func Fn505(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn539 github.com/goccy/linuxwasm2go/p4.Fn539
func Fn539(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn552 github.com/goccy/linuxwasm2go/p5.Fn552
func Fn552(m *base.Module, l0 int64) int32
//go:linkname Fn553 github.com/goccy/linuxwasm2go/p4.Fn553
func Fn553(m *base.Module, l0 int64) int64
//go:linkname Fn563 github.com/goccy/linuxwasm2go/p4.Fn563
func Fn563(m *base.Module, l0 int64)
//go:linkname Fn589 github.com/goccy/linuxwasm2go/p0.Fn589
func Fn589(m *base.Module, l0 int64)
//go:linkname Fn595 github.com/goccy/linuxwasm2go/p6.Fn595
func Fn595(m *base.Module, l0 int64) int64
//go:linkname Fn600 github.com/goccy/linuxwasm2go/p6.Fn600
func Fn600(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p6.Fn607
func Fn607(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn691 github.com/goccy/linuxwasm2go/p1.Fn691
func Fn691(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn695 github.com/goccy/linuxwasm2go/p6.Fn695
func Fn695(m *base.Module, l0 int64)
//go:linkname Fn696 github.com/goccy/linuxwasm2go/p4.Fn696
func Fn696(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn697 github.com/goccy/linuxwasm2go/p6.Fn697
func Fn697(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn698 github.com/goccy/linuxwasm2go/p5.Fn698
func Fn698(m *base.Module, l0 int64, l1 int32) int64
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
//go:linkname Fn713 github.com/goccy/linuxwasm2go/p6.Fn713
func Fn713(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p5.Fn760
func Fn760(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn761 github.com/goccy/linuxwasm2go/p0.Fn761
func Fn761(m *base.Module, l0 int64)
//go:linkname Fn762 github.com/goccy/linuxwasm2go/p6.Fn762
func Fn762(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p0.Fn763
func Fn763(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn764 github.com/goccy/linuxwasm2go/p6.Fn764
func Fn764(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn765 github.com/goccy/linuxwasm2go/p0.Fn765
func Fn765(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn766 github.com/goccy/linuxwasm2go/p0.Fn766
func Fn766(m *base.Module, l0 int64)
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p0.Fn767
func Fn767(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn775 github.com/goccy/linuxwasm2go/p6.Fn775
func Fn775(m *base.Module, l0 int32) int32
//go:linkname Fn780 github.com/goccy/linuxwasm2go/p6.Fn780
func Fn780(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn787 github.com/goccy/linuxwasm2go/p6.Fn787
func Fn787(m *base.Module, l0 int64)
//go:linkname Fn788 github.com/goccy/linuxwasm2go/p6.Fn788
func Fn788(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p0.Fn790
func Fn790(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p0.Fn791
func Fn791(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn793 github.com/goccy/linuxwasm2go/p6.Fn793
func Fn793(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn796 github.com/goccy/linuxwasm2go/p0.Fn796
func Fn796(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p0.Fn814
func Fn814(m *base.Module, l0 int64) int64
//go:linkname Fn816 github.com/goccy/linuxwasm2go/p0.Fn816
func Fn816(m *base.Module, l0 int32)
//go:linkname Fn819 github.com/goccy/linuxwasm2go/p0.Fn819
func Fn819(m *base.Module) int32
//go:linkname Fn833 github.com/goccy/linuxwasm2go/p0.Fn833
func Fn833(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn843 github.com/goccy/linuxwasm2go/p4.Fn843
func Fn843(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn844 github.com/goccy/linuxwasm2go/p4.Fn844
func Fn844(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn849 github.com/goccy/linuxwasm2go/p5.Fn849
func Fn849(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p4.Fn855
func Fn855(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn879 github.com/goccy/linuxwasm2go/p2.Fn879
func Fn879(m *base.Module)
//go:linkname Fn885 github.com/goccy/linuxwasm2go/p0.Fn885
func Fn885(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn919 github.com/goccy/linuxwasm2go/p6.Fn919
func Fn919(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn938 github.com/goccy/linuxwasm2go/p0.Fn938
func Fn938(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn940 github.com/goccy/linuxwasm2go/p0.Fn940
func Fn940(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn943 github.com/goccy/linuxwasm2go/p0.Fn943
func Fn943(m *base.Module, l0 int64)
//go:linkname Fn946 github.com/goccy/linuxwasm2go/p0.Fn946
func Fn946(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn950 github.com/goccy/linuxwasm2go/p6.Fn950
func Fn950(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn964 github.com/goccy/linuxwasm2go/p5.Fn964
func Fn964(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn965 github.com/goccy/linuxwasm2go/p5.Fn965
func Fn965(m *base.Module, l0 int64) int64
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
//go:linkname Fn1020 github.com/goccy/linuxwasm2go/p6.Fn1020
func Fn1020(m *base.Module, l0 int64, l1 int32) int64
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
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p5.Fn1044
func Fn1044(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1064 github.com/goccy/linuxwasm2go/p6.Fn1064
func Fn1064(m *base.Module, l0 int64)
//go:linkname Fn1067 github.com/goccy/linuxwasm2go/p2.Fn1067
func Fn1067(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1069 github.com/goccy/linuxwasm2go/p2.Fn1069
func Fn1069(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p0.Fn1073
func Fn1073(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1075 github.com/goccy/linuxwasm2go/p4.Fn1075
func Fn1075(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1076 github.com/goccy/linuxwasm2go/p5.Fn1076
func Fn1076(m *base.Module, l0 int64, l1 int64, l2 int32)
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
//go:linkname Fn1118 github.com/goccy/linuxwasm2go/p6.Fn1118
func Fn1118(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1122 github.com/goccy/linuxwasm2go/p6.Fn1122
func Fn1122(m *base.Module, l0 int64)
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p0.Fn1123
func Fn1123(m *base.Module, l0 int64)
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p0.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1125 github.com/goccy/linuxwasm2go/p6.Fn1125
func Fn1125(m *base.Module, l0 int64) int32
//go:linkname Fn1126 github.com/goccy/linuxwasm2go/p0.Fn1126
func Fn1126(m *base.Module, l0 int64) int32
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
//go:linkname Fn1138 github.com/goccy/linuxwasm2go/p6.Fn1138
func Fn1138(m *base.Module, l0 int64)
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p0.Fn1139
func Fn1139(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p5.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1142 github.com/goccy/linuxwasm2go/p6.Fn1142
func Fn1142(m *base.Module, l0 int64)
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p0.Fn1143
func Fn1143(m *base.Module, l0 int64)
//go:linkname Fn1158 github.com/goccy/linuxwasm2go/p0.Fn1158
func Fn1158(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1179 github.com/goccy/linuxwasm2go/p0.Fn1179
func Fn1179(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1180 github.com/goccy/linuxwasm2go/p0.Fn1180
func Fn1180(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1194 github.com/goccy/linuxwasm2go/p2.Fn1194
func Fn1194(m *base.Module, l0 int64)
//go:linkname Fn1200 github.com/goccy/linuxwasm2go/p0.Fn1200
func Fn1200(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p6.Fn1239
func Fn1239(m *base.Module, l0 int64) int32
//go:linkname Fn1250 github.com/goccy/linuxwasm2go/p5.Fn1250
func Fn1250(m *base.Module, l0 int64)
//go:linkname Fn1252 github.com/goccy/linuxwasm2go/p2.Fn1252
func Fn1252(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1281 github.com/goccy/linuxwasm2go/p6.Fn1281
func Fn1281(m *base.Module, l0 int64)
//go:linkname Fn1282 github.com/goccy/linuxwasm2go/p5.Fn1282
func Fn1282(m *base.Module, l0 int64)
//go:linkname Fn1284 github.com/goccy/linuxwasm2go/p6.Fn1284
func Fn1284(m *base.Module, l0 int64)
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
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p5.Fn1303
func Fn1303(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn1308 github.com/goccy/linuxwasm2go/p6.Fn1308
func Fn1308(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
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
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p6.Fn1341
func Fn1341(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1348 github.com/goccy/linuxwasm2go/p0.Fn1348
func Fn1348(m *base.Module, l0 int64, l1 int64, l2 int32)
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
//go:linkname Fn1369 github.com/goccy/linuxwasm2go/p6.Fn1369
func Fn1369(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p6.Fn1385
func Fn1385(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p0.Fn1388
func Fn1388(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1389 github.com/goccy/linuxwasm2go/p0.Fn1389
func Fn1389(m *base.Module, l0 int64, l1 int32, l2 int32)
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
//go:linkname Fn1416 github.com/goccy/linuxwasm2go/p5.Fn1416
func Fn1416(m *base.Module, l0 int64)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p5.Fn1419
func Fn1419(m *base.Module)
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p5.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1431 github.com/goccy/linuxwasm2go/p6.Fn1431
func Fn1431(m *base.Module, l0 int64)
//go:linkname Fn1433 github.com/goccy/linuxwasm2go/p5.Fn1433
func Fn1433(m *base.Module) int64
//go:linkname Fn1434 github.com/goccy/linuxwasm2go/p6.Fn1434
func Fn1434(m *base.Module) int64
//go:linkname Fn1446 github.com/goccy/linuxwasm2go/p4.Fn1446
func Fn1446(m *base.Module, l0 int32)
//go:linkname Fn1488 github.com/goccy/linuxwasm2go/p5.Fn1488
func Fn1488(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p6.Fn1489
func Fn1489(m *base.Module, l0 int64) int64
//go:linkname Fn1492 github.com/goccy/linuxwasm2go/p6.Fn1492
func Fn1492(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1493 github.com/goccy/linuxwasm2go/p6.Fn1493
func Fn1493(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1509 github.com/goccy/linuxwasm2go/p0.Fn1509
func Fn1509(m *base.Module, l0 int64)
//go:linkname Fn1555 github.com/goccy/linuxwasm2go/p5.Fn1555
func Fn1555(m *base.Module, l0 int32, l1 int64, l2 int32) int64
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
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p6.Fn1620
func Fn1620(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn1621 github.com/goccy/linuxwasm2go/p0.Fn1621
func Fn1621(m *base.Module, l0 int64)
//go:linkname Fn1630 github.com/goccy/linuxwasm2go/p0.Fn1630
func Fn1630(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1632 github.com/goccy/linuxwasm2go/p5.Fn1632
func Fn1632(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn1633 github.com/goccy/linuxwasm2go/p0.Fn1633
func Fn1633(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn1634 github.com/goccy/linuxwasm2go/p0.Fn1634
func Fn1634(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1646 github.com/goccy/linuxwasm2go/p0.Fn1646
func Fn1646(m *base.Module, l0 int64)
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
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p4.Fn1681
func Fn1681(m *base.Module, l0 int64) int32
//go:linkname Fn1699 github.com/goccy/linuxwasm2go/p4.Fn1699
func Fn1699(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1700 github.com/goccy/linuxwasm2go/p0.Fn1700
func Fn1700(m *base.Module, l0 int64)
//go:linkname Fn1708 github.com/goccy/linuxwasm2go/p0.Fn1708
func Fn1708(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn1717 github.com/goccy/linuxwasm2go/p4.Fn1717
func Fn1717(m *base.Module, l0 int64)
//go:linkname Fn1722 github.com/goccy/linuxwasm2go/p4.Fn1722
func Fn1722(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1794 github.com/goccy/linuxwasm2go/p0.Fn1794
func Fn1794(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1796 github.com/goccy/linuxwasm2go/p0.Fn1796
func Fn1796(m *base.Module, l0 int64)
//go:linkname Fn1817 github.com/goccy/linuxwasm2go/p0.Fn1817
func Fn1817(m *base.Module, l0 int64)
//go:linkname Fn1844 github.com/goccy/linuxwasm2go/p0.Fn1844
func Fn1844(m *base.Module, l0 int64)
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
//go:linkname Fn1874 github.com/goccy/linuxwasm2go/p6.Fn1874
func Fn1874(m *base.Module, l0 int64) int64
//go:linkname Fn1883 github.com/goccy/linuxwasm2go/p0.Fn1883
func Fn1883(m *base.Module, l0 int64)
//go:linkname Fn1917 github.com/goccy/linuxwasm2go/p6.Fn1917
func Fn1917(m *base.Module, l0 int64)
//go:linkname Fn1918 github.com/goccy/linuxwasm2go/p0.Fn1918
func Fn1918(m *base.Module, l0 int64)
//go:linkname Fn1923 github.com/goccy/linuxwasm2go/p0.Fn1923
func Fn1923(m *base.Module, l0 int64)
//go:linkname Fn1962 github.com/goccy/linuxwasm2go/p0.Fn1962
func Fn1962(m *base.Module, l0 int64)
//go:linkname Fn1964 github.com/goccy/linuxwasm2go/p6.Fn1964
func Fn1964(m *base.Module, l0 int64) int32
//go:linkname Fn1966 github.com/goccy/linuxwasm2go/p6.Fn1966
func Fn1966(m *base.Module, l0 int64) int32
//go:linkname Fn1967 github.com/goccy/linuxwasm2go/p0.Fn1967
func Fn1967(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1968 github.com/goccy/linuxwasm2go/p0.Fn1968
func Fn1968(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p5.Fn1973
func Fn1973(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p0.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p0.Fn1988
func Fn1988(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1990 github.com/goccy/linuxwasm2go/p0.Fn1990
func Fn1990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1991 github.com/goccy/linuxwasm2go/p6.Fn1991
func Fn1991(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1994 github.com/goccy/linuxwasm2go/p4.Fn1994
func Fn1994(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p6.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1997 github.com/goccy/linuxwasm2go/p6.Fn1997
func Fn1997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1999 github.com/goccy/linuxwasm2go/p5.Fn1999
func Fn1999(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2005 github.com/goccy/linuxwasm2go/p4.Fn2005
func Fn2005(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p4.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2011 github.com/goccy/linuxwasm2go/p6.Fn2011
func Fn2011(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2024 github.com/goccy/linuxwasm2go/p5.Fn2024
func Fn2024(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2025 github.com/goccy/linuxwasm2go/p0.Fn2025
func Fn2025(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2048 github.com/goccy/linuxwasm2go/p6.Fn2048
func Fn2048(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2052 github.com/goccy/linuxwasm2go/p0.Fn2052
func Fn2052(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2053 github.com/goccy/linuxwasm2go/p0.Fn2053
func Fn2053(m *base.Module, l0 int64)
//go:linkname Fn2054 github.com/goccy/linuxwasm2go/p5.Fn2054
func Fn2054(m *base.Module, l0 int64) int32
//go:linkname Fn2058 github.com/goccy/linuxwasm2go/p0.Fn2058
func Fn2058(m *base.Module, l0 int64) int32
//go:linkname Fn2059 github.com/goccy/linuxwasm2go/p0.Fn2059
func Fn2059(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p4.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2064 github.com/goccy/linuxwasm2go/p6.Fn2064
func Fn2064(m *base.Module, l0 int64) int32
//go:linkname Fn2067 github.com/goccy/linuxwasm2go/p4.Fn2067
func Fn2067(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p0.Fn2068
func Fn2068(m *base.Module, l0 int64)
//go:linkname Fn2080 github.com/goccy/linuxwasm2go/p5.Fn2080
func Fn2080(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2081 github.com/goccy/linuxwasm2go/p4.Fn2081
func Fn2081(m *base.Module, l0 int64)
//go:linkname Fn2084 github.com/goccy/linuxwasm2go/p4.Fn2084
func Fn2084(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2086 github.com/goccy/linuxwasm2go/p4.Fn2086
func Fn2086(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2087 github.com/goccy/linuxwasm2go/p0.Fn2087
func Fn2087(m *base.Module, l0 int64)
//go:linkname Fn2088 github.com/goccy/linuxwasm2go/p0.Fn2088
func Fn2088(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2091 github.com/goccy/linuxwasm2go/p0.Fn2091
func Fn2091(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p0.Fn2092
func Fn2092(m *base.Module, l0 int64)
//go:linkname Fn2096 github.com/goccy/linuxwasm2go/p0.Fn2096
func Fn2096(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2097 github.com/goccy/linuxwasm2go/p0.Fn2097
func Fn2097(m *base.Module)
//go:linkname Fn2101 github.com/goccy/linuxwasm2go/p0.Fn2101
func Fn2101(m *base.Module)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p0.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p0.Fn2106
func Fn2106(m *base.Module, l0 int64)
//go:linkname Fn2107 github.com/goccy/linuxwasm2go/p0.Fn2107
func Fn2107(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p5.Fn2117
func Fn2117(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2121 github.com/goccy/linuxwasm2go/p0.Fn2121
func Fn2121(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2137 github.com/goccy/linuxwasm2go/p4.Fn2137
func Fn2137(m *base.Module, l0 int64)
//go:linkname Fn2144 github.com/goccy/linuxwasm2go/p0.Fn2144
func Fn2144(m *base.Module, l0 int64)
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
//go:linkname Fn2230 github.com/goccy/linuxwasm2go/p6.Fn2230
func Fn2230(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p6.Fn2233
func Fn2233(m *base.Module, l0 int64) int64
//go:linkname Fn2245 github.com/goccy/linuxwasm2go/p6.Fn2245
func Fn2245(m *base.Module, l0 int64) int64
//go:linkname Fn2248 github.com/goccy/linuxwasm2go/p0.Fn2248
func Fn2248(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2270 github.com/goccy/linuxwasm2go/p6.Fn2270
func Fn2270(m *base.Module, l0 int64) int64
//go:linkname Fn2298 github.com/goccy/linuxwasm2go/p0.Fn2298
func Fn2298(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2300 github.com/goccy/linuxwasm2go/p0.Fn2300
func Fn2300(m *base.Module, l0 int32) int64
//go:linkname Fn2304 github.com/goccy/linuxwasm2go/p0.Fn2304
func Fn2304(m *base.Module, l0 int64)
//go:linkname Fn2311 github.com/goccy/linuxwasm2go/p4.Fn2311
func Fn2311(m *base.Module, l0 int32)
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p5.Fn2320
func Fn2320(m *base.Module, l0 int64) int64
//go:linkname Fn2324 github.com/goccy/linuxwasm2go/p6.Fn2324
func Fn2324(m *base.Module, l0 int64)
//go:linkname Fn2325 github.com/goccy/linuxwasm2go/p0.Fn2325
func Fn2325(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2335 github.com/goccy/linuxwasm2go/p0.Fn2335
func Fn2335(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2349 github.com/goccy/linuxwasm2go/p6.Fn2349
func Fn2349(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2351 github.com/goccy/linuxwasm2go/p4.Fn2351
func Fn2351(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2356 github.com/goccy/linuxwasm2go/p4.Fn2356
func Fn2356(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2357 github.com/goccy/linuxwasm2go/p6.Fn2357
func Fn2357(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2358 github.com/goccy/linuxwasm2go/p6.Fn2358
func Fn2358(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2375 github.com/goccy/linuxwasm2go/p0.Fn2375
func Fn2375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2376 github.com/goccy/linuxwasm2go/p6.Fn2376
func Fn2376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2380 github.com/goccy/linuxwasm2go/p0.Fn2380
func Fn2380(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2382 github.com/goccy/linuxwasm2go/p6.Fn2382
func Fn2382(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2383 github.com/goccy/linuxwasm2go/p4.Fn2383
func Fn2383(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2384 github.com/goccy/linuxwasm2go/p0.Fn2384
func Fn2384(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2385 github.com/goccy/linuxwasm2go/p0.Fn2385
func Fn2385(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn2386 github.com/goccy/linuxwasm2go/p0.Fn2386
func Fn2386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2389 github.com/goccy/linuxwasm2go/p0.Fn2389
func Fn2389(m *base.Module, l0 int64) int64
//go:linkname Fn2399 github.com/goccy/linuxwasm2go/p0.Fn2399
func Fn2399(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p0.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2403 github.com/goccy/linuxwasm2go/p0.Fn2403
func Fn2403(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2418 github.com/goccy/linuxwasm2go/p0.Fn2418
func Fn2418(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p6.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2420 github.com/goccy/linuxwasm2go/p0.Fn2420
func Fn2420(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p6.Fn2421
func Fn2421(m *base.Module, l0 int64)
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p0.Fn2436
func Fn2436(m *base.Module)
//go:linkname Fn2437 github.com/goccy/linuxwasm2go/p0.Fn2437
func Fn2437(m *base.Module)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p0.Fn2438
func Fn2438(m *base.Module, l0 int64)
//go:linkname Fn2458 github.com/goccy/linuxwasm2go/p6.Fn2458
func Fn2458(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2468 github.com/goccy/linuxwasm2go/p0.Fn2468
func Fn2468(m *base.Module, l0 int64)
//go:linkname Fn2474 github.com/goccy/linuxwasm2go/p6.Fn2474
func Fn2474(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2481 github.com/goccy/linuxwasm2go/p0.Fn2481
func Fn2481(m *base.Module, l0 int64)
//go:linkname Fn2494 github.com/goccy/linuxwasm2go/p4.Fn2494
func Fn2494(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2497 github.com/goccy/linuxwasm2go/p6.Fn2497
func Fn2497(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2510 github.com/goccy/linuxwasm2go/p0.Fn2510
func Fn2510(m *base.Module, l0 int64)
//go:linkname Fn2511 github.com/goccy/linuxwasm2go/p0.Fn2511
func Fn2511(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2521 github.com/goccy/linuxwasm2go/p0.Fn2521
func Fn2521(m *base.Module, l0 int64) int32
//go:linkname Fn2527 github.com/goccy/linuxwasm2go/p0.Fn2527
func Fn2527(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2528 github.com/goccy/linuxwasm2go/p0.Fn2528
func Fn2528(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn2536 github.com/goccy/linuxwasm2go/p0.Fn2536
func Fn2536(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2538 github.com/goccy/linuxwasm2go/p0.Fn2538
func Fn2538(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2544 github.com/goccy/linuxwasm2go/p0.Fn2544
func Fn2544(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2557 github.com/goccy/linuxwasm2go/p4.Fn2557
func Fn2557(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2560 github.com/goccy/linuxwasm2go/p0.Fn2560
func Fn2560(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2579 github.com/goccy/linuxwasm2go/p0.Fn2579
func Fn2579(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2583 github.com/goccy/linuxwasm2go/p5.Fn2583
func Fn2583(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn2587 github.com/goccy/linuxwasm2go/p0.Fn2587
func Fn2587(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2592 github.com/goccy/linuxwasm2go/p5.Fn2592
func Fn2592(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn2596 github.com/goccy/linuxwasm2go/p0.Fn2596
func Fn2596(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2602 github.com/goccy/linuxwasm2go/p0.Fn2602
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn2605 github.com/goccy/linuxwasm2go/p0.Fn2605
func Fn2605(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2606 github.com/goccy/linuxwasm2go/p0.Fn2606
func Fn2606(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2645 github.com/goccy/linuxwasm2go/p6.Fn2645
func Fn2645(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2656 github.com/goccy/linuxwasm2go/p5.Fn2656
func Fn2656(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2659 github.com/goccy/linuxwasm2go/p0.Fn2659
func Fn2659(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p0.Fn2660
func Fn2660(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2661 github.com/goccy/linuxwasm2go/p0.Fn2661
func Fn2661(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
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
//go:linkname Fn2690 github.com/goccy/linuxwasm2go/p0.Fn2690
func Fn2690(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2699 github.com/goccy/linuxwasm2go/p2.Fn2699
func Fn2699(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn2713 github.com/goccy/linuxwasm2go/p0.Fn2713
func Fn2713(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2717 github.com/goccy/linuxwasm2go/p0.Fn2717
func Fn2717(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2719 github.com/goccy/linuxwasm2go/p0.Fn2719
func Fn2719(m *base.Module, l0 int64)
//go:linkname Fn2720 github.com/goccy/linuxwasm2go/p0.Fn2720
func Fn2720(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2763 github.com/goccy/linuxwasm2go/p1.Fn2763
func Fn2763(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2772 github.com/goccy/linuxwasm2go/p5.Fn2772
func Fn2772(m *base.Module, l0 int64)
//go:linkname Fn2792 github.com/goccy/linuxwasm2go/p0.Fn2792
func Fn2792(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2844 github.com/goccy/linuxwasm2go/p0.Fn2844
func Fn2844(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2847 github.com/goccy/linuxwasm2go/p0.Fn2847
func Fn2847(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2848 github.com/goccy/linuxwasm2go/p6.Fn2848
func Fn2848(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2851 github.com/goccy/linuxwasm2go/p5.Fn2851
func Fn2851(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2853 github.com/goccy/linuxwasm2go/p4.Fn2853
func Fn2853(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2857 github.com/goccy/linuxwasm2go/p0.Fn2857
func Fn2857(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p0.Fn2872
func Fn2872(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2886 github.com/goccy/linuxwasm2go/p4.Fn2886
func Fn2886(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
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
//go:linkname Fn2922 github.com/goccy/linuxwasm2go/p0.Fn2922
func Fn2922(m *base.Module, l0 int64)
//go:linkname Fn2925 github.com/goccy/linuxwasm2go/p6.Fn2925
func Fn2925(m *base.Module, l0 int64)
//go:linkname Fn2927 github.com/goccy/linuxwasm2go/p0.Fn2927
func Fn2927(m *base.Module, l0 int64)
//go:linkname Fn2928 github.com/goccy/linuxwasm2go/p6.Fn2928
func Fn2928(m *base.Module, l0 int64) int32
//go:linkname Fn2938 github.com/goccy/linuxwasm2go/p4.Fn2938
func Fn2938(m *base.Module, l0 int64) int32
//go:linkname Fn2950 github.com/goccy/linuxwasm2go/p6.Fn2950
func Fn2950(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2963 github.com/goccy/linuxwasm2go/p5.Fn2963
func Fn2963(m *base.Module, l0 int64) int32
//go:linkname Fn2972 github.com/goccy/linuxwasm2go/p4.Fn2972
func Fn2972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2980 github.com/goccy/linuxwasm2go/p6.Fn2980
func Fn2980(m *base.Module, l0 int64)
//go:linkname Fn2981 github.com/goccy/linuxwasm2go/p6.Fn2981
func Fn2981(m *base.Module, l0 int64)
//go:linkname Fn2987 github.com/goccy/linuxwasm2go/p4.Fn2987
func Fn2987(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn2989 github.com/goccy/linuxwasm2go/p4.Fn2989
func Fn2989(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3001 github.com/goccy/linuxwasm2go/p6.Fn3001
func Fn3001(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3003 github.com/goccy/linuxwasm2go/p5.Fn3003
func Fn3003(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p0.Fn3021
func Fn3021(m *base.Module, l0 int64)
//go:linkname Fn3022 github.com/goccy/linuxwasm2go/p0.Fn3022
func Fn3022(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p6.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3032 github.com/goccy/linuxwasm2go/p6.Fn3032
func Fn3032(m *base.Module, l0 int64)
//go:linkname Fn3055 github.com/goccy/linuxwasm2go/p6.Fn3055
func Fn3055(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn3067 github.com/goccy/linuxwasm2go/p6.Fn3067
func Fn3067(m *base.Module, l0 int64) int32
//go:linkname Fn3069 github.com/goccy/linuxwasm2go/p6.Fn3069
func Fn3069(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3070 github.com/goccy/linuxwasm2go/p5.Fn3070
func Fn3070(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3071 github.com/goccy/linuxwasm2go/p0.Fn3071
func Fn3071(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3082 github.com/goccy/linuxwasm2go/p0.Fn3082
func Fn3082(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3083 github.com/goccy/linuxwasm2go/p0.Fn3083
func Fn3083(m *base.Module, l0 int64)
//go:linkname Fn3084 github.com/goccy/linuxwasm2go/p5.Fn3084
func Fn3084(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3086 github.com/goccy/linuxwasm2go/p5.Fn3086
func Fn3086(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn3098 github.com/goccy/linuxwasm2go/p5.Fn3098
func Fn3098(m *base.Module, l0 int64) int32
//go:linkname Fn3100 github.com/goccy/linuxwasm2go/p0.Fn3100
func Fn3100(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3103 github.com/goccy/linuxwasm2go/p6.Fn3103
func Fn3103(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p6.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3114 github.com/goccy/linuxwasm2go/p0.Fn3114
func Fn3114(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3118 github.com/goccy/linuxwasm2go/p6.Fn3118
func Fn3118(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn3120 github.com/goccy/linuxwasm2go/p5.Fn3120
func Fn3120(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn3123 github.com/goccy/linuxwasm2go/p5.Fn3123
func Fn3123(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3126 github.com/goccy/linuxwasm2go/p5.Fn3126
func Fn3126(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3128 github.com/goccy/linuxwasm2go/p0.Fn3128
func Fn3128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3155 github.com/goccy/linuxwasm2go/p0.Fn3155
func Fn3155(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3180 github.com/goccy/linuxwasm2go/p6.Fn3180
func Fn3180(m *base.Module, l0 int64)
//go:linkname Fn3181 github.com/goccy/linuxwasm2go/p0.Fn3181
func Fn3181(m *base.Module, l0 int64)
//go:linkname Fn3182 github.com/goccy/linuxwasm2go/p0.Fn3182
func Fn3182(m *base.Module, l0 int64) int32
//go:linkname Fn3183 github.com/goccy/linuxwasm2go/p0.Fn3183
func Fn3183(m *base.Module, l0 int64)
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p6.Fn3186
func Fn3186(m *base.Module, l0 int64)
//go:linkname Fn3189 github.com/goccy/linuxwasm2go/p0.Fn3189
func Fn3189(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3202 github.com/goccy/linuxwasm2go/p5.Fn3202
func Fn3202(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p0.Fn3204
func Fn3204(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p0.Fn3214
func Fn3214(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p0.Fn3219
func Fn3219(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3220 github.com/goccy/linuxwasm2go/p0.Fn3220
func Fn3220(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3223 github.com/goccy/linuxwasm2go/p4.Fn3223
func Fn3223(m *base.Module, l0 int64) int64
//go:linkname Fn3224 github.com/goccy/linuxwasm2go/p5.Fn3224
func Fn3224(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3229 github.com/goccy/linuxwasm2go/p6.Fn3229
func Fn3229(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3233 github.com/goccy/linuxwasm2go/p6.Fn3233
func Fn3233(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3235 github.com/goccy/linuxwasm2go/p2.Fn3235
func Fn3235(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3236 github.com/goccy/linuxwasm2go/p6.Fn3236
func Fn3236(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3241 github.com/goccy/linuxwasm2go/p6.Fn3241
func Fn3241(m *base.Module) int64
//go:linkname Fn3249 github.com/goccy/linuxwasm2go/p6.Fn3249
func Fn3249(m *base.Module, l0 int64)
//go:linkname Fn3252 github.com/goccy/linuxwasm2go/p6.Fn3252
func Fn3252(m *base.Module, l0 int64)
//go:linkname Fn3254 github.com/goccy/linuxwasm2go/p6.Fn3254
func Fn3254(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3258 github.com/goccy/linuxwasm2go/p6.Fn3258
func Fn3258(m *base.Module, l0 int64)
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p0.Fn3261
func Fn3261(m *base.Module, l0 int64)
//go:linkname Fn3264 github.com/goccy/linuxwasm2go/p6.Fn3264
func Fn3264(m *base.Module, l0 int64) int64
//go:linkname Fn3265 github.com/goccy/linuxwasm2go/p6.Fn3265
func Fn3265(m *base.Module, l0 int64)
//go:linkname Fn3266 github.com/goccy/linuxwasm2go/p0.Fn3266
func Fn3266(m *base.Module, l0 int64)
//go:linkname Fn3269 github.com/goccy/linuxwasm2go/p5.Fn3269
func Fn3269(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3272 github.com/goccy/linuxwasm2go/p5.Fn3272
func Fn3272(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p6.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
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
//go:linkname Fn3287 github.com/goccy/linuxwasm2go/p5.Fn3287
func Fn3287(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3290 github.com/goccy/linuxwasm2go/p0.Fn3290
func Fn3290(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3297 github.com/goccy/linuxwasm2go/p0.Fn3297
func Fn3297(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p6.Fn3301
func Fn3301(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p6.Fn3303
func Fn3303(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3305 github.com/goccy/linuxwasm2go/p0.Fn3305
func Fn3305(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3309 github.com/goccy/linuxwasm2go/p0.Fn3309
func Fn3309(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p0.Fn3311
func Fn3311(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3314 github.com/goccy/linuxwasm2go/p6.Fn3314
func Fn3314(m *base.Module, l0 int64)
//go:linkname Fn3316 github.com/goccy/linuxwasm2go/p6.Fn3316
func Fn3316(m *base.Module, l0 int64)
//go:linkname Fn3329 github.com/goccy/linuxwasm2go/p0.Fn3329
func Fn3329(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3330 github.com/goccy/linuxwasm2go/p0.Fn3330
func Fn3330(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p0.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3346 github.com/goccy/linuxwasm2go/p6.Fn3346
func Fn3346(m *base.Module, l0 int64, l1 int32) int64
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
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p0.Fn3389
func Fn3389(m *base.Module, l0 int64)
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p6.Fn3390
func Fn3390(m *base.Module, l0 int64) int64
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p0.Fn3392
func Fn3392(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3397 github.com/goccy/linuxwasm2go/p6.Fn3397
func Fn3397(m *base.Module, l0 int64) int32
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p0.Fn3399
func Fn3399(m *base.Module, l0 int64)
//go:linkname Fn3400 github.com/goccy/linuxwasm2go/p0.Fn3400
func Fn3400(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3402 github.com/goccy/linuxwasm2go/p0.Fn3402
func Fn3402(m *base.Module)
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p0.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p0.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3417 github.com/goccy/linuxwasm2go/p0.Fn3417
func Fn3417(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3426 github.com/goccy/linuxwasm2go/p5.Fn3426
func Fn3426(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p0.Fn3428
func Fn3428(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p0.Fn3429
func Fn3429(m *base.Module, l0 int64)
//go:linkname Fn3467 github.com/goccy/linuxwasm2go/p5.Fn3467
func Fn3467(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3472 github.com/goccy/linuxwasm2go/p4.Fn3472
func Fn3472(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3473 github.com/goccy/linuxwasm2go/p5.Fn3473
func Fn3473(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3483 github.com/goccy/linuxwasm2go/p5.Fn3483
func Fn3483(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3495 github.com/goccy/linuxwasm2go/p6.Fn3495
func Fn3495(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3497 github.com/goccy/linuxwasm2go/p5.Fn3497
func Fn3497(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3498 github.com/goccy/linuxwasm2go/p6.Fn3498
func Fn3498(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3501 github.com/goccy/linuxwasm2go/p5.Fn3501
func Fn3501(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p5.Fn3531
func Fn3531(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3535 github.com/goccy/linuxwasm2go/p4.Fn3535
func Fn3535(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3536 github.com/goccy/linuxwasm2go/p0.Fn3536
func Fn3536(m *base.Module, l0 int64)
//go:linkname Fn3581 github.com/goccy/linuxwasm2go/p6.Fn3581
func Fn3581(m *base.Module, l0 int64) int64
//go:linkname Fn3584 github.com/goccy/linuxwasm2go/p6.Fn3584
func Fn3584(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3587 github.com/goccy/linuxwasm2go/p5.Fn3587
func Fn3587(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3598 github.com/goccy/linuxwasm2go/p6.Fn3598
func Fn3598(m *base.Module, l0 int64)
//go:linkname Fn3603 github.com/goccy/linuxwasm2go/p0.Fn3603
func Fn3603(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3606 github.com/goccy/linuxwasm2go/p5.Fn3606
func Fn3606(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3607 github.com/goccy/linuxwasm2go/p6.Fn3607
func Fn3607(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3611 github.com/goccy/linuxwasm2go/p0.Fn3611
func Fn3611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3612 github.com/goccy/linuxwasm2go/p6.Fn3612
func Fn3612(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3615 github.com/goccy/linuxwasm2go/p0.Fn3615
func Fn3615(m *base.Module, l0 int64) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p0.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3617 github.com/goccy/linuxwasm2go/p0.Fn3617
func Fn3617(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p0.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3620 github.com/goccy/linuxwasm2go/p0.Fn3620
func Fn3620(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3622 github.com/goccy/linuxwasm2go/p5.Fn3622
func Fn3622(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3628 github.com/goccy/linuxwasm2go/p4.Fn3628
func Fn3628(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3634 github.com/goccy/linuxwasm2go/p5.Fn3634
func Fn3634(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3635 github.com/goccy/linuxwasm2go/p5.Fn3635
func Fn3635(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3639 github.com/goccy/linuxwasm2go/p4.Fn3639
func Fn3639(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p5.Fn3653
func Fn3653(m *base.Module, l0 int64) int32
//go:linkname Fn3661 github.com/goccy/linuxwasm2go/p6.Fn3661
func Fn3661(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3662 github.com/goccy/linuxwasm2go/p6.Fn3662
func Fn3662(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3688 github.com/goccy/linuxwasm2go/p6.Fn3688
func Fn3688(m *base.Module, l0 int64) int32
//go:linkname Fn3689 github.com/goccy/linuxwasm2go/p6.Fn3689
func Fn3689(m *base.Module, l0 int64) int32
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p4.Fn3705
func Fn3705(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3706 github.com/goccy/linuxwasm2go/p5.Fn3706
func Fn3706(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3711 github.com/goccy/linuxwasm2go/p4.Fn3711
func Fn3711(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3712 github.com/goccy/linuxwasm2go/p4.Fn3712
func Fn3712(m *base.Module, l0 int64)
//go:linkname Fn3714 github.com/goccy/linuxwasm2go/p6.Fn3714
func Fn3714(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3715 github.com/goccy/linuxwasm2go/p6.Fn3715
func Fn3715(m *base.Module, l0 int64)
//go:linkname Fn3717 github.com/goccy/linuxwasm2go/p5.Fn3717
func Fn3717(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3741 github.com/goccy/linuxwasm2go/p6.Fn3741
func Fn3741(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3742 github.com/goccy/linuxwasm2go/p6.Fn3742
func Fn3742(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3743 github.com/goccy/linuxwasm2go/p6.Fn3743
func Fn3743(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3744 github.com/goccy/linuxwasm2go/p6.Fn3744
func Fn3744(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3747 github.com/goccy/linuxwasm2go/p4.Fn3747
func Fn3747(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p0.Fn3751
func Fn3751(m *base.Module, l0 int64)
//go:linkname Fn3756 github.com/goccy/linuxwasm2go/p6.Fn3756
func Fn3756(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3778 github.com/goccy/linuxwasm2go/p6.Fn3778
func Fn3778(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn3816 github.com/goccy/linuxwasm2go/p6.Fn3816
func Fn3816(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p5.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3833 github.com/goccy/linuxwasm2go/p5.Fn3833
func Fn3833(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p6.Fn3837
func Fn3837(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3840 github.com/goccy/linuxwasm2go/p2.Fn3840
func Fn3840(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3844 github.com/goccy/linuxwasm2go/p4.Fn3844
func Fn3844(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3849 github.com/goccy/linuxwasm2go/p6.Fn3849
func Fn3849(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3850 github.com/goccy/linuxwasm2go/p6.Fn3850
func Fn3850(m *base.Module, l0 int64) int32
//go:linkname Fn3852 github.com/goccy/linuxwasm2go/p6.Fn3852
func Fn3852(m *base.Module, l0 int64) int32
//go:linkname Fn3881 github.com/goccy/linuxwasm2go/p0.Fn3881
func Fn3881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn3882 github.com/goccy/linuxwasm2go/p0.Fn3882
func Fn3882(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn3897 github.com/goccy/linuxwasm2go/p0.Fn3897
func Fn3897(m *base.Module, l0 int64)
//go:linkname Fn3898 github.com/goccy/linuxwasm2go/p0.Fn3898
func Fn3898(m *base.Module, l0 int64)
//go:linkname Fn3900 github.com/goccy/linuxwasm2go/p0.Fn3900
func Fn3900(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3905 github.com/goccy/linuxwasm2go/p0.Fn3905
func Fn3905(m *base.Module, l0 int64)
//go:linkname Fn3999 github.com/goccy/linuxwasm2go/p6.Fn3999
func Fn3999(m *base.Module, l0 int64)
//go:linkname Fn4009 github.com/goccy/linuxwasm2go/p0.Fn4009
func Fn4009(m *base.Module, l0 int64)
//go:linkname Fn4044 github.com/goccy/linuxwasm2go/p0.Fn4044
func Fn4044(m *base.Module, l0 int64)
//go:linkname Fn4045 github.com/goccy/linuxwasm2go/p0.Fn4045
func Fn4045(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4050 github.com/goccy/linuxwasm2go/p5.Fn4050
func Fn4050(m *base.Module, l0 int64)
//go:linkname Fn4052 github.com/goccy/linuxwasm2go/p0.Fn4052
func Fn4052(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4053 github.com/goccy/linuxwasm2go/p0.Fn4053
func Fn4053(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4054 github.com/goccy/linuxwasm2go/p0.Fn4054
func Fn4054(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p4.Fn4132
func Fn4132(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4137 github.com/goccy/linuxwasm2go/p5.Fn4137
func Fn4137(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4161 github.com/goccy/linuxwasm2go/p6.Fn4161
func Fn4161(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4163 github.com/goccy/linuxwasm2go/p4.Fn4163
func Fn4163(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4165 github.com/goccy/linuxwasm2go/p6.Fn4165
func Fn4165(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p6.Fn4171
func Fn4171(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4172 github.com/goccy/linuxwasm2go/p5.Fn4172
func Fn4172(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn4179 github.com/goccy/linuxwasm2go/p4.Fn4179
func Fn4179(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4180 github.com/goccy/linuxwasm2go/p2.Fn4180
func Fn4180(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4181 github.com/goccy/linuxwasm2go/p4.Fn4181
func Fn4181(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4185 github.com/goccy/linuxwasm2go/p4.Fn4185
func Fn4185(m *base.Module, l0 int64) int64
//go:linkname Fn4189 github.com/goccy/linuxwasm2go/p2.Fn4189
func Fn4189(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4241 github.com/goccy/linuxwasm2go/p0.Fn4241
func Fn4241(m *base.Module, l0 int64)
//go:linkname Fn4284 github.com/goccy/linuxwasm2go/p6.Fn4284
func Fn4284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4358 github.com/goccy/linuxwasm2go/p6.Fn4358
func Fn4358(m *base.Module, l0 int64) int32
//go:linkname Fn4364 github.com/goccy/linuxwasm2go/p4.Fn4364
func Fn4364(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p4.Fn4366
func Fn4366(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4370 github.com/goccy/linuxwasm2go/p6.Fn4370
func Fn4370(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4375 github.com/goccy/linuxwasm2go/p5.Fn4375
func Fn4375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4376 github.com/goccy/linuxwasm2go/p4.Fn4376
func Fn4376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4456 github.com/goccy/linuxwasm2go/p6.Fn4456
func Fn4456(m *base.Module, l0 int64)
//go:linkname Fn4457 github.com/goccy/linuxwasm2go/p4.Fn4457
func Fn4457(m *base.Module, l0 int64)
//go:linkname Fn4458 github.com/goccy/linuxwasm2go/p6.Fn4458
func Fn4458(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4459 github.com/goccy/linuxwasm2go/p5.Fn4459
func Fn4459(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4460 github.com/goccy/linuxwasm2go/p4.Fn4460
func Fn4460(m *base.Module, l0 int64)
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p6.Fn4463
func Fn4463(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4464 github.com/goccy/linuxwasm2go/p6.Fn4464
func Fn4464(m *base.Module, l0 int64)
//go:linkname Fn4507 github.com/goccy/linuxwasm2go/p4.Fn4507
func Fn4507(m *base.Module, l0 int64) int32
//go:linkname Fn4528 github.com/goccy/linuxwasm2go/p6.Fn4528
func Fn4528(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4531 github.com/goccy/linuxwasm2go/p0.Fn4531
func Fn4531(m *base.Module, l0 int64)
//go:linkname Fn4534 github.com/goccy/linuxwasm2go/p0.Fn4534
func Fn4534(m *base.Module, l0 int64)
//go:linkname Fn4537 github.com/goccy/linuxwasm2go/p6.Fn4537
func Fn4537(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4538 github.com/goccy/linuxwasm2go/p5.Fn4538
func Fn4538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int64
//go:linkname Fn4539 github.com/goccy/linuxwasm2go/p5.Fn4539
func Fn4539(m *base.Module, l0 int64) int32
//go:linkname Fn4541 github.com/goccy/linuxwasm2go/p5.Fn4541
func Fn4541(m *base.Module, l0 int64)
//go:linkname Fn4542 github.com/goccy/linuxwasm2go/p6.Fn4542
func Fn4542(m *base.Module, l0 int64)
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p6.Fn4543
func Fn4543(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4544 github.com/goccy/linuxwasm2go/p5.Fn4544
func Fn4544(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4547 github.com/goccy/linuxwasm2go/p4.Fn4547
func Fn4547(m *base.Module, l0 int64)
//go:linkname Fn4548 github.com/goccy/linuxwasm2go/p6.Fn4548
func Fn4548(m *base.Module, l0 int64)
//go:linkname Fn4559 github.com/goccy/linuxwasm2go/p6.Fn4559
func Fn4559(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4560 github.com/goccy/linuxwasm2go/p4.Fn4560
func Fn4560(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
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
//go:linkname Fn4613 github.com/goccy/linuxwasm2go/p6.Fn4613
func Fn4613(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4619 github.com/goccy/linuxwasm2go/p6.Fn4619
func Fn4619(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4621 github.com/goccy/linuxwasm2go/p6.Fn4621
func Fn4621(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4637 github.com/goccy/linuxwasm2go/p5.Fn4637
func Fn4637(m *base.Module, l0 int64)
//go:linkname Fn4644 github.com/goccy/linuxwasm2go/p4.Fn4644
func Fn4644(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4659 github.com/goccy/linuxwasm2go/p6.Fn4659
func Fn4659(m *base.Module, l0 int64)
//go:linkname Fn4662 github.com/goccy/linuxwasm2go/p6.Fn4662
func Fn4662(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4663 github.com/goccy/linuxwasm2go/p5.Fn4663
func Fn4663(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p4.Fn4666
func Fn4666(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4667 github.com/goccy/linuxwasm2go/p4.Fn4667
func Fn4667(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4668 github.com/goccy/linuxwasm2go/p5.Fn4668
func Fn4668(m *base.Module, l0 int64)
//go:linkname Fn4669 github.com/goccy/linuxwasm2go/p6.Fn4669
func Fn4669(m *base.Module, l0 int64)
//go:linkname Fn4674 github.com/goccy/linuxwasm2go/p5.Fn4674
func Fn4674(m *base.Module, l0 int64) int64
//go:linkname Fn4679 github.com/goccy/linuxwasm2go/p6.Fn4679
func Fn4679(m *base.Module, l0 int64)
//go:linkname Fn4682 github.com/goccy/linuxwasm2go/p6.Fn4682
func Fn4682(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p5.Fn4683
func Fn4683(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4685 github.com/goccy/linuxwasm2go/p5.Fn4685
func Fn4685(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p5.Fn4691
func Fn4691(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4693 github.com/goccy/linuxwasm2go/p6.Fn4693
func Fn4693(m *base.Module, l0 int64)
//go:linkname Fn4694 github.com/goccy/linuxwasm2go/p5.Fn4694
func Fn4694(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p4.Fn4700
func Fn4700(m *base.Module, l0 int64, l1 int32, l2 int64) int32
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
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p6.Fn4733
func Fn4733(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4734 github.com/goccy/linuxwasm2go/p5.Fn4734
func Fn4734(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p6.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4738 github.com/goccy/linuxwasm2go/p4.Fn4738
func Fn4738(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4743 github.com/goccy/linuxwasm2go/p4.Fn4743
func Fn4743(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4753 github.com/goccy/linuxwasm2go/p4.Fn4753
func Fn4753(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4754 github.com/goccy/linuxwasm2go/p6.Fn4754
func Fn4754(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4779 github.com/goccy/linuxwasm2go/p2.Fn4779
func Fn4779(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4783 github.com/goccy/linuxwasm2go/p4.Fn4783
func Fn4783(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn4795 github.com/goccy/linuxwasm2go/p5.Fn4795
func Fn4795(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p2.Fn4812
func Fn4812(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn4823 github.com/goccy/linuxwasm2go/p6.Fn4823
func Fn4823(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4829 github.com/goccy/linuxwasm2go/p5.Fn4829
func Fn4829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4832 github.com/goccy/linuxwasm2go/p4.Fn4832
func Fn4832(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn4834 github.com/goccy/linuxwasm2go/p4.Fn4834
func Fn4834(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4836 github.com/goccy/linuxwasm2go/p4.Fn4836
func Fn4836(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4837 github.com/goccy/linuxwasm2go/p4.Fn4837
func Fn4837(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4838 github.com/goccy/linuxwasm2go/p4.Fn4838
func Fn4838(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p0.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4848 github.com/goccy/linuxwasm2go/p2.Fn4848
func Fn4848(m *base.Module, l0 int64) int32
//go:linkname Fn4854 github.com/goccy/linuxwasm2go/p0.Fn4854
func Fn4854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4856 github.com/goccy/linuxwasm2go/p5.Fn4856
func Fn4856(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4858 github.com/goccy/linuxwasm2go/p0.Fn4858
func Fn4858(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4869 github.com/goccy/linuxwasm2go/p4.Fn4869
func Fn4869(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4883 github.com/goccy/linuxwasm2go/p6.Fn4883
func Fn4883(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4885 github.com/goccy/linuxwasm2go/p6.Fn4885
func Fn4885(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4891 github.com/goccy/linuxwasm2go/p2.Fn4891
func Fn4891(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn4899 github.com/goccy/linuxwasm2go/p6.Fn4899
func Fn4899(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4931 github.com/goccy/linuxwasm2go/p4.Fn4931
func Fn4931(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn4946 github.com/goccy/linuxwasm2go/p2.Fn4946
func Fn4946(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn4950 github.com/goccy/linuxwasm2go/p4.Fn4950
func Fn4950(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4958 github.com/goccy/linuxwasm2go/p6.Fn4958
func Fn4958(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4959 github.com/goccy/linuxwasm2go/p5.Fn4959
func Fn4959(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4961 github.com/goccy/linuxwasm2go/p5.Fn4961
func Fn4961(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64)
//go:linkname Fn4992 github.com/goccy/linuxwasm2go/p4.Fn4992
func Fn4992(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5044 github.com/goccy/linuxwasm2go/p6.Fn5044
func Fn5044(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5045 github.com/goccy/linuxwasm2go/p6.Fn5045
func Fn5045(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5046 github.com/goccy/linuxwasm2go/p6.Fn5046
func Fn5046(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5048 github.com/goccy/linuxwasm2go/p6.Fn5048
func Fn5048(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5054 github.com/goccy/linuxwasm2go/p6.Fn5054
func Fn5054(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5062 github.com/goccy/linuxwasm2go/p6.Fn5062
func Fn5062(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5063 github.com/goccy/linuxwasm2go/p4.Fn5063
func Fn5063(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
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
//go:linkname Fn5072 github.com/goccy/linuxwasm2go/p4.Fn5072
func Fn5072(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int64)
//go:linkname Fn5073 github.com/goccy/linuxwasm2go/p6.Fn5073
func Fn5073(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn5079 github.com/goccy/linuxwasm2go/p5.Fn5079
func Fn5079(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5089 github.com/goccy/linuxwasm2go/p4.Fn5089
func Fn5089(m *base.Module, l0 int64)
//go:linkname Fn5136 github.com/goccy/linuxwasm2go/p4.Fn5136
func Fn5136(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5146 github.com/goccy/linuxwasm2go/p5.Fn5146
func Fn5146(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5170 github.com/goccy/linuxwasm2go/p5.Fn5170
func Fn5170(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5174 github.com/goccy/linuxwasm2go/p5.Fn5174
func Fn5174(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5186 github.com/goccy/linuxwasm2go/p4.Fn5186
func Fn5186(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn5203 github.com/goccy/linuxwasm2go/p6.Fn5203
func Fn5203(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5207 github.com/goccy/linuxwasm2go/p4.Fn5207
func Fn5207(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p6.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5221 github.com/goccy/linuxwasm2go/p2.Fn5221
func Fn5221(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5226 github.com/goccy/linuxwasm2go/p4.Fn5226
func Fn5226(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5230 github.com/goccy/linuxwasm2go/p5.Fn5230
func Fn5230(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5231 github.com/goccy/linuxwasm2go/p6.Fn5231
func Fn5231(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5232 github.com/goccy/linuxwasm2go/p6.Fn5232
func Fn5232(m *base.Module, l0 int64) int32
//go:linkname Fn5233 github.com/goccy/linuxwasm2go/p5.Fn5233
func Fn5233(m *base.Module, l0 int64) int32
//go:linkname Fn5235 github.com/goccy/linuxwasm2go/p6.Fn5235
func Fn5235(m *base.Module, l0 int64) int32
//go:linkname Fn5241 github.com/goccy/linuxwasm2go/p4.Fn5241
func Fn5241(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5242 github.com/goccy/linuxwasm2go/p6.Fn5242
func Fn5242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5244 github.com/goccy/linuxwasm2go/p4.Fn5244
func Fn5244(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5247 github.com/goccy/linuxwasm2go/p6.Fn5247
func Fn5247(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p5.Fn5248
func Fn5248(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn5254 github.com/goccy/linuxwasm2go/p4.Fn5254
func Fn5254(m *base.Module, l0 int64) int32
//go:linkname Fn5262 github.com/goccy/linuxwasm2go/p5.Fn5262
func Fn5262(m *base.Module, l0 int64) int64
//go:linkname Fn5263 github.com/goccy/linuxwasm2go/p6.Fn5263
func Fn5263(m *base.Module, l0 int64) int64
//go:linkname Fn5264 github.com/goccy/linuxwasm2go/p4.Fn5264
func Fn5264(m *base.Module, l0 int64)
//go:linkname Fn5355 github.com/goccy/linuxwasm2go/p4.Fn5355
func Fn5355(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5358 github.com/goccy/linuxwasm2go/p4.Fn5358
func Fn5358(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5359 github.com/goccy/linuxwasm2go/p4.Fn5359
func Fn5359(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p4.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5361 github.com/goccy/linuxwasm2go/p5.Fn5361
func Fn5361(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5372 github.com/goccy/linuxwasm2go/p5.Fn5372
func Fn5372(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5375 github.com/goccy/linuxwasm2go/p2.Fn5375
func Fn5375(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5376 github.com/goccy/linuxwasm2go/p4.Fn5376
func Fn5376(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5381 github.com/goccy/linuxwasm2go/p5.Fn5381
func Fn5381(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5403 github.com/goccy/linuxwasm2go/p5.Fn5403
func Fn5403(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5404 github.com/goccy/linuxwasm2go/p4.Fn5404
func Fn5404(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p4.Fn5412
func Fn5412(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5440 github.com/goccy/linuxwasm2go/p6.Fn5440
func Fn5440(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5443 github.com/goccy/linuxwasm2go/p5.Fn5443
func Fn5443(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn5444 github.com/goccy/linuxwasm2go/p6.Fn5444
func Fn5444(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5528 github.com/goccy/linuxwasm2go/p4.Fn5528
func Fn5528(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5529 github.com/goccy/linuxwasm2go/p4.Fn5529
func Fn5529(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5550 github.com/goccy/linuxwasm2go/p6.Fn5550
func Fn5550(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5551 github.com/goccy/linuxwasm2go/p5.Fn5551
func Fn5551(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5553 github.com/goccy/linuxwasm2go/p4.Fn5553
func Fn5553(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5555 github.com/goccy/linuxwasm2go/p4.Fn5555
func Fn5555(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5560 github.com/goccy/linuxwasm2go/p5.Fn5560
func Fn5560(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5563 github.com/goccy/linuxwasm2go/p4.Fn5563
func Fn5563(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5564 github.com/goccy/linuxwasm2go/p6.Fn5564
func Fn5564(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn5568 github.com/goccy/linuxwasm2go/p6.Fn5568
func Fn5568(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn5570 github.com/goccy/linuxwasm2go/p6.Fn5570
func Fn5570(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5571 github.com/goccy/linuxwasm2go/p6.Fn5571
func Fn5571(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5574 github.com/goccy/linuxwasm2go/p4.Fn5574
func Fn5574(m *base.Module, l0 int64) int32
//go:linkname Fn5578 github.com/goccy/linuxwasm2go/p4.Fn5578
func Fn5578(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p4.Fn5594
func Fn5594(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5598 github.com/goccy/linuxwasm2go/p4.Fn5598
func Fn5598(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5605 github.com/goccy/linuxwasm2go/p4.Fn5605
func Fn5605(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5637 github.com/goccy/linuxwasm2go/p4.Fn5637
func Fn5637(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5639 github.com/goccy/linuxwasm2go/p4.Fn5639
func Fn5639(m *base.Module, l0 int64) int32
//go:linkname Fn5646 github.com/goccy/linuxwasm2go/p5.Fn5646
func Fn5646(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5648 github.com/goccy/linuxwasm2go/p5.Fn5648
func Fn5648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5649 github.com/goccy/linuxwasm2go/p5.Fn5649
func Fn5649(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn5695 github.com/goccy/linuxwasm2go/p6.Fn5695
func Fn5695(m *base.Module, l0 int64)
//go:linkname Fn5697 github.com/goccy/linuxwasm2go/p4.Fn5697
func Fn5697(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5702 github.com/goccy/linuxwasm2go/p5.Fn5702
func Fn5702(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5727 github.com/goccy/linuxwasm2go/p4.Fn5727
func Fn5727(m *base.Module, l0 int64)
//go:linkname Fn5729 github.com/goccy/linuxwasm2go/p6.Fn5729
func Fn5729(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5731 github.com/goccy/linuxwasm2go/p4.Fn5731
func Fn5731(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn5756 github.com/goccy/linuxwasm2go/p5.Fn5756
func Fn5756(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5757 github.com/goccy/linuxwasm2go/p6.Fn5757
func Fn5757(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5772 github.com/goccy/linuxwasm2go/p5.Fn5772
func Fn5772(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5773 github.com/goccy/linuxwasm2go/p5.Fn5773
func Fn5773(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5778 github.com/goccy/linuxwasm2go/p2.Fn5778
func Fn5778(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5798 github.com/goccy/linuxwasm2go/p5.Fn5798
func Fn5798(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5810 github.com/goccy/linuxwasm2go/p5.Fn5810
func Fn5810(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p5.Fn5811
func Fn5811(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5817 github.com/goccy/linuxwasm2go/p2.Fn5817
func Fn5817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5819 github.com/goccy/linuxwasm2go/p4.Fn5819
func Fn5819(m *base.Module, l0 int64)
//go:linkname Fn5821 github.com/goccy/linuxwasm2go/p5.Fn5821
func Fn5821(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5859 github.com/goccy/linuxwasm2go/p5.Fn5859
func Fn5859(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn5860 github.com/goccy/linuxwasm2go/p4.Fn5860
func Fn5860(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn5867 github.com/goccy/linuxwasm2go/p6.Fn5867
func Fn5867(m *base.Module, l0 int64)
//go:linkname Fn5956 github.com/goccy/linuxwasm2go/p6.Fn5956
func Fn5956(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5959 github.com/goccy/linuxwasm2go/p6.Fn5959
func Fn5959(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5960 github.com/goccy/linuxwasm2go/p5.Fn5960
func Fn5960(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn5964 github.com/goccy/linuxwasm2go/p4.Fn5964
func Fn5964(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5975 github.com/goccy/linuxwasm2go/p6.Fn5975
func Fn5975(m *base.Module, l0 int64) int64
//go:linkname Fn5979 github.com/goccy/linuxwasm2go/p6.Fn5979
func Fn5979(m *base.Module, l0 int32) int64
//go:linkname Fn5980 github.com/goccy/linuxwasm2go/p6.Fn5980
func Fn5980(m *base.Module, l0 int64)
//go:linkname Fn5982 github.com/goccy/linuxwasm2go/p6.Fn5982
func Fn5982(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5983 github.com/goccy/linuxwasm2go/p6.Fn5983
func Fn5983(m *base.Module, l0 int64) int32
//go:linkname Fn5985 github.com/goccy/linuxwasm2go/p6.Fn5985
func Fn5985(m *base.Module, l0 int64) int64
//go:linkname Fn5997 github.com/goccy/linuxwasm2go/p6.Fn5997
func Fn5997(m *base.Module, l0 int64) int64
//go:linkname Fn5998 github.com/goccy/linuxwasm2go/p6.Fn5998
func Fn5998(m *base.Module, l0 int64) int64
//go:linkname Fn5999 github.com/goccy/linuxwasm2go/p6.Fn5999
func Fn5999(m *base.Module, l0 int64) int64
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
//go:linkname Fn6029 github.com/goccy/linuxwasm2go/p4.Fn6029
func Fn6029(m *base.Module, l0 int64)
//go:linkname Fn6045 github.com/goccy/linuxwasm2go/p6.Fn6045
func Fn6045(m *base.Module, l0 int64) int32
//go:linkname Fn6083 github.com/goccy/linuxwasm2go/p4.Fn6083
func Fn6083(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn6087 github.com/goccy/linuxwasm2go/p4.Fn6087
func Fn6087(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6096 github.com/goccy/linuxwasm2go/p4.Fn6096
func Fn6096(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6113 github.com/goccy/linuxwasm2go/p4.Fn6113
func Fn6113(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6122 github.com/goccy/linuxwasm2go/p4.Fn6122
func Fn6122(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn6194 github.com/goccy/linuxwasm2go/p4.Fn6194
func Fn6194(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6238 github.com/goccy/linuxwasm2go/p6.Fn6238
func Fn6238(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6278 github.com/goccy/linuxwasm2go/p5.Fn6278
func Fn6278(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6279 github.com/goccy/linuxwasm2go/p6.Fn6279
func Fn6279(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6282 github.com/goccy/linuxwasm2go/p4.Fn6282
func Fn6282(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6299 github.com/goccy/linuxwasm2go/p4.Fn6299
func Fn6299(m *base.Module, l0 int64) int32
//go:linkname Fn6302 github.com/goccy/linuxwasm2go/p4.Fn6302
func Fn6302(m *base.Module, l0 int64) int32
//go:linkname Fn6308 github.com/goccy/linuxwasm2go/p4.Fn6308
func Fn6308(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn6312 github.com/goccy/linuxwasm2go/p6.Fn6312
func Fn6312(m *base.Module)
//go:linkname Fn6348 github.com/goccy/linuxwasm2go/p5.Fn6348
func Fn6348(m *base.Module, l0 int64)
//go:linkname Fn6358 github.com/goccy/linuxwasm2go/p0.Fn6358
func Fn6358(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6359 github.com/goccy/linuxwasm2go/p0.Fn6359
func Fn6359(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6361 github.com/goccy/linuxwasm2go/p0.Fn6361
func Fn6361(m *base.Module, l0 int64) int32
//go:linkname Fn6362 github.com/goccy/linuxwasm2go/p0.Fn6362
func Fn6362(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6379 github.com/goccy/linuxwasm2go/p6.Fn6379
func Fn6379(m *base.Module, l0 int64)
//go:linkname Fn6406 github.com/goccy/linuxwasm2go/p0.Fn6406
func Fn6406(m *base.Module, l0 int64)
//go:linkname Fn6409 github.com/goccy/linuxwasm2go/p0.Fn6409
func Fn6409(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6454 github.com/goccy/linuxwasm2go/p6.Fn6454
func Fn6454(m *base.Module, l0 int64)
//go:linkname Fn6469 github.com/goccy/linuxwasm2go/p0.Fn6469
func Fn6469(m *base.Module, l0 int64)
//go:linkname Fn6481 github.com/goccy/linuxwasm2go/p6.Fn6481
func Fn6481(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6493 github.com/goccy/linuxwasm2go/p5.Fn6493
func Fn6493(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6494 github.com/goccy/linuxwasm2go/p5.Fn6494
func Fn6494(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6495 github.com/goccy/linuxwasm2go/p5.Fn6495
func Fn6495(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6496 github.com/goccy/linuxwasm2go/p6.Fn6496
func Fn6496(m *base.Module, l0 int64)
//go:linkname Fn6498 github.com/goccy/linuxwasm2go/p6.Fn6498
func Fn6498(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6500 github.com/goccy/linuxwasm2go/p6.Fn6500
func Fn6500(m *base.Module, l0 int64)
//go:linkname Fn6521 github.com/goccy/linuxwasm2go/p1.Fn6521
func Fn6521(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6535 github.com/goccy/linuxwasm2go/p6.Fn6535
func Fn6535(m *base.Module, l0 int64) int64
//go:linkname Fn6536 github.com/goccy/linuxwasm2go/p6.Fn6536
func Fn6536(m *base.Module, l0 int64) int64
//go:linkname Fn6542 github.com/goccy/linuxwasm2go/p5.Fn6542
func Fn6542(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6546 github.com/goccy/linuxwasm2go/p6.Fn6546
func Fn6546(m *base.Module, l0 int64) int32
//go:linkname Fn6551 github.com/goccy/linuxwasm2go/p6.Fn6551
func Fn6551(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6557 github.com/goccy/linuxwasm2go/p5.Fn6557
func Fn6557(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6559 github.com/goccy/linuxwasm2go/p6.Fn6559
func Fn6559(m *base.Module, l0 int64) int32
//go:linkname Fn6560 github.com/goccy/linuxwasm2go/p4.Fn6560
func Fn6560(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn6561 github.com/goccy/linuxwasm2go/p5.Fn6561
func Fn6561(m *base.Module, l0 int64)
//go:linkname Fn6563 github.com/goccy/linuxwasm2go/p6.Fn6563
func Fn6563(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6591 github.com/goccy/linuxwasm2go/p6.Fn6591
func Fn6591(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6594 github.com/goccy/linuxwasm2go/p6.Fn6594
func Fn6594(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn6606 github.com/goccy/linuxwasm2go/p4.Fn6606
func Fn6606(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6611 github.com/goccy/linuxwasm2go/p6.Fn6611
func Fn6611(m *base.Module, l0 int64) int32
//go:linkname Fn6616 github.com/goccy/linuxwasm2go/p5.Fn6616
func Fn6616(m *base.Module, l0 int64)
//go:linkname Fn6635 github.com/goccy/linuxwasm2go/p2.Fn6635
func Fn6635(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6645 github.com/goccy/linuxwasm2go/p6.Fn6645
func Fn6645(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn6647 github.com/goccy/linuxwasm2go/p6.Fn6647
func Fn6647(m *base.Module, l0 int32) int32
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
//go:linkname Fn6742 github.com/goccy/linuxwasm2go/p6.Fn6742
func Fn6742(m *base.Module, l0 int64) int32
//go:linkname Fn6745 github.com/goccy/linuxwasm2go/p2.Fn6745
func Fn6745(m *base.Module, l0 int64) int32
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p2.Fn6760
func Fn6760(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6772 github.com/goccy/linuxwasm2go/p4.Fn6772
func Fn6772(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6774 github.com/goccy/linuxwasm2go/p6.Fn6774
func Fn6774(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6775 github.com/goccy/linuxwasm2go/p0.Fn6775
func Fn6775(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6776 github.com/goccy/linuxwasm2go/p6.Fn6776
func Fn6776(m *base.Module, l0 int64)
//go:linkname Fn6781 github.com/goccy/linuxwasm2go/p0.Fn6781
func Fn6781(m *base.Module, l0 int64)
//go:linkname Fn6783 github.com/goccy/linuxwasm2go/p0.Fn6783
func Fn6783(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6784 github.com/goccy/linuxwasm2go/p0.Fn6784
func Fn6784(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6786 github.com/goccy/linuxwasm2go/p6.Fn6786
func Fn6786(m *base.Module, l0 int64)
//go:linkname Fn6804 github.com/goccy/linuxwasm2go/p5.Fn6804
func Fn6804(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6806 github.com/goccy/linuxwasm2go/p6.Fn6806
func Fn6806(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6810 github.com/goccy/linuxwasm2go/p4.Fn6810
func Fn6810(m *base.Module, l0 int64)
//go:linkname Fn6838 github.com/goccy/linuxwasm2go/p6.Fn6838
func Fn6838(m *base.Module, l0 int64)
//go:linkname Fn6839 github.com/goccy/linuxwasm2go/p6.Fn6839
func Fn6839(m *base.Module, l0 int64)
//go:linkname Fn6844 github.com/goccy/linuxwasm2go/p6.Fn6844
func Fn6844(m *base.Module, l0 int64)
//go:linkname Fn6878 github.com/goccy/linuxwasm2go/p6.Fn6878
func Fn6878(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6879 github.com/goccy/linuxwasm2go/p6.Fn6879
func Fn6879(m *base.Module, l0 int64)
//go:linkname Fn6906 github.com/goccy/linuxwasm2go/p1.Fn6906
func Fn6906(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6920 github.com/goccy/linuxwasm2go/p6.Fn6920
func Fn6920(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6922 github.com/goccy/linuxwasm2go/p6.Fn6922
func Fn6922(m *base.Module, l0 int64)
//go:linkname Fn6924 github.com/goccy/linuxwasm2go/p6.Fn6924
func Fn6924(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn7026 github.com/goccy/linuxwasm2go/p6.Fn7026
func Fn7026(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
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
//go:linkname Fn7053 github.com/goccy/linuxwasm2go/p6.Fn7053
func Fn7053(m *base.Module, l0 int64) int64
//go:linkname Fn7059 github.com/goccy/linuxwasm2go/p0.Fn7059
func Fn7059(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7061 github.com/goccy/linuxwasm2go/p0.Fn7061
func Fn7061(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7062 github.com/goccy/linuxwasm2go/p6.Fn7062
func Fn7062(m *base.Module, l0 int64) int32
//go:linkname Fn7063 github.com/goccy/linuxwasm2go/p6.Fn7063
func Fn7063(m *base.Module, l0 int64)
//go:linkname Fn7065 github.com/goccy/linuxwasm2go/p5.Fn7065
func Fn7065(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7066 github.com/goccy/linuxwasm2go/p5.Fn7066
func Fn7066(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7067 github.com/goccy/linuxwasm2go/p0.Fn7067
func Fn7067(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7068 github.com/goccy/linuxwasm2go/p6.Fn7068
func Fn7068(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7071 github.com/goccy/linuxwasm2go/p5.Fn7071
func Fn7071(m *base.Module, l0 int64)
//go:linkname Fn7072 github.com/goccy/linuxwasm2go/p4.Fn7072
func Fn7072(m *base.Module, l0 int64) int64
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
//go:linkname Fn7095 github.com/goccy/linuxwasm2go/p6.Fn7095
func Fn7095(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7096 github.com/goccy/linuxwasm2go/p0.Fn7096
func Fn7096(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7098 github.com/goccy/linuxwasm2go/p6.Fn7098
func Fn7098(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7099 github.com/goccy/linuxwasm2go/p6.Fn7099
func Fn7099(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7100 github.com/goccy/linuxwasm2go/p6.Fn7100
func Fn7100(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7103 github.com/goccy/linuxwasm2go/p4.Fn7103
func Fn7103(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn7133 github.com/goccy/linuxwasm2go/p5.Fn7133
func Fn7133(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7137 github.com/goccy/linuxwasm2go/p6.Fn7137
func Fn7137(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7143 github.com/goccy/linuxwasm2go/p6.Fn7143
func Fn7143(m *base.Module, l0 int64) int64
//go:linkname Fn7172 github.com/goccy/linuxwasm2go/p4.Fn7172
func Fn7172(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn7175 github.com/goccy/linuxwasm2go/p4.Fn7175
func Fn7175(m *base.Module, l0 int64)
//go:linkname Fn7177 github.com/goccy/linuxwasm2go/p1.Fn7177
func Fn7177(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7182 github.com/goccy/linuxwasm2go/p1.Fn7182
func Fn7182(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn7194 github.com/goccy/linuxwasm2go/p4.Fn7194
func Fn7194(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7202 github.com/goccy/linuxwasm2go/p2.Fn7202
func Fn7202(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7204 github.com/goccy/linuxwasm2go/p6.Fn7204
func Fn7204(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn7206 github.com/goccy/linuxwasm2go/p6.Fn7206
func Fn7206(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7212 github.com/goccy/linuxwasm2go/p0.Fn7212
func Fn7212(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7213 github.com/goccy/linuxwasm2go/p0.Fn7213
func Fn7213(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7214 github.com/goccy/linuxwasm2go/p6.Fn7214
func Fn7214(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7215 github.com/goccy/linuxwasm2go/p6.Fn7215
func Fn7215(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7216 github.com/goccy/linuxwasm2go/p6.Fn7216
func Fn7216(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7218 github.com/goccy/linuxwasm2go/p5.Fn7218
func Fn7218(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7219 github.com/goccy/linuxwasm2go/p5.Fn7219
func Fn7219(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7220 github.com/goccy/linuxwasm2go/p6.Fn7220
func Fn7220(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn7226 github.com/goccy/linuxwasm2go/p6.Fn7226
func Fn7226(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7229 github.com/goccy/linuxwasm2go/p6.Fn7229
func Fn7229(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7230 github.com/goccy/linuxwasm2go/p5.Fn7230
func Fn7230(m *base.Module, l0 int64)
//go:linkname Fn7238 github.com/goccy/linuxwasm2go/p5.Fn7238
func Fn7238(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7243 github.com/goccy/linuxwasm2go/p4.Fn7243
func Fn7243(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7303 github.com/goccy/linuxwasm2go/p1.Fn7303
func Fn7303(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7305 github.com/goccy/linuxwasm2go/p4.Fn7305
func Fn7305(m *base.Module, l0 int64) int32
//go:linkname Fn7306 github.com/goccy/linuxwasm2go/p6.Fn7306
func Fn7306(m *base.Module, l0 int64)
//go:linkname Fn7307 github.com/goccy/linuxwasm2go/p4.Fn7307
func Fn7307(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7308 github.com/goccy/linuxwasm2go/p4.Fn7308
func Fn7308(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7311 github.com/goccy/linuxwasm2go/p4.Fn7311
func Fn7311(m *base.Module, l0 int64) int32
//go:linkname Fn7316 github.com/goccy/linuxwasm2go/p6.Fn7316
func Fn7316(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7333 github.com/goccy/linuxwasm2go/p6.Fn7333
func Fn7333(m *base.Module, l0 int64) int64
//go:linkname Fn7334 github.com/goccy/linuxwasm2go/p6.Fn7334
func Fn7334(m *base.Module, l0 int64) int64
//go:linkname Fn7335 github.com/goccy/linuxwasm2go/p6.Fn7335
func Fn7335(m *base.Module, l0 int64)
//go:linkname Fn7342 github.com/goccy/linuxwasm2go/p0.Fn7342
func Fn7342(m *base.Module, l0 int64)
//go:linkname Fn7344 github.com/goccy/linuxwasm2go/p6.Fn7344
func Fn7344(m *base.Module, l0 int64)
//go:linkname Fn7349 github.com/goccy/linuxwasm2go/p4.Fn7349
func Fn7349(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7354 github.com/goccy/linuxwasm2go/p2.Fn7354
func Fn7354(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7363 github.com/goccy/linuxwasm2go/p4.Fn7363
func Fn7363(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p6.Fn7382
func Fn7382(m *base.Module, l0 int64)
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p4.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7387 github.com/goccy/linuxwasm2go/p4.Fn7387
func Fn7387(m *base.Module, l0 int64) int64
//go:linkname Fn7388 github.com/goccy/linuxwasm2go/p5.Fn7388
func Fn7388(m *base.Module, l0 int32, l1 int64, l2 int32) int32
//go:linkname Fn7397 github.com/goccy/linuxwasm2go/p5.Fn7397
func Fn7397(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7398 github.com/goccy/linuxwasm2go/p5.Fn7398
func Fn7398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn7399 github.com/goccy/linuxwasm2go/p1.Fn7399
func Fn7399(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn7405 github.com/goccy/linuxwasm2go/p6.Fn7405
func Fn7405(m *base.Module, l0 int64) int32
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p6.Fn7407
func Fn7407(m *base.Module, l0 int64) int32
//go:linkname Fn7433 github.com/goccy/linuxwasm2go/p5.Fn7433
func Fn7433(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7438 github.com/goccy/linuxwasm2go/p6.Fn7438
func Fn7438(m *base.Module, l0 int64)
//go:linkname Fn7449 github.com/goccy/linuxwasm2go/p6.Fn7449
func Fn7449(m *base.Module, l0 int64)
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p6.Fn7456
func Fn7456(m *base.Module, l0 int64) int32
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p0.Fn7458
func Fn7458(m *base.Module, l0 int64)
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p5.Fn7462
func Fn7462(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p5.Fn7464
func Fn7464(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7493 github.com/goccy/linuxwasm2go/p5.Fn7493
func Fn7493(m *base.Module, l0 int32, l1 int32)
//go:linkname Fn7548 github.com/goccy/linuxwasm2go/p5.Fn7548
func Fn7548(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7549 github.com/goccy/linuxwasm2go/p5.Fn7549
func Fn7549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7561 github.com/goccy/linuxwasm2go/p4.Fn7561
func Fn7561(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7608 github.com/goccy/linuxwasm2go/p4.Fn7608
func Fn7608(m *base.Module, l0 int64)
//go:linkname Fn7642 github.com/goccy/linuxwasm2go/p5.Fn7642
func Fn7642(m *base.Module)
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
//go:linkname Fn7658 github.com/goccy/linuxwasm2go/p4.Fn7658
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32)
//go:linkname Fn7673 github.com/goccy/linuxwasm2go/p5.Fn7673
func Fn7673(m *base.Module, l0 int64) int32
//go:linkname Fn7683 github.com/goccy/linuxwasm2go/p5.Fn7683
func Fn7683(m *base.Module, l0 int64) int64
//go:linkname Fn7685 github.com/goccy/linuxwasm2go/p6.Fn7685
func Fn7685(m *base.Module, l0 int64)
//go:linkname Fn7686 github.com/goccy/linuxwasm2go/p6.Fn7686
func Fn7686(m *base.Module, l0 int64)
//go:linkname Fn7687 github.com/goccy/linuxwasm2go/p5.Fn7687
func Fn7687(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7688 github.com/goccy/linuxwasm2go/p4.Fn7688
func Fn7688(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7691 github.com/goccy/linuxwasm2go/p4.Fn7691
func Fn7691(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7696 github.com/goccy/linuxwasm2go/p2.Fn7696
func Fn7696(m *base.Module, l0 int64) int32
//go:linkname Fn7699 github.com/goccy/linuxwasm2go/p4.Fn7699
func Fn7699(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7703 github.com/goccy/linuxwasm2go/p4.Fn7703
func Fn7703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7705 github.com/goccy/linuxwasm2go/p4.Fn7705
func Fn7705(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7706 github.com/goccy/linuxwasm2go/p1.Fn7706
func Fn7706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn7712 github.com/goccy/linuxwasm2go/p5.Fn7712
func Fn7712(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7713 github.com/goccy/linuxwasm2go/p4.Fn7713
func Fn7713(m *base.Module, l0 int64)
//go:linkname Fn7715 github.com/goccy/linuxwasm2go/p6.Fn7715
func Fn7715(m *base.Module, l0 int64) int64
//go:linkname Fn7717 github.com/goccy/linuxwasm2go/p6.Fn7717
func Fn7717(m *base.Module, l0 int64)
//go:linkname Fn7721 github.com/goccy/linuxwasm2go/p5.Fn7721
func Fn7721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7739 github.com/goccy/linuxwasm2go/p5.Fn7739
func Fn7739(m *base.Module, l0 int64) int64
//go:linkname Fn7740 github.com/goccy/linuxwasm2go/p6.Fn7740
func Fn7740(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7741 github.com/goccy/linuxwasm2go/p6.Fn7741
func Fn7741(m *base.Module, l0 int64)
//go:linkname Fn7762 github.com/goccy/linuxwasm2go/p5.Fn7762
func Fn7762(m *base.Module, l0 int32) int64
//go:linkname Fn7765 github.com/goccy/linuxwasm2go/p6.Fn7765
func Fn7765(m *base.Module, l0 int64)
//go:linkname Fn7779 github.com/goccy/linuxwasm2go/p5.Fn7779
func Fn7779(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7783 github.com/goccy/linuxwasm2go/p1.Fn7783
func Fn7783(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7787 github.com/goccy/linuxwasm2go/p5.Fn7787
func Fn7787(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7804 github.com/goccy/linuxwasm2go/p1.Fn7804
func Fn7804(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p5.Fn7805
func Fn7805(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7820 github.com/goccy/linuxwasm2go/p4.Fn7820
func Fn7820(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7822 github.com/goccy/linuxwasm2go/p5.Fn7822
func Fn7822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7824 github.com/goccy/linuxwasm2go/p2.Fn7824
func Fn7824(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7839 github.com/goccy/linuxwasm2go/p5.Fn7839
func Fn7839(m *base.Module, l0 int64)
//go:linkname Fn7843 github.com/goccy/linuxwasm2go/p6.Fn7843
func Fn7843(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7846 github.com/goccy/linuxwasm2go/p6.Fn7846
func Fn7846(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7855 github.com/goccy/linuxwasm2go/p6.Fn7855
func Fn7855(m *base.Module, l0 int64)
//go:linkname Fn7861 github.com/goccy/linuxwasm2go/p5.Fn7861
func Fn7861(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn7862 github.com/goccy/linuxwasm2go/p6.Fn7862
func Fn7862(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7874 github.com/goccy/linuxwasm2go/p6.Fn7874
func Fn7874(m *base.Module, l0 int64) int64
//go:linkname Fn7884 github.com/goccy/linuxwasm2go/p6.Fn7884
func Fn7884(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7886 github.com/goccy/linuxwasm2go/p4.Fn7886
func Fn7886(m *base.Module, l0 int64)
//go:linkname Fn7887 github.com/goccy/linuxwasm2go/p5.Fn7887
func Fn7887(m *base.Module, l0 int64)
//go:linkname Fn7890 github.com/goccy/linuxwasm2go/p4.Fn7890
func Fn7890(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7897 github.com/goccy/linuxwasm2go/p6.Fn7897
func Fn7897(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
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
//go:linkname Fn7912 github.com/goccy/linuxwasm2go/p6.Fn7912
func Fn7912(m *base.Module, l0 int64) int32
//go:linkname Fn7916 github.com/goccy/linuxwasm2go/p4.Fn7916
func Fn7916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn7918 github.com/goccy/linuxwasm2go/p4.Fn7918
func Fn7918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn7920 github.com/goccy/linuxwasm2go/p6.Fn7920
func Fn7920(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7921 github.com/goccy/linuxwasm2go/p6.Fn7921
func Fn7921(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7923 github.com/goccy/linuxwasm2go/p6.Fn7923
func Fn7923(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7925 github.com/goccy/linuxwasm2go/p4.Fn7925
func Fn7925(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7930 github.com/goccy/linuxwasm2go/p4.Fn7930
func Fn7930(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7933 github.com/goccy/linuxwasm2go/p6.Fn7933
func Fn7933(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7940 github.com/goccy/linuxwasm2go/p5.Fn7940
func Fn7940(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7948 github.com/goccy/linuxwasm2go/p6.Fn7948
func Fn7948(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32
//go:linkname Fn7949 github.com/goccy/linuxwasm2go/p5.Fn7949
func Fn7949(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32
//go:linkname Fn7957 github.com/goccy/linuxwasm2go/p6.Fn7957
func Fn7957(m *base.Module, l0 int64)
//go:linkname Fn7975 github.com/goccy/linuxwasm2go/p5.Fn7975
func Fn7975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7976 github.com/goccy/linuxwasm2go/p6.Fn7976
func Fn7976(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7977 github.com/goccy/linuxwasm2go/p6.Fn7977
func Fn7977(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn7979 github.com/goccy/linuxwasm2go/p5.Fn7979
func Fn7979(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn7988 github.com/goccy/linuxwasm2go/p6.Fn7988
func Fn7988(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7990 github.com/goccy/linuxwasm2go/p6.Fn7990
func Fn7990(m *base.Module, l0 int64)
//go:linkname Fn7998 github.com/goccy/linuxwasm2go/p4.Fn7998
func Fn7998(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8006 github.com/goccy/linuxwasm2go/p6.Fn8006
func Fn8006(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8009 github.com/goccy/linuxwasm2go/p6.Fn8009
func Fn8009(m *base.Module, l0 int64)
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
//go:linkname Fn8068 github.com/goccy/linuxwasm2go/p6.Fn8068
func Fn8068(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8069 github.com/goccy/linuxwasm2go/p6.Fn8069
func Fn8069(m *base.Module, l0 int64)
//go:linkname Fn8089 github.com/goccy/linuxwasm2go/p4.Fn8089
func Fn8089(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8182 github.com/goccy/linuxwasm2go/p6.Fn8182
func Fn8182(m *base.Module) int64
//go:linkname Fn8183 github.com/goccy/linuxwasm2go/p6.Fn8183
func Fn8183(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8186 github.com/goccy/linuxwasm2go/p6.Fn8186
func Fn8186(m *base.Module, l0 int64)
//go:linkname Fn8210 github.com/goccy/linuxwasm2go/p6.Fn8210
func Fn8210(m *base.Module, l0 int64)
//go:linkname Fn8212 github.com/goccy/linuxwasm2go/p6.Fn8212
func Fn8212(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8225 github.com/goccy/linuxwasm2go/p6.Fn8225
func Fn8225(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn8237 github.com/goccy/linuxwasm2go/p6.Fn8237
func Fn8237(m *base.Module, l0 int64)
//go:linkname Fn8239 github.com/goccy/linuxwasm2go/p6.Fn8239
func Fn8239(m *base.Module, l0 int64) int32
//go:linkname Fn8242 github.com/goccy/linuxwasm2go/p2.Fn8242
func Fn8242(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p6.Fn8288
func Fn8288(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8289 github.com/goccy/linuxwasm2go/p5.Fn8289
func Fn8289(m *base.Module, l0 int64)
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p1.Fn8290
func Fn8290(m *base.Module, l0 int64) int32
//go:linkname Fn8291 github.com/goccy/linuxwasm2go/p6.Fn8291
func Fn8291(m *base.Module, l0 int64) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p6.Fn8292
func Fn8292(m *base.Module, l0 int64) int32
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p2.Fn8293
func Fn8293(m *base.Module, l0 int64)
//go:linkname Fn8295 github.com/goccy/linuxwasm2go/p6.Fn8295
func Fn8295(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p6.Fn8299
func Fn8299(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8308 github.com/goccy/linuxwasm2go/p6.Fn8308
func Fn8308(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8310 github.com/goccy/linuxwasm2go/p6.Fn8310
func Fn8310(m *base.Module, l0 int64) int64
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p6.Fn8312
func Fn8312(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p6.Fn8321
func Fn8321(m *base.Module, l0 int64)
//go:linkname Fn8326 github.com/goccy/linuxwasm2go/p5.Fn8326
func Fn8326(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8328 github.com/goccy/linuxwasm2go/p6.Fn8328
func Fn8328(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8332 github.com/goccy/linuxwasm2go/p6.Fn8332
func Fn8332(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8333 github.com/goccy/linuxwasm2go/p5.Fn8333
func Fn8333(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn8366 github.com/goccy/linuxwasm2go/p6.Fn8366
func Fn8366(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8370 github.com/goccy/linuxwasm2go/p5.Fn8370
func Fn8370(m *base.Module, l0 int64)
//go:linkname Fn8399 github.com/goccy/linuxwasm2go/p1.Fn8399
func Fn8399(m *base.Module, l0 int64)
//go:linkname Fn8411 github.com/goccy/linuxwasm2go/p2.Fn8411
func Fn8411(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8421 github.com/goccy/linuxwasm2go/p6.Fn8421
func Fn8421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8422 github.com/goccy/linuxwasm2go/p6.Fn8422
func Fn8422(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8424 github.com/goccy/linuxwasm2go/p6.Fn8424
func Fn8424(m *base.Module, l0 int64)
//go:linkname Fn8425 github.com/goccy/linuxwasm2go/p6.Fn8425
func Fn8425(m *base.Module, l0 int64) int64
//go:linkname Fn8426 github.com/goccy/linuxwasm2go/p5.Fn8426
func Fn8426(m *base.Module, l0 int64) int32
//go:linkname Fn8432 github.com/goccy/linuxwasm2go/p6.Fn8432
func Fn8432(m *base.Module, l0 int64)
//go:linkname Fn8433 github.com/goccy/linuxwasm2go/p6.Fn8433
func Fn8433(m *base.Module, l0 int64) int64
//go:linkname Fn8434 github.com/goccy/linuxwasm2go/p6.Fn8434
func Fn8434(m *base.Module, l0 int64)
//go:linkname Fn8436 github.com/goccy/linuxwasm2go/p5.Fn8436
func Fn8436(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8445 github.com/goccy/linuxwasm2go/p2.Fn8445
func Fn8445(m *base.Module, l0 int64) int64
//go:linkname Fn8466 github.com/goccy/linuxwasm2go/p4.Fn8466
func Fn8466(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8467 github.com/goccy/linuxwasm2go/p6.Fn8467
func Fn8467(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8471 github.com/goccy/linuxwasm2go/p6.Fn8471
func Fn8471(m *base.Module, l0 int64)
//go:linkname Fn8474 github.com/goccy/linuxwasm2go/p6.Fn8474
func Fn8474(m *base.Module, l0 int64)
//go:linkname Fn8476 github.com/goccy/linuxwasm2go/p5.Fn8476
func Fn8476(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8600 github.com/goccy/linuxwasm2go/p5.Fn8600
func Fn8600(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn8614 github.com/goccy/linuxwasm2go/p4.Fn8614
func Fn8614(m *base.Module, l0 int64) int64
//go:linkname Fn8642 github.com/goccy/linuxwasm2go/p6.Fn8642
func Fn8642(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8643 github.com/goccy/linuxwasm2go/p5.Fn8643
func Fn8643(m *base.Module, l0 int64)
//go:linkname Fn8644 github.com/goccy/linuxwasm2go/p6.Fn8644
func Fn8644(m *base.Module) int64
//go:linkname Fn8645 github.com/goccy/linuxwasm2go/p5.Fn8645
func Fn8645(m *base.Module, l0 int64) int64
//go:linkname Fn8647 github.com/goccy/linuxwasm2go/p6.Fn8647
func Fn8647(m *base.Module, l0 int64)
//go:linkname Fn8648 github.com/goccy/linuxwasm2go/p4.Fn8648
func Fn8648(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn8649 github.com/goccy/linuxwasm2go/p5.Fn8649
func Fn8649(m *base.Module, l0 int64) int32
//go:linkname Fn8651 github.com/goccy/linuxwasm2go/p4.Fn8651
func Fn8651(m *base.Module, l0 int64)
//go:linkname Fn8652 github.com/goccy/linuxwasm2go/p6.Fn8652
func Fn8652(m *base.Module, l0 int64) int64
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p6.Fn8653
func Fn8653(m *base.Module, l0 int64) int64
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p5.Fn8656
func Fn8656(m *base.Module, l0 int64) int32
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
//go:linkname Fn8687 github.com/goccy/linuxwasm2go/p6.Fn8687
func Fn8687(m *base.Module, l0 int64)
//go:linkname Fn8688 github.com/goccy/linuxwasm2go/p4.Fn8688
func Fn8688(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8689 github.com/goccy/linuxwasm2go/p5.Fn8689
func Fn8689(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn8690 github.com/goccy/linuxwasm2go/p5.Fn8690
func Fn8690(m *base.Module, l0 int64)
//go:linkname Fn8844 github.com/goccy/linuxwasm2go/p4.Fn8844
func Fn8844(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn8845 github.com/goccy/linuxwasm2go/p6.Fn8845
func Fn8845(m *base.Module, l0 int64)
//go:linkname Fn8848 github.com/goccy/linuxwasm2go/p6.Fn8848
func Fn8848(m *base.Module, l0 int64)
//go:linkname Fn8854 github.com/goccy/linuxwasm2go/p5.Fn8854
func Fn8854(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn8861 github.com/goccy/linuxwasm2go/p5.Fn8861
func Fn8861(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8862 github.com/goccy/linuxwasm2go/p5.Fn8862
func Fn8862(m *base.Module, l0 int64)
//go:linkname Fn8889 github.com/goccy/linuxwasm2go/p5.Fn8889
func Fn8889(m *base.Module, l0 int64)
//go:linkname Fn8892 github.com/goccy/linuxwasm2go/p4.Fn8892
func Fn8892(m *base.Module, l0 int64)
//go:linkname Fn8895 github.com/goccy/linuxwasm2go/p6.Fn8895
func Fn8895(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8896 github.com/goccy/linuxwasm2go/p5.Fn8896
func Fn8896(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8897 github.com/goccy/linuxwasm2go/p6.Fn8897
func Fn8897(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8898 github.com/goccy/linuxwasm2go/p4.Fn8898
func Fn8898(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8899 github.com/goccy/linuxwasm2go/p6.Fn8899
func Fn8899(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8900 github.com/goccy/linuxwasm2go/p6.Fn8900
func Fn8900(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8909 github.com/goccy/linuxwasm2go/p4.Fn8909
func Fn8909(m *base.Module, l0 int64) int32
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
//go:linkname Fn8928 github.com/goccy/linuxwasm2go/p6.Fn8928
func Fn8928(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8935 github.com/goccy/linuxwasm2go/p4.Fn8935
func Fn8935(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9037 github.com/goccy/linuxwasm2go/p6.Fn9037
func Fn9037(m *base.Module, l0 int64)
//go:linkname Fn9104 github.com/goccy/linuxwasm2go/p5.Fn9104
func Fn9104(m *base.Module, l0 int64)
//go:linkname Fn9165 github.com/goccy/linuxwasm2go/p6.Fn9165
func Fn9165(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9214 github.com/goccy/linuxwasm2go/p4.Fn9214
func Fn9214(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9245 github.com/goccy/linuxwasm2go/p5.Fn9245
func Fn9245(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9267 github.com/goccy/linuxwasm2go/p4.Fn9267
func Fn9267(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9370 github.com/goccy/linuxwasm2go/p4.Fn9370
func Fn9370(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9565 github.com/goccy/linuxwasm2go/p4.Fn9565
func Fn9565(m *base.Module, l0 int64)
//go:linkname Fn9567 github.com/goccy/linuxwasm2go/p2.Fn9567
func Fn9567(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn9569 github.com/goccy/linuxwasm2go/p5.Fn9569
func Fn9569(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9571 github.com/goccy/linuxwasm2go/p4.Fn9571
func Fn9571(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9574 github.com/goccy/linuxwasm2go/p5.Fn9574
func Fn9574(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9583 github.com/goccy/linuxwasm2go/p6.Fn9583
func Fn9583(m *base.Module, l0 int64)
//go:linkname Fn9740 github.com/goccy/linuxwasm2go/p6.Fn9740
func Fn9740(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9804 github.com/goccy/linuxwasm2go/p4.Fn9804
func Fn9804(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9805 github.com/goccy/linuxwasm2go/p4.Fn9805
func Fn9805(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9826 github.com/goccy/linuxwasm2go/p4.Fn9826
func Fn9826(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn9827 github.com/goccy/linuxwasm2go/p5.Fn9827
func Fn9827(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9846 github.com/goccy/linuxwasm2go/p6.Fn9846
func Fn9846(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9909 github.com/goccy/linuxwasm2go/p6.Fn9909
func Fn9909(m *base.Module, l0 int64) int64
//go:linkname Fn9911 github.com/goccy/linuxwasm2go/p6.Fn9911
func Fn9911(m *base.Module, l0 int64)
//go:linkname Fn9912 github.com/goccy/linuxwasm2go/p6.Fn9912
func Fn9912(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn9913 github.com/goccy/linuxwasm2go/p6.Fn9913
func Fn9913(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9918 github.com/goccy/linuxwasm2go/p6.Fn9918
func Fn9918(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn9971 github.com/goccy/linuxwasm2go/p6.Fn9971
func Fn9971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9972 github.com/goccy/linuxwasm2go/p5.Fn9972
func Fn9972(m *base.Module, l0 int64, l1 int32)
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
//go:linkname Fn9982 github.com/goccy/linuxwasm2go/p5.Fn9982
func Fn9982(m *base.Module, l0 int64)
//go:linkname Fn9984 github.com/goccy/linuxwasm2go/p1.Fn9984
func Fn9984(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn9989 github.com/goccy/linuxwasm2go/p6.Fn9989
func Fn9989(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9990 github.com/goccy/linuxwasm2go/p5.Fn9990
func Fn9990(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn9993 github.com/goccy/linuxwasm2go/p0.Fn9993
func Fn9993(m *base.Module, l0 int64)
//go:linkname Fn9998 github.com/goccy/linuxwasm2go/p4.Fn9998
func Fn9998(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10005 github.com/goccy/linuxwasm2go/p4.Fn10005
func Fn10005(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10006 github.com/goccy/linuxwasm2go/p4.Fn10006
func Fn10006(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10010 github.com/goccy/linuxwasm2go/p6.Fn10010
func Fn10010(m *base.Module, l0 int64)
//go:linkname Fn10014 github.com/goccy/linuxwasm2go/p5.Fn10014
func Fn10014(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10022 github.com/goccy/linuxwasm2go/p6.Fn10022
func Fn10022(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10023 github.com/goccy/linuxwasm2go/p6.Fn10023
func Fn10023(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10028 github.com/goccy/linuxwasm2go/p6.Fn10028
func Fn10028(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10029 github.com/goccy/linuxwasm2go/p6.Fn10029
func Fn10029(m *base.Module, l0 int64)
//go:linkname Fn10052 github.com/goccy/linuxwasm2go/p6.Fn10052
func Fn10052(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10053 github.com/goccy/linuxwasm2go/p5.Fn10053
func Fn10053(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10056 github.com/goccy/linuxwasm2go/p0.Fn10056
func Fn10056(m *base.Module, l0 int32, l1 int32, l2 int32) int64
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
//go:linkname Fn10078 github.com/goccy/linuxwasm2go/p0.Fn10078
func Fn10078(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn10091 github.com/goccy/linuxwasm2go/p0.Fn10091
func Fn10091(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10092 github.com/goccy/linuxwasm2go/p6.Fn10092
func Fn10092(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10094 github.com/goccy/linuxwasm2go/p0.Fn10094
func Fn10094(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10097 github.com/goccy/linuxwasm2go/p0.Fn10097
func Fn10097(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10107 github.com/goccy/linuxwasm2go/p6.Fn10107
func Fn10107(m *base.Module, l0 int64) int32
//go:linkname Fn10109 github.com/goccy/linuxwasm2go/p6.Fn10109
func Fn10109(m *base.Module, l0 int64) int64
//go:linkname Fn10110 github.com/goccy/linuxwasm2go/p5.Fn10110
func Fn10110(m *base.Module, l0 int64)
//go:linkname Fn10113 github.com/goccy/linuxwasm2go/p6.Fn10113
func Fn10113(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10114 github.com/goccy/linuxwasm2go/p6.Fn10114
func Fn10114(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10124 github.com/goccy/linuxwasm2go/p2.Fn10124
func Fn10124(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10127 github.com/goccy/linuxwasm2go/p6.Fn10127
func Fn10127(m *base.Module, l0 int64) int64
//go:linkname Fn10128 github.com/goccy/linuxwasm2go/p0.Fn10128
func Fn10128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10134 github.com/goccy/linuxwasm2go/p6.Fn10134
func Fn10134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10139 github.com/goccy/linuxwasm2go/p4.Fn10139
func Fn10139(m *base.Module, l0 int64, l1 int64, l2 int64) int64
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
//go:linkname Fn10149 github.com/goccy/linuxwasm2go/p6.Fn10149
func Fn10149(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10151 github.com/goccy/linuxwasm2go/p5.Fn10151
func Fn10151(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10158 github.com/goccy/linuxwasm2go/p6.Fn10158
func Fn10158(m *base.Module, l0 int64)
//go:linkname Fn10160 github.com/goccy/linuxwasm2go/p5.Fn10160
func Fn10160(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10172 github.com/goccy/linuxwasm2go/p6.Fn10172
func Fn10172(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10174 github.com/goccy/linuxwasm2go/p6.Fn10174
func Fn10174(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p0.Fn10181
func Fn10181(m *base.Module, l0 int64)
//go:linkname Fn10186 github.com/goccy/linuxwasm2go/p5.Fn10186
func Fn10186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10200 github.com/goccy/linuxwasm2go/p0.Fn10200
func Fn10200(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10201 github.com/goccy/linuxwasm2go/p5.Fn10201
func Fn10201(m *base.Module, l0 int64) int32
//go:linkname Fn10216 github.com/goccy/linuxwasm2go/p6.Fn10216
func Fn10216(m *base.Module, l0 int64)
//go:linkname Fn10220 github.com/goccy/linuxwasm2go/p6.Fn10220
func Fn10220(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10222 github.com/goccy/linuxwasm2go/p6.Fn10222
func Fn10222(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10232 github.com/goccy/linuxwasm2go/p4.Fn10232
func Fn10232(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10234 github.com/goccy/linuxwasm2go/p6.Fn10234
func Fn10234(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10235 github.com/goccy/linuxwasm2go/p6.Fn10235
func Fn10235(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10236 github.com/goccy/linuxwasm2go/p5.Fn10236
func Fn10236(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10237 github.com/goccy/linuxwasm2go/p6.Fn10237
func Fn10237(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10240 github.com/goccy/linuxwasm2go/p5.Fn10240
func Fn10240(m *base.Module, l0 int64)
//go:linkname Fn10242 github.com/goccy/linuxwasm2go/p4.Fn10242
func Fn10242(m *base.Module, l0 int64)
//go:linkname Fn10246 github.com/goccy/linuxwasm2go/p2.Fn10246
func Fn10246(m *base.Module, l0 int64) int32
//go:linkname Fn10255 github.com/goccy/linuxwasm2go/p0.Fn10255
func Fn10255(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10256 github.com/goccy/linuxwasm2go/p5.Fn10256
func Fn10256(m *base.Module, l0 int64) int32
//go:linkname Fn10259 github.com/goccy/linuxwasm2go/p4.Fn10259
func Fn10259(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10260 github.com/goccy/linuxwasm2go/p6.Fn10260
func Fn10260(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10270 github.com/goccy/linuxwasm2go/p6.Fn10270
func Fn10270(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10276 github.com/goccy/linuxwasm2go/p0.Fn10276
func Fn10276(m *base.Module, l0 int64) int32
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p6.Fn10285
func Fn10285(m *base.Module, l0 int64)
//go:linkname Fn10289 github.com/goccy/linuxwasm2go/p4.Fn10289
func Fn10289(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn10295 github.com/goccy/linuxwasm2go/p4.Fn10295
func Fn10295(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10300 github.com/goccy/linuxwasm2go/p4.Fn10300
func Fn10300(m *base.Module, l0 int64)
//go:linkname Fn10301 github.com/goccy/linuxwasm2go/p6.Fn10301
func Fn10301(m *base.Module, l0 int64) int64
//go:linkname Fn10310 github.com/goccy/linuxwasm2go/p5.Fn10310
func Fn10310(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10311 github.com/goccy/linuxwasm2go/p4.Fn10311
func Fn10311(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10312 github.com/goccy/linuxwasm2go/p5.Fn10312
func Fn10312(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10315 github.com/goccy/linuxwasm2go/p6.Fn10315
func Fn10315(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10331 github.com/goccy/linuxwasm2go/p2.Fn10331
func Fn10331(m *base.Module, l0 int64) int32
//go:linkname Fn10335 github.com/goccy/linuxwasm2go/p2.Fn10335
func Fn10335(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10338 github.com/goccy/linuxwasm2go/p4.Fn10338
func Fn10338(m *base.Module, l0 int64)
//go:linkname Fn10349 github.com/goccy/linuxwasm2go/p4.Fn10349
func Fn10349(m *base.Module, l0 int64)
//go:linkname Fn10367 github.com/goccy/linuxwasm2go/p6.Fn10367
func Fn10367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10369 github.com/goccy/linuxwasm2go/p6.Fn10369
func Fn10369(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10372 github.com/goccy/linuxwasm2go/p5.Fn10372
func Fn10372(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn10374 github.com/goccy/linuxwasm2go/p4.Fn10374
func Fn10374(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn10376 github.com/goccy/linuxwasm2go/p6.Fn10376
func Fn10376(m *base.Module, l0 int64)
//go:linkname Fn10378 github.com/goccy/linuxwasm2go/p6.Fn10378
func Fn10378(m *base.Module, l0 int64)
//go:linkname Fn10380 github.com/goccy/linuxwasm2go/p6.Fn10380
func Fn10380(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10388 github.com/goccy/linuxwasm2go/p6.Fn10388
func Fn10388(m *base.Module, l0 int64)
//go:linkname Fn10389 github.com/goccy/linuxwasm2go/p6.Fn10389
func Fn10389(m *base.Module, l0 int64)
//go:linkname Fn10392 github.com/goccy/linuxwasm2go/p5.Fn10392
func Fn10392(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10394 github.com/goccy/linuxwasm2go/p0.Fn10394
func Fn10394(m *base.Module, l0 int64)
//go:linkname Fn10404 github.com/goccy/linuxwasm2go/p5.Fn10404
func Fn10404(m *base.Module, l0 int64)
//go:linkname Fn10407 github.com/goccy/linuxwasm2go/p4.Fn10407
func Fn10407(m *base.Module, l0 int64)
//go:linkname Fn10409 github.com/goccy/linuxwasm2go/p4.Fn10409
func Fn10409(m *base.Module, l0 int64)
//go:linkname Fn10412 github.com/goccy/linuxwasm2go/p5.Fn10412
func Fn10412(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10413 github.com/goccy/linuxwasm2go/p6.Fn10413
func Fn10413(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn10414 github.com/goccy/linuxwasm2go/p2.Fn10414
func Fn10414(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10419 github.com/goccy/linuxwasm2go/p5.Fn10419
func Fn10419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn10423 github.com/goccy/linuxwasm2go/p6.Fn10423
func Fn10423(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p2.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10447 github.com/goccy/linuxwasm2go/p4.Fn10447
func Fn10447(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p4.Fn10462
func Fn10462(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10479 github.com/goccy/linuxwasm2go/p4.Fn10479
func Fn10479(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10481 github.com/goccy/linuxwasm2go/p4.Fn10481
func Fn10481(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10482 github.com/goccy/linuxwasm2go/p1.Fn10482
func Fn10482(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32
//go:linkname Fn10483 github.com/goccy/linuxwasm2go/p6.Fn10483
func Fn10483(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10486 github.com/goccy/linuxwasm2go/p5.Fn10486
func Fn10486(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p2.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int32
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
//go:linkname Fn10554 github.com/goccy/linuxwasm2go/p6.Fn10554
func Fn10554(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10719 github.com/goccy/linuxwasm2go/p5.Fn10719
func Fn10719(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn10752 github.com/goccy/linuxwasm2go/p1.Fn10752
func Fn10752(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10754 github.com/goccy/linuxwasm2go/p5.Fn10754
func Fn10754(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10755 github.com/goccy/linuxwasm2go/p4.Fn10755
func Fn10755(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn10756 github.com/goccy/linuxwasm2go/p4.Fn10756
func Fn10756(m *base.Module, l0 int64) int64
//go:linkname Fn10763 github.com/goccy/linuxwasm2go/p6.Fn10763
func Fn10763(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10767 github.com/goccy/linuxwasm2go/p6.Fn10767
func Fn10767(m *base.Module, l0 int64)
//go:linkname Fn10771 github.com/goccy/linuxwasm2go/p5.Fn10771
func Fn10771(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10774 github.com/goccy/linuxwasm2go/p5.Fn10774
func Fn10774(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10775 github.com/goccy/linuxwasm2go/p6.Fn10775
func Fn10775(m *base.Module, l0 int64)
//go:linkname Fn10778 github.com/goccy/linuxwasm2go/p6.Fn10778
func Fn10778(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10784 github.com/goccy/linuxwasm2go/p6.Fn10784
func Fn10784(m *base.Module, l0 int64)
//go:linkname Fn10789 github.com/goccy/linuxwasm2go/p5.Fn10789
func Fn10789(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10792 github.com/goccy/linuxwasm2go/p5.Fn10792
func Fn10792(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10812 github.com/goccy/linuxwasm2go/p5.Fn10812
func Fn10812(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10813 github.com/goccy/linuxwasm2go/p5.Fn10813
func Fn10813(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10814 github.com/goccy/linuxwasm2go/p5.Fn10814
func Fn10814(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10827 github.com/goccy/linuxwasm2go/p0.Fn10827
func Fn10827(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10830 github.com/goccy/linuxwasm2go/p5.Fn10830
func Fn10830(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10936 github.com/goccy/linuxwasm2go/p5.Fn10936
func Fn10936(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn10939 github.com/goccy/linuxwasm2go/p6.Fn10939
func Fn10939(m *base.Module, l0 int64) int64
//go:linkname Fn10942 github.com/goccy/linuxwasm2go/p0.Fn10942
func Fn10942(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10943 github.com/goccy/linuxwasm2go/p0.Fn10943
func Fn10943(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10944 github.com/goccy/linuxwasm2go/p5.Fn10944
func Fn10944(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn10950 github.com/goccy/linuxwasm2go/p4.Fn10950
func Fn10950(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10970 github.com/goccy/linuxwasm2go/p6.Fn10970
func Fn10970(m *base.Module, l0 int64)
//go:linkname Fn10974 github.com/goccy/linuxwasm2go/p6.Fn10974
func Fn10974(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn10989 github.com/goccy/linuxwasm2go/p5.Fn10989
func Fn10989(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11008 github.com/goccy/linuxwasm2go/p6.Fn11008
func Fn11008(m *base.Module, l0 int64)
//go:linkname Fn11009 github.com/goccy/linuxwasm2go/p6.Fn11009
func Fn11009(m *base.Module, l0 int64)
//go:linkname Fn11021 github.com/goccy/linuxwasm2go/p6.Fn11021
func Fn11021(m *base.Module, l0 int64)
//go:linkname Fn11022 github.com/goccy/linuxwasm2go/p5.Fn11022
func Fn11022(m *base.Module, l0 int64)
//go:linkname Fn11027 github.com/goccy/linuxwasm2go/p6.Fn11027
func Fn11027(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11049 github.com/goccy/linuxwasm2go/p0.Fn11049
func Fn11049(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11050 github.com/goccy/linuxwasm2go/p0.Fn11050
func Fn11050(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11052 github.com/goccy/linuxwasm2go/p0.Fn11052
func Fn11052(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11054 github.com/goccy/linuxwasm2go/p5.Fn11054
func Fn11054(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11055 github.com/goccy/linuxwasm2go/p0.Fn11055
func Fn11055(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn11072 github.com/goccy/linuxwasm2go/p6.Fn11072
func Fn11072(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11097 github.com/goccy/linuxwasm2go/p6.Fn11097
func Fn11097(m *base.Module, l0 int64) int64
//go:linkname Fn11101 github.com/goccy/linuxwasm2go/p4.Fn11101
func Fn11101(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11109 github.com/goccy/linuxwasm2go/p4.Fn11109
func Fn11109(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn11155 github.com/goccy/linuxwasm2go/p0.Fn11155
func Fn11155(m *base.Module, l0 int64)
//go:linkname Fn11183 github.com/goccy/linuxwasm2go/p6.Fn11183
func Fn11183(m *base.Module, l0 int64)
//go:linkname Fn11184 github.com/goccy/linuxwasm2go/p6.Fn11184
func Fn11184(m *base.Module, l0 int64)
//go:linkname Fn11186 github.com/goccy/linuxwasm2go/p5.Fn11186
func Fn11186(m *base.Module, l0 int64) int32
//go:linkname Fn11191 github.com/goccy/linuxwasm2go/p2.Fn11191
func Fn11191(m *base.Module, l0 int64) int32
//go:linkname Fn11225 github.com/goccy/linuxwasm2go/p6.Fn11225
func Fn11225(m *base.Module, l0 int64)
//go:linkname Fn11254 github.com/goccy/linuxwasm2go/p4.Fn11254
func Fn11254(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11265 github.com/goccy/linuxwasm2go/p6.Fn11265
func Fn11265(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11314 github.com/goccy/linuxwasm2go/p2.Fn11314
func Fn11314(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn11322 github.com/goccy/linuxwasm2go/p6.Fn11322
func Fn11322(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11336 github.com/goccy/linuxwasm2go/p5.Fn11336
func Fn11336(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11340 github.com/goccy/linuxwasm2go/p6.Fn11340
func Fn11340(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11342 github.com/goccy/linuxwasm2go/p5.Fn11342
func Fn11342(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11347 github.com/goccy/linuxwasm2go/p5.Fn11347
func Fn11347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11356 github.com/goccy/linuxwasm2go/p4.Fn11356
func Fn11356(m *base.Module, l0 int64)
//go:linkname Fn11357 github.com/goccy/linuxwasm2go/p6.Fn11357
func Fn11357(m *base.Module, l0 int64)
//go:linkname Fn11358 github.com/goccy/linuxwasm2go/p6.Fn11358
func Fn11358(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn11369 github.com/goccy/linuxwasm2go/p4.Fn11369
func Fn11369(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p5.Fn11389
func Fn11389(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11397 github.com/goccy/linuxwasm2go/p5.Fn11397
func Fn11397(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11406 github.com/goccy/linuxwasm2go/p4.Fn11406
func Fn11406(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11411 github.com/goccy/linuxwasm2go/p5.Fn11411
func Fn11411(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11422 github.com/goccy/linuxwasm2go/p4.Fn11422
func Fn11422(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn11431 github.com/goccy/linuxwasm2go/p4.Fn11431
func Fn11431(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11439 github.com/goccy/linuxwasm2go/p5.Fn11439
func Fn11439(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11448 github.com/goccy/linuxwasm2go/p5.Fn11448
func Fn11448(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p4.Fn11457
func Fn11457(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11512 github.com/goccy/linuxwasm2go/p5.Fn11512
func Fn11512(m *base.Module, l0 int64) int32
//go:linkname Fn11536 github.com/goccy/linuxwasm2go/p4.Fn11536
func Fn11536(m *base.Module, l0 int64)
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p4.Fn11673
func Fn11673(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn11675 github.com/goccy/linuxwasm2go/p4.Fn11675
func Fn11675(m *base.Module, l0 int64) int64
//go:linkname Fn11692 github.com/goccy/linuxwasm2go/p4.Fn11692
func Fn11692(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p5.Fn11780
func Fn11780(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11787 github.com/goccy/linuxwasm2go/p5.Fn11787
func Fn11787(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11789 github.com/goccy/linuxwasm2go/p6.Fn11789
func Fn11789(m *base.Module, l0 int64)
//go:linkname Fn11840 github.com/goccy/linuxwasm2go/p1.Fn11840
func Fn11840(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11858 github.com/goccy/linuxwasm2go/p5.Fn11858
func Fn11858(m *base.Module, l0 int64)
//go:linkname Fn11862 github.com/goccy/linuxwasm2go/p6.Fn11862
func Fn11862(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11873 github.com/goccy/linuxwasm2go/p6.Fn11873
func Fn11873(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32) int32
//go:linkname Fn11874 github.com/goccy/linuxwasm2go/p5.Fn11874
func Fn11874(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11875 github.com/goccy/linuxwasm2go/p2.Fn11875
func Fn11875(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32
//go:linkname Fn11876 github.com/goccy/linuxwasm2go/p2.Fn11876
func Fn11876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn11877 github.com/goccy/linuxwasm2go/p6.Fn11877
func Fn11877(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11878 github.com/goccy/linuxwasm2go/p6.Fn11878
func Fn11878(m *base.Module, l0 int64)
//go:linkname Fn11882 github.com/goccy/linuxwasm2go/p4.Fn11882
func Fn11882(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11885 github.com/goccy/linuxwasm2go/p4.Fn11885
func Fn11885(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64)
//go:linkname Fn11889 github.com/goccy/linuxwasm2go/p6.Fn11889
func Fn11889(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11899 github.com/goccy/linuxwasm2go/p4.Fn11899
func Fn11899(m *base.Module, l0 int64)
//go:linkname Fn11905 github.com/goccy/linuxwasm2go/p6.Fn11905
func Fn11905(m *base.Module, l0 int64)
//go:linkname Fn11908 github.com/goccy/linuxwasm2go/p4.Fn11908
func Fn11908(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11916 github.com/goccy/linuxwasm2go/p6.Fn11916
func Fn11916(m *base.Module, l0 int64)
//go:linkname Fn11920 github.com/goccy/linuxwasm2go/p5.Fn11920
func Fn11920(m *base.Module, l0 int64)
//go:linkname Fn11922 github.com/goccy/linuxwasm2go/p6.Fn11922
func Fn11922(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11933 github.com/goccy/linuxwasm2go/p6.Fn11933
func Fn11933(m *base.Module, l0 int64)
//go:linkname Fn11935 github.com/goccy/linuxwasm2go/p5.Fn11935
func Fn11935(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p5.Fn11938
func Fn11938(m *base.Module, l0 int64)
//go:linkname Fn11939 github.com/goccy/linuxwasm2go/p5.Fn11939
func Fn11939(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11943 github.com/goccy/linuxwasm2go/p6.Fn11943
func Fn11943(m *base.Module, l0 int64)
//go:linkname Fn11956 github.com/goccy/linuxwasm2go/p5.Fn11956
func Fn11956(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11974 github.com/goccy/linuxwasm2go/p4.Fn11974
func Fn11974(m *base.Module, l0 int64)
//go:linkname Fn11976 github.com/goccy/linuxwasm2go/p1.Fn11976
func Fn11976(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11979 github.com/goccy/linuxwasm2go/p1.Fn11979
func Fn11979(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn11985 github.com/goccy/linuxwasm2go/p5.Fn11985
func Fn11985(m *base.Module, l0 int64)
//go:linkname Fn11993 github.com/goccy/linuxwasm2go/p5.Fn11993
func Fn11993(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11998 github.com/goccy/linuxwasm2go/p5.Fn11998
func Fn11998(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12001 github.com/goccy/linuxwasm2go/p4.Fn12001
func Fn12001(m *base.Module, l0 int64)
//go:linkname Fn12015 github.com/goccy/linuxwasm2go/p5.Fn12015
func Fn12015(m *base.Module, l0 int64)
//go:linkname Fn12024 github.com/goccy/linuxwasm2go/p6.Fn12024
func Fn12024(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12047 github.com/goccy/linuxwasm2go/p6.Fn12047
func Fn12047(m *base.Module, l0 int64)
//go:linkname Fn12054 github.com/goccy/linuxwasm2go/p5.Fn12054
func Fn12054(m *base.Module, l0 int64) int32
//go:linkname Fn12055 github.com/goccy/linuxwasm2go/p1.Fn12055
func Fn12055(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12071 github.com/goccy/linuxwasm2go/p2.Fn12071
func Fn12071(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12074 github.com/goccy/linuxwasm2go/p2.Fn12074
func Fn12074(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12079 github.com/goccy/linuxwasm2go/p4.Fn12079
func Fn12079(m *base.Module, l0 int64)
//go:linkname Fn12080 github.com/goccy/linuxwasm2go/p5.Fn12080
func Fn12080(m *base.Module, l0 int64)
//go:linkname Fn12083 github.com/goccy/linuxwasm2go/p4.Fn12083
func Fn12083(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12084 github.com/goccy/linuxwasm2go/p5.Fn12084
func Fn12084(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12087 github.com/goccy/linuxwasm2go/p2.Fn12087
func Fn12087(m *base.Module, l0 int64)
//go:linkname Fn12101 github.com/goccy/linuxwasm2go/p5.Fn12101
func Fn12101(m *base.Module, l0 int64)
//go:linkname Fn12134 github.com/goccy/linuxwasm2go/p6.Fn12134
func Fn12134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12146 github.com/goccy/linuxwasm2go/p4.Fn12146
func Fn12146(m *base.Module, l0 int64)
//go:linkname Fn12203 github.com/goccy/linuxwasm2go/p4.Fn12203
func Fn12203(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn12260 github.com/goccy/linuxwasm2go/p5.Fn12260
func Fn12260(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn12276 github.com/goccy/linuxwasm2go/p2.Fn12276
func Fn12276(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12289 github.com/goccy/linuxwasm2go/p6.Fn12289
func Fn12289(m *base.Module, l0 int64)
//go:linkname Fn12294 github.com/goccy/linuxwasm2go/p6.Fn12294
func Fn12294(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12297 github.com/goccy/linuxwasm2go/p4.Fn12297
func Fn12297(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32)
//go:linkname Fn12302 github.com/goccy/linuxwasm2go/p4.Fn12302
func Fn12302(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn12304 github.com/goccy/linuxwasm2go/p5.Fn12304
func Fn12304(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12306 github.com/goccy/linuxwasm2go/p5.Fn12306
func Fn12306(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn12353 github.com/goccy/linuxwasm2go/p6.Fn12353
func Fn12353(m *base.Module) int32
//go:linkname Fn12379 github.com/goccy/linuxwasm2go/p4.Fn12379
func Fn12379(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12391 github.com/goccy/linuxwasm2go/p6.Fn12391
func Fn12391(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12394 github.com/goccy/linuxwasm2go/p4.Fn12394
func Fn12394(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12396 github.com/goccy/linuxwasm2go/p5.Fn12396
func Fn12396(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn12403 github.com/goccy/linuxwasm2go/p4.Fn12403
func Fn12403(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12415 github.com/goccy/linuxwasm2go/p5.Fn12415
func Fn12415(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12416 github.com/goccy/linuxwasm2go/p6.Fn12416
func Fn12416(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p4.Fn12421
func Fn12421(m *base.Module, l0 int64) int32
//go:linkname Fn12440 github.com/goccy/linuxwasm2go/p5.Fn12440
func Fn12440(m *base.Module, l0 int64)
//go:linkname Fn12447 github.com/goccy/linuxwasm2go/p5.Fn12447
func Fn12447(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12451 github.com/goccy/linuxwasm2go/p1.Fn12451
func Fn12451(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12454 github.com/goccy/linuxwasm2go/p4.Fn12454
func Fn12454(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12456 github.com/goccy/linuxwasm2go/p2.Fn12456
func Fn12456(m *base.Module, l0 int64) int64
//go:linkname Fn12465 github.com/goccy/linuxwasm2go/p6.Fn12465
func Fn12465(m *base.Module, l0 int64)
//go:linkname Fn12523 github.com/goccy/linuxwasm2go/p5.Fn12523
func Fn12523(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12556 github.com/goccy/linuxwasm2go/p4.Fn12556
func Fn12556(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12576 github.com/goccy/linuxwasm2go/p4.Fn12576
func Fn12576(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12590 github.com/goccy/linuxwasm2go/p4.Fn12590
func Fn12590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn12609 github.com/goccy/linuxwasm2go/p4.Fn12609
func Fn12609(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn12614 github.com/goccy/linuxwasm2go/p4.Fn12614
func Fn12614(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12616 github.com/goccy/linuxwasm2go/p4.Fn12616
func Fn12616(m *base.Module, l0 int64) int32
//go:linkname Fn12618 github.com/goccy/linuxwasm2go/p4.Fn12618
func Fn12618(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn12629 github.com/goccy/linuxwasm2go/p4.Fn12629
func Fn12629(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12649 github.com/goccy/linuxwasm2go/p4.Fn12649
func Fn12649(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12650 github.com/goccy/linuxwasm2go/p5.Fn12650
func Fn12650(m *base.Module, l0 int64)
//go:linkname Fn12692 github.com/goccy/linuxwasm2go/p5.Fn12692
func Fn12692(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12694 github.com/goccy/linuxwasm2go/p2.Fn12694
func Fn12694(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn12699 github.com/goccy/linuxwasm2go/p6.Fn12699
func Fn12699(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12706 github.com/goccy/linuxwasm2go/p5.Fn12706
func Fn12706(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12730 github.com/goccy/linuxwasm2go/p6.Fn12730
func Fn12730(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12751 github.com/goccy/linuxwasm2go/p5.Fn12751
func Fn12751(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12753 github.com/goccy/linuxwasm2go/p5.Fn12753
func Fn12753(m *base.Module, l0 int64, l1 int64, l2 int64)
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
//go:linkname Fn12764 github.com/goccy/linuxwasm2go/p6.Fn12764
func Fn12764(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12771 github.com/goccy/linuxwasm2go/p6.Fn12771
func Fn12771(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12773 github.com/goccy/linuxwasm2go/p5.Fn12773
func Fn12773(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12774 github.com/goccy/linuxwasm2go/p5.Fn12774
func Fn12774(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn12775 github.com/goccy/linuxwasm2go/p5.Fn12775
func Fn12775(m *base.Module, l0 int64) int32
//go:linkname Fn12782 github.com/goccy/linuxwasm2go/p6.Fn12782
func Fn12782(m *base.Module, l0 int64)
//go:linkname Fn12783 github.com/goccy/linuxwasm2go/p2.Fn12783
func Fn12783(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12792 github.com/goccy/linuxwasm2go/p5.Fn12792
func Fn12792(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12794 github.com/goccy/linuxwasm2go/p6.Fn12794
func Fn12794(m *base.Module, l0 int64)
//go:linkname Fn12795 github.com/goccy/linuxwasm2go/p6.Fn12795
func Fn12795(m *base.Module, l0 int64)
//go:linkname Fn12800 github.com/goccy/linuxwasm2go/p4.Fn12800
func Fn12800(m *base.Module, l0 int64)
//go:linkname Fn12801 github.com/goccy/linuxwasm2go/p6.Fn12801
func Fn12801(m *base.Module, l0 int64)
//go:linkname Fn12802 github.com/goccy/linuxwasm2go/p5.Fn12802
func Fn12802(m *base.Module, l0 int64)
//go:linkname Fn12803 github.com/goccy/linuxwasm2go/p6.Fn12803
func Fn12803(m *base.Module, l0 int64)
//go:linkname Fn12813 github.com/goccy/linuxwasm2go/p4.Fn12813
func Fn12813(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12814 github.com/goccy/linuxwasm2go/p5.Fn12814
func Fn12814(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12815 github.com/goccy/linuxwasm2go/p6.Fn12815
func Fn12815(m *base.Module, l0 int64) int32
//go:linkname Fn12827 github.com/goccy/linuxwasm2go/p6.Fn12827
func Fn12827(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn12830 github.com/goccy/linuxwasm2go/p6.Fn12830
func Fn12830(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn12846 github.com/goccy/linuxwasm2go/p6.Fn12846
func Fn12846(m *base.Module, l0 int64)
//go:linkname Fn12939 github.com/goccy/linuxwasm2go/p6.Fn12939
func Fn12939(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p6.Fn12963
func Fn12963(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12964 github.com/goccy/linuxwasm2go/p6.Fn12964
func Fn12964(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn12967 github.com/goccy/linuxwasm2go/p4.Fn12967
func Fn12967(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn12974 github.com/goccy/linuxwasm2go/p6.Fn12974
func Fn12974(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12981 github.com/goccy/linuxwasm2go/p5.Fn12981
func Fn12981(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64)
//go:linkname Fn12995 github.com/goccy/linuxwasm2go/p5.Fn12995
func Fn12995(m *base.Module, l0 int64)
//go:linkname Fn12998 github.com/goccy/linuxwasm2go/p6.Fn12998
func Fn12998(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13007 github.com/goccy/linuxwasm2go/p4.Fn13007
func Fn13007(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13010 github.com/goccy/linuxwasm2go/p5.Fn13010
func Fn13010(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13011 github.com/goccy/linuxwasm2go/p5.Fn13011
func Fn13011(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn13017 github.com/goccy/linuxwasm2go/p6.Fn13017
func Fn13017(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13021 github.com/goccy/linuxwasm2go/p5.Fn13021
func Fn13021(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13023 github.com/goccy/linuxwasm2go/p5.Fn13023
func Fn13023(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn13025 github.com/goccy/linuxwasm2go/p6.Fn13025
func Fn13025(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13034 github.com/goccy/linuxwasm2go/p5.Fn13034
func Fn13034(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13035 github.com/goccy/linuxwasm2go/p2.Fn13035
func Fn13035(m *base.Module, l0 int64)
//go:linkname Fn13046 github.com/goccy/linuxwasm2go/p2.Fn13046
func Fn13046(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13049 github.com/goccy/linuxwasm2go/p4.Fn13049
func Fn13049(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn13050 github.com/goccy/linuxwasm2go/p5.Fn13050
func Fn13050(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13061 github.com/goccy/linuxwasm2go/p2.Fn13061
func Fn13061(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int32) int64
//go:linkname Fn13065 github.com/goccy/linuxwasm2go/p4.Fn13065
func Fn13065(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13069 github.com/goccy/linuxwasm2go/p5.Fn13069
func Fn13069(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13078 github.com/goccy/linuxwasm2go/p5.Fn13078
func Fn13078(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13080 github.com/goccy/linuxwasm2go/p6.Fn13080
func Fn13080(m *base.Module, l0 int64)
//go:linkname Fn13265 github.com/goccy/linuxwasm2go/p6.Fn13265
func Fn13265(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p6.Fn13277
func Fn13277(m *base.Module, l0 int64) int32
//go:linkname Fn13286 github.com/goccy/linuxwasm2go/p5.Fn13286
func Fn13286(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13289 github.com/goccy/linuxwasm2go/p2.Fn13289
func Fn13289(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32, l9 int64, l10 int32, l11 int64)
//go:linkname Fn13478 github.com/goccy/linuxwasm2go/p6.Fn13478
func Fn13478(m *base.Module, l0 int64) int32
//go:linkname Fn13479 github.com/goccy/linuxwasm2go/p6.Fn13479
func Fn13479(m *base.Module, l0 int64) int32
//go:linkname Fn13481 github.com/goccy/linuxwasm2go/p5.Fn13481
func Fn13481(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13484 github.com/goccy/linuxwasm2go/p4.Fn13484
func Fn13484(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13491 github.com/goccy/linuxwasm2go/p4.Fn13491
func Fn13491(m *base.Module, l0 int64) int64
//go:linkname Fn13505 github.com/goccy/linuxwasm2go/p5.Fn13505
func Fn13505(m *base.Module) int64
//go:linkname Fn13510 github.com/goccy/linuxwasm2go/p4.Fn13510
func Fn13510(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13511 github.com/goccy/linuxwasm2go/p6.Fn13511
func Fn13511(m *base.Module, l0 int64)
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p4.Fn13512
func Fn13512(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13514 github.com/goccy/linuxwasm2go/p5.Fn13514
func Fn13514(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13516 github.com/goccy/linuxwasm2go/p4.Fn13516
func Fn13516(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13518 github.com/goccy/linuxwasm2go/p4.Fn13518
func Fn13518(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13522 github.com/goccy/linuxwasm2go/p5.Fn13522
func Fn13522(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13523 github.com/goccy/linuxwasm2go/p6.Fn13523
func Fn13523(m *base.Module, l0 int64)
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p2.Fn13525
func Fn13525(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13529 github.com/goccy/linuxwasm2go/p4.Fn13529
func Fn13529(m *base.Module, l0 int64)
//go:linkname Fn13536 github.com/goccy/linuxwasm2go/p4.Fn13536
func Fn13536(m *base.Module, l0 int64) int64
//go:linkname Fn13543 github.com/goccy/linuxwasm2go/p6.Fn13543
func Fn13543(m *base.Module, l0 int64)
//go:linkname Fn13557 github.com/goccy/linuxwasm2go/p4.Fn13557
func Fn13557(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13559 github.com/goccy/linuxwasm2go/p4.Fn13559
func Fn13559(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13561 github.com/goccy/linuxwasm2go/p5.Fn13561
func Fn13561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13563 github.com/goccy/linuxwasm2go/p4.Fn13563
func Fn13563(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13601 github.com/goccy/linuxwasm2go/p6.Fn13601
func Fn13601(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13602 github.com/goccy/linuxwasm2go/p4.Fn13602
func Fn13602(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13603 github.com/goccy/linuxwasm2go/p6.Fn13603
func Fn13603(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13604 github.com/goccy/linuxwasm2go/p2.Fn13604
func Fn13604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13607 github.com/goccy/linuxwasm2go/p4.Fn13607
func Fn13607(m *base.Module, l0 int64)
//go:linkname Fn13608 github.com/goccy/linuxwasm2go/p5.Fn13608
func Fn13608(m *base.Module, l0 int64) int32
//go:linkname Fn13609 github.com/goccy/linuxwasm2go/p4.Fn13609
func Fn13609(m *base.Module, l0 int64)
//go:linkname Fn13611 github.com/goccy/linuxwasm2go/p4.Fn13611
func Fn13611(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13637 github.com/goccy/linuxwasm2go/p6.Fn13637
func Fn13637(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13638 github.com/goccy/linuxwasm2go/p6.Fn13638
func Fn13638(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13640 github.com/goccy/linuxwasm2go/p5.Fn13640
func Fn13640(m *base.Module, l0 int64) int32
//go:linkname Fn13643 github.com/goccy/linuxwasm2go/p5.Fn13643
func Fn13643(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn13644 github.com/goccy/linuxwasm2go/p6.Fn13644
func Fn13644(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn13646 github.com/goccy/linuxwasm2go/p6.Fn13646
func Fn13646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn13648 github.com/goccy/linuxwasm2go/p6.Fn13648
func Fn13648(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn13649 github.com/goccy/linuxwasm2go/p6.Fn13649
func Fn13649(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn13666 github.com/goccy/linuxwasm2go/p5.Fn13666
func Fn13666(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn13693 github.com/goccy/linuxwasm2go/p6.Fn13693
func Fn13693(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13694 github.com/goccy/linuxwasm2go/p6.Fn13694
func Fn13694(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13695 github.com/goccy/linuxwasm2go/p6.Fn13695
func Fn13695(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13697 github.com/goccy/linuxwasm2go/p4.Fn13697
func Fn13697(m *base.Module, l0 int64) int32
//go:linkname Fn13700 github.com/goccy/linuxwasm2go/p5.Fn13700
func Fn13700(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13703 github.com/goccy/linuxwasm2go/p5.Fn13703
func Fn13703(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13710 github.com/goccy/linuxwasm2go/p5.Fn13710
func Fn13710(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13714 github.com/goccy/linuxwasm2go/p4.Fn13714
func Fn13714(m *base.Module, l0 int64) int32
//go:linkname Fn13723 github.com/goccy/linuxwasm2go/p5.Fn13723
func Fn13723(m *base.Module, l0 int64) int32
//go:linkname Fn13725 github.com/goccy/linuxwasm2go/p5.Fn13725
func Fn13725(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn13729 github.com/goccy/linuxwasm2go/p5.Fn13729
func Fn13729(m *base.Module, l0 int64)
//go:linkname Fn13730 github.com/goccy/linuxwasm2go/p4.Fn13730
func Fn13730(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn13734 github.com/goccy/linuxwasm2go/p6.Fn13734
func Fn13734(m *base.Module, l0 int64)
//go:linkname Fn13735 github.com/goccy/linuxwasm2go/p5.Fn13735
func Fn13735(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13738 github.com/goccy/linuxwasm2go/p5.Fn13738
func Fn13738(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn13741 github.com/goccy/linuxwasm2go/p4.Fn13741
func Fn13741(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13743 github.com/goccy/linuxwasm2go/p1.Fn13743
func Fn13743(m *base.Module, l0 int64) int32
//go:linkname Fn13760 github.com/goccy/linuxwasm2go/p4.Fn13760
func Fn13760(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13791 github.com/goccy/linuxwasm2go/p5.Fn13791
func Fn13791(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13798 github.com/goccy/linuxwasm2go/p5.Fn13798
func Fn13798(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn13812 github.com/goccy/linuxwasm2go/p2.Fn13812
func Fn13812(m *base.Module, l0 int64) int32
//go:linkname Fn13838 github.com/goccy/linuxwasm2go/p6.Fn13838
func Fn13838(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13839 github.com/goccy/linuxwasm2go/p6.Fn13839
func Fn13839(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13840 github.com/goccy/linuxwasm2go/p4.Fn13840
func Fn13840(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn13845 github.com/goccy/linuxwasm2go/p4.Fn13845
func Fn13845(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn13846 github.com/goccy/linuxwasm2go/p6.Fn13846
func Fn13846(m *base.Module, l0 int64) int32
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
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p6.Fn13926
func Fn13926(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13955 github.com/goccy/linuxwasm2go/p4.Fn13955
func Fn13955(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int64
//go:linkname Fn13982 github.com/goccy/linuxwasm2go/p6.Fn13982
func Fn13982(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13986 github.com/goccy/linuxwasm2go/p0.Fn13986
func Fn13986(m *base.Module, l0 int64)
//go:linkname Fn13987 github.com/goccy/linuxwasm2go/p0.Fn13987
func Fn13987(m *base.Module, l0 int64)
//go:linkname Fn13988 github.com/goccy/linuxwasm2go/p6.Fn13988
func Fn13988(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13990 github.com/goccy/linuxwasm2go/p6.Fn13990
func Fn13990(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn13992 github.com/goccy/linuxwasm2go/p0.Fn13992
func Fn13992(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13993 github.com/goccy/linuxwasm2go/p6.Fn13993
func Fn13993(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13994 github.com/goccy/linuxwasm2go/p6.Fn13994
func Fn13994(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13996 github.com/goccy/linuxwasm2go/p0.Fn13996
func Fn13996(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13997 github.com/goccy/linuxwasm2go/p5.Fn13997
func Fn13997(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn13998 github.com/goccy/linuxwasm2go/p0.Fn13998
func Fn13998(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14000 github.com/goccy/linuxwasm2go/p0.Fn14000
func Fn14000(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14003 github.com/goccy/linuxwasm2go/p6.Fn14003
func Fn14003(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14004 github.com/goccy/linuxwasm2go/p6.Fn14004
func Fn14004(m *base.Module, l0 int64)
//go:linkname Fn14006 github.com/goccy/linuxwasm2go/p6.Fn14006
func Fn14006(m *base.Module, l0 int64)
//go:linkname Fn14009 github.com/goccy/linuxwasm2go/p6.Fn14009
func Fn14009(m *base.Module, l0 int64) int64
//go:linkname Fn14010 github.com/goccy/linuxwasm2go/p6.Fn14010
func Fn14010(m *base.Module, l0 int64) int64
//go:linkname Fn14011 github.com/goccy/linuxwasm2go/p6.Fn14011
func Fn14011(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14013 github.com/goccy/linuxwasm2go/p6.Fn14013
func Fn14013(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14014 github.com/goccy/linuxwasm2go/p6.Fn14014
func Fn14014(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14015 github.com/goccy/linuxwasm2go/p6.Fn14015
func Fn14015(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14017 github.com/goccy/linuxwasm2go/p6.Fn14017
func Fn14017(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn14018 github.com/goccy/linuxwasm2go/p5.Fn14018
func Fn14018(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn14028 github.com/goccy/linuxwasm2go/p6.Fn14028
func Fn14028(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14036 github.com/goccy/linuxwasm2go/p6.Fn14036
func Fn14036(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14045 github.com/goccy/linuxwasm2go/p0.Fn14045
func Fn14045(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14046 github.com/goccy/linuxwasm2go/p0.Fn14046
func Fn14046(m *base.Module, l0 int64)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p5.Fn14048
func Fn14048(m *base.Module, l0 int64) int64
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p4.Fn14049
func Fn14049(m *base.Module, l0 int64) int64
//go:linkname Fn14050 github.com/goccy/linuxwasm2go/p0.Fn14050
func Fn14050(m *base.Module, l0 int64) int32
//go:linkname Fn14064 github.com/goccy/linuxwasm2go/p0.Fn14064
func Fn14064(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14065 github.com/goccy/linuxwasm2go/p0.Fn14065
func Fn14065(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14066 github.com/goccy/linuxwasm2go/p0.Fn14066
func Fn14066(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14067 github.com/goccy/linuxwasm2go/p0.Fn14067
func Fn14067(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14070 github.com/goccy/linuxwasm2go/p5.Fn14070
func Fn14070(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14071 github.com/goccy/linuxwasm2go/p0.Fn14071
func Fn14071(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14074 github.com/goccy/linuxwasm2go/p0.Fn14074
func Fn14074(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14076 github.com/goccy/linuxwasm2go/p4.Fn14076
func Fn14076(m *base.Module, l0 int64)
//go:linkname Fn14081 github.com/goccy/linuxwasm2go/p0.Fn14081
func Fn14081(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14086 github.com/goccy/linuxwasm2go/p0.Fn14086
func Fn14086(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14087 github.com/goccy/linuxwasm2go/p6.Fn14087
func Fn14087(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p5.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p0.Fn14091
func Fn14091(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14092 github.com/goccy/linuxwasm2go/p5.Fn14092
func Fn14092(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p6.Fn14093
func Fn14093(m *base.Module, l0 int64) int32
//go:linkname Fn14094 github.com/goccy/linuxwasm2go/p6.Fn14094
func Fn14094(m *base.Module, l0 int32)
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p0.Fn14095
func Fn14095(m *base.Module, l0 int64)
//go:linkname Fn14098 github.com/goccy/linuxwasm2go/p0.Fn14098
func Fn14098(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14100 github.com/goccy/linuxwasm2go/p5.Fn14100
func Fn14100(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn14115 github.com/goccy/linuxwasm2go/p4.Fn14115
func Fn14115(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn14116 github.com/goccy/linuxwasm2go/p5.Fn14116
func Fn14116(m *base.Module, l0 int32) int64
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p5.Fn14117
func Fn14117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p6.Fn14119
func Fn14119(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn14127 github.com/goccy/linuxwasm2go/p6.Fn14127
func Fn14127(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14129 github.com/goccy/linuxwasm2go/p6.Fn14129
func Fn14129(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14130 github.com/goccy/linuxwasm2go/p6.Fn14130
func Fn14130(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14133 github.com/goccy/linuxwasm2go/p6.Fn14133
func Fn14133(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14135 github.com/goccy/linuxwasm2go/p6.Fn14135
func Fn14135(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14136 github.com/goccy/linuxwasm2go/p4.Fn14136
func Fn14136(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p6.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14143 github.com/goccy/linuxwasm2go/p6.Fn14143
func Fn14143(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn14145 github.com/goccy/linuxwasm2go/p5.Fn14145
func Fn14145(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14147 github.com/goccy/linuxwasm2go/p6.Fn14147
func Fn14147(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14148 github.com/goccy/linuxwasm2go/p6.Fn14148
func Fn14148(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14153 github.com/goccy/linuxwasm2go/p0.Fn14153
func Fn14153(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14160 github.com/goccy/linuxwasm2go/p0.Fn14160
func Fn14160(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14162 github.com/goccy/linuxwasm2go/p0.Fn14162
func Fn14162(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn14184 github.com/goccy/linuxwasm2go/p4.Fn14184
func Fn14184(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14186 github.com/goccy/linuxwasm2go/p5.Fn14186
func Fn14186(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p0.Fn14187
func Fn14187(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14192 github.com/goccy/linuxwasm2go/p6.Fn14192
func Fn14192(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn14193 github.com/goccy/linuxwasm2go/p0.Fn14193
func Fn14193(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14195 github.com/goccy/linuxwasm2go/p6.Fn14195
func Fn14195(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14196 github.com/goccy/linuxwasm2go/p6.Fn14196
func Fn14196(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14197 github.com/goccy/linuxwasm2go/p5.Fn14197
func Fn14197(m *base.Module, l0 int64)
//go:linkname Fn14199 github.com/goccy/linuxwasm2go/p6.Fn14199
func Fn14199(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn14200 github.com/goccy/linuxwasm2go/p5.Fn14200
func Fn14200(m *base.Module, l0 int64)
//go:linkname Fn15247 github.com/goccy/linuxwasm2go/p2.Fn15247
func Fn15247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15256 github.com/goccy/linuxwasm2go/p1.Fn15256
func Fn15256(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn15258 github.com/goccy/linuxwasm2go/p1.Fn15258
func Fn15258(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64, l9 int32, l10 int64, l11 int32, l12 int64)
//go:linkname Fn15283 github.com/goccy/linuxwasm2go/p4.Fn15283
func Fn15283(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15288 github.com/goccy/linuxwasm2go/p4.Fn15288
func Fn15288(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15308 github.com/goccy/linuxwasm2go/p4.Fn15308
func Fn15308(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15317 github.com/goccy/linuxwasm2go/p6.Fn15317
func Fn15317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15355 github.com/goccy/linuxwasm2go/p4.Fn15355
func Fn15355(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15361 github.com/goccy/linuxwasm2go/p4.Fn15361
func Fn15361(m *base.Module, l0 int64)
//go:linkname Fn15362 github.com/goccy/linuxwasm2go/p2.Fn15362
func Fn15362(m *base.Module, l0 int64)
//go:linkname Fn15365 github.com/goccy/linuxwasm2go/p4.Fn15365
func Fn15365(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15384 github.com/goccy/linuxwasm2go/p2.Fn15384
func Fn15384(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn15390 github.com/goccy/linuxwasm2go/p1.Fn15390
func Fn15390(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15474 github.com/goccy/linuxwasm2go/p4.Fn15474
func Fn15474(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32)
