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
//go:linkname Fn154 github.com/goccy/linuxwasm2go/p6.Fn154
func Fn154(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn202 github.com/goccy/linuxwasm2go/p6.Fn202
func Fn202(m *base.Module, l0 int32) int32
//go:linkname Fn204 github.com/goccy/linuxwasm2go/p6.Fn204
func Fn204(m *base.Module, l0 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p0.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p0.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p6.Fn217
func Fn217(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p0.Fn218
func Fn218(m *base.Module, l0 int64)
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p0.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p0.Fn226
func Fn226(m *base.Module, l0 int64)
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p6.Fn237
func Fn237(m *base.Module, l0 int64) int64
//go:linkname Fn239 github.com/goccy/linuxwasm2go/p1.Fn239
func Fn239(m *base.Module, l0 int64) int32
//go:linkname Fn240 github.com/goccy/linuxwasm2go/p6.Fn240
func Fn240(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p6.Fn254
func Fn254(m *base.Module, l0 int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p6.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn262 github.com/goccy/linuxwasm2go/p6.Fn262
func Fn262(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p0.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p0.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn276 github.com/goccy/linuxwasm2go/p4.Fn276
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int64) int32
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p4.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p0.Fn286
func Fn286(m *base.Module, l0 int64)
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
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p3.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn355 github.com/goccy/linuxwasm2go/p6.Fn355
func Fn355(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p0.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p0.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn360 github.com/goccy/linuxwasm2go/p0.Fn360
func Fn360(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p0.Fn362
func Fn362(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn366 github.com/goccy/linuxwasm2go/p6.Fn366
func Fn366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn372 github.com/goccy/linuxwasm2go/p0.Fn372
func Fn372(m *base.Module, l0 int64)
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p0.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn386 github.com/goccy/linuxwasm2go/p0.Fn386
func Fn386(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p0.Fn397
func Fn397(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p0.Fn398
func Fn398(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn399 github.com/goccy/linuxwasm2go/p6.Fn399
func Fn399(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p0.Fn402
func Fn402(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p0.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn407 github.com/goccy/linuxwasm2go/p0.Fn407
func Fn407(m *base.Module, l0 int64)
//go:linkname Fn409 github.com/goccy/linuxwasm2go/p0.Fn409
func Fn409(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn418 github.com/goccy/linuxwasm2go/p0.Fn418
func Fn418(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn419 github.com/goccy/linuxwasm2go/p0.Fn419
func Fn419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn422 github.com/goccy/linuxwasm2go/p0.Fn422
func Fn422(m *base.Module, l0 int64)
//go:linkname Fn492 github.com/goccy/linuxwasm2go/p0.Fn492
func Fn492(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn496 github.com/goccy/linuxwasm2go/p0.Fn496
func Fn496(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn497 github.com/goccy/linuxwasm2go/p0.Fn497
func Fn497(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn498 github.com/goccy/linuxwasm2go/p0.Fn498
func Fn498(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn499 github.com/goccy/linuxwasm2go/p0.Fn499
func Fn499(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn500 github.com/goccy/linuxwasm2go/p0.Fn500
func Fn500(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn503 github.com/goccy/linuxwasm2go/p0.Fn503
func Fn503(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn504 github.com/goccy/linuxwasm2go/p0.Fn504
func Fn504(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn505 github.com/goccy/linuxwasm2go/p0.Fn505
func Fn505(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn506 github.com/goccy/linuxwasm2go/p0.Fn506
func Fn506(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn511 github.com/goccy/linuxwasm2go/p4.Fn511
func Fn511(m *base.Module, l0 int64)
//go:linkname Fn516 github.com/goccy/linuxwasm2go/p3.Fn516
func Fn516(m *base.Module, l0 int64)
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
//go:linkname Fn542 github.com/goccy/linuxwasm2go/p3.Fn542
func Fn542(m *base.Module, l0 int64)
//go:linkname Fn548 github.com/goccy/linuxwasm2go/p0.Fn548
func Fn548(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn554 github.com/goccy/linuxwasm2go/p6.Fn554
func Fn554(m *base.Module, l0 int64)
//go:linkname Fn566 github.com/goccy/linuxwasm2go/p6.Fn566
func Fn566(m *base.Module, l0 int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p3.Fn567
func Fn567(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p6.Fn568
func Fn568(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p0.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p0.Fn597
func Fn597(m *base.Module, l0 int64)
//go:linkname Fn602 github.com/goccy/linuxwasm2go/p6.Fn602
func Fn602(m *base.Module, l0 int64) int64
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p6.Fn607
func Fn607(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn609 github.com/goccy/linuxwasm2go/p6.Fn609
func Fn609(m *base.Module, l0 int32) int64
//go:linkname Fn611 github.com/goccy/linuxwasm2go/p0.Fn611
func Fn611(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn615 github.com/goccy/linuxwasm2go/p6.Fn615
func Fn615(m *base.Module, l0 int64) int32
//go:linkname Fn616 github.com/goccy/linuxwasm2go/p6.Fn616
func Fn616(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p0.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p0.Fn627
func Fn627(m *base.Module)
//go:linkname Fn675 github.com/goccy/linuxwasm2go/p6.Fn675
func Fn675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn678 github.com/goccy/linuxwasm2go/p6.Fn678
func Fn678(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn680 github.com/goccy/linuxwasm2go/p6.Fn680
func Fn680(m *base.Module, l0 int64)
//go:linkname Fn681 github.com/goccy/linuxwasm2go/p6.Fn681
func Fn681(m *base.Module, l0 int64)
//go:linkname Fn691 github.com/goccy/linuxwasm2go/p0.Fn691
func Fn691(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn702 github.com/goccy/linuxwasm2go/p6.Fn702
func Fn702(m *base.Module, l0 int64)
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p4.Fn703
func Fn703(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn710 github.com/goccy/linuxwasm2go/p0.Fn710
func Fn710(m *base.Module, l0 int64)
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p6.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn717 github.com/goccy/linuxwasm2go/p6.Fn717
func Fn717(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p0.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn722 github.com/goccy/linuxwasm2go/p6.Fn722
func Fn722(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn723 github.com/goccy/linuxwasm2go/p6.Fn723
func Fn723(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p0.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn729 github.com/goccy/linuxwasm2go/p0.Fn729
func Fn729(m *base.Module, l0 int64)
//go:linkname Fn735 github.com/goccy/linuxwasm2go/p4.Fn735
func Fn735(m *base.Module, l0 int64) int32
//go:linkname Fn759 github.com/goccy/linuxwasm2go/p6.Fn759
func Fn759(m *base.Module)
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p0.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn769 github.com/goccy/linuxwasm2go/p0.Fn769
func Fn769(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn772 github.com/goccy/linuxwasm2go/p0.Fn772
func Fn772(m *base.Module, l0 int64)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p6.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn786 github.com/goccy/linuxwasm2go/p6.Fn786
func Fn786(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn795 github.com/goccy/linuxwasm2go/p0.Fn795
func Fn795(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn796 github.com/goccy/linuxwasm2go/p0.Fn796
func Fn796(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p0.Fn797
func Fn797(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn799 github.com/goccy/linuxwasm2go/p6.Fn799
func Fn799(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn800 github.com/goccy/linuxwasm2go/p0.Fn800
func Fn800(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p0.Fn802
func Fn802(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p0.Fn805
func Fn805(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn806 github.com/goccy/linuxwasm2go/p0.Fn806
func Fn806(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn807 github.com/goccy/linuxwasm2go/p0.Fn807
func Fn807(m *base.Module, l0 int64)
//go:linkname Fn810 github.com/goccy/linuxwasm2go/p0.Fn810
func Fn810(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p0.Fn811
func Fn811(m *base.Module)
//go:linkname Fn812 github.com/goccy/linuxwasm2go/p6.Fn812
func Fn812(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn819 github.com/goccy/linuxwasm2go/p0.Fn819
func Fn819(m *base.Module, l0 int64)
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p0.Fn820
func Fn820(m *base.Module, l0 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p0.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p0.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn826 github.com/goccy/linuxwasm2go/p0.Fn826
func Fn826(m *base.Module, l0 int64) int64
//go:linkname Fn829 github.com/goccy/linuxwasm2go/p0.Fn829
func Fn829(m *base.Module, l0 int32)
//go:linkname Fn852 github.com/goccy/linuxwasm2go/p3.Fn852
func Fn852(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn861 github.com/goccy/linuxwasm2go/p4.Fn861
func Fn861(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p0.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn901 github.com/goccy/linuxwasm2go/p4.Fn901
func Fn901(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn913 github.com/goccy/linuxwasm2go/p4.Fn913
func Fn913(m *base.Module, l0 int64) int32
//go:linkname Fn951 github.com/goccy/linuxwasm2go/p0.Fn951
func Fn951(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p2.Fn984
func Fn984(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p6.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1011 github.com/goccy/linuxwasm2go/p4.Fn1011
func Fn1011(m *base.Module)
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
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p6.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p0.Fn1080
func Fn1080(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn1091 github.com/goccy/linuxwasm2go/p4.Fn1091
func Fn1091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn1092 github.com/goccy/linuxwasm2go/p4.Fn1092
func Fn1092(m *base.Module, l0 int64)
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
//go:linkname Fn1120 github.com/goccy/linuxwasm2go/p6.Fn1120
func Fn1120(m *base.Module, l0 int64) int32
//go:linkname Fn1123 github.com/goccy/linuxwasm2go/p6.Fn1123
func Fn1123(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p2.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1125 github.com/goccy/linuxwasm2go/p6.Fn1125
func Fn1125(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1126 github.com/goccy/linuxwasm2go/p0.Fn1126
func Fn1126(m *base.Module)
//go:linkname Fn1127 github.com/goccy/linuxwasm2go/p6.Fn1127
func Fn1127(m *base.Module) int32
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p0.Fn1128
func Fn1128(m *base.Module)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p0.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p0.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p0.Fn1143
func Fn1143(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1146 github.com/goccy/linuxwasm2go/p0.Fn1146
func Fn1146(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1149 github.com/goccy/linuxwasm2go/p6.Fn1149
func Fn1149(m *base.Module, l0 int64)
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p0.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p0.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1167 github.com/goccy/linuxwasm2go/p6.Fn1167
func Fn1167(m *base.Module) int32
//go:linkname Fn1168 github.com/goccy/linuxwasm2go/p0.Fn1168
func Fn1168(m *base.Module, l0 int32)
//go:linkname Fn1171 github.com/goccy/linuxwasm2go/p0.Fn1171
func Fn1171(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p0.Fn1183
func Fn1183(m *base.Module, l0 int64)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p0.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1186 github.com/goccy/linuxwasm2go/p0.Fn1186
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p0.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1203 github.com/goccy/linuxwasm2go/p4.Fn1203
func Fn1203(m *base.Module, l0 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p0.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1213 github.com/goccy/linuxwasm2go/p6.Fn1213
func Fn1213(m *base.Module)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p6.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1215 github.com/goccy/linuxwasm2go/p6.Fn1215
func Fn1215(m *base.Module) int32
//go:linkname Fn1224 github.com/goccy/linuxwasm2go/p0.Fn1224
func Fn1224(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1225 github.com/goccy/linuxwasm2go/p6.Fn1225
func Fn1225(m *base.Module) int64
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p0.Fn1229
func Fn1229(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p0.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1239 github.com/goccy/linuxwasm2go/p0.Fn1239
func Fn1239(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p0.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1244 github.com/goccy/linuxwasm2go/p0.Fn1244
func Fn1244(m *base.Module, l0 int64) int64
//go:linkname Fn1249 github.com/goccy/linuxwasm2go/p6.Fn1249
func Fn1249(m *base.Module, l0 int32) int64
//go:linkname Fn1255 github.com/goccy/linuxwasm2go/p2.Fn1255
func Fn1255(m *base.Module, l0 int64) int32
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p3.Fn1258
func Fn1258(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p2.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p6.Fn1289
func Fn1289(m *base.Module, l0 int64)
//go:linkname Fn1291 github.com/goccy/linuxwasm2go/p6.Fn1291
func Fn1291(m *base.Module, l0 int64)
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p6.Fn1292
func Fn1292(m *base.Module, l0 int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p0.Fn1297
func Fn1297(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1298 github.com/goccy/linuxwasm2go/p6.Fn1298
func Fn1298(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p6.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1302 github.com/goccy/linuxwasm2go/p0.Fn1302
func Fn1302(m *base.Module)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p6.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1307 github.com/goccy/linuxwasm2go/p4.Fn1307
func Fn1307(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn1316 github.com/goccy/linuxwasm2go/p6.Fn1316
func Fn1316(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p4.Fn1323
func Fn1323(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p4.Fn1324
func Fn1324(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1325 github.com/goccy/linuxwasm2go/p6.Fn1325
func Fn1325(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p6.Fn1346
func Fn1346(m *base.Module, l0 int64) int64
//go:linkname Fn1347 github.com/goccy/linuxwasm2go/p6.Fn1347
func Fn1347(m *base.Module, l0 int64) int64
//go:linkname Fn1349 github.com/goccy/linuxwasm2go/p6.Fn1349
func Fn1349(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1350 github.com/goccy/linuxwasm2go/p6.Fn1350
func Fn1350(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p0.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p0.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1360 github.com/goccy/linuxwasm2go/p0.Fn1360
func Fn1360(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p0.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1363 github.com/goccy/linuxwasm2go/p0.Fn1363
func Fn1363(m *base.Module, l0 int64)
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p0.Fn1364
func Fn1364(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p0.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1368 github.com/goccy/linuxwasm2go/p6.Fn1368
func Fn1368(m *base.Module, l0 int64) int32
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p1.Fn1371
func Fn1371(m *base.Module, l0 int32)
//go:linkname Fn1377 github.com/goccy/linuxwasm2go/p6.Fn1377
func Fn1377(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1379 github.com/goccy/linuxwasm2go/p4.Fn1379
func Fn1379(m *base.Module)
//go:linkname Fn1381 github.com/goccy/linuxwasm2go/p0.Fn1381
func Fn1381(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p0.Fn1382
func Fn1382(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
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
//go:linkname Fn1392 github.com/goccy/linuxwasm2go/p0.Fn1392
func Fn1392(m *base.Module, l0 int64) int64
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p4.Fn1395
func Fn1395(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p0.Fn1396
func Fn1396(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p0.Fn1397
func Fn1397(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p0.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1410 github.com/goccy/linuxwasm2go/p0.Fn1410
func Fn1410(m *base.Module, l0 int64)
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p0.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p0.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p0.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p0.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1425 github.com/goccy/linuxwasm2go/p6.Fn1425
func Fn1425(m *base.Module) int64
//go:linkname Fn1429 github.com/goccy/linuxwasm2go/p3.Fn1429
func Fn1429(m *base.Module, l0 int32)
//go:linkname Fn1436 github.com/goccy/linuxwasm2go/p0.Fn1436
func Fn1436(m *base.Module, l0 int32) int32
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p6.Fn1439
func Fn1439(m *base.Module, l0 int64)
//go:linkname Fn1442 github.com/goccy/linuxwasm2go/p6.Fn1442
func Fn1442(m *base.Module) int64
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p4.Fn1454
func Fn1454(m *base.Module, l0 int32)
//go:linkname Fn1497 github.com/goccy/linuxwasm2go/p6.Fn1497
func Fn1497(m *base.Module, l0 int64) int64
//go:linkname Fn1500 github.com/goccy/linuxwasm2go/p6.Fn1500
func Fn1500(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1501 github.com/goccy/linuxwasm2go/p6.Fn1501
func Fn1501(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p0.Fn1517
func Fn1517(m *base.Module, l0 int64)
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
//go:linkname Fn1640 github.com/goccy/linuxwasm2go/p0.Fn1640
func Fn1640(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn1649 github.com/goccy/linuxwasm2go/p0.Fn1649
func Fn1649(m *base.Module, l0 int64) int32
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p0.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1660 github.com/goccy/linuxwasm2go/p0.Fn1660
func Fn1660(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32) int64
//go:linkname Fn1672 github.com/goccy/linuxwasm2go/p0.Fn1672
func Fn1672(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32) int32
//go:linkname Fn1675 github.com/goccy/linuxwasm2go/p0.Fn1675
func Fn1675(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p6.Fn1678
func Fn1678(m *base.Module)
//go:linkname Fn1679 github.com/goccy/linuxwasm2go/p6.Fn1679
func Fn1679(m *base.Module) int32
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p0.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1684 github.com/goccy/linuxwasm2go/p6.Fn1684
func Fn1684(m *base.Module, l0 int64)
//go:linkname Fn1685 github.com/goccy/linuxwasm2go/p4.Fn1685
func Fn1685(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1686 github.com/goccy/linuxwasm2go/p4.Fn1686
func Fn1686(m *base.Module, l0 int64) int32
//go:linkname Fn1687 github.com/goccy/linuxwasm2go/p3.Fn1687
func Fn1687(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p3.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1708 github.com/goccy/linuxwasm2go/p3.Fn1708
func Fn1708(m *base.Module, l0 int64) int32
//go:linkname Fn1713 github.com/goccy/linuxwasm2go/p2.Fn1713
func Fn1713(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p4.Fn1716
func Fn1716(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p4.Fn1724
func Fn1724(m *base.Module, l0 int64)
//go:linkname Fn1736 github.com/goccy/linuxwasm2go/p4.Fn1736
func Fn1736(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p3.Fn1797
func Fn1797(m *base.Module, l0 int64)
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p0.Fn1801
func Fn1801(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p0.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1880 github.com/goccy/linuxwasm2go/p6.Fn1880
func Fn1880(m *base.Module, l0 int64) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p0.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p6.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p0.Fn1925
func Fn1925(m *base.Module, l0 int64)
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p6.Fn1927
func Fn1927(m *base.Module, l0 int64)
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p0.Fn1930
func Fn1930(m *base.Module, l0 int64)
//go:linkname Fn1969 github.com/goccy/linuxwasm2go/p0.Fn1969
func Fn1969(m *base.Module, l0 int64)
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p6.Fn1971
func Fn1971(m *base.Module, l0 int64) int32
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p6.Fn1973
func Fn1973(m *base.Module, l0 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p0.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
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
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p0.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1999 github.com/goccy/linuxwasm2go/p3.Fn1999
func Fn1999(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2008 github.com/goccy/linuxwasm2go/p4.Fn2008
func Fn2008(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p3.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p4.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2021 github.com/goccy/linuxwasm2go/p0.Fn2021
func Fn2021(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2033 github.com/goccy/linuxwasm2go/p0.Fn2033
func Fn2033(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2034 github.com/goccy/linuxwasm2go/p0.Fn2034
func Fn2034(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2040 github.com/goccy/linuxwasm2go/p0.Fn2040
func Fn2040(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2054 github.com/goccy/linuxwasm2go/p3.Fn2054
func Fn2054(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p0.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2066 github.com/goccy/linuxwasm2go/p4.Fn2066
func Fn2066(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p0.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p4.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2074 github.com/goccy/linuxwasm2go/p6.Fn2074
func Fn2074(m *base.Module, l0 int64)
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p0.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p4.Fn2092
func Fn2092(m *base.Module, l0 int64)
//go:linkname Fn2097 github.com/goccy/linuxwasm2go/p4.Fn2097
func Fn2097(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p0.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p0.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2100 github.com/goccy/linuxwasm2go/p0.Fn2100
func Fn2100(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p0.Fn2102
func Fn2102(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p0.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2106 github.com/goccy/linuxwasm2go/p0.Fn2106
func Fn2106(m *base.Module)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p0.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p0.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p0.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p0.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2122 github.com/goccy/linuxwasm2go/p6.Fn2122
func Fn2122(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p4.Fn2124
func Fn2124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p6.Fn2126
func Fn2126(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p4.Fn2128
func Fn2128(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2129 github.com/goccy/linuxwasm2go/p6.Fn2129
func Fn2129(m *base.Module, l0 int64)
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p3.Fn2148
func Fn2148(m *base.Module, l0 int64)
//go:linkname Fn2153 github.com/goccy/linuxwasm2go/p0.Fn2153
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32) int64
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
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p6.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2253 github.com/goccy/linuxwasm2go/p4.Fn2253
func Fn2253(m *base.Module, l0 int64) int32
//go:linkname Fn2261 github.com/goccy/linuxwasm2go/p6.Fn2261
func Fn2261(m *base.Module, l0 int64) int64
//go:linkname Fn2280 github.com/goccy/linuxwasm2go/p4.Fn2280
func Fn2280(m *base.Module, l0 int64) int32
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p6.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p0.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p0.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2330 github.com/goccy/linuxwasm2go/p2.Fn2330
func Fn2330(m *base.Module, l0 int64) int32
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p3.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p3.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2334 github.com/goccy/linuxwasm2go/p0.Fn2334
func Fn2334(m *base.Module, l0 int64) int32
//go:linkname Fn2340 github.com/goccy/linuxwasm2go/p6.Fn2340
func Fn2340(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p0.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2351 github.com/goccy/linuxwasm2go/p0.Fn2351
func Fn2351(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p0.Fn2364
func Fn2364(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2373 github.com/goccy/linuxwasm2go/p6.Fn2373
func Fn2373(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2374 github.com/goccy/linuxwasm2go/p6.Fn2374
func Fn2374(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2394 github.com/goccy/linuxwasm2go/p6.Fn2394
func Fn2394(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2398 github.com/goccy/linuxwasm2go/p0.Fn2398
func Fn2398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2400 github.com/goccy/linuxwasm2go/p6.Fn2400
func Fn2400(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p4.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2417 github.com/goccy/linuxwasm2go/p0.Fn2417
func Fn2417(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p0.Fn2421
func Fn2421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2426 github.com/goccy/linuxwasm2go/p6.Fn2426
func Fn2426(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2428 github.com/goccy/linuxwasm2go/p4.Fn2428
func Fn2428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2433 github.com/goccy/linuxwasm2go/p6.Fn2433
func Fn2433(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2434 github.com/goccy/linuxwasm2go/p4.Fn2434
func Fn2434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p0.Fn2436
func Fn2436(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p0.Fn2438
func Fn2438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p4.Fn2447
func Fn2447(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p0.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p0.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2457 github.com/goccy/linuxwasm2go/p0.Fn2457
func Fn2457(m *base.Module, l0 int64)
//go:linkname Fn2469 github.com/goccy/linuxwasm2go/p6.Fn2469
func Fn2469(m *base.Module, l0 int64)
//go:linkname Fn2477 github.com/goccy/linuxwasm2go/p6.Fn2477
func Fn2477(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p0.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2493 github.com/goccy/linuxwasm2go/p6.Fn2493
func Fn2493(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p0.Fn2500
func Fn2500(m *base.Module, l0 int64)
//go:linkname Fn2501 github.com/goccy/linuxwasm2go/p6.Fn2501
func Fn2501(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2502 github.com/goccy/linuxwasm2go/p0.Fn2502
func Fn2502(m *base.Module, l0 int64)
//go:linkname Fn2503 github.com/goccy/linuxwasm2go/p0.Fn2503
func Fn2503(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p4.Fn2513
func Fn2513(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2514 github.com/goccy/linuxwasm2go/p3.Fn2514
func Fn2514(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2518 github.com/goccy/linuxwasm2go/p6.Fn2518
func Fn2518(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2527 github.com/goccy/linuxwasm2go/p0.Fn2527
func Fn2527(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2528 github.com/goccy/linuxwasm2go/p0.Fn2528
func Fn2528(m *base.Module, l0 int64) int32
//go:linkname Fn2537 github.com/goccy/linuxwasm2go/p0.Fn2537
func Fn2537(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2538 github.com/goccy/linuxwasm2go/p0.Fn2538
func Fn2538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn2540 github.com/goccy/linuxwasm2go/p0.Fn2540
func Fn2540(m *base.Module, l0 int64) int32
//go:linkname Fn2548 github.com/goccy/linuxwasm2go/p0.Fn2548
func Fn2548(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn2562 github.com/goccy/linuxwasm2go/p4.Fn2562
func Fn2562(m *base.Module, l0 int64) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p0.Fn2564
func Fn2564(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p0.Fn2567
func Fn2567(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2569 github.com/goccy/linuxwasm2go/p3.Fn2569
func Fn2569(m *base.Module, l0 int64) int64
//go:linkname Fn2576 github.com/goccy/linuxwasm2go/p6.Fn2576
func Fn2576(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2582 github.com/goccy/linuxwasm2go/p0.Fn2582
func Fn2582(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p0.Fn2599
func Fn2599(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2604 github.com/goccy/linuxwasm2go/p3.Fn2604
func Fn2604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p0.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2608 github.com/goccy/linuxwasm2go/p0.Fn2608
func Fn2608(m *base.Module, l0 int64)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p0.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2621 github.com/goccy/linuxwasm2go/p0.Fn2621
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p0.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2634 github.com/goccy/linuxwasm2go/p6.Fn2634
func Fn2634(m *base.Module, l0 int64)
//go:linkname Fn2648 github.com/goccy/linuxwasm2go/p0.Fn2648
func Fn2648(m *base.Module, l0 int64)
//go:linkname Fn2651 github.com/goccy/linuxwasm2go/p2.Fn2651
func Fn2651(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2676 github.com/goccy/linuxwasm2go/p4.Fn2676
func Fn2676(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p0.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p0.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p0.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2686 github.com/goccy/linuxwasm2go/p0.Fn2686
func Fn2686(m *base.Module, l0 int64)
//go:linkname Fn2694 github.com/goccy/linuxwasm2go/p4.Fn2694
func Fn2694(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2695 github.com/goccy/linuxwasm2go/p0.Fn2695
func Fn2695(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2696 github.com/goccy/linuxwasm2go/p0.Fn2696
func Fn2696(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2697 github.com/goccy/linuxwasm2go/p0.Fn2697
func Fn2697(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p0.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2703 github.com/goccy/linuxwasm2go/p0.Fn2703
func Fn2703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn2706 github.com/goccy/linuxwasm2go/p0.Fn2706
func Fn2706(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn2723 github.com/goccy/linuxwasm2go/p4.Fn2723
func Fn2723(m *base.Module, l0 int64) int32
//go:linkname Fn2730 github.com/goccy/linuxwasm2go/p0.Fn2730
func Fn2730(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2733 github.com/goccy/linuxwasm2go/p0.Fn2733
func Fn2733(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2734 github.com/goccy/linuxwasm2go/p0.Fn2734
func Fn2734(m *base.Module, l0 int64)
//go:linkname Fn2737 github.com/goccy/linuxwasm2go/p0.Fn2737
func Fn2737(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2740 github.com/goccy/linuxwasm2go/p0.Fn2740
func Fn2740(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2743 github.com/goccy/linuxwasm2go/p0.Fn2743
func Fn2743(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2783 github.com/goccy/linuxwasm2go/p1.Fn2783
func Fn2783(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p6.Fn2803
func Fn2803(m *base.Module, l0 int64)
//go:linkname Fn2811 github.com/goccy/linuxwasm2go/p6.Fn2811
func Fn2811(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p0.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2890 github.com/goccy/linuxwasm2go/p0.Fn2890
func Fn2890(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2900 github.com/goccy/linuxwasm2go/p4.Fn2900
func Fn2900(m *base.Module, l0 int64)
//go:linkname Fn2925 github.com/goccy/linuxwasm2go/p4.Fn2925
func Fn2925(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2929 github.com/goccy/linuxwasm2go/p4.Fn2929
func Fn2929(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2953 github.com/goccy/linuxwasm2go/p4.Fn2953
func Fn2953(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn2957 github.com/goccy/linuxwasm2go/p0.Fn2957
func Fn2957(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2959 github.com/goccy/linuxwasm2go/p6.Fn2959
func Fn2959(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p0.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2961 github.com/goccy/linuxwasm2go/p6.Fn2961
func Fn2961(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2962 github.com/goccy/linuxwasm2go/p6.Fn2962
func Fn2962(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p4.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2983 github.com/goccy/linuxwasm2go/p6.Fn2983
func Fn2983(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p0.Fn2991
func Fn2991(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3006 github.com/goccy/linuxwasm2go/p4.Fn3006
func Fn3006(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3009 github.com/goccy/linuxwasm2go/p4.Fn3009
func Fn3009(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3013 github.com/goccy/linuxwasm2go/p3.Fn3013
func Fn3013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p0.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3024 github.com/goccy/linuxwasm2go/p0.Fn3024
func Fn3024(m *base.Module, l0 int64)
//go:linkname Fn3025 github.com/goccy/linuxwasm2go/p0.Fn3025
func Fn3025(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p2.Fn3029
func Fn3029(m *base.Module, l0 int64)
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
//go:linkname Fn3046 github.com/goccy/linuxwasm2go/p2.Fn3046
func Fn3046(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p4.Fn3052
func Fn3052(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3059 github.com/goccy/linuxwasm2go/p3.Fn3059
func Fn3059(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3061 github.com/goccy/linuxwasm2go/p3.Fn3061
func Fn3061(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3075 github.com/goccy/linuxwasm2go/p3.Fn3075
func Fn3075(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p3.Fn3087
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn3094 github.com/goccy/linuxwasm2go/p6.Fn3094
func Fn3094(m *base.Module, l0 int32, l1 int32, l2 int32)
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
//go:linkname Fn3110 github.com/goccy/linuxwasm2go/p4.Fn3110
func Fn3110(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3112 github.com/goccy/linuxwasm2go/p6.Fn3112
func Fn3112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3117 github.com/goccy/linuxwasm2go/p6.Fn3117
func Fn3117(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3127 github.com/goccy/linuxwasm2go/p4.Fn3127
func Fn3127(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3128 github.com/goccy/linuxwasm2go/p3.Fn3128
func Fn3128(m *base.Module, l0 int64) int32
//go:linkname Fn3129 github.com/goccy/linuxwasm2go/p4.Fn3129
func Fn3129(m *base.Module, l0 int64)
//go:linkname Fn3135 github.com/goccy/linuxwasm2go/p4.Fn3135
func Fn3135(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn3145 github.com/goccy/linuxwasm2go/p4.Fn3145
func Fn3145(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3171 github.com/goccy/linuxwasm2go/p6.Fn3171
func Fn3171(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p0.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p0.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p0.Fn3176
func Fn3176(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p0.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3178 github.com/goccy/linuxwasm2go/p6.Fn3178
func Fn3178(m *base.Module, l0 int64)
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p0.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3184 github.com/goccy/linuxwasm2go/p0.Fn3184
func Fn3184(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p6.Fn3185
func Fn3185(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p0.Fn3201
func Fn3201(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p0.Fn3204
func Fn3204(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3207 github.com/goccy/linuxwasm2go/p0.Fn3207
func Fn3207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3208 github.com/goccy/linuxwasm2go/p4.Fn3208
func Fn3208(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3209 github.com/goccy/linuxwasm2go/p6.Fn3209
func Fn3209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3211 github.com/goccy/linuxwasm2go/p6.Fn3211
func Fn3211(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3219 github.com/goccy/linuxwasm2go/p6.Fn3219
func Fn3219(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p0.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3232 github.com/goccy/linuxwasm2go/p0.Fn3232
func Fn3232(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3238 github.com/goccy/linuxwasm2go/p4.Fn3238
func Fn3238(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3242 github.com/goccy/linuxwasm2go/p4.Fn3242
func Fn3242(m *base.Module, l0 int32, l1 int64, l2 int32) int32
//go:linkname Fn3245 github.com/goccy/linuxwasm2go/p4.Fn3245
func Fn3245(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p0.Fn3247
func Fn3247(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3253 github.com/goccy/linuxwasm2go/p4.Fn3253
func Fn3253(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p0.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3274 github.com/goccy/linuxwasm2go/p0.Fn3274
func Fn3274(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p0.Fn3276
func Fn3276(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3292 github.com/goccy/linuxwasm2go/p3.Fn3292
func Fn3292(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p0.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p0.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p0.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p0.Fn3303
func Fn3303(m *base.Module, l0 int64) int64
//go:linkname Fn3306 github.com/goccy/linuxwasm2go/p0.Fn3306
func Fn3306(m *base.Module, l0 int64)
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64)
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
//go:linkname Fn3339 github.com/goccy/linuxwasm2go/p6.Fn3339
func Fn3339(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3341 github.com/goccy/linuxwasm2go/p4.Fn3341
func Fn3341(m *base.Module, l0 int64) int64
//go:linkname Fn3343 github.com/goccy/linuxwasm2go/p0.Fn3343
func Fn3343(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p3.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3347 github.com/goccy/linuxwasm2go/p6.Fn3347
func Fn3347(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3350 github.com/goccy/linuxwasm2go/p0.Fn3350
func Fn3350(m *base.Module, l0 int64)
//go:linkname Fn3351 github.com/goccy/linuxwasm2go/p6.Fn3351
func Fn3351(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3353 github.com/goccy/linuxwasm2go/p2.Fn3353
func Fn3353(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p0.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3366 github.com/goccy/linuxwasm2go/p6.Fn3366
func Fn3366(m *base.Module, l0 int64)
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p6.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3369 github.com/goccy/linuxwasm2go/p6.Fn3369
func Fn3369(m *base.Module, l0 int64)
//go:linkname Fn3372 github.com/goccy/linuxwasm2go/p6.Fn3372
func Fn3372(m *base.Module, l0 int64)
//go:linkname Fn3375 github.com/goccy/linuxwasm2go/p6.Fn3375
func Fn3375(m *base.Module, l0 int64)
//go:linkname Fn3378 github.com/goccy/linuxwasm2go/p0.Fn3378
func Fn3378(m *base.Module, l0 int64)
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p6.Fn3380
func Fn3380(m *base.Module) int32
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p6.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p6.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p0.Fn3383
func Fn3383(m *base.Module, l0 int64)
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
//go:linkname Fn3402 github.com/goccy/linuxwasm2go/p0.Fn3402
func Fn3402(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p0.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3412 github.com/goccy/linuxwasm2go/p6.Fn3412
func Fn3412(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3413 github.com/goccy/linuxwasm2go/p6.Fn3413
func Fn3413(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p0.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3418 github.com/goccy/linuxwasm2go/p6.Fn3418
func Fn3418(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3419 github.com/goccy/linuxwasm2go/p6.Fn3419
func Fn3419(m *base.Module, l0 int64)
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p6.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3422 github.com/goccy/linuxwasm2go/p0.Fn3422
func Fn3422(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3425 github.com/goccy/linuxwasm2go/p0.Fn3425
func Fn3425(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3426 github.com/goccy/linuxwasm2go/p0.Fn3426
func Fn3426(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p0.Fn3429
func Fn3429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3433 github.com/goccy/linuxwasm2go/p6.Fn3433
func Fn3433(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p0.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p0.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3465 github.com/goccy/linuxwasm2go/p6.Fn3465
func Fn3465(m *base.Module, l0 int32) int64
//go:linkname Fn3467 github.com/goccy/linuxwasm2go/p6.Fn3467
func Fn3467(m *base.Module, l0 int32) int64
//go:linkname Fn3468 github.com/goccy/linuxwasm2go/p6.Fn3468
func Fn3468(m *base.Module, l0 int64)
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
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p0.Fn3516
func Fn3516(m *base.Module, l0 int64)
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p0.Fn3517
func Fn3517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p0.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3524 github.com/goccy/linuxwasm2go/p0.Fn3524
func Fn3524(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3530 github.com/goccy/linuxwasm2go/p4.Fn3530
func Fn3530(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3537 github.com/goccy/linuxwasm2go/p2.Fn3537
func Fn3537(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3557 github.com/goccy/linuxwasm2go/p4.Fn3557
func Fn3557(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3558 github.com/goccy/linuxwasm2go/p2.Fn3558
func Fn3558(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3583 github.com/goccy/linuxwasm2go/p3.Fn3583
func Fn3583(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3588 github.com/goccy/linuxwasm2go/p6.Fn3588
func Fn3588(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3590 github.com/goccy/linuxwasm2go/p4.Fn3590
func Fn3590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3596 github.com/goccy/linuxwasm2go/p6.Fn3596
func Fn3596(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3598 github.com/goccy/linuxwasm2go/p6.Fn3598
func Fn3598(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3600 github.com/goccy/linuxwasm2go/p6.Fn3600
func Fn3600(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3602 github.com/goccy/linuxwasm2go/p6.Fn3602
func Fn3602(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p3.Fn3614
func Fn3614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3617 github.com/goccy/linuxwasm2go/p6.Fn3617
func Fn3617(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p4.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3625 github.com/goccy/linuxwasm2go/p4.Fn3625
func Fn3625(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3650 github.com/goccy/linuxwasm2go/p2.Fn3650
func Fn3650(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p4.Fn3653
func Fn3653(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3654 github.com/goccy/linuxwasm2go/p0.Fn3654
func Fn3654(m *base.Module, l0 int64)
//go:linkname Fn3673 github.com/goccy/linuxwasm2go/p4.Fn3673
func Fn3673(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3688 github.com/goccy/linuxwasm2go/p6.Fn3688
func Fn3688(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3699 github.com/goccy/linuxwasm2go/p6.Fn3699
func Fn3699(m *base.Module, l0 int64) int64
//go:linkname Fn3701 github.com/goccy/linuxwasm2go/p6.Fn3701
func Fn3701(m *base.Module, l0 int64)
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p6.Fn3702
func Fn3702(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p4.Fn3705
func Fn3705(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3707 github.com/goccy/linuxwasm2go/p4.Fn3707
func Fn3707(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p0.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p4.Fn3732
func Fn3732(m *base.Module, l0 int64)
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p0.Fn3733
func Fn3733(m *base.Module, l0 int64) int32
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p0.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3737 github.com/goccy/linuxwasm2go/p0.Fn3737
func Fn3737(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p0.Fn3738
func Fn3738(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3739 github.com/goccy/linuxwasm2go/p3.Fn3739
func Fn3739(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p4.Fn3751
func Fn3751(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3755 github.com/goccy/linuxwasm2go/p3.Fn3755
func Fn3755(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3779 github.com/goccy/linuxwasm2go/p6.Fn3779
func Fn3779(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3784 github.com/goccy/linuxwasm2go/p4.Fn3784
func Fn3784(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3786 github.com/goccy/linuxwasm2go/p4.Fn3786
func Fn3786(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3794 github.com/goccy/linuxwasm2go/p6.Fn3794
func Fn3794(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3799 github.com/goccy/linuxwasm2go/p6.Fn3799
func Fn3799(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3807 github.com/goccy/linuxwasm2go/p6.Fn3807
func Fn3807(m *base.Module, l0 int64) int32
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p4.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p4.Fn3830
func Fn3830(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p4.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3859 github.com/goccy/linuxwasm2go/p6.Fn3859
func Fn3859(m *base.Module, l0 int64)
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p6.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3863 github.com/goccy/linuxwasm2go/p6.Fn3863
func Fn3863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3864 github.com/goccy/linuxwasm2go/p6.Fn3864
func Fn3864(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3865 github.com/goccy/linuxwasm2go/p6.Fn3865
func Fn3865(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3869 github.com/goccy/linuxwasm2go/p4.Fn3869
func Fn3869(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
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
//go:linkname Fn3935 github.com/goccy/linuxwasm2go/p4.Fn3935
func Fn3935(m *base.Module, l0 int64) int32
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p4.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p3.Fn3938
func Fn3938(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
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
//go:linkname Fn3973 github.com/goccy/linuxwasm2go/p6.Fn3973
func Fn3973(m *base.Module, l0 int64) int32
//go:linkname Fn3974 github.com/goccy/linuxwasm2go/p0.Fn3974
func Fn3974(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3975 github.com/goccy/linuxwasm2go/p6.Fn3975
func Fn3975(m *base.Module, l0 int64) int32
//go:linkname Fn3979 github.com/goccy/linuxwasm2go/p3.Fn3979
func Fn3979(m *base.Module, l0 int64)
//go:linkname Fn3996 github.com/goccy/linuxwasm2go/p4.Fn3996
func Fn3996(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4002 github.com/goccy/linuxwasm2go/p0.Fn4002
func Fn4002(m *base.Module, l0 int64)
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p0.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p0.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4010 github.com/goccy/linuxwasm2go/p6.Fn4010
func Fn4010(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4011 github.com/goccy/linuxwasm2go/p6.Fn4011
func Fn4011(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4015 github.com/goccy/linuxwasm2go/p0.Fn4015
func Fn4015(m *base.Module, l0 int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p0.Fn4020
func Fn4020(m *base.Module, l0 int64)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p0.Fn4021
func Fn4021(m *base.Module, l0 int64)
//go:linkname Fn4024 github.com/goccy/linuxwasm2go/p0.Fn4024
func Fn4024(m *base.Module, l0 int64)
//go:linkname Fn4025 github.com/goccy/linuxwasm2go/p6.Fn4025
func Fn4025(m *base.Module, l0 int64)
//go:linkname Fn4026 github.com/goccy/linuxwasm2go/p6.Fn4026
func Fn4026(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4030 github.com/goccy/linuxwasm2go/p0.Fn4030
func Fn4030(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4031 github.com/goccy/linuxwasm2go/p4.Fn4031
func Fn4031(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn4080 github.com/goccy/linuxwasm2go/p4.Fn4080
func Fn4080(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p2.Fn4087
func Fn4087(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn4122 github.com/goccy/linuxwasm2go/p6.Fn4122
func Fn4122(m *base.Module, l0 int64)
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p0.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4141 github.com/goccy/linuxwasm2go/p4.Fn4141
func Fn4141(m *base.Module, l0 int64)
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p4.Fn4151
func Fn4151(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4161 github.com/goccy/linuxwasm2go/p4.Fn4161
func Fn4161(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p3.Fn4169
func Fn4169(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p6.Fn4175
func Fn4175(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p2.Fn4178
func Fn4178(m *base.Module, l0 int64) int32
//go:linkname Fn4181 github.com/goccy/linuxwasm2go/p0.Fn4181
func Fn4181(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4186 github.com/goccy/linuxwasm2go/p0.Fn4186
func Fn4186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4192 github.com/goccy/linuxwasm2go/p0.Fn4192
func Fn4192(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4199 github.com/goccy/linuxwasm2go/p3.Fn4199
func Fn4199(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4201 github.com/goccy/linuxwasm2go/p0.Fn4201
func Fn4201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4202 github.com/goccy/linuxwasm2go/p4.Fn4202
func Fn4202(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4238 github.com/goccy/linuxwasm2go/p6.Fn4238
func Fn4238(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p3.Fn4239
func Fn4239(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn4248 github.com/goccy/linuxwasm2go/p4.Fn4248
func Fn4248(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4266 github.com/goccy/linuxwasm2go/p0.Fn4266
func Fn4266(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4270 github.com/goccy/linuxwasm2go/p4.Fn4270
func Fn4270(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p6.Fn4277
func Fn4277(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4301 github.com/goccy/linuxwasm2go/p4.Fn4301
func Fn4301(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4306 github.com/goccy/linuxwasm2go/p3.Fn4306
func Fn4306(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4323 github.com/goccy/linuxwasm2go/p4.Fn4323
func Fn4323(m *base.Module, l0 int64) int64
//go:linkname Fn4420 github.com/goccy/linuxwasm2go/p6.Fn4420
func Fn4420(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn4514 github.com/goccy/linuxwasm2go/p6.Fn4514
func Fn4514(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn4517 github.com/goccy/linuxwasm2go/p6.Fn4517
func Fn4517(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4520 github.com/goccy/linuxwasm2go/p4.Fn4520
func Fn4520(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p3.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4597 github.com/goccy/linuxwasm2go/p6.Fn4597
func Fn4597(m *base.Module, l0 int64)
//go:linkname Fn4601 github.com/goccy/linuxwasm2go/p4.Fn4601
func Fn4601(m *base.Module, l0 int64)
//go:linkname Fn4602 github.com/goccy/linuxwasm2go/p6.Fn4602
func Fn4602(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4606 github.com/goccy/linuxwasm2go/p6.Fn4606
func Fn4606(m *base.Module, l0 int64)
//go:linkname Fn4607 github.com/goccy/linuxwasm2go/p6.Fn4607
func Fn4607(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4608 github.com/goccy/linuxwasm2go/p6.Fn4608
func Fn4608(m *base.Module, l0 int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p4.Fn4666
func Fn4666(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4672 github.com/goccy/linuxwasm2go/p6.Fn4672
func Fn4672(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4673 github.com/goccy/linuxwasm2go/p3.Fn4673
func Fn4673(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p0.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4677 github.com/goccy/linuxwasm2go/p6.Fn4677
func Fn4677(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p0.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p6.Fn4681
func Fn4681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4682 github.com/goccy/linuxwasm2go/p4.Fn4682
func Fn4682(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int64
//go:linkname Fn4686 github.com/goccy/linuxwasm2go/p6.Fn4686
func Fn4686(m *base.Module, l0 int64)
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p6.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p6.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4701 github.com/goccy/linuxwasm2go/p6.Fn4701
func Fn4701(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p6.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4703 github.com/goccy/linuxwasm2go/p4.Fn4703
func Fn4703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p0.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4719 github.com/goccy/linuxwasm2go/p6.Fn4719
func Fn4719(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn4731 github.com/goccy/linuxwasm2go/p6.Fn4731
func Fn4731(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4733 github.com/goccy/linuxwasm2go/p6.Fn4733
func Fn4733(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4734 github.com/goccy/linuxwasm2go/p6.Fn4734
func Fn4734(m *base.Module, l0 int64)
//go:linkname Fn4735 github.com/goccy/linuxwasm2go/p6.Fn4735
func Fn4735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4751 github.com/goccy/linuxwasm2go/p6.Fn4751
func Fn4751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4752 github.com/goccy/linuxwasm2go/p6.Fn4752
func Fn4752(m *base.Module, l0 int64)
//go:linkname Fn4755 github.com/goccy/linuxwasm2go/p6.Fn4755
func Fn4755(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p3.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p6.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4763 github.com/goccy/linuxwasm2go/p6.Fn4763
func Fn4763(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4764 github.com/goccy/linuxwasm2go/p6.Fn4764
func Fn4764(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4783 github.com/goccy/linuxwasm2go/p3.Fn4783
func Fn4783(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4802 github.com/goccy/linuxwasm2go/p6.Fn4802
func Fn4802(m *base.Module, l0 int64)
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p6.Fn4812
func Fn4812(m *base.Module, l0 int64)
//go:linkname Fn4846 github.com/goccy/linuxwasm2go/p6.Fn4846
func Fn4846(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p2.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4866 github.com/goccy/linuxwasm2go/p4.Fn4866
func Fn4866(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn4874 github.com/goccy/linuxwasm2go/p6.Fn4874
func Fn4874(m *base.Module, l0 int64) int32
//go:linkname Fn4876 github.com/goccy/linuxwasm2go/p6.Fn4876
func Fn4876(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4878 github.com/goccy/linuxwasm2go/p6.Fn4878
func Fn4878(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32)
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p4.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4882 github.com/goccy/linuxwasm2go/p6.Fn4882
func Fn4882(m *base.Module, l0 int64)
//go:linkname Fn4883 github.com/goccy/linuxwasm2go/p6.Fn4883
func Fn4883(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p4.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p3.Fn4890
func Fn4890(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4891 github.com/goccy/linuxwasm2go/p0.Fn4891
func Fn4891(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4896 github.com/goccy/linuxwasm2go/p4.Fn4896
func Fn4896(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4897 github.com/goccy/linuxwasm2go/p6.Fn4897
func Fn4897(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p2.Fn4922
func Fn4922(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4926 github.com/goccy/linuxwasm2go/p4.Fn4926
func Fn4926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn4953 github.com/goccy/linuxwasm2go/p4.Fn4953
func Fn4953(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4960 github.com/goccy/linuxwasm2go/p0.Fn4960
func Fn4960(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int64
//go:linkname Fn4966 github.com/goccy/linuxwasm2go/p6.Fn4966
func Fn4966(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4971 github.com/goccy/linuxwasm2go/p6.Fn4971
func Fn4971(m *base.Module, l0 int64) int32
//go:linkname Fn4979 github.com/goccy/linuxwasm2go/p4.Fn4979
func Fn4979(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4985 github.com/goccy/linuxwasm2go/p3.Fn4985
func Fn4985(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4990 github.com/goccy/linuxwasm2go/p0.Fn4990
func Fn4990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4991 github.com/goccy/linuxwasm2go/p2.Fn4991
func Fn4991(m *base.Module, l0 int64) int32
//go:linkname Fn4993 github.com/goccy/linuxwasm2go/p3.Fn4993
func Fn4993(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4997 github.com/goccy/linuxwasm2go/p0.Fn4997
func Fn4997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p0.Fn5001
func Fn5001(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5002 github.com/goccy/linuxwasm2go/p6.Fn5002
func Fn5002(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5009 github.com/goccy/linuxwasm2go/p2.Fn5009
func Fn5009(m *base.Module, l0 int64) int32
//go:linkname Fn5020 github.com/goccy/linuxwasm2go/p3.Fn5020
func Fn5020(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5029 github.com/goccy/linuxwasm2go/p6.Fn5029
func Fn5029(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5030 github.com/goccy/linuxwasm2go/p3.Fn5030
func Fn5030(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p2.Fn5035
func Fn5035(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5043 github.com/goccy/linuxwasm2go/p6.Fn5043
func Fn5043(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5091 github.com/goccy/linuxwasm2go/p2.Fn5091
func Fn5091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5092 github.com/goccy/linuxwasm2go/p3.Fn5092
func Fn5092(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p3.Fn5094
func Fn5094(m *base.Module, l0 int64)
//go:linkname Fn5100 github.com/goccy/linuxwasm2go/p2.Fn5100
func Fn5100(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p2.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn5133 github.com/goccy/linuxwasm2go/p2.Fn5133
func Fn5133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5135 github.com/goccy/linuxwasm2go/p4.Fn5135
func Fn5135(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64)
//go:linkname Fn5137 github.com/goccy/linuxwasm2go/p4.Fn5137
func Fn5137(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5145 github.com/goccy/linuxwasm2go/p2.Fn5145
func Fn5145(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5167 github.com/goccy/linuxwasm2go/p4.Fn5167
func Fn5167(m *base.Module, l0 int64) int32
//go:linkname Fn5171 github.com/goccy/linuxwasm2go/p3.Fn5171
func Fn5171(m *base.Module, l0 int64)
//go:linkname Fn5191 github.com/goccy/linuxwasm2go/p6.Fn5191
func Fn5191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5192 github.com/goccy/linuxwasm2go/p6.Fn5192
func Fn5192(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5193 github.com/goccy/linuxwasm2go/p6.Fn5193
func Fn5193(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn5194 github.com/goccy/linuxwasm2go/p6.Fn5194
func Fn5194(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5199 github.com/goccy/linuxwasm2go/p6.Fn5199
func Fn5199(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p4.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5211 github.com/goccy/linuxwasm2go/p6.Fn5211
func Fn5211(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5214 github.com/goccy/linuxwasm2go/p6.Fn5214
func Fn5214(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn5217 github.com/goccy/linuxwasm2go/p6.Fn5217
func Fn5217(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5218 github.com/goccy/linuxwasm2go/p4.Fn5218
func Fn5218(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int64)
//go:linkname Fn5235 github.com/goccy/linuxwasm2go/p4.Fn5235
func Fn5235(m *base.Module, l0 int64)
//go:linkname Fn5279 github.com/goccy/linuxwasm2go/p4.Fn5279
func Fn5279(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5281 github.com/goccy/linuxwasm2go/p0.Fn5281
func Fn5281(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5287 github.com/goccy/linuxwasm2go/p6.Fn5287
func Fn5287(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5289 github.com/goccy/linuxwasm2go/p0.Fn5289
func Fn5289(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5294 github.com/goccy/linuxwasm2go/p0.Fn5294
func Fn5294(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p3.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5332 github.com/goccy/linuxwasm2go/p4.Fn5332
func Fn5332(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5350 github.com/goccy/linuxwasm2go/p6.Fn5350
func Fn5350(m *base.Module, l0 int64)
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
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p3.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5361 github.com/goccy/linuxwasm2go/p4.Fn5361
func Fn5361(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5363 github.com/goccy/linuxwasm2go/p3.Fn5363
func Fn5363(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5369 github.com/goccy/linuxwasm2go/p6.Fn5369
func Fn5369(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5372 github.com/goccy/linuxwasm2go/p1.Fn5372
func Fn5372(m *base.Module, l0 int64)
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p4.Fn5380
func Fn5380(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5385 github.com/goccy/linuxwasm2go/p6.Fn5385
func Fn5385(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p6.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5389 github.com/goccy/linuxwasm2go/p6.Fn5389
func Fn5389(m *base.Module, l0 int64) int32
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p4.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p4.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p3.Fn5413
func Fn5413(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p4.Fn5418
func Fn5418(m *base.Module, l0 int64)
//go:linkname Fn5426 github.com/goccy/linuxwasm2go/p3.Fn5426
func Fn5426(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p4.Fn5428
func Fn5428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5434 github.com/goccy/linuxwasm2go/p4.Fn5434
func Fn5434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5510 github.com/goccy/linuxwasm2go/p4.Fn5510
func Fn5510(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5511 github.com/goccy/linuxwasm2go/p4.Fn5511
func Fn5511(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5512 github.com/goccy/linuxwasm2go/p4.Fn5512
func Fn5512(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5518 github.com/goccy/linuxwasm2go/p3.Fn5518
func Fn5518(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5527 github.com/goccy/linuxwasm2go/p4.Fn5527
func Fn5527(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5529 github.com/goccy/linuxwasm2go/p2.Fn5529
func Fn5529(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5533 github.com/goccy/linuxwasm2go/p3.Fn5533
func Fn5533(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5534 github.com/goccy/linuxwasm2go/p3.Fn5534
func Fn5534(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5552 github.com/goccy/linuxwasm2go/p2.Fn5552
func Fn5552(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn5558 github.com/goccy/linuxwasm2go/p4.Fn5558
func Fn5558(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5566 github.com/goccy/linuxwasm2go/p4.Fn5566
func Fn5566(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p6.Fn5594
func Fn5594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5595 github.com/goccy/linuxwasm2go/p4.Fn5595
func Fn5595(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p2.Fn5617
func Fn5617(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn5636 github.com/goccy/linuxwasm2go/p3.Fn5636
func Fn5636(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5645 github.com/goccy/linuxwasm2go/p4.Fn5645
func Fn5645(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5651 github.com/goccy/linuxwasm2go/p3.Fn5651
func Fn5651(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5665 github.com/goccy/linuxwasm2go/p3.Fn5665
func Fn5665(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn5682 github.com/goccy/linuxwasm2go/p4.Fn5682
func Fn5682(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5705 github.com/goccy/linuxwasm2go/p4.Fn5705
func Fn5705(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5708 github.com/goccy/linuxwasm2go/p6.Fn5708
func Fn5708(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5709 github.com/goccy/linuxwasm2go/p4.Fn5709
func Fn5709(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5718 github.com/goccy/linuxwasm2go/p6.Fn5718
func Fn5718(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn5725 github.com/goccy/linuxwasm2go/p6.Fn5725
func Fn5725(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5726 github.com/goccy/linuxwasm2go/p6.Fn5726
func Fn5726(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn5747 github.com/goccy/linuxwasm2go/p6.Fn5747
func Fn5747(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5761 github.com/goccy/linuxwasm2go/p2.Fn5761
func Fn5761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5804 github.com/goccy/linuxwasm2go/p4.Fn5804
func Fn5804(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn5851 github.com/goccy/linuxwasm2go/p3.Fn5851
func Fn5851(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5854 github.com/goccy/linuxwasm2go/p6.Fn5854
func Fn5854(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5856 github.com/goccy/linuxwasm2go/p3.Fn5856
func Fn5856(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5881 github.com/goccy/linuxwasm2go/p3.Fn5881
func Fn5881(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5884 github.com/goccy/linuxwasm2go/p6.Fn5884
func Fn5884(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5889 github.com/goccy/linuxwasm2go/p4.Fn5889
func Fn5889(m *base.Module, l0 int64) int32
//go:linkname Fn5914 github.com/goccy/linuxwasm2go/p6.Fn5914
func Fn5914(m *base.Module, l0 int64)
//go:linkname Fn5921 github.com/goccy/linuxwasm2go/p4.Fn5921
func Fn5921(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5923 github.com/goccy/linuxwasm2go/p6.Fn5923
func Fn5923(m *base.Module, l0 int64)
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p6.Fn5924
func Fn5924(m *base.Module, l0 int64)
//go:linkname Fn5926 github.com/goccy/linuxwasm2go/p3.Fn5926
func Fn5926(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5933 github.com/goccy/linuxwasm2go/p2.Fn5933
func Fn5933(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5943 github.com/goccy/linuxwasm2go/p4.Fn5943
func Fn5943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn5951 github.com/goccy/linuxwasm2go/p3.Fn5951
func Fn5951(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p4.Fn5962
func Fn5962(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5963 github.com/goccy/linuxwasm2go/p4.Fn5963
func Fn5963(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5972 github.com/goccy/linuxwasm2go/p2.Fn5972
func Fn5972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5974 github.com/goccy/linuxwasm2go/p4.Fn5974
func Fn5974(m *base.Module, l0 int64)
//go:linkname Fn5980 github.com/goccy/linuxwasm2go/p3.Fn5980
func Fn5980(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6011 github.com/goccy/linuxwasm2go/p4.Fn6011
func Fn6011(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64)
//go:linkname Fn6013 github.com/goccy/linuxwasm2go/p6.Fn6013
func Fn6013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn6020 github.com/goccy/linuxwasm2go/p6.Fn6020
func Fn6020(m *base.Module, l0 int64) int32
//go:linkname Fn6021 github.com/goccy/linuxwasm2go/p6.Fn6021
func Fn6021(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p3.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6086 github.com/goccy/linuxwasm2go/p3.Fn6086
func Fn6086(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6092 github.com/goccy/linuxwasm2go/p6.Fn6092
func Fn6092(m *base.Module, l0 int64)
//go:linkname Fn6093 github.com/goccy/linuxwasm2go/p6.Fn6093
func Fn6093(m *base.Module, l0 int64)
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p3.Fn6120
func Fn6120(m *base.Module, l0 int64) int32
//go:linkname Fn6124 github.com/goccy/linuxwasm2go/p3.Fn6124
func Fn6124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p6.Fn6130
func Fn6130(m *base.Module, l0 int64) int64
//go:linkname Fn6138 github.com/goccy/linuxwasm2go/p6.Fn6138
func Fn6138(m *base.Module, l0 int64) int32
//go:linkname Fn6140 github.com/goccy/linuxwasm2go/p6.Fn6140
func Fn6140(m *base.Module, l0 int64) int64
//go:linkname Fn6155 github.com/goccy/linuxwasm2go/p6.Fn6155
func Fn6155(m *base.Module, l0 int64) int64
//go:linkname Fn6156 github.com/goccy/linuxwasm2go/p6.Fn6156
func Fn6156(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6201 github.com/goccy/linuxwasm2go/p6.Fn6201
func Fn6201(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6209 github.com/goccy/linuxwasm2go/p3.Fn6209
func Fn6209(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6260 github.com/goccy/linuxwasm2go/p6.Fn6260
func Fn6260(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6269 github.com/goccy/linuxwasm2go/p4.Fn6269
func Fn6269(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6283 github.com/goccy/linuxwasm2go/p1.Fn6283
func Fn6283(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6295 github.com/goccy/linuxwasm2go/p3.Fn6295
func Fn6295(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6338 github.com/goccy/linuxwasm2go/p4.Fn6338
func Fn6338(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn6350 github.com/goccy/linuxwasm2go/p4.Fn6350
func Fn6350(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6397 github.com/goccy/linuxwasm2go/p3.Fn6397
func Fn6397(m *base.Module, l0 int64) int64
//go:linkname Fn6435 github.com/goccy/linuxwasm2go/p6.Fn6435
func Fn6435(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6455 github.com/goccy/linuxwasm2go/p4.Fn6455
func Fn6455(m *base.Module, l0 int64) int32
//go:linkname Fn6457 github.com/goccy/linuxwasm2go/p4.Fn6457
func Fn6457(m *base.Module, l0 int64) int32
//go:linkname Fn6458 github.com/goccy/linuxwasm2go/p4.Fn6458
func Fn6458(m *base.Module, l0 int64) int32
//go:linkname Fn6469 github.com/goccy/linuxwasm2go/p2.Fn6469
func Fn6469(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6479 github.com/goccy/linuxwasm2go/p2.Fn6479
func Fn6479(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6480 github.com/goccy/linuxwasm2go/p2.Fn6480
func Fn6480(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6505 github.com/goccy/linuxwasm2go/p4.Fn6505
func Fn6505(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p3.Fn6507
func Fn6507(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6513 github.com/goccy/linuxwasm2go/p4.Fn6513
func Fn6513(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6514 github.com/goccy/linuxwasm2go/p0.Fn6514
func Fn6514(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6515 github.com/goccy/linuxwasm2go/p0.Fn6515
func Fn6515(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6518 github.com/goccy/linuxwasm2go/p0.Fn6518
func Fn6518(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6613 github.com/goccy/linuxwasm2go/p6.Fn6613
func Fn6613(m *base.Module, l0 int64)
//go:linkname Fn6627 github.com/goccy/linuxwasm2go/p6.Fn6627
func Fn6627(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6662 github.com/goccy/linuxwasm2go/p6.Fn6662
func Fn6662(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p6.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p0.Fn6666
func Fn6666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6671 github.com/goccy/linuxwasm2go/p6.Fn6671
func Fn6671(m *base.Module, l0 int64) int32
//go:linkname Fn6673 github.com/goccy/linuxwasm2go/p6.Fn6673
func Fn6673(m *base.Module, l0 int64)
//go:linkname Fn6676 github.com/goccy/linuxwasm2go/p6.Fn6676
func Fn6676(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6678 github.com/goccy/linuxwasm2go/p6.Fn6678
func Fn6678(m *base.Module, l0 int64) int32
//go:linkname Fn6679 github.com/goccy/linuxwasm2go/p6.Fn6679
func Fn6679(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6680 github.com/goccy/linuxwasm2go/p6.Fn6680
func Fn6680(m *base.Module, l0 int64) int32
//go:linkname Fn6683 github.com/goccy/linuxwasm2go/p6.Fn6683
func Fn6683(m *base.Module, l0 int64) int32
//go:linkname Fn6684 github.com/goccy/linuxwasm2go/p6.Fn6684
func Fn6684(m *base.Module, l0 int64) int32
//go:linkname Fn6686 github.com/goccy/linuxwasm2go/p6.Fn6686
func Fn6686(m *base.Module, l0 int64) int32
//go:linkname Fn6687 github.com/goccy/linuxwasm2go/p6.Fn6687
func Fn6687(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6688 github.com/goccy/linuxwasm2go/p6.Fn6688
func Fn6688(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p6.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6691 github.com/goccy/linuxwasm2go/p0.Fn6691
func Fn6691(m *base.Module, l0 int64) int32
//go:linkname Fn6694 github.com/goccy/linuxwasm2go/p6.Fn6694
func Fn6694(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6699 github.com/goccy/linuxwasm2go/p6.Fn6699
func Fn6699(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6700 github.com/goccy/linuxwasm2go/p6.Fn6700
func Fn6700(m *base.Module, l0 int64) int32
//go:linkname Fn6701 github.com/goccy/linuxwasm2go/p6.Fn6701
func Fn6701(m *base.Module, l0 int64) int32
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p0.Fn6704
func Fn6704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6705 github.com/goccy/linuxwasm2go/p6.Fn6705
func Fn6705(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6706 github.com/goccy/linuxwasm2go/p6.Fn6706
func Fn6706(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6709 github.com/goccy/linuxwasm2go/p6.Fn6709
func Fn6709(m *base.Module, l0 int64) int32
//go:linkname Fn6710 github.com/goccy/linuxwasm2go/p6.Fn6710
func Fn6710(m *base.Module, l0 int64) int32
//go:linkname Fn6711 github.com/goccy/linuxwasm2go/p6.Fn6711
func Fn6711(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn6712 github.com/goccy/linuxwasm2go/p6.Fn6712
func Fn6712(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6713 github.com/goccy/linuxwasm2go/p6.Fn6713
func Fn6713(m *base.Module, l0 int64)
//go:linkname Fn6714 github.com/goccy/linuxwasm2go/p6.Fn6714
func Fn6714(m *base.Module, l0 int64)
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p6.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6725 github.com/goccy/linuxwasm2go/p6.Fn6725
func Fn6725(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn6726 github.com/goccy/linuxwasm2go/p6.Fn6726
func Fn6726(m *base.Module, l0 int64)
//go:linkname Fn6730 github.com/goccy/linuxwasm2go/p6.Fn6730
func Fn6730(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6731 github.com/goccy/linuxwasm2go/p6.Fn6731
func Fn6731(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6733 github.com/goccy/linuxwasm2go/p6.Fn6733
func Fn6733(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6736 github.com/goccy/linuxwasm2go/p6.Fn6736
func Fn6736(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6737 github.com/goccy/linuxwasm2go/p6.Fn6737
func Fn6737(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6738 github.com/goccy/linuxwasm2go/p6.Fn6738
func Fn6738(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6761 github.com/goccy/linuxwasm2go/p4.Fn6761
func Fn6761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6764 github.com/goccy/linuxwasm2go/p6.Fn6764
func Fn6764(m *base.Module, l0 int64)
//go:linkname Fn6793 github.com/goccy/linuxwasm2go/p3.Fn6793
func Fn6793(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int64, l7 int64) int32
//go:linkname Fn6819 github.com/goccy/linuxwasm2go/p4.Fn6819
func Fn6819(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6823 github.com/goccy/linuxwasm2go/p6.Fn6823
func Fn6823(m *base.Module, l0 int64)
//go:linkname Fn6826 github.com/goccy/linuxwasm2go/p6.Fn6826
func Fn6826(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6829 github.com/goccy/linuxwasm2go/p6.Fn6829
func Fn6829(m *base.Module, l0 int64)
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p3.Fn6830
func Fn6830(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6842 github.com/goccy/linuxwasm2go/p6.Fn6842
func Fn6842(m *base.Module) int64
//go:linkname Fn6873 github.com/goccy/linuxwasm2go/p1.Fn6873
func Fn6873(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p6.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6894 github.com/goccy/linuxwasm2go/p4.Fn6894
func Fn6894(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6898 github.com/goccy/linuxwasm2go/p6.Fn6898
func Fn6898(m *base.Module, l0 int64) int32
//go:linkname Fn6899 github.com/goccy/linuxwasm2go/p6.Fn6899
func Fn6899(m *base.Module, l0 int64) int32
//go:linkname Fn6900 github.com/goccy/linuxwasm2go/p6.Fn6900
func Fn6900(m *base.Module, l0 int64) int32
//go:linkname Fn6903 github.com/goccy/linuxwasm2go/p6.Fn6903
func Fn6903(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6907 github.com/goccy/linuxwasm2go/p6.Fn6907
func Fn6907(m *base.Module, l0 int32) int64
//go:linkname Fn6908 github.com/goccy/linuxwasm2go/p3.Fn6908
func Fn6908(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6911 github.com/goccy/linuxwasm2go/p6.Fn6911
func Fn6911(m *base.Module, l0 int64) int32
//go:linkname Fn6929 github.com/goccy/linuxwasm2go/p2.Fn6929
func Fn6929(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6943 github.com/goccy/linuxwasm2go/p6.Fn6943
func Fn6943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6948 github.com/goccy/linuxwasm2go/p0.Fn6948
func Fn6948(m *base.Module, l0 int32) int64
//go:linkname Fn6950 github.com/goccy/linuxwasm2go/p0.Fn6950
func Fn6950(m *base.Module, l0 int64)
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p0.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn6961 github.com/goccy/linuxwasm2go/p4.Fn6961
func Fn6961(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p0.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn6965 github.com/goccy/linuxwasm2go/p0.Fn6965
func Fn6965(m *base.Module, l0 int64)
//go:linkname Fn6972 github.com/goccy/linuxwasm2go/p4.Fn6972
func Fn6972(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn6987 github.com/goccy/linuxwasm2go/p2.Fn6987
func Fn6987(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6996 github.com/goccy/linuxwasm2go/p6.Fn6996
func Fn6996(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn6999 github.com/goccy/linuxwasm2go/p0.Fn6999
func Fn6999(m *base.Module, l0 int32) int32
//go:linkname Fn7005 github.com/goccy/linuxwasm2go/p6.Fn7005
func Fn7005(m *base.Module, l0 int64)
//go:linkname Fn7011 github.com/goccy/linuxwasm2go/p0.Fn7011
func Fn7011(m *base.Module, l0 int64)
//go:linkname Fn7012 github.com/goccy/linuxwasm2go/p0.Fn7012
func Fn7012(m *base.Module, l0 int64)
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p0.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7018 github.com/goccy/linuxwasm2go/p0.Fn7018
func Fn7018(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn7019 github.com/goccy/linuxwasm2go/p6.Fn7019
func Fn7019(m *base.Module, l0 int64)
//go:linkname Fn7020 github.com/goccy/linuxwasm2go/p0.Fn7020
func Fn7020(m *base.Module, l0 int64)
//go:linkname Fn7095 github.com/goccy/linuxwasm2go/p0.Fn7095
func Fn7095(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn7100 github.com/goccy/linuxwasm2go/p2.Fn7100
func Fn7100(m *base.Module, l0 int64) int32
//go:linkname Fn7127 github.com/goccy/linuxwasm2go/p4.Fn7127
func Fn7127(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn7129 github.com/goccy/linuxwasm2go/p6.Fn7129
func Fn7129(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7130 github.com/goccy/linuxwasm2go/p0.Fn7130
func Fn7130(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7131 github.com/goccy/linuxwasm2go/p6.Fn7131
func Fn7131(m *base.Module, l0 int64)
//go:linkname Fn7143 github.com/goccy/linuxwasm2go/p0.Fn7143
func Fn7143(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7145 github.com/goccy/linuxwasm2go/p0.Fn7145
func Fn7145(m *base.Module, l0 int64) int32
//go:linkname Fn7150 github.com/goccy/linuxwasm2go/p6.Fn7150
func Fn7150(m *base.Module, l0 int64)
//go:linkname Fn7160 github.com/goccy/linuxwasm2go/p3.Fn7160
func Fn7160(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn7165 github.com/goccy/linuxwasm2go/p4.Fn7165
func Fn7165(m *base.Module, l0 int64)
//go:linkname Fn7193 github.com/goccy/linuxwasm2go/p6.Fn7193
func Fn7193(m *base.Module, l0 int64)
//go:linkname Fn7194 github.com/goccy/linuxwasm2go/p6.Fn7194
func Fn7194(m *base.Module, l0 int64)
//go:linkname Fn7198 github.com/goccy/linuxwasm2go/p6.Fn7198
func Fn7198(m *base.Module, l0 int64)
//go:linkname Fn7227 github.com/goccy/linuxwasm2go/p3.Fn7227
func Fn7227(m *base.Module, l0 int64)
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p1.Fn7265
func Fn7265(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7283 github.com/goccy/linuxwasm2go/p6.Fn7283
func Fn7283(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7311 github.com/goccy/linuxwasm2go/p4.Fn7311
func Fn7311(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7339 github.com/goccy/linuxwasm2go/p4.Fn7339
func Fn7339(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7348 github.com/goccy/linuxwasm2go/p6.Fn7348
func Fn7348(m *base.Module, l0 int64) int32
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p6.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7360 github.com/goccy/linuxwasm2go/p6.Fn7360
func Fn7360(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7370 github.com/goccy/linuxwasm2go/p6.Fn7370
func Fn7370(m *base.Module, l0 int64)
//go:linkname Fn7371 github.com/goccy/linuxwasm2go/p4.Fn7371
func Fn7371(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p2.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p2.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7388 github.com/goccy/linuxwasm2go/p2.Fn7388
func Fn7388(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p4.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7395 github.com/goccy/linuxwasm2go/p0.Fn7395
func Fn7395(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7396 github.com/goccy/linuxwasm2go/p6.Fn7396
func Fn7396(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7402 github.com/goccy/linuxwasm2go/p4.Fn7402
func Fn7402(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p6.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p6.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7409 github.com/goccy/linuxwasm2go/p6.Fn7409
func Fn7409(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7413 github.com/goccy/linuxwasm2go/p6.Fn7413
func Fn7413(m *base.Module, l0 int64) int64
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p0.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p6.Fn7423
func Fn7423(m *base.Module, l0 int64)
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p0.Fn7427
func Fn7427(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p6.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7431 github.com/goccy/linuxwasm2go/p4.Fn7431
func Fn7431(m *base.Module, l0 int64)
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p4.Fn7432
func Fn7432(m *base.Module, l0 int64) int64
//go:linkname Fn7435 github.com/goccy/linuxwasm2go/p3.Fn7435
func Fn7435(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p0.Fn7456
func Fn7456(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7457 github.com/goccy/linuxwasm2go/p6.Fn7457
func Fn7457(m *base.Module, l0 int64) int32
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p6.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p6.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7461 github.com/goccy/linuxwasm2go/p4.Fn7461
func Fn7461(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p4.Fn7464
func Fn7464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int32
//go:linkname Fn7465 github.com/goccy/linuxwasm2go/p6.Fn7465
func Fn7465(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn7468 github.com/goccy/linuxwasm2go/p6.Fn7468
func Fn7468(m *base.Module, l0 int64) int64
//go:linkname Fn7469 github.com/goccy/linuxwasm2go/p6.Fn7469
func Fn7469(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn7496 github.com/goccy/linuxwasm2go/p4.Fn7496
func Fn7496(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7500 github.com/goccy/linuxwasm2go/p6.Fn7500
func Fn7500(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7501 github.com/goccy/linuxwasm2go/p1.Fn7501
func Fn7501(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p3.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7505 github.com/goccy/linuxwasm2go/p2.Fn7505
func Fn7505(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7506 github.com/goccy/linuxwasm2go/p4.Fn7506
func Fn7506(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7509 github.com/goccy/linuxwasm2go/p2.Fn7509
func Fn7509(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7510 github.com/goccy/linuxwasm2go/p3.Fn7510
func Fn7510(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p6.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p4.Fn7521
func Fn7521(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7547 github.com/goccy/linuxwasm2go/p4.Fn7547
func Fn7547(m *base.Module, l0 int64)
//go:linkname Fn7560 github.com/goccy/linuxwasm2go/p4.Fn7560
func Fn7560(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p2.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7581 github.com/goccy/linuxwasm2go/p6.Fn7581
func Fn7581(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p0.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p0.Fn7585
func Fn7585(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7589 github.com/goccy/linuxwasm2go/p6.Fn7589
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn7597 github.com/goccy/linuxwasm2go/p6.Fn7597
func Fn7597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7601 github.com/goccy/linuxwasm2go/p6.Fn7601
func Fn7601(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p3.Fn7611
func Fn7611(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7653 github.com/goccy/linuxwasm2go/p4.Fn7653
func Fn7653(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn7661 github.com/goccy/linuxwasm2go/p6.Fn7661
func Fn7661(m *base.Module, l0 int64)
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
//go:linkname Fn7684 github.com/goccy/linuxwasm2go/p4.Fn7684
func Fn7684(m *base.Module, l0 int64) int64
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p0.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7716 github.com/goccy/linuxwasm2go/p6.Fn7716
func Fn7716(m *base.Module, l0 int64)
//go:linkname Fn7734 github.com/goccy/linuxwasm2go/p6.Fn7734
func Fn7734(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7735 github.com/goccy/linuxwasm2go/p4.Fn7735
func Fn7735(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7737 github.com/goccy/linuxwasm2go/p3.Fn7737
func Fn7737(m *base.Module, l0 int64) int32
//go:linkname Fn7759 github.com/goccy/linuxwasm2go/p4.Fn7759
func Fn7759(m *base.Module, l0 int64) int64
//go:linkname Fn7776 github.com/goccy/linuxwasm2go/p6.Fn7776
func Fn7776(m *base.Module, l0 int64) int32
//go:linkname Fn7777 github.com/goccy/linuxwasm2go/p6.Fn7777
func Fn7777(m *base.Module, l0 int64) int32
//go:linkname Fn7778 github.com/goccy/linuxwasm2go/p6.Fn7778
func Fn7778(m *base.Module, l0 int64)
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p6.Fn7821
func Fn7821(m *base.Module, l0 int64)
//go:linkname Fn7842 github.com/goccy/linuxwasm2go/p6.Fn7842
func Fn7842(m *base.Module, l0 int64) int64
//go:linkname Fn7921 github.com/goccy/linuxwasm2go/p4.Fn7921
func Fn7921(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7979 github.com/goccy/linuxwasm2go/p2.Fn7979
func Fn7979(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p0.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p0.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p0.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p0.Fn8022
func Fn8022(m *base.Module, l0 int32) int32
//go:linkname Fn8027 github.com/goccy/linuxwasm2go/p4.Fn8027
func Fn8027(m *base.Module, l0 int64)
//go:linkname Fn8030 github.com/goccy/linuxwasm2go/p4.Fn8030
func Fn8030(m *base.Module, l0 int32, l1 int32, l2 int32)
//go:linkname Fn8057 github.com/goccy/linuxwasm2go/p6.Fn8057
func Fn8057(m *base.Module, l0 int64)
//go:linkname Fn8058 github.com/goccy/linuxwasm2go/p6.Fn8058
func Fn8058(m *base.Module, l0 int64)
//go:linkname Fn8060 github.com/goccy/linuxwasm2go/p4.Fn8060
func Fn8060(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8063 github.com/goccy/linuxwasm2go/p4.Fn8063
func Fn8063(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8066 github.com/goccy/linuxwasm2go/p4.Fn8066
func Fn8066(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8068 github.com/goccy/linuxwasm2go/p2.Fn8068
func Fn8068(m *base.Module, l0 int64) int32
//go:linkname Fn8069 github.com/goccy/linuxwasm2go/p6.Fn8069
func Fn8069(m *base.Module, l0 int64) int32
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p4.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p6.Fn8087
func Fn8087(m *base.Module, l0 int64) int64
//go:linkname Fn8089 github.com/goccy/linuxwasm2go/p6.Fn8089
func Fn8089(m *base.Module, l0 int64)
//go:linkname Fn8107 github.com/goccy/linuxwasm2go/p6.Fn8107
func Fn8107(m *base.Module, l0 int64)
//go:linkname Fn8112 github.com/goccy/linuxwasm2go/p6.Fn8112
func Fn8112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8113 github.com/goccy/linuxwasm2go/p6.Fn8113
func Fn8113(m *base.Module, l0 int64)
//go:linkname Fn8120 github.com/goccy/linuxwasm2go/p6.Fn8120
func Fn8120(m *base.Module, l0 int64)
//go:linkname Fn8137 github.com/goccy/linuxwasm2go/p6.Fn8137
func Fn8137(m *base.Module, l0 int64)
//go:linkname Fn8168 github.com/goccy/linuxwasm2go/p4.Fn8168
func Fn8168(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8178 github.com/goccy/linuxwasm2go/p6.Fn8178
func Fn8178(m *base.Module, l0 int64)
//go:linkname Fn8184 github.com/goccy/linuxwasm2go/p3.Fn8184
func Fn8184(m *base.Module, l0 int64)
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p4.Fn8192
func Fn8192(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8196 github.com/goccy/linuxwasm2go/p2.Fn8196
func Fn8196(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p6.Fn8218
func Fn8218(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8220 github.com/goccy/linuxwasm2go/p4.Fn8220
func Fn8220(m *base.Module, l0 int64) int64
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p6.Fn8227
func Fn8227(m *base.Module, l0 int64)
//go:linkname Fn8246 github.com/goccy/linuxwasm2go/p6.Fn8246
func Fn8246(m *base.Module, l0 int64) int64
//go:linkname Fn8262 github.com/goccy/linuxwasm2go/p4.Fn8262
func Fn8262(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p3.Fn8263
func Fn8263(m *base.Module, l0 int64)
//go:linkname Fn8269 github.com/goccy/linuxwasm2go/p6.Fn8269
func Fn8269(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn8270 github.com/goccy/linuxwasm2go/p6.Fn8270
func Fn8270(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p6.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p6.Fn8275
func Fn8275(m *base.Module, l0 int64)
//go:linkname Fn8280 github.com/goccy/linuxwasm2go/p3.Fn8280
func Fn8280(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p4.Fn8288
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn8302 github.com/goccy/linuxwasm2go/p4.Fn8302
func Fn8302(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p6.Fn8315
func Fn8315(m *base.Module, l0 int64)
//go:linkname Fn8336 github.com/goccy/linuxwasm2go/p6.Fn8336
func Fn8336(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8348 github.com/goccy/linuxwasm2go/p6.Fn8348
func Fn8348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p6.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8362 github.com/goccy/linuxwasm2go/p6.Fn8362
func Fn8362(m *base.Module, l0 int64)
//go:linkname Fn8376 github.com/goccy/linuxwasm2go/p4.Fn8376
func Fn8376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8381 github.com/goccy/linuxwasm2go/p6.Fn8381
func Fn8381(m *base.Module, l0 int64)
//go:linkname Fn8390 github.com/goccy/linuxwasm2go/p3.Fn8390
func Fn8390(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8417 github.com/goccy/linuxwasm2go/p4.Fn8417
func Fn8417(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn8441 github.com/goccy/linuxwasm2go/p6.Fn8441
func Fn8441(m *base.Module, l0 int64)
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p4.Fn8448
func Fn8448(m *base.Module, l0 int64)
//go:linkname Fn8506 github.com/goccy/linuxwasm2go/p4.Fn8506
func Fn8506(m *base.Module, l0 int64) int32
//go:linkname Fn8554 github.com/goccy/linuxwasm2go/p6.Fn8554
func Fn8554(m *base.Module) int64
//go:linkname Fn8555 github.com/goccy/linuxwasm2go/p6.Fn8555
func Fn8555(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8558 github.com/goccy/linuxwasm2go/p6.Fn8558
func Fn8558(m *base.Module, l0 int64)
//go:linkname Fn8563 github.com/goccy/linuxwasm2go/p6.Fn8563
func Fn8563(m *base.Module, l0 int64) int32
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p3.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8610 github.com/goccy/linuxwasm2go/p6.Fn8610
func Fn8610(m *base.Module, l0 int64)
//go:linkname Fn8614 github.com/goccy/linuxwasm2go/p2.Fn8614
func Fn8614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8629 github.com/goccy/linuxwasm2go/p6.Fn8629
func Fn8629(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p6.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8661 github.com/goccy/linuxwasm2go/p6.Fn8661
func Fn8661(m *base.Module, l0 int64)
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p1.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p6.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p2.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8667 github.com/goccy/linuxwasm2go/p6.Fn8667
func Fn8667(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8669 github.com/goccy/linuxwasm2go/p6.Fn8669
func Fn8669(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn8696 github.com/goccy/linuxwasm2go/p6.Fn8696
func Fn8696(m *base.Module, l0 int64) int32
//go:linkname Fn8699 github.com/goccy/linuxwasm2go/p6.Fn8699
func Fn8699(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8700 github.com/goccy/linuxwasm2go/p6.Fn8700
func Fn8700(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p6.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8740 github.com/goccy/linuxwasm2go/p1.Fn8740
func Fn8740(m *base.Module, l0 int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p4.Fn8744
func Fn8744(m *base.Module, l0 int64) int32
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p6.Fn8747
func Fn8747(m *base.Module, l0 int64)
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p1.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8782 github.com/goccy/linuxwasm2go/p4.Fn8782
func Fn8782(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p2.Fn8783
func Fn8783(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8795 github.com/goccy/linuxwasm2go/p3.Fn8795
func Fn8795(m *base.Module, l0 int64) int32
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
//go:linkname Fn8847 github.com/goccy/linuxwasm2go/p4.Fn8847
func Fn8847(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8881 github.com/goccy/linuxwasm2go/p6.Fn8881
func Fn8881(m *base.Module, l0 int64) int64
//go:linkname Fn8883 github.com/goccy/linuxwasm2go/p6.Fn8883
func Fn8883(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8939 github.com/goccy/linuxwasm2go/p4.Fn8939
func Fn8939(m *base.Module, l0 int32) int32
//go:linkname Fn8976 github.com/goccy/linuxwasm2go/p6.Fn8976
func Fn8976(m *base.Module, l0 int64)
//go:linkname Fn8979 github.com/goccy/linuxwasm2go/p4.Fn8979
func Fn8979(m *base.Module) int32
//go:linkname Fn9021 github.com/goccy/linuxwasm2go/p4.Fn9021
func Fn9021(m *base.Module, l0 int64) int64
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p6.Fn9024
func Fn9024(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn9026 github.com/goccy/linuxwasm2go/p6.Fn9026
func Fn9026(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9027 github.com/goccy/linuxwasm2go/p6.Fn9027
func Fn9027(m *base.Module, l0 int64) int32
//go:linkname Fn9028 github.com/goccy/linuxwasm2go/p6.Fn9028
func Fn9028(m *base.Module, l0 int64)
//go:linkname Fn9031 github.com/goccy/linuxwasm2go/p6.Fn9031
func Fn9031(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9032 github.com/goccy/linuxwasm2go/p6.Fn9032
func Fn9032(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9049 github.com/goccy/linuxwasm2go/p6.Fn9049
func Fn9049(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn9051 github.com/goccy/linuxwasm2go/p6.Fn9051
func Fn9051(m *base.Module) int64
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p4.Fn9055
func Fn9055(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p4.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9076 github.com/goccy/linuxwasm2go/p6.Fn9076
func Fn9076(m *base.Module, l0 int64) int64
//go:linkname Fn9077 github.com/goccy/linuxwasm2go/p6.Fn9077
func Fn9077(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9078 github.com/goccy/linuxwasm2go/p4.Fn9078
func Fn9078(m *base.Module, l0 int64) int64
//go:linkname Fn9095 github.com/goccy/linuxwasm2go/p4.Fn9095
func Fn9095(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9108 github.com/goccy/linuxwasm2go/p3.Fn9108
func Fn9108(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn9161 github.com/goccy/linuxwasm2go/p2.Fn9161
func Fn9161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn9226 github.com/goccy/linuxwasm2go/p4.Fn9226
func Fn9226(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p6.Fn9252
func Fn9252(m *base.Module, l0 int64)
//go:linkname Fn9255 github.com/goccy/linuxwasm2go/p6.Fn9255
func Fn9255(m *base.Module, l0 int64)
//go:linkname Fn9270 github.com/goccy/linuxwasm2go/p3.Fn9270
func Fn9270(m *base.Module, l0 int64)
//go:linkname Fn9272 github.com/goccy/linuxwasm2go/p2.Fn9272
func Fn9272(m *base.Module, l0 int64) int32
//go:linkname Fn9299 github.com/goccy/linuxwasm2go/p4.Fn9299
func Fn9299(m *base.Module, l0 int64)
//go:linkname Fn9302 github.com/goccy/linuxwasm2go/p6.Fn9302
func Fn9302(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9306 github.com/goccy/linuxwasm2go/p6.Fn9306
func Fn9306(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9314 github.com/goccy/linuxwasm2go/p3.Fn9314
func Fn9314(m *base.Module, l0 int64) int32
//go:linkname Fn9319 github.com/goccy/linuxwasm2go/p6.Fn9319
func Fn9319(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn9320 github.com/goccy/linuxwasm2go/p6.Fn9320
func Fn9320(m *base.Module, l0 int64)
//go:linkname Fn9321 github.com/goccy/linuxwasm2go/p1.Fn9321
func Fn9321(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9323 github.com/goccy/linuxwasm2go/p6.Fn9323
func Fn9323(m *base.Module, l0 int64)
//go:linkname Fn9329 github.com/goccy/linuxwasm2go/p6.Fn9329
func Fn9329(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32) int32
//go:linkname Fn9334 github.com/goccy/linuxwasm2go/p6.Fn9334
func Fn9334(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn9335 github.com/goccy/linuxwasm2go/p6.Fn9335
func Fn9335(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9342 github.com/goccy/linuxwasm2go/p4.Fn9342
func Fn9342(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9345 github.com/goccy/linuxwasm2go/p3.Fn9345
func Fn9345(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9348 github.com/goccy/linuxwasm2go/p2.Fn9348
func Fn9348(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9462 github.com/goccy/linuxwasm2go/p4.Fn9462
func Fn9462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9476 github.com/goccy/linuxwasm2go/p4.Fn9476
func Fn9476(m *base.Module, l0 int64) int32
//go:linkname Fn9484 github.com/goccy/linuxwasm2go/p2.Fn9484
func Fn9484(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn9486 github.com/goccy/linuxwasm2go/p6.Fn9486
func Fn9486(m *base.Module, l0 int64) int32
//go:linkname Fn9560 github.com/goccy/linuxwasm2go/p4.Fn9560
func Fn9560(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9572 github.com/goccy/linuxwasm2go/p6.Fn9572
func Fn9572(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9585 github.com/goccy/linuxwasm2go/p4.Fn9585
func Fn9585(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9599 github.com/goccy/linuxwasm2go/p2.Fn9599
func Fn9599(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9621 github.com/goccy/linuxwasm2go/p4.Fn9621
func Fn9621(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p3.Fn9651
func Fn9651(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9656 github.com/goccy/linuxwasm2go/p6.Fn9656
func Fn9656(m *base.Module, l0 int64)
//go:linkname Fn9659 github.com/goccy/linuxwasm2go/p6.Fn9659
func Fn9659(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9674 github.com/goccy/linuxwasm2go/p4.Fn9674
func Fn9674(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9678 github.com/goccy/linuxwasm2go/p6.Fn9678
func Fn9678(m *base.Module)
//go:linkname Fn9724 github.com/goccy/linuxwasm2go/p6.Fn9724
func Fn9724(m *base.Module, l0 int64)
//go:linkname Fn9734 github.com/goccy/linuxwasm2go/p6.Fn9734
func Fn9734(m *base.Module, l0 int64)
//go:linkname Fn9777 github.com/goccy/linuxwasm2go/p4.Fn9777
func Fn9777(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9907 github.com/goccy/linuxwasm2go/p4.Fn9907
func Fn9907(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9944 github.com/goccy/linuxwasm2go/p6.Fn9944
func Fn9944(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9947 github.com/goccy/linuxwasm2go/p4.Fn9947
func Fn9947(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9948 github.com/goccy/linuxwasm2go/p6.Fn9948
func Fn9948(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9953 github.com/goccy/linuxwasm2go/p3.Fn9953
func Fn9953(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn9954 github.com/goccy/linuxwasm2go/p4.Fn9954
func Fn9954(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9956 github.com/goccy/linuxwasm2go/p2.Fn9956
func Fn9956(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn9961 github.com/goccy/linuxwasm2go/p6.Fn9961
func Fn9961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9962 github.com/goccy/linuxwasm2go/p4.Fn9962
func Fn9962(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9969 github.com/goccy/linuxwasm2go/p1.Fn9969
func Fn9969(m *base.Module, l0 int32) int64
//go:linkname Fn9971 github.com/goccy/linuxwasm2go/p3.Fn9971
func Fn9971(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9972 github.com/goccy/linuxwasm2go/p4.Fn9972
func Fn9972(m *base.Module, l0 int64)
//go:linkname Fn9976 github.com/goccy/linuxwasm2go/p4.Fn9976
func Fn9976(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p4.Fn9978
func Fn9978(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9980 github.com/goccy/linuxwasm2go/p3.Fn9980
func Fn9980(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9990 github.com/goccy/linuxwasm2go/p6.Fn9990
func Fn9990(m *base.Module, l0 int64)
//go:linkname Fn10015 github.com/goccy/linuxwasm2go/p2.Fn10015
func Fn10015(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn10075 github.com/goccy/linuxwasm2go/p4.Fn10075
func Fn10075(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn10076 github.com/goccy/linuxwasm2go/p6.Fn10076
func Fn10076(m *base.Module, l0 int32)
//go:linkname Fn10100 github.com/goccy/linuxwasm2go/p6.Fn10100
func Fn10100(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10121 github.com/goccy/linuxwasm2go/p6.Fn10121
func Fn10121(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10124 github.com/goccy/linuxwasm2go/p6.Fn10124
func Fn10124(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10125 github.com/goccy/linuxwasm2go/p6.Fn10125
func Fn10125(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10126 github.com/goccy/linuxwasm2go/p6.Fn10126
func Fn10126(m *base.Module, l0 int64)
//go:linkname Fn10130 github.com/goccy/linuxwasm2go/p3.Fn10130
func Fn10130(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10136 github.com/goccy/linuxwasm2go/p4.Fn10136
func Fn10136(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10176 github.com/goccy/linuxwasm2go/p3.Fn10176
func Fn10176(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10177 github.com/goccy/linuxwasm2go/p6.Fn10177
func Fn10177(m *base.Module, l0 int64) int32
//go:linkname Fn10179 github.com/goccy/linuxwasm2go/p3.Fn10179
func Fn10179(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p6.Fn10181
func Fn10181(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10183 github.com/goccy/linuxwasm2go/p4.Fn10183
func Fn10183(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn10186 github.com/goccy/linuxwasm2go/p4.Fn10186
func Fn10186(m *base.Module, l0 int64)
//go:linkname Fn10188 github.com/goccy/linuxwasm2go/p6.Fn10188
func Fn10188(m *base.Module, l0 int64) int32
//go:linkname Fn10189 github.com/goccy/linuxwasm2go/p2.Fn10189
func Fn10189(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10200 github.com/goccy/linuxwasm2go/p2.Fn10200
func Fn10200(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10201 github.com/goccy/linuxwasm2go/p4.Fn10201
func Fn10201(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10202 github.com/goccy/linuxwasm2go/p4.Fn10202
func Fn10202(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10203 github.com/goccy/linuxwasm2go/p6.Fn10203
func Fn10203(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10204 github.com/goccy/linuxwasm2go/p3.Fn10204
func Fn10204(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10209 github.com/goccy/linuxwasm2go/p4.Fn10209
func Fn10209(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10247 github.com/goccy/linuxwasm2go/p6.Fn10247
func Fn10247(m *base.Module, l0 int64) int32
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p3.Fn10248
func Fn10248(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10269 github.com/goccy/linuxwasm2go/p3.Fn10269
func Fn10269(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p6.Fn10285
func Fn10285(m *base.Module, l0 int64)
//go:linkname Fn10287 github.com/goccy/linuxwasm2go/p6.Fn10287
func Fn10287(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10325 github.com/goccy/linuxwasm2go/p2.Fn10325
func Fn10325(m *base.Module, l0 int64) int32
//go:linkname Fn10355 github.com/goccy/linuxwasm2go/p6.Fn10355
func Fn10355(m *base.Module, l0 int64) int64
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p0.Fn10356
func Fn10356(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p6.Fn10357
func Fn10357(m *base.Module, l0 int64)
//go:linkname Fn10361 github.com/goccy/linuxwasm2go/p3.Fn10361
func Fn10361(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10365 github.com/goccy/linuxwasm2go/p0.Fn10365
func Fn10365(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn10384 github.com/goccy/linuxwasm2go/p4.Fn10384
func Fn10384(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p6.Fn10420
func Fn10420(m *base.Module, l0 int64)
//go:linkname Fn10421 github.com/goccy/linuxwasm2go/p4.Fn10421
func Fn10421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10422 github.com/goccy/linuxwasm2go/p3.Fn10422
func Fn10422(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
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
//go:linkname Fn10431 github.com/goccy/linuxwasm2go/p1.Fn10431
func Fn10431(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10434 github.com/goccy/linuxwasm2go/p2.Fn10434
func Fn10434(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10436 github.com/goccy/linuxwasm2go/p6.Fn10436
func Fn10436(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10438 github.com/goccy/linuxwasm2go/p6.Fn10438
func Fn10438(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p0.Fn10439
func Fn10439(m *base.Module, l0 int64)
//go:linkname Fn10440 github.com/goccy/linuxwasm2go/p0.Fn10440
func Fn10440(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p0.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10446 github.com/goccy/linuxwasm2go/p4.Fn10446
func Fn10446(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10453 github.com/goccy/linuxwasm2go/p4.Fn10453
func Fn10453(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10467 github.com/goccy/linuxwasm2go/p6.Fn10467
func Fn10467(m *base.Module, l0 int64)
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
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p3.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p0.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn10536 github.com/goccy/linuxwasm2go/p3.Fn10536
func Fn10536(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn10539 github.com/goccy/linuxwasm2go/p0.Fn10539
func Fn10539(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p0.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p0.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10549 github.com/goccy/linuxwasm2go/p4.Fn10549
func Fn10549(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32, l7 int64) int32
//go:linkname Fn10555 github.com/goccy/linuxwasm2go/p6.Fn10555
func Fn10555(m *base.Module, l0 int64) int32
//go:linkname Fn10561 github.com/goccy/linuxwasm2go/p6.Fn10561
func Fn10561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10574 github.com/goccy/linuxwasm2go/p0.Fn10574
func Fn10574(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10576 github.com/goccy/linuxwasm2go/p0.Fn10576
func Fn10576(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10579 github.com/goccy/linuxwasm2go/p6.Fn10579
func Fn10579(m *base.Module, l0 int64)
//go:linkname Fn10581 github.com/goccy/linuxwasm2go/p3.Fn10581
func Fn10581(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10584 github.com/goccy/linuxwasm2go/p0.Fn10584
func Fn10584(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10585 github.com/goccy/linuxwasm2go/p3.Fn10585
func Fn10585(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10589 github.com/goccy/linuxwasm2go/p0.Fn10589
func Fn10589(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10592 github.com/goccy/linuxwasm2go/p4.Fn10592
func Fn10592(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn10596 github.com/goccy/linuxwasm2go/p4.Fn10596
func Fn10596(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10597 github.com/goccy/linuxwasm2go/p6.Fn10597
func Fn10597(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10600 github.com/goccy/linuxwasm2go/p4.Fn10600
func Fn10600(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10606 github.com/goccy/linuxwasm2go/p6.Fn10606
func Fn10606(m *base.Module, l0 int64)
//go:linkname Fn10609 github.com/goccy/linuxwasm2go/p6.Fn10609
func Fn10609(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10610 github.com/goccy/linuxwasm2go/p6.Fn10610
func Fn10610(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p0.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p0.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p6.Fn10665
func Fn10665(m *base.Module)
//go:linkname Fn10666 github.com/goccy/linuxwasm2go/p6.Fn10666
func Fn10666(m *base.Module, l0 int64) int32
//go:linkname Fn10667 github.com/goccy/linuxwasm2go/p4.Fn10667
func Fn10667(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10670 github.com/goccy/linuxwasm2go/p6.Fn10670
func Fn10670(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10675 github.com/goccy/linuxwasm2go/p6.Fn10675
func Fn10675(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10685 github.com/goccy/linuxwasm2go/p6.Fn10685
func Fn10685(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10690 github.com/goccy/linuxwasm2go/p4.Fn10690
func Fn10690(m *base.Module, l0 int64)
//go:linkname Fn10692 github.com/goccy/linuxwasm2go/p6.Fn10692
func Fn10692(m *base.Module, l0 int64)
//go:linkname Fn10693 github.com/goccy/linuxwasm2go/p6.Fn10693
func Fn10693(m *base.Module, l0 int64) int64
//go:linkname Fn10694 github.com/goccy/linuxwasm2go/p2.Fn10694
func Fn10694(m *base.Module, l0 int64) int32
//go:linkname Fn10697 github.com/goccy/linuxwasm2go/p6.Fn10697
func Fn10697(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10701 github.com/goccy/linuxwasm2go/p6.Fn10701
func Fn10701(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10704 github.com/goccy/linuxwasm2go/p4.Fn10704
func Fn10704(m *base.Module, l0 int64) int32
//go:linkname Fn10708 github.com/goccy/linuxwasm2go/p6.Fn10708
func Fn10708(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10715 github.com/goccy/linuxwasm2go/p0.Fn10715
func Fn10715(m *base.Module, l0 int64)
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p6.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10719 github.com/goccy/linuxwasm2go/p0.Fn10719
func Fn10719(m *base.Module, l0 int64) int64
//go:linkname Fn10723 github.com/goccy/linuxwasm2go/p0.Fn10723
func Fn10723(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10724 github.com/goccy/linuxwasm2go/p0.Fn10724
func Fn10724(m *base.Module, l0 int64) int32
//go:linkname Fn10729 github.com/goccy/linuxwasm2go/p2.Fn10729
func Fn10729(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10730 github.com/goccy/linuxwasm2go/p4.Fn10730
func Fn10730(m *base.Module, l0 int64)
//go:linkname Fn10734 github.com/goccy/linuxwasm2go/p6.Fn10734
func Fn10734(m *base.Module, l0 int64)
//go:linkname Fn10737 github.com/goccy/linuxwasm2go/p4.Fn10737
func Fn10737(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn10743 github.com/goccy/linuxwasm2go/p4.Fn10743
func Fn10743(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10748 github.com/goccy/linuxwasm2go/p4.Fn10748
func Fn10748(m *base.Module, l0 int64)
//go:linkname Fn10759 github.com/goccy/linuxwasm2go/p4.Fn10759
func Fn10759(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10762 github.com/goccy/linuxwasm2go/p3.Fn10762
func Fn10762(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10771 github.com/goccy/linuxwasm2go/p6.Fn10771
func Fn10771(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10783 github.com/goccy/linuxwasm2go/p2.Fn10783
func Fn10783(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p3.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p4.Fn10805
func Fn10805(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10826 github.com/goccy/linuxwasm2go/p6.Fn10826
func Fn10826(m *base.Module, l0 int64)
//go:linkname Fn10841 github.com/goccy/linuxwasm2go/p6.Fn10841
func Fn10841(m *base.Module, l0 int64)
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p0.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10845 github.com/goccy/linuxwasm2go/p6.Fn10845
func Fn10845(m *base.Module, l0 int64)
//go:linkname Fn10851 github.com/goccy/linuxwasm2go/p6.Fn10851
func Fn10851(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10853 github.com/goccy/linuxwasm2go/p6.Fn10853
func Fn10853(m *base.Module, l0 int64)
//go:linkname Fn10854 github.com/goccy/linuxwasm2go/p6.Fn10854
func Fn10854(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p4.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10858 github.com/goccy/linuxwasm2go/p3.Fn10858
func Fn10858(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10861 github.com/goccy/linuxwasm2go/p6.Fn10861
func Fn10861(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn10862 github.com/goccy/linuxwasm2go/p2.Fn10862
func Fn10862(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10868 github.com/goccy/linuxwasm2go/p6.Fn10868
func Fn10868(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10869 github.com/goccy/linuxwasm2go/p3.Fn10869
func Fn10869(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10872 github.com/goccy/linuxwasm2go/p2.Fn10872
func Fn10872(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10914 github.com/goccy/linuxwasm2go/p4.Fn10914
func Fn10914(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p6.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p6.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10928 github.com/goccy/linuxwasm2go/p6.Fn10928
func Fn10928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn10931 github.com/goccy/linuxwasm2go/p6.Fn10931
func Fn10931(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10935 github.com/goccy/linuxwasm2go/p2.Fn10935
func Fn10935(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int32
//go:linkname Fn10953 github.com/goccy/linuxwasm2go/p4.Fn10953
func Fn10953(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10961 github.com/goccy/linuxwasm2go/p6.Fn10961
func Fn10961(m *base.Module, l0 int64) int32
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p0.Fn10976
func Fn10976(m *base.Module) int32
//go:linkname Fn10983 github.com/goccy/linuxwasm2go/p4.Fn10983
func Fn10983(m *base.Module, l0 int64)
//go:linkname Fn10986 github.com/goccy/linuxwasm2go/p0.Fn10986
func Fn10986(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10997 github.com/goccy/linuxwasm2go/p2.Fn10997
func Fn10997(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11076 github.com/goccy/linuxwasm2go/p3.Fn11076
func Fn11076(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11189 github.com/goccy/linuxwasm2go/p6.Fn11189
func Fn11189(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11190 github.com/goccy/linuxwasm2go/p6.Fn11190
func Fn11190(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11203 github.com/goccy/linuxwasm2go/p4.Fn11203
func Fn11203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11204 github.com/goccy/linuxwasm2go/p4.Fn11204
func Fn11204(m *base.Module, l0 int64) int64
//go:linkname Fn11207 github.com/goccy/linuxwasm2go/p0.Fn11207
func Fn11207(m *base.Module, l0 int64)
//go:linkname Fn11208 github.com/goccy/linuxwasm2go/p4.Fn11208
func Fn11208(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn11216 github.com/goccy/linuxwasm2go/p6.Fn11216
func Fn11216(m *base.Module, l0 int64)
//go:linkname Fn11217 github.com/goccy/linuxwasm2go/p6.Fn11217
func Fn11217(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11218 github.com/goccy/linuxwasm2go/p6.Fn11218
func Fn11218(m *base.Module, l0 int64) int32
//go:linkname Fn11219 github.com/goccy/linuxwasm2go/p4.Fn11219
func Fn11219(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11221 github.com/goccy/linuxwasm2go/p6.Fn11221
func Fn11221(m *base.Module, l0 int64) int32
//go:linkname Fn11223 github.com/goccy/linuxwasm2go/p6.Fn11223
func Fn11223(m *base.Module, l0 int64)
//go:linkname Fn11241 github.com/goccy/linuxwasm2go/p3.Fn11241
func Fn11241(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11252 github.com/goccy/linuxwasm2go/p6.Fn11252
func Fn11252(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11256 github.com/goccy/linuxwasm2go/p3.Fn11256
func Fn11256(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn11259 github.com/goccy/linuxwasm2go/p2.Fn11259
func Fn11259(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn11260 github.com/goccy/linuxwasm2go/p4.Fn11260
func Fn11260(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11261 github.com/goccy/linuxwasm2go/p4.Fn11261
func Fn11261(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11275 github.com/goccy/linuxwasm2go/p0.Fn11275
func Fn11275(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p4.Fn11389
func Fn11389(m *base.Module, l0 int64) int64
//go:linkname Fn11390 github.com/goccy/linuxwasm2go/p0.Fn11390
func Fn11390(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11391 github.com/goccy/linuxwasm2go/p0.Fn11391
func Fn11391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11394 github.com/goccy/linuxwasm2go/p3.Fn11394
func Fn11394(m *base.Module, l0 int64) int32
//go:linkname Fn11398 github.com/goccy/linuxwasm2go/p4.Fn11398
func Fn11398(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11455 github.com/goccy/linuxwasm2go/p0.Fn11455
func Fn11455(m *base.Module, l0 int64)
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p6.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p6.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11469 github.com/goccy/linuxwasm2go/p6.Fn11469
func Fn11469(m *base.Module, l0 int64)
//go:linkname Fn11473 github.com/goccy/linuxwasm2go/p3.Fn11473
func Fn11473(m *base.Module, l0 int64)
//go:linkname Fn11474 github.com/goccy/linuxwasm2go/p3.Fn11474
func Fn11474(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11498 github.com/goccy/linuxwasm2go/p0.Fn11498
func Fn11498(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p0.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11503 github.com/goccy/linuxwasm2go/p0.Fn11503
func Fn11503(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11505 github.com/goccy/linuxwasm2go/p3.Fn11505
func Fn11505(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn11508 github.com/goccy/linuxwasm2go/p3.Fn11508
func Fn11508(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11511 github.com/goccy/linuxwasm2go/p3.Fn11511
func Fn11511(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p0.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11514 github.com/goccy/linuxwasm2go/p4.Fn11514
func Fn11514(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p6.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11549 github.com/goccy/linuxwasm2go/p3.Fn11549
func Fn11549(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11550 github.com/goccy/linuxwasm2go/p0.Fn11550
func Fn11550(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11573 github.com/goccy/linuxwasm2go/p3.Fn11573
func Fn11573(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11592 github.com/goccy/linuxwasm2go/p4.Fn11592
func Fn11592(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11598 github.com/goccy/linuxwasm2go/p6.Fn11598
func Fn11598(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11600 github.com/goccy/linuxwasm2go/p6.Fn11600
func Fn11600(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11601 github.com/goccy/linuxwasm2go/p6.Fn11601
func Fn11601(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11602 github.com/goccy/linuxwasm2go/p3.Fn11602
func Fn11602(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p0.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn11618 github.com/goccy/linuxwasm2go/p6.Fn11618
func Fn11618(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11620 github.com/goccy/linuxwasm2go/p6.Fn11620
func Fn11620(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11631 github.com/goccy/linuxwasm2go/p6.Fn11631
func Fn11631(m *base.Module, l0 int64)
//go:linkname Fn11635 github.com/goccy/linuxwasm2go/p6.Fn11635
func Fn11635(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11637 github.com/goccy/linuxwasm2go/p4.Fn11637
func Fn11637(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11639 github.com/goccy/linuxwasm2go/p2.Fn11639
func Fn11639(m *base.Module, l0 int64) int32
//go:linkname Fn11670 github.com/goccy/linuxwasm2go/p3.Fn11670
func Fn11670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p6.Fn11673
func Fn11673(m *base.Module, l0 int64)
//go:linkname Fn11674 github.com/goccy/linuxwasm2go/p6.Fn11674
func Fn11674(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11697 github.com/goccy/linuxwasm2go/p6.Fn11697
func Fn11697(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11702 github.com/goccy/linuxwasm2go/p4.Fn11702
func Fn11702(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11705 github.com/goccy/linuxwasm2go/p4.Fn11705
func Fn11705(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11708 github.com/goccy/linuxwasm2go/p3.Fn11708
func Fn11708(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn11738 github.com/goccy/linuxwasm2go/p2.Fn11738
func Fn11738(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11741 github.com/goccy/linuxwasm2go/p4.Fn11741
func Fn11741(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11746 github.com/goccy/linuxwasm2go/p4.Fn11746
func Fn11746(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11761 github.com/goccy/linuxwasm2go/p3.Fn11761
func Fn11761(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11770 github.com/goccy/linuxwasm2go/p6.Fn11770
func Fn11770(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11772 github.com/goccy/linuxwasm2go/p6.Fn11772
func Fn11772(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11773 github.com/goccy/linuxwasm2go/p4.Fn11773
func Fn11773(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11778 github.com/goccy/linuxwasm2go/p4.Fn11778
func Fn11778(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p4.Fn11817
func Fn11817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11847 github.com/goccy/linuxwasm2go/p4.Fn11847
func Fn11847(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn11857 github.com/goccy/linuxwasm2go/p3.Fn11857
func Fn11857(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64) int32
//go:linkname Fn11861 github.com/goccy/linuxwasm2go/p4.Fn11861
func Fn11861(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11866 github.com/goccy/linuxwasm2go/p3.Fn11866
func Fn11866(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64, l11 int32) int32
//go:linkname Fn11877 github.com/goccy/linuxwasm2go/p4.Fn11877
func Fn11877(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p4.Fn11901
func Fn11901(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64) int32
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p3.Fn11912
func Fn11912(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11915 github.com/goccy/linuxwasm2go/p3.Fn11915
func Fn11915(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12048 github.com/goccy/linuxwasm2go/p3.Fn12048
func Fn12048(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12050 github.com/goccy/linuxwasm2go/p3.Fn12050
func Fn12050(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12139 github.com/goccy/linuxwasm2go/p4.Fn12139
func Fn12139(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12140 github.com/goccy/linuxwasm2go/p3.Fn12140
func Fn12140(m *base.Module, l0 int64)
//go:linkname Fn12175 github.com/goccy/linuxwasm2go/p6.Fn12175
func Fn12175(m *base.Module, l0 int64) int32
//go:linkname Fn12222 github.com/goccy/linuxwasm2go/p6.Fn12222
func Fn12222(m *base.Module, l0 int64)
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p3.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12227 github.com/goccy/linuxwasm2go/p4.Fn12227
func Fn12227(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12230 github.com/goccy/linuxwasm2go/p6.Fn12230
func Fn12230(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12232 github.com/goccy/linuxwasm2go/p3.Fn12232
func Fn12232(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn12274 github.com/goccy/linuxwasm2go/p3.Fn12274
func Fn12274(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12282 github.com/goccy/linuxwasm2go/p3.Fn12282
func Fn12282(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12286 github.com/goccy/linuxwasm2go/p4.Fn12286
func Fn12286(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p3.Fn12300
func Fn12300(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12302 github.com/goccy/linuxwasm2go/p3.Fn12302
func Fn12302(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12309 github.com/goccy/linuxwasm2go/p6.Fn12309
func Fn12309(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12313 github.com/goccy/linuxwasm2go/p3.Fn12313
func Fn12313(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12318 github.com/goccy/linuxwasm2go/p2.Fn12318
func Fn12318(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12322 github.com/goccy/linuxwasm2go/p2.Fn12322
func Fn12322(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32
//go:linkname Fn12324 github.com/goccy/linuxwasm2go/p6.Fn12324
func Fn12324(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12328 github.com/goccy/linuxwasm2go/p4.Fn12328
func Fn12328(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn12334 github.com/goccy/linuxwasm2go/p4.Fn12334
func Fn12334(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p1.Fn12335
func Fn12335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn12338 github.com/goccy/linuxwasm2go/p2.Fn12338
func Fn12338(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn12346 github.com/goccy/linuxwasm2go/p4.Fn12346
func Fn12346(m *base.Module, l0 int64)
//go:linkname Fn12349 github.com/goccy/linuxwasm2go/p4.Fn12349
func Fn12349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int64
//go:linkname Fn12352 github.com/goccy/linuxwasm2go/p6.Fn12352
func Fn12352(m *base.Module, l0 int64)
//go:linkname Fn12363 github.com/goccy/linuxwasm2go/p6.Fn12363
func Fn12363(m *base.Module, l0 int64)
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p6.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12382 github.com/goccy/linuxwasm2go/p4.Fn12382
func Fn12382(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12385 github.com/goccy/linuxwasm2go/p4.Fn12385
func Fn12385(m *base.Module, l0 int64)
//go:linkname Fn12388 github.com/goccy/linuxwasm2go/p3.Fn12388
func Fn12388(m *base.Module, l0 int64)
//go:linkname Fn12417 github.com/goccy/linuxwasm2go/p2.Fn12417
func Fn12417(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p4.Fn12421
func Fn12421(m *base.Module, l0 int64)
//go:linkname Fn12444 github.com/goccy/linuxwasm2go/p4.Fn12444
func Fn12444(m *base.Module, l0 int64)
//go:linkname Fn12448 github.com/goccy/linuxwasm2go/p4.Fn12448
func Fn12448(m *base.Module, l0 int64)
//go:linkname Fn12481 github.com/goccy/linuxwasm2go/p3.Fn12481
func Fn12481(m *base.Module, l0 int64)
//go:linkname Fn12494 github.com/goccy/linuxwasm2go/p6.Fn12494
func Fn12494(m *base.Module, l0 int64)
//go:linkname Fn12500 github.com/goccy/linuxwasm2go/p3.Fn12500
func Fn12500(m *base.Module, l0 int64)
//go:linkname Fn12502 github.com/goccy/linuxwasm2go/p1.Fn12502
func Fn12502(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12503 github.com/goccy/linuxwasm2go/p6.Fn12503
func Fn12503(m *base.Module, l0 int64)
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p2.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12539 github.com/goccy/linuxwasm2go/p3.Fn12539
func Fn12539(m *base.Module, l0 int64)
//go:linkname Fn12569 github.com/goccy/linuxwasm2go/p4.Fn12569
func Fn12569(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12579 github.com/goccy/linuxwasm2go/p3.Fn12579
func Fn12579(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12581 github.com/goccy/linuxwasm2go/p6.Fn12581
func Fn12581(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12594 github.com/goccy/linuxwasm2go/p3.Fn12594
func Fn12594(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12599 github.com/goccy/linuxwasm2go/p4.Fn12599
func Fn12599(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12621 github.com/goccy/linuxwasm2go/p3.Fn12621
func Fn12621(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12626 github.com/goccy/linuxwasm2go/p4.Fn12626
func Fn12626(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12628 github.com/goccy/linuxwasm2go/p4.Fn12628
func Fn12628(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12704 github.com/goccy/linuxwasm2go/p2.Fn12704
func Fn12704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p2.Fn12723
func Fn12723(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12728 github.com/goccy/linuxwasm2go/p3.Fn12728
func Fn12728(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12741 github.com/goccy/linuxwasm2go/p6.Fn12741
func Fn12741(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12744 github.com/goccy/linuxwasm2go/p3.Fn12744
func Fn12744(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32)
//go:linkname Fn12763 github.com/goccy/linuxwasm2go/p4.Fn12763
func Fn12763(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12781 github.com/goccy/linuxwasm2go/p4.Fn12781
func Fn12781(m *base.Module, l0 int64)
//go:linkname Fn12819 github.com/goccy/linuxwasm2go/p4.Fn12819
func Fn12819(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12826 github.com/goccy/linuxwasm2go/p4.Fn12826
func Fn12826(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12827 github.com/goccy/linuxwasm2go/p4.Fn12827
func Fn12827(m *base.Module, l0 int64)
//go:linkname Fn12828 github.com/goccy/linuxwasm2go/p4.Fn12828
func Fn12828(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12834 github.com/goccy/linuxwasm2go/p3.Fn12834
func Fn12834(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn12841 github.com/goccy/linuxwasm2go/p4.Fn12841
func Fn12841(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12870 github.com/goccy/linuxwasm2go/p3.Fn12870
func Fn12870(m *base.Module, l0 int64)
//go:linkname Fn12871 github.com/goccy/linuxwasm2go/p2.Fn12871
func Fn12871(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12888 github.com/goccy/linuxwasm2go/p3.Fn12888
func Fn12888(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int32)
//go:linkname Fn12893 github.com/goccy/linuxwasm2go/p6.Fn12893
func Fn12893(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12894 github.com/goccy/linuxwasm2go/p4.Fn12894
func Fn12894(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p3.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12910 github.com/goccy/linuxwasm2go/p3.Fn12910
func Fn12910(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12912 github.com/goccy/linuxwasm2go/p6.Fn12912
func Fn12912(m *base.Module, l0 int64)
//go:linkname Fn12935 github.com/goccy/linuxwasm2go/p4.Fn12935
func Fn12935(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p3.Fn12963
func Fn12963(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12965 github.com/goccy/linuxwasm2go/p2.Fn12965
func Fn12965(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12966 github.com/goccy/linuxwasm2go/p2.Fn12966
func Fn12966(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12969 github.com/goccy/linuxwasm2go/p4.Fn12969
func Fn12969(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn13003 github.com/goccy/linuxwasm2go/p4.Fn13003
func Fn13003(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13015 github.com/goccy/linuxwasm2go/p4.Fn13015
func Fn13015(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13037 github.com/goccy/linuxwasm2go/p4.Fn13037
func Fn13037(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn13098 github.com/goccy/linuxwasm2go/p6.Fn13098
func Fn13098(m *base.Module, l0 int64)
//go:linkname Fn13105 github.com/goccy/linuxwasm2go/p3.Fn13105
func Fn13105(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn13146 github.com/goccy/linuxwasm2go/p6.Fn13146
func Fn13146(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p4.Fn13208
func Fn13208(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn13221 github.com/goccy/linuxwasm2go/p4.Fn13221
func Fn13221(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn13242 github.com/goccy/linuxwasm2go/p6.Fn13242
func Fn13242(m *base.Module, l0 int64)
//go:linkname Fn13243 github.com/goccy/linuxwasm2go/p4.Fn13243
func Fn13243(m *base.Module, l0 int64)
//go:linkname Fn13244 github.com/goccy/linuxwasm2go/p6.Fn13244
func Fn13244(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13245 github.com/goccy/linuxwasm2go/p6.Fn13245
func Fn13245(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p4.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13248 github.com/goccy/linuxwasm2go/p6.Fn13248
func Fn13248(m *base.Module, l0 int64)
//go:linkname Fn13250 github.com/goccy/linuxwasm2go/p6.Fn13250
func Fn13250(m *base.Module, l0 int64)
//go:linkname Fn13275 github.com/goccy/linuxwasm2go/p4.Fn13275
func Fn13275(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p6.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13280 github.com/goccy/linuxwasm2go/p3.Fn13280
func Fn13280(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13281 github.com/goccy/linuxwasm2go/p3.Fn13281
func Fn13281(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn13294 github.com/goccy/linuxwasm2go/p3.Fn13294
func Fn13294(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13385 github.com/goccy/linuxwasm2go/p6.Fn13385
func Fn13385(m *base.Module, l0 int64)
//go:linkname Fn13389 github.com/goccy/linuxwasm2go/p3.Fn13389
func Fn13389(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13407 github.com/goccy/linuxwasm2go/p4.Fn13407
func Fn13407(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn13410 github.com/goccy/linuxwasm2go/p6.Fn13410
func Fn13410(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13420 github.com/goccy/linuxwasm2go/p4.Fn13420
func Fn13420(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn13421 github.com/goccy/linuxwasm2go/p6.Fn13421
func Fn13421(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13424 github.com/goccy/linuxwasm2go/p6.Fn13424
func Fn13424(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13431 github.com/goccy/linuxwasm2go/p6.Fn13431
func Fn13431(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13434 github.com/goccy/linuxwasm2go/p6.Fn13434
func Fn13434(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13445 github.com/goccy/linuxwasm2go/p6.Fn13445
func Fn13445(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13454 github.com/goccy/linuxwasm2go/p4.Fn13454
func Fn13454(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13464 github.com/goccy/linuxwasm2go/p6.Fn13464
func Fn13464(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13469 github.com/goccy/linuxwasm2go/p4.Fn13469
func Fn13469(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64)
//go:linkname Fn13472 github.com/goccy/linuxwasm2go/p6.Fn13472
func Fn13472(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13476 github.com/goccy/linuxwasm2go/p4.Fn13476
func Fn13476(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13482 github.com/goccy/linuxwasm2go/p2.Fn13482
func Fn13482(m *base.Module, l0 int64)
//go:linkname Fn13485 github.com/goccy/linuxwasm2go/p3.Fn13485
func Fn13485(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13493 github.com/goccy/linuxwasm2go/p2.Fn13493
func Fn13493(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p4.Fn13512
func Fn13512(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13527 github.com/goccy/linuxwasm2go/p6.Fn13527
func Fn13527(m *base.Module, l0 int64)
//go:linkname Fn13531 github.com/goccy/linuxwasm2go/p4.Fn13531
func Fn13531(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn13681 github.com/goccy/linuxwasm2go/p3.Fn13681
func Fn13681(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int64)
//go:linkname Fn13705 github.com/goccy/linuxwasm2go/p6.Fn13705
func Fn13705(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p4.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13712 github.com/goccy/linuxwasm2go/p6.Fn13712
func Fn13712(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13724 github.com/goccy/linuxwasm2go/p6.Fn13724
func Fn13724(m *base.Module, l0 int64) int32
//go:linkname Fn13736 github.com/goccy/linuxwasm2go/p2.Fn13736
func Fn13736(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32, l9 int64, l10 int32, l11 int64)
//go:linkname Fn13925 github.com/goccy/linuxwasm2go/p6.Fn13925
func Fn13925(m *base.Module, l0 int64) int32
//go:linkname Fn13926 github.com/goccy/linuxwasm2go/p6.Fn13926
func Fn13926(m *base.Module, l0 int64) int32
//go:linkname Fn13931 github.com/goccy/linuxwasm2go/p4.Fn13931
func Fn13931(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13959 github.com/goccy/linuxwasm2go/p4.Fn13959
func Fn13959(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13963 github.com/goccy/linuxwasm2go/p4.Fn13963
func Fn13963(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p4.Fn13965
func Fn13965(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p2.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13974 github.com/goccy/linuxwasm2go/p3.Fn13974
func Fn13974(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13976 github.com/goccy/linuxwasm2go/p4.Fn13976
func Fn13976(m *base.Module, l0 int64)
//go:linkname Fn13989 github.com/goccy/linuxwasm2go/p3.Fn13989
func Fn13989(m *base.Module, l0 int64)
//go:linkname Fn14012 github.com/goccy/linuxwasm2go/p3.Fn14012
func Fn14012(m *base.Module, l0 int64)
//go:linkname Fn14048 github.com/goccy/linuxwasm2go/p6.Fn14048
func Fn14048(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p4.Fn14049
func Fn14049(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p2.Fn14051
func Fn14051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14058 github.com/goccy/linuxwasm2go/p4.Fn14058
func Fn14058(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14062 github.com/goccy/linuxwasm2go/p4.Fn14062
func Fn14062(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn14063 github.com/goccy/linuxwasm2go/p4.Fn14063
func Fn14063(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p6.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p6.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14089 github.com/goccy/linuxwasm2go/p6.Fn14089
func Fn14089(m *base.Module, l0 int64, l1 int32, l2 int32) int64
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
//go:linkname Fn14099 github.com/goccy/linuxwasm2go/p6.Fn14099
func Fn14099(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p6.Fn14105
func Fn14105(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14107 github.com/goccy/linuxwasm2go/p6.Fn14107
func Fn14107(m *base.Module, l0 int64)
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
//go:linkname Fn14138 github.com/goccy/linuxwasm2go/p2.Fn14138
func Fn14138(m *base.Module, l0 int64) int32
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p6.Fn14140
func Fn14140(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14141 github.com/goccy/linuxwasm2go/p6.Fn14141
func Fn14141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p6.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14143 github.com/goccy/linuxwasm2go/p6.Fn14143
func Fn14143(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14144 github.com/goccy/linuxwasm2go/p3.Fn14144
func Fn14144(m *base.Module, l0 int64) int32
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p3.Fn14151
func Fn14151(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14161 github.com/goccy/linuxwasm2go/p4.Fn14161
func Fn14161(m *base.Module, l0 int64) int32
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p6.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14190 github.com/goccy/linuxwasm2go/p1.Fn14190
func Fn14190(m *base.Module, l0 int64) int32
//go:linkname Fn14192 github.com/goccy/linuxwasm2go/p2.Fn14192
func Fn14192(m *base.Module, l0 int64) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p4.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14226 github.com/goccy/linuxwasm2go/p6.Fn14226
func Fn14226(m *base.Module, l0 int64)
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p3.Fn14243
func Fn14243(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14256 github.com/goccy/linuxwasm2go/p6.Fn14256
func Fn14256(m *base.Module, l0 int64)
//go:linkname Fn14273 github.com/goccy/linuxwasm2go/p4.Fn14273
func Fn14273(m *base.Module, l0 int64)
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p6.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14286 github.com/goccy/linuxwasm2go/p6.Fn14286
func Fn14286(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p4.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14292 github.com/goccy/linuxwasm2go/p4.Fn14292
func Fn14292(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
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
//go:linkname Fn14340 github.com/goccy/linuxwasm2go/p4.Fn14340
func Fn14340(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn14345 github.com/goccy/linuxwasm2go/p6.Fn14345
func Fn14345(m *base.Module, l0 int64) int64
//go:linkname Fn14361 github.com/goccy/linuxwasm2go/p4.Fn14361
func Fn14361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14388 github.com/goccy/linuxwasm2go/p3.Fn14388
func Fn14388(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14424 github.com/goccy/linuxwasm2go/p4.Fn14424
func Fn14424(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p0.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p0.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p3.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14438 github.com/goccy/linuxwasm2go/p6.Fn14438
func Fn14438(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p0.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14441 github.com/goccy/linuxwasm2go/p6.Fn14441
func Fn14441(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14444 github.com/goccy/linuxwasm2go/p0.Fn14444
func Fn14444(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p0.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p0.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14454 github.com/goccy/linuxwasm2go/p6.Fn14454
func Fn14454(m *base.Module, l0 int64)
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p6.Fn14455
func Fn14455(m *base.Module, l0 int64)
//go:linkname Fn14459 github.com/goccy/linuxwasm2go/p6.Fn14459
func Fn14459(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14461 github.com/goccy/linuxwasm2go/p6.Fn14461
func Fn14461(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14462 github.com/goccy/linuxwasm2go/p6.Fn14462
func Fn14462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14463 github.com/goccy/linuxwasm2go/p6.Fn14463
func Fn14463(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p3.Fn14464
func Fn14464(m *base.Module, l0 int64) int32
//go:linkname Fn14468 github.com/goccy/linuxwasm2go/p6.Fn14468
func Fn14468(m *base.Module, l0 int64) int64
//go:linkname Fn14470 github.com/goccy/linuxwasm2go/p6.Fn14470
func Fn14470(m *base.Module, l0 int64)
//go:linkname Fn14474 github.com/goccy/linuxwasm2go/p6.Fn14474
func Fn14474(m *base.Module, l0 int64) int32
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p6.Fn14475
func Fn14475(m *base.Module, l0 int64)
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p3.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14484 github.com/goccy/linuxwasm2go/p6.Fn14484
func Fn14484(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14490 github.com/goccy/linuxwasm2go/p3.Fn14490
func Fn14490(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p4.Fn14497
func Fn14497(m *base.Module, l0 int64) int64
//go:linkname Fn14498 github.com/goccy/linuxwasm2go/p0.Fn14498
func Fn14498(m *base.Module, l0 int64) int32
//go:linkname Fn14513 github.com/goccy/linuxwasm2go/p0.Fn14513
func Fn14513(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14514 github.com/goccy/linuxwasm2go/p0.Fn14514
func Fn14514(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14515 github.com/goccy/linuxwasm2go/p0.Fn14515
func Fn14515(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14517 github.com/goccy/linuxwasm2go/p0.Fn14517
func Fn14517(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p0.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14521 github.com/goccy/linuxwasm2go/p6.Fn14521
func Fn14521(m *base.Module, l0 int64)
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p0.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14524 github.com/goccy/linuxwasm2go/p4.Fn14524
func Fn14524(m *base.Module, l0 int64)
//go:linkname Fn14529 github.com/goccy/linuxwasm2go/p0.Fn14529
func Fn14529(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14539 github.com/goccy/linuxwasm2go/p0.Fn14539
func Fn14539(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14541 github.com/goccy/linuxwasm2go/p6.Fn14541
func Fn14541(m *base.Module, l0 int64) int32
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p0.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p0.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p4.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p3.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14550 github.com/goccy/linuxwasm2go/p6.Fn14550
func Fn14550(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14551 github.com/goccy/linuxwasm2go/p4.Fn14551
func Fn14551(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14552 github.com/goccy/linuxwasm2go/p6.Fn14552
func Fn14552(m *base.Module, l0 int64) int64
//go:linkname Fn14553 github.com/goccy/linuxwasm2go/p6.Fn14553
func Fn14553(m *base.Module, l0 int64) int64
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p4.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14560 github.com/goccy/linuxwasm2go/p4.Fn14560
func Fn14560(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p4.Fn14563
func Fn14563(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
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
//go:linkname Fn14578 github.com/goccy/linuxwasm2go/p6.Fn14578
func Fn14578(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14581 github.com/goccy/linuxwasm2go/p6.Fn14581
func Fn14581(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14584 github.com/goccy/linuxwasm2go/p4.Fn14584
func Fn14584(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn14590 github.com/goccy/linuxwasm2go/p6.Fn14590
func Fn14590(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14591 github.com/goccy/linuxwasm2go/p6.Fn14591
func Fn14591(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn14594 github.com/goccy/linuxwasm2go/p6.Fn14594
func Fn14594(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14595 github.com/goccy/linuxwasm2go/p6.Fn14595
func Fn14595(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14596 github.com/goccy/linuxwasm2go/p6.Fn14596
func Fn14596(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p0.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14607 github.com/goccy/linuxwasm2go/p0.Fn14607
func Fn14607(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p0.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14610 github.com/goccy/linuxwasm2go/p0.Fn14610
func Fn14610(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14611 github.com/goccy/linuxwasm2go/p2.Fn14611
func Fn14611(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p0.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p6.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14632 github.com/goccy/linuxwasm2go/p4.Fn14632
func Fn14632(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14635 github.com/goccy/linuxwasm2go/p0.Fn14635
func Fn14635(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p0.Fn14637
func Fn14637(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14639 github.com/goccy/linuxwasm2go/p4.Fn14639
func Fn14639(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn14640 github.com/goccy/linuxwasm2go/p6.Fn14640
func Fn14640(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p6.Fn14643
func Fn14643(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14644 github.com/goccy/linuxwasm2go/p6.Fn14644
func Fn14644(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14647 github.com/goccy/linuxwasm2go/p6.Fn14647
func Fn14647(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn15673 github.com/goccy/linuxwasm2go/p3.Fn15673
func Fn15673(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn15756 github.com/goccy/linuxwasm2go/p4.Fn15756
func Fn15756(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15757 github.com/goccy/linuxwasm2go/p4.Fn15757
func Fn15757(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15758 github.com/goccy/linuxwasm2go/p4.Fn15758
func Fn15758(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p6.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15767 github.com/goccy/linuxwasm2go/p6.Fn15767
func Fn15767(m *base.Module)
//go:linkname Fn15791 github.com/goccy/linuxwasm2go/p1.Fn15791
func Fn15791(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15793 github.com/goccy/linuxwasm2go/p2.Fn15793
func Fn15793(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15794 github.com/goccy/linuxwasm2go/p1.Fn15794
func Fn15794(m *base.Module, l0 int64, l1 int32)
