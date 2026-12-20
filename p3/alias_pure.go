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
//go:linkname Fn199 github.com/goccy/linuxwasm2go/p6.Fn199
func Fn199(m *base.Module) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p0.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p0.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn215 github.com/goccy/linuxwasm2go/p6.Fn215
func Fn215(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p6.Fn217
func Fn217(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p0.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p0.Fn226
func Fn226(m *base.Module, l0 int64)
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p6.Fn237
func Fn237(m *base.Module, l0 int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p6.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p0.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p0.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn267 github.com/goccy/linuxwasm2go/p0.Fn267
func Fn267(m *base.Module, l0 int32, l1 int32)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p0.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn287 github.com/goccy/linuxwasm2go/p6.Fn287
func Fn287(m *base.Module) int32
//go:linkname Fn288 github.com/goccy/linuxwasm2go/p0.Fn288
func Fn288(m *base.Module, l0 int64)
//go:linkname Fn294 github.com/goccy/linuxwasm2go/p0.Fn294
func Fn294(m *base.Module, l0 int64) int64
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p0.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p0.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn305 github.com/goccy/linuxwasm2go/p0.Fn305
func Fn305(m *base.Module, l0 int32)
//go:linkname Fn316 github.com/goccy/linuxwasm2go/p6.Fn316
func Fn316(m *base.Module, l0 int64)
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p6.Fn355
func Fn355(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p0.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn357 github.com/goccy/linuxwasm2go/p6.Fn357
func Fn357(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p0.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn360 github.com/goccy/linuxwasm2go/p0.Fn360
func Fn360(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn366 github.com/goccy/linuxwasm2go/p6.Fn366
func Fn366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p5.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn372 github.com/goccy/linuxwasm2go/p0.Fn372
func Fn372(m *base.Module, l0 int64)
//go:linkname Fn382 github.com/goccy/linuxwasm2go/p0.Fn382
func Fn382(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p0.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn386 github.com/goccy/linuxwasm2go/p0.Fn386
func Fn386(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn389 github.com/goccy/linuxwasm2go/p0.Fn389
func Fn389(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p0.Fn402
func Fn402(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p0.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn407 github.com/goccy/linuxwasm2go/p0.Fn407
func Fn407(m *base.Module, l0 int64)
//go:linkname Fn413 github.com/goccy/linuxwasm2go/p0.Fn413
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn419 github.com/goccy/linuxwasm2go/p0.Fn419
func Fn419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p0.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p0.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p0.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn499 github.com/goccy/linuxwasm2go/p0.Fn499
func Fn499(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p0.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p0.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p0.Fn505
func Fn505(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn506 github.com/goccy/linuxwasm2go/p0.Fn506
func Fn506(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn507 github.com/goccy/linuxwasm2go/p0.Fn507
func Fn507(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn512 github.com/goccy/linuxwasm2go/p4.Fn512
func Fn512(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn520 github.com/goccy/linuxwasm2go/p6.Fn520
func Fn520(m *base.Module, l0 int64) int32
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p0.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn523 github.com/goccy/linuxwasm2go/p6.Fn523
func Fn523(m *base.Module, l0 int64)
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p0.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn525 github.com/goccy/linuxwasm2go/p0.Fn525
func Fn525(m *base.Module, l0 int64)
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p0.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn527 github.com/goccy/linuxwasm2go/p6.Fn527
func Fn527(m *base.Module, l0 int64) int32
//go:linkname Fn528 github.com/goccy/linuxwasm2go/p6.Fn528
func Fn528(m *base.Module, l0 int64)
//go:linkname Fn531 github.com/goccy/linuxwasm2go/p6.Fn531
func Fn531(m *base.Module, l0 int64)
//go:linkname Fn534 github.com/goccy/linuxwasm2go/p6.Fn534
func Fn534(m *base.Module, l0 int64)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p2.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p4.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn546 github.com/goccy/linuxwasm2go/p4.Fn546
func Fn546(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn547 github.com/goccy/linuxwasm2go/p5.Fn547
func Fn547(m *base.Module, l0 int64)
//go:linkname Fn560 github.com/goccy/linuxwasm2go/p4.Fn560
func Fn560(m *base.Module, l0 int64) int64
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p6.Fn566
func Fn566(m *base.Module, l0 int64)
//go:linkname Fn570 github.com/goccy/linuxwasm2go/p4.Fn570
func Fn570(m *base.Module, l0 int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p0.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn602 github.com/goccy/linuxwasm2go/p6.Fn602
func Fn602(m *base.Module, l0 int64) int64
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p6.Fn607
func Fn607(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn614 github.com/goccy/linuxwasm2go/p6.Fn614
func Fn614(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn615 github.com/goccy/linuxwasm2go/p6.Fn615
func Fn615(m *base.Module, l0 int64) int32
//go:linkname Fn616 github.com/goccy/linuxwasm2go/p6.Fn616
func Fn616(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn617 github.com/goccy/linuxwasm2go/p4.Fn617
func Fn617(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p0.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p0.Fn627
func Fn627(m *base.Module)
//go:linkname Fn674 github.com/goccy/linuxwasm2go/p0.Fn674
func Fn674(m *base.Module, l0 int64) int64
//go:linkname Fn675 github.com/goccy/linuxwasm2go/p6.Fn675
func Fn675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn676 github.com/goccy/linuxwasm2go/p5.Fn676
func Fn676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn678 github.com/goccy/linuxwasm2go/p6.Fn678
func Fn678(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn680 github.com/goccy/linuxwasm2go/p6.Fn680
func Fn680(m *base.Module, l0 int64)
//go:linkname Fn681 github.com/goccy/linuxwasm2go/p6.Fn681
func Fn681(m *base.Module, l0 int64)
//go:linkname Fn691 github.com/goccy/linuxwasm2go/p0.Fn691
func Fn691(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn698 github.com/goccy/linuxwasm2go/p1.Fn698
func Fn698(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn702 github.com/goccy/linuxwasm2go/p6.Fn702
func Fn702(m *base.Module, l0 int64)
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p4.Fn703
func Fn703(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p5.Fn704
func Fn704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn705 github.com/goccy/linuxwasm2go/p5.Fn705
func Fn705(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p6.Fn707
func Fn707(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p6.Fn709
func Fn709(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn710 github.com/goccy/linuxwasm2go/p0.Fn710
func Fn710(m *base.Module, l0 int64)
//go:linkname Fn711 github.com/goccy/linuxwasm2go/p6.Fn711
func Fn711(m *base.Module, l0 int64)
//go:linkname Fn712 github.com/goccy/linuxwasm2go/p6.Fn712
func Fn712(m *base.Module, l0 int64)
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p6.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn718 github.com/goccy/linuxwasm2go/p5.Fn718
func Fn718(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn720 github.com/goccy/linuxwasm2go/p6.Fn720
func Fn720(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p0.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p0.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn729 github.com/goccy/linuxwasm2go/p0.Fn729
func Fn729(m *base.Module, l0 int64)
//go:linkname Fn735 github.com/goccy/linuxwasm2go/p4.Fn735
func Fn735(m *base.Module, l0 int64) int32
//go:linkname Fn759 github.com/goccy/linuxwasm2go/p6.Fn759
func Fn759(m *base.Module)
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p5.Fn760
func Fn760(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn766 github.com/goccy/linuxwasm2go/p5.Fn766
func Fn766(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p0.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn768 github.com/goccy/linuxwasm2go/p6.Fn768
func Fn768(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn769 github.com/goccy/linuxwasm2go/p0.Fn769
func Fn769(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn770 github.com/goccy/linuxwasm2go/p6.Fn770
func Fn770(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn771 github.com/goccy/linuxwasm2go/p0.Fn771
func Fn771(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn772 github.com/goccy/linuxwasm2go/p0.Fn772
func Fn772(m *base.Module, l0 int64)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p6.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn786 github.com/goccy/linuxwasm2go/p6.Fn786
func Fn786(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn788 github.com/goccy/linuxwasm2go/p0.Fn788
func Fn788(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn789 github.com/goccy/linuxwasm2go/p0.Fn789
func Fn789(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn790 github.com/goccy/linuxwasm2go/p0.Fn790
func Fn790(m *base.Module, l0 int64)
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p0.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p0.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn793 github.com/goccy/linuxwasm2go/p6.Fn793
func Fn793(m *base.Module, l0 int64)
//go:linkname Fn794 github.com/goccy/linuxwasm2go/p6.Fn794
func Fn794(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p0.Fn802
func Fn802(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn806 github.com/goccy/linuxwasm2go/p0.Fn806
func Fn806(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn807 github.com/goccy/linuxwasm2go/p0.Fn807
func Fn807(m *base.Module, l0 int64)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p0.Fn811
func Fn811(m *base.Module)
//go:linkname Fn812 github.com/goccy/linuxwasm2go/p6.Fn812
func Fn812(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p0.Fn814
func Fn814(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p0.Fn820
func Fn820(m *base.Module, l0 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p0.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p0.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn839 github.com/goccy/linuxwasm2go/p0.Fn839
func Fn839(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn849 github.com/goccy/linuxwasm2go/p4.Fn849
func Fn849(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn850 github.com/goccy/linuxwasm2go/p4.Fn850
func Fn850(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p5.Fn855
func Fn855(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn861 github.com/goccy/linuxwasm2go/p4.Fn861
func Fn861(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn885 github.com/goccy/linuxwasm2go/p2.Fn885
func Fn885(m *base.Module)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p0.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn946 github.com/goccy/linuxwasm2go/p0.Fn946
func Fn946(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p6.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1012 github.com/goccy/linuxwasm2go/p0.Fn1012
func Fn1012(m *base.Module, l0 int64)
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p0.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p0.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p6.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1017 github.com/goccy/linuxwasm2go/p0.Fn1017
func Fn1017(m *base.Module, l0 int64)
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p6.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1026 github.com/goccy/linuxwasm2go/p6.Fn1026
func Fn1026(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p6.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p6.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p4.Fn1031
func Fn1031(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1032 github.com/goccy/linuxwasm2go/p6.Fn1032
func Fn1032(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p4.Fn1033
func Fn1033(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1034 github.com/goccy/linuxwasm2go/p6.Fn1034
func Fn1034(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn1035 github.com/goccy/linuxwasm2go/p6.Fn1035
func Fn1035(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1036 github.com/goccy/linuxwasm2go/p6.Fn1036
func Fn1036(m *base.Module, l0 int64) int64
//go:linkname Fn1037 github.com/goccy/linuxwasm2go/p6.Fn1037
func Fn1037(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1039 github.com/goccy/linuxwasm2go/p6.Fn1039
func Fn1039(m *base.Module, l0 int64)
//go:linkname Fn1042 github.com/goccy/linuxwasm2go/p6.Fn1042
func Fn1042(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1043 github.com/goccy/linuxwasm2go/p6.Fn1043
func Fn1043(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p6.Fn1044
func Fn1044(m *base.Module, l0 int64)
//go:linkname Fn1045 github.com/goccy/linuxwasm2go/p6.Fn1045
func Fn1045(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p6.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1047 github.com/goccy/linuxwasm2go/p6.Fn1047
func Fn1047(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p6.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p5.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p6.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p2.Fn1073
func Fn1073(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1075 github.com/goccy/linuxwasm2go/p2.Fn1075
func Fn1075(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1079 github.com/goccy/linuxwasm2go/p0.Fn1079
func Fn1079(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p4.Fn1081
func Fn1081(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1082 github.com/goccy/linuxwasm2go/p5.Fn1082
func Fn1082(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1109 github.com/goccy/linuxwasm2go/p6.Fn1109
func Fn1109(m *base.Module, l0 int64) int32
//go:linkname Fn1110 github.com/goccy/linuxwasm2go/p6.Fn1110
func Fn1110(m *base.Module, l0 int64)
//go:linkname Fn1111 github.com/goccy/linuxwasm2go/p0.Fn1111
func Fn1111(m *base.Module, l0 int64)
//go:linkname Fn1112 github.com/goccy/linuxwasm2go/p0.Fn1112
func Fn1112(m *base.Module, l0 int64)
//go:linkname Fn1113 github.com/goccy/linuxwasm2go/p0.Fn1113
func Fn1113(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1114 github.com/goccy/linuxwasm2go/p0.Fn1114
func Fn1114(m *base.Module, l0 int64)
//go:linkname Fn1115 github.com/goccy/linuxwasm2go/p0.Fn1115
func Fn1115(m *base.Module, l0 int64)
//go:linkname Fn1116 github.com/goccy/linuxwasm2go/p6.Fn1116
func Fn1116(m *base.Module, l0 int64)
//go:linkname Fn1117 github.com/goccy/linuxwasm2go/p6.Fn1117
func Fn1117(m *base.Module, l0 int64) int32
//go:linkname Fn1119 github.com/goccy/linuxwasm2go/p6.Fn1119
func Fn1119(m *base.Module, l0 int64) int32
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p6.Fn1120
func Fn1120(m *base.Module, l0 int64) int32
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p6.Fn1123
func Fn1123(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p2.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1125 github.com/goccy/linuxwasm2go/p6.Fn1125
func Fn1125(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1129 github.com/goccy/linuxwasm2go/p6.Fn1129
func Fn1129(m *base.Module, l0 int64)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p0.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p0.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1132 github.com/goccy/linuxwasm2go/p6.Fn1132
func Fn1132(m *base.Module, l0 int64) int32
//go:linkname Fn1133 github.com/goccy/linuxwasm2go/p0.Fn1133
func Fn1133(m *base.Module, l0 int64) int32
//go:linkname Fn1134 github.com/goccy/linuxwasm2go/p6.Fn1134
func Fn1134(m *base.Module, l0 int64) int32
//go:linkname Fn1135 github.com/goccy/linuxwasm2go/p0.Fn1135
func Fn1135(m *base.Module, l0 int64)
//go:linkname Fn1136 github.com/goccy/linuxwasm2go/p0.Fn1136
func Fn1136(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1137 github.com/goccy/linuxwasm2go/p0.Fn1137
func Fn1137(m *base.Module, l0 int64) int32
//go:linkname Fn1139 github.com/goccy/linuxwasm2go/p0.Fn1139
func Fn1139(m *base.Module, l0 int64)
//go:linkname Fn1140 github.com/goccy/linuxwasm2go/p0.Fn1140
func Fn1140(m *base.Module, l0 int64)
//go:linkname Fn1141 github.com/goccy/linuxwasm2go/p0.Fn1141
func Fn1141(m *base.Module, l0 int64)
//go:linkname Fn1142 github.com/goccy/linuxwasm2go/p0.Fn1142
func Fn1142(m *base.Module, l0 int64)
//go:linkname Fn1146 github.com/goccy/linuxwasm2go/p0.Fn1146
func Fn1146(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1148 github.com/goccy/linuxwasm2go/p5.Fn1148
func Fn1148(m *base.Module, l0 int64)
//go:linkname Fn1149 github.com/goccy/linuxwasm2go/p6.Fn1149
func Fn1149(m *base.Module, l0 int64)
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p0.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p0.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1186 github.com/goccy/linuxwasm2go/p0.Fn1186
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p0.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1201 github.com/goccy/linuxwasm2go/p2.Fn1201
func Fn1201(m *base.Module, l0 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p0.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1246 github.com/goccy/linuxwasm2go/p6.Fn1246
func Fn1246(m *base.Module, l0 int64) int32
//go:linkname Fn1257 github.com/goccy/linuxwasm2go/p5.Fn1257
func Fn1257(m *base.Module, l0 int64)
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p2.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p6.Fn1289
func Fn1289(m *base.Module, l0 int64)
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p5.Fn1290
func Fn1290(m *base.Module, l0 int64)
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p6.Fn1292
func Fn1292(m *base.Module, l0 int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p0.Fn1297
func Fn1297(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1298 github.com/goccy/linuxwasm2go/p6.Fn1298
func Fn1298(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p5.Fn1300
func Fn1300(m *base.Module)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p6.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p6.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1311 github.com/goccy/linuxwasm2go/p5.Fn1311
func Fn1311(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn1316 github.com/goccy/linuxwasm2go/p6.Fn1316
func Fn1316(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p4.Fn1326
func Fn1326(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p6.Fn1340
func Fn1340(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1341 github.com/goccy/linuxwasm2go/p6.Fn1341
func Fn1341(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p6.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1344 github.com/goccy/linuxwasm2go/p6.Fn1344
func Fn1344(m *base.Module, l0 int64) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p6.Fn1349
func Fn1349(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p0.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p0.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p0.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1362 github.com/goccy/linuxwasm2go/p0.Fn1362
func Fn1362(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p0.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p5.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p5.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p0.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p6.Fn1368
func Fn1368(m *base.Module, l0 int64) int32
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p5.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
//go:linkname Fn1377 github.com/goccy/linuxwasm2go/p6.Fn1377
func Fn1377(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p0.Fn1383
func Fn1383(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p0.Fn1384
func Fn1384(m *base.Module, l0 int64)
//go:linkname Fn1385 github.com/goccy/linuxwasm2go/p0.Fn1385
func Fn1385(m *base.Module, l0 int32) int64
//go:linkname Fn1386 github.com/goccy/linuxwasm2go/p0.Fn1386
func Fn1386(m *base.Module)
//go:linkname Fn1387 github.com/goccy/linuxwasm2go/p0.Fn1387
func Fn1387(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1388 github.com/goccy/linuxwasm2go/p0.Fn1388
func Fn1388(m *base.Module, l0 int64) int32
//go:linkname Fn1390 github.com/goccy/linuxwasm2go/p0.Fn1390
func Fn1390(m *base.Module, l0 int64)
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p5.Fn1393
func Fn1393(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p0.Fn1396
func Fn1396(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p0.Fn1397
func Fn1397(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p0.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1412 github.com/goccy/linuxwasm2go/p0.Fn1412
func Fn1412(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p0.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1417 github.com/goccy/linuxwasm2go/p5.Fn1417
func Fn1417(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p0.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p0.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p0.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p5.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1427 github.com/goccy/linuxwasm2go/p5.Fn1427
func Fn1427(m *base.Module)
//go:linkname Fn1432 github.com/goccy/linuxwasm2go/p5.Fn1432
func Fn1432(m *base.Module, l0 int64)
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p6.Fn1439
func Fn1439(m *base.Module, l0 int64)
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p5.Fn1441
func Fn1441(m *base.Module) int64
//go:linkname Fn1442 github.com/goccy/linuxwasm2go/p6.Fn1442
func Fn1442(m *base.Module) int64
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p4.Fn1454
func Fn1454(m *base.Module, l0 int32)
//go:linkname Fn1496 github.com/goccy/linuxwasm2go/p5.Fn1496
func Fn1496(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p6.Fn1497
func Fn1497(m *base.Module, l0 int64) int64
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p6.Fn1500
func Fn1500(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p6.Fn1501
func Fn1501(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p0.Fn1517
func Fn1517(m *base.Module, l0 int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p5.Fn1562
func Fn1562(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p0.Fn1597
func Fn1597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p0.Fn1598
func Fn1598(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1608 github.com/goccy/linuxwasm2go/p6.Fn1608
func Fn1608(m *base.Module) int64
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p0.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1620 github.com/goccy/linuxwasm2go/p6.Fn1620
func Fn1620(m *base.Module) int32
//go:linkname Fn1627 github.com/goccy/linuxwasm2go/p6.Fn1627
func Fn1627(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn1628 github.com/goccy/linuxwasm2go/p0.Fn1628
func Fn1628(m *base.Module, l0 int64)
//go:linkname Fn1637 github.com/goccy/linuxwasm2go/p0.Fn1637
func Fn1637(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1639 github.com/goccy/linuxwasm2go/p5.Fn1639
func Fn1639(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn1640 github.com/goccy/linuxwasm2go/p0.Fn1640
func Fn1640(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn1641 github.com/goccy/linuxwasm2go/p0.Fn1641
func Fn1641(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p0.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p6.Fn1678
func Fn1678(m *base.Module)
//go:linkname Fn1679 github.com/goccy/linuxwasm2go/p6.Fn1679
func Fn1679(m *base.Module) int32
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p0.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1685 github.com/goccy/linuxwasm2go/p4.Fn1685
func Fn1685(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1686 github.com/goccy/linuxwasm2go/p4.Fn1686
func Fn1686(m *base.Module, l0 int64) int32
//go:linkname Fn1688 github.com/goccy/linuxwasm2go/p4.Fn1688
func Fn1688(m *base.Module, l0 int64) int32
//go:linkname Fn1707 github.com/goccy/linuxwasm2go/p0.Fn1707
func Fn1707(m *base.Module, l0 int64)
//go:linkname Fn1715 github.com/goccy/linuxwasm2go/p0.Fn1715
func Fn1715(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p4.Fn1724
func Fn1724(m *base.Module, l0 int64)
//go:linkname Fn1729 github.com/goccy/linuxwasm2go/p4.Fn1729
func Fn1729(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p0.Fn1801
func Fn1801(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1803 github.com/goccy/linuxwasm2go/p0.Fn1803
func Fn1803(m *base.Module, l0 int64)
//go:linkname Fn1824 github.com/goccy/linuxwasm2go/p0.Fn1824
func Fn1824(m *base.Module, l0 int64)
//go:linkname Fn1851 github.com/goccy/linuxwasm2go/p0.Fn1851
func Fn1851(m *base.Module, l0 int64)
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p0.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p5.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p5.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1861 github.com/goccy/linuxwasm2go/p5.Fn1861
func Fn1861(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1862 github.com/goccy/linuxwasm2go/p5.Fn1862
func Fn1862(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1863 github.com/goccy/linuxwasm2go/p5.Fn1863
func Fn1863(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1864 github.com/goccy/linuxwasm2go/p5.Fn1864
func Fn1864(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1880 github.com/goccy/linuxwasm2go/p6.Fn1880
func Fn1880(m *base.Module, l0 int64) int32
//go:linkname Fn1881 github.com/goccy/linuxwasm2go/p6.Fn1881
func Fn1881(m *base.Module, l0 int64) int64
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p0.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p6.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p0.Fn1925
func Fn1925(m *base.Module, l0 int64)
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p0.Fn1930
func Fn1930(m *base.Module, l0 int64)
//go:linkname Fn1969 github.com/goccy/linuxwasm2go/p0.Fn1969
func Fn1969(m *base.Module, l0 int64)
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p6.Fn1971
func Fn1971(m *base.Module, l0 int64) int32
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p6.Fn1973
func Fn1973(m *base.Module, l0 int64) int32
//go:linkname Fn1974 github.com/goccy/linuxwasm2go/p0.Fn1974
func Fn1974(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p0.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1980 github.com/goccy/linuxwasm2go/p5.Fn1980
func Fn1980(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p5.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1982 github.com/goccy/linuxwasm2go/p0.Fn1982
func Fn1982(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1984 github.com/goccy/linuxwasm2go/p0.Fn1984
func Fn1984(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p0.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p0.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p6.Fn1988
func Fn1988(m *base.Module, l0 int64)
//go:linkname Fn1989 github.com/goccy/linuxwasm2go/p6.Fn1989
func Fn1989(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1992 github.com/goccy/linuxwasm2go/p0.Fn1992
func Fn1992(m *base.Module, l0 int64)
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p0.Fn1993
func Fn1993(m *base.Module, l0 int64)
//go:linkname Fn1994 github.com/goccy/linuxwasm2go/p0.Fn1994
func Fn1994(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p0.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1997 github.com/goccy/linuxwasm2go/p0.Fn1997
func Fn1997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1998 github.com/goccy/linuxwasm2go/p6.Fn1998
func Fn1998(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2001 github.com/goccy/linuxwasm2go/p4.Fn2001
func Fn2001(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2002 github.com/goccy/linuxwasm2go/p6.Fn2002
func Fn2002(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2006 github.com/goccy/linuxwasm2go/p5.Fn2006
func Fn2006(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2012 github.com/goccy/linuxwasm2go/p4.Fn2012
func Fn2012(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p4.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2018 github.com/goccy/linuxwasm2go/p5.Fn2018
func Fn2018(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2019 github.com/goccy/linuxwasm2go/p5.Fn2019
func Fn2019(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2026 github.com/goccy/linuxwasm2go/p5.Fn2026
func Fn2026(m *base.Module, l0 int64)
//go:linkname Fn2030 github.com/goccy/linuxwasm2go/p5.Fn2030
func Fn2030(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2033 github.com/goccy/linuxwasm2go/p0.Fn2033
func Fn2033(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2034 github.com/goccy/linuxwasm2go/p0.Fn2034
func Fn2034(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2057 github.com/goccy/linuxwasm2go/p6.Fn2057
func Fn2057(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p0.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2062 github.com/goccy/linuxwasm2go/p0.Fn2062
func Fn2062(m *base.Module, l0 int64)
//go:linkname Fn2063 github.com/goccy/linuxwasm2go/p5.Fn2063
func Fn2063(m *base.Module, l0 int64) int32
//go:linkname Fn2067 github.com/goccy/linuxwasm2go/p0.Fn2067
func Fn2067(m *base.Module, l0 int64) int32
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p0.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p4.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p5.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2075 github.com/goccy/linuxwasm2go/p5.Fn2075
func Fn2075(m *base.Module, l0 int64)
//go:linkname Fn2076 github.com/goccy/linuxwasm2go/p4.Fn2076
func Fn2076(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p0.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2091 github.com/goccy/linuxwasm2go/p5.Fn2091
func Fn2091(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p4.Fn2092
func Fn2092(m *base.Module, l0 int64)
//go:linkname Fn2095 github.com/goccy/linuxwasm2go/p4.Fn2095
func Fn2095(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2097 github.com/goccy/linuxwasm2go/p4.Fn2097
func Fn2097(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p0.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p0.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p0.Fn2102
func Fn2102(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p0.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p0.Fn2106
func Fn2106(m *base.Module)
//go:linkname Fn2107 github.com/goccy/linuxwasm2go/p0.Fn2107
func Fn2107(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p0.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p0.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p0.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p0.Fn2117
func Fn2117(m *base.Module, l0 int64)
//go:linkname Fn2118 github.com/goccy/linuxwasm2go/p0.Fn2118
func Fn2118(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p0.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2122 github.com/goccy/linuxwasm2go/p6.Fn2122
func Fn2122(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p4.Fn2124
func Fn2124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p6.Fn2126
func Fn2126(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2127 github.com/goccy/linuxwasm2go/p0.Fn2127
func Fn2127(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p4.Fn2128
func Fn2128(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2132 github.com/goccy/linuxwasm2go/p0.Fn2132
func Fn2132(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2156 github.com/goccy/linuxwasm2go/p0.Fn2156
func Fn2156(m *base.Module, l0 int64)
//go:linkname Fn2163 github.com/goccy/linuxwasm2go/p0.Fn2163
func Fn2163(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn2168 github.com/goccy/linuxwasm2go/p2.Fn2168
func Fn2168(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2171 github.com/goccy/linuxwasm2go/p0.Fn2171
func Fn2171(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn2175 github.com/goccy/linuxwasm2go/p4.Fn2175
func Fn2175(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p0.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2234 github.com/goccy/linuxwasm2go/p0.Fn2234
func Fn2234(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2235 github.com/goccy/linuxwasm2go/p0.Fn2235
func Fn2235(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p0.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2246 github.com/goccy/linuxwasm2go/p6.Fn2246
func Fn2246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p6.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2261 github.com/goccy/linuxwasm2go/p6.Fn2261
func Fn2261(m *base.Module, l0 int64) int64
//go:linkname Fn2264 github.com/goccy/linuxwasm2go/p0.Fn2264
func Fn2264(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2282 github.com/goccy/linuxwasm2go/p6.Fn2282
func Fn2282(m *base.Module, l0 int32) int64
//go:linkname Fn2283 github.com/goccy/linuxwasm2go/p5.Fn2283
func Fn2283(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2285 github.com/goccy/linuxwasm2go/p6.Fn2285
func Fn2285(m *base.Module, l0 int64)
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p6.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p0.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2316 github.com/goccy/linuxwasm2go/p0.Fn2316
func Fn2316(m *base.Module, l0 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p0.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2333 github.com/goccy/linuxwasm2go/p6.Fn2333
func Fn2333(m *base.Module) int32
//go:linkname Fn2336 github.com/goccy/linuxwasm2go/p5.Fn2336
func Fn2336(m *base.Module, l0 int64) int64
//go:linkname Fn2340 github.com/goccy/linuxwasm2go/p6.Fn2340
func Fn2340(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p0.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2351 github.com/goccy/linuxwasm2go/p0.Fn2351
func Fn2351(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2365 github.com/goccy/linuxwasm2go/p5.Fn2365
func Fn2365(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2367 github.com/goccy/linuxwasm2go/p4.Fn2367
func Fn2367(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2370 github.com/goccy/linuxwasm2go/p5.Fn2370
func Fn2370(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2372 github.com/goccy/linuxwasm2go/p4.Fn2372
func Fn2372(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2373 github.com/goccy/linuxwasm2go/p6.Fn2373
func Fn2373(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2374 github.com/goccy/linuxwasm2go/p6.Fn2374
func Fn2374(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2389 github.com/goccy/linuxwasm2go/p0.Fn2389
func Fn2389(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2393 github.com/goccy/linuxwasm2go/p0.Fn2393
func Fn2393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2394 github.com/goccy/linuxwasm2go/p6.Fn2394
func Fn2394(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2398 github.com/goccy/linuxwasm2go/p0.Fn2398
func Fn2398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p6.Fn2400
func Fn2400(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p4.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2402 github.com/goccy/linuxwasm2go/p0.Fn2402
func Fn2402(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2403 github.com/goccy/linuxwasm2go/p0.Fn2403
func Fn2403(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn2404 github.com/goccy/linuxwasm2go/p0.Fn2404
func Fn2404(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2407 github.com/goccy/linuxwasm2go/p0.Fn2407
func Fn2407(m *base.Module, l0 int64) int64
//go:linkname Fn2417 github.com/goccy/linuxwasm2go/p0.Fn2417
func Fn2417(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p0.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p0.Fn2421
func Fn2421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p0.Fn2436
func Fn2436(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2437 github.com/goccy/linuxwasm2go/p6.Fn2437
func Fn2437(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p0.Fn2438
func Fn2438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2440 github.com/goccy/linuxwasm2go/p6.Fn2440
func Fn2440(m *base.Module, l0 int64)
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p0.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p0.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2457 github.com/goccy/linuxwasm2go/p0.Fn2457
func Fn2457(m *base.Module, l0 int64)
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p1.Fn2473
func Fn2473(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn2477 github.com/goccy/linuxwasm2go/p6.Fn2477
func Fn2477(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p0.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2493 github.com/goccy/linuxwasm2go/p6.Fn2493
func Fn2493(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p0.Fn2500
func Fn2500(m *base.Module, l0 int64)
//go:linkname Fn2504 github.com/goccy/linuxwasm2go/p4.Fn2504
func Fn2504(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p4.Fn2513
func Fn2513(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2516 github.com/goccy/linuxwasm2go/p5.Fn2516
func Fn2516(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2529 github.com/goccy/linuxwasm2go/p0.Fn2529
func Fn2529(m *base.Module, l0 int64)
//go:linkname Fn2540 github.com/goccy/linuxwasm2go/p0.Fn2540
func Fn2540(m *base.Module, l0 int64) int32
//go:linkname Fn2546 github.com/goccy/linuxwasm2go/p0.Fn2546
func Fn2546(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32)
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p0.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2548 github.com/goccy/linuxwasm2go/p0.Fn2548
func Fn2548(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p0.Fn2556
func Fn2556(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p0.Fn2558
func Fn2558(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p0.Fn2564
func Fn2564(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2577 github.com/goccy/linuxwasm2go/p4.Fn2577
func Fn2577(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2580 github.com/goccy/linuxwasm2go/p0.Fn2580
func Fn2580(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2597 github.com/goccy/linuxwasm2go/p0.Fn2597
func Fn2597(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2598 github.com/goccy/linuxwasm2go/p6.Fn2598
func Fn2598(m *base.Module, l0 int64) int64
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p0.Fn2599
func Fn2599(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2603 github.com/goccy/linuxwasm2go/p5.Fn2603
func Fn2603(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p0.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2612 github.com/goccy/linuxwasm2go/p5.Fn2612
func Fn2612(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p0.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2622 github.com/goccy/linuxwasm2go/p0.Fn2622
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn2625 github.com/goccy/linuxwasm2go/p0.Fn2625
func Fn2625(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p0.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2665 github.com/goccy/linuxwasm2go/p6.Fn2665
func Fn2665(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2676 github.com/goccy/linuxwasm2go/p4.Fn2676
func Fn2676(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p0.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p0.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p0.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2684 github.com/goccy/linuxwasm2go/p0.Fn2684
func Fn2684(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2685 github.com/goccy/linuxwasm2go/p0.Fn2685
func Fn2685(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p0.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2688 github.com/goccy/linuxwasm2go/p0.Fn2688
func Fn2688(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2689 github.com/goccy/linuxwasm2go/p0.Fn2689
func Fn2689(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2690 github.com/goccy/linuxwasm2go/p0.Fn2690
func Fn2690(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn2691 github.com/goccy/linuxwasm2go/p0.Fn2691
func Fn2691(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn2694 github.com/goccy/linuxwasm2go/p4.Fn2694
func Fn2694(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p0.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2696 github.com/goccy/linuxwasm2go/p0.Fn2696
func Fn2696(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p0.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2698 github.com/goccy/linuxwasm2go/p5.Fn2698
func Fn2698(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p0.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p5.Fn2704
func Fn2704(m *base.Module, l0 int64) int64
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p0.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p0.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p0.Fn2709
func Fn2709(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2710 github.com/goccy/linuxwasm2go/p0.Fn2710
func Fn2710(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2719 github.com/goccy/linuxwasm2go/p2.Fn2719
func Fn2719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn2733 github.com/goccy/linuxwasm2go/p0.Fn2733
func Fn2733(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2737 github.com/goccy/linuxwasm2go/p0.Fn2737
func Fn2737(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2739 github.com/goccy/linuxwasm2go/p0.Fn2739
func Fn2739(m *base.Module, l0 int64)
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p0.Fn2740
func Fn2740(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2783 github.com/goccy/linuxwasm2go/p1.Fn2783
func Fn2783(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p0.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2832 github.com/goccy/linuxwasm2go/p0.Fn2832
func Fn2832(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2862 github.com/goccy/linuxwasm2go/p4.Fn2862
func Fn2862(m *base.Module, l0 int64) int64
//go:linkname Fn2867 github.com/goccy/linuxwasm2go/p5.Fn2867
func Fn2867(m *base.Module, l0 int64)
//go:linkname Fn2900 github.com/goccy/linuxwasm2go/p4.Fn2900
func Fn2900(m *base.Module, l0 int64)
//go:linkname Fn2903 github.com/goccy/linuxwasm2go/p0.Fn2903
func Fn2903(m *base.Module, l0 int64) int32
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p0.Fn2905
func Fn2905(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2957 github.com/goccy/linuxwasm2go/p0.Fn2957
func Fn2957(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p0.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2961 github.com/goccy/linuxwasm2go/p6.Fn2961
func Fn2961(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p4.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2967 github.com/goccy/linuxwasm2go/p4.Fn2967
func Fn2967(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p0.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2986 github.com/goccy/linuxwasm2go/p0.Fn2986
func Fn2986(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2999 github.com/goccy/linuxwasm2go/p5.Fn2999
func Fn2999(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3000 github.com/goccy/linuxwasm2go/p4.Fn3000
func Fn3000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn3015 github.com/goccy/linuxwasm2go/p5.Fn3015
func Fn3015(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p0.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3022 github.com/goccy/linuxwasm2go/p5.Fn3022
func Fn3022(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p0.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3025 github.com/goccy/linuxwasm2go/p0.Fn3025
func Fn3025(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3026 github.com/goccy/linuxwasm2go/p5.Fn3026
func Fn3026(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p0.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3037 github.com/goccy/linuxwasm2go/p0.Fn3037
func Fn3037(m *base.Module, l0 int64)
//go:linkname Fn3040 github.com/goccy/linuxwasm2go/p6.Fn3040
func Fn3040(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p0.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3043 github.com/goccy/linuxwasm2go/p6.Fn3043
func Fn3043(m *base.Module, l0 int64) int32
//go:linkname Fn3045 github.com/goccy/linuxwasm2go/p6.Fn3045
func Fn3045(m *base.Module, l0 int64) int32
//go:linkname Fn3046 github.com/goccy/linuxwasm2go/p2.Fn3046
func Fn3046(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3053 github.com/goccy/linuxwasm2go/p4.Fn3053
func Fn3053(m *base.Module, l0 int64) int32
//go:linkname Fn3065 github.com/goccy/linuxwasm2go/p5.Fn3065
func Fn3065(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3078 github.com/goccy/linuxwasm2go/p5.Fn3078
func Fn3078(m *base.Module, l0 int64) int32
//go:linkname Fn3095 github.com/goccy/linuxwasm2go/p6.Fn3095
func Fn3095(m *base.Module, l0 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p6.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3102 github.com/goccy/linuxwasm2go/p4.Fn3102
func Fn3102(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p4.Fn3104
func Fn3104(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p6.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3112 github.com/goccy/linuxwasm2go/p6.Fn3112
func Fn3112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3117 github.com/goccy/linuxwasm2go/p6.Fn3117
func Fn3117(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3119 github.com/goccy/linuxwasm2go/p5.Fn3119
func Fn3119(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3126 github.com/goccy/linuxwasm2go/p4.Fn3126
func Fn3126(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3137 github.com/goccy/linuxwasm2go/p0.Fn3137
func Fn3137(m *base.Module, l0 int64)
//go:linkname Fn3138 github.com/goccy/linuxwasm2go/p0.Fn3138
func Fn3138(m *base.Module, l0 int64)
//go:linkname Fn3147 github.com/goccy/linuxwasm2go/p5.Fn3147
func Fn3147(m *base.Module, l0 int64)
//go:linkname Fn3148 github.com/goccy/linuxwasm2go/p5.Fn3148
func Fn3148(m *base.Module, l0 int64)
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p6.Fn3171
func Fn3171(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p0.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p0.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p0.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p6.Fn3178
func Fn3178(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p0.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3183 github.com/goccy/linuxwasm2go/p6.Fn3183
func Fn3183(m *base.Module, l0 int64) int32
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p6.Fn3185
func Fn3185(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p5.Fn3186
func Fn3186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3187 github.com/goccy/linuxwasm2go/p0.Fn3187
func Fn3187(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3188 github.com/goccy/linuxwasm2go/p0.Fn3188
func Fn3188(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3190 github.com/goccy/linuxwasm2go/p0.Fn3190
func Fn3190(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3196 github.com/goccy/linuxwasm2go/p0.Fn3196
func Fn3196(m *base.Module, l0 int64) int32
//go:linkname Fn3197 github.com/goccy/linuxwasm2go/p0.Fn3197
func Fn3197(m *base.Module, l0 int64)
//go:linkname Fn3198 github.com/goccy/linuxwasm2go/p0.Fn3198
func Fn3198(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3199 github.com/goccy/linuxwasm2go/p0.Fn3199
func Fn3199(m *base.Module, l0 int64)
//go:linkname Fn3200 github.com/goccy/linuxwasm2go/p4.Fn3200
func Fn3200(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3202 github.com/goccy/linuxwasm2go/p4.Fn3202
func Fn3202(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p0.Fn3204
func Fn3204(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3208 github.com/goccy/linuxwasm2go/p4.Fn3208
func Fn3208(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3209 github.com/goccy/linuxwasm2go/p6.Fn3209
func Fn3209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3210 github.com/goccy/linuxwasm2go/p6.Fn3210
func Fn3210(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3212 github.com/goccy/linuxwasm2go/p6.Fn3212
func Fn3212(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p6.Fn3213
func Fn3213(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p5.Fn3214
func Fn3214(m *base.Module, l0 int64) int32
//go:linkname Fn3216 github.com/goccy/linuxwasm2go/p0.Fn3216
func Fn3216(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p6.Fn3219
func Fn3219(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p6.Fn3221
func Fn3221(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p0.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3235 github.com/goccy/linuxwasm2go/p5.Fn3235
func Fn3235(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn3237 github.com/goccy/linuxwasm2go/p5.Fn3237
func Fn3237(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p5.Fn3240
func Fn3240(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p4.Fn3244
func Fn3244(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p0.Fn3246
func Fn3246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p5.Fn3271
func Fn3271(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p0.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3298 github.com/goccy/linuxwasm2go/p6.Fn3298
func Fn3298(m *base.Module, l0 int64)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p0.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p0.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p0.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3304 github.com/goccy/linuxwasm2go/p6.Fn3304
func Fn3304(m *base.Module, l0 int64)
//go:linkname Fn3307 github.com/goccy/linuxwasm2go/p0.Fn3307
func Fn3307(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3308 github.com/goccy/linuxwasm2go/p0.Fn3308
func Fn3308(m *base.Module, l0 int64) int64
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p5.Fn3320
func Fn3320(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3322 github.com/goccy/linuxwasm2go/p0.Fn3322
func Fn3322(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3332 github.com/goccy/linuxwasm2go/p0.Fn3332
func Fn3332(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3334 github.com/goccy/linuxwasm2go/p0.Fn3334
func Fn3334(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3337 github.com/goccy/linuxwasm2go/p0.Fn3337
func Fn3337(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3338 github.com/goccy/linuxwasm2go/p0.Fn3338
func Fn3338(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3341 github.com/goccy/linuxwasm2go/p4.Fn3341
func Fn3341(m *base.Module, l0 int64) int64
//go:linkname Fn3342 github.com/goccy/linuxwasm2go/p5.Fn3342
func Fn3342(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3347 github.com/goccy/linuxwasm2go/p6.Fn3347
func Fn3347(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3351 github.com/goccy/linuxwasm2go/p6.Fn3351
func Fn3351(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3353 github.com/goccy/linuxwasm2go/p2.Fn3353
func Fn3353(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3354 github.com/goccy/linuxwasm2go/p6.Fn3354
func Fn3354(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3359 github.com/goccy/linuxwasm2go/p6.Fn3359
func Fn3359(m *base.Module) int64
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p0.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3366 github.com/goccy/linuxwasm2go/p6.Fn3366
func Fn3366(m *base.Module, l0 int64)
//go:linkname Fn3369 github.com/goccy/linuxwasm2go/p6.Fn3369
func Fn3369(m *base.Module, l0 int64)
//go:linkname Fn3371 github.com/goccy/linuxwasm2go/p6.Fn3371
func Fn3371(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3375 github.com/goccy/linuxwasm2go/p6.Fn3375
func Fn3375(m *base.Module, l0 int64)
//go:linkname Fn3378 github.com/goccy/linuxwasm2go/p0.Fn3378
func Fn3378(m *base.Module, l0 int64)
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p6.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p0.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3386 github.com/goccy/linuxwasm2go/p5.Fn3386
func Fn3386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p5.Fn3389
func Fn3389(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p6.Fn3390
func Fn3390(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p0.Fn3394
func Fn3394(m *base.Module, l0 int64)
//go:linkname Fn3395 github.com/goccy/linuxwasm2go/p6.Fn3395
func Fn3395(m *base.Module, l0 int64) int64
//go:linkname Fn3397 github.com/goccy/linuxwasm2go/p6.Fn3397
func Fn3397(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3398 github.com/goccy/linuxwasm2go/p0.Fn3398
func Fn3398(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p0.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3401 github.com/goccy/linuxwasm2go/p0.Fn3401
func Fn3401(m *base.Module, l0 int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p5.Fn3404
func Fn3404(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p0.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3409 github.com/goccy/linuxwasm2go/p6.Fn3409
func Fn3409(m *base.Module, l0 int64) int32
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p0.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3416 github.com/goccy/linuxwasm2go/p6.Fn3416
func Fn3416(m *base.Module, l0 int64)
//go:linkname Fn3418 github.com/goccy/linuxwasm2go/p6.Fn3418
func Fn3418(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p6.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3422 github.com/goccy/linuxwasm2go/p0.Fn3422
func Fn3422(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3426 github.com/goccy/linuxwasm2go/p0.Fn3426
func Fn3426(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p0.Fn3428
func Fn3428(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p0.Fn3429
func Fn3429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3431 github.com/goccy/linuxwasm2go/p6.Fn3431
func Fn3431(m *base.Module, l0 int64)
//go:linkname Fn3433 github.com/goccy/linuxwasm2go/p6.Fn3433
func Fn3433(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p0.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3447 github.com/goccy/linuxwasm2go/p0.Fn3447
func Fn3447(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p4.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3453 github.com/goccy/linuxwasm2go/p6.Fn3453
func Fn3453(m *base.Module, l0 int32) int32
//go:linkname Fn3454 github.com/goccy/linuxwasm2go/p6.Fn3454
func Fn3454(m *base.Module, l0 int32)
//go:linkname Fn3455 github.com/goccy/linuxwasm2go/p6.Fn3455
func Fn3455(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3456 github.com/goccy/linuxwasm2go/p6.Fn3456
func Fn3456(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn3460 github.com/goccy/linuxwasm2go/p6.Fn3460
func Fn3460(m *base.Module, l0 int32) int64
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p0.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3463 github.com/goccy/linuxwasm2go/p6.Fn3463
func Fn3463(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3465 github.com/goccy/linuxwasm2go/p6.Fn3465
func Fn3465(m *base.Module, l0 int32) int64
//go:linkname Fn3491 github.com/goccy/linuxwasm2go/p0.Fn3491
func Fn3491(m *base.Module, l0 int64) int32
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p0.Fn3494
func Fn3494(m *base.Module, l0 int64)
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p0.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3503 github.com/goccy/linuxwasm2go/p0.Fn3503
func Fn3503(m *base.Module, l0 int64) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p0.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p6.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p0.Fn3509
func Fn3509(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3514 github.com/goccy/linuxwasm2go/p6.Fn3514
func Fn3514(m *base.Module, l0 int64) int32
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p0.Fn3516
func Fn3516(m *base.Module, l0 int64)
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p0.Fn3517
func Fn3517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p0.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3524 github.com/goccy/linuxwasm2go/p0.Fn3524
func Fn3524(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3531 github.com/goccy/linuxwasm2go/p0.Fn3531
func Fn3531(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3534 github.com/goccy/linuxwasm2go/p0.Fn3534
func Fn3534(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3545 github.com/goccy/linuxwasm2go/p0.Fn3545
func Fn3545(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3546 github.com/goccy/linuxwasm2go/p0.Fn3546
func Fn3546(m *base.Module, l0 int64)
//go:linkname Fn3584 github.com/goccy/linuxwasm2go/p5.Fn3584
func Fn3584(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3590 github.com/goccy/linuxwasm2go/p4.Fn3590
func Fn3590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3591 github.com/goccy/linuxwasm2go/p4.Fn3591
func Fn3591(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3601 github.com/goccy/linuxwasm2go/p5.Fn3601
func Fn3601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3615 github.com/goccy/linuxwasm2go/p5.Fn3615
func Fn3615(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p5.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p4.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3649 github.com/goccy/linuxwasm2go/p5.Fn3649
func Fn3649(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p4.Fn3653
func Fn3653(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3654 github.com/goccy/linuxwasm2go/p0.Fn3654
func Fn3654(m *base.Module, l0 int64)
//go:linkname Fn3673 github.com/goccy/linuxwasm2go/p4.Fn3673
func Fn3673(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3674 github.com/goccy/linuxwasm2go/p6.Fn3674
func Fn3674(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3699 github.com/goccy/linuxwasm2go/p6.Fn3699
func Fn3699(m *base.Module, l0 int64) int64
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p6.Fn3702
func Fn3702(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p4.Fn3705
func Fn3705(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3716 github.com/goccy/linuxwasm2go/p6.Fn3716
func Fn3716(m *base.Module, l0 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p0.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3724 github.com/goccy/linuxwasm2go/p5.Fn3724
func Fn3724(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3725 github.com/goccy/linuxwasm2go/p6.Fn3725
func Fn3725(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3726 github.com/goccy/linuxwasm2go/p6.Fn3726
func Fn3726(m *base.Module, l0 int64)
//go:linkname Fn3729 github.com/goccy/linuxwasm2go/p0.Fn3729
func Fn3729(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3730 github.com/goccy/linuxwasm2go/p5.Fn3730
func Fn3730(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p0.Fn3733
func Fn3733(m *base.Module, l0 int64) int32
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p0.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3735 github.com/goccy/linuxwasm2go/p0.Fn3735
func Fn3735(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3737 github.com/goccy/linuxwasm2go/p0.Fn3737
func Fn3737(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p0.Fn3738
func Fn3738(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3740 github.com/goccy/linuxwasm2go/p5.Fn3740
func Fn3740(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3746 github.com/goccy/linuxwasm2go/p4.Fn3746
func Fn3746(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p5.Fn3752
func Fn3752(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3753 github.com/goccy/linuxwasm2go/p5.Fn3753
func Fn3753(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3757 github.com/goccy/linuxwasm2go/p4.Fn3757
func Fn3757(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3771 github.com/goccy/linuxwasm2go/p5.Fn3771
func Fn3771(m *base.Module, l0 int64) int32
//go:linkname Fn3779 github.com/goccy/linuxwasm2go/p6.Fn3779
func Fn3779(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p6.Fn3780
func Fn3780(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p5.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3799 github.com/goccy/linuxwasm2go/p6.Fn3799
func Fn3799(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p6.Fn3806
func Fn3806(m *base.Module, l0 int64) int32
//go:linkname Fn3807 github.com/goccy/linuxwasm2go/p6.Fn3807
func Fn3807(m *base.Module, l0 int64) int32
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p4.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3824 github.com/goccy/linuxwasm2go/p5.Fn3824
func Fn3824(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p4.Fn3830
func Fn3830(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p4.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3833 github.com/goccy/linuxwasm2go/p6.Fn3833
func Fn3833(m *base.Module, l0 int64)
//go:linkname Fn3834 github.com/goccy/linuxwasm2go/p6.Fn3834
func Fn3834(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3835 github.com/goccy/linuxwasm2go/p6.Fn3835
func Fn3835(m *base.Module, l0 int64)
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p5.Fn3837
func Fn3837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p6.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3863 github.com/goccy/linuxwasm2go/p6.Fn3863
func Fn3863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3864 github.com/goccy/linuxwasm2go/p6.Fn3864
func Fn3864(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3865 github.com/goccy/linuxwasm2go/p6.Fn3865
func Fn3865(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3868 github.com/goccy/linuxwasm2go/p4.Fn3868
func Fn3868(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p0.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3877 github.com/goccy/linuxwasm2go/p6.Fn3877
func Fn3877(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3899 github.com/goccy/linuxwasm2go/p6.Fn3899
func Fn3899(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3900 github.com/goccy/linuxwasm2go/p4.Fn3900
func Fn3900(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p4.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p6.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p6.Fn3926
func Fn3926(m *base.Module, l0 int64)
//go:linkname Fn3928 github.com/goccy/linuxwasm2go/p6.Fn3928
func Fn3928(m *base.Module, l0 int64)
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p4.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3937 github.com/goccy/linuxwasm2go/p6.Fn3937
func Fn3937(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3939 github.com/goccy/linuxwasm2go/p6.Fn3939
func Fn3939(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3940 github.com/goccy/linuxwasm2go/p6.Fn3940
func Fn3940(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p6.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p4.Fn3944
func Fn3944(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p6.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3947 github.com/goccy/linuxwasm2go/p6.Fn3947
func Fn3947(m *base.Module, l0 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p6.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p4.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p5.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3958 github.com/goccy/linuxwasm2go/p6.Fn3958
func Fn3958(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3961 github.com/goccy/linuxwasm2go/p2.Fn3961
func Fn3961(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3965 github.com/goccy/linuxwasm2go/p4.Fn3965
func Fn3965(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3972 github.com/goccy/linuxwasm2go/p5.Fn3972
func Fn3972(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3973 github.com/goccy/linuxwasm2go/p6.Fn3973
func Fn3973(m *base.Module, l0 int64) int32
//go:linkname Fn3974 github.com/goccy/linuxwasm2go/p0.Fn3974
func Fn3974(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3975 github.com/goccy/linuxwasm2go/p6.Fn3975
func Fn3975(m *base.Module, l0 int64) int32
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p0.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p0.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p5.Fn4014
func Fn4014(m *base.Module, l0 int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p0.Fn4020
func Fn4020(m *base.Module, l0 int64)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p0.Fn4021
func Fn4021(m *base.Module, l0 int64)
//go:linkname Fn4023 github.com/goccy/linuxwasm2go/p0.Fn4023
func Fn4023(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4028 github.com/goccy/linuxwasm2go/p0.Fn4028
func Fn4028(m *base.Module, l0 int64)
//go:linkname Fn4098 github.com/goccy/linuxwasm2go/p6.Fn4098
func Fn4098(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4122 github.com/goccy/linuxwasm2go/p6.Fn4122
func Fn4122(m *base.Module, l0 int64)
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p0.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p6.Fn4166
func Fn4166(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p5.Fn4171
func Fn4171(m *base.Module, l0 int64) int64
//go:linkname Fn4172 github.com/goccy/linuxwasm2go/p5.Fn4172
func Fn4172(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p5.Fn4173
func Fn4173(m *base.Module, l0 int64)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p5.Fn4177
func Fn4177(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p2.Fn4178
func Fn4178(m *base.Module, l0 int64) int32
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p0.Fn4182
func Fn4182(m *base.Module, l0 int64)
//go:linkname Fn4183 github.com/goccy/linuxwasm2go/p0.Fn4183
func Fn4183(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4188 github.com/goccy/linuxwasm2go/p5.Fn4188
func Fn4188(m *base.Module, l0 int64)
//go:linkname Fn4190 github.com/goccy/linuxwasm2go/p0.Fn4190
func Fn4190(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p0.Fn4191
func Fn4191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4192 github.com/goccy/linuxwasm2go/p0.Fn4192
func Fn4192(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4270 github.com/goccy/linuxwasm2go/p4.Fn4270
func Fn4270(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4275 github.com/goccy/linuxwasm2go/p5.Fn4275
func Fn4275(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4301 github.com/goccy/linuxwasm2go/p4.Fn4301
func Fn4301(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4303 github.com/goccy/linuxwasm2go/p5.Fn4303
func Fn4303(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4309 github.com/goccy/linuxwasm2go/p6.Fn4309
func Fn4309(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4310 github.com/goccy/linuxwasm2go/p4.Fn4310
func Fn4310(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn4318 github.com/goccy/linuxwasm2go/p2.Fn4318
func Fn4318(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4319 github.com/goccy/linuxwasm2go/p4.Fn4319
func Fn4319(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p2.Fn4328
func Fn4328(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4380 github.com/goccy/linuxwasm2go/p0.Fn4380
func Fn4380(m *base.Module, l0 int64)
//go:linkname Fn4385 github.com/goccy/linuxwasm2go/p5.Fn4385
func Fn4385(m *base.Module, l0 int64)
//go:linkname Fn4423 github.com/goccy/linuxwasm2go/p6.Fn4423
func Fn4423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4502 github.com/goccy/linuxwasm2go/p6.Fn4502
func Fn4502(m *base.Module, l0 int64) int32
//go:linkname Fn4506 github.com/goccy/linuxwasm2go/p6.Fn4506
func Fn4506(m *base.Module, l0 int64)
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p4.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p4.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4511 github.com/goccy/linuxwasm2go/p5.Fn4511
func Fn4511(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4514 github.com/goccy/linuxwasm2go/p6.Fn4514
func Fn4514(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4519 github.com/goccy/linuxwasm2go/p5.Fn4519
func Fn4519(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4520 github.com/goccy/linuxwasm2go/p4.Fn4520
func Fn4520(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4600 github.com/goccy/linuxwasm2go/p6.Fn4600
func Fn4600(m *base.Module, l0 int64)
//go:linkname Fn4601 github.com/goccy/linuxwasm2go/p4.Fn4601
func Fn4601(m *base.Module, l0 int64)
//go:linkname Fn4602 github.com/goccy/linuxwasm2go/p6.Fn4602
func Fn4602(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4603 github.com/goccy/linuxwasm2go/p4.Fn4603
func Fn4603(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4604 github.com/goccy/linuxwasm2go/p4.Fn4604
func Fn4604(m *base.Module, l0 int64)
//go:linkname Fn4607 github.com/goccy/linuxwasm2go/p6.Fn4607
func Fn4607(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4608 github.com/goccy/linuxwasm2go/p6.Fn4608
func Fn4608(m *base.Module, l0 int64)
//go:linkname Fn4651 github.com/goccy/linuxwasm2go/p4.Fn4651
func Fn4651(m *base.Module, l0 int64) int32
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p6.Fn4672
func Fn4672(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p0.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p0.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p6.Fn4681
func Fn4681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4682 github.com/goccy/linuxwasm2go/p4.Fn4682
func Fn4682(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p5.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4685 github.com/goccy/linuxwasm2go/p5.Fn4685
func Fn4685(m *base.Module, l0 int64)
//go:linkname Fn4686 github.com/goccy/linuxwasm2go/p6.Fn4686
func Fn4686(m *base.Module, l0 int64)
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p6.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4688 github.com/goccy/linuxwasm2go/p5.Fn4688
func Fn4688(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p4.Fn4691
func Fn4691(m *base.Module, l0 int64)
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p6.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p6.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4703 github.com/goccy/linuxwasm2go/p4.Fn4703
func Fn4703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p0.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4719 github.com/goccy/linuxwasm2go/p6.Fn4719
func Fn4719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p6.Fn4730
func Fn4730(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p6.Fn4731
func Fn4731(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p6.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p6.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4754 github.com/goccy/linuxwasm2go/p5.Fn4754
func Fn4754(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4755 github.com/goccy/linuxwasm2go/p6.Fn4755
func Fn4755(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4756 github.com/goccy/linuxwasm2go/p6.Fn4756
func Fn4756(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p6.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4763 github.com/goccy/linuxwasm2go/p6.Fn4763
func Fn4763(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4764 github.com/goccy/linuxwasm2go/p6.Fn4764
func Fn4764(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4780 github.com/goccy/linuxwasm2go/p4.Fn4780
func Fn4780(m *base.Module, l0 int64)
//go:linkname Fn4787 github.com/goccy/linuxwasm2go/p4.Fn4787
func Fn4787(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4802 github.com/goccy/linuxwasm2go/p6.Fn4802
func Fn4802(m *base.Module, l0 int64)
//go:linkname Fn4805 github.com/goccy/linuxwasm2go/p5.Fn4805
func Fn4805(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4806 github.com/goccy/linuxwasm2go/p5.Fn4806
func Fn4806(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4809 github.com/goccy/linuxwasm2go/p4.Fn4809
func Fn4809(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4810 github.com/goccy/linuxwasm2go/p4.Fn4810
func Fn4810(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4811 github.com/goccy/linuxwasm2go/p5.Fn4811
func Fn4811(m *base.Module, l0 int64)
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p6.Fn4812
func Fn4812(m *base.Module, l0 int64)
//go:linkname Fn4817 github.com/goccy/linuxwasm2go/p5.Fn4817
func Fn4817(m *base.Module, l0 int64) int64
//go:linkname Fn4822 github.com/goccy/linuxwasm2go/p5.Fn4822
func Fn4822(m *base.Module, l0 int64)
//go:linkname Fn4825 github.com/goccy/linuxwasm2go/p6.Fn4825
func Fn4825(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4828 github.com/goccy/linuxwasm2go/p5.Fn4828
func Fn4828(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4834 github.com/goccy/linuxwasm2go/p5.Fn4834
func Fn4834(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4843 github.com/goccy/linuxwasm2go/p4.Fn4843
func Fn4843(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4844 github.com/goccy/linuxwasm2go/p5.Fn4844
func Fn4844(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4845 github.com/goccy/linuxwasm2go/p5.Fn4845
func Fn4845(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4846 github.com/goccy/linuxwasm2go/p6.Fn4846
func Fn4846(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p2.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4849 github.com/goccy/linuxwasm2go/p6.Fn4849
func Fn4849(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4866 github.com/goccy/linuxwasm2go/p4.Fn4866
func Fn4866(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn4872 github.com/goccy/linuxwasm2go/p5.Fn4872
func Fn4872(m *base.Module, l0 int64) int32
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p5.Fn4873
func Fn4873(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p6.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4875 github.com/goccy/linuxwasm2go/p5.Fn4875
func Fn4875(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4876 github.com/goccy/linuxwasm2go/p6.Fn4876
func Fn4876(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4877 github.com/goccy/linuxwasm2go/p5.Fn4877
func Fn4877(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn4878 github.com/goccy/linuxwasm2go/p6.Fn4878
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p4.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p4.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p4.Fn4896
func Fn4896(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4897 github.com/goccy/linuxwasm2go/p6.Fn4897
func Fn4897(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p2.Fn4922
func Fn4922(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4926 github.com/goccy/linuxwasm2go/p4.Fn4926
func Fn4926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn4955 github.com/goccy/linuxwasm2go/p2.Fn4955
func Fn4955(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn4966 github.com/goccy/linuxwasm2go/p6.Fn4966
func Fn4966(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4972 github.com/goccy/linuxwasm2go/p5.Fn4972
func Fn4972(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4974 github.com/goccy/linuxwasm2go/p4.Fn4974
func Fn4974(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4975 github.com/goccy/linuxwasm2go/p4.Fn4975
func Fn4975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn4979 github.com/goccy/linuxwasm2go/p4.Fn4979
func Fn4979(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4980 github.com/goccy/linuxwasm2go/p4.Fn4980
func Fn4980(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4981 github.com/goccy/linuxwasm2go/p4.Fn4981
func Fn4981(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p0.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4991 github.com/goccy/linuxwasm2go/p2.Fn4991
func Fn4991(m *base.Module, l0 int64) int32
//go:linkname Fn4994 github.com/goccy/linuxwasm2go/p5.Fn4994
func Fn4994(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p0.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4999 github.com/goccy/linuxwasm2go/p5.Fn4999
func Fn4999(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p0.Fn5001
func Fn5001(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5013 github.com/goccy/linuxwasm2go/p4.Fn5013
func Fn5013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5027 github.com/goccy/linuxwasm2go/p6.Fn5027
func Fn5027(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5029 github.com/goccy/linuxwasm2go/p6.Fn5029
func Fn5029(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p2.Fn5035
func Fn5035(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5043 github.com/goccy/linuxwasm2go/p6.Fn5043
func Fn5043(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5076 github.com/goccy/linuxwasm2go/p4.Fn5076
func Fn5076(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5091 github.com/goccy/linuxwasm2go/p2.Fn5091
func Fn5091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5095 github.com/goccy/linuxwasm2go/p4.Fn5095
func Fn5095(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5103 github.com/goccy/linuxwasm2go/p5.Fn5103
func Fn5103(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5104 github.com/goccy/linuxwasm2go/p5.Fn5104
func Fn5104(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5106 github.com/goccy/linuxwasm2go/p5.Fn5106
func Fn5106(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64)
//go:linkname Fn5137 github.com/goccy/linuxwasm2go/p4.Fn5137
func Fn5137(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5180 github.com/goccy/linuxwasm2go/p4.Fn5180
func Fn5180(m *base.Module, l0 int64)
//go:linkname Fn5190 github.com/goccy/linuxwasm2go/p6.Fn5190
func Fn5190(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5191 github.com/goccy/linuxwasm2go/p6.Fn5191
func Fn5191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5192 github.com/goccy/linuxwasm2go/p6.Fn5192
func Fn5192(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5194 github.com/goccy/linuxwasm2go/p6.Fn5194
func Fn5194(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p5.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p4.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5211 github.com/goccy/linuxwasm2go/p6.Fn5211
func Fn5211(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p5.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p5.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5216 github.com/goccy/linuxwasm2go/p6.Fn5216
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5217 github.com/goccy/linuxwasm2go/p6.Fn5217
func Fn5217(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5218 github.com/goccy/linuxwasm2go/p4.Fn5218
func Fn5218(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int64)
//go:linkname Fn5219 github.com/goccy/linuxwasm2go/p5.Fn5219
func Fn5219(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn5225 github.com/goccy/linuxwasm2go/p5.Fn5225
func Fn5225(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5235 github.com/goccy/linuxwasm2go/p4.Fn5235
func Fn5235(m *base.Module, l0 int64)
//go:linkname Fn5282 github.com/goccy/linuxwasm2go/p4.Fn5282
func Fn5282(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5292 github.com/goccy/linuxwasm2go/p4.Fn5292
func Fn5292(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5316 github.com/goccy/linuxwasm2go/p5.Fn5316
func Fn5316(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5320 github.com/goccy/linuxwasm2go/p5.Fn5320
func Fn5320(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5332 github.com/goccy/linuxwasm2go/p4.Fn5332
func Fn5332(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5350 github.com/goccy/linuxwasm2go/p6.Fn5350
func Fn5350(m *base.Module, l0 int64)
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p5.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p2.Fn5352
func Fn5352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p4.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5355 github.com/goccy/linuxwasm2go/p4.Fn5355
func Fn5355(m *base.Module, l0 int64)
//go:linkname Fn5356 github.com/goccy/linuxwasm2go/p6.Fn5356
func Fn5356(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5357 github.com/goccy/linuxwasm2go/p6.Fn5357
func Fn5357(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5361 github.com/goccy/linuxwasm2go/p4.Fn5361
func Fn5361(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5362 github.com/goccy/linuxwasm2go/p5.Fn5362
func Fn5362(m *base.Module, l0 int64)
//go:linkname Fn5369 github.com/goccy/linuxwasm2go/p6.Fn5369
func Fn5369(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5372 github.com/goccy/linuxwasm2go/p1.Fn5372
func Fn5372(m *base.Module, l0 int64)
//go:linkname Fn5375 github.com/goccy/linuxwasm2go/p2.Fn5375
func Fn5375(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p4.Fn5380
func Fn5380(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5384 github.com/goccy/linuxwasm2go/p5.Fn5384
func Fn5384(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5385 github.com/goccy/linuxwasm2go/p6.Fn5385
func Fn5385(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p6.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5387 github.com/goccy/linuxwasm2go/p5.Fn5387
func Fn5387(m *base.Module, l0 int64) int32
//go:linkname Fn5389 github.com/goccy/linuxwasm2go/p6.Fn5389
func Fn5389(m *base.Module, l0 int64) int32
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p4.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p4.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5401 github.com/goccy/linuxwasm2go/p6.Fn5401
func Fn5401(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5402 github.com/goccy/linuxwasm2go/p5.Fn5402
func Fn5402(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn5416 github.com/goccy/linuxwasm2go/p5.Fn5416
func Fn5416(m *base.Module, l0 int64) int64
//go:linkname Fn5417 github.com/goccy/linuxwasm2go/p6.Fn5417
func Fn5417(m *base.Module, l0 int64) int64
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p4.Fn5418
func Fn5418(m *base.Module, l0 int64)
//go:linkname Fn5419 github.com/goccy/linuxwasm2go/p6.Fn5419
func Fn5419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5509 github.com/goccy/linuxwasm2go/p4.Fn5509
func Fn5509(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5512 github.com/goccy/linuxwasm2go/p4.Fn5512
func Fn5512(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5513 github.com/goccy/linuxwasm2go/p4.Fn5513
func Fn5513(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn5514 github.com/goccy/linuxwasm2go/p4.Fn5514
func Fn5514(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5515 github.com/goccy/linuxwasm2go/p5.Fn5515
func Fn5515(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5526 github.com/goccy/linuxwasm2go/p5.Fn5526
func Fn5526(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5529 github.com/goccy/linuxwasm2go/p2.Fn5529
func Fn5529(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5530 github.com/goccy/linuxwasm2go/p4.Fn5530
func Fn5530(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5535 github.com/goccy/linuxwasm2go/p5.Fn5535
func Fn5535(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5557 github.com/goccy/linuxwasm2go/p5.Fn5557
func Fn5557(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5558 github.com/goccy/linuxwasm2go/p4.Fn5558
func Fn5558(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5566 github.com/goccy/linuxwasm2go/p4.Fn5566
func Fn5566(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p6.Fn5594
func Fn5594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5597 github.com/goccy/linuxwasm2go/p5.Fn5597
func Fn5597(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn5598 github.com/goccy/linuxwasm2go/p5.Fn5598
func Fn5598(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5682 github.com/goccy/linuxwasm2go/p4.Fn5682
func Fn5682(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5704 github.com/goccy/linuxwasm2go/p6.Fn5704
func Fn5704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5705 github.com/goccy/linuxwasm2go/p4.Fn5705
func Fn5705(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5707 github.com/goccy/linuxwasm2go/p4.Fn5707
func Fn5707(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5709 github.com/goccy/linuxwasm2go/p4.Fn5709
func Fn5709(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5717 github.com/goccy/linuxwasm2go/p4.Fn5717
func Fn5717(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5718 github.com/goccy/linuxwasm2go/p6.Fn5718
func Fn5718(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn5722 github.com/goccy/linuxwasm2go/p6.Fn5722
func Fn5722(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn5724 github.com/goccy/linuxwasm2go/p6.Fn5724
func Fn5724(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5725 github.com/goccy/linuxwasm2go/p6.Fn5725
func Fn5725(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5728 github.com/goccy/linuxwasm2go/p4.Fn5728
func Fn5728(m *base.Module, l0 int64) int32
//go:linkname Fn5732 github.com/goccy/linuxwasm2go/p4.Fn5732
func Fn5732(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5747 github.com/goccy/linuxwasm2go/p6.Fn5747
func Fn5747(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5748 github.com/goccy/linuxwasm2go/p4.Fn5748
func Fn5748(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5752 github.com/goccy/linuxwasm2go/p4.Fn5752
func Fn5752(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5760 github.com/goccy/linuxwasm2go/p4.Fn5760
func Fn5760(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5761 github.com/goccy/linuxwasm2go/p2.Fn5761
func Fn5761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5792 github.com/goccy/linuxwasm2go/p4.Fn5792
func Fn5792(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5794 github.com/goccy/linuxwasm2go/p4.Fn5794
func Fn5794(m *base.Module, l0 int64) int32
//go:linkname Fn5801 github.com/goccy/linuxwasm2go/p5.Fn5801
func Fn5801(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5803 github.com/goccy/linuxwasm2go/p5.Fn5803
func Fn5803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5804 github.com/goccy/linuxwasm2go/p4.Fn5804
func Fn5804(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn5850 github.com/goccy/linuxwasm2go/p6.Fn5850
func Fn5850(m *base.Module, l0 int64)
//go:linkname Fn5852 github.com/goccy/linuxwasm2go/p4.Fn5852
func Fn5852(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5857 github.com/goccy/linuxwasm2go/p5.Fn5857
func Fn5857(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5882 github.com/goccy/linuxwasm2go/p4.Fn5882
func Fn5882(m *base.Module, l0 int64)
//go:linkname Fn5884 github.com/goccy/linuxwasm2go/p6.Fn5884
func Fn5884(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5886 github.com/goccy/linuxwasm2go/p4.Fn5886
func Fn5886(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn5911 github.com/goccy/linuxwasm2go/p5.Fn5911
func Fn5911(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5912 github.com/goccy/linuxwasm2go/p6.Fn5912
func Fn5912(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5928 github.com/goccy/linuxwasm2go/p5.Fn5928
func Fn5928(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5933 github.com/goccy/linuxwasm2go/p2.Fn5933
func Fn5933(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5953 github.com/goccy/linuxwasm2go/p4.Fn5953
func Fn5953(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5965 github.com/goccy/linuxwasm2go/p5.Fn5965
func Fn5965(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p5.Fn5966
func Fn5966(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5972 github.com/goccy/linuxwasm2go/p2.Fn5972
func Fn5972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5974 github.com/goccy/linuxwasm2go/p4.Fn5974
func Fn5974(m *base.Module, l0 int64)
//go:linkname Fn5976 github.com/goccy/linuxwasm2go/p5.Fn5976
func Fn5976(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn6013 github.com/goccy/linuxwasm2go/p6.Fn6013
func Fn6013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn6014 github.com/goccy/linuxwasm2go/p5.Fn6014
func Fn6014(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn6015 github.com/goccy/linuxwasm2go/p4.Fn6015
func Fn6015(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn6022 github.com/goccy/linuxwasm2go/p6.Fn6022
func Fn6022(m *base.Module, l0 int64)
//go:linkname Fn6025 github.com/goccy/linuxwasm2go/p2.Fn6025
func Fn6025(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6054 github.com/goccy/linuxwasm2go/p6.Fn6054
func Fn6054(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn6111 github.com/goccy/linuxwasm2go/p6.Fn6111
func Fn6111(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn6114 github.com/goccy/linuxwasm2go/p6.Fn6114
func Fn6114(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p5.Fn6115
func Fn6115(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6119 github.com/goccy/linuxwasm2go/p4.Fn6119
func Fn6119(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p6.Fn6130
func Fn6130(m *base.Module, l0 int64) int64
//go:linkname Fn6134 github.com/goccy/linuxwasm2go/p6.Fn6134
func Fn6134(m *base.Module, l0 int32) int64
//go:linkname Fn6135 github.com/goccy/linuxwasm2go/p6.Fn6135
func Fn6135(m *base.Module, l0 int64)
//go:linkname Fn6137 github.com/goccy/linuxwasm2go/p6.Fn6137
func Fn6137(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6138 github.com/goccy/linuxwasm2go/p6.Fn6138
func Fn6138(m *base.Module, l0 int64) int32
//go:linkname Fn6140 github.com/goccy/linuxwasm2go/p6.Fn6140
func Fn6140(m *base.Module, l0 int64) int64
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p6.Fn6152
func Fn6152(m *base.Module, l0 int64) int64
//go:linkname Fn6153 github.com/goccy/linuxwasm2go/p6.Fn6153
func Fn6153(m *base.Module, l0 int64) int64
//go:linkname Fn6154 github.com/goccy/linuxwasm2go/p6.Fn6154
func Fn6154(m *base.Module, l0 int64) int64
//go:linkname Fn6159 github.com/goccy/linuxwasm2go/p6.Fn6159
func Fn6159(m *base.Module, l0 int64) int32
//go:linkname Fn6161 github.com/goccy/linuxwasm2go/p6.Fn6161
func Fn6161(m *base.Module, l0 int64)
//go:linkname Fn6164 github.com/goccy/linuxwasm2go/p6.Fn6164
func Fn6164(m *base.Module, l0 int64)
//go:linkname Fn6169 github.com/goccy/linuxwasm2go/p5.Fn6169
func Fn6169(m *base.Module, l0 int64)
//go:linkname Fn6172 github.com/goccy/linuxwasm2go/p6.Fn6172
func Fn6172(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6177 github.com/goccy/linuxwasm2go/p6.Fn6177
func Fn6177(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn6184 github.com/goccy/linuxwasm2go/p4.Fn6184
func Fn6184(m *base.Module, l0 int64)
//go:linkname Fn6200 github.com/goccy/linuxwasm2go/p6.Fn6200
func Fn6200(m *base.Module, l0 int64) int32
//go:linkname Fn6236 github.com/goccy/linuxwasm2go/p4.Fn6236
func Fn6236(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6238 github.com/goccy/linuxwasm2go/p4.Fn6238
func Fn6238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn6242 github.com/goccy/linuxwasm2go/p4.Fn6242
func Fn6242(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6251 github.com/goccy/linuxwasm2go/p4.Fn6251
func Fn6251(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6269 github.com/goccy/linuxwasm2go/p4.Fn6269
func Fn6269(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6278 github.com/goccy/linuxwasm2go/p4.Fn6278
func Fn6278(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6281 github.com/goccy/linuxwasm2go/p5.Fn6281
func Fn6281(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6283 github.com/goccy/linuxwasm2go/p1.Fn6283
func Fn6283(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6286 github.com/goccy/linuxwasm2go/p6.Fn6286
func Fn6286(m *base.Module, l0 int64) int32
//go:linkname Fn6322 github.com/goccy/linuxwasm2go/p5.Fn6322
func Fn6322(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6324 github.com/goccy/linuxwasm2go/p5.Fn6324
func Fn6324(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6327 github.com/goccy/linuxwasm2go/p5.Fn6327
func Fn6327(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6328 github.com/goccy/linuxwasm2go/p5.Fn6328
func Fn6328(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn6347 github.com/goccy/linuxwasm2go/p5.Fn6347
func Fn6347(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6350 github.com/goccy/linuxwasm2go/p4.Fn6350
func Fn6350(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6394 github.com/goccy/linuxwasm2go/p6.Fn6394
func Fn6394(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6434 github.com/goccy/linuxwasm2go/p5.Fn6434
func Fn6434(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6435 github.com/goccy/linuxwasm2go/p6.Fn6435
func Fn6435(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6438 github.com/goccy/linuxwasm2go/p4.Fn6438
func Fn6438(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6455 github.com/goccy/linuxwasm2go/p4.Fn6455
func Fn6455(m *base.Module, l0 int64) int32
//go:linkname Fn6458 github.com/goccy/linuxwasm2go/p4.Fn6458
func Fn6458(m *base.Module, l0 int64) int32
//go:linkname Fn6464 github.com/goccy/linuxwasm2go/p4.Fn6464
func Fn6464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn6468 github.com/goccy/linuxwasm2go/p6.Fn6468
func Fn6468(m *base.Module)
//go:linkname Fn6505 github.com/goccy/linuxwasm2go/p4.Fn6505
func Fn6505(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6513 github.com/goccy/linuxwasm2go/p4.Fn6513
func Fn6513(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6514 github.com/goccy/linuxwasm2go/p0.Fn6514
func Fn6514(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6515 github.com/goccy/linuxwasm2go/p0.Fn6515
func Fn6515(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6517 github.com/goccy/linuxwasm2go/p0.Fn6517
func Fn6517(m *base.Module, l0 int64) int32
//go:linkname Fn6518 github.com/goccy/linuxwasm2go/p0.Fn6518
func Fn6518(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p5.Fn6519
func Fn6519(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6534 github.com/goccy/linuxwasm2go/p5.Fn6534
func Fn6534(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6535 github.com/goccy/linuxwasm2go/p6.Fn6535
func Fn6535(m *base.Module, l0 int64)
//go:linkname Fn6563 github.com/goccy/linuxwasm2go/p0.Fn6563
func Fn6563(m *base.Module, l0 int64)
//go:linkname Fn6566 github.com/goccy/linuxwasm2go/p0.Fn6566
func Fn6566(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6613 github.com/goccy/linuxwasm2go/p6.Fn6613
func Fn6613(m *base.Module, l0 int64)
//go:linkname Fn6628 github.com/goccy/linuxwasm2go/p0.Fn6628
func Fn6628(m *base.Module, l0 int64)
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p6.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p0.Fn6666
func Fn6666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6669 github.com/goccy/linuxwasm2go/p6.Fn6669
func Fn6669(m *base.Module, l0 int64) int32
//go:linkname Fn6670 github.com/goccy/linuxwasm2go/p6.Fn6670
func Fn6670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6671 github.com/goccy/linuxwasm2go/p6.Fn6671
func Fn6671(m *base.Module, l0 int64) int32
//go:linkname Fn6675 github.com/goccy/linuxwasm2go/p5.Fn6675
func Fn6675(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6676 github.com/goccy/linuxwasm2go/p6.Fn6676
func Fn6676(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6677 github.com/goccy/linuxwasm2go/p6.Fn6677
func Fn6677(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6679 github.com/goccy/linuxwasm2go/p6.Fn6679
func Fn6679(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p6.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6694 github.com/goccy/linuxwasm2go/p6.Fn6694
func Fn6694(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6695 github.com/goccy/linuxwasm2go/p6.Fn6695
func Fn6695(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6697 github.com/goccy/linuxwasm2go/p6.Fn6697
func Fn6697(m *base.Module, l0 int64) int32
//go:linkname Fn6700 github.com/goccy/linuxwasm2go/p6.Fn6700
func Fn6700(m *base.Module, l0 int64) int32
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p0.Fn6704
func Fn6704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6708 github.com/goccy/linuxwasm2go/p6.Fn6708
func Fn6708(m *base.Module, l0 int64) int32
//go:linkname Fn6711 github.com/goccy/linuxwasm2go/p6.Fn6711
func Fn6711(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn6713 github.com/goccy/linuxwasm2go/p6.Fn6713
func Fn6713(m *base.Module, l0 int64)
//go:linkname Fn6716 github.com/goccy/linuxwasm2go/p6.Fn6716
func Fn6716(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6717 github.com/goccy/linuxwasm2go/p6.Fn6717
func Fn6717(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6720 github.com/goccy/linuxwasm2go/p6.Fn6720
func Fn6720(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6721 github.com/goccy/linuxwasm2go/p6.Fn6721
func Fn6721(m *base.Module, l0 int64)
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p6.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6725 github.com/goccy/linuxwasm2go/p6.Fn6725
func Fn6725(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn6726 github.com/goccy/linuxwasm2go/p6.Fn6726
func Fn6726(m *base.Module, l0 int64)
//go:linkname Fn6728 github.com/goccy/linuxwasm2go/p6.Fn6728
func Fn6728(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn6729 github.com/goccy/linuxwasm2go/p6.Fn6729
func Fn6729(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn6732 github.com/goccy/linuxwasm2go/p6.Fn6732
func Fn6732(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6735 github.com/goccy/linuxwasm2go/p6.Fn6735
func Fn6735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6736 github.com/goccy/linuxwasm2go/p6.Fn6736
func Fn6736(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6738 github.com/goccy/linuxwasm2go/p6.Fn6738
func Fn6738(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6739 github.com/goccy/linuxwasm2go/p6.Fn6739
func Fn6739(m *base.Module, l0 int32) int32
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p6.Fn6760
func Fn6760(m *base.Module, l0 int64)
//go:linkname Fn6761 github.com/goccy/linuxwasm2go/p4.Fn6761
func Fn6761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6764 github.com/goccy/linuxwasm2go/p6.Fn6764
func Fn6764(m *base.Module, l0 int64)
//go:linkname Fn6808 github.com/goccy/linuxwasm2go/p5.Fn6808
func Fn6808(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6809 github.com/goccy/linuxwasm2go/p5.Fn6809
func Fn6809(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn6825 github.com/goccy/linuxwasm2go/p5.Fn6825
func Fn6825(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn6826 github.com/goccy/linuxwasm2go/p6.Fn6826
func Fn6826(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6827 github.com/goccy/linuxwasm2go/p6.Fn6827
func Fn6827(m *base.Module, l0 int64) int32
//go:linkname Fn6829 github.com/goccy/linuxwasm2go/p6.Fn6829
func Fn6829(m *base.Module, l0 int64)
//go:linkname Fn6873 github.com/goccy/linuxwasm2go/p1.Fn6873
func Fn6873(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p6.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6888 github.com/goccy/linuxwasm2go/p6.Fn6888
func Fn6888(m *base.Module, l0 int64) int64
//go:linkname Fn6894 github.com/goccy/linuxwasm2go/p4.Fn6894
func Fn6894(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6898 github.com/goccy/linuxwasm2go/p6.Fn6898
func Fn6898(m *base.Module, l0 int64) int32
//go:linkname Fn6903 github.com/goccy/linuxwasm2go/p6.Fn6903
func Fn6903(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6907 github.com/goccy/linuxwasm2go/p6.Fn6907
func Fn6907(m *base.Module, l0 int32) int64
//go:linkname Fn6909 github.com/goccy/linuxwasm2go/p5.Fn6909
func Fn6909(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6911 github.com/goccy/linuxwasm2go/p6.Fn6911
func Fn6911(m *base.Module, l0 int64) int32
//go:linkname Fn6913 github.com/goccy/linuxwasm2go/p5.Fn6913
func Fn6913(m *base.Module, l0 int64)
//go:linkname Fn6915 github.com/goccy/linuxwasm2go/p6.Fn6915
func Fn6915(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6943 github.com/goccy/linuxwasm2go/p6.Fn6943
func Fn6943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6946 github.com/goccy/linuxwasm2go/p0.Fn6946
func Fn6946(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6947 github.com/goccy/linuxwasm2go/p0.Fn6947
func Fn6947(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6950 github.com/goccy/linuxwasm2go/p0.Fn6950
func Fn6950(m *base.Module, l0 int64)
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p0.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn6953 github.com/goccy/linuxwasm2go/p5.Fn6953
func Fn6953(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6956 github.com/goccy/linuxwasm2go/p5.Fn6956
func Fn6956(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6957 github.com/goccy/linuxwasm2go/p5.Fn6957
func Fn6957(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6958 github.com/goccy/linuxwasm2go/p4.Fn6958
func Fn6958(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p0.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn6968 github.com/goccy/linuxwasm2go/p5.Fn6968
func Fn6968(m *base.Module, l0 int64)
//go:linkname Fn6987 github.com/goccy/linuxwasm2go/p2.Fn6987
func Fn6987(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6997 github.com/goccy/linuxwasm2go/p6.Fn6997
func Fn6997(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn6999 github.com/goccy/linuxwasm2go/p0.Fn6999
func Fn6999(m *base.Module, l0 int32) int32
//go:linkname Fn7011 github.com/goccy/linuxwasm2go/p0.Fn7011
func Fn7011(m *base.Module, l0 int64)
//go:linkname Fn7012 github.com/goccy/linuxwasm2go/p0.Fn7012
func Fn7012(m *base.Module, l0 int64)
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p0.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p6.Fn7019
func Fn7019(m *base.Module, l0 int64)
//go:linkname Fn7020 github.com/goccy/linuxwasm2go/p0.Fn7020
func Fn7020(m *base.Module, l0 int64)
//go:linkname Fn7095 github.com/goccy/linuxwasm2go/p0.Fn7095
func Fn7095(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn7097 github.com/goccy/linuxwasm2go/p6.Fn7097
func Fn7097(m *base.Module, l0 int64) int32
//go:linkname Fn7100 github.com/goccy/linuxwasm2go/p2.Fn7100
func Fn7100(m *base.Module, l0 int64) int32
//go:linkname Fn7115 github.com/goccy/linuxwasm2go/p2.Fn7115
func Fn7115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7127 github.com/goccy/linuxwasm2go/p4.Fn7127
func Fn7127(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn7129 github.com/goccy/linuxwasm2go/p6.Fn7129
func Fn7129(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7130 github.com/goccy/linuxwasm2go/p0.Fn7130
func Fn7130(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7131 github.com/goccy/linuxwasm2go/p6.Fn7131
func Fn7131(m *base.Module, l0 int64)
//go:linkname Fn7136 github.com/goccy/linuxwasm2go/p0.Fn7136
func Fn7136(m *base.Module, l0 int64)
//go:linkname Fn7141 github.com/goccy/linuxwasm2go/p6.Fn7141
func Fn7141(m *base.Module, l0 int64)
//go:linkname Fn7159 github.com/goccy/linuxwasm2go/p5.Fn7159
func Fn7159(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7161 github.com/goccy/linuxwasm2go/p6.Fn7161
func Fn7161(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7165 github.com/goccy/linuxwasm2go/p4.Fn7165
func Fn7165(m *base.Module, l0 int64)
//go:linkname Fn7193 github.com/goccy/linuxwasm2go/p6.Fn7193
func Fn7193(m *base.Module, l0 int64)
//go:linkname Fn7194 github.com/goccy/linuxwasm2go/p6.Fn7194
func Fn7194(m *base.Module, l0 int64)
//go:linkname Fn7199 github.com/goccy/linuxwasm2go/p5.Fn7199
func Fn7199(m *base.Module, l0 int64)
//go:linkname Fn7236 github.com/goccy/linuxwasm2go/p6.Fn7236
func Fn7236(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7238 github.com/goccy/linuxwasm2go/p6.Fn7238
func Fn7238(m *base.Module, l0 int64)
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p1.Fn7265
func Fn7265(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7281 github.com/goccy/linuxwasm2go/p6.Fn7281
func Fn7281(m *base.Module, l0 int64)
//go:linkname Fn7283 github.com/goccy/linuxwasm2go/p6.Fn7283
func Fn7283(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7348 github.com/goccy/linuxwasm2go/p6.Fn7348
func Fn7348(m *base.Module, l0 int64) int32
//go:linkname Fn7352 github.com/goccy/linuxwasm2go/p2.Fn7352
func Fn7352(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p6.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7356 github.com/goccy/linuxwasm2go/p6.Fn7356
func Fn7356(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7360 github.com/goccy/linuxwasm2go/p6.Fn7360
func Fn7360(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p2.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p2.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7388 github.com/goccy/linuxwasm2go/p2.Fn7388
func Fn7388(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7390 github.com/goccy/linuxwasm2go/p6.Fn7390
func Fn7390(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p6.Fn7391
func Fn7391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p6.Fn7392
func Fn7392(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p4.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7395 github.com/goccy/linuxwasm2go/p0.Fn7395
func Fn7395(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7396 github.com/goccy/linuxwasm2go/p6.Fn7396
func Fn7396(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7399 github.com/goccy/linuxwasm2go/p2.Fn7399
func Fn7399(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn7402 github.com/goccy/linuxwasm2go/p4.Fn7402
func Fn7402(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p6.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p6.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7409 github.com/goccy/linuxwasm2go/p6.Fn7409
func Fn7409(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7410 github.com/goccy/linuxwasm2go/p5.Fn7410
func Fn7410(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p5.Fn7411
func Fn7411(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p6.Fn7413
func Fn7413(m *base.Module, l0 int64) int64
//go:linkname Fn7419 github.com/goccy/linuxwasm2go/p0.Fn7419
func Fn7419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p0.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7422 github.com/goccy/linuxwasm2go/p6.Fn7422
func Fn7422(m *base.Module, l0 int64) int32
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p6.Fn7423
func Fn7423(m *base.Module, l0 int64)
//go:linkname Fn7425 github.com/goccy/linuxwasm2go/p4.Fn7425
func Fn7425(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p0.Fn7427
func Fn7427(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p6.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7431 github.com/goccy/linuxwasm2go/p4.Fn7431
func Fn7431(m *base.Module, l0 int64)
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p4.Fn7432
func Fn7432(m *base.Module, l0 int64) int64
//go:linkname Fn7440 github.com/goccy/linuxwasm2go/p5.Fn7440
func Fn7440(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p6.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p0.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p0.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7449 github.com/goccy/linuxwasm2go/p0.Fn7449
func Fn7449(m *base.Module, l0 int64) int32
//go:linkname Fn7450 github.com/goccy/linuxwasm2go/p0.Fn7450
func Fn7450(m *base.Module, l0 int64) int32
//go:linkname Fn7451 github.com/goccy/linuxwasm2go/p0.Fn7451
func Fn7451(m *base.Module, l0 int64) int32
//go:linkname Fn7452 github.com/goccy/linuxwasm2go/p0.Fn7452
func Fn7452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7453 github.com/goccy/linuxwasm2go/p0.Fn7453
func Fn7453(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7454 github.com/goccy/linuxwasm2go/p0.Fn7454
func Fn7454(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7455 github.com/goccy/linuxwasm2go/p5.Fn7455
func Fn7455(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p0.Fn7456
func Fn7456(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p6.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p6.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7460 github.com/goccy/linuxwasm2go/p6.Fn7460
func Fn7460(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7461 github.com/goccy/linuxwasm2go/p4.Fn7461
func Fn7461(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7463 github.com/goccy/linuxwasm2go/p4.Fn7463
func Fn7463(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7467 github.com/goccy/linuxwasm2go/p6.Fn7467
func Fn7467(m *base.Module, l0 int64) int64
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p0.Fn7476
func Fn7476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p6.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p6.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p6.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7480 github.com/goccy/linuxwasm2go/p6.Fn7480
func Fn7480(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7482 github.com/goccy/linuxwasm2go/p6.Fn7482
func Fn7482(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p5.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7496 github.com/goccy/linuxwasm2go/p4.Fn7496
func Fn7496(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7500 github.com/goccy/linuxwasm2go/p6.Fn7500
func Fn7500(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7504 github.com/goccy/linuxwasm2go/p6.Fn7504
func Fn7504(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7505 github.com/goccy/linuxwasm2go/p2.Fn7505
func Fn7505(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7506 github.com/goccy/linuxwasm2go/p4.Fn7506
func Fn7506(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7507 github.com/goccy/linuxwasm2go/p6.Fn7507
func Fn7507(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7508 github.com/goccy/linuxwasm2go/p6.Fn7508
func Fn7508(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7509 github.com/goccy/linuxwasm2go/p2.Fn7509
func Fn7509(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7511 github.com/goccy/linuxwasm2go/p6.Fn7511
func Fn7511(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7512 github.com/goccy/linuxwasm2go/p6.Fn7512
func Fn7512(m *base.Module, l0 int32) int32
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p6.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn7544 github.com/goccy/linuxwasm2go/p4.Fn7544
func Fn7544(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn7547 github.com/goccy/linuxwasm2go/p4.Fn7547
func Fn7547(m *base.Module, l0 int64)
//go:linkname Fn7549 github.com/goccy/linuxwasm2go/p1.Fn7549
func Fn7549(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7554 github.com/goccy/linuxwasm2go/p1.Fn7554
func Fn7554(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn7566 github.com/goccy/linuxwasm2go/p4.Fn7566
func Fn7566(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p2.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p6.Fn7576
func Fn7576(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn7578 github.com/goccy/linuxwasm2go/p6.Fn7578
func Fn7578(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p0.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p0.Fn7585
func Fn7585(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7586 github.com/goccy/linuxwasm2go/p5.Fn7586
func Fn7586(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7587 github.com/goccy/linuxwasm2go/p5.Fn7587
func Fn7587(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7588 github.com/goccy/linuxwasm2go/p5.Fn7588
func Fn7588(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p5.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7591 github.com/goccy/linuxwasm2go/p5.Fn7591
func Fn7591(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7592 github.com/goccy/linuxwasm2go/p5.Fn7592
func Fn7592(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn7598 github.com/goccy/linuxwasm2go/p5.Fn7598
func Fn7598(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7601 github.com/goccy/linuxwasm2go/p6.Fn7601
func Fn7601(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7602 github.com/goccy/linuxwasm2go/p5.Fn7602
func Fn7602(m *base.Module, l0 int64)
//go:linkname Fn7610 github.com/goccy/linuxwasm2go/p5.Fn7610
func Fn7610(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7615 github.com/goccy/linuxwasm2go/p4.Fn7615
func Fn7615(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7675 github.com/goccy/linuxwasm2go/p1.Fn7675
func Fn7675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7677 github.com/goccy/linuxwasm2go/p4.Fn7677
func Fn7677(m *base.Module, l0 int64) int32
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p6.Fn7678
func Fn7678(m *base.Module, l0 int64)
//go:linkname Fn7681 github.com/goccy/linuxwasm2go/p2.Fn7681
func Fn7681(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7683 github.com/goccy/linuxwasm2go/p4.Fn7683
func Fn7683(m *base.Module, l0 int64) int32
//go:linkname Fn7688 github.com/goccy/linuxwasm2go/p6.Fn7688
func Fn7688(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7705 github.com/goccy/linuxwasm2go/p6.Fn7705
func Fn7705(m *base.Module, l0 int64) int64
//go:linkname Fn7706 github.com/goccy/linuxwasm2go/p6.Fn7706
func Fn7706(m *base.Module, l0 int64) int64
//go:linkname Fn7707 github.com/goccy/linuxwasm2go/p6.Fn7707
func Fn7707(m *base.Module, l0 int64)
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p0.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7716 github.com/goccy/linuxwasm2go/p6.Fn7716
func Fn7716(m *base.Module, l0 int64)
//go:linkname Fn7721 github.com/goccy/linuxwasm2go/p4.Fn7721
func Fn7721(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7726 github.com/goccy/linuxwasm2go/p2.Fn7726
func Fn7726(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p4.Fn7735
func Fn7735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7754 github.com/goccy/linuxwasm2go/p6.Fn7754
func Fn7754(m *base.Module, l0 int64)
//go:linkname Fn7756 github.com/goccy/linuxwasm2go/p4.Fn7756
func Fn7756(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7759 github.com/goccy/linuxwasm2go/p4.Fn7759
func Fn7759(m *base.Module, l0 int64) int64
//go:linkname Fn7760 github.com/goccy/linuxwasm2go/p5.Fn7760
func Fn7760(m *base.Module, l0 int32, l1 int64, l2 int32) int32
//go:linkname Fn7769 github.com/goccy/linuxwasm2go/p4.Fn7769
func Fn7769(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7770 github.com/goccy/linuxwasm2go/p5.Fn7770
func Fn7770(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn7771 github.com/goccy/linuxwasm2go/p1.Fn7771
func Fn7771(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn7777 github.com/goccy/linuxwasm2go/p6.Fn7777
func Fn7777(m *base.Module, l0 int64) int32
//go:linkname Fn7779 github.com/goccy/linuxwasm2go/p6.Fn7779
func Fn7779(m *base.Module, l0 int64) int32
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p5.Fn7805
func Fn7805(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7810 github.com/goccy/linuxwasm2go/p6.Fn7810
func Fn7810(m *base.Module, l0 int64)
//go:linkname Fn7834 github.com/goccy/linuxwasm2go/p5.Fn7834
func Fn7834(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7836 github.com/goccy/linuxwasm2go/p5.Fn7836
func Fn7836(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7865 github.com/goccy/linuxwasm2go/p5.Fn7865
func Fn7865(m *base.Module, l0 int32, l1 int32)
//go:linkname Fn7920 github.com/goccy/linuxwasm2go/p5.Fn7920
func Fn7920(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7921 github.com/goccy/linuxwasm2go/p4.Fn7921
func Fn7921(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7933 github.com/goccy/linuxwasm2go/p4.Fn7933
func Fn7933(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8014 github.com/goccy/linuxwasm2go/p5.Fn8014
func Fn8014(m *base.Module)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p0.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p0.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p0.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p0.Fn8022
func Fn8022(m *base.Module, l0 int32) int32
//go:linkname Fn8030 github.com/goccy/linuxwasm2go/p4.Fn8030
func Fn8030(m *base.Module, l0 int32, l1 int32, l2 int32)
//go:linkname Fn8055 github.com/goccy/linuxwasm2go/p5.Fn8055
func Fn8055(m *base.Module, l0 int64) int64
//go:linkname Fn8057 github.com/goccy/linuxwasm2go/p6.Fn8057
func Fn8057(m *base.Module, l0 int64)
//go:linkname Fn8058 github.com/goccy/linuxwasm2go/p6.Fn8058
func Fn8058(m *base.Module, l0 int64)
//go:linkname Fn8059 github.com/goccy/linuxwasm2go/p5.Fn8059
func Fn8059(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8060 github.com/goccy/linuxwasm2go/p4.Fn8060
func Fn8060(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8063 github.com/goccy/linuxwasm2go/p4.Fn8063
func Fn8063(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8068 github.com/goccy/linuxwasm2go/p2.Fn8068
func Fn8068(m *base.Module, l0 int64) int32
//go:linkname Fn8071 github.com/goccy/linuxwasm2go/p4.Fn8071
func Fn8071(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8075 github.com/goccy/linuxwasm2go/p4.Fn8075
func Fn8075(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8077 github.com/goccy/linuxwasm2go/p4.Fn8077
func Fn8077(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8078 github.com/goccy/linuxwasm2go/p1.Fn8078
func Fn8078(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn8084 github.com/goccy/linuxwasm2go/p5.Fn8084
func Fn8084(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p4.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p6.Fn8087
func Fn8087(m *base.Module, l0 int64) int64
//go:linkname Fn8089 github.com/goccy/linuxwasm2go/p6.Fn8089
func Fn8089(m *base.Module, l0 int64)
//go:linkname Fn8093 github.com/goccy/linuxwasm2go/p5.Fn8093
func Fn8093(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8111 github.com/goccy/linuxwasm2go/p5.Fn8111
func Fn8111(m *base.Module, l0 int64) int64
//go:linkname Fn8112 github.com/goccy/linuxwasm2go/p6.Fn8112
func Fn8112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8113 github.com/goccy/linuxwasm2go/p6.Fn8113
func Fn8113(m *base.Module, l0 int64)
//go:linkname Fn8134 github.com/goccy/linuxwasm2go/p5.Fn8134
func Fn8134(m *base.Module, l0 int32) int64
//go:linkname Fn8137 github.com/goccy/linuxwasm2go/p6.Fn8137
func Fn8137(m *base.Module, l0 int64)
//go:linkname Fn8151 github.com/goccy/linuxwasm2go/p5.Fn8151
func Fn8151(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8155 github.com/goccy/linuxwasm2go/p1.Fn8155
func Fn8155(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8159 github.com/goccy/linuxwasm2go/p5.Fn8159
func Fn8159(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn8176 github.com/goccy/linuxwasm2go/p1.Fn8176
func Fn8176(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn8177 github.com/goccy/linuxwasm2go/p4.Fn8177
func Fn8177(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p4.Fn8192
func Fn8192(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8194 github.com/goccy/linuxwasm2go/p5.Fn8194
func Fn8194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn8196 github.com/goccy/linuxwasm2go/p2.Fn8196
func Fn8196(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p5.Fn8211
func Fn8211(m *base.Module, l0 int64)
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p5.Fn8213
func Fn8213(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p5.Fn8215
func Fn8215(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p6.Fn8218
func Fn8218(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p6.Fn8227
func Fn8227(m *base.Module, l0 int64)
//go:linkname Fn8233 github.com/goccy/linuxwasm2go/p5.Fn8233
func Fn8233(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8234 github.com/goccy/linuxwasm2go/p6.Fn8234
func Fn8234(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8246 github.com/goccy/linuxwasm2go/p6.Fn8246
func Fn8246(m *base.Module, l0 int64) int64
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p6.Fn8256
func Fn8256(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8258 github.com/goccy/linuxwasm2go/p4.Fn8258
func Fn8258(m *base.Module, l0 int64)
//go:linkname Fn8262 github.com/goccy/linuxwasm2go/p4.Fn8262
func Fn8262(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8269 github.com/goccy/linuxwasm2go/p6.Fn8269
func Fn8269(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p6.Fn8270
func Fn8270(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8272 github.com/goccy/linuxwasm2go/p6.Fn8272
func Fn8272(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8273 github.com/goccy/linuxwasm2go/p5.Fn8273
func Fn8273(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p6.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p6.Fn8275
func Fn8275(m *base.Module, l0 int64)
//go:linkname Fn8284 github.com/goccy/linuxwasm2go/p6.Fn8284
func Fn8284(m *base.Module, l0 int64) int32
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p4.Fn8288
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p4.Fn8290
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn8292 github.com/goccy/linuxwasm2go/p6.Fn8292
func Fn8292(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p6.Fn8293
func Fn8293(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8295 github.com/goccy/linuxwasm2go/p6.Fn8295
func Fn8295(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8297 github.com/goccy/linuxwasm2go/p4.Fn8297
func Fn8297(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8302 github.com/goccy/linuxwasm2go/p4.Fn8302
func Fn8302(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8305 github.com/goccy/linuxwasm2go/p5.Fn8305
func Fn8305(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8312 github.com/goccy/linuxwasm2go/p5.Fn8312
func Fn8312(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p6.Fn8320
func Fn8320(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p5.Fn8321
func Fn8321(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32
//go:linkname Fn8329 github.com/goccy/linuxwasm2go/p6.Fn8329
func Fn8329(m *base.Module, l0 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p5.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8348 github.com/goccy/linuxwasm2go/p6.Fn8348
func Fn8348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p6.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8351 github.com/goccy/linuxwasm2go/p5.Fn8351
func Fn8351(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn8360 github.com/goccy/linuxwasm2go/p6.Fn8360
func Fn8360(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8362 github.com/goccy/linuxwasm2go/p6.Fn8362
func Fn8362(m *base.Module, l0 int64)
//go:linkname Fn8370 github.com/goccy/linuxwasm2go/p4.Fn8370
func Fn8370(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p5.Fn8378
func Fn8378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8381 github.com/goccy/linuxwasm2go/p6.Fn8381
func Fn8381(m *base.Module, l0 int64)
//go:linkname Fn8419 github.com/goccy/linuxwasm2go/p5.Fn8419
func Fn8419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8425 github.com/goccy/linuxwasm2go/p5.Fn8425
func Fn8425(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn8427 github.com/goccy/linuxwasm2go/p5.Fn8427
func Fn8427(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p5.Fn8428
func Fn8428(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8430 github.com/goccy/linuxwasm2go/p5.Fn8430
func Fn8430(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8440 github.com/goccy/linuxwasm2go/p6.Fn8440
func Fn8440(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8441 github.com/goccy/linuxwasm2go/p6.Fn8441
func Fn8441(m *base.Module, l0 int64)
//go:linkname Fn8554 github.com/goccy/linuxwasm2go/p6.Fn8554
func Fn8554(m *base.Module) int64
//go:linkname Fn8555 github.com/goccy/linuxwasm2go/p6.Fn8555
func Fn8555(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8558 github.com/goccy/linuxwasm2go/p6.Fn8558
func Fn8558(m *base.Module, l0 int64)
//go:linkname Fn8582 github.com/goccy/linuxwasm2go/p6.Fn8582
func Fn8582(m *base.Module, l0 int64)
//go:linkname Fn8584 github.com/goccy/linuxwasm2go/p5.Fn8584
func Fn8584(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8597 github.com/goccy/linuxwasm2go/p6.Fn8597
func Fn8597(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn8609 github.com/goccy/linuxwasm2go/p6.Fn8609
func Fn8609(m *base.Module, l0 int64)
//go:linkname Fn8611 github.com/goccy/linuxwasm2go/p6.Fn8611
func Fn8611(m *base.Module, l0 int64) int32
//go:linkname Fn8614 github.com/goccy/linuxwasm2go/p2.Fn8614
func Fn8614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p6.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p1.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p6.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p6.Fn8664
func Fn8664(m *base.Module, l0 int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p2.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p6.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8671 github.com/goccy/linuxwasm2go/p6.Fn8671
func Fn8671(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8680 github.com/goccy/linuxwasm2go/p6.Fn8680
func Fn8680(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p6.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8684 github.com/goccy/linuxwasm2go/p6.Fn8684
func Fn8684(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p6.Fn8693
func Fn8693(m *base.Module, l0 int64)
//go:linkname Fn8698 github.com/goccy/linuxwasm2go/p5.Fn8698
func Fn8698(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p6.Fn8699
func Fn8699(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p6.Fn8700
func Fn8700(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p6.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p5.Fn8705
func Fn8705(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn8738 github.com/goccy/linuxwasm2go/p5.Fn8738
func Fn8738(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8742 github.com/goccy/linuxwasm2go/p5.Fn8742
func Fn8742(m *base.Module, l0 int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p4.Fn8744
func Fn8744(m *base.Module, l0 int64) int32
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p6.Fn8747
func Fn8747(m *base.Module, l0 int64)
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p1.Fn8771
func Fn8771(m *base.Module, l0 int64)
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p2.Fn8783
func Fn8783(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8793 github.com/goccy/linuxwasm2go/p6.Fn8793
func Fn8793(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8794 github.com/goccy/linuxwasm2go/p6.Fn8794
func Fn8794(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8796 github.com/goccy/linuxwasm2go/p6.Fn8796
func Fn8796(m *base.Module, l0 int64)
//go:linkname Fn8797 github.com/goccy/linuxwasm2go/p6.Fn8797
func Fn8797(m *base.Module, l0 int64) int64
//go:linkname Fn8798 github.com/goccy/linuxwasm2go/p5.Fn8798
func Fn8798(m *base.Module, l0 int64) int32
//go:linkname Fn8804 github.com/goccy/linuxwasm2go/p5.Fn8804
func Fn8804(m *base.Module, l0 int64)
//go:linkname Fn8805 github.com/goccy/linuxwasm2go/p6.Fn8805
func Fn8805(m *base.Module, l0 int64) int64
//go:linkname Fn8806 github.com/goccy/linuxwasm2go/p6.Fn8806
func Fn8806(m *base.Module, l0 int64)
//go:linkname Fn8808 github.com/goccy/linuxwasm2go/p4.Fn8808
func Fn8808(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8817 github.com/goccy/linuxwasm2go/p2.Fn8817
func Fn8817(m *base.Module, l0 int64) int64
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p4.Fn8838
func Fn8838(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8839 github.com/goccy/linuxwasm2go/p6.Fn8839
func Fn8839(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8840 github.com/goccy/linuxwasm2go/p6.Fn8840
func Fn8840(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8843 github.com/goccy/linuxwasm2go/p6.Fn8843
func Fn8843(m *base.Module, l0 int64)
//go:linkname Fn8846 github.com/goccy/linuxwasm2go/p6.Fn8846
func Fn8846(m *base.Module, l0 int64)
//go:linkname Fn8848 github.com/goccy/linuxwasm2go/p5.Fn8848
func Fn8848(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9021 github.com/goccy/linuxwasm2go/p4.Fn9021
func Fn9021(m *base.Module, l0 int64) int64
//go:linkname Fn9049 github.com/goccy/linuxwasm2go/p6.Fn9049
func Fn9049(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn9050 github.com/goccy/linuxwasm2go/p5.Fn9050
func Fn9050(m *base.Module, l0 int64)
//go:linkname Fn9051 github.com/goccy/linuxwasm2go/p6.Fn9051
func Fn9051(m *base.Module) int64
//go:linkname Fn9052 github.com/goccy/linuxwasm2go/p5.Fn9052
func Fn9052(m *base.Module, l0 int64) int64
//go:linkname Fn9054 github.com/goccy/linuxwasm2go/p5.Fn9054
func Fn9054(m *base.Module, l0 int64)
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p4.Fn9055
func Fn9055(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn9056 github.com/goccy/linuxwasm2go/p5.Fn9056
func Fn9056(m *base.Module, l0 int64) int32
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p4.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9059 github.com/goccy/linuxwasm2go/p6.Fn9059
func Fn9059(m *base.Module, l0 int64) int64
//go:linkname Fn9060 github.com/goccy/linuxwasm2go/p6.Fn9060
func Fn9060(m *base.Module, l0 int64) int64
//go:linkname Fn9063 github.com/goccy/linuxwasm2go/p5.Fn9063
func Fn9063(m *base.Module, l0 int64) int32
//go:linkname Fn9065 github.com/goccy/linuxwasm2go/p6.Fn9065
func Fn9065(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9076 github.com/goccy/linuxwasm2go/p6.Fn9076
func Fn9076(m *base.Module, l0 int64) int64
//go:linkname Fn9077 github.com/goccy/linuxwasm2go/p6.Fn9077
func Fn9077(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9078 github.com/goccy/linuxwasm2go/p4.Fn9078
func Fn9078(m *base.Module, l0 int64) int64
//go:linkname Fn9080 github.com/goccy/linuxwasm2go/p5.Fn9080
func Fn9080(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9094 github.com/goccy/linuxwasm2go/p6.Fn9094
func Fn9094(m *base.Module, l0 int64)
//go:linkname Fn9095 github.com/goccy/linuxwasm2go/p4.Fn9095
func Fn9095(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9096 github.com/goccy/linuxwasm2go/p4.Fn9096
func Fn9096(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9097 github.com/goccy/linuxwasm2go/p5.Fn9097
func Fn9097(m *base.Module, l0 int64)
//go:linkname Fn9244 github.com/goccy/linuxwasm2go/p6.Fn9244
func Fn9244(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p6.Fn9252
func Fn9252(m *base.Module, l0 int64)
//go:linkname Fn9255 github.com/goccy/linuxwasm2go/p6.Fn9255
func Fn9255(m *base.Module, l0 int64)
//go:linkname Fn9268 github.com/goccy/linuxwasm2go/p5.Fn9268
func Fn9268(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9269 github.com/goccy/linuxwasm2go/p5.Fn9269
func Fn9269(m *base.Module, l0 int64)
//go:linkname Fn9296 github.com/goccy/linuxwasm2go/p5.Fn9296
func Fn9296(m *base.Module, l0 int64)
//go:linkname Fn9299 github.com/goccy/linuxwasm2go/p4.Fn9299
func Fn9299(m *base.Module, l0 int64)
//go:linkname Fn9302 github.com/goccy/linuxwasm2go/p6.Fn9302
func Fn9302(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9303 github.com/goccy/linuxwasm2go/p5.Fn9303
func Fn9303(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9304 github.com/goccy/linuxwasm2go/p5.Fn9304
func Fn9304(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9305 github.com/goccy/linuxwasm2go/p4.Fn9305
func Fn9305(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn9306 github.com/goccy/linuxwasm2go/p6.Fn9306
func Fn9306(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9307 github.com/goccy/linuxwasm2go/p6.Fn9307
func Fn9307(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9316 github.com/goccy/linuxwasm2go/p4.Fn9316
func Fn9316(m *base.Module, l0 int64) int32
//go:linkname Fn9319 github.com/goccy/linuxwasm2go/p6.Fn9319
func Fn9319(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn9320 github.com/goccy/linuxwasm2go/p6.Fn9320
func Fn9320(m *base.Module, l0 int64)
//go:linkname Fn9321 github.com/goccy/linuxwasm2go/p1.Fn9321
func Fn9321(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9323 github.com/goccy/linuxwasm2go/p6.Fn9323
func Fn9323(m *base.Module, l0 int64)
//go:linkname Fn9326 github.com/goccy/linuxwasm2go/p5.Fn9326
func Fn9326(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn9335 github.com/goccy/linuxwasm2go/p6.Fn9335
func Fn9335(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9342 github.com/goccy/linuxwasm2go/p4.Fn9342
func Fn9342(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p6.Fn9353
func Fn9353(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9444 github.com/goccy/linuxwasm2go/p6.Fn9444
func Fn9444(m *base.Module, l0 int64)
//go:linkname Fn9486 github.com/goccy/linuxwasm2go/p6.Fn9486
func Fn9486(m *base.Module, l0 int64) int32
//go:linkname Fn9511 github.com/goccy/linuxwasm2go/p5.Fn9511
func Fn9511(m *base.Module, l0 int64)
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p6.Fn9572
func Fn9572(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9621 github.com/goccy/linuxwasm2go/p4.Fn9621
func Fn9621(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9652 github.com/goccy/linuxwasm2go/p5.Fn9652
func Fn9652(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9674 github.com/goccy/linuxwasm2go/p4.Fn9674
func Fn9674(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9777 github.com/goccy/linuxwasm2go/p4.Fn9777
func Fn9777(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9972 github.com/goccy/linuxwasm2go/p4.Fn9972
func Fn9972(m *base.Module, l0 int64)
//go:linkname Fn9974 github.com/goccy/linuxwasm2go/p2.Fn9974
func Fn9974(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p4.Fn9976
func Fn9976(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p4.Fn9978
func Fn9978(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9981 github.com/goccy/linuxwasm2go/p5.Fn9981
func Fn9981(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9990 github.com/goccy/linuxwasm2go/p6.Fn9990
func Fn9990(m *base.Module, l0 int64)
//go:linkname Fn10134 github.com/goccy/linuxwasm2go/p5.Fn10134
func Fn10134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10136 github.com/goccy/linuxwasm2go/p4.Fn10136
func Fn10136(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p6.Fn10181
func Fn10181(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10245 github.com/goccy/linuxwasm2go/p4.Fn10245
func Fn10245(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10246 github.com/goccy/linuxwasm2go/p4.Fn10246
func Fn10246(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10267 github.com/goccy/linuxwasm2go/p4.Fn10267
func Fn10267(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p5.Fn10268
func Fn10268(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10287 github.com/goccy/linuxwasm2go/p6.Fn10287
func Fn10287(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10355 github.com/goccy/linuxwasm2go/p6.Fn10355
func Fn10355(m *base.Module, l0 int64) int64
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p6.Fn10357
func Fn10357(m *base.Module, l0 int64)
//go:linkname Fn10358 github.com/goccy/linuxwasm2go/p6.Fn10358
func Fn10358(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn10359 github.com/goccy/linuxwasm2go/p6.Fn10359
func Fn10359(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10418 github.com/goccy/linuxwasm2go/p6.Fn10418
func Fn10418(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10419 github.com/goccy/linuxwasm2go/p5.Fn10419
func Fn10419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p6.Fn10420
func Fn10420(m *base.Module, l0 int64)
//go:linkname Fn10421 github.com/goccy/linuxwasm2go/p4.Fn10421
func Fn10421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p6.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p0.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10426 github.com/goccy/linuxwasm2go/p6.Fn10426
func Fn10426(m *base.Module, l0 int64) int64
//go:linkname Fn10427 github.com/goccy/linuxwasm2go/p6.Fn10427
func Fn10427(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p6.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10429 github.com/goccy/linuxwasm2go/p5.Fn10429
func Fn10429(m *base.Module, l0 int64)
//go:linkname Fn10431 github.com/goccy/linuxwasm2go/p1.Fn10431
func Fn10431(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10434 github.com/goccy/linuxwasm2go/p2.Fn10434
func Fn10434(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10436 github.com/goccy/linuxwasm2go/p6.Fn10436
func Fn10436(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10437 github.com/goccy/linuxwasm2go/p5.Fn10437
func Fn10437(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10438 github.com/goccy/linuxwasm2go/p6.Fn10438
func Fn10438(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p0.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10446 github.com/goccy/linuxwasm2go/p4.Fn10446
func Fn10446(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10453 github.com/goccy/linuxwasm2go/p4.Fn10453
func Fn10453(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10454 github.com/goccy/linuxwasm2go/p4.Fn10454
func Fn10454(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10458 github.com/goccy/linuxwasm2go/p6.Fn10458
func Fn10458(m *base.Module, l0 int64)
//go:linkname Fn10462 github.com/goccy/linuxwasm2go/p5.Fn10462
func Fn10462(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10470 github.com/goccy/linuxwasm2go/p6.Fn10470
func Fn10470(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10471 github.com/goccy/linuxwasm2go/p6.Fn10471
func Fn10471(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10473 github.com/goccy/linuxwasm2go/p4.Fn10473
func Fn10473(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10476 github.com/goccy/linuxwasm2go/p6.Fn10476
func Fn10476(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p6.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10500 github.com/goccy/linuxwasm2go/p6.Fn10500
func Fn10500(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10501 github.com/goccy/linuxwasm2go/p5.Fn10501
func Fn10501(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p0.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p0.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p0.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p0.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p0.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10513 github.com/goccy/linuxwasm2go/p6.Fn10513
func Fn10513(m *base.Module, l0 int64) int32
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p0.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10517 github.com/goccy/linuxwasm2go/p0.Fn10517
func Fn10517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10522 github.com/goccy/linuxwasm2go/p6.Fn10522
func Fn10522(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10523 github.com/goccy/linuxwasm2go/p5.Fn10523
func Fn10523(m *base.Module, l0 int64)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p0.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10529 github.com/goccy/linuxwasm2go/p4.Fn10529
func Fn10529(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10530 github.com/goccy/linuxwasm2go/p0.Fn10530
func Fn10530(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p0.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10532 github.com/goccy/linuxwasm2go/p0.Fn10532
func Fn10532(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p0.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p0.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10535 github.com/goccy/linuxwasm2go/p4.Fn10535
func Fn10535(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10539 github.com/goccy/linuxwasm2go/p0.Fn10539
func Fn10539(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10540 github.com/goccy/linuxwasm2go/p6.Fn10540
func Fn10540(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p0.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p0.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10557 github.com/goccy/linuxwasm2go/p6.Fn10557
func Fn10557(m *base.Module, l0 int64) int64
//go:linkname Fn10558 github.com/goccy/linuxwasm2go/p5.Fn10558
func Fn10558(m *base.Module, l0 int64)
//go:linkname Fn10561 github.com/goccy/linuxwasm2go/p6.Fn10561
func Fn10561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10562 github.com/goccy/linuxwasm2go/p6.Fn10562
func Fn10562(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10572 github.com/goccy/linuxwasm2go/p2.Fn10572
func Fn10572(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10575 github.com/goccy/linuxwasm2go/p5.Fn10575
func Fn10575(m *base.Module, l0 int64) int64
//go:linkname Fn10576 github.com/goccy/linuxwasm2go/p0.Fn10576
func Fn10576(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10582 github.com/goccy/linuxwasm2go/p6.Fn10582
func Fn10582(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10589 github.com/goccy/linuxwasm2go/p0.Fn10589
func Fn10589(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10590 github.com/goccy/linuxwasm2go/p5.Fn10590
func Fn10590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10592 github.com/goccy/linuxwasm2go/p4.Fn10592
func Fn10592(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn10593 github.com/goccy/linuxwasm2go/p5.Fn10593
func Fn10593(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn10596 github.com/goccy/linuxwasm2go/p4.Fn10596
func Fn10596(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10597 github.com/goccy/linuxwasm2go/p6.Fn10597
func Fn10597(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10608 github.com/goccy/linuxwasm2go/p5.Fn10608
func Fn10608(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10620 github.com/goccy/linuxwasm2go/p6.Fn10620
func Fn10620(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10622 github.com/goccy/linuxwasm2go/p6.Fn10622
func Fn10622(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p0.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p5.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p0.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10649 github.com/goccy/linuxwasm2go/p5.Fn10649
func Fn10649(m *base.Module, l0 int64) int32
//go:linkname Fn10664 github.com/goccy/linuxwasm2go/p5.Fn10664
func Fn10664(m *base.Module, l0 int64)
//go:linkname Fn10666 github.com/goccy/linuxwasm2go/p6.Fn10666
func Fn10666(m *base.Module, l0 int64) int32
//go:linkname Fn10668 github.com/goccy/linuxwasm2go/p6.Fn10668
func Fn10668(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10670 github.com/goccy/linuxwasm2go/p6.Fn10670
func Fn10670(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10680 github.com/goccy/linuxwasm2go/p4.Fn10680
func Fn10680(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10682 github.com/goccy/linuxwasm2go/p6.Fn10682
func Fn10682(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10683 github.com/goccy/linuxwasm2go/p6.Fn10683
func Fn10683(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10684 github.com/goccy/linuxwasm2go/p5.Fn10684
func Fn10684(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10685 github.com/goccy/linuxwasm2go/p6.Fn10685
func Fn10685(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p5.Fn10688
func Fn10688(m *base.Module, l0 int64)
//go:linkname Fn10690 github.com/goccy/linuxwasm2go/p4.Fn10690
func Fn10690(m *base.Module, l0 int64)
//go:linkname Fn10691 github.com/goccy/linuxwasm2go/p5.Fn10691
func Fn10691(m *base.Module, l0 int64)
//go:linkname Fn10692 github.com/goccy/linuxwasm2go/p6.Fn10692
func Fn10692(m *base.Module, l0 int64)
//go:linkname Fn10693 github.com/goccy/linuxwasm2go/p6.Fn10693
func Fn10693(m *base.Module, l0 int64) int64
//go:linkname Fn10694 github.com/goccy/linuxwasm2go/p2.Fn10694
func Fn10694(m *base.Module, l0 int64) int32
//go:linkname Fn10703 github.com/goccy/linuxwasm2go/p0.Fn10703
func Fn10703(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10704 github.com/goccy/linuxwasm2go/p4.Fn10704
func Fn10704(m *base.Module, l0 int64) int32
//go:linkname Fn10707 github.com/goccy/linuxwasm2go/p4.Fn10707
func Fn10707(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10708 github.com/goccy/linuxwasm2go/p6.Fn10708
func Fn10708(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p6.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10724 github.com/goccy/linuxwasm2go/p0.Fn10724
func Fn10724(m *base.Module, l0 int64) int32
//go:linkname Fn10730 github.com/goccy/linuxwasm2go/p4.Fn10730
func Fn10730(m *base.Module, l0 int64)
//go:linkname Fn10733 github.com/goccy/linuxwasm2go/p5.Fn10733
func Fn10733(m *base.Module, l0 int64)
//go:linkname Fn10737 github.com/goccy/linuxwasm2go/p4.Fn10737
func Fn10737(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn10743 github.com/goccy/linuxwasm2go/p4.Fn10743
func Fn10743(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10748 github.com/goccy/linuxwasm2go/p4.Fn10748
func Fn10748(m *base.Module, l0 int64)
//go:linkname Fn10749 github.com/goccy/linuxwasm2go/p6.Fn10749
func Fn10749(m *base.Module, l0 int64) int64
//go:linkname Fn10758 github.com/goccy/linuxwasm2go/p5.Fn10758
func Fn10758(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10759 github.com/goccy/linuxwasm2go/p4.Fn10759
func Fn10759(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10760 github.com/goccy/linuxwasm2go/p5.Fn10760
func Fn10760(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10763 github.com/goccy/linuxwasm2go/p6.Fn10763
func Fn10763(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10779 github.com/goccy/linuxwasm2go/p2.Fn10779
func Fn10779(m *base.Module, l0 int64) int32
//go:linkname Fn10783 github.com/goccy/linuxwasm2go/p2.Fn10783
func Fn10783(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10786 github.com/goccy/linuxwasm2go/p4.Fn10786
func Fn10786(m *base.Module, l0 int64)
//go:linkname Fn10797 github.com/goccy/linuxwasm2go/p4.Fn10797
func Fn10797(m *base.Module, l0 int64)
//go:linkname Fn10815 github.com/goccy/linuxwasm2go/p6.Fn10815
func Fn10815(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10817 github.com/goccy/linuxwasm2go/p6.Fn10817
func Fn10817(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10820 github.com/goccy/linuxwasm2go/p5.Fn10820
func Fn10820(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn10822 github.com/goccy/linuxwasm2go/p4.Fn10822
func Fn10822(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p5.Fn10824
func Fn10824(m *base.Module, l0 int64)
//go:linkname Fn10826 github.com/goccy/linuxwasm2go/p6.Fn10826
func Fn10826(m *base.Module, l0 int64)
//go:linkname Fn10828 github.com/goccy/linuxwasm2go/p6.Fn10828
func Fn10828(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10836 github.com/goccy/linuxwasm2go/p6.Fn10836
func Fn10836(m *base.Module, l0 int64)
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p6.Fn10837
func Fn10837(m *base.Module, l0 int64)
//go:linkname Fn10840 github.com/goccy/linuxwasm2go/p5.Fn10840
func Fn10840(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p0.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10852 github.com/goccy/linuxwasm2go/p5.Fn10852
func Fn10852(m *base.Module, l0 int64)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p4.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10857 github.com/goccy/linuxwasm2go/p4.Fn10857
func Fn10857(m *base.Module, l0 int64)
//go:linkname Fn10860 github.com/goccy/linuxwasm2go/p5.Fn10860
func Fn10860(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10861 github.com/goccy/linuxwasm2go/p6.Fn10861
func Fn10861(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn10862 github.com/goccy/linuxwasm2go/p2.Fn10862
func Fn10862(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10867 github.com/goccy/linuxwasm2go/p5.Fn10867
func Fn10867(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn10871 github.com/goccy/linuxwasm2go/p6.Fn10871
func Fn10871(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn10872 github.com/goccy/linuxwasm2go/p2.Fn10872
func Fn10872(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10892 github.com/goccy/linuxwasm2go/p6.Fn10892
func Fn10892(m *base.Module, l0 int64)
//go:linkname Fn10895 github.com/goccy/linuxwasm2go/p4.Fn10895
func Fn10895(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10910 github.com/goccy/linuxwasm2go/p4.Fn10910
func Fn10910(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p6.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p6.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10927 github.com/goccy/linuxwasm2go/p4.Fn10927
func Fn10927(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10929 github.com/goccy/linuxwasm2go/p4.Fn10929
func Fn10929(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10930 github.com/goccy/linuxwasm2go/p1.Fn10930
func Fn10930(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32
//go:linkname Fn10931 github.com/goccy/linuxwasm2go/p6.Fn10931
func Fn10931(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10933 github.com/goccy/linuxwasm2go/p5.Fn10933
func Fn10933(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10934 github.com/goccy/linuxwasm2go/p5.Fn10934
func Fn10934(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10935 github.com/goccy/linuxwasm2go/p2.Fn10935
func Fn10935(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int32
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p0.Fn10976
func Fn10976(m *base.Module) int32
//go:linkname Fn10980 github.com/goccy/linuxwasm2go/p5.Fn10980
func Fn10980(m *base.Module, l0 int64)
//go:linkname Fn10983 github.com/goccy/linuxwasm2go/p4.Fn10983
func Fn10983(m *base.Module, l0 int64)
//go:linkname Fn10986 github.com/goccy/linuxwasm2go/p0.Fn10986
func Fn10986(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11002 github.com/goccy/linuxwasm2go/p5.Fn11002
func Fn11002(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11167 github.com/goccy/linuxwasm2go/p5.Fn11167
func Fn11167(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn11200 github.com/goccy/linuxwasm2go/p1.Fn11200
func Fn11200(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p5.Fn11202
func Fn11202(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11203 github.com/goccy/linuxwasm2go/p4.Fn11203
func Fn11203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11204 github.com/goccy/linuxwasm2go/p4.Fn11204
func Fn11204(m *base.Module, l0 int64) int64
//go:linkname Fn11211 github.com/goccy/linuxwasm2go/p6.Fn11211
func Fn11211(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11215 github.com/goccy/linuxwasm2go/p5.Fn11215
func Fn11215(m *base.Module, l0 int64)
//go:linkname Fn11219 github.com/goccy/linuxwasm2go/p4.Fn11219
func Fn11219(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11222 github.com/goccy/linuxwasm2go/p5.Fn11222
func Fn11222(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn11223 github.com/goccy/linuxwasm2go/p6.Fn11223
func Fn11223(m *base.Module, l0 int64)
//go:linkname Fn11226 github.com/goccy/linuxwasm2go/p6.Fn11226
func Fn11226(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11232 github.com/goccy/linuxwasm2go/p6.Fn11232
func Fn11232(m *base.Module, l0 int64)
//go:linkname Fn11237 github.com/goccy/linuxwasm2go/p5.Fn11237
func Fn11237(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11275 github.com/goccy/linuxwasm2go/p0.Fn11275
func Fn11275(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11278 github.com/goccy/linuxwasm2go/p4.Fn11278
func Fn11278(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn11384 github.com/goccy/linuxwasm2go/p5.Fn11384
func Fn11384(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn11387 github.com/goccy/linuxwasm2go/p6.Fn11387
func Fn11387(m *base.Module, l0 int64) int64
//go:linkname Fn11390 github.com/goccy/linuxwasm2go/p0.Fn11390
func Fn11390(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11391 github.com/goccy/linuxwasm2go/p0.Fn11391
func Fn11391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11392 github.com/goccy/linuxwasm2go/p5.Fn11392
func Fn11392(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11398 github.com/goccy/linuxwasm2go/p4.Fn11398
func Fn11398(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11418 github.com/goccy/linuxwasm2go/p6.Fn11418
func Fn11418(m *base.Module, l0 int64)
//go:linkname Fn11422 github.com/goccy/linuxwasm2go/p6.Fn11422
func Fn11422(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn11437 github.com/goccy/linuxwasm2go/p5.Fn11437
func Fn11437(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p6.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p6.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p6.Fn11469
func Fn11469(m *base.Module, l0 int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p5.Fn11470
func Fn11470(m *base.Module, l0 int64)
//go:linkname Fn11475 github.com/goccy/linuxwasm2go/p6.Fn11475
func Fn11475(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11497 github.com/goccy/linuxwasm2go/p0.Fn11497
func Fn11497(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11498 github.com/goccy/linuxwasm2go/p0.Fn11498
func Fn11498(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p0.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11502 github.com/goccy/linuxwasm2go/p5.Fn11502
func Fn11502(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11503 github.com/goccy/linuxwasm2go/p0.Fn11503
func Fn11503(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p5.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p0.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11514 github.com/goccy/linuxwasm2go/p4.Fn11514
func Fn11514(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p6.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p6.Fn11545
func Fn11545(m *base.Module, l0 int64) int64
//go:linkname Fn11557 github.com/goccy/linuxwasm2go/p4.Fn11557
func Fn11557(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p0.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn11631 github.com/goccy/linuxwasm2go/p6.Fn11631
func Fn11631(m *base.Module, l0 int64)
//go:linkname Fn11632 github.com/goccy/linuxwasm2go/p5.Fn11632
func Fn11632(m *base.Module, l0 int64)
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p5.Fn11634
func Fn11634(m *base.Module, l0 int64) int32
//go:linkname Fn11639 github.com/goccy/linuxwasm2go/p2.Fn11639
func Fn11639(m *base.Module, l0 int64) int32
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p6.Fn11673
func Fn11673(m *base.Module, l0 int64)
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p4.Fn11702
func Fn11702(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11713 github.com/goccy/linuxwasm2go/p6.Fn11713
func Fn11713(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11762 github.com/goccy/linuxwasm2go/p2.Fn11762
func Fn11762(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p6.Fn11770
func Fn11770(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p5.Fn11784
func Fn11784(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11788 github.com/goccy/linuxwasm2go/p5.Fn11788
func Fn11788(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11790 github.com/goccy/linuxwasm2go/p5.Fn11790
func Fn11790(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11795 github.com/goccy/linuxwasm2go/p5.Fn11795
func Fn11795(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11804 github.com/goccy/linuxwasm2go/p4.Fn11804
func Fn11804(m *base.Module, l0 int64)
//go:linkname Fn11805 github.com/goccy/linuxwasm2go/p6.Fn11805
func Fn11805(m *base.Module, l0 int64)
//go:linkname Fn11806 github.com/goccy/linuxwasm2go/p5.Fn11806
func Fn11806(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p4.Fn11817
func Fn11817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11837 github.com/goccy/linuxwasm2go/p4.Fn11837
func Fn11837(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11854 github.com/goccy/linuxwasm2go/p4.Fn11854
func Fn11854(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11859 github.com/goccy/linuxwasm2go/p5.Fn11859
func Fn11859(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11870 github.com/goccy/linuxwasm2go/p4.Fn11870
func Fn11870(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn11879 github.com/goccy/linuxwasm2go/p4.Fn11879
func Fn11879(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11887 github.com/goccy/linuxwasm2go/p5.Fn11887
func Fn11887(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11896 github.com/goccy/linuxwasm2go/p4.Fn11896
func Fn11896(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11905 github.com/goccy/linuxwasm2go/p4.Fn11905
func Fn11905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12122 github.com/goccy/linuxwasm2go/p4.Fn12122
func Fn12122(m *base.Module, l0 int64) int64
//go:linkname Fn12139 github.com/goccy/linuxwasm2go/p4.Fn12139
func Fn12139(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12227 github.com/goccy/linuxwasm2go/p4.Fn12227
func Fn12227(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12234 github.com/goccy/linuxwasm2go/p5.Fn12234
func Fn12234(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12236 github.com/goccy/linuxwasm2go/p5.Fn12236
func Fn12236(m *base.Module, l0 int64)
//go:linkname Fn12248 github.com/goccy/linuxwasm2go/p6.Fn12248
func Fn12248(m *base.Module, l0 int64)
//go:linkname Fn12287 github.com/goccy/linuxwasm2go/p1.Fn12287
func Fn12287(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12306 github.com/goccy/linuxwasm2go/p6.Fn12306
func Fn12306(m *base.Module, l0 int64)
//go:linkname Fn12309 github.com/goccy/linuxwasm2go/p6.Fn12309
func Fn12309(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12320 github.com/goccy/linuxwasm2go/p6.Fn12320
func Fn12320(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32) int32
//go:linkname Fn12321 github.com/goccy/linuxwasm2go/p5.Fn12321
func Fn12321(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12322 github.com/goccy/linuxwasm2go/p2.Fn12322
func Fn12322(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32
//go:linkname Fn12323 github.com/goccy/linuxwasm2go/p2.Fn12323
func Fn12323(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn12324 github.com/goccy/linuxwasm2go/p6.Fn12324
func Fn12324(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12325 github.com/goccy/linuxwasm2go/p6.Fn12325
func Fn12325(m *base.Module, l0 int64)
//go:linkname Fn12329 github.com/goccy/linuxwasm2go/p4.Fn12329
func Fn12329(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12332 github.com/goccy/linuxwasm2go/p4.Fn12332
func Fn12332(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64)
//go:linkname Fn12336 github.com/goccy/linuxwasm2go/p6.Fn12336
func Fn12336(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12346 github.com/goccy/linuxwasm2go/p4.Fn12346
func Fn12346(m *base.Module, l0 int64)
//go:linkname Fn12352 github.com/goccy/linuxwasm2go/p6.Fn12352
func Fn12352(m *base.Module, l0 int64)
//go:linkname Fn12355 github.com/goccy/linuxwasm2go/p4.Fn12355
func Fn12355(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12363 github.com/goccy/linuxwasm2go/p6.Fn12363
func Fn12363(m *base.Module, l0 int64)
//go:linkname Fn12367 github.com/goccy/linuxwasm2go/p5.Fn12367
func Fn12367(m *base.Module, l0 int64)
//go:linkname Fn12369 github.com/goccy/linuxwasm2go/p6.Fn12369
func Fn12369(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p6.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12382 github.com/goccy/linuxwasm2go/p4.Fn12382
func Fn12382(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12385 github.com/goccy/linuxwasm2go/p4.Fn12385
func Fn12385(m *base.Module, l0 int64)
//go:linkname Fn12386 github.com/goccy/linuxwasm2go/p5.Fn12386
func Fn12386(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12390 github.com/goccy/linuxwasm2go/p6.Fn12390
func Fn12390(m *base.Module, l0 int64)
//go:linkname Fn12403 github.com/goccy/linuxwasm2go/p5.Fn12403
func Fn12403(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p4.Fn12421
func Fn12421(m *base.Module, l0 int64)
//go:linkname Fn12423 github.com/goccy/linuxwasm2go/p1.Fn12423
func Fn12423(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn12426 github.com/goccy/linuxwasm2go/p1.Fn12426
func Fn12426(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p5.Fn12432
func Fn12432(m *base.Module, l0 int64)
//go:linkname Fn12440 github.com/goccy/linuxwasm2go/p5.Fn12440
func Fn12440(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12445 github.com/goccy/linuxwasm2go/p5.Fn12445
func Fn12445(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12448 github.com/goccy/linuxwasm2go/p4.Fn12448
func Fn12448(m *base.Module, l0 int64)
//go:linkname Fn12462 github.com/goccy/linuxwasm2go/p5.Fn12462
func Fn12462(m *base.Module, l0 int64)
//go:linkname Fn12471 github.com/goccy/linuxwasm2go/p6.Fn12471
func Fn12471(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12494 github.com/goccy/linuxwasm2go/p6.Fn12494
func Fn12494(m *base.Module, l0 int64)
//go:linkname Fn12501 github.com/goccy/linuxwasm2go/p5.Fn12501
func Fn12501(m *base.Module, l0 int64) int32
//go:linkname Fn12502 github.com/goccy/linuxwasm2go/p1.Fn12502
func Fn12502(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12518 github.com/goccy/linuxwasm2go/p2.Fn12518
func Fn12518(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p2.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12526 github.com/goccy/linuxwasm2go/p4.Fn12526
func Fn12526(m *base.Module, l0 int64)
//go:linkname Fn12527 github.com/goccy/linuxwasm2go/p5.Fn12527
func Fn12527(m *base.Module, l0 int64)
//go:linkname Fn12530 github.com/goccy/linuxwasm2go/p4.Fn12530
func Fn12530(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12531 github.com/goccy/linuxwasm2go/p5.Fn12531
func Fn12531(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12534 github.com/goccy/linuxwasm2go/p2.Fn12534
func Fn12534(m *base.Module, l0 int64)
//go:linkname Fn12548 github.com/goccy/linuxwasm2go/p5.Fn12548
func Fn12548(m *base.Module, l0 int64)
//go:linkname Fn12581 github.com/goccy/linuxwasm2go/p6.Fn12581
func Fn12581(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12593 github.com/goccy/linuxwasm2go/p4.Fn12593
func Fn12593(m *base.Module, l0 int64)
//go:linkname Fn12650 github.com/goccy/linuxwasm2go/p4.Fn12650
func Fn12650(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn12707 github.com/goccy/linuxwasm2go/p5.Fn12707
func Fn12707(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p2.Fn12723
func Fn12723(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12736 github.com/goccy/linuxwasm2go/p6.Fn12736
func Fn12736(m *base.Module, l0 int64)
//go:linkname Fn12741 github.com/goccy/linuxwasm2go/p6.Fn12741
func Fn12741(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12749 github.com/goccy/linuxwasm2go/p4.Fn12749
func Fn12749(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn12751 github.com/goccy/linuxwasm2go/p5.Fn12751
func Fn12751(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12753 github.com/goccy/linuxwasm2go/p5.Fn12753
func Fn12753(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn12758 github.com/goccy/linuxwasm2go/p5.Fn12758
func Fn12758(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn12763 github.com/goccy/linuxwasm2go/p4.Fn12763
func Fn12763(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12800 github.com/goccy/linuxwasm2go/p6.Fn12800
func Fn12800(m *base.Module) int32
//go:linkname Fn12819 github.com/goccy/linuxwasm2go/p4.Fn12819
func Fn12819(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12821 github.com/goccy/linuxwasm2go/p4.Fn12821
func Fn12821(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12822 github.com/goccy/linuxwasm2go/p4.Fn12822
func Fn12822(m *base.Module, l0 int64)
//go:linkname Fn12826 github.com/goccy/linuxwasm2go/p4.Fn12826
func Fn12826(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12838 github.com/goccy/linuxwasm2go/p6.Fn12838
func Fn12838(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12841 github.com/goccy/linuxwasm2go/p4.Fn12841
func Fn12841(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12850 github.com/goccy/linuxwasm2go/p4.Fn12850
func Fn12850(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12862 github.com/goccy/linuxwasm2go/p5.Fn12862
func Fn12862(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12863 github.com/goccy/linuxwasm2go/p6.Fn12863
func Fn12863(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12868 github.com/goccy/linuxwasm2go/p4.Fn12868
func Fn12868(m *base.Module, l0 int64) int32
//go:linkname Fn12871 github.com/goccy/linuxwasm2go/p2.Fn12871
func Fn12871(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12887 github.com/goccy/linuxwasm2go/p4.Fn12887
func Fn12887(m *base.Module, l0 int64)
//go:linkname Fn12894 github.com/goccy/linuxwasm2go/p4.Fn12894
func Fn12894(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12898 github.com/goccy/linuxwasm2go/p1.Fn12898
func Fn12898(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12901 github.com/goccy/linuxwasm2go/p4.Fn12901
func Fn12901(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12903 github.com/goccy/linuxwasm2go/p2.Fn12903
func Fn12903(m *base.Module, l0 int64) int64
//go:linkname Fn12912 github.com/goccy/linuxwasm2go/p6.Fn12912
func Fn12912(m *base.Module, l0 int64)
//go:linkname Fn12970 github.com/goccy/linuxwasm2go/p5.Fn12970
func Fn12970(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn13003 github.com/goccy/linuxwasm2go/p4.Fn13003
func Fn13003(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13023 github.com/goccy/linuxwasm2go/p4.Fn13023
func Fn13023(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13037 github.com/goccy/linuxwasm2go/p4.Fn13037
func Fn13037(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn13056 github.com/goccy/linuxwasm2go/p4.Fn13056
func Fn13056(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn13061 github.com/goccy/linuxwasm2go/p4.Fn13061
func Fn13061(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13063 github.com/goccy/linuxwasm2go/p4.Fn13063
func Fn13063(m *base.Module, l0 int64) int32
//go:linkname Fn13065 github.com/goccy/linuxwasm2go/p4.Fn13065
func Fn13065(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn13097 github.com/goccy/linuxwasm2go/p5.Fn13097
func Fn13097(m *base.Module, l0 int64)
//go:linkname Fn13139 github.com/goccy/linuxwasm2go/p5.Fn13139
func Fn13139(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13141 github.com/goccy/linuxwasm2go/p2.Fn13141
func Fn13141(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn13146 github.com/goccy/linuxwasm2go/p6.Fn13146
func Fn13146(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13153 github.com/goccy/linuxwasm2go/p5.Fn13153
func Fn13153(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13177 github.com/goccy/linuxwasm2go/p6.Fn13177
func Fn13177(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13198 github.com/goccy/linuxwasm2go/p5.Fn13198
func Fn13198(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p5.Fn13200
func Fn13200(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13201 github.com/goccy/linuxwasm2go/p4.Fn13201
func Fn13201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13202 github.com/goccy/linuxwasm2go/p6.Fn13202
func Fn13202(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13203 github.com/goccy/linuxwasm2go/p4.Fn13203
func Fn13203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn13204 github.com/goccy/linuxwasm2go/p6.Fn13204
func Fn13204(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13205 github.com/goccy/linuxwasm2go/p6.Fn13205
func Fn13205(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13211 github.com/goccy/linuxwasm2go/p6.Fn13211
func Fn13211(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13218 github.com/goccy/linuxwasm2go/p6.Fn13218
func Fn13218(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13220 github.com/goccy/linuxwasm2go/p5.Fn13220
func Fn13220(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13221 github.com/goccy/linuxwasm2go/p4.Fn13221
func Fn13221(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn13222 github.com/goccy/linuxwasm2go/p5.Fn13222
func Fn13222(m *base.Module, l0 int64) int32
//go:linkname Fn13229 github.com/goccy/linuxwasm2go/p6.Fn13229
func Fn13229(m *base.Module, l0 int64)
//go:linkname Fn13230 github.com/goccy/linuxwasm2go/p2.Fn13230
func Fn13230(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p5.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13241 github.com/goccy/linuxwasm2go/p6.Fn13241
func Fn13241(m *base.Module, l0 int64)
//go:linkname Fn13242 github.com/goccy/linuxwasm2go/p6.Fn13242
func Fn13242(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p4.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p6.Fn13248
func Fn13248(m *base.Module, l0 int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p5.Fn13249
func Fn13249(m *base.Module, l0 int64)
//go:linkname Fn13250 github.com/goccy/linuxwasm2go/p6.Fn13250
func Fn13250(m *base.Module, l0 int64)
//go:linkname Fn13260 github.com/goccy/linuxwasm2go/p4.Fn13260
func Fn13260(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13261 github.com/goccy/linuxwasm2go/p5.Fn13261
func Fn13261(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13262 github.com/goccy/linuxwasm2go/p6.Fn13262
func Fn13262(m *base.Module, l0 int64) int32
//go:linkname Fn13274 github.com/goccy/linuxwasm2go/p5.Fn13274
func Fn13274(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p6.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13293 github.com/goccy/linuxwasm2go/p6.Fn13293
func Fn13293(m *base.Module, l0 int64)
//go:linkname Fn13386 github.com/goccy/linuxwasm2go/p6.Fn13386
func Fn13386(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13410 github.com/goccy/linuxwasm2go/p6.Fn13410
func Fn13410(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13411 github.com/goccy/linuxwasm2go/p5.Fn13411
func Fn13411(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p4.Fn13414
func Fn13414(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn13421 github.com/goccy/linuxwasm2go/p6.Fn13421
func Fn13421(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13428 github.com/goccy/linuxwasm2go/p5.Fn13428
func Fn13428(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64)
//go:linkname Fn13442 github.com/goccy/linuxwasm2go/p5.Fn13442
func Fn13442(m *base.Module, l0 int64)
//go:linkname Fn13445 github.com/goccy/linuxwasm2go/p6.Fn13445
func Fn13445(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13454 github.com/goccy/linuxwasm2go/p4.Fn13454
func Fn13454(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13457 github.com/goccy/linuxwasm2go/p5.Fn13457
func Fn13457(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13458 github.com/goccy/linuxwasm2go/p4.Fn13458
func Fn13458(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn13464 github.com/goccy/linuxwasm2go/p6.Fn13464
func Fn13464(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13468 github.com/goccy/linuxwasm2go/p4.Fn13468
func Fn13468(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13470 github.com/goccy/linuxwasm2go/p5.Fn13470
func Fn13470(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn13472 github.com/goccy/linuxwasm2go/p6.Fn13472
func Fn13472(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13481 github.com/goccy/linuxwasm2go/p5.Fn13481
func Fn13481(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13482 github.com/goccy/linuxwasm2go/p2.Fn13482
func Fn13482(m *base.Module, l0 int64)
//go:linkname Fn13493 github.com/goccy/linuxwasm2go/p2.Fn13493
func Fn13493(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13496 github.com/goccy/linuxwasm2go/p4.Fn13496
func Fn13496(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn13497 github.com/goccy/linuxwasm2go/p4.Fn13497
func Fn13497(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13508 github.com/goccy/linuxwasm2go/p2.Fn13508
func Fn13508(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int32) int64
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p4.Fn13512
func Fn13512(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13516 github.com/goccy/linuxwasm2go/p5.Fn13516
func Fn13516(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13525 github.com/goccy/linuxwasm2go/p5.Fn13525
func Fn13525(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13527 github.com/goccy/linuxwasm2go/p6.Fn13527
func Fn13527(m *base.Module, l0 int64)
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p4.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13712 github.com/goccy/linuxwasm2go/p6.Fn13712
func Fn13712(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13724 github.com/goccy/linuxwasm2go/p6.Fn13724
func Fn13724(m *base.Module, l0 int64) int32
//go:linkname Fn13733 github.com/goccy/linuxwasm2go/p5.Fn13733
func Fn13733(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13736 github.com/goccy/linuxwasm2go/p2.Fn13736
func Fn13736(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32, l9 int64, l10 int32, l11 int64)
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p6.Fn13925
func Fn13925(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p6.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p5.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13931 github.com/goccy/linuxwasm2go/p4.Fn13931
func Fn13931(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13938 github.com/goccy/linuxwasm2go/p4.Fn13938
func Fn13938(m *base.Module, l0 int64) int64
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p4.Fn13957
func Fn13957(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13958 github.com/goccy/linuxwasm2go/p6.Fn13958
func Fn13958(m *base.Module, l0 int64)
//go:linkname Fn13959 github.com/goccy/linuxwasm2go/p4.Fn13959
func Fn13959(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13961 github.com/goccy/linuxwasm2go/p5.Fn13961
func Fn13961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13963 github.com/goccy/linuxwasm2go/p4.Fn13963
func Fn13963(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p4.Fn13965
func Fn13965(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13969 github.com/goccy/linuxwasm2go/p5.Fn13969
func Fn13969(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13970 github.com/goccy/linuxwasm2go/p6.Fn13970
func Fn13970(m *base.Module, l0 int64)
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p2.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13976 github.com/goccy/linuxwasm2go/p4.Fn13976
func Fn13976(m *base.Module, l0 int64)
//go:linkname Fn13983 github.com/goccy/linuxwasm2go/p4.Fn13983
func Fn13983(m *base.Module, l0 int64) int64
//go:linkname Fn13990 github.com/goccy/linuxwasm2go/p6.Fn13990
func Fn13990(m *base.Module, l0 int64)
//go:linkname Fn13996 github.com/goccy/linuxwasm2go/p5.Fn13996
func Fn13996(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14006 github.com/goccy/linuxwasm2go/p4.Fn14006
func Fn14006(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14008 github.com/goccy/linuxwasm2go/p5.Fn14008
func Fn14008(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14010 github.com/goccy/linuxwasm2go/p4.Fn14010
func Fn14010(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14014 github.com/goccy/linuxwasm2go/p5.Fn14014
func Fn14014(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p6.Fn14048
func Fn14048(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p4.Fn14049
func Fn14049(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14050 github.com/goccy/linuxwasm2go/p6.Fn14050
func Fn14050(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p2.Fn14051
func Fn14051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14054 github.com/goccy/linuxwasm2go/p4.Fn14054
func Fn14054(m *base.Module, l0 int64)
//go:linkname Fn14056 github.com/goccy/linuxwasm2go/p4.Fn14056
func Fn14056(m *base.Module, l0 int64)
//go:linkname Fn14058 github.com/goccy/linuxwasm2go/p4.Fn14058
func Fn14058(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p6.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p6.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14087 github.com/goccy/linuxwasm2go/p4.Fn14087
func Fn14087(m *base.Module, l0 int64) int32
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p4.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p6.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p6.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p6.Fn14095
func Fn14095(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn14096 github.com/goccy/linuxwasm2go/p6.Fn14096
func Fn14096(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn14113 github.com/goccy/linuxwasm2go/p5.Fn14113
func Fn14113(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14116 github.com/goccy/linuxwasm2go/p4.Fn14116
func Fn14116(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14117 github.com/goccy/linuxwasm2go/p6.Fn14117
func Fn14117(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p6.Fn14119
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p4.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14126 github.com/goccy/linuxwasm2go/p6.Fn14126
func Fn14126(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p6.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p6.Fn14140
func Fn14140(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14141 github.com/goccy/linuxwasm2go/p6.Fn14141
func Fn14141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p6.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14147 github.com/goccy/linuxwasm2go/p5.Fn14147
func Fn14147(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14150 github.com/goccy/linuxwasm2go/p5.Fn14150
func Fn14150(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14157 github.com/goccy/linuxwasm2go/p5.Fn14157
func Fn14157(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14161 github.com/goccy/linuxwasm2go/p4.Fn14161
func Fn14161(m *base.Module, l0 int64) int32
//go:linkname Fn14170 github.com/goccy/linuxwasm2go/p5.Fn14170
func Fn14170(m *base.Module, l0 int64) int32
//go:linkname Fn14172 github.com/goccy/linuxwasm2go/p5.Fn14172
func Fn14172(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p5.Fn14176
func Fn14176(m *base.Module, l0 int64)
//go:linkname Fn14177 github.com/goccy/linuxwasm2go/p4.Fn14177
func Fn14177(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p6.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14182 github.com/goccy/linuxwasm2go/p5.Fn14182
func Fn14182(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14185 github.com/goccy/linuxwasm2go/p5.Fn14185
func Fn14185(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn14188 github.com/goccy/linuxwasm2go/p4.Fn14188
func Fn14188(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14190 github.com/goccy/linuxwasm2go/p1.Fn14190
func Fn14190(m *base.Module, l0 int64) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p4.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14238 github.com/goccy/linuxwasm2go/p5.Fn14238
func Fn14238(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14245 github.com/goccy/linuxwasm2go/p5.Fn14245
func Fn14245(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn14259 github.com/goccy/linuxwasm2go/p2.Fn14259
func Fn14259(m *base.Module, l0 int64) int32
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p6.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14286 github.com/goccy/linuxwasm2go/p6.Fn14286
func Fn14286(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p4.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14292 github.com/goccy/linuxwasm2go/p4.Fn14292
func Fn14292(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn14293 github.com/goccy/linuxwasm2go/p5.Fn14293
func Fn14293(m *base.Module, l0 int64) int32
//go:linkname Fn14296 github.com/goccy/linuxwasm2go/p4.Fn14296
func Fn14296(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int64) int64
//go:linkname Fn14298 github.com/goccy/linuxwasm2go/p6.Fn14298
func Fn14298(m *base.Module, l0 int64) int64
//go:linkname Fn14299 github.com/goccy/linuxwasm2go/p6.Fn14299
func Fn14299(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14306 github.com/goccy/linuxwasm2go/p6.Fn14306
func Fn14306(m *base.Module, l0 int64)
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p2.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14339 github.com/goccy/linuxwasm2go/p4.Fn14339
func Fn14339(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14361 github.com/goccy/linuxwasm2go/p4.Fn14361
func Fn14361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14373 github.com/goccy/linuxwasm2go/p6.Fn14373
func Fn14373(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14402 github.com/goccy/linuxwasm2go/p4.Fn14402
func Fn14402(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int64
//go:linkname Fn14429 github.com/goccy/linuxwasm2go/p6.Fn14429
func Fn14429(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p0.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p0.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14436 github.com/goccy/linuxwasm2go/p5.Fn14436
func Fn14436(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p6.Fn14438
func Fn14438(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p0.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p6.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p5.Fn14442
func Fn14442(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14444 github.com/goccy/linuxwasm2go/p0.Fn14444
func Fn14444(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14445 github.com/goccy/linuxwasm2go/p5.Fn14445
func Fn14445(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p0.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p0.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14451 github.com/goccy/linuxwasm2go/p6.Fn14451
func Fn14451(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14452 github.com/goccy/linuxwasm2go/p6.Fn14452
func Fn14452(m *base.Module, l0 int64)
//go:linkname Fn14454 github.com/goccy/linuxwasm2go/p6.Fn14454
func Fn14454(m *base.Module, l0 int64)
//go:linkname Fn14457 github.com/goccy/linuxwasm2go/p6.Fn14457
func Fn14457(m *base.Module, l0 int64) int64
//go:linkname Fn14458 github.com/goccy/linuxwasm2go/p6.Fn14458
func Fn14458(m *base.Module, l0 int64) int64
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p6.Fn14459
func Fn14459(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p6.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p6.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14463 github.com/goccy/linuxwasm2go/p6.Fn14463
func Fn14463(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14465 github.com/goccy/linuxwasm2go/p5.Fn14465
func Fn14465(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn14466 github.com/goccy/linuxwasm2go/p5.Fn14466
func Fn14466(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p5.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p6.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p5.Fn14469
func Fn14469(m *base.Module, l0 int64)
//go:linkname Fn14470 github.com/goccy/linuxwasm2go/p6.Fn14470
func Fn14470(m *base.Module, l0 int64)
//go:linkname Fn14474 github.com/goccy/linuxwasm2go/p6.Fn14474
func Fn14474(m *base.Module, l0 int64) int32
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p6.Fn14475
func Fn14475(m *base.Module, l0 int64)
//go:linkname Fn14476 github.com/goccy/linuxwasm2go/p6.Fn14476
func Fn14476(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14484 github.com/goccy/linuxwasm2go/p6.Fn14484
func Fn14484(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p0.Fn14493
func Fn14493(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14494 github.com/goccy/linuxwasm2go/p0.Fn14494
func Fn14494(m *base.Module, l0 int64)
//go:linkname Fn14496 github.com/goccy/linuxwasm2go/p5.Fn14496
func Fn14496(m *base.Module, l0 int64) int64
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p4.Fn14497
func Fn14497(m *base.Module, l0 int64) int64
//go:linkname Fn14498 github.com/goccy/linuxwasm2go/p0.Fn14498
func Fn14498(m *base.Module, l0 int64) int32
//go:linkname Fn14512 github.com/goccy/linuxwasm2go/p0.Fn14512
func Fn14512(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14513 github.com/goccy/linuxwasm2go/p0.Fn14513
func Fn14513(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14514 github.com/goccy/linuxwasm2go/p0.Fn14514
func Fn14514(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14515 github.com/goccy/linuxwasm2go/p0.Fn14515
func Fn14515(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p5.Fn14518
func Fn14518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p0.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p0.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14524 github.com/goccy/linuxwasm2go/p4.Fn14524
func Fn14524(m *base.Module, l0 int64)
//go:linkname Fn14529 github.com/goccy/linuxwasm2go/p0.Fn14529
func Fn14529(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14534 github.com/goccy/linuxwasm2go/p0.Fn14534
func Fn14534(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14535 github.com/goccy/linuxwasm2go/p6.Fn14535
func Fn14535(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p5.Fn14538
func Fn14538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14539 github.com/goccy/linuxwasm2go/p0.Fn14539
func Fn14539(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p5.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14541 github.com/goccy/linuxwasm2go/p6.Fn14541
func Fn14541(m *base.Module, l0 int64) int32
//go:linkname Fn14542 github.com/goccy/linuxwasm2go/p6.Fn14542
func Fn14542(m *base.Module, l0 int32)
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p0.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p0.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p4.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14550 github.com/goccy/linuxwasm2go/p6.Fn14550
func Fn14550(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14551 github.com/goccy/linuxwasm2go/p4.Fn14551
func Fn14551(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14552 github.com/goccy/linuxwasm2go/p6.Fn14552
func Fn14552(m *base.Module, l0 int64) int64
//go:linkname Fn14553 github.com/goccy/linuxwasm2go/p6.Fn14553
func Fn14553(m *base.Module, l0 int64) int64
//go:linkname Fn14555 github.com/goccy/linuxwasm2go/p6.Fn14555
func Fn14555(m *base.Module, l0 int64) int64
//go:linkname Fn14556 github.com/goccy/linuxwasm2go/p6.Fn14556
func Fn14556(m *base.Module, l0 int64) int64
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p4.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p4.Fn14563
func Fn14563(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn14564 github.com/goccy/linuxwasm2go/p5.Fn14564
func Fn14564(m *base.Module, l0 int32) int64
//go:linkname Fn14565 github.com/goccy/linuxwasm2go/p4.Fn14565
func Fn14565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn14567 github.com/goccy/linuxwasm2go/p6.Fn14567
func Fn14567(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p0.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14571 github.com/goccy/linuxwasm2go/p6.Fn14571
func Fn14571(m *base.Module, l0 int64) int64
//go:linkname Fn14572 github.com/goccy/linuxwasm2go/p6.Fn14572
func Fn14572(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14573 github.com/goccy/linuxwasm2go/p6.Fn14573
func Fn14573(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14574 github.com/goccy/linuxwasm2go/p6.Fn14574
func Fn14574(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14575 github.com/goccy/linuxwasm2go/p6.Fn14575
func Fn14575(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14577 github.com/goccy/linuxwasm2go/p6.Fn14577
func Fn14577(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p6.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p6.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14583 github.com/goccy/linuxwasm2go/p6.Fn14583
func Fn14583(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14584 github.com/goccy/linuxwasm2go/p4.Fn14584
func Fn14584(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14590 github.com/goccy/linuxwasm2go/p6.Fn14590
func Fn14590(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14591 github.com/goccy/linuxwasm2go/p6.Fn14591
func Fn14591(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn14593 github.com/goccy/linuxwasm2go/p5.Fn14593
func Fn14593(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14595 github.com/goccy/linuxwasm2go/p6.Fn14595
func Fn14595(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14596 github.com/goccy/linuxwasm2go/p6.Fn14596
func Fn14596(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p0.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p0.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14610 github.com/goccy/linuxwasm2go/p0.Fn14610
func Fn14610(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14611 github.com/goccy/linuxwasm2go/p2.Fn14611
func Fn14611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p5.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p0.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14625 github.com/goccy/linuxwasm2go/p5.Fn14625
func Fn14625(m *base.Module, l0 int64)
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p6.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14629 github.com/goccy/linuxwasm2go/p6.Fn14629
func Fn14629(m *base.Module, l0 int64)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p5.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14632 github.com/goccy/linuxwasm2go/p4.Fn14632
func Fn14632(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p5.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14635 github.com/goccy/linuxwasm2go/p0.Fn14635
func Fn14635(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14640 github.com/goccy/linuxwasm2go/p6.Fn14640
func Fn14640(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn14641 github.com/goccy/linuxwasm2go/p0.Fn14641
func Fn14641(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p6.Fn14643
func Fn14643(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14644 github.com/goccy/linuxwasm2go/p6.Fn14644
func Fn14644(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p5.Fn14645
func Fn14645(m *base.Module, l0 int64)
//go:linkname Fn14647 github.com/goccy/linuxwasm2go/p6.Fn14647
func Fn14647(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn14648 github.com/goccy/linuxwasm2go/p5.Fn14648
func Fn14648(m *base.Module, l0 int64)
//go:linkname Fn15695 github.com/goccy/linuxwasm2go/p2.Fn15695
func Fn15695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15702 github.com/goccy/linuxwasm2go/p2.Fn15702
func Fn15702(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15703 github.com/goccy/linuxwasm2go/p2.Fn15703
func Fn15703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15704 github.com/goccy/linuxwasm2go/p1.Fn15704
func Fn15704(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn15713 github.com/goccy/linuxwasm2go/p4.Fn15713
func Fn15713(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15720 github.com/goccy/linuxwasm2go/p5.Fn15720
func Fn15720(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn15745 github.com/goccy/linuxwasm2go/p4.Fn15745
func Fn15745(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15747 github.com/goccy/linuxwasm2go/p4.Fn15747
func Fn15747(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p4.Fn15752
func Fn15752(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15757 github.com/goccy/linuxwasm2go/p4.Fn15757
func Fn15757(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p6.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p4.Fn15804
func Fn15804(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15810 github.com/goccy/linuxwasm2go/p4.Fn15810
func Fn15810(m *base.Module, l0 int64)
//go:linkname Fn15811 github.com/goccy/linuxwasm2go/p2.Fn15811
func Fn15811(m *base.Module, l0 int64)
//go:linkname Fn15833 github.com/goccy/linuxwasm2go/p1.Fn15833
func Fn15833(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn15839 github.com/goccy/linuxwasm2go/p1.Fn15839
func Fn15839(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15926 github.com/goccy/linuxwasm2go/p4.Fn15926
func Fn15926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32)
