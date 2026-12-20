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
//go:linkname Fn164 github.com/goccy/linuxwasm2go/p0.Fn164
func Fn164(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn176 github.com/goccy/linuxwasm2go/p6.Fn176
func Fn176(m *base.Module, l0 int64)
//go:linkname Fn181 github.com/goccy/linuxwasm2go/p0.Fn181
func Fn181(m *base.Module, l0 int64)
//go:linkname Fn195 github.com/goccy/linuxwasm2go/p2.Fn195
func Fn195(m *base.Module, l0 int64)
//go:linkname Fn200 github.com/goccy/linuxwasm2go/p6.Fn200
func Fn200(m *base.Module, l0 int32)
//go:linkname Fn204 github.com/goccy/linuxwasm2go/p6.Fn204
func Fn204(m *base.Module, l0 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p0.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p0.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn218 github.com/goccy/linuxwasm2go/p0.Fn218
func Fn218(m *base.Module, l0 int64)
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p0.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p6.Fn237
func Fn237(m *base.Module, l0 int64) int64
//go:linkname Fn239 github.com/goccy/linuxwasm2go/p1.Fn239
func Fn239(m *base.Module, l0 int64) int32
//go:linkname Fn252 github.com/goccy/linuxwasm2go/p6.Fn252
func Fn252(m *base.Module, l0 int64)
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
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p5.Fn279
func Fn279(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p0.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn288 github.com/goccy/linuxwasm2go/p0.Fn288
func Fn288(m *base.Module, l0 int64)
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p0.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p0.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn305 github.com/goccy/linuxwasm2go/p0.Fn305
func Fn305(m *base.Module, l0 int32)
//go:linkname Fn316 github.com/goccy/linuxwasm2go/p6.Fn316
func Fn316(m *base.Module, l0 int64)
//go:linkname Fn329 github.com/goccy/linuxwasm2go/p5.Fn329
func Fn329(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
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
//go:linkname Fn362 github.com/goccy/linuxwasm2go/p0.Fn362
func Fn362(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn391 github.com/goccy/linuxwasm2go/p0.Fn391
func Fn391(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn392 github.com/goccy/linuxwasm2go/p6.Fn392
func Fn392(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn394 github.com/goccy/linuxwasm2go/p0.Fn394
func Fn394(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p0.Fn397
func Fn397(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p0.Fn398
func Fn398(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p0.Fn402
func Fn402(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p0.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn413 github.com/goccy/linuxwasm2go/p0.Fn413
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn419 github.com/goccy/linuxwasm2go/p0.Fn419
func Fn419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn475 github.com/goccy/linuxwasm2go/p5.Fn475
func Fn475(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn489 github.com/goccy/linuxwasm2go/p5.Fn489
func Fn489(m *base.Module)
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
//go:linkname Fn513 github.com/goccy/linuxwasm2go/p3.Fn513
func Fn513(m *base.Module, l0 int64)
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
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p2.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn542 github.com/goccy/linuxwasm2go/p3.Fn542
func Fn542(m *base.Module, l0 int64)
//go:linkname Fn550 github.com/goccy/linuxwasm2go/p0.Fn550
func Fn550(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn567 github.com/goccy/linuxwasm2go/p3.Fn567
func Fn567(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p0.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn601 github.com/goccy/linuxwasm2go/p6.Fn601
func Fn601(m *base.Module, l0 int32) int64
//go:linkname Fn602 github.com/goccy/linuxwasm2go/p6.Fn602
func Fn602(m *base.Module, l0 int64) int64
//go:linkname Fn607 github.com/goccy/linuxwasm2go/p6.Fn607
func Fn607(m *base.Module, l0 int64, l1 int32) int64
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
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p5.Fn704
func Fn704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn707 github.com/goccy/linuxwasm2go/p6.Fn707
func Fn707(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn709 github.com/goccy/linuxwasm2go/p6.Fn709
func Fn709(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn711 github.com/goccy/linuxwasm2go/p6.Fn711
func Fn711(m *base.Module, l0 int64)
//go:linkname Fn712 github.com/goccy/linuxwasm2go/p6.Fn712
func Fn712(m *base.Module, l0 int64)
//go:linkname Fn716 github.com/goccy/linuxwasm2go/p6.Fn716
func Fn716(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn718 github.com/goccy/linuxwasm2go/p5.Fn718
func Fn718(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn766 github.com/goccy/linuxwasm2go/p5.Fn766
func Fn766(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p0.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn768 github.com/goccy/linuxwasm2go/p6.Fn768
func Fn768(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn769 github.com/goccy/linuxwasm2go/p0.Fn769
func Fn769(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p6.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn786 github.com/goccy/linuxwasm2go/p6.Fn786
func Fn786(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn787 github.com/goccy/linuxwasm2go/p0.Fn787
func Fn787(m *base.Module, l0 int64)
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
//go:linkname Fn811 github.com/goccy/linuxwasm2go/p0.Fn811
func Fn811(m *base.Module)
//go:linkname Fn812 github.com/goccy/linuxwasm2go/p6.Fn812
func Fn812(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p0.Fn814
func Fn814(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn819 github.com/goccy/linuxwasm2go/p0.Fn819
func Fn819(m *base.Module, l0 int64)
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p0.Fn820
func Fn820(m *base.Module, l0 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p0.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p0.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn840 github.com/goccy/linuxwasm2go/p3.Fn840
func Fn840(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn841 github.com/goccy/linuxwasm2go/p0.Fn841
func Fn841(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn852 github.com/goccy/linuxwasm2go/p3.Fn852
func Fn852(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p5.Fn855
func Fn855(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn860 github.com/goccy/linuxwasm2go/p3.Fn860
func Fn860(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn879 github.com/goccy/linuxwasm2go/p0.Fn879
func Fn879(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p0.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn934 github.com/goccy/linuxwasm2go/p0.Fn934
func Fn934(m *base.Module, l0 int64)
//go:linkname Fn981 github.com/goccy/linuxwasm2go/p5.Fn981
func Fn981(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn982 github.com/goccy/linuxwasm2go/p6.Fn982
func Fn982(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p2.Fn984
func Fn984(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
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
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p6.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p6.Fn1030
func Fn1030(m *base.Module, l0 int64)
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
//go:linkname Fn1044 github.com/goccy/linuxwasm2go/p6.Fn1044
func Fn1044(m *base.Module, l0 int64)
//go:linkname Fn1046 github.com/goccy/linuxwasm2go/p6.Fn1046
func Fn1046(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1047 github.com/goccy/linuxwasm2go/p6.Fn1047
func Fn1047(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1048 github.com/goccy/linuxwasm2go/p6.Fn1048
func Fn1048(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1049 github.com/goccy/linuxwasm2go/p6.Fn1049
func Fn1049(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p5.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1052 github.com/goccy/linuxwasm2go/p6.Fn1052
func Fn1052(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p6.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1079 github.com/goccy/linuxwasm2go/p0.Fn1079
func Fn1079(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p0.Fn1080
func Fn1080(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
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
//go:linkname Fn1121 github.com/goccy/linuxwasm2go/p0.Fn1121
func Fn1121(m *base.Module, l0 int64) int32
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
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p0.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p0.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p0.Fn1183
func Fn1183(m *base.Module, l0 int64)
//go:linkname Fn1184 github.com/goccy/linuxwasm2go/p0.Fn1184
func Fn1184(m *base.Module)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p0.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p0.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p0.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1209 github.com/goccy/linuxwasm2go/p6.Fn1209
func Fn1209(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1213 github.com/goccy/linuxwasm2go/p6.Fn1213
func Fn1213(m *base.Module)
//go:linkname Fn1214 github.com/goccy/linuxwasm2go/p6.Fn1214
func Fn1214(m *base.Module)
//go:linkname Fn1216 github.com/goccy/linuxwasm2go/p6.Fn1216
func Fn1216(m *base.Module, l0 int64) int64
//go:linkname Fn1226 github.com/goccy/linuxwasm2go/p6.Fn1226
func Fn1226(m *base.Module) int32
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p0.Fn1228
func Fn1228(m *base.Module)
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p5.Fn1241
func Fn1241(m *base.Module, l0 int64) int64
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p0.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1246 github.com/goccy/linuxwasm2go/p6.Fn1246
func Fn1246(m *base.Module, l0 int64) int32
//go:linkname Fn1249 github.com/goccy/linuxwasm2go/p6.Fn1249
func Fn1249(m *base.Module, l0 int32) int64
//go:linkname Fn1257 github.com/goccy/linuxwasm2go/p5.Fn1257
func Fn1257(m *base.Module, l0 int64)
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p3.Fn1258
func Fn1258(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p2.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1266 github.com/goccy/linuxwasm2go/p5.Fn1266
func Fn1266(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1289 github.com/goccy/linuxwasm2go/p6.Fn1289
func Fn1289(m *base.Module, l0 int64)
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p5.Fn1290
func Fn1290(m *base.Module, l0 int64)
//go:linkname Fn1292 github.com/goccy/linuxwasm2go/p6.Fn1292
func Fn1292(m *base.Module, l0 int64)
//go:linkname Fn1293 github.com/goccy/linuxwasm2go/p6.Fn1293
func Fn1293(m *base.Module, l0 int64) int32
//go:linkname Fn1296 github.com/goccy/linuxwasm2go/p6.Fn1296
func Fn1296(m *base.Module, l0 int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p0.Fn1297
func Fn1297(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1299 github.com/goccy/linuxwasm2go/p5.Fn1299
func Fn1299(m *base.Module, l0 int64)
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p5.Fn1300
func Fn1300(m *base.Module)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p6.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p6.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1310 github.com/goccy/linuxwasm2go/p0.Fn1310
func Fn1310(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1313 github.com/goccy/linuxwasm2go/p6.Fn1313
func Fn1313(m *base.Module, l0 int32)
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
//go:linkname Fn1348 github.com/goccy/linuxwasm2go/p6.Fn1348
func Fn1348(m *base.Module, l0 int64, l1 int64, l2 int64)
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
//go:linkname Fn1371 github.com/goccy/linuxwasm2go/p1.Fn1371
func Fn1371(m *base.Module, l0 int32)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p5.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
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
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p5.Fn1393
func Fn1393(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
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
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p6.Fn1422
func Fn1422(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p5.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1425 github.com/goccy/linuxwasm2go/p6.Fn1425
func Fn1425(m *base.Module) int64
//go:linkname Fn1427 github.com/goccy/linuxwasm2go/p5.Fn1427
func Fn1427(m *base.Module)
//go:linkname Fn1428 github.com/goccy/linuxwasm2go/p0.Fn1428
func Fn1428(m *base.Module, l0 int64)
//go:linkname Fn1429 github.com/goccy/linuxwasm2go/p3.Fn1429
func Fn1429(m *base.Module, l0 int32)
//go:linkname Fn1431 github.com/goccy/linuxwasm2go/p5.Fn1431
func Fn1431(m *base.Module, l0 int64)
//go:linkname Fn1432 github.com/goccy/linuxwasm2go/p5.Fn1432
func Fn1432(m *base.Module, l0 int64)
//go:linkname Fn1436 github.com/goccy/linuxwasm2go/p0.Fn1436
func Fn1436(m *base.Module, l0 int32) int32
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p5.Fn1441
func Fn1441(m *base.Module) int64
//go:linkname Fn1442 github.com/goccy/linuxwasm2go/p6.Fn1442
func Fn1442(m *base.Module) int64
//go:linkname Fn1496 github.com/goccy/linuxwasm2go/p5.Fn1496
func Fn1496(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1562 github.com/goccy/linuxwasm2go/p5.Fn1562
func Fn1562(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn1573 github.com/goccy/linuxwasm2go/p3.Fn1573
func Fn1573(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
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
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p0.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p6.Fn1678
func Fn1678(m *base.Module)
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p0.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1691 github.com/goccy/linuxwasm2go/p3.Fn1691
func Fn1691(m *base.Module, l0 int64) int32
//go:linkname Fn1695 github.com/goccy/linuxwasm2go/p3.Fn1695
func Fn1695(m *base.Module, l0 int64) int32
//go:linkname Fn1713 github.com/goccy/linuxwasm2go/p2.Fn1713
func Fn1713(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1797 github.com/goccy/linuxwasm2go/p3.Fn1797
func Fn1797(m *base.Module, l0 int64)
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p0.Fn1801
func Fn1801(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1880 github.com/goccy/linuxwasm2go/p6.Fn1880
func Fn1880(m *base.Module, l0 int64) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p0.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1916 github.com/goccy/linuxwasm2go/p0.Fn1916
func Fn1916(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p6.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p0.Fn1925
func Fn1925(m *base.Module, l0 int64)
//go:linkname Fn1969 github.com/goccy/linuxwasm2go/p0.Fn1969
func Fn1969(m *base.Module, l0 int64)
//go:linkname Fn1971 github.com/goccy/linuxwasm2go/p6.Fn1971
func Fn1971(m *base.Module, l0 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p0.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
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
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p0.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1997 github.com/goccy/linuxwasm2go/p0.Fn1997
func Fn1997(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2000 github.com/goccy/linuxwasm2go/p3.Fn2000
func Fn2000(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2002 github.com/goccy/linuxwasm2go/p6.Fn2002
func Fn2002(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2004 github.com/goccy/linuxwasm2go/p6.Fn2004
func Fn2004(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2021 github.com/goccy/linuxwasm2go/p0.Fn2021
func Fn2021(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2026 github.com/goccy/linuxwasm2go/p5.Fn2026
func Fn2026(m *base.Module, l0 int64)
//go:linkname Fn2030 github.com/goccy/linuxwasm2go/p5.Fn2030
func Fn2030(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2033 github.com/goccy/linuxwasm2go/p0.Fn2033
func Fn2033(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2034 github.com/goccy/linuxwasm2go/p0.Fn2034
func Fn2034(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2054 github.com/goccy/linuxwasm2go/p3.Fn2054
func Fn2054(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2067 github.com/goccy/linuxwasm2go/p0.Fn2067
func Fn2067(m *base.Module, l0 int64) int32
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p0.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p5.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2074 github.com/goccy/linuxwasm2go/p6.Fn2074
func Fn2074(m *base.Module, l0 int64)
//go:linkname Fn2075 github.com/goccy/linuxwasm2go/p5.Fn2075
func Fn2075(m *base.Module, l0 int64)
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p0.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2091 github.com/goccy/linuxwasm2go/p5.Fn2091
func Fn2091(m *base.Module, l0 int64, l1 int64, l2 int64)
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
//go:linkname Fn2109 github.com/goccy/linuxwasm2go/p0.Fn2109
func Fn2109(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p0.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p0.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p0.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2122 github.com/goccy/linuxwasm2go/p6.Fn2122
func Fn2122(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p6.Fn2126
func Fn2126(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2127 github.com/goccy/linuxwasm2go/p0.Fn2127
func Fn2127(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2129 github.com/goccy/linuxwasm2go/p6.Fn2129
func Fn2129(m *base.Module, l0 int64)
//go:linkname Fn2130 github.com/goccy/linuxwasm2go/p6.Fn2130
func Fn2130(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2132 github.com/goccy/linuxwasm2go/p0.Fn2132
func Fn2132(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p0.Fn2138
func Fn2138(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p3.Fn2148
func Fn2148(m *base.Module, l0 int64)
//go:linkname Fn2160 github.com/goccy/linuxwasm2go/p6.Fn2160
func Fn2160(m *base.Module, l0 int64) int32
//go:linkname Fn2164 github.com/goccy/linuxwasm2go/p5.Fn2164
func Fn2164(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2166 github.com/goccy/linuxwasm2go/p3.Fn2166
func Fn2166(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2169 github.com/goccy/linuxwasm2go/p3.Fn2169
func Fn2169(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2174 github.com/goccy/linuxwasm2go/p5.Fn2174
func Fn2174(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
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
//go:linkname Fn2262 github.com/goccy/linuxwasm2go/p6.Fn2262
func Fn2262(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2270 github.com/goccy/linuxwasm2go/p3.Fn2270
func Fn2270(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2282 github.com/goccy/linuxwasm2go/p6.Fn2282
func Fn2282(m *base.Module, l0 int32) int64
//go:linkname Fn2285 github.com/goccy/linuxwasm2go/p6.Fn2285
func Fn2285(m *base.Module, l0 int64)
//go:linkname Fn2286 github.com/goccy/linuxwasm2go/p6.Fn2286
func Fn2286(m *base.Module, l0 int64) int64
//go:linkname Fn2314 github.com/goccy/linuxwasm2go/p0.Fn2314
func Fn2314(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2320 github.com/goccy/linuxwasm2go/p0.Fn2320
func Fn2320(m *base.Module, l0 int64)
//go:linkname Fn2331 github.com/goccy/linuxwasm2go/p3.Fn2331
func Fn2331(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2332 github.com/goccy/linuxwasm2go/p3.Fn2332
func Fn2332(m *base.Module, l0 int64)
//go:linkname Fn2334 github.com/goccy/linuxwasm2go/p0.Fn2334
func Fn2334(m *base.Module, l0 int64) int32
//go:linkname Fn2338 github.com/goccy/linuxwasm2go/p0.Fn2338
func Fn2338(m *base.Module, l0 int32) int32
//go:linkname Fn2340 github.com/goccy/linuxwasm2go/p6.Fn2340
func Fn2340(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p0.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p0.Fn2364
func Fn2364(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2370 github.com/goccy/linuxwasm2go/p5.Fn2370
func Fn2370(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2379 github.com/goccy/linuxwasm2go/p5.Fn2379
func Fn2379(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2389 github.com/goccy/linuxwasm2go/p0.Fn2389
func Fn2389(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2394 github.com/goccy/linuxwasm2go/p6.Fn2394
func Fn2394(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2398 github.com/goccy/linuxwasm2go/p0.Fn2398
func Fn2398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2408 github.com/goccy/linuxwasm2go/p3.Fn2408
func Fn2408(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn2417 github.com/goccy/linuxwasm2go/p0.Fn2417
func Fn2417(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p0.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p0.Fn2421
func Fn2421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2423 github.com/goccy/linuxwasm2go/p0.Fn2423
func Fn2423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2433 github.com/goccy/linuxwasm2go/p6.Fn2433
func Fn2433(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p0.Fn2436
func Fn2436(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p0.Fn2438
func Fn2438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p0.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p0.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2457 github.com/goccy/linuxwasm2go/p0.Fn2457
func Fn2457(m *base.Module, l0 int64)
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p1.Fn2473
func Fn2473(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn2474 github.com/goccy/linuxwasm2go/p6.Fn2474
func Fn2474(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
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
//go:linkname Fn2510 github.com/goccy/linuxwasm2go/p2.Fn2510
func Fn2510(m *base.Module, l0 int64) int64
//go:linkname Fn2514 github.com/goccy/linuxwasm2go/p3.Fn2514
func Fn2514(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2517 github.com/goccy/linuxwasm2go/p5.Fn2517
func Fn2517(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2519 github.com/goccy/linuxwasm2go/p5.Fn2519
func Fn2519(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2529 github.com/goccy/linuxwasm2go/p0.Fn2529
func Fn2529(m *base.Module, l0 int64)
//go:linkname Fn2537 github.com/goccy/linuxwasm2go/p0.Fn2537
func Fn2537(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2538 github.com/goccy/linuxwasm2go/p0.Fn2538
func Fn2538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn2540 github.com/goccy/linuxwasm2go/p0.Fn2540
func Fn2540(m *base.Module, l0 int64) int32
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p0.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2548 github.com/goccy/linuxwasm2go/p0.Fn2548
func Fn2548(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn2560 github.com/goccy/linuxwasm2go/p5.Fn2560
func Fn2560(m *base.Module, l0 int64) int32
//go:linkname Fn2561 github.com/goccy/linuxwasm2go/p5.Fn2561
func Fn2561(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2563 github.com/goccy/linuxwasm2go/p3.Fn2563
func Fn2563(m *base.Module, l0 int64) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p0.Fn2564
func Fn2564(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p0.Fn2567
func Fn2567(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2569 github.com/goccy/linuxwasm2go/p3.Fn2569
func Fn2569(m *base.Module, l0 int64) int64
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p5.Fn2574
func Fn2574(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2576 github.com/goccy/linuxwasm2go/p6.Fn2576
func Fn2576(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2579 github.com/goccy/linuxwasm2go/p0.Fn2579
func Fn2579(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2593 github.com/goccy/linuxwasm2go/p6.Fn2593
func Fn2593(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p0.Fn2599
func Fn2599(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p0.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2608 github.com/goccy/linuxwasm2go/p0.Fn2608
func Fn2608(m *base.Module, l0 int64)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p0.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2618 github.com/goccy/linuxwasm2go/p6.Fn2618
func Fn2618(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn2621 github.com/goccy/linuxwasm2go/p0.Fn2621
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2622 github.com/goccy/linuxwasm2go/p0.Fn2622
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p0.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2648 github.com/goccy/linuxwasm2go/p0.Fn2648
func Fn2648(m *base.Module, l0 int64)
//go:linkname Fn2662 github.com/goccy/linuxwasm2go/p5.Fn2662
func Fn2662(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2667 github.com/goccy/linuxwasm2go/p6.Fn2667
func Fn2667(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2679 github.com/goccy/linuxwasm2go/p0.Fn2679
func Fn2679(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2680 github.com/goccy/linuxwasm2go/p0.Fn2680
func Fn2680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2681 github.com/goccy/linuxwasm2go/p0.Fn2681
func Fn2681(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2682 github.com/goccy/linuxwasm2go/p0.Fn2682
func Fn2682(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2683 github.com/goccy/linuxwasm2go/p0.Fn2683
func Fn2683(m *base.Module, l0 int64, l1 int32, l2 int32) int64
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
//go:linkname Fn2702 github.com/goccy/linuxwasm2go/p0.Fn2702
func Fn2702(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2703 github.com/goccy/linuxwasm2go/p0.Fn2703
func Fn2703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p5.Fn2704
func Fn2704(m *base.Module, l0 int64) int64
//go:linkname Fn2707 github.com/goccy/linuxwasm2go/p0.Fn2707
func Fn2707(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2708 github.com/goccy/linuxwasm2go/p0.Fn2708
func Fn2708(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2709 github.com/goccy/linuxwasm2go/p0.Fn2709
func Fn2709(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2793 github.com/goccy/linuxwasm2go/p0.Fn2793
func Fn2793(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2802 github.com/goccy/linuxwasm2go/p6.Fn2802
func Fn2802(m *base.Module, l0 int64)
//go:linkname Fn2805 github.com/goccy/linuxwasm2go/p0.Fn2805
func Fn2805(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2808 github.com/goccy/linuxwasm2go/p0.Fn2808
func Fn2808(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p0.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2851 github.com/goccy/linuxwasm2go/p0.Fn2851
func Fn2851(m *base.Module, l0 int64)
//go:linkname Fn2852 github.com/goccy/linuxwasm2go/p0.Fn2852
func Fn2852(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2873 github.com/goccy/linuxwasm2go/p0.Fn2873
func Fn2873(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p0.Fn2876
func Fn2876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2890 github.com/goccy/linuxwasm2go/p0.Fn2890
func Fn2890(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2896 github.com/goccy/linuxwasm2go/p3.Fn2896
func Fn2896(m *base.Module, l0 int64) int64
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p0.Fn2905
func Fn2905(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2921 github.com/goccy/linuxwasm2go/p5.Fn2921
func Fn2921(m *base.Module, l0 int64) int32
//go:linkname Fn2932 github.com/goccy/linuxwasm2go/p3.Fn2932
func Fn2932(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2935 github.com/goccy/linuxwasm2go/p5.Fn2935
func Fn2935(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p5.Fn2948
func Fn2948(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2957 github.com/goccy/linuxwasm2go/p0.Fn2957
func Fn2957(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2959 github.com/goccy/linuxwasm2go/p6.Fn2959
func Fn2959(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p0.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2961 github.com/goccy/linuxwasm2go/p6.Fn2961
func Fn2961(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p0.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2978 github.com/goccy/linuxwasm2go/p5.Fn2978
func Fn2978(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn2983 github.com/goccy/linuxwasm2go/p6.Fn2983
func Fn2983(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2986 github.com/goccy/linuxwasm2go/p0.Fn2986
func Fn2986(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p0.Fn2991
func Fn2991(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2999 github.com/goccy/linuxwasm2go/p5.Fn2999
func Fn2999(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3017 github.com/goccy/linuxwasm2go/p6.Fn3017
func Fn3017(m *base.Module, l0 int64) int64
//go:linkname Fn3018 github.com/goccy/linuxwasm2go/p6.Fn3018
func Fn3018(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn3029 github.com/goccy/linuxwasm2go/p2.Fn3029
func Fn3029(m *base.Module, l0 int64)
//go:linkname Fn3031 github.com/goccy/linuxwasm2go/p0.Fn3031
func Fn3031(m *base.Module, l0 int64)
//go:linkname Fn3040 github.com/goccy/linuxwasm2go/p6.Fn3040
func Fn3040(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p0.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3043 github.com/goccy/linuxwasm2go/p6.Fn3043
func Fn3043(m *base.Module, l0 int64) int32
//go:linkname Fn3046 github.com/goccy/linuxwasm2go/p2.Fn3046
func Fn3046(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p3.Fn3087
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p6.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3105 github.com/goccy/linuxwasm2go/p6.Fn3105
func Fn3105(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3117 github.com/goccy/linuxwasm2go/p6.Fn3117
func Fn3117(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3119 github.com/goccy/linuxwasm2go/p5.Fn3119
func Fn3119(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3128 github.com/goccy/linuxwasm2go/p3.Fn3128
func Fn3128(m *base.Module, l0 int64) int32
//go:linkname Fn3144 github.com/goccy/linuxwasm2go/p0.Fn3144
func Fn3144(m *base.Module, l0 int64)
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
//go:linkname Fn3201 github.com/goccy/linuxwasm2go/p0.Fn3201
func Fn3201(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p5.Fn3203
func Fn3203(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3204 github.com/goccy/linuxwasm2go/p0.Fn3204
func Fn3204(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3207 github.com/goccy/linuxwasm2go/p0.Fn3207
func Fn3207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3209 github.com/goccy/linuxwasm2go/p6.Fn3209
func Fn3209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3212 github.com/goccy/linuxwasm2go/p6.Fn3212
func Fn3212(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p6.Fn3213
func Fn3213(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3216 github.com/goccy/linuxwasm2go/p0.Fn3216
func Fn3216(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p6.Fn3221
func Fn3221(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3224 github.com/goccy/linuxwasm2go/p5.Fn3224
func Fn3224(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn3228 github.com/goccy/linuxwasm2go/p0.Fn3228
func Fn3228(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p0.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3232 github.com/goccy/linuxwasm2go/p0.Fn3232
func Fn3232(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3237 github.com/goccy/linuxwasm2go/p5.Fn3237
func Fn3237(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn3240 github.com/goccy/linuxwasm2go/p5.Fn3240
func Fn3240(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p0.Fn3246
func Fn3246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3249 github.com/goccy/linuxwasm2go/p5.Fn3249
func Fn3249(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3250 github.com/goccy/linuxwasm2go/p5.Fn3250
func Fn3250(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p3.Fn3255
func Fn3255(m *base.Module, l0 int64) int32
//go:linkname Fn3257 github.com/goccy/linuxwasm2go/p3.Fn3257
func Fn3257(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p0.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p0.Fn3276
func Fn3276(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3296 github.com/goccy/linuxwasm2go/p0.Fn3296
func Fn3296(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3299 github.com/goccy/linuxwasm2go/p0.Fn3299
func Fn3299(m *base.Module, l0 int64)
//go:linkname Fn3300 github.com/goccy/linuxwasm2go/p0.Fn3300
func Fn3300(m *base.Module, l0 int64) int32
//go:linkname Fn3301 github.com/goccy/linuxwasm2go/p0.Fn3301
func Fn3301(m *base.Module, l0 int64)
//go:linkname Fn3303 github.com/goccy/linuxwasm2go/p0.Fn3303
func Fn3303(m *base.Module, l0 int64) int64
//go:linkname Fn3307 github.com/goccy/linuxwasm2go/p0.Fn3307
func Fn3307(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3309 github.com/goccy/linuxwasm2go/p6.Fn3309
func Fn3309(m *base.Module, l0 int64) int64
//go:linkname Fn3310 github.com/goccy/linuxwasm2go/p6.Fn3310
func Fn3310(m *base.Module, l0 int64) int64
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p0.Fn3311
func Fn3311(m *base.Module, l0 int64)
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64)
//go:linkname Fn3320 github.com/goccy/linuxwasm2go/p5.Fn3320
func Fn3320(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3322 github.com/goccy/linuxwasm2go/p0.Fn3322
func Fn3322(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3329 github.com/goccy/linuxwasm2go/p0.Fn3329
func Fn3329(m *base.Module, l0 int64)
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
//go:linkname Fn3342 github.com/goccy/linuxwasm2go/p5.Fn3342
func Fn3342(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p3.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3347 github.com/goccy/linuxwasm2go/p6.Fn3347
func Fn3347(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3350 github.com/goccy/linuxwasm2go/p0.Fn3350
func Fn3350(m *base.Module, l0 int64)
//go:linkname Fn3354 github.com/goccy/linuxwasm2go/p6.Fn3354
func Fn3354(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3359 github.com/goccy/linuxwasm2go/p6.Fn3359
func Fn3359(m *base.Module) int64
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p0.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3366 github.com/goccy/linuxwasm2go/p6.Fn3366
func Fn3366(m *base.Module, l0 int64)
//go:linkname Fn3367 github.com/goccy/linuxwasm2go/p6.Fn3367
func Fn3367(m *base.Module, l0 int64)
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p6.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3372 github.com/goccy/linuxwasm2go/p6.Fn3372
func Fn3372(m *base.Module, l0 int64)
//go:linkname Fn3373 github.com/goccy/linuxwasm2go/p6.Fn3373
func Fn3373(m *base.Module, l0 int64)
//go:linkname Fn3374 github.com/goccy/linuxwasm2go/p6.Fn3374
func Fn3374(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn3388 github.com/goccy/linuxwasm2go/p6.Fn3388
func Fn3388(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p5.Fn3389
func Fn3389(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p5.Fn3392
func Fn3392(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p0.Fn3394
func Fn3394(m *base.Module, l0 int64)
//go:linkname Fn3395 github.com/goccy/linuxwasm2go/p6.Fn3395
func Fn3395(m *base.Module, l0 int64) int64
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
//go:linkname Fn3412 github.com/goccy/linuxwasm2go/p6.Fn3412
func Fn3412(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p0.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3420 github.com/goccy/linuxwasm2go/p6.Fn3420
func Fn3420(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3426 github.com/goccy/linuxwasm2go/p0.Fn3426
func Fn3426(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p0.Fn3428
func Fn3428(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p0.Fn3429
func Fn3429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3433 github.com/goccy/linuxwasm2go/p6.Fn3433
func Fn3433(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p0.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3447 github.com/goccy/linuxwasm2go/p0.Fn3447
func Fn3447(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn3465 github.com/goccy/linuxwasm2go/p6.Fn3465
func Fn3465(m *base.Module, l0 int32) int64
//go:linkname Fn3491 github.com/goccy/linuxwasm2go/p0.Fn3491
func Fn3491(m *base.Module, l0 int64) int32
//go:linkname Fn3494 github.com/goccy/linuxwasm2go/p0.Fn3494
func Fn3494(m *base.Module, l0 int64)
//go:linkname Fn3498 github.com/goccy/linuxwasm2go/p0.Fn3498
func Fn3498(m *base.Module, l0 int64) int64
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p0.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3503 github.com/goccy/linuxwasm2go/p0.Fn3503
func Fn3503(m *base.Module, l0 int64) int64
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p6.Fn3505
func Fn3505(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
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
//go:linkname Fn3535 github.com/goccy/linuxwasm2go/p0.Fn3535
func Fn3535(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3539 github.com/goccy/linuxwasm2go/p3.Fn3539
func Fn3539(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3545 github.com/goccy/linuxwasm2go/p0.Fn3545
func Fn3545(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3549 github.com/goccy/linuxwasm2go/p3.Fn3549
func Fn3549(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3552 github.com/goccy/linuxwasm2go/p6.Fn3552
func Fn3552(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3588 github.com/goccy/linuxwasm2go/p6.Fn3588
func Fn3588(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3598 github.com/goccy/linuxwasm2go/p6.Fn3598
func Fn3598(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3600 github.com/goccy/linuxwasm2go/p6.Fn3600
func Fn3600(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3601 github.com/goccy/linuxwasm2go/p5.Fn3601
func Fn3601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3602 github.com/goccy/linuxwasm2go/p6.Fn3602
func Fn3602(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3603 github.com/goccy/linuxwasm2go/p5.Fn3603
func Fn3603(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p3.Fn3614
func Fn3614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p5.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3617 github.com/goccy/linuxwasm2go/p6.Fn3617
func Fn3617(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3618 github.com/goccy/linuxwasm2go/p5.Fn3618
func Fn3618(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3649 github.com/goccy/linuxwasm2go/p5.Fn3649
func Fn3649(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3654 github.com/goccy/linuxwasm2go/p0.Fn3654
func Fn3654(m *base.Module, l0 int64)
//go:linkname Fn3667 github.com/goccy/linuxwasm2go/p3.Fn3667
func Fn3667(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3688 github.com/goccy/linuxwasm2go/p6.Fn3688
func Fn3688(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3701 github.com/goccy/linuxwasm2go/p6.Fn3701
func Fn3701(m *base.Module, l0 int64)
//go:linkname Fn3716 github.com/goccy/linuxwasm2go/p6.Fn3716
func Fn3716(m *base.Module, l0 int64)
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p0.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3730 github.com/goccy/linuxwasm2go/p5.Fn3730
func Fn3730(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3733 github.com/goccy/linuxwasm2go/p0.Fn3733
func Fn3733(m *base.Module, l0 int64) int32
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p0.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p0.Fn3738
func Fn3738(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3762 github.com/goccy/linuxwasm2go/p5.Fn3762
func Fn3762(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3771 github.com/goccy/linuxwasm2go/p5.Fn3771
func Fn3771(m *base.Module, l0 int64) int32
//go:linkname Fn3779 github.com/goccy/linuxwasm2go/p6.Fn3779
func Fn3779(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3780 github.com/goccy/linuxwasm2go/p6.Fn3780
func Fn3780(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p5.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3802 github.com/goccy/linuxwasm2go/p0.Fn3802
func Fn3802(m *base.Module, l0 int64)
//go:linkname Fn3807 github.com/goccy/linuxwasm2go/p6.Fn3807
func Fn3807(m *base.Module, l0 int64) int32
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p5.Fn3837
func Fn3837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3854 github.com/goccy/linuxwasm2go/p6.Fn3854
func Fn3854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3855 github.com/goccy/linuxwasm2go/p6.Fn3855
func Fn3855(m *base.Module, l0 int64)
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
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p0.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3925 github.com/goccy/linuxwasm2go/p6.Fn3925
func Fn3925(m *base.Module, l0 int64)
//go:linkname Fn3926 github.com/goccy/linuxwasm2go/p6.Fn3926
func Fn3926(m *base.Module, l0 int64)
//go:linkname Fn3928 github.com/goccy/linuxwasm2go/p6.Fn3928
func Fn3928(m *base.Module, l0 int64)
//go:linkname Fn3937 github.com/goccy/linuxwasm2go/p6.Fn3937
func Fn3937(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p3.Fn3938
func Fn3938(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p6.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p6.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3947 github.com/goccy/linuxwasm2go/p6.Fn3947
func Fn3947(m *base.Module, l0 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p6.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p5.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3960 github.com/goccy/linuxwasm2go/p5.Fn3960
func Fn3960(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3972 github.com/goccy/linuxwasm2go/p5.Fn3972
func Fn3972(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3974 github.com/goccy/linuxwasm2go/p0.Fn3974
func Fn3974(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3975 github.com/goccy/linuxwasm2go/p6.Fn3975
func Fn3975(m *base.Module, l0 int64) int32
//go:linkname Fn4002 github.com/goccy/linuxwasm2go/p0.Fn4002
func Fn4002(m *base.Module, l0 int64)
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p0.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p0.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4010 github.com/goccy/linuxwasm2go/p6.Fn4010
func Fn4010(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p6.Fn4016
func Fn4016(m *base.Module, l0 int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p0.Fn4020
func Fn4020(m *base.Module, l0 int64)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p0.Fn4021
func Fn4021(m *base.Module, l0 int64)
//go:linkname Fn4029 github.com/goccy/linuxwasm2go/p3.Fn4029
func Fn4029(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4098 github.com/goccy/linuxwasm2go/p6.Fn4098
func Fn4098(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4122 github.com/goccy/linuxwasm2go/p6.Fn4122
func Fn4122(m *base.Module, l0 int64)
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p0.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p5.Fn4171
func Fn4171(m *base.Module, l0 int64) int64
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p5.Fn4173
func Fn4173(m *base.Module, l0 int64)
//go:linkname Fn4175 github.com/goccy/linuxwasm2go/p6.Fn4175
func Fn4175(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4181 github.com/goccy/linuxwasm2go/p0.Fn4181
func Fn4181(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p0.Fn4182
func Fn4182(m *base.Module, l0 int64)
//go:linkname Fn4184 github.com/goccy/linuxwasm2go/p5.Fn4184
func Fn4184(m *base.Module, l0 int64)
//go:linkname Fn4186 github.com/goccy/linuxwasm2go/p0.Fn4186
func Fn4186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4191 github.com/goccy/linuxwasm2go/p0.Fn4191
func Fn4191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4192 github.com/goccy/linuxwasm2go/p0.Fn4192
func Fn4192(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4199 github.com/goccy/linuxwasm2go/p3.Fn4199
func Fn4199(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4266 github.com/goccy/linuxwasm2go/p0.Fn4266
func Fn4266(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4267 github.com/goccy/linuxwasm2go/p6.Fn4267
func Fn4267(m *base.Module, l0 int64) int64
//go:linkname Fn4272 github.com/goccy/linuxwasm2go/p5.Fn4272
func Fn4272(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4276 github.com/goccy/linuxwasm2go/p3.Fn4276
func Fn4276(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4277 github.com/goccy/linuxwasm2go/p6.Fn4277
func Fn4277(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4306 github.com/goccy/linuxwasm2go/p3.Fn4306
func Fn4306(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4317 github.com/goccy/linuxwasm2go/p3.Fn4317
func Fn4317(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4369 github.com/goccy/linuxwasm2go/p5.Fn4369
func Fn4369(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn4380 github.com/goccy/linuxwasm2go/p0.Fn4380
func Fn4380(m *base.Module, l0 int64)
//go:linkname Fn4385 github.com/goccy/linuxwasm2go/p5.Fn4385
func Fn4385(m *base.Module, l0 int64)
//go:linkname Fn4423 github.com/goccy/linuxwasm2go/p6.Fn4423
func Fn4423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4505 github.com/goccy/linuxwasm2go/p5.Fn4505
func Fn4505(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4506 github.com/goccy/linuxwasm2go/p6.Fn4506
func Fn4506(m *base.Module, l0 int64)
//go:linkname Fn4517 github.com/goccy/linuxwasm2go/p6.Fn4517
func Fn4517(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4519 github.com/goccy/linuxwasm2go/p5.Fn4519
func Fn4519(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p3.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4600 github.com/goccy/linuxwasm2go/p6.Fn4600
func Fn4600(m *base.Module, l0 int64)
//go:linkname Fn4602 github.com/goccy/linuxwasm2go/p6.Fn4602
func Fn4602(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4611 github.com/goccy/linuxwasm2go/p5.Fn4611
func Fn4611(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4625 github.com/goccy/linuxwasm2go/p5.Fn4625
func Fn4625(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4673 github.com/goccy/linuxwasm2go/p3.Fn4673
func Fn4673(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p0.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p0.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p6.Fn4681
func Fn4681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p5.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4686 github.com/goccy/linuxwasm2go/p6.Fn4686
func Fn4686(m *base.Module, l0 int64)
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p6.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p6.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p6.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p0.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4729 github.com/goccy/linuxwasm2go/p6.Fn4729
func Fn4729(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4730 github.com/goccy/linuxwasm2go/p6.Fn4730
func Fn4730(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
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
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p3.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p6.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4763 github.com/goccy/linuxwasm2go/p6.Fn4763
func Fn4763(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4764 github.com/goccy/linuxwasm2go/p6.Fn4764
func Fn4764(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4802 github.com/goccy/linuxwasm2go/p6.Fn4802
func Fn4802(m *base.Module, l0 int64)
//go:linkname Fn4811 github.com/goccy/linuxwasm2go/p5.Fn4811
func Fn4811(m *base.Module, l0 int64)
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p6.Fn4812
func Fn4812(m *base.Module, l0 int64)
//go:linkname Fn4825 github.com/goccy/linuxwasm2go/p6.Fn4825
func Fn4825(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn4839 github.com/goccy/linuxwasm2go/p2.Fn4839
func Fn4839(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4840 github.com/goccy/linuxwasm2go/p5.Fn4840
func Fn4840(m *base.Module, l0 int64)
//go:linkname Fn4864 github.com/goccy/linuxwasm2go/p6.Fn4864
func Fn4864(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p3.Fn4890
func Fn4890(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p2.Fn4922
func Fn4922(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4923 github.com/goccy/linuxwasm2go/p2.Fn4923
func Fn4923(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4955 github.com/goccy/linuxwasm2go/p2.Fn4955
func Fn4955(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn4958 github.com/goccy/linuxwasm2go/p3.Fn4958
func Fn4958(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4960 github.com/goccy/linuxwasm2go/p0.Fn4960
func Fn4960(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int64
//go:linkname Fn4970 github.com/goccy/linuxwasm2go/p5.Fn4970
func Fn4970(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4971 github.com/goccy/linuxwasm2go/p6.Fn4971
func Fn4971(m *base.Module, l0 int64) int32
//go:linkname Fn4973 github.com/goccy/linuxwasm2go/p5.Fn4973
func Fn4973(m *base.Module, l0 int64) int32
//go:linkname Fn4976 github.com/goccy/linuxwasm2go/p6.Fn4976
func Fn4976(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4977 github.com/goccy/linuxwasm2go/p3.Fn4977
func Fn4977(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4978 github.com/goccy/linuxwasm2go/p5.Fn4978
func Fn4978(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn5005 github.com/goccy/linuxwasm2go/p3.Fn5005
func Fn5005(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5012 github.com/goccy/linuxwasm2go/p3.Fn5012
func Fn5012(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5029 github.com/goccy/linuxwasm2go/p6.Fn5029
func Fn5029(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5030 github.com/goccy/linuxwasm2go/p3.Fn5030
func Fn5030(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p2.Fn5035
func Fn5035(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5043 github.com/goccy/linuxwasm2go/p6.Fn5043
func Fn5043(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5049 github.com/goccy/linuxwasm2go/p3.Fn5049
func Fn5049(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn5077 github.com/goccy/linuxwasm2go/p3.Fn5077
func Fn5077(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p3.Fn5081
func Fn5081(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn5091 github.com/goccy/linuxwasm2go/p2.Fn5091
func Fn5091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p3.Fn5094
func Fn5094(m *base.Module, l0 int64)
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p2.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn5107 github.com/goccy/linuxwasm2go/p3.Fn5107
func Fn5107(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5129 github.com/goccy/linuxwasm2go/p3.Fn5129
func Fn5129(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5133 github.com/goccy/linuxwasm2go/p2.Fn5133
func Fn5133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5139 github.com/goccy/linuxwasm2go/p5.Fn5139
func Fn5139(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5140 github.com/goccy/linuxwasm2go/p3.Fn5140
func Fn5140(m *base.Module, l0 int64) int32
//go:linkname Fn5145 github.com/goccy/linuxwasm2go/p2.Fn5145
func Fn5145(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5170 github.com/goccy/linuxwasm2go/p5.Fn5170
func Fn5170(m *base.Module, l0 int64)
//go:linkname Fn5171 github.com/goccy/linuxwasm2go/p3.Fn5171
func Fn5171(m *base.Module, l0 int64)
//go:linkname Fn5176 github.com/goccy/linuxwasm2go/p2.Fn5176
func Fn5176(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5191 github.com/goccy/linuxwasm2go/p6.Fn5191
func Fn5191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5192 github.com/goccy/linuxwasm2go/p6.Fn5192
func Fn5192(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5194 github.com/goccy/linuxwasm2go/p6.Fn5194
func Fn5194(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p5.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5211 github.com/goccy/linuxwasm2go/p6.Fn5211
func Fn5211(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p5.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5214 github.com/goccy/linuxwasm2go/p6.Fn5214
func Fn5214(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p5.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5216 github.com/goccy/linuxwasm2go/p6.Fn5216
func Fn5216(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5217 github.com/goccy/linuxwasm2go/p6.Fn5217
func Fn5217(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn5281 github.com/goccy/linuxwasm2go/p0.Fn5281
func Fn5281(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5288 github.com/goccy/linuxwasm2go/p5.Fn5288
func Fn5288(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5289 github.com/goccy/linuxwasm2go/p0.Fn5289
func Fn5289(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5303 github.com/goccy/linuxwasm2go/p3.Fn5303
func Fn5303(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32)
//go:linkname Fn5316 github.com/goccy/linuxwasm2go/p5.Fn5316
func Fn5316(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5317 github.com/goccy/linuxwasm2go/p5.Fn5317
func Fn5317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5320 github.com/goccy/linuxwasm2go/p5.Fn5320
func Fn5320(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5322 github.com/goccy/linuxwasm2go/p1.Fn5322
func Fn5322(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p3.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p5.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p2.Fn5352
func Fn5352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5357 github.com/goccy/linuxwasm2go/p6.Fn5357
func Fn5357(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p3.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5363 github.com/goccy/linuxwasm2go/p3.Fn5363
func Fn5363(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5379 github.com/goccy/linuxwasm2go/p5.Fn5379
func Fn5379(m *base.Module, l0 int64) int32
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p6.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5389 github.com/goccy/linuxwasm2go/p6.Fn5389
func Fn5389(m *base.Module, l0 int64) int32
//go:linkname Fn5394 github.com/goccy/linuxwasm2go/p5.Fn5394
func Fn5394(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5396 github.com/goccy/linuxwasm2go/p6.Fn5396
func Fn5396(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5411 github.com/goccy/linuxwasm2go/p3.Fn5411
func Fn5411(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5417 github.com/goccy/linuxwasm2go/p6.Fn5417
func Fn5417(m *base.Module, l0 int64) int64
//go:linkname Fn5426 github.com/goccy/linuxwasm2go/p3.Fn5426
func Fn5426(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5433 github.com/goccy/linuxwasm2go/p5.Fn5433
func Fn5433(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn5443 github.com/goccy/linuxwasm2go/p2.Fn5443
func Fn5443(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5450 github.com/goccy/linuxwasm2go/p2.Fn5450
func Fn5450(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5508 github.com/goccy/linuxwasm2go/p3.Fn5508
func Fn5508(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5515 github.com/goccy/linuxwasm2go/p5.Fn5515
func Fn5515(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5516 github.com/goccy/linuxwasm2go/p5.Fn5516
func Fn5516(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5531 github.com/goccy/linuxwasm2go/p6.Fn5531
func Fn5531(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn5533 github.com/goccy/linuxwasm2go/p3.Fn5533
func Fn5533(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5534 github.com/goccy/linuxwasm2go/p3.Fn5534
func Fn5534(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5565 github.com/goccy/linuxwasm2go/p3.Fn5565
func Fn5565(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5594 github.com/goccy/linuxwasm2go/p6.Fn5594
func Fn5594(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5648 github.com/goccy/linuxwasm2go/p3.Fn5648
func Fn5648(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int32
//go:linkname Fn5674 github.com/goccy/linuxwasm2go/p6.Fn5674
func Fn5674(m *base.Module, l0 int64) int32
//go:linkname Fn5680 github.com/goccy/linuxwasm2go/p5.Fn5680
func Fn5680(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn5681 github.com/goccy/linuxwasm2go/p5.Fn5681
func Fn5681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5683 github.com/goccy/linuxwasm2go/p3.Fn5683
func Fn5683(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5704 github.com/goccy/linuxwasm2go/p6.Fn5704
func Fn5704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p5.Fn5706
func Fn5706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn5708 github.com/goccy/linuxwasm2go/p6.Fn5708
func Fn5708(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5712 github.com/goccy/linuxwasm2go/p3.Fn5712
func Fn5712(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5718 github.com/goccy/linuxwasm2go/p6.Fn5718
func Fn5718(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn5722 github.com/goccy/linuxwasm2go/p6.Fn5722
func Fn5722(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn5724 github.com/goccy/linuxwasm2go/p6.Fn5724
func Fn5724(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5725 github.com/goccy/linuxwasm2go/p6.Fn5725
func Fn5725(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5726 github.com/goccy/linuxwasm2go/p6.Fn5726
func Fn5726(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn5727 github.com/goccy/linuxwasm2go/p6.Fn5727
func Fn5727(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5761 github.com/goccy/linuxwasm2go/p2.Fn5761
func Fn5761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5803 github.com/goccy/linuxwasm2go/p5.Fn5803
func Fn5803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5806 github.com/goccy/linuxwasm2go/p6.Fn5806
func Fn5806(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5807 github.com/goccy/linuxwasm2go/p5.Fn5807
func Fn5807(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p5.Fn5811
func Fn5811(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5851 github.com/goccy/linuxwasm2go/p3.Fn5851
func Fn5851(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5854 github.com/goccy/linuxwasm2go/p6.Fn5854
func Fn5854(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5881 github.com/goccy/linuxwasm2go/p3.Fn5881
func Fn5881(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5884 github.com/goccy/linuxwasm2go/p6.Fn5884
func Fn5884(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5888 github.com/goccy/linuxwasm2go/p2.Fn5888
func Fn5888(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn5895 github.com/goccy/linuxwasm2go/p2.Fn5895
func Fn5895(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5897 github.com/goccy/linuxwasm2go/p1.Fn5897
func Fn5897(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5911 github.com/goccy/linuxwasm2go/p5.Fn5911
func Fn5911(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5912 github.com/goccy/linuxwasm2go/p6.Fn5912
func Fn5912(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5923 github.com/goccy/linuxwasm2go/p6.Fn5923
func Fn5923(m *base.Module, l0 int64)
//go:linkname Fn5924 github.com/goccy/linuxwasm2go/p6.Fn5924
func Fn5924(m *base.Module, l0 int64)
//go:linkname Fn5965 github.com/goccy/linuxwasm2go/p5.Fn5965
func Fn5965(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p5.Fn5966
func Fn5966(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6008 github.com/goccy/linuxwasm2go/p5.Fn6008
func Fn6008(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6013 github.com/goccy/linuxwasm2go/p6.Fn6013
func Fn6013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn6014 github.com/goccy/linuxwasm2go/p5.Fn6014
func Fn6014(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn6022 github.com/goccy/linuxwasm2go/p6.Fn6022
func Fn6022(m *base.Module, l0 int64)
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p3.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6086 github.com/goccy/linuxwasm2go/p3.Fn6086
func Fn6086(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6093 github.com/goccy/linuxwasm2go/p6.Fn6093
func Fn6093(m *base.Module, l0 int64)
//go:linkname Fn6114 github.com/goccy/linuxwasm2go/p6.Fn6114
func Fn6114(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn6126 github.com/goccy/linuxwasm2go/p6.Fn6126
func Fn6126(m *base.Module, l0 int64) int32
//go:linkname Fn6128 github.com/goccy/linuxwasm2go/p6.Fn6128
func Fn6128(m *base.Module, l0 int64)
//go:linkname Fn6130 github.com/goccy/linuxwasm2go/p6.Fn6130
func Fn6130(m *base.Module, l0 int64) int64
//go:linkname Fn6137 github.com/goccy/linuxwasm2go/p6.Fn6137
func Fn6137(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn6140 github.com/goccy/linuxwasm2go/p6.Fn6140
func Fn6140(m *base.Module, l0 int64) int64
//go:linkname Fn6161 github.com/goccy/linuxwasm2go/p6.Fn6161
func Fn6161(m *base.Module, l0 int64)
//go:linkname Fn6164 github.com/goccy/linuxwasm2go/p6.Fn6164
func Fn6164(m *base.Module, l0 int64)
//go:linkname Fn6169 github.com/goccy/linuxwasm2go/p5.Fn6169
func Fn6169(m *base.Module, l0 int64)
//go:linkname Fn6177 github.com/goccy/linuxwasm2go/p6.Fn6177
func Fn6177(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn6201 github.com/goccy/linuxwasm2go/p6.Fn6201
func Fn6201(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6209 github.com/goccy/linuxwasm2go/p3.Fn6209
func Fn6209(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6254 github.com/goccy/linuxwasm2go/p5.Fn6254
func Fn6254(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn6271 github.com/goccy/linuxwasm2go/p5.Fn6271
func Fn6271(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn6394 github.com/goccy/linuxwasm2go/p6.Fn6394
func Fn6394(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6397 github.com/goccy/linuxwasm2go/p3.Fn6397
func Fn6397(m *base.Module, l0 int64) int64
//go:linkname Fn6434 github.com/goccy/linuxwasm2go/p5.Fn6434
func Fn6434(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6437 github.com/goccy/linuxwasm2go/p3.Fn6437
func Fn6437(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6469 github.com/goccy/linuxwasm2go/p2.Fn6469
func Fn6469(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6479 github.com/goccy/linuxwasm2go/p2.Fn6479
func Fn6479(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6480 github.com/goccy/linuxwasm2go/p2.Fn6480
func Fn6480(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6519 github.com/goccy/linuxwasm2go/p5.Fn6519
func Fn6519(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p6.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6665 github.com/goccy/linuxwasm2go/p6.Fn6665
func Fn6665(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p0.Fn6666
func Fn6666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6668 github.com/goccy/linuxwasm2go/p6.Fn6668
func Fn6668(m *base.Module, l0 int64)
//go:linkname Fn6670 github.com/goccy/linuxwasm2go/p6.Fn6670
func Fn6670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6671 github.com/goccy/linuxwasm2go/p6.Fn6671
func Fn6671(m *base.Module, l0 int64) int32
//go:linkname Fn6672 github.com/goccy/linuxwasm2go/p6.Fn6672
func Fn6672(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6673 github.com/goccy/linuxwasm2go/p6.Fn6673
func Fn6673(m *base.Module, l0 int64)
//go:linkname Fn6675 github.com/goccy/linuxwasm2go/p5.Fn6675
func Fn6675(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6676 github.com/goccy/linuxwasm2go/p6.Fn6676
func Fn6676(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6677 github.com/goccy/linuxwasm2go/p6.Fn6677
func Fn6677(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6681 github.com/goccy/linuxwasm2go/p6.Fn6681
func Fn6681(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6683 github.com/goccy/linuxwasm2go/p6.Fn6683
func Fn6683(m *base.Module, l0 int64) int32
//go:linkname Fn6685 github.com/goccy/linuxwasm2go/p6.Fn6685
func Fn6685(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p6.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6691 github.com/goccy/linuxwasm2go/p0.Fn6691
func Fn6691(m *base.Module, l0 int64) int32
//go:linkname Fn6693 github.com/goccy/linuxwasm2go/p0.Fn6693
func Fn6693(m *base.Module, l0 int64)
//go:linkname Fn6695 github.com/goccy/linuxwasm2go/p6.Fn6695
func Fn6695(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6697 github.com/goccy/linuxwasm2go/p6.Fn6697
func Fn6697(m *base.Module, l0 int64) int32
//go:linkname Fn6698 github.com/goccy/linuxwasm2go/p6.Fn6698
func Fn6698(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6699 github.com/goccy/linuxwasm2go/p6.Fn6699
func Fn6699(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6702 github.com/goccy/linuxwasm2go/p6.Fn6702
func Fn6702(m *base.Module, l0 int64)
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p0.Fn6704
func Fn6704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6705 github.com/goccy/linuxwasm2go/p6.Fn6705
func Fn6705(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6706 github.com/goccy/linuxwasm2go/p6.Fn6706
func Fn6706(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6707 github.com/goccy/linuxwasm2go/p6.Fn6707
func Fn6707(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn6718 github.com/goccy/linuxwasm2go/p6.Fn6718
func Fn6718(m *base.Module, l0 int64)
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p6.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6725 github.com/goccy/linuxwasm2go/p6.Fn6725
func Fn6725(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn6726 github.com/goccy/linuxwasm2go/p6.Fn6726
func Fn6726(m *base.Module, l0 int64)
//go:linkname Fn6727 github.com/goccy/linuxwasm2go/p6.Fn6727
func Fn6727(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6730 github.com/goccy/linuxwasm2go/p6.Fn6730
func Fn6730(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6732 github.com/goccy/linuxwasm2go/p6.Fn6732
func Fn6732(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6735 github.com/goccy/linuxwasm2go/p6.Fn6735
func Fn6735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6738 github.com/goccy/linuxwasm2go/p6.Fn6738
func Fn6738(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6739 github.com/goccy/linuxwasm2go/p6.Fn6739
func Fn6739(m *base.Module, l0 int32) int32
//go:linkname Fn6760 github.com/goccy/linuxwasm2go/p6.Fn6760
func Fn6760(m *base.Module, l0 int64)
//go:linkname Fn6764 github.com/goccy/linuxwasm2go/p6.Fn6764
func Fn6764(m *base.Module, l0 int64)
//go:linkname Fn6793 github.com/goccy/linuxwasm2go/p3.Fn6793
func Fn6793(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int64, l7 int64) int32
//go:linkname Fn6809 github.com/goccy/linuxwasm2go/p5.Fn6809
func Fn6809(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn6820 github.com/goccy/linuxwasm2go/p5.Fn6820
func Fn6820(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6821 github.com/goccy/linuxwasm2go/p5.Fn6821
func Fn6821(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6822 github.com/goccy/linuxwasm2go/p5.Fn6822
func Fn6822(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6823 github.com/goccy/linuxwasm2go/p6.Fn6823
func Fn6823(m *base.Module, l0 int64)
//go:linkname Fn6826 github.com/goccy/linuxwasm2go/p6.Fn6826
func Fn6826(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6827 github.com/goccy/linuxwasm2go/p6.Fn6827
func Fn6827(m *base.Module, l0 int64) int32
//go:linkname Fn6842 github.com/goccy/linuxwasm2go/p6.Fn6842
func Fn6842(m *base.Module) int64
//go:linkname Fn6887 github.com/goccy/linuxwasm2go/p6.Fn6887
func Fn6887(m *base.Module, l0 int64) int64
//go:linkname Fn6891 github.com/goccy/linuxwasm2go/p5.Fn6891
func Fn6891(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6893 github.com/goccy/linuxwasm2go/p6.Fn6893
func Fn6893(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6898 github.com/goccy/linuxwasm2go/p6.Fn6898
func Fn6898(m *base.Module, l0 int64) int32
//go:linkname Fn6902 github.com/goccy/linuxwasm2go/p6.Fn6902
func Fn6902(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn6903 github.com/goccy/linuxwasm2go/p6.Fn6903
func Fn6903(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6906 github.com/goccy/linuxwasm2go/p6.Fn6906
func Fn6906(m *base.Module, l0 int64)
//go:linkname Fn6907 github.com/goccy/linuxwasm2go/p6.Fn6907
func Fn6907(m *base.Module, l0 int32) int64
//go:linkname Fn6908 github.com/goccy/linuxwasm2go/p3.Fn6908
func Fn6908(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6911 github.com/goccy/linuxwasm2go/p6.Fn6911
func Fn6911(m *base.Module, l0 int64) int32
//go:linkname Fn6912 github.com/goccy/linuxwasm2go/p5.Fn6912
func Fn6912(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn6913 github.com/goccy/linuxwasm2go/p5.Fn6913
func Fn6913(m *base.Module, l0 int64)
//go:linkname Fn6915 github.com/goccy/linuxwasm2go/p6.Fn6915
func Fn6915(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6929 github.com/goccy/linuxwasm2go/p2.Fn6929
func Fn6929(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p0.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn6965 github.com/goccy/linuxwasm2go/p0.Fn6965
func Fn6965(m *base.Module, l0 int64)
//go:linkname Fn6970 github.com/goccy/linuxwasm2go/p5.Fn6970
func Fn6970(m *base.Module, l0 int64)
//go:linkname Fn6971 github.com/goccy/linuxwasm2go/p5.Fn6971
func Fn6971(m *base.Module, l0 int64)
//go:linkname Fn6985 github.com/goccy/linuxwasm2go/p5.Fn6985
func Fn6985(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn6996 github.com/goccy/linuxwasm2go/p6.Fn6996
func Fn6996(m *base.Module, l0 int32, l1 int64)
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
//go:linkname Fn7100 github.com/goccy/linuxwasm2go/p2.Fn7100
func Fn7100(m *base.Module, l0 int64) int32
//go:linkname Fn7105 github.com/goccy/linuxwasm2go/p5.Fn7105
func Fn7105(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7115 github.com/goccy/linuxwasm2go/p2.Fn7115
func Fn7115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7118 github.com/goccy/linuxwasm2go/p0.Fn7118
func Fn7118(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7120 github.com/goccy/linuxwasm2go/p0.Fn7120
func Fn7120(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7129 github.com/goccy/linuxwasm2go/p6.Fn7129
func Fn7129(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7131 github.com/goccy/linuxwasm2go/p6.Fn7131
func Fn7131(m *base.Module, l0 int64)
//go:linkname Fn7136 github.com/goccy/linuxwasm2go/p0.Fn7136
func Fn7136(m *base.Module, l0 int64)
//go:linkname Fn7138 github.com/goccy/linuxwasm2go/p0.Fn7138
func Fn7138(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7139 github.com/goccy/linuxwasm2go/p0.Fn7139
func Fn7139(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7142 github.com/goccy/linuxwasm2go/p5.Fn7142
func Fn7142(m *base.Module, l0 int64)
//go:linkname Fn7147 github.com/goccy/linuxwasm2go/p0.Fn7147
func Fn7147(m *base.Module, l0 int64)
//go:linkname Fn7150 github.com/goccy/linuxwasm2go/p6.Fn7150
func Fn7150(m *base.Module, l0 int64)
//go:linkname Fn7159 github.com/goccy/linuxwasm2go/p5.Fn7159
func Fn7159(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7162 github.com/goccy/linuxwasm2go/p5.Fn7162
func Fn7162(m *base.Module, l0 int64)
//go:linkname Fn7168 github.com/goccy/linuxwasm2go/p2.Fn7168
func Fn7168(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7171 github.com/goccy/linuxwasm2go/p3.Fn7171
func Fn7171(m *base.Module, l0 int64) int32
//go:linkname Fn7193 github.com/goccy/linuxwasm2go/p6.Fn7193
func Fn7193(m *base.Module, l0 int64)
//go:linkname Fn7198 github.com/goccy/linuxwasm2go/p6.Fn7198
func Fn7198(m *base.Module, l0 int64)
//go:linkname Fn7225 github.com/goccy/linuxwasm2go/p2.Fn7225
func Fn7225(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7227 github.com/goccy/linuxwasm2go/p3.Fn7227
func Fn7227(m *base.Module, l0 int64)
//go:linkname Fn7238 github.com/goccy/linuxwasm2go/p6.Fn7238
func Fn7238(m *base.Module, l0 int64)
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p1.Fn7265
func Fn7265(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7279 github.com/goccy/linuxwasm2go/p6.Fn7279
func Fn7279(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7282 github.com/goccy/linuxwasm2go/p6.Fn7282
func Fn7282(m *base.Module, l0 int64)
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
//go:linkname Fn7369 github.com/goccy/linuxwasm2go/p0.Fn7369
func Fn7369(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p2.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p2.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7386 github.com/goccy/linuxwasm2go/p5.Fn7386
func Fn7386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7387 github.com/goccy/linuxwasm2go/p3.Fn7387
func Fn7387(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7390 github.com/goccy/linuxwasm2go/p6.Fn7390
func Fn7390(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7391 github.com/goccy/linuxwasm2go/p6.Fn7391
func Fn7391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7392 github.com/goccy/linuxwasm2go/p6.Fn7392
func Fn7392(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7395 github.com/goccy/linuxwasm2go/p0.Fn7395
func Fn7395(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7396 github.com/goccy/linuxwasm2go/p6.Fn7396
func Fn7396(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7399 github.com/goccy/linuxwasm2go/p2.Fn7399
func Fn7399(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn7405 github.com/goccy/linuxwasm2go/p2.Fn7405
func Fn7405(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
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
//go:linkname Fn7417 github.com/goccy/linuxwasm2go/p6.Fn7417
func Fn7417(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p0.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7423 github.com/goccy/linuxwasm2go/p6.Fn7423
func Fn7423(m *base.Module, l0 int64)
//go:linkname Fn7424 github.com/goccy/linuxwasm2go/p3.Fn7424
func Fn7424(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p6.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7435 github.com/goccy/linuxwasm2go/p3.Fn7435
func Fn7435(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7441 github.com/goccy/linuxwasm2go/p0.Fn7441
func Fn7441(m *base.Module, l0 int64)
//go:linkname Fn7442 github.com/goccy/linuxwasm2go/p6.Fn7442
func Fn7442(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7443 github.com/goccy/linuxwasm2go/p0.Fn7443
func Fn7443(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7447 github.com/goccy/linuxwasm2go/p0.Fn7447
func Fn7447(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7449 github.com/goccy/linuxwasm2go/p0.Fn7449
func Fn7449(m *base.Module, l0 int64) int32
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
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p6.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p6.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p3.Fn7462
func Fn7462(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7467 github.com/goccy/linuxwasm2go/p6.Fn7467
func Fn7467(m *base.Module, l0 int64) int64
//go:linkname Fn7469 github.com/goccy/linuxwasm2go/p6.Fn7469
func Fn7469(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7475 github.com/goccy/linuxwasm2go/p6.Fn7475
func Fn7475(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7477 github.com/goccy/linuxwasm2go/p6.Fn7477
func Fn7477(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7478 github.com/goccy/linuxwasm2go/p6.Fn7478
func Fn7478(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn7479 github.com/goccy/linuxwasm2go/p6.Fn7479
func Fn7479(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7480 github.com/goccy/linuxwasm2go/p6.Fn7480
func Fn7480(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p5.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7500 github.com/goccy/linuxwasm2go/p6.Fn7500
func Fn7500(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7501 github.com/goccy/linuxwasm2go/p1.Fn7501
func Fn7501(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p3.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p6.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn7525 github.com/goccy/linuxwasm2go/p1.Fn7525
func Fn7525(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7543 github.com/goccy/linuxwasm2go/p6.Fn7543
func Fn7543(m *base.Module, l0 int64)
//go:linkname Fn7549 github.com/goccy/linuxwasm2go/p1.Fn7549
func Fn7549(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7567 github.com/goccy/linuxwasm2go/p2.Fn7567
func Fn7567(m *base.Module, l0 int64) int32
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p2.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p6.Fn7576
func Fn7576(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn7578 github.com/goccy/linuxwasm2go/p6.Fn7578
func Fn7578(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7583 github.com/goccy/linuxwasm2go/p0.Fn7583
func Fn7583(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p0.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7585 github.com/goccy/linuxwasm2go/p0.Fn7585
func Fn7585(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn7587 github.com/goccy/linuxwasm2go/p5.Fn7587
func Fn7587(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7588 github.com/goccy/linuxwasm2go/p5.Fn7588
func Fn7588(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p5.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7593 github.com/goccy/linuxwasm2go/p0.Fn7593
func Fn7593(m *base.Module, l0 int64) int32
//go:linkname Fn7597 github.com/goccy/linuxwasm2go/p6.Fn7597
func Fn7597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7602 github.com/goccy/linuxwasm2go/p5.Fn7602
func Fn7602(m *base.Module, l0 int64)
//go:linkname Fn7603 github.com/goccy/linuxwasm2go/p6.Fn7603
func Fn7603(m *base.Module, l0 int64)
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p3.Fn7611
func Fn7611(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7675 github.com/goccy/linuxwasm2go/p1.Fn7675
func Fn7675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p6.Fn7678
func Fn7678(m *base.Module, l0 int64)
//go:linkname Fn7710 github.com/goccy/linuxwasm2go/p0.Fn7710
func Fn7710(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p0.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7716 github.com/goccy/linuxwasm2go/p6.Fn7716
func Fn7716(m *base.Module, l0 int64)
//go:linkname Fn7734 github.com/goccy/linuxwasm2go/p6.Fn7734
func Fn7734(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7760 github.com/goccy/linuxwasm2go/p5.Fn7760
func Fn7760(m *base.Module, l0 int32, l1 int64, l2 int32) int32
//go:linkname Fn7777 github.com/goccy/linuxwasm2go/p6.Fn7777
func Fn7777(m *base.Module, l0 int64) int32
//go:linkname Fn7778 github.com/goccy/linuxwasm2go/p6.Fn7778
func Fn7778(m *base.Module, l0 int64)
//go:linkname Fn7780 github.com/goccy/linuxwasm2go/p5.Fn7780
func Fn7780(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7804 github.com/goccy/linuxwasm2go/p5.Fn7804
func Fn7804(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7805 github.com/goccy/linuxwasm2go/p5.Fn7805
func Fn7805(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7821 github.com/goccy/linuxwasm2go/p6.Fn7821
func Fn7821(m *base.Module, l0 int64)
//go:linkname Fn7827 github.com/goccy/linuxwasm2go/p0.Fn7827
func Fn7827(m *base.Module, l0 int64)
//go:linkname Fn7828 github.com/goccy/linuxwasm2go/p6.Fn7828
func Fn7828(m *base.Module, l0 int64) int32
//go:linkname Fn7829 github.com/goccy/linuxwasm2go/p0.Fn7829
func Fn7829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p0.Fn7830
func Fn7830(m *base.Module, l0 int64)
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p0.Fn7831
func Fn7831(m *base.Module, l0 int64)
//go:linkname Fn7832 github.com/goccy/linuxwasm2go/p6.Fn7832
func Fn7832(m *base.Module, l0 int64) int32
//go:linkname Fn7833 github.com/goccy/linuxwasm2go/p6.Fn7833
func Fn7833(m *base.Module, l0 int64) int32
//go:linkname Fn7834 github.com/goccy/linuxwasm2go/p5.Fn7834
func Fn7834(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7836 github.com/goccy/linuxwasm2go/p5.Fn7836
func Fn7836(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7842 github.com/goccy/linuxwasm2go/p6.Fn7842
func Fn7842(m *base.Module, l0 int64) int64
//go:linkname Fn7920 github.com/goccy/linuxwasm2go/p5.Fn7920
func Fn7920(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7982 github.com/goccy/linuxwasm2go/p5.Fn7982
func Fn7982(m *base.Module, l0 int64) int64
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p0.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p0.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p0.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p0.Fn8022
func Fn8022(m *base.Module, l0 int32) int32
//go:linkname Fn8025 github.com/goccy/linuxwasm2go/p5.Fn8025
func Fn8025(m *base.Module, l0 int64)
//go:linkname Fn8029 github.com/goccy/linuxwasm2go/p6.Fn8029
func Fn8029(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8055 github.com/goccy/linuxwasm2go/p5.Fn8055
func Fn8055(m *base.Module, l0 int64) int64
//go:linkname Fn8057 github.com/goccy/linuxwasm2go/p6.Fn8057
func Fn8057(m *base.Module, l0 int64)
//go:linkname Fn8058 github.com/goccy/linuxwasm2go/p6.Fn8058
func Fn8058(m *base.Module, l0 int64)
//go:linkname Fn8059 github.com/goccy/linuxwasm2go/p5.Fn8059
func Fn8059(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8068 github.com/goccy/linuxwasm2go/p2.Fn8068
func Fn8068(m *base.Module, l0 int64) int32
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p6.Fn8087
func Fn8087(m *base.Module, l0 int64) int64
//go:linkname Fn8089 github.com/goccy/linuxwasm2go/p6.Fn8089
func Fn8089(m *base.Module, l0 int64)
//go:linkname Fn8107 github.com/goccy/linuxwasm2go/p6.Fn8107
func Fn8107(m *base.Module, l0 int64)
//go:linkname Fn8111 github.com/goccy/linuxwasm2go/p5.Fn8111
func Fn8111(m *base.Module, l0 int64) int64
//go:linkname Fn8112 github.com/goccy/linuxwasm2go/p6.Fn8112
func Fn8112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8113 github.com/goccy/linuxwasm2go/p6.Fn8113
func Fn8113(m *base.Module, l0 int64)
//go:linkname Fn8118 github.com/goccy/linuxwasm2go/p6.Fn8118
func Fn8118(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8130 github.com/goccy/linuxwasm2go/p3.Fn8130
func Fn8130(m *base.Module, l0 int64) int64
//go:linkname Fn8136 github.com/goccy/linuxwasm2go/p6.Fn8136
func Fn8136(m *base.Module, l0 int64)
//go:linkname Fn8140 github.com/goccy/linuxwasm2go/p5.Fn8140
func Fn8140(m *base.Module, l0 int64)
//go:linkname Fn8176 github.com/goccy/linuxwasm2go/p1.Fn8176
func Fn8176(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int64
//go:linkname Fn8206 github.com/goccy/linuxwasm2go/p6.Fn8206
func Fn8206(m *base.Module, l0 int64)
//go:linkname Fn8207 github.com/goccy/linuxwasm2go/p3.Fn8207
func Fn8207(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p5.Fn8213
func Fn8213(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn8216 github.com/goccy/linuxwasm2go/p6.Fn8216
func Fn8216(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn8218 github.com/goccy/linuxwasm2go/p6.Fn8218
func Fn8218(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8227 github.com/goccy/linuxwasm2go/p6.Fn8227
func Fn8227(m *base.Module, l0 int64)
//go:linkname Fn8234 github.com/goccy/linuxwasm2go/p6.Fn8234
func Fn8234(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p6.Fn8256
func Fn8256(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8269 github.com/goccy/linuxwasm2go/p6.Fn8269
func Fn8269(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn8272 github.com/goccy/linuxwasm2go/p6.Fn8272
func Fn8272(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8273 github.com/goccy/linuxwasm2go/p5.Fn8273
func Fn8273(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn8274 github.com/goccy/linuxwasm2go/p6.Fn8274
func Fn8274(m *base.Module, l0 int64)
//go:linkname Fn8275 github.com/goccy/linuxwasm2go/p6.Fn8275
func Fn8275(m *base.Module, l0 int64)
//go:linkname Fn8305 github.com/goccy/linuxwasm2go/p5.Fn8305
func Fn8305(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8320 github.com/goccy/linuxwasm2go/p6.Fn8320
func Fn8320(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32
//go:linkname Fn8321 github.com/goccy/linuxwasm2go/p5.Fn8321
func Fn8321(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int64) int32
//go:linkname Fn8329 github.com/goccy/linuxwasm2go/p6.Fn8329
func Fn8329(m *base.Module, l0 int64)
//go:linkname Fn8332 github.com/goccy/linuxwasm2go/p5.Fn8332
func Fn8332(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p5.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8348 github.com/goccy/linuxwasm2go/p6.Fn8348
func Fn8348(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p6.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8363 github.com/goccy/linuxwasm2go/p6.Fn8363
func Fn8363(m *base.Module, l0 int64) int64
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p5.Fn8375
func Fn8375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p5.Fn8378
func Fn8378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8381 github.com/goccy/linuxwasm2go/p6.Fn8381
func Fn8381(m *base.Module, l0 int64)
//go:linkname Fn8418 github.com/goccy/linuxwasm2go/p5.Fn8418
func Fn8418(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn8441 github.com/goccy/linuxwasm2go/p6.Fn8441
func Fn8441(m *base.Module, l0 int64)
//go:linkname Fn8463 github.com/goccy/linuxwasm2go/p2.Fn8463
func Fn8463(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn8548 github.com/goccy/linuxwasm2go/p5.Fn8548
func Fn8548(m *base.Module, l0 int64)
//go:linkname Fn8559 github.com/goccy/linuxwasm2go/p5.Fn8559
func Fn8559(m *base.Module, l0 int64) int32
//go:linkname Fn8582 github.com/goccy/linuxwasm2go/p6.Fn8582
func Fn8582(m *base.Module, l0 int64)
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p3.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8584 github.com/goccy/linuxwasm2go/p5.Fn8584
func Fn8584(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8597 github.com/goccy/linuxwasm2go/p6.Fn8597
func Fn8597(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn8609 github.com/goccy/linuxwasm2go/p6.Fn8609
func Fn8609(m *base.Module, l0 int64)
//go:linkname Fn8610 github.com/goccy/linuxwasm2go/p6.Fn8610
func Fn8610(m *base.Module, l0 int64)
//go:linkname Fn8611 github.com/goccy/linuxwasm2go/p6.Fn8611
func Fn8611(m *base.Module, l0 int64) int32
//go:linkname Fn8612 github.com/goccy/linuxwasm2go/p5.Fn8612
func Fn8612(m *base.Module, l0 int64)
//go:linkname Fn8614 github.com/goccy/linuxwasm2go/p2.Fn8614
func Fn8614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8652 github.com/goccy/linuxwasm2go/p3.Fn8652
func Fn8652(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p5.Fn8653
func Fn8653(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn8680 github.com/goccy/linuxwasm2go/p6.Fn8680
func Fn8680(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8682 github.com/goccy/linuxwasm2go/p6.Fn8682
func Fn8682(m *base.Module, l0 int64) int64
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p6.Fn8693
func Fn8693(m *base.Module, l0 int64)
//go:linkname Fn8694 github.com/goccy/linuxwasm2go/p5.Fn8694
func Fn8694(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn8698 github.com/goccy/linuxwasm2go/p5.Fn8698
func Fn8698(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn8703 github.com/goccy/linuxwasm2go/p5.Fn8703
func Fn8703(m *base.Module)
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p6.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p5.Fn8705
func Fn8705(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn8778 github.com/goccy/linuxwasm2go/p3.Fn8778
func Fn8778(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8784 github.com/goccy/linuxwasm2go/p2.Fn8784
func Fn8784(m *base.Module, l0 int64)
//go:linkname Fn8792 github.com/goccy/linuxwasm2go/p6.Fn8792
func Fn8792(m *base.Module)
//go:linkname Fn8817 github.com/goccy/linuxwasm2go/p2.Fn8817
func Fn8817(m *base.Module, l0 int64) int64
//go:linkname Fn8840 github.com/goccy/linuxwasm2go/p6.Fn8840
func Fn8840(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8845 github.com/goccy/linuxwasm2go/p5.Fn8845
func Fn8845(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8876 github.com/goccy/linuxwasm2go/p6.Fn8876
func Fn8876(m *base.Module, l0 int64) int64
//go:linkname Fn8879 github.com/goccy/linuxwasm2go/p6.Fn8879
func Fn8879(m *base.Module, l0 int64) int64
//go:linkname Fn8880 github.com/goccy/linuxwasm2go/p6.Fn8880
func Fn8880(m *base.Module, l0 int64) int64
//go:linkname Fn8881 github.com/goccy/linuxwasm2go/p6.Fn8881
func Fn8881(m *base.Module, l0 int64) int64
//go:linkname Fn8917 github.com/goccy/linuxwasm2go/p5.Fn8917
func Fn8917(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8976 github.com/goccy/linuxwasm2go/p6.Fn8976
func Fn8976(m *base.Module, l0 int64)
//go:linkname Fn9014 github.com/goccy/linuxwasm2go/p5.Fn9014
func Fn9014(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9015 github.com/goccy/linuxwasm2go/p5.Fn9015
func Fn9015(m *base.Module, l0 int64)
//go:linkname Fn9020 github.com/goccy/linuxwasm2go/p6.Fn9020
func Fn9020(m *base.Module, l0 int64)
//go:linkname Fn9024 github.com/goccy/linuxwasm2go/p6.Fn9024
func Fn9024(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn9026 github.com/goccy/linuxwasm2go/p6.Fn9026
func Fn9026(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9027 github.com/goccy/linuxwasm2go/p6.Fn9027
func Fn9027(m *base.Module, l0 int64) int32
//go:linkname Fn9028 github.com/goccy/linuxwasm2go/p6.Fn9028
func Fn9028(m *base.Module, l0 int64)
//go:linkname Fn9029 github.com/goccy/linuxwasm2go/p5.Fn9029
func Fn9029(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9031 github.com/goccy/linuxwasm2go/p6.Fn9031
func Fn9031(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9032 github.com/goccy/linuxwasm2go/p6.Fn9032
func Fn9032(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9033 github.com/goccy/linuxwasm2go/p5.Fn9033
func Fn9033(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9049 github.com/goccy/linuxwasm2go/p6.Fn9049
func Fn9049(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn9050 github.com/goccy/linuxwasm2go/p5.Fn9050
func Fn9050(m *base.Module, l0 int64)
//go:linkname Fn9051 github.com/goccy/linuxwasm2go/p6.Fn9051
func Fn9051(m *base.Module) int64
//go:linkname Fn9052 github.com/goccy/linuxwasm2go/p5.Fn9052
func Fn9052(m *base.Module, l0 int64) int64
//go:linkname Fn9053 github.com/goccy/linuxwasm2go/p6.Fn9053
func Fn9053(m *base.Module, l0 int32) int64
//go:linkname Fn9056 github.com/goccy/linuxwasm2go/p5.Fn9056
func Fn9056(m *base.Module, l0 int64) int32
//go:linkname Fn9065 github.com/goccy/linuxwasm2go/p6.Fn9065
func Fn9065(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9080 github.com/goccy/linuxwasm2go/p5.Fn9080
func Fn9080(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9093 github.com/goccy/linuxwasm2go/p3.Fn9093
func Fn9093(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn9094 github.com/goccy/linuxwasm2go/p6.Fn9094
func Fn9094(m *base.Module, l0 int64)
//go:linkname Fn9097 github.com/goccy/linuxwasm2go/p5.Fn9097
func Fn9097(m *base.Module, l0 int64)
//go:linkname Fn9098 github.com/goccy/linuxwasm2go/p3.Fn9098
func Fn9098(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn9099 github.com/goccy/linuxwasm2go/p5.Fn9099
func Fn9099(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p3.Fn9167
func Fn9167(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn9181 github.com/goccy/linuxwasm2go/p5.Fn9181
func Fn9181(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn9225 github.com/goccy/linuxwasm2go/p5.Fn9225
func Fn9225(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn9244 github.com/goccy/linuxwasm2go/p6.Fn9244
func Fn9244(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9252 github.com/goccy/linuxwasm2go/p6.Fn9252
func Fn9252(m *base.Module, l0 int64)
//go:linkname Fn9255 github.com/goccy/linuxwasm2go/p6.Fn9255
func Fn9255(m *base.Module, l0 int64)
//go:linkname Fn9263 github.com/goccy/linuxwasm2go/p6.Fn9263
func Fn9263(m *base.Module, l0 int64)
//go:linkname Fn9269 github.com/goccy/linuxwasm2go/p5.Fn9269
func Fn9269(m *base.Module, l0 int64)
//go:linkname Fn9270 github.com/goccy/linuxwasm2go/p3.Fn9270
func Fn9270(m *base.Module, l0 int64)
//go:linkname Fn9271 github.com/goccy/linuxwasm2go/p1.Fn9271
func Fn9271(m *base.Module, l0 int64) int32
//go:linkname Fn9302 github.com/goccy/linuxwasm2go/p6.Fn9302
func Fn9302(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9303 github.com/goccy/linuxwasm2go/p5.Fn9303
func Fn9303(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9306 github.com/goccy/linuxwasm2go/p6.Fn9306
func Fn9306(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9307 github.com/goccy/linuxwasm2go/p6.Fn9307
func Fn9307(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn9331 github.com/goccy/linuxwasm2go/p5.Fn9331
func Fn9331(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn9333 github.com/goccy/linuxwasm2go/p5.Fn9333
func Fn9333(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9345 github.com/goccy/linuxwasm2go/p3.Fn9345
func Fn9345(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p6.Fn9353
func Fn9353(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9355 github.com/goccy/linuxwasm2go/p5.Fn9355
func Fn9355(m *base.Module, l0 int64) int32
//go:linkname Fn9380 github.com/goccy/linuxwasm2go/p5.Fn9380
func Fn9380(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn9521 github.com/goccy/linuxwasm2go/p5.Fn9521
func Fn9521(m *base.Module, l0 int64)
//go:linkname Fn9641 github.com/goccy/linuxwasm2go/p2.Fn9641
func Fn9641(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p3.Fn9651
func Fn9651(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9652 github.com/goccy/linuxwasm2go/p5.Fn9652
func Fn9652(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9658 github.com/goccy/linuxwasm2go/p5.Fn9658
func Fn9658(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9659 github.com/goccy/linuxwasm2go/p6.Fn9659
func Fn9659(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9660 github.com/goccy/linuxwasm2go/p5.Fn9660
func Fn9660(m *base.Module, l0 int64)
//go:linkname Fn9671 github.com/goccy/linuxwasm2go/p3.Fn9671
func Fn9671(m *base.Module, l0 int64) int32
//go:linkname Fn9675 github.com/goccy/linuxwasm2go/p5.Fn9675
func Fn9675(m *base.Module, l0 int64)
//go:linkname Fn9723 github.com/goccy/linuxwasm2go/p6.Fn9723
func Fn9723(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn9724 github.com/goccy/linuxwasm2go/p6.Fn9724
func Fn9724(m *base.Module, l0 int64)
//go:linkname Fn9939 github.com/goccy/linuxwasm2go/p5.Fn9939
func Fn9939(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn9971 github.com/goccy/linuxwasm2go/p3.Fn9971
func Fn9971(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9973 github.com/goccy/linuxwasm2go/p3.Fn9973
func Fn9973(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn9977 github.com/goccy/linuxwasm2go/p2.Fn9977
func Fn9977(m *base.Module, l0 int64) int32
//go:linkname Fn9979 github.com/goccy/linuxwasm2go/p5.Fn9979
func Fn9979(m *base.Module, l0 int64) int32
//go:linkname Fn9980 github.com/goccy/linuxwasm2go/p3.Fn9980
func Fn9980(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9983 github.com/goccy/linuxwasm2go/p3.Fn9983
func Fn9983(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10015 github.com/goccy/linuxwasm2go/p2.Fn10015
func Fn10015(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn10101 github.com/goccy/linuxwasm2go/p5.Fn10101
func Fn10101(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10121 github.com/goccy/linuxwasm2go/p6.Fn10121
func Fn10121(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10134 github.com/goccy/linuxwasm2go/p5.Fn10134
func Fn10134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10144 github.com/goccy/linuxwasm2go/p5.Fn10144
func Fn10144(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10171 github.com/goccy/linuxwasm2go/p6.Fn10171
func Fn10171(m *base.Module, l0 int64)
//go:linkname Fn10172 github.com/goccy/linuxwasm2go/p6.Fn10172
func Fn10172(m *base.Module, l0 int64)
//go:linkname Fn10176 github.com/goccy/linuxwasm2go/p3.Fn10176
func Fn10176(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10177 github.com/goccy/linuxwasm2go/p6.Fn10177
func Fn10177(m *base.Module, l0 int64) int32
//go:linkname Fn10178 github.com/goccy/linuxwasm2go/p6.Fn10178
func Fn10178(m *base.Module, l0 int64)
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p6.Fn10181
func Fn10181(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10185 github.com/goccy/linuxwasm2go/p6.Fn10185
func Fn10185(m *base.Module, l0 int64)
//go:linkname Fn10188 github.com/goccy/linuxwasm2go/p6.Fn10188
func Fn10188(m *base.Module, l0 int64) int32
//go:linkname Fn10199 github.com/goccy/linuxwasm2go/p5.Fn10199
func Fn10199(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10203 github.com/goccy/linuxwasm2go/p6.Fn10203
func Fn10203(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10204 github.com/goccy/linuxwasm2go/p3.Fn10204
func Fn10204(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p3.Fn10248
func Fn10248(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10264 github.com/goccy/linuxwasm2go/p5.Fn10264
func Fn10264(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p5.Fn10268
func Fn10268(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10269 github.com/goccy/linuxwasm2go/p3.Fn10269
func Fn10269(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p6.Fn10285
func Fn10285(m *base.Module, l0 int64)
//go:linkname Fn10287 github.com/goccy/linuxwasm2go/p6.Fn10287
func Fn10287(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10313 github.com/goccy/linuxwasm2go/p5.Fn10313
func Fn10313(m *base.Module, l0 int64)
//go:linkname Fn10318 github.com/goccy/linuxwasm2go/p6.Fn10318
func Fn10318(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn10325 github.com/goccy/linuxwasm2go/p2.Fn10325
func Fn10325(m *base.Module, l0 int64) int32
//go:linkname Fn10342 github.com/goccy/linuxwasm2go/p6.Fn10342
func Fn10342(m *base.Module, l0 int64) int32
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p0.Fn10356
func Fn10356(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10357 github.com/goccy/linuxwasm2go/p6.Fn10357
func Fn10357(m *base.Module, l0 int64)
//go:linkname Fn10358 github.com/goccy/linuxwasm2go/p6.Fn10358
func Fn10358(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn10361 github.com/goccy/linuxwasm2go/p3.Fn10361
func Fn10361(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10364 github.com/goccy/linuxwasm2go/p6.Fn10364
func Fn10364(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10365 github.com/goccy/linuxwasm2go/p0.Fn10365
func Fn10365(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn10388 github.com/goccy/linuxwasm2go/p5.Fn10388
func Fn10388(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn10418 github.com/goccy/linuxwasm2go/p6.Fn10418
func Fn10418(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10419 github.com/goccy/linuxwasm2go/p5.Fn10419
func Fn10419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10420 github.com/goccy/linuxwasm2go/p6.Fn10420
func Fn10420(m *base.Module, l0 int64)
//go:linkname Fn10422 github.com/goccy/linuxwasm2go/p3.Fn10422
func Fn10422(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10423 github.com/goccy/linuxwasm2go/p6.Fn10423
func Fn10423(m *base.Module, l0 int64)
//go:linkname Fn10424 github.com/goccy/linuxwasm2go/p6.Fn10424
func Fn10424(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p0.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10427 github.com/goccy/linuxwasm2go/p6.Fn10427
func Fn10427(m *base.Module, l0 int64)
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p6.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10431 github.com/goccy/linuxwasm2go/p1.Fn10431
func Fn10431(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10437 github.com/goccy/linuxwasm2go/p5.Fn10437
func Fn10437(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10438 github.com/goccy/linuxwasm2go/p6.Fn10438
func Fn10438(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p0.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10457 github.com/goccy/linuxwasm2go/p6.Fn10457
func Fn10457(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10470 github.com/goccy/linuxwasm2go/p6.Fn10470
func Fn10470(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10471 github.com/goccy/linuxwasm2go/p6.Fn10471
func Fn10471(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10476 github.com/goccy/linuxwasm2go/p6.Fn10476
func Fn10476(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p6.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10484 github.com/goccy/linuxwasm2go/p6.Fn10484
func Fn10484(m *base.Module, l0 int64)
//go:linkname Fn10487 github.com/goccy/linuxwasm2go/p3.Fn10487
func Fn10487(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10500 github.com/goccy/linuxwasm2go/p6.Fn10500
func Fn10500(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p0.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10506 github.com/goccy/linuxwasm2go/p6.Fn10506
func Fn10506(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10509 github.com/goccy/linuxwasm2go/p0.Fn10509
func Fn10509(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10510 github.com/goccy/linuxwasm2go/p0.Fn10510
func Fn10510(m *base.Module, l0 int64)
//go:linkname Fn10511 github.com/goccy/linuxwasm2go/p0.Fn10511
func Fn10511(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10512 github.com/goccy/linuxwasm2go/p0.Fn10512
func Fn10512(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p0.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10517 github.com/goccy/linuxwasm2go/p0.Fn10517
func Fn10517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10520 github.com/goccy/linuxwasm2go/p0.Fn10520
func Fn10520(m *base.Module, l0 int64)
//go:linkname Fn10524 github.com/goccy/linuxwasm2go/p5.Fn10524
func Fn10524(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10525 github.com/goccy/linuxwasm2go/p5.Fn10525
func Fn10525(m *base.Module, l0 int64)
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
//go:linkname Fn10548 github.com/goccy/linuxwasm2go/p5.Fn10548
func Fn10548(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10558 github.com/goccy/linuxwasm2go/p5.Fn10558
func Fn10558(m *base.Module, l0 int64)
//go:linkname Fn10561 github.com/goccy/linuxwasm2go/p6.Fn10561
func Fn10561(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10574 github.com/goccy/linuxwasm2go/p0.Fn10574
func Fn10574(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10575 github.com/goccy/linuxwasm2go/p5.Fn10575
func Fn10575(m *base.Module, l0 int64) int64
//go:linkname Fn10576 github.com/goccy/linuxwasm2go/p0.Fn10576
func Fn10576(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10579 github.com/goccy/linuxwasm2go/p6.Fn10579
func Fn10579(m *base.Module, l0 int64)
//go:linkname Fn10582 github.com/goccy/linuxwasm2go/p6.Fn10582
func Fn10582(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10589 github.com/goccy/linuxwasm2go/p0.Fn10589
func Fn10589(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10590 github.com/goccy/linuxwasm2go/p5.Fn10590
func Fn10590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10593 github.com/goccy/linuxwasm2go/p5.Fn10593
func Fn10593(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn10597 github.com/goccy/linuxwasm2go/p6.Fn10597
func Fn10597(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10599 github.com/goccy/linuxwasm2go/p5.Fn10599
func Fn10599(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10601 github.com/goccy/linuxwasm2go/p5.Fn10601
func Fn10601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10608 github.com/goccy/linuxwasm2go/p5.Fn10608
func Fn10608(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10613 github.com/goccy/linuxwasm2go/p5.Fn10613
func Fn10613(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10621 github.com/goccy/linuxwasm2go/p5.Fn10621
func Fn10621(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10622 github.com/goccy/linuxwasm2go/p6.Fn10622
func Fn10622(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10627 github.com/goccy/linuxwasm2go/p5.Fn10627
func Fn10627(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p0.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10631 github.com/goccy/linuxwasm2go/p6.Fn10631
func Fn10631(m *base.Module, l0 int32) int64
//go:linkname Fn10632 github.com/goccy/linuxwasm2go/p6.Fn10632
func Fn10632(m *base.Module, l0 int32) int64
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p5.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p0.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10664 github.com/goccy/linuxwasm2go/p5.Fn10664
func Fn10664(m *base.Module, l0 int64)
//go:linkname Fn10665 github.com/goccy/linuxwasm2go/p6.Fn10665
func Fn10665(m *base.Module)
//go:linkname Fn10666 github.com/goccy/linuxwasm2go/p6.Fn10666
func Fn10666(m *base.Module, l0 int64) int32
//go:linkname Fn10668 github.com/goccy/linuxwasm2go/p6.Fn10668
func Fn10668(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10670 github.com/goccy/linuxwasm2go/p6.Fn10670
func Fn10670(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10675 github.com/goccy/linuxwasm2go/p6.Fn10675
func Fn10675(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10682 github.com/goccy/linuxwasm2go/p6.Fn10682
func Fn10682(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10684 github.com/goccy/linuxwasm2go/p5.Fn10684
func Fn10684(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10685 github.com/goccy/linuxwasm2go/p6.Fn10685
func Fn10685(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p5.Fn10688
func Fn10688(m *base.Module, l0 int64)
//go:linkname Fn10694 github.com/goccy/linuxwasm2go/p2.Fn10694
func Fn10694(m *base.Module, l0 int64) int32
//go:linkname Fn10696 github.com/goccy/linuxwasm2go/p5.Fn10696
func Fn10696(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10697 github.com/goccy/linuxwasm2go/p6.Fn10697
func Fn10697(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10701 github.com/goccy/linuxwasm2go/p6.Fn10701
func Fn10701(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10703 github.com/goccy/linuxwasm2go/p0.Fn10703
func Fn10703(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10708 github.com/goccy/linuxwasm2go/p6.Fn10708
func Fn10708(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10715 github.com/goccy/linuxwasm2go/p0.Fn10715
func Fn10715(m *base.Module, l0 int64)
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p6.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10721 github.com/goccy/linuxwasm2go/p0.Fn10721
func Fn10721(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10723 github.com/goccy/linuxwasm2go/p0.Fn10723
func Fn10723(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10724 github.com/goccy/linuxwasm2go/p0.Fn10724
func Fn10724(m *base.Module, l0 int64) int32
//go:linkname Fn10729 github.com/goccy/linuxwasm2go/p2.Fn10729
func Fn10729(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10734 github.com/goccy/linuxwasm2go/p6.Fn10734
func Fn10734(m *base.Module, l0 int64)
//go:linkname Fn10746 github.com/goccy/linuxwasm2go/p5.Fn10746
func Fn10746(m *base.Module, l0 int64)
//go:linkname Fn10747 github.com/goccy/linuxwasm2go/p3.Fn10747
func Fn10747(m *base.Module, l0 int64)
//go:linkname Fn10758 github.com/goccy/linuxwasm2go/p5.Fn10758
func Fn10758(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10760 github.com/goccy/linuxwasm2go/p5.Fn10760
func Fn10760(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10779 github.com/goccy/linuxwasm2go/p2.Fn10779
func Fn10779(m *base.Module, l0 int64) int32
//go:linkname Fn10783 github.com/goccy/linuxwasm2go/p2.Fn10783
func Fn10783(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p3.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p3.Fn10787
func Fn10787(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10790 github.com/goccy/linuxwasm2go/p3.Fn10790
func Fn10790(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn10795 github.com/goccy/linuxwasm2go/p2.Fn10795
func Fn10795(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn10820 github.com/goccy/linuxwasm2go/p5.Fn10820
func Fn10820(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn10821 github.com/goccy/linuxwasm2go/p5.Fn10821
func Fn10821(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p5.Fn10824
func Fn10824(m *base.Module, l0 int64)
//go:linkname Fn10826 github.com/goccy/linuxwasm2go/p6.Fn10826
func Fn10826(m *base.Module, l0 int64)
//go:linkname Fn10834 github.com/goccy/linuxwasm2go/p3.Fn10834
func Fn10834(m *base.Module, l0 int64)
//go:linkname Fn10836 github.com/goccy/linuxwasm2go/p6.Fn10836
func Fn10836(m *base.Module, l0 int64)
//go:linkname Fn10837 github.com/goccy/linuxwasm2go/p6.Fn10837
func Fn10837(m *base.Module, l0 int64)
//go:linkname Fn10840 github.com/goccy/linuxwasm2go/p5.Fn10840
func Fn10840(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p0.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10849 github.com/goccy/linuxwasm2go/p6.Fn10849
func Fn10849(m *base.Module) int64
//go:linkname Fn10850 github.com/goccy/linuxwasm2go/p6.Fn10850
func Fn10850(m *base.Module, l0 int64)
//go:linkname Fn10851 github.com/goccy/linuxwasm2go/p6.Fn10851
func Fn10851(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10854 github.com/goccy/linuxwasm2go/p6.Fn10854
func Fn10854(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn10873 github.com/goccy/linuxwasm2go/p5.Fn10873
func Fn10873(m *base.Module, l0 int64)
//go:linkname Fn10883 github.com/goccy/linuxwasm2go/p5.Fn10883
func Fn10883(m *base.Module, l0 int64) int64
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p6.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p6.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10928 github.com/goccy/linuxwasm2go/p6.Fn10928
func Fn10928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn10933 github.com/goccy/linuxwasm2go/p5.Fn10933
func Fn10933(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10935 github.com/goccy/linuxwasm2go/p2.Fn10935
func Fn10935(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int32
//go:linkname Fn10945 github.com/goccy/linuxwasm2go/p1.Fn10945
func Fn10945(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn11074 github.com/goccy/linuxwasm2go/p5.Fn11074
func Fn11074(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11075 github.com/goccy/linuxwasm2go/p5.Fn11075
func Fn11075(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11076 github.com/goccy/linuxwasm2go/p3.Fn11076
func Fn11076(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11167 github.com/goccy/linuxwasm2go/p5.Fn11167
func Fn11167(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn11189 github.com/goccy/linuxwasm2go/p6.Fn11189
func Fn11189(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11202 github.com/goccy/linuxwasm2go/p5.Fn11202
func Fn11202(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11210 github.com/goccy/linuxwasm2go/p6.Fn11210
func Fn11210(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11211 github.com/goccy/linuxwasm2go/p6.Fn11211
func Fn11211(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11215 github.com/goccy/linuxwasm2go/p5.Fn11215
func Fn11215(m *base.Module, l0 int64)
//go:linkname Fn11216 github.com/goccy/linuxwasm2go/p6.Fn11216
func Fn11216(m *base.Module, l0 int64)
//go:linkname Fn11217 github.com/goccy/linuxwasm2go/p6.Fn11217
func Fn11217(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11218 github.com/goccy/linuxwasm2go/p6.Fn11218
func Fn11218(m *base.Module, l0 int64) int32
//go:linkname Fn11221 github.com/goccy/linuxwasm2go/p6.Fn11221
func Fn11221(m *base.Module, l0 int64) int32
//go:linkname Fn11222 github.com/goccy/linuxwasm2go/p5.Fn11222
func Fn11222(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn11223 github.com/goccy/linuxwasm2go/p6.Fn11223
func Fn11223(m *base.Module, l0 int64)
//go:linkname Fn11232 github.com/goccy/linuxwasm2go/p6.Fn11232
func Fn11232(m *base.Module, l0 int64)
//go:linkname Fn11236 github.com/goccy/linuxwasm2go/p5.Fn11236
func Fn11236(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11237 github.com/goccy/linuxwasm2go/p5.Fn11237
func Fn11237(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11252 github.com/goccy/linuxwasm2go/p6.Fn11252
func Fn11252(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11256 github.com/goccy/linuxwasm2go/p3.Fn11256
func Fn11256(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn11275 github.com/goccy/linuxwasm2go/p0.Fn11275
func Fn11275(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11384 github.com/goccy/linuxwasm2go/p5.Fn11384
func Fn11384(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn11386 github.com/goccy/linuxwasm2go/p3.Fn11386
func Fn11386(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11390 github.com/goccy/linuxwasm2go/p0.Fn11390
func Fn11390(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11391 github.com/goccy/linuxwasm2go/p0.Fn11391
func Fn11391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11393 github.com/goccy/linuxwasm2go/p5.Fn11393
func Fn11393(m *base.Module, l0 int64)
//go:linkname Fn11394 github.com/goccy/linuxwasm2go/p3.Fn11394
func Fn11394(m *base.Module, l0 int64) int32
//go:linkname Fn11400 github.com/goccy/linuxwasm2go/p5.Fn11400
func Fn11400(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11424 github.com/goccy/linuxwasm2go/p3.Fn11424
func Fn11424(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int32
//go:linkname Fn11437 github.com/goccy/linuxwasm2go/p5.Fn11437
func Fn11437(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p6.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p6.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p5.Fn11470
func Fn11470(m *base.Module, l0 int64)
//go:linkname Fn11474 github.com/goccy/linuxwasm2go/p3.Fn11474
func Fn11474(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11493 github.com/goccy/linuxwasm2go/p6.Fn11493
func Fn11493(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11500 github.com/goccy/linuxwasm2go/p0.Fn11500
func Fn11500(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p5.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p0.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11515 github.com/goccy/linuxwasm2go/p3.Fn11515
func Fn11515(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p6.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11545 github.com/goccy/linuxwasm2go/p6.Fn11545
func Fn11545(m *base.Module, l0 int64) int64
//go:linkname Fn11547 github.com/goccy/linuxwasm2go/p3.Fn11547
func Fn11547(m *base.Module, l0 int64) int32
//go:linkname Fn11550 github.com/goccy/linuxwasm2go/p0.Fn11550
func Fn11550(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11573 github.com/goccy/linuxwasm2go/p3.Fn11573
func Fn11573(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11594 github.com/goccy/linuxwasm2go/p5.Fn11594
func Fn11594(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11598 github.com/goccy/linuxwasm2go/p6.Fn11598
func Fn11598(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11599 github.com/goccy/linuxwasm2go/p5.Fn11599
func Fn11599(m *base.Module, l0 int64, l1 int32, l2 int64) int32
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
//go:linkname Fn11632 github.com/goccy/linuxwasm2go/p5.Fn11632
func Fn11632(m *base.Module, l0 int64)
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p5.Fn11634
func Fn11634(m *base.Module, l0 int64) int32
//go:linkname Fn11635 github.com/goccy/linuxwasm2go/p6.Fn11635
func Fn11635(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11650 github.com/goccy/linuxwasm2go/p5.Fn11650
func Fn11650(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11670 github.com/goccy/linuxwasm2go/p3.Fn11670
func Fn11670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11671 github.com/goccy/linuxwasm2go/p5.Fn11671
func Fn11671(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p6.Fn11673
func Fn11673(m *base.Module, l0 int64)
//go:linkname Fn11686 github.com/goccy/linuxwasm2go/p5.Fn11686
func Fn11686(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11687 github.com/goccy/linuxwasm2go/p5.Fn11687
func Fn11687(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11697 github.com/goccy/linuxwasm2go/p6.Fn11697
func Fn11697(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11708 github.com/goccy/linuxwasm2go/p3.Fn11708
func Fn11708(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn11725 github.com/goccy/linuxwasm2go/p3.Fn11725
func Fn11725(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11738 github.com/goccy/linuxwasm2go/p2.Fn11738
func Fn11738(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11763 github.com/goccy/linuxwasm2go/p6.Fn11763
func Fn11763(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p5.Fn11784
func Fn11784(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11796 github.com/goccy/linuxwasm2go/p6.Fn11796
func Fn11796(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11824 github.com/goccy/linuxwasm2go/p2.Fn11824
func Fn11824(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn11857 github.com/goccy/linuxwasm2go/p3.Fn11857
func Fn11857(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64) int32
//go:linkname Fn11866 github.com/goccy/linuxwasm2go/p3.Fn11866
func Fn11866(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64, l11 int32) int32
//go:linkname Fn11915 github.com/goccy/linuxwasm2go/p3.Fn11915
func Fn11915(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12129 github.com/goccy/linuxwasm2go/p3.Fn12129
func Fn12129(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12222 github.com/goccy/linuxwasm2go/p6.Fn12222
func Fn12222(m *base.Module, l0 int64)
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p3.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12228 github.com/goccy/linuxwasm2go/p3.Fn12228
func Fn12228(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64)
//go:linkname Fn12229 github.com/goccy/linuxwasm2go/p3.Fn12229
func Fn12229(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12232 github.com/goccy/linuxwasm2go/p3.Fn12232
func Fn12232(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn12240 github.com/goccy/linuxwasm2go/p2.Fn12240
func Fn12240(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn12248 github.com/goccy/linuxwasm2go/p6.Fn12248
func Fn12248(m *base.Module, l0 int64)
//go:linkname Fn12274 github.com/goccy/linuxwasm2go/p3.Fn12274
func Fn12274(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12278 github.com/goccy/linuxwasm2go/p5.Fn12278
func Fn12278(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p2.Fn12284
func Fn12284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12300 github.com/goccy/linuxwasm2go/p3.Fn12300
func Fn12300(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12302 github.com/goccy/linuxwasm2go/p3.Fn12302
func Fn12302(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12309 github.com/goccy/linuxwasm2go/p6.Fn12309
func Fn12309(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12312 github.com/goccy/linuxwasm2go/p5.Fn12312
func Fn12312(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12326 github.com/goccy/linuxwasm2go/p3.Fn12326
func Fn12326(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64, l7 int32, l8 int64, l9 int32)
//go:linkname Fn12336 github.com/goccy/linuxwasm2go/p6.Fn12336
func Fn12336(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12337 github.com/goccy/linuxwasm2go/p5.Fn12337
func Fn12337(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn12340 github.com/goccy/linuxwasm2go/p5.Fn12340
func Fn12340(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn12343 github.com/goccy/linuxwasm2go/p6.Fn12343
func Fn12343(m *base.Module, l0 int64)
//go:linkname Fn12345 github.com/goccy/linuxwasm2go/p5.Fn12345
func Fn12345(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12348 github.com/goccy/linuxwasm2go/p6.Fn12348
func Fn12348(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn12363 github.com/goccy/linuxwasm2go/p6.Fn12363
func Fn12363(m *base.Module, l0 int64)
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p6.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12383 github.com/goccy/linuxwasm2go/p6.Fn12383
func Fn12383(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p5.Fn12432
func Fn12432(m *base.Module, l0 int64)
//go:linkname Fn12451 github.com/goccy/linuxwasm2go/p6.Fn12451
func Fn12451(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12453 github.com/goccy/linuxwasm2go/p5.Fn12453
func Fn12453(m *base.Module, l0 int64)
//go:linkname Fn12461 github.com/goccy/linuxwasm2go/p5.Fn12461
func Fn12461(m *base.Module, l0 int64)
//go:linkname Fn12479 github.com/goccy/linuxwasm2go/p5.Fn12479
func Fn12479(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12494 github.com/goccy/linuxwasm2go/p6.Fn12494
func Fn12494(m *base.Module, l0 int64)
//go:linkname Fn12499 github.com/goccy/linuxwasm2go/p5.Fn12499
func Fn12499(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12500 github.com/goccy/linuxwasm2go/p3.Fn12500
func Fn12500(m *base.Module, l0 int64)
//go:linkname Fn12501 github.com/goccy/linuxwasm2go/p5.Fn12501
func Fn12501(m *base.Module, l0 int64) int32
//go:linkname Fn12502 github.com/goccy/linuxwasm2go/p1.Fn12502
func Fn12502(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12503 github.com/goccy/linuxwasm2go/p6.Fn12503
func Fn12503(m *base.Module, l0 int64)
//go:linkname Fn12507 github.com/goccy/linuxwasm2go/p3.Fn12507
func Fn12507(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p2.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12579 github.com/goccy/linuxwasm2go/p3.Fn12579
func Fn12579(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12581 github.com/goccy/linuxwasm2go/p6.Fn12581
func Fn12581(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12594 github.com/goccy/linuxwasm2go/p3.Fn12594
func Fn12594(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12616 github.com/goccy/linuxwasm2go/p3.Fn12616
func Fn12616(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12661 github.com/goccy/linuxwasm2go/p3.Fn12661
func Fn12661(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn12689 github.com/goccy/linuxwasm2go/p2.Fn12689
func Fn12689(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12707 github.com/goccy/linuxwasm2go/p5.Fn12707
func Fn12707(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p2.Fn12723
func Fn12723(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12728 github.com/goccy/linuxwasm2go/p3.Fn12728
func Fn12728(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12736 github.com/goccy/linuxwasm2go/p6.Fn12736
func Fn12736(m *base.Module, l0 int64)
//go:linkname Fn12741 github.com/goccy/linuxwasm2go/p6.Fn12741
func Fn12741(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12744 github.com/goccy/linuxwasm2go/p3.Fn12744
func Fn12744(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32)
//go:linkname Fn12751 github.com/goccy/linuxwasm2go/p5.Fn12751
func Fn12751(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12755 github.com/goccy/linuxwasm2go/p5.Fn12755
func Fn12755(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12756 github.com/goccy/linuxwasm2go/p5.Fn12756
func Fn12756(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32
//go:linkname Fn12818 github.com/goccy/linuxwasm2go/p5.Fn12818
func Fn12818(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12824 github.com/goccy/linuxwasm2go/p3.Fn12824
func Fn12824(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn12834 github.com/goccy/linuxwasm2go/p3.Fn12834
func Fn12834(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn12838 github.com/goccy/linuxwasm2go/p6.Fn12838
func Fn12838(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12863 github.com/goccy/linuxwasm2go/p6.Fn12863
func Fn12863(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12895 github.com/goccy/linuxwasm2go/p3.Fn12895
func Fn12895(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12903 github.com/goccy/linuxwasm2go/p2.Fn12903
func Fn12903(m *base.Module, l0 int64) int64
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p3.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12910 github.com/goccy/linuxwasm2go/p3.Fn12910
func Fn12910(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p3.Fn12963
func Fn12963(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12965 github.com/goccy/linuxwasm2go/p2.Fn12965
func Fn12965(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12966 github.com/goccy/linuxwasm2go/p2.Fn12966
func Fn12966(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn13022 github.com/goccy/linuxwasm2go/p3.Fn13022
func Fn13022(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32) int32
//go:linkname Fn13105 github.com/goccy/linuxwasm2go/p3.Fn13105
func Fn13105(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn13224 github.com/goccy/linuxwasm2go/p6.Fn13224
func Fn13224(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13225 github.com/goccy/linuxwasm2go/p3.Fn13225
func Fn13225(m *base.Module, l0 int64)
//go:linkname Fn13229 github.com/goccy/linuxwasm2go/p6.Fn13229
func Fn13229(m *base.Module, l0 int64)
//go:linkname Fn13230 github.com/goccy/linuxwasm2go/p2.Fn13230
func Fn13230(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p5.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13242 github.com/goccy/linuxwasm2go/p6.Fn13242
func Fn13242(m *base.Module, l0 int64)
//go:linkname Fn13250 github.com/goccy/linuxwasm2go/p6.Fn13250
func Fn13250(m *base.Module, l0 int64)
//go:linkname Fn13262 github.com/goccy/linuxwasm2go/p6.Fn13262
func Fn13262(m *base.Module, l0 int64) int32
//go:linkname Fn13274 github.com/goccy/linuxwasm2go/p5.Fn13274
func Fn13274(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn13276 github.com/goccy/linuxwasm2go/p3.Fn13276
func Fn13276(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13277 github.com/goccy/linuxwasm2go/p6.Fn13277
func Fn13277(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn13389 github.com/goccy/linuxwasm2go/p3.Fn13389
func Fn13389(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13390 github.com/goccy/linuxwasm2go/p5.Fn13390
func Fn13390(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13411 github.com/goccy/linuxwasm2go/p5.Fn13411
func Fn13411(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn13413 github.com/goccy/linuxwasm2go/p5.Fn13413
func Fn13413(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13421 github.com/goccy/linuxwasm2go/p6.Fn13421
func Fn13421(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn13424 github.com/goccy/linuxwasm2go/p6.Fn13424
func Fn13424(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13434 github.com/goccy/linuxwasm2go/p6.Fn13434
func Fn13434(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13439 github.com/goccy/linuxwasm2go/p6.Fn13439
func Fn13439(m *base.Module, l0 int64)
//go:linkname Fn13440 github.com/goccy/linuxwasm2go/p6.Fn13440
func Fn13440(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13442 github.com/goccy/linuxwasm2go/p5.Fn13442
func Fn13442(m *base.Module, l0 int64)
//go:linkname Fn13459 github.com/goccy/linuxwasm2go/p5.Fn13459
func Fn13459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13464 github.com/goccy/linuxwasm2go/p6.Fn13464
func Fn13464(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13482 github.com/goccy/linuxwasm2go/p2.Fn13482
func Fn13482(m *base.Module, l0 int64)
//go:linkname Fn13485 github.com/goccy/linuxwasm2go/p3.Fn13485
func Fn13485(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13493 github.com/goccy/linuxwasm2go/p2.Fn13493
func Fn13493(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13494 github.com/goccy/linuxwasm2go/p5.Fn13494
func Fn13494(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13507 github.com/goccy/linuxwasm2go/p5.Fn13507
func Fn13507(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn13681 github.com/goccy/linuxwasm2go/p3.Fn13681
func Fn13681(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64, l10 int32, l11 int32, l12 int64)
//go:linkname Fn13705 github.com/goccy/linuxwasm2go/p6.Fn13705
func Fn13705(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13708 github.com/goccy/linuxwasm2go/p5.Fn13708
func Fn13708(m *base.Module, l0 int64) int32
//go:linkname Fn13723 github.com/goccy/linuxwasm2go/p5.Fn13723
func Fn13723(m *base.Module, l0 int64)
//go:linkname Fn13727 github.com/goccy/linuxwasm2go/p6.Fn13727
func Fn13727(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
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
//go:linkname Fn13961 github.com/goccy/linuxwasm2go/p5.Fn13961
func Fn13961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13964 github.com/goccy/linuxwasm2go/p5.Fn13964
func Fn13964(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p2.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13974 github.com/goccy/linuxwasm2go/p3.Fn13974
func Fn13974(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13989 github.com/goccy/linuxwasm2go/p3.Fn13989
func Fn13989(m *base.Module, l0 int64)
//go:linkname Fn14012 github.com/goccy/linuxwasm2go/p3.Fn14012
func Fn14012(m *base.Module, l0 int64)
//go:linkname Fn14050 github.com/goccy/linuxwasm2go/p6.Fn14050
func Fn14050(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p2.Fn14051
func Fn14051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p6.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p6.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14088 github.com/goccy/linuxwasm2go/p3.Fn14088
func Fn14088(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14089 github.com/goccy/linuxwasm2go/p6.Fn14089
func Fn14089(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p6.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14093 github.com/goccy/linuxwasm2go/p6.Fn14093
func Fn14093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn14094 github.com/goccy/linuxwasm2go/p5.Fn14094
func Fn14094(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn14095 github.com/goccy/linuxwasm2go/p6.Fn14095
func Fn14095(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn14096 github.com/goccy/linuxwasm2go/p6.Fn14096
func Fn14096(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn14104 github.com/goccy/linuxwasm2go/p6.Fn14104
func Fn14104(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14105 github.com/goccy/linuxwasm2go/p6.Fn14105
func Fn14105(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14107 github.com/goccy/linuxwasm2go/p6.Fn14107
func Fn14107(m *base.Module, l0 int64)
//go:linkname Fn14113 github.com/goccy/linuxwasm2go/p5.Fn14113
func Fn14113(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14119 github.com/goccy/linuxwasm2go/p6.Fn14119
func Fn14119(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p6.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14140 github.com/goccy/linuxwasm2go/p6.Fn14140
func Fn14140(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14141 github.com/goccy/linuxwasm2go/p6.Fn14141
func Fn14141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p6.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14144 github.com/goccy/linuxwasm2go/p3.Fn14144
func Fn14144(m *base.Module, l0 int64) int32
//go:linkname Fn14147 github.com/goccy/linuxwasm2go/p5.Fn14147
func Fn14147(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14176 github.com/goccy/linuxwasm2go/p5.Fn14176
func Fn14176(m *base.Module, l0 int64)
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p6.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p3.Fn14187
func Fn14187(m *base.Module, l0 int64) int32
//go:linkname Fn14190 github.com/goccy/linuxwasm2go/p1.Fn14190
func Fn14190(m *base.Module, l0 int64) int32
//go:linkname Fn14192 github.com/goccy/linuxwasm2go/p2.Fn14192
func Fn14192(m *base.Module, l0 int64) int32
//go:linkname Fn14194 github.com/goccy/linuxwasm2go/p3.Fn14194
func Fn14194(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14221 github.com/goccy/linuxwasm2go/p6.Fn14221
func Fn14221(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn14243 github.com/goccy/linuxwasm2go/p3.Fn14243
func Fn14243(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14255 github.com/goccy/linuxwasm2go/p5.Fn14255
func Fn14255(m *base.Module, l0 int64)
//go:linkname Fn14256 github.com/goccy/linuxwasm2go/p6.Fn14256
func Fn14256(m *base.Module, l0 int64)
//go:linkname Fn14259 github.com/goccy/linuxwasm2go/p2.Fn14259
func Fn14259(m *base.Module, l0 int64) int32
//go:linkname Fn14274 github.com/goccy/linuxwasm2go/p5.Fn14274
func Fn14274(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14285 github.com/goccy/linuxwasm2go/p6.Fn14285
func Fn14285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14286 github.com/goccy/linuxwasm2go/p6.Fn14286
func Fn14286(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn14293 github.com/goccy/linuxwasm2go/p5.Fn14293
func Fn14293(m *base.Module, l0 int64) int32
//go:linkname Fn14298 github.com/goccy/linuxwasm2go/p6.Fn14298
func Fn14298(m *base.Module, l0 int64) int64
//go:linkname Fn14299 github.com/goccy/linuxwasm2go/p6.Fn14299
func Fn14299(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14305 github.com/goccy/linuxwasm2go/p3.Fn14305
func Fn14305(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14306 github.com/goccy/linuxwasm2go/p6.Fn14306
func Fn14306(m *base.Module, l0 int64)
//go:linkname Fn14307 github.com/goccy/linuxwasm2go/p2.Fn14307
func Fn14307(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p2.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14329 github.com/goccy/linuxwasm2go/p6.Fn14329
func Fn14329(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn14348 github.com/goccy/linuxwasm2go/p5.Fn14348
func Fn14348(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn14379 github.com/goccy/linuxwasm2go/p6.Fn14379
func Fn14379(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14388 github.com/goccy/linuxwasm2go/p3.Fn14388
func Fn14388(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn14442 github.com/goccy/linuxwasm2go/p5.Fn14442
func Fn14442(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14445 github.com/goccy/linuxwasm2go/p5.Fn14445
func Fn14445(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p0.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p0.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14455 github.com/goccy/linuxwasm2go/p6.Fn14455
func Fn14455(m *base.Module, l0 int64)
//go:linkname Fn14456 github.com/goccy/linuxwasm2go/p5.Fn14456
func Fn14456(m *base.Module, l0 int64) int64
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
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p3.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14482 github.com/goccy/linuxwasm2go/p6.Fn14482
func Fn14482(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14484 github.com/goccy/linuxwasm2go/p6.Fn14484
func Fn14484(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14490 github.com/goccy/linuxwasm2go/p3.Fn14490
func Fn14490(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14493 github.com/goccy/linuxwasm2go/p0.Fn14493
func Fn14493(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14494 github.com/goccy/linuxwasm2go/p0.Fn14494
func Fn14494(m *base.Module, l0 int64)
//go:linkname Fn14496 github.com/goccy/linuxwasm2go/p5.Fn14496
func Fn14496(m *base.Module, l0 int64) int64
//go:linkname Fn14499 github.com/goccy/linuxwasm2go/p3.Fn14499
func Fn14499(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14512 github.com/goccy/linuxwasm2go/p0.Fn14512
func Fn14512(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14515 github.com/goccy/linuxwasm2go/p0.Fn14515
func Fn14515(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14516 github.com/goccy/linuxwasm2go/p0.Fn14516
func Fn14516(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14517 github.com/goccy/linuxwasm2go/p0.Fn14517
func Fn14517(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p5.Fn14518
func Fn14518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p0.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p0.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14529 github.com/goccy/linuxwasm2go/p0.Fn14529
func Fn14529(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14536 github.com/goccy/linuxwasm2go/p0.Fn14536
func Fn14536(m *base.Module, l0 int64)
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p5.Fn14538
func Fn14538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p5.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14542 github.com/goccy/linuxwasm2go/p6.Fn14542
func Fn14542(m *base.Module, l0 int32)
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p0.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p0.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14547 github.com/goccy/linuxwasm2go/p3.Fn14547
func Fn14547(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p3.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14550 github.com/goccy/linuxwasm2go/p6.Fn14550
func Fn14550(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14552 github.com/goccy/linuxwasm2go/p6.Fn14552
func Fn14552(m *base.Module, l0 int64) int64
//go:linkname Fn14553 github.com/goccy/linuxwasm2go/p6.Fn14553
func Fn14553(m *base.Module, l0 int64) int64
//go:linkname Fn14555 github.com/goccy/linuxwasm2go/p6.Fn14555
func Fn14555(m *base.Module, l0 int64) int64
//go:linkname Fn14556 github.com/goccy/linuxwasm2go/p6.Fn14556
func Fn14556(m *base.Module, l0 int64) int64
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
//go:linkname Fn14588 github.com/goccy/linuxwasm2go/p0.Fn14588
func Fn14588(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14590 github.com/goccy/linuxwasm2go/p6.Fn14590
func Fn14590(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14593 github.com/goccy/linuxwasm2go/p5.Fn14593
func Fn14593(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p0.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14602 github.com/goccy/linuxwasm2go/p3.Fn14602
func Fn14602(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn14607 github.com/goccy/linuxwasm2go/p0.Fn14607
func Fn14607(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p0.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14609 github.com/goccy/linuxwasm2go/p0.Fn14609
func Fn14609(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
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
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p5.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14635 github.com/goccy/linuxwasm2go/p0.Fn14635
func Fn14635(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p0.Fn14637
func Fn14637(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14640 github.com/goccy/linuxwasm2go/p6.Fn14640
func Fn14640(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p6.Fn14643
func Fn14643(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p5.Fn14645
func Fn14645(m *base.Module, l0 int64)
//go:linkname Fn14647 github.com/goccy/linuxwasm2go/p6.Fn14647
func Fn14647(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn15674 github.com/goccy/linuxwasm2go/p0.Fn15674
func Fn15674(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15687 github.com/goccy/linuxwasm2go/p1.Fn15687
func Fn15687(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15689 github.com/goccy/linuxwasm2go/p1.Fn15689
func Fn15689(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15733 github.com/goccy/linuxwasm2go/p3.Fn15733
func Fn15733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn15735 github.com/goccy/linuxwasm2go/p3.Fn15735
func Fn15735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15753 github.com/goccy/linuxwasm2go/p3.Fn15753
func Fn15753(m *base.Module, l0 int64, l1 int32, l2 int32) int32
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
//go:linkname Fn15811 github.com/goccy/linuxwasm2go/p2.Fn15811
func Fn15811(m *base.Module, l0 int64)
//go:linkname Fn15819 github.com/goccy/linuxwasm2go/p6.Fn15819
func Fn15819(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15823 github.com/goccy/linuxwasm2go/p2.Fn15823
func Fn15823(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15839 github.com/goccy/linuxwasm2go/p1.Fn15839
func Fn15839(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15874 github.com/goccy/linuxwasm2go/p3.Fn15874
func Fn15874(m *base.Module, l0 int64, l1 int32)
