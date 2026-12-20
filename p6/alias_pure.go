//go:build !arm64 && (!amd64 || !amd64.v2)

package p6

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p0.Fn150
func Fn150(m *base.Module)
//go:linkname Fn163 github.com/goccy/linuxwasm2go/p0.Fn163
func Fn163(m *base.Module, l0 int64)
//go:linkname Fn181 github.com/goccy/linuxwasm2go/p0.Fn181
func Fn181(m *base.Module, l0 int64)
//go:linkname Fn201 github.com/goccy/linuxwasm2go/p0.Fn201
func Fn201(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p0.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p0.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p0.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p0.Fn226
func Fn226(m *base.Module, l0 int64)
//go:linkname Fn239 github.com/goccy/linuxwasm2go/p1.Fn239
func Fn239(m *base.Module, l0 int64) int32
//go:linkname Fn245 github.com/goccy/linuxwasm2go/p3.Fn245
func Fn245(m *base.Module, l0 int64) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p0.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p0.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn276 github.com/goccy/linuxwasm2go/p4.Fn276
func Fn276(m *base.Module, l0 int32, l1 int32, l2 int64) int32
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p4.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn279 github.com/goccy/linuxwasm2go/p5.Fn279
func Fn279(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p0.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn288 github.com/goccy/linuxwasm2go/p0.Fn288
func Fn288(m *base.Module, l0 int64)
//go:linkname Fn297 github.com/goccy/linuxwasm2go/p0.Fn297
func Fn297(m *base.Module, l0 int64) int64
//go:linkname Fn303 github.com/goccy/linuxwasm2go/p0.Fn303
func Fn303(m *base.Module)
//go:linkname Fn304 github.com/goccy/linuxwasm2go/p0.Fn304
func Fn304(m *base.Module, l0 int32)
//go:linkname Fn305 github.com/goccy/linuxwasm2go/p0.Fn305
func Fn305(m *base.Module, l0 int32)
//go:linkname Fn311 github.com/goccy/linuxwasm2go/p5.Fn311
func Fn311(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn329 github.com/goccy/linuxwasm2go/p5.Fn329
func Fn329(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn335 github.com/goccy/linuxwasm2go/p3.Fn335
func Fn335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn356 github.com/goccy/linuxwasm2go/p0.Fn356
func Fn356(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p0.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn360 github.com/goccy/linuxwasm2go/p0.Fn360
func Fn360(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p5.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn372 github.com/goccy/linuxwasm2go/p0.Fn372
func Fn372(m *base.Module, l0 int64)
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p0.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn394 github.com/goccy/linuxwasm2go/p0.Fn394
func Fn394(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn395 github.com/goccy/linuxwasm2go/p0.Fn395
func Fn395(m *base.Module, l0 int64) int32
//go:linkname Fn397 github.com/goccy/linuxwasm2go/p0.Fn397
func Fn397(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p0.Fn398
func Fn398(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p0.Fn402
func Fn402(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p0.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn407 github.com/goccy/linuxwasm2go/p0.Fn407
func Fn407(m *base.Module, l0 int64)
//go:linkname Fn419 github.com/goccy/linuxwasm2go/p0.Fn419
func Fn419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn475 github.com/goccy/linuxwasm2go/p5.Fn475
func Fn475(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn477 github.com/goccy/linuxwasm2go/p0.Fn477
func Fn477(m *base.Module, l0 int64, l1 int32, l2 int64)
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
//go:linkname Fn521 github.com/goccy/linuxwasm2go/p0.Fn521
func Fn521(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn524 github.com/goccy/linuxwasm2go/p0.Fn524
func Fn524(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn525 github.com/goccy/linuxwasm2go/p0.Fn525
func Fn525(m *base.Module, l0 int64)
//go:linkname Fn526 github.com/goccy/linuxwasm2go/p0.Fn526
func Fn526(m *base.Module, l0 int64)
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p2.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p4.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn542 github.com/goccy/linuxwasm2go/p3.Fn542
func Fn542(m *base.Module, l0 int64)
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p4.Fn565
func Fn565(m *base.Module, l0 int64)
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p0.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn611 github.com/goccy/linuxwasm2go/p0.Fn611
func Fn611(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn613 github.com/goccy/linuxwasm2go/p0.Fn613
func Fn613(m *base.Module, l0 int32) int64
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p0.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p0.Fn627
func Fn627(m *base.Module)
//go:linkname Fn629 github.com/goccy/linuxwasm2go/p4.Fn629
func Fn629(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) int64
//go:linkname Fn674 github.com/goccy/linuxwasm2go/p0.Fn674
func Fn674(m *base.Module, l0 int64) int64
//go:linkname Fn676 github.com/goccy/linuxwasm2go/p5.Fn676
func Fn676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p4.Fn703
func Fn703(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p5.Fn704
func Fn704(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn710 github.com/goccy/linuxwasm2go/p0.Fn710
func Fn710(m *base.Module, l0 int64)
//go:linkname Fn718 github.com/goccy/linuxwasm2go/p5.Fn718
func Fn718(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn721 github.com/goccy/linuxwasm2go/p0.Fn721
func Fn721(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn728 github.com/goccy/linuxwasm2go/p0.Fn728
func Fn728(m *base.Module, l0 int64)
//go:linkname Fn729 github.com/goccy/linuxwasm2go/p0.Fn729
func Fn729(m *base.Module, l0 int64)
//go:linkname Fn731 github.com/goccy/linuxwasm2go/p0.Fn731
func Fn731(m *base.Module, l0 int64) int64
//go:linkname Fn735 github.com/goccy/linuxwasm2go/p4.Fn735
func Fn735(m *base.Module, l0 int64) int32
//go:linkname Fn742 github.com/goccy/linuxwasm2go/p4.Fn742
func Fn742(m *base.Module)
//go:linkname Fn757 github.com/goccy/linuxwasm2go/p5.Fn757
func Fn757(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn760 github.com/goccy/linuxwasm2go/p5.Fn760
func Fn760(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn763 github.com/goccy/linuxwasm2go/p4.Fn763
func Fn763(m *base.Module, l0 int64) int32
//go:linkname Fn767 github.com/goccy/linuxwasm2go/p0.Fn767
func Fn767(m *base.Module, l0 int64)
//go:linkname Fn769 github.com/goccy/linuxwasm2go/p0.Fn769
func Fn769(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn772 github.com/goccy/linuxwasm2go/p0.Fn772
func Fn772(m *base.Module, l0 int64)
//go:linkname Fn787 github.com/goccy/linuxwasm2go/p0.Fn787
func Fn787(m *base.Module, l0 int64)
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
//go:linkname Fn795 github.com/goccy/linuxwasm2go/p0.Fn795
func Fn795(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn796 github.com/goccy/linuxwasm2go/p0.Fn796
func Fn796(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn797 github.com/goccy/linuxwasm2go/p0.Fn797
func Fn797(m *base.Module, l0 int64, l1 int64, l2 int32)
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
//go:linkname Fn814 github.com/goccy/linuxwasm2go/p0.Fn814
func Fn814(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn820 github.com/goccy/linuxwasm2go/p0.Fn820
func Fn820(m *base.Module, l0 int64) int64
//go:linkname Fn822 github.com/goccy/linuxwasm2go/p0.Fn822
func Fn822(m *base.Module, l0 int32)
//go:linkname Fn825 github.com/goccy/linuxwasm2go/p0.Fn825
func Fn825(m *base.Module) int32
//go:linkname Fn829 github.com/goccy/linuxwasm2go/p0.Fn829
func Fn829(m *base.Module, l0 int32)
//go:linkname Fn837 github.com/goccy/linuxwasm2go/p0.Fn837
func Fn837(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn838 github.com/goccy/linuxwasm2go/p0.Fn838
func Fn838(m *base.Module)
//go:linkname Fn840 github.com/goccy/linuxwasm2go/p3.Fn840
func Fn840(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn842 github.com/goccy/linuxwasm2go/p0.Fn842
func Fn842(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn845 github.com/goccy/linuxwasm2go/p4.Fn845
func Fn845(m *base.Module, l0 int32)
//go:linkname Fn847 github.com/goccy/linuxwasm2go/p4.Fn847
func Fn847(m *base.Module, l0 int32)
//go:linkname Fn855 github.com/goccy/linuxwasm2go/p5.Fn855
func Fn855(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn872 github.com/goccy/linuxwasm2go/p0.Fn872
func Fn872(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn882 github.com/goccy/linuxwasm2go/p4.Fn882
func Fn882(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn891 github.com/goccy/linuxwasm2go/p0.Fn891
func Fn891(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn909 github.com/goccy/linuxwasm2go/p4.Fn909
func Fn909(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn913 github.com/goccy/linuxwasm2go/p4.Fn913
func Fn913(m *base.Module, l0 int64) int32
//go:linkname Fn918 github.com/goccy/linuxwasm2go/p5.Fn918
func Fn918(m *base.Module, l0 int64) int64
//go:linkname Fn927 github.com/goccy/linuxwasm2go/p4.Fn927
func Fn927(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn933 github.com/goccy/linuxwasm2go/p4.Fn933
func Fn933(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn934 github.com/goccy/linuxwasm2go/p0.Fn934
func Fn934(m *base.Module, l0 int64)
//go:linkname Fn935 github.com/goccy/linuxwasm2go/p0.Fn935
func Fn935(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn944 github.com/goccy/linuxwasm2go/p0.Fn944
func Fn944(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn970 github.com/goccy/linuxwasm2go/p5.Fn970
func Fn970(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn971 github.com/goccy/linuxwasm2go/p5.Fn971
func Fn971(m *base.Module, l0 int64) int64
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p2.Fn984
func Fn984(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1012 github.com/goccy/linuxwasm2go/p0.Fn1012
func Fn1012(m *base.Module, l0 int64)
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p0.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p0.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1017 github.com/goccy/linuxwasm2go/p0.Fn1017
func Fn1017(m *base.Module, l0 int64)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p4.Fn1031
func Fn1031(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1033 github.com/goccy/linuxwasm2go/p4.Fn1033
func Fn1033(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn1050 github.com/goccy/linuxwasm2go/p5.Fn1050
func Fn1050(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1079 github.com/goccy/linuxwasm2go/p0.Fn1079
func Fn1079(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1080 github.com/goccy/linuxwasm2go/p0.Fn1080
func Fn1080(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32)
//go:linkname Fn1081 github.com/goccy/linuxwasm2go/p4.Fn1081
func Fn1081(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1082 github.com/goccy/linuxwasm2go/p5.Fn1082
func Fn1082(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1087 github.com/goccy/linuxwasm2go/p4.Fn1087
func Fn1087(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1090 github.com/goccy/linuxwasm2go/p3.Fn1090
func Fn1090(m *base.Module, l0 int64) int32
//go:linkname Fn1091 github.com/goccy/linuxwasm2go/p4.Fn1091
func Fn1091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn1092 github.com/goccy/linuxwasm2go/p4.Fn1092
func Fn1092(m *base.Module, l0 int64)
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
//go:linkname Fn1121 github.com/goccy/linuxwasm2go/p0.Fn1121
func Fn1121(m *base.Module, l0 int64) int32
//go:linkname Fn1124 github.com/goccy/linuxwasm2go/p2.Fn1124
func Fn1124(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn1126 github.com/goccy/linuxwasm2go/p0.Fn1126
func Fn1126(m *base.Module)
//go:linkname Fn1128 github.com/goccy/linuxwasm2go/p0.Fn1128
func Fn1128(m *base.Module)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p0.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p0.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1133 github.com/goccy/linuxwasm2go/p0.Fn1133
func Fn1133(m *base.Module, l0 int64) int32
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
//go:linkname Fn1143 github.com/goccy/linuxwasm2go/p0.Fn1143
func Fn1143(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1146 github.com/goccy/linuxwasm2go/p0.Fn1146
func Fn1146(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1148 github.com/goccy/linuxwasm2go/p5.Fn1148
func Fn1148(m *base.Module, l0 int64)
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p0.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p0.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1168 github.com/goccy/linuxwasm2go/p0.Fn1168
func Fn1168(m *base.Module, l0 int32)
//go:linkname Fn1180 github.com/goccy/linuxwasm2go/p2.Fn1180
func Fn1180(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1183 github.com/goccy/linuxwasm2go/p0.Fn1183
func Fn1183(m *base.Module, l0 int64)
//go:linkname Fn1184 github.com/goccy/linuxwasm2go/p0.Fn1184
func Fn1184(m *base.Module)
//go:linkname Fn1185 github.com/goccy/linuxwasm2go/p0.Fn1185
func Fn1185(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1186 github.com/goccy/linuxwasm2go/p0.Fn1186
func Fn1186(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p0.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1201 github.com/goccy/linuxwasm2go/p2.Fn1201
func Fn1201(m *base.Module, l0 int64)
//go:linkname Fn1203 github.com/goccy/linuxwasm2go/p4.Fn1203
func Fn1203(m *base.Module, l0 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p0.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1221 github.com/goccy/linuxwasm2go/p0.Fn1221
func Fn1221(m *base.Module)
//go:linkname Fn1222 github.com/goccy/linuxwasm2go/p5.Fn1222
func Fn1222(m *base.Module, l0 int64) int32
//go:linkname Fn1228 github.com/goccy/linuxwasm2go/p0.Fn1228
func Fn1228(m *base.Module)
//go:linkname Fn1229 github.com/goccy/linuxwasm2go/p0.Fn1229
func Fn1229(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1230 github.com/goccy/linuxwasm2go/p5.Fn1230
func Fn1230(m *base.Module, l0 int64)
//go:linkname Fn1238 github.com/goccy/linuxwasm2go/p0.Fn1238
func Fn1238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn1241 github.com/goccy/linuxwasm2go/p5.Fn1241
func Fn1241(m *base.Module, l0 int64) int64
//go:linkname Fn1242 github.com/goccy/linuxwasm2go/p0.Fn1242
func Fn1242(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1257 github.com/goccy/linuxwasm2go/p5.Fn1257
func Fn1257(m *base.Module, l0 int64)
//go:linkname Fn1258 github.com/goccy/linuxwasm2go/p3.Fn1258
func Fn1258(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1259 github.com/goccy/linuxwasm2go/p2.Fn1259
func Fn1259(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn1290 github.com/goccy/linuxwasm2go/p5.Fn1290
func Fn1290(m *base.Module, l0 int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p0.Fn1297
func Fn1297(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1299 github.com/goccy/linuxwasm2go/p5.Fn1299
func Fn1299(m *base.Module, l0 int64)
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p5.Fn1300
func Fn1300(m *base.Module)
//go:linkname Fn1302 github.com/goccy/linuxwasm2go/p0.Fn1302
func Fn1302(m *base.Module)
//go:linkname Fn1307 github.com/goccy/linuxwasm2go/p4.Fn1307
func Fn1307(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn1311 github.com/goccy/linuxwasm2go/p5.Fn1311
func Fn1311(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn1323 github.com/goccy/linuxwasm2go/p4.Fn1323
func Fn1323(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1324 github.com/goccy/linuxwasm2go/p4.Fn1324
func Fn1324(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p4.Fn1326
func Fn1326(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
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
//go:linkname Fn1364 github.com/goccy/linuxwasm2go/p0.Fn1364
func Fn1364(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1365 github.com/goccy/linuxwasm2go/p5.Fn1365
func Fn1365(m *base.Module, l0 int64) int32
//go:linkname Fn1366 github.com/goccy/linuxwasm2go/p5.Fn1366
func Fn1366(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1367 github.com/goccy/linuxwasm2go/p0.Fn1367
func Fn1367(m *base.Module, l0 int64) int32
//go:linkname Fn1373 github.com/goccy/linuxwasm2go/p4.Fn1373
func Fn1373(m *base.Module, l0 int32)
//go:linkname Fn1376 github.com/goccy/linuxwasm2go/p5.Fn1376
func Fn1376(m *base.Module, l0 int64) int64
//go:linkname Fn1379 github.com/goccy/linuxwasm2go/p4.Fn1379
func Fn1379(m *base.Module)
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
//go:linkname Fn1396 github.com/goccy/linuxwasm2go/p0.Fn1396
func Fn1396(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1397 github.com/goccy/linuxwasm2go/p0.Fn1397
func Fn1397(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn1400 github.com/goccy/linuxwasm2go/p5.Fn1400
func Fn1400(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p0.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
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
//go:linkname Fn1428 github.com/goccy/linuxwasm2go/p0.Fn1428
func Fn1428(m *base.Module, l0 int64)
//go:linkname Fn1429 github.com/goccy/linuxwasm2go/p3.Fn1429
func Fn1429(m *base.Module, l0 int32)
//go:linkname Fn1432 github.com/goccy/linuxwasm2go/p5.Fn1432
func Fn1432(m *base.Module, l0 int64)
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p5.Fn1441
func Fn1441(m *base.Module) int64
//go:linkname Fn1443 github.com/goccy/linuxwasm2go/p2.Fn1443
func Fn1443(m *base.Module, l0 int64) int32
//go:linkname Fn1454 github.com/goccy/linuxwasm2go/p4.Fn1454
func Fn1454(m *base.Module, l0 int32)
//go:linkname Fn1455 github.com/goccy/linuxwasm2go/p3.Fn1455
func Fn1455(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1489 github.com/goccy/linuxwasm2go/p0.Fn1489
func Fn1489(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn1490 github.com/goccy/linuxwasm2go/p0.Fn1490
func Fn1490(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn1491 github.com/goccy/linuxwasm2go/p0.Fn1491
func Fn1491(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1519 github.com/goccy/linuxwasm2go/p3.Fn1519
func Fn1519(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn1528 github.com/goccy/linuxwasm2go/p0.Fn1528
func Fn1528(m *base.Module, l0 int64)
//go:linkname Fn1571 github.com/goccy/linuxwasm2go/p4.Fn1571
func Fn1571(m *base.Module, l0 int32, l1 int32, l2 int64) int32
//go:linkname Fn1597 github.com/goccy/linuxwasm2go/p0.Fn1597
func Fn1597(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1598 github.com/goccy/linuxwasm2go/p0.Fn1598
func Fn1598(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1600 github.com/goccy/linuxwasm2go/p5.Fn1600
func Fn1600(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1616 github.com/goccy/linuxwasm2go/p0.Fn1616
func Fn1616(m *base.Module, l0 int64)
//go:linkname Fn1624 github.com/goccy/linuxwasm2go/p4.Fn1624
func Fn1624(m *base.Module, l0 int64) int32
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p0.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1674 github.com/goccy/linuxwasm2go/p0.Fn1674
func Fn1674(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p0.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1685 github.com/goccy/linuxwasm2go/p4.Fn1685
func Fn1685(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1706 github.com/goccy/linuxwasm2go/p3.Fn1706
func Fn1706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1716 github.com/goccy/linuxwasm2go/p4.Fn1716
func Fn1716(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1717 github.com/goccy/linuxwasm2go/p5.Fn1717
func Fn1717(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn1724 github.com/goccy/linuxwasm2go/p4.Fn1724
func Fn1724(m *base.Module, l0 int64)
//go:linkname Fn1728 github.com/goccy/linuxwasm2go/p3.Fn1728
func Fn1728(m *base.Module, l0 int64) int32
//go:linkname Fn1763 github.com/goccy/linuxwasm2go/p4.Fn1763
func Fn1763(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1766 github.com/goccy/linuxwasm2go/p5.Fn1766
func Fn1766(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1787 github.com/goccy/linuxwasm2go/p5.Fn1787
func Fn1787(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn1801 github.com/goccy/linuxwasm2go/p0.Fn1801
func Fn1801(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1875 github.com/goccy/linuxwasm2go/p2.Fn1875
func Fn1875(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p0.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1903 github.com/goccy/linuxwasm2go/p2.Fn1903
func Fn1903(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn1925 github.com/goccy/linuxwasm2go/p0.Fn1925
func Fn1925(m *base.Module, l0 int64)
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p0.Fn1930
func Fn1930(m *base.Module, l0 int64)
//go:linkname Fn1935 github.com/goccy/linuxwasm2go/p1.Fn1935
func Fn1935(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1969 github.com/goccy/linuxwasm2go/p0.Fn1969
func Fn1969(m *base.Module, l0 int64)
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p0.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p5.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1982 github.com/goccy/linuxwasm2go/p0.Fn1982
func Fn1982(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1983 github.com/goccy/linuxwasm2go/p5.Fn1983
func Fn1983(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1984 github.com/goccy/linuxwasm2go/p0.Fn1984
func Fn1984(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p0.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p0.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1992 github.com/goccy/linuxwasm2go/p0.Fn1992
func Fn1992(m *base.Module, l0 int64)
//go:linkname Fn1993 github.com/goccy/linuxwasm2go/p0.Fn1993
func Fn1993(m *base.Module, l0 int64)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p0.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn1999 github.com/goccy/linuxwasm2go/p3.Fn1999
func Fn1999(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2006 github.com/goccy/linuxwasm2go/p5.Fn2006
func Fn2006(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2008 github.com/goccy/linuxwasm2go/p4.Fn2008
func Fn2008(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2009 github.com/goccy/linuxwasm2go/p3.Fn2009
func Fn2009(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p4.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2019 github.com/goccy/linuxwasm2go/p5.Fn2019
func Fn2019(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn2045 github.com/goccy/linuxwasm2go/p0.Fn2045
func Fn2045(m *base.Module, l0 int64) int32
//go:linkname Fn2051 github.com/goccy/linuxwasm2go/p4.Fn2051
func Fn2051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2059 github.com/goccy/linuxwasm2go/p0.Fn2059
func Fn2059(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2061 github.com/goccy/linuxwasm2go/p0.Fn2061
func Fn2061(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2066 github.com/goccy/linuxwasm2go/p4.Fn2066
func Fn2066(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2067 github.com/goccy/linuxwasm2go/p0.Fn2067
func Fn2067(m *base.Module, l0 int64) int32
//go:linkname Fn2068 github.com/goccy/linuxwasm2go/p0.Fn2068
func Fn2068(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2070 github.com/goccy/linuxwasm2go/p4.Fn2070
func Fn2070(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn2073 github.com/goccy/linuxwasm2go/p5.Fn2073
func Fn2073(m *base.Module, l0 int64) int32
//go:linkname Fn2077 github.com/goccy/linuxwasm2go/p0.Fn2077
func Fn2077(m *base.Module, l0 int64)
//go:linkname Fn2092 github.com/goccy/linuxwasm2go/p4.Fn2092
func Fn2092(m *base.Module, l0 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p0.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p0.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p0.Fn2102
func Fn2102(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2103 github.com/goccy/linuxwasm2go/p0.Fn2103
func Fn2103(m *base.Module, l0 int64)
//go:linkname Fn2108 github.com/goccy/linuxwasm2go/p0.Fn2108
func Fn2108(m *base.Module)
//go:linkname Fn2112 github.com/goccy/linuxwasm2go/p0.Fn2112
func Fn2112(m *base.Module)
//go:linkname Fn2114 github.com/goccy/linuxwasm2go/p0.Fn2114
func Fn2114(m *base.Module, l0 int64)
//go:linkname Fn2117 github.com/goccy/linuxwasm2go/p0.Fn2117
func Fn2117(m *base.Module, l0 int64)
//go:linkname Fn2120 github.com/goccy/linuxwasm2go/p0.Fn2120
func Fn2120(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2124 github.com/goccy/linuxwasm2go/p4.Fn2124
func Fn2124(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p4.Fn2128
func Fn2128(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2131 github.com/goccy/linuxwasm2go/p0.Fn2131
func Fn2131(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2132 github.com/goccy/linuxwasm2go/p0.Fn2132
func Fn2132(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2138 github.com/goccy/linuxwasm2go/p0.Fn2138
func Fn2138(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2146 github.com/goccy/linuxwasm2go/p2.Fn2146
func Fn2146(m *base.Module, l0 int64) int32
//go:linkname Fn2148 github.com/goccy/linuxwasm2go/p3.Fn2148
func Fn2148(m *base.Module, l0 int64)
//go:linkname Fn2153 github.com/goccy/linuxwasm2go/p0.Fn2153
func Fn2153(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2169 github.com/goccy/linuxwasm2go/p3.Fn2169
func Fn2169(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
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
//go:linkname Fn2255 github.com/goccy/linuxwasm2go/p5.Fn2255
func Fn2255(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2277 github.com/goccy/linuxwasm2go/p3.Fn2277
func Fn2277(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2280 github.com/goccy/linuxwasm2go/p4.Fn2280
func Fn2280(m *base.Module, l0 int64) int32
//go:linkname Fn2283 github.com/goccy/linuxwasm2go/p5.Fn2283
func Fn2283(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2309 github.com/goccy/linuxwasm2go/p3.Fn2309
func Fn2309(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64, l7 int64, l8 int64) int64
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
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p0.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2351 github.com/goccy/linuxwasm2go/p0.Fn2351
func Fn2351(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2355 github.com/goccy/linuxwasm2go/p3.Fn2355
func Fn2355(m *base.Module, l0 int64) int32
//go:linkname Fn2364 github.com/goccy/linuxwasm2go/p0.Fn2364
func Fn2364(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn2369 github.com/goccy/linuxwasm2go/p5.Fn2369
func Fn2369(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2379 github.com/goccy/linuxwasm2go/p5.Fn2379
func Fn2379(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2393 github.com/goccy/linuxwasm2go/p0.Fn2393
func Fn2393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2398 github.com/goccy/linuxwasm2go/p0.Fn2398
func Fn2398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2399 github.com/goccy/linuxwasm2go/p5.Fn2399
func Fn2399(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2401 github.com/goccy/linuxwasm2go/p4.Fn2401
func Fn2401(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn2404 github.com/goccy/linuxwasm2go/p0.Fn2404
func Fn2404(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn2417 github.com/goccy/linuxwasm2go/p0.Fn2417
func Fn2417(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p0.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p0.Fn2421
func Fn2421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2423 github.com/goccy/linuxwasm2go/p0.Fn2423
func Fn2423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2428 github.com/goccy/linuxwasm2go/p4.Fn2428
func Fn2428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2429 github.com/goccy/linuxwasm2go/p5.Fn2429
func Fn2429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2434 github.com/goccy/linuxwasm2go/p4.Fn2434
func Fn2434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2436 github.com/goccy/linuxwasm2go/p0.Fn2436
func Fn2436(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p0.Fn2438
func Fn2438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p4.Fn2447
func Fn2447(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2452 github.com/goccy/linuxwasm2go/p5.Fn2452
func Fn2452(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p0.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2463 github.com/goccy/linuxwasm2go/p5.Fn2463
func Fn2463(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2467 github.com/goccy/linuxwasm2go/p5.Fn2467
func Fn2467(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn2473 github.com/goccy/linuxwasm2go/p1.Fn2473
func Fn2473(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn2475 github.com/goccy/linuxwasm2go/p4.Fn2475
func Fn2475(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2476 github.com/goccy/linuxwasm2go/p5.Fn2476
func Fn2476(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2484 github.com/goccy/linuxwasm2go/p0.Fn2484
func Fn2484(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p0.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p0.Fn2500
func Fn2500(m *base.Module, l0 int64)
//go:linkname Fn2502 github.com/goccy/linuxwasm2go/p0.Fn2502
func Fn2502(m *base.Module, l0 int64)
//go:linkname Fn2512 github.com/goccy/linuxwasm2go/p3.Fn2512
func Fn2512(m *base.Module, l0 int64) int32
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p4.Fn2513
func Fn2513(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2517 github.com/goccy/linuxwasm2go/p5.Fn2517
func Fn2517(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2556 github.com/goccy/linuxwasm2go/p0.Fn2556
func Fn2556(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn2564 github.com/goccy/linuxwasm2go/p0.Fn2564
func Fn2564(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2567 github.com/goccy/linuxwasm2go/p0.Fn2567
func Fn2567(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn2568 github.com/goccy/linuxwasm2go/p5.Fn2568
func Fn2568(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn2578 github.com/goccy/linuxwasm2go/p5.Fn2578
func Fn2578(m *base.Module, l0 int64) int64
//go:linkname Fn2579 github.com/goccy/linuxwasm2go/p0.Fn2579
func Fn2579(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2588 github.com/goccy/linuxwasm2go/p3.Fn2588
func Fn2588(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int64
//go:linkname Fn2599 github.com/goccy/linuxwasm2go/p0.Fn2599
func Fn2599(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn2604 github.com/goccy/linuxwasm2go/p3.Fn2604
func Fn2604(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32)
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p0.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p0.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2621 github.com/goccy/linuxwasm2go/p0.Fn2621
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2622 github.com/goccy/linuxwasm2go/p0.Fn2622
func Fn2622(m *base.Module, l0 int32, l1 int32, l2 int64) int64
//go:linkname Fn2625 github.com/goccy/linuxwasm2go/p0.Fn2625
func Fn2625(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p0.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2632 github.com/goccy/linuxwasm2go/p5.Fn2632
func Fn2632(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2648 github.com/goccy/linuxwasm2go/p0.Fn2648
func Fn2648(m *base.Module, l0 int64)
//go:linkname Fn2656 github.com/goccy/linuxwasm2go/p2.Fn2656
func Fn2656(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2658 github.com/goccy/linuxwasm2go/p2.Fn2658
func Fn2658(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn2659 github.com/goccy/linuxwasm2go/p5.Fn2659
func Fn2659(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64)
//go:linkname Fn2660 github.com/goccy/linuxwasm2go/p5.Fn2660
func Fn2660(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn2662 github.com/goccy/linuxwasm2go/p5.Fn2662
func Fn2662(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn2663 github.com/goccy/linuxwasm2go/p5.Fn2663
func Fn2663(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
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
//go:linkname Fn2698 github.com/goccy/linuxwasm2go/p5.Fn2698
func Fn2698(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn2701 github.com/goccy/linuxwasm2go/p0.Fn2701
func Fn2701(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2703 github.com/goccy/linuxwasm2go/p0.Fn2703
func Fn2703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32)
//go:linkname Fn2704 github.com/goccy/linuxwasm2go/p5.Fn2704
func Fn2704(m *base.Module, l0 int64) int64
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
//go:linkname Fn2761 github.com/goccy/linuxwasm2go/p4.Fn2761
func Fn2761(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2794 github.com/goccy/linuxwasm2go/p0.Fn2794
func Fn2794(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2808 github.com/goccy/linuxwasm2go/p0.Fn2808
func Fn2808(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p0.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2821 github.com/goccy/linuxwasm2go/p0.Fn2821
func Fn2821(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2823 github.com/goccy/linuxwasm2go/p0.Fn2823
func Fn2823(m *base.Module, l0 int64) int32
//go:linkname Fn2829 github.com/goccy/linuxwasm2go/p0.Fn2829
func Fn2829(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2843 github.com/goccy/linuxwasm2go/p0.Fn2843
func Fn2843(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2855 github.com/goccy/linuxwasm2go/p4.Fn2855
func Fn2855(m *base.Module) int32
//go:linkname Fn2876 github.com/goccy/linuxwasm2go/p0.Fn2876
func Fn2876(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2878 github.com/goccy/linuxwasm2go/p4.Fn2878
func Fn2878(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2890 github.com/goccy/linuxwasm2go/p0.Fn2890
func Fn2890(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2894 github.com/goccy/linuxwasm2go/p2.Fn2894
func Fn2894(m *base.Module, l0 int64) int64
//go:linkname Fn2900 github.com/goccy/linuxwasm2go/p4.Fn2900
func Fn2900(m *base.Module, l0 int64)
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p0.Fn2905
func Fn2905(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2907 github.com/goccy/linuxwasm2go/p0.Fn2907
func Fn2907(m *base.Module, l0 int64)
//go:linkname Fn2935 github.com/goccy/linuxwasm2go/p5.Fn2935
func Fn2935(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2938 github.com/goccy/linuxwasm2go/p4.Fn2938
func Fn2938(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2942 github.com/goccy/linuxwasm2go/p4.Fn2942
func Fn2942(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn2948 github.com/goccy/linuxwasm2go/p5.Fn2948
func Fn2948(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2953 github.com/goccy/linuxwasm2go/p4.Fn2953
func Fn2953(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn2957 github.com/goccy/linuxwasm2go/p0.Fn2957
func Fn2957(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p0.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p4.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2967 github.com/goccy/linuxwasm2go/p4.Fn2967
func Fn2967(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p0.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2978 github.com/goccy/linuxwasm2go/p5.Fn2978
func Fn2978(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn2986 github.com/goccy/linuxwasm2go/p0.Fn2986
func Fn2986(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2990 github.com/goccy/linuxwasm2go/p4.Fn2990
func Fn2990(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p0.Fn2991
func Fn2991(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2992 github.com/goccy/linuxwasm2go/p0.Fn2992
func Fn2992(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2994 github.com/goccy/linuxwasm2go/p3.Fn2994
func Fn2994(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2999 github.com/goccy/linuxwasm2go/p5.Fn2999
func Fn2999(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3006 github.com/goccy/linuxwasm2go/p4.Fn3006
func Fn3006(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3009 github.com/goccy/linuxwasm2go/p4.Fn3009
func Fn3009(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3011 github.com/goccy/linuxwasm2go/p4.Fn3011
func Fn3011(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3013 github.com/goccy/linuxwasm2go/p3.Fn3013
func Fn3013(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3021 github.com/goccy/linuxwasm2go/p0.Fn3021
func Fn3021(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3022 github.com/goccy/linuxwasm2go/p5.Fn3022
func Fn3022(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn3023 github.com/goccy/linuxwasm2go/p4.Fn3023
func Fn3023(m *base.Module, l0 int32, l1 int64, l2 int64) int64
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
//go:linkname Fn3037 github.com/goccy/linuxwasm2go/p0.Fn3037
func Fn3037(m *base.Module, l0 int64)
//go:linkname Fn3041 github.com/goccy/linuxwasm2go/p0.Fn3041
func Fn3041(m *base.Module, l0 int64)
//go:linkname Fn3042 github.com/goccy/linuxwasm2go/p0.Fn3042
func Fn3042(m *base.Module, l0 int64)
//go:linkname Fn3044 github.com/goccy/linuxwasm2go/p3.Fn3044
func Fn3044(m *base.Module, l0 int64)
//go:linkname Fn3051 github.com/goccy/linuxwasm2go/p5.Fn3051
func Fn3051(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3052 github.com/goccy/linuxwasm2go/p4.Fn3052
func Fn3052(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3053 github.com/goccy/linuxwasm2go/p4.Fn3053
func Fn3053(m *base.Module, l0 int64) int32
//go:linkname Fn3059 github.com/goccy/linuxwasm2go/p3.Fn3059
func Fn3059(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3061 github.com/goccy/linuxwasm2go/p3.Fn3061
func Fn3061(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3065 github.com/goccy/linuxwasm2go/p5.Fn3065
func Fn3065(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3075 github.com/goccy/linuxwasm2go/p3.Fn3075
func Fn3075(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3078 github.com/goccy/linuxwasm2go/p5.Fn3078
func Fn3078(m *base.Module, l0 int64) int32
//go:linkname Fn3087 github.com/goccy/linuxwasm2go/p3.Fn3087
func Fn3087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn3102 github.com/goccy/linuxwasm2go/p4.Fn3102
func Fn3102(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p4.Fn3104
func Fn3104(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3116 github.com/goccy/linuxwasm2go/p5.Fn3116
func Fn3116(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3126 github.com/goccy/linuxwasm2go/p4.Fn3126
func Fn3126(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3127 github.com/goccy/linuxwasm2go/p4.Fn3127
func Fn3127(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3128 github.com/goccy/linuxwasm2go/p3.Fn3128
func Fn3128(m *base.Module, l0 int64) int32
//go:linkname Fn3129 github.com/goccy/linuxwasm2go/p4.Fn3129
func Fn3129(m *base.Module, l0 int64)
//go:linkname Fn3135 github.com/goccy/linuxwasm2go/p4.Fn3135
func Fn3135(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn3137 github.com/goccy/linuxwasm2go/p0.Fn3137
func Fn3137(m *base.Module, l0 int64)
//go:linkname Fn3138 github.com/goccy/linuxwasm2go/p0.Fn3138
func Fn3138(m *base.Module, l0 int64)
//go:linkname Fn3144 github.com/goccy/linuxwasm2go/p0.Fn3144
func Fn3144(m *base.Module, l0 int64)
//go:linkname Fn3145 github.com/goccy/linuxwasm2go/p4.Fn3145
func Fn3145(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3150 github.com/goccy/linuxwasm2go/p4.Fn3150
func Fn3150(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3152 github.com/goccy/linuxwasm2go/p3.Fn3152
func Fn3152(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3173 github.com/goccy/linuxwasm2go/p5.Fn3173
func Fn3173(m *base.Module, l0 int64) int64
//go:linkname Fn3174 github.com/goccy/linuxwasm2go/p0.Fn3174
func Fn3174(m *base.Module, l0 int64) int64
//go:linkname Fn3175 github.com/goccy/linuxwasm2go/p0.Fn3175
func Fn3175(m *base.Module, l0 int64)
//go:linkname Fn3176 github.com/goccy/linuxwasm2go/p0.Fn3176
func Fn3176(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3177 github.com/goccy/linuxwasm2go/p0.Fn3177
func Fn3177(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3179 github.com/goccy/linuxwasm2go/p0.Fn3179
func Fn3179(m *base.Module, l0 int64)
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p5.Fn3186
func Fn3186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3187 github.com/goccy/linuxwasm2go/p0.Fn3187
func Fn3187(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3198 github.com/goccy/linuxwasm2go/p0.Fn3198
func Fn3198(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3202 github.com/goccy/linuxwasm2go/p4.Fn3202
func Fn3202(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p5.Fn3203
func Fn3203(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3206 github.com/goccy/linuxwasm2go/p5.Fn3206
func Fn3206(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3207 github.com/goccy/linuxwasm2go/p0.Fn3207
func Fn3207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3208 github.com/goccy/linuxwasm2go/p4.Fn3208
func Fn3208(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3228 github.com/goccy/linuxwasm2go/p0.Fn3228
func Fn3228(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p0.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3232 github.com/goccy/linuxwasm2go/p0.Fn3232
func Fn3232(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3238 github.com/goccy/linuxwasm2go/p4.Fn3238
func Fn3238(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p4.Fn3244
func Fn3244(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3245 github.com/goccy/linuxwasm2go/p4.Fn3245
func Fn3245(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p0.Fn3246
func Fn3246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p0.Fn3247
func Fn3247(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3262 github.com/goccy/linuxwasm2go/p5.Fn3262
func Fn3262(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p5.Fn3271
func Fn3271(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p0.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3275 github.com/goccy/linuxwasm2go/p0.Fn3275
func Fn3275(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn3276 github.com/goccy/linuxwasm2go/p0.Fn3276
func Fn3276(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3292 github.com/goccy/linuxwasm2go/p3.Fn3292
func Fn3292(m *base.Module, l0 int64, l1 int32, l2 int64) int32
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
//go:linkname Fn3306 github.com/goccy/linuxwasm2go/p0.Fn3306
func Fn3306(m *base.Module, l0 int64)
//go:linkname Fn3311 github.com/goccy/linuxwasm2go/p0.Fn3311
func Fn3311(m *base.Module, l0 int64)
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64)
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
//go:linkname Fn3343 github.com/goccy/linuxwasm2go/p0.Fn3343
func Fn3343(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3344 github.com/goccy/linuxwasm2go/p3.Fn3344
func Fn3344(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3353 github.com/goccy/linuxwasm2go/p2.Fn3353
func Fn3353(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p0.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3378 github.com/goccy/linuxwasm2go/p0.Fn3378
func Fn3378(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p0.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3387 github.com/goccy/linuxwasm2go/p5.Fn3387
func Fn3387(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p5.Fn3389
func Fn3389(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3391 github.com/goccy/linuxwasm2go/p4.Fn3391
func Fn3391(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3392 github.com/goccy/linuxwasm2go/p5.Fn3392
func Fn3392(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p0.Fn3394
func Fn3394(m *base.Module, l0 int64)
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
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p0.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3422 github.com/goccy/linuxwasm2go/p0.Fn3422
func Fn3422(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3425 github.com/goccy/linuxwasm2go/p0.Fn3425
func Fn3425(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3426 github.com/goccy/linuxwasm2go/p0.Fn3426
func Fn3426(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3428 github.com/goccy/linuxwasm2go/p0.Fn3428
func Fn3428(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p0.Fn3429
func Fn3429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p0.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3451 github.com/goccy/linuxwasm2go/p4.Fn3451
func Fn3451(m *base.Module, l0 int32, l1 int32, l2 int32) int32
//go:linkname Fn3452 github.com/goccy/linuxwasm2go/p4.Fn3452
func Fn3452(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3459 github.com/goccy/linuxwasm2go/p0.Fn3459
func Fn3459(m *base.Module, l0 int64) int64
//go:linkname Fn3461 github.com/goccy/linuxwasm2go/p0.Fn3461
func Fn3461(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn3472 github.com/goccy/linuxwasm2go/p4.Fn3472
func Fn3472(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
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
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p5.Fn3504
func Fn3504(m *base.Module, l0 int64) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p0.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3516 github.com/goccy/linuxwasm2go/p0.Fn3516
func Fn3516(m *base.Module, l0 int64)
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p0.Fn3517
func Fn3517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p0.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p3.Fn3522
func Fn3522(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3530 github.com/goccy/linuxwasm2go/p4.Fn3530
func Fn3530(m *base.Module, l0 int32, l1 int64, l2 int32) int64
//go:linkname Fn3537 github.com/goccy/linuxwasm2go/p2.Fn3537
func Fn3537(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3546 github.com/goccy/linuxwasm2go/p0.Fn3546
func Fn3546(m *base.Module, l0 int64)
//go:linkname Fn3553 github.com/goccy/linuxwasm2go/p3.Fn3553
func Fn3553(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3584 github.com/goccy/linuxwasm2go/p5.Fn3584
func Fn3584(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3591 github.com/goccy/linuxwasm2go/p4.Fn3591
func Fn3591(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3601 github.com/goccy/linuxwasm2go/p5.Fn3601
func Fn3601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p3.Fn3614
func Fn3614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3615 github.com/goccy/linuxwasm2go/p5.Fn3615
func Fn3615(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p5.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3618 github.com/goccy/linuxwasm2go/p5.Fn3618
func Fn3618(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p4.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3621 github.com/goccy/linuxwasm2go/p4.Fn3621
func Fn3621(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn3625 github.com/goccy/linuxwasm2go/p4.Fn3625
func Fn3625(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3637 github.com/goccy/linuxwasm2go/p5.Fn3637
func Fn3637(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3639 github.com/goccy/linuxwasm2go/p4.Fn3639
func Fn3639(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn3649 github.com/goccy/linuxwasm2go/p5.Fn3649
func Fn3649(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3650 github.com/goccy/linuxwasm2go/p2.Fn3650
func Fn3650(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3652 github.com/goccy/linuxwasm2go/p5.Fn3652
func Fn3652(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3653 github.com/goccy/linuxwasm2go/p4.Fn3653
func Fn3653(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn3654 github.com/goccy/linuxwasm2go/p0.Fn3654
func Fn3654(m *base.Module, l0 int64)
//go:linkname Fn3667 github.com/goccy/linuxwasm2go/p3.Fn3667
func Fn3667(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3673 github.com/goccy/linuxwasm2go/p4.Fn3673
func Fn3673(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3687 github.com/goccy/linuxwasm2go/p4.Fn3687
func Fn3687(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3705 github.com/goccy/linuxwasm2go/p4.Fn3705
func Fn3705(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3720 github.com/goccy/linuxwasm2go/p0.Fn3720
func Fn3720(m *base.Module, l0 int64) int32
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p0.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3727 github.com/goccy/linuxwasm2go/p0.Fn3727
func Fn3727(m *base.Module, l0 int32)
//go:linkname Fn3729 github.com/goccy/linuxwasm2go/p0.Fn3729
func Fn3729(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3732 github.com/goccy/linuxwasm2go/p4.Fn3732
func Fn3732(m *base.Module, l0 int64)
//go:linkname Fn3734 github.com/goccy/linuxwasm2go/p0.Fn3734
func Fn3734(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3738 github.com/goccy/linuxwasm2go/p0.Fn3738
func Fn3738(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3739 github.com/goccy/linuxwasm2go/p3.Fn3739
func Fn3739(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3746 github.com/goccy/linuxwasm2go/p4.Fn3746
func Fn3746(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3751 github.com/goccy/linuxwasm2go/p4.Fn3751
func Fn3751(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn3752 github.com/goccy/linuxwasm2go/p5.Fn3752
func Fn3752(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3757 github.com/goccy/linuxwasm2go/p4.Fn3757
func Fn3757(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3771 github.com/goccy/linuxwasm2go/p5.Fn3771
func Fn3771(m *base.Module, l0 int64) int32
//go:linkname Fn3784 github.com/goccy/linuxwasm2go/p4.Fn3784
func Fn3784(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p5.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3802 github.com/goccy/linuxwasm2go/p0.Fn3802
func Fn3802(m *base.Module, l0 int64)
//go:linkname Fn3823 github.com/goccy/linuxwasm2go/p4.Fn3823
func Fn3823(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn3824 github.com/goccy/linuxwasm2go/p5.Fn3824
func Fn3824(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3826 github.com/goccy/linuxwasm2go/p5.Fn3826
func Fn3826(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3830 github.com/goccy/linuxwasm2go/p4.Fn3830
func Fn3830(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p4.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3837 github.com/goccy/linuxwasm2go/p5.Fn3837
func Fn3837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3869 github.com/goccy/linuxwasm2go/p4.Fn3869
func Fn3869(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3870 github.com/goccy/linuxwasm2go/p5.Fn3870
func Fn3870(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3871 github.com/goccy/linuxwasm2go/p5.Fn3871
func Fn3871(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p0.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3903 github.com/goccy/linuxwasm2go/p4.Fn3903
func Fn3903(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int32)
//go:linkname Fn3935 github.com/goccy/linuxwasm2go/p4.Fn3935
func Fn3935(m *base.Module, l0 int64) int32
//go:linkname Fn3936 github.com/goccy/linuxwasm2go/p4.Fn3936
func Fn3936(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64)
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p3.Fn3938
func Fn3938(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p4.Fn3944
func Fn3944(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p4.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p5.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3965 github.com/goccy/linuxwasm2go/p4.Fn3965
func Fn3965(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3970 github.com/goccy/linuxwasm2go/p3.Fn3970
func Fn3970(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3972 github.com/goccy/linuxwasm2go/p5.Fn3972
func Fn3972(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3979 github.com/goccy/linuxwasm2go/p3.Fn3979
func Fn3979(m *base.Module, l0 int64)
//go:linkname Fn3996 github.com/goccy/linuxwasm2go/p4.Fn3996
func Fn3996(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4004 github.com/goccy/linuxwasm2go/p0.Fn4004
func Fn4004(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4005 github.com/goccy/linuxwasm2go/p0.Fn4005
func Fn4005(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32)
//go:linkname Fn4014 github.com/goccy/linuxwasm2go/p5.Fn4014
func Fn4014(m *base.Module, l0 int64)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p0.Fn4021
func Fn4021(m *base.Module, l0 int64)
//go:linkname Fn4028 github.com/goccy/linuxwasm2go/p0.Fn4028
func Fn4028(m *base.Module, l0 int64)
//go:linkname Fn4049 github.com/goccy/linuxwasm2go/p4.Fn4049
func Fn4049(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4071 github.com/goccy/linuxwasm2go/p4.Fn4071
func Fn4071(m *base.Module, l0 int32, l1 int64) int64
//go:linkname Fn4080 github.com/goccy/linuxwasm2go/p4.Fn4080
func Fn4080(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4083 github.com/goccy/linuxwasm2go/p4.Fn4083
func Fn4083(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4087 github.com/goccy/linuxwasm2go/p2.Fn4087
func Fn4087(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p0.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4133 github.com/goccy/linuxwasm2go/p0.Fn4133
func Fn4133(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4141 github.com/goccy/linuxwasm2go/p4.Fn4141
func Fn4141(m *base.Module, l0 int64)
//go:linkname Fn4151 github.com/goccy/linuxwasm2go/p4.Fn4151
func Fn4151(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4171 github.com/goccy/linuxwasm2go/p5.Fn4171
func Fn4171(m *base.Module, l0 int64) int64
//go:linkname Fn4173 github.com/goccy/linuxwasm2go/p5.Fn4173
func Fn4173(m *base.Module, l0 int64)
//go:linkname Fn4177 github.com/goccy/linuxwasm2go/p5.Fn4177
func Fn4177(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4178 github.com/goccy/linuxwasm2go/p2.Fn4178
func Fn4178(m *base.Module, l0 int64) int32
//go:linkname Fn4184 github.com/goccy/linuxwasm2go/p5.Fn4184
func Fn4184(m *base.Module, l0 int64)
//go:linkname Fn4186 github.com/goccy/linuxwasm2go/p0.Fn4186
func Fn4186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4199 github.com/goccy/linuxwasm2go/p3.Fn4199
func Fn4199(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4239 github.com/goccy/linuxwasm2go/p3.Fn4239
func Fn4239(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn4240 github.com/goccy/linuxwasm2go/p5.Fn4240
func Fn4240(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4241 github.com/goccy/linuxwasm2go/p3.Fn4241
func Fn4241(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn4245 github.com/goccy/linuxwasm2go/p5.Fn4245
func Fn4245(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4248 github.com/goccy/linuxwasm2go/p4.Fn4248
func Fn4248(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32)
//go:linkname Fn4261 github.com/goccy/linuxwasm2go/p0.Fn4261
func Fn4261(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4265 github.com/goccy/linuxwasm2go/p0.Fn4265
func Fn4265(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn4266 github.com/goccy/linuxwasm2go/p0.Fn4266
func Fn4266(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4270 github.com/goccy/linuxwasm2go/p4.Fn4270
func Fn4270(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4272 github.com/goccy/linuxwasm2go/p5.Fn4272
func Fn4272(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4275 github.com/goccy/linuxwasm2go/p5.Fn4275
func Fn4275(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4276 github.com/goccy/linuxwasm2go/p3.Fn4276
func Fn4276(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4286 github.com/goccy/linuxwasm2go/p0.Fn4286
func Fn4286(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4301 github.com/goccy/linuxwasm2go/p4.Fn4301
func Fn4301(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4305 github.com/goccy/linuxwasm2go/p5.Fn4305
func Fn4305(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4311 github.com/goccy/linuxwasm2go/p4.Fn4311
func Fn4311(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4317 github.com/goccy/linuxwasm2go/p3.Fn4317
func Fn4317(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4321 github.com/goccy/linuxwasm2go/p2.Fn4321
func Fn4321(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4323 github.com/goccy/linuxwasm2go/p4.Fn4323
func Fn4323(m *base.Module, l0 int64) int64
//go:linkname Fn4328 github.com/goccy/linuxwasm2go/p2.Fn4328
func Fn4328(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn4336 github.com/goccy/linuxwasm2go/p4.Fn4336
func Fn4336(m *base.Module, l0 int64)
//go:linkname Fn4340 github.com/goccy/linuxwasm2go/p4.Fn4340
func Fn4340(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4342 github.com/goccy/linuxwasm2go/p5.Fn4342
func Fn4342(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4343 github.com/goccy/linuxwasm2go/p5.Fn4343
func Fn4343(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4344 github.com/goccy/linuxwasm2go/p4.Fn4344
func Fn4344(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn4349 github.com/goccy/linuxwasm2go/p3.Fn4349
func Fn4349(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4366 github.com/goccy/linuxwasm2go/p5.Fn4366
func Fn4366(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4380 github.com/goccy/linuxwasm2go/p0.Fn4380
func Fn4380(m *base.Module, l0 int64)
//go:linkname Fn4385 github.com/goccy/linuxwasm2go/p5.Fn4385
func Fn4385(m *base.Module, l0 int64)
//go:linkname Fn4388 github.com/goccy/linuxwasm2go/p5.Fn4388
func Fn4388(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4418 github.com/goccy/linuxwasm2go/p5.Fn4418
func Fn4418(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4426 github.com/goccy/linuxwasm2go/p5.Fn4426
func Fn4426(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4463 github.com/goccy/linuxwasm2go/p4.Fn4463
func Fn4463(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn4505 github.com/goccy/linuxwasm2go/p5.Fn4505
func Fn4505(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p4.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p4.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4511 github.com/goccy/linuxwasm2go/p5.Fn4511
func Fn4511(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4519 github.com/goccy/linuxwasm2go/p5.Fn4519
func Fn4519(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4520 github.com/goccy/linuxwasm2go/p4.Fn4520
func Fn4520(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4533 github.com/goccy/linuxwasm2go/p2.Fn4533
func Fn4533(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn4543 github.com/goccy/linuxwasm2go/p5.Fn4543
func Fn4543(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p3.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4601 github.com/goccy/linuxwasm2go/p4.Fn4601
func Fn4601(m *base.Module, l0 int64)
//go:linkname Fn4604 github.com/goccy/linuxwasm2go/p4.Fn4604
func Fn4604(m *base.Module, l0 int64)
//go:linkname Fn4617 github.com/goccy/linuxwasm2go/p4.Fn4617
func Fn4617(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4645 github.com/goccy/linuxwasm2go/p4.Fn4645
func Fn4645(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn4661 github.com/goccy/linuxwasm2go/p5.Fn4661
func Fn4661(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p4.Fn4666
func Fn4666(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4673 github.com/goccy/linuxwasm2go/p3.Fn4673
func Fn4673(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p0.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p0.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4682 github.com/goccy/linuxwasm2go/p4.Fn4682
func Fn4682(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p5.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4688 github.com/goccy/linuxwasm2go/p5.Fn4688
func Fn4688(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4691 github.com/goccy/linuxwasm2go/p4.Fn4691
func Fn4691(m *base.Module, l0 int64)
//go:linkname Fn4700 github.com/goccy/linuxwasm2go/p4.Fn4700
func Fn4700(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn4703 github.com/goccy/linuxwasm2go/p4.Fn4703
func Fn4703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn4709 github.com/goccy/linuxwasm2go/p0.Fn4709
func Fn4709(m *base.Module, l0 int64)
//go:linkname Fn4754 github.com/goccy/linuxwasm2go/p5.Fn4754
func Fn4754(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p3.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4765 github.com/goccy/linuxwasm2go/p5.Fn4765
func Fn4765(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn4785 github.com/goccy/linuxwasm2go/p3.Fn4785
func Fn4785(m *base.Module, l0 int64) int32
//go:linkname Fn4806 github.com/goccy/linuxwasm2go/p5.Fn4806
func Fn4806(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4811 github.com/goccy/linuxwasm2go/p5.Fn4811
func Fn4811(m *base.Module, l0 int64)
//go:linkname Fn4820 github.com/goccy/linuxwasm2go/p1.Fn4820
func Fn4820(m *base.Module, l0 int64) int32
//go:linkname Fn4831 github.com/goccy/linuxwasm2go/p1.Fn4831
func Fn4831(m *base.Module, l0 int64) int32
//go:linkname Fn4845 github.com/goccy/linuxwasm2go/p5.Fn4845
func Fn4845(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4847 github.com/goccy/linuxwasm2go/p2.Fn4847
func Fn4847(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn4848 github.com/goccy/linuxwasm2go/p3.Fn4848
func Fn4848(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn4852 github.com/goccy/linuxwasm2go/p5.Fn4852
func Fn4852(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4872 github.com/goccy/linuxwasm2go/p5.Fn4872
func Fn4872(m *base.Module, l0 int64) int32
//go:linkname Fn4873 github.com/goccy/linuxwasm2go/p5.Fn4873
func Fn4873(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4875 github.com/goccy/linuxwasm2go/p5.Fn4875
func Fn4875(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4877 github.com/goccy/linuxwasm2go/p5.Fn4877
func Fn4877(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn4881 github.com/goccy/linuxwasm2go/p4.Fn4881
func Fn4881(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p4.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4888 github.com/goccy/linuxwasm2go/p5.Fn4888
func Fn4888(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn4918 github.com/goccy/linuxwasm2go/p5.Fn4918
func Fn4918(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64)
//go:linkname Fn4972 github.com/goccy/linuxwasm2go/p5.Fn4972
func Fn4972(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn5015 github.com/goccy/linuxwasm2go/p3.Fn5015
func Fn5015(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5030 github.com/goccy/linuxwasm2go/p3.Fn5030
func Fn5030(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5032 github.com/goccy/linuxwasm2go/p5.Fn5032
func Fn5032(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p2.Fn5035
func Fn5035(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5041 github.com/goccy/linuxwasm2go/p4.Fn5041
func Fn5041(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn5067 github.com/goccy/linuxwasm2go/p3.Fn5067
func Fn5067(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5076 github.com/goccy/linuxwasm2go/p4.Fn5076
func Fn5076(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p3.Fn5094
func Fn5094(m *base.Module, l0 int64)
//go:linkname Fn5096 github.com/goccy/linuxwasm2go/p1.Fn5096
func Fn5096(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5141 github.com/goccy/linuxwasm2go/p4.Fn5141
func Fn5141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5144 github.com/goccy/linuxwasm2go/p4.Fn5144
func Fn5144(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5145 github.com/goccy/linuxwasm2go/p2.Fn5145
func Fn5145(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5167 github.com/goccy/linuxwasm2go/p4.Fn5167
func Fn5167(m *base.Module, l0 int64) int32
//go:linkname Fn5171 github.com/goccy/linuxwasm2go/p3.Fn5171
func Fn5171(m *base.Module, l0 int64)
//go:linkname Fn5176 github.com/goccy/linuxwasm2go/p2.Fn5176
func Fn5176(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn5180 github.com/goccy/linuxwasm2go/p4.Fn5180
func Fn5180(m *base.Module, l0 int64)
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p5.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p4.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5212 github.com/goccy/linuxwasm2go/p5.Fn5212
func Fn5212(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5215 github.com/goccy/linuxwasm2go/p5.Fn5215
func Fn5215(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5219 github.com/goccy/linuxwasm2go/p5.Fn5219
func Fn5219(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn5223 github.com/goccy/linuxwasm2go/p2.Fn5223
func Fn5223(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5235 github.com/goccy/linuxwasm2go/p4.Fn5235
func Fn5235(m *base.Module, l0 int64)
//go:linkname Fn5279 github.com/goccy/linuxwasm2go/p4.Fn5279
func Fn5279(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5280 github.com/goccy/linuxwasm2go/p5.Fn5280
func Fn5280(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5284 github.com/goccy/linuxwasm2go/p4.Fn5284
func Fn5284(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5288 github.com/goccy/linuxwasm2go/p5.Fn5288
func Fn5288(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5289 github.com/goccy/linuxwasm2go/p0.Fn5289
func Fn5289(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5294 github.com/goccy/linuxwasm2go/p0.Fn5294
func Fn5294(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64, l6 int32) int32
//go:linkname Fn5316 github.com/goccy/linuxwasm2go/p5.Fn5316
func Fn5316(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5322 github.com/goccy/linuxwasm2go/p1.Fn5322
func Fn5322(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p3.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5345 github.com/goccy/linuxwasm2go/p5.Fn5345
func Fn5345(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5351 github.com/goccy/linuxwasm2go/p5.Fn5351
func Fn5351(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn5352 github.com/goccy/linuxwasm2go/p2.Fn5352
func Fn5352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5354 github.com/goccy/linuxwasm2go/p4.Fn5354
func Fn5354(m *base.Module, l0 int64) int32
//go:linkname Fn5355 github.com/goccy/linuxwasm2go/p4.Fn5355
func Fn5355(m *base.Module, l0 int64)
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p3.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5361 github.com/goccy/linuxwasm2go/p4.Fn5361
func Fn5361(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5362 github.com/goccy/linuxwasm2go/p5.Fn5362
func Fn5362(m *base.Module, l0 int64)
//go:linkname Fn5365 github.com/goccy/linuxwasm2go/p3.Fn5365
func Fn5365(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5370 github.com/goccy/linuxwasm2go/p5.Fn5370
func Fn5370(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5372 github.com/goccy/linuxwasm2go/p1.Fn5372
func Fn5372(m *base.Module, l0 int64)
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p4.Fn5380
func Fn5380(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5387 github.com/goccy/linuxwasm2go/p5.Fn5387
func Fn5387(m *base.Module, l0 int64) int32
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p4.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p4.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p3.Fn5413
func Fn5413(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p4.Fn5418
func Fn5418(m *base.Module, l0 int64)
//go:linkname Fn5428 github.com/goccy/linuxwasm2go/p4.Fn5428
func Fn5428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5434 github.com/goccy/linuxwasm2go/p4.Fn5434
func Fn5434(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn5450 github.com/goccy/linuxwasm2go/p2.Fn5450
func Fn5450(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5512 github.com/goccy/linuxwasm2go/p4.Fn5512
func Fn5512(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5518 github.com/goccy/linuxwasm2go/p3.Fn5518
func Fn5518(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn5566 github.com/goccy/linuxwasm2go/p4.Fn5566
func Fn5566(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5569 github.com/goccy/linuxwasm2go/p3.Fn5569
func Fn5569(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5570 github.com/goccy/linuxwasm2go/p2.Fn5570
func Fn5570(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5617 github.com/goccy/linuxwasm2go/p2.Fn5617
func Fn5617(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn5636 github.com/goccy/linuxwasm2go/p3.Fn5636
func Fn5636(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5645 github.com/goccy/linuxwasm2go/p4.Fn5645
func Fn5645(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5705 github.com/goccy/linuxwasm2go/p4.Fn5705
func Fn5705(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5709 github.com/goccy/linuxwasm2go/p4.Fn5709
func Fn5709(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5728 github.com/goccy/linuxwasm2go/p4.Fn5728
func Fn5728(m *base.Module, l0 int64) int32
//go:linkname Fn5732 github.com/goccy/linuxwasm2go/p4.Fn5732
func Fn5732(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5752 github.com/goccy/linuxwasm2go/p4.Fn5752
func Fn5752(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5760 github.com/goccy/linuxwasm2go/p4.Fn5760
func Fn5760(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5761 github.com/goccy/linuxwasm2go/p2.Fn5761
func Fn5761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn5803 github.com/goccy/linuxwasm2go/p5.Fn5803
func Fn5803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5804 github.com/goccy/linuxwasm2go/p4.Fn5804
func Fn5804(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64) int64
//go:linkname Fn5811 github.com/goccy/linuxwasm2go/p5.Fn5811
func Fn5811(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5851 github.com/goccy/linuxwasm2go/p3.Fn5851
func Fn5851(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5857 github.com/goccy/linuxwasm2go/p5.Fn5857
func Fn5857(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5881 github.com/goccy/linuxwasm2go/p3.Fn5881
func Fn5881(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5882 github.com/goccy/linuxwasm2go/p4.Fn5882
func Fn5882(m *base.Module, l0 int64)
//go:linkname Fn5895 github.com/goccy/linuxwasm2go/p2.Fn5895
func Fn5895(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5897 github.com/goccy/linuxwasm2go/p1.Fn5897
func Fn5897(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5911 github.com/goccy/linuxwasm2go/p5.Fn5911
func Fn5911(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5921 github.com/goccy/linuxwasm2go/p4.Fn5921
func Fn5921(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5926 github.com/goccy/linuxwasm2go/p3.Fn5926
func Fn5926(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5943 github.com/goccy/linuxwasm2go/p4.Fn5943
func Fn5943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn5949 github.com/goccy/linuxwasm2go/p4.Fn5949
func Fn5949(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn5951 github.com/goccy/linuxwasm2go/p3.Fn5951
func Fn5951(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn5962 github.com/goccy/linuxwasm2go/p4.Fn5962
func Fn5962(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5965 github.com/goccy/linuxwasm2go/p5.Fn5965
func Fn5965(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32)
//go:linkname Fn5966 github.com/goccy/linuxwasm2go/p5.Fn5966
func Fn5966(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5974 github.com/goccy/linuxwasm2go/p4.Fn5974
func Fn5974(m *base.Module, l0 int64)
//go:linkname Fn5989 github.com/goccy/linuxwasm2go/p4.Fn5989
func Fn5989(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6008 github.com/goccy/linuxwasm2go/p5.Fn6008
func Fn6008(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6011 github.com/goccy/linuxwasm2go/p4.Fn6011
func Fn6011(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64)
//go:linkname Fn6067 github.com/goccy/linuxwasm2go/p5.Fn6067
func Fn6067(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn6077 github.com/goccy/linuxwasm2go/p2.Fn6077
func Fn6077(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn6084 github.com/goccy/linuxwasm2go/p3.Fn6084
func Fn6084(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6086 github.com/goccy/linuxwasm2go/p3.Fn6086
func Fn6086(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6103 github.com/goccy/linuxwasm2go/p5.Fn6103
func Fn6103(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p5.Fn6115
func Fn6115(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p3.Fn6120
func Fn6120(m *base.Module, l0 int64) int32
//go:linkname Fn6145 github.com/goccy/linuxwasm2go/p5.Fn6145
func Fn6145(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6169 github.com/goccy/linuxwasm2go/p5.Fn6169
func Fn6169(m *base.Module, l0 int64)
//go:linkname Fn6173 github.com/goccy/linuxwasm2go/p5.Fn6173
func Fn6173(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6184 github.com/goccy/linuxwasm2go/p4.Fn6184
func Fn6184(m *base.Module, l0 int64)
//go:linkname Fn6192 github.com/goccy/linuxwasm2go/p5.Fn6192
func Fn6192(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6227 github.com/goccy/linuxwasm2go/p5.Fn6227
func Fn6227(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6238 github.com/goccy/linuxwasm2go/p4.Fn6238
func Fn6238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn6242 github.com/goccy/linuxwasm2go/p4.Fn6242
func Fn6242(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6245 github.com/goccy/linuxwasm2go/p3.Fn6245
func Fn6245(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6254 github.com/goccy/linuxwasm2go/p5.Fn6254
func Fn6254(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn6257 github.com/goccy/linuxwasm2go/p3.Fn6257
func Fn6257(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn6283 github.com/goccy/linuxwasm2go/p1.Fn6283
func Fn6283(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6298 github.com/goccy/linuxwasm2go/p4.Fn6298
func Fn6298(m *base.Module, l0 int64)
//go:linkname Fn6332 github.com/goccy/linuxwasm2go/p3.Fn6332
func Fn6332(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6338 github.com/goccy/linuxwasm2go/p4.Fn6338
func Fn6338(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn6352 github.com/goccy/linuxwasm2go/p5.Fn6352
func Fn6352(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6354 github.com/goccy/linuxwasm2go/p4.Fn6354
func Fn6354(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn6374 github.com/goccy/linuxwasm2go/p4.Fn6374
func Fn6374(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6397 github.com/goccy/linuxwasm2go/p3.Fn6397
func Fn6397(m *base.Module, l0 int64) int64
//go:linkname Fn6399 github.com/goccy/linuxwasm2go/p4.Fn6399
func Fn6399(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn6428 github.com/goccy/linuxwasm2go/p2.Fn6428
func Fn6428(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn6449 github.com/goccy/linuxwasm2go/p3.Fn6449
func Fn6449(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6460 github.com/goccy/linuxwasm2go/p3.Fn6460
func Fn6460(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6486 github.com/goccy/linuxwasm2go/p2.Fn6486
func Fn6486(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6487 github.com/goccy/linuxwasm2go/p4.Fn6487
func Fn6487(m *base.Module, l0 int32) int32
//go:linkname Fn6505 github.com/goccy/linuxwasm2go/p4.Fn6505
func Fn6505(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6507 github.com/goccy/linuxwasm2go/p3.Fn6507
func Fn6507(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6514 github.com/goccy/linuxwasm2go/p0.Fn6514
func Fn6514(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6515 github.com/goccy/linuxwasm2go/p0.Fn6515
func Fn6515(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6518 github.com/goccy/linuxwasm2go/p0.Fn6518
func Fn6518(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6523 github.com/goccy/linuxwasm2go/p4.Fn6523
func Fn6523(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6557 github.com/goccy/linuxwasm2go/p0.Fn6557
func Fn6557(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6558 github.com/goccy/linuxwasm2go/p0.Fn6558
func Fn6558(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn6560 github.com/goccy/linuxwasm2go/p2.Fn6560
func Fn6560(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn6564 github.com/goccy/linuxwasm2go/p0.Fn6564
func Fn6564(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6566 github.com/goccy/linuxwasm2go/p0.Fn6566
func Fn6566(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6602 github.com/goccy/linuxwasm2go/p3.Fn6602
func Fn6602(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6628 github.com/goccy/linuxwasm2go/p0.Fn6628
func Fn6628(m *base.Module, l0 int64)
//go:linkname Fn6634 github.com/goccy/linuxwasm2go/p4.Fn6634
func Fn6634(m *base.Module, l0 int64) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p0.Fn6666
func Fn6666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6675 github.com/goccy/linuxwasm2go/p5.Fn6675
func Fn6675(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6691 github.com/goccy/linuxwasm2go/p0.Fn6691
func Fn6691(m *base.Module, l0 int64) int32
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p0.Fn6704
func Fn6704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6734 github.com/goccy/linuxwasm2go/p0.Fn6734
func Fn6734(m *base.Module, l0 int64)
//go:linkname Fn6761 github.com/goccy/linuxwasm2go/p4.Fn6761
func Fn6761(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6783 github.com/goccy/linuxwasm2go/p3.Fn6783
func Fn6783(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn6793 github.com/goccy/linuxwasm2go/p3.Fn6793
func Fn6793(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int64, l7 int64) int32
//go:linkname Fn6809 github.com/goccy/linuxwasm2go/p5.Fn6809
func Fn6809(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn6814 github.com/goccy/linuxwasm2go/p4.Fn6814
func Fn6814(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn6819 github.com/goccy/linuxwasm2go/p4.Fn6819
func Fn6819(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn6825 github.com/goccy/linuxwasm2go/p5.Fn6825
func Fn6825(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn6830 github.com/goccy/linuxwasm2go/p3.Fn6830
func Fn6830(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6831 github.com/goccy/linuxwasm2go/p3.Fn6831
func Fn6831(m *base.Module, l0 int64) int32
//go:linkname Fn6860 github.com/goccy/linuxwasm2go/p4.Fn6860
func Fn6860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6894 github.com/goccy/linuxwasm2go/p4.Fn6894
func Fn6894(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6908 github.com/goccy/linuxwasm2go/p3.Fn6908
func Fn6908(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn6913 github.com/goccy/linuxwasm2go/p5.Fn6913
func Fn6913(m *base.Module, l0 int64)
//go:linkname Fn6947 github.com/goccy/linuxwasm2go/p0.Fn6947
func Fn6947(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6949 github.com/goccy/linuxwasm2go/p5.Fn6949
func Fn6949(m *base.Module, l0 int64)
//go:linkname Fn6950 github.com/goccy/linuxwasm2go/p0.Fn6950
func Fn6950(m *base.Module, l0 int64)
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p0.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn6956 github.com/goccy/linuxwasm2go/p5.Fn6956
func Fn6956(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6957 github.com/goccy/linuxwasm2go/p5.Fn6957
func Fn6957(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p0.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn6965 github.com/goccy/linuxwasm2go/p0.Fn6965
func Fn6965(m *base.Module, l0 int64)
//go:linkname Fn6968 github.com/goccy/linuxwasm2go/p5.Fn6968
func Fn6968(m *base.Module, l0 int64)
//go:linkname Fn6971 github.com/goccy/linuxwasm2go/p5.Fn6971
func Fn6971(m *base.Module, l0 int64)
//go:linkname Fn6972 github.com/goccy/linuxwasm2go/p4.Fn6972
func Fn6972(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn6986 github.com/goccy/linuxwasm2go/p4.Fn6986
func Fn6986(m *base.Module, l0 int64) int32
//go:linkname Fn6999 github.com/goccy/linuxwasm2go/p0.Fn6999
func Fn6999(m *base.Module, l0 int32) int32
//go:linkname Fn7011 github.com/goccy/linuxwasm2go/p0.Fn7011
func Fn7011(m *base.Module, l0 int64)
//go:linkname Fn7012 github.com/goccy/linuxwasm2go/p0.Fn7012
func Fn7012(m *base.Module, l0 int64)
//go:linkname Fn7013 github.com/goccy/linuxwasm2go/p0.Fn7013
func Fn7013(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7018 github.com/goccy/linuxwasm2go/p0.Fn7018
func Fn7018(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn7100 github.com/goccy/linuxwasm2go/p2.Fn7100
func Fn7100(m *base.Module, l0 int64) int32
//go:linkname Fn7115 github.com/goccy/linuxwasm2go/p2.Fn7115
func Fn7115(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7119 github.com/goccy/linuxwasm2go/p0.Fn7119
func Fn7119(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn7127 github.com/goccy/linuxwasm2go/p4.Fn7127
func Fn7127(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn7130 github.com/goccy/linuxwasm2go/p0.Fn7130
func Fn7130(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7136 github.com/goccy/linuxwasm2go/p0.Fn7136
func Fn7136(m *base.Module, l0 int64)
//go:linkname Fn7138 github.com/goccy/linuxwasm2go/p0.Fn7138
func Fn7138(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7139 github.com/goccy/linuxwasm2go/p0.Fn7139
func Fn7139(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7145 github.com/goccy/linuxwasm2go/p0.Fn7145
func Fn7145(m *base.Module, l0 int64) int32
//go:linkname Fn7159 github.com/goccy/linuxwasm2go/p5.Fn7159
func Fn7159(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7188 github.com/goccy/linuxwasm2go/p0.Fn7188
func Fn7188(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7192 github.com/goccy/linuxwasm2go/p5.Fn7192
func Fn7192(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn7208 github.com/goccy/linuxwasm2go/p0.Fn7208
func Fn7208(m *base.Module, l0 int64)
//go:linkname Fn7209 github.com/goccy/linuxwasm2go/p0.Fn7209
func Fn7209(m *base.Module, l0 int64)
//go:linkname Fn7210 github.com/goccy/linuxwasm2go/p0.Fn7210
func Fn7210(m *base.Module, l0 int64) int32
//go:linkname Fn7219 github.com/goccy/linuxwasm2go/p5.Fn7219
func Fn7219(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7227 github.com/goccy/linuxwasm2go/p3.Fn7227
func Fn7227(m *base.Module, l0 int64)
//go:linkname Fn7265 github.com/goccy/linuxwasm2go/p1.Fn7265
func Fn7265(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7373 github.com/goccy/linuxwasm2go/p3.Fn7373
func Fn7373(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn7382 github.com/goccy/linuxwasm2go/p2.Fn7382
func Fn7382(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p2.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7387 github.com/goccy/linuxwasm2go/p3.Fn7387
func Fn7387(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7393 github.com/goccy/linuxwasm2go/p4.Fn7393
func Fn7393(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7395 github.com/goccy/linuxwasm2go/p0.Fn7395
func Fn7395(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64)
//go:linkname Fn7411 github.com/goccy/linuxwasm2go/p5.Fn7411
func Fn7411(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7412 github.com/goccy/linuxwasm2go/p5.Fn7412
func Fn7412(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7419 github.com/goccy/linuxwasm2go/p0.Fn7419
func Fn7419(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p0.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7427 github.com/goccy/linuxwasm2go/p0.Fn7427
func Fn7427(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7431 github.com/goccy/linuxwasm2go/p4.Fn7431
func Fn7431(m *base.Module, l0 int64)
//go:linkname Fn7432 github.com/goccy/linuxwasm2go/p4.Fn7432
func Fn7432(m *base.Module, l0 int64) int64
//go:linkname Fn7435 github.com/goccy/linuxwasm2go/p3.Fn7435
func Fn7435(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7440 github.com/goccy/linuxwasm2go/p5.Fn7440
func Fn7440(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7441 github.com/goccy/linuxwasm2go/p0.Fn7441
func Fn7441(m *base.Module, l0 int64)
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
//go:linkname Fn7462 github.com/goccy/linuxwasm2go/p3.Fn7462
func Fn7462(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7464 github.com/goccy/linuxwasm2go/p4.Fn7464
func Fn7464(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int32
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p0.Fn7476
func Fn7476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7487 github.com/goccy/linuxwasm2go/p4.Fn7487
func Fn7487(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p5.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7501 github.com/goccy/linuxwasm2go/p1.Fn7501
func Fn7501(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p3.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7506 github.com/goccy/linuxwasm2go/p4.Fn7506
func Fn7506(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7510 github.com/goccy/linuxwasm2go/p3.Fn7510
func Fn7510(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7518 github.com/goccy/linuxwasm2go/p4.Fn7518
func Fn7518(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7521 github.com/goccy/linuxwasm2go/p4.Fn7521
func Fn7521(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7529 github.com/goccy/linuxwasm2go/p1.Fn7529
func Fn7529(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p2.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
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
//go:linkname Fn7600 github.com/goccy/linuxwasm2go/p4.Fn7600
func Fn7600(m *base.Module, l0 int64)
//go:linkname Fn7610 github.com/goccy/linuxwasm2go/p5.Fn7610
func Fn7610(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7611 github.com/goccy/linuxwasm2go/p3.Fn7611
func Fn7611(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7653 github.com/goccy/linuxwasm2go/p4.Fn7653
func Fn7653(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn7677 github.com/goccy/linuxwasm2go/p4.Fn7677
func Fn7677(m *base.Module, l0 int64) int32
//go:linkname Fn7687 github.com/goccy/linuxwasm2go/p4.Fn7687
func Fn7687(m *base.Module, l0 int64)
//go:linkname Fn7710 github.com/goccy/linuxwasm2go/p0.Fn7710
func Fn7710(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p0.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7718 github.com/goccy/linuxwasm2go/p4.Fn7718
func Fn7718(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7751 github.com/goccy/linuxwasm2go/p3.Fn7751
func Fn7751(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7759 github.com/goccy/linuxwasm2go/p4.Fn7759
func Fn7759(m *base.Module, l0 int64) int64
//go:linkname Fn7764 github.com/goccy/linuxwasm2go/p3.Fn7764
func Fn7764(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn7768 github.com/goccy/linuxwasm2go/p5.Fn7768
func Fn7768(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7792 github.com/goccy/linuxwasm2go/p4.Fn7792
func Fn7792(m *base.Module, l0 int64) int64
//go:linkname Fn7799 github.com/goccy/linuxwasm2go/p0.Fn7799
func Fn7799(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7803 github.com/goccy/linuxwasm2go/p5.Fn7803
func Fn7803(m *base.Module, l0 int64)
//go:linkname Fn7804 github.com/goccy/linuxwasm2go/p5.Fn7804
func Fn7804(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7822 github.com/goccy/linuxwasm2go/p4.Fn7822
func Fn7822(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7823 github.com/goccy/linuxwasm2go/p4.Fn7823
func Fn7823(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn7827 github.com/goccy/linuxwasm2go/p0.Fn7827
func Fn7827(m *base.Module, l0 int64)
//go:linkname Fn7829 github.com/goccy/linuxwasm2go/p0.Fn7829
func Fn7829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p0.Fn7830
func Fn7830(m *base.Module, l0 int64)
//go:linkname Fn7831 github.com/goccy/linuxwasm2go/p0.Fn7831
func Fn7831(m *base.Module, l0 int64)
//go:linkname Fn7865 github.com/goccy/linuxwasm2go/p5.Fn7865
func Fn7865(m *base.Module, l0 int32, l1 int32)
//go:linkname Fn7929 github.com/goccy/linuxwasm2go/p5.Fn7929
func Fn7929(m *base.Module, l0 int64)
//go:linkname Fn7933 github.com/goccy/linuxwasm2go/p4.Fn7933
func Fn7933(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7979 github.com/goccy/linuxwasm2go/p2.Fn7979
func Fn7979(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7980 github.com/goccy/linuxwasm2go/p4.Fn7980
func Fn7980(m *base.Module, l0 int64)
//go:linkname Fn7982 github.com/goccy/linuxwasm2go/p5.Fn7982
func Fn7982(m *base.Module, l0 int64) int64
//go:linkname Fn8014 github.com/goccy/linuxwasm2go/p5.Fn8014
func Fn8014(m *base.Module)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p0.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p0.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8020 github.com/goccy/linuxwasm2go/p0.Fn8020
func Fn8020(m *base.Module) int32
//go:linkname Fn8025 github.com/goccy/linuxwasm2go/p5.Fn8025
func Fn8025(m *base.Module, l0 int64)
//go:linkname Fn8027 github.com/goccy/linuxwasm2go/p4.Fn8027
func Fn8027(m *base.Module, l0 int64)
//go:linkname Fn8055 github.com/goccy/linuxwasm2go/p5.Fn8055
func Fn8055(m *base.Module, l0 int64) int64
//go:linkname Fn8056 github.com/goccy/linuxwasm2go/p3.Fn8056
func Fn8056(m *base.Module, l0 int64)
//go:linkname Fn8059 github.com/goccy/linuxwasm2go/p5.Fn8059
func Fn8059(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8060 github.com/goccy/linuxwasm2go/p4.Fn8060
func Fn8060(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8067 github.com/goccy/linuxwasm2go/p2.Fn8067
func Fn8067(m *base.Module, l0 int64) int32
//go:linkname Fn8068 github.com/goccy/linuxwasm2go/p2.Fn8068
func Fn8068(m *base.Module, l0 int64) int32
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p4.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8104 github.com/goccy/linuxwasm2go/p4.Fn8104
func Fn8104(m *base.Module, l0 int64)
//go:linkname Fn8123 github.com/goccy/linuxwasm2go/p5.Fn8123
func Fn8123(m *base.Module, l0 int64)
//go:linkname Fn8134 github.com/goccy/linuxwasm2go/p5.Fn8134
func Fn8134(m *base.Module, l0 int32) int64
//go:linkname Fn8140 github.com/goccy/linuxwasm2go/p5.Fn8140
func Fn8140(m *base.Module, l0 int64)
//go:linkname Fn8157 github.com/goccy/linuxwasm2go/p1.Fn8157
func Fn8157(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8163 github.com/goccy/linuxwasm2go/p4.Fn8163
func Fn8163(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8180 github.com/goccy/linuxwasm2go/p4.Fn8180
func Fn8180(m *base.Module, l0 int64)
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p4.Fn8192
func Fn8192(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8196 github.com/goccy/linuxwasm2go/p2.Fn8196
func Fn8196(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8211 github.com/goccy/linuxwasm2go/p5.Fn8211
func Fn8211(m *base.Module, l0 int64)
//go:linkname Fn8213 github.com/goccy/linuxwasm2go/p5.Fn8213
func Fn8213(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn8215 github.com/goccy/linuxwasm2go/p5.Fn8215
func Fn8215(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8220 github.com/goccy/linuxwasm2go/p4.Fn8220
func Fn8220(m *base.Module, l0 int64) int64
//go:linkname Fn8221 github.com/goccy/linuxwasm2go/p5.Fn8221
func Fn8221(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn8226 github.com/goccy/linuxwasm2go/p5.Fn8226
func Fn8226(m *base.Module, l0 int64)
//go:linkname Fn8231 github.com/goccy/linuxwasm2go/p5.Fn8231
func Fn8231(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p5.Fn8254
func Fn8254(m *base.Module, l0 int64)
//go:linkname Fn8262 github.com/goccy/linuxwasm2go/p4.Fn8262
func Fn8262(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8263 github.com/goccy/linuxwasm2go/p3.Fn8263
func Fn8263(m *base.Module, l0 int64)
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p4.Fn8267
func Fn8267(m *base.Module, l0 int64)
//go:linkname Fn8283 github.com/goccy/linuxwasm2go/p3.Fn8283
func Fn8283(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p4.Fn8288
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p4.Fn8290
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn8314 github.com/goccy/linuxwasm2go/p5.Fn8314
func Fn8314(m *base.Module, l0 int64)
//go:linkname Fn8323 github.com/goccy/linuxwasm2go/p3.Fn8323
func Fn8323(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8327 github.com/goccy/linuxwasm2go/p5.Fn8327
func Fn8327(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p5.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8375 github.com/goccy/linuxwasm2go/p5.Fn8375
func Fn8375(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8376 github.com/goccy/linuxwasm2go/p4.Fn8376
func Fn8376(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8378 github.com/goccy/linuxwasm2go/p5.Fn8378
func Fn8378(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8419 github.com/goccy/linuxwasm2go/p5.Fn8419
func Fn8419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8423 github.com/goccy/linuxwasm2go/p4.Fn8423
func Fn8423(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8428 github.com/goccy/linuxwasm2go/p5.Fn8428
func Fn8428(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8448 github.com/goccy/linuxwasm2go/p4.Fn8448
func Fn8448(m *base.Module, l0 int64)
//go:linkname Fn8463 github.com/goccy/linuxwasm2go/p2.Fn8463
func Fn8463(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn8469 github.com/goccy/linuxwasm2go/p1.Fn8469
func Fn8469(m *base.Module, l0 int64)
//go:linkname Fn8506 github.com/goccy/linuxwasm2go/p4.Fn8506
func Fn8506(m *base.Module, l0 int64) int32
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p3.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8653 github.com/goccy/linuxwasm2go/p5.Fn8653
func Fn8653(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8662 github.com/goccy/linuxwasm2go/p1.Fn8662
func Fn8662(m *base.Module, l0 int64) int32
//go:linkname Fn8665 github.com/goccy/linuxwasm2go/p2.Fn8665
func Fn8665(m *base.Module, l0 int64)
//go:linkname Fn8703 github.com/goccy/linuxwasm2go/p5.Fn8703
func Fn8703(m *base.Module)
//go:linkname Fn8705 github.com/goccy/linuxwasm2go/p5.Fn8705
func Fn8705(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64)
//go:linkname Fn8738 github.com/goccy/linuxwasm2go/p5.Fn8738
func Fn8738(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p5.Fn8739
func Fn8739(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8742 github.com/goccy/linuxwasm2go/p5.Fn8742
func Fn8742(m *base.Module, l0 int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p4.Fn8744
func Fn8744(m *base.Module, l0 int64) int32
//go:linkname Fn8748 github.com/goccy/linuxwasm2go/p5.Fn8748
func Fn8748(m *base.Module, l0 int64)
//go:linkname Fn8751 github.com/goccy/linuxwasm2go/p5.Fn8751
func Fn8751(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8770 github.com/goccy/linuxwasm2go/p1.Fn8770
func Fn8770(m *base.Module, l0 int64) int32
//go:linkname Fn8771 github.com/goccy/linuxwasm2go/p1.Fn8771
func Fn8771(m *base.Module, l0 int64)
//go:linkname Fn8774 github.com/goccy/linuxwasm2go/p1.Fn8774
func Fn8774(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8778 github.com/goccy/linuxwasm2go/p3.Fn8778
func Fn8778(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8782 github.com/goccy/linuxwasm2go/p4.Fn8782
func Fn8782(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8783 github.com/goccy/linuxwasm2go/p2.Fn8783
func Fn8783(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8784 github.com/goccy/linuxwasm2go/p2.Fn8784
func Fn8784(m *base.Module, l0 int64)
//go:linkname Fn8795 github.com/goccy/linuxwasm2go/p3.Fn8795
func Fn8795(m *base.Module, l0 int64) int32
//go:linkname Fn8798 github.com/goccy/linuxwasm2go/p5.Fn8798
func Fn8798(m *base.Module, l0 int64) int32
//go:linkname Fn8807 github.com/goccy/linuxwasm2go/p5.Fn8807
func Fn8807(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8808 github.com/goccy/linuxwasm2go/p4.Fn8808
func Fn8808(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p4.Fn8838
func Fn8838(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8845 github.com/goccy/linuxwasm2go/p5.Fn8845
func Fn8845(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8847 github.com/goccy/linuxwasm2go/p4.Fn8847
func Fn8847(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8927 github.com/goccy/linuxwasm2go/p3.Fn8927
func Fn8927(m *base.Module)
//go:linkname Fn8939 github.com/goccy/linuxwasm2go/p4.Fn8939
func Fn8939(m *base.Module, l0 int32) int32
//go:linkname Fn8946 github.com/goccy/linuxwasm2go/p5.Fn8946
func Fn8946(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8947 github.com/goccy/linuxwasm2go/p3.Fn8947
func Fn8947(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8979 github.com/goccy/linuxwasm2go/p4.Fn8979
func Fn8979(m *base.Module) int32
//go:linkname Fn8983 github.com/goccy/linuxwasm2go/p5.Fn8983
func Fn8983(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8990 github.com/goccy/linuxwasm2go/p5.Fn8990
func Fn8990(m *base.Module, l0 int64)
//go:linkname Fn9015 github.com/goccy/linuxwasm2go/p5.Fn9015
func Fn9015(m *base.Module, l0 int64)
//go:linkname Fn9029 github.com/goccy/linuxwasm2go/p5.Fn9029
func Fn9029(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9033 github.com/goccy/linuxwasm2go/p5.Fn9033
func Fn9033(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9035 github.com/goccy/linuxwasm2go/p5.Fn9035
func Fn9035(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9050 github.com/goccy/linuxwasm2go/p5.Fn9050
func Fn9050(m *base.Module, l0 int64)
//go:linkname Fn9055 github.com/goccy/linuxwasm2go/p4.Fn9055
func Fn9055(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn9056 github.com/goccy/linuxwasm2go/p5.Fn9056
func Fn9056(m *base.Module, l0 int64) int32
//go:linkname Fn9058 github.com/goccy/linuxwasm2go/p4.Fn9058
func Fn9058(m *base.Module, l0 int64)
//go:linkname Fn9078 github.com/goccy/linuxwasm2go/p4.Fn9078
func Fn9078(m *base.Module, l0 int64) int64
//go:linkname Fn9095 github.com/goccy/linuxwasm2go/p4.Fn9095
func Fn9095(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9163 github.com/goccy/linuxwasm2go/p1.Fn9163
func Fn9163(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn9166 github.com/goccy/linuxwasm2go/p3.Fn9166
func Fn9166(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9226 github.com/goccy/linuxwasm2go/p4.Fn9226
func Fn9226(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9269 github.com/goccy/linuxwasm2go/p5.Fn9269
func Fn9269(m *base.Module, l0 int64)
//go:linkname Fn9270 github.com/goccy/linuxwasm2go/p3.Fn9270
func Fn9270(m *base.Module, l0 int64)
//go:linkname Fn9286 github.com/goccy/linuxwasm2go/p3.Fn9286
func Fn9286(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9296 github.com/goccy/linuxwasm2go/p5.Fn9296
func Fn9296(m *base.Module, l0 int64)
//go:linkname Fn9299 github.com/goccy/linuxwasm2go/p4.Fn9299
func Fn9299(m *base.Module, l0 int64)
//go:linkname Fn9303 github.com/goccy/linuxwasm2go/p5.Fn9303
func Fn9303(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9321 github.com/goccy/linuxwasm2go/p1.Fn9321
func Fn9321(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9326 github.com/goccy/linuxwasm2go/p5.Fn9326
func Fn9326(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn9332 github.com/goccy/linuxwasm2go/p5.Fn9332
func Fn9332(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9333 github.com/goccy/linuxwasm2go/p5.Fn9333
func Fn9333(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9348 github.com/goccy/linuxwasm2go/p2.Fn9348
func Fn9348(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9355 github.com/goccy/linuxwasm2go/p5.Fn9355
func Fn9355(m *base.Module, l0 int64) int32
//go:linkname Fn9462 github.com/goccy/linuxwasm2go/p4.Fn9462
func Fn9462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9476 github.com/goccy/linuxwasm2go/p4.Fn9476
func Fn9476(m *base.Module, l0 int64) int32
//go:linkname Fn9521 github.com/goccy/linuxwasm2go/p5.Fn9521
func Fn9521(m *base.Module, l0 int64)
//go:linkname Fn9526 github.com/goccy/linuxwasm2go/p3.Fn9526
func Fn9526(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9560 github.com/goccy/linuxwasm2go/p4.Fn9560
func Fn9560(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9617 github.com/goccy/linuxwasm2go/p3.Fn9617
func Fn9617(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p3.Fn9651
func Fn9651(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9657 github.com/goccy/linuxwasm2go/p5.Fn9657
func Fn9657(m *base.Module, l0 int64) int32
//go:linkname Fn9660 github.com/goccy/linuxwasm2go/p5.Fn9660
func Fn9660(m *base.Module, l0 int64)
//go:linkname Fn9674 github.com/goccy/linuxwasm2go/p4.Fn9674
func Fn9674(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9675 github.com/goccy/linuxwasm2go/p5.Fn9675
func Fn9675(m *base.Module, l0 int64)
//go:linkname Fn9693 github.com/goccy/linuxwasm2go/p4.Fn9693
func Fn9693(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn9737 github.com/goccy/linuxwasm2go/p4.Fn9737
func Fn9737(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn9777 github.com/goccy/linuxwasm2go/p4.Fn9777
func Fn9777(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9780 github.com/goccy/linuxwasm2go/p3.Fn9780
func Fn9780(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9907 github.com/goccy/linuxwasm2go/p4.Fn9907
func Fn9907(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9943 github.com/goccy/linuxwasm2go/p5.Fn9943
func Fn9943(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9954 github.com/goccy/linuxwasm2go/p4.Fn9954
func Fn9954(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9956 github.com/goccy/linuxwasm2go/p2.Fn9956
func Fn9956(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn9960 github.com/goccy/linuxwasm2go/p5.Fn9960
func Fn9960(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn9977 github.com/goccy/linuxwasm2go/p2.Fn9977
func Fn9977(m *base.Module, l0 int64) int32
//go:linkname Fn9978 github.com/goccy/linuxwasm2go/p4.Fn9978
func Fn9978(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9981 github.com/goccy/linuxwasm2go/p5.Fn9981
func Fn9981(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10004 github.com/goccy/linuxwasm2go/p5.Fn10004
func Fn10004(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10070 github.com/goccy/linuxwasm2go/p5.Fn10070
func Fn10070(m *base.Module, l0 int32)
//go:linkname Fn10085 github.com/goccy/linuxwasm2go/p5.Fn10085
func Fn10085(m *base.Module, l0 int64)
//go:linkname Fn10090 github.com/goccy/linuxwasm2go/p5.Fn10090
func Fn10090(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10101 github.com/goccy/linuxwasm2go/p5.Fn10101
func Fn10101(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10130 github.com/goccy/linuxwasm2go/p3.Fn10130
func Fn10130(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10137 github.com/goccy/linuxwasm2go/p3.Fn10137
func Fn10137(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10140 github.com/goccy/linuxwasm2go/p5.Fn10140
func Fn10140(m *base.Module, l0 int64)
//go:linkname Fn10144 github.com/goccy/linuxwasm2go/p5.Fn10144
func Fn10144(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10163 github.com/goccy/linuxwasm2go/p5.Fn10163
func Fn10163(m *base.Module, l0 int64)
//go:linkname Fn10179 github.com/goccy/linuxwasm2go/p3.Fn10179
func Fn10179(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10183 github.com/goccy/linuxwasm2go/p4.Fn10183
func Fn10183(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn10186 github.com/goccy/linuxwasm2go/p4.Fn10186
func Fn10186(m *base.Module, l0 int64)
//go:linkname Fn10189 github.com/goccy/linuxwasm2go/p2.Fn10189
func Fn10189(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10204 github.com/goccy/linuxwasm2go/p3.Fn10204
func Fn10204(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10208 github.com/goccy/linuxwasm2go/p5.Fn10208
func Fn10208(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10209 github.com/goccy/linuxwasm2go/p4.Fn10209
func Fn10209(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10245 github.com/goccy/linuxwasm2go/p4.Fn10245
func Fn10245(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p3.Fn10248
func Fn10248(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10251 github.com/goccy/linuxwasm2go/p5.Fn10251
func Fn10251(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10267 github.com/goccy/linuxwasm2go/p4.Fn10267
func Fn10267(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10269 github.com/goccy/linuxwasm2go/p3.Fn10269
func Fn10269(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10325 github.com/goccy/linuxwasm2go/p2.Fn10325
func Fn10325(m *base.Module, l0 int64) int32
//go:linkname Fn10330 github.com/goccy/linuxwasm2go/p4.Fn10330
func Fn10330(m *base.Module, l0 int64) int32
//go:linkname Fn10356 github.com/goccy/linuxwasm2go/p0.Fn10356
func Fn10356(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn10365 github.com/goccy/linuxwasm2go/p0.Fn10365
func Fn10365(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn10372 github.com/goccy/linuxwasm2go/p4.Fn10372
func Fn10372(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn10376 github.com/goccy/linuxwasm2go/p5.Fn10376
func Fn10376(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn10390 github.com/goccy/linuxwasm2go/p4.Fn10390
func Fn10390(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10419 github.com/goccy/linuxwasm2go/p5.Fn10419
func Fn10419(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10421 github.com/goccy/linuxwasm2go/p4.Fn10421
func Fn10421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10422 github.com/goccy/linuxwasm2go/p3.Fn10422
func Fn10422(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10425 github.com/goccy/linuxwasm2go/p0.Fn10425
func Fn10425(m *base.Module, l0 int64)
//go:linkname Fn10429 github.com/goccy/linuxwasm2go/p5.Fn10429
func Fn10429(m *base.Module, l0 int64)
//go:linkname Fn10431 github.com/goccy/linuxwasm2go/p1.Fn10431
func Fn10431(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10434 github.com/goccy/linuxwasm2go/p2.Fn10434
func Fn10434(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn10437 github.com/goccy/linuxwasm2go/p5.Fn10437
func Fn10437(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10439 github.com/goccy/linuxwasm2go/p0.Fn10439
func Fn10439(m *base.Module, l0 int64)
//go:linkname Fn10440 github.com/goccy/linuxwasm2go/p0.Fn10440
func Fn10440(m *base.Module, l0 int64)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p0.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10443 github.com/goccy/linuxwasm2go/p5.Fn10443
func Fn10443(m *base.Module, l0 int64)
//go:linkname Fn10446 github.com/goccy/linuxwasm2go/p4.Fn10446
func Fn10446(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10454 github.com/goccy/linuxwasm2go/p4.Fn10454
func Fn10454(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10473 github.com/goccy/linuxwasm2go/p4.Fn10473
func Fn10473(m *base.Module, l0 int64, l1 int64, l2 int32)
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
//go:linkname Fn10515 github.com/goccy/linuxwasm2go/p0.Fn10515
func Fn10515(m *base.Module, l0 int64)
//go:linkname Fn10517 github.com/goccy/linuxwasm2go/p0.Fn10517
func Fn10517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10519 github.com/goccy/linuxwasm2go/p0.Fn10519
func Fn10519(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10524 github.com/goccy/linuxwasm2go/p5.Fn10524
func Fn10524(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10529 github.com/goccy/linuxwasm2go/p4.Fn10529
func Fn10529(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10531 github.com/goccy/linuxwasm2go/p0.Fn10531
func Fn10531(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10533 github.com/goccy/linuxwasm2go/p0.Fn10533
func Fn10533(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10534 github.com/goccy/linuxwasm2go/p0.Fn10534
func Fn10534(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p0.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p0.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10546 github.com/goccy/linuxwasm2go/p4.Fn10546
func Fn10546(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn10553 github.com/goccy/linuxwasm2go/p4.Fn10553
func Fn10553(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10576 github.com/goccy/linuxwasm2go/p0.Fn10576
func Fn10576(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10584 github.com/goccy/linuxwasm2go/p0.Fn10584
func Fn10584(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10588 github.com/goccy/linuxwasm2go/p2.Fn10588
func Fn10588(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10590 github.com/goccy/linuxwasm2go/p5.Fn10590
func Fn10590(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10592 github.com/goccy/linuxwasm2go/p4.Fn10592
func Fn10592(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn10593 github.com/goccy/linuxwasm2go/p5.Fn10593
func Fn10593(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn10596 github.com/goccy/linuxwasm2go/p4.Fn10596
func Fn10596(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10603 github.com/goccy/linuxwasm2go/p5.Fn10603
func Fn10603(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10608 github.com/goccy/linuxwasm2go/p5.Fn10608
func Fn10608(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10627 github.com/goccy/linuxwasm2go/p5.Fn10627
func Fn10627(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p0.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10634 github.com/goccy/linuxwasm2go/p5.Fn10634
func Fn10634(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p0.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10649 github.com/goccy/linuxwasm2go/p5.Fn10649
func Fn10649(m *base.Module, l0 int64) int32
//go:linkname Fn10684 github.com/goccy/linuxwasm2go/p5.Fn10684
func Fn10684(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p5.Fn10688
func Fn10688(m *base.Module, l0 int64)
//go:linkname Fn10691 github.com/goccy/linuxwasm2go/p5.Fn10691
func Fn10691(m *base.Module, l0 int64)
//go:linkname Fn10694 github.com/goccy/linuxwasm2go/p2.Fn10694
func Fn10694(m *base.Module, l0 int64) int32
//go:linkname Fn10696 github.com/goccy/linuxwasm2go/p5.Fn10696
func Fn10696(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10704 github.com/goccy/linuxwasm2go/p4.Fn10704
func Fn10704(m *base.Module, l0 int64) int32
//go:linkname Fn10724 github.com/goccy/linuxwasm2go/p0.Fn10724
func Fn10724(m *base.Module, l0 int64) int32
//go:linkname Fn10733 github.com/goccy/linuxwasm2go/p5.Fn10733
func Fn10733(m *base.Module, l0 int64)
//go:linkname Fn10737 github.com/goccy/linuxwasm2go/p4.Fn10737
func Fn10737(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn10739 github.com/goccy/linuxwasm2go/p5.Fn10739
func Fn10739(m *base.Module, l0 int32)
//go:linkname Fn10743 github.com/goccy/linuxwasm2go/p4.Fn10743
func Fn10743(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10746 github.com/goccy/linuxwasm2go/p5.Fn10746
func Fn10746(m *base.Module, l0 int64)
//go:linkname Fn10747 github.com/goccy/linuxwasm2go/p3.Fn10747
func Fn10747(m *base.Module, l0 int64)
//go:linkname Fn10748 github.com/goccy/linuxwasm2go/p4.Fn10748
func Fn10748(m *base.Module, l0 int64)
//go:linkname Fn10758 github.com/goccy/linuxwasm2go/p5.Fn10758
func Fn10758(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10759 github.com/goccy/linuxwasm2go/p4.Fn10759
func Fn10759(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10760 github.com/goccy/linuxwasm2go/p5.Fn10760
func Fn10760(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10762 github.com/goccy/linuxwasm2go/p3.Fn10762
func Fn10762(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10764 github.com/goccy/linuxwasm2go/p4.Fn10764
func Fn10764(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10766 github.com/goccy/linuxwasm2go/p5.Fn10766
func Fn10766(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10769 github.com/goccy/linuxwasm2go/p5.Fn10769
func Fn10769(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10774 github.com/goccy/linuxwasm2go/p5.Fn10774
func Fn10774(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10775 github.com/goccy/linuxwasm2go/p5.Fn10775
func Fn10775(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10779 github.com/goccy/linuxwasm2go/p2.Fn10779
func Fn10779(m *base.Module, l0 int64) int32
//go:linkname Fn10783 github.com/goccy/linuxwasm2go/p2.Fn10783
func Fn10783(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p3.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10786 github.com/goccy/linuxwasm2go/p4.Fn10786
func Fn10786(m *base.Module, l0 int64)
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p3.Fn10787
func Fn10787(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10790 github.com/goccy/linuxwasm2go/p3.Fn10790
func Fn10790(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn10797 github.com/goccy/linuxwasm2go/p4.Fn10797
func Fn10797(m *base.Module, l0 int64)
//go:linkname Fn10805 github.com/goccy/linuxwasm2go/p4.Fn10805
func Fn10805(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10820 github.com/goccy/linuxwasm2go/p5.Fn10820
func Fn10820(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn10821 github.com/goccy/linuxwasm2go/p5.Fn10821
func Fn10821(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p5.Fn10824
func Fn10824(m *base.Module, l0 int64)
//go:linkname Fn10825 github.com/goccy/linuxwasm2go/p5.Fn10825
func Fn10825(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10834 github.com/goccy/linuxwasm2go/p3.Fn10834
func Fn10834(m *base.Module, l0 int64)
//go:linkname Fn10840 github.com/goccy/linuxwasm2go/p5.Fn10840
func Fn10840(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p0.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10844 github.com/goccy/linuxwasm2go/p5.Fn10844
func Fn10844(m *base.Module, l0 int64)
//go:linkname Fn10855 github.com/goccy/linuxwasm2go/p4.Fn10855
func Fn10855(m *base.Module, l0 int64)
//go:linkname Fn10857 github.com/goccy/linuxwasm2go/p4.Fn10857
func Fn10857(m *base.Module, l0 int64)
//go:linkname Fn10858 github.com/goccy/linuxwasm2go/p3.Fn10858
func Fn10858(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10860 github.com/goccy/linuxwasm2go/p5.Fn10860
func Fn10860(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10862 github.com/goccy/linuxwasm2go/p2.Fn10862
func Fn10862(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn10869 github.com/goccy/linuxwasm2go/p3.Fn10869
func Fn10869(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10872 github.com/goccy/linuxwasm2go/p2.Fn10872
func Fn10872(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn10890 github.com/goccy/linuxwasm2go/p3.Fn10890
func Fn10890(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10895 github.com/goccy/linuxwasm2go/p4.Fn10895
func Fn10895(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn10914 github.com/goccy/linuxwasm2go/p4.Fn10914
func Fn10914(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10917 github.com/goccy/linuxwasm2go/p5.Fn10917
func Fn10917(m *base.Module, l0 int64)
//go:linkname Fn10929 github.com/goccy/linuxwasm2go/p4.Fn10929
func Fn10929(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10930 github.com/goccy/linuxwasm2go/p1.Fn10930
func Fn10930(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int64, l11 int32, l12 int32) int32
//go:linkname Fn10957 github.com/goccy/linuxwasm2go/p3.Fn10957
func Fn10957(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p0.Fn10976
func Fn10976(m *base.Module) int32
//go:linkname Fn10980 github.com/goccy/linuxwasm2go/p5.Fn10980
func Fn10980(m *base.Module, l0 int64)
//go:linkname Fn10982 github.com/goccy/linuxwasm2go/p3.Fn10982
func Fn10982(m *base.Module, l0 int32)
//go:linkname Fn10983 github.com/goccy/linuxwasm2go/p4.Fn10983
func Fn10983(m *base.Module, l0 int64)
//go:linkname Fn10986 github.com/goccy/linuxwasm2go/p0.Fn10986
func Fn10986(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11040 github.com/goccy/linuxwasm2go/p4.Fn11040
func Fn11040(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11043 github.com/goccy/linuxwasm2go/p4.Fn11043
func Fn11043(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11074 github.com/goccy/linuxwasm2go/p5.Fn11074
func Fn11074(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11075 github.com/goccy/linuxwasm2go/p5.Fn11075
func Fn11075(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11076 github.com/goccy/linuxwasm2go/p3.Fn11076
func Fn11076(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn11091 github.com/goccy/linuxwasm2go/p3.Fn11091
func Fn11091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn11207 github.com/goccy/linuxwasm2go/p0.Fn11207
func Fn11207(m *base.Module, l0 int64)
//go:linkname Fn11208 github.com/goccy/linuxwasm2go/p4.Fn11208
func Fn11208(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn11219 github.com/goccy/linuxwasm2go/p4.Fn11219
func Fn11219(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11248 github.com/goccy/linuxwasm2go/p5.Fn11248
func Fn11248(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11278 github.com/goccy/linuxwasm2go/p4.Fn11278
func Fn11278(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn11389 github.com/goccy/linuxwasm2go/p4.Fn11389
func Fn11389(m *base.Module, l0 int64) int64
//go:linkname Fn11390 github.com/goccy/linuxwasm2go/p0.Fn11390
func Fn11390(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11391 github.com/goccy/linuxwasm2go/p0.Fn11391
func Fn11391(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11393 github.com/goccy/linuxwasm2go/p5.Fn11393
func Fn11393(m *base.Module, l0 int64)
//go:linkname Fn11394 github.com/goccy/linuxwasm2go/p3.Fn11394
func Fn11394(m *base.Module, l0 int64) int32
//go:linkname Fn11424 github.com/goccy/linuxwasm2go/p3.Fn11424
func Fn11424(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int32
//go:linkname Fn11470 github.com/goccy/linuxwasm2go/p5.Fn11470
func Fn11470(m *base.Module, l0 int64)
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
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p5.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11508 github.com/goccy/linuxwasm2go/p3.Fn11508
func Fn11508(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn11511 github.com/goccy/linuxwasm2go/p3.Fn11511
func Fn11511(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p0.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11514 github.com/goccy/linuxwasm2go/p4.Fn11514
func Fn11514(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11518 github.com/goccy/linuxwasm2go/p4.Fn11518
func Fn11518(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64)
//go:linkname Fn11546 github.com/goccy/linuxwasm2go/p2.Fn11546
func Fn11546(m *base.Module, l0 int64) int32
//go:linkname Fn11549 github.com/goccy/linuxwasm2go/p3.Fn11549
func Fn11549(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn11550 github.com/goccy/linuxwasm2go/p0.Fn11550
func Fn11550(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn11579 github.com/goccy/linuxwasm2go/p5.Fn11579
func Fn11579(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn11583 github.com/goccy/linuxwasm2go/p5.Fn11583
func Fn11583(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11592 github.com/goccy/linuxwasm2go/p4.Fn11592
func Fn11592(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11594 github.com/goccy/linuxwasm2go/p5.Fn11594
func Fn11594(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11599 github.com/goccy/linuxwasm2go/p5.Fn11599
func Fn11599(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11602 github.com/goccy/linuxwasm2go/p3.Fn11602
func Fn11602(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p0.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn11614 github.com/goccy/linuxwasm2go/p5.Fn11614
func Fn11614(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn11629 github.com/goccy/linuxwasm2go/p5.Fn11629
func Fn11629(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11632 github.com/goccy/linuxwasm2go/p5.Fn11632
func Fn11632(m *base.Module, l0 int64)
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p5.Fn11634
func Fn11634(m *base.Module, l0 int64) int32
//go:linkname Fn11637 github.com/goccy/linuxwasm2go/p4.Fn11637
func Fn11637(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11643 github.com/goccy/linuxwasm2go/p1.Fn11643
func Fn11643(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11650 github.com/goccy/linuxwasm2go/p5.Fn11650
func Fn11650(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11653 github.com/goccy/linuxwasm2go/p4.Fn11653
func Fn11653(m *base.Module, l0 int32) int32
//go:linkname Fn11667 github.com/goccy/linuxwasm2go/p5.Fn11667
func Fn11667(m *base.Module, l0 int64)
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p5.Fn11681
func Fn11681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn11686 github.com/goccy/linuxwasm2go/p5.Fn11686
func Fn11686(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11687 github.com/goccy/linuxwasm2go/p5.Fn11687
func Fn11687(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11727 github.com/goccy/linuxwasm2go/p4.Fn11727
func Fn11727(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11738 github.com/goccy/linuxwasm2go/p2.Fn11738
func Fn11738(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11741 github.com/goccy/linuxwasm2go/p4.Fn11741
func Fn11741(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11746 github.com/goccy/linuxwasm2go/p4.Fn11746
func Fn11746(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn11761 github.com/goccy/linuxwasm2go/p3.Fn11761
func Fn11761(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11773 github.com/goccy/linuxwasm2go/p4.Fn11773
func Fn11773(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11778 github.com/goccy/linuxwasm2go/p4.Fn11778
func Fn11778(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p5.Fn11780
func Fn11780(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11783 github.com/goccy/linuxwasm2go/p4.Fn11783
func Fn11783(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11784 github.com/goccy/linuxwasm2go/p5.Fn11784
func Fn11784(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11790 github.com/goccy/linuxwasm2go/p5.Fn11790
func Fn11790(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11791 github.com/goccy/linuxwasm2go/p5.Fn11791
func Fn11791(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11795 github.com/goccy/linuxwasm2go/p5.Fn11795
func Fn11795(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11802 github.com/goccy/linuxwasm2go/p4.Fn11802
func Fn11802(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int32) int32
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p4.Fn11817
func Fn11817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11824 github.com/goccy/linuxwasm2go/p2.Fn11824
func Fn11824(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn11847 github.com/goccy/linuxwasm2go/p4.Fn11847
func Fn11847(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn11870 github.com/goccy/linuxwasm2go/p4.Fn11870
func Fn11870(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p4.Fn11901
func Fn11901(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64) int32
//go:linkname Fn11912 github.com/goccy/linuxwasm2go/p3.Fn11912
func Fn11912(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11914 github.com/goccy/linuxwasm2go/p5.Fn11914
func Fn11914(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11917 github.com/goccy/linuxwasm2go/p4.Fn11917
func Fn11917(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn11938 github.com/goccy/linuxwasm2go/p4.Fn11938
func Fn11938(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12120 github.com/goccy/linuxwasm2go/p3.Fn12120
func Fn12120(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn12122 github.com/goccy/linuxwasm2go/p4.Fn12122
func Fn12122(m *base.Module, l0 int64) int64
//go:linkname Fn12161 github.com/goccy/linuxwasm2go/p3.Fn12161
func Fn12161(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p3.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12234 github.com/goccy/linuxwasm2go/p5.Fn12234
func Fn12234(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12240 github.com/goccy/linuxwasm2go/p2.Fn12240
func Fn12240(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn12278 github.com/goccy/linuxwasm2go/p5.Fn12278
func Fn12278(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12282 github.com/goccy/linuxwasm2go/p3.Fn12282
func Fn12282(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12284 github.com/goccy/linuxwasm2go/p2.Fn12284
func Fn12284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12287 github.com/goccy/linuxwasm2go/p1.Fn12287
func Fn12287(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12312 github.com/goccy/linuxwasm2go/p5.Fn12312
func Fn12312(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12318 github.com/goccy/linuxwasm2go/p2.Fn12318
func Fn12318(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12321 github.com/goccy/linuxwasm2go/p5.Fn12321
func Fn12321(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12322 github.com/goccy/linuxwasm2go/p2.Fn12322
func Fn12322(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32, l8 int32, l9 int32) int32
//go:linkname Fn12323 github.com/goccy/linuxwasm2go/p2.Fn12323
func Fn12323(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn12330 github.com/goccy/linuxwasm2go/p5.Fn12330
func Fn12330(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12334 github.com/goccy/linuxwasm2go/p4.Fn12334
func Fn12334(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12335 github.com/goccy/linuxwasm2go/p1.Fn12335
func Fn12335(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn12337 github.com/goccy/linuxwasm2go/p5.Fn12337
func Fn12337(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn12338 github.com/goccy/linuxwasm2go/p2.Fn12338
func Fn12338(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn12345 github.com/goccy/linuxwasm2go/p5.Fn12345
func Fn12345(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12349 github.com/goccy/linuxwasm2go/p4.Fn12349
func Fn12349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int64
//go:linkname Fn12350 github.com/goccy/linuxwasm2go/p5.Fn12350
func Fn12350(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int64
//go:linkname Fn12351 github.com/goccy/linuxwasm2go/p5.Fn12351
func Fn12351(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn12354 github.com/goccy/linuxwasm2go/p5.Fn12354
func Fn12354(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn12359 github.com/goccy/linuxwasm2go/p3.Fn12359
func Fn12359(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn12382 github.com/goccy/linuxwasm2go/p4.Fn12382
func Fn12382(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12398 github.com/goccy/linuxwasm2go/p4.Fn12398
func Fn12398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12403 github.com/goccy/linuxwasm2go/p5.Fn12403
func Fn12403(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12404 github.com/goccy/linuxwasm2go/p1.Fn12404
func Fn12404(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p4.Fn12421
func Fn12421(m *base.Module, l0 int64)
//go:linkname Fn12423 github.com/goccy/linuxwasm2go/p1.Fn12423
func Fn12423(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn12425 github.com/goccy/linuxwasm2go/p2.Fn12425
func Fn12425(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12426 github.com/goccy/linuxwasm2go/p1.Fn12426
func Fn12426(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p5.Fn12432
func Fn12432(m *base.Module, l0 int64)
//go:linkname Fn12440 github.com/goccy/linuxwasm2go/p5.Fn12440
func Fn12440(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12447 github.com/goccy/linuxwasm2go/p3.Fn12447
func Fn12447(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn12448 github.com/goccy/linuxwasm2go/p4.Fn12448
func Fn12448(m *base.Module, l0 int64)
//go:linkname Fn12461 github.com/goccy/linuxwasm2go/p5.Fn12461
func Fn12461(m *base.Module, l0 int64)
//go:linkname Fn12485 github.com/goccy/linuxwasm2go/p4.Fn12485
func Fn12485(m *base.Module, l0 int64) int32
//go:linkname Fn12497 github.com/goccy/linuxwasm2go/p5.Fn12497
func Fn12497(m *base.Module, l0 int64)
//go:linkname Fn12499 github.com/goccy/linuxwasm2go/p5.Fn12499
func Fn12499(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12500 github.com/goccy/linuxwasm2go/p3.Fn12500
func Fn12500(m *base.Module, l0 int64)
//go:linkname Fn12501 github.com/goccy/linuxwasm2go/p5.Fn12501
func Fn12501(m *base.Module, l0 int64) int32
//go:linkname Fn12502 github.com/goccy/linuxwasm2go/p1.Fn12502
func Fn12502(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12507 github.com/goccy/linuxwasm2go/p3.Fn12507
func Fn12507(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn12518 github.com/goccy/linuxwasm2go/p2.Fn12518
func Fn12518(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p2.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12526 github.com/goccy/linuxwasm2go/p4.Fn12526
func Fn12526(m *base.Module, l0 int64)
//go:linkname Fn12539 github.com/goccy/linuxwasm2go/p3.Fn12539
func Fn12539(m *base.Module, l0 int64)
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p4.Fn12552
func Fn12552(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32)
//go:linkname Fn12621 github.com/goccy/linuxwasm2go/p3.Fn12621
func Fn12621(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12650 github.com/goccy/linuxwasm2go/p4.Fn12650
func Fn12650(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn12654 github.com/goccy/linuxwasm2go/p3.Fn12654
func Fn12654(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12659 github.com/goccy/linuxwasm2go/p5.Fn12659
func Fn12659(m *base.Module, l0 int64) int32
//go:linkname Fn12669 github.com/goccy/linuxwasm2go/p4.Fn12669
func Fn12669(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12704 github.com/goccy/linuxwasm2go/p2.Fn12704
func Fn12704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12707 github.com/goccy/linuxwasm2go/p5.Fn12707
func Fn12707(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int64, l5 int64, l6 int64) int64
//go:linkname Fn12723 github.com/goccy/linuxwasm2go/p2.Fn12723
func Fn12723(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12726 github.com/goccy/linuxwasm2go/p4.Fn12726
func Fn12726(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12728 github.com/goccy/linuxwasm2go/p3.Fn12728
func Fn12728(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12739 github.com/goccy/linuxwasm2go/p3.Fn12739
func Fn12739(m *base.Module, l0 int64) int64
//go:linkname Fn12749 github.com/goccy/linuxwasm2go/p4.Fn12749
func Fn12749(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn12753 github.com/goccy/linuxwasm2go/p5.Fn12753
func Fn12753(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn12755 github.com/goccy/linuxwasm2go/p5.Fn12755
func Fn12755(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn12756 github.com/goccy/linuxwasm2go/p5.Fn12756
func Fn12756(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32
//go:linkname Fn12763 github.com/goccy/linuxwasm2go/p4.Fn12763
func Fn12763(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12776 github.com/goccy/linuxwasm2go/p4.Fn12776
func Fn12776(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12784 github.com/goccy/linuxwasm2go/p4.Fn12784
func Fn12784(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12787 github.com/goccy/linuxwasm2go/p4.Fn12787
func Fn12787(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12798 github.com/goccy/linuxwasm2go/p3.Fn12798
func Fn12798(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12799 github.com/goccy/linuxwasm2go/p4.Fn12799
func Fn12799(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12802 github.com/goccy/linuxwasm2go/p5.Fn12802
func Fn12802(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12819 github.com/goccy/linuxwasm2go/p4.Fn12819
func Fn12819(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12821 github.com/goccy/linuxwasm2go/p4.Fn12821
func Fn12821(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12822 github.com/goccy/linuxwasm2go/p4.Fn12822
func Fn12822(m *base.Module, l0 int64)
//go:linkname Fn12826 github.com/goccy/linuxwasm2go/p4.Fn12826
func Fn12826(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12834 github.com/goccy/linuxwasm2go/p3.Fn12834
func Fn12834(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int64
//go:linkname Fn12837 github.com/goccy/linuxwasm2go/p5.Fn12837
func Fn12837(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12841 github.com/goccy/linuxwasm2go/p4.Fn12841
func Fn12841(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12862 github.com/goccy/linuxwasm2go/p5.Fn12862
func Fn12862(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12868 github.com/goccy/linuxwasm2go/p4.Fn12868
func Fn12868(m *base.Module, l0 int64) int32
//go:linkname Fn12881 github.com/goccy/linuxwasm2go/p3.Fn12881
func Fn12881(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn12898 github.com/goccy/linuxwasm2go/p1.Fn12898
func Fn12898(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p3.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12906 github.com/goccy/linuxwasm2go/p3.Fn12906
func Fn12906(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12910 github.com/goccy/linuxwasm2go/p3.Fn12910
func Fn12910(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p3.Fn12963
func Fn12963(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12965 github.com/goccy/linuxwasm2go/p2.Fn12965
func Fn12965(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12966 github.com/goccy/linuxwasm2go/p2.Fn12966
func Fn12966(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12968 github.com/goccy/linuxwasm2go/p4.Fn12968
func Fn12968(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13015 github.com/goccy/linuxwasm2go/p4.Fn13015
func Fn13015(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13026 github.com/goccy/linuxwasm2go/p5.Fn13026
func Fn13026(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn13029 github.com/goccy/linuxwasm2go/p4.Fn13029
func Fn13029(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13050 github.com/goccy/linuxwasm2go/p3.Fn13050
func Fn13050(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn13052 github.com/goccy/linuxwasm2go/p2.Fn13052
func Fn13052(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13056 github.com/goccy/linuxwasm2go/p4.Fn13056
func Fn13056(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn13061 github.com/goccy/linuxwasm2go/p4.Fn13061
func Fn13061(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13085 github.com/goccy/linuxwasm2go/p2.Fn13085
func Fn13085(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13097 github.com/goccy/linuxwasm2go/p5.Fn13097
func Fn13097(m *base.Module, l0 int64)
//go:linkname Fn13109 github.com/goccy/linuxwasm2go/p3.Fn13109
func Fn13109(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn13117 github.com/goccy/linuxwasm2go/p4.Fn13117
func Fn13117(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn13118 github.com/goccy/linuxwasm2go/p2.Fn13118
func Fn13118(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13119 github.com/goccy/linuxwasm2go/p3.Fn13119
func Fn13119(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13143 github.com/goccy/linuxwasm2go/p4.Fn13143
func Fn13143(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn13198 github.com/goccy/linuxwasm2go/p5.Fn13198
func Fn13198(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13200 github.com/goccy/linuxwasm2go/p5.Fn13200
func Fn13200(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn13201 github.com/goccy/linuxwasm2go/p4.Fn13201
func Fn13201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13203 github.com/goccy/linuxwasm2go/p4.Fn13203
func Fn13203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn13206 github.com/goccy/linuxwasm2go/p5.Fn13206
func Fn13206(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13208 github.com/goccy/linuxwasm2go/p4.Fn13208
func Fn13208(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn13225 github.com/goccy/linuxwasm2go/p3.Fn13225
func Fn13225(m *base.Module, l0 int64)
//go:linkname Fn13230 github.com/goccy/linuxwasm2go/p2.Fn13230
func Fn13230(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13239 github.com/goccy/linuxwasm2go/p5.Fn13239
func Fn13239(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13243 github.com/goccy/linuxwasm2go/p4.Fn13243
func Fn13243(m *base.Module, l0 int64)
//go:linkname Fn13247 github.com/goccy/linuxwasm2go/p4.Fn13247
func Fn13247(m *base.Module, l0 int64)
//go:linkname Fn13249 github.com/goccy/linuxwasm2go/p5.Fn13249
func Fn13249(m *base.Module, l0 int64)
//go:linkname Fn13255 github.com/goccy/linuxwasm2go/p4.Fn13255
func Fn13255(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13260 github.com/goccy/linuxwasm2go/p4.Fn13260
func Fn13260(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13261 github.com/goccy/linuxwasm2go/p5.Fn13261
func Fn13261(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13274 github.com/goccy/linuxwasm2go/p5.Fn13274
func Fn13274(m *base.Module, l0 int32, l1 int64, l2 int64)
//go:linkname Fn13275 github.com/goccy/linuxwasm2go/p4.Fn13275
func Fn13275(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn13276 github.com/goccy/linuxwasm2go/p3.Fn13276
func Fn13276(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13280 github.com/goccy/linuxwasm2go/p3.Fn13280
func Fn13280(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn13281 github.com/goccy/linuxwasm2go/p3.Fn13281
func Fn13281(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn13284 github.com/goccy/linuxwasm2go/p3.Fn13284
func Fn13284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13344 github.com/goccy/linuxwasm2go/p5.Fn13344
func Fn13344(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn13389 github.com/goccy/linuxwasm2go/p3.Fn13389
func Fn13389(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13412 github.com/goccy/linuxwasm2go/p5.Fn13412
func Fn13412(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13414 github.com/goccy/linuxwasm2go/p4.Fn13414
func Fn13414(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn13459 github.com/goccy/linuxwasm2go/p5.Fn13459
func Fn13459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13481 github.com/goccy/linuxwasm2go/p5.Fn13481
func Fn13481(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13485 github.com/goccy/linuxwasm2go/p3.Fn13485
func Fn13485(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn13493 github.com/goccy/linuxwasm2go/p2.Fn13493
func Fn13493(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13666 github.com/goccy/linuxwasm2go/p5.Fn13666
func Fn13666(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn13679 github.com/goccy/linuxwasm2go/p2.Fn13679
func Fn13679(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32)
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p4.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13733 github.com/goccy/linuxwasm2go/p5.Fn13733
func Fn13733(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13736 github.com/goccy/linuxwasm2go/p2.Fn13736
func Fn13736(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32, l6 int32, l7 int64, l8 int32, l9 int64, l10 int32, l11 int64)
//go:linkname Fn13789 github.com/goccy/linuxwasm2go/p3.Fn13789
func Fn13789(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn13809 github.com/goccy/linuxwasm2go/p4.Fn13809
func Fn13809(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn13928 github.com/goccy/linuxwasm2go/p5.Fn13928
func Fn13928(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64)
//go:linkname Fn13957 github.com/goccy/linuxwasm2go/p4.Fn13957
func Fn13957(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13959 github.com/goccy/linuxwasm2go/p4.Fn13959
func Fn13959(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13961 github.com/goccy/linuxwasm2go/p5.Fn13961
func Fn13961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p4.Fn13965
func Fn13965(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p2.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13974 github.com/goccy/linuxwasm2go/p3.Fn13974
func Fn13974(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13992 github.com/goccy/linuxwasm2go/p1.Fn13992
func Fn13992(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13994 github.com/goccy/linuxwasm2go/p4.Fn13994
func Fn13994(m *base.Module, l0 int64)
//go:linkname Fn14014 github.com/goccy/linuxwasm2go/p5.Fn14014
func Fn14014(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14020 github.com/goccy/linuxwasm2go/p4.Fn14020
func Fn14020(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p4.Fn14049
func Fn14049(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14056 github.com/goccy/linuxwasm2go/p4.Fn14056
func Fn14056(m *base.Module, l0 int64)
//go:linkname Fn14059 github.com/goccy/linuxwasm2go/p5.Fn14059
func Fn14059(m *base.Module, l0 int64) int64
//go:linkname Fn14060 github.com/goccy/linuxwasm2go/p5.Fn14060
func Fn14060(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14072 github.com/goccy/linuxwasm2go/p2.Fn14072
func Fn14072(m *base.Module, l0 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p4.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14116 github.com/goccy/linuxwasm2go/p4.Fn14116
func Fn14116(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p4.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14125 github.com/goccy/linuxwasm2go/p5.Fn14125
func Fn14125(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn14144 github.com/goccy/linuxwasm2go/p3.Fn14144
func Fn14144(m *base.Module, l0 int64) int32
//go:linkname Fn14145 github.com/goccy/linuxwasm2go/p5.Fn14145
func Fn14145(m *base.Module, l0 int64) int32
//go:linkname Fn14149 github.com/goccy/linuxwasm2go/p5.Fn14149
func Fn14149(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14150 github.com/goccy/linuxwasm2go/p5.Fn14150
func Fn14150(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14151 github.com/goccy/linuxwasm2go/p3.Fn14151
func Fn14151(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14152 github.com/goccy/linuxwasm2go/p5.Fn14152
func Fn14152(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14157 github.com/goccy/linuxwasm2go/p5.Fn14157
func Fn14157(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14158 github.com/goccy/linuxwasm2go/p5.Fn14158
func Fn14158(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14161 github.com/goccy/linuxwasm2go/p4.Fn14161
func Fn14161(m *base.Module, l0 int64) int32
//go:linkname Fn14170 github.com/goccy/linuxwasm2go/p5.Fn14170
func Fn14170(m *base.Module, l0 int64) int32
//go:linkname Fn14180 github.com/goccy/linuxwasm2go/p5.Fn14180
func Fn14180(m *base.Module, l0 int64) int32
//go:linkname Fn14182 github.com/goccy/linuxwasm2go/p5.Fn14182
func Fn14182(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14190 github.com/goccy/linuxwasm2go/p1.Fn14190
func Fn14190(m *base.Module, l0 int64) int32
//go:linkname Fn14192 github.com/goccy/linuxwasm2go/p2.Fn14192
func Fn14192(m *base.Module, l0 int64) int32
//go:linkname Fn14193 github.com/goccy/linuxwasm2go/p4.Fn14193
func Fn14193(m *base.Module, l0 int64) int32
//go:linkname Fn14194 github.com/goccy/linuxwasm2go/p3.Fn14194
func Fn14194(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14199 github.com/goccy/linuxwasm2go/p5.Fn14199
func Fn14199(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn14201 github.com/goccy/linuxwasm2go/p3.Fn14201
func Fn14201(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p4.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14233 github.com/goccy/linuxwasm2go/p5.Fn14233
func Fn14233(m *base.Module, l0 int64)
//go:linkname Fn14238 github.com/goccy/linuxwasm2go/p5.Fn14238
func Fn14238(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14250 github.com/goccy/linuxwasm2go/p5.Fn14250
func Fn14250(m *base.Module, l0 int64)
//go:linkname Fn14274 github.com/goccy/linuxwasm2go/p5.Fn14274
func Fn14274(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14287 github.com/goccy/linuxwasm2go/p4.Fn14287
func Fn14287(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn14288 github.com/goccy/linuxwasm2go/p5.Fn14288
func Fn14288(m *base.Module, l0 int64)
//go:linkname Fn14293 github.com/goccy/linuxwasm2go/p5.Fn14293
func Fn14293(m *base.Module, l0 int64) int32
//go:linkname Fn14297 github.com/goccy/linuxwasm2go/p5.Fn14297
func Fn14297(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14309 github.com/goccy/linuxwasm2go/p2.Fn14309
func Fn14309(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn14313 github.com/goccy/linuxwasm2go/p5.Fn14313
func Fn14313(m *base.Module, l0 int64)
//go:linkname Fn14338 github.com/goccy/linuxwasm2go/p5.Fn14338
func Fn14338(m *base.Module, l0 int64)
//go:linkname Fn14359 github.com/goccy/linuxwasm2go/p5.Fn14359
func Fn14359(m *base.Module, l0 int64)
//go:linkname Fn14361 github.com/goccy/linuxwasm2go/p4.Fn14361
func Fn14361(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14384 github.com/goccy/linuxwasm2go/p5.Fn14384
func Fn14384(m *base.Module, l0 int64)
//go:linkname Fn14388 github.com/goccy/linuxwasm2go/p3.Fn14388
func Fn14388(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14434 github.com/goccy/linuxwasm2go/p0.Fn14434
func Fn14434(m *base.Module, l0 int64)
//go:linkname Fn14435 github.com/goccy/linuxwasm2go/p0.Fn14435
func Fn14435(m *base.Module, l0 int64)
//go:linkname Fn14437 github.com/goccy/linuxwasm2go/p3.Fn14437
func Fn14437(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14440 github.com/goccy/linuxwasm2go/p0.Fn14440
func Fn14440(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn14456 github.com/goccy/linuxwasm2go/p5.Fn14456
func Fn14456(m *base.Module, l0 int64) int64
//go:linkname Fn14464 github.com/goccy/linuxwasm2go/p3.Fn14464
func Fn14464(m *base.Module, l0 int64) int32
//go:linkname Fn14466 github.com/goccy/linuxwasm2go/p5.Fn14466
func Fn14466(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14467 github.com/goccy/linuxwasm2go/p5.Fn14467
func Fn14467(m *base.Module, l0 int64)
//go:linkname Fn14469 github.com/goccy/linuxwasm2go/p5.Fn14469
func Fn14469(m *base.Module, l0 int64)
//go:linkname Fn14480 github.com/goccy/linuxwasm2go/p3.Fn14480
func Fn14480(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p3.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14496 github.com/goccy/linuxwasm2go/p5.Fn14496
func Fn14496(m *base.Module, l0 int64) int64
//go:linkname Fn14497 github.com/goccy/linuxwasm2go/p4.Fn14497
func Fn14497(m *base.Module, l0 int64) int64
//go:linkname Fn14517 github.com/goccy/linuxwasm2go/p0.Fn14517
func Fn14517(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14518 github.com/goccy/linuxwasm2go/p5.Fn14518
func Fn14518(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14519 github.com/goccy/linuxwasm2go/p0.Fn14519
func Fn14519(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14522 github.com/goccy/linuxwasm2go/p0.Fn14522
func Fn14522(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14524 github.com/goccy/linuxwasm2go/p4.Fn14524
func Fn14524(m *base.Module, l0 int64)
//go:linkname Fn14527 github.com/goccy/linuxwasm2go/p0.Fn14527
func Fn14527(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14529 github.com/goccy/linuxwasm2go/p0.Fn14529
func Fn14529(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p5.Fn14538
func Fn14538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p5.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14543 github.com/goccy/linuxwasm2go/p0.Fn14543
func Fn14543(m *base.Module, l0 int64)
//go:linkname Fn14546 github.com/goccy/linuxwasm2go/p0.Fn14546
func Fn14546(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14548 github.com/goccy/linuxwasm2go/p4.Fn14548
func Fn14548(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14549 github.com/goccy/linuxwasm2go/p3.Fn14549
func Fn14549(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14551 github.com/goccy/linuxwasm2go/p4.Fn14551
func Fn14551(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p4.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14560 github.com/goccy/linuxwasm2go/p4.Fn14560
func Fn14560(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14563 github.com/goccy/linuxwasm2go/p4.Fn14563
func Fn14563(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn14565 github.com/goccy/linuxwasm2go/p4.Fn14565
func Fn14565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn14568 github.com/goccy/linuxwasm2go/p0.Fn14568
func Fn14568(m *base.Module, l0 int64, l1 int64, l2 int64) int64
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
//go:linkname Fn14615 github.com/goccy/linuxwasm2go/p4.Fn14615
func Fn14615(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p5.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p0.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14625 github.com/goccy/linuxwasm2go/p5.Fn14625
func Fn14625(m *base.Module, l0 int64)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p5.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14632 github.com/goccy/linuxwasm2go/p4.Fn14632
func Fn14632(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14634 github.com/goccy/linuxwasm2go/p5.Fn14634
func Fn14634(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14635 github.com/goccy/linuxwasm2go/p0.Fn14635
func Fn14635(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p0.Fn14637
func Fn14637(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14639 github.com/goccy/linuxwasm2go/p4.Fn14639
func Fn14639(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn14641 github.com/goccy/linuxwasm2go/p0.Fn14641
func Fn14641(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn14645 github.com/goccy/linuxwasm2go/p5.Fn14645
func Fn14645(m *base.Module, l0 int64)
//go:linkname Fn15673 github.com/goccy/linuxwasm2go/p3.Fn15673
func Fn15673(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn15674 github.com/goccy/linuxwasm2go/p0.Fn15674
func Fn15674(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn15695 github.com/goccy/linuxwasm2go/p2.Fn15695
func Fn15695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15730 github.com/goccy/linuxwasm2go/p4.Fn15730
func Fn15730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn15743 github.com/goccy/linuxwasm2go/p3.Fn15743
func Fn15743(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15756 github.com/goccy/linuxwasm2go/p4.Fn15756
func Fn15756(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15757 github.com/goccy/linuxwasm2go/p4.Fn15757
func Fn15757(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn15758 github.com/goccy/linuxwasm2go/p4.Fn15758
func Fn15758(m *base.Module, l0 int64, l1 int64, l2 int32) int32
