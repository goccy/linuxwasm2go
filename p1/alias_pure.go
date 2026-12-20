//go:build !arm64 && (!amd64 || !amd64.v2)

package p1

import (
	base "github.com/goccy/linuxwasm2go/base"
	_ "unsafe"
)
//go:linkname Fn98 github.com/goccy/linuxwasm2go/p4.Fn98
func Fn98(m *base.Module, l0 int64)
//go:linkname Fn100 github.com/goccy/linuxwasm2go/p6.Fn100
func Fn100(m *base.Module, l0 int64) int32
//go:linkname Fn112 github.com/goccy/linuxwasm2go/p4.Fn112
func Fn112(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn149 github.com/goccy/linuxwasm2go/p0.Fn149
func Fn149(m *base.Module, l0 int64)
//go:linkname Fn150 github.com/goccy/linuxwasm2go/p0.Fn150
func Fn150(m *base.Module)
//go:linkname Fn198 github.com/goccy/linuxwasm2go/p6.Fn198
func Fn198(m *base.Module) int64
//go:linkname Fn203 github.com/goccy/linuxwasm2go/p6.Fn203
func Fn203(m *base.Module)
//go:linkname Fn204 github.com/goccy/linuxwasm2go/p6.Fn204
func Fn204(m *base.Module, l0 int64) int64
//go:linkname Fn207 github.com/goccy/linuxwasm2go/p0.Fn207
func Fn207(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn208 github.com/goccy/linuxwasm2go/p0.Fn208
func Fn208(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn209 github.com/goccy/linuxwasm2go/p0.Fn209
func Fn209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn210 github.com/goccy/linuxwasm2go/p0.Fn210
func Fn210(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn215 github.com/goccy/linuxwasm2go/p6.Fn215
func Fn215(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn217 github.com/goccy/linuxwasm2go/p6.Fn217
func Fn217(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn221 github.com/goccy/linuxwasm2go/p0.Fn221
func Fn221(m *base.Module, l0 int64)
//go:linkname Fn225 github.com/goccy/linuxwasm2go/p4.Fn225
func Fn225(m *base.Module, l0 int64) int64
//go:linkname Fn226 github.com/goccy/linuxwasm2go/p0.Fn226
func Fn226(m *base.Module, l0 int64)
//go:linkname Fn230 github.com/goccy/linuxwasm2go/p6.Fn230
func Fn230(m *base.Module, l0 int64) int64
//go:linkname Fn232 github.com/goccy/linuxwasm2go/p0.Fn232
func Fn232(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn233 github.com/goccy/linuxwasm2go/p0.Fn233
func Fn233(m *base.Module, l0 int64)
//go:linkname Fn237 github.com/goccy/linuxwasm2go/p6.Fn237
func Fn237(m *base.Module, l0 int64) int64
//go:linkname Fn252 github.com/goccy/linuxwasm2go/p6.Fn252
func Fn252(m *base.Module, l0 int64)
//go:linkname Fn254 github.com/goccy/linuxwasm2go/p6.Fn254
func Fn254(m *base.Module, l0 int64) int64
//go:linkname Fn261 github.com/goccy/linuxwasm2go/p6.Fn261
func Fn261(m *base.Module) int32
//go:linkname Fn263 github.com/goccy/linuxwasm2go/p0.Fn263
func Fn263(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn266 github.com/goccy/linuxwasm2go/p0.Fn266
func Fn266(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn278 github.com/goccy/linuxwasm2go/p4.Fn278
func Fn278(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn285 github.com/goccy/linuxwasm2go/p0.Fn285
func Fn285(m *base.Module, l0 int64)
//go:linkname Fn286 github.com/goccy/linuxwasm2go/p0.Fn286
func Fn286(m *base.Module, l0 int64)
//go:linkname Fn287 github.com/goccy/linuxwasm2go/p6.Fn287
func Fn287(m *base.Module) int32
//go:linkname Fn293 github.com/goccy/linuxwasm2go/p6.Fn293
func Fn293(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn359 github.com/goccy/linuxwasm2go/p0.Fn359
func Fn359(m *base.Module, l0 int32) int32
//go:linkname Fn361 github.com/goccy/linuxwasm2go/p6.Fn361
func Fn361(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn363 github.com/goccy/linuxwasm2go/p6.Fn363
func Fn363(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn365 github.com/goccy/linuxwasm2go/p0.Fn365
func Fn365(m *base.Module, l0 int64)
//go:linkname Fn367 github.com/goccy/linuxwasm2go/p5.Fn367
func Fn367(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn385 github.com/goccy/linuxwasm2go/p0.Fn385
func Fn385(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn398 github.com/goccy/linuxwasm2go/p0.Fn398
func Fn398(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn402 github.com/goccy/linuxwasm2go/p0.Fn402
func Fn402(m *base.Module, l0 int32, l1 int64, l2 int32)
//go:linkname Fn405 github.com/goccy/linuxwasm2go/p0.Fn405
func Fn405(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn407 github.com/goccy/linuxwasm2go/p0.Fn407
func Fn407(m *base.Module, l0 int64)
//go:linkname Fn411 github.com/goccy/linuxwasm2go/p0.Fn411
func Fn411(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn413 github.com/goccy/linuxwasm2go/p0.Fn413
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int32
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
//go:linkname Fn506 github.com/goccy/linuxwasm2go/p0.Fn506
func Fn506(m *base.Module, l0 int64, l1 int32, l2 int64) int32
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
//go:linkname Fn535 github.com/goccy/linuxwasm2go/p2.Fn535
func Fn535(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int64
//go:linkname Fn540 github.com/goccy/linuxwasm2go/p4.Fn540
func Fn540(m *base.Module, l0 int64)
//go:linkname Fn547 github.com/goccy/linuxwasm2go/p5.Fn547
func Fn547(m *base.Module, l0 int64)
//go:linkname Fn548 github.com/goccy/linuxwasm2go/p0.Fn548
func Fn548(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn560 github.com/goccy/linuxwasm2go/p4.Fn560
func Fn560(m *base.Module, l0 int64) int64
//go:linkname Fn565 github.com/goccy/linuxwasm2go/p4.Fn565
func Fn565(m *base.Module, l0 int64)
//go:linkname Fn568 github.com/goccy/linuxwasm2go/p6.Fn568
func Fn568(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn596 github.com/goccy/linuxwasm2go/p0.Fn596
func Fn596(m *base.Module, l0 int64)
//go:linkname Fn597 github.com/goccy/linuxwasm2go/p0.Fn597
func Fn597(m *base.Module, l0 int64)
//go:linkname Fn614 github.com/goccy/linuxwasm2go/p6.Fn614
func Fn614(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn615 github.com/goccy/linuxwasm2go/p6.Fn615
func Fn615(m *base.Module, l0 int64) int32
//go:linkname Fn616 github.com/goccy/linuxwasm2go/p6.Fn616
func Fn616(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn626 github.com/goccy/linuxwasm2go/p0.Fn626
func Fn626(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn627 github.com/goccy/linuxwasm2go/p0.Fn627
func Fn627(m *base.Module)
//go:linkname Fn629 github.com/goccy/linuxwasm2go/p4.Fn629
func Fn629(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64) int64
//go:linkname Fn675 github.com/goccy/linuxwasm2go/p6.Fn675
func Fn675(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn676 github.com/goccy/linuxwasm2go/p5.Fn676
func Fn676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int64
//go:linkname Fn677 github.com/goccy/linuxwasm2go/p6.Fn677
func Fn677(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn679 github.com/goccy/linuxwasm2go/p6.Fn679
func Fn679(m *base.Module, l0 int64) int32
//go:linkname Fn681 github.com/goccy/linuxwasm2go/p6.Fn681
func Fn681(m *base.Module, l0 int64)
//go:linkname Fn695 github.com/goccy/linuxwasm2go/p0.Fn695
func Fn695(m *base.Module, l0 int64)
//go:linkname Fn702 github.com/goccy/linuxwasm2go/p6.Fn702
func Fn702(m *base.Module, l0 int64)
//go:linkname Fn703 github.com/goccy/linuxwasm2go/p4.Fn703
func Fn703(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn704 github.com/goccy/linuxwasm2go/p5.Fn704
func Fn704(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn772 github.com/goccy/linuxwasm2go/p0.Fn772
func Fn772(m *base.Module, l0 int64)
//go:linkname Fn781 github.com/goccy/linuxwasm2go/p6.Fn781
func Fn781(m *base.Module, l0 int32) int32
//go:linkname Fn791 github.com/goccy/linuxwasm2go/p0.Fn791
func Fn791(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn792 github.com/goccy/linuxwasm2go/p0.Fn792
func Fn792(m *base.Module, l0 int64)
//go:linkname Fn794 github.com/goccy/linuxwasm2go/p6.Fn794
func Fn794(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn795 github.com/goccy/linuxwasm2go/p0.Fn795
func Fn795(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn800 github.com/goccy/linuxwasm2go/p0.Fn800
func Fn800(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn802 github.com/goccy/linuxwasm2go/p0.Fn802
func Fn802(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn805 github.com/goccy/linuxwasm2go/p0.Fn805
func Fn805(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn978 github.com/goccy/linuxwasm2go/p6.Fn978
func Fn978(m *base.Module, l0 int64)
//go:linkname Fn984 github.com/goccy/linuxwasm2go/p2.Fn984
func Fn984(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn1008 github.com/goccy/linuxwasm2go/p6.Fn1008
func Fn1008(m *base.Module) int64
//go:linkname Fn1014 github.com/goccy/linuxwasm2go/p0.Fn1014
func Fn1014(m *base.Module, l0 int64)
//go:linkname Fn1015 github.com/goccy/linuxwasm2go/p0.Fn1015
func Fn1015(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn1016 github.com/goccy/linuxwasm2go/p6.Fn1016
func Fn1016(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1017 github.com/goccy/linuxwasm2go/p0.Fn1017
func Fn1017(m *base.Module, l0 int64)
//go:linkname Fn1022 github.com/goccy/linuxwasm2go/p6.Fn1022
func Fn1022(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1024 github.com/goccy/linuxwasm2go/p6.Fn1024
func Fn1024(m *base.Module, l0 int64)
//go:linkname Fn1029 github.com/goccy/linuxwasm2go/p6.Fn1029
func Fn1029(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1030 github.com/goccy/linuxwasm2go/p6.Fn1030
func Fn1030(m *base.Module, l0 int64)
//go:linkname Fn1031 github.com/goccy/linuxwasm2go/p4.Fn1031
func Fn1031(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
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
//go:linkname Fn1070 github.com/goccy/linuxwasm2go/p6.Fn1070
func Fn1070(m *base.Module, l0 int64)
//go:linkname Fn1073 github.com/goccy/linuxwasm2go/p2.Fn1073
func Fn1073(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn1125 github.com/goccy/linuxwasm2go/p6.Fn1125
func Fn1125(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1129 github.com/goccy/linuxwasm2go/p6.Fn1129
func Fn1129(m *base.Module, l0 int64)
//go:linkname Fn1130 github.com/goccy/linuxwasm2go/p0.Fn1130
func Fn1130(m *base.Module, l0 int64)
//go:linkname Fn1131 github.com/goccy/linuxwasm2go/p0.Fn1131
func Fn1131(m *base.Module, l0 int64, l1 int64, l2 int32) int64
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
//go:linkname Fn1146 github.com/goccy/linuxwasm2go/p0.Fn1146
func Fn1146(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn1150 github.com/goccy/linuxwasm2go/p0.Fn1150
func Fn1150(m *base.Module, l0 int64)
//go:linkname Fn1165 github.com/goccy/linuxwasm2go/p0.Fn1165
func Fn1165(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1187 github.com/goccy/linuxwasm2go/p0.Fn1187
func Fn1187(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1207 github.com/goccy/linuxwasm2go/p0.Fn1207
func Fn1207(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1208 github.com/goccy/linuxwasm2go/p0.Fn1208
func Fn1208(m *base.Module, l0 int64) int32
//go:linkname Fn1246 github.com/goccy/linuxwasm2go/p6.Fn1246
func Fn1246(m *base.Module, l0 int64) int32
//go:linkname Fn1249 github.com/goccy/linuxwasm2go/p6.Fn1249
func Fn1249(m *base.Module, l0 int32) int64
//go:linkname Fn1257 github.com/goccy/linuxwasm2go/p5.Fn1257
func Fn1257(m *base.Module, l0 int64)
//go:linkname Fn1297 github.com/goccy/linuxwasm2go/p0.Fn1297
func Fn1297(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1300 github.com/goccy/linuxwasm2go/p5.Fn1300
func Fn1300(m *base.Module)
//go:linkname Fn1301 github.com/goccy/linuxwasm2go/p6.Fn1301
func Fn1301(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1303 github.com/goccy/linuxwasm2go/p6.Fn1303
func Fn1303(m *base.Module)
//go:linkname Fn1308 github.com/goccy/linuxwasm2go/p6.Fn1308
func Fn1308(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn1310 github.com/goccy/linuxwasm2go/p0.Fn1310
func Fn1310(m *base.Module, l0 int32, l1 int64)
//go:linkname Fn1313 github.com/goccy/linuxwasm2go/p6.Fn1313
func Fn1313(m *base.Module, l0 int32)
//go:linkname Fn1326 github.com/goccy/linuxwasm2go/p4.Fn1326
func Fn1326(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn1330 github.com/goccy/linuxwasm2go/p6.Fn1330
func Fn1330(m *base.Module, l0 int64)
//go:linkname Fn1331 github.com/goccy/linuxwasm2go/p0.Fn1331
func Fn1331(m *base.Module, l0 int64)
//go:linkname Fn1340 github.com/goccy/linuxwasm2go/p6.Fn1340
func Fn1340(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn1342 github.com/goccy/linuxwasm2go/p6.Fn1342
func Fn1342(m *base.Module, l0 int32) int64
//go:linkname Fn1343 github.com/goccy/linuxwasm2go/p6.Fn1343
func Fn1343(m *base.Module, l0 int32) int64
//go:linkname Fn1346 github.com/goccy/linuxwasm2go/p6.Fn1346
func Fn1346(m *base.Module, l0 int64) int64
//go:linkname Fn1355 github.com/goccy/linuxwasm2go/p6.Fn1355
func Fn1355(m *base.Module, l0 int64) int64
//go:linkname Fn1356 github.com/goccy/linuxwasm2go/p0.Fn1356
func Fn1356(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1357 github.com/goccy/linuxwasm2go/p6.Fn1357
func Fn1357(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn1358 github.com/goccy/linuxwasm2go/p0.Fn1358
func Fn1358(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn1361 github.com/goccy/linuxwasm2go/p0.Fn1361
func Fn1361(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn1381 github.com/goccy/linuxwasm2go/p0.Fn1381
func Fn1381(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn1382 github.com/goccy/linuxwasm2go/p0.Fn1382
func Fn1382(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn1383 github.com/goccy/linuxwasm2go/p0.Fn1383
func Fn1383(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1384 github.com/goccy/linuxwasm2go/p0.Fn1384
func Fn1384(m *base.Module, l0 int64)
//go:linkname Fn1386 github.com/goccy/linuxwasm2go/p0.Fn1386
func Fn1386(m *base.Module)
//go:linkname Fn1392 github.com/goccy/linuxwasm2go/p0.Fn1392
func Fn1392(m *base.Module, l0 int64) int64
//go:linkname Fn1393 github.com/goccy/linuxwasm2go/p5.Fn1393
func Fn1393(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn1395 github.com/goccy/linuxwasm2go/p4.Fn1395
func Fn1395(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn1406 github.com/goccy/linuxwasm2go/p0.Fn1406
func Fn1406(m *base.Module, l0 int64) int64
//go:linkname Fn1415 github.com/goccy/linuxwasm2go/p0.Fn1415
func Fn1415(m *base.Module, l0 int32)
//go:linkname Fn1419 github.com/goccy/linuxwasm2go/p0.Fn1419
func Fn1419(m *base.Module, l0 int64)
//go:linkname Fn1420 github.com/goccy/linuxwasm2go/p0.Fn1420
func Fn1420(m *base.Module) int64
//go:linkname Fn1421 github.com/goccy/linuxwasm2go/p0.Fn1421
func Fn1421(m *base.Module, l0 int32) int64
//go:linkname Fn1422 github.com/goccy/linuxwasm2go/p6.Fn1422
func Fn1422(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn1423 github.com/goccy/linuxwasm2go/p6.Fn1423
func Fn1423(m *base.Module) int64
//go:linkname Fn1424 github.com/goccy/linuxwasm2go/p5.Fn1424
func Fn1424(m *base.Module, l0 int64)
//go:linkname Fn1432 github.com/goccy/linuxwasm2go/p5.Fn1432
func Fn1432(m *base.Module, l0 int64)
//go:linkname Fn1439 github.com/goccy/linuxwasm2go/p6.Fn1439
func Fn1439(m *base.Module, l0 int64)
//go:linkname Fn1441 github.com/goccy/linuxwasm2go/p5.Fn1441
func Fn1441(m *base.Module) int64
//go:linkname Fn1442 github.com/goccy/linuxwasm2go/p6.Fn1442
func Fn1442(m *base.Module) int64
//go:linkname Fn1517 github.com/goccy/linuxwasm2go/p0.Fn1517
func Fn1517(m *base.Module, l0 int64)
//go:linkname Fn1530 github.com/goccy/linuxwasm2go/p0.Fn1530
func Fn1530(m *base.Module, l0 int64)
//go:linkname Fn1565 github.com/goccy/linuxwasm2go/p4.Fn1565
func Fn1565(m *base.Module, l0 int64, l1 int64, l2 int64)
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
//go:linkname Fn1628 github.com/goccy/linuxwasm2go/p0.Fn1628
func Fn1628(m *base.Module, l0 int64)
//go:linkname Fn1653 github.com/goccy/linuxwasm2go/p0.Fn1653
func Fn1653(m *base.Module, l0 int64)
//go:linkname Fn1654 github.com/goccy/linuxwasm2go/p3.Fn1654
func Fn1654(m *base.Module, l0 int32, l1 int32) int32
//go:linkname Fn1678 github.com/goccy/linuxwasm2go/p6.Fn1678
func Fn1678(m *base.Module)
//go:linkname Fn1681 github.com/goccy/linuxwasm2go/p0.Fn1681
func Fn1681(m *base.Module, l0 int64)
//go:linkname Fn1713 github.com/goccy/linuxwasm2go/p2.Fn1713
func Fn1713(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn1715 github.com/goccy/linuxwasm2go/p0.Fn1715
func Fn1715(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn1736 github.com/goccy/linuxwasm2go/p4.Fn1736
func Fn1736(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1737 github.com/goccy/linuxwasm2go/p5.Fn1737
func Fn1737(m *base.Module, l0 int64)
//go:linkname Fn1803 github.com/goccy/linuxwasm2go/p0.Fn1803
func Fn1803(m *base.Module, l0 int64)
//go:linkname Fn1835 github.com/goccy/linuxwasm2go/p0.Fn1835
func Fn1835(m *base.Module, l0 int64)
//go:linkname Fn1851 github.com/goccy/linuxwasm2go/p0.Fn1851
func Fn1851(m *base.Module, l0 int64)
//go:linkname Fn1855 github.com/goccy/linuxwasm2go/p3.Fn1855
func Fn1855(m *base.Module, l0 int64) int32
//go:linkname Fn1858 github.com/goccy/linuxwasm2go/p0.Fn1858
func Fn1858(m *base.Module, l0 int64)
//go:linkname Fn1859 github.com/goccy/linuxwasm2go/p5.Fn1859
func Fn1859(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1860 github.com/goccy/linuxwasm2go/p5.Fn1860
func Fn1860(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1861 github.com/goccy/linuxwasm2go/p5.Fn1861
func Fn1861(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1863 github.com/goccy/linuxwasm2go/p5.Fn1863
func Fn1863(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1864 github.com/goccy/linuxwasm2go/p5.Fn1864
func Fn1864(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn1880 github.com/goccy/linuxwasm2go/p6.Fn1880
func Fn1880(m *base.Module, l0 int64) int32
//go:linkname Fn1890 github.com/goccy/linuxwasm2go/p0.Fn1890
func Fn1890(m *base.Module, l0 int64)
//go:linkname Fn1924 github.com/goccy/linuxwasm2go/p6.Fn1924
func Fn1924(m *base.Module, l0 int64)
//go:linkname Fn1926 github.com/goccy/linuxwasm2go/p5.Fn1926
func Fn1926(m *base.Module, l0 int32) int64
//go:linkname Fn1927 github.com/goccy/linuxwasm2go/p6.Fn1927
func Fn1927(m *base.Module, l0 int64)
//go:linkname Fn1930 github.com/goccy/linuxwasm2go/p0.Fn1930
func Fn1930(m *base.Module, l0 int64)
//go:linkname Fn1973 github.com/goccy/linuxwasm2go/p6.Fn1973
func Fn1973(m *base.Module, l0 int64) int32
//go:linkname Fn1975 github.com/goccy/linuxwasm2go/p0.Fn1975
func Fn1975(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn1981 github.com/goccy/linuxwasm2go/p5.Fn1981
func Fn1981(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn1986 github.com/goccy/linuxwasm2go/p0.Fn1986
func Fn1986(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn1987 github.com/goccy/linuxwasm2go/p0.Fn1987
func Fn1987(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn1988 github.com/goccy/linuxwasm2go/p6.Fn1988
func Fn1988(m *base.Module, l0 int64)
//go:linkname Fn1990 github.com/goccy/linuxwasm2go/p6.Fn1990
func Fn1990(m *base.Module, l0 int64)
//go:linkname Fn1992 github.com/goccy/linuxwasm2go/p0.Fn1992
func Fn1992(m *base.Module, l0 int64)
//go:linkname Fn1995 github.com/goccy/linuxwasm2go/p0.Fn1995
func Fn1995(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn2016 github.com/goccy/linuxwasm2go/p4.Fn2016
func Fn2016(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2021 github.com/goccy/linuxwasm2go/p0.Fn2021
func Fn2021(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2034 github.com/goccy/linuxwasm2go/p0.Fn2034
func Fn2034(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2052 github.com/goccy/linuxwasm2go/p6.Fn2052
func Fn2052(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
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
//go:linkname Fn2089 github.com/goccy/linuxwasm2go/p6.Fn2089
func Fn2089(m *base.Module, l0 int64)
//go:linkname Fn2094 github.com/goccy/linuxwasm2go/p3.Fn2094
func Fn2094(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2098 github.com/goccy/linuxwasm2go/p0.Fn2098
func Fn2098(m *base.Module, l0 int64)
//go:linkname Fn2099 github.com/goccy/linuxwasm2go/p0.Fn2099
func Fn2099(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2102 github.com/goccy/linuxwasm2go/p0.Fn2102
func Fn2102(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn2126 github.com/goccy/linuxwasm2go/p6.Fn2126
func Fn2126(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2128 github.com/goccy/linuxwasm2go/p4.Fn2128
func Fn2128(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn2133 github.com/goccy/linuxwasm2go/p6.Fn2133
func Fn2133(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2154 github.com/goccy/linuxwasm2go/p6.Fn2154
func Fn2154(m *base.Module, l0 int32) int64
//go:linkname Fn2155 github.com/goccy/linuxwasm2go/p6.Fn2155
func Fn2155(m *base.Module, l0 int64)
//go:linkname Fn2156 github.com/goccy/linuxwasm2go/p0.Fn2156
func Fn2156(m *base.Module, l0 int64)
//go:linkname Fn2168 github.com/goccy/linuxwasm2go/p2.Fn2168
func Fn2168(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn2175 github.com/goccy/linuxwasm2go/p4.Fn2175
func Fn2175(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn2233 github.com/goccy/linuxwasm2go/p0.Fn2233
func Fn2233(m *base.Module, l0 int64)
//go:linkname Fn2235 github.com/goccy/linuxwasm2go/p0.Fn2235
func Fn2235(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn2237 github.com/goccy/linuxwasm2go/p0.Fn2237
func Fn2237(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2246 github.com/goccy/linuxwasm2go/p6.Fn2246
func Fn2246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn2249 github.com/goccy/linuxwasm2go/p6.Fn2249
func Fn2249(m *base.Module, l0 int64) int64
//go:linkname Fn2253 github.com/goccy/linuxwasm2go/p4.Fn2253
func Fn2253(m *base.Module, l0 int64) int32
//go:linkname Fn2254 github.com/goccy/linuxwasm2go/p5.Fn2254
func Fn2254(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2255 github.com/goccy/linuxwasm2go/p5.Fn2255
func Fn2255(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2262 github.com/goccy/linuxwasm2go/p6.Fn2262
func Fn2262(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2280 github.com/goccy/linuxwasm2go/p4.Fn2280
func Fn2280(m *base.Module, l0 int64) int32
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
//go:linkname Fn2333 github.com/goccy/linuxwasm2go/p6.Fn2333
func Fn2333(m *base.Module) int32
//go:linkname Fn2336 github.com/goccy/linuxwasm2go/p5.Fn2336
func Fn2336(m *base.Module, l0 int64) int64
//go:linkname Fn2340 github.com/goccy/linuxwasm2go/p6.Fn2340
func Fn2340(m *base.Module, l0 int64)
//go:linkname Fn2341 github.com/goccy/linuxwasm2go/p0.Fn2341
func Fn2341(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2365 github.com/goccy/linuxwasm2go/p5.Fn2365
func Fn2365(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2367 github.com/goccy/linuxwasm2go/p4.Fn2367
func Fn2367(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2370 github.com/goccy/linuxwasm2go/p5.Fn2370
func Fn2370(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2372 github.com/goccy/linuxwasm2go/p4.Fn2372
func Fn2372(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2374 github.com/goccy/linuxwasm2go/p6.Fn2374
func Fn2374(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2398 github.com/goccy/linuxwasm2go/p0.Fn2398
func Fn2398(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn2415 github.com/goccy/linuxwasm2go/p0.Fn2415
func Fn2415(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2416 github.com/goccy/linuxwasm2go/p0.Fn2416
func Fn2416(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2417 github.com/goccy/linuxwasm2go/p0.Fn2417
func Fn2417(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2419 github.com/goccy/linuxwasm2go/p0.Fn2419
func Fn2419(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2421 github.com/goccy/linuxwasm2go/p0.Fn2421
func Fn2421(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2423 github.com/goccy/linuxwasm2go/p0.Fn2423
func Fn2423(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn2425 github.com/goccy/linuxwasm2go/p6.Fn2425
func Fn2425(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2427 github.com/goccy/linuxwasm2go/p6.Fn2427
func Fn2427(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn2428 github.com/goccy/linuxwasm2go/p4.Fn2428
func Fn2428(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2438 github.com/goccy/linuxwasm2go/p0.Fn2438
func Fn2438(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2440 github.com/goccy/linuxwasm2go/p6.Fn2440
func Fn2440(m *base.Module, l0 int64)
//go:linkname Fn2447 github.com/goccy/linuxwasm2go/p4.Fn2447
func Fn2447(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn2455 github.com/goccy/linuxwasm2go/p0.Fn2455
func Fn2455(m *base.Module)
//go:linkname Fn2456 github.com/goccy/linuxwasm2go/p0.Fn2456
func Fn2456(m *base.Module)
//go:linkname Fn2469 github.com/goccy/linuxwasm2go/p6.Fn2469
func Fn2469(m *base.Module, l0 int64)
//go:linkname Fn2474 github.com/goccy/linuxwasm2go/p6.Fn2474
func Fn2474(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn2477 github.com/goccy/linuxwasm2go/p6.Fn2477
func Fn2477(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2487 github.com/goccy/linuxwasm2go/p0.Fn2487
func Fn2487(m *base.Module, l0 int64)
//go:linkname Fn2488 github.com/goccy/linuxwasm2go/p0.Fn2488
func Fn2488(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2500 github.com/goccy/linuxwasm2go/p0.Fn2500
func Fn2500(m *base.Module, l0 int64)
//go:linkname Fn2501 github.com/goccy/linuxwasm2go/p6.Fn2501
func Fn2501(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2502 github.com/goccy/linuxwasm2go/p0.Fn2502
func Fn2502(m *base.Module, l0 int64)
//go:linkname Fn2503 github.com/goccy/linuxwasm2go/p0.Fn2503
func Fn2503(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn2504 github.com/goccy/linuxwasm2go/p4.Fn2504
func Fn2504(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn2506 github.com/goccy/linuxwasm2go/p3.Fn2506
func Fn2506(m *base.Module, l0 int64) int64
//go:linkname Fn2513 github.com/goccy/linuxwasm2go/p4.Fn2513
func Fn2513(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2517 github.com/goccy/linuxwasm2go/p5.Fn2517
func Fn2517(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn2527 github.com/goccy/linuxwasm2go/p0.Fn2527
func Fn2527(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2528 github.com/goccy/linuxwasm2go/p0.Fn2528
func Fn2528(m *base.Module, l0 int64) int32
//go:linkname Fn2540 github.com/goccy/linuxwasm2go/p0.Fn2540
func Fn2540(m *base.Module, l0 int64) int32
//go:linkname Fn2546 github.com/goccy/linuxwasm2go/p0.Fn2546
func Fn2546(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32)
//go:linkname Fn2547 github.com/goccy/linuxwasm2go/p0.Fn2547
func Fn2547(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn2558 github.com/goccy/linuxwasm2go/p0.Fn2558
func Fn2558(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2560 github.com/goccy/linuxwasm2go/p5.Fn2560
func Fn2560(m *base.Module, l0 int64) int32
//go:linkname Fn2561 github.com/goccy/linuxwasm2go/p5.Fn2561
func Fn2561(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn2562 github.com/goccy/linuxwasm2go/p4.Fn2562
func Fn2562(m *base.Module, l0 int64) int32
//go:linkname Fn2565 github.com/goccy/linuxwasm2go/p0.Fn2565
func Fn2565(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2566 github.com/goccy/linuxwasm2go/p0.Fn2566
func Fn2566(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2568 github.com/goccy/linuxwasm2go/p5.Fn2568
func Fn2568(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int64
//go:linkname Fn2569 github.com/goccy/linuxwasm2go/p3.Fn2569
func Fn2569(m *base.Module, l0 int64) int64
//go:linkname Fn2570 github.com/goccy/linuxwasm2go/p5.Fn2570
func Fn2570(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int32) int64
//go:linkname Fn2574 github.com/goccy/linuxwasm2go/p5.Fn2574
func Fn2574(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2576 github.com/goccy/linuxwasm2go/p6.Fn2576
func Fn2576(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2579 github.com/goccy/linuxwasm2go/p0.Fn2579
func Fn2579(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2580 github.com/goccy/linuxwasm2go/p0.Fn2580
func Fn2580(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2607 github.com/goccy/linuxwasm2go/p0.Fn2607
func Fn2607(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2616 github.com/goccy/linuxwasm2go/p0.Fn2616
func Fn2616(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn2618 github.com/goccy/linuxwasm2go/p6.Fn2618
func Fn2618(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn2621 github.com/goccy/linuxwasm2go/p0.Fn2621
func Fn2621(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn2626 github.com/goccy/linuxwasm2go/p0.Fn2626
func Fn2626(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn2634 github.com/goccy/linuxwasm2go/p6.Fn2634
func Fn2634(m *base.Module, l0 int64)
//go:linkname Fn2656 github.com/goccy/linuxwasm2go/p2.Fn2656
func Fn2656(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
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
//go:linkname Fn2803 github.com/goccy/linuxwasm2go/p6.Fn2803
func Fn2803(m *base.Module, l0 int64)
//go:linkname Fn2805 github.com/goccy/linuxwasm2go/p0.Fn2805
func Fn2805(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn2811 github.com/goccy/linuxwasm2go/p6.Fn2811
func Fn2811(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2813 github.com/goccy/linuxwasm2go/p0.Fn2813
func Fn2813(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn2818 github.com/goccy/linuxwasm2go/p0.Fn2818
func Fn2818(m *base.Module, l0 int64) int64
//go:linkname Fn2825 github.com/goccy/linuxwasm2go/p0.Fn2825
func Fn2825(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn2827 github.com/goccy/linuxwasm2go/p0.Fn2827
func Fn2827(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn2872 github.com/goccy/linuxwasm2go/p0.Fn2872
func Fn2872(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn2905 github.com/goccy/linuxwasm2go/p0.Fn2905
func Fn2905(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn2921 github.com/goccy/linuxwasm2go/p5.Fn2921
func Fn2921(m *base.Module, l0 int64) int32
//go:linkname Fn2923 github.com/goccy/linuxwasm2go/p5.Fn2923
func Fn2923(m *base.Module, l0 int64) int32
//go:linkname Fn2925 github.com/goccy/linuxwasm2go/p4.Fn2925
func Fn2925(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2932 github.com/goccy/linuxwasm2go/p3.Fn2932
func Fn2932(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn2938 github.com/goccy/linuxwasm2go/p4.Fn2938
func Fn2938(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn2959 github.com/goccy/linuxwasm2go/p6.Fn2959
func Fn2959(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2960 github.com/goccy/linuxwasm2go/p0.Fn2960
func Fn2960(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2961 github.com/goccy/linuxwasm2go/p6.Fn2961
func Fn2961(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn2964 github.com/goccy/linuxwasm2go/p4.Fn2964
func Fn2964(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2971 github.com/goccy/linuxwasm2go/p0.Fn2971
func Fn2971(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn2983 github.com/goccy/linuxwasm2go/p6.Fn2983
func Fn2983(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn2986 github.com/goccy/linuxwasm2go/p0.Fn2986
func Fn2986(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn2991 github.com/goccy/linuxwasm2go/p0.Fn2991
func Fn2991(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn2992 github.com/goccy/linuxwasm2go/p0.Fn2992
func Fn2992(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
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
//go:linkname Fn3059 github.com/goccy/linuxwasm2go/p3.Fn3059
func Fn3059(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3061 github.com/goccy/linuxwasm2go/p3.Fn3061
func Fn3061(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3073 github.com/goccy/linuxwasm2go/p6.Fn3073
func Fn3073(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3096 github.com/goccy/linuxwasm2go/p6.Fn3096
func Fn3096(m *base.Module, l0 int64)
//go:linkname Fn3104 github.com/goccy/linuxwasm2go/p4.Fn3104
func Fn3104(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3126 github.com/goccy/linuxwasm2go/p4.Fn3126
func Fn3126(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn3185 github.com/goccy/linuxwasm2go/p6.Fn3185
func Fn3185(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3186 github.com/goccy/linuxwasm2go/p5.Fn3186
func Fn3186(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn3198 github.com/goccy/linuxwasm2go/p0.Fn3198
func Fn3198(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3199 github.com/goccy/linuxwasm2go/p0.Fn3199
func Fn3199(m *base.Module, l0 int64)
//go:linkname Fn3203 github.com/goccy/linuxwasm2go/p5.Fn3203
func Fn3203(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn3208 github.com/goccy/linuxwasm2go/p4.Fn3208
func Fn3208(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3209 github.com/goccy/linuxwasm2go/p6.Fn3209
func Fn3209(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3212 github.com/goccy/linuxwasm2go/p6.Fn3212
func Fn3212(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn3213 github.com/goccy/linuxwasm2go/p6.Fn3213
func Fn3213(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3214 github.com/goccy/linuxwasm2go/p5.Fn3214
func Fn3214(m *base.Module, l0 int64) int32
//go:linkname Fn3221 github.com/goccy/linuxwasm2go/p6.Fn3221
func Fn3221(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3228 github.com/goccy/linuxwasm2go/p0.Fn3228
func Fn3228(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn3231 github.com/goccy/linuxwasm2go/p0.Fn3231
func Fn3231(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn3238 github.com/goccy/linuxwasm2go/p4.Fn3238
func Fn3238(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn3244 github.com/goccy/linuxwasm2go/p4.Fn3244
func Fn3244(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3246 github.com/goccy/linuxwasm2go/p0.Fn3246
func Fn3246(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3247 github.com/goccy/linuxwasm2go/p0.Fn3247
func Fn3247(m *base.Module, l0 int32, l1 int64) int32
//go:linkname Fn3252 github.com/goccy/linuxwasm2go/p4.Fn3252
func Fn3252(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3255 github.com/goccy/linuxwasm2go/p3.Fn3255
func Fn3255(m *base.Module, l0 int64) int32
//go:linkname Fn3261 github.com/goccy/linuxwasm2go/p6.Fn3261
func Fn3261(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3271 github.com/goccy/linuxwasm2go/p5.Fn3271
func Fn3271(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn3273 github.com/goccy/linuxwasm2go/p0.Fn3273
func Fn3273(m *base.Module, l0 int64, l1 int32, l2 int32)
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
//go:linkname Fn3310 github.com/goccy/linuxwasm2go/p6.Fn3310
func Fn3310(m *base.Module, l0 int64) int64
//go:linkname Fn3312 github.com/goccy/linuxwasm2go/p0.Fn3312
func Fn3312(m *base.Module, l0 int64)
//go:linkname Fn3321 github.com/goccy/linuxwasm2go/p6.Fn3321
func Fn3321(m *base.Module, l0 int64)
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
//go:linkname Fn3348 github.com/goccy/linuxwasm2go/p6.Fn3348
func Fn3348(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3349 github.com/goccy/linuxwasm2go/p0.Fn3349
func Fn3349(m *base.Module, l0 int64)
//go:linkname Fn3363 github.com/goccy/linuxwasm2go/p0.Fn3363
func Fn3363(m *base.Module, l0 int64) int64
//go:linkname Fn3366 github.com/goccy/linuxwasm2go/p6.Fn3366
func Fn3366(m *base.Module, l0 int64)
//go:linkname Fn3367 github.com/goccy/linuxwasm2go/p6.Fn3367
func Fn3367(m *base.Module, l0 int64)
//go:linkname Fn3368 github.com/goccy/linuxwasm2go/p6.Fn3368
func Fn3368(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3369 github.com/goccy/linuxwasm2go/p6.Fn3369
func Fn3369(m *base.Module, l0 int64)
//go:linkname Fn3372 github.com/goccy/linuxwasm2go/p6.Fn3372
func Fn3372(m *base.Module, l0 int64)
//go:linkname Fn3374 github.com/goccy/linuxwasm2go/p6.Fn3374
func Fn3374(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3375 github.com/goccy/linuxwasm2go/p6.Fn3375
func Fn3375(m *base.Module, l0 int64)
//go:linkname Fn3380 github.com/goccy/linuxwasm2go/p6.Fn3380
func Fn3380(m *base.Module) int32
//go:linkname Fn3381 github.com/goccy/linuxwasm2go/p6.Fn3381
func Fn3381(m *base.Module, l0 int64) int64
//go:linkname Fn3382 github.com/goccy/linuxwasm2go/p6.Fn3382
func Fn3382(m *base.Module, l0 int64)
//go:linkname Fn3383 github.com/goccy/linuxwasm2go/p0.Fn3383
func Fn3383(m *base.Module, l0 int64)
//go:linkname Fn3387 github.com/goccy/linuxwasm2go/p5.Fn3387
func Fn3387(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3389 github.com/goccy/linuxwasm2go/p5.Fn3389
func Fn3389(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3390 github.com/goccy/linuxwasm2go/p6.Fn3390
func Fn3390(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn3394 github.com/goccy/linuxwasm2go/p0.Fn3394
func Fn3394(m *base.Module, l0 int64)
//go:linkname Fn3397 github.com/goccy/linuxwasm2go/p6.Fn3397
func Fn3397(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3399 github.com/goccy/linuxwasm2go/p0.Fn3399
func Fn3399(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3404 github.com/goccy/linuxwasm2go/p5.Fn3404
func Fn3404(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3407 github.com/goccy/linuxwasm2go/p0.Fn3407
func Fn3407(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3414 github.com/goccy/linuxwasm2go/p0.Fn3414
func Fn3414(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3418 github.com/goccy/linuxwasm2go/p6.Fn3418
func Fn3418(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn3429 github.com/goccy/linuxwasm2go/p0.Fn3429
func Fn3429(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn3431 github.com/goccy/linuxwasm2go/p6.Fn3431
func Fn3431(m *base.Module, l0 int64)
//go:linkname Fn3446 github.com/goccy/linuxwasm2go/p0.Fn3446
func Fn3446(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3447 github.com/goccy/linuxwasm2go/p0.Fn3447
func Fn3447(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn3449 github.com/goccy/linuxwasm2go/p0.Fn3449
func Fn3449(m *base.Module, l0 int64)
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
//go:linkname Fn3499 github.com/goccy/linuxwasm2go/p0.Fn3499
func Fn3499(m *base.Module, l0 int64)
//go:linkname Fn3504 github.com/goccy/linuxwasm2go/p5.Fn3504
func Fn3504(m *base.Module, l0 int64) int64
//go:linkname Fn3505 github.com/goccy/linuxwasm2go/p6.Fn3505
func Fn3505(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn3506 github.com/goccy/linuxwasm2go/p0.Fn3506
func Fn3506(m *base.Module, l0 int64)
//go:linkname Fn3507 github.com/goccy/linuxwasm2go/p6.Fn3507
func Fn3507(m *base.Module, l0 int64) int64
//go:linkname Fn3509 github.com/goccy/linuxwasm2go/p0.Fn3509
func Fn3509(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3517 github.com/goccy/linuxwasm2go/p0.Fn3517
func Fn3517(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3519 github.com/goccy/linuxwasm2go/p0.Fn3519
func Fn3519(m *base.Module)
//go:linkname Fn3522 github.com/goccy/linuxwasm2go/p3.Fn3522
func Fn3522(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3524 github.com/goccy/linuxwasm2go/p0.Fn3524
func Fn3524(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3527 github.com/goccy/linuxwasm2go/p4.Fn3527
func Fn3527(m *base.Module, l0 int64) int64
//go:linkname Fn3537 github.com/goccy/linuxwasm2go/p2.Fn3537
func Fn3537(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3545 github.com/goccy/linuxwasm2go/p0.Fn3545
func Fn3545(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn3546 github.com/goccy/linuxwasm2go/p0.Fn3546
func Fn3546(m *base.Module, l0 int64)
//go:linkname Fn3553 github.com/goccy/linuxwasm2go/p3.Fn3553
func Fn3553(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3614 github.com/goccy/linuxwasm2go/p3.Fn3614
func Fn3614(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int32
//go:linkname Fn3616 github.com/goccy/linuxwasm2go/p5.Fn3616
func Fn3616(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn3619 github.com/goccy/linuxwasm2go/p4.Fn3619
func Fn3619(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3649 github.com/goccy/linuxwasm2go/p5.Fn3649
func Fn3649(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3678 github.com/goccy/linuxwasm2go/p6.Fn3678
func Fn3678(m *base.Module, l0 int64) int32
//go:linkname Fn3702 github.com/goccy/linuxwasm2go/p6.Fn3702
func Fn3702(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3721 github.com/goccy/linuxwasm2go/p0.Fn3721
func Fn3721(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn3787 github.com/goccy/linuxwasm2go/p5.Fn3787
func Fn3787(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3799 github.com/goccy/linuxwasm2go/p6.Fn3799
func Fn3799(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3806 github.com/goccy/linuxwasm2go/p6.Fn3806
func Fn3806(m *base.Module, l0 int64) int32
//go:linkname Fn3810 github.com/goccy/linuxwasm2go/p6.Fn3810
func Fn3810(m *base.Module, l0 int64)
//go:linkname Fn3825 github.com/goccy/linuxwasm2go/p6.Fn3825
func Fn3825(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn3829 github.com/goccy/linuxwasm2go/p6.Fn3829
func Fn3829(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn3831 github.com/goccy/linuxwasm2go/p4.Fn3831
func Fn3831(m *base.Module, l0 int64)
//go:linkname Fn3834 github.com/goccy/linuxwasm2go/p6.Fn3834
func Fn3834(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn3854 github.com/goccy/linuxwasm2go/p6.Fn3854
func Fn3854(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn3855 github.com/goccy/linuxwasm2go/p6.Fn3855
func Fn3855(m *base.Module, l0 int64)
//go:linkname Fn3862 github.com/goccy/linuxwasm2go/p6.Fn3862
func Fn3862(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3864 github.com/goccy/linuxwasm2go/p6.Fn3864
func Fn3864(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3865 github.com/goccy/linuxwasm2go/p6.Fn3865
func Fn3865(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn3869 github.com/goccy/linuxwasm2go/p4.Fn3869
func Fn3869(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3870 github.com/goccy/linuxwasm2go/p5.Fn3870
func Fn3870(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn3871 github.com/goccy/linuxwasm2go/p5.Fn3871
func Fn3871(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn3872 github.com/goccy/linuxwasm2go/p0.Fn3872
func Fn3872(m *base.Module, l0 int64)
//go:linkname Fn3877 github.com/goccy/linuxwasm2go/p6.Fn3877
func Fn3877(m *base.Module, l0 int64, l1 int32) int64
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
//go:linkname Fn3938 github.com/goccy/linuxwasm2go/p3.Fn3938
func Fn3938(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3939 github.com/goccy/linuxwasm2go/p6.Fn3939
func Fn3939(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3941 github.com/goccy/linuxwasm2go/p6.Fn3941
func Fn3941(m *base.Module, l0 int64)
//go:linkname Fn3944 github.com/goccy/linuxwasm2go/p4.Fn3944
func Fn3944(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3946 github.com/goccy/linuxwasm2go/p6.Fn3946
func Fn3946(m *base.Module, l0 int64)
//go:linkname Fn3948 github.com/goccy/linuxwasm2go/p6.Fn3948
func Fn3948(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn3950 github.com/goccy/linuxwasm2go/p4.Fn3950
func Fn3950(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn3953 github.com/goccy/linuxwasm2go/p5.Fn3953
func Fn3953(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn3954 github.com/goccy/linuxwasm2go/p5.Fn3954
func Fn3954(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn3972 github.com/goccy/linuxwasm2go/p5.Fn3972
func Fn3972(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn3974 github.com/goccy/linuxwasm2go/p0.Fn3974
func Fn3974(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4016 github.com/goccy/linuxwasm2go/p6.Fn4016
func Fn4016(m *base.Module, l0 int64)
//go:linkname Fn4020 github.com/goccy/linuxwasm2go/p0.Fn4020
func Fn4020(m *base.Module, l0 int64)
//go:linkname Fn4021 github.com/goccy/linuxwasm2go/p0.Fn4021
func Fn4021(m *base.Module, l0 int64)
//go:linkname Fn4024 github.com/goccy/linuxwasm2go/p0.Fn4024
func Fn4024(m *base.Module, l0 int64)
//go:linkname Fn4025 github.com/goccy/linuxwasm2go/p6.Fn4025
func Fn4025(m *base.Module, l0 int64)
//go:linkname Fn4029 github.com/goccy/linuxwasm2go/p3.Fn4029
func Fn4029(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4030 github.com/goccy/linuxwasm2go/p0.Fn4030
func Fn4030(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn4132 github.com/goccy/linuxwasm2go/p0.Fn4132
func Fn4132(m *base.Module, l0 int64)
//go:linkname Fn4166 github.com/goccy/linuxwasm2go/p6.Fn4166
func Fn4166(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn4169 github.com/goccy/linuxwasm2go/p3.Fn4169
func Fn4169(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn4172 github.com/goccy/linuxwasm2go/p5.Fn4172
func Fn4172(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4182 github.com/goccy/linuxwasm2go/p0.Fn4182
func Fn4182(m *base.Module, l0 int64)
//go:linkname Fn4184 github.com/goccy/linuxwasm2go/p5.Fn4184
func Fn4184(m *base.Module, l0 int64)
//go:linkname Fn4185 github.com/goccy/linuxwasm2go/p4.Fn4185
func Fn4185(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4186 github.com/goccy/linuxwasm2go/p0.Fn4186
func Fn4186(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4195 github.com/goccy/linuxwasm2go/p4.Fn4195
func Fn4195(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4197 github.com/goccy/linuxwasm2go/p4.Fn4197
func Fn4197(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn4201 github.com/goccy/linuxwasm2go/p0.Fn4201
func Fn4201(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4235 github.com/goccy/linuxwasm2go/p3.Fn4235
func Fn4235(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn4285 github.com/goccy/linuxwasm2go/p6.Fn4285
func Fn4285(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4286 github.com/goccy/linuxwasm2go/p0.Fn4286
func Fn4286(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4287 github.com/goccy/linuxwasm2go/p6.Fn4287
func Fn4287(m *base.Module, l0 int64) int32
//go:linkname Fn4303 github.com/goccy/linuxwasm2go/p5.Fn4303
func Fn4303(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4502 github.com/goccy/linuxwasm2go/p6.Fn4502
func Fn4502(m *base.Module, l0 int64) int32
//go:linkname Fn4508 github.com/goccy/linuxwasm2go/p4.Fn4508
func Fn4508(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4510 github.com/goccy/linuxwasm2go/p4.Fn4510
func Fn4510(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn4513 github.com/goccy/linuxwasm2go/p6.Fn4513
func Fn4513(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4518 github.com/goccy/linuxwasm2go/p6.Fn4518
func Fn4518(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4595 github.com/goccy/linuxwasm2go/p3.Fn4595
func Fn4595(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn4606 github.com/goccy/linuxwasm2go/p6.Fn4606
func Fn4606(m *base.Module, l0 int64)
//go:linkname Fn4607 github.com/goccy/linuxwasm2go/p6.Fn4607
func Fn4607(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4608 github.com/goccy/linuxwasm2go/p6.Fn4608
func Fn4608(m *base.Module, l0 int64)
//go:linkname Fn4666 github.com/goccy/linuxwasm2go/p4.Fn4666
func Fn4666(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4675 github.com/goccy/linuxwasm2go/p0.Fn4675
func Fn4675(m *base.Module, l0 int64)
//go:linkname Fn4678 github.com/goccy/linuxwasm2go/p0.Fn4678
func Fn4678(m *base.Module, l0 int64)
//go:linkname Fn4681 github.com/goccy/linuxwasm2go/p6.Fn4681
func Fn4681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn4683 github.com/goccy/linuxwasm2go/p5.Fn4683
func Fn4683(m *base.Module, l0 int64) int32
//go:linkname Fn4687 github.com/goccy/linuxwasm2go/p6.Fn4687
func Fn4687(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4692 github.com/goccy/linuxwasm2go/p6.Fn4692
func Fn4692(m *base.Module, l0 int64)
//go:linkname Fn4702 github.com/goccy/linuxwasm2go/p6.Fn4702
func Fn4702(m *base.Module, l0 int64, l1 int64, l2 int64)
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
//go:linkname Fn4761 github.com/goccy/linuxwasm2go/p3.Fn4761
func Fn4761(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn4762 github.com/goccy/linuxwasm2go/p6.Fn4762
func Fn4762(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4764 github.com/goccy/linuxwasm2go/p6.Fn4764
func Fn4764(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn4788 github.com/goccy/linuxwasm2go/p3.Fn4788
func Fn4788(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn4812 github.com/goccy/linuxwasm2go/p6.Fn4812
func Fn4812(m *base.Module, l0 int64)
//go:linkname Fn4817 github.com/goccy/linuxwasm2go/p5.Fn4817
func Fn4817(m *base.Module, l0 int64) int64
//go:linkname Fn4828 github.com/goccy/linuxwasm2go/p5.Fn4828
func Fn4828(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn4835 github.com/goccy/linuxwasm2go/p6.Fn4835
func Fn4835(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn4836 github.com/goccy/linuxwasm2go/p6.Fn4836
func Fn4836(m *base.Module, l0 int64)
//go:linkname Fn4837 github.com/goccy/linuxwasm2go/p5.Fn4837
func Fn4837(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4841 github.com/goccy/linuxwasm2go/p6.Fn4841
func Fn4841(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn4842 github.com/goccy/linuxwasm2go/p6.Fn4842
func Fn4842(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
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
//go:linkname Fn4859 github.com/goccy/linuxwasm2go/p3.Fn4859
func Fn4859(m *base.Module, l0 int64) int32
//go:linkname Fn4863 github.com/goccy/linuxwasm2go/p6.Fn4863
func Fn4863(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn4864 github.com/goccy/linuxwasm2go/p6.Fn4864
func Fn4864(m *base.Module, l0 int64, l1 int64, l2 int32) int32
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
//go:linkname Fn4884 github.com/goccy/linuxwasm2go/p0.Fn4884
func Fn4884(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4886 github.com/goccy/linuxwasm2go/p4.Fn4886
func Fn4886(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn4888 github.com/goccy/linuxwasm2go/p5.Fn4888
func Fn4888(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn4890 github.com/goccy/linuxwasm2go/p3.Fn4890
func Fn4890(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn4891 github.com/goccy/linuxwasm2go/p0.Fn4891
func Fn4891(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int64
//go:linkname Fn4892 github.com/goccy/linuxwasm2go/p5.Fn4892
func Fn4892(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn4897 github.com/goccy/linuxwasm2go/p6.Fn4897
func Fn4897(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4898 github.com/goccy/linuxwasm2go/p2.Fn4898
func Fn4898(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn4899 github.com/goccy/linuxwasm2go/p0.Fn4899
func Fn4899(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn4909 github.com/goccy/linuxwasm2go/p3.Fn4909
func Fn4909(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn4910 github.com/goccy/linuxwasm2go/p3.Fn4910
func Fn4910(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn4913 github.com/goccy/linuxwasm2go/p2.Fn4913
func Fn4913(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn4921 github.com/goccy/linuxwasm2go/p2.Fn4921
func Fn4921(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32)
//go:linkname Fn4922 github.com/goccy/linuxwasm2go/p2.Fn4922
func Fn4922(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn4927 github.com/goccy/linuxwasm2go/p4.Fn4927
func Fn4927(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn4955 github.com/goccy/linuxwasm2go/p2.Fn4955
func Fn4955(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn4959 github.com/goccy/linuxwasm2go/p3.Fn4959
func Fn4959(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4960 github.com/goccy/linuxwasm2go/p0.Fn4960
func Fn4960(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64, l7 int32, l8 int32, l9 int32, l10 int32) int64
//go:linkname Fn4963 github.com/goccy/linuxwasm2go/p4.Fn4963
func Fn4963(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn4965 github.com/goccy/linuxwasm2go/p5.Fn4965
func Fn4965(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn4966 github.com/goccy/linuxwasm2go/p6.Fn4966
func Fn4966(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn4969 github.com/goccy/linuxwasm2go/p4.Fn4969
func Fn4969(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn4970 github.com/goccy/linuxwasm2go/p5.Fn4970
func Fn4970(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn4976 github.com/goccy/linuxwasm2go/p6.Fn4976
func Fn4976(m *base.Module, l0 int64, l1 int64, l2 int64) int32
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
//go:linkname Fn4999 github.com/goccy/linuxwasm2go/p5.Fn4999
func Fn4999(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5001 github.com/goccy/linuxwasm2go/p0.Fn5001
func Fn5001(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5020 github.com/goccy/linuxwasm2go/p3.Fn5020
func Fn5020(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5027 github.com/goccy/linuxwasm2go/p6.Fn5027
func Fn5027(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5029 github.com/goccy/linuxwasm2go/p6.Fn5029
func Fn5029(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5030 github.com/goccy/linuxwasm2go/p3.Fn5030
func Fn5030(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5035 github.com/goccy/linuxwasm2go/p2.Fn5035
func Fn5035(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5067 github.com/goccy/linuxwasm2go/p3.Fn5067
func Fn5067(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5070 github.com/goccy/linuxwasm2go/p6.Fn5070
func Fn5070(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5072 github.com/goccy/linuxwasm2go/p4.Fn5072
func Fn5072(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5073 github.com/goccy/linuxwasm2go/p6.Fn5073
func Fn5073(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn5076 github.com/goccy/linuxwasm2go/p4.Fn5076
func Fn5076(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5081 github.com/goccy/linuxwasm2go/p3.Fn5081
func Fn5081(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn5087 github.com/goccy/linuxwasm2go/p4.Fn5087
func Fn5087(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5089 github.com/goccy/linuxwasm2go/p4.Fn5089
func Fn5089(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn5090 github.com/goccy/linuxwasm2go/p3.Fn5090
func Fn5090(m *base.Module, l0 int64)
//go:linkname Fn5091 github.com/goccy/linuxwasm2go/p2.Fn5091
func Fn5091(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5092 github.com/goccy/linuxwasm2go/p3.Fn5092
func Fn5092(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn5094 github.com/goccy/linuxwasm2go/p3.Fn5094
func Fn5094(m *base.Module, l0 int64)
//go:linkname Fn5095 github.com/goccy/linuxwasm2go/p4.Fn5095
func Fn5095(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5100 github.com/goccy/linuxwasm2go/p2.Fn5100
func Fn5100(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5102 github.com/goccy/linuxwasm2go/p2.Fn5102
func Fn5102(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn5109 github.com/goccy/linuxwasm2go/p3.Fn5109
func Fn5109(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn5110 github.com/goccy/linuxwasm2go/p2.Fn5110
func Fn5110(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5113 github.com/goccy/linuxwasm2go/p2.Fn5113
func Fn5113(m *base.Module, l0 int64) int32
//go:linkname Fn5120 github.com/goccy/linuxwasm2go/p4.Fn5120
func Fn5120(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5126 github.com/goccy/linuxwasm2go/p6.Fn5126
func Fn5126(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5127 github.com/goccy/linuxwasm2go/p4.Fn5127
func Fn5127(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int32
//go:linkname Fn5128 github.com/goccy/linuxwasm2go/p3.Fn5128
func Fn5128(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5129 github.com/goccy/linuxwasm2go/p3.Fn5129
func Fn5129(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn5133 github.com/goccy/linuxwasm2go/p2.Fn5133
func Fn5133(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn5137 github.com/goccy/linuxwasm2go/p4.Fn5137
func Fn5137(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int32
//go:linkname Fn5139 github.com/goccy/linuxwasm2go/p5.Fn5139
func Fn5139(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn5140 github.com/goccy/linuxwasm2go/p3.Fn5140
func Fn5140(m *base.Module, l0 int64) int32
//go:linkname Fn5141 github.com/goccy/linuxwasm2go/p4.Fn5141
func Fn5141(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5142 github.com/goccy/linuxwasm2go/p4.Fn5142
func Fn5142(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5144 github.com/goccy/linuxwasm2go/p4.Fn5144
func Fn5144(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5145 github.com/goccy/linuxwasm2go/p2.Fn5145
func Fn5145(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn5148 github.com/goccy/linuxwasm2go/p5.Fn5148
func Fn5148(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5160 github.com/goccy/linuxwasm2go/p4.Fn5160
func Fn5160(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5181 github.com/goccy/linuxwasm2go/p6.Fn5181
func Fn5181(m *base.Module, l0 int64)
//go:linkname Fn5188 github.com/goccy/linuxwasm2go/p3.Fn5188
func Fn5188(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn5189 github.com/goccy/linuxwasm2go/p3.Fn5189
func Fn5189(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5191 github.com/goccy/linuxwasm2go/p6.Fn5191
func Fn5191(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5192 github.com/goccy/linuxwasm2go/p6.Fn5192
func Fn5192(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn5194 github.com/goccy/linuxwasm2go/p6.Fn5194
func Fn5194(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn5199 github.com/goccy/linuxwasm2go/p6.Fn5199
func Fn5199(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn5200 github.com/goccy/linuxwasm2go/p6.Fn5200
func Fn5200(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5208 github.com/goccy/linuxwasm2go/p5.Fn5208
func Fn5208(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64)
//go:linkname Fn5209 github.com/goccy/linuxwasm2go/p4.Fn5209
func Fn5209(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32)
//go:linkname Fn5210 github.com/goccy/linuxwasm2go/p5.Fn5210
func Fn5210(m *base.Module, l0 int64) int32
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
//go:linkname Fn5224 github.com/goccy/linuxwasm2go/p4.Fn5224
func Fn5224(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5225 github.com/goccy/linuxwasm2go/p5.Fn5225
func Fn5225(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn5229 github.com/goccy/linuxwasm2go/p4.Fn5229
func Fn5229(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5231 github.com/goccy/linuxwasm2go/p3.Fn5231
func Fn5231(m *base.Module, l0 int64) int32
//go:linkname Fn5233 github.com/goccy/linuxwasm2go/p6.Fn5233
func Fn5233(m *base.Module, l0 int64) int32
//go:linkname Fn5235 github.com/goccy/linuxwasm2go/p4.Fn5235
func Fn5235(m *base.Module, l0 int64)
//go:linkname Fn5240 github.com/goccy/linuxwasm2go/p2.Fn5240
func Fn5240(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5244 github.com/goccy/linuxwasm2go/p4.Fn5244
func Fn5244(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5247 github.com/goccy/linuxwasm2go/p4.Fn5247
func Fn5247(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5248 github.com/goccy/linuxwasm2go/p4.Fn5248
func Fn5248(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5316 github.com/goccy/linuxwasm2go/p5.Fn5316
func Fn5316(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn5317 github.com/goccy/linuxwasm2go/p5.Fn5317
func Fn5317(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5320 github.com/goccy/linuxwasm2go/p5.Fn5320
func Fn5320(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5321 github.com/goccy/linuxwasm2go/p4.Fn5321
func Fn5321(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32)
//go:linkname Fn5323 github.com/goccy/linuxwasm2go/p5.Fn5323
func Fn5323(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn5331 github.com/goccy/linuxwasm2go/p3.Fn5331
func Fn5331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5332 github.com/goccy/linuxwasm2go/p4.Fn5332
func Fn5332(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5334 github.com/goccy/linuxwasm2go/p6.Fn5334
func Fn5334(m *base.Module, l0 int64) int32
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
//go:linkname Fn5358 github.com/goccy/linuxwasm2go/p5.Fn5358
func Fn5358(m *base.Module, l0 int64)
//go:linkname Fn5359 github.com/goccy/linuxwasm2go/p6.Fn5359
func Fn5359(m *base.Module, l0 int64)
//go:linkname Fn5360 github.com/goccy/linuxwasm2go/p3.Fn5360
func Fn5360(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5361 github.com/goccy/linuxwasm2go/p4.Fn5361
func Fn5361(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn5362 github.com/goccy/linuxwasm2go/p5.Fn5362
func Fn5362(m *base.Module, l0 int64)
//go:linkname Fn5367 github.com/goccy/linuxwasm2go/p5.Fn5367
func Fn5367(m *base.Module, l0 int64) int32
//go:linkname Fn5370 github.com/goccy/linuxwasm2go/p5.Fn5370
func Fn5370(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn5374 github.com/goccy/linuxwasm2go/p4.Fn5374
func Fn5374(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5375 github.com/goccy/linuxwasm2go/p2.Fn5375
func Fn5375(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn5380 github.com/goccy/linuxwasm2go/p4.Fn5380
func Fn5380(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5385 github.com/goccy/linuxwasm2go/p6.Fn5385
func Fn5385(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5386 github.com/goccy/linuxwasm2go/p6.Fn5386
func Fn5386(m *base.Module, l0 int64) int32
//go:linkname Fn5387 github.com/goccy/linuxwasm2go/p5.Fn5387
func Fn5387(m *base.Module, l0 int64) int32
//go:linkname Fn5388 github.com/goccy/linuxwasm2go/p6.Fn5388
func Fn5388(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5392 github.com/goccy/linuxwasm2go/p6.Fn5392
func Fn5392(m *base.Module, l0 int64) int32
//go:linkname Fn5394 github.com/goccy/linuxwasm2go/p5.Fn5394
func Fn5394(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5395 github.com/goccy/linuxwasm2go/p4.Fn5395
func Fn5395(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn5397 github.com/goccy/linuxwasm2go/p5.Fn5397
func Fn5397(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5398 github.com/goccy/linuxwasm2go/p4.Fn5398
func Fn5398(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5403 github.com/goccy/linuxwasm2go/p2.Fn5403
func Fn5403(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn5406 github.com/goccy/linuxwasm2go/p3.Fn5406
func Fn5406(m *base.Module, l0 int64) int32
//go:linkname Fn5408 github.com/goccy/linuxwasm2go/p3.Fn5408
func Fn5408(m *base.Module, l0 int64) int32
//go:linkname Fn5411 github.com/goccy/linuxwasm2go/p3.Fn5411
func Fn5411(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn5412 github.com/goccy/linuxwasm2go/p4.Fn5412
func Fn5412(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn5413 github.com/goccy/linuxwasm2go/p3.Fn5413
func Fn5413(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5418 github.com/goccy/linuxwasm2go/p4.Fn5418
func Fn5418(m *base.Module, l0 int64)
//go:linkname Fn5681 github.com/goccy/linuxwasm2go/p5.Fn5681
func Fn5681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64) int32
//go:linkname Fn5684 github.com/goccy/linuxwasm2go/p4.Fn5684
func Fn5684(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn5705 github.com/goccy/linuxwasm2go/p4.Fn5705
func Fn5705(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn5706 github.com/goccy/linuxwasm2go/p5.Fn5706
func Fn5706(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn5724 github.com/goccy/linuxwasm2go/p6.Fn5724
func Fn5724(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn5803 github.com/goccy/linuxwasm2go/p5.Fn5803
func Fn5803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn5882 github.com/goccy/linuxwasm2go/p4.Fn5882
func Fn5882(m *base.Module, l0 int64)
//go:linkname Fn5886 github.com/goccy/linuxwasm2go/p4.Fn5886
func Fn5886(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn5888 github.com/goccy/linuxwasm2go/p2.Fn5888
func Fn5888(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn5889 github.com/goccy/linuxwasm2go/p4.Fn5889
func Fn5889(m *base.Module, l0 int64) int32
//go:linkname Fn5891 github.com/goccy/linuxwasm2go/p4.Fn5891
func Fn5891(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn5911 github.com/goccy/linuxwasm2go/p5.Fn5911
func Fn5911(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn5912 github.com/goccy/linuxwasm2go/p6.Fn5912
func Fn5912(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn6019 github.com/goccy/linuxwasm2go/p6.Fn6019
func Fn6019(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn6104 github.com/goccy/linuxwasm2go/p4.Fn6104
func Fn6104(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6111 github.com/goccy/linuxwasm2go/p6.Fn6111
func Fn6111(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn6114 github.com/goccy/linuxwasm2go/p6.Fn6114
func Fn6114(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn6115 github.com/goccy/linuxwasm2go/p5.Fn6115
func Fn6115(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6120 github.com/goccy/linuxwasm2go/p3.Fn6120
func Fn6120(m *base.Module, l0 int64) int32
//go:linkname Fn6131 github.com/goccy/linuxwasm2go/p6.Fn6131
func Fn6131(m *base.Module, l0 int64) int32
//go:linkname Fn6140 github.com/goccy/linuxwasm2go/p6.Fn6140
func Fn6140(m *base.Module, l0 int64) int64
//go:linkname Fn6152 github.com/goccy/linuxwasm2go/p6.Fn6152
func Fn6152(m *base.Module, l0 int64) int64
//go:linkname Fn6153 github.com/goccy/linuxwasm2go/p6.Fn6153
func Fn6153(m *base.Module, l0 int64) int64
//go:linkname Fn6154 github.com/goccy/linuxwasm2go/p6.Fn6154
func Fn6154(m *base.Module, l0 int64) int64
//go:linkname Fn6169 github.com/goccy/linuxwasm2go/p5.Fn6169
func Fn6169(m *base.Module, l0 int64)
//go:linkname Fn6172 github.com/goccy/linuxwasm2go/p6.Fn6172
func Fn6172(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6201 github.com/goccy/linuxwasm2go/p6.Fn6201
func Fn6201(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6236 github.com/goccy/linuxwasm2go/p4.Fn6236
func Fn6236(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn6238 github.com/goccy/linuxwasm2go/p4.Fn6238
func Fn6238(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn6271 github.com/goccy/linuxwasm2go/p5.Fn6271
func Fn6271(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6273 github.com/goccy/linuxwasm2go/p4.Fn6273
func Fn6273(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6281 github.com/goccy/linuxwasm2go/p5.Fn6281
func Fn6281(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn6284 github.com/goccy/linuxwasm2go/p4.Fn6284
func Fn6284(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn6285 github.com/goccy/linuxwasm2go/p3.Fn6285
func Fn6285(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6298 github.com/goccy/linuxwasm2go/p4.Fn6298
func Fn6298(m *base.Module, l0 int64)
//go:linkname Fn6563 github.com/goccy/linuxwasm2go/p0.Fn6563
func Fn6563(m *base.Module, l0 int64)
//go:linkname Fn6613 github.com/goccy/linuxwasm2go/p6.Fn6613
func Fn6613(m *base.Module, l0 int64)
//go:linkname Fn6628 github.com/goccy/linuxwasm2go/p0.Fn6628
func Fn6628(m *base.Module, l0 int64)
//go:linkname Fn6634 github.com/goccy/linuxwasm2go/p4.Fn6634
func Fn6634(m *base.Module, l0 int64) int32
//go:linkname Fn6663 github.com/goccy/linuxwasm2go/p6.Fn6663
func Fn6663(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int32
//go:linkname Fn6666 github.com/goccy/linuxwasm2go/p0.Fn6666
func Fn6666(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6672 github.com/goccy/linuxwasm2go/p6.Fn6672
func Fn6672(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn6683 github.com/goccy/linuxwasm2go/p6.Fn6683
func Fn6683(m *base.Module, l0 int64) int32
//go:linkname Fn6685 github.com/goccy/linuxwasm2go/p6.Fn6685
func Fn6685(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6689 github.com/goccy/linuxwasm2go/p6.Fn6689
func Fn6689(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6690 github.com/goccy/linuxwasm2go/p6.Fn6690
func Fn6690(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6694 github.com/goccy/linuxwasm2go/p6.Fn6694
func Fn6694(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn6698 github.com/goccy/linuxwasm2go/p6.Fn6698
func Fn6698(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6702 github.com/goccy/linuxwasm2go/p6.Fn6702
func Fn6702(m *base.Module, l0 int64)
//go:linkname Fn6704 github.com/goccy/linuxwasm2go/p0.Fn6704
func Fn6704(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn6724 github.com/goccy/linuxwasm2go/p6.Fn6724
func Fn6724(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6733 github.com/goccy/linuxwasm2go/p6.Fn6733
func Fn6733(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn6735 github.com/goccy/linuxwasm2go/p6.Fn6735
func Fn6735(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6737 github.com/goccy/linuxwasm2go/p6.Fn6737
func Fn6737(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6842 github.com/goccy/linuxwasm2go/p6.Fn6842
func Fn6842(m *base.Module) int64
//go:linkname Fn6871 github.com/goccy/linuxwasm2go/p2.Fn6871
func Fn6871(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn6891 github.com/goccy/linuxwasm2go/p5.Fn6891
func Fn6891(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn6893 github.com/goccy/linuxwasm2go/p6.Fn6893
func Fn6893(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn6894 github.com/goccy/linuxwasm2go/p4.Fn6894
func Fn6894(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn6896 github.com/goccy/linuxwasm2go/p5.Fn6896
func Fn6896(m *base.Module, l0 int64, l1 int32) int32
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
//go:linkname Fn6912 github.com/goccy/linuxwasm2go/p5.Fn6912
func Fn6912(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64) int64
//go:linkname Fn6913 github.com/goccy/linuxwasm2go/p5.Fn6913
func Fn6913(m *base.Module, l0 int64)
//go:linkname Fn6914 github.com/goccy/linuxwasm2go/p6.Fn6914
func Fn6914(m *base.Module, l0 int64)
//go:linkname Fn6943 github.com/goccy/linuxwasm2go/p6.Fn6943
func Fn6943(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn6947 github.com/goccy/linuxwasm2go/p0.Fn6947
func Fn6947(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn6951 github.com/goccy/linuxwasm2go/p0.Fn6951
func Fn6951(m *base.Module, l0 int64)
//go:linkname Fn6963 github.com/goccy/linuxwasm2go/p0.Fn6963
func Fn6963(m *base.Module, l0 int64) int32
//go:linkname Fn6965 github.com/goccy/linuxwasm2go/p0.Fn6965
func Fn6965(m *base.Module, l0 int64)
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
//go:linkname Fn7105 github.com/goccy/linuxwasm2go/p5.Fn7105
func Fn7105(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7127 github.com/goccy/linuxwasm2go/p4.Fn7127
func Fn7127(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn7264 github.com/goccy/linuxwasm2go/p4.Fn7264
func Fn7264(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32, l5 int64) int64
//go:linkname Fn7266 github.com/goccy/linuxwasm2go/p6.Fn7266
func Fn7266(m *base.Module, l0 int64) int32
//go:linkname Fn7276 github.com/goccy/linuxwasm2go/p4.Fn7276
func Fn7276(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn7293 github.com/goccy/linuxwasm2go/p3.Fn7293
func Fn7293(m *base.Module, l0 int64) int32
//go:linkname Fn7348 github.com/goccy/linuxwasm2go/p6.Fn7348
func Fn7348(m *base.Module, l0 int64) int32
//go:linkname Fn7352 github.com/goccy/linuxwasm2go/p2.Fn7352
func Fn7352(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn7354 github.com/goccy/linuxwasm2go/p3.Fn7354
func Fn7354(m *base.Module, l0 int64)
//go:linkname Fn7355 github.com/goccy/linuxwasm2go/p6.Fn7355
func Fn7355(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7356 github.com/goccy/linuxwasm2go/p6.Fn7356
func Fn7356(m *base.Module, l0 int32, l1 int64, l2 int64) int64
//go:linkname Fn7377 github.com/goccy/linuxwasm2go/p4.Fn7377
func Fn7377(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7384 github.com/goccy/linuxwasm2go/p2.Fn7384
func Fn7384(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7386 github.com/goccy/linuxwasm2go/p5.Fn7386
func Fn7386(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7387 github.com/goccy/linuxwasm2go/p3.Fn7387
func Fn7387(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7389 github.com/goccy/linuxwasm2go/p6.Fn7389
func Fn7389(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn7407 github.com/goccy/linuxwasm2go/p6.Fn7407
func Fn7407(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7408 github.com/goccy/linuxwasm2go/p6.Fn7408
func Fn7408(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn7410 github.com/goccy/linuxwasm2go/p5.Fn7410
func Fn7410(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7421 github.com/goccy/linuxwasm2go/p0.Fn7421
func Fn7421(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7424 github.com/goccy/linuxwasm2go/p3.Fn7424
func Fn7424(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7425 github.com/goccy/linuxwasm2go/p4.Fn7425
func Fn7425(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7428 github.com/goccy/linuxwasm2go/p6.Fn7428
func Fn7428(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn7435 github.com/goccy/linuxwasm2go/p3.Fn7435
func Fn7435(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7438 github.com/goccy/linuxwasm2go/p6.Fn7438
func Fn7438(m *base.Module, l0 int64, l1 int32) int64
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
//go:linkname Fn7456 github.com/goccy/linuxwasm2go/p0.Fn7456
func Fn7456(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7458 github.com/goccy/linuxwasm2go/p6.Fn7458
func Fn7458(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7459 github.com/goccy/linuxwasm2go/p6.Fn7459
func Fn7459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7475 github.com/goccy/linuxwasm2go/p6.Fn7475
func Fn7475(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7476 github.com/goccy/linuxwasm2go/p0.Fn7476
func Fn7476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int64, l7 int32)
//go:linkname Fn7482 github.com/goccy/linuxwasm2go/p6.Fn7482
func Fn7482(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn7490 github.com/goccy/linuxwasm2go/p6.Fn7490
func Fn7490(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7493 github.com/goccy/linuxwasm2go/p5.Fn7493
func Fn7493(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7495 github.com/goccy/linuxwasm2go/p5.Fn7495
func Fn7495(m *base.Module, l0 int32, l1 int64, l2 int64) int32
//go:linkname Fn7497 github.com/goccy/linuxwasm2go/p3.Fn7497
func Fn7497(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn7500 github.com/goccy/linuxwasm2go/p6.Fn7500
func Fn7500(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7503 github.com/goccy/linuxwasm2go/p3.Fn7503
func Fn7503(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7504 github.com/goccy/linuxwasm2go/p6.Fn7504
func Fn7504(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7506 github.com/goccy/linuxwasm2go/p4.Fn7506
func Fn7506(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7507 github.com/goccy/linuxwasm2go/p6.Fn7507
func Fn7507(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7508 github.com/goccy/linuxwasm2go/p6.Fn7508
func Fn7508(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7510 github.com/goccy/linuxwasm2go/p3.Fn7510
func Fn7510(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7511 github.com/goccy/linuxwasm2go/p6.Fn7511
func Fn7511(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn7512 github.com/goccy/linuxwasm2go/p6.Fn7512
func Fn7512(m *base.Module, l0 int32) int32
//go:linkname Fn7514 github.com/goccy/linuxwasm2go/p6.Fn7514
func Fn7514(m *base.Module, l0 int64) int64
//go:linkname Fn7532 github.com/goccy/linuxwasm2go/p2.Fn7532
func Fn7532(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int64
//go:linkname Fn7533 github.com/goccy/linuxwasm2go/p2.Fn7533
func Fn7533(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7543 github.com/goccy/linuxwasm2go/p6.Fn7543
func Fn7543(m *base.Module, l0 int64)
//go:linkname Fn7544 github.com/goccy/linuxwasm2go/p4.Fn7544
func Fn7544(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn7546 github.com/goccy/linuxwasm2go/p3.Fn7546
func Fn7546(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7547 github.com/goccy/linuxwasm2go/p4.Fn7547
func Fn7547(m *base.Module, l0 int64)
//go:linkname Fn7552 github.com/goccy/linuxwasm2go/p4.Fn7552
func Fn7552(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn7555 github.com/goccy/linuxwasm2go/p4.Fn7555
func Fn7555(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64) int64
//go:linkname Fn7556 github.com/goccy/linuxwasm2go/p4.Fn7556
func Fn7556(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64, l6 int64, l7 int64, l8 int64) int64
//go:linkname Fn7560 github.com/goccy/linuxwasm2go/p4.Fn7560
func Fn7560(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn7565 github.com/goccy/linuxwasm2go/p3.Fn7565
func Fn7565(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7574 github.com/goccy/linuxwasm2go/p2.Fn7574
func Fn7574(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int64, l6 int64, l7 int32) int32
//go:linkname Fn7576 github.com/goccy/linuxwasm2go/p6.Fn7576
func Fn7576(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int64, l5 int32, l6 int64) int32
//go:linkname Fn7578 github.com/goccy/linuxwasm2go/p6.Fn7578
func Fn7578(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7580 github.com/goccy/linuxwasm2go/p6.Fn7580
func Fn7580(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn7581 github.com/goccy/linuxwasm2go/p6.Fn7581
func Fn7581(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7584 github.com/goccy/linuxwasm2go/p0.Fn7584
func Fn7584(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn7586 github.com/goccy/linuxwasm2go/p5.Fn7586
func Fn7586(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7589 github.com/goccy/linuxwasm2go/p6.Fn7589
func Fn7589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn7590 github.com/goccy/linuxwasm2go/p5.Fn7590
func Fn7590(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7661 github.com/goccy/linuxwasm2go/p6.Fn7661
func Fn7661(m *base.Module, l0 int64)
//go:linkname Fn7676 github.com/goccy/linuxwasm2go/p3.Fn7676
func Fn7676(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int64, l6 int32) int32
//go:linkname Fn7677 github.com/goccy/linuxwasm2go/p4.Fn7677
func Fn7677(m *base.Module, l0 int64) int32
//go:linkname Fn7678 github.com/goccy/linuxwasm2go/p6.Fn7678
func Fn7678(m *base.Module, l0 int64)
//go:linkname Fn7688 github.com/goccy/linuxwasm2go/p6.Fn7688
func Fn7688(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn7705 github.com/goccy/linuxwasm2go/p6.Fn7705
func Fn7705(m *base.Module, l0 int64) int64
//go:linkname Fn7706 github.com/goccy/linuxwasm2go/p6.Fn7706
func Fn7706(m *base.Module, l0 int64) int64
//go:linkname Fn7710 github.com/goccy/linuxwasm2go/p0.Fn7710
func Fn7710(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7714 github.com/goccy/linuxwasm2go/p0.Fn7714
func Fn7714(m *base.Module, l0 int64)
//go:linkname Fn7716 github.com/goccy/linuxwasm2go/p6.Fn7716
func Fn7716(m *base.Module, l0 int64)
//go:linkname Fn7730 github.com/goccy/linuxwasm2go/p5.Fn7730
func Fn7730(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn7759 github.com/goccy/linuxwasm2go/p4.Fn7759
func Fn7759(m *base.Module, l0 int64) int64
//go:linkname Fn7768 github.com/goccy/linuxwasm2go/p5.Fn7768
func Fn7768(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn7769 github.com/goccy/linuxwasm2go/p4.Fn7769
func Fn7769(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7772 github.com/goccy/linuxwasm2go/p4.Fn7772
func Fn7772(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn7773 github.com/goccy/linuxwasm2go/p5.Fn7773
func Fn7773(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn7774 github.com/goccy/linuxwasm2go/p6.Fn7774
func Fn7774(m *base.Module, l0 int64)
//go:linkname Fn7780 github.com/goccy/linuxwasm2go/p5.Fn7780
func Fn7780(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7792 github.com/goccy/linuxwasm2go/p4.Fn7792
func Fn7792(m *base.Module, l0 int64) int64
//go:linkname Fn7798 github.com/goccy/linuxwasm2go/p5.Fn7798
func Fn7798(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7804 github.com/goccy/linuxwasm2go/p5.Fn7804
func Fn7804(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn7827 github.com/goccy/linuxwasm2go/p0.Fn7827
func Fn7827(m *base.Module, l0 int64)
//go:linkname Fn7829 github.com/goccy/linuxwasm2go/p0.Fn7829
func Fn7829(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn7830 github.com/goccy/linuxwasm2go/p0.Fn7830
func Fn7830(m *base.Module, l0 int64)
//go:linkname Fn7836 github.com/goccy/linuxwasm2go/p5.Fn7836
func Fn7836(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn7841 github.com/goccy/linuxwasm2go/p0.Fn7841
func Fn7841(m *base.Module, l0 int32)
//go:linkname Fn8016 github.com/goccy/linuxwasm2go/p0.Fn8016
func Fn8016(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8017 github.com/goccy/linuxwasm2go/p0.Fn8017
func Fn8017(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8022 github.com/goccy/linuxwasm2go/p0.Fn8022
func Fn8022(m *base.Module, l0 int32) int32
//go:linkname Fn8058 github.com/goccy/linuxwasm2go/p6.Fn8058
func Fn8058(m *base.Module, l0 int64)
//go:linkname Fn8059 github.com/goccy/linuxwasm2go/p5.Fn8059
func Fn8059(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8060 github.com/goccy/linuxwasm2go/p4.Fn8060
func Fn8060(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8063 github.com/goccy/linuxwasm2go/p4.Fn8063
func Fn8063(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8064 github.com/goccy/linuxwasm2go/p4.Fn8064
func Fn8064(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8066 github.com/goccy/linuxwasm2go/p4.Fn8066
func Fn8066(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8071 github.com/goccy/linuxwasm2go/p4.Fn8071
func Fn8071(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8075 github.com/goccy/linuxwasm2go/p4.Fn8075
func Fn8075(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8076 github.com/goccy/linuxwasm2go/p3.Fn8076
func Fn8076(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8077 github.com/goccy/linuxwasm2go/p4.Fn8077
func Fn8077(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8085 github.com/goccy/linuxwasm2go/p4.Fn8085
func Fn8085(m *base.Module, l0 int64)
//go:linkname Fn8087 github.com/goccy/linuxwasm2go/p6.Fn8087
func Fn8087(m *base.Module, l0 int64) int64
//go:linkname Fn8089 github.com/goccy/linuxwasm2go/p6.Fn8089
func Fn8089(m *base.Module, l0 int64)
//go:linkname Fn8093 github.com/goccy/linuxwasm2go/p5.Fn8093
func Fn8093(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8094 github.com/goccy/linuxwasm2go/p4.Fn8094
func Fn8094(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn8101 github.com/goccy/linuxwasm2go/p2.Fn8101
func Fn8101(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8107 github.com/goccy/linuxwasm2go/p6.Fn8107
func Fn8107(m *base.Module, l0 int64)
//go:linkname Fn8109 github.com/goccy/linuxwasm2go/p4.Fn8109
func Fn8109(m *base.Module, l0 int64) int32
//go:linkname Fn8111 github.com/goccy/linuxwasm2go/p5.Fn8111
func Fn8111(m *base.Module, l0 int64) int64
//go:linkname Fn8112 github.com/goccy/linuxwasm2go/p6.Fn8112
func Fn8112(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8113 github.com/goccy/linuxwasm2go/p6.Fn8113
func Fn8113(m *base.Module, l0 int64)
//go:linkname Fn8120 github.com/goccy/linuxwasm2go/p6.Fn8120
func Fn8120(m *base.Module, l0 int64)
//go:linkname Fn8121 github.com/goccy/linuxwasm2go/p4.Fn8121
func Fn8121(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8130 github.com/goccy/linuxwasm2go/p3.Fn8130
func Fn8130(m *base.Module, l0 int64) int64
//go:linkname Fn8136 github.com/goccy/linuxwasm2go/p6.Fn8136
func Fn8136(m *base.Module, l0 int64)
//go:linkname Fn8142 github.com/goccy/linuxwasm2go/p4.Fn8142
func Fn8142(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8153 github.com/goccy/linuxwasm2go/p6.Fn8153
func Fn8153(m *base.Module, l0 int64)
//go:linkname Fn8163 github.com/goccy/linuxwasm2go/p4.Fn8163
func Fn8163(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8164 github.com/goccy/linuxwasm2go/p4.Fn8164
func Fn8164(m *base.Module, l0 int64) int64
//go:linkname Fn8168 github.com/goccy/linuxwasm2go/p4.Fn8168
func Fn8168(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8178 github.com/goccy/linuxwasm2go/p6.Fn8178
func Fn8178(m *base.Module, l0 int64)
//go:linkname Fn8192 github.com/goccy/linuxwasm2go/p4.Fn8192
func Fn8192(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8254 github.com/goccy/linuxwasm2go/p5.Fn8254
func Fn8254(m *base.Module, l0 int64)
//go:linkname Fn8256 github.com/goccy/linuxwasm2go/p6.Fn8256
func Fn8256(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn8259 github.com/goccy/linuxwasm2go/p5.Fn8259
func Fn8259(m *base.Module, l0 int64)
//go:linkname Fn8267 github.com/goccy/linuxwasm2go/p4.Fn8267
func Fn8267(m *base.Module, l0 int64)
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
//go:linkname Fn8276 github.com/goccy/linuxwasm2go/p5.Fn8276
func Fn8276(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8277 github.com/goccy/linuxwasm2go/p6.Fn8277
func Fn8277(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8284 github.com/goccy/linuxwasm2go/p6.Fn8284
func Fn8284(m *base.Module, l0 int64) int32
//go:linkname Fn8287 github.com/goccy/linuxwasm2go/p6.Fn8287
func Fn8287(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8288 github.com/goccy/linuxwasm2go/p4.Fn8288
func Fn8288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn8290 github.com/goccy/linuxwasm2go/p4.Fn8290
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn8293 github.com/goccy/linuxwasm2go/p6.Fn8293
func Fn8293(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8296 github.com/goccy/linuxwasm2go/p6.Fn8296
func Fn8296(m *base.Module, l0 int64) int64
//go:linkname Fn8297 github.com/goccy/linuxwasm2go/p4.Fn8297
func Fn8297(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn8299 github.com/goccy/linuxwasm2go/p3.Fn8299
func Fn8299(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn8305 github.com/goccy/linuxwasm2go/p5.Fn8305
func Fn8305(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8315 github.com/goccy/linuxwasm2go/p6.Fn8315
func Fn8315(m *base.Module, l0 int64)
//go:linkname Fn8347 github.com/goccy/linuxwasm2go/p5.Fn8347
func Fn8347(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64)
//go:linkname Fn8349 github.com/goccy/linuxwasm2go/p6.Fn8349
func Fn8349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64)
//go:linkname Fn8351 github.com/goccy/linuxwasm2go/p5.Fn8351
func Fn8351(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int64
//go:linkname Fn8353 github.com/goccy/linuxwasm2go/p5.Fn8353
func Fn8353(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8360 github.com/goccy/linuxwasm2go/p6.Fn8360
func Fn8360(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn8363 github.com/goccy/linuxwasm2go/p6.Fn8363
func Fn8363(m *base.Module, l0 int64) int64
//go:linkname Fn8370 github.com/goccy/linuxwasm2go/p4.Fn8370
func Fn8370(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8423 github.com/goccy/linuxwasm2go/p4.Fn8423
func Fn8423(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8425 github.com/goccy/linuxwasm2go/p5.Fn8425
func Fn8425(m *base.Module, l0 int64, l1 int32, l2 int64) int64
//go:linkname Fn8427 github.com/goccy/linuxwasm2go/p5.Fn8427
func Fn8427(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8430 github.com/goccy/linuxwasm2go/p5.Fn8430
func Fn8430(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8461 github.com/goccy/linuxwasm2go/p3.Fn8461
func Fn8461(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8465 github.com/goccy/linuxwasm2go/p4.Fn8465
func Fn8465(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn8514 github.com/goccy/linuxwasm2go/p3.Fn8514
func Fn8514(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn8548 github.com/goccy/linuxwasm2go/p5.Fn8548
func Fn8548(m *base.Module, l0 int64)
//go:linkname Fn8583 github.com/goccy/linuxwasm2go/p3.Fn8583
func Fn8583(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8619 github.com/goccy/linuxwasm2go/p3.Fn8619
func Fn8619(m *base.Module, l0 int64, l1 int32, l2 int32) int64
//go:linkname Fn8654 github.com/goccy/linuxwasm2go/p5.Fn8654
func Fn8654(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8656 github.com/goccy/linuxwasm2go/p5.Fn8656
func Fn8656(m *base.Module, l0 int64)
//go:linkname Fn8658 github.com/goccy/linuxwasm2go/p5.Fn8658
func Fn8658(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8660 github.com/goccy/linuxwasm2go/p6.Fn8660
func Fn8660(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8663 github.com/goccy/linuxwasm2go/p6.Fn8663
func Fn8663(m *base.Module, l0 int64) int64
//go:linkname Fn8664 github.com/goccy/linuxwasm2go/p6.Fn8664
func Fn8664(m *base.Module, l0 int64) int32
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
//go:linkname Fn8687 github.com/goccy/linuxwasm2go/p4.Fn8687
func Fn8687(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn8691 github.com/goccy/linuxwasm2go/p6.Fn8691
func Fn8691(m *base.Module, l0 int64)
//go:linkname Fn8693 github.com/goccy/linuxwasm2go/p6.Fn8693
func Fn8693(m *base.Module, l0 int64)
//go:linkname Fn8694 github.com/goccy/linuxwasm2go/p5.Fn8694
func Fn8694(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int64
//go:linkname Fn8704 github.com/goccy/linuxwasm2go/p6.Fn8704
func Fn8704(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn8708 github.com/goccy/linuxwasm2go/p6.Fn8708
func Fn8708(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn8710 github.com/goccy/linuxwasm2go/p6.Fn8710
func Fn8710(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8712 github.com/goccy/linuxwasm2go/p4.Fn8712
func Fn8712(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn8739 github.com/goccy/linuxwasm2go/p5.Fn8739
func Fn8739(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8741 github.com/goccy/linuxwasm2go/p2.Fn8741
func Fn8741(m *base.Module, l0 int64)
//go:linkname Fn8744 github.com/goccy/linuxwasm2go/p4.Fn8744
func Fn8744(m *base.Module, l0 int64) int32
//go:linkname Fn8747 github.com/goccy/linuxwasm2go/p6.Fn8747
func Fn8747(m *base.Module, l0 int64)
//go:linkname Fn8749 github.com/goccy/linuxwasm2go/p6.Fn8749
func Fn8749(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn8751 github.com/goccy/linuxwasm2go/p5.Fn8751
func Fn8751(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn8784 github.com/goccy/linuxwasm2go/p2.Fn8784
func Fn8784(m *base.Module, l0 int64)
//go:linkname Fn8795 github.com/goccy/linuxwasm2go/p3.Fn8795
func Fn8795(m *base.Module, l0 int64) int32
//go:linkname Fn8797 github.com/goccy/linuxwasm2go/p6.Fn8797
func Fn8797(m *base.Module, l0 int64) int64
//go:linkname Fn8817 github.com/goccy/linuxwasm2go/p2.Fn8817
func Fn8817(m *base.Module, l0 int64) int64
//go:linkname Fn8838 github.com/goccy/linuxwasm2go/p4.Fn8838
func Fn8838(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn8839 github.com/goccy/linuxwasm2go/p6.Fn8839
func Fn8839(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn8843 github.com/goccy/linuxwasm2go/p6.Fn8843
func Fn8843(m *base.Module, l0 int64)
//go:linkname Fn8876 github.com/goccy/linuxwasm2go/p6.Fn8876
func Fn8876(m *base.Module, l0 int64) int64
//go:linkname Fn8879 github.com/goccy/linuxwasm2go/p6.Fn8879
func Fn8879(m *base.Module, l0 int64) int64
//go:linkname Fn8880 github.com/goccy/linuxwasm2go/p6.Fn8880
func Fn8880(m *base.Module, l0 int64) int64
//go:linkname Fn8883 github.com/goccy/linuxwasm2go/p6.Fn8883
func Fn8883(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn9166 github.com/goccy/linuxwasm2go/p3.Fn9166
func Fn9166(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9167 github.com/goccy/linuxwasm2go/p3.Fn9167
func Fn9167(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32) int32
//go:linkname Fn9177 github.com/goccy/linuxwasm2go/p4.Fn9177
func Fn9177(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9178 github.com/goccy/linuxwasm2go/p3.Fn9178
func Fn9178(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn9244 github.com/goccy/linuxwasm2go/p6.Fn9244
func Fn9244(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9251 github.com/goccy/linuxwasm2go/p3.Fn9251
func Fn9251(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn9269 github.com/goccy/linuxwasm2go/p5.Fn9269
func Fn9269(m *base.Module, l0 int64)
//go:linkname Fn9270 github.com/goccy/linuxwasm2go/p3.Fn9270
func Fn9270(m *base.Module, l0 int64)
//go:linkname Fn9272 github.com/goccy/linuxwasm2go/p2.Fn9272
func Fn9272(m *base.Module, l0 int64) int32
//go:linkname Fn9274 github.com/goccy/linuxwasm2go/p2.Fn9274
func Fn9274(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn9275 github.com/goccy/linuxwasm2go/p4.Fn9275
func Fn9275(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9292 github.com/goccy/linuxwasm2go/p3.Fn9292
func Fn9292(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn9299 github.com/goccy/linuxwasm2go/p4.Fn9299
func Fn9299(m *base.Module, l0 int64)
//go:linkname Fn9302 github.com/goccy/linuxwasm2go/p6.Fn9302
func Fn9302(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9304 github.com/goccy/linuxwasm2go/p5.Fn9304
func Fn9304(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9305 github.com/goccy/linuxwasm2go/p4.Fn9305
func Fn9305(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn9306 github.com/goccy/linuxwasm2go/p6.Fn9306
func Fn9306(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9307 github.com/goccy/linuxwasm2go/p6.Fn9307
func Fn9307(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9308 github.com/goccy/linuxwasm2go/p5.Fn9308
func Fn9308(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn9319 github.com/goccy/linuxwasm2go/p6.Fn9319
func Fn9319(m *base.Module, l0 int32, l1 int32) int64
//go:linkname Fn9320 github.com/goccy/linuxwasm2go/p6.Fn9320
func Fn9320(m *base.Module, l0 int64)
//go:linkname Fn9323 github.com/goccy/linuxwasm2go/p6.Fn9323
func Fn9323(m *base.Module, l0 int64)
//go:linkname Fn9326 github.com/goccy/linuxwasm2go/p5.Fn9326
func Fn9326(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int32, l8 int32) int32
//go:linkname Fn9331 github.com/goccy/linuxwasm2go/p5.Fn9331
func Fn9331(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32) int32
//go:linkname Fn9332 github.com/goccy/linuxwasm2go/p5.Fn9332
func Fn9332(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn9335 github.com/goccy/linuxwasm2go/p6.Fn9335
func Fn9335(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn9342 github.com/goccy/linuxwasm2go/p4.Fn9342
func Fn9342(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9345 github.com/goccy/linuxwasm2go/p3.Fn9345
func Fn9345(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn9348 github.com/goccy/linuxwasm2go/p2.Fn9348
func Fn9348(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9353 github.com/goccy/linuxwasm2go/p6.Fn9353
func Fn9353(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9355 github.com/goccy/linuxwasm2go/p5.Fn9355
func Fn9355(m *base.Module, l0 int64) int32
//go:linkname Fn9356 github.com/goccy/linuxwasm2go/p5.Fn9356
func Fn9356(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9357 github.com/goccy/linuxwasm2go/p6.Fn9357
func Fn9357(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn9379 github.com/goccy/linuxwasm2go/p4.Fn9379
func Fn9379(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn9380 github.com/goccy/linuxwasm2go/p5.Fn9380
func Fn9380(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn9459 github.com/goccy/linuxwasm2go/p3.Fn9459
func Fn9459(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9462 github.com/goccy/linuxwasm2go/p4.Fn9462
func Fn9462(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9465 github.com/goccy/linuxwasm2go/p3.Fn9465
func Fn9465(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn9471 github.com/goccy/linuxwasm2go/p4.Fn9471
func Fn9471(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn9486 github.com/goccy/linuxwasm2go/p6.Fn9486
func Fn9486(m *base.Module, l0 int64) int32
//go:linkname Fn9651 github.com/goccy/linuxwasm2go/p3.Fn9651
func Fn9651(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn9656 github.com/goccy/linuxwasm2go/p6.Fn9656
func Fn9656(m *base.Module, l0 int64)
//go:linkname Fn9659 github.com/goccy/linuxwasm2go/p6.Fn9659
func Fn9659(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn9662 github.com/goccy/linuxwasm2go/p6.Fn9662
func Fn9662(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9663 github.com/goccy/linuxwasm2go/p5.Fn9663
func Fn9663(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn9747 github.com/goccy/linuxwasm2go/p4.Fn9747
func Fn9747(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn9777 github.com/goccy/linuxwasm2go/p4.Fn9777
func Fn9777(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn9948 github.com/goccy/linuxwasm2go/p6.Fn9948
func Fn9948(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn9961 github.com/goccy/linuxwasm2go/p6.Fn9961
func Fn9961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10130 github.com/goccy/linuxwasm2go/p3.Fn10130
func Fn10130(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10132 github.com/goccy/linuxwasm2go/p5.Fn10132
func Fn10132(m *base.Module, l0 int64) int64
//go:linkname Fn10134 github.com/goccy/linuxwasm2go/p5.Fn10134
func Fn10134(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10135 github.com/goccy/linuxwasm2go/p5.Fn10135
func Fn10135(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10136 github.com/goccy/linuxwasm2go/p4.Fn10136
func Fn10136(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10176 github.com/goccy/linuxwasm2go/p3.Fn10176
func Fn10176(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10179 github.com/goccy/linuxwasm2go/p3.Fn10179
func Fn10179(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10181 github.com/goccy/linuxwasm2go/p6.Fn10181
func Fn10181(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10187 github.com/goccy/linuxwasm2go/p4.Fn10187
func Fn10187(m *base.Module, l0 int64) int32
//go:linkname Fn10188 github.com/goccy/linuxwasm2go/p6.Fn10188
func Fn10188(m *base.Module, l0 int64) int32
//go:linkname Fn10199 github.com/goccy/linuxwasm2go/p5.Fn10199
func Fn10199(m *base.Module, l0 int64, l1 int32, l2 int64) int32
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
//go:linkname Fn10205 github.com/goccy/linuxwasm2go/p5.Fn10205
func Fn10205(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10206 github.com/goccy/linuxwasm2go/p3.Fn10206
func Fn10206(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10208 github.com/goccy/linuxwasm2go/p5.Fn10208
func Fn10208(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10247 github.com/goccy/linuxwasm2go/p6.Fn10247
func Fn10247(m *base.Module, l0 int64) int32
//go:linkname Fn10248 github.com/goccy/linuxwasm2go/p3.Fn10248
func Fn10248(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10263 github.com/goccy/linuxwasm2go/p5.Fn10263
func Fn10263(m *base.Module, l0 int64)
//go:linkname Fn10267 github.com/goccy/linuxwasm2go/p4.Fn10267
func Fn10267(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10268 github.com/goccy/linuxwasm2go/p5.Fn10268
func Fn10268(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10269 github.com/goccy/linuxwasm2go/p3.Fn10269
func Fn10269(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10285 github.com/goccy/linuxwasm2go/p6.Fn10285
func Fn10285(m *base.Module, l0 int64)
//go:linkname Fn10287 github.com/goccy/linuxwasm2go/p6.Fn10287
func Fn10287(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10325 github.com/goccy/linuxwasm2go/p2.Fn10325
func Fn10325(m *base.Module, l0 int64) int32
//go:linkname Fn10330 github.com/goccy/linuxwasm2go/p4.Fn10330
func Fn10330(m *base.Module, l0 int64) int32
//go:linkname Fn10331 github.com/goccy/linuxwasm2go/p6.Fn10331
func Fn10331(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10342 github.com/goccy/linuxwasm2go/p6.Fn10342
func Fn10342(m *base.Module, l0 int64) int32
//go:linkname Fn10364 github.com/goccy/linuxwasm2go/p6.Fn10364
func Fn10364(m *base.Module, l0 int64, l1 int32, l2 int32)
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
//go:linkname Fn10428 github.com/goccy/linuxwasm2go/p6.Fn10428
func Fn10428(m *base.Module, l0 int64)
//go:linkname Fn10430 github.com/goccy/linuxwasm2go/p6.Fn10430
func Fn10430(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10441 github.com/goccy/linuxwasm2go/p0.Fn10441
func Fn10441(m *base.Module, l0 int64)
//go:linkname Fn10446 github.com/goccy/linuxwasm2go/p4.Fn10446
func Fn10446(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10453 github.com/goccy/linuxwasm2go/p4.Fn10453
func Fn10453(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int32) int64
//go:linkname Fn10454 github.com/goccy/linuxwasm2go/p4.Fn10454
func Fn10454(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10457 github.com/goccy/linuxwasm2go/p6.Fn10457
func Fn10457(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10458 github.com/goccy/linuxwasm2go/p6.Fn10458
func Fn10458(m *base.Module, l0 int64)
//go:linkname Fn10459 github.com/goccy/linuxwasm2go/p6.Fn10459
func Fn10459(m *base.Module, l0 int64)
//go:linkname Fn10461 github.com/goccy/linuxwasm2go/p6.Fn10461
func Fn10461(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn10470 github.com/goccy/linuxwasm2go/p6.Fn10470
func Fn10470(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10477 github.com/goccy/linuxwasm2go/p6.Fn10477
func Fn10477(m *base.Module, l0 int64)
//go:linkname Fn10502 github.com/goccy/linuxwasm2go/p6.Fn10502
func Fn10502(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10504 github.com/goccy/linuxwasm2go/p0.Fn10504
func Fn10504(m *base.Module, l0 int32, l1 int32, l2 int32) int64
//go:linkname Fn10506 github.com/goccy/linuxwasm2go/p6.Fn10506
func Fn10506(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn10508 github.com/goccy/linuxwasm2go/p0.Fn10508
func Fn10508(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn10523 github.com/goccy/linuxwasm2go/p5.Fn10523
func Fn10523(m *base.Module, l0 int64)
//go:linkname Fn10525 github.com/goccy/linuxwasm2go/p5.Fn10525
func Fn10525(m *base.Module, l0 int64)
//go:linkname Fn10526 github.com/goccy/linuxwasm2go/p0.Fn10526
func Fn10526(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10527 github.com/goccy/linuxwasm2go/p3.Fn10527
func Fn10527(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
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
//go:linkname Fn10538 github.com/goccy/linuxwasm2go/p6.Fn10538
func Fn10538(m *base.Module, l0 int64) int32
//go:linkname Fn10542 github.com/goccy/linuxwasm2go/p0.Fn10542
func Fn10542(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10545 github.com/goccy/linuxwasm2go/p0.Fn10545
func Fn10545(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn10552 github.com/goccy/linuxwasm2go/p4.Fn10552
func Fn10552(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10555 github.com/goccy/linuxwasm2go/p6.Fn10555
func Fn10555(m *base.Module, l0 int64) int32
//go:linkname Fn10563 github.com/goccy/linuxwasm2go/p3.Fn10563
func Fn10563(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn10564 github.com/goccy/linuxwasm2go/p3.Fn10564
func Fn10564(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10576 github.com/goccy/linuxwasm2go/p0.Fn10576
func Fn10576(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn10580 github.com/goccy/linuxwasm2go/p5.Fn10580
func Fn10580(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn10581 github.com/goccy/linuxwasm2go/p3.Fn10581
func Fn10581(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10586 github.com/goccy/linuxwasm2go/p4.Fn10586
func Fn10586(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32) int64
//go:linkname Fn10587 github.com/goccy/linuxwasm2go/p4.Fn10587
func Fn10587(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn10588 github.com/goccy/linuxwasm2go/p2.Fn10588
func Fn10588(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn10596 github.com/goccy/linuxwasm2go/p4.Fn10596
func Fn10596(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int64) int32
//go:linkname Fn10599 github.com/goccy/linuxwasm2go/p5.Fn10599
func Fn10599(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32) int32
//go:linkname Fn10600 github.com/goccy/linuxwasm2go/p4.Fn10600
func Fn10600(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10601 github.com/goccy/linuxwasm2go/p5.Fn10601
func Fn10601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64) int32
//go:linkname Fn10608 github.com/goccy/linuxwasm2go/p5.Fn10608
func Fn10608(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn10609 github.com/goccy/linuxwasm2go/p6.Fn10609
func Fn10609(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10610 github.com/goccy/linuxwasm2go/p6.Fn10610
func Fn10610(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10620 github.com/goccy/linuxwasm2go/p6.Fn10620
func Fn10620(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10626 github.com/goccy/linuxwasm2go/p5.Fn10626
func Fn10626(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10627 github.com/goccy/linuxwasm2go/p5.Fn10627
func Fn10627(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10629 github.com/goccy/linuxwasm2go/p0.Fn10629
func Fn10629(m *base.Module, l0 int64)
//go:linkname Fn10648 github.com/goccy/linuxwasm2go/p0.Fn10648
func Fn10648(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int32, l7 int32, l8 int32) int32
//go:linkname Fn10649 github.com/goccy/linuxwasm2go/p5.Fn10649
func Fn10649(m *base.Module, l0 int64) int32
//go:linkname Fn10666 github.com/goccy/linuxwasm2go/p6.Fn10666
func Fn10666(m *base.Module, l0 int64) int32
//go:linkname Fn10668 github.com/goccy/linuxwasm2go/p6.Fn10668
func Fn10668(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10681 github.com/goccy/linuxwasm2go/p3.Fn10681
func Fn10681(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10682 github.com/goccy/linuxwasm2go/p6.Fn10682
func Fn10682(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10684 github.com/goccy/linuxwasm2go/p5.Fn10684
func Fn10684(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn10688 github.com/goccy/linuxwasm2go/p5.Fn10688
func Fn10688(m *base.Module, l0 int64)
//go:linkname Fn10694 github.com/goccy/linuxwasm2go/p2.Fn10694
func Fn10694(m *base.Module, l0 int64) int32
//go:linkname Fn10718 github.com/goccy/linuxwasm2go/p6.Fn10718
func Fn10718(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn10727 github.com/goccy/linuxwasm2go/p2.Fn10727
func Fn10727(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10730 github.com/goccy/linuxwasm2go/p4.Fn10730
func Fn10730(m *base.Module, l0 int64)
//go:linkname Fn10733 github.com/goccy/linuxwasm2go/p5.Fn10733
func Fn10733(m *base.Module, l0 int64)
//go:linkname Fn10734 github.com/goccy/linuxwasm2go/p6.Fn10734
func Fn10734(m *base.Module, l0 int64)
//go:linkname Fn10759 github.com/goccy/linuxwasm2go/p4.Fn10759
func Fn10759(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10762 github.com/goccy/linuxwasm2go/p3.Fn10762
func Fn10762(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10764 github.com/goccy/linuxwasm2go/p4.Fn10764
func Fn10764(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10766 github.com/goccy/linuxwasm2go/p5.Fn10766
func Fn10766(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10769 github.com/goccy/linuxwasm2go/p5.Fn10769
func Fn10769(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10771 github.com/goccy/linuxwasm2go/p6.Fn10771
func Fn10771(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10772 github.com/goccy/linuxwasm2go/p6.Fn10772
func Fn10772(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10773 github.com/goccy/linuxwasm2go/p6.Fn10773
func Fn10773(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn10774 github.com/goccy/linuxwasm2go/p5.Fn10774
func Fn10774(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10775 github.com/goccy/linuxwasm2go/p5.Fn10775
func Fn10775(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn10778 github.com/goccy/linuxwasm2go/p5.Fn10778
func Fn10778(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn10779 github.com/goccy/linuxwasm2go/p2.Fn10779
func Fn10779(m *base.Module, l0 int64) int32
//go:linkname Fn10785 github.com/goccy/linuxwasm2go/p3.Fn10785
func Fn10785(m *base.Module)
//go:linkname Fn10786 github.com/goccy/linuxwasm2go/p4.Fn10786
func Fn10786(m *base.Module, l0 int64)
//go:linkname Fn10787 github.com/goccy/linuxwasm2go/p3.Fn10787
func Fn10787(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn10790 github.com/goccy/linuxwasm2go/p3.Fn10790
func Fn10790(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32) int64
//go:linkname Fn10795 github.com/goccy/linuxwasm2go/p2.Fn10795
func Fn10795(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int32
//go:linkname Fn10824 github.com/goccy/linuxwasm2go/p5.Fn10824
func Fn10824(m *base.Module, l0 int64)
//go:linkname Fn10834 github.com/goccy/linuxwasm2go/p3.Fn10834
func Fn10834(m *base.Module, l0 int64)
//go:linkname Fn10841 github.com/goccy/linuxwasm2go/p6.Fn10841
func Fn10841(m *base.Module, l0 int64)
//go:linkname Fn10842 github.com/goccy/linuxwasm2go/p0.Fn10842
func Fn10842(m *base.Module, l0 int64)
//go:linkname Fn10845 github.com/goccy/linuxwasm2go/p6.Fn10845
func Fn10845(m *base.Module, l0 int64)
//go:linkname Fn10920 github.com/goccy/linuxwasm2go/p6.Fn10920
func Fn10920(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn10921 github.com/goccy/linuxwasm2go/p6.Fn10921
func Fn10921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn10927 github.com/goccy/linuxwasm2go/p4.Fn10927
func Fn10927(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn10931 github.com/goccy/linuxwasm2go/p6.Fn10931
func Fn10931(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn10972 github.com/goccy/linuxwasm2go/p5.Fn10972
func Fn10972(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn10976 github.com/goccy/linuxwasm2go/p0.Fn10976
func Fn10976(m *base.Module) int32
//go:linkname Fn10983 github.com/goccy/linuxwasm2go/p4.Fn10983
func Fn10983(m *base.Module, l0 int64)
//go:linkname Fn10986 github.com/goccy/linuxwasm2go/p0.Fn10986
func Fn10986(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn10997 github.com/goccy/linuxwasm2go/p2.Fn10997
func Fn10997(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11000 github.com/goccy/linuxwasm2go/p0.Fn11000
func Fn11000(m *base.Module, l0 int64)
//go:linkname Fn11002 github.com/goccy/linuxwasm2go/p5.Fn11002
func Fn11002(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn11051 github.com/goccy/linuxwasm2go/p6.Fn11051
func Fn11051(m *base.Module, l0 int64) int32
//go:linkname Fn11167 github.com/goccy/linuxwasm2go/p5.Fn11167
func Fn11167(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32) int64
//go:linkname Fn11201 github.com/goccy/linuxwasm2go/p2.Fn11201
func Fn11201(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11203 github.com/goccy/linuxwasm2go/p4.Fn11203
func Fn11203(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11236 github.com/goccy/linuxwasm2go/p5.Fn11236
func Fn11236(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11241 github.com/goccy/linuxwasm2go/p3.Fn11241
func Fn11241(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11244 github.com/goccy/linuxwasm2go/p5.Fn11244
func Fn11244(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11382 github.com/goccy/linuxwasm2go/p6.Fn11382
func Fn11382(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11390 github.com/goccy/linuxwasm2go/p0.Fn11390
func Fn11390(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11437 github.com/goccy/linuxwasm2go/p5.Fn11437
func Fn11437(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11456 github.com/goccy/linuxwasm2go/p6.Fn11456
func Fn11456(m *base.Module, l0 int64)
//go:linkname Fn11457 github.com/goccy/linuxwasm2go/p6.Fn11457
func Fn11457(m *base.Module, l0 int64)
//go:linkname Fn11503 github.com/goccy/linuxwasm2go/p0.Fn11503
func Fn11503(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11507 github.com/goccy/linuxwasm2go/p5.Fn11507
func Fn11507(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn11513 github.com/goccy/linuxwasm2go/p0.Fn11513
func Fn11513(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int64
//go:linkname Fn11520 github.com/goccy/linuxwasm2go/p6.Fn11520
func Fn11520(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn11586 github.com/goccy/linuxwasm2go/p5.Fn11586
func Fn11586(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn11589 github.com/goccy/linuxwasm2go/p6.Fn11589
func Fn11589(m *base.Module, l0 int64) int32
//go:linkname Fn11591 github.com/goccy/linuxwasm2go/p3.Fn11591
func Fn11591(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11594 github.com/goccy/linuxwasm2go/p5.Fn11594
func Fn11594(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn11599 github.com/goccy/linuxwasm2go/p5.Fn11599
func Fn11599(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn11603 github.com/goccy/linuxwasm2go/p0.Fn11603
func Fn11603(m *base.Module, l0 int64)
//go:linkname Fn11614 github.com/goccy/linuxwasm2go/p5.Fn11614
func Fn11614(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn11618 github.com/goccy/linuxwasm2go/p6.Fn11618
func Fn11618(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn11620 github.com/goccy/linuxwasm2go/p6.Fn11620
func Fn11620(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn11628 github.com/goccy/linuxwasm2go/p4.Fn11628
func Fn11628(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn11631 github.com/goccy/linuxwasm2go/p6.Fn11631
func Fn11631(m *base.Module, l0 int64)
//go:linkname Fn11632 github.com/goccy/linuxwasm2go/p5.Fn11632
func Fn11632(m *base.Module, l0 int64)
//go:linkname Fn11634 github.com/goccy/linuxwasm2go/p5.Fn11634
func Fn11634(m *base.Module, l0 int64) int32
//go:linkname Fn11635 github.com/goccy/linuxwasm2go/p6.Fn11635
func Fn11635(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11637 github.com/goccy/linuxwasm2go/p4.Fn11637
func Fn11637(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn11642 github.com/goccy/linuxwasm2go/p4.Fn11642
func Fn11642(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int64
//go:linkname Fn11670 github.com/goccy/linuxwasm2go/p3.Fn11670
func Fn11670(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11673 github.com/goccy/linuxwasm2go/p6.Fn11673
func Fn11673(m *base.Module, l0 int64)
//go:linkname Fn11681 github.com/goccy/linuxwasm2go/p5.Fn11681
func Fn11681(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn11697 github.com/goccy/linuxwasm2go/p6.Fn11697
func Fn11697(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11701 github.com/goccy/linuxwasm2go/p6.Fn11701
func Fn11701(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11773 github.com/goccy/linuxwasm2go/p4.Fn11773
func Fn11773(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn11780 github.com/goccy/linuxwasm2go/p5.Fn11780
func Fn11780(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11790 github.com/goccy/linuxwasm2go/p5.Fn11790
func Fn11790(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11791 github.com/goccy/linuxwasm2go/p5.Fn11791
func Fn11791(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn11795 github.com/goccy/linuxwasm2go/p5.Fn11795
func Fn11795(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11796 github.com/goccy/linuxwasm2go/p6.Fn11796
func Fn11796(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn11802 github.com/goccy/linuxwasm2go/p4.Fn11802
func Fn11802(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int32) int32
//go:linkname Fn11804 github.com/goccy/linuxwasm2go/p4.Fn11804
func Fn11804(m *base.Module, l0 int64)
//go:linkname Fn11817 github.com/goccy/linuxwasm2go/p4.Fn11817
func Fn11817(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn11824 github.com/goccy/linuxwasm2go/p2.Fn11824
func Fn11824(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int32
//go:linkname Fn11830 github.com/goccy/linuxwasm2go/p5.Fn11830
func Fn11830(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn11834 github.com/goccy/linuxwasm2go/p5.Fn11834
func Fn11834(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn11837 github.com/goccy/linuxwasm2go/p4.Fn11837
func Fn11837(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11847 github.com/goccy/linuxwasm2go/p4.Fn11847
func Fn11847(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64) int32
//go:linkname Fn11851 github.com/goccy/linuxwasm2go/p3.Fn11851
func Fn11851(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32, l5 int32, l6 int64) int32
//go:linkname Fn11854 github.com/goccy/linuxwasm2go/p4.Fn11854
func Fn11854(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn11855 github.com/goccy/linuxwasm2go/p5.Fn11855
func Fn11855(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn11857 github.com/goccy/linuxwasm2go/p3.Fn11857
func Fn11857(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64) int32
//go:linkname Fn11866 github.com/goccy/linuxwasm2go/p3.Fn11866
func Fn11866(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64, l10 int64, l11 int32) int32
//go:linkname Fn11877 github.com/goccy/linuxwasm2go/p4.Fn11877
func Fn11877(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn11880 github.com/goccy/linuxwasm2go/p5.Fn11880
func Fn11880(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int32) int32
//go:linkname Fn11901 github.com/goccy/linuxwasm2go/p4.Fn11901
func Fn11901(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int64, l8 int64, l9 int64) int32
//go:linkname Fn12050 github.com/goccy/linuxwasm2go/p3.Fn12050
func Fn12050(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12226 github.com/goccy/linuxwasm2go/p3.Fn12226
func Fn12226(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn12302 github.com/goccy/linuxwasm2go/p3.Fn12302
func Fn12302(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn12330 github.com/goccy/linuxwasm2go/p5.Fn12330
func Fn12330(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12348 github.com/goccy/linuxwasm2go/p6.Fn12348
func Fn12348(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int64) int64
//go:linkname Fn12349 github.com/goccy/linuxwasm2go/p4.Fn12349
func Fn12349(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int64) int64
//go:linkname Fn12351 github.com/goccy/linuxwasm2go/p5.Fn12351
func Fn12351(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int64
//go:linkname Fn12352 github.com/goccy/linuxwasm2go/p6.Fn12352
func Fn12352(m *base.Module, l0 int64)
//go:linkname Fn12355 github.com/goccy/linuxwasm2go/p4.Fn12355
func Fn12355(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12367 github.com/goccy/linuxwasm2go/p5.Fn12367
func Fn12367(m *base.Module, l0 int64)
//go:linkname Fn12380 github.com/goccy/linuxwasm2go/p6.Fn12380
func Fn12380(m *base.Module, l0 int64)
//go:linkname Fn12383 github.com/goccy/linuxwasm2go/p6.Fn12383
func Fn12383(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12385 github.com/goccy/linuxwasm2go/p4.Fn12385
func Fn12385(m *base.Module, l0 int64)
//go:linkname Fn12386 github.com/goccy/linuxwasm2go/p5.Fn12386
func Fn12386(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12390 github.com/goccy/linuxwasm2go/p6.Fn12390
func Fn12390(m *base.Module, l0 int64)
//go:linkname Fn12403 github.com/goccy/linuxwasm2go/p5.Fn12403
func Fn12403(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12417 github.com/goccy/linuxwasm2go/p2.Fn12417
func Fn12417(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int32
//go:linkname Fn12421 github.com/goccy/linuxwasm2go/p4.Fn12421
func Fn12421(m *base.Module, l0 int64)
//go:linkname Fn12425 github.com/goccy/linuxwasm2go/p2.Fn12425
func Fn12425(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12432 github.com/goccy/linuxwasm2go/p5.Fn12432
func Fn12432(m *base.Module, l0 int64)
//go:linkname Fn12447 github.com/goccy/linuxwasm2go/p3.Fn12447
func Fn12447(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64, l4 int64, l5 int64) int32
//go:linkname Fn12448 github.com/goccy/linuxwasm2go/p4.Fn12448
func Fn12448(m *base.Module, l0 int64)
//go:linkname Fn12450 github.com/goccy/linuxwasm2go/p3.Fn12450
func Fn12450(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64)
//go:linkname Fn12453 github.com/goccy/linuxwasm2go/p5.Fn12453
func Fn12453(m *base.Module, l0 int64)
//go:linkname Fn12455 github.com/goccy/linuxwasm2go/p3.Fn12455
func Fn12455(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12456 github.com/goccy/linuxwasm2go/p5.Fn12456
func Fn12456(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12461 github.com/goccy/linuxwasm2go/p5.Fn12461
func Fn12461(m *base.Module, l0 int64)
//go:linkname Fn12465 github.com/goccy/linuxwasm2go/p4.Fn12465
func Fn12465(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12467 github.com/goccy/linuxwasm2go/p4.Fn12467
func Fn12467(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12468 github.com/goccy/linuxwasm2go/p2.Fn12468
func Fn12468(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12469 github.com/goccy/linuxwasm2go/p4.Fn12469
func Fn12469(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12473 github.com/goccy/linuxwasm2go/p2.Fn12473
func Fn12473(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn12475 github.com/goccy/linuxwasm2go/p2.Fn12475
func Fn12475(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int64)
//go:linkname Fn12476 github.com/goccy/linuxwasm2go/p3.Fn12476
func Fn12476(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn12477 github.com/goccy/linuxwasm2go/p4.Fn12477
func Fn12477(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12478 github.com/goccy/linuxwasm2go/p4.Fn12478
func Fn12478(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12479 github.com/goccy/linuxwasm2go/p5.Fn12479
func Fn12479(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12481 github.com/goccy/linuxwasm2go/p3.Fn12481
func Fn12481(m *base.Module, l0 int64)
//go:linkname Fn12482 github.com/goccy/linuxwasm2go/p5.Fn12482
func Fn12482(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12485 github.com/goccy/linuxwasm2go/p4.Fn12485
func Fn12485(m *base.Module, l0 int64) int32
//go:linkname Fn12494 github.com/goccy/linuxwasm2go/p6.Fn12494
func Fn12494(m *base.Module, l0 int64)
//go:linkname Fn12495 github.com/goccy/linuxwasm2go/p5.Fn12495
func Fn12495(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12499 github.com/goccy/linuxwasm2go/p5.Fn12499
func Fn12499(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12500 github.com/goccy/linuxwasm2go/p3.Fn12500
func Fn12500(m *base.Module, l0 int64)
//go:linkname Fn12501 github.com/goccy/linuxwasm2go/p5.Fn12501
func Fn12501(m *base.Module, l0 int64) int32
//go:linkname Fn12503 github.com/goccy/linuxwasm2go/p6.Fn12503
func Fn12503(m *base.Module, l0 int64)
//go:linkname Fn12509 github.com/goccy/linuxwasm2go/p5.Fn12509
func Fn12509(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn12515 github.com/goccy/linuxwasm2go/p6.Fn12515
func Fn12515(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12517 github.com/goccy/linuxwasm2go/p5.Fn12517
func Fn12517(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn12519 github.com/goccy/linuxwasm2go/p4.Fn12519
func Fn12519(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12521 github.com/goccy/linuxwasm2go/p2.Fn12521
func Fn12521(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12523 github.com/goccy/linuxwasm2go/p6.Fn12523
func Fn12523(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12524 github.com/goccy/linuxwasm2go/p4.Fn12524
func Fn12524(m *base.Module, l0 int64) int32
//go:linkname Fn12526 github.com/goccy/linuxwasm2go/p4.Fn12526
func Fn12526(m *base.Module, l0 int64)
//go:linkname Fn12529 github.com/goccy/linuxwasm2go/p2.Fn12529
func Fn12529(m *base.Module, l0 int64) int32
//go:linkname Fn12552 github.com/goccy/linuxwasm2go/p4.Fn12552
func Fn12552(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32)
//go:linkname Fn12553 github.com/goccy/linuxwasm2go/p3.Fn12553
func Fn12553(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12561 github.com/goccy/linuxwasm2go/p2.Fn12561
func Fn12561(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn12579 github.com/goccy/linuxwasm2go/p3.Fn12579
func Fn12579(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12580 github.com/goccy/linuxwasm2go/p2.Fn12580
func Fn12580(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64, l5 int64) int64
//go:linkname Fn12581 github.com/goccy/linuxwasm2go/p6.Fn12581
func Fn12581(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12593 github.com/goccy/linuxwasm2go/p4.Fn12593
func Fn12593(m *base.Module, l0 int64)
//go:linkname Fn12594 github.com/goccy/linuxwasm2go/p3.Fn12594
func Fn12594(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn12602 github.com/goccy/linuxwasm2go/p5.Fn12602
func Fn12602(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn12607 github.com/goccy/linuxwasm2go/p4.Fn12607
func Fn12607(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12741 github.com/goccy/linuxwasm2go/p6.Fn12741
func Fn12741(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12751 github.com/goccy/linuxwasm2go/p5.Fn12751
func Fn12751(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn12787 github.com/goccy/linuxwasm2go/p4.Fn12787
func Fn12787(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn12826 github.com/goccy/linuxwasm2go/p4.Fn12826
func Fn12826(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn12837 github.com/goccy/linuxwasm2go/p5.Fn12837
func Fn12837(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12838 github.com/goccy/linuxwasm2go/p6.Fn12838
func Fn12838(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn12841 github.com/goccy/linuxwasm2go/p4.Fn12841
func Fn12841(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64, l5 int32)
//go:linkname Fn12842 github.com/goccy/linuxwasm2go/p3.Fn12842
func Fn12842(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn12845 github.com/goccy/linuxwasm2go/p4.Fn12845
func Fn12845(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn12863 github.com/goccy/linuxwasm2go/p6.Fn12863
func Fn12863(m *base.Module, l0 int64, l1 int32) int64
//go:linkname Fn12887 github.com/goccy/linuxwasm2go/p4.Fn12887
func Fn12887(m *base.Module, l0 int64)
//go:linkname Fn12888 github.com/goccy/linuxwasm2go/p3.Fn12888
func Fn12888(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64, l6 int32)
//go:linkname Fn12891 github.com/goccy/linuxwasm2go/p3.Fn12891
func Fn12891(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn12900 github.com/goccy/linuxwasm2go/p3.Fn12900
func Fn12900(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int32) int32
//go:linkname Fn12901 github.com/goccy/linuxwasm2go/p4.Fn12901
func Fn12901(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn12905 github.com/goccy/linuxwasm2go/p3.Fn12905
func Fn12905(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn12922 github.com/goccy/linuxwasm2go/p6.Fn12922
func Fn12922(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn12927 github.com/goccy/linuxwasm2go/p4.Fn12927
func Fn12927(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12963 github.com/goccy/linuxwasm2go/p3.Fn12963
func Fn12963(m *base.Module, l0 int64, l1 int32, l2 int64, l3 int64) int32
//go:linkname Fn12965 github.com/goccy/linuxwasm2go/p2.Fn12965
func Fn12965(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn12966 github.com/goccy/linuxwasm2go/p2.Fn12966
func Fn12966(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32
//go:linkname Fn12967 github.com/goccy/linuxwasm2go/p4.Fn12967
func Fn12967(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn12968 github.com/goccy/linuxwasm2go/p4.Fn12968
func Fn12968(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn12969 github.com/goccy/linuxwasm2go/p4.Fn12969
func Fn12969(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int64) int32
//go:linkname Fn13110 github.com/goccy/linuxwasm2go/p6.Fn13110
func Fn13110(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32, l4 int32) int32
//go:linkname Fn13152 github.com/goccy/linuxwasm2go/p3.Fn13152
func Fn13152(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13153 github.com/goccy/linuxwasm2go/p5.Fn13153
func Fn13153(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13155 github.com/goccy/linuxwasm2go/p4.Fn13155
func Fn13155(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn13404 github.com/goccy/linuxwasm2go/p6.Fn13404
func Fn13404(m *base.Module, l0 int64)
//go:linkname Fn13411 github.com/goccy/linuxwasm2go/p5.Fn13411
func Fn13411(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64
//go:linkname Fn13413 github.com/goccy/linuxwasm2go/p5.Fn13413
func Fn13413(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn13439 github.com/goccy/linuxwasm2go/p6.Fn13439
func Fn13439(m *base.Module, l0 int64)
//go:linkname Fn13440 github.com/goccy/linuxwasm2go/p6.Fn13440
func Fn13440(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn13464 github.com/goccy/linuxwasm2go/p6.Fn13464
func Fn13464(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn13468 github.com/goccy/linuxwasm2go/p4.Fn13468
func Fn13468(m *base.Module, l0 int64, l1 int64, l2 int32)
//go:linkname Fn13512 github.com/goccy/linuxwasm2go/p4.Fn13512
func Fn13512(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn13706 github.com/goccy/linuxwasm2go/p4.Fn13706
func Fn13706(m *base.Module, l0 int64) int32
//go:linkname Fn13708 github.com/goccy/linuxwasm2go/p5.Fn13708
func Fn13708(m *base.Module, l0 int64) int32
//go:linkname Fn13733 github.com/goccy/linuxwasm2go/p5.Fn13733
func Fn13733(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13930 github.com/goccy/linuxwasm2go/p5.Fn13930
func Fn13930(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13938 github.com/goccy/linuxwasm2go/p4.Fn13938
func Fn13938(m *base.Module, l0 int64) int64
//go:linkname Fn13961 github.com/goccy/linuxwasm2go/p5.Fn13961
func Fn13961(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13964 github.com/goccy/linuxwasm2go/p5.Fn13964
func Fn13964(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn13965 github.com/goccy/linuxwasm2go/p4.Fn13965
func Fn13965(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64)
//go:linkname Fn13972 github.com/goccy/linuxwasm2go/p2.Fn13972
func Fn13972(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn13974 github.com/goccy/linuxwasm2go/p3.Fn13974
func Fn13974(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn13979 github.com/goccy/linuxwasm2go/p4.Fn13979
func Fn13979(m *base.Module, l0 int64) int32
//go:linkname Fn13994 github.com/goccy/linuxwasm2go/p4.Fn13994
func Fn13994(m *base.Module, l0 int64)
//go:linkname Fn13996 github.com/goccy/linuxwasm2go/p5.Fn13996
func Fn13996(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn13997 github.com/goccy/linuxwasm2go/p6.Fn13997
func Fn13997(m *base.Module, l0 int64)
//go:linkname Fn13999 github.com/goccy/linuxwasm2go/p5.Fn13999
func Fn13999(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int32
//go:linkname Fn14000 github.com/goccy/linuxwasm2go/p5.Fn14000
func Fn14000(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14001 github.com/goccy/linuxwasm2go/p3.Fn14001
func Fn14001(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32) int32
//go:linkname Fn14006 github.com/goccy/linuxwasm2go/p4.Fn14006
func Fn14006(m *base.Module, l0 int64, l1 int64, l2 int64) int32
//go:linkname Fn14049 github.com/goccy/linuxwasm2go/p4.Fn14049
func Fn14049(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14051 github.com/goccy/linuxwasm2go/p2.Fn14051
func Fn14051(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14053 github.com/goccy/linuxwasm2go/p3.Fn14053
func Fn14053(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14054 github.com/goccy/linuxwasm2go/p4.Fn14054
func Fn14054(m *base.Module, l0 int64)
//go:linkname Fn14056 github.com/goccy/linuxwasm2go/p4.Fn14056
func Fn14056(m *base.Module, l0 int64)
//go:linkname Fn14058 github.com/goccy/linuxwasm2go/p4.Fn14058
func Fn14058(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14062 github.com/goccy/linuxwasm2go/p4.Fn14062
func Fn14062(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32)
//go:linkname Fn14072 github.com/goccy/linuxwasm2go/p2.Fn14072
func Fn14072(m *base.Module, l0 int64)
//go:linkname Fn14073 github.com/goccy/linuxwasm2go/p4.Fn14073
func Fn14073(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14079 github.com/goccy/linuxwasm2go/p4.Fn14079
func Fn14079(m *base.Module, l0 int64) int32
//go:linkname Fn14084 github.com/goccy/linuxwasm2go/p6.Fn14084
func Fn14084(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14085 github.com/goccy/linuxwasm2go/p6.Fn14085
func Fn14085(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14090 github.com/goccy/linuxwasm2go/p4.Fn14090
func Fn14090(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14091 github.com/goccy/linuxwasm2go/p6.Fn14091
func Fn14091(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn14096 github.com/goccy/linuxwasm2go/p6.Fn14096
func Fn14096(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int64, l4 int64)
//go:linkname Fn14112 github.com/goccy/linuxwasm2go/p4.Fn14112
func Fn14112(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn14120 github.com/goccy/linuxwasm2go/p4.Fn14120
func Fn14120(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int64, l4 int32, l5 int32, l6 int64) int64
//go:linkname Fn14134 github.com/goccy/linuxwasm2go/p6.Fn14134
func Fn14134(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14142 github.com/goccy/linuxwasm2go/p6.Fn14142
func Fn14142(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14181 github.com/goccy/linuxwasm2go/p6.Fn14181
func Fn14181(m *base.Module, l0 int64)
//go:linkname Fn14187 github.com/goccy/linuxwasm2go/p3.Fn14187
func Fn14187(m *base.Module, l0 int64) int32
//go:linkname Fn14191 github.com/goccy/linuxwasm2go/p4.Fn14191
func Fn14191(m *base.Module, l0 int64) int32
//go:linkname Fn14192 github.com/goccy/linuxwasm2go/p2.Fn14192
func Fn14192(m *base.Module, l0 int64) int32
//go:linkname Fn14207 github.com/goccy/linuxwasm2go/p4.Fn14207
func Fn14207(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14338 github.com/goccy/linuxwasm2go/p5.Fn14338
func Fn14338(m *base.Module, l0 int64)
//go:linkname Fn14339 github.com/goccy/linuxwasm2go/p4.Fn14339
func Fn14339(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14340 github.com/goccy/linuxwasm2go/p4.Fn14340
func Fn14340(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32) int64
//go:linkname Fn14345 github.com/goccy/linuxwasm2go/p6.Fn14345
func Fn14345(m *base.Module, l0 int64) int64
//go:linkname Fn14346 github.com/goccy/linuxwasm2go/p6.Fn14346
func Fn14346(m *base.Module, l0 int64)
//go:linkname Fn14379 github.com/goccy/linuxwasm2go/p6.Fn14379
func Fn14379(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14384 github.com/goccy/linuxwasm2go/p5.Fn14384
func Fn14384(m *base.Module, l0 int64)
//go:linkname Fn14388 github.com/goccy/linuxwasm2go/p3.Fn14388
func Fn14388(m *base.Module, l0 int64, l1 int64) int32
//go:linkname Fn14402 github.com/goccy/linuxwasm2go/p4.Fn14402
func Fn14402(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64, l4 int32, l5 int32, l6 int32, l7 int32) int64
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
//go:linkname Fn14446 github.com/goccy/linuxwasm2go/p0.Fn14446
func Fn14446(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) int32
//go:linkname Fn14448 github.com/goccy/linuxwasm2go/p0.Fn14448
func Fn14448(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14451 github.com/goccy/linuxwasm2go/p6.Fn14451
func Fn14451(m *base.Module, l0 int64, l1 int64)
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
//go:linkname Fn14475 github.com/goccy/linuxwasm2go/p6.Fn14475
func Fn14475(m *base.Module, l0 int64)
//go:linkname Fn14481 github.com/goccy/linuxwasm2go/p3.Fn14481
func Fn14481(m *base.Module, l0 int64, l1 int32, l2 int64) int32
//go:linkname Fn14484 github.com/goccy/linuxwasm2go/p6.Fn14484
func Fn14484(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14494 github.com/goccy/linuxwasm2go/p0.Fn14494
func Fn14494(m *base.Module, l0 int64)
//go:linkname Fn14496 github.com/goccy/linuxwasm2go/p5.Fn14496
func Fn14496(m *base.Module, l0 int64) int64
//go:linkname Fn14498 github.com/goccy/linuxwasm2go/p0.Fn14498
func Fn14498(m *base.Module, l0 int64) int32
//go:linkname Fn14500 github.com/goccy/linuxwasm2go/p3.Fn14500
func Fn14500(m *base.Module, l0 int64) int32
//go:linkname Fn14512 github.com/goccy/linuxwasm2go/p0.Fn14512
func Fn14512(m *base.Module, l0 int64, l1 int64, l2 int32) int32
//go:linkname Fn14513 github.com/goccy/linuxwasm2go/p0.Fn14513
func Fn14513(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn14514 github.com/goccy/linuxwasm2go/p0.Fn14514
func Fn14514(m *base.Module, l0 int64, l1 int64) int32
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
//go:linkname Fn14527 github.com/goccy/linuxwasm2go/p0.Fn14527
func Fn14527(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14529 github.com/goccy/linuxwasm2go/p0.Fn14529
func Fn14529(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14538 github.com/goccy/linuxwasm2go/p5.Fn14538
func Fn14538(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn14540 github.com/goccy/linuxwasm2go/p5.Fn14540
func Fn14540(m *base.Module, l0 int64, l1 int64) int64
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
//go:linkname Fn14559 github.com/goccy/linuxwasm2go/p4.Fn14559
func Fn14559(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14560 github.com/goccy/linuxwasm2go/p4.Fn14560
func Fn14560(m *base.Module, l0 int64, l1 int64, l2 int64) int64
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
//go:linkname Fn14601 github.com/goccy/linuxwasm2go/p0.Fn14601
func Fn14601(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14608 github.com/goccy/linuxwasm2go/p0.Fn14608
func Fn14608(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14609 github.com/goccy/linuxwasm2go/p0.Fn14609
func Fn14609(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32
//go:linkname Fn14622 github.com/goccy/linuxwasm2go/p5.Fn14622
func Fn14622(m *base.Module, l0 int64) int64
//go:linkname Fn14624 github.com/goccy/linuxwasm2go/p0.Fn14624
func Fn14624(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14625 github.com/goccy/linuxwasm2go/p5.Fn14625
func Fn14625(m *base.Module, l0 int64)
//go:linkname Fn14627 github.com/goccy/linuxwasm2go/p6.Fn14627
func Fn14627(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn14631 github.com/goccy/linuxwasm2go/p5.Fn14631
func Fn14631(m *base.Module, l0 int64, l1 int64) int64
//go:linkname Fn14632 github.com/goccy/linuxwasm2go/p4.Fn14632
func Fn14632(m *base.Module, l0 int64, l1 int64, l2 int32) int64
//go:linkname Fn14636 github.com/goccy/linuxwasm2go/p0.Fn14636
func Fn14636(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14637 github.com/goccy/linuxwasm2go/p0.Fn14637
func Fn14637(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn14643 github.com/goccy/linuxwasm2go/p6.Fn14643
func Fn14643(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn14644 github.com/goccy/linuxwasm2go/p6.Fn14644
func Fn14644(m *base.Module, l0 int64, l1 int64, l2 int64) int64
//go:linkname Fn15690 github.com/goccy/linuxwasm2go/p2.Fn15690
func Fn15690(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn15692 github.com/goccy/linuxwasm2go/p2.Fn15692
func Fn15692(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn15694 github.com/goccy/linuxwasm2go/p2.Fn15694
func Fn15694(m *base.Module, l0 int64, l1 int32, l2 int32) int32
//go:linkname Fn15695 github.com/goccy/linuxwasm2go/p2.Fn15695
func Fn15695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15698 github.com/goccy/linuxwasm2go/p3.Fn15698
func Fn15698(m *base.Module, l0 int64, l1 int32) int32
//go:linkname Fn15702 github.com/goccy/linuxwasm2go/p2.Fn15702
func Fn15702(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15703 github.com/goccy/linuxwasm2go/p2.Fn15703
func Fn15703(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32, l6 int64)
//go:linkname Fn15711 github.com/goccy/linuxwasm2go/p4.Fn15711
func Fn15711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn15713 github.com/goccy/linuxwasm2go/p4.Fn15713
func Fn15713(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15718 github.com/goccy/linuxwasm2go/p4.Fn15718
func Fn15718(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int64) int64
//go:linkname Fn15720 github.com/goccy/linuxwasm2go/p5.Fn15720
func Fn15720(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int64
//go:linkname Fn15723 github.com/goccy/linuxwasm2go/p4.Fn15723
func Fn15723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15724 github.com/goccy/linuxwasm2go/p4.Fn15724
func Fn15724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15725 github.com/goccy/linuxwasm2go/p4.Fn15725
func Fn15725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15726 github.com/goccy/linuxwasm2go/p4.Fn15726
func Fn15726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32
//go:linkname Fn15729 github.com/goccy/linuxwasm2go/p4.Fn15729
func Fn15729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) int32
//go:linkname Fn15736 github.com/goccy/linuxwasm2go/p3.Fn15736
func Fn15736(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15737 github.com/goccy/linuxwasm2go/p3.Fn15737
func Fn15737(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15738 github.com/goccy/linuxwasm2go/p3.Fn15738
func Fn15738(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15739 github.com/goccy/linuxwasm2go/p3.Fn15739
func Fn15739(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15742 github.com/goccy/linuxwasm2go/p3.Fn15742
func Fn15742(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15743 github.com/goccy/linuxwasm2go/p3.Fn15743
func Fn15743(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int64) int64
//go:linkname Fn15745 github.com/goccy/linuxwasm2go/p4.Fn15745
func Fn15745(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int64) int64
//go:linkname Fn15752 github.com/goccy/linuxwasm2go/p4.Fn15752
func Fn15752(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32, l4 int32, l5 int64) int32
//go:linkname Fn15766 github.com/goccy/linuxwasm2go/p6.Fn15766
func Fn15766(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15767 github.com/goccy/linuxwasm2go/p6.Fn15767
func Fn15767(m *base.Module)
//go:linkname Fn15768 github.com/goccy/linuxwasm2go/p6.Fn15768
func Fn15768(m *base.Module, l0 int64)
//go:linkname Fn15793 github.com/goccy/linuxwasm2go/p2.Fn15793
func Fn15793(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15803 github.com/goccy/linuxwasm2go/p0.Fn15803
func Fn15803(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64, l4 int64, l5 int32)
//go:linkname Fn15804 github.com/goccy/linuxwasm2go/p4.Fn15804
func Fn15804(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15807 github.com/goccy/linuxwasm2go/p4.Fn15807
func Fn15807(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32)
//go:linkname Fn15808 github.com/goccy/linuxwasm2go/p3.Fn15808
func Fn15808(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15810 github.com/goccy/linuxwasm2go/p4.Fn15810
func Fn15810(m *base.Module, l0 int64)
//go:linkname Fn15811 github.com/goccy/linuxwasm2go/p2.Fn15811
func Fn15811(m *base.Module, l0 int64)
//go:linkname Fn15814 github.com/goccy/linuxwasm2go/p4.Fn15814
func Fn15814(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15820 github.com/goccy/linuxwasm2go/p4.Fn15820
func Fn15820(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15824 github.com/goccy/linuxwasm2go/p3.Fn15824
func Fn15824(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15838 github.com/goccy/linuxwasm2go/p4.Fn15838
func Fn15838(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15847 github.com/goccy/linuxwasm2go/p4.Fn15847
func Fn15847(m *base.Module, l0 int64, l1 int64)
//go:linkname Fn15849 github.com/goccy/linuxwasm2go/p5.Fn15849
func Fn15849(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15857 github.com/goccy/linuxwasm2go/p2.Fn15857
func Fn15857(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64)
//go:linkname Fn15863 github.com/goccy/linuxwasm2go/p2.Fn15863
func Fn15863(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15864 github.com/goccy/linuxwasm2go/p4.Fn15864
func Fn15864(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15867 github.com/goccy/linuxwasm2go/p2.Fn15867
func Fn15867(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int32, l4 int32)
//go:linkname Fn15869 github.com/goccy/linuxwasm2go/p3.Fn15869
func Fn15869(m *base.Module, l0 int64, l1 int64, l2 int64)
//go:linkname Fn15870 github.com/goccy/linuxwasm2go/p2.Fn15870
func Fn15870(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32)
//go:linkname Fn15871 github.com/goccy/linuxwasm2go/p3.Fn15871
func Fn15871(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15872 github.com/goccy/linuxwasm2go/p3.Fn15872
func Fn15872(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32)
//go:linkname Fn15874 github.com/goccy/linuxwasm2go/p3.Fn15874
func Fn15874(m *base.Module, l0 int64, l1 int32)
//go:linkname Fn15881 github.com/goccy/linuxwasm2go/p4.Fn15881
func Fn15881(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15914 github.com/goccy/linuxwasm2go/p4.Fn15914
func Fn15914(m *base.Module, l0 int64, l1 int32, l2 int64)
//go:linkname Fn15915 github.com/goccy/linuxwasm2go/p4.Fn15915
func Fn15915(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32, l5 int64)
//go:linkname Fn15920 github.com/goccy/linuxwasm2go/p4.Fn15920
func Fn15920(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15921 github.com/goccy/linuxwasm2go/p3.Fn15921
func Fn15921(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15924 github.com/goccy/linuxwasm2go/p2.Fn15924
func Fn15924(m *base.Module, l0 int64, l1 int32, l2 int32)
//go:linkname Fn15926 github.com/goccy/linuxwasm2go/p4.Fn15926
func Fn15926(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32, l4 int32)
